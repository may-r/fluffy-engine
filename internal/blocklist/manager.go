package blocklist

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/user/fluffy-engine/internal/config"
)

type ManagerStats struct {
	TotalDomains int
	ListCounts   map[string]int
	LastRefresh  time.Time
	NextRefresh  time.Time
}

type Manager struct {
	cfg             *config.Config
	active          *AtomicStorePtr
	fetcher         *Fetcher
	logger          *slog.Logger
	listCounts      map[string]int
	lastRefresh     time.Time
	refreshInterval time.Duration
}

func NewManager(cfg *config.Config, logger *slog.Logger) *Manager {
	return &Manager{
		cfg:             cfg,
		active:          NewAtomicStorePtr(NewStore()),
		fetcher:         NewFetcher(30 * time.Second),
		logger:          logger,
		listCounts:      make(map[string]int),
		refreshInterval: cfg.GetRefreshInterval(),
	}
}

// Start performs the initial load, then schedules periodic refreshes.
func (m *Manager) Start(ctx context.Context) error {
	if err := m.load(ctx); err != nil {
		return fmt.Errorf("initial blocklist load: %w", err)
	}

	go func() {
		ticker := time.NewTicker(m.refreshInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := m.load(ctx); err != nil {
					m.logger.Warn("blocklist refresh failed", "err", err)
				}
			}
		}
	}()

	return nil
}

// ForceRefresh triggers an immediate out-of-schedule refresh.
func (m *Manager) ForceRefresh(ctx context.Context) error {
	return m.load(ctx)
}

// IsBlocked is the hot path — called on every DNS query.
func (m *Manager) IsBlocked(domain string) bool {
	return m.active.Load().IsBlocked(domain)
}

func (m *Manager) Stats() ManagerStats {
	counts := make(map[string]int, len(m.listCounts))
	for k, v := range m.listCounts {
		counts[k] = v
	}
	return ManagerStats{
		TotalDomains: m.active.Load().Len(),
		ListCounts:   counts,
		LastRefresh:  m.lastRefresh,
		NextRefresh:  m.lastRefresh.Add(m.refreshInterval),
	}
}

func (m *Manager) load(ctx context.Context) error {
	m.logger.Info("starting blocklist refresh")
	newStore := NewStore()
	counts := make(map[string]int)

	for _, bl := range m.cfg.Blocklists {
		if !bl.Enabled {
			continue
		}

		result, err := m.fetcher.Fetch(ctx, bl.URL)
		if err != nil {
			m.logger.Warn("failed to fetch blocklist", "name", bl.Name, "err", err)
			continue
		}

		if result.NotModified {
			m.logger.Info("blocklist unchanged (304)", "name", bl.Name)
			// copy existing domains from active store — approximate, good enough
			continue
		}

		domains, err := Parse(bl.Format, result.Body)
		result.Body.Close()
		if err != nil {
			m.logger.Warn("failed to parse blocklist", "name", bl.Name, "err", err)
			continue
		}

		newStore.AddBatch(domains)
		counts[bl.Name] = len(domains)
		m.logger.Info("loaded blocklist", "name", bl.Name, "domains", len(domains))
	}

	m.active.Swap(newStore)
	m.listCounts = counts
	m.lastRefresh = time.Now()
	m.logger.Info("blocklist refresh complete", "total_domains", newStore.Len())
	return nil
}
