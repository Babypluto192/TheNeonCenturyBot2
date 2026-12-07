package config

import (
	"log"
	"sync"
	"time"
)

var (
	docMu        sync.RWMutex
	cachedDoc    string
	lastCachedAt time.Time
)

func GetCachedDocument() (string, error) {
	ttl := time.Duration(Get().DocCacheTimeToLive) * time.Minute

	docMu.RLock()
	if cachedDoc != "" && time.Since(lastCachedAt) < ttl {
		doc := cachedDoc
		docMu.RUnlock()
		return doc, nil
	}
	docMu.RUnlock()

	docMu.Lock()
	defer docMu.Unlock()

	if cachedDoc != "" && time.Since(lastCachedAt) < ttl {
		return cachedDoc, nil
	}

	log.Print("Loading document into cache...")
	doc, err := LoadDocument()
	if err != nil {
		return "", err
	}
	cachedDoc = doc
	lastCachedAt = time.Now()
	log.Print("Finished loading document")
	return cachedDoc, nil
}

func ResetDocumentCache() {
	docMu.Lock()
	cachedDoc = ""
	lastCachedAt = time.Time{}
	docMu.Unlock()
}
