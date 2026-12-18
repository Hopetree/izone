<template>
  <div class="transfer">
    <div class="transfer__panel">
      <div class="transfer__head">
        <span class="transfer__title">{{ leftTitle }}</span>
        <span class="transfer__count">{{ availableOptions.length }}</span>
      </div>
      <div class="transfer__search">
        <svg viewBox="0 0 20 20" aria-hidden="true">
          <circle cx="8.5" cy="8.5" r="5.5" fill="none" stroke="currentColor" stroke-width="1.6" />
          <path d="m12.7 12.7 4 4" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" />
        </svg>
        <input v-model="leftQuery" type="text" :placeholder="leftPlaceholder" />
      </div>
      <div class="transfer__list">
        <TransitionGroup tag="div" name="transfer-right" class="transfer__items">
          <button
            v-for="opt in filteredAvailable"
            :key="keyOf(opt)"
            type="button"
            class="transfer__item"
            :title="`点击添加到${rightTitle}`"
            @click="moveToSelected(opt)"
          >
            <span class="transfer__item-label">{{ opt.label }}</span>
            <svg class="transfer__item-icon" viewBox="0 0 20 20" aria-hidden="true">
              <path d="M4 10h11M11 6l4 4-4 4" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" />
            </svg>
          </button>
        </TransitionGroup>
        <div v-if="!filteredAvailable.length" class="transfer__empty">
          {{ leftQuery ? '没有匹配项' : '已全部选择' }}
        </div>
      </div>
    </div>

    <div class="transfer__mid" aria-hidden="true">
      <div class="transfer__flow">
        <svg viewBox="0 0 24 24">
          <path d="M4 12h15M13 6l6 6-6 6" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" />
        </svg>
      </div>
    </div>

    <div class="transfer__panel transfer__panel--selected">
      <div class="transfer__head">
        <span class="transfer__title">{{ rightTitle }}</span>
        <div class="transfer__head-right">
          <span class="transfer__count">{{ selectedOptions.length }}</span>
          <button v-if="selectedOptions.length" type="button" class="transfer__clear" @click="clearAll">清空</button>
        </div>
      </div>
      <div class="transfer__search">
        <svg viewBox="0 0 20 20" aria-hidden="true">
          <circle cx="8.5" cy="8.5" r="5.5" fill="none" stroke="currentColor" stroke-width="1.6" />
          <path d="m12.7 12.7 4 4" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" />
        </svg>
        <input v-model="rightQuery" type="text" :placeholder="rightPlaceholder" />
      </div>
      <div class="transfer__list">
        <TransitionGroup tag="div" name="transfer-left" class="transfer__items">
          <button
            v-for="opt in filteredSelected"
            :key="keyOf(opt)"
            type="button"
            class="transfer__item transfer__item--selected"
            :title="`点击移回${leftTitle}`"
            @click="removeFromSelected(opt)"
          >
            <span class="transfer__item-label">{{ opt.label }}</span>
            <svg class="transfer__item-icon transfer__item-icon--remove" viewBox="0 0 20 20" aria-hidden="true">
              <path d="M6 6l8 8M14 6l-8 8" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" />
            </svg>
          </button>
        </TransitionGroup>
        <div v-if="!filteredSelected.length" class="transfer__empty">
          {{ rightQuery ? '没有匹配项' : '暂未选择' }}
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'

const props = defineProps({
  modelValue: { type: Array, default: () => [] },
  options: { type: Array, default: () => [] },
  leftTitle: { type: String, default: '可选' },
  rightTitle: { type: String, default: '已选' },
  leftPlaceholder: { type: String, default: '搜索...' },
  rightPlaceholder: { type: String, default: '搜索已选...' },
})
const emit = defineEmits(['update:modelValue'])

const leftQuery = ref('')
const rightQuery = ref('')

const normalizedOptions = computed(() =>
  (props.options || []).map((opt) => ({
    label: String(opt?.label ?? opt ?? ''),
    value: opt?.value ?? opt,
  }))
)

const selectedSet = computed(() => new Set((props.modelValue || []).map((v) => String(v))))

function keyOf(opt) {
  return String(opt.value)
}

function matches(opt, q) {
  if (!q.trim()) return true
  return opt.label.toLowerCase().includes(q.trim().toLowerCase())
}

const selectedOptions = computed(() => normalizedOptions.value.filter((opt) => selectedSet.value.has(keyOf(opt))))
const availableOptions = computed(() => normalizedOptions.value.filter((opt) => !selectedSet.value.has(keyOf(opt))))
const filteredAvailable = computed(() => availableOptions.value.filter((opt) => matches(opt, leftQuery.value)))
const filteredSelected = computed(() => selectedOptions.value.filter((opt) => matches(opt, rightQuery.value)))

function emitValues(values) {
  emit('update:modelValue', values)
}

function moveToSelected(opt) {
  if (selectedSet.value.has(keyOf(opt))) return
  emitValues([...(props.modelValue || []), opt.value])
}

function removeFromSelected(opt) {
  const k = keyOf(opt)
  emitValues((props.modelValue || []).filter((v) => String(v) !== k))
}

function clearAll() {
  emitValues([])
}
</script>
