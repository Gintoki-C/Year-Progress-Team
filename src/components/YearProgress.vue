<template>
  <!-- 可拖拽的容器 -->
  <div class="container" @mousedown="handleDragStart" @mouseup="handleDragEnd" @mouseleave="handleDragEnd">
    <!-- iOS风格进度面板 -->
    <div class="progress-panel" :class="currentViewMode + '-view'" @wheel="handleWheel">
      <!-- 点阵区域 -->
      <div class="dot-grid">
        <div v-for="(dot, index) in totalDots" :key="index" class="dot" :class="{
          'dot-active': index < completedDots,
          'dot-current': index === completedDots,
          'dot-inactive': index > completedDots
        }"></div>
      </div>

      <!-- 进度文本 -->
      <div class="progress-info">
        <span class="progress-percent">{{ progress }}%</span>
        <span class="progress-days">{{ timeLeftText }}</span>
        <span class="progress-year">{{ timeUnitText }}</span>
      </div>

      <!-- 关闭按钮 -->
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'

// 视图模式枚举
const VIEW_MODES = {
  YEAR: 'year',
  MONTH: 'month',
  WEEK: 'week'
}

// 当前视图模式
const currentViewMode = ref(VIEW_MODES.YEAR)

// 年份和日期计算
const currentYear = ref(new Date().getFullYear())
const currentMonth = ref(new Date().getMonth() + 1)
// 计算当前是第几周（ISO标准，周一为一周的开始）
const getWeekNumber = (date) => {
  const d = new Date(Date.UTC(date.getFullYear(), date.getMonth(), date.getDate()));
  const dayNum = d.getUTCDay() || 7;
  d.setUTCDate(d.getUTCDate() + 4 - dayNum);
  const yearStart = new Date(Date.UTC(d.getUTCFullYear(), 0, 1));
  return Math.ceil(((d - yearStart) / 86400000 + 1) / 7);
}

const currentWeek = ref(getWeekNumber(new Date()))

const isLeapYear = ref(
  (currentYear.value % 4 === 0 && currentYear.value % 100 !== 0) ||
  currentYear.value % 400 === 0
)

// 根据视图模式计算总时间单位和当前进度
const totalUnits = computed(() => {
  switch (currentViewMode.value) {
    case VIEW_MODES.YEAR:
      return isLeapYear.value ? 366 : 365
    case VIEW_MODES.MONTH:
      return new Date(currentYear.value, currentMonth.value, 0).getDate()
    case VIEW_MODES.WEEK:
      return 7
    default:
      return 365
  }
})

const currentUnit = computed(() => {
  const now = new Date()
  switch (currentViewMode.value) {
    case VIEW_MODES.YEAR:
      const startOfYear = new Date(now.getFullYear(), 0, 1)
      return Math.floor((now.getTime() - startOfYear.getTime()) / (1000 * 60 * 60 * 24)) + 1
    case VIEW_MODES.MONTH:
      return now.getDate()
    case VIEW_MODES.WEEK:
      return now.getDay() === 0 ? 7 : now.getDay() // 周日为7，周一为1
    default:
      return 1
  }
})

const progress = computed(() => Math.round((currentUnit.value / totalUnits.value) * 100))
const unitsLeft = computed(() => totalUnits.value - currentUnit.value)

// 根据视图模式显示不同的文本
const timeLeftText = computed(() => {
  switch (currentViewMode.value) {
    case VIEW_MODES.YEAR:
      return `${unitsLeft.value} 天剩余`
    case VIEW_MODES.MONTH:
      return `${unitsLeft.value} 天剩余`
    case VIEW_MODES.WEEK:
      return `${unitsLeft.value} 天剩余`
    default:
      return `${unitsLeft.value} 天剩余`
  }
})

const timeUnitText = computed(() => {
  switch (currentViewMode.value) {
    case VIEW_MODES.YEAR:
      return `${currentYear.value} 年`
    case VIEW_MODES.MONTH:
      return `${currentYear.value} 年 ${currentMonth.value} 月`
    case VIEW_MODES.WEEK:
      return `${currentYear.value} 年 第${currentWeek.value}周`
    default:
      return `${currentYear.value} 年`
  }
})

// 点阵配置（根据视图模式调整）
const totalDots = computed(() => {
  switch (currentViewMode.value) {
    case VIEW_MODES.YEAR:
      return 364 // 13×28=364，适配365/366天
    case VIEW_MODES.MONTH:
      return 35  // 7×5=35，适配最多31天
    case VIEW_MODES.WEEK:
      return 7   // 7天
    default:
      return 364
  }
})

const completedDots = computed(() => {
  const completed = Math.floor((currentUnit.value / totalUnits.value) * totalDots.value)
  return Math.min(completed, totalDots.value)
})

