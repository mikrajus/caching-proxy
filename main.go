package handlers

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

type cacheEntry struct {
	body      []byte
	expiresAt time.Time
}

type CacheProxy struct {
	mu      sync.RWMutex
	entries map[string]cacheEntry
	ttl     time.Duration
	client  *http.Client
}

func NewCacheProxy(ttl time.Duration) *CacheProxy {
	return &CacheProxy{
		entries: make(map[string]cacheEntry),
		ttl:     ttl,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func buatKunciCache(targetURL string) string {
	sum := sha256.Sum256([]byte(targetURL))
	return hex.EncodeToString(sum[:])
}

func (p *CacheProxy) AmbilDenganCache(targetURL string) (body []byte, cacheStatus string, err error) {
	key := buatKunciCache(targetURL)

	// 1. Cek apakah data sudah ada dan belum kedaluwarsa (HIT)
	p.mu.RLock()
	item, found := p.entries[key]
	p.mu.RUnlock()

	if found && time.Now().Before(item.expiresAt) {
		return item.body, "HIT", nil
	}

	// 2. Jika belum ada atau sudah expired, ambil ke server tujuan (MISS)
	resp, err := p.client.Get(targetURL)
	if err != nil {
		return nil, "MISS", fmt.Errorf("gagal mengambil URL tujuan: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "MISS", fmt.Errorf("gagal membaca respons server: %w", err)
	}

	// 3. Simpan respons ke cache dengan batas waktu TTL
	p.mu.Lock()
	p.entries[key] = cacheEntry{
		body:      data,
		expiresAt: time.Now().Add(p.ttl),
	}
	p.mu.Unlock()

	return data, "MISS", nil
}