<script setup lang="ts">
import { ref, onMounted } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRouter } from 'vue-router';
import { GetTools } from '@wails/endback/App';

const { t } = useI18n();
const router = useRouter();

const tools = ref<Array<{
  id: string;
  name: string;
  description: string;
  category: string;
  icon: string;
  isBuiltin: boolean;
}>>([]);

const categories = ref<string[]>([]);

onMounted(async () => {
  const list = await GetTools();
  tools.value = list;
  
  // 提取分类
  const cats = new Set(list.map(tool => tool.category));
  categories.value = Array.from(cats);
});

const openTool = (toolId: string) => {
  switch (toolId) {
    case 'file-hash':
      router.push('/tool/hash');
      break;
    default:
      console.log('Tool not implemented:', toolId);
  }
};

const getCategoryTools = (category: string) => {
  return tools.value.filter(tool => tool.category === category);
};
</script>

<template>
  <div class="home-container">
    <div class="welcome-section">
      <h1>{{ t('home.welcome') }}</h1>
      <p>{{ t('home.description') }}</p>
    </div>

    <div class="tools-section">
      <div v-for="category in categories" :key="category" class="category">
        <h3 class="category-title">{{ category }}</h3>
        <div class="tools-grid">
          <div 
            v-for="tool in getCategoryTools(category)" 
            :key="tool.id"
            class="tool-card"
            @click="openTool(tool.id)"
          >
            <span class="tool-icon">{{ tool.icon }}</span>
            <div class="tool-info">
              <h4>{{ tool.name }}</h4>
              <p>{{ tool.description }}</p>
            </div>
            <span v-if="!tool.isBuiltin" class="plugin-badge">Plugin</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.home-container {
  padding: 32px;
  max-width: 1200px;
  margin: 0 auto;
}

.welcome-section {
  text-align: center;
  margin-bottom: 48px;
}

.welcome-section h1 {
  font-size: 36px;
  font-weight: 800;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  margin-bottom: 12px;
}

.welcome-section p {
  color: #64748b;
  font-size: 16px;
}

.category {
  margin-bottom: 32px;
}

.category-title {
  font-size: 14px;
  font-weight: 600;
  color: #94a3b8;
  text-transform: uppercase;
  letter-spacing: 0.5px;
  margin-bottom: 16px;
  padding-left: 8px;
}

.tools-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 16px;
}

.tool-card {
  background: white;
  border-radius: 16px;
  padding: 20px;
  display: flex;
  align-items: center;
  gap: 16px;
  cursor: pointer;
  transition: all 0.3s ease;
  border: 1px solid #e2e8f0;
  position: relative;
  overflow: hidden;
}

.tool-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 12px 24px rgba(0, 0, 0, 0.1);
  border-color: #667eea;
}

.tool-card::before {
  content: '';
  position: absolute;
  left: 0;
  top: 0;
  bottom: 0;
  width: 4px;
  background: linear-gradient(180deg, #667eea 0%, #764ba2 100%);
  opacity: 0;
  transition: opacity 0.3s;
}

.tool-card:hover::before {
  opacity: 1;
}

.tool-icon {
  font-size: 32px;
  width: 56px;
  height: 56px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #f5f7fa 0%, #e4e8ec 100%);
  border-radius: 12px;
}

.tool-info {
  flex: 1;
}

.tool-info h4 {
  font-size: 16px;
  font-weight: 600;
  color: #1e293b;
  margin-bottom: 4px;
}

.tool-info p {
  font-size: 13px;
  color: #64748b;
  line-height: 1.4;
}

.plugin-badge {
  font-size: 10px;
  font-weight: 600;
  color: #667eea;
  background: #eef2ff;
  padding: 4px 8px;
  border-radius: 4px;
  text-transform: uppercase;
}
</style>
