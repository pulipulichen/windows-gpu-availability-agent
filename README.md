# Windows GPU Availability Agent

在 Windows 開機時啟動，透過 TCP 38080 回報 Windows 是否有已啟動的 PCI 顯示卡。適合從 Proxmox 主機或監控服務檢查 Windows VM 的 GPU 透通狀態。

## 下載與部署

從 [GitHub Releases](https://github.com/pulipulichen/windows-gpu-availability-agent/releases) 下載 `windows-gpu-availability-agent.exe`。這是獨立的 Windows x64 執行檔。雙擊即可先手動試跑，或在 PowerShell 裡執行 `.\windows-gpu-availability-agent.exe`。註冊開機工作前請先關閉手動啟動的程式，避免占用同一埠。

在下載目錄開啟**系統管理員 PowerShell**，執行以下指令。工作使用 Local Service 帳戶，在系統開機時啟動，即使沒有使用者登入也能回報。

```powershell
$task = 'Windows GPU Availability Agent'
$dir = Join-Path $env:ProgramFiles 'WindowsGpuAvailabilityAgent'
$exe = Join-Path $dir 'windows-gpu-availability-agent.exe'
if ((Get-ScheduledTask -TaskName $task -ErrorAction SilentlyContinue).State -eq 'Running') {
    Stop-ScheduledTask -TaskName $task -ErrorAction Stop
}
New-Item -ItemType Directory -Path $dir -Force -ErrorAction Stop | Out-Null
Copy-Item .\windows-gpu-availability-agent.exe -Destination $exe -Force -ErrorAction Stop
Unblock-File -LiteralPath $exe -ErrorAction Stop

# 如需鎖定透通卡，填入其 PCI 裝置執行個體 ID 或前綴。
$gpuId = ''
$action = if ($gpuId) {
    New-ScheduledTaskAction -Execute $exe -Argument "-gpu-id `"$gpuId`""
} else {
    New-ScheduledTaskAction -Execute $exe
}
$trigger = New-ScheduledTaskTrigger -AtStartup
$principal = New-ScheduledTaskPrincipal -UserId 'NT AUTHORITY\LOCAL SERVICE' -LogonType ServiceAccount
$settings = New-ScheduledTaskSettingsSet -ExecutionTimeLimit ([TimeSpan]::Zero) -RestartCount 3 -RestartInterval (New-TimeSpan -Minutes 1) -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries
Register-ScheduledTask -TaskName $task -Action $action -Trigger $trigger -Principal $principal -Settings $settings -Force -ErrorAction Stop | Out-Null
Start-ScheduledTask -TaskName $task
```

在「裝置管理員 → 顯示卡 → 內容 → 詳細資料 → 裝置執行個體路徑」可找到 ID。若 VM 有多張顯示卡，可將 `$gpuId` 設為例如 `PCI\VEN_10DE&DEV_2684`，或使用完整 ID 識別其中一張。

預設監聽 `0.0.0.0:38080`，HTTP 無驗證。跨主機查詢時，請在 Windows 防火牆只允許監控主機 IP 連入 TCP 38080。例如將以下命令的 IP 改成監控主機的位址後執行。只需本機查詢時，可在啟動參數加入 `-listen 127.0.0.1:38080`。

```powershell
New-NetFirewallRule -DisplayName 'Windows GPU Availability Agent' -Direction Inbound -Action Allow -Protocol TCP -LocalPort 38080 -RemoteAddress '192.0.2.10'
```

## HTTP API

- `GET /healthz` 回傳 HTTP 200 與 `{"status":"running"}`，表示程式正在執行。
- `GET /status` 回傳 `ready`（HTTP 200）、`missing_gpu`（HTTP 503）或 `probe_error`（HTTP 503），另包含 `gpuAvailable` 和符合條件的 `adapters` 清單。清單包含裝置 ID、驅動服務及裝置問題代碼，便於排查。

```powershell
curl.exe -i http://127.0.0.1:38080/healthz
curl.exe -i http://127.0.0.1:38080/status
```

每次查詢都透過 Windows Plug and Play 重新列舉目前存在的顯示卡。預設偵測 NVIDIA、AMD 或 Intel 的 PCI 顯示卡。合格的顯示卡須已啟動、沒有 PnP 問題，且使用 Microsoft Basic Display Driver 以外的驅動服務。`ready` 表示 Windows 驅動層已啟動，未測量 VRAM 或驗證 CUDA 等運算工作負載。

## 發布

更新 `main` 的 `VERSION` 會觸發發行。GitHub 託管的 `windows-2022` runner 會編譯並啟動 EXE 確認兩個 API，再將 EXE 上傳到對應版本的 GitHub Release。手動執行工作流程可重試尚未發布的版本。
