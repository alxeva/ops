<template>
  <el-dropdown trigger="click" @command="onCommand">
    <button class="btn ghost sm locale-switch" aria-haspopup="true">
      <span class="locale-label">{{ currentLabel }}</span>
      <span class="caret">▾</span>
    </button>
    <template #dropdown>
      <el-dropdown-menu>
        <el-dropdown-item
          v-for="opt in LOCALE_OPTIONS"
          :key="opt.value"
          :command="opt.value"
          :class="{ 'is-active': opt.value === locale }"
        >
          {{ opt.label }}
        </el-dropdown-item>
      </el-dropdown-menu>
    </template>
  </el-dropdown>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { LOCALE_OPTIONS, currentLocale, setLocale, type Locale } from '@/i18n'

const locale = computed(currentLocale)
const currentLabel = computed(
  () => LOCALE_OPTIONS.find((o) => o.value === locale.value)?.label || locale.value
)

function onCommand(value: Locale) {
  if (value !== locale.value) setLocale(value)
}
</script>

<style scoped>
.locale-switch {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  cursor: pointer;
}
.locale-label {
  font-size: 13px;
}
.is-active {
  color: var(--el-color-primary);
  font-weight: 600;
}
</style>
