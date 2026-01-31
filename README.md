# URL Shortener Service

## Run locally
go run cmd/server/main.go

## Shorten URL
POST /shorten
{
  "url": "https://example.com"
}

## Redirect
GET /{shortCode}

## Metrics
GET /metrics/top-domains
