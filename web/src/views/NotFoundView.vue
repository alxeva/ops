<template>
  <div style="height: 100%; display: flex; align-items: center; justify-content: center; background: var(--ops-bg)">
    <el-result icon="info" title="404 页面不存在" sub-title="访问的地址不存在或已被移除。">
      <template #extra>
        <el-button type="primary" @click="$router.push('/dashboard')">返回值班台</el-button>
      </template>
    </el-result>
  </div>
</template>

<script setup lang="ts"></script>
