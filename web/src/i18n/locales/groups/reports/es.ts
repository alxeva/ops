export default {
  // Pestañas y acciones comunes
  tabStaff: 'Por persona',
  tabProject: 'Por proyecto',
  tabTime: 'Por tiempo',
  tabTrend: 'Tendencia',
  printExportPdf: 'Imprimir / Exportar PDF',
  report: 'Informe',

  // Filtros
  staff: 'Persona',
  allStaff: 'Todo el personal',
  allStaffAvg: 'Todo el personal (promedio)',
  allStaffShort: 'Todo el personal',
  project: 'Proyecto',
  allProjects: 'Todos los proyectos',
  projectColon: 'Proyecto: {name}',
  scopeColon: 'Alcance: {scope}',
  period: 'Periodo',
  timeRange: 'Rango de tiempo',
  granularity: 'Granularidad',
  gMonth: 'Mes',
  gQuarter: 'Trimestre',
  gYear: 'Año',
  periodsCount: 'N.º de periodos',
  last6Periods: 'Últimos 6 periodos',
  last12Periods: 'Últimos 12 periodos',
  range7: 'Últimos 7 días',
  range30: 'Últimos 30 días',
  range90: 'Últimos 90 días',
  rangeMonth: 'Este mes',
  rangeQuarter: 'Este trimestre',
  rangeYear: 'Este año',
  byMonth: 'Por mes',
  byQuarter: 'Por trimestre',
  byYear: 'Por año',
  ptMonth: 'Mensual',
  ptQuarter: 'Trimestral',
  ptYear: 'Anual',

  // Ejes y títulos
  dimStaff: 'Persona',
  dimProject: 'Proyecto',
  dimPeriod: 'Periodo',
  titleStaff: 'Informe por persona',
  titleProject: 'Informe por proyecto',
  titleTime: 'Informe por tiempo',

  // Estado de liquidación
  recalcBadge: 'Recálculo incremental · Conciliación diaria',
  settledPrefix: 'Liquidados',
  settledSuffix: 'días',
  latestPrefix: 'Más reciente',
  latestSettledPrefix: 'Última liquidación',
  caliberVersion: 'Versión de criterio',
  recalcNote: 'Recalcula en segundos tras corregir datos históricos, con conciliación completa diaria',

  // Rango y avisos
  rangeHint: 'Periodo estadístico: {from} ~ {to} ({label}); el detalle se calcula en tiempo real, la tendencia y los rangos históricos usan resultados programados.',
  trendRangeHint: 'La tendencia muestra resultados liquidados hasta ayer (recálculo incremental + conciliación diaria); los filtros de persona y proyecto también aplican; las correcciones históricas se recalculan automáticamente.',
  realtimeNote: 'Detalle en tiempo real; la tendencia y los rangos históricos leen resultados estadísticos programados',
  trendHint: 'La tendencia lee directamente la tabla de estadísticas diarias liquidadas, sin agregación en tiempo real; si se corrige cualquier dato de tareas, turnos, ausencias, incidentes o mejoras, las estadísticas de las fechas afectadas se recalculan automáticamente y actualizan las curvas.',
  settlementNote: 'Liquidación: las operaciones de escritura registran las fechas afectadas en la misma transacción y tras confirmar se ejecuta un recálculo incremental en segundos; a diario se ejecuta una conciliación completa de ventana de 120 días como respaldo. Cualquier cambio en tareas, turnos, ausencias, incidentes o mejoras dispara el recálculo de las fechas correspondientes; la tendencia y los informes históricos leen resultados liquidados para garantizar un criterio consistente y trazable.',

  // Tarjetas de tendencia
  rateTrendTitle: 'Tendencia de finalización y asistencia',
  incidentTrendTitle: 'Tendencia de incidentes y omitidos',
  last30Sub: 'Últimos 30 días · hasta ayer',
  unitPercent: 'Unidad: %',
  unitCount: 'Unidad: casos / ítems',

  // Tabla de informes
  noStatData: 'No hay estadísticas para el periodo seleccionado',
  total: 'Total',
  dutyDetail: 'Asistencia {rate} · Ausencia {leave} · Cobertura {backup} · Vacante {vacancy}',

  // Encabezados de columna
  col: {
    missed: 'Ítems omitidos',
    incidents: 'Incidentes (P1/P2/P3/P4)',
    avgResponse: 'Respuesta media',
    avgResolve: 'Resolución media',
    duty: 'Previsto / Real (Ausencia · Cobertura · Vacante)',
    impRate: 'Finalización de mejoras',
    metric: 'Métrica',
    rule: 'Criterio de cálculo',
    process: 'Cálculo con los filtros actuales',
    rank: 'Puesto',
    person: 'Persona',
    bonus: 'Bono de contribución',
    totalScore: 'Puntuación global',
    source: 'Fuente y algoritmo',
    rawData: 'Datos brutos',
    score: 'Puntuación',
    weight: 'Peso',
    weighted: 'Puntuación ponderada'
  },

  // Notas de criterio
  caliberTitle: 'Notas de criterio',
  caliberSubtitle: 'Cómo se calcula cada número',
  caliberName: {
    missed: 'Ítems de inspección omitidos',
    incident: 'Incidentes por severidad',
    avgResponse: 'Tiempo medio de respuesta',
    avgResolve: 'Tiempo medio de resolución',
    duty: 'Asistencia real (previsto / real)'
  },
  rule: {
    taskRate: 'Tareas completadas ÷ tareas debidas. Solo cuentan como "debidas" las tareas con fecha no posterior a hoy; las tareas futuras se excluyen del denominador.',
    missed: 'Ítems de checklist con fecha de tarea vencida que siguen sin marcar en el periodo (agregado entre plantillas, incluye tareas planificadas).',
    incident: 'Se cuentan por la "fecha de registro" del incidente dentro del periodo; la severidad usa P1-P4 registrada al crear. El registrante asigna el incidente a la dimensión de persona.',
    avgResponse: 'Primera entrada de línea de tiempo distinta del registro − hora de registro, promediada. Los incidentes sin seguimiento se excluyen de la media pero cuentan en el denominador de la tasa de respuesta.',
    avgResolve: 'Hora de cierre − hora de registro, solo incidentes cerrados.',
    duty: 'Previsto = turnos planificados hasta hoy (incluye cambios/cancelaciones/adiciones manuales de administradores); real = registros de turno efectivos (incluye coberturas y turnos añadidos; las vacantes por ausencia no cuentan); tasa de asistencia = real ÷ previsto, tope 100 %. Ausencia, cobertura y vacante son datos de referencia. No aplica por proyecto, se muestra "—".',
    impRate: 'Mejoras en estado "Verificado" o "Cerrado" ÷ mejoras creadas en el periodo.'
  },
  caliberIncidentProcess: '{total} casos (P1 {p1} / P2 {p2} / P3 {p3} / P4 {p4})',
  caliberDutyProcess: 'Previsto {expected} turnos / Real {actual} turnos / Ausencia {leave} / Cobertura {backup} / Vacante {vacancy}, asistencia {rate}',

  // Nombres de métricas
  metric: {
    taskRate: 'Finalización de tareas',
    missRate: 'Inspecciones omitidas',
    responseRate: 'Tasa de respuesta',
    responseRateFull: 'Tasa de respuesta a incidentes',
    improvementRate: 'Finalización de mejoras',
    attendanceRate: 'Tasa de asistencia',
    contributionBonus: 'Bono de contribución'
  },

  // Unidades
  unitItem: 'ítems',
  minutes: '{v} min',

  // Configuración de pesos KPI
  weightConfigTitle: 'Configuración de pesos',
  weightSum: 'Peso total {sum}',
  adjustWeights: 'Ajustar pesos',
  managerOnly: 'Solo supervisor/administrador',
  weightHint: 'Los pesos de las cinco métricas (finalización de tareas, fallos de inspección, SLA de respuesta a incidentes, finalización de mejoras, asistencia real) deben sumar exactamente 100; el bono de contribución tiene su propio coeficiente porcentual (0-100, 100 = 1.00×) que no se incluye en ese total. Los pesos los ajustan y guardan de forma unificada los roles con permisos de administración en el cuadro de diálogo; los responsables de guardia son de solo lectura. Tras guardar, los pesos del KPI de personal y de los encabezados se aplican a la vez.',
  formulaFoot: 'Puntuación global = Σ(puntuación × peso) ÷ Σ pesos participantes + bono de contribución × coeficiente del bono ÷ 100; los pesos son coeficientes relativos y los de las cinco métricas deben sumar exactamente 100; una métrica sin datos (p. ej., sin turnos) no participa y los pesos se normalizan automáticamente. El coeficiente del bono es 100 por defecto (1.00×): primera publicación de conocimiento +2/artículo, tarea manual no cancelada +1/tarea, registro manual o convertido desde inspección +1/incidente, mejora adoptada +2/ítem; cada categoría tiene un máximo de +10 por periodo. Con varias personas de guardia se aplica «compartir + ponderar»: tareas e incidentes se comparten entre todos los de guardia, ×1.2 para quien completa/responde primero y ×0.8 para los demás, sin factor si hay una sola persona; una tasa individual puede superar o quedar por debajo del 100 % y la puntuación global no tiene tope.',

  // Tendencia KPI
  kpiTrendTitle: 'Tendencia KPI',
  trendPeriodsLabel: 'Últimos {n} periodos · {scope}',
  pendingRanges: '{n} rangos pendientes de recálculo',
  jobsOk: 'Tareas en segundo plano correctas',
  trendStaffHint: 'Al filtrar por persona se muestran sus puntuaciones y tasas clave por periodo; con "Todo el personal" se muestra el promedio del equipo',
  noTrendData: 'Sin datos de tendencia',
  trendFoot: 'Cada periodo se liquida y persiste mediante tareas en segundo plano; las correcciones de datos brutos recalculan en segundos y a diario se concilia toda la ventana. La curva sirve para observar cambios a largo plazo de puntuaciones y tasas clave y no se ve afectada por el recálculo en tiempo real de la página.',

  // Tabla KPI
  staffKpiTitle: 'KPI de personal · {period}',
  scheduledStat: 'Estadística programada',
  sortHint: 'Ordenado por puntuación global · haga clic en una fila para ver el detalle',
  noKpiData: 'Sin datos de evaluación para el periodo actual',
  weightOf: 'Peso {w}',
  bonusSub: 'Cada categoría, máximo +10',
  contributionShort: 'Conocimiento {knowledge} · Tareas {task} · Incidentes {incident} · Mejoras {improvement}',
  dataSourceFoot: 'Fuentes: instancias de tareas y creadores (Centro de tareas), registrantes y origen de incidentes (Gestión de incidentes), primeras versiones publicadas y autores (Base de conocimiento), revisiones de mejoras (Planes de mejora), primera respuesta, turnos reales y proyección del plan. Los periodos históricos leen resultados liquidados programados y las correcciones recalculan automáticamente los periodos afectados.',
  sourceTitle: 'Fuentes de datos de las métricas',

  // Notas de origen de los pesos
  src: {
    taskRate: 'Guardia compartida: las tareas debidas de cada persona son todas las que vencen ese día; el volumen completado se pondera (×1.2 para quien completa, ×0.8 para los demás de guardia, ×1.0 si está solo); tasa = completado ponderado ÷ debidas, puede superar el 100 %',
    missRate: 'Las tareas vencidas sin completar del periodo se imputan a todos los de guardia ese día; puntuación = 100 − omitidos × 10, mínimo 0',
    responseRate: 'Todos los responsables del incidente (owner_ids) forman el denominador; alcanzado = primer seguimiento − registro ≤ umbral de severidad (P1 15 min / P2 30 min / P3 60 min / P4 120 min); el volumen alcanzado se pondera (quien responde primero ×1.2, otros responsables ×0.8, único responsable ×1.0); sin seguimiento cuenta como no alcanzado',
    improvementRate: 'Mejoras en estado "Verificado" o "Cerrado" ÷ mejoras creadas en el periodo',
    attendanceRate: 'Real ÷ previsto: previsto = turnos planificados en los registros de guardia (ajustes manuales incluidos; la ausencia sin cobertura sigue contando como previsto); real = turnos con registro de fichaje ese día (el inicio de sesión ficha automáticamente, también hay fichaje manual; incluye coberturas y turnos añadidos). Las fechas históricas anteriores al fichaje calculan el real según los registros de guardia',
    bonus: 'Un único bono de contribución incluido en la puntuación global mediante el peso del bono: primera publicación de conocimiento +2/artículo, tarea manual no cancelada +1/tarea, registro manual o convertido desde inspección +1/incidente, mejora adoptada +2/ítem; cada categoría tiene un máximo de 10 puntos por periodo y se atribuye a autor/creador/registrante/remitente.',
    bonusWeight: 'Coeficiente porcentual del bono de contribución, 100 por defecto (1.00×); bono de contribución = puntos brutos de las cuatro categorías × este coeficiente ÷ 100; 0 lo excluye'
  },

  // Diálogo de pesos
  weightDialogTitle: 'Ajustar pesos de métricas KPI',
  weightDialogHint: 'Los pesos de las cinco métricas deben sumar exactamente 100; el coeficiente del bono de contribución puede ajustarse libremente (0-100) y no se incluye en el total; los cambios solo aplican al borrador y surten efecto al pulsar «Guardar pesos»; cancelar no altera las puntuaciones actuales.',
  normalizeHint: 'Los pesos de las cinco métricas deben sumar exactamente 100; las métricas sin datos no participan y los pesos se normalizan automáticamente; el coeficiente del bono de contribución se configura de forma independiente (0-100) y no se incluye en el total',
  resetDefaults: 'Restaurar valores',
  saveWeights: 'Guardar pesos',
  weightInvalid: 'Los pesos de las cinco métricas deben sumar exactamente 100 y cada uno debe ser un entero de 0 a 100; el coeficiente del bono de contribución debe ser un entero de 0 a 100',
  weightsSaved: 'Pesos guardados; las estadísticas KPI y los encabezados se actualizaron a la vez',

  // Detalle de puntuación
  detailTitle: 'Detalle de puntuación KPI · {name}',
  detailScoreLine: 'Puntuación global ({period}): base ponderada {base} + bono de contribución {bonus}',
  detailFormulaHead: 'Puntuación global = Σ(puntuación × peso) ÷ Σ pesos participantes + bono de contribución × coeficiente del bono (÷ 100). Peso participante total {used}, base ponderada = ',
  detailFormulaTail: '÷ {used} = {base}, más el bono de contribución {bonusRaw} × {bonusWeight} = {bonus} → ',
  detailFormulaEnd: '.',
  sharedWeightHint: 'Ponderación de guardia compartida: tareas e incidentes se comparten entre todos los de guardia, ×1.2 para quien completa/responde primero, ×0.8 para los demás, ×1.0 si está solo; con el volumen ponderado, una tasa individual puede superar el 100 % y la puntuación global no tiene tope. El bono de contribución sigue al autor real: conocimiento al autor, tareas al creador, incidentes al registrante y mejoras adoptadas al remitente, independientemente de quién las ejecute o impulse.',
  checkEntryHint: 'Verificación: registros manuales de tareas por creador en el Centro de tareas, incidentes por registrante y origen en Gestión de incidentes, primeras publicaciones por autor en la Base de conocimiento, mejoras por remitente y fecha de revisión en Planes de mejora; turnos y ausencias en Turnos.',
  raw: {
    taskRate: 'Completado ponderado {done} ÷ {due} tareas debidas (×1.2 quien completa / ×0.8 los demás de guardia)',
    missRate: '{n} omitidos, puntuación 100 − {n}×10',
    responseRate: 'Alcanzado ponderado {ok} ÷ {n} incidentes asignados (quien responde primero ×1.2 / otros responsables ×0.8; P1≤15 min / P2≤30 min / P3≤60 min / P4≤120 min)',
    improvementRate: 'Completadas {done} ÷ {total} mejoras',
    attendanceRate: 'Previsto {expected} turnos, real {actual} turnos (el real según registros de fichaje)',
    contributionBonus: 'Conocimiento {knowledge} ×2 = {knowledgeScore}; tareas registradas {task} ×1 = {taskScore}; incidentes registrados {incident} ×1 = {incidentScore}; mejoras adoptadas {improvement} ×2 = {improvementScore}. Cada categoría se limita a 10 puntos; la suma es este bono.'
  },

  // Gráficos
  chartIncidents: 'Incidentes',
  chartMissed: 'Ítems omitidos',
  chartAvgScore: 'Puntuación global media',
  chartAvgBonus: 'Bono medio de contribución',

  // Otros
  allProjectAvg: 'Promedio de todos los proyectos',
  ungrouped: 'Sin grupo',
  periodMonth: '{month}/{year}',
  periodQuarter: '{year} T{q}',
  periodYear: '{year}'
}
