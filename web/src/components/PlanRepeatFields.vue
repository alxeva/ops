<template>
  <el-form-item :label="$t('tasks.repeatLabel')">
    <div class="repeat-row">
      <el-radio-group v-model="repeatProxy">
        <el-radio value="none">{{ $t('tasks.repeatNone') }}</el-radio>
        <el-radio value="day">{{ $t('status.freq.day') }}</el-radio>
        <el-radio value="week">{{ $t('status.freq.week') }}</el-radio>
      </el-radio-group>
    </div>
    <div class="muted xs" style="width: 100%; margin-top: 4px">{{ $t('tasks.repeatHint') }}</div>
  </el-form-item>
  <el-form-item v-if="repeatProxy === 'week'" :label="$t('tasks.weekdaysLabel')">
    <el-checkbox-group v-model="weekdaysProxy" class="weekday-group" style="width: 100%">
      <el-checkbox v-for="d in WEEKDAY_OPTIONS" :key="d.value" :value="d.value">{{ d.label }}</el-checkbox>
    </el-checkbox-group>
  </el-form-item>
  <el-form-item v-if="repeatProxy !== 'none'" label=" ">
    <el-checkbox v-model="skipWeekendProxy">{{ $t('tasks.skipWeekend') }}</el-checkbox>
    <el-checkbox v-model="skipHolidayProxy">{{ $t('tasks.skipHoliday') }}</el-checkbox>
  </el-form-item>
  <el-form-item v-if="repeatProxy !== 'none'" :label="$t('tasks.owner')">
    <el-select v-model="ownerProxy" style="width: 100%" :placeholder="$t('tasks.selectOwners')">
      <el-option :label="$t('tasks.ownerModeOnduty')" value="onduty" />
      <el-option v-for="u in ownerCandidates" :key="u.id" :label="$t('tasks.nameWithCode', { name: u.name, code: u.emp_no })" :value="String(u.id)" />
    </el-select>
    <div class="muted xs" style="width: 100%; margin-top: 4px">
      {{ ownerProxy === 'onduty' ? $t('tasks.ownerModeOndutyHint') : $t('tasks.ownerModeFixedHint') }}
    </div>
  </el-form-item>
  <el-form-item v-if="repeatProxy !== 'none'" :label="$t('tasks.dateRangeLabel')">
    <div class="range-row">
      <el-date-picker v-model="startDateProxy" type="date" value-format="YYYY-MM-DD" clearable :placeholder="$t('tasks.startDateLabel')" style="width: 140px" />
      <span class="muted">-</span>
      <el-date-picker v-model="endDateProxy" type="date" value-format="YYYY-MM-DD" clearable :placeholder="$t('tasks.endDateLabel')" style="width: 140px" />
    </div>
    <div class="muted xs" style="width: 100%; margin-top: 4px">{{ $t('tasks.endDateHint') }}</div>
  </el-form-item>
  <el-form-item v-if="repeatProxy !== 'none'" :label="$t('tasks.formTime')">
    <el-time-picker v-model="taskTimeProxy" value-format="HH:mm" format="HH:mm" :placeholder="$t('tasks.formTimePlaceholder')" style="width: 150px" />
  </el-form-item>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useMetaStore } from '@/stores/meta'

const { t } = useI18n()
const meta = useMetaStore()

const props = defineProps<{
  repeat: string
  intervalVal: number
  weekdays: number[]
  monthDays: number[]
  startDate: string
  endDate: string
  ownerMode: string
  ownerIds: string[]
  taskTime: string
  skipWeekend: boolean
  skipHoliday: boolean
}>()

const emit = defineEmits<{
  (e: 'update:repeat', v: string): void
  (e: 'update:intervalVal', v: number): void
  (e: 'update:weekdays', v: number[]): void
  (e: 'update:monthDays', v: number[]): void
  (e: 'update:startDate', v: string): void
  (e: 'update:endDate', v: string): void
  (e: 'update:ownerMode', v: string): void
  (e: 'update:ownerIds', v: string[]): void
  (e: 'update:taskTime', v: string): void
  (e: 'update:skipWeekend', v: boolean): void
  (e: 'update:skipHoliday', v: boolean): void
}>()

const WEEKDAY_OPTIONS = [1, 2, 3, 4, 5, 6, 7].map((d) => ({ value: d, label: t(`tasks.wd${d}`) }))

// 负责人候选：在职且非管理员
const ownerCandidates = computed(() => meta.users.filter((u: any) => u.role !== 'admin' && u.status !== 'disabled'))

const repeatProxy = computed({
  get: () => props.repeat,
  set: (v) => {
    emit('update:repeat', v)
    if (v === 'week') emit('update:weekdays', props.weekdays.length ? props.weekdays : [1, 2, 3, 4, 5])
  }
})
const weekdaysProxy = computed({ get: () => props.weekdays, set: (v) => emit('update:weekdays', v) })
// 起止日期：start = 间隔锚点，end = 停止生成的日期（独立输入，留空 = 无限期）
const startDateProxy = computed({ get: () => props.startDate, set: (v) => emit('update:startDate', v || '') })
const endDateProxy = computed({ get: () => props.endDate, set: (v) => emit('update:endDate', v || '') })
// 负责人下拉：onduty = 当班人模式；具体人员 = 固定负责人模式
const ownerProxy = computed({
  get: () => {
    if (props.ownerMode !== 'fixed') return 'onduty'
    return props.ownerIds.length ? props.ownerIds[0] : 'onduty'
  },
  set: (v) => {
    if (!v || v === 'onduty') {
      emit('update:ownerMode', 'onduty')
      emit('update:ownerIds', [])
      return
    }
    emit('update:ownerMode', 'fixed')
    emit('update:ownerIds', [v])
  }
})
const taskTimeProxy = computed({ get: () => props.taskTime, set: (v) => emit('update:taskTime', v || '') })
const skipWeekendProxy = computed({ get: () => props.skipWeekend, set: (v) => emit('update:skipWeekend', v) })
const skipHolidayProxy = computed({ get: () => props.skipHoliday, set: (v) => emit('update:skipHoliday', v) })
</script>

<style scoped>
.repeat-row {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  width: 100%;
}
.range-row {
  display: flex;
  align-items: center;
  gap: 6px;
}
/* 星期复选框单行排列：flex + gap，覆盖默认 margin */
.weekday-group {
  display: flex;
  flex-wrap: nowrap;
  column-gap: 16px;
  width: 100%;
}
.weekday-group :deep(.el-checkbox) {
  margin-right: 0;
  height: auto;
}
</style>
