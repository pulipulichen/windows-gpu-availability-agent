# Changelog

## v0.1.0 — 2026-12-13

- 新增 Windows x64 單檔 EXE 與 TCP 38080 的健康及 GPU 狀態 API。
- 透過 Windows PnP 檢查已存在且正常啟動的 PCI 顯示卡，可指定透通顯卡的裝置 ID。
- 新增開機排程部署步驟，以及 GitHub 託管 Windows runner 的編譯、API 驗證和直接發布。[Release](https://github.com/pulipulichen/windows-gpu-availability-agent/releases/tag/v0.1.0)
- Windows runner 已通過編譯與兩個 API 的驗證，並上傳 6,404,096 位元組的 EXE。此次執行的 Actions artifacts 為 0。[工作流程紀錄](https://github.com/pulipulichen/windows-gpu-availability-agent/actions/runs/49063021212)
- 仍待在目標 Windows VM 驗證開機排程及實體透通顯卡。
