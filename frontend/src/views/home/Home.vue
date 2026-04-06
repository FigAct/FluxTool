<template>
  <div class="welcome-card">
    <h2 class="welcome-title">欢迎使用 Wails</h2>
    <p class="welcome-desc">基于 Go 和 Web 技术构建的高性能桌面应用</p>
    <div class="feature-grid">
      <div class="feature-item">
        <div class="feature-icon">🚀</div>
        <h3>高性能</h3>
        <p>原生性能体验</p>
      </div>
      <div class="feature-item">
        <div class="feature-icon">🎨</div>
        <h3>现代化 UI</h3>
        <p>任意前端框架</p>
      </div>
      <div class="feature-item">
        <div class="feature-icon">⚡</div>
        <h3>轻量级</h3>
        <p>极小体积包</p>
      </div>
    </div>
  </div>
</template>

<style scoped>
.welcome-card {
  background: white;
  border-radius: 24px;
  padding: 48px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.05);
  text-align: center;
}

.welcome-title {
  font-size: 36px;
  font-weight: 800;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  -webkit-background-clip: text;
  background-clip: text;
  -webkit-text-fill-color: transparent;
  color: transparent;
  margin-bottom: 12px;
}

.welcome-desc {
  color: #64748b;
  font-size: 18px;
  margin-bottom: 48px;
}

.feature-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 24px;
  margin-top: 32px;
}

.feature-item {
  padding: 32px;
  background: linear-gradient(135deg, #f5f7fa 0%, #e4e8ec 100%);
  border-radius: 16px;
  transition: transform 0.3s, box-shadow 0.3s;
  cursor: pointer;
}

.feature-item:hover {
  transform: translateY(-5px);
  box-shadow: 0 12px 24px rgba(0, 0, 0, 0.1);
}

.feature-icon {
  font-size: 40px;
  margin-bottom: 16px;
}

.feature-item h3 {
  color: #1e293b;
  font-size: 18px;
  margin-bottom: 8px;
}

.feature-item p {
  color: #64748b;
  font-size: 14px;
}
</style>