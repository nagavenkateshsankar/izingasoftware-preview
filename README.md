# Izinga Software Website

Company website for Izinga Software - Building software for software engineering teams.

## Products

- **DeviceLab** - Build your own distributed device lab
- **RobusTest** - Enterprise on-premise device lab

## Tech Stack

- Go + Gin (web framework)
- Templ (type-safe HTML templating)
- Tailwind CSS v4

## Development

### Prerequisites

- Go 1.21+
- Node.js 18+
- templ CLI (`go install github.com/a-h/templ/cmd/templ@latest`)

### Setup

```bash
# Install dependencies
make deps

# Start development server
make dev

# In another terminal, watch CSS changes
make watch-css
```

### Build

```bash
# Build for current platform
make build

# Build for Linux (production)
make build-linux

# Build for all platforms
make build-all
```

### Release

```bash
# Create Linux release package
make release

# Create all platform releases
make release-all
```

## Deployment

1. Build the Linux binary: `make build-linux`
2. Copy the binary and `public` folder to server
3. Configure `.env` with TLS certificates
4. Run the binary

### Environment Variables

```env
PORT=443
GIN_MODE=release
ASSETS_PATH=./public
TLS_CERT=/etc/letsencrypt/live/izingasoftware.com/fullchain.pem
TLS_KEY=/etc/letsencrypt/live/izingasoftware.com/privkey.pem
```

## Project Structure

```
.
├── cmd/server/          # Application entry point
├── internal/app/
│   ├── handler/         # HTTP handlers
│   └── views/           # Templ templates
│       ├── components/  # Reusable components
│       ├── layouts/     # Page layouts
│       └── pages/       # Page templates
├── public/assets/       # Static assets (CSS, JS, images)
├── src/css/             # Tailwind CSS source
└── Makefile             # Build automation
```

## License

Proprietary - Izinga Software
