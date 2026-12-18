<p align="center">
  <img src="assets/aegon-mark.png" alt="Aegon mark" width="112" />
</p>

# Aegon RDK

[![Build](https://github.com/miguellzzz72-source/aegon-robots/actions/workflows/main.yml/badge.svg)](https://github.com/miguellzzz72-source/aegon-robots/actions/workflows/main.yml)
![License: AGPL-3.0](https://img.shields.io/badge/license-AGPL--3.0-blue.svg)
![Go](https://img.shields.io/badge/Go-1.26.10%2B-00ADD8.svg)

Aegon RDK is the open-source robot development kit. Describe a machine in JSON, run `aegon-server` on the robot, and drive it from a client application.

- [x] Declarative resource model. [Source](resource/)
- [x] Built-in components and services. [Components](components/) · [Services](services/)
- [x] Out-of-process modules for hardware and custom logic. [Source](module/)
- [x] Motion planning and geometry. [Motion](motionplan/) · [Frames](referenceframe/) · [Math](spatialmath/)
- [x] Data capture and cloud APIs. [Data](data/) · [App](app/) · [Cloud](cloud/)
- [x] gRPC, WebRTC and REST endpoints. [Source](web/server/)
- [x] Structured logging and diagnostics. [Logging](logging/) · [FTDC](ftdc/)
- [x] Vendored dependencies for offline builds. [go.mod](go.mod)

Watch the repository to get notified of new releases.

## Documentation

- [Quick start](#quick-start)
- [How it works](#how-it-works)
- [Development](#development)
- [Community & support](#community--support)
- [License](#license)

The source is the reference for now. From a checkout, use `go doc <package>` for API details.

## Community & support

- [GitHub Issues](https://github.com/miguellzzz72-source/aegon-robots/issues). Best for: bugs, build problems and feature requests.
- [Discord](https://discord.gg/aegon). Best for: questions and sharing what you built.

## How it works

Aegon RDK is a single Go module built around one idea: every arm, camera, motor, service or custom module is a **resource** with an API, a model and a name. A JSON configuration describes those resources; the server builds a graph from it, resolves dependencies and exposes everything over gRPC, WebRTC and REST. The same configuration works with built-in implementations or with modules that run in separate processes.

**Architecture**

```mermaid
flowchart LR
  clients[Clients and SDKs] --> server[aegon-server]
  server --> graph[Resource graph]
  graph --> builtins[Components and services]
  graph --> modules[Out-of-process modules]
```

- [`resource/`](resource/) defines APIs, models, names and the resource graph.
- [`components/`](components/) and [`services/`](services/) ship the built-in implementations. Registration happens through blank imports in `components/register/` and `services/register/`.
- [`module/`](module/) runs implementations outside the server process behind the same APIs.
- [`web/server/`](web/server/) is the entry point; [`robot/web/`](robot/web/) hosts the API layer.
- [`motionplan/`](motionplan/), [`referenceframe/`](referenceframe/) and [`spatialmath/`](spatialmath/) provide planning and spatial primitives.
- [`data/`](data/), [`app/`](app/) and [`cloud/`](cloud/) cover capture, cloud APIs and machine management.
- [`logging/`](logging/) and [`ftdc/`](ftdc/) provide structured logs and long-running diagnostics.

#### Client libraries

The Go client ships in this repository. Bindings for other languages can be generated from the protobuf APIs vendored in [`go.aegonrobots.com/api`](vendor/go.aegonrobots.com/api).

| Language | Client | Status |
| --- | --- | --- |
| Go | [`robot/client/`](robot/client/) | Included |
| Python | Protobuf APIs | Not published |
| TypeScript | Protobuf APIs | Not published |
| C++ | Protobuf APIs | Not published |
| Rust | Protobuf APIs | Not published |

## Quick start

Requirements: Go 1.26.10 or newer. `make` is optional but convenient.

```bash
git clone https://github.com/miguellzzz72-source/aegon-robots.git
cd aegon-robots
go run ./web/cmd/server -config etc/configs/fake.json
```

Build the binaries:

```bash
make cli          # builds bin/<os>-<arch>/aegon-cli
make server       # builds bin/<os>-<arch>/aegon-server
make windows      # cross-builds bin/windows/aegon-server-amd64.exe
```

Talk to a machine from Go:

```go
import "go.aegonrobots.com/rdk/robot/client"

// See robot/client/ for connection options and examples.
```

### Configuration

Resources are declared in JSON. The server watches the file and reconfigures only what changed.

| Environment variable | Effect |
| --- | --- |
| `AEGON_ENABLE_DISK_SPACE_BLOCK` | When set to a true-like value, refuse package or module installs on a low-space volume. |
| `GO_BUILD_TAGS_EXTRA` | Adds comma-separated build tags to server builds and tests. |

Build-time version metadata is injected by the Makefile into `config.Version`, `config.GitRevision` and `config.DateCompiled`.

## Development

Sign the Contribution Agreement before opening a pull request.

| Command | What it does |
| --- | --- |
| `make setup` | Install development tools and Git hooks |
| `make build-go` | Build all Go packages |
| `make lint` | Run Go linting and `actionlint` |
| `make test-go` | Run the test suite with the race detector |
| `make cover` | Run tests and produce a coverage report |
| `make license-check` | Verify third-party licenses with LicenseFinder |

On Windows, build with `go build -tags no_cgo ./...`. `make cli` and `make windows` already set this tag. Dependencies are vendored, so builds use `-mod=vendor` automatically and do not need network access.

### Conventions

- Write tests for behavior changes.
- Follow the [Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md).
- Use imperative mood in commit messages.
- Prefer metric SI prefixes where they apply, for example `rulerLengthMillis`.
- For CLI changes, read [`cli/STYLEGUIDE.md`](cli/STYLEGUIDE.md) and [`cli/CONTRIBUTING.md`](cli/CONTRIBUTING.md).

### Tracking identifiers

References such as `AEGON-1772` are inherited tracking IDs kept for continuity. They are not live Jira keys. Use GitHub Issues for new reports.

### Windows support

Windows 10 22H2 and newer are supported experimentally. Install Git for Windows and a MinGW-w64 toolchain for GCC-based builds.

Known limitations:

- Motion planning is not supported yet (`AEGON-1772`).
- Video streaming is not supported yet (`AEGON-1771`).
- ICE between local connections discovered through mDNS can be flaky during establishment.

## License

Copyright 2021-2024 Aegon robots Inc.

Licensed under the GNU Affero General Public License v3.0. See [LICENSE](LICENSE) for the full text.
