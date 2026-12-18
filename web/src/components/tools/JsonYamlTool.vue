<template>
  <div class="tool-panel">
    <div class="tool-actions">
      <div class="tool-actions__left">
        <button type="button" class="btn btn--primary" @click="jsonToYaml">
          <AppIcon name="swap" />JSON 转 YAML
        </button>
        <button type="button" class="btn btn--primary" @click="yamlToJson">
          <AppIcon name="swap" />YAML 转 JSON
        </button>
        <button type="button" class="btn" @click="swap"><AppIcon name="swap" />交换内容</button>
        <button type="button" class="btn" @click="clearAll"><AppIcon name="clear" />清空</button>
        <button type="button" class="btn" @click="copyResult"><AppIcon name="copy" />复制结果</button>
      </div>
      <span v-if="notice" class="tool-inline-notice">
        <AppIcon name="check-circle" />{{ notice }}
      </span>
    </div>

    <div v-if="error" class="tool-alert tool-alert--error">
      <AppIcon name="exclamation-circle" /><span>{{ error }}</span>
    </div>

    <div class="tool-convert">
      <label class="tool-field">
        <span class="tool-label">输入文本</span>
        <textarea
          v-model="input"
          class="tool-textarea"
          rows="8"
          placeholder="请输入 JSON 或 YAML 格式的文本"
          @input="error = ''"
        ></textarea>
      </label>
      <div class="tool-convert__arrow"><AppIcon name="arrow-down" /></div>
      <label class="tool-field">
        <span class="tool-label">结果文本</span>
        <textarea
          v-model="output"
          class="tool-textarea is-readonly"
          rows="10"
          readonly
          placeholder="转换结果显示在此"
        ></textarea>
      </label>
    </div>
    <p class="tool-hint">请确保输入内容为有效的 JSON 或 YAML 格式，转换失败时会提示具体错误。</p>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { dump as yamlDump, load as yamlLoad } from 'js-yaml'
import { copyText } from '../../utils'
import { useNotice } from '../../composables/useNotice'

const input = ref('')
const output = ref('')
const error = ref('')
const { notice, showNotice } = useNotice()

function jsonToYaml() {
  error.value = ''
  if (!input.value.trim()) {
    error.value = '请输入 JSON 格式的文本进行转换'
    return
  }
  try {
    const data = JSON.parse(input.value)
    output.value = yamlDump(data, { lineWidth: -1, noRefs: true })
  } catch (err) {
    error.value = `JSON 解析失败：${err.message}`
  }
}

function yamlToJson() {
  error.value = ''
  if (!input.value.trim()) {
    error.value = '请输入 YAML 格式的文本进行转换'
    return
  }
  try {
    const data = yamlLoad(input.value)
    output.value = JSON.stringify(data, null, 2)
  } catch (err) {
    error.value = `YAML 解析失败：${err.message}`
  }
}

function swap() {
  const prev = input.value
  input.value = output.value
  output.value = prev
  error.value = ''
}

function clearAll() {
  input.value = ''
  output.value = ''
  error.value = ''
}

async function copyResult() {
  if (!output.value) {
    error.value = '没有结果可复制'
    return
  }
  try {
    await copyText(output.value)
    showNotice('结果已复制到剪贴板')
  } catch {
    showNotice('复制失败，请手动复制')
  }
}
</script>
