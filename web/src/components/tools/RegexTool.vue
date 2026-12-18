<template>
  <div class="tool-panel">
    <div class="tool-form-grid tool-form-grid--regex">
      <label class="tool-field tool-field--full">
        <span class="tool-label">待匹配文本</span>
        <textarea
          v-model="text"
          class="tool-textarea"
          rows="8"
          placeholder="粘贴需要匹配的文本内容…"
        ></textarea>
      </label>
      <label class="tool-field">
        <span class="tool-label">正则表达式</span>
        <input
          v-model="pattern"
          class="tool-input"
          type="text"
          placeholder="例：[a-zA-Z]+://[^\s]*"
          @keyup.enter="run"
        />
      </label>
      <label class="tool-field tool-field--flags">
        <span class="tool-label">修饰符</span>
        <input v-model="flags" class="tool-input" type="text" placeholder="g" @keyup.enter="run" />
      </label>
    </div>

    <div class="tool-actions">
      <button type="button" class="btn btn--primary" @click="run">
        <AppIcon name="play" />开始匹配
      </button>
      <button type="button" class="btn" @click="reset">清空</button>
      <div class="tool-presets">
        <span>常用正则：</span>
        <button
          v-for="preset in presets"
          :key="preset.name"
          type="button"
          class="tool-preset"
          @click="applyPreset(preset)"
        >
          {{ preset.name }}
        </button>
      </div>
    </div>

    <div v-if="result" class="tool-result">
      <div class="tool-result__head">
        <h3>匹配结果</h3>
        <span v-if="!result.error" class="count-pill">匹配到 {{ result.matches.length }} 个结果</span>
      </div>
      <div v-if="result.error" class="tool-alert tool-alert--error">
        <AppIcon name="exclamation-circle" /><span>{{ result.error }}</span>
      </div>
      <template v-else>
        <template v-if="result.matches.length">
          <div class="tool-result__label">高亮预览</div>
          <div class="tool-preview">
            <template v-for="(seg, i) in result.segments" :key="i">
              <mark v-if="seg.hit">{{ seg.text }}</mark>
              <span v-else>{{ seg.text }}</span>
            </template>
          </div>
          <div class="tool-result__label">匹配列表</div>
          <pre class="tool-pre">{{ result.matches.join('\n') }}</pre>
        </template>
        <div v-else class="tool-alert tool-alert--muted">
          <AppIcon name="info-circle" /><span>没有匹配到任何内容，请检查正则表达式</span>
        </div>
      </template>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'

const text = ref('')
const pattern = ref('')
const flags = ref('g')
const result = ref(null)

const presets = [
  { name: 'URL', pattern: 'https?://[^\\s]+', sample: '访问 https://tendcode.com 和 http://example.com/path?q=1 了解更多' },
  { name: '邮箱', pattern: '[\\w.+-]+@[\\w-]+(?:\\.[\\w-]+)+', sample: '联系邮箱：hello@example.com，备用：admin@tendcode.com' },
  { name: '手机号', pattern: '1[3-9]\\d{9}', sample: '联系电话：13800138000，客服：19912345678' },
  { name: '中文字符', pattern: '[\\u4e00-\\u9fa5]+', sample: 'Hello 世界，这是一段 mixed 中英文文本 123' },
  { name: 'IPv4', pattern: '(?:\\d{1,3}\\.){3}\\d{1,3}', sample: '本机地址 192.168.1.100，DNS 8.8.8.8' },
]

function run() {
  const src = text.value
  const rawPattern = pattern.value.trim()
  if (!rawPattern) {
    result.value = { error: '请输入正则表达式' }
    return
  }
  if (!src.trim()) {
    result.value = { error: '请输入待匹配文本' }
    return
  }
  let useFlags = flags.value.trim()
  if (!useFlags.includes('g')) useFlags += 'g'
  let re
  try {
    re = new RegExp(rawPattern, useFlags)
  } catch (err) {
    result.value = { error: `正则表达式无效：${err.message}` }
    return
  }
  try {
    const found = []
    for (const m of src.matchAll(re)) {
      if (m[0].length > 0) found.push(m)
    }
    const matches = found.map((m) => m[0])
    const segments = []
    let last = 0
    for (const m of found) {
      const idx = m.index ?? 0
      if (idx > last) segments.push({ text: src.slice(last, idx), hit: false })
      segments.push({ text: m[0], hit: true })
      last = idx + m[0].length
    }
    if (last < src.length) segments.push({ text: src.slice(last), hit: false })
    result.value = { matches, segments }
  } catch (err) {
    result.value = { error: `匹配失败：${err.message}` }
  }
}

function reset() {
  text.value = ''
  pattern.value = ''
  flags.value = 'g'
  result.value = null
}

function applyPreset(preset) {
  pattern.value = preset.pattern
  flags.value = 'g'
  if (!text.value.trim()) text.value = preset.sample
  run()
}
</script>
