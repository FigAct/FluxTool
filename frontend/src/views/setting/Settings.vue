<template>
  <div class="settings-container">
    <div class="settings-list">
      <div class="setting-item">
        <div class="setting-info">
          <span class="setting-title">深色模式</span>
          <span class="setting-desc">切换应用主题颜色</span>
        </div>
        <label class="toggle">
          <input type="checkbox" v-model="settings.darkMode">
          <span class="toggle-slider"></span>
        </label>
      </div>
      
      <div class="setting-item">
        <div class="setting-info">
          <span class="setting-title">开机自启</span>
          <span class="setting-desc">系统启动时自动运行</span>
        </div>
        <label class="toggle">
          <input type="checkbox" v-model="settings.autoStart">
          <span class="toggle-slider"></span>
        </label>
      </div>
      
      <div class="setting-item">
        <div class="setting-info">
          <span class="setting-title">通知提醒</span>
          <span class="setting-desc">接收新消息通知</span>
        </div>
        <label class="toggle">
          <input type="checkbox" v-model="settings.notifications" checked>
          <span class="toggle-slider"></span>
        </label>
      </div>
    </div>
    
    <div class="settings-footer">
      <button class="btn-save" @click="saveSettings">保存设置</button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { reactive } from 'vue';

const settings = reactive({
  darkMode: false,
  autoStart: false,
  notifications: true
});

const saveSettings = () => {
  console.log('保存设置:', settings);
  // 这里可以调用 Wails 后端 API 保存设置
};
</script>

<style scoped>
.settings-container {
  max-width: 600px;
}

.settings-list {
  background: white;
  border-radius: 20px;
  padding: 24px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.05);
}

.setting-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 20px;
  border-bottom: 1px solid #f1f5f9;
}

.setting-item:last-child {
  border-bottom: none;
}

.setting-info {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.setting-title {
  font-size: 16px;
  color: #1e293b;
  font-weight: 600;
}

.setting-desc {
  font-size: 14px;
  color: #94a3b8;
}

/* 开关组件 */
.toggle {
  position: relative;
  width: 52px;
  height: 28px;
  cursor: pointer;
}

.toggle input {
  opacity: 0;
  width: 0;
  height: 0;
}

.toggle-slider {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background-color: #e2e8f0;
  border-radius: 28px;
  transition: 0.4s;
}

.toggle-slider:before {
  position: absolute;
  content: "";
  height: 20px;
  width: 20px;
  left: 4px;
  bottom: 4px;
  background-color: white;
  border-radius: 50%;
  transition: 0.4s;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

input:checked + .toggle-slider {
  background-color: #667eea;
}

input:checked + .toggle-slider:before {
  transform: translateX(24px);
}

.settings-footer {
  margin-top: 24px;
  display: flex;
  justify-content: flex-end;
}

.btn-save {
  padding: 12px 32px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  border: none;
  border-radius: 12px;
  font-weight: 600;
  cursor: pointer;
  transition: transform 0.2s, box-shadow 0.2s;
}

.btn-save:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 20px rgba(102, 126, 234, 0.4);
}
</style>