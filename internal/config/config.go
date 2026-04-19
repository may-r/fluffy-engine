package config

import (
	"fmt"
	"os"
	"time"

	"github.com/BurntSushi/toml"
)

type Config struct {
	Listen    string      `toml:"listen"`
	Upstreams []string    `toml:"upstreams"`
	BlockMode string      `toml:"block_mode"`
	Blocklists []Blocklist `toml:"blocklist"`
	Cache     CacheConfig  `toml:"cache"`
	Metrics   MetricsConfig `toml:"metrics"`
	Log       LogConfig    `toml:"log"`

	RefreshInterval duration `toml:"refresh_interval"`
}

type Blocklist struct {
	Name    string `toml:"name"`
	URL     string `toml:"url"`
	Format  string `toml:"format"`
	Enabled bool   `toml:"enabled"`
}

type CacheConfig struct {
	Size int      `toml:"size"`
	TTL  duration `toml:"ttl"`
}

type MetricsConfig struct {
	Enabled bool   `toml:"enabled"`
	Listen  string `toml:"listen"`
}

type LogConfig struct {
	Level  string `toml:"level"`
	Format string `toml:"format"`
}

// duration wraps time.Duration for TOML unmarshalling from strings like "5m".
type duration struct {
	time.Duration
}

func (d *duration) UnmarshalText(text []byte) error {
	var err error
	d.Duration, err = time.ParseDuration(string(text))
	return err
}

func Default() *Config {
	return &Config{
		Listen:    ":53",
		Upstreams: []string{"1.1.1.1:53", "8.8.8.8:53", "9.9.9.9:53"},
		BlockMode: "nxdomain",
		Cache: CacheConfig{
			Size: 10000,
			TTL:  duration{5 * time.Minute},
		},
		Metrics: MetricsConfig{
			Enabled: true,
			Listen:  ":9153",
		},
		Log: LogConfig{
			Level:  "info",
			Format: "text",
		},
		RefreshInterval: duration{24 * time.Hour},
		Blocklists: []Blocklist{
			{
				Name:    "StevenBlack-Unified",
				URL:     "https://raw.githubusercontent.com/StevenBlack/hosts/master/hosts",
				Format:  "hosts",
				Enabled: true,
			},
			{
				Name:    "AdGuard-Base",
				URL:     "https://adguardteam.github.io/AdGuardSDNSFilter/Filters/filter.txt",
				Format:  "adblock",
				Enabled: true,
			},
			{
				Name:    "OISD-Basic",
				URL:     "https://basic.oisd.nl/domainswild",
				Format:  "domains",
				Enabled: true,
			},
			{
				Name:    "hagezi-Pro",
				URL:     "https://raw.githubusercontent.com/hagezi/dns-blocklists/main/domains/pro.txt",
				Format:  "domains",
				Enabled: true,
			},
		},
	}
}

func Load(path string) (*Config, error) {
	cfg := Default()

	if path == "" {
		candidates := []string{"./fluffy-engine.toml", "/etc/fluffy-engine/fluffy-engine.toml"}
		for _, p := range candidates {
			if _, err := os.Stat(p); err == nil {
				path = p
				break
			}
		}
	}

	if path != "" {
		if _, err := toml.DecodeFile(path, cfg); err != nil {
			return nil, fmt.Errorf("loading config %s: %w", path, err)
		}
	}

	if err := validate(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

func validate(cfg *Config) error {
	if cfg.Listen == "" {
		return fmt.Errorf("listen address must not be empty")
	}
	if len(cfg.Upstreams) == 0 {
		return fmt.Errorf("at least one upstream DNS server is required")
	}
	if cfg.BlockMode != "nxdomain" && cfg.BlockMode != "null" {
		return fmt.Errorf("block_mode must be 'nxdomain' or 'null', got %q", cfg.BlockMode)
	}
	return nil
}

func (c *Config) CacheTTL() time.Duration {
	return c.Cache.TTL.Duration
}

func (c *Config) GetRefreshInterval() time.Duration {
	if c.RefreshInterval.Duration == 0 {
		return 24 * time.Hour
	}
	return c.RefreshInterval.Duration
}
