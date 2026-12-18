<template>
  <div class="tool-panel">
    <div class="tool-actions">
      <div class="tool-actions__left">
        <button type="button" class="btn btn--primary" @click="encode">
          <AppIcon name="lock" />Base64 编码
        </button>
        <button type="button" class="btn btn--primary" @click="decode">
          <AppIcon name="code" />Base64 解码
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
          rows="7"
          placeholder="请输入需要编码或解码的文本"
          @input="error = ''"
        ></textarea>
      </label>
      <div class="tool-convert__arrow"><AppIcon name="arrow-down" /></div>
      <label class="tool-field">
        <span class="tool-label">结果文本</span>
        <textarea
          v-model="output"
          class="tool-textarea is-readonly"
          rows="9"
          readonly
          placeholder="编码或解码结果显示在此"
        ></textarea>
      </label>
    </div>
    <p class="tool-hint">默认编码格式为 UTF-8，支持中文与常见符号。</p>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { copyText } from '../../utils'
import { useNotice } from '../../composables/useNotice'

const input = ref('')
const output = ref('')
const error = ref('')
const { notice, showNotice } = useNotice()

function utf8ToBase64(str) {
  const bytes = new TextEncoder().encode(str)
  let binary = ''
  const chunk = 0x8000
  for (let i = 0; i < bytes.length; i += chunk) {
    binary += String.fromCharCode(...bytes.subarray(i, i + chunk))
  }
  return btoa(binary)
}

function base64ToUtf8(str) {
  const binary = atob(str)
  const bytes = Uint8Array.from(binary, (c) => c.charCodeAt(0))
  return new TextDecoder('utf-8', { fatal: true }).decode(bytes)
}

function encode() {
  error.value = ''
  if (!input.value) {
    error.value = '请输入文本进行编码'
    return
  }
  try {
    output.value = utf8ToBase64(input.value)
  } catch {
    error.value = '编码失败，请检查输入内容'
  }
}

function decode() {
  error.value = ''
  const value = input.value.trim()
  if (!value) {
    error.value = '请输入 Base64 文本进行解码'
    return
  }
  const base64Regex = /^(?:[A-Za-z0-9+/]{4})*(?:[A-Za-z0-9+/]{2}==|[A-Za-z0-9+/]{3}=)?$/
  if (!base64Regex.test(value)) {
    error.value = '请输入有效的 Base64 编码内容'
    return
  }
  try {
    output.value = base64ToUtf8(value)
  } catch {
    error.value = '解码失败，请确认内容为有效的 Base64 且能按 UTF-8 解码'
  }
}

function swap() {
  const prevInput = input.value
  input.value = output.value
  output.value = prevInput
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
