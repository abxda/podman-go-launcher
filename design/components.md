# Catálogo de componentes — Podman-Go Launcher

> Cada componente: anatomía, estados, HTML mínimo, CSS clave. El
> desarrollador copia el snippet a `index.html` y pega el bloque CSS al
> final de `style.css` después de los tokens.

Convención de clases: `.c-<componente>` para el bloque, `.c-<comp>__<part>`
para piezas internas, `.is-<estado>` para modificadores de estado.

---

## 1. Botón — `.c-btn`

### Variantes

| Modificador          | Uso                                              |
|----------------------|--------------------------------------------------|
| `.c-btn--primary`    | Acción principal (verde institucional)           |
| `.c-btn--secondary`  | Acción de soporte                                |
| `.c-btn--tertiary`   | Acción terciaria, sin fondo                      |
| `.c-btn--danger`     | Acción destructiva                               |
| `.c-btn--icon`       | Solo icono (siempre con `aria-label`)            |
| `.c-btn--sm`         | Tamaño pequeño (28px alto)                       |

### Estados

`default` / `:hover` / `:active` / `:focus-visible` / `[disabled]` / `.is-loading`

### Markup

```html
<!-- Primario -->
<button type="button" class="c-btn c-btn--primary">
  <svg class="c-btn__icon" aria-hidden="true">…</svg>
  Crear máquina
</button>

<!-- Loading -->
<button type="button" class="c-btn c-btn--primary is-loading" aria-busy="true" disabled>
  <svg class="c-btn__spinner" aria-hidden="true">…</svg>
  Creando…
</button>

<!-- Solo icono -->
<button type="button" class="c-btn c-btn--icon" aria-label="Refrescar ahora">
  <svg aria-hidden="true">…</svg>
</button>
```

### CSS clave

```css
.c-btn {
  display: inline-flex;
  align-items: center;
  gap: var(--space-2);
  height: 36px;
  padding: 0 var(--space-4);
  border-radius: var(--radius-md);
  font: 500 var(--text-base)/1 var(--font-sans);
  border: 1px solid transparent;
  cursor: pointer;
  transition: background-color var(--duration-fast) var(--ease),
              border-color   var(--duration-fast) var(--ease),
              box-shadow     var(--duration-fast) var(--ease);
}
.c-btn--primary   { background: var(--primary); color: var(--text-on-brand); }
.c-btn--primary:hover  { background: var(--primary-hover); }
.c-btn--primary:active { background: var(--primary-active); }

.c-btn--secondary { background: var(--surface); color: var(--text-primary); border-color: var(--border-strong); }
.c-btn--secondary:hover { background: var(--surface-hover); }

.c-btn--tertiary  { background: transparent; color: var(--text-secondary); }
.c-btn--tertiary:hover { background: var(--surface-2); color: var(--text-primary); }

.c-btn--danger    { background: var(--surface); color: var(--danger); border-color: var(--danger-border); }
.c-btn--danger:hover { background: var(--danger-bg); }

.c-btn--icon { width: 36px; padding: 0; justify-content: center; }
.c-btn--sm   { height: 28px; padding: 0 var(--space-3); font-size: var(--text-sm); }

.c-btn[disabled] { opacity: 0.55; cursor: not-allowed; }
.c-btn.is-loading .c-btn__spinner { animation: spin 0.8s linear infinite; }
@keyframes spin { to { transform: rotate(360deg); } }
```

---

## 2. Badge — `.c-badge`

### Markup

```html
<span class="c-badge c-badge--success">
  <span class="c-badge__dot" aria-hidden="true"></span>
  En ejecución
</span>

<span class="c-badge c-badge--neutral">Predeterminada</span>
<span class="c-badge c-badge--warning">Memoria baja</span>
<span class="c-badge c-badge--danger">Con errores</span>
```

### CSS clave

```css
.c-badge {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 22px;
  padding: 0 var(--space-2);
  border-radius: var(--radius-pill);
  font: 500 var(--text-xs)/1 var(--font-sans);
  border: 1px solid transparent;
}
.c-badge__dot { width: 6px; height: 6px; border-radius: 50%; background: currentColor; }

.c-badge--success { background: var(--success-bg); color: var(--success); border-color: var(--success-border); }
.c-badge--warning { background: var(--warning-bg); color: var(--warning); border-color: var(--warning-border); }
.c-badge--danger  { background: var(--danger-bg);  color: var(--danger);  border-color: var(--danger-border); }
.c-badge--info    { background: var(--info-bg);    color: var(--info);    border-color: var(--info-border); }
.c-badge--neutral { background: var(--surface-2);  color: var(--text-secondary); border-color: var(--border); }
.c-badge--brand   { background: var(--primary-bg); color: var(--brand-700); border-color: var(--primary-border); }
```

---

## 3. Tarjeta — `.c-card`

### Anatomía

```
┌─────────────────────────────────────┐
│┃ Header (icon + title + actions)   │  ← banda lateral 3px + header 48px
│┃─────────────────────────────────   │
│┃                                    │
│┃ Body (datos, lista, métricas)     │
│┃                                    │
│┃─────────────────────────────────   │
│┃ Footer (timestamp / acciones)     │
└─────────────────────────────────────┘
```

### Markup

```html
<article class="c-card c-card--ok" aria-labelledby="card-podman-title">
  <header class="c-card__header">
    <svg class="c-card__icon" aria-hidden="true">…</svg>
    <h2 class="c-card__title" id="card-podman-title">Podman</h2>
    <div class="c-card__actions">
      <button class="c-btn c-btn--icon c-btn--sm" aria-label="Refrescar Podman">…</button>
    </div>
  </header>
  <div class="c-card__body">
    <dl class="c-kv">
      <dt>Estado</dt><dd><span class="c-badge c-badge--success">Instalado</span></dd>
      <dt>Versión</dt><dd>5.3.1</dd>
    </dl>
  </div>
</article>
```

### Modificadores

- `.c-card--ok` → banda lateral verde (`--success`)
- `.c-card--warn` → banda ámbar (`--warning`)
- `.c-card--error` → banda roja (`--danger`)
- `.c-card--neutral` → sin banda
- `.c-card--span-2` → ocupa 2 columnas del grid

### CSS clave

```css
.c-card {
  position: relative;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-lg);
  box-shadow: var(--shadow-sm);
  overflow: hidden;
  display: flex;
  flex-direction: column;
}
.c-card::before {        /* banda lateral */
  content: "";
  position: absolute; left: 0; top: 0; bottom: 0;
  width: 3px;
  background: var(--border-strong);
}
.c-card--ok::before    { background: var(--success); }
.c-card--warn::before  { background: var(--warning); }
.c-card--error::before { background: var(--danger); }

.c-card__header {
  display: flex;
  align-items: center;
  gap: var(--space-3);
  padding: var(--space-3) var(--space-4);
  border-bottom: 1px solid var(--border);
  min-height: 48px;
}
.c-card__icon  { color: var(--text-muted); flex-shrink: 0; }
.c-card__title { font: 600 var(--text-base)/1.2 var(--font-sans); color: var(--text-primary); flex: 1; }
.c-card__actions { display: flex; gap: var(--space-1); }
.c-card__body  { padding: var(--space-4); flex: 1; }
.c-card--span-2 { grid-column: span 2; }
```

### Skeleton (carga inicial)

```html
<article class="c-card c-card--neutral" aria-busy="true">
  <header class="c-card__header">
    <span class="c-skel c-skel--circle" style="width:20px;height:20px"></span>
    <span class="c-skel" style="width:120px;height:16px"></span>
  </header>
  <div class="c-card__body">
    <span class="c-skel" style="width:60%;height:12px"></span>
    <span class="c-skel" style="width:40%;height:12px;margin-top:8px"></span>
  </div>
</article>
```

```css
.c-skel {
  display: inline-block;
  background: linear-gradient(90deg, var(--surface-2) 0%, var(--surface-hover) 50%, var(--surface-2) 100%);
  background-size: 200% 100%;
  animation: skel 1.4s ease-in-out infinite;
  border-radius: var(--radius-sm);
}
.c-skel--circle { border-radius: 50%; }
@keyframes skel { from { background-position: 200% 0 } to { background-position: -200% 0 } }
```

---

## 4. Lista de items — `.c-list`

Uso: distros WSL, máquinas Podman, containers.

```html
<ul class="c-list" role="list">
  <li class="c-list__item">
    <span class="c-list__lead">
      <span class="c-status-dot c-status-dot--ok" aria-hidden="true"></span>
    </span>
    <div class="c-list__main">
      <div class="c-list__title">
        Ubuntu-22.04
        <span class="c-badge c-badge--brand">Predeterminada</span>
      </div>
      <div class="c-list__meta">WSL 2 · Creada por Podman</div>
    </div>
    <div class="c-list__trailing">
      <span class="c-badge c-badge--success">En ejecución</span>
    </div>
  </li>
</ul>
```

```css
.c-list { list-style: none; padding: 0; margin: 0; }
.c-list__item {
  display: grid;
  grid-template-columns: 16px 1fr auto;
  align-items: center;
  gap: var(--space-3);
  padding: var(--space-3) var(--space-4);
  border-bottom: 1px solid var(--border);
}
.c-list__item:last-child { border-bottom: 0; }
.c-list__title {
  display: flex; align-items: center; gap: var(--space-2);
  font: 500 var(--text-base)/1.3 var(--font-sans); color: var(--text-primary);
}
.c-list__meta { font: 400 var(--text-sm)/1.4 var(--font-sans); color: var(--text-muted); margin-top: 2px; }

.c-status-dot { width: 10px; height: 10px; border-radius: 50%; display: block; }
.c-status-dot--ok    { background: var(--success); box-shadow: 0 0 0 3px var(--success-bg); }
.c-status-dot--warn  { background: var(--warning); box-shadow: 0 0 0 3px var(--warning-bg); }
.c-status-dot--error { background: var(--danger);  box-shadow: 0 0 0 3px var(--danger-bg); }
.c-status-dot--idle  { background: var(--text-muted); box-shadow: 0 0 0 3px var(--surface-2); }
```

---

## 5. Stepper — `.c-stepper`

```html
<ol class="c-stepper" aria-label="Progreso del wizard">
  <li class="c-stepper__step is-done"    aria-current="false"><span>1</span> Plantilla</li>
  <li class="c-stepper__step is-current" aria-current="step"><span>2</span> Ubicación</li>
  <li class="c-stepper__step"            aria-current="false"><span>3</span> Resumen</li>
</ol>
```

```css
.c-stepper { display: flex; gap: 0; list-style: none; padding: 0; margin: 0; }
.c-stepper__step {
  display: flex; align-items: center; gap: var(--space-2);
  font: 500 var(--text-sm)/1 var(--font-sans);
  color: var(--text-muted);
  flex: 1; position: relative;
}
.c-stepper__step::after {
  content: ""; flex: 1; height: 1px; background: var(--border); margin-left: var(--space-3);
}
.c-stepper__step:last-child::after { display: none; }
.c-stepper__step span {
  width: 24px; height: 24px; border-radius: 50%;
  background: var(--surface-2); color: var(--text-muted);
  display: inline-flex; align-items: center; justify-content: center;
  font-size: var(--text-xs);
}
.c-stepper__step.is-current { color: var(--text-primary); }
.c-stepper__step.is-current span { background: var(--primary); color: var(--text-on-brand); }
.c-stepper__step.is-done    { color: var(--text-secondary); }
.c-stepper__step.is-done span { background: var(--success); color: #fff; }
```

---

## 6. Modal — `.c-modal` (sobre `<dialog>`)

```html
<dialog class="c-modal" id="m-confirm"
        aria-labelledby="m-confirm-title" aria-describedby="m-confirm-body">
  <header class="c-modal__header">
    <h2 class="c-modal__title" id="m-confirm-title">¿Eliminar la máquina "podman-default"?</h2>
    <button class="c-btn c-btn--icon c-btn--tertiary" aria-label="Cerrar"
            data-close>…</button>
  </header>
  <div class="c-modal__body" id="m-confirm-body">
    Esta acción detendrá la máquina y borrará todos los containers e
    imágenes que viven en ella. No se puede deshacer.
  </div>
  <footer class="c-modal__footer">
    <button class="c-btn c-btn--secondary" data-close>Cancelar</button>
    <button class="c-btn c-btn--danger">Eliminar máquina</button>
  </footer>
</dialog>
```

```css
.c-modal {
  width: min(540px, 90vw);
  padding: 0;
  border: 1px solid var(--border);
  border-radius: var(--radius-xl);
  box-shadow: var(--shadow-lg);
  background: var(--surface);
  color: var(--text-primary);
}
.c-modal::backdrop { background: rgb(20 28 12 / 0.45); backdrop-filter: blur(2px); }
.c-modal__header { display: flex; align-items: center; gap: var(--space-3); padding: var(--space-5) var(--space-6); border-bottom: 1px solid var(--border); }
.c-modal__title  { font: 600 var(--text-lg)/1.3 var(--font-sans); margin: 0; flex: 1; }
.c-modal__body   { padding: var(--space-5) var(--space-6); font: 400 var(--text-base)/1.5 var(--font-sans); color: var(--text-secondary); }
.c-modal__footer { display: flex; gap: var(--space-2); justify-content: flex-end; padding: var(--space-4) var(--space-6); border-top: 1px solid var(--border); background: var(--surface-2); }
```

### Modal de log streaming

```html
<dialog class="c-modal c-modal--lg" id="m-recreate">
  <header class="c-modal__header">…</header>
  <div class="c-modal__body">
    <ol class="c-steps-live">
      <li class="is-done"><svg>…check</svg> Deteniendo máquina actual</li>
      <li class="is-current"><svg class="spin">…loader</svg> Eliminando configuración previa</li>
      <li><svg>…dot</svg> Inicializando nueva máquina</li>
      <li><svg>…dot</svg> Iniciando máquina</li>
    </ol>
    <pre class="c-log" role="log" aria-live="polite">…</pre>
  </div>
</dialog>
```

```css
.c-modal--lg { width: min(720px, 92vw); }
.c-log {
  background: #0F1410;
  color: #D5DCC8;
  font: 400 12px/1.55 var(--font-mono);
  padding: var(--space-4);
  border-radius: var(--radius-md);
  max-height: 320px;
  overflow-y: auto;
  margin: var(--space-4) 0 0;
  border: 1px solid #1F2820;
}
@media (prefers-color-scheme: dark) { .c-log { background: #0A0D08; } }
```

---

## 7. Form — input, folder, radio cards

```html
<div class="c-field">
  <label for="proj-name" class="c-field__label">Nombre del proyecto</label>
  <input id="proj-name" class="c-input" type="text" placeholder="mi-analisis-encuesta"
         aria-describedby="proj-name-hint">
  <p id="proj-name-hint" class="c-field__hint">Solo letras, números, guión y guión bajo.</p>
</div>

<div class="c-field">
  <label class="c-field__label" for="proj-folder">Carpeta destino</label>
  <div class="c-input-group">
    <input id="proj-folder" class="c-input" type="text" readonly value="C:\Users\maria\Talleres">
    <button type="button" class="c-btn c-btn--secondary">
      <svg aria-hidden="true">…folder-open</svg> Examinar…
    </button>
  </div>
</div>
```

```css
.c-input {
  height: 36px;
  width: 100%;
  padding: 0 var(--space-3);
  background: var(--surface);
  border: 1px solid var(--border-strong);
  border-radius: var(--radius-md);
  font: 400 var(--text-base)/1 var(--font-sans);
  color: var(--text-primary);
  transition: border-color var(--duration-fast) var(--ease), box-shadow var(--duration-fast) var(--ease);
}
.c-input:focus-visible { outline: none; border-color: var(--primary); box-shadow: var(--focus-ring); }
.c-input[aria-invalid="true"] { border-color: var(--danger); }

.c-input-group { display: flex; gap: var(--space-2); }

.c-radio-cards { display: grid; grid-template-columns: 1fr 1fr; gap: var(--space-4); }
.c-radio-card {
  position: relative;
  padding: var(--space-5);
  background: var(--surface);
  border: 1px solid var(--border-strong);
  border-radius: var(--radius-lg);
  cursor: pointer;
  transition: border-color var(--duration-fast) var(--ease), background var(--duration-fast) var(--ease);
}
.c-radio-card:hover { background: var(--surface-hover); }
.c-radio-card.is-selected { border-color: var(--primary); background: var(--primary-bg); }
.c-radio-card.is-disabled { opacity: 0.5; cursor: not-allowed; }
```

---

## 8. Indicador de polling — `.c-polling`

Pequeño punto verde que pulsa suavemente mientras se sincroniza.

```html
<div class="c-polling" role="status" aria-live="off">
  <span class="c-polling__dot" aria-hidden="true"></span>
  <span class="c-polling__label">Sincronizado hace 3 s</span>
</div>
```

