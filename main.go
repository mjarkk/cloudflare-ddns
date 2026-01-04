package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	log.SetFlags(log.LstdFlags)
	log.Println("Starting Cloudflare DDNS updater...")

	// Load configuration
	config, err := LoadConfig()
	if err != nil {
		log.Fatalf("Configuration error: %v", err)
	}

	log.Printf("Configuration loaded:")
	log.Printf("  Domains: %v", config.Domains)
	log.Printf("  Check interval: %v", config.CheckInterval)
	log.Printf("  Zone ID: %s", config.CloudflareZoneID)

	// Create Cloudflare client
	cfClient, err := NewCloudflareClient(config)
	if err != nil {
		log.Fatalf("Failed to create Cloudflare client: %v", err)
	}

	// Setup graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Println("\nReceived shutdown signal, stopping...")
		cancel()
	}()

	// Track last known IP to avoid unnecessary logging
	var lastIP string

	// Main update loop
	ticker := time.NewTicker(config.CheckInterval)
	defer ticker.Stop()

	// Run immediately on startup
	if err := checkAndUpdate(ctx, cfClient, config.Domains, &lastIP); err != nil {
		log.Printf("Error during update: %v", err)
	}

	// Then run on interval
	for {
		select {
		case <-ctx.Done():
			log.Println("Shutdown complete")
			return
		case <-ticker.C:
			if err := checkAndUpdate(ctx, cfClient, config.Domains, &lastIP); err != nil {
				log.Printf("Error during update: %v", err)
			}
		}
	}
}

func checkAndUpdate(ctx context.Context, cfClient *CloudflareClient, domains []string, lastIP *string) error {
	// Get current public IP
	currentIP, err := GetCurrentIP()
	if err != nil {
		return err
	}

	// Only log if IP has changed or this is the first check
	if currentIP != *lastIP {
		if *lastIP == "" {
			log.Printf("Current IP: %s", currentIP)
		} else {
			log.Printf("IP changed: %s -> %s", *lastIP, currentIP)
		}
		*lastIP = currentIP
	}

	// Update domains if needed
	return cfClient.UpdateDomainsIfNeeded(ctx, domains, currentIP)
}
