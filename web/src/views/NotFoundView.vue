<template>
  <div style="height: 100%; display: flex; align-items: center; justify-content: center; background: var(--ops-bg)">
    <el-result icon="info" :title="$t('auth.notFoundTitle')" :sub-title="$t('auth.notFoundDesc')">
      <template #extra>
        <el-button type="primary" @click="$router.push('/dashboard')">{{ $t('auth.backToDashboard') }}</el-button>
      </template>
    </el-result>
  </div>
</template>

<script setup lang="ts"></script>
