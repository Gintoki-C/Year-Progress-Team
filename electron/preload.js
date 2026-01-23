const { contextBridge, ipcRenderer } = window.electronAPI || {};

// 视图对应的窗口高度配置
const VIEW_HEIGHTS = {
  year: 740,
  month: 540,
  week: 420
};

// 暴露API给渲染进程
contextBridge.exposeInMainWorld('electronAPI', {
    // 窗口拖拽相关
    startDrag: (pos) => ipcRenderer.send('drag-start', pos),
    moveDrag: (pos) => ipcRenderer.send('drag-move', pos),
    endDrag: () => ipcRenderer.send('drag-end'),
    // 关闭窗口
    closeWindow: () => ipcRenderer.send('window-close'),
    // 重新定位窗口到托盘附近（带高度参数）
    repositionToTray: (viewMode) => ipcRenderer.send('reposition-to-tray', viewMode, VIEW_HEIGHTS[viewMode] || 420)
});
