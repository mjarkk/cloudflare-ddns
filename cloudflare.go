package main

import (
	"context"
	"fmt"
	"log"

	"github.com/cloudflare/cloudflare-go"
)

type CloudflareClient struct {
	api    *cloudflare.API
	zoneID string
}

// NewCloudflareClient creates a new Cloudflare API client
func NewCloudflareClient(config *Config) (*CloudflareClient, error) {
	var api *cloudflare.API
	var err error

	api, err = cloudflare.NewWithAPIToken(config.CloudflareAPIToken)

	if err != nil {
		return nil, fmt.Errorf("failed to create Cloudflare client: %w", err)
	}

	return &CloudflareClient{
		api:    api,
		zoneID: config.CloudflareZoneID,
	}, nil
}

// GetDNSRecordIP retrieves the current IP address for a DNS record
func (c *CloudflareClient) GetDNSRecordIP(ctx context.Context, domain string) (string, string, error) {
	// List DNS records for the domain
	records, _, err := c.api.ListDNSRecords(ctx, cloudflare.ZoneIdentifier(c.zoneID), cloudflare.ListDNSRecordsParams{
		Name: domain,
		Type: "A",
	})

	if err != nil {
		return "", "", fmt.Errorf("failed to list DNS records: %w", err)
	}

	if len(records) == 0 {
		return "", "", fmt.Errorf("no A record found for %s", domain)
	}

	// Return the first A record found
	return records[0].Content, records[0].ID, nil
}

// UpdateDNSRecord updates the DNS record with a new IP address
func (c *CloudflareClient) UpdateDNSRecord(ctx context.Context, domain, recordID, newIP string) error {
	// Get the existing record to preserve settings
	record, err := c.api.GetDNSRecord(ctx, cloudflare.ZoneIdentifier(c.zoneID), recordID)
	if err != nil {
		return fmt.Errorf("failed to get DNS record: %w", err)
	}

	// Update only the content (IP address)
	record.Content = newIP

	var comment *string
	if record.Comment != "" {
		comment = &record.Comment
	}
	_, err = c.api.UpdateDNSRecord(ctx, cloudflare.ZoneIdentifier(c.zoneID), cloudflare.UpdateDNSRecordParams{
		ID:      recordID,
		Type:    record.Type,
		Name:    record.Name,
		Content: newIP,
		TTL:     record.TTL,
		Proxied: record.Proxied,
		Comment: comment,
	})
	if err != nil {
		return fmt.Errorf("failed to update DNS record: %w", err)
	}

	log.Printf("✓ Updated %s: %s -> %s", domain, record.Content, newIP)
	return nil
}

// UpdateDomainsIfNeeded checks and updates DNS records if IP has changed
func (c *CloudflareClient) UpdateDomainsIfNeeded(ctx context.Context, domains []string, currentIP string) error {
	for _, domain := range domains {
		recordIP, recordID, err := c.GetDNSRecordIP(ctx, domain)
		if err != nil {
			log.Printf("✗ Error getting DNS record for %s: %v", domain, err)
			continue
		}

		if recordIP == currentIP {
			log.Printf("→ %s already has correct IP: %s", domain, currentIP)
			continue
		}

		log.Printf("↻ IP changed for %s: %s -> %s", domain, recordIP, currentIP)
		if err := c.UpdateDNSRecord(ctx, domain, recordID, currentIP); err != nil {
			log.Printf("✗ Failed to update %s: %v", domain, err)
			continue
		}
	}

	return nil
}
