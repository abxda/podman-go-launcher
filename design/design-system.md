# Design System — Podman-Go Launcher

> Sistema visual para el launcher de Podman + WSL2 dirigido a personal de
> INEGI. Tono: institucional, sobrio, cálido. Inspiración: GitHub Desktop,
> Linear (light), 1Password.

---

## 1. Paleta de color — verdes institucionales INEGI

El acento primario se construye sobre el **verde olivo institucional**
históricamente asociado a INEGI. La escala completa va de un verde muy
claro (`-50`) a uno muy oscuro (`-900`), generada para mantener contraste
AA contra blanco y negro en los pasos críticos (500 / 600 / 700).

### Escala primaria — `--brand-*`

| Token            | Hex       | Uso                                      |
|------------------|-----------|------------------------------------------|
| `--brand-50`     | `#F4F7EC` | Fondo de banner / hover muy sutil        |
| `--brand-100`    | `#E5ECCF` | Badge claro, fondo de chips activos      |
| `--brand-200`    | `#CCDA9F` | Borde de elementos seleccionados claros  |
| `--brand-300`    | `#A9BF6A` | Estados hover en superficies brand       |
| `--brand-400`    | `#85A044` | Iconos decorativos sobre claro           |
| `--brand-500`    | `#5C7F2E` | **Primario** — botones, links, focus     |
| `--brand-600`    | `#4A6A23` | Hover de primario                        |
| `--brand-700`    | `#3B541C` | Active / pressed                         |
| `--brand-800`    | `#2C3F15` | Texto sobre fondos brand claros          |
| `--brand-900`    | `#1F2D0F` | Headings sobre fondo brand               |

### Tokens semánticos — light mode (default)

```css
:root {
  /* Superficies */
  --bg:           #F7F8F5;   /* fondo de la app, ligeramente cálido */
  --surface:      #FFFFFF;   /* tarjetas, modales */
  --surface-2:    #F1F3EC;   /* zonas hundidas, inputs, code blocks */
  --surface-hover:#FAFBF6;
  --border:       #E3E6DD;   /* borde estándar 1px */
  --border-strong:#C9CEBE;   /* borde de inputs en focus, separadores */

  /* Texto */
  --text-primary:   #1A1F12;  /* títulos, texto crítico */
  --text-secondary: #4A5240;  /* texto cuerpo */
  --text-muted:     #7A8270;  /* metadatos, labels secundarios */
  --text-on-brand:  #FFFFFF;  /* texto sobre brand-500/600/700 */

  /* Acento institucional */
  --primary:        var(--brand-500);
  --primary-hover:  var(--brand-600);
  --primary-active: var(--brand-700);
  --primary-bg:     var(--brand-50);
  --primary-border: var(--brand-200);

  /* Estados semánticos */
  --success:    #2F7A3D;     --success-bg: #E8F4EA;     --success-border: #BFDFC4;
  --warning:    #B26A00;     --warning-bg: #FBF1DC;     --warning-border: #ECD9A6;
  --danger:     #B42318;     --danger-bg:  #FDECEA;     --danger-border:  #F4C7C2;
  --info:       #0B6E99;     --info-bg:    #E5F2F8;     --info-border:    #B6D9E6;

  /* Sombras (suaves, casi imperceptibles) */
  --shadow-sm: 0 1px 2px rgb(20 28 12 / 0.04);
  --shadow-md: 0 2px 6px rgb(20 28 12 / 0.06), 0 1px 2px rgb(20 28 12 / 0.04);
  --shadow-lg: 0 12px 32px rgb(20 28 12 / 0.12), 0 2px 8px rgb(20 28 12 / 0.06);

  /* Focus ring (accesibilidad) */
  --focus-ring: 0 0 0 3px color-mix(in srgb, var(--primary) 35%, transparent);
}
```

### Tokens semánticos — dark mode

```css
@media (prefers-color-scheme: dark) {
  :root {
    --bg:           #14160F;
    --surface:      #1C1F17;
    --surface-2:    #242820;
    --surface-hover:#21251D;
    --border:       #2F3429;
    --border-strong:#454C3A;

    --text-primary:   #F1F3EC;
    --text-secondary: #C8CDBE;
    --text-muted:     #8C927F;
    --text-on-brand:  #14160F;

    /* En dark mode subimos un paso para mantener legibilidad */
    --primary:        var(--brand-400);
    --primary-hover:  var(--brand-300);
    --primary-active: var(--brand-200);
    --primary-bg:     color-mix(in srgb, var(--brand-500) 18%, transparent);
    --primary-border: color-mix(in srgb, var(--brand-400) 40%, transparent);

    --success:    #6FBE7A;  --success-bg: #1B2D1F;  --success-border: #2F4A36;
    --warning:    #E6A552;  --warning-bg: #2E2616;  --warning-border: #4D3F22;
    --danger:     #F08278;  --danger-bg:  #2D1916;  --danger-border:  #4D2823;
    --info:       #6CB3D1;  --info-bg:    #15262F;  --info-border:    #234051;

    --shadow-sm: 0 1px 2px rgb(0 0 0 / 0.3);
    --shadow-md: 0 2px 6px rgb(0 0 0 / 0.35), 0 1px 2px rgb(0 0 0 / 0.25);
    --shadow-lg: 0 12px 32px rgb(0 0 0 / 0.5), 0 2px 8px rgb(0 0 0 / 0.3);
  }
}
```

---

## 2. Tipografía

### Stack del sistema (sin fuentes web)

```css
:root {
  --font-sans: -apple-system, BlinkMacSystemFont, "Segoe UI Variable",
               "Segoe UI", system-ui, "Inter", sans-serif;
  --font-mono: ui-monospace, "Cascadia Code", "Cascadia Mono",
               "SF Mono", "Consolas", "Liberation Mono", monospace;
}
```

`Segoe UI Variable` es la fuente nativa de Windows 11 y se renderiza con
máxima nitidez en WebView2 — es nuestro objetivo principal.

### Escala tipográfica

| Token         | Tamaño / line-height | Peso  | Uso                              |
|---------------|----------------------|-------|----------------------------------|
| `--text-xs`   | `12px / 16px`        | 500   | Captions, labels, badges         |
| `--text-sm`   | `13px / 18px`        | 400   | Metadatos, footer, ayudas        |
| `--text-base` | `14px / 20px`        | 400   | **Cuerpo de UI por defecto**     |
| `--text-md`   | `16px / 24px`        | 400   | Texto cómodo en modales         |
| `--text-lg`   | `20px / 28px`        | 600   | Títulos de tarjeta               |
| `--text-xl`   | `24px / 32px`        | 600   | Títulos de pestaña               |
| `--text-2xl`  | `32px / 40px`        | 600   | Encabezados de modal grande      |

### Pesos

- `400` regular → todo el texto cuerpo.
- `500` medium → labels, botones, badges, números/datos.
- `600` semibold → títulos. **Nunca usar 700+** (se ve grueso en Segoe UI).

### Reglas

- `letter-spacing: -0.01em` solo en `--text-xl` y `--text-2xl`.
- `text-wrap: pretty` en párrafos largos, `text-wrap: balance` en títulos.
- Números tabulares en métricas: `font-variant-numeric: tabular-nums;`

---

## 3. Espaciado — escala 4 / 8 px

```css
:root {
  --space-0: 0;
  --space-1: 4px;    /* gap entre icono y texto */
  --space-2: 8px;    /* padding vertical de chips */
  --space-3: 12px;   /* padding interno de inputs */
  --space-4: 16px;   /* padding estándar de tarjeta */
  --space-5: 20px;   /* gap entre elementos de lista */
  --space-6: 24px;   /* padding de modal, gap entre tarjetas */
  --space-7: 32px;   /* margen superior de secciones */
  --space-8: 48px;   /* separación entre bloques mayores */
  --space-9: 64px;   /* hero / vacíos generosos */
}
```

**Regla de oro:** dentro de un componente usar `--space-2` a `--space-4`.
Entre componentes usar `--space-5` a `--space-7`. Solo `--space-8`/`--9`
para layout de página.

---

## 4. Radios y bordes

```css
:root {
  --radius-sm: 4px;   /* badges, chips */
  --radius-md: 6px;   /* inputs, botones */
  --radius-lg: 10px;  /* tarjetas */
  --radius-xl: 14px;  /* modales */
  --radius-pill: 999px;

  --border-width: 1px;
}
```

Filosofía: **radio bajo y consistente**. Nada redondeado tipo "candy"; el
ojo institucional espera ángulos discretos.

---

## 5. Layout y breakpoints

La app vive entre 960×640 y 1280×800 px. No hay responsive móvil.

