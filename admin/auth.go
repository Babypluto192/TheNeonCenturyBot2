package admin

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
)

const sessionCookieName = "tnc_admin_session"

type AdminUser struct {
	ID        string `json:"id"`
	Username  string `json:"username"`
	AvatarURL string `json:"avatar_url"`
	ExpiresAt int64  `json:"expires_at"`
}

type AuthManager struct {
	clientID     string
	clientSecret string
	redirectURI  string
	secret       []byte
	allowedIDs   map[string]bool
	discord      *discordgo.Session
}

func NewAuthManager(d *discordgo.Session) *AuthManager {
	allowed := make(map[string]bool)
	for _, id := range strings.Split(os.Getenv("ADMIN_USER_IDS"), ",") {
		id := strings.TrimSpace(id)
		if id != "" {
			allowed[id] = true
		}
	}

	secret := os.Getenv("ADMIN_SESSION_SECRET")
	if secret == "" {
		secret = os.Getenv("BOT_TOKEN")
	}

	return &AuthManager{
		clientID:     os.Getenv("DISCORD_CLIENT_ID"),
		clientSecret: os.Getenv("DISCORD_CLIENT_SECRET"),
		redirectURI:  os.Getenv("DISCORD_REDIRECT_URI"),
		secret:       []byte(secret),
		allowedIDs:   allowed,
		discord:      d,
	}
}

func (am *AuthManager) HandleLogin(w http.ResponseWriter, r *http.Request) {
	if am.clientID == "" || am.redirectURI == "" {
		http.Error(w, "Bot authorization failed", http.StatusUnauthorized)
		return
	}

	b := make([]byte, 16)
	_, _ = rand.Read(b)
	state := base64.RawURLEncoding.EncodeToString(b)

	http.SetCookie(w, &http.Cookie{
		Name:     "oauth_state",
		Value:    state,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   300,
	})

	q := url.Values{}
	q.Set("client_id", am.clientID)
	q.Set("redirect_uri", am.redirectURI)
	q.Set("response_type", "code")
	q.Set("scope", "identify")
	q.Set("state", state)

	http.Redirect(w, r, "https://discordapp.com/api/oauth2/authorize?"+q.Encode(), http.StatusFound)
}

func (am *AuthManager) HandleCallback(w http.ResponseWriter, r *http.Request) {
	stateCookie, err := r.Cookie("oauth_state")
	if err != nil || stateCookie.Value == "" {
		http.Error(w, "Invalid OAuth state", http.StatusBadRequest)
		return
	}

	code := r.URL.Query().Get("code")
	if code == "" {
		http.Error(w, "Missing OAuth code", http.StatusBadRequest)
		return
	}

	form := url.Values{}
	form.Set("client_id", am.clientID)
	form.Set("client_secret", am.clientSecret)
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("redirect_uri", am.redirectURI)

	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, "https://discordapp.com/api/oauth2/token", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		http.Error(w, "Discord token exchange error", http.StatusInternalServerError)
		return
	}

	defer resp.Body.Close()
	var tokenRes struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tokenRes); err != nil || tokenRes.AccessToken == "" {
		http.Error(w, "Invalid token response from Discord", http.StatusBadGateway)
		return
	}

	userReq, _ := http.NewRequestWithContext(r.Context(), http.MethodGet, "https://discordapp.com/api/users/@me", nil)
	userReq.Header.Set("Authorization", "Bearer "+tokenRes.AccessToken)

	userResp, err := http.DefaultClient.Do(userReq)
	if err != nil {
		http.Error(w, "Discord token exchange error", http.StatusInternalServerError)
		return
	}
	defer userResp.Body.Close()

	var dUser struct {
		ID         string `json:"id"`
		Username   string `json:"username"`
		GlobalName string `json:"global_name"`
		Avatar     string `json:"avatar_url"`
	}

	if err := json.NewDecoder(userResp.Body).Decode(&dUser); err != nil || dUser.ID == "" {
		http.Error(w, "Invalid user response from Discord", http.StatusBadGateway)
		return
	}

	if !am.allowedIDs[dUser.ID] {
		http.Error(w, "User is not admin", http.StatusForbidden)
		return
	}

	displayName := dUser.GlobalName
	if displayName == "" {
		displayName = dUser.Username
	}

	avatarURL := "https://cdn.discordapp.com/embed/avatars/0.png"

	if dUser.Avatar != "" {
		avatarURL = dUser.Avatar
	}

	session := AdminUser{
		ID:        dUser.ID,
		Username:  dUser.Username,
		AvatarURL: avatarURL,
		ExpiresAt: time.Now().Add(time.Hour * 24).Unix(),
	}

	signed, err2 := am.signSession(session)

	if err2 != nil {
		http.Error(w, "Error signing session", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    signed,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   86400,
	})

	http.Redirect(w, r, "/", http.StatusFound)
}

func (am *AuthManager) HandleLogout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		MaxAge:   -1,
	})

	w.WriteHeader(http.StatusOK)
}

func (am *AuthManager) CurrentUser(r *http.Request) (*AdminUser, error) {
	c, err := r.Cookie(sessionCookieName)
	if err != nil {
		return nil, err
	}
	return am.VerifySession(c.Value)
}

func (am *AuthManager) isAuthorized(userID string) bool {
	if len(am.allowedIDs) > 0 {
		return am.allowedIDs[userID]
	}

	devGuild := os.Getenv("DEV_SERVER")
	if am.discord == nil || devGuild == "" {
		log.Print("No dev server configure or discord is disabled.")
		return false
	}

	member, err := am.discord.GuildMember(devGuild, userID)
	if err != nil {
		log.Print("Error getting member from discord: ", err)
		return false
	}
	guild, err2 := am.discord.State.Guild(devGuild)
	if err2 != nil {
		log.Print("Error getting guild from discord: ", err2)
		return false
	}

	if guild.OwnerID == member.User.ID {
		return true
	}

	for _, roleID := range member.Roles {
		for _, role := range guild.Roles {
			if role.ID == roleID && (role.Permissions&discordgo.PermissionAdministrator != 0) {
				return true
			}
		}
	}

	return false
}

func (am *AuthManager) signSession(u AdminUser) (string, error) {
	raw, err := json.Marshal(u)
	if err != nil {
		return "", err
	}
	payload := base64.RawURLEncoding.EncodeToString(raw)
	mac := hmac.New(sha256.New, am.secret)
	mac.Write([]byte(payload))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return payload + "." + sig, nil
}

func (am *AuthManager) VerifySession(token string) (*AdminUser, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return nil, errors.New("invalid token")
	}

	mac := hmac.New(sha256.New, am.secret)
	mac.Write([]byte(parts[0]))
	expectedSig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(parts[1]), []byte(expectedSig)) {
		return nil, errors.New("invalid token")
	}

	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, err
	}

	var u AdminUser
	if err := json.Unmarshal(raw, &u); err != nil {
		return nil, err
	}
	if time.Now().Unix() > u.ExpiresAt {
		return nil, errors.New("session expired")
	}

	return &u, nil
}

func (am *AuthManager) RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, err := am.CurrentUser(r); err != nil {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}
