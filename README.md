# URL-Shortener

**A simple, fast, and lightweight URL shortening service written in Go.**

[![CI](https://github.com/The-EpaG/URL-Shortener/actions/workflows/ci.yml/badge.svg)](https://github.com/The-EpaG/URL-Shortener/actions/workflows/ci.yml)

This project provides a robust and easy-to-deploy URL shortening service. It's designed for efficiency and simplicity, making it an excellent starting point for anyone looking to build a microservice with Go or to quickly deploy a self-hosted URL shortener.

## ✨ Features
- **Fast & Efficient:** Leveraging Go's concurrency model and standard library, the service handles requests with minimal overhead.
- **RESTful API:** Provides a clean and predictable REST API for creating and retrieving shortened URLs.
- **SQLite Storage:** All shortened links are saved in a SQLite database, ensuring data persistence.
- **Dockerized:** A `Dockerfile` is included to easily build and containerize the service for simple and portable deployment.
- **Simple Redirects:** Automatically redirects users from the shortened URL to the original long URL.
- **Bruno Collection:** Includes a Bruno collection with examples of all API calls for testing the service (link creation and redirection).
- **CI/CD:** GitHub Actions runs linting, tests, builds, and publishes release artifacts for `v*` tags.

## 📋 Requirements
- **Go 1.27.5 or newer** (only needed to build from source)
- **A C compiler** for CGO, required by `github.com/mattn/go-sqlite3` when building from source
  - Debian/Ubuntu: `sudo apt install build-essential`
  - Fedora: `sudo dnf install gcc`
  - macOS: `xcode-select --install`
- **Docker** (optional, for the container image)

## 🚀 Installation

### Option 1: Download a release binary
Prebuilt binaries for Linux amd64 are attached to every [release](https://github.com/The-EpaG/URL-Shortener/releases).

```shell
VERSION=v1.0.0
BASE_URL="https://github.com/The-EpaG/URL-Shortener/releases/download/${VERSION}"

curl -fLO "${BASE_URL}/url-shortener-${VERSION}-linux-amd64"
curl -fLO "${BASE_URL}/checksums.txt"
sha256sum -c checksums.txt
chmod +x "url-shortener-${VERSION}-linux-amd64"
./"url-shortener-${VERSION}-linux-amd64"
```

The service starts on port `8080` and creates `./links.db` on first run.

### Option 2: Build from source
1. **Clone the repository:**
```shell
git clone https://github.com/The-EpaG/URL-Shortener.git
cd URL-Shortener
```

2. **Download the dependencies:**
```shell
go mod download
```

3. **Build and run:**
```shell
make build
./bin/url-shortener
```

For a quick run without producing a binary:
```shell
go run .
```

> `make build` and `go build` need CGO enabled (`CGO_ENABLED=1`, the default when a C compiler is available).

### Option 3: Docker
```shell
docker build -t url-shortener .
docker run -d --name url-shortener -p 8080:8080 \
  -v url-shortener-data:/data url-shortener
```

The service is available at http://localhost:8080 and the SQLite database is persisted in the `url-shortener-data` volume (`/data/links.db`).

## ⚙️ Configuration
Configuration is read from the environment:

| Variable  | Default      | Description                                         |
|-----------|--------------|-----------------------------------------------------|
| `PORT`    | `8080`       | Port the HTTP server listens on.                    |
| `DB_PATH` | `./links.db` | Path to the SQLite database file (created if absent). |

Example:
```shell
PORT=9000 DB_PATH=/var/lib/url-shortener/links.db ./bin/url-shortener
```

The directory containing `DB_PATH` must exist and be writable by the process user.

## 🔌 API
### Create a short URL
```shell
curl -X POST http://localhost:8080/shorten \
  -H 'Content-Type: application/json' \
  -d '{"original_url":"https://github.com/The-EpaG/URL-Shortener"}'
```

```json
{"id":"6c0a8f27d1f1f2b9","original":"https://github.com/The-EpaG/URL-Shortener","access_count":0}
```

Only absolute `http` and `https` URLs are accepted. Redirecting to other schemes (for example `javascript:`) is rejected.

| Status | Meaning |
|--------|---------|
| `200`  | URL shortened (or already present) |
| `400`  | Invalid JSON body or invalid URL |
| `409`  | Short id collision |
| `413`  | Request body too large |
| `500`  | Internal storage error |

### Follow a short URL
```shell
curl -i http://localhost:8080/6c0a8f27d1f1f2b9
```

The service responds with `302 Found` and a `Location` header pointing to the original URL.

### Health check
```shell
curl http://localhost:8080/healthz
```

```json
{"status":"ok"}
```

### Bruno collection
The `shortener/` directory contains a Bruno collection. Open it in [Bruno](https://www.usebruno.com/), select the `Dev` environment, and run the requests in order: `shorten` stores the returned id in the `id` environment variable used by the redirect request.

## 🛠️ Development
Common tasks are wrapped in the `Makefile`:

```shell
make lint     # Run golangci-lint (installed automatically under ./bin)
make test     # Run tests with the race detector
make cover    # Run tests and print statement coverage
make build    # Build ./bin/url-shortener
make release  # Build artifacts under ./dist (Linux amd64 + checksums)
make all      # lint + test + build
```

`VERSION` can be overridden for builds and releases, for example:
```shell
VERSION=v1.0.0 make release
```

The tests use temporary SQLite databases and do not touch `links.db`.

## 🤖 CI/CD
The GitHub Actions workflow (`.github/workflows/ci.yml`) runs on every push and pull request:

1. `make lint`
2. `make test`
3. `make build`

When a `v*` tag is pushed, it additionally runs `make release` and publishes the binary and `checksums.txt` to the GitHub release for that tag.

## 📁 Project Structure
```shell
.
├── .github/workflows/ci.yml  # GitHub Actions CI/CD workflow
├── main.go                   # Application entry point
├── main_test.go              # Entry point tests
├── internal/
│   ├── api/                  # HTTP handlers and API tests
│   └── storage/              # Storage interface, SQLite implementation and tests
├── shortener/                # Bruno collection for API testing
├── Makefile                  # Lint, test, coverage, build and release targets
├── .golangci.yml             # Linter configuration
├── Dockerfile                # Container image definition
├── go.mod                    # Go module file
├── go.sum                    # Checksums for module dependencies
└── README.md                 # This file
```

## 🤝 Contributing
Contributions are welcome! If you have any ideas for new features, bug fixes, or improvements, feel free to open an issue or submit a pull request.

## 📄 License
This project is released under the *GPL-3.0* License. For details, see the LICENSE file.
