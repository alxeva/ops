<template>
  <div class="md-editor" :class="{ fullscreen }">
    <div class="md-toolbar">
      <button class="btn sm md-btn" type="button" title="加粗" @click="insert('**', '**', '加粗文字')">
        <svg class="md-ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linejoin="round"><path d="M7 4h6.2a4 4 0 0 1 0 8H7zM7 12h7a4 4 0 0 1 0 8H7z" /></svg>
      </button>
      <button class="btn sm md-btn" type="button" title="斜体" @click="insert('*', '*', '斜体文字')">
        <svg class="md-ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round"><path d="M19 5h-8M13 19H5M15 5l-6 14" /></svg>
      </button>
      <button class="btn sm md-btn" type="button" title="标题" @click="insert('\n## ', '\n', '小节标题')">
        <svg class="md-ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round"><path d="M6 5v14M18 5v14M6 12h12" /></svg>
      </button>
      <button class="btn sm md-btn" type="button" title="无序列表" @click="insert('\n- ', '\n', '列表项')">
        <svg class="md-ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round"><path d="M10 6h10M10 12h10M10 18h10" /><circle cx="5" cy="6" r="1.1" fill="currentColor" /><circle cx="5" cy="12" r="1.1" fill="currentColor" /><circle cx="5" cy="18" r="1.1" fill="currentColor" /></svg>
      </button>
      <button class="btn sm md-btn" type="button" title="有序列表" @click="insert('\n1. ', '\n', '列表项')">
        <svg class="md-ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round"><path d="M10 6h10M10 12h10M10 18h10M4 4.4l1.2-.8v4" /></svg>
      </button>
      <button class="btn sm md-btn" type="button" title="代码块" @click="insertRaw('\n```\n', '\n```\n', '代码或命令')">
        <svg class="md-ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M16 18l6-6-6-6M8 6l-6 6 6 6" /></svg>
      </button>
      <button class="btn sm md-btn" type="button" title="插入表格" @click="insertRaw('\n| 列1 | 列2 | 列3 |\n| --- | --- | --- |\n| 内容 | 内容 | 内容 |\n')">
        <svg class="md-ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linejoin="round"><rect x="3" y="5" width="18" height="14" rx="2" /><path d="M3 10h18M9 10v9M15 10v9" /></svg>
      </button>
      <button class="btn sm md-btn" type="button" title="链接" @click="insert('[', '](https://)', '链接文字')">
        <svg class="md-ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"><path d="M10.5 13.5a4 4 0 0 0 5.7 0l3-3a4 4 0 0 0-5.7-5.7l-1.8 1.8" /><path d="M13.5 10.5a4 4 0 0 0-5.7 0l-3 3a4 4 0 0 0 5.7 5.7l1.8-1.8" /></svg>
      </button>
      <button class="btn sm md-btn" type="button" title="上传图片" @click="pickImage">
        <svg class="md-ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linejoin="round"><rect x="3" y="4" width="18" height="16" rx="2" /><circle cx="8.5" cy="9.5" r="1.6" /><path d="M21 16.5l-5.2-5.2L6 21" /></svg>
      </button>
      <button class="btn sm md-btn" type="button" title="载入预设模板" @click="presetVisible = true">
        <svg class="md-ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linejoin="round" stroke-linecap="round"><path d="M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8z" /><path d="M14 3v5h5M9 13h6M9 17h4" /></svg>
      </button>
      <button class="btn sm md-btn" type="button" title="全屏编辑（Esc 退出）" @click="toggleFullscreen">
        <svg class="md-ico fs-enter" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M4 9V4h5M20 15v5h-5M20 9V4h-5M4 15v5h5" /></svg>
        <svg class="md-ico fs-exit" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M9 4v5H4M15 20v-5h5M15 4v5h5M9 20v-5H4" /></svg>
      </button>
      <span class="muted xs" style="margin-left: auto">支持直接粘贴截图</span>
      <span class="md-fs-hint">全屏编辑中 · 按 Esc 退出</span>
    </div>
    <textarea
      ref="textareaRef"
      :value="modelValue"
      class="textarea md-input"
      :rows="rows"
      :placeholder="placeholder"
      @input="onInput"
      @paste="onPasteImage"
    ></textarea>
    <div class="md-preview md-body" v-html="preview"></div>
    <input ref="fileRef" type="file" accept="image/*" multiple hidden @change="onPickImage" />
  </div>

  <el-dialog v-model="presetVisible" title="选择预设模板" width="720px">
    <div class="hint mb-s">基于 IT 运维常见场景的模板，载入后可继续编辑。</div>
    <div class="kb-tpl-list">
      <div v-for="tpl in PRESETS" :key="tpl.name" class="kb-tpl-item" @click="applyPreset(tpl)">
        <span class="ic">
          <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round" stroke-linecap="round"><path d="M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8z" /><path d="M14 3v5h5M9 13h6M9 17h4" /></svg>
        </span>
        <span class="txt">
          <span class="t">{{ tpl.name }}</span>
          <span class="d">{{ tpl.desc }}</span>
        </span>
      </div>
    </div>
    <template #footer>
      <button class="btn" @click="presetVisible = false">取消</button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import MarkdownIt from 'markdown-it'
import DOMPurify from 'dompurify'

const props = withDefaults(
  defineProps<{
    modelValue: string
    placeholder?: string
    rows?: number
  }>(),
  {
    placeholder: '用 Markdown 记录内容',
    rows: 16
  }
)
const emit = defineEmits<{ (e: 'update:modelValue', v: string): void }>()

const md = new MarkdownIt({ html: false, linkify: true, breaks: true })
const preview = computed(() => DOMPurify.sanitize(md.render(props.modelValue || '')))

const textareaRef = ref<HTMLTextAreaElement | null>(null)
const fileRef = ref<HTMLInputElement | null>(null)
const fullscreen = ref(false)
const presetVisible = ref(false)

const PRESETS = [
  {
    name: '故障排查与处置 SOP',
    desc: '按现象 → 排查 → 处置 → 验证的顺序记录一次完整故障处理',
    body: [
      '## 故障现象',
      '- 现象描述：',
      '- 影响范围：（业务系统 / 设备 / 机房区域）',
      '- 首次发现时间：',
      '- 发现来源：监控告警 / 巡检 / 用户反馈',
      '',
      '## 排查思路',
      '1. 确认影响范围是否扩大，判断是否需升级为应急事件',
      '2. 检查设备电源、运行指示灯与风扇状态',
      '3. 查看监控指标与系统日志中的关键报错',
      '4. 验证网络链路：`ping` / `telnet <ip> <port>` / `traceroute`',
      '5. 检查机房环境：温湿度、UPS、空调、漏水检测',
      '',
      '## 处置步骤',
      '1. ',
      '2. ',
      '',
      '## 验证与恢复',
      '- 验证方式：',
      '- 业务恢复时间：',
      '- 是否需升级处理：',
      '',
      '## 关联信息',
      '- 关联故障单：',
      '- 涉及设备：',
      '- 责任班组：'
    ].join('\n')
  },
  {
    name: '常见故障速查表',
    desc: '高频告警的现象、可能原因与快速处置对照表',
    body: [
      '## 常见故障速查表',
      '',
      '| 故障现象 | 可能原因 | 快速处置 |',
      '| --- | --- | --- |',
      '| 设备离线 / 心跳丢失 | 断电、网线松动、交换机端口异常 | 现场确认电源与网线，检查交换机端口灯状态 |',
      '| 机房温度告警 | 空调故障、冷热通道堵塞 | 切换备用空调，清理送风通道，记录温度曲线 |',
      '| UPS 告警 | 市电异常、电池老化 | 确认市电输入，检查电池组与负载率 |',
      '| 网络时延抖动 | 链路拥塞、光模块故障 | 查看端口流量与丢包率，替换光模块验证 |',
      '| 磁盘告警 | 坏道、RAID 降级 | 备份数据，更换故障盘并等待重建完成 |',
      '| 服务无响应 | 进程假死、连接数打满 | 查看进程与连接数，必要时重启服务并观察 |',
      '',
      '## 处置后记录',
      '- 处置人：',
      '- 处置时间：',
      '- 是否复发：'
    ].join('\n')
  },
  {
    name: '应急响应预案',
    desc: '故障分级、响应时限、上报对象与处置流程',
    body: [
      '## 适用范围',
      '适用于机房基础设施、网络、服务器与业务系统的重大故障处置。',
      '',
      '## 分级标准',
      '',
      '| 等级 | 判定标准 | 响应时限 | 上报对象 |',
      '| --- | --- | --- | --- |',
      '| 一级 | 核心业务中断，影响多区域 | 5 分钟内响应 | 值班主管、运维负责人 |',
      '| 二级 | 单系统或单区域不可用 | 15 分钟内响应 | 值班主管 |',
      '| 三级 | 局部功能异常，有替代方案 | 30 分钟内响应 | 值班员自行处置 |',
      '',
      '## 处置流程',
      '1. 接警确认：核对告警内容与影响面',
      '2. 快速止损：隔离故障，切换备用链路或设备',
      '3. 同步信息：按等级上报，保持 10 分钟一次进展同步',
      '4. 恢复验证：确认业务指标恢复至基线',
      '5. 复盘归档：24 小时内输出故障复盘与改进项',
      '',
      '## 联络清单',
      '- 值班电话：',
      '- 运维负责人：',
      '- 厂商支持：'
    ].join('\n')
  },
  {
    name: '变更操作手册',
    desc: '变更前检查、执行步骤、回滚方案与验证记录',
    body: [
      '## 变更概述',
      '- 变更内容：',
      '- 变更类型：常规 / 紧急',
      '- 计划窗口：',
      '- 影响范围：',
      '',
      '## 前置检查',
      '- [ ] 变更已审批通过',
      '- [ ] 配置与数据已备份',
      '- [ ] 回滚方案已确认',
      '- [ ] 相关方已通知',
      '',
      '## 操作步骤',
      '1. ',
      '2. ',
      '3. ',
      '',
      '## 回滚步骤',
      '1. ',
      '2. ',
      '',
      '## 验证与记录',
      '- 验证项：',
      '- 验证结果：',
      '- 执行人 / 复核人：'
    ].join('\n')
  },
  {
    name: '巡检作业要点',
    desc: '机房与设备的巡检项、判定标准与异常处置',
    body: [
      '## 巡检范围',
      '- 机房：',
      '- 设备：',
      '- 系统：',
      '',
      '## 巡检项与标准',
      '',
      '| 巡检项 | 正常标准 | 异常处置 |',
      '| --- | --- | --- |',
      '| 设备指示灯 | 无红色告警灯 | 记录并上报，安排检修 |',
      '| 机房温湿度 | 温度 18~27℃，湿度 40%~60% | 调整空调，超限立即上报 |',
      '| 网络连通性 | 关键链路丢包率 0 | 检查端口与光模块 |',
      '| 存储使用率 | 低于 80% | 清理或扩容 |',
      '| 日志告警 | 无未处理的高级别告警 | 逐条确认并闭环 |',
      '',
      '## 记录要求',
      '- 巡检时间：',
      '- 巡检人：',
      '- 异常项与处理结果：'
    ].join('\n')
  },
  {
    name: '部署上线检查清单',
    desc: '上线前后检查项、验证步骤与回滚触发条件',
    body: [
      '## 上线信息',
      '- 系统 / 模块：',
      '- 版本号：',
      '- 上线窗口：',
      '- 负责人：',
      '',
      '## 上线前检查',
      '- [ ] 代码已评审并合并',
      '- [ ] 配置项与密钥已确认',
      '- [ ] 数据库变更脚本已备份并可回滚',
      '- [ ] 监控与告警项已更新',
      '',
      '## 上线步骤',
      '1. ',
      '2. ',
      '',
      '## 上线后验证',
      '- [ ] 服务健康检查通过',
      '- [ ] 核心功能抽测通过',
      '- [ ] 监控无新增异常告警',
      '- [ ] 日志无持续报错',
      '',
      '## 回滚触发条件',
      '- 出现以下情况立即回滚：'
    ].join('\n')
  }
]

