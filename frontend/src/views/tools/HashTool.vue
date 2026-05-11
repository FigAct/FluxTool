<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue';
import { useI18n } from 'vue-i18n';
import { 
  SelectFile, 
  CalculateHash, 
  GetSupportedAlgorithms,
  EnableDrop,
  DisableDrop
} from '@wails/hashTool/Hasher';
import { EventsOn, EventsOff } from '@runtime/runtime';

const { t } = useI18n();

const filePath = ref('');
const algorithm = ref('MD5');
const expectedHash = ref('');
const result = ref<{
  actual: string;
  match: boolean;
  fileSize: number;
  error: string;
} | null>(null);

const algorithms = ref<string[]>([]);
const isCalculating = ref(false);
const isDragging = ref(false);

// 加载支持的算法
GetSupportedAlgorithms().then((list: string[]) => {
  algorithms.value = list;
});

// 阻止默认拖放行为（必须在捕获阶段）
const preventDrag = (e: DragEvent) => {
  e.preventDefault();
  e.stopPropagation();
  return false;
};

// 监听拖放事件
onMounted(() => {
  // 在捕获阶段阻止整个窗口的默认拖放行为
  window.addEventListener('dragover', preventDrag, true);
  window.addEventListener('drop', preventDrag, true);
  window.addEventListener('dragenter', preventDrag, true);
  window.addEventListener('dragleave', preventDrag, true);
  
  // 启用 Wails 拖放监听
  EnableDrop();
  
  // 监听文件拖放
  EventsOn('file:dropped', (path: string) => {
    filePath.value = path;
    result.value = null;
    isDragging.value = false;
    calculate();
  });
});

onUnmounted(() => {
  window.removeEventListener('dragover', preventDrag, true);
  window.removeEventListener('drop', preventDrag, true);
  window.removeEventListener('dragenter', preventDrag, true);
  window.removeEventListener('dragleave', preventDrag, true);
  DisableDrop();
  EventsOff('file:dropped');
});

// 选择文件（对话框）
const selectFile = async () => {
  const path = await SelectFile();
  if (path) {
    filePath.value = path;
    result.value = null;
  }
};

// 计算哈希
const calculate = async () => {
  if (!filePath.value) return;
  
  isCalculating.value = true;
  result.value = null;
  
  const res = await CalculateHash(filePath.value, algorithm.value, expectedHash.value);
  
  result.value = {
    actual: res.actual || '',
    match: res.match || false,
    fileSize: res.fileSize || 0,
    error: res.error || '',
  };
  
  isCalculating.value = false;
};

// 拖放区域视觉反馈（仅 CSS，不阻止默认行为）
const handleDragEnter = () => {
  isDragging.value = true;
};

const handleDragLeave = () => {
  isDragging.value = false;
};

// 格式化文件大小
const formatSize = (bytes: number) => {
  if (bytes === 0) return '0 B';
  const k = 1024;
  const sizes = ['B', 'KB', 'MB', 'GB'];
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
};

// 复制到剪贴板
const copyToClipboard = (text: string) => {
  if (navigator.clipboard) {
    navigator.clipboard.writeText(text);
  } else {
    const textarea = document.createElement('textarea');
    textarea.value = text;
    document.body.appendChild(textarea);
    textarea.select();
    document.execCommand('copy');
    document.body.removeChild(textarea);
  }
};

// 清空
const clear = () => {
  filePath.value = '';
  expectedHash.value = '';
  result.value = null;
};

// 暴露方法给父组件或全局使用（用于拖放）
defineExpose({
  setFile: (path: string) => {
    filePath.value = path;
    result.value = null;
    calculate();
  }
});
</script>

<template>
  <div class="hash-tool">
    <div class="tool-header">
      <h2>{{ t('tools.hash.title') }}</h2>
      <p class="desc">{{ t('tools.hash.description') }}</p>
    </div>

    <div 
      class="drop-zone"
      :class="{ dragging: isDragging }"
      @click="selectFile"
      @dragenter="handleDragEnter"
      @dragleave="handleDragLeave"
    >
      <div class="drop-content">
        <span class="icon">📁</span>
        <p v-if="!filePath">{{ t('tools.hash.dropHint') }}</p>
        <p v-else class="file-path">{{ filePath }}</p>
      </div>
    </div>

    <div class="input-section">
      <div class="form-row">
        <label>{{ t('tools.hash.algorithm') }}</label>
        <select v-model="algorithm" class="select">
          <option v-for="algo in algorithms" :key="algo" :value="algo">
            {{ algo }}
          </option>
        </select>
      </div>

      <div class="form-row">
        <label>{{ t('tools.hash.expected') }}</label>
        <input 
          v-model="expectedHash" 
          class="input" 
          :placeholder="t('tools.hash.expectedPlaceholder')"
        />
      </div>
    </div>

    <div class="actions">
      <button class="btn-primary" @click="calculate" :disabled="!filePath || isCalculating">
        {{ isCalculating ? t('tools.hash.calculating') : t('tools.hash.calculate') }}
      </button>
      <button class="btn-secondary" @click="clear">
        {{ t('common.clear') }}
      </button>
    </div>

    <div v-if="result" class="result-section" :class="{ error: result.error, match: result.match, mismatch: !result.match && expectedHash }">
      <div class="result-header">
        <span v-if="result.error" class="status-icon">❌</span>
        <span v-else-if="expectedHash && result.match" class="status-icon">✅</span>
        <span v-else-if="expectedHash && !result.match" class="status-icon">⚠️</span>
        <span v-else class="status-icon">📊</span>
        <span class="status-text">
          {{ result.error ? t('tools.hash.error') : 
             expectedHash ? (result.match ? t('tools.hash.match') : t('tools.hash.mismatch')) : 
             t('tools.hash.success') }}
        </span>
      </div>

      <div v-if="!result.error" class="result-body">
        <div class="result-item">
          <label>{{ t('tools.hash.fileSize') }}</label>
          <span>{{ formatSize(result.fileSize) }}</span>
        </div>
        <div class="result-item">
          <label>{{ t('tools.hash.actualHash') }}</label>
          <code class="hash-value">{{ result.actual }}</code>
          <button class="btn-copy" @click="copyToClipboard(result.actual)">
            📋
          </button>
        </div>
      </div>

      <div v-else class="error-message">
        {{ result.error }}
      </div>
    </div>
  </div>
</template>

<style scoped>
.hash-tool {
  max-width: 700px;
  margin: 0 auto;
  padding: 24px;
}

.tool-header {
  text-align: center;
  margin-bottom: 32px;
}

.tool-header h2 {
  font-size: 28px;
  font-weight: 700;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  margin-bottom: 8px;
}

.desc {
  color: #64748b;
  font-size: 14px;
}

.drop-zone {
  border: 2px dashed #cbd5e1;
  border-radius: 16px;
  padding: 48px;
  text-align: center;
  cursor: pointer;
  transition: all 0.3s ease;
  background: #f8fafc;
}

.drop-zone:hover,
.drop-zone.dragging {
  border-color: #667eea;
  background: #eef2ff;
}

.drop-content .icon {
  font-size: 48px;
  display: block;
  margin-bottom: 16px;
}

.drop-content p {
  color: #64748b;
  font-size: 14px;
}

.file-path {
  color: #334155;
  font-weight: 500;
  word-break: break-all;
}

.input-section {
  margin-top: 24px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.form-row {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.form-row label {
  font-size: 14px;
  font-weight: 600;
  color: #374151;
}

.select,
.input {
  padding: 12px 16px;
  border: 2px solid #e2e8f0;
  border-radius: 12px;
  font-size: 14px;
  transition: border-color 0.3s;
  background: white;
}

.select:focus,
.input:focus {
  outline: none;
  border-color: #667eea;
}

.actions {
  display: flex;
  gap: 12px;
  margin-top: 24px;
  justify-content: center;
}

.btn-primary {
  padding: 12px 32px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  border: none;
  border-radius: 12px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.3s;
}

.btn-primary:hover:not(:disabled) {
  transform: translateY(-2px);
  box-shadow: 0 8px 20px rgba(102, 126, 234, 0.4);
}

.btn-primary:disabled {
  opacity: 0.6;
  cursor: not-allowed;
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

.result-section {
  margin-top: 24px;
  padding: 20px;
  border-radius: 16px;
  background: #f8fafc;
  border: 2px solid #e2e8f0;
}

.result-section.match {
  background: #f0fdf4;
  border-color: #86efac;
}

.result-section.mismatch {
  background: #fef2f2;
  border-color: #fca5a5;
}

.result-section.error {
  background: #fef2f2;
  border-color: #fca5a5;
}

.result-header {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 16px;
  font-weight: 600;
}

.result-section.match .status-text {
  color: #16a34a;
}

.result-section.mismatch .status-text {
  color: #dc2626;
}

.result-section.error .status-text {
  color: #dc2626;
}

.result-body {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.result-item {
  display: flex;
  align-items: center;
  gap: 12px;
}

.result-item label {
  font-size: 13px;
  color: #64748b;
  min-width: 80px;
}

.hash-value {
  flex: 1;
  font-family: monospace;
  font-size: 13px;
  background: #1e293b;
  color: #e2e8f0;
  padding: 8px 12px;
  border-radius: 8px;
  word-break: break-all;
}

.btn-copy {
  background: none;
  border: none;
  cursor: pointer;
  font-size: 18px;
  padding: 4px;
  opacity: 0.7;
  transition: opacity 0.2s;
}

.btn-copy:hover {
  opacity: 1;
}

.error-message {
  color: #dc2626;
  font-size: 14px;
}
</style>
