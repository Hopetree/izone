<template>
  <div class="state-view" :class="{ 'state-view--compact': compact }" role="status">
    <div class="state-view__art" aria-hidden="true">
      <span class="state-view__icon"><AppIcon :name="icon" /></span>
      <span v-if="code" class="state-view__code">{{ code }}</span>
    </div>
    <div class="state-view__content">
      <span v-if="eyebrow" class="eyebrow">{{ eyebrow }}</span>
      <h2>{{ title }}</h2>
      <p v-if="description">{{ description }}</p>
      <div v-if="$slots.default" class="state-view__actions">
        <slot />
      </div>
    </div>
  </div>
</template>

<script setup>
defineProps({
  icon: { type: String, default: 'inbox' },
  code: { type: String, default: '' },
  eyebrow: { type: String, default: '' },
  title: { type: String, default: '' },
  description: { type: String, default: '' },
  compact: { type: Boolean, default: false },
})
</script>
