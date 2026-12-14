export default {
  // 标签页
  tabs: {
    users: 'Perfiles de usuario',
    teams: 'Equipos y turnos',
    dict: 'Diccionario de datos',
    handover: 'Traspaso',
    sla: 'SLA y datos'
  },
  // 通用词条
  team: 'Equipo',
  shift: 'Turno',
  noTeam: 'Sin equipo',
  role: 'Rol',
  effectiveDate: 'Fecha de vigencia',
  scope: 'Alcance del traspaso',
  // 人员档案
  users: {
    title: 'Perfiles de usuario',
    currentIdentity: 'Identidad actual: ',
    add: 'Añadir usuario',
    name: 'Nombre',
    empNo: 'N.º de empleado',
    email: 'Correo',
    phone: 'Teléfono',
    currentBadge: 'Tú',
    active: 'Activo',
    inactive: 'Desactivado',
    adminProtected: 'La cuenta de administrador está protegida',
    handoverButton: 'Traspaso',
    changePassword: 'Cambiar contraseña',
    empty: 'Sin usuarios',
    foot: 'Tanto el n.º de empleado como el correo pueden usarse para iniciar sesión; la contraseña predeterminada es 123456. Los usuarios desactivados no pueden iniciar sesión, no se les asignan turnos ni pueden ser elegidos como cubridor. Ante bajas, traslados o permisos largos, use «Traspaso» para transferir de una vez las tareas en curso, incidentes, proyectos, planes de turnos y mejoras.'
  },
  // 班组
  teams: {
    title: 'Equipos',
    add: 'Añadir equipo',
    memberCount: 'Miembros',
    empty: 'Sin equipos',
    foot: 'Los equipos se usan para agrupar turnos y consolidar informes por equipo.'
  },
  // 班次定义
  shifts: {
    title: 'Definiciones de turno',
    add: 'Añadir turno',
    empty: 'Sin turnos',
    foot: 'Los colores de los turnos identifican las entradas en el calendario y los informes; las instancias de tareas ya generadas no se ven afectadas tras la modificación.'
  },
  // 数据字典
  dict: {
    title: 'Configuración del diccionario de datos',
    hint: 'La categoría de incidente / conclusión de atribución / entorno de despliegue / nivel de incidente los mantiene el administrador; tras guardar, los formularios, la visualización y las estadísticas relacionados se actualizan de inmediato',
    totalItems: '{total} elementos de diccionario en total',
    fixed: 'Enumeración fija',
    add: 'Añadir {title}',
    code: 'Código',
    remarkCol: 'Descripción / Sugerencia',
    opsBadge: 'Responsabilidad de ops',
    empty: 'Sin elementos de diccionario',
    fallbackTitle: 'Diccionario',
    example: 'p. ej., {example}',
    exampleAttribution: 'Rollback de cambios incompleto',
    exampleCategory: 'Almacenamiento y copia de seguridad',
    exampleEnvironment: 'Producción',
    panel: {
      incident_category: 'Categoría de incidente',
      attribution: 'Conclusión de atribución',
      environment: 'Entorno de despliegue',
      level: 'Nivel de incidente'
    },
    foot: 'El diccionario vincula los datos históricos por código: los elementos referenciados no se pueden eliminar; los nombres se pueden modificar (los registros históricos mostrarán el nuevo nombre); el código no se puede modificar después de crearlo. El nivel de incidente es una enumeración fija (vinculada a los plazos de respuesta y la definición de KPI) y solo permite cambiar el nombre y la descripción. El entorno de despliegue define la pertenencia de entorno de proyectos, tareas, incidentes y tokens de acceso.'
  },
  // 字典用途说明
  dictExplain: {
    attribution: 'Las conclusiones de atribución se usan para el cierre de incidentes, el análisis de incidentes recurrentes y las estadísticas de responsabilidad de ops en los KPI.',
    incident_category: 'Las categorías de incidente se usan en el registro de incidentes, la identificación de incidentes recurrentes y la vinculación con la base de conocimiento.',
    environment: 'Los entornos de despliegue se usan para los entornos desplegables de los proyectos y la pertenencia de entorno de tareas, incidentes y tokens de acceso de alertas.',
    level: 'Los niveles de incidente están vinculados a los plazos de respuesta, los informes y la definición de KPI; los códigos son fijos P1-P4 y solo se puede ajustar el nombre mostrado.'
  },
  // 字典弹窗
  dictForm: {
    editTitle: 'Editar {title}',
    addTitle: 'Añadir {title}',
    codeHint: 'El código vincula datos históricos y no se puede modificar después de crearlo.',
    opsCheck: 'Contar como responsabilidad de ops (afecta a las estadísticas de atribución y los recordatorios de responsabilidad)',
    savedHint: 'Los elementos nuevos estarán disponibles de inmediato en los desplegables relacionados tras guardar.',
    remarkPlaceholderAttribution: 'Dirección de mejora correspondiente o medidas de restricción',
    remarkPlaceholderLevel: 'Plazo de respuesta y requisitos de tratamiento',
    remarkPlaceholderDefault: 'Escenario típico o criterio de evaluación'
  },
  // 工作交接记录
  handoverList: {
    title: 'Registros de traspaso',
    subtitle: 'Baja / traslado / permiso largo',
    no: 'N.º',
    fromTo: 'Originario → Receptor',
    operatorTime: 'Gestionado por / Fecha',
    disabledBadge: 'Cuenta original desactivada',
    stat: 'Tareas {tasks} · Incidentes {incidents} · Proyectos {projects} · Turnos {plans} · Mejoras {improvements}',
    empty: 'Aún no hay registros de traspaso; ante cambios de personal, haga clic en «Traspaso» en Perfiles de usuario',
    foot: 'El traspaso transfiere de una vez las tareas en curso, los incidentes no cerrados, los responsables de proyecto, los planes de turnos y las mejoras, y lo registra en el log de auditoría; los turnos pasan al receptor desde la fecha de tramitación, mientras que los turnos históricos y las tareas completadas no cambian.'
  },
  // SLA
  sla: {
    title: 'Plazos de SLA',
    save: 'Guardar SLA',
    level: 'Nivel',
    response: 'Plazo de respuesta (min)',
    resolve: 'Plazo de resolución (min)',
    empty: 'Sin configuración de SLA',
    foot: 'El SLA se usa para la cuenta atrás de respuesta a incidentes y las estadísticas de vencimientos. Configure los plazos de respuesta y resolución (minutos) por nivel de incidente y haga clic en guardar para que surta efecto.'
  },
  // 数据与演示
  data: {
    title: 'Datos y demostración',
    hint: 'Todos los datos se guardan en la base de datos del servidor y no se pierden al actualizar o reabrir la página. Actualmente hay {tasks} instancias de tareas, {incidents} incidentes, {improvements} mejoras y {audit} registros de auditoría.'
  },
  // 人员弹窗
  userForm: {
    editTitle: 'Editar usuario · {name}',
    emailLabel: 'Correo (para iniciar sesión)',
    password: 'Contraseña inicial',
    hintEdit: 'Para cambiar la contraseña, use «Cambiar contraseña» en la lista; el usuario también puede hacerlo desde el menú superior derecho.',
    hintNew: 'Los usuarios nuevos pueden iniciar sesión de inmediato (n.º de empleado o correo + contraseña inicial).'
  },
  passwordForm: {
    title: 'Cambiar contraseña · {name}',
    newPassword: 'Nueva contraseña',
    confirmPassword: 'Confirmar nueva contraseña',
    passwordPlaceholder: 'Mínimo 6 caracteres',
    hint: 'El cambio surte efecto inmediatamente y queda registrado en la auditoría. Entregue la nueva contraseña por un canal seguro.',
    required: 'Introduzca una nueva contraseña',
    minLength: 'La contraseña debe tener al menos 6 caracteres',
    mismatch: 'Las dos contraseñas no coinciden',
    resetDefault: 'Restaurar predeterminada',
    resetTitle: 'Restaurar contraseña predeterminada',
    resetConfirm: '¿Restaurar la contraseña de {name} a la predeterminada 123456?'
  },
  // 班组弹窗
  teamForm: {
    editTitle: 'Editar equipo · {name}',
    name: 'Nombre del equipo',
    namePlaceholder: 'p. ej., Equipo de operaciones 3',
    descPlaceholder: 'Ámbito de sistemas a cargo'
  },
  // 班次弹窗
  shiftForm: {
    editTitle: 'Editar turno · {name}',
    name: 'Nombre del turno',
    namePlaceholder: 'p. ej., Turno de noche',
    startTime: 'Hora de inicio',
    endTime: 'Hora de fin',
    color: 'Color',
    hint: 'Si el turno cruza la medianoche, la hora de fin puede ser anterior a la de inicio (p. ej., 22:00 - 06:00).'
  },
  // 工作交接弹窗
  handoverForm: {
    title: 'Traspaso · {name}',
    warn: 'El traspaso se usa para cambios de personal como bajas, traslados o permisos largos: transfiere de una vez las tareas en curso, los incidentes no cerrados, los proyectos a cargo, los planes de turnos y las mejoras, y genera un registro de traspaso. El relevo diario de turnos o la reasignación temporal personal no corresponde a este proceso.',
    counts: 'Tareas en curso {tasks} · Incidentes no cerrados {incidents} · Proyectos a cargo {projects} · Planes de turnos {plans} · Mejoras {improvements}',
    type: 'Tipo de cambio',
    toUser: 'Receptor',
    toUserPlaceholder: 'Seleccionar receptor',
    desc: 'Notas del traspaso',
    descPlaceholder: 'p. ej., {name} se traslada a otro equipo por un cambio de puesto; se traspasan sus tareas de inspección, los proyectos a su cargo y las mejoras. El receptor debe revisarlas y continuar el seguimiento',
    disableCheck: 'Desactivar también esta cuenta (tras la baja no podrá iniciar sesión ni ser asignada a turnos)',
    alreadyDisabled: 'Esta cuenta ya está desactivada.',
    effectHint: 'Surte efecto de inmediato: se cambian a la vez los responsables de tareas, los gestores de incidentes, los responsables de proyecto, los planes de turnos y los responsables de mejoras, y se escribe en el log de auditoría.',
    noPendingWork: 'No hay trabajo en curso; esta vez solo se registrará el cambio de personal.',
    confirm: 'Confirmar traspaso',
    defaultToName: 'Receptor'
  },
  // 交接范围
  scopeLabel: {
    task: 'Tareas en curso',
    incident: 'Incidentes no cerrados',
    project: 'Proyectos a cargo',
    schedule: 'Planes de turnos (desde hoy)',
    improvement: 'Mejoras'
  },
  // 变动类型
  handoverType: {
    resign: 'Baja',
    transfer: 'Traslado',
    longleave: 'Permiso largo',
    other: 'Otro cambio de personal',
    offboard: 'Baja'
  },
  // 消息提示
  msg: {
    empNoNameRequired: 'El n.º de empleado y el nombre son obligatorios',
    userSaved: 'Información del usuario guardada',
    userDisabled: 'Cuenta desactivada',
    userEnabled: 'Cuenta activada',
    passwordChanged: 'Contraseña modificada',
    passwordResetDefault: 'Contraseña restaurada al valor predeterminado',
    teamNameRequired: 'El nombre del equipo es obligatorio',
    teamUpdated: 'Equipo actualizado',
    teamCreated: 'Equipo creado',
    deleted: 'Eliminado',
    shiftNameRequired: 'El nombre del turno es obligatorio',
    shiftTimeRequired: 'Seleccione la hora de inicio y fin',
    shiftSaved: 'Turno guardado',
    dictNameRequired: 'El nombre es obligatorio',
    dictSaved: 'Diccionario guardado; desplegables relacionados actualizados',
    slaMinutesInvalid: 'Los plazos de respuesta y resolución deben ser mayores que 0',
    slaSaved: 'Configuración de SLA guardada',
    noCandidate: 'No hay personal activo disponible para recibir el trabajo',
    pickToUser: 'Seleccione un receptor',
    sameUser: 'El cedente y el receptor no pueden ser la misma persona',
    pickEffectiveDate: 'Seleccione la fecha de vigencia',
    fillDesc: 'Rellene las notas del traspaso',
    handoverDone: 'Traspaso completado: tareas {tasks}, incidentes {incidents}, proyectos {projects}, planes de turnos {plans}, mejoras {improvements} → {name}'
  },
  // 确认对话框
  confirm: {
    disableTitle: 'Desactivar cuenta · {name}',
    disableUser: 'Tras la desactivación, esta cuenta no podrá iniciar sesión, sus planes de turnos finalizarán automáticamente ayer, no se generarán nuevas tareas y no podrá ser elegida como cubridor. Las tareas en curso, incidentes, proyectos y mejoras no se transferirán automáticamente; realice antes un «Traspaso» para evitar trabajo sin responsable. ¿Confirmar la desactivación?',
    disableOk: 'Desactivar de todos modos',
    deleteTeamTitle: 'Eliminar equipo',
    deleteTeam: '¿Eliminar el equipo «{name}»? Los equipos con miembros no se pueden eliminar.',
    deleteDictTitle: 'Eliminar {title}',
    deleteDict: '¿Eliminar «{name}»? Los elementos de diccionario referenciados por datos históricos no se pueden eliminar.'
  }
}
