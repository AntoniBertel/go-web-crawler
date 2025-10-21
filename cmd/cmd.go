package cmd

import (
	"log/slog"

	"go-web-crawler/crawler"

	"github.com/spf13/cobra"
	// kubectl
	"github.com/spf13/viper"
)

var cmd = &cobra.Command{
	Use: "go-web-crawler",
	Run: func(cmd *cobra.Command, args []string) {
		slog.Info("Loading configuration")
		config, err := GetConfig()
		if err != nil {
			slog.Error("Failed to load config", "error", err)
			return
		}

		slog.Info("Initializing crawler", "start_url", config.StartURL, "max_depth", config.MaxURLDepth, "max_pages", config.MaxPagesToCrawl)

		crawlerConfig := crawler.CrawlerConfig{
			StartURL:                     config.StartURL,
			MaxDepth:                     config.MaxURLDepth,
			MaxPagesToCrawl:              config.MaxPagesToCrawl,
			MaxURLsFetchingConcurrency:   config.MaxURLsFetchingConcurrency,
			PauseBetweenFetchingRequests: config.PauseBetweenFetchingRequests,
			RespectRobotsTxt:             config.RespectRobotsTxt,
			UseSitemapFiles:              config.ReadSitemapFiles,
			MaxHTTPClientTimeout:         config.MaxHTTPClientTimeout,
			MaxHTTPClientRetries:         config.MaxHTTPClientRetries,
		}

		crawler := crawler.NewCrawler(crawlerConfig)

		slog.Info("Starting production web crawling")
		if err := crawler.StartCrawling(); err != nil {
			slog.Error("Crawling failed", "error", err)
			return
		}
		slog.Info("Web crawling completed successfully")
	},
}

func Execute() {
	if err := cmd.Execute(); err != nil {
		slog.Error("Command execution failed", "error", err)
	}
}

func init() {
	cobra.OnInitialize(initConfig)
}

func initConfig() {
	slog.Info("Initializing configuration")
	viper.AddConfigPath(".")
	viper.SetConfigType("yaml")
	viper.SetConfigName("config")
	if err := viper.ReadInConfig(); err != nil {
		slog.Warn("Failed to read config file", "error", err)
	}
}
