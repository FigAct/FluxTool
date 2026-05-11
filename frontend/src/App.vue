<script lang="ts" setup>
import {useI18n} from 'vue-i18n'
import { computed } from 'vue';
import { useRouter, useRoute } from 'vue-router';
import HomeIcon from './components/icons/HomeIcon.vue';
import UserIcon from './components/icons/UserIcon.vue';
import SettingsIcon from './components/icons/SettingsIcon.vue';

const router = useRouter();
const route = useRoute();

const {t, locale} = useI18n()

// 语言切换
const languages = [
  { code: 'zh-CN', label: '中文' },
  { code: 'en', label: 'EN' },
  { code: 'ja', label: '日本語' }
]
const currentLang = computed(() => languages.find(l => l.code === locale.value)?.label || '中文')
const switchLang = () => {
  const currentIndex = languages.findIndex(l => l.code === locale.value)
  const nextIndex = (currentIndex + 1) % languages.length
  locale.value = languages[nextIndex].code
}

// 导航配置
const menuItems = computed(() => [
  { id: 'home', path: '/home', label: t('nav.home'), icon: HomeIcon },
  { id: 'profile', path: '/profile', label: t('nav.profile'), icon: UserIcon },
  { id: 'settings', path: '/settings', label: t('nav.settings'), icon: SettingsIcon },
  { id: 'hollow', path: '/hollow', label: t('nav.hollow'), icon: SettingsIcon },
]);

// 当前页面标题
const currentPageLabel = computed(() => {
  const current = menuItems.value.find(item => route.path.startsWith(item.path));
  return current?.label || t('app.title');
});

// 切换页面
const navigateTo = (path: string) => {
  router.push(path);
};

// 是否激活
const isActive = (path: string) => {
  return route.path.startsWith(path);
};
</script>

<template>
  <div class="app-wrapper">
    <!-- 侧边栏 -->
    <aside class="sidebar">
      <div class="logo-section">
        <div class="logo-box">
          <img src="./assets/images/logo.png" alt="Logo" class="logo-img" />
        </div>
        <h1 class="app-title">{{ t('app.title') }}</h1>
      </div>

      <nav class="nav-menu">
        <button
          v-for="item in menuItems"
          :key="item.id"
          class="nav-item"
          :class="{ active: isActive(item.path) }"
          @click="navigateTo(item.path)"
        >
          <component :is="item.icon" class="nav-icon" />
          <span class="nav-label">{{ item.label }}</span>
          <div class="active-indicator" v-if="isActive(item.path)" />
        </button>
      </nav>

      <div class="sidebar-footer">
        <div class="user-card">
          <div class="avatar">U</div>
          <div class="user-info">
            <span class="user-name">{{ t('user.name') }}</span>
            <span class="user-status">{{ t('user.online') }}</span>
          </div>
        </div>
      </div>
    </aside>

    <!-- 主内容区 -->
    <main class="main-content">
      <!-- 顶部栏 -->
      <header class="top-bar">
        <div class="breadcrumb">
          <span class="current-page">{{ currentPageLabel }}</span>
        </div>
        <div class="actions">
          <button class="lang-switch" @click="switchLang">
            {{ currentLang }}
          </button>
          <button class="icon-btn">
            <span class="notification-dot"></span>
            <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <path d="M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9"></path>
              <path d="M13.73 21a2 2 0 0 1-3.46 0"></path>
            </svg>
          </button>
        </div>
      </header>

      <!-- 页面内容（路由视图） -->
      <div class="page-container">
        <router-view v-slot="{ Component }">
          <keep-alive>
            <component :is="Component" />
          </keep-alive>
        </router-view>
      </div>
    </main>
  </div>
</template>

<style>
/* 基础样式重置 */
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

/* 应用容器 */
.app-wrapper {
  width: 100vw;
  height: 100vh;
  display: flex;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
  overflow: hidden;
}

/* 侧边栏 */
.sidebar {
  width: 260px;
  height: 100%;
  background: rgba(255, 255, 255, 0.1);
  backdrop-filter: blur(20px);
  border-right: 1px solid rgba(255, 255, 255, 0.2);
  display: flex;
  flex-direction: column;
  padding: 24px 16px;
  position: relative;
}

.logo-section {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 40px;
  padding: 0 8px;
}

.logo-box {
  width: 40px;
  height: 40px;
  background: white;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
}

