# Shared Libraries

Common code shared across all microservices.

## Structure

- **middleware/** - Authentication, rate limiting, logging, tracing middleware
- **telemetry/** - Logging, tracing, and metrics setup
- **errors/** - Common error definitions
- **types/** - Shared types (if any)

## Usage

Import in your services:

```go
import (
	"github.com/shubhamdevelop/shared-libs/middleware"
	"github.com/shubhamdevelop/shared-libs/telemetry"
	"github.com/shubhamdevelop/shared-libs/errors"
)
```

## Setup

1. Initialize the module:
   ```bash
   cd shared-libs
   go mod tidy
   ```

2. In each service, add the shared library:
   ```bash
   cd ../<service-name>
   go get github.com/shubhamdevelop/shared-libs
   ```

## Development

When making changes to shared libraries:

1. Update code in `shared-libs/`
2. Commit and push to your repository
3. Update services: `go get -u github.com/shubhamdevelop/shared-libs@latest`
4. Or use local replace for development:
   ```go
   // In service go.mod
   replace github.com/shubhamdevelop/shared-libs => ../shared-libs
   ```
