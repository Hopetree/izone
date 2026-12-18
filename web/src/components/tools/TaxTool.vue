<template>
  <div class="tool-panel">
    <div class="tool-form-grid">
      <label class="tool-field">
        <span class="tool-label">收入合计</span>
        <div class="tool-input-affix">
          <input v-model="income" type="number" step="0.01" min="0" placeholder="年度综合所得收入合计" />
          <em>元</em>
        </div>
      </label>
      <label class="tool-field">
        <span class="tool-label">已申报税额合计</span>
        <div class="tool-input-affix">
          <input v-model="oldTax" type="number" step="0.01" min="0" placeholder="已预缴的个人所得税" />
          <em>元</em>
        </div>
      </label>
      <label class="tool-field">
        <span class="tool-label">专项扣除合计</span>
        <div class="tool-input-affix">
          <input v-model="specialDeduction" type="number" step="0.01" min="0" placeholder="全年五险一金个人缴纳合计" />
          <em>元</em>
        </div>
      </label>
      <label class="tool-field">
        <span class="tool-label">专项附加扣除合计</span>
        <div class="tool-input-affix">
          <input v-model="specialAddDeduction" type="number" step="0.01" min="0" placeholder="子女教育、住房租金、赡养老人等" />
          <em>元</em>
        </div>
      </label>
      <label class="tool-field tool-field--full">
        <span class="tool-label">全年一次性奖金收入（可选）</span>
        <div class="tool-input-affix">
          <input v-model="annualBonus" type="number" step="0.01" min="0" placeholder="没有年终奖可留空或填 0" />
          <em>元</em>
        </div>
      </label>
    </div>

    <div class="tool-actions">
      <button type="button" class="btn btn--primary" @click="calculate">
        <AppIcon name="calculator" />开始计算
      </button>
      <button type="button" class="btn" @click="reset">清空</button>
    </div>

    <div v-if="error" class="tool-alert tool-alert--error">
      <AppIcon name="exclamation-circle" /><span>{{ error }}</span>
    </div>

    <div v-if="result" class="tool-result">
      <div class="tool-result__head">
        <h3>汇算结果对比</h3>
        <span class="count-pill">已缴税额 {{ money(result.oldTax) }}</span>
      </div>
      <div class="tax-compare">
        <section
          v-for="plan in plans"
          :key="plan.key"
          class="tax-card"
          :class="{ 'is-better': result.better === plan.key }"
        >
          <header class="tax-card__head">
            <div>
              <h4>{{ plan.title }}</h4>
              <p>{{ plan.desc }}</p>
            </div>
            <span v-if="result.better === plan.key" class="tax-card__badge">更优方案</span>
          </header>
          <dl class="result-list">
            <div>
              <dt>应纳税额</dt>
              <dd>{{ money(result[`tax${plan.key}`]) }}</dd>
            </div>
            <div>
              <dt>已缴税额</dt>
              <dd>{{ money(result.oldTax) }}</dd>
            </div>
            <div class="result-list__highlight">
              <dt>{{ result[`refund${plan.key}`] >= 0 ? '可退税额' : '应补税额' }}</dt>
              <dd>{{ money(Math.abs(result[`refund${plan.key}`])) }}</dd>
            </div>
          </dl>
        </section>
      </div>
      <p class="tool-hint">计算结果仅供参考，请以个人所得税 App 与税务机关口径为准。</p>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'

const income = ref('')
const oldTax = ref('')
const specialDeduction = ref('')
const specialAddDeduction = ref('')
const annualBonus = ref('')
const error = ref('')
const result = ref(null)

const plans = [
  { key: 'A', title: '并入综合所得计税', desc: '年终奖并入年度综合所得统一计算' },
  { key: 'B', title: '年终奖单独计税', desc: '年终奖与综合所得分开计算后合并' },
]

function getAccumulativeTax(amount) {
  if (amount <= 36000) return amount * 0.03
  if (amount <= 144000) return amount * 0.1 - 2520
  if (amount <= 300000) return amount * 0.2 - 16920
  if (amount <= 420000) return amount * 0.25 - 31920
  if (amount <= 660000) return amount * 0.3 - 52920
  if (amount <= 960000) return amount * 0.35 - 85920
  return amount * 0.45 - 181920
}

function money(n) {
  return `¥ ${Number(n).toFixed(2)}`
}

function parseField(raw, label, allowEmpty = false) {
  const value = String(raw ?? '').trim()
  if (!value) {
    if (allowEmpty) return 0
    throw new Error(`请填写「${label}」`)
  }
  const num = Number(value)
  if (!Number.isFinite(num) || num < 0) {
    throw new Error(`「${label}」请输入有效的非负数值`)
  }
  return num
}

function calculate() {
  error.value = ''
  result.value = null
  try {
    const inc = parseField(income.value, '收入合计')
    const paid = parseField(oldTax.value, '已申报税额合计')
    const special = parseField(specialDeduction.value, '专项扣除合计')
    const specialAdd = parseField(specialAddDeduction.value, '专项附加扣除合计')
    const bonus = parseField(annualBonus.value, '全年一次性奖金收入', true)

    const taxableA = inc - 60000 - special - specialAdd
    const taxA = Math.max(0, getAccumulativeTax(taxableA))

    const taxableB = inc - bonus - 60000 - special - specialAdd
    const taxB = Math.max(0, getAccumulativeTax(taxableB) + getAccumulativeTax(bonus))

    result.value = {
      oldTax: paid,
      taxA,
      taxB,
      refundA: paid - taxA,
      refundB: paid - taxB,
      better: taxA <= taxB ? 'A' : 'B',
    }
  } catch (err) {
    error.value = err.message
  }
}

function reset() {
  income.value = ''
  oldTax.value = ''
  specialDeduction.value = ''
  specialAddDeduction.value = ''
  annualBonus.value = ''
  error.value = ''
  result.value = null
}
</script>
