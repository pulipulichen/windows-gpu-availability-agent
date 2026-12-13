# Configure Windows Auto-Start

This guide explains how to run **Windows GPU Availability Agent** automatically whenever Windows starts. The recommended setup uses Windows Task Scheduler, so the agent runs in the background without requiring a user to sign in.

## Requirements

- Windows 10 or Windows 11 (64-bit).
- A Windows account with administrator privileges for installation.
- The latest `windows-gpu-availability-agent.exe` downloaded from [GitHub Releases](https://github.com/pulipulichen/windows-gpu-availability-agent/releases).

The agent listens on TCP port `38080` by default. It runs as a background task and does not display a console window.

## Recommended setup: PowerShell

### 1. Download the executable

Download `windows-gpu-availability-agent.exe` from [GitHub Releases](https://github.com/pulipulichen/windows-gpu-availability-agent/releases).

The commands below assume that the file is in your Windows **Downloads** folder. If you saved it elsewhere, change the sourceExe variable in the script.

If you previously started the executable manually, close that instance before continuing. Otherwise, it may already be using port `38080`.

### 2. Register the startup task

Open **PowerShell as Administrator**, then run the following script:

```powershell
$sourceExe = Join-Path $env:USERPROFILE 'Downloads\windows-gpu-availability-agent.exe'
$taskName = 'Windows GPU Availability Agent'
$installDir = Join-Path $env:ProgramFiles 'WindowsGpuAvailabilityAgent'
$exe = Join-Path $installDir 'windows-gpu-availability-agent.exe'

if (-not (Test-Path -LiteralPath $sourceExe -PathType Leaf)) {
    throw "Executable not found: $sourceExe. Update the sourceExe variable to the downloaded file location."
}

# Stop an existing copy of the scheduled task before replacing the executable.
$existingTask = Get-ScheduledTask -TaskName $taskName -ErrorAction SilentlyContinue
if ($existingTask -and $existingTask.State -eq 'Running') {
    Stop-ScheduledTask -TaskName $taskName
    Start-Sleep -Seconds 1
}

New-Item -ItemType Directory -Path $installDir -Force | Out-Null
Copy-Item -LiteralPath $sourceExe -Destination $exe -Force
Unblock-File -LiteralPath $exe

# Leave this empty to detect all supported PCI display adapters.
# To monitor one GPU, use its device instance ID or a prefix, for example:
# $gpuId = 'PCI\VEN_1002&DEV_1638'
$gpuId = ''

if ([string]::IsNullOrWhiteSpace($gpuId)) {
    $action = New-ScheduledTaskAction -Execute $exe -WorkingDirectory $installDir
} else {
    $action = New-ScheduledTaskAction -Execute $exe -Argument ('-gpu-id "{0}"' -f $gpuId) -WorkingDirectory $installDir
}

$trigger = New-ScheduledTaskTrigger -AtStartup

# Local Service runs the agent in the background without an interactive sign-in.
$principal = New-ScheduledTaskPrincipal -UserId 'NT AUTHORITY\LOCAL SERVICE' -LogonType ServiceAccount

# Keep the task running and retry it if the process exits unexpectedly.
$settings = New-ScheduledTaskSettingsSet -ExecutionTimeLimit ([TimeSpan]::Zero) -RestartCount 3 -RestartInterval (New-TimeSpan -Minutes 1) -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries

Register-ScheduledTask -TaskName $taskName -Action $action -Trigger $trigger -Principal $principal -Settings $settings -Description 'Reports Windows PCI GPU availability over HTTP on TCP port 38080.' -Force | Out-Null

Start-ScheduledTask -TaskName $taskName
```

The task is configured to:

- Start **at system startup**, before a user signs in.
- Run as the built-in **Local Service** account.
- Keep running without an execution time limit.
- Retry up to three times, with a one-minute interval, if the process exits.
- Continue running on battery-powered systems.

### 3. (Optional) Select one GPU

By default, the agent checks supported NVIDIA, AMD, and Intel PCI display adapters.

To monitor only one GPU, set `$gpuId` in the installation script before registering the task. You can find the value in:

1. Open **Device Manager**.
2. Expand **Display adapters**.
3. Open the target GPU's **Properties**.
4. Select **Details**.
5. Choose **Device instance path** from the Property list.

You can use the full device instance path or a prefix such as `PCI\VEN_1002&DEV_1638`. Leave `$gpuId = ''` to check all supported adapters.

### 4. Verify the agent

Check the scheduled task:

```powershell
Get-ScheduledTask -TaskName 'Windows GPU Availability Agent' |
    Select-Object TaskName, State

Get-ScheduledTaskInfo -TaskName 'Windows GPU Availability Agent'
```

Then check the local HTTP endpoints:

```powershell
curl.exe -i http://127.0.0.1:38080/healthz
curl.exe -i http://127.0.0.1:38080/status
```

Interpret the results as follows:

- `/healthz` returns **HTTP 200** with `{"status":"running"}` when the agent process is running.
- `/status` returns **HTTP 200** when a matching GPU is ready.
- `/status` returns **HTTP 503** with `missing_gpu` or `probe_error` when no matching GPU is ready or Windows could not complete the GPU probe. This does **not** necessarily mean the startup task failed.

The agent probes Windows Plug and Play each time `/` or `/status` is requested, so you can query it again after the GPU driver has initialized.

## Allow access from a monitoring host

By default, the agent listens on `0.0.0.0:38080` and does not require HTTP authentication. If another machine (for example, Home Assistant or a Proxmox host) needs to query it, create a Windows Firewall rule restricted to that machine's IP address.

Run PowerShell as Administrator and replace `192.0.2.10` with the actual monitoring host address:

```powershell
New-NetFirewallRule -DisplayName 'Windows GPU Availability Agent' -Direction Inbound -Action Allow -Protocol TCP -LocalPort 38080 -RemoteAddress '192.0.2.10'
```

Do not expose TCP port `38080` to untrusted networks or the public Internet.

## Update the executable

When a new release is available:

1. Download the new `windows-gpu-availability-agent.exe`.
2. Open PowerShell as Administrator.
3. Stop the scheduled task, replace the installed executable, and start the task again:

```powershell
$taskName = 'Windows GPU Availability Agent'
$installDir = Join-Path $env:ProgramFiles 'WindowsGpuAvailabilityAgent'
$sourceExe = Join-Path $env:USERPROFILE 'Downloads\windows-gpu-availability-agent.exe'
$exe = Join-Path $installDir 'windows-gpu-availability-agent.exe'

Stop-ScheduledTask -TaskName $taskName -ErrorAction SilentlyContinue
Copy-Item -LiteralPath $sourceExe -Destination $exe -Force
Unblock-File -LiteralPath $exe
Start-ScheduledTask -TaskName $taskName
```

## Uninstall

To stop automatic startup and remove the installed executable, run PowerShell as Administrator:

```powershell
$taskName = 'Windows GPU Availability Agent'
$installDir = Join-Path $env:ProgramFiles 'WindowsGpuAvailabilityAgent'

Stop-ScheduledTask -TaskName $taskName -ErrorAction SilentlyContinue
Unregister-ScheduledTask -TaskName $taskName -Confirm:$false -ErrorAction SilentlyContinue
Remove-Item -LiteralPath $installDir -Recurse -Force -ErrorAction SilentlyContinue

# Remove this rule only if you created it for this agent.
Remove-NetFirewallRule -DisplayName 'Windows GPU Availability Agent' -ErrorAction SilentlyContinue
```

## Troubleshooting

### The task is running, but the HTTP endpoint does not respond

- Confirm that the task's state is `Running`.
- Check whether another process is already listening on port `38080`:

  ```powershell
  Get-NetTCPConnection -LocalPort 38080 -State Listen -ErrorAction SilentlyContinue
  ```

- If you previously launched the executable manually, stop that process and start the scheduled task again.

### `/healthz` works, but `/status` returns HTTP 503

The agent is running, but Windows has not reported a ready GPU matching the current selection. Check the GPU in Device Manager, confirm that its driver is loaded, and query `/status` again after initialization.

### The task does not start after reboot

Open **Task Scheduler** (`taskschd.msc`), find **Windows GPU Availability Agent**, and inspect **Last Run Result** and the task history. Confirm that the trigger is **At startup** and that the task is enabled.
