export default {
  // 标签页
  tab: {
    calendar: 'Calendario de turnos',
    plans: 'Planes de turno',
    holidays: 'Configuración de festivos'
  },
  // 页面级提示与通用按钮
  currentWeek: 'Semana actual: {range}',
  readonlyHint: ' · El rol actual es de solo lectura: puede consultar los turnos y solicitar sus propios permisos',
  prevWeek: 'Semana anterior',
  nextWeek: 'Semana siguiente',
  newPlan: 'Nuevo plan de turnos',
  editPlan: 'Editar plan de turnos',
  requestLeave: 'Solicitar permiso',
  changeHistory: 'Historial de cambios',
  adjustDuty: 'Ajustar servicio',
  withdrawRequest: 'Retirar solicitud',
  revoke: 'Cerrar permiso',
  savePlan: 'Guardar plan',
  submitRequest: 'Enviar solicitud',
  confirmAdjust: 'Confirmar ajuste',
  remove: 'Quitar',
  // 列与通用词条
  staffTeam: 'Personal / Equipo',
  staff: 'Personal',
  shift: 'Turno',
  repeat: 'Repetición',
  effectiveDate: 'Vigencia',
  skip: 'Omitir',
  planName: 'Nombre del plan',
  longTerm: 'Indefinido',
  skipBoth: 'Festivos + fines de semana',
  skipHoliday: 'Festivos',
  skipWeekend: 'Fines de semana',
  skipNone: 'Sin omisión',
  manualAdjusted: 'Ajuste manual',
  leaveNoBackup: 'De baja · Sin cobertura',
  coverBy: 'Cubierto por {names}',
  separator: ', ',
  // 日历视图
  calendar: {
    projectionHint: 'Los días futuros se proyectan según el plan; hoy y el pasado son registros reales de servicio',
    empty: 'No hay turnos esta semana. Cree primero un plan de turnos',
    legendClick: 'Clic en una celda: ver detalles del turno / solicitar permiso / ajustar servicio',
    legendCover: 'Cobertura: permiso aprobado, las tareas de servicio las realiza quien cubre',
    legendUnfilled: 'Vacante: de baja y sin cobertura, no se generan tareas',
    legendOff: 'Rayado: festivo o fin de semana sin turnos'
  },
  // 排班计划
  plans: {
    syncHint: '{total} en total · Los cambios sincronizan los turnos futuros y los registros de servicio de hoy; ayer y antes no cambian',
    readonlyBadge: 'Solo lectura · Solo supervisores/administradores pueden mantener planes',
    empty: 'Aún no hay planes de turnos. Cree uno y el calendario se generará automáticamente',
    ruleHint: 'Reglas: turnos futuros = proyección diaria de todos los planes "activados" en su periodo de vigencia, más cambios manuales/cancelaciones/refuerzos; hoy muestra registros reales de servicio sincronizados con los cambios del plan; ayer y antes son registros reales inmutables (se registra quién cubre en caso de baja; sin cobertura queda vacante).',
    memberCount: '{name} y otros ({count} en total)'
  },
  // 节假日配置
  holidays: {
    countHint: '{total} en total · Los planes de turnos con "Omitir festivos" marcado no se programan en estas fechas',
    yearPlaceholder: 'Año',
    add: 'Añadir festivo',
    empty: 'No hay festivos configurados',
    footer: 'Los sábados y domingos siempre se consideran festivos; para vacaciones de varios días, indique la fecha de fin para omitir todo el intervalo.'
  },
  // 当班详情弹窗
  cell: {
    defaultTitle: 'Detalles del servicio',
    team: 'Equipo',
    role: 'Rol',
    approvedLeave: 'Permiso aprobado: {range}',
    leaveReason: 'Motivo del permiso: ',
    backupPerson: 'Cobertura del día: ',
    backupPlaceholder: 'Sin cobertura asignada',
    backupAssigned: ', las tareas de servicio han sido reasignadas por turno.',
    backupUnassigned: ', el turno queda vacante y no se generará ninguna tarea de servicio.',
    pendingLeave: 'Solicitud de permiso pendiente de aprobación del supervisor ({date}). Hasta entonces se aplica el turno original.',
    sourcePlan: 'Plan de origen',
    sourceManual: 'Asignación manual',
    sourcePlanText: 'Plan de turnos',
    dutyStatus: 'Estado del servicio',
    coverNote: 'Nota de cobertura',
    coverDetailPrefix: 'Planificado: {original}. Debido al permiso, cubre ',
    coverDetailSuffix: '',
    manualDetail: 'El servicio fue ajustado forzosamente por un administrador/supervisor. Vea "Historial de cambios" en los planes de turnos',
    coveredNoRecord: 'Los turnos de ese día los cubrió otra persona; no hay registro propio de servicio.',
    noSchedule: 'No hay turnos este día.',
    otherDateHint: '¿Quiere pedir permiso en otra fecha? Cambie primero a esa semana y haga clic en su propia celda de turnos.'
  },
  // 排班计划表单
  planForm: {
    namePlaceholder: 'Se genera automáticamente si se deja vacío (personal + turno)',
    staff: 'Personal',
    staffPlaceholder: 'Puede seleccionar varias personas',
    platformTeam: 'Grupo de plataforma',
    freqLabel: 'Modo de repetición',
    freqWeekly: 'Días fijos por semana',
    freqDaily: 'Todos los días',
    weekdaysLabel: 'Días semanales',
    weekdayNames: ['Lun', 'Mar', 'Mié', 'Jue', 'Vie', 'Sáb', 'Dom'],
    intervalLabel: 'Intervalo de repetición',
    every: 'Cada',
    unitWeek: 'semana(s)',
    unitDay: 'día(s)',
    intervalHint: 'Anclado a la fecha de inicio de vigencia: programa cada 2 días, o cada 2 semanas en los días seleccionados.',
    startDate: 'Inicio de vigencia',
    endDate: 'Fin de vigencia',
    startDatePlaceholder: 'Fecha de inicio',
    endDatePlaceholder: 'Fecha de fin (opcional)',
    skipLabel: 'Fechas a omitir',
    skipHoliday: 'Sin turnos en festivos',
    skipWeekend: 'Sin turnos en fines de semana',
    afterCreate: 'Tras crear',
    enableAfterCreate: 'Activar inmediatamente tras crear'
  },
  // 请假表单
  leaveForm: {
    title: 'Solicitar permiso',
    applicant: 'Solicitante',
    dateRange: 'Fechas del permiso',
    mode: 'Tipo de permiso',
    fullDay: 'Día completo',
    byHours: 'Por horas',
    modeHint: 'Los permisos de varios días son solo de día completo; los de por horas se limitan a un solo día.',
    timeRange: 'Horario del permiso',
    to: 'a',
    shift: 'Turno afectado',
    reason: 'Motivo del permiso',
    reasonPlaceholder: 'Ej.: Cirugía de un familiar; solicito un día de permiso',
    alert: 'Tras enviarla pasa a las tareas pendientes del supervisor; una vez aprobada hay que designar a quien cubre y las tareas de servicio se reasignan automáticamente.'
  },
  // 当班调整表单
  adjust: {
    historyHint: 'Está modificando un registro histórico de servicio. Solo administradores y limitado a los últimos 7 días; tras guardar, las estadísticas y KPI se recalculan de inmediato.',
    currentHint: 'Los cambios sincronizan de inmediato las tareas de servicio del día, las estadísticas y los KPI; las tareas completadas no se retiran.',
    actionLabel: 'Acción',
    swap: 'Cambio (lo reemplaza otra persona)',
    remove: 'Cancelar servicio',
    add: 'Refuerzo temporal',
    emptyCellHint: 'Esta celda no tiene servicio asignado; solo se permite refuerzo temporal',
    originalShift: 'Turno original',
    addShift: 'Turno a añadir',
    toUser: 'Persona tras el ajuste',
    reason: 'Motivo del ajuste',
    reasonPlaceholder: 'Ej.: Cambio temporal, baja sin cobertura, cambio de prioridad',
    footerHint: 'El cambio reemplaza a la persona original y se conserva como registro de "ajuste manual"; al cancelar el servicio no se generan tareas para ese turno; el refuerzo temporal sirve para cubrir vacantes o reforzar la cobertura.'
  },
  // 排班变更历史
  history: {
    title: 'Historial de cambios de turnos',
    hint: 'Registra los últimos 200 cambios de planes de turnos, festivos y ajustes de servicio; permite rastrear quién cambió qué turno, cuándo y a qué.',
    empty: 'No hay registros de cambios de turnos',
    colOperator: 'Operador',
    colTarget: 'Objeto',
    colContent: 'Cambio',
    colReason: 'Motivo / Nota',
    type: {
      plan: 'Plan',
      duty: 'Ajuste de servicio',
      adjust: 'Ajuste de servicio',
      holiday: 'Festivo'
    }
  },
  // 节假日表单
  holidayForm: {
    editTitle: 'Editar festivo',
    newTitle: 'Añadir festivo',
    hint: 'Los planes de turnos con "Omitir festivos" marcado no se programan en estas fechas.',
    endDate: 'Fecha de fin',
    endDatePlaceholder: 'Fecha de fin (opcional para un solo día)',
    multiDayHint: 'Para vacaciones de varios días, indique la fecha de fin y se omitirá todo el intervalo al programar.',
    name: 'Nombre',
    namePlaceholder: 'Ej.: Año Nuevo Chino'
  },
  // 重复间隔文案
  freq: {
    daily: 'Todos los días',
    dailyN: 'Cada {n} días',
    weekly: 'Semanal: {days}',
    weeklyN: 'Cada {n} semanas: {days}'
  },
  // 确认对话框
  confirm: {
    deletePlan: '¿Eliminar el plan de turnos "{name}"? Los registros históricos de servicio no se ven afectados.',
    deleteHoliday: '¿Eliminar el festivo "{name}"?',
    withdraw: '¿Retirar esta solicitud de permiso?',
    revoke: 'Al cerrar el permiso, las tareas no completadas volverán a usted. ¿Continuar?',
    deleteTitle: 'Confirmar eliminación',
    withdrawTitle: 'Retirar permiso',
    revokeTitle: 'Confirmar cierre del permiso'
  },
  // 消息提示
  msg: {
    fillPlanRequired: 'Rellene el personal, el turno y la fecha de inicio de vigencia',
    pickWeekday: 'Seleccione al menos un día de la semana',
    intervalMin: 'El intervalo de repetición debe ser al menos 1',
    planSaved: 'Plan de turnos guardado',
    planDisabled: 'Desactivado',
    planEnabled: 'Activado',
    pickLeaveRange: 'Seleccione el intervalo de fechas del permiso',
    pickLeaveShift: 'Seleccione el turno afectado',
    multiDayFullOnly: 'Los permisos de varios días solo admiten día completo',
    fillLeaveReason: 'Rellene el motivo del permiso',
    leaveSubmitted: 'Permiso enviado, pendiente de aprobación del supervisor',
    pickShift: 'Seleccione un turno',
    pickOriginalUser: 'Seleccione a la persona original de servicio',
    pickTargetUser: 'Seleccione a la persona de reemplazo / refuerzo',
    fillAdjustReason: 'Rellene el motivo del ajuste',
    dutyAdjusted: 'Servicio ajustado',
    fillHolidayRequired: 'Rellene el nombre y la fecha del festivo',
    holidaySaved: 'Festivo guardado',
    deleted: 'Eliminado',
    withdrawn: 'Retirado',
    revoked: 'Permiso cerrado'
  }
}