.logo-img {
  width: 40px;
  height: 40px;
  object-fit: cover;
  border-radius: 12px;
}

.app-title {
  font-size: 20px;
  font-weight: 700;
  color: white;
  letter-spacing: -0.5px;
}

/* 导航菜单 */
.nav-menu {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.nav-item {
  position: relative;
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 14px 16px;
  border: none;
  background: transparent;
  color: rgba(255, 255, 255, 0.7);
  font-size: 15px;
  font-weight: 500;
  border-radius: 12px;
  cursor: pointer;
  transition: all 0.3s ease;
  text-align: left;
  width: 100%;
}

.nav-item:hover {
  background: rgba(255, 255, 255, 0.1);
  color: white;
  transform: translateX(4px);
}

.nav-item.active {
  background: rgba(255, 255, 255, 0.2);
  color: white;
}

.nav-icon {
  width: 20px;
  height: 20px;
  flex-shrink: 0;
}

.active-indicator {
  position: absolute;
  left: 0;
  top: 50%;
  transform: translateY(-50%);
  width: 3px;
  height: 20px;
  background: white;
  border-radius: 0 4px 4px 0;
  box-shadow: 0 0 10px rgba(255, 255, 255, 0.5);
}

/* 侧边栏底部用户卡 */
.sidebar-footer {
  margin-top: auto;
  padding-top: 20px;
  border-top: 1px solid rgba(255, 255, 255, 0.1);
}

.user-card {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px;
  background: rgba(255, 255, 255, 0.1);
  border-radius: 12px;
}

.avatar {
  width: 36px;
  height: 36px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  color: white;
  font-weight: 600;
  font-size: 14px;
}

.user-info {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.user-name {
  color: white;
  font-size: 14px;
  font-weight: 600;
}

.user-status {
  color: rgba(255, 255, 255, 0.6);
  font-size: 12px;
  display: flex;
  align-items: center;
  gap: 4px;
}

.user-status::before {
  content: '';
  width: 6px;
  height: 6px;
  background: #4ade80;
  border-radius: 50%;
  box-shadow: 0 0 8px #4ade80;
}

/* 主内容区 */
.main-content {
  flex: 1;
  display: flex;
  flex-direction: column;
  background: rgba(248, 249, 250, 0.95);
  margin: 12px;
  margin-left: 0;
  border-radius: 24px;
  box-shadow: 
    0 20px 60px rgba(0, 0, 0, 0.3),
    0 0 0 1px rgba(255, 255, 255, 0.1) inset;
  overflow: hidden;
}

/* 顶部栏 */
.top-bar {
  height: 70px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 32px;
  border-bottom: 1px solid rgba(0, 0, 0, 0.05);
  background: rgba(255, 255, 255, 0.5);
  backdrop-filter: blur(10px);
}

.current-page {
  font-size: 24px;
  font-weight: 700;
  color: #1a1a2e;
  letter-spacing: -0.5px;
}

.actions {
  display: flex;
  align-items: center;
  gap: 12px;
}

.lang-switch {
  padding: 8px 16px;
  border: 1px solid rgba(102, 126, 234, 0.3);
  border-radius: 20px;
  background: rgba(255, 255, 255, 0.6);
  cursor: pointer;
  font-size: 13px;
  font-weight: 600;
  color: #667eea;
  transition: all 0.3s ease;
}

.lang-switch:hover {
  background: #667eea;
  color: white;
  border-color: #667eea;
}

.icon-btn {
  width: 40px;
  height: 40px;
  border: none;
  background: rgba(255, 255, 255, 0.8);
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  color: #64748b;
  position: relative;
  transition: all 0.3s;
}

.icon-btn:hover {
  background: white;
  color: #667eea;
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
}

.notification-dot {
  position: absolute;
  top: 8px;
  right: 8px;
  width: 8px;
  height: 8px;
  background: #ef4444;
  border-radius: 50%;
  border: 2px solid white;
}

/* 页面容器 */
.page-container {
  flex: 1;
  padding: 32px;
  overflow-y: auto;
  position: relative;
}

/* 滚动条美化 */
::-webkit-scrollbar {
  width: 8px;
  height: 8px;
}

::-webkit-scrollbar-track {
  background: transparent;
}

::-webkit-scrollbar-thumb {
  background: rgba(0, 0, 0, 0.1);
  border-radius: 4px;
}

::-webkit-scrollbar-thumb:hover {
  background: rgba(0, 0, 0, 0.2);
}
</style>
