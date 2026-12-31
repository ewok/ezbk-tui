/*
Copyright © 2025-2026 Artur Taranchiev <artur.taranchiev@gmail.com>
SPDX-License-Identifier: Apache-2.0
*/
package ezbk

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"ezbk-tui/internal/domain"
)

// rateCache persists the last successfully fetched exchange rates so they can
// be used when the server cannot reach its rate provider. The file is keyed by
// API URL so rates of different servers never mix.
type rateCache struct {
	path string
}

type rateCacheFile struct {
	Base      string            `json:"base"`
	Updated   int64             `json:"updated"`
	FetchedAt int64             `json:"fetchedAt"`
	Rates     map[string]string `json:"rates"`
}

// newRateCache returns a cache for the API URL. An empty dir selects
// os.UserCacheDir()/ezbk-tui. It returns nil when no directory is available,
// which disables disk caching.
func newRateCache(dir, apiUrl string) *rateCache {
	if dir == "" {
		base, err := os.UserCacheDir()
		if err != nil {
			return nil
		}
		dir = filepath.Join(base, "ezbk-tui")
	}
	sum := sha256.Sum256([]byte(apiUrl))
	return &rateCache{path: filepath.Join(dir, "rates-"+hex.EncodeToString(sum[:6])+".json")}
}

// save writes the rates atomically with owner-only permissions.
func (c *rateCache) save(base string, updated time.Time, raw map[string]string) error {
	if c == nil {
		return nil
	}
	data, err := json.Marshal(rateCacheFile{
		Base:      base,
		Updated:   updated.Unix(),
		FetchedAt: time.Now().Unix(),
		Rates:     raw,
	})
	if err != nil {
		return fmt.Errorf("failed to encode rate cache: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(c.path), 0o700); err != nil {
		return fmt.Errorf("failed to create rate cache dir: %w", err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(c.path), "rates-*.tmp")
	if err != nil {
		return fmt.Errorf("failed to create rate cache file: %w", err)
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("failed to write rate cache: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("failed to close rate cache: %w", err)
	}
	if err := os.Chmod(tmp.Name(), 0o600); err != nil {
		return fmt.Errorf("failed to chmod rate cache: %w", err)
	}
	if err := os.Rename(tmp.Name(), c.path); err != nil {
		return fmt.Errorf("failed to store rate cache: %w", err)
	}
	return nil
}

// load reads the cached rates. A missing file returns an empty result and
// no error.
func (c *rateCache) load() (domain.ExchangeRates, error) {
	if c == nil {
		return domain.ExchangeRates{}, nil
	}
	data, err := os.ReadFile(c.path)
	if errors.Is(err, os.ErrNotExist) {
		return domain.ExchangeRates{}, nil
	}
	if err != nil {
		return domain.ExchangeRates{}, fmt.Errorf("failed to read rate cache: %w", err)
	}
	var f rateCacheFile
	if err := json.Unmarshal(data, &f); err != nil {
		return domain.ExchangeRates{}, fmt.Errorf("corrupt rate cache: %w", err)
	}
	rates, _ := domain.NewExchangeRates(f.Base, time.Unix(f.Updated, 0), f.Rates)
	return rates, nil
}
