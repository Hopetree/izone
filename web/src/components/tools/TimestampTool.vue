<template>
  <div class="tool-panel">
    <section class="ts-current">
      <div class="ts-current__info">
        <span class="tool-label">当前时间戳</span>
        <strong class="ts-current__value">{{ currentTs }}</strong>
        <span class="ts-current__sub">{{ currentDateText }}</span>
      </div>
      <div class="ts-current__actions">
        <select v-model="currentUnit" class="tool-select">
          <option value="ms">毫秒 (ms)</option>
          <option value="s">秒 (s)</option>
        </select>
        <button type="button" class="btn btn--primary" @click="copyValue(String(currentTs), '当前时间戳')">
          <AppIcon name="copy" />复制
        </button>
      </div>
    </section>

    <div class="ts-grid">
      <section class="ts-card">
        <header class="ts-card__head">
          <h3>时间戳转日期时间</h3>
          <p>输入时间戳，选择对应单位后转换</p>
        </header>
        <div class="ts-card__form">
          <div class="tool-input-affix ts-input-grow">
            <input
              v-model="tsInput"
              type="text"
              inputmode="numeric"
              placeholder="请输入时间戳"
              @keyup.enter="convertTsToDatetime"
              @input="tsError = ''"
            />
          </div>
          <select v-model="tsUnit" class="tool-select">
            <option value="ms">毫秒 (ms)</option>
            <option value="s">秒 (s)</option>
          </select>
          <button type="button" class="btn btn--primary" @click="convertTsToDatetime">转换</button>
        </div>
        <div v-if="tsError" class="tool-alert tool-alert--error">
          <AppIcon name="exclamation-circle" /><span>{{ tsError }}</span>
        </div>
        <div class="ts-output">
          <span class="tool-label">转换结果</span>
          <div class="tool-input-affix">
            <input :value="tsOutput" class="is-readonly" type="text" readonly placeholder="YYYY-MM-DD HH:mm:ss" />
            <button type="button" class="ts-copy-btn" title="复制结果" @click="copyValue(tsOutput, '转换结果')">
              <AppIcon name="copy" />
            </button>
          </div>
        </div>
      </section>

      <section class="ts-card">
        <header class="ts-card__head">
          <h3>日期时间转时间戳</h3>
          <p>格式：YYYY-MM-DD HH:mm:ss（按本地时区解析）</p>
        </header>
        <div class="ts-card__form">
          <div class="tool-input-affix ts-input-grow">
            <input
              v-model="dtInput"
              type="text"
              placeholder="2025-05-19 11:15:51"
              @keyup.enter="convertDatetimeToTs"
              @input="dtError = ''"
            />
          </div>
          <select v-model="dtUnit" class="tool-select">
            <option value="ms">毫秒 (ms)</option>
            <option value="s">秒 (s)</option>
          </select>
          <button type="button" class="btn btn--primary" @click="convertDatetimeToTs">转换</button>
        </div>
        <div v-if="dtError" class="tool-alert tool-alert--error">
          <AppIcon name="exclamation-circle" /><span>{{ dtError }}</span>
        </div>
        <div class="ts-output">
          <span class="tool-label">转换结果</span>
          <div class="tool-input-affix">
            <input :value="dtOutput" class="is-readonly" type="text" readonly placeholder="时间戳结果" />
            <button type="button" class="ts-copy-btn" title="复制结果" @click="copyValue(dtOutput, '转换结果')">
              <AppIcon name="copy" />
            </button>
          </div>
        </div>
      </section>
    </div>

    <div class="tool-actions">
      <span v-if="notice" class="tool-inline-notice">
        <AppIcon name="check-circle" />{{ notice }}
      </span>
    </div>
    <p class="tool-hint">时间戳表示某一时刻距离 1970 年 1 月 1 日 00:00:00（UTC）经过的总秒数或毫秒数。</p>
  </div>
</template>

<script setup>
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { copyText, pad2 } from '../../utils'
import { useNotice } from '../../composables/useNotice'

const now = ref(Date.now())
const currentUnit = ref('ms')
let timer = null

const currentTs = computed(() =>
  currentUnit.value === 's' ? Math.floor(now.value / 1000) : now.value
)
const currentDateText = computed(() => formatDatetime(new Date(now.value)))

const tsInput = ref('')
const tsUnit = ref('ms')
const tsOutput = ref('')
const tsError = ref('')

const dtInput = ref('')
const dtUnit = ref('ms')
const dtOutput = ref('')
const dtError = ref('')

const { notice, showNotice } = useNotice()

function formatDatetime(date) {
  return `${date.getFullYear()}-${pad2(date.getMonth() + 1)}-${pad2(date.getDate())} ${pad2(date.getHours())}:${pad2(date.getMinutes())}:${pad2(date.getSeconds())}`
}

function convertTsToDatetime() {
  tsError.value = ''
  const raw = tsInput.value.trim()
  if (!/^\d+$/.test(raw)) {
    tsError.value = '请输入有效的时间戳（纯数字）'
    return
  }
  let timestamp = Number(raw)
  if (tsUnit.value === 's' || (tsUnit.value === 'ms' && raw.length === 10)) {
    timestamp *= 1000
  }
  const date = new Date(timestamp)
  if (Number.isNaN(date.getTime())) {
    tsError.value = '无效的时间戳'
    return
  }
  tsOutput.value = formatDatetime(date)
}

function convertDatetimeToTs() {
  dtError.value = ''
  const raw = dtInput.value.trim()
  const match = raw.match(/^(\d{4})-(\d{2})-(\d{2}) (\d{2}):(\d{2}):(\d{2})$/)
  if (!match) {
    dtError.value = '请输入有效的日期时间，格式必须为 YYYY-MM-DD HH:mm:ss'
    return
  }
  const [, y, mo, d, h, mi, s] = match.map(Number)
  const date = new Date(y, mo - 1, d, h, mi, s)
  if (
    Number.isNaN(date.getTime()) ||
    date.getFullYear() !== y ||
    date.getMonth() !== mo - 1 ||
    date.getDate() !== d ||
    date.getHours() !== h ||
    date.getMinutes() !== mi ||
    date.getSeconds() !== s
  ) {
    dtError.value = '日期时间无效，请检查年月日与时分秒'
    return
  }
  let ts = date.getTime()
  if (dtUnit.value === 's') ts = Math.floor(ts / 1000)
  dtOutput.value = String(ts)
}

async function copyValue(value, label) {
  if (!value) {
    showNotice('暂无可复制内容')
    return
  }
  try {
    await copyText(value)
    showNotice(`${label}已复制`)
  } catch {
    showNotice('复制失败，请手动复制')
  }
}

onMounted(() => {
  const initialNow = new Date()
  tsInput.value = String(initialNow.getTime())
  tsOutput.value = formatDatetime(initialNow)
  dtInput.value = formatDatetime(initialNow)
  timer = setInterval(() => {
    now.value = Date.now()
  }, 500)
})

onBeforeUnmount(() => {
  if (timer) clearInterval(timer)
})
</script>
