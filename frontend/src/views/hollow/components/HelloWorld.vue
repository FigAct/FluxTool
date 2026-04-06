<script lang="ts" setup>
import {reactive} from 'vue'
import {useI18n} from 'vue-i18n'
import {Greet} from '@wails/endback/App'

const {t, locale} = useI18n()

const data = reactive({
  name: "",
  resultText: t('greet.defaultText'),
})

function greet() {
  Greet(data.name).then((result: string) => {
    data.resultText = result
  })
}

function switchLanguage(lang: string) {
  locale.value = lang
  data.resultText = t('greet.defaultText')
}
</script>

<template>
  <main>
    <div class="language-switcher">
      <button 
        v-for="lang in ['zh-CN', 'en', 'ja']" 
        :key="lang"
        :class="['lang-btn', { active: locale === lang }]"
        @click="switchLanguage(lang)"
      >
        {{ t(`language.${lang === 'zh-CN' ? 'zh' : lang}`) }}
      </button>
    </div>
    <div id="result" class="result">{{ data.resultText }}</div>
    <div id="input" class="input-box">
      <input 
        id="name" 
        v-model="data.name" 
        :placeholder="t('greet.placeholder')"
        autocomplete="off" 
        class="input" 
        type="text"
      />
      <button class="btn" @click="greet">{{ t('greet.button') }}</button>
    </div>
  </main>
</template>

<style scoped>
.language-switcher {
  margin-bottom: 1.5rem;
  display: flex;
  justify-content: center;
  gap: 8px;
}

.lang-btn {
  padding: 6px 14px;
  border: 1px solid rgba(255, 255, 255, 0.3);
  border-radius: 20px;
  background: rgba(255, 255, 255, 0.15);
  backdrop-filter: blur(10px);
  cursor: pointer;
  font-size: 13px;
  font-weight: 500;
  color: #666;
  transition: all 0.3s ease;
}

.lang-btn:hover {
  background: rgba(255, 255, 255, 0.35);
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
}

.lang-btn.active {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  border-color: transparent;
  box-shadow: 0 4px 15px rgba(102, 126, 234, 0.4);
}

.result {
  height: 24px;
  line-height: 24px;
  margin: 1.5rem auto;
  text-align: center;
  font-size: 16px;
  color: #4b5563;
  font-weight: 500;
}

.input-box {
  display: flex;
  gap: 12px;
  align-items: center;
}

.input-box .btn {
  height: 42px;
  padding: 0 24px;
  border-radius: 21px;
  border: none;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.3s ease;
  box-shadow: 0 4px 15px rgba(102, 126, 234, 0.3);
}

.input-box .btn:hover {
  transform: translateY(-2px);
  box-shadow: 0 6px 20px rgba(102, 126, 234, 0.4);
}

.input-box .btn:active {
  transform: translateY(0);
}

.input-box .input {
  flex: 1;
  height: 42px;
  padding: 0 20px;
  border: 2px solid rgba(102, 126, 234, 0.2);
  border-radius: 21px;
  outline: none;
  font-size: 14px;
  background: rgba(255, 255, 255, 0.8);
  transition: all 0.3s ease;
}

.input-box .input:focus {
  border-color: #667eea;
  background: white;
  box-shadow: 0 0 0 4px rgba(102, 126, 234, 0.1);
}

.input-box .input::placeholder {
  color: #9ca3af;
}
</style>
