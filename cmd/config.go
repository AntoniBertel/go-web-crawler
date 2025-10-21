package cmd

import (
	"log/slog"

	"github.com/spf13/viper"
)

type Config struct {
	StartURL                     string `mapstructure:"start_url"`
	MaxURLDepth                  int    `mapstructure:"max_url_depth"`
	MaxPagesToCrawl              int    `mapstructure:"max_pages_to_crawl"`
	MaxURLsFetchingConcurrency   int    `mapstructure:"max_urls_fetching_concurrency"`
	PauseBetweenFetchingRequests string `mapstructure:"pause_between_fetching_requests"`
	RespectRobotsTxt             bool   `mapstructure:"respect_robots_txt"`
	ReadSitemapFiles             bool   `mapstructure:"read_sitemap_files"`
	MaxHTTPClientTimeout         string `mapstructure:"max_http_client_timeout"`
	MaxHTTPClientRetries         int    `mapstructure:"max_http_client_retries"`
}

func GetConfig() (*Config, error) {
	slog.Info("Unmarshaling configuration from viper")
	var config Config
	err := viper.Unmarshal(&config)
	if err != nil {
		slog.Error("Failed to unmarshal config", "error", err)
		return nil, err
	}
	slog.Info("Configuration loaded successfully", "config", config)
	return &config, nil
}
