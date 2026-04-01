# Bland AI Go Integration

Go integration service for Bland AI phone number management with Twilio as the telephony carrier. Provides both REST API and CLI for purchasing phone numbers and integrating them with Bland AI.

## Features

- Purchase phone numbers via Twilio API
- Register numbers with Bland AI using BYOC (Bring Your Own Carrier)
- Configure phone numbers with pathways, webhooks, and voice settings
- REST API with Swagger documentation
- CLI for command-line operations

## Quick Start

### Prerequisites

- Go 1.24+
- Twilio account with regulatory compliance configured
- Bland AI account with BYOC enabled

### Installation

```bash
# Install dependencies
go mod download

# Copy environment file
cp .env.example .env
```

### Configuration

Edit `.env` with your credentials:

```env
# Bland AI
BLAND_API_KEY=your_bland_api_key
BLAND_ENCRYPTED_KEY=your_encrypted_key_from_bland_dashboard
BLAND_DEFAULT_PATHWAY_ID=your_default_pathway_id

# Server
SERVER_ADDRESS=:8080
BLAND_WEBHOOK_URL=https://your-server.com/webhooks

# Twilio
TWILIO_ACCOUNT_SID=your_twilio_account_sid
TWILIO_AUTH_TOKEN=your_twilio_auth_token
TWILIO_ADDRESS_SID=your_twilio_address_sid
TWILIO_BUNDLE_SID=your_twilio_bundle_sid
```

### Run API Server

```bash
go run ./cmd/server
```

Server starts on `:8080` by default.

### Run CLI

```bash
# Purchase a new number
go run ./cmd/cli purchase --pathway <pathway_id>

# Integrate existing number
go run ./cmd/cli integrate --phone +61412345678 --pathway <pathway_id>

# Verify number configuration
go run ./cmd/cli verify --phone +61412345678
```

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/api/v1/numbers/purchase` | Purchase and register phone number |
| `POST` | `/api/v1/numbers/{phone}/integrate` | Integrate existing number |
| `GET` | `/api/v1/numbers/{phone}` | Get number configuration |
| `GET` | `/health` | Health check |
| `GET` | `/swagger/*` | Swagger UI |

### Swagger Documentation

Access interactive API documentation at: `http://localhost:8080/swagger/index.html`

### Examples

**Purchase Number:**

```bash
curl -X POST http://localhost:8080/api/v1/numbers/purchase \
  -H "Content-Type: application/json" \
  -d '{
    "country_code": "AU",
    "pathway_id": "your-pathway-uuid"
  }'
```

**Integrate Existing Number:**

```bash
curl -X POST http://localhost:8080/api/v1/numbers/%2B61412345678/integrate \
  -H "Content-Type: application/json" \
  -d '{
    "pathway_id": "your-pathway-uuid",
    "webhook": "https://your-server.com/webhook",
    "voice": "nat",
    "model": "enhanced"
  }'
```

**Get Number Configuration:**

```bash
curl http://localhost:8080/api/v1/numbers/%2B61412345678
```

## CLI Commands

### purchase

Purchase and register a new phone number.

```bash
bland-cli purchase [flags]

Flags:
  --country string    Country code (default "AU")
  --area-code string  Area code
  --type string       Phone type: Mobile, Local (default "Mobile")
  --pathway string    Pathway ID (required)
```

### integrate

Integrate an existing phone number with Bland AI.

```bash
bland-cli integrate [flags]

Flags:
  --phone string      Phone number (required)
  --pathway string    Pathway ID (required)
  --webhook string    Webhook URL
  --voice string      Voice ID (default "nat")
  --model string      Model ID (default "enhanced")
```

### verify

Verify phone number configuration.

```bash
bland-cli verify [flags]

Flags:
  --phone string   Phone number (required)
```

## Country Support

| Country | Code | Phone Type |
|---------|------|------------|
| Australia | AU | Mobile |
| United States | US | Local |
| Canada | CA | Local |

## Docker

```bash
# Build
docker build -t bland-integration .

# Run
docker run -p 8080:8080 --env-file .env bland-integration

# Or with docker-compose
docker-compose up -d
```

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `BLAND_API_KEY` | Bland AI API key | (required) |
| `BLAND_API_URL` | Bland API base URL | `https://api.bland.ai/v1` |
| `BLAND_ENCRYPTED_KEY` | BYOC encryption key | (required) |
| `BLAND_WEBHOOK_URL` | Webhook URL for Bland callbacks | |
| `BLAND_DEFAULT_PATHWAY_ID` | Default pathway UUID | |
| `BLAND_DEFAULT_VOICE` | Default voice ID | `nat` |
| `BLAND_DEFAULT_MODEL` | Default AI model | `enhanced` |
| `BLAND_DEFAULT_LANGUAGE` | Default language | `en-AU` |
| `BLAND_TIMEOUT` | HTTP timeout (seconds) | `30` |
| `BLAND_MAX_RETRIES` | Max retry attempts | `3` |
| `SERVER_ADDRESS` | Server listen address | `:8080` |
| `TWILIO_ACCOUNT_SID` | Twilio account SID | (required) |
| `TWILIO_AUTH_TOKEN` | Twilio auth token | (required) |
| `TWILIO_ADDRESS_SID` | Regulatory address SID | |
| `TWILIO_BUNDLE_SID` | Regulatory bundle SID | |

## Phone Number Flow

1. **Search** - Find available numbers via Twilio API
2. **Purchase** - Buy number from Twilio with regulatory compliance
3. **BYOC Insert** - Register number with Bland AI (`POST /v1/inbound/insert`)
4. **Integrate** - Configure pathway, webhook, voice settings (`POST /v1/inbound/{phone}`)

## Project Structure

```
bland-integration-go/
├── cmd/
│   ├── server/main.go    # HTTP API server
│   └── cli/main.go       # CLI application
├── config/
│   └── config.go         # Configuration management
├── docs/                 # Swagger documentation
├── internal/
│   ├── bland/            # Bland AI API client
│   ├── twilio/           # Twilio API client
│   ├── handler/          # HTTP handlers
│   └── models/           # Data models
├── .env.example          # Environment template
├── Dockerfile
├── docker-compose.yml
├── CLAUDE.md             # Claude Code guidance
├── TASKS.md              # Implementation tasks
└── README.md
```

## Generate Swagger Docs

```bash
swag init -g cmd/server/main.go -o ./docs
```

## License

MIT
