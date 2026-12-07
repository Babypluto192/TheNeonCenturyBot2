let rawConfig = {};
let logLines = [];
let cachedUsers = [];
let currentTable = "";
let dbOffset = 0;
let dbTotal = 0;
const dbLimit = 50;

const FIELD_GROUPS = [
    { title: "General & Discord IDs", keys: ["CommandPrefix", "LogChannelId", "ChannelToDeleteMessages", "OffTopicOnlyRoleID", "DiscordSymbolsLimit", "DocCacheTimeToLive"] },
    { title: "AI Models", keys: ["FirstModel", "SecondModel"] },
    { title: "Moderation, Bans & Reputation", keys: ["BanPointsThreshold", "OFFTOPICForgivenessHours", "SPAMForgivenessHours", "ABUSEForgivenessHours", "OFFTOPICViolationPoints", "SPAMViolationPoints", "ABUSEViolationPoints", "HalfTimeViolationPointsReduction", "ViolationReductionTimeDivisor", "MaxReputation", "MinReputation", "ReputationReductionReturnDivisor"] },
    { title: "Filter Tags", keys: ["NoLoreFilter", "OFFTOPICFilter", "SPAMFilter", "ABUSEFilter"] },
    { title: "Command Names", keys: ["CommandHelp", "CommandAsk", "CommandSpeak", "CommandAllowChannelNew", "CommandDisallowChannelNew", "CommandBanUser", "CommandUnbanUser", "CommandPardonUser", "CommandFilterToggle", "CommandDevChannelToggle", "CommandReloadLore", "CommandGetUserReputation", "CommandGetUserBanCount", "CommandGetUserBanDuration", "CommandSuperUserToggle", "CommandSendGetRoleMessage"] },
    { title: "System Prompts", keys: ["FilterPrompt", "TNCBotPrompt", "TNCBotPromptDevServer"], large: true }
];

function esc(s) {
    return String(s ?? "").replace(/[&<>"']/g, m => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[m]));
}

function showToast(msg, isError = false) {
    const el = document.getElementById("liveToast");
    el.classList.remove("text-bg-success", "text-bg-danger");
    el.classList.add(isError ? "text-bg-danger" : "text-bg-success");
    document.getElementById("toastBody").textContent = msg;
    bootstrap.Toast.getOrCreateInstance(el, { delay: 3200 }).show();
}

async function init() {
    try {
        const res = await fetch("/api/me");
        if (!res.ok) {
            document.getElementById("LoginView").classList.remove("d-none");
            return;
        }
        const data = await res.json();
        document.getElementById("userName").textContent = data.user.username;
        document.getElementById("userAvatar").src = data.user.avatar_url;
        document.getElementById("LoginView").classList.add("d-none");
        document.getElementById("AppView").classList.remove("d-none");

        await loadConfig();
        await loadBotStatus();
        await loadLogs();

        setInterval(() => {
            if (!document.getElementById("tab-logs").classList.contains("d-none")) loadLogs();
        }, 3000);
        setInterval(loadBotStatus, 5000);
    } catch (e) {
        document.getElementById("LoginView").classList.remove("d-none");
    }
}

function switchTab(name, btn) {
    document.querySelectorAll(".tab-pane-custom").forEach(el => el.classList.add("d-none"));
    document.querySelectorAll(".navbar .nav-link").forEach(el => el.classList.remove("active"));
    document.getElementById("tab-" + name).classList.remove("d-none");
    if (btn) btn.classList.add("active");

    if (name === "logs") loadLogs();
    if (name === "users") loadUsers();
    if (name === "channels") loadChannels();
    if (name === "alldb") loadAllTables();
}

async function logout() {
    await fetch("/auth/logout", { method: "POST" });
    location.reload();
}

async function loadBotStatus() {
    const res = await fetch("/api/bot/status");
    if (!res.ok) return;
    const st = await res.json();
    document.getElementById("botPowerBar").classList.remove("d-none");
    const badge = document.getElementById("botStatusBadge");
    badge.textContent = st.running ? "ONLINE" : "OFFLINE";
    badge.className = "badge " + (st.running ? "text-bg-success" : "text-bg-danger");
    document.getElementById("botUptime").textContent = st.running ? `${st.uptime_sec}s` : "";
}

async function botPower(action) {
    const res = await fetch("/api/bot/" + action, { method: "POST" });
    const data = await res.json().catch(() => ({}));
    if (!res.ok) return showToast(data.error || "Command failed", true);
    showToast("Executed: " + action.toUpperCase());
    loadBotStatus();
}

async function loadConfig() {
    const res = await fetch("/api/config");
    if (!res.ok) return;
    rawConfig = await res.json();
    const container = document.getElementById("configContainer");
    container.innerHTML = "";

    const used = new Set();
    for (const g of FIELD_GROUPS) {
        const keys = g.keys.filter(k => k in rawConfig);
        if (!keys.length) continue;
        keys.forEach(k => used.add(k));
        container.appendChild(buildGroupCard(g.title, keys, g.large));
    }
    const extra = Object.keys(rawConfig).filter(k => !used.has(k));
    if (extra.length) container.appendChild(buildGroupCard("Other Settings", extra, false));
}

function buildGroupCard(title, keys, large) {
    const card = document.createElement("div");
    card.className = "card border-secondary";
    card.innerHTML = `<div class="card-header fw-semibold">${esc(title)}</div>`;
    const body = document.createElement("div");
    body.className = large ? "card-body d-flex flex-column gap-3" : "card-body row g-3";

    for (const k of keys) {
        const val = rawConfig[k];
        const type = typeof val;
        const col = document.createElement("div");
        col.className = large ? "w-100" : "col-12 col-md-6 col-lg-4";

        const label = document.createElement("label");
        label.className = "form-label small text-secondary mb-1";
        label.textContent = k;
        col.appendChild(label);

        if (large) {
            const ta = document.createElement("textarea");
            ta.className = "form-control prompt-area";
            ta.dataset.key = k;
            ta.dataset.type = type;
            ta.value = val ?? "";
            col.appendChild(ta);
        } else {
            const inp = document.createElement("input");
            inp.className = "form-control form-control-sm";
            inp.dataset.key = k;
            inp.dataset.type = type;
            if (type === "number") { inp.type = "number"; inp.step = "any"; }
            inp.value = val ?? "";
            col.appendChild(inp);
        }
        body.appendChild(col);
    }

    card.appendChild(body);
    return card;
}

async function saveConfig() {
    const updated = { ...rawConfig };
    document.querySelectorAll("[data-key]").forEach(el => {
        const k = el.dataset.key;
        updated[k] = el.dataset.type === "number" ? Number(el.value) : el.value;
    });

    const res = await fetch("/api/config", {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(updated)
    });
    const data = await res.json().catch(() => ({}));
    if (!res.ok) return showToast(data.error || "Failed to save", true);
    rawConfig = updated;
    showToast("Saved: " + (data.reloaded || ["config.json"]).join(", "));
}

async function reloadLore() {
    const res = await fetch("/api/bot/reload-lore", { method: "POST" });
    const data = await res.json().catch(() => ({}));
    if (!res.ok) return showToast(data.error || "Error", true);
    showToast("Lore cache reloaded");
}

async function syncCommands() {
    const res = await fetch("/api/bot/sync-commands", { method: "POST" });
    const data = await res.json().catch(() => ({}));
    if (!res.ok) return showToast(data.error || "Error", true);
    showToast("Slash commands synced");
}

async function loadLogs() {
    const count = document.getElementById("logLinesCount").value;
    const res = await fetch(`/api/logs?lines=${count}`);
    if (!res.ok) return;
    const data = await res.json();
    logLines = data.lines || [];
    document.getElementById("logFileMeta").textContent =
        `${data.file || ""} (${((data.size || 0) / 1024).toFixed(1)} KB)`;
    renderLogs();
}

function renderLogs() {
    const q = document.getElementById("logFilter").value.toLowerCase();
    const box = document.getElementById("logsBox");
    const filtered = q ? logLines.filter(l => l.toLowerCase().includes(q)) : logLines;
    box.textContent = filtered.length ? filtered.join("\n") : "Logs are empty or no matches found.";
    if (document.getElementById("autoScroll").checked) {
        box.scrollTop = box.scrollHeight;
    }
}

async function loadUsers() {
    const res = await fetch("/api/db/users");
    if (!res.ok) return;
    cachedUsers = await res.json();
    renderUsers();
}

function renderUsers() {
    const q = document.getElementById("userSearch").value.trim();
    const list = q ? cachedUsers.filter(u => String(u.UserId || "").includes(q)) : cachedUsers;
    document.getElementById("usersBody").innerHTML = list.map(u => `
    <tr>
      <td><code>${esc(u.UserId)}</code></td>
      <td>${u.IsBanned ? '<span class="badge text-bg-danger">BANNED</span>' : '<span class="badge text-bg-success">ACTIVE</span>'}</td>
      <td>
        ${u.IsAdmin ? '<span class="badge text-bg-primary">Admin</span>' : ''}
        ${u.IsSuperUser ? '<span class="badge text-bg-info">SuperUser</span>' : ''}
      </td>
      <td>
        <div class="input-group input-group-sm" style="width: 120px;">
          <input type="number" class="form-control" id="rep-${esc(u.UserId)}" value="${u.Reputation ?? 0}" />
          <button class="btn btn-outline-secondary" onclick="userAct('${esc(u.UserId)}','set_rep')">OK</button>
        </div>
      </td>
      <td>${u.BanCount ?? 0}</td>
      <td>
        <div class="btn-group btn-group-sm">
          ${u.IsBanned
        ? `<button class="btn btn-outline-success" onclick="userAct('${esc(u.UserId)}','unban')">Unban</button>`
        : `<button class="btn btn-outline-danger" onclick="banPrompt('${esc(u.UserId)}')">Ban</button>`}
          <button class="btn btn-outline-info" onclick="userAct('${esc(u.UserId)}','superuser')">SuperUser</button>
          <button class="btn btn-outline-warning" onclick="userAct('${esc(u.UserId)}','pardon')">Pardon</button>
        </div>
      </td>
    </tr>
  `).join("");
}

function banPrompt(userId) {
    const h = prompt("Ban duration in hours? (0 = permanent)", "24");
    if (h === null) return;
    userAct(userId, "ban", Number(h) || 0);
}

async function userAct(userId, action, hours = 0) {
    const repEl = document.getElementById("rep-" + userId);
    const res = await fetch("/api/db/users/action", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ user_id: userId, action, hours, reputation: repEl ? Number(repEl.value) : 0 })
    });
    const data = await res.json().catch(() => ({}));
    if (!res.ok) return showToast(data.error || "Action endpoint not configured", true);
    showToast("Done: " + action);
    loadUsers();
}

