<template>
  <div style="height: 100%; display: flex; align-items: center; justify-content: center; background: var(--ops-bg)">
    <el-result icon="warning" :title="$t('auth.forbiddenTitle')" :sub-title="$t('auth.forbiddenDesc')">
      <template #extra>
        <el-button type="primary" @click="$router.push('/dashboard')">{{ $t('auth.backToDashboard') }}</el-button>
      </template>
    </el-result>
  </div>
</template>

<script setup lang="ts"></script>
