<template>
  <div class="profile-card">
    <div class="profile-header">
      <div class="large-avatar">U</div>
      <h2>用户名</h2>
      <p>user@example.com</p>
    </div>
    <div class="profile-actions">
      <button class="btn-primary">编辑资料</button>
      <button class="btn-secondary">退出登录</button>
    </div>
  </div>
</template>

<style scoped>
.profile-card {
  background: white;
  border-radius: 24px;
  padding: 48px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.05);
  text-align: center;
  max-width: 500px;
  margin: 0 auto;
}

.profile-header {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
}

.large-avatar {
  width: 100px;
  height: 100px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  color: white;
  font-size: 36px;
  font-weight: 700;
  margin-bottom: 8px;
  box-shadow: 0 8px 24px rgba(102, 126, 234, 0.4);
}

.profile-header h2 {
  color: #1e293b;
  font-size: 24px;
}

.profile-header p {
  color: #64748b;
}

.profile-actions {
  display: flex;
  gap: 12px;
  justify-content: center;
  margin-top: 32px;
}

.btn-primary {
  padding: 12px 24px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  border: none;
  border-radius: 12px;
  font-weight: 600;
  cursor: pointer;
  transition: transform 0.2s, box-shadow 0.2s;
}

.btn-primary:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 20px rgba(102, 126, 234, 0.4);
}

.btn-secondary {
  padding: 12px 24px;
  background: #f1f5f9;
  color: #475569;
  border: none;
  border-radius: 12px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.2s;
}

.btn-secondary:hover {
  background: #e2e8f0;
}
</style>