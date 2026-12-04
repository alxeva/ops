<template>
  <el-tag :type="meta.type as any" size="small" effect="light">{{ label }}</el-tag>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { INCIDENT_STATUS, IMPROVEMENT_STATUS, KB_STATUS, LEAVE_STATUS, PLAN_STATUS, TASK_STATUS, statusLabel } from '@/utils/format'

const props = defineProps<{ kind: 'task' | 'incident' | 'improvement' | 'leave' | 'plan' | 'kb'; status?: string }>()

const typeMaps: Record<string, Record<string, { type: string }>> = {
  task: TASK_STATUS,
  incident: INCIDENT_STATUS,
  improvement: IMPROVEMENT_STATUS,
  leave: LEAVE_STATUS,
  plan: PLAN_STATUS,
  kb: KB_STATUS
}

const meta = computed(() => {
  const value = props.status || ''
  return typeMaps[props.kind]?.[value] || { type: 'info' }
})

const label = computed(() => statusLabel(props.kind, props.status))
</script>
