# Changelog

## v0.1.1 — 2026-12-13

- Added \`GET /\` as an alias for the GPU status JSON returned by \`GET /status\`, while keeping \`/healthz\` as the process health endpoint.
- Expanded the Windows release workflow to verify that the root endpoint returns the same status as \`/status\`.
- Published the updated standalone Windows x64 executable. [Release](https://github.com/pulipulichen/windows-gpu-availability-agent/releases/tag/v0.1.1)

## v0.1.0 — 2026-12-13

- Added a standalone Windows x64 executable with health and GPU status APIs on TCP port 38080.
- Added Windows Plug and Play checks for present PCI display adapters that have started successfully, with support for selecting a passed-through GPU by device instance ID.
- Added startup-task installation instructions and a GitHub-hosted Windows runner workflow for building, API verification, and direct release publishing. [Release](https://github.com/pulipulichen/windows-gpu-availability-agent/releases/tag/v0.1.0)
- The Windows runner successfully built the executable, verified both API endpoints, and uploaded the 6,404,096-byte EXE. The workflow run produced no Actions artifacts. [Workflow run](https://github.com/pulipulichen/windows-gpu-availability-agent/actions/runs/49063021212)
- Startup-task behavior and physical GPU passthrough still need to be verified on the target Windows VM.
