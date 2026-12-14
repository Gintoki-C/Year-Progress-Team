# 年度进度助手（纯 Go 原生版）

![年度进度助手图标](assets/icon.png)

由 Electron 版 `year-progress-app` 迁移而来的 Windows 桌面程序，用于常驻显示年 / 月 / 周进度。

界面完全用 Win32 + GDI+ 绘制，不依赖 WebView2 / Chromium / 前端框架，常驻内存约为原版的十分之一。

![年视图主面板](assets/year-view.png)

## 功能

- 无边框、逐像素透明、置顶的进度面板，默认停靠在屏幕右下角
- 点阵进度 + 百分比 + 剩余天数，每 30 秒自动刷新
- 鼠标滚轮切换年 / 月 / 周视图，窗口高度随之调整（740 / 540 / 420），底边保持不动
- 面板任意位置按住拖动窗口（`WM_NCHITTEST` → `HTCAPTION`）
- 托盘图标为圆角方形：**灰色进度环显示已到下班时间的已用比例，橙色环显示未用比例**（随时间流逝橙色逐步缩短），鼠标悬停显示 `12月剩余 20 天 · 35%` 提示
- 鼠标移入托盘图标自动在图标上方 8px 展开面板，移开 300ms 后收起（复刻 Electron 版悬停行为）
- 托盘左键单击切换显示/隐藏；右键弹出**自绘**菜单（显示窗口 / 开机自启 / 退出），支持悬停高亮
- 启动时自动把托盘图标固定到任务栏可见区域（写入 `NotifyIconSettings` 的 `IsPromoted`），避免落入 Win11 溢出区
- 窗口失焦 300ms 后自动隐藏到托盘
- 单实例运行（再次启动会唤出已有窗口）
- 高 DPI 感知（Per-Monitor V2），按系统缩放自适应
- 开机自启（HKCU Run 注册表项 `YearProgressNative`，可在托盘菜单关闭）

## 实测资源占用

同一台机器（Windows 11，2560×1440，100% 缩放）：

| 指标 | 原生版 | Wails 版 | Electron 版 |
| --- | --- | --- | --- |
| 可执行文件 | 2.0 MB | 12.3 MB | 176 MB |
| 私有提交内存 | 约 47 MB | 约 140 MB | 约 170 MB |
| 工作集 | 约 21 MB | 约 326 MB（7 进程） | 约 297 MB（4 进程） |
| 进程数 | 1 | 7 | 4 |

任务管理器「内存」列显示的是工作集，约 21 MB；私有提交中约一半是未驻留的分页内存。

## 构建

```powershell
go build -ldflags "-s -w -H windowsgui" -o "dist\年度进度助手.exe" .
```

只支持 Windows（`//go:build windows`）。`-H windowsgui` 必须保留，否则会以控制台子系统构建、运行时弹出 cmd 窗口。

## 目录

```
year-progress-wails/
├── main.go                    # 入口：DPI、单实例、GDI+、窗口、托盘、消息循环
├── app.go                     # 视图状态、进度计算、面板尺寸/配色常量
├── window_windows.go          # 窗口创建、消息循环、拖拽/滚轮/失焦隐藏、退出
├── render_windows.go          # 分层窗口渲染：DIB + GDI+ 绘制点阵与文字
├── gdiplus_windows.go         # GDI+ syscall 封装、圆角多边形、字体与文本
├── winapi_windows.go          # user32/gdi32/kernel32 封装与结构体
├── tray_windows.go            # 自研托盘：Shell_NotifyIcon、边框环图标、悬停轮询、tooltip
├── menu_windows.go            # 自绘托盘右键菜单（分层窗口，无系统菜单模态循环）
├── promotion_windows.go       # 自动把托盘图标固定到任务栏（IsPromoted）
├── autostart_*.go             # 开机自启（HKCU Run）
├── singleinstance_windows.go  # 单实例互斥
└── assets/                    # icon.ico 备用图标；icon.png、year-view.png 截图
```

## 实现要点

- **透明窗口**：`WS_EX_LAYERED` + `CreateDIBSection`(32bpp) + `GdipCreateBitmapFromScan0(PARGB)` 共享像素内存 + `UpdateLayeredWindow(ULW_ALPHA)`。
- **GDI+ 调用约定**：全程 `syscall` 调 `gdiplus.dll`，只用整数参数 API（`GdipFillEllipseI`、`GdipAddPathPolygonI`），文字用 `GdipCreateFontFromLogfontW` + `GdipDrawString`（RectF 指针），避免 x64 浮点寄存器传参问题。
- **圆角面板**：四角各 12 段圆弧采样成多边形，抗锯齿填充。
- **托盘**：`Shell_NotifyIconW` 自建托盘（V4），图标用 GDI+ 32×32 绘制：圆角方形 + 带宽填充的边框顺时针进度环（08:30–17:30 灰色已环 + 橙色未用环），转 `HICON`；悬停用 150ms 轮询 `Shell_NotifyIconGetRect` 图标矩形，配合 `WindowFromPoint` 过滤溢出按钮误判。
- **右键菜单**：不用 `TrackPopupMenu`（其模态消息循环在 Go 回调中会卡死进程），改为分层窗口自绘菜单，100ms 轮询鼠标位置/按键实现点击外部或 ESC 关闭。
- **跨线程**：托盘回调只做窗口操作入队，所有 GDI+ 绘制都在 UI 线程消息循环内执行。

## 迁移提示

- 旧 Electron 版的自启项（`年度进度助手`、`electron`）仍指向旧项目路径，如不再使用请手动删除：
  ```powershell
  Remove-ItemProperty "HKCU:\Software\Microsoft\Windows\CurrentVersion\Run" -Name "年度进度助手"
  Remove-ItemProperty "HKCU:\Software\Microsoft\Windows\CurrentVersion\Run" -Name "electron"
  ```
- 已自动清理失效的 `YearProgressWails` 自启项；当前使用 `YearProgressNative`。
- 自启项记录的是 exe 绝对路径，移动 `dist\年度进度助手.exe` 后需在托盘菜单里重新开关一次开机自启。
