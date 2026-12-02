package config

import (
	"log"
	"sync"
	"time"
)

const docCacheTTL = 5 * time.Minute

var (
	docMu        sync.RWMutex
	cachedDoc    string
	lastCachedAt time.Time
)

func GetCachedDocument() (string, error) {
	log.Print("GettingCachedDocument")
	docMu.RLock()
	if cachedDoc != "" && time.Since(lastCachedAt) < docCacheTTL {
		doc := cachedDoc
		docMu.RUnlock()
		return doc, nil
	}

	docMu.RUnlock()
	docMu.Lock()
	defer docMu.Unlock()

	if cachedDoc != "" && time.Since(lastCachedAt) < docCacheTTL {
		return cachedDoc, nil
	}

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
	lastCachedAt = time.Time{}
	docMu.Unlock()
}
