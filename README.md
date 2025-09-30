# CloudShift - VCD-Compatible API Platform

CloudShift is a modular, multi-service backend platform built in Go, following modern microservices architecture and adopting VCD-style APIs for cloud management. The platform implements a VCD-compatible API using a deployment of Red Hat ACM (Advanced Cluster Manager) and one or more OpenShift clusters that it manages.

## Quick Start

### Prerequisites

- Go 1.21+
- Kubernetes cluster (Kind, Minikube, or production)
- Helm 3.x
- kubectl
- **Podman** (preferred container runtime)

### Install Required Tools

```bash
# Install Kind
curl -Lo ./kind https://kind.sigs.k8s.io/dl/v0.20.0/kind-linux-amd64
chmod +x ./kind
sudo mv ./kind /usr/local/bin/kind

# Install Podman (on Fedora/RHEL)
sudo dnf install -y podman
podman system migrate
```

### Development Setup

1. **Clone and Setup**
   ```bash
   git clone <repository-url>
   cd cloudshift
   go mod tidy
   ```

2. **Check Tools and Build**
   ```bash
   make check-tools
   make build
   ```

3. **Start Development Environment**
   ```bash
   # Create Kind cluster
   make kind-cluster-create

   # Deploy CloudShift
   make deploy-dev
   ```

4. **Test the Installation**
   ```bash
   # Port forward to access API
   make port-forward &

   # Test health endpoint
   curl http://localhost:8080/healthz

   # Test organization API
   curl -X POST http://localhost:8080/cloudapi/1.0.0/orgs \
     -H "Content-Type: application/json" \
     -d '{"name":"test-org","displayName":"Test Organization"}'
   ```

## Development Workflow

### Available Make Targets

```bash
# Development
make dev                    # Start development environment
make build                  # Build API service
make clean                  # Clean build artifacts

# Testing
make test                   # Run unit tests
make test-all              # Run all tests (unit + integration)
make integration-test      # Run Kind-based integration tests

# Quality
make lint                  # Run linters
make lint-fix             # Run linters with auto-fix

# Containers
make build-podman         # Build Podman images
make push-podman          # Push images to registry
make clean-podman         # Clean Podman images

# Deployment
make deploy               # Deploy using Helm
make deploy-dev          # Deploy to development environment
make deploy-prod         # Deploy to production environment
make undeploy           # Remove deployment

# Kind cluster management
make kind-cluster-create  # Create Kind cluster
make kind-cluster-delete  # Delete Kind cluster
make kind-cluster-reset   # Reset Kind cluster

# Utilities
make status              # Show deployment status
make logs               # Show service logs
make port-forward       # Port forward to API service
```

## API Usage

### Health Check

```bash
curl http://localhost:8080/healthz
```

Response:
```json
{
  "status": "healthy",
  "database": "healthy",
  "timestamp": "2024-01-01T12:00:00Z"
}
```

### Organization Management

#### Create Organization

```bash
curl -X POST http://localhost:8080/cloudapi/1.0.0/orgs \
  -H "Content-Type: application/json" \
  -d '{
    "name": "acme-corp",
    "displayName": "Acme Corporation",
    "description": "Acme Corporation organization"
  }'
```

#### List Organizations

```bash
curl http://localhost:8080/cloudapi/1.0.0/orgs
```

#### Get Organization

```bash
curl http://localhost:8080/cloudapi/1.0.0/orgs/acme-corp
```

#### Update Organization

```bash
curl -X PUT http://localhost:8080/cloudapi/1.0.0/orgs/acme-corp \
  -H "Content-Type: application/json" \
  -d '{
    "displayName": "Acme Corporation Inc."
  }'
```

#### Delete Organization

```bash
curl -X DELETE http://localhost:8080/cloudapi/1.0.0/orgs/acme-corp
```

#### Configure OIDC

```bash
curl -X PUT http://localhost:8080/cloudapi/1.0.0/orgs/acme-corp/settings/oidc \
  -H "Content-Type: application/json" \
  -d '{
    "enabled": true,
    "issuer": "https://auth.acme.com/realms/acme",
    "clientId": "cloudshift-client",
    "clientSecret": "secret-key"
  }'
```

