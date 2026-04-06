<script setup lang="ts">
import { ref, onMounted } from 'vue';
import { useI18n } from 'vue-i18n';
import { GetUser, UpdateUser, SetPhoto, GetAvatar, ClearAvatar } from '@wails/services/User';

const { t } = useI18n();

const user = ref({
  name: '',
  email: '',
  hasAvatar: false
});

const avatarData = ref('');
const isEditing = ref(false);
const editName = ref('');
const editEmail = ref('');

// 加载用户数据
const loadUser = async () => {
  const data = await GetUser();
  user.value = data;
  // 加载头像
  const avatar = await GetAvatar();
  if (avatar.hasAvatar) {
    avatarData.value = avatar.data;
  }
};

onMounted(loadUser);

// 开始编辑
const startEdit = () => {
  editName.value = user.value.name;
  editEmail.value = user.value.email;
  isEditing.value = true;
};

// 保存编辑
const saveEdit = async () => {
  await UpdateUser(editName.value, editEmail.value);
  isEditing.value = false;
  await loadUser();
};

// 取消编辑
const cancelEdit = () => {
  isEditing.value = false;
};

// 选择头像
const selectPhoto = async () => {
  const path = await SetPhoto();
  if (path) {
    await loadUser();
  }
};

// 清除头像
const clearPhoto = async () => {
  await ClearAvatar();
  avatarData.value = '';
  await loadUser();
};

// 退出登录
const logout = () => {
  console.log('Logout');
};

// 获取首字母
const getInitial = () => {
  return user.value.name?.[0]?.toUpperCase() || 'U';
};
</script>

<template>
  <div class="profile-card">
    <div class="profile-header">
      <div class="avatar-wrapper" @click="selectPhoto">
        <img v-if="user.hasAvatar && avatarData" :src="avatarData" class="avatar-img" />
        <div v-else class="avatar-placeholder">{{ getInitial() }}</div>
        <div class="avatar-overlay">
          <span>{{ t('user.selectPhoto') }}</span>
        </div>
      </div>
      
      <div v-if="user.hasAvatar" class="avatar-actions">
        <button class="btn-text" @click.stop="clearPhoto">{{ t('user.clearPhoto') }}</button>
      </div>
      
      <div v-if="!isEditing" class="user-info">
        <h2>{{ user.name || t('user.name') }}</h2>
        <p>{{ user.email || 'user@example.com' }}</p>
      </div>
      
      <div v-else class="edit-form">
        <input v-model="editName" class="edit-input" :placeholder="t('user.name')" />
        <input v-model="editEmail" class="edit-input" :placeholder="t('user.email')" />
      </div>
    </div>
    
    <div class="profile-actions">
      <template v-if="!isEditing">
        <button class="btn-primary" @click="startEdit">{{ t('user.editProfile') }}</button>
        <button class="btn-secondary" @click="logout">{{ t('user.logout') }}</button>
      </template>
      <template v-else>
        <button class="btn-primary" @click="saveEdit">{{ t('user.save') }}</button>
        <button class="btn-secondary" @click="cancelEdit">{{ t('user.cancel') }}</button>
      </template>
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
  gap: 8px;
}

.avatar-wrapper {
  position: relative;
  width: 100px;
  height: 100px;
  border-radius: 50%;
  overflow: hidden;
  cursor: pointer;
  box-shadow: 0 8px 24px rgba(102, 126, 234, 0.4);
}

.avatar-img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.avatar-placeholder {
  width: 100%;
  height: 100%;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  display: flex;
  align-items: center;
  justify-content: center;
  color: white;
  font-size: 36px;
  font-weight: 700;
}

.avatar-overlay {
  position: absolute;
  inset: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  opacity: 0;
  transition: opacity 0.3s;
}

.avatar-overlay span {
  color: white;
  font-size: 12px;
  text-align: center;
  padding: 0 8px;
}

.avatar-wrapper:hover .avatar-overlay {
  opacity: 1;
}

.avatar-actions {
  margin-top: 4px;
}

.btn-text {
  background: none;
  border: none;
  color: #94a3b8;
  font-size: 12px;
  cursor: pointer;
  padding: 4px 8px;
}

.btn-text:hover {
  color: #ef4444;
}

.user-info {
  margin-top: 12px;
}

.user-info h2 {
  color: #1e293b;
  font-size: 24px;
  font-weight: 600;
}

.user-info p {
  color: #64748b;
  font-size: 14px;
  margin-top: 4px;
}

.edit-form {
  display: flex;
  flex-direction: column;
  gap: 12px;
  width: 100%;
  max-width: 280px;
  margin-top: 12px;
}

.edit-input {
  padding: 12px 16px;
  border: 2px solid #e2e8f0;
  border-radius: 12px;
  font-size: 14px;
  transition: border-color 0.3s;
}

.edit-input:focus {
  outline: none;
  border-color: #667eea;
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