```css
:root {
  --content-max:    1240px;   /* ancho máximo de contenido */
  --sidebar-w:      240px;    /* (no usado actualmente) */
  --header-h:       56px;
  --tabbar-h:       44px;
  --footer-h:       28px;
}
```

### Grid de tarjetas (pestaña Estado)

- `display: grid;`
- `grid-template-columns: repeat(auto-fill, minmax(360px, 1fr));`
- `gap: var(--space-6);`
- Container query `@container (min-width: 880px)` → tarjetas pueden ocupar
  hasta 2 columnas si el contenido es grande (Containers).

---

## 6. Movimiento

```css
:root {
  --duration-fast: 120ms;
  --duration-base: 180ms;
  --duration-slow: 240ms;
  --ease: cubic-bezier(0.2, 0.8, 0.2, 1);   /* ease-out estándar */
  --ease-in:  cubic-bezier(0.4, 0, 1, 1);
  --ease-out: cubic-bezier(0, 0, 0.2, 1);
}

@media (prefers-reduced-motion: reduce) {
  *, *::before, *::after {
    animation-duration: 0.01ms !important;
    transition-duration: 0.01ms !important;
  }
}
```

Solo se animan: `opacity`, `transform`, `background-color`, `border-color`,
`box-shadow`. **Nunca** `width`, `height`, `top`, `left`.

---

## 7. Iconografía

**Sistema elegido: Lucide Icons** (`lucide.dev`, ISC license).

### Por qué Lucide sobre Tabler

- Set más pulido (consistencia de stroke en iconos pequeños).
- Mismo lenguaje visual que GitHub Desktop / Linear (referencias del
  brief).
- Cobertura completa de los iconos que necesitamos.

### Especificación

- **Tamaño base**: `16px` (en línea con texto), `20px` en headers.
- **Stroke**: `2px` (default Lucide), `currentColor`.
- **Inline SVG** copiado directamente al HTML (no `<img>`, no fetch).

### Lista de los 22 iconos que se usan

| Nombre Lucide        | Uso                                       |
|----------------------|-------------------------------------------|
| `activity`           | Pestaña Estado                            |
| `plus-square`        | Pestaña Crear proyecto                    |
| `stethoscope`        | Pestaña Diagnóstico                       |
| `cpu`                | Tarjeta Host                              |
| `package`            | Tarjeta Podman                            |
| `terminal`           | Tarjeta WSL                               |
| `layers`             | Distribuciones WSL                        |
| `box`                | Máquinas Podman                           |
| `container`          | Containers                                |
| `alert-triangle`     | Errores recientes / warning               |
| `check-circle-2`     | Estado OK                                 |
| `x-circle`           | Estado problema                           |
| `loader-2`           | Procesando (con spin)                     |
| `circle-dot`         | Indicador de polling                      |
| `star`               | Marca "default"                           |
| `refresh-cw`         | Refrescar ahora                           |
| `folder-open`        | Selector de carpeta                       |
| `external-link`      | Abrir docs / VS Code                      |
| `chevron-right`      | Detalle expandible                        |
| `chevron-down`       | Detalle expandido                         |
| `copy`               | Copiar al portapapeles                    |
| `x`                  | Cerrar modal                              |

---

## 8. Iconos de estado — convención visual

En vez de emojis grandes (que vienen de la fuente del sistema y se ven
inconsistentes en Windows vs macOS) se usa **círculo pequeño coloreado +
icono SVG monocromático**. Ejemplo en chequeos de Diagnóstico:

```
●  Podman instalado correctamente   ← verde --success
●  WSL desactualizado               ← ámbar --warning
●  No se encontró distro default    ← rojo --danger
○  Pendiente de evaluar             ← gris --text-muted
```

El círculo (`14px`, sólido) es el indicador primario; el icono SVG
(`check`, `triangle`, `x`) es secundario y va dentro o al lado.

---

## 9. Uso responsable del color de marca

El verde institucional es **acento**, no fondo dominante. Reglas:

- **Sí**: botón primario, estado "running", check de paso completado,
  link, indicador de pestaña activa, focus ring, banda lateral de
  tarjeta "todo OK".
- **No**: fondo de header, gradientes decorativos, banda lateral de
  más del 25% de las tarjetas a la vez (el verde pierde significado).

Los estados `success/warning/danger` son tipos diferentes: usan sus
propias paletas y nunca se confunden con el brand.
