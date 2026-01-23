const { app, BrowserWindow, screen, ipcMain, Tray, Menu, nativeImage } = require('electron');
const fs = require('fs');
const AutoLaunch = require('auto-launch');
const path = require('path');
const os = require('os');

let mainWindow = null;
let tray = null;
let dragPosition = null;
let hideTrayTimer = null;
let isTrayHover = false;
let cursorMonitorInterval = null;
let lastTrayBounds = null;
const CURSOR_CHECK_INTERVAL = 150; // ms
const OUTSIDE_THRESHOLD = 4; // 连续次数达到则隐藏

function scheduleTrayHide(delay = 300) {
    if (hideTrayTimer) clearTimeout(hideTrayTimer);
    hideTrayTimer = setTimeout(() => {
        // 如果托盘和窗口都没有被悬停或聚焦，则隐藏窗口
        if (!isTrayHover && mainWindow && !mainWindow.isFocused()) {
            try { mainWindow.hide(); } catch (e) {}
        }
    }, delay);
}

function cancelTrayHide() {
    if (hideTrayTimer) {
        clearTimeout(hideTrayTimer);
        hideTrayTimer = null;
    }
    stopCursorMonitor();
}

function startCursorMonitor(trayBounds) {
    stopCursorMonitor();
    lastTrayBounds = trayBounds || null;
    let outsideCount = 0;
    cursorMonitorInterval = setInterval(() => {
        try {
            const pt = screen.getCursorScreenPoint();
            const winBounds = mainWindow ? mainWindow.getBounds() : null;
            const inTray = lastTrayBounds && pointInBounds(pt, lastTrayBounds);
            const inWin = winBounds && pointInBounds(pt, winBounds);
            if (!inTray && !inWin) {
                outsideCount++;
            } else {
                outsideCount = 0;
            }
            if (outsideCount >= OUTSIDE_THRESHOLD) {
                stopCursorMonitor();
                try { if (mainWindow) mainWindow.hide(); } catch (e) {}
            }
        } catch (e) {
            // ignore
        }
    }, CURSOR_CHECK_INTERVAL);
}

function stopCursorMonitor() {
    if (cursorMonitorInterval) {
        clearInterval(cursorMonitorInterval);
        cursorMonitorInterval = null;
        lastTrayBounds = null;
    }
}

function pointInBounds(pt, bounds) {
    return pt.x >= bounds.x && pt.x <= bounds.x + bounds.width && pt.y >= bounds.y && pt.y <= bounds.y + bounds.height;
}

function positionWindowNearTray(trayBounds) {
    if (!mainWindow || !trayBounds) return;
    try {
        const winBounds = mainWindow.getBounds();
        const display = screen.getDisplayNearestPoint({ x: trayBounds.x, y: trayBounds.y });
        const area = display.workArea;
        let x = Math.round(trayBounds.x + (trayBounds.width / 2) - (winBounds.width / 2));
        let y = Math.round(trayBounds.y - winBounds.height - 8);
        // 如果上方放不下则放在下方
        if (y < area.y) {
            y = Math.round(trayBounds.y + trayBounds.height + 8);
        }
        // 限制不超出屏幕
        if (x < area.x) x = area.x;
        if (x + winBounds.width > area.x + area.width) x = area.x + area.width - winBounds.width;
        mainWindow.setPosition(x, y, false);
    } catch (e) {}
}

