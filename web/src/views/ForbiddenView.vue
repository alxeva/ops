<template>
  <div style="height: 100%; display: flex; align-items: center; justify-content: center; background: var(--ops-bg)">
    <el-result icon="warning" title="403 无访问权限" sub-title="当前账号角色无法访问该页面，请联系管理员调整权限。">
      <template #extra>
        <el-button type="primary" @click="$router.push('/dashboard')">返回值班台</el-button>
      </template>
    </el-result>
  </div>
</template>

<script setup lang="ts"></script>
