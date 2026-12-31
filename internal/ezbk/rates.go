/*
Copyright © 2025-2026 Artur Taranchiev <artur.taranchiev@gmail.com>
SPDX-License-Identifier: Apache-2.0
*/
package ezbk

import (
	"fmt"
	"time"

	"go.uber.org/zap"

	"ezbk-tui/internal/domain"
)

// loadCachedRates fills empty in-memory rates from the disk cache and marks
// them stale. It reports whether usable rates are available afterwards.
func (a *Api) loadCachedRates() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.rates.IsEmpty() {
		return true
	}
	cached, err := a.ratesCache.load()
	if err != nil {
		zap.L().Warn("ignoring exchange rate cache", zap.Error(err))
		return false
	}
	if cached.IsEmpty() {
		return false
	}
	a.rates = cached
	a.ratesStale = true
	return true
}

// UpdateExchangeRates loads the server's latest exchange rates and caches
// them on disk. On failure the in-memory (or, if empty, the disk-cached) rates
// are used, RatesStale reports true, and the error is still returned.
func (a *Api) UpdateExchangeRates() error {
	var res latestExchangeRates
	if err := a.client.get("exchange_rates/latest.json", nil, &res); err != nil {
		usable := a.loadCachedRates()
		a.mu.Lock()
		a.ratesFailed = true
		if usable {
			a.ratesStale = true
		}
		a.mu.Unlock()
		return fmt.Errorf("failed to load exchange rates: %w", err)
	}
	raw := make(map[string]string, len(res.ExchangeRates))
	for _, r := range res.ExchangeRates {
		raw[r.Currency] = r.Rate
	}
	rates, err := domain.NewExchangeRates(res.BaseCurrency, time.Unix(res.UpdateTime, 0), raw)
	if err != nil {
		zap.L().Warn("some exchange rates were skipped", zap.Error(err))
	}
	a.mu.Lock()
	a.rates = rates
	a.ratesStale = false
	a.ratesFailed = false
	a.mu.Unlock()
	if err := a.ratesCache.save(res.BaseCurrency, time.Unix(res.UpdateTime, 0), raw); err != nil {
		zap.L().Warn("failed to cache exchange rates", zap.Error(err))
	}
	return nil
}

// RatesFailed reports whether the last rates refresh failed (cached or not).
func (a *Api) RatesFailed() bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.ratesFailed
}

// RatesStale reports whether the current rates come from the cache because
// the last refresh failed, and the time the rates were last updated.
func (a *Api) RatesStale() (time.Time, bool) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.rates.Updated, a.ratesStale && !a.rates.IsEmpty()
}

// ExchangeRates returns the cached exchange rates (empty if never loaded).
func (a *Api) ExchangeRates() domain.ExchangeRates {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.rates
}
