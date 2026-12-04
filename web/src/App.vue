<template>
  <el-config-provider :locale="epLocale">
    <router-view />
  </el-config-provider>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { elementLocale } from '@/i18n'

const epLocale = computed(() => elementLocale())
</script>
