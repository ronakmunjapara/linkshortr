# LinkShortr

Privacy-first, self-hostable URL shortener API built with Go.

## Quick Start

```bash
# Build and run
go mod tidy
go build -o linkshortr
./linkshortr

# Or run directly
go run main.go
```

Server starts on `http://localhost:8080`

## API Usage

### Shorten URL
```bash
curl -X POST http://localhost:8080/api/shorten \
  -H "Content-Type: application/json" \
  -d '{"url": "https://example.com/very/long/path"}'
```

### With custom slug and UTM parameters
```bash
curl -X POST http://localhost:8080/api/shorten \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://example.com",
    "slug": "my-link",
    "utm_source": "newsletter",
    "utm_medium": "email",
    "utm_campaign": "spring2024"
  }'
```

### Access shortened URL
Visit `http://localhost:8080/{slug}` to redirect to original URL.

## Configuration

Set via environment variables:
- `PORT` - Server port (default: 8080)
- `DATABASE_URL` - Database path (default: linkshortr.db)
- `BASE_URL` - Base URL for shortened links (default: http://localhost:8080)

## Features

- ✅ URL shortening with custom slugs
- ✅ UTM parameter auto-appending
- ✅ Privacy-compliant analytics (no PII)
- ✅ SQLite and PostgreSQL support
- ✅ Single binary deployment
- 🚧 GeoIP country detection (coming soon)

## Privacy

LinkShortr is designed to be GDPR/CCPA compliant:
- No cookies or client-side tracking
- No IP address storage
- No personally identifiable information
- Country-level geolocation only
- Open source for full auditability