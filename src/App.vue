<template>
  <div id="app">
    <YearProgress />
  </div>
</template>

<script setup>
import YearProgress from './components/YearProgress.vue'
</script>

<style>
/* ========== 核心：全局禁用滚动条 ========== */
* {
  margin: 0;
  padding: 0;
  /* 禁用所有元素的滚动条 */
  overflow: hidden !important;
}

/* 兼容不同浏览器的滚动条隐藏 */
::-webkit-scrollbar {
  display: none !important;
  width: 0 !important;
  height: 0 !important;
}

html,
body {
  scrollbar-width: none !important;
  /* Firefox */
  -ms-overflow-style: none !important;
  /* IE/Edge */
}

body {
  background: transparent;
}

#app {
  font-family: Avenir, Helvetica, Arial, sans-serif;
  -webkit-font-smoothing: antialiased;
  -moz-osx-font-smoothing: grayscale;
  display: flex;
  justify-content: center;
  align-items: center;
  height: 70%;
  /* 确保容器无滚动 */
  overflow: hidden !important;
}
</style>