function onInput(e: Event) {
  emit('update:modelValue', (e.target as HTMLTextAreaElement).value)
}

function replaceSelection(before: string, after: string, placeholder: string) {
  const ta = textareaRef.value
  if (!ta) {
    emit('update:modelValue', `${props.modelValue || ''}${before}${placeholder}${after}`)
    return
  }
  const start = ta.selectionStart ?? (props.modelValue || '').length
  const end = ta.selectionEnd ?? start
  const selected = (props.modelValue || '').slice(start, end) || placeholder
  const next = (props.modelValue || '').slice(0, start) + `${before}${selected}${after}` + (props.modelValue || '').slice(end)
  emit('update:modelValue', next)
  nextTick(() => {
    ta.value = next
    ta.focus()
    const pos = start + before.length + selected.length
    ta.selectionStart = ta.selectionEnd = pos
  })
}

function insert(before: string, after: string, placeholder: string) {
  replaceSelection(before, after, placeholder)
}

function insertRaw(before: string, after = '', placeholder = '') {
  replaceSelection(before, after, placeholder)
}

function pickImage() {
  fileRef.value?.click()
}

async function onPickImage(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  try {
    const dataUrl = await compressImage(file)
    replaceSelection(`\n![${file.name}](${dataUrl})\n`, '', '')
  } finally {
    input.value = ''
  }
}

