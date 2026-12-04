<template>
  <el-tag :type="meta.type as any" size="small" effect="light">{{ meta.label }}</el-tag>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { INCIDENT_STATUS, IMPROVEMENT_STATUS, KB_STATUS, LEAVE_STATUS, PLAN_STATUS, TASK_STATUS } from '@/utils/format'

const props = defineProps<{ kind: 'task' | 'incident' | 'improvement' | 'leave' | 'plan' | 'kb'; status?: string }>()

const maps: Record<string, Record<string, { label: string; type: string }>> = {
  task: TASK_STATUS,
  incident: INCIDENT_STATUS,
  improvement: IMPROVEMENT_STATUS,
  leave: LEAVE_STATUS,
  plan: PLAN_STATUS,
  kb: KB_STATUS
}

const meta = computed(() => {
  const value = props.status || ''
  return maps[props.kind]?.[value] || { label: value || '—', type: 'info' }
})
</script>
