<script lang="ts" setup>
import {reactive} from 'vue'
import {useI18n} from 'vue-i18n'
import {Greet} from '../../wailsjs/go/endback/App'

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
      <span>{{ t('language.switch') }}:</span>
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
  align-items: center;
  gap: 10px;
}

.lang-btn {
  padding: 4px 12px;
  border: 1px solid #ccc;
  border-radius: 4px;
  background: #f5f5f5;
  cursor: pointer;
  font-size: 12px;
}

.lang-btn:hover {
  background: #e0e0e0;
}

.lang-btn.active {
  background: #4a90d9;
  color: white;
  border-color: #4a90d9;
}

.result {
  height: 20px;
  line-height: 20px;
  margin: 1.5rem auto;
}

.input-box .btn {
  width: 60px;
  height: 30px;
  line-height: 30px;
  border-radius: 3px;
  border: none;
  margin: 0 0 0 20px;
  padding: 0 8px;
  cursor: pointer;
}

.input-box .btn:hover {
  background-image: linear-gradient(to top, #cfd9df 0%, #e2ebf0 100%);
  color: #333333;
}

.input-box .input {
  border: none;
  border-radius: 3px;
  outline: none;
  height: 30px;
  line-height: 30px;
  padding: 0 10px;
  background-color: rgba(240, 240, 240, 1);
  -webkit-font-smoothing: antialiased;
}

.input-box .input:hover {
  border: none;
  background-color: rgba(255, 255, 255, 1);
}

.input-box .input:focus {
  border: none;
  background-color: rgba(255, 255, 255, 1);
}
</style>
