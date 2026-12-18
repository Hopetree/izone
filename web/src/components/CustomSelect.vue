<template>
  <div class="cselect" :class="{ 'is-open': isOpen, 'is-disabled': disabled }" ref="rootRef">
    <button
      ref="triggerRef"
      type="button"
      class="cselect__trigger"
      :disabled="disabled"
      role="combobox"
      aria-haspopup="listbox"
      :aria-expanded="isOpen"
      :aria-label="ariaLabel"
      @click="toggle"
      @keydown="onKeydown"
    >
      <span class="cselect__label" :class="{ 'is-placeholder': !selectedOption }">
        {{ selectedOption ? selectedOption.label : placeholder }}
      </span>
      <svg class="cselect__arrow" viewBox="0 0 20 20" aria-hidden="true">
        <path d="M5.5 7.5 10 12l4.5-4.5" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" />
      </svg>
    </button>

    <Teleport to="body">
      <div
        v-if="isOpen"
        ref="menuRef"
        class="cselect__menu"
        role="listbox"
        :style="menuStyle"
        @mousedown.prevent
      >
        <div v-if="!normalizedOptions.length" class="cselect__empty">暂无选项</div>
        <div
          v-for="(opt, idx) in normalizedOptions"
          :key="`${opt.value}-${idx}`"
          class="cselect__option"
          :class="{ 'is-active': idx === activeIndex, 'is-selected': isSelected(opt), 'is-disabled': opt.disabled }"
          role="option"
          :aria-selected="isSelected(opt)"
          @mouseenter="!opt.disabled && (activeIndex = idx)"
          @click="selectOption(opt)"
        >
          <span class="cselect__option-label">{{ opt.label }}</span>
          <svg v-if="isSelected(opt)" class="cselect__check" viewBox="0 0 20 20" aria-hidden="true">
            <path d="m4.5 10.5 3.5 3.5 7.5-8" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" />
          </svg>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, computed, watch, nextTick, onMounted, onBeforeUnmount } from 'vue'

const props = defineProps({
  modelValue: { type: [String, Number, Boolean, null], default: '' },
  options: { type: Array, default: () => [] },
  placeholder: { type: String, default: '请选择' },
  disabled: { type: Boolean, default: false },
  ariaLabel: { type: String, default: '' },
})
const emit = defineEmits(['update:modelValue', 'change'])

const rootRef = ref(null)
const triggerRef = ref(null)
const menuRef = ref(null)
const isOpen = ref(false)
const activeIndex = ref(-1)
const menuStyle = ref({})

const normalizedOptions = computed(() =>
  (props.options || []).map((opt) => {
    if (opt && typeof opt === 'object' && 'label' in opt) {
      return { label: String(opt.label ?? ''), value: opt.value, disabled: !!opt.disabled }
    }
    return { label: String(opt ?? ''), value: opt, disabled: false }
  })
)

function sameValue(a, b) {
  if (a === b) return true
  if (a == null || b == null) return false
  return String(a) === String(b)
}

const selectedOption = computed(() =>
  normalizedOptions.value.find((opt) => sameValue(opt.value, props.modelValue)) || null
)

function isSelected(opt) {
  return sameValue(opt.value, props.modelValue)
}

function toggle() {
  if (props.disabled) return
  if (isOpen.value) close()
  else open()
}

function open() {
  if (props.disabled) return
  isOpen.value = true
  const currentIdx = normalizedOptions.value.findIndex((opt) => isSelected(opt) && !opt.disabled)
  activeIndex.value = currentIdx >= 0 ? currentIdx : normalizedOptions.value.findIndex((o) => !o.disabled)
  nextTick(() => {
    updatePosition()
    window.addEventListener('scroll', updatePosition, true)
    window.addEventListener('resize', updatePosition)
    document.addEventListener('mousedown', onOutsideClick, true)
    scrollActiveIntoView()
  })
}

function close() {
  if (!isOpen.value) return
  isOpen.value = false
  activeIndex.value = -1
  window.removeEventListener('scroll', updatePosition, true)
  window.removeEventListener('resize', updatePosition)
  document.removeEventListener('mousedown', onOutsideClick, true)
}

