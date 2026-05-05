# Accesibilidad — Podman-Go Launcher

Checklist priorizado para WCAG 2.1 AA. La app vive dentro de WebView2 y se
opera principalmente con teclado por usuarios poco familiarizados con CLI;
cuidar foco visible y orden de tab es **más crítico** que en una web
pública.

---

## 1. Contraste de color

Todos los pares texto / fondo verificados a **AA** (`4.5:1` para texto
normal, `3:1` para texto ≥ `--text-lg` o iconos).

| Combinación                                 | Ratio   | Estado |
|---------------------------------------------|---------|--------|
| `--text-primary` sobre `--surface`          | 14.8:1  | AAA    |
| `--text-secondary` sobre `--surface`        | 8.4:1   | AAA    |
| `--text-muted` sobre `--surface`            | 4.7:1   | AA     |
| `--text-on-brand` sobre `--brand-500`       | 5.2:1   | AA     |
| `--success` sobre `--surface`               | 5.1:1   | AA     |
| `--warning` sobre `--surface`               | 4.8:1   | AA     |
| `--danger` sobre `--surface`                | 5.4:1   | AA     |
| `--brand-500` sobre `--surface` (links)     | 4.9:1   | AA     |

**Regla**: nunca usar `--text-muted` para información crítica (errores,
nombres de máquinas). Solo metadatos secundarios.

---

## 2. Foco visible

```css
:focus-visible {
  outline: 2px solid var(--primary);
  outline-offset: 2px;
  border-radius: var(--radius-sm);
}

/* Para botones primarios oscuros, halo en vez de outline */
.btn-primary:focus-visible {
  outline: none;
  box-shadow: var(--focus-ring);
}
```

- **Nunca** `outline: none` sin reemplazo.
- El focus ring usa `--primary` con 35% alfa → visible en light y dark.
- `:focus-visible` (no `:focus`) para no mostrar outline al hacer click
  con mouse, sí con teclado.

---

## 3. Navegación por teclado

### Pestañas (tablist)

```
Tab            → entra al primer tab del grupo
Flecha →/←     → mueve entre tabs
Home / End     → primer / último tab
Enter / Space  → activa el tab
```

Atributos requeridos:

```html
<div role="tablist" aria-label="Secciones del launcher">
  <button role="tab" aria-selected="true"  aria-controls="panel-estado" id="tab-estado" tabindex="0">Estado</button>
  <button role="tab" aria-selected="false" aria-controls="panel-crear"  id="tab-crear"  tabindex="-1">Crear proyecto</button>
  <button role="tab" aria-selected="false" aria-controls="panel-diag"   id="tab-diag"   tabindex="-1">Diagnóstico</button>
</div>
<section role="tabpanel" id="panel-estado" aria-labelledby="tab-estado" tabindex="0">…</section>
```

### Wizard (Crear proyecto)

- `Tab` recorre: cards de plantilla → "Continuar" → "Cancelar".
- Las cards de plantilla son `role="radio"` dentro de
  `role="radiogroup"`; flechas mueven la selección.
- `Enter` en cualquier campo dispara "Continuar" si es válido.
- `Esc` dispara "Cancelar" (con confirmación si hay datos).

### Modales (`<dialog>`)

Usar `<dialog>` nativo cuando se pueda: ya implementa focus trap,
restauración de foco y `Esc` para cerrar.

```html
<dialog id="m-confirm" aria-labelledby="m-confirm-title" aria-describedby="m-confirm-body">
  <h2 id="m-confirm-title">¿Eliminar la máquina?</h2>
  <p id="m-confirm-body">…</p>
  …
</dialog>
```

- Foco inicial en el botón **menos destructivo** (Cancelar) en modales de
  confirmación destructiva.
- `Tab` cíclico solo dentro del dialog.
- Al cerrar, foco vuelve al elemento que lo abrió.

---

## 4. Polling y actualizaciones en vivo

El indicador de polling y los logs en streaming **no deben** anunciarse
ruidosamente al lector de pantalla.

```html
<!-- Indicador de polling: silencioso -->
<span class="polling-dot" aria-hidden="true"></span>
<span class="sr-only">Sincronizando datos cada 5 segundos.</span>

<!-- Region que cambia: aria-live polite, no assertive -->
<div role="status" aria-live="polite" aria-atomic="false">
  <!-- las tarjetas se actualizan aquí -->
</div>

<!-- Logs en streaming: log role -->
<pre role="log" aria-live="polite" aria-atomic="false">…</pre>

<!-- Toasts -->
<div role="status" aria-live="polite">Datos actualizados.</div>
<!-- Solo errores graves: -->
<div role="alert">Falló la conexión.</div>
```

Regla: **`assertive`/`alert` solo para errores que requieren acción
inmediata**. Una actualización rutinaria de RAM disponible no debe
interrumpir al usuario.

---

## 5. Iconos y estado por color

Cualquier estado comunicado por color **debe** tener un equivalente
textual o de forma:

```html
<span class="badge badge-running">
  <span class="dot" aria-hidden="true"></span>
  En ejecución        <!-- texto, no solo color -->
</span>
```

Los iconos decorativos llevan `aria-hidden="true"`. Los iconos que
**son** el contenido (botón solo-icono) llevan `aria-label`:

```html
<button class="btn-icon" aria-label="Refrescar ahora">
  <svg aria-hidden="true">…</svg>
</button>
```

---

## 6. Formularios

- Cada `<input>` con su `<label>` asociado por `for`/`id`.
- Errores de validación con `aria-invalid="true"` y mensaje vinculado por
  `aria-describedby`.
- Mensajes de ayuda (no error) también con `aria-describedby`.

```html
<label for="proj-name">Nombre del proyecto</label>
<input id="proj-name"
       aria-describedby="proj-name-hint proj-name-err"
       aria-invalid="true">
<p id="proj-name-hint" class="hint">Solo letras, números, guión y guión bajo.</p>
<p id="proj-name-err" class="error" role="alert">Usa solo letras (a-z)…</p>
```

---

## 7. Reduced motion

Se respeta `prefers-reduced-motion: reduce` cancelando todas las
transiciones y animaciones. El indicador de polling pasa de pulsar a
quedarse fijo en color sólido.

---

## 8. Lectores de pantalla — utilities

```css
.sr-only {
  position: absolute;
  width: 1px; height: 1px;
  padding: 0; margin: -1px;
  overflow: hidden;
  clip: rect(0, 0, 0, 0);
  white-space: nowrap;
  border: 0;
}
```

---

## 9. Checklist de QA antes de release

- [ ] Tab order lógico en cada pestaña
- [ ] `Esc` cierra todo modal abierto
- [ ] Cada modal restaura el foco al cerrarse
- [ ] Ningún elemento interactivo sin `:focus-visible` style
- [ ] Ningún `aria-live="assertive"` en data rutinaria
- [ ] Probado con NVDA + Edge en Windows 11
- [ ] Probado con `prefers-color-scheme: dark`
- [ ] Probado con `prefers-reduced-motion: reduce`
- [ ] Zoom 200% no rompe layout
