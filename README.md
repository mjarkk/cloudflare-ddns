# Cloudflare DDNS Updater

A application that automatically updates Cloudflare DNS records when your public IP address changes.
Perfect for home servers and dynamic IP setups.

## Features

- Fetches current public IP from api.ipify.org
- Updates multiple Cloudflare DNS A records
- Only updates when IP actually changes (avoids unnecessary API calls)
- Configurable via environment variables or command-line flags
- Supports API Token authentication
- Customizable check interval
- Graceful shutdown handling
- Detailed logging

## Prerequisites

Cloudflare account with:

- API Token
- Zone ID for your domain
- DNS A records already created for the domains you want to update

## Installation

```bash
go install github.com/mjarkk/cloudflare-ddns@latest
```

## Cloudflare Setup

### Getting Your API Token

1. Go to [Cloudflare Dashboard](https://dash.cloudflare.com/profile/api-tokens)
2. Click "Create Token"
3. Add Permission "Zone", "DNS", "Read"
4. Add Permission "Zone", "DNS", "Edit"
5. Add Zone resource "Include", "All zones from an account", "your@account.com"
6. Copy the token

### Getting Your Zone ID

1. Go to your domain in Cloudflare Dashboard
2. Scroll down on the Overview page
3. Find "Zone ID" in the API section on the right sidebar

### Creating DNS Records

Make sure you have A records created for the domains you want to update. You can create them manually in the Cloudflare Dashboard with any initial IP (they will be updated by this tool).

## Configuration

You can configure the application using either environment variables or command-line flags. Flags take precedence over environment variables.

### Environment Variables

```bash
CLOUDFLARE_API_TOKEN=your_api_token_here
CLOUDFLARE_ZONE_ID=your_zone_id_here
CLOUDFLARE_DOMAINS=example.com,sub.example.com,another.example.com

# Optional (defaults to 5m)
CHECK_INTERVAL=5m
```

### Command-Line Flags

```bash
  -t, --api-token string
        Cloudflare API Token
  -z, --zone-id string
        Cloudflare Zone ID
  -d, --domains string
        Comma-separated list of domains to update
  -i, --interval duration
        Check interval (e.g., 5m, 1h) (default 5m0s)
```

## Usage

### Using Environment Variables

```bash
# Copy and edit .env file
cp .env.example .env
# Edit .env with your values
nano .env

# Run the application
./cloudflare-ddns
```

### Using Command-Line Flags

```bash
./cloudflare-ddns \
  --api-token "your_api_token" \
  --zone-id "your_zone_id" \
  --domains "example.com,sub.example.com" \
  --interval 10m
```

### Mixed Configuration

You can also mix environment variables and flags:

```bash
# Set some vars in .env, override others with flags
export CLOUDFLARE_API_TOKEN=your_token
export CLOUDFLARE_ZONE_ID=your_zone_id

./cloudflare-ddns -d "example.com,test.example.com" -i 1h
```

## Running as a Service

### Systemd (Linux)

Create `/etc/systemd/system/cloudflare-ddns.service`:

```ini
[Unit]
Description=Cloudflare DDNS Updater
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=your_user
WorkingDirectory=/path/to/cloudflare-ddns
ExecStart=/path/to/cloudflare-ddns/cloudflare-ddns
Restart=on-failure
RestartSec=10

# Load environment from file
EnvironmentFile=/path/to/cloudflare-ddns/.env

[Install]
WantedBy=multi-user.target
```

Enable and start:

```bash
sudo systemctl daemon-reload
sudo systemctl enable cloudflare-ddns
sudo systemctl start cloudflare-ddns
sudo systemctl status cloudflare-ddns
```

View logs:

```bash
sudo journalctl -u cloudflare-ddns -f
```
