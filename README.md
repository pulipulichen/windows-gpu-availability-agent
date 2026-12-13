# Windows GPU Availability Agent

A lightweight Windows startup agent that reports whether Windows currently has an operational PCI display adapter. It exposes an HTTP API on TCP port **38080** so a Proxmox host or monitoring service can check the GPU passthrough status of a Windows VM.

## Download and installation

Download \`windows-gpu-availability-agent.exe\` from [GitHub Releases](https://github.com/pulipulichen/windows-gpu-availability-agent/releases). The release is a standalone Windows x64 executable.

You can double-click the executable to test it manually, or run it from PowerShell:

\`\`\`powershell
.\\windows-gpu-availability-agent.exe
\`\`\`

Stop any manually started instance before registering the startup task, otherwise it may already be using the same port.

Open **PowerShell as Administrator** in the download directory and run:

\`\`\`powershell
$task = 'Windows GPU Availability Agent'
$dir = Join-Path $env:ProgramFiles 'WindowsGpuAvailabilityAgent'
$exe = Join-Path $dir 'windows-gpu-availability-agent.exe'

if ((Get-ScheduledTask -TaskName $task -ErrorAction SilentlyContinue).State -eq 'Running') {
    Stop-ScheduledTask -TaskName $task -ErrorAction Stop
}

New-Item -ItemType Directory -Path $dir -Force -ErrorAction Stop | Out-Null
Copy-Item .\\windows-gpu-availability-agent.exe -Destination $exe -Force -ErrorAction Stop
Unblock-File -LiteralPath $exe -ErrorAction Stop

# To monitor a specific passed-through GPU, set its PCI device instance ID or prefix.
$gpuId = ''
$action = if ($gpuId) {
    New-ScheduledTaskAction -Execute $exe -Argument "-gpu-id \`"$gpuId\`""
} else {
    New-ScheduledTaskAction -Execute $exe
}

$trigger = New-ScheduledTaskTrigger -AtStartup
$principal = New-ScheduledTaskPrincipal -UserId 'NT AUTHORITY\\LOCAL SERVICE' -LogonType ServiceAccount
$settings = New-ScheduledTaskSettingsSet -ExecutionTimeLimit ([TimeSpan]::Zero) -RestartCount 3 -RestartInterval (New-TimeSpan -Minutes 1) -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries

Register-ScheduledTask -TaskName $task -Action $action -Trigger $trigger -Principal $principal -Settings $settings -Force -ErrorAction Stop | Out-Null
Start-ScheduledTask -TaskName $task
\`\`\`

The GPU device instance ID is available in **Device Manager → Display adapters → Properties → Details → Device instance path**.

If the VM has multiple display adapters, set \`$gpuId\` to a prefix such as \`PCI\\VEN_10DE&DEV_2684\`, or use the full device instance ID to select one specific adapter.

## Configuration

The agent accepts the following command-line flags:

| Flag | Default | Description |
| --- | --- | --- |
| \`-listen\` | \`0.0.0.0:38080\` | IPv4 address and TCP port to listen on. |
| \`-gpu-id\` | Empty | Optional PCI GPU device instance ID or prefix to monitor. |

By default, the agent listens on \`0.0.0.0:38080\` and does not require HTTP authentication. For remote monitoring, configure Windows Firewall to allow inbound TCP port 38080 only from the monitoring host. Replace the example IP address below with the actual monitoring host address:

\`\`\`powershell
New-NetFirewallRule -DisplayName 'Windows GPU Availability Agent' -Direction Inbound -Action Allow -Protocol TCP -LocalPort 38080 -RemoteAddress '192.0.2.10'
\`\`\`

For local-only access, start the agent with:

\`\`\`powershell
.\\windows-gpu-availability-agent.exe -listen 127.0.0.1:38080
\`\`\`

## HTTP API

### \`GET /healthz\`

Returns HTTP 200 with:

\`\`\`json
{
  "status": "running"
}
\`\`\`

This confirms that the agent process is running. It does not indicate whether a GPU is available.

### \`GET /\` and \`GET /status\`

Both endpoints return the same current GPU availability status as JSON. The root path \`/\` is a convenient entry point when opening the agent address in a browser; \`/status\` remains available as the explicit monitoring API.

The response reports:

- \`ready\` — HTTP 200. At least one matching GPU is started and has a non-basic display driver.
- \`missing_gpu\` — HTTP 503. No matching GPU is ready.
- \`probe_error\` — HTTP 503. The agent encountered an error while querying Windows Plug and Play, and no GPU was confirmed ready.

The JSON response also includes \`gpuAvailable\` and an \`adapters\` array. Each adapter entry reports its device instance ID, driver service, started state, problem code, and readiness.

Example requests:

\`\`\`powershell
curl.exe -i http://127.0.0.1:38080/healthz
curl.exe -i http://127.0.0.1:38080/
curl.exe -i http://127.0.0.1:38080/status
\`\`\`

Every \`/\` or \`/status\` request re-enumerates the currently present display adapters through Windows Plug and Play. By default, the agent checks PCI display adapters from NVIDIA, AMD, and Intel.

A GPU is considered ready when Windows reports that the device is started, has no Plug and Play problem, and uses a driver service other than Microsoft Basic Display Driver. A \`ready\` result confirms that the Windows driver layer is operational; it does not measure VRAM or validate CUDA or other compute workloads.

## Release process

Pushing a change to \`VERSION\` on \`main\` triggers the release workflow. A GitHub-hosted \`windows-2022\` runner builds the executable, starts it to verify \`/\`, \`/healthz\`, and \`/status\`, and uploads the EXE to the matching GitHub Release.

You can also run the workflow manually to retry a version that has not yet been published.