```css
.c-polling { display: inline-flex; align-items: center; gap: var(--space-2); font: 500 var(--text-xs)/1 var(--font-sans); color: var(--text-muted); }
.c-polling__dot { width: 8px; height: 8px; border-radius: 50%; background: var(--success); }
.c-polling.is-active .c-polling__dot { animation: polling-pulse 1.5s ease-in-out infinite; }
@keyframes polling-pulse {
  0%, 100% { box-shadow: 0 0 0 0 color-mix(in srgb, var(--success) 50%, transparent); }
  50%      { box-shadow: 0 0 0 6px color-mix(in srgb, var(--success) 0%, transparent); }
}
```

---

## 9. Estado vacío — `.c-empty`

```html
<div class="c-empty">
  <div class="c-empty__art" aria-hidden="true">
    <svg width="56" height="56">…box</svg>
  </div>
  <h3 class="c-empty__title">Aún no hay máquinas de Podman</h3>
  <p class="c-empty__body">Crea una máquina para empezar a ejecutar containers.</p>
  <button class="c-btn c-btn--primary">Crear máquina predeterminada</button>
</div>
```

```css
.c-empty { display: flex; flex-direction: column; align-items: center; gap: var(--space-3); padding: var(--space-7) var(--space-5); text-align: center; }
.c-empty__art { width: 64px; height: 64px; border-radius: 50%; background: var(--surface-2); display: grid; place-items: center; color: var(--text-muted); }
.c-empty__title { font: 600 var(--text-md)/1.3 var(--font-sans); color: var(--text-primary); margin: var(--space-2) 0 0; }
.c-empty__body  { font: 400 var(--text-sm)/1.5 var(--font-sans); color: var(--text-secondary); margin: 0 0 var(--space-3); max-width: 36ch; }
```

---

## 10. Toast — `.c-toast`

```html
<div class="c-toast c-toast--success" role="status">
  <svg aria-hidden="true">…check-circle</svg>
  <span>Datos actualizados.</span>
  <button class="c-btn c-btn--icon c-btn--tertiary c-btn--sm" aria-label="Cerrar">…</button>
</div>
```

```css
.c-toast {
  position: fixed; bottom: var(--space-5); right: var(--space-5);
  display: flex; align-items: center; gap: var(--space-3);
  padding: var(--space-3) var(--space-3) var(--space-3) var(--space-4);
  background: var(--surface);
  border: 1px solid var(--border);
  border-left: 3px solid var(--success);
  border-radius: var(--radius-md);
  box-shadow: var(--shadow-md);
  font: 500 var(--text-sm)/1.4 var(--font-sans);
  color: var(--text-primary);
}
.c-toast--success { border-left-color: var(--success); }
.c-toast--danger  { border-left-color: var(--danger); }
.c-toast--warning { border-left-color: var(--warning); }
```

---

## 11. Pestañas (tabs) — `.c-tabs`

```html
<div class="c-tabs" role="tablist" aria-label="Secciones">
  <button class="c-tabs__tab is-active" role="tab" aria-selected="true">
    <svg aria-hidden="true">…activity</svg> Estado
  </button>
  <button class="c-tabs__tab" role="tab" aria-selected="false">
    <svg aria-hidden="true">…plus-square</svg> Crear proyecto
  </button>
  <button class="c-tabs__tab" role="tab" aria-selected="false">
    <svg aria-hidden="true">…stethoscope</svg> Diagnóstico
  </button>
</div>
```

```css
.c-tabs { display: flex; gap: var(--space-1); border-bottom: 1px solid var(--border); padding: 0 var(--space-5); }
.c-tabs__tab {
  display: inline-flex; align-items: center; gap: var(--space-2);
  height: var(--tabbar-h);
  padding: 0 var(--space-3);
  background: transparent;
  border: 0; border-bottom: 2px solid transparent;
  color: var(--text-secondary);
  font: 500 var(--text-base)/1 var(--font-sans);
  cursor: pointer;
  margin-bottom: -1px;
  transition: color var(--duration-fast) var(--ease), border-color var(--duration-fast) var(--ease);
}
.c-tabs__tab:hover { color: var(--text-primary); }
.c-tabs__tab.is-active { color: var(--primary); border-bottom-color: var(--primary); }
```
