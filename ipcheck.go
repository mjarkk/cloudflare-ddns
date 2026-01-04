package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const ipifyURL = "https://api.ipify.org"

// GetCurrentIP fetches the current public IP address from ipify
func GetCurrentIP() (string, error) {
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Get(ipifyURL)
	if err != nil {
		return "", fmt.Errorf("failed to fetch IP from ipify: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("ipify returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	ip := strings.TrimSpace(string(body))
	if ip == "" {
		return "", fmt.Errorf("received empty IP from ipify")
	}

	return ip, nil
}