## Project Structure

```
cloudshift/
├── cmd/                          # Service entrypoints
│   └── cloudshift-api/           # API service entrypoint
├── internal/                     # Private application code
│   ├── cloudshift-api/           # API service implementation
│   │   ├── transport/            # HTTP handlers and routing
│   │   ├── service/              # Business logic and validation
│   │   ├── config.go             # Configuration management
│   │   └── server.go             # HTTP server setup
│   └── store/                    # Database models and access
├── deploy/                       # Deployment configurations
│   ├── docker/                   # Dockerfiles
│   └── helm/                     # Helm charts
├── test/                         # Test suites
│   └── integration/             # Integration tests
└── Makefile                     # Build automation
```

## Configuration

### Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `SERVER_HOST` | `0.0.0.0` | Server bind address |
| `SERVER_PORT` | `8080` | Server port |
| `DB_HOST` | `postgresql` | Database host |
| `DB_PORT` | `5432` | Database port |
| `DB_USER` | `postgres` | Database user |
| `DB_PASSWORD` | `changeme` | Database password |
| `DB_NAME` | `cloudshift` | Database name |
| `DB_SSLMODE` | `disable` | Database SSL mode |
| `LOG_LEVEL` | `info` | Log level (debug, info, warn, error) |

## Testing

### Unit Tests

```bash
make test
```

### Integration Tests

```bash
# Setup test environment
make integration-test-setup

# Run integration tests
make integration-test
```

### Manual API Testing

Use the provided docker-compose for local testing:

```bash
# Start services
docker-compose up -d postgresql keycloak

# Build and run API
make build
./bin/cloudshift-api

# Test in another terminal
curl http://localhost:8080/healthz
```

## Deployment

### Development Deployment

```bash
make kind-cluster-create
make deploy-dev
```

### Production Deployment

```bash
# Configure production values
cp deploy/helm/cloudshift/values-prod.yaml values-production.yaml
# Edit values-production.yaml with your configuration

# Deploy
helm upgrade --install cloudshift deploy/helm/cloudshift \
  --namespace cloudshift \
  --create-namespace \
  --values values-production.yaml
```

## VCD CLI Compatibility

CloudShift implements VCD-compatible APIs that work with the standard VMware VCD CLI. Use the official `vcd` CLI to manage organizations and resources.

### Installing VCD CLI

```bash
# Install via pip
pip install vcd-cli

# Or use pipx for isolated installation
pipx install vcd-cli
```

### Using VCD CLI with CloudShift

```bash
# Login to CloudShift (configure endpoint, username, password as needed)
vcd login http://localhost:8080 system admin --password changeme

# Create an organization
vcd org create acme-corp "Acme Corporation"

# List organizations
vcd org list

# Get organization details
vcd org info acme-corp

# Update organization
vcd org update acme-corp --enabled true

# Delete organization
vcd org delete acme-corp
```

See the [VCD API reference](https://developer.broadcom.com/xapis/vmware-cloud-director-api/latest/) for complete documentation.

## Documentation

CloudShift uses a structured documentation approach:

- **README.md** (this file) - Quick start and basic usage
- **cloudshift.md** - Complete technical specifications and architecture documentation
- **CLAUDE.md** - Development workflow and phase-based implementation guidelines

For detailed specifications, implementation phases, and troubleshooting information, see [cloudshift.md](cloudshift.md).

For development workflow and contribution guidelines, see [CLAUDE.md](CLAUDE.md).

## Contributing

### Development Workflow

CloudShift follows a phase-based development approach. See [CLAUDE.md](CLAUDE.md) for complete workflow documentation.

### Guidelines

1. Follow Go best practices and conventions
2. Maintain clean layered architecture (transport → service → store)
3. Add tests for new functionality
4. Verify VCD CLI compatibility for all API changes
5. Ensure all lints pass before submitting
6. Update specifications in cloudshift.md with important findings
7. Maintain VCD API compatibility

## License

Licensed under the Apache License, Version 2.0. See LICENSE file for details.