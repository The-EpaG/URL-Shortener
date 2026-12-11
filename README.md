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

## 🚀 Getting Started
### Prerequisites
- Go (version **1.27.5** or newer)
- Docker (if you intend to use the `Dockerfile`)

### Installation & Run
1. **Clone the repository:**
```shell
git clone https://github.com/The-EpaG/URL-Shortener.git
cd URL-Shortener
```

2. **Install dependencies:**
```shell
go mod download
```

3. **Run the application:**
```shell
go run .
```

The service will start on port `8080` by default. Configuration is read from the environment:

| Variable  | Default       | Description                          |
|-----------|---------------|--------------------------------------|
| `PORT`    | `8080`        | Port the HTTP server listens on.     |
| `DB_PATH` | `./links.db`  | Path to the SQLite database file.    |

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

### Follow a short URL
```shell
curl -i http://localhost:8080/6c0a8f27d1f1f2b9
```
The service responds with `302 Found` and a `Location` header pointing to the original URL.

### Health check
```shell
curl http://localhost:8080/healthz
```

## 🛠️ Development
Common tasks are wrapped in the `Makefile`:

```shell
make lint     # Run golangci-lint (installed automatically under ./bin)
make test     # Run tests with the race detector
make build    # Build ./bin/url-shortener
make release  # Build release artifacts under ./dist
make all      # lint + test + build
```

## Docker
1. **Build the Docker image:**
```shell
docker build -t url-shortener .
```

2. **Run the container:**
```shell
docker run -p 8080:8080 -v url-shortener-data:/data url-shortener
```

The service will be accessible at http://localhost:8080. The database is stored in the `url-shortener-data` volume (`/data/links.db`).

## 📁 Project Structure
```shell
.
├── .github/workflows/    # GitHub Actions CI/CD workflow
├── main.go               # Main application entry point
├── main_test.go          # Entry point tests
├── shortener/            # Bruno collection for API testing
├── internal/             # Internal packages for business logic
│   ├── api/              # Handlers for the REST API
│   └── storage/          # Storage interface and SQLite implementation
├── Makefile              # Lint, test, build, and release targets
├── .golangci.yml         # Linter configuration
├── Dockerfile            # File to containerize the service
├── go.mod                # Go module file
├── go.sum                # Checksums for module dependencies
└── README.md             # This file
```

## 🤝 Contributing
Contributions are welcome! If you have any ideas for new features, bug fixes, or improvements, feel free to open an issue or submit a pull request.

## 📄 License
This project is released under the *GPL-3.0* License. For details, see the LICENSE file.