// 创建窗口
function createWindow() {
    const { width, height } = screen.getPrimaryDisplay().workAreaSize;

    // ========== 核心修改：窗口尺寸和面板尺寸完全匹配 ==========
    const windowWidth = 280;  // 和progress-panel宽度一致
    const windowHeight = 740; // 初始高度

    mainWindow = new BrowserWindow({
        width: windowWidth,     // 原320 → 280
        height: windowHeight,   // 原480 → 420
        minWidth: windowWidth,  // 最小宽度固定
        minHeight: 320,         // 最小高度为面板最小高度
        maxWidth: windowWidth,  // 最大宽度固定
        // 调整窗口位置（仍在右下角，适配新尺寸）
        x: width - windowWidth - 30,
        y: height - windowHeight - 30,
        frame: false, // 隐藏窗口边框
        transparent: true, // 透明背景
        alwaysOnTop: true, // 置顶显示
        resizable: true, // 允许调整大小以适应内容
        skipTaskbar: true, // 不在任务栏显示
        // 新增：禁用窗口内边距
        webPreferences: {
            preload: path.join(__dirname, 'preload.js'),
            contextIsolation: true, // 开启上下文隔离
            nodeIntegration: false,
            sandbox: false
        },
        scrollBounce: false
    });

    // 加载页面
    if (process.env.VITE_DEV_SERVER_URL) {
        mainWindow.loadURL(process.env.VITE_DEV_SERVER_URL);
        // mainWindow.webContents.openDevTools() // 开发环境打开调试工具
    } else {
        mainWindow.loadFile(path.join(__dirname, '../dist/index.html'));
    }

    // 开启开机自启动
    const autoLauncher = new AutoLaunch({
        name: '年度进度助手',
        path: app.getPath('exe'),
    });
    autoLauncher.enable().catch((err) => console.log('自启动配置失败:', err));

    // 窗口拖拽实现
    ipcMain.on('drag-start', (e, pos) => {
        const winPosition = mainWindow.getPosition();
        dragPosition = {
            x: pos.x - winPosition[0],
            y: pos.y - winPosition[1]
        };
    });
    ipcMain.on('drag-move', (e, pos) => {
        if (dragPosition) {
            mainWindow.setPosition(
                pos.x - dragPosition.x,
                pos.y - dragPosition.y
            );
        }
    });
    ipcMain.on('drag-end', () => {
        dragPosition = null;
    });

    // ========== 新增：最小化到托盘逻辑 ==========
    // 监听关闭窗口事件（改为隐藏窗口到托盘）
    ipcMain.on('window-close', () => {
        if (mainWindow) mainWindow.hide(); // 隐藏窗口而非关闭
    });

    // 重新定位窗口到托盘附近（带视图模式和高�的）
    ipcMain.on('reposition-to-tray', (event, viewMode, height) => {
        try {
            const trayBounds = tray.getBounds();
            // 先调整窗口大小（使用当前视图模式的高度）
            if (height && mainWindow) {
                const currentBounds = mainWindow.getBounds();
                mainWindow.setSize(currentBounds.width, height);
            }
            positionWindowNearTray(trayBounds);
        } catch (e) {
            // 如果获取托盘位置失败，使用默认位置
            console.log('重新定位窗口失败:', e);
        }
    });

    // 创建系统托盘
    createTray();

    // 防止全部窗口关闭时退出应用
    mainWindow.on('close', (e) => {
        if (app.quitting) return;
        e.preventDefault();
        mainWindow.hide();
    });

    // 最小化时也隐藏到托盘（确保用户点击最小化或程序触发最小化时不会出现在任务栏）
    mainWindow.on('minimize', (e) => {
        e.preventDefault();
        mainWindow.hide();
    });
    // 窗口获得焦点时取消隐藏定时器，失去焦点时触发延迟隐藏
    mainWindow.on('focus', () => {
        cancelTrayHide();
    });
    mainWindow.on('blur', () => {
        scheduleTrayHide();
    });
}

// ========== 新增：创建托盘函数 ==========
function createTray() {
    const iconPath = path.join(__dirname, '../public/icon.ico');

    let trayIcon = null;
    try {
        if (fs.existsSync(iconPath)) {
            trayIcon = nativeImage.createFromPath(iconPath);
        } else {
            // 回退到空图像，避免因图标不存在导致的异常
            trayIcon = nativeImage.createEmpty();
        }
    } catch (e) {
        trayIcon = nativeImage.createEmpty();
    }

    tray = new Tray(trayIcon);
    tray.setToolTip('年度进度助手');

    // 托盘右键菜单
    const contextMenu = Menu.buildFromTemplate([
        {
            label: '显示窗口',
            click: () => {
                mainWindow.show();
                mainWindow.focus();
            }
        },
        {
            label: '退出',
            click: () => {
                app.quitting = true;
                app.quit();
            }
        }
    ]);

    // 设置托盘菜单
    tray.setContextMenu(contextMenu);

    // 鼠标移入托盘显示窗口（并取消隐藏），并贴合到托盘位置
    tray.on('mouse-enter', () => {
        isTrayHover = true;
        cancelTrayHide();
        stopCursorMonitor();
        try {
            const tb = tray.getBounds();
            positionWindowNearTray(tb);
            if (mainWindow) {
                mainWindow.show();
                mainWindow.focus();
            }
        } catch (e) {
            if (mainWindow) {
                mainWindow.show();
                mainWindow.focus();
            }
        }
    });

    // 鼠标移出托盘后延迟隐藏（若未切换到窗口），并开启游标监控以确保在移入窗口时不隐藏
    tray.on('mouse-leave', () => {
        isTrayHover = false;
        try {
            const tb = tray.getBounds();
            scheduleTrayHide();
            startCursorMonitor(tb);
        } catch (e) {
            scheduleTrayHide();
            startCursorMonitor(null);
        }
    });

    // 点击托盘图标切换窗口显示/隐藏
    tray.on('click', () => {
        try {
            if (mainWindow.isVisible()) {
                mainWindow.hide();
            } else {
                const tb = tray.getBounds();
                positionWindowNearTray(tb);
                mainWindow.show();
                mainWindow.focus();
            }
        } catch (e) {
            if (mainWindow.isVisible()) {
                mainWindow.hide();
            } else {
                mainWindow.show();
                mainWindow.focus();
            }
        }
    });
}

// 应用就绪
app.whenReady().then(() => {
    createWindow();

    app.on('activate', () => {
        if (BrowserWindow.getAllWindows().length === 0) createWindow();
    });
});

// 关闭所有窗口退出应用（macOS除外）
app.on('window-all-closed', () => {
    if (process.platform !== 'darwin') {
        app.quitting = true;
        app.quit();
    }
});

// 禁止应用多开
const gotTheLock = app.requestSingleInstanceLock();
if (!gotTheLock) {
    app.quit();
}