async function loadChannels() {
    const res = await fetch("/api/db/channels");
    if (!res.ok) return;
    const list = await res.json();
    document.getElementById("channelsBody").innerHTML = list.map(c => `
    <tr>
      <td><code>${esc(c.ChannelId)}</code></td>
      <td>${c.IsChannelFiltered ? '<span class="badge text-bg-success">ON</span>' : '<span class="badge text-bg-secondary">OFF</span>'}</td>
      <td>${c.IsChannelDev ? '<span class="badge text-bg-info">DEV</span>' : '<span class="badge text-bg-secondary">Public</span>'}</td>
      <td>
        <div class="btn-group btn-group-sm">
          <button class="btn btn-outline-light" onclick="channelAction('${esc(c.ChannelId)}','toggle_filter')">Filter</button>
          <button class="btn btn-outline-info" onclick="channelAction('${esc(c.ChannelId)}','toggle_dev')">Dev</button>
          <button class="btn btn-outline-danger" onclick="channelAction('${esc(c.ChannelId)}','delete')">Delete</button>
        </div>
      </td>
    </tr>
  `).join("");
}

async function channelAction(channelId, action) {
    if (!channelId) return;
    const res = await fetch("/api/db/channels", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ channel_id: channelId.trim(), action })
    });
    const data = await res.json().catch(() => ({}));
    if (!res.ok) return showToast(data.error || "Channel endpoint not configured", true);
    document.getElementById("newChannelId").value = "";
    showToast("Channel updated");
    loadChannels();
}

async function loadAllTables() {
    const res = await fetch("/api/db/tables");
    if (!res.ok) {
        document.getElementById("dbTablesBar").innerHTML = '<span class="text-secondary small">Endpoint /api/db/tables is not added to server.go yet</span>';
        return;
    }
    const tables = await res.json();
    document.getElementById("dbTablesBar").innerHTML = tables.map(t =>
        `<button class="btn btn-sm ${t.name === currentTable ? "btn-primary" : "btn-outline-secondary"}" onclick="selectTable('${esc(t.name)}')">${esc(t.name)} <span class="badge text-bg-dark ms-1">${t.count}</span></button>`
    ).join("");
    if (!currentTable && tables.length) selectTable(tables[0].name);
    else if (currentTable) loadTableRows();
}

function selectTable(name) {
    currentTable = name;
    dbOffset = 0;
    loadAllTables();
}

function changeDbPage(dir) {
    const next = dbOffset + dir * dbLimit;
    if (next < 0 || next >= dbTotal) return;
    dbOffset = next;
    loadTableRows();
}

async function loadTableRows() {
    if (!currentTable) return;
    const res = await fetch(`/api/db/table/${encodeURIComponent(currentTable)}?limit=${dbLimit}&offset=${dbOffset}`);
    if (!res.ok) return;
    const data = await res.json();
    dbTotal = data.total || 0;

    document.getElementById("allDbHead").innerHTML =
        "<tr>" + (data.columns || []).map(c => `<th>${esc(c)}</th>`).join("") + "</tr>";

    document.getElementById("allDbBody").innerHTML =
        (data.rows || []).map(row =>
            "<tr>" + row.map(cell => `<td><code>${esc(cell === null ? "NULL" : cell)}</code></td>`).join("") + "</tr>"
        ).join("");

    const end = Math.min(dbOffset + dbLimit, dbTotal);
    document.getElementById("allDbPageInfo").textContent =
        `Table: ${data.table} | ${dbTotal ? dbOffset + 1 : 0}–${end} of ${dbTotal}`;
}

init();