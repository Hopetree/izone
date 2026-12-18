<template>
  <div class="tool-panel">
    <div class="rate-grid">
      <section class="rate-card">
        <header class="rate-card__head">
          <h3>计算利息收益</h3>
          <p>已知本金、年利率与存款天数，预估到期利息收益</p>
        </header>
        <div class="tool-form-grid">
          <label class="tool-field">
            <span class="tool-label">本金</span>
            <div class="tool-input-affix">
              <input v-model="p1.principal" type="number" step="0.01" min="0" placeholder="输入本金" />
              <em>元</em>
            </div>
          </label>
          <label class="tool-field">
            <span class="tool-label">年利率</span>
            <div class="tool-input-affix">
              <input v-model="p1.rate" type="number" step="0.01" min="0" placeholder="输入年利率" />
              <em>%</em>
            </div>
          </label>
          <label class="tool-field">
            <span class="tool-label">存款天数</span>
            <div class="tool-input-affix">
              <input v-model="p1.days" type="number" step="1" min="0" placeholder="输入存款天数" />
              <em>天</em>
            </div>
          </label>
          <label class="tool-field">
            <span class="tool-label">利息收入</span>
            <div class="tool-input-affix">
              <input class="is-readonly" :value="result1" type="text" readonly placeholder="点击计算后显示" />
              <em>元</em>
            </div>
          </label>
        </div>
        <div v-if="error1" class="tool-alert tool-alert--error">
          <AppIcon name="exclamation-circle" /><span>{{ error1 }}</span>
        </div>
        <div class="tool-actions">
          <button type="button" class="btn btn--primary" @click="calcInterest">
            <AppIcon name="calculator" />开始计算
          </button>
          <button type="button" class="btn" @click="resetPart1">重置</button>
        </div>
      </section>

      <section class="rate-card">
        <header class="rate-card__head">
          <h3>计算年化收益率</h3>
          <p>已知本金、存款天数与利息收入，反推年化利率</p>
        </header>
        <div class="tool-form-grid">
          <label class="tool-field">
            <span class="tool-label">本金</span>
            <div class="tool-input-affix">
              <input v-model="p2.principal" type="number" step="0.01" min="0" placeholder="输入本金" />
              <em>元</em>
            </div>
          </label>
          <label class="tool-field">
            <span class="tool-label">存款天数</span>
            <div class="tool-input-affix">
              <input v-model="p2.days" type="number" step="1" min="0" placeholder="输入存款天数" />
              <em>天</em>
            </div>
          </label>
          <label class="tool-field">
            <span class="tool-label">利息收入</span>
            <div class="tool-input-affix">
              <input v-model="p2.interest" type="number" step="0.01" min="0" placeholder="输入利息收入" />
              <em>元</em>
            </div>
          </label>
          <label class="tool-field">
            <span class="tool-label">年化收益率</span>
            <div class="tool-input-affix">
              <input class="is-readonly" :value="result2" type="text" readonly placeholder="点击计算后显示" />
              <em>%</em>
            </div>
          </label>
        </div>
        <div v-if="error2" class="tool-alert tool-alert--error">
          <AppIcon name="exclamation-circle" /><span>{{ error2 }}</span>
        </div>
        <div class="tool-actions">
          <button type="button" class="btn btn--primary" @click="calcRate">
            <AppIcon name="calculator" />开始计算
          </button>
          <button type="button" class="btn" @click="resetPart2">重置</button>
        </div>
      </section>
    </div>
    <p class="tool-hint">计算公式：利息 = 本金 × 年利率 × (存款天数 / 365)；年化利率 = (利息 / 本金) × (365 / 存款天数) × 100%。</p>
  </div>
</template>

<script setup>
import { reactive, ref } from 'vue'

const p1 = reactive({ principal: '', rate: '', days: '' })
const p2 = reactive({ principal: '', days: '', interest: '' })
const result1 = ref('')
const result2 = ref('')
const error1 = ref('')
const error2 = ref('')

function toNumber(raw, label) {
  const value = String(raw ?? '').trim()
  if (!value) throw new Error(`请填写「${label}」`)
  const num = Number(value)
  if (!Number.isFinite(num) || num < 0) throw new Error(`「${label}」请输入有效的非负数值`)
  return num
}

function calcInterest() {
  error1.value = ''
  result1.value = ''
  try {
    const principal = toNumber(p1.principal, '本金')
    const rate = toNumber(p1.rate, '年利率')
    const days = toNumber(p1.days, '存款天数')
    const income = principal * (rate / 100) * (days / 365)
    result1.value = income.toFixed(2)
  } catch (err) {
    error1.value = err.message
  }
}

function calcRate() {
  error2.value = ''
  result2.value = ''
  try {
    const principal = toNumber(p2.principal, '本金')
    const days = toNumber(p2.days, '存款天数')
    const interest = toNumber(p2.interest, '利息收入')
    if (principal <= 0) throw new Error('本金必须大于 0')
    if (days <= 0) throw new Error('存款天数必须大于 0')
    const rate = (interest / principal) * (365 / days) * 100
    result2.value = rate.toFixed(2)
  } catch (err) {
    error2.value = err.message
  }
}

function resetPart1() {
  p1.principal = ''
  p1.rate = ''
  p1.days = ''
  result1.value = ''
  error1.value = ''
}

function resetPart2() {
  p2.principal = ''
  p2.days = ''
  p2.interest = ''
  result2.value = ''
  error2.value = ''
}
</script>
