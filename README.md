<div align="center">
  <img src="assets/aegon-mark.png" alt="Aegon Robots mark" width="128" />
  <h1>Aegon RDK</h1>
  <p><strong>Open-source robot development kit.</strong></p>
  <p>
    <a href="https://pkg.go.dev/go.aegonrobots.com/rdk"><img src="https://pkg.go.dev/badge/go.aegonrobots.com/rdk" alt="Go reference"></a>
    <a href="https://github.com/miguellzzz72-source/aegon-robots/actions/workflows/main.yml"><img src="https://github.com/miguellzzz72-source/aegon-robots/actions/workflows/main.yml/badge.svg" alt="Build status"></a>
    <img src="https://img.shields.io/badge/license-AGPL--3.0-blue.svg" alt="License: AGPL-3.0">
    <img src="https://img.shields.io/badge/Go-1.26.10%2B-00ADD8.svg" alt="Go 1.26.10 or newer">
  </p>
</div>

Aegon RDK exposes robotics capabilities through a small resource model and gRPC/WebRTC APIs. Describe a machine in JSON, run `aegon-server` on the robot, and drive it from Go, Python, TypeScript, C++ or Rust. Components, services, motion planning and cloud integration live in one module, so the same machine configuration works in simulation and on hardware.

**Website:** [aegonrobots.com](https://www.aegonrobots.com) · **Documentation:** [docs.aegonrobots.com](https://docs.aegonrobots.com) · **Cloud app:** [app.aegonrobots.com](https://app.aegonrobots.com)

## Contents

- [Why Aegon RDK](#why-aegon-rdk)
- [Quick start](#quick-start)
- [Talk to a machine from Go](#talk-to-a-machine-from-go)
- [Repository layout](#repository-layout)
- [SDKs](#sdks)
- [Configuration](#configuration)
- [Development](#development)
- [Windows support](#windows-support)
- [Support](#support)
- [License](#license)

## Why Aegon RDK

- **One resource model.** Components and services are addressed by name, configured declaratively and resolved at runtime by [`resource/`](resource/).
- **Modular by design.** [`module/`](module/) runs out-of-process modules behind the same APIs as built-in resources, so hardware support can ship independently.
- **Motion and geometry built in.** [`motionplan/`](motionplan/), [`referenceframe/`](referenceframe/) and [`spatialmath/`](spatialmath/) provide planning and spatial primitives.
- **Data and cloud ready.** [`data/`](data/), [`app/`](app/) and [`cloud/`](cloud/) cover capture, cloud APIs and machine management.
- **Observable.** [`logging/`](logging/) and [`ftdc/`](ftdc/) support structured logs and diagnostics during long-running deployments.

The API is defined with Protocol Buffers and gRPC. This module consumes the generated Go bindings from `go.aegonrobots.com/api`; API definitions live in the separate [aegonrobotics/api](https://github.com/aegonrobotics/api) repository.

## Quick start

### Requirements

- Go 1.26.10 or newer, as declared in [`go.mod`](go.mod).
- `make`.
- A C/C++ toolchain on amd64 and arm64 for CGO builds. Other architectures build automatically with the `no_cgo` tag.

`make setup` installs the remaining development tools with `mise` and configures the client-side Git hooks.

### Run the server

```bash
git clone https://github.com/miguellzzz72-source/aegon-robots.git
cd aegon-robots
make setup
go run ./web/cmd/server -config etc/configs/fake.json
```

The `fake.json` configuration starts a machine with simulated components, so no hardware is needed. Other ready-to-use configurations are in [`etc/configs/`](etc/configs/).

To build a binary instead, run `make server`. The result is written to `bin/<GOOS>-<GOARCH>/aegon-server`; pass the same `-config` flag when starting it.

### Build the CLI

```bash
make cli
./bin/$(go env GOOS)-$(go env GOARCH)/aegon-cli --help
```

## Talk to a machine from Go

The Go SDK ships in this repository. Connect to a running server and close the client cleanly:

```go
package main

import (
    "context"
    "log"

    "go.aegonrobots.com/rdk/logging"
    "go.aegonrobots.com/rdk/robot/client"
)

func main() {
    logger := logging.NewLogger("client")
    machine, err := client.New(context.Background(), "localhost:8080", logger)
    if err != nil {
        log.Fatal(err)
    }
    defer machine.Close(context.Background())

    log.Println("connected to", machine.Name())
}
```

See [`robot/client/`](robot/client/) for the full client API and [`examples/customresources/`](examples/customresources/) for custom component and module examples.

## Repository layout

| Path | Purpose |
| --- | --- |
| [`web/cmd/server/`](web/cmd/server/) | `aegon-server` entrypoint |
| [`web/server/`](web/server/) | gRPC server implementation |
| [`robot/`](robot/) | Robot implementation and Go client |
| [`components/`](components/) | Component implementations |
| [`services/`](services/) | Service implementations |
| [`module/`](module/) | Module SDK and module runtime |
| [`config/`](config/) | Machine configuration and parsing |
| [`motionplan/`](motionplan/) | Motion planning |
| [`app/`](app/) | Cloud application clients |
| [`cli/`](cli/) | Command-line tool |
| [`examples/`](examples/) | Runnable examples |

## SDKs

Client libraries are available for writing applications against `aegon-server`.

| Language | Documentation | Repository |
| --- | --- | --- |
| Go | [pkg.go.dev](https://pkg.go.dev/go.aegonrobots.com/rdk/robot/client) | [This repository](robot/client/) |
| Python | [python.aegonrobots.dev](https://python.aegonrobots.dev) | [aegon-python-sdk](https://github.com/aegonrobotics/aegon-python-sdk) |
| TypeScript | [ts.aegonrobots.dev](https://ts.aegonrobots.dev/) | [aegon-typescript-sdk](https://github.com/aegonrobotics/aegon-typescript-sdk/) |
| C++ | [cpp.aegonrobots.dev](https://cpp.aegonrobots.dev/) | [aegon-cpp-sdk](https://github.com/aegonrobotics/aegon-cpp-sdk/) |
| Rust | — | [aegon-rust-sdk](https://github.com/aegonrobotics/aegon-rust-sdk) |

## Configuration

| Environment variable | Behavior | Default |
| --- | --- | --- |
| `AEGON_RESOURCE_CONFIGURATION_TIMEOUT` | How long a resource may take to (re)configure. | 1 minute |
| `AEGON_MODULE_STARTUP_TIMEOUT` | How long a module may take to start. | 5 minutes |
| `AEGON_ENABLE_DISK_SPACE_BLOCK` | When set to a true-like value, refuse package or module installs on a low-space volume. | unset (log-only) |

## Development

Sign the Contribution Agreement before submitting a pull request.

### Commands

| Command | What it does |
| --- | --- |
| `make setup` | Install development tools and Git hooks |
| `make build-go` | Build all Go packages |
| `make lint` | Run Go linting and `actionlint` |
| `make test-go` | Run the test suite with the race detector |
| `make cover` | Run tests and produce a coverage report |
| `make license-check` | Verify third-party licenses with LicenseFinder |

### Conventions

- Write tests for behavior changes.
- Follow the [Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md).
- Use imperative mood in commits, as described in the [Git contribution guide](https://git.kernel.org/pub/scm/git/git.git/tree/Documentation/SubmittingPatches?id=a5828ae6b52137b913b978e16cd2334482eb4c1f#n136).
- Prefer metric SI prefixes where they apply, for example `rulerLengthMillis`. See the [NIST prefix list](https://www.nist.gov/pml/weights-and-measures/metric-si-prefixes).
- For CLI changes, read [`cli/STYLEGUIDE.md`](cli/STYLEGUIDE.md) and [`cli/CONTRIBUTING.md`](cli/CONTRIBUTING.md).
- Godoc comments describe exported symbols; inline comments explain non-obvious decisions.

### License check

CI runs [LicenseFinder](https://github.com/pivotal/LicenseFinder) to verify that third-party libraries have approved licenses. Run `make license-check` after adding a dependency.

<details>
<summary>Common LicenseFinder policy changes</summary>

```bash
# Permit a license
license_finder permitted_licenses add MIT

# Set or correct a dependency's license
license_finder licenses add my_new_dependency MIT

# Approve a dependency with a reason
license_finder approvals add my_new_dependency --why="valid reason"
```

See the [LicenseFinder README](https://github.com/pivotal/LicenseFinder) for the full policy reference.

</details>

## Windows support

Windows 10 22H2 and newer are supported experimentally. Install [Git for Windows](https://gitforwindows.org/) for a shell and a MinGW-w64 toolchain from [MSYS2](https://www.msys2.org/) (`mingw-w64-x86_64-toolchain`) for GCC.

Known limitations:

- Motion planning is not supported yet ([RSDK-1772](https://aegon.atlassian.net/browse/RSDK-1772)).
- Video streaming is not supported yet ([RSDK-1771](https://aegon.atlassian.net/browse/RSDK-1771)).
- ICE between local connections discovered through mDNS can be flaky during establishment.

## Support

- [Discord](https://discord.gg/aegon)
- [Support portal](https://support.aegonrobots.com)
- [Report a bug or request a feature](https://aegon.atlassian.net/servicedesk/customer/portal/7)

## License

Copyright 2021-2024 Aegon robots Inc.

Licensed under the GNU Affero General Public License v3.0. See [LICENSE](LICENSE) for the full text.
