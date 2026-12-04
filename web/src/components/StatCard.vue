<template>
  <div class="stat-card" :class="{ alert }">
    <span class="label">{{ label }}</span>
    <span class="value">{{ value }}</span>
    <span v-if="hint" class="muted" style="font-size: 12px">{{ hint }}</span>
  </div>
</template>

<script setup lang="ts">
defineProps<{ label: string; value: string | number; hint?: string; alert?: boolean }>()
</script>
