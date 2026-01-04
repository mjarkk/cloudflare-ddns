package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/spf13/pflag"
)

type Config struct {
	CloudflareZoneID   string
	Domains            []string
	CheckInterval      time.Duration
	CloudflareAPIToken string // For API token authentication
}

func LoadConfig() (*Config, error) {
	// Load .env file if it exists (optional)
	_ = godotenv.Load()

	config := &Config{}

	// Define command-line flags
	apiToken := pflag.StringP("api-token", "t", "", "Cloudflare API Token")
	zoneID := pflag.StringP("zone-id", "z", "", "Cloudflare Zone ID")
	domains := pflag.StringP("domains", "d", "", "Comma-separated list of domains to update")
	interval := pflag.DurationP("interval", "i", 5*time.Minute, "Check interval (e.g., 5m, 1h)")

	pflag.Parse()

	// Priority: command-line flags > environment variables
	config.CloudflareAPIToken = getConfigValue(*apiToken, "CLOUDFLARE_API_TOKEN")
	config.CloudflareZoneID = getConfigValue(*zoneID, "CLOUDFLARE_ZONE_ID")

	domainsStr := getConfigValue(*domains, "CLOUDFLARE_DOMAINS")
	if domainsStr == "" {
		return nil, fmt.Errorf("domains must be specified via --domains/-d flag or CLOUDFLARE_DOMAINS env var")
	}
	config.Domains = strings.Split(domainsStr, ",")
	for i := range config.Domains {
		config.Domains[i] = strings.TrimSpace(config.Domains[i])
	}

	if *interval > 0 {
		config.CheckInterval = *interval
	} else {
		// Try to parse from env var if flag not set
		intervalStr := os.Getenv("CHECK_INTERVAL")
		if intervalStr != "" {
			parsedInterval, err := time.ParseDuration(intervalStr)
			if err != nil {
				return nil, fmt.Errorf("invalid CHECK_INTERVAL: %w", err)
			}
			config.CheckInterval = parsedInterval
		} else {
			config.CheckInterval = 5 * time.Minute
		}
	}

	// Validate authentication
	if config.CloudflareAPIToken == "" {
		return nil, fmt.Errorf("API token must be provided via --api-token/-t flag or CLOUDFLARE_API_TOKEN env var")
	}

	if config.CloudflareZoneID == "" {
		return nil, fmt.Errorf("zone ID must be specified via --zone-id/-z flag or CLOUDFLARE_ZONE_ID env var")
	}

	return config, nil
}

func getConfigValue(flagValue, envKey string) string {
	if flagValue != "" {
		return flagValue
	}
	return os.Getenv(envKey)
}