function scrollActiveIntoView() {
  const menu = menuRef.value
  if (!menu) return
  const el = menu.querySelector('.cselect__option.is-active')
  if (!el) return
  const menuRect = menu.getBoundingClientRect()
  const elRect = el.getBoundingClientRect()
  if (elRect.top < menuRect.top) {
    menu.scrollTop -= menuRect.top - elRect.top + 4
  } else if (elRect.bottom > menuRect.bottom) {
    menu.scrollTop += elRect.bottom - menuRect.bottom + 4
  }
}

function updatePosition() {
  if (!isOpen.value || !triggerRef.value) return
  const rect = triggerRef.value.getBoundingClientRect()
  if (rect.bottom < 0 || rect.top > window.innerHeight) {
    close()
    return
  }
  const menuEl = menuRef.value
  const menuH = menuEl ? menuEl.offsetHeight : 240
  const gap = 6
  const margin = 8
  const width = Math.max(rect.width, 180)
  let left = rect.left
  if (left + width > window.innerWidth - margin) left = window.innerWidth - width - margin
  if (left < margin) left = margin
  const spaceBelow = window.innerHeight - rect.bottom - gap - margin
  const spaceAbove = rect.top - gap - margin
  let top
  let maxHeight
  if (spaceBelow >= menuH || spaceBelow >= spaceAbove) {
    top = rect.bottom + gap
    maxHeight = Math.max(120, spaceBelow)
  } else {
    maxHeight = Math.max(120, spaceAbove)
    const h = Math.min(menuH, maxHeight)
    top = rect.top - gap - h
  }
  menuStyle.value = {
    position: 'fixed',
    left: `${left}px`,
    top: `${Math.max(margin, top)}px`,
    width: `${width}px`,
    maxHeight: `${Math.max(120, maxHeight)}px`,
  }
}

function onOutsideClick(e) {
  if (!isOpen.value) return
  const target = e.target
  if (rootRef.value?.contains(target) || menuRef.value?.contains(target)) return
  close()
}

function selectOption(opt) {
  if (opt.disabled) return
  if (!sameValue(props.modelValue, opt.value)) {
    emit('update:modelValue', opt.value)
    emit('change', opt.value)
  }
  close()
  triggerRef.value?.focus()
}

function moveActive(delta) {
  const list = normalizedOptions.value
  if (!list.length) return
  let idx = activeIndex.value
  for (let step = 0; step < list.length; step++) {
    idx = (idx + delta + list.length) % list.length
    if (!list[idx].disabled) {
      activeIndex.value = idx
      break
    }
  }
  nextTick(scrollActiveIntoView)
}

function onKeydown(e) {
  if (props.disabled) return
  if (!isOpen.value) {
    if (['ArrowDown', 'ArrowUp', 'Enter', ' '].includes(e.key)) {
      e.preventDefault()
      open()
    }
    return
  }
  switch (e.key) {
    case 'ArrowDown':
      e.preventDefault()
      moveActive(1)
      break
    case 'ArrowUp':
      e.preventDefault()
      moveActive(-1)
      break
    case 'Home':
      e.preventDefault()
      activeIndex.value = normalizedOptions.value.findIndex((o) => !o.disabled)
      nextTick(() => updatePosition())
      break
    case 'End':
      e.preventDefault()
      {
        const list = normalizedOptions.value
        let idx = list.length - 1
        while (idx > 0 && list[idx].disabled) idx--
        activeIndex.value = idx
        nextTick(() => updatePosition())
      }
      break
    case 'Enter':
    case ' ':
      e.preventDefault()
      if (normalizedOptions.value[activeIndex.value]) {
        selectOption(normalizedOptions.value[activeIndex.value])
      }
      break
    case 'Escape':
      e.preventDefault()
      close()
      break
    case 'Tab':
      close()
      break
  }
}

watch(() => props.disabled, (v) => { if (v) close() })
watch(() => props.options, () => { if (isOpen.value) nextTick(updatePosition) }, { deep: true })
watch(isOpen, (open) => {
  if (open) {
    triggerRef.value?.setAttribute('aria-expanded', 'true')
  } else {
    triggerRef.value?.setAttribute('aria-expanded', 'false')
  }
})

onMounted(() => {
  // no-op; listeners are attached only while open
})
onBeforeUnmount(() => {
  window.removeEventListener('scroll', updatePosition, true)
  window.removeEventListener('resize', updatePosition)
  document.removeEventListener('mousedown', onOutsideClick, true)
})
</script>