function onPasteImage(e: ClipboardEvent) {
  const items = e.clipboardData?.items || []
  let file: File | null = null
  for (let i = 0; i < items.length; i++) {
    if (items[i].type && items[i].type.indexOf('image/') === 0) {
      file = items[i].getAsFile()
      break
    }
  }
  if (!file) return
  e.preventDefault()
  const imageFile = file
  compressImage(imageFile).then((dataUrl) => {
    if (!dataUrl) return
    const name = String(imageFile.name || '截图').replace(/\.[^.]+$/, '')
    replaceSelection(`\n![${name}](${dataUrl})\n`, '', '')
  })
}

function compressImage(file: File): Promise<string> {
  return new Promise((resolve) => {
    const reader = new FileReader()
    reader.onload = () => {
      const raw = String(reader.result || '')
      const img = new Image()
      img.onload = () => {
        const max = 1200
        let { width, height } = img
        if (width > max || height > max) {
          const scale = Math.min(max / width, max / height)
          width = Math.round(width * scale)
          height = Math.round(height * scale)
        }
        const canvas = document.createElement('canvas')
        canvas.width = width
        canvas.height = height
        const ctx = canvas.getContext('2d')
        if (!ctx) {
          resolve(raw)
          return
        }
        ctx.drawImage(img, 0, 0, width, height)
        resolve(canvas.toDataURL('image/jpeg', 0.82))
      }
      img.onerror = () => resolve(raw)
      img.src = raw
    }
    reader.onerror = () => resolve('')
    reader.readAsDataURL(file)
  })
}

function toggleFullscreen() {
  fullscreen.value = !fullscreen.value
  document.body.classList.toggle('md-fs-lock', fullscreen.value)
}

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape' && fullscreen.value) toggleFullscreen()
}

async function applyPreset(tpl: { name: string; body: string }) {
  const apply = () => {
    emit('update:modelValue', tpl.body)
    presetVisible.value = false
    ElMessage.success(`已载入模板：${tpl.name}`)
    nextTick(() => textareaRef.value?.focus())
  }
  if ((props.modelValue || '').trim()) {
    try {
      await ElMessageBox.confirm('当前正文非空，载入模板会覆盖现有内容，是否继续？', '载入模板', {
        type: 'warning',
        confirmButtonText: '覆盖并载入'
      })
    } catch {
      return
    }
  }
  apply()
}

onMounted(() => window.addEventListener('keydown', onKeydown))
onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKeydown)
  document.body.classList.remove('md-fs-lock')
})
</script>