// 鼠标滚轮切换视图
const handleWheel = (e) => {
  e.preventDefault()
  
  // 根据滚轮方向切换视图模式
  if (e.deltaY > 0) {
    // 向下滚动，切换到更小的时间单位
    switch (currentViewMode.value) {
      case VIEW_MODES.YEAR:
        currentViewMode.value = VIEW_MODES.MONTH
        break
      case VIEW_MODES.MONTH:
        currentViewMode.value = VIEW_MODES.WEEK
        break
      case VIEW_MODES.WEEK:
        currentViewMode.value = VIEW_MODES.YEAR // 循环回到年视图
        break
    }
  } else {
    // 向上滚动，切换到更大的时间单位
    switch (currentViewMode.value) {
      case VIEW_MODES.YEAR:
        currentViewMode.value = VIEW_MODES.WEEK // 循环到周视图
        break
      case VIEW_MODES.MONTH:
        currentViewMode.value = VIEW_MODES.YEAR
        break
      case VIEW_MODES.WEEK:
        currentViewMode.value = VIEW_MODES.MONTH
        break
    }
  }
  
  // 切换视图后重新定位窗口到托盘附近
  if (window.electronAPI && window.electronAPI.repositionToTray) {
    // 使用setTimeout确保DOM更新完成后再重新定位窗口
    setTimeout(() => {
      window.electronAPI.repositionToTray(currentViewMode.value)
    }, 50)
  }
}

// ========== 修复：窗口拖拽实现 ==========
let isDragging = ref(false)

// 拖拽开始
const handleDragStart = (e) => {
  isDragging.value = true
  // 发送鼠标初始位置给主进程
  window.electronAPI.startDrag({
    x: e.clientX,
    y: e.clientY
  })

  // 监听鼠标移动（全局监听，即使鼠标移出窗口也能拖拽）
  document.addEventListener('mousemove', handleDragMove)
}

// 拖拽中
const handleDragMove = (e) => {
  if (isDragging.value) {
    window.electronAPI.moveDrag({
      x: e.clientX,
      y: e.clientY
    })
  }
}

// 拖拽结束
const handleDragEnd = () => {
  if (isDragging.value) {
    isDragging.value = false
    window.electronAPI.endDrag()
    document.removeEventListener('mousemove', handleDragMove)
  }
}

// 每小时更新一次进度
let updateTimer = null
onMounted(() => {
  updateTimer = setInterval(() => {
    // 更新所有时间相关数据
    const now = new Date()
    currentYear.value = now.getFullYear()
    currentMonth.value = now.getMonth() + 1
    currentWeek.value = getWeekNumber(now)
    
    // 重新计算闰年状态
    isLeapYear.value = (currentYear.value % 4 === 0 && currentYear.value % 100 !== 0) || currentYear.value % 400 === 0
  }, 3600000) // 1小时更新一次
})

onUnmounted(() => {
  if (updateTimer) clearInterval(updateTimer)
  // 移除事件监听，防止内存泄漏
  document.removeEventListener('mousemove', handleDragMove)
})
</script>

<style scoped>
/* 基础容器 */
.container {
  overflow: hidden !important;
  width: 280px;
  height: 100%;
  display: flex;
  justify-content: center;
  align-items: center;
  /* cursor: move; */
}

/* iOS风格进度面板 */
.progress-panel {
  width: 280px;
  height: auto;
  min-height: 320px;
  background: #1c1c1e;
  border-radius: 28px;
  box-sizing: border-box;
  position: absolute;
  bottom: 0;
  padding: 24px;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
}

/* 点阵网格 - 根据视图模式自适应 */
.dot-grid {
  display: grid;
  gap: 6px;
  margin-bottom: 24px;
}

/* 年视图：13列 × 28行 = 364个点 */
.progress-panel.year-view .dot-grid {
  grid-template-columns: repeat(13, 1fr);
}

/* 月视图：7列 × 5行 = 35个点 */
.progress-panel.month-view .dot-grid {
  grid-template-columns: repeat(7, 1fr);
}

/* 周视图：7列 × 1行 = 7个点 */
.progress-panel.week-view .dot-grid {
  grid-template-columns: repeat(7, 1fr);
}

/* 点阵样式 */
.dot {
  width: 12px;
  height: 12px;
  border-radius: 50%;
  transition: all 0.5s ease;
}

.dot-active {
  background: #ffffff;
}

.dot-current {
  background: #ff9500;
  transform: scale(1.2);
}

.dot-inactive {
  background: #3a3a3c;
}

/* 进度文本 */
.progress-info {
  text-align: center;
  color: #fff;
  font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
}

.progress-percent {
  font-size: 28px;
  font-weight: 600;
  display: block;
  margin-bottom: 8px;
}

.progress-days {
  font-size: 14px;
  color: #8e8e93;
  display: block;
  margin-bottom: 4px;
}

.progress-year {
  font-size: 12px;
  color: #636366;
}

/* 关闭按钮 */
.close-btn {
  position: absolute;
  top: 16px;
  right: 16px;
  width: 24px;
  height: 24px;
  border: none;
  background: rgba(255, 255, 255, 0.1);
  color: #fff;
  border-radius: 50%;
  font-size: 16px;
  cursor: pointer;
  display: flex;
  justify-content: center;
  align-items: center;
  padding: 0;
}

.close-btn:hover {
  background: rgba(255, 255, 255, 0.2);
}
</style>
