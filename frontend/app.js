/* eslint-disable no-undef */
// Frontend del Administrador de Podman.
// IPC con Go vía window.go.main.App (bindings de Wails).
// Eventos del backend vía window.runtime.EventsOn / EventsOff.

(function () {
  "use strict";

  // ===========================================================================
  // STR — microcopy centralizado, claves textuales del copy.md.
  // No es un framework de i18n; solo un objeto plano para que el texto viva
  // en un único punto auditable.
  // ===========================================================================
  const STR = {
    "app.title": "Podman-Go",
    "app.subtitle": "Taller INEGI · Contenedores con Podman",

    "tab.estado": "Estado",
    "tab.crear": "Crear proyecto",
    "tab.diagnostico": "Diagnóstico",
    "tab.revivir": "Revivir",

    "revive.title": "Revivir entorno",
    "revive.cta": "Revivir entorno completo",
    "revive.copy.log": "Copiar log completo",
    "revive.copy.done": "Log copiado al portapapeles",
    "revive.rerun": "Volver a ejecutar",
    "revive.tar.label": "Imagen del taller (.tar) — opcional",
    "revive.tar.placeholder": "C:\\Taller\\imagenes\\taller-vibe-coding.tar",
    "revive.tar.browse": "Examinar…",
    "revive.summary.ok": "Entorno revivido correctamente.",
    "revive.summary.fail": "El proceso falló. Revisa el detalle del paso marcado en rojo y cópialo al instructor.",
    "revive.providerNow.unknown": "(no se pudo leer containers.conf)",
    "revive.providerNow.format": "Provider actual: {p}",

    "estado.title": "Estado del entorno",
    "estado.subtitle": "Se actualiza automáticamente cada 5 segundos.",
    "estado.refresh": "Refrescar ahora",
    "estado.polling.active": "Sincronizando",
    "estado.polling.idle": "Sincronizado hace {n} s",

    "card.host.title": "Equipo",
    "card.host.ram": "Memoria RAM",
    "card.host.available": "Disponible",
    "card.host.platform": "Sistema operativo",

    "card.podman.title": "Podman",
    "card.podman.state": "Estado",
    "card.podman.version": "Versión",
    "card.podman.installed": "Instalado",
    "card.podman.notInstalled": "No detectado",

    "card.wsl.title": "WSL",
    "card.wsl.state": "Estado",
    "card.wsl.version": "Versión",
    "card.wsl.distroDefault": "Distribución predeterminada",
    "card.wsl.available": "Disponible",
    "card.wsl.notInstalled": "No detectado",

    "card.distros.title": "Distribuciones WSL",
    "card.distros.podmanCreated": "Creada por Podman",
    "card.distros.default": "Predeterminada",

    "card.machines.title": "Máquinas Podman",
    "card.machines.lowMemory": "Memoria baja",
    "card.machines.cpus": "CPUs",
    "card.machines.memory": "Memoria",
    "card.machines.disk": "Disco",
    "card.machines.action.start": "Iniciar",
    "card.machines.action.stop": "Detener",
    "card.machines.action.restart": "Reiniciar",
    "card.machines.action.recreate": "Recrear",
    "card.machines.action.delete": "Eliminar",

    "card.containers.title": "Containers en ejecución",
    "card.containers.image": "Imagen",
    "card.containers.ports": "Puertos",
    "card.containers.action.logs": "Ver logs",
    "card.containers.action.stop": "Detener",
    "card.containers.action.restart": "Reiniciar",
    "card.containers.action.remove": "Eliminar",

    "card.errors.title": "Eventos recientes",
    "card.errors.empty": "Sin eventos en los últimos 5 minutos.",

    "empty.machines.title": "Aún no hay máquinas de Podman",
    "empty.machines.body": "Crea una máquina para empezar a ejecutar containers.",
    "empty.machines.cta": "Crear máquina predeterminada",
    "empty.containers.title": "Ningún container en ejecución",
    "empty.containers.body": "Cuando ejecutes un container, aparecerá aquí.",
    "empty.distros.title": "No se detectaron distribuciones WSL",
    "empty.distros.body": "Instala una distribución desde la Microsoft Store o desde la pestaña Diagnóstico.",

    "badge.running": "En ejecución",
    "badge.stopped": "Detenida",
    "badge.starting": "Iniciando",
    "badge.stopping": "Deteniendo",
    "badge.error": "Con errores",
    "badge.default": "Predeterminada",
    "badge.lowMem": "Memoria baja",

    "crear.title": "Crear proyecto del taller",
    "crear.subtitle": "Genera una carpeta con la plantilla seleccionada y ábrela en VS Code.",
    "wizard.step1.title": "1. Plantilla",
    "wizard.step2.title": "2. Ubicación",
    "wizard.step3.title": "3. Resumen",
    "wizard.next": "Continuar",
    "wizard.back": "Atrás",
    "wizard.cancel": "Cancelar",
    "wizard.finish": "Crear y abrir en VS Code",

    "tpl.unavailable": "Plantilla no encontrada en el servidor del taller.",
    "form.name.label": "Nombre del proyecto",
    "form.name.placeholder": "mi-analisis-encuesta",
    "form.name.hint": "Solo letras, números, guión y guión bajo.",
    "form.name.error.invalid": "Usa solo letras (a-z), números, guiones (-) y guiones bajos (_).",
    "form.name.error.required": "Escribe un nombre para el proyecto.",
    "form.folder.label": "Carpeta destino",
    "form.folder.browse": "Examinar…",
    "form.preview.label": "Se creará en",

    "summary.template": "Plantilla seleccionada",
    "summary.location": "Ubicación final",
    "summary.next": "Al continuar se descomprimirá la plantilla y se abrirá VS Code en la nueva carpeta.",
    "summary.next.vscode": "Cuando VS Code te pregunte, acepta «Reopen in Container» para entrar al devcontainer.",

    "diag.title": "Diagnóstico del entorno",
    "diag.subtitle": "Verificación automática de los componentes necesarios para el taller.",
    "diag.run": "Ejecutar de nuevo",
    "diag.summary.allOk": "Todo en orden",
    "diag.summary.someIssues": "{ok} correctos · {warn} advertencias · {err} problemas",
    "diag.fix": "Arreglar",
    "diag.details": "Ver detalle",

    "modal.delete.title": "¿Eliminar la máquina «{nombre}»?",
    "modal.delete.body": "Esta acción detendrá la máquina y borrará todos los containers e imágenes que viven en ella. No se puede deshacer.",
    "modal.delete.confirm": "Eliminar máquina",
    "modal.delete.cancel": "Cancelar",

    "modal.delete.container.title": "¿Eliminar el container «{nombre}»?",
    "modal.delete.container.body": "Se eliminará incluso si está en ejecución. Esta acción no se puede deshacer.",
    "modal.delete.container.confirm": "Eliminar container",

    "modal.recreate.title": "Recrear «{nombre}»",
    "modal.recreate.step.backup_images": "Respaldando imágenes locales",
    "modal.recreate.step.stop": "Deteniendo máquina actual",
    "modal.recreate.step.rm": "Eliminando configuración previa",
    "modal.recreate.step.init": "Inicializando nueva máquina",
    "modal.recreate.step.start": "Iniciando máquina",
    "modal.recreate.step.restore_images": "Restaurando imágenes en la nueva máquina",
    "modal.recreate.step.preflight": "Verificando espacio en disco",
    "modal.recreate.success": "Máquina recreada correctamente.",
    "modal.recreate.failed": "No se pudo completar la recreación.",
    "modal.recreate.close": "Cerrar",
    "modal.recreate.go": "Recrear",

    "modal.logs.title": "Logs · {container}",
    "modal.logs.streaming": "Transmitiendo en vivo",
    "modal.logs.stopped": "Detenido",
    "modal.logs.close": "Cerrar",

    "modal.error.title": "El comando no se completó",
    "modal.error.command": "Comando ejecutado",
    "modal.error.exitCode": "Código de salida",
    "modal.error.stdout": "Salida estándar",
    "modal.error.stderr": "Salida de error",
    "modal.error.copy": "Copiar diagnóstico",
    "modal.error.copied": "Copiado al portapapeles",
    "modal.error.close": "Cerrar",

    "toast.action.success": "Acción completada.",
    "toast.copied": "Copiado al portapapeles.",
    "toast.network.error": "No se pudo conectar. Revisa tu red y vuelve a intentarlo.",
    "toast.refresh.ok": "Datos actualizados.",
  };

  function t(key, vars) {
    let s = STR[key] != null ? STR[key] : key;
    if (vars) {
      for (const k of Object.keys(vars)) {
        s = s.replace(new RegExp("\\{" + k + "\\}", "g"), vars[k]);
      }
    }
    return s;
  }

  // ===========================================================================
  // ICONS — SVG paths de Lucide (lucide.dev, ISC). Inline para evitar fetch.
  // ===========================================================================
  const ICONS = {
    "activity": '<path d="M22 12h-4l-3 9L9 3l-3 9H2"/>',
    "plus-square": '<rect width="18" height="18" x="3" y="3" rx="2"/><path d="M8 12h8"/><path d="M12 8v8"/>',
    "stethoscope": '<path d="M11 2v2"/><path d="M5 2v2"/><path d="M5 3a2 2 0 0 0-2 2v4a6 6 0 0 0 12 0V5a2 2 0 0 0-2-2"/><path d="M8 15a6 6 0 0 0 12 0v-3"/><circle cx="20" cy="10" r="2"/>',
    "cpu": '<rect width="16" height="16" x="4" y="4" rx="2"/><rect width="6" height="6" x="9" y="9"/><path d="M15 2v2"/><path d="M15 20v2"/><path d="M2 15h2"/><path d="M2 9h2"/><path d="M20 15h2"/><path d="M20 9h2"/><path d="M9 2v2"/><path d="M9 20v2"/>',
    "package": '<path d="M16.5 9.4 7.55 4.24"/><path d="M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z"/><polyline points="3.27 6.96 12 12.01 20.73 6.96"/><line x1="12" y1="22.08" x2="12" y2="12"/>',
    "terminal": '<polyline points="4 17 10 11 4 5"/><line x1="12" y1="19" x2="20" y2="19"/>',
    "layers": '<polygon points="12 2 2 7 12 12 22 7 12 2"/><polyline points="2 17 12 22 22 17"/><polyline points="2 12 12 17 22 12"/>',
    "box": '<path d="M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z"/><polyline points="3.27 6.96 12 12.01 20.73 6.96"/><line x1="12" y1="22.08" x2="12" y2="12"/>',
    "container": '<path d="M22 7.7c0-.6-.4-1.2-.8-1.5l-6.3-3.9a1.72 1.72 0 0 0-1.7 0l-10.3 6c-.5.2-.9.8-.9 1.4v6.6c0 .5.4 1.2.8 1.5l6.3 3.9a1.72 1.72 0 0 0 1.7 0l10.3-6c.5-.3.9-1 .9-1.5Z"/><path d="M10 21.9V14L2.1 9.1"/><path d="m10 14 11.9-6.9"/><path d="M14 19.8v-8.1"/><path d="M18 17.5V9.4"/>',
    "alert-triangle": '<path d="m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3Z"/><path d="M12 9v4"/><path d="M12 17h.01"/>',
    "check-circle-2": '<circle cx="12" cy="12" r="10"/><path d="m9 12 2 2 4-4"/>',
    "check": '<polyline points="20 6 9 17 4 12"/>',
    "x-circle": '<circle cx="12" cy="12" r="10"/><path d="m15 9-6 6"/><path d="m9 9 6 6"/>',
    "loader-2": '<path d="M21 12a9 9 0 1 1-6.219-8.56"/>',
    "circle-dot": '<circle cx="12" cy="12" r="10"/><circle cx="12" cy="12" r="1"/>',
    "star": '<polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"/>',
    "refresh-cw": '<path d="M3 12a9 9 0 0 1 9-9 9.75 9.75 0 0 1 6.74 2.74L21 8"/><path d="M21 3v5h-5"/><path d="M21 12a9 9 0 0 1-9 9 9.75 9.75 0 0 1-6.74-2.74L3 16"/><path d="M3 21v-5h5"/>',
    "folder-open": '<path d="m6 14 1.5-2.9A2 2 0 0 1 9.24 10H20a2 2 0 0 1 1.94 2.5l-1.54 6a2 2 0 0 1-1.95 1.5H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h3.93a2 2 0 0 1 1.66.9l.82 1.2a2 2 0 0 0 1.66.9H18a2 2 0 0 1 2 2v2"/>',
    "external-link": '<path d="M15 3h6v6"/><path d="M10 14 21 3"/><path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/>',
    "chevron-right": '<polyline points="9 18 15 12 9 6"/>',
    "chevron-down": '<polyline points="6 9 12 15 18 9"/>',
    "copy": '<rect width="14" height="14" x="8" y="8" rx="2" ry="2"/><path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2"/>',
    "x": '<line x1="18" y1="6" x2="6" y2="18"/><line x1="6" y1="6" x2="18" y2="18"/>',
    "heart-pulse": '<path d="M19 14c1.49-1.46 3-3.21 3-5.5A5.5 5.5 0 0 0 16.5 3c-1.76 0-3 .5-4.5 2-1.5-1.5-2.74-2-4.5-2A5.5 5.5 0 0 0 2 8.5c0 2.3 1.5 4.05 3 5.5l7 7Z"/><path d="M3.22 12H9.5l.5-1 2 4.5 2-7 1.5 3.5h5.27"/>',
    "minus-circle": '<circle cx="12" cy="12" r="10"/><line x1="8" y1="12" x2="16" y2="12"/>',
  };

  function icon(name, opts) {
    opts = opts || {};
    const size = opts.size || 16;
    const cls = opts.cls || "";
    const path = ICONS[name] || "";
    const wrap = document.createElement("span");
    wrap.style.display = "inline-flex";
    wrap.innerHTML =
      '<svg xmlns="http://www.w3.org/2000/svg" width="' + size + '" height="' + size +
      '" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"' +
      (cls ? ' class="' + cls + '"' : "") +
      ">" + path + "</svg>";
    return wrap.firstChild;
  }

  // ===========================================================================
  // Bindings de Wails
  // ===========================================================================
  const App = () => window.go && window.go.main && window.go.main.App;
  const Runtime = () => window.runtime;

  // ===========================================================================
  // DOM helpers
  // ===========================================================================
  const $ = (sel) => document.querySelector(sel);
  const $$ = (sel) => document.querySelectorAll(sel);

  function el(tag, attrs, ...children) {
    attrs = attrs || {};
    const node = document.createElement(tag);
    for (const k of Object.keys(attrs)) {
      const v = attrs[k];
      if (k === "class") node.className = v;
      else if (k === "dataset") Object.assign(node.dataset, v);
      else if (k.startsWith("on") && typeof v === "function") node.addEventListener(k.slice(2), v);
      else if (v != null && v !== false) node.setAttribute(k, v);
    }
    for (const c of children.flat()) {
      if (c == null || c === false) continue;
      node.append(c.nodeType ? c : document.createTextNode(String(c)));
    }
    return node;
  }

  // withLoading muestra spinner + texto de progreso en un botón mientras la
  // acción asíncrona corre. Restaura el contenido original al terminar
  // (a menos que el botón haya sido removido del DOM por re-render del polling).
  async function withLoading(btn, loadingLabel, asyncFn) {
    if (!btn) return await asyncFn();
    const oldHTML = btn.innerHTML;
    const oldDisabled = btn.disabled;
    btn.disabled = true;
    btn.setAttribute("aria-busy", "true");
    btn.classList.add("is-loading");
    btn.replaceChildren(
      icon("loader-2", { size: 14, cls: "c-btn__spinner" }),
      document.createTextNode(loadingLabel),
    );
    try {
      return await asyncFn();
    } finally {
      if (btn.isConnected) {
        btn.disabled = oldDisabled;
        btn.removeAttribute("aria-busy");
        btn.classList.remove("is-loading");
        btn.innerHTML = oldHTML;
      }
    }
  }

  function fmtMemoryMB(mb) {
    if (!mb) return "—";
    if (mb >= 1024) {
      const gb = mb / 1024;
      return gb.toFixed(gb >= 10 ? 0 : 1).replace(/\.0$/, "") + " GB";
    }
    return mb + " MB";
  }
  function shortID(id) { return id ? id.slice(0, 12) : "—"; }
  function bestName(c) { return (c.names && c.names[0]) || shortID(c.id); }

  // ===========================================================================
  // Bootstrap de strings + iconos en el HTML estático
  // ===========================================================================
  function paintStaticStrings() {
    $$("[data-str]").forEach((node) => {
      const key = node.getAttribute("data-str");
      node.textContent = t(key);
    });
    $$("[data-icon]").forEach((node) => {
      const name = node.getAttribute("data-icon");
      node.replaceChildren(icon(name, { size: 16 }));
    });
    // Tabs: contenido (icono + label).
    setTab("tab-estado", "activity", t("tab.estado"));
    setTab("tab-proyecto", "plus-square", t("tab.crear"));
    setTab("tab-diagnostico", "stethoscope", t("tab.diagnostico"));
    setTab("tab-revivir", "heart-pulse", t("tab.revivir"));
    // App brand
    $("#app-title").textContent = t("app.title");
    $("#app-subtitle").textContent = t("app.subtitle");
    document.title = t("app.title");
    // Polling label inicial
    $("#polling-label").textContent = t("estado.polling.active");
    // Wizard input placeholder
    $("#wizard-name").placeholder = t("form.name.placeholder");
  }
  function setTab(id, iconName, label) {
    const tab = $("#" + id);
    tab.replaceChildren(icon(iconName, { size: 16 }), document.createTextNode(" " + label));
  }

  // ===========================================================================
  // Tabs (con accesibilidad de teclado)
  // ===========================================================================
  $$(".c-tabs__tab").forEach((btn) => {
    btn.addEventListener("click", () => activateTab(btn));
    btn.addEventListener("keydown", (e) => {
      const tabs = Array.from($$(".c-tabs__tab"));
      const idx = tabs.indexOf(btn);
      if (e.key === "ArrowRight") {
        e.preventDefault();
        activateTab(tabs[(idx + 1) % tabs.length]).focus();
      } else if (e.key === "ArrowLeft") {
        e.preventDefault();
        activateTab(tabs[(idx - 1 + tabs.length) % tabs.length]).focus();
      } else if (e.key === "Home") {
        e.preventDefault();
        activateTab(tabs[0]).focus();
      } else if (e.key === "End") {
        e.preventDefault();
        activateTab(tabs[tabs.length - 1]).focus();
      }
    });
  });
  function activateTab(btn) {
    const target = btn.dataset.tab;
    $$(".c-tabs__tab").forEach((t) => {
      const active = t === btn;
      t.classList.toggle("is-active", active);
      t.setAttribute("aria-selected", active ? "true" : "false");
      t.tabIndex = active ? 0 : -1;
    });
    $$(".c-tab-panel").forEach((p) => {
      const show = p.dataset.panel === target;
      p.classList.toggle("is-active", show);
      if (show) p.removeAttribute("hidden");
      else p.setAttribute("hidden", "");
    });
    return btn;
  }

  // ===========================================================================
  // Modal helpers (sobre <dialog>)
  // ===========================================================================
  function openModal(id) {
    const dlg = $("#" + id);
    if (typeof dlg.showModal === "function") dlg.showModal();
    else dlg.setAttribute("open", "");
    return dlg;
  }
  function closeModal(id) {
    const dlg = $("#" + id);
    if (typeof dlg.close === "function") dlg.close();
    else dlg.removeAttribute("open");
  }
  // Cierre desde botones [data-close]
  document.addEventListener("click", (e) => {
    const btn = e.target.closest("[data-close]");
    if (!btn) return;
    const dlg = btn.closest("dialog");
    if (dlg) {
      const id = dlg.id;
      if (id === "m-logs") stopLogStream();
      if (id === "m-recreate") cancelRecreateListeners();
      dlg.close();
    }
  });

  // ===========================================================================
  // Render del status (event "status:update" + GetStatus)
  // ===========================================================================
  function renderStatus(status) {
    const wsl = status.wsl || {};
    const host = status.host || {};
    const isWindows = (status.platform || "").toLowerCase() === "windows";
    applyPlatformChrome(status.platform || "", isWindows);
    paintHost(host, status.hostError, status.platform);
    paintPodman(status);
    if (isWindows) {
      paintWSL(wsl);
      renderDistros(wsl.distros || []);
    }
    renderMachines(status.machines || []);
    renderContainers(status.containers || []);
    renderErrors(status.errors || []);
    markPolled();
  }

  // Oculta o muestra las cards específicas de WSL según la plataforma.
  // En Linux/macOS desaparecen del DOM (display:none) en lugar de aparecer
  // como "no disponible", y el subtítulo del header se ajusta.
  function applyPlatformChrome(platform, isWindows) {
    const wslCard = document.getElementById("card-wsl");
    const distrosCard = document.getElementById("card-distros");
    if (wslCard) wslCard.style.display = isWindows ? "" : "none";
    if (distrosCard) distrosCard.style.display = isWindows ? "" : "none";

    const sub = document.getElementById("app-subtitle");
    if (sub && !sub.dataset.platformApplied) {
      // Solo lo personalizamos una vez; deja que el i18n del HTML mantenga
      // el default si por alguna razón falla la detección.
      const base = "Taller INEGI · Contenedores con Podman";
      if (!isWindows && platform) {
        sub.textContent = base + " (modo " + platform + ")";
        sub.dataset.platformApplied = "1";
      }
    }
  }

  function paintHost(host, hostError, platform) {
    const card = $("#card-host");
    if (!host.totalMB) {
      card.classList.remove("c-card--ok");
      card.classList.add("c-card--warn");
      $("#host-total").textContent = "—";
      $("#host-avail").textContent = hostError || "—";
    } else {
      card.classList.remove("c-card--warn");
      card.classList.add("c-card--ok");
      $("#host-total").textContent = fmtMemoryMB(host.totalMB);
      $("#host-avail").textContent = fmtMemoryMB(host.availableMB);
    }
    // Prefiere la plataforma reportada por Go (windows/linux/darwin); si no
    // viene, cae al user-agent del WebView.
    const display = platform
      || (navigator.userAgentData && navigator.userAgentData.platform)
      || navigator.platform || "—";
    $("#host-os").textContent = display;
  }

  function paintPodman(status) {
    const card = $("#card-podman");
    card.classList.remove("c-card--ok", "c-card--warn", "c-card--error");
    card.classList.add(status.podmanInstalled ? "c-card--ok" : "c-card--error");
    const stateBadge = el("span",
      { class: "c-badge " + (status.podmanInstalled ? "c-badge--success" : "c-badge--danger") },
      el("span", { class: "c-badge__dot" }),
      status.podmanInstalled ? t("card.podman.installed") : t("card.podman.notInstalled"),
    );
    $("#podman-status").replaceChildren(stateBadge);
    $("#podman-version").textContent = status.podmanVersion || "—";
  }

  function paintWSL(wsl) {
    const card = $("#card-wsl");
    card.classList.remove("c-card--ok", "c-card--warn", "c-card--error");
    card.classList.add(wsl.available ? "c-card--ok" : "c-card--warn");
    const stateBadge = el("span",
      { class: "c-badge " + (wsl.available ? "c-badge--success" : "c-badge--warning") },
      el("span", { class: "c-badge__dot" }),
      wsl.available ? t("card.wsl.available") : t("card.wsl.notInstalled"),
    );
    $("#wsl-status").replaceChildren(stateBadge);
    $("#wsl-version").textContent = wsl.version || "—";
    $("#wsl-default").textContent = wsl.defaultDistro
      ? wsl.defaultDistro + (wsl.defaultVersion ? " (v" + wsl.defaultVersion + ")" : "")
      : "—";
  }

  function renderDistros(distros) {
    const root = $("#distros-list");
    root.innerHTML = "";
    if (distros.length === 0) {
      root.append(emptyState({
        iconName: "layers",
        title: t("empty.distros.title"),
        body: t("empty.distros.body"),
      }));
      return;
    }
    const ul = el("ul", { class: "c-list", role: "list" });
    for (const d of distros) {
      const isRunning = d.state && d.state.toLowerCase() === "running";
      const isPodman = d.name && d.name.toLowerCase().startsWith("podman-machine");
      ul.append(el("li", { class: "c-list__item", role: "listitem" },
        el("span", { class: "c-list__lead" },
          el("span", { class: "c-status-dot " + (isRunning ? "c-status-dot--ok" : "c-status-dot--idle") }),
        ),
        el("div", { class: "c-list__main" },
          el("div", { class: "c-list__title" },
            d.name,
            d.default ? badge("brand", icon("star", { size: 12 }), t("card.distros.default")) : null,
          ),
          el("div", { class: "c-list__meta" },
            "WSL " + (d.version || "?"),
            isPodman ? " · " + t("card.distros.podmanCreated") : "",
          ),
        ),
        el("div", { class: "c-list__trailing" },
          badge(isRunning ? "success" : "neutral", null, isRunning ? t("badge.running") : t("badge.stopped")),
        ),
      ));
    }
    root.append(ul);
  }

  function renderMachines(machines) {
    const root = $("#machines-list");
    root.innerHTML = "";
    if (machines.length === 0) {
      root.append(emptyState({
        iconName: "box",
        title: t("empty.machines.title"),
        body: t("empty.machines.body"),
      }));
      return;
    }
    const ul = el("ul", { class: "c-list", role: "list" });
    for (const m of machines) {
      ul.append(el("li", { class: "c-list__item", role: "listitem" },
        el("span", { class: "c-list__lead" },
          el("span", { class: "c-status-dot " + (m.running ? "c-status-dot--ok" : "c-status-dot--idle") }),
        ),
        el("div", { class: "c-list__main" },
          el("div", { class: "c-list__title" },
            m.name,
            m.default ? badge("brand", icon("star", { size: 12 }), t("badge.default")) : null,
            m.memoryMB > 0 && m.memoryMB < 4096 ? badge("warning", null, t("badge.lowMem")) : null,
          ),
          el("div", { class: "c-list__meta" },
            (m.cpus || "?") + " " + t("card.machines.cpus") + " · " +
            t("card.machines.memory") + " " + fmtMemoryMB(m.memoryMB) + " · " +
            t("card.machines.disk") + " " + (m.diskGB ? m.diskGB + " GB" : "?") +
            (m.vmType ? " · " + m.vmType : ""),
          ),
        ),
        machineActions(m),
      ));
    }
    root.append(ul);
  }

  function machineActions(m) {
    const trail = el("div", { class: "c-list__trailing" });
    trail.append(badge(m.running ? "success" : "neutral", null,
      m.running ? t("badge.running") : t("badge.stopped")));

    if (!m.running) {
      trail.append(actionBtn("primary", "circle-dot", t("card.machines.action.start"),
        (e) => doMachine("Start", m.name, e.currentTarget, "Iniciando…")));
    } else {
      trail.append(actionBtn("secondary", "x", t("card.machines.action.stop"),
        (e) => doMachine("Stop", m.name, e.currentTarget, "Deteniendo…")));
      trail.append(actionBtn("secondary", "refresh-cw", t("card.machines.action.restart"),
        (e) => doMachine("Restart", m.name, e.currentTarget, "Reiniciando…")));
    }
    trail.append(actionBtn("secondary", "package", t("card.machines.action.recreate"),
      () => openRecreateModal(m)));
    trail.append(actionBtn("danger", "x-circle", t("card.machines.action.delete"),
      () => confirmAction({
        tone: "danger",
        title: t("modal.delete.title", { nombre: m.name }),
        body: "Estás a punto de eliminar permanentemente la máquina y todo lo que vive dentro de ella.",
        consequences: [
          "Todos los containers que viven en esta máquina, incluso los detenidos.",
          "Todas las imágenes descargadas o construidas localmente.",
          "La configuración de la máquina (memoria, CPUs, disco).",
        ],
        finalWarning: "Esta acción no se puede deshacer.",
        okLabel: t("modal.delete.confirm"),
        holdMs: 2000,
      }, async (okBtn) => {
        await withLoading(okBtn, "Eliminando…", async () => {
          const res = await App().RemoveMachine(m.name);
          if (!res.success) showError("No se pudo eliminar la máquina", res);
          else toast("success", t("toast.action.success"));
        });
        await refreshNow();
      }),
    ));
    return trail;
  }

  async function doMachine(action, name, btn, loadingLabel) {
    await withLoading(btn, loadingLabel, async () => {
      const fn = App()[action + "Machine"];
      const res = await fn(name);
      if (!res.success) showError("Falló " + action.toLowerCase() + " de la máquina " + name, res);
      else toast("success", t("toast.action.success"));
    });
    await refreshNow();
  }

  function renderContainers(containers) {
    const root = $("#containers-list");
    root.innerHTML = "";
    if (containers.length === 0) {
      root.append(emptyState({
        iconName: "container",
        title: t("empty.containers.title"),
        body: t("empty.containers.body"),
      }));
      return;
    }
    const ul = el("ul", { class: "c-list", role: "list" });
    for (const c of containers) {
      ul.append(el("li", { class: "c-list__item", role: "listitem" },
        el("span", { class: "c-list__lead" },
          el("span", { class: "c-status-dot c-status-dot--ok" }),
        ),
        el("div", { class: "c-list__main" },
          el("div", { class: "c-list__title" }, bestName(c)),
          el("div", { class: "c-list__meta" },
            el("code", {}, shortID(c.id)),
            "  " + t("card.containers.image") + ": " + (c.image || "—"),
            (c.ports && c.ports.length) ? "  ·  " + t("card.containers.ports") + ": " + c.ports.join(", ") : "",
          ),
        ),
        el("div", { class: "c-list__trailing" },
          badge("success", null, t("badge.running")),
          actionBtn("secondary", "external-link", t("card.containers.action.logs"),
            () => openLogsModal(c)),
          actionBtn("secondary", "refresh-cw", t("card.containers.action.restart"),
            (e) => doContainer("Restart", c.id, bestName(c), e.currentTarget, "Reiniciando…")),
          actionBtn("secondary", "x", t("card.containers.action.stop"),
            (e) => doContainer("Stop", c.id, bestName(c), e.currentTarget, "Deteniendo…")),
          actionBtn("danger", "x-circle", t("card.containers.action.remove"),
            () => confirmAction({
              tone: "danger",
              title: t("modal.delete.container.title", { nombre: bestName(c) }),
              body: "Estás a punto de eliminar este container, incluso si está corriendo.",
              consequences: [
                "El container se detendrá inmediatamente si estaba en ejecución.",
                "Los datos que vivan dentro del container se perderán (volúmenes externos no se afectan).",
              ],
              finalWarning: "Esta acción no se puede deshacer.",
              okLabel: t("modal.delete.container.confirm"),
              holdMs: 1500,
            }, async (okBtn) => {
              await withLoading(okBtn, "Eliminando…", async () => {
                const res = await App().RemoveContainer(c.id);
                if (!res.success) showError("No se pudo eliminar el container", res);
                else toast("success", t("toast.action.success"));
              });
              await refreshNow();
            })),
        ),
      ));
    }
    root.append(ul);
  }

  async function doContainer(action, id, label, btn, loadingLabel) {
    await withLoading(btn, loadingLabel, async () => {
      const fn = App()[action + "Container"];
      const res = await fn(id);
      if (!res.success) showError("Falló " + action.toLowerCase() + " del container " + label, res);
      else toast("success", t("toast.action.success"));
    });
    await refreshNow();
  }

  function renderErrors(errors) {
    const card = $("#card-errors");
    const root = $("#errors-list");
    if (!errors || errors.length === 0) {
      card.classList.add("hidden");
      return;
    }
    card.classList.remove("hidden");
    root.innerHTML = "";
    for (const e of errors) {
      root.append(el("p", { class: "c-list__meta" }, e));
    }
  }

  // ===========================================================================
  // Helpers de UI: badges, action buttons, empty state, toast
  // ===========================================================================
  function badge(variant, leadingIcon, label) {
    const node = el("span", { class: "c-badge c-badge--" + variant });
    if (leadingIcon) node.append(leadingIcon);
    else node.append(el("span", { class: "c-badge__dot", "aria-hidden": "true" }));
    node.append(document.createTextNode(label));
    return node;
  }
  function actionBtn(variant, iconName, label, onClick) {
    return el("button", {
      class: "c-btn c-btn--sm c-btn--" + variant,
      onclick: onClick,
    }, icon(iconName, { size: 14 }), label);
  }
  function emptyState({ iconName, title, body }) {
    return el("div", { class: "c-empty" },
      el("div", { class: "c-empty__art" }, icon(iconName, { size: 28 })),
      el("p", { class: "c-empty__title" }, title),
      el("p", { class: "c-empty__body" }, body),
    );
  }
  function toast(variant, message) {
    const root = $("#toast-root");
    const node = el("div", { class: "c-toast c-toast--" + variant, role: "status" },
      icon(variant === "danger" ? "x-circle" : variant === "warning" ? "alert-triangle" : "check-circle-2", { size: 16 }),
      el("span", {}, message),
    );
    root.append(node);
    setTimeout(() => node.remove(), 3500);
  }

  // ===========================================================================
  // Modal: Recreate machine (con steps en vivo)
  // ===========================================================================
  let recreateState = { machine: null, streamID: null, eventOff: null };

  function openRecreateModal(m) {
    recreateState.machine = m;
    recreateState.preserveCandidates = [];
    $("#m-recreate-title").textContent = t("modal.recreate.title", { nombre: m.name });
    $("#m-recreate-target").textContent = "Máquina: " + m.name;
    $("#m-recreate-go").disabled = false;
    $("#m-recreate-go").textContent = t("modal.recreate.go");
    $("#m-recreate-steps").classList.add("hidden");
    $("#m-recreate-log").classList.add("hidden");
    $("#m-recreate-steps").innerHTML = "";
    $("#m-recreate-log").innerHTML = "";

    // Reset toggle UI a estado por default mientras se cargan imágenes.
    const toggle = $("#m-recreate-preserve");
    toggle.checked = true;
    $("#m-recreate-preserve-est").textContent = "Calculando…";
    $("#m-recreate-preserve-list").innerHTML = "";
    $("#m-recreate-preserve-list").classList.add("hidden");
    $("#m-recreate-preserve-empty").classList.add("hidden");

    openModal("m-recreate");
    loadPreserveCandidates();
  }

  // Carga imágenes locales y filtra las que la heurística sugiere preservar.
  // Resultado se guarda en recreateState.preserveCandidates y se refleja en UI.
  async function loadPreserveCandidates() {
    let images = [];
    try {
      images = await App().ListImages();
    } catch (e) {
      console.error("ListImages failed:", e);
      $("#m-recreate-preserve-est").textContent = "No se pudieron listar las imágenes.";
      return;
    }
    // Heurística: localhost/* o cualquier cosa fuera de los registries
    // públicos canónicos.
    const publicPrefixes = [
      "docker.io/", "quay.io/", "gcr.io/",
      "mcr.microsoft.com/", "ghcr.io/", "registry.k8s.io/",
    ];
    const candidates = (images || []).filter((img) => {
      const name = img.fullName || "";
      return !publicPrefixes.some((p) => name.startsWith(p));
    });

    // Dedup por ID para no contar el mismo blob dos veces (múltiples tags).
    const seenIDs = new Set();
    let totalBytes = 0;
    for (const img of candidates) {
      if (seenIDs.has(img.id)) continue;
      seenIDs.add(img.id);
      totalBytes += img.sizeBytes || 0;
    }

    recreateState.preserveCandidates = candidates;
    renderPreserveSection(candidates, totalBytes);
  }

  function renderPreserveSection(candidates, totalBytes) {
    const listEl = $("#m-recreate-preserve-list");
    const emptyEl = $("#m-recreate-preserve-empty");
    const estEl = $("#m-recreate-preserve-est");
    const toggle = $("#m-recreate-preserve");

    if (candidates.length === 0) {
      listEl.classList.add("hidden");
      emptyEl.classList.remove("hidden");
      estEl.textContent = "0 imágenes detectadas.";
      toggle.checked = false;
      toggle.disabled = true;
      return;
    }

    toggle.disabled = false;
    emptyEl.classList.add("hidden");
    listEl.classList.remove("hidden");
    listEl.innerHTML = "";
    for (const img of candidates) {
      listEl.append(el("li", {},
        el("code", {}, img.fullName),
        "  " + fmtMemoryMB(img.sizeMB),
      ));
    }

    const totalGB = totalBytes / (1024 * 1024 * 1024);
    const minutesEst = Math.max(1, Math.round(totalGB)); // ~1 min por GB
    estEl.textContent =
      candidates.length + " imagen(es) · " +
      fmtMemoryMB(Math.round(totalBytes / (1024 * 1024))) +
      " · ~" + minutesEst + " min extra";
  }
  function cancelRecreateListeners() {
    if (recreateState.eventOff) recreateState.eventOff();
    recreateState = { machine: null, streamID: null, eventOff: null };
  }

  $("#m-recreate-go").addEventListener("click", async (e) => {
    const m = recreateState.machine;
    if (!m) return;
    const memMB = parseInt($("#recreate-memory").value, 10);
    const cpus = parseInt($("#recreate-cpus").value, 10);
    const streamID = "recreate-" + Date.now();
    recreateState.streamID = streamID;
    const goBtn = e.currentTarget;

    // Lista de imágenes a preservar: si el toggle está activo, mandamos los
    // fullNames de los candidates detectados; si no, vacío.
    const preserveOn = $("#m-recreate-preserve").checked && !$("#m-recreate-preserve").disabled;
    const preserveImages = preserveOn
      ? (recreateState.preserveCandidates || []).map((img) => img.fullName)
      : [];

    const stepsEl = $("#m-recreate-steps");
    const logEl = $("#m-recreate-log");
    stepsEl.classList.remove("hidden");
    logEl.classList.remove("hidden");
    stepsEl.innerHTML = "";
    logEl.innerHTML = "";

    // Construye la lista de pasos a pintar en el stepper en vivo. Los pasos
    // de backup/restore solo aparecen si el usuario optó por preservar.
    const steps = [];
    if (preserveImages.length > 0) {
      steps.push({ key: "backup_images", label: t("modal.recreate.step.backup_images") });
    }
    steps.push(
      { key: "stop", label: t("modal.recreate.step.stop") },
      { key: "rm", label: t("modal.recreate.step.rm") },
      { key: "init", label: t("modal.recreate.step.init") },
      { key: "start", label: t("modal.recreate.step.start") },
    );
    if (preserveImages.length > 0) {
      steps.push({ key: "restore_images", label: t("modal.recreate.step.restore_images") });
    }
    const stepNodes = {};
    for (const s of steps) {
      const node = el("li", {}, icon("circle-dot", { size: 14 }), el("span", {}, s.label));
      stepNodes[s.key] = node;
      stepsEl.append(node);
    }
    let currentKey = null;
    function setStep(key, state) {
      const node = stepNodes[key];
      if (!node) return;
      node.classList.remove("is-current", "is-done", "is-error");
      node.classList.add("is-" + state);
      const ic = state === "done" ? "check" : state === "error" ? "x-circle" : "loader-2";
      node.replaceChildren(icon(ic, { size: 14 }), el("span", {}, stepLabelOf(key)));
    }
    function stepLabelOf(key) { return t("modal.recreate.step." + key); }

    recreateState.eventOff = Runtime().EventsOn("machine:recreate:" + streamID, (step) => {
      if (currentKey !== step.step) {
        if (currentKey && stepNodes[currentKey]) {
          // Si el anterior estaba en current, lo dejamos como done por defecto.
          if (stepNodes[currentKey].classList.contains("is-current")) setStep(currentKey, "done");
        }
        currentKey = step.step;
        setStep(step.step, "current");
      }
      if (step.result && Object.keys(step.result).length > 0) {
        const r = step.result;
        appendLog(logEl, r.success ? "ok" : "err",
          (r.success ? "✓ " : "✗ ") + r.command + "  (" + (r.duration || "") + ")");
        if (r.stdout && r.stdout.trim()) appendLog(logEl, null, r.stdout.trim());
        if (r.stderr && r.stderr.trim()) appendLog(logEl, "err", r.stderr.trim());
        if (r.success) setStep(step.step, "done");
        else if (step.step === "init" || step.step === "start") setStep(step.step, "error");
      }
    });

    await withLoading(goBtn, "Recreando máquina…", async () => {
      const res = await App().RecreateMachine(m.name, memMB, cpus, preserveImages, streamID);
      if (res.success) {
        appendLog(logEl, "ok", "✓ " + t("modal.recreate.success"));
        toast("success", t("modal.recreate.success"));
      } else {
        appendLog(logEl, "err", "✗ " + t("modal.recreate.failed"));
        // El backend mete el path del tar y el comando de restore manual en
        // res.error cuando hay backup. Lo pintamos completo para que el
        // alumno pueda copiarlo.
        if (res.error) appendLog(logEl, "err", res.error);
      }
    });
    await refreshNow();
  });

  function appendLog(container, klass, text) {
    const line = document.createElement("span");
    line.className = "c-log__line" + (klass ? " c-log__line--" + klass : "");
    line.textContent = text + "\n";
    container.append(line);
    container.scrollTop = container.scrollHeight;
  }

  // ===========================================================================
  // Modal: Container logs
  // ===========================================================================
  let logsState = { streamID: null, eventOffLine: null, eventOffDone: null };

  function openLogsModal(c) {
    const idPart = c.id ? c.id.slice(0, 12) : "x";
    const streamID = "logs-" + idPart + "-" + Date.now();
    logsState = { streamID };
    $("#m-logs-title").textContent = t("modal.logs.title", { container: bestName(c) });
    const out = $("#m-logs-output");
    out.innerHTML = "";
    const status = $("#m-logs-status");
    status.classList.remove("c-badge--neutral", "c-badge--danger");
    status.classList.add("c-badge--success");
    status.querySelector("span:last-child").textContent = t("modal.logs.streaming");
    appendLog(out, "step", "→ podman logs --tail=200 -f " + shortID(c.id));
    openModal("m-logs");

    logsState.eventOffLine = Runtime().EventsOn("logs:" + streamID, (line) => {
      appendLog(out, null, line);
    });
    logsState.eventOffDone = Runtime().EventsOn("logs:" + streamID + ":done", (reason) => {
      appendLog(out, "step", "— stream terminado: " + reason);
      status.classList.remove("c-badge--success");
      status.classList.add("c-badge--neutral");
      status.querySelector("span:last-child").textContent = t("modal.logs.stopped");
    });

    App().StartContainerLogs(c.id, streamID).then((err) => {
      if (err) appendLog(out, "err", "✗ " + err);
    });
  }
  function stopLogStream() {
    if (logsState.streamID) App().StopContainerLogs(logsState.streamID);
    if (logsState.eventOffLine) logsState.eventOffLine();
    if (logsState.eventOffDone) logsState.eventOffDone();
    logsState = {};
  }

  // ===========================================================================
  // Confirm modal — endurecido para acciones destructivas.
  //
  // opts: {
  //   tone:          "danger" | "warning"  (default "danger")
  //   title:         string
  //   body:          string                (apertura: "Estás a punto de…")
  //   consequences:  string[]              (lista de qué se pierde)
  //   finalWarning:  string                (típicamente: "Esta acción no se puede deshacer.")
  //   okLabel:       string                (texto del botón destructivo)
  //   holdMs:        number                (ms que el botón queda deshabilitado con cuenta regresiva;
  //                                         protege contra doble-click y obliga a leer)
  // }
  //
  // onConfirm recibe el botón de OK como argumento para que el caller pueda
  // envolverlo con withLoading() y mostrar spinner durante la operación.
  // ===========================================================================
  let confirmCallback = null;
  let confirmHoldTimer = null;

  function confirmAction(opts, onConfirm) {
    opts = opts || {};
    const dlg = $("#m-confirm");
    const tone = opts.tone === "warning" ? "warning" : "danger";
    dlg.classList.remove("c-modal--danger", "c-modal--warning");
    dlg.classList.add("c-modal--" + tone);

    // Icono de cabecera (alert-triangle dentro del círculo coloreado).
    const iconWrap = $("#m-confirm-icon");
    iconWrap.classList.remove("c-modal__icon--danger", "c-modal__icon--warning");
    iconWrap.classList.add("c-modal__icon--" + tone);
    iconWrap.replaceChildren(icon("alert-triangle", { size: 18 }));

    $("#m-confirm-title").textContent = opts.title || "¿Confirmar acción?";
    $("#m-confirm-body").textContent = opts.body || "";

    // Lista de consecuencias.
    const list = $("#m-confirm-consequences");
    list.innerHTML = "";
    if (opts.consequences && opts.consequences.length > 0) {
      list.classList.remove("hidden");
      for (const c of opts.consequences) list.append(el("li", {}, c));
    } else {
      list.classList.add("hidden");
    }

    // Advertencia final ("no se puede deshacer").
    const finalEl = $("#m-confirm-final");
    if (opts.finalWarning) {
      finalEl.textContent = opts.finalWarning;
      finalEl.classList.remove("hidden");
    } else {
      finalEl.classList.add("hidden");
    }

    // Botón de OK con countdown.
    const okBtn = $("#m-confirm-ok");
    const okLabel = $("#m-confirm-ok-label");
    const baseLabel = opts.okLabel || t("modal.delete.confirm");
    const hold = Math.max(0, opts.holdMs || 0);

    if (confirmHoldTimer) { clearInterval(confirmHoldTimer); confirmHoldTimer = null; }

    if (hold > 0) {
      okBtn.disabled = true;
      let remaining = Math.ceil(hold / 1000);
      okLabel.textContent = baseLabel + " (" + remaining + ")";
      confirmHoldTimer = setInterval(() => {
        remaining--;
        if (remaining > 0) {
          okLabel.textContent = baseLabel + " (" + remaining + ")";
        } else {
          clearInterval(confirmHoldTimer);
          confirmHoldTimer = null;
          okLabel.textContent = baseLabel;
          okBtn.disabled = false;
        }
      }, 1000);
    } else {
      okBtn.disabled = false;
      okLabel.textContent = baseLabel;
    }

    confirmCallback = onConfirm;
    openModal("m-confirm");
    // Foco inicial en cancelar (accesibilidad: opción menos destructiva).
    setTimeout(() => $("#m-confirm-cancel").focus(), 50);
  }

  $("#m-confirm-ok").addEventListener("click", async () => {
    const cb = confirmCallback;
    const okBtn = $("#m-confirm-ok");
    confirmCallback = null;
    if (confirmHoldTimer) { clearInterval(confirmHoldTimer); confirmHoldTimer = null; }
    closeModal("m-confirm");
    if (cb) await cb(okBtn);
  });

  // ===========================================================================
  // Error modal
  // ===========================================================================
  function showError(message, result) {
    $("#m-error-msg").textContent = message;
    const detail = [
      t("modal.error.command") + ": " + (result.command || "—"),
      t("modal.error.exitCode") + ": " + result.exitCode,
      "duración: " + (result.duration || "—"),
      result.stdout ? "\n[" + t("modal.error.stdout") + "]\n" + result.stdout : "",
      result.stderr ? "\n[" + t("modal.error.stderr") + "]\n" + result.stderr : "",
      result.error ? "\n[error]\n" + result.error : "",
    ].join("\n").trim();
    $("#m-error-detail").textContent = detail;
    $("#m-error").dataset.copyText = message + "\n\n" + detail;
    openModal("m-error");
  }
  $("#m-error-copy").addEventListener("click", () => {
    const text = $("#m-error").dataset.copyText || "";
    App().CopyToClipboard(text);
    const span = $("#m-error-copy").querySelector("span:last-child");
    span.textContent = t("modal.error.copied");
    setTimeout(() => (span.textContent = t("modal.error.copy")), 1500);
  });

  // ===========================================================================
  // Diagnóstico
  // ===========================================================================
  $("#btn-run-diagnostics").addEventListener("click", async (e) => {
    await withLoading(e.currentTarget, "Ejecutando…", runDiagnostics);
  });

  async function runDiagnostics() {
    const root = $("#diagnostics-results");
    root.innerHTML = "";
    root.append(el("p", { class: "c-empty__body" }, "Ejecutando…"));
    const results = await App().RunDiagnostics();
    root.innerHTML = "";

    // Resumen
    const counts = { ok: 0, warn: 0, err: 0 };
    for (const r of results) {
      if (r.severity === "ok") counts.ok++;
      else if (r.severity === "warn") counts.warn++;
      else counts.err++;
    }
    const allOK = counts.warn === 0 && counts.err === 0;
    const summary = el("div", { class: "c-diag-summary" },
      icon(allOK ? "check-circle-2" : "alert-triangle", { size: 16 }),
      el("strong", {}, allOK
        ? t("diag.summary.allOk")
        : t("diag.summary.someIssues", { ok: counts.ok, warn: counts.warn, err: counts.err })),
    );
    root.append(summary);

    for (const r of results) root.append(renderCheck(r));
  }

  function renderCheck(r) {
    const sev = r.severity === "ok" ? "ok" : r.severity === "warn" ? "warn" : "err";
    const iconName = sev === "ok" ? "check" : sev === "warn" ? "alert-triangle" : "x-circle";
    return el("div", { class: "c-check" },
      el("span", { class: "c-check__icon c-check__icon--" + sev }, icon(iconName, { size: 14 })),
      el("div", {},
        el("div", { class: "c-check__title" }, r.title),
        el("div", { class: "c-check__msg" }, r.message),
        r.fixHint ? el("div", { class: "c-check__hint" }, r.fixHint) : null,
        r.details ? el("pre", { class: "c-check__details" }, r.details) : null,
      ),
      r.fixAvailable
        ? el("button", { class: "c-btn c-btn--sm c-btn--primary",
            onclick: (e) => runFix(r.id, e.currentTarget) },
            icon("refresh-cw", { size: 12 }), t("diag.fix"))
        : el("span", {}),
    );
    // TODO design: copy.md propone IDs `diag.check.*` (windows/virt/wsl/distro/podman/machine/network)
    // distintos a los IDs del backend (podman.path/wsl.version/machine.exists/...). Mantenemos los
    // títulos dinámicos del backend porque traen mensajes contextuales (versión de Podman, MB de
    // memoria, etc.) que un mapeo estático perdería. Puente futuro: mover los títulos a STR si
    // los textos se estabilizan.
  }
  async function runFix(id, btn) {
    await withLoading(btn, "Arreglando…", async () => {
      const res = await App().FixDiagnostic(id);
      if (!res.success) showError("El arreglo automático falló", res);
      else toast("success", t("toast.action.success"));
    });
    await runDiagnostics();
    await refreshNow();
  }

  // ===========================================================================
  // Wizard "Crear proyecto"
  // ===========================================================================
  let wizardState = { template: null, folder: "", name: "" };

  async function loadTemplates() {
    const root = $("#template-options");
    root.innerHTML = "";
    let templates = [];
    try { templates = await App().ProjectTypes(); } catch (e) {
      root.append(el("p", { class: "c-field__error" }, "No se pudieron cargar las plantillas: " + e));
      return;
    }
    if (!templates || templates.length === 0) {
      root.append(el("p", { class: "c-empty__body" }, "No hay plantillas configuradas."));
      return;
    }
    for (const tpl of templates) {
      // TODO design: copy.md asume plantillas "Python+Jupyter" / "R+RStudio". El catálogo real del
      // taller es distinto (ej. Desestacionalizador, RAG). Mantenemos los título/descripción que
      // vienen del backend (projects.go) como source of truth.
      const card = el("button", {
        type: "button",
        role: "radio",
        "aria-checked": "false",
        "aria-disabled": tpl.available ? "false" : "true",
        class: "c-radio-card" + (tpl.available ? "" : " is-disabled"),
        dataset: { templateId: tpl.id },
      },
        el("div", { class: "c-radio-card__title" }, tpl.title),
        el("div", { class: "c-radio-card__body" }, tpl.description),
        tpl.available
          ? el("div", { class: "c-radio-card__meta" }, "Plantilla disponible")
          : el("div", { class: "c-radio-card__meta c-radio-card__meta--missing" },
              t("tpl.unavailable") + " (templates/" + tpl.zipFile + ")"),
      );
      if (tpl.available) {
        card.addEventListener("click", () => {
          $$("#template-options .c-radio-card").forEach((c) => {
            c.classList.remove("is-selected");
            c.setAttribute("aria-checked", "false");
          });
          card.classList.add("is-selected");
          card.setAttribute("aria-checked", "true");
          wizardState.template = tpl;
          if (!wizardState.name) {
            wizardState.name = tpl.id;
            $("#wizard-name").value = wizardState.name;
            updateStep2State();
          }
          $("#wizard-next-1").disabled = false;
        });
      }
      root.append(card);
    }
  }

  function showStep(n) {
    $$(".c-stepper__step").forEach((s) => {
      const i = parseInt(s.dataset.stepMarker, 10);
      s.classList.toggle("is-current", i === n);
      s.classList.toggle("is-done", i < n);
      s.setAttribute("aria-current", i === n ? "step" : "false");
    });
    $$(".c-wizard__step").forEach((p) => {
      p.classList.toggle("is-active", parseInt(p.dataset.stepPanel, 10) === n);
    });
  }

  $("#wizard-next-1").addEventListener("click", () => showStep(2));
  $("#wizard-back-2").addEventListener("click", () => showStep(1));
  $("#wizard-back-3").addEventListener("click", () => showStep(2));

  $("#wizard-folder-pick").addEventListener("click", async () => {
    try {
      const folder = await App().PickFolder();
      if (folder) {
        wizardState.folder = folder;
        $("#wizard-folder").value = folder;
        updateStep2State();
      }
    } catch (e) { /* cancelado */ }
  });
  $("#wizard-name").addEventListener("input", (e) => {
    wizardState.name = e.target.value;
    updateStep2State();
  });
  function updateStep2State() {
    const ok = !!(wizardState.folder && wizardState.name && wizardState.template);
    $("#wizard-next-2").disabled = !ok;
  }

  $("#wizard-next-2").addEventListener("click", () => {
    const summary = $("#wizard-summary");
    summary.innerHTML = "";
    summary.append(
      el("dt", {}, t("summary.template")),
      el("dd", {}, wizardState.template.title),
      el("dt", {}, t("summary.location")),
      el("dd", {}, wizardState.folder + " / " + wizardState.name),
    );
    $("#wizard-result").classList.add("hidden");
    showStep(3);
  });

  $("#wizard-confirm").addEventListener("click", async (e) => {
    await withLoading(e.currentTarget, "Creando proyecto…", async () => {
      const result = await App().CreateProject(
        wizardState.template.id, wizardState.folder, wizardState.name);
      const block = $("#wizard-result");
      block.className = "c-wizard__result " + (result.success ? "is-success" : "is-error");
      block.innerHTML = "";
      if (result.success) {
        block.append(
          el("p", {}, "✓ " + result.message),
          result.vscodeOpened
            ? el("p", {}, t("summary.next.vscode"))
            : el("p", {}, "No se pudo abrir VS Code automáticamente" +
                (result.vscodeError ? ": " + result.vscodeError : ".") +
                " Abre la carpeta manualmente."),
        );
        toast("success", t("toast.action.success"));
      } else {
        block.append(el("p", {}, "✗ " + (result.message || "Falló la creación.")));
      }
    });
  });

  // ===========================================================================
  // Pestaña Revivir
  // ===========================================================================
  const STEP_ICONS = {
    pending: "circle-dot",
    running: "loader-2",
    ok: "check-circle-2",
    failed: "x-circle",
    skipped: "minus-circle",
  };

  let reviveState = { streamID: null, eventOff: null, doneOff: null, steps: [] };

  // Pinta el estado actual del provider justo abajo del CTA, para que el
  // alumno vea ANTES de revivir qué tenía y DESPUÉS sepa que cambió.
  async function refreshReviveProviderInfo() {
    const span = document.getElementById("revive-provider-now");
    const cfgPath = document.getElementById("revive-config-path");
    if (!span) return;
    try {
      const cfg = await App().DetectProviderConfig();
      if (cfgPath && cfg.configPath) cfgPath.textContent = cfg.configPath;
      const p = (cfg.provider || "(no definido)").trim();
      span.textContent = t("revive.providerNow.format", { p });
    } catch (e) {
      span.textContent = t("revive.providerNow.unknown");
    }
  }

  // Examinar archivo .tar.
  document.getElementById("revive-tar-pick").addEventListener("click", async () => {
    try {
      const path = await App().PickFile("Selecciona el .tar de la imagen del taller", ["*.tar"]);
      if (path) {
        document.getElementById("revive-tar").value = path;
      }
    } catch (e) { /* canceló */ }
  });

  // Click en "Revivir entorno completo".
  document.getElementById("revive-go").addEventListener("click", async (ev) => {
    const btn = ev.currentTarget;
    const tarPath = document.getElementById("revive-tar").value.trim();

    // Reset UI
    const resultsEl = document.getElementById("revive-results");
    const stepsEl = document.getElementById("revive-steps");
    const summaryEl = document.getElementById("revive-summary");
    resultsEl.classList.remove("hidden");
    stepsEl.innerHTML = "";
    summaryEl.classList.add("hidden");
    summaryEl.className = "c-revive__summary hidden";
    summaryEl.textContent = "";
    reviveState.steps = [];

    const streamID = "revive-" + Date.now();
    reviveState.streamID = streamID;

    // Pinta los 4 placeholders en estado pending para que el alumno vea
    // qué viene antes de que cualquiera empiece a correr.
    const plan = [
      { step: "provider", title: "Forzar provider WSL en containers.conf" },
      { step: "init", title: "Crear máquina Podman si no existe" },
      { step: "start", title: "Arrancar máquina" },
      { step: "load_image", title: "Cargar imagen del taller" },
    ];
    for (const p of plan) {
      stepsEl.append(renderReviveStep({
        step: p.step, title: p.title, status: "pending", message: "Pendiente",
      }));
    }

    // Listener de eventos del backend. Por cada Step entrante,
    // actualizamos el placeholder correspondiente.
    if (reviveState.eventOff) reviveState.eventOff();
    reviveState.eventOff = Runtime().EventsOn("revive:" + streamID, (step) => {
      reviveState.steps.push(step);
      upsertReviveStep(step);
    });
    if (reviveState.doneOff) reviveState.doneOff();
    reviveState.doneOff = Runtime().EventsOn("revive:" + streamID + ":done", (result) => {
      summaryEl.classList.remove("hidden");
      if (result.success) {
        summaryEl.className = "c-revive__summary c-revive__summary--ok";
        summaryEl.textContent = "✓ " + (result.summary || t("revive.summary.ok"));
        toast("success", t("revive.summary.ok"));
      } else {
        summaryEl.className = "c-revive__summary c-revive__summary--fail";
        summaryEl.textContent = "✗ " + (result.summary || t("revive.summary.fail"));
      }
      // Refresca el indicador de provider y el polling de Estado, ya que
      // muy probablemente el entorno cambió.
      refreshReviveProviderInfo();
      refreshNow();
    });

    await withLoading(btn, "Reviviendo…", async () => {
      await App().Revive(
        { machineName: "", memoryMB: 4096, cpus: 4, imageTar: tarPath },
        streamID,
      );
    });
  });

  // upsertReviveStep busca el placeholder por step.step y lo reemplaza con
  // el nuevo render (lo que cambia es status/message/detail/duration).
  function upsertReviveStep(step) {
    const stepsEl = document.getElementById("revive-steps");
    const existing = stepsEl.querySelector('[data-revive-step="' + step.step + '"]');
    const node = renderReviveStep(step);
    if (existing) {
      existing.replaceWith(node);
    } else {
      stepsEl.append(node);
    }
  }

  function renderReviveStep(step) {
    const status = step.status || "pending";
    const li = el("li", {
      class: "c-revive__step c-revive__step--" + status,
      dataset: { reviveStep: step.step },
    });
    const head = el("header", { class: "c-revive__step-head" },
      el("span", { class: "c-revive__step-icon" },
        icon(STEP_ICONS[status] || "circle-dot", { size: 14 })),
      el("span", { class: "c-revive__step-title" }, step.title || step.step),
      step.duration
        ? el("span", { class: "c-revive__step-duration" }, step.duration)
        : el("span", { class: "c-revive__step-duration" }),
    );
    li.append(head);
    if (step.message) {
      li.append(el("p", { class: "c-revive__step-message" }, step.message));
    }
    if (step.detail) {
      li.append(el("pre", { class: "c-revive__step-detail" }, step.detail));
    }
    return li;
  }

  // Botón "Copiar log completo" — concatena todos los steps en texto plano
  // listo para Teams/Slack.
  document.getElementById("revive-copy-log").addEventListener("click", async () => {
    const lines = [];
    lines.push("=== Log de Revivir entorno ===");
    lines.push("Generado: " + new Date().toLocaleString("es-MX"));
    lines.push("");
    for (const s of reviveState.steps) {
      const symbol = (
        s.status === "ok" ? "✓" :
        s.status === "failed" ? "✗" :
        s.status === "skipped" ? "⊘" :
        s.status === "running" ? "…" : "○"
      );
      lines.push(symbol + " [" + s.step + "] " + (s.title || ""));
      if (s.message) lines.push("    " + s.message);
      if (s.duration) lines.push("    Tomó: " + s.duration);
      if (s.detail) {
        lines.push("    -- detalle --");
        for (const dl of String(s.detail).split("\n")) {
          lines.push("    " + dl);
        }
      }
      lines.push("");
    }
    const text = lines.join("\n");
    try {
      await App().CopyToClipboard(text);
      toast("success", t("revive.copy.done"));
    } catch (e) {
      toast("danger", "No se pudo copiar al portapapeles");
    }
  });

  // Botón "Volver a ejecutar" — atajo: vuelve a hacer click en revive-go.
  document.getElementById("revive-rerun").addEventListener("click", () => {
    document.getElementById("revive-go").click();
  });

  // ===========================================================================
  // Refresh + polling indicator
  // ===========================================================================
  $("#btn-refresh").addEventListener("click", async (e) => {
    await withLoading(e.currentTarget, "Refrescando…", async () => {
      await refreshNow();
    });
    toast("success", t("toast.refresh.ok"));
  });

  let lastPolledAt = 0;
  function markPolled() {
    lastPolledAt = Date.now();
    $("#polling").classList.add("is-active");
    updatePollingLabel();
  }
  function updatePollingLabel() {
    if (!lastPolledAt) {
      $("#polling-label").textContent = t("estado.polling.active");
      return;
    }
    const secs = Math.max(0, Math.round((Date.now() - lastPolledAt) / 1000));
    $("#polling-label").textContent = t("estado.polling.idle", { n: secs });
  }
  setInterval(updatePollingLabel, 1000);

  async function refreshNow() {
    try {
      const status = await App().GetStatus();
      renderStatus(status);
    } catch (e) {
      console.error("GetStatus failed:", e);
    }
  }

  // ===========================================================================
  // Bootstrap
  // ===========================================================================
  function boot() {
    if (!App() || !Runtime()) {
      let tries = 0;
      const t2 = setInterval(() => {
        tries++;
        if (App() && Runtime()) { clearInterval(t2); boot(); }
        else if (tries > 30) {
          clearInterval(t2);
          document.body.innerHTML =
            '<div style="padding:32px;font-family:system-ui">' +
            '<h2>No se pudo cargar el puente con el sistema.</h2>' +
            '<p>Si estás viendo esta pantalla, lo más probable es que falte WebView2.<br>' +
            'Descárgalo desde <code>https://developer.microsoft.com/microsoft-edge/webview2/</code> e instálalo.</p></div>';
        }
      }, 100);
      return;
    }
    paintStaticStrings();
    Runtime().EventsOn("status:update", renderStatus);
    loadTemplates();
    refreshReviveProviderInfo();
    refreshNow();
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", boot);
  } else {
    boot();
  }
})();
