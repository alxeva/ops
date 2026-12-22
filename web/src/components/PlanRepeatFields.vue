<template>
  <el-form-item :label="$t('tasks.repeatLabel')">
    <el-radio-group v-model="repeatProxy">
      <el-radio value="none">{{ $t('tasks.repeatNone') }}</el-radio>
      <el-radio value="day">{{ $t('status.freq.day') }}</el-radio>
      <el-radio value="week">{{ $t('status.freq.week') }}</el-radio>
      <el-radio value="month">{{ $t('status.freq.month') }}</el-radio>
    </el-radio-group>
    <div class="muted xs" style="width: 100%; margin-top: 4px">{{ $t('tasks.repeatHint') }}</div>
  </el-form-item>
  <template v-if="repeatProxy === 'week'">
    <el-form-item :label="$t('tasks.repeatWeekLabel')">
      <span class="muted small">{{ $t('tasks.everyPrefix') }}</span>
      <el-input-number v-model="intervalProxy" :min="1" :max="52" size="small" style="width: 92px; margin: 0 6px" />
      <span class="muted small">{{ $t('tasks.weekUnit') }}</span>
    </el-form-item>
    <el-form-item :label="$t('tasks.weekdaysLabel')">
      <el-select v-model="weekdaysProxy" multiple collapse-tags collapse-tags-tooltip :placeholder="$t('tasks.selectWeekdays')" style="width: 100%">
        <el-option v-for="d in WEEKDAY_OPTIONS" :key="d.value" :label="d.label" :value="d.value" />
      </el-select>
    </el-form-item>
  </template>
  <template v-else-if="repeatProxy === 'month'">
    <el-form-item :label="$t('tasks.repeatMonthLabel')">
      <span class="muted small">{{ $t('tasks.everyPrefix') }}</span>
      <el-input-number v-model="intervalProxy" :min="1" :max="24" size="small" style="width: 92px; margin: 0 6px" />
      <span class="muted small">{{ $t('tasks.monthUnit') }}</span>
    </el-form-item>
    <el-form-item :label="$t('tasks.monthDaysLabel')">
      <el-select v-model="monthDaysProxy" multiple collapse-tags collapse-tags-tooltip :placeholder="$t('tasks.selectMonthDays')" style="width: 100%">
        <el-option v-for="d in 31" :key="d" :label="String(d)" :value="d" />
      </el-select>
      <div class="muted xs" style="margin-top: 4px">{{ $t('tasks.monthDaysHint') }}</div>
    </el-form-item>
  </template>
  <el-form-item v-if="repeatProxy !== 'none'" :label="$t('tasks.ownerModeLabel')">
    <el-radio-group v-model="ownerModeProxy">
      <el-radio value="onduty">{{ $t('tasks.ownerModeOnduty') }}</el-radio>
      <el-radio value="fixed">{{ $t('tasks.ownerModeFixed') }}</el-radio>
    </el-radio-group>
    <div class="muted xs" style="width: 100%; margin-top: 4px">
      {{ ownerModeProxy === 'fixed' ? $t('tasks.ownerModeFixedHint') : $t('tasks.ownerModeOndutyHint') }}
    </div>
  </el-form-item>
  <el-form-item v-if="repeatProxy !== 'none'" :label="$t('tasks.endDateLabel')">
    <el-date-picker v-model="endDateProxy" type="date" value-format="YYYY-MM-DD" clearable :placeholder="$t('tasks.endDatePlaceholder')" style="width: 180px" />
    <div class="muted xs" style="width: 100%; margin-top: 4px">{{ $t('tasks.endDateHint') }}</div>
  </el-form-item>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()

const props = defineProps<{
  repeat: string
  intervalVal: number
  weekdays: number[]
  monthDays: number[]
  endDate: string
  ownerMode: string
}>()

const emit = defineEmits<{
  (e: 'update:repeat', v: string): void
  (e: 'update:intervalVal', v: number): void
  (e: 'update:weekdays', v: number[]): void
  (e: 'update:monthDays', v: number[]): void
  (e: 'update:endDate', v: string): void
  (e: 'update:ownerMode', v: string): void
}>()

const WEEKDAY_OPTIONS = [1, 2, 3, 4, 5, 6, 7].map((d) => ({ value: d, label: t(`tasks.wd${d}`) }))

const repeatProxy = computed({
  get: () => props.repeat,
  set: (v) => {
    emit('update:repeat', v)
    if (v === 'week') emit('update:weekdays', props.weekdays.length ? props.weekdays : [1])
    if (v === 'month') emit('update:monthDays', props.monthDays.length ? props.monthDays : [1])
  }
})
const intervalProxy = computed({ get: () => props.intervalVal, set: (v) => emit('update:intervalVal', v || 1) })
const weekdaysProxy = computed({ get: () => props.weekdays, set: (v) => emit('update:weekdays', v) })
const monthDaysProxy = computed({ get: () => props.monthDays, set: (v) => emit('update:monthDays', v) })
const endDateProxy = computed({ get: () => props.endDate, set: (v) => emit('update:endDate', v || '') })
const ownerModeProxy = computed({ get: () => props.ownerMode, set: (v) => emit('update:ownerMode', v) })
</script>
