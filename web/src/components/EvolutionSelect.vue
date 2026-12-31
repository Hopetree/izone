<template>
  <div
    ref="root"
    class="evolution-toolbar__select"
    :class="{ 'is-active': active, 'is-open': open, 'is-align-end': align === 'end' }"
    @keydown="onKeydown"
    @focusout="onFocusOut"
  >
    <button
      ref="triggerRef"
      type="button"
      class="evolution-toolbar__trigger"
      :aria-label="ariaLabel"
      :title="currentLabel"
      aria-haspopup="listbox"
      :aria-expanded="open"
      :aria-controls="menuId"
      :aria-activedescendant="open && activeIndex >= 0 ? optionId(activeIndex) : undefined"
      @click="toggleMenu"
    >
      <AppIcon v-if="icon" :name="icon" class="evolution-toolbar__select-icon" />
      <span class="evolution-toolbar__value">{{ currentLabel }}</span>
      <AppIcon name="angle-down" class="evolution-toolbar__select-arrow" />
    </button>

    <Transition name="evolution-menu">
      <div
        v-if="open"
        :id="menuId"
        ref="panelRef"
        class="evolution-toolbar__panel"
        role="listbox"
        :aria-label="ariaLabel"
      >
        <button
          v-for="(option, index) in options"
          :id="optionId(index)"
          :key="String(option.value)"
          type="button"
          role="option"
          class="evolution-toolbar__option"
          :class="{ 'is-selected': option.value === modelValue, 'is-highlighted': index === activeIndex }"
          :aria-selected="option.value === modelValue"
          :data-index="index"
          tabindex="-1"
          @mouseenter="activeIndex = index"
          @click="choose(option)"
        >
          <span class="evolution-toolbar__option-label">{{ option.label }}</span>
          <span class="evolution-toolbar__check" aria-hidden="true">
            <AppIcon v-if="option.value === modelValue" name="check" />
          </span>
        </button>
      </div>
    </Transition>
  </div>
</template>

<script setup>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'

let selectMenuSeq = 0

const props = defineProps({
  modelValue: { type: [String, Number], default: '' },
  options: { type: Array, default: () => [] },
  icon: { type: String, default: '' },
  ariaLabel: { type: String, default: '' },
  active: { type: Boolean, default: false },
  align: { type: String, default: 'start' },
})

const emit = defineEmits(['update:modelValue'])

const root = ref(null)
const triggerRef = ref(null)
const panelRef = ref(null)
const open = ref(false)
const activeIndex = ref(-1)
const menuId = `evolution-menu-${++selectMenuSeq}`

const currentLabel = computed(() => {
  const selected = props.options.find((option) => option.value === props.modelValue)
  return selected?.label || props.options[0]?.label || ''
})

function optionId(index) {
  return `${menuId}-option-${index}`
}

function selectedIndex() {
  return props.options.findIndex((option) => option.value === props.modelValue)
}

function scrollActiveIntoView() {
  if (activeIndex.value < 0) return
  nextTick(() => {
    panelRef.value?.querySelector(`[data-index="${activeIndex.value}"]`)?.scrollIntoView({ block: 'nearest' })
  })
}

function openMenu(preferLast = false) {
  if (!props.options.length) return
  const selected = selectedIndex()
  open.value = true
  activeIndex.value = selected >= 0 ? selected : (preferLast ? props.options.length - 1 : 0)
  scrollActiveIntoView()
}

function closeMenu(restoreFocus = false) {
  if (!open.value) return
  open.value = false
  activeIndex.value = -1
  if (restoreFocus) nextTick(() => triggerRef.value?.focus())
}

function toggleMenu() {
  if (open.value) closeMenu()
  else openMenu()
}

function moveActive(delta) {
  const total = props.options.length
  if (!total) return
  activeIndex.value = (activeIndex.value + delta + total) % total
  scrollActiveIntoView()
}

function choose(option) {
  emit('update:modelValue', option.value)
  closeMenu(true)
}

function onKeydown(event) {
  const { key } = event
  if (key === 'ArrowDown' || key === 'ArrowUp') {
    event.preventDefault()
    if (!open.value) {
      openMenu(key === 'ArrowUp')
    } else {
      moveActive(key === 'ArrowDown' ? 1 : -1)
    }
    return
  }
  if (!open.value) return
  if (key === 'Home') {
    event.preventDefault()
    activeIndex.value = 0
    scrollActiveIntoView()
  } else if (key === 'End') {
    event.preventDefault()
    activeIndex.value = props.options.length - 1
    scrollActiveIntoView()
  } else if (key === 'Enter' || key === ' ') {
    event.preventDefault()
    const option = props.options[activeIndex.value]
    if (option) choose(option)
  } else if (key === 'Escape') {
    event.preventDefault()
    closeMenu(true)
  } else if (key === 'Tab') {
    closeMenu()
  }
}

function onFocusOut(event) {
  if (!root.value?.contains(event.relatedTarget)) closeMenu()
}

function onDocumentPointerDown(event) {
  if (!root.value?.contains(event.target)) closeMenu()
}

watch(
  () => props.modelValue,
  () => {
    if (open.value) activeIndex.value = Math.max(selectedIndex(), 0)
  }
)

onMounted(() => {
  document.addEventListener('pointerdown', onDocumentPointerDown)
})

onBeforeUnmount(() => {
  document.removeEventListener('pointerdown', onDocumentPointerDown)
})
</script>
