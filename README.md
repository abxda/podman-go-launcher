# Administrador de Podman

Launcher gráfico para que los alumnos del taller administren Podman + WSL
desde Windows sin tocar la línea de comandos. Hecho con
[Wails v2](https://wails.io) + Go.

- **Un solo `.exe`** (5–15 MB) sin dependencias de runtime más allá de
  WebView2 (preinstalado en Windows 10 22H2 y todo Windows 11).
- Cero Electron, cero Python, cero .NET.
- Cross-platform: Windows (prioridad 1) y Linux (prioridad 2).

## Cómo ejecutarlo

1. Descarga `podman-launcher.exe` y la carpeta `templates/`.
2. Ponlas juntas en cualquier carpeta (por ejemplo `C:\Taller`).
3. Doble clic en `podman-launcher.exe`.

Si la primera vez no abre nada y aparece un error, casi seguro te falta
WebView2. Instálalo desde
<https://developer.microsoft.com/microsoft-edge/webview2/> y vuelve a abrir.

## Qué hace cada pantalla

### Estado *(pestaña por defecto)*

Muestra, refrescándose cada 5 segundos:

- Si Podman está instalado y su versión.
- Si WSL está disponible y su versión.
- Lista de **máquinas Podman**: nombre, estado, CPUs, RAM, disco. Cada
  máquina trae botones para **Start / Stop / Restart**, **Recrear con más
  RAM** y **Borrar**.
- Lista de **containers en ejecución**: nombre, imagen, puertos. Cada
  container trae **Ver logs**, **Restart**, **Stop**, **Remove**.

Indicadores de color: verde = OK, amarillo = atención, rojo = problema.

### Diagnóstico

Botón único *Ejecutar diagnóstico* que corre estos chequeos:

| ID                  | Qué verifica                                                  | Tiene "Arreglar" |
|---------------------|----------------------------------------------------------------|------------------|
| `podman.path`       | `podman --version` responde                                   | —                |
| `wsl.version`       | `wsl --version` responde con WSL 2 (solo Windows)             | —                |
| `machine.exists`    | Hay al menos una máquina Podman                               | sí (`init`)      |
| `machine.memory`    | La máquina por default tiene ≥ 4 GB de RAM                    | sí (recreate)    |
| `machine.running`   | La máquina por default está corriendo                         | sí (`start`)     |
| `podman.info`       | `podman info` responde (la conexión está sana)                | —                |
| `image.taller`      | La imagen `localhost/taller-vibe-coding:v1` está disponible   | —                |

### Crear proyecto

Wizard de 3 pasos:

1. Elige plantilla (Desestacionalizador / RAG con documentos).
2. Elige carpeta destino y nombre de subcarpeta.
3. Confirma. El launcher descomprime el ZIP y abre VS Code apuntando a la
   carpeta. Cuando VS Code pregunte, acepta **Reopen in Container**.

## Comandos `podman` que invoca por debajo

Para auditoría / transparencia, esta es la lista completa:

| Acción de la UI                     | Comando ejecutado                                             |
|-------------------------------------|---------------------------------------------------------------|
| Polling de estado / "Refrescar"     | `podman --version`                                            |
| Polling de estado                   | `podman machine list --format=json`                           |
| Polling de estado                   | `podman ps --format=json`                                     |
| Diagnóstico                         | `podman info --format=json`                                   |
| Diagnóstico                         | `podman image exists localhost/taller-vibe-coding:v1`         |
| Botón **Start** de máquina          | `podman machine start [nombre]`                               |
| Botón **Stop** de máquina           | `podman machine stop [nombre]`                                |
| Botón **Restart** de máquina        | `stop` seguido de `start`                                     |
| Botón **Recrear con más RAM**       | `podman machine stop [nombre]`                                |
|                                     | `podman machine rm -f [nombre]`                               |
|                                     | `podman machine init --memory=<MB> --cpus=<N> [nombre]`       |
|                                     | `podman machine start [nombre]`                               |
| Botón **Borrar** de máquina         | `podman machine rm -f [nombre]`                               |
| Botón **Stop** de container         | `podman stop <id>`                                            |
| Botón **Restart** de container      | `podman restart <id>`                                         |
| Botón **Remove** de container       | `podman rm -f <id>`                                           |
| Botón **Ver logs**                  | `podman logs --tail=200 -f <id>`                              |
| Solo en Windows: detección de WSL   | `wsl.exe --status`, `wsl.exe --version`                       |

Ningún comando se invoca a través de `cmd.exe /c` ni de un shell intermedio:
todos pasan por `exec.Command` directamente, así que no hay cadena de
intérpretes que pudiera mutar argumentos.

## Cómo compilarlo

### Requisitos previos

| Herramienta | Versión mínima | Para qué                                         |
|-------------|----------------|--------------------------------------------------|
| Go          | 1.22           | compilar el backend                              |
| Wails CLI   | v2.10+         | empaquetar el binario con WebView2               |
| WebView2    | preinstalado   | runtime gráfico (en Windows 11 ya está)          |

Instala Wails una sola vez:

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@latest
```

### Build

**Windows**: doble clic en `build.bat` o desde una terminal:

```bat
build.bat
```

Salida: `build\bin\podman-launcher.exe`.

**Linux**:

```bash
./build.sh
```

Salida: `build/bin/podman-launcher`.

### Desarrollo (hot reload)

```bash
wails dev
```

Esto abre la app en una ventana nativa pero la deja conectada al runtime de
Wails para recargar el frontend al guardar.

## Cómo agregar nuevas plantillas a `templates/`

1. Mete tu `.zip` (que en su raíz contenga `.devcontainer/`, fuentes, etc.)
   en la carpeta `templates/`.
2. Edita [`projects/projects.go`](projects/projects.go) y añade una entrada
   al slice `catalog`:

   ```go
   {
       ID:          "mi-nuevo-ejercicio",
       Title:       "Mi nuevo ejercicio",
       Description: "Descripción corta para la UI.",
       ZipFile:     "mi-nuevo-ejercicio.zip",
   },
   ```

3. Recompila con `build.bat` / `build.sh`.
4. Distribuye el nuevo `.exe` y la carpeta `templates/` con todos los `.zip`
   incluidos.

## Estructura del proyecto

```
.
├── go.mod
├── main.go                Entry point + setup de Wails
├── app.go                 Struct App con métodos expuestos al frontend
├── wails.json             Configuración de Wails (sin frontend builder)
├── build.bat / build.sh   Scripts de build
├── podman/                Wrappers de comandos podman + parsers JSON
│   ├── exec.go            Helper de ejecución cross-platform
│   ├── exec_windows.go    Hide window en Windows (CREATE_NO_WINDOW)
│   ├── exec_other.go      No-op en Linux/macOS
│   ├── system.go          podman --version, podman info, wsl --status
│   ├── machine.go         list/start/stop/init/rm/recreate
│   ├── container.go       list/stop/restart/rm + streaming de logs
│   └── parse.go           Structs y parsers (resilientes a cambios de JSON)
├── diagnose/
│   └── checks.go          Lista de checks + fixes automáticos
├── projects/
│   ├── projects.go        Catálogo de plantillas, unzip seguro, lanzar code
│   ├── exec_windows.go    Hide window en Windows
│   └── exec_other.go      No-op fuera de Windows
├── templates/             Aquí van los .zip de las plantillas
│   └── README.txt
└── frontend/
    ├── index.html
    ├── style.css
    └── app.js             Llama a window.go.main.App.* (binding Wails)
```

## Lo que **no** hace este launcher (fuera de scope)

- No instala Podman ni WSL: solo detecta su ausencia y guía al usuario.
- No descarga modelos LLM ni imágenes de containers.
- No expone una terminal.
- No edita `devcontainer.json` ni archivos de proyecto.
- No administra pods, redes ni volúmenes (no es Podman Desktop).

## Tema visual

La interfaz aplica el sistema visual definido en [design/](design/) bajo los
siguientes archivos:

- [design/design-system.md](design/design-system.md) — paleta verde
  institucional INEGI (`--brand-50` a `--brand-900`), tokens semánticos
  (`--bg`, `--surface`, `--primary`, `--success`/`--warning`/`--danger`/
  `--info`), tipografía (Segoe UI Variable como objetivo), escala de
  espaciado 4/8 px, radios, sombras, movimiento, breakpoints.
- [design/components.md](design/components.md) — catálogo de componentes
  con prefijo `.c-*`: botón, badge, tarjeta, lista, stepper, modal sobre
  `<dialog>`, formularios, polling indicator, empty state, toast, tabs.
- [design/copy.md](design/copy.md) — microcopy (es-MX). Todo el texto vive
  centralizado en el objeto `STR` arriba de [frontend/app.js](frontend/app.js)
  con las mismas claves del documento.
- [design/accesibilidad.md](design/accesibilidad.md) — checklist WCAG
  2.1 AA. Implementado: foco visible con halo de marca, navegación por
  flechas en tabs, `<dialog>` para focus trap nativo, `aria-live="polite"`
  en logs y estado, `prefers-reduced-motion` respetado, `prefers-color-scheme:
  dark` con paleta dedicada.

### Dónde están los tokens

Todos los tokens viven en el bloque `:root` al inicio de
[frontend/style.css](frontend/style.css), seguido por el override
`@media (prefers-color-scheme: dark) { :root { ... } }`. Las clases de
componente comienzan en la sección **6** (`.c-tabs`) y siguen el catálogo.

### Iconos

Set: **Lucide** (`lucide.dev`, ISC license), embebido inline como SVG en
[frontend/app.js](frontend/app.js) bajo el objeto `ICONS`. El helper
`icon(name, { size })` devuelve un nodo DOM listo para insertar. Tamaño
base 16 px (línea con texto), 14 px en botones pequeños, 28 px en empty
states.

### Conflictos detectados (marcados como `// TODO design:`)

1. **Plantillas**: `copy.md` asume *Python+Jupyter* y *R+RStudio*; el
   catálogo real del taller es Desestacionalizador y RAG. Los títulos vienen
   del backend ([projects/projects.go](projects/projects.go)) como source
   of truth.
2. **Diagnóstico**: `copy.md` propone IDs estáticos
   (`diag.check.{windows,virt,wsl,distro,podman,machine,network}`) que no
   mapean 1:1 a los 7 chequeos del backend
   (`podman.path`, `wsl.version`, `machine.exists`, `machine.memory`,
   `machine.running`, `podman.info`, `image.taller`). Los títulos del
   backend traen mensajes contextuales (versión detectada, MB asignados)
   que un mapeo estático perdería; se conservan dinámicos.
3. **`.c-kv`** (lista clave/valor de las cards) aparece en el markup de
   `components.md` pero su CSS no se especifica. Lo derivé manteniendo el
   lenguaje de tokens.

## Higiene de código

Antes de cualquier release:

```bash
gofmt -l -w .
go vet ./...
```

Ambos comandos no producen salida si todo está bien.
