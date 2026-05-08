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

## Pestaña Revivir — recovery automatizado

Cuando un alumno encuentra cualquiera de estos errores el día del taller:

```
Cannot connect to Podman socket: ... dial tcp 127.0.0.1:50773: connectex: ...
podman machine list --format=json: Error: hyperv machines require admin authority
[ERROR] Falla la carga. Revisa espacio en disco y que la maquina Podman este iniciada.
```

…la causa-raíz típica es que Podman se quedó atorado usando el provider
**Hyper-V** (que requiere admin) o que la máquina simplemente no existe /
está parada después de una actualización del sistema.

La pestaña **Revivir** automatiza la recuperación con un solo botón:

| Paso | Qué hace                                                                                 |
|------|------------------------------------------------------------------------------------------|
| 1    | Escribe `provider = "wsl"` en `%APPDATA%\containers\containers.conf` (preserva otras settings). |
| 2    | Si no hay máquina, la crea con 4 GB y 4 CPUs.                                             |
| 3    | Si la máquina está parada, la arranca.                                                    |
| 4    | Si el alumno provee la ruta a un `.tar` (típicamente la imagen del taller), la carga con `podman load`. |

El log que se muestra en pantalla es **informativo por diseño**: cada paso
expone el comando exacto que se ejecutó, su exit code, stdout y stderr,
duración. Hay un botón "Copiar log completo" que mete todo en formato
plano al portapapeles para que el alumno lo pegue en Teams/WhatsApp con su
instructor.

### Cuándo usar Revivir vs. Recrear

| Síntoma                                                       | Pestaña a usar       |
|---------------------------------------------------------------|----------------------|
| "La máquina tiene poca memoria"                               | Estado → **Recrear** |
| "VS Code dice image not known" pero Podman responde           | Estado → recargar `paso3.bat` |
| "podman machine list" requiere admin / tiene Hyper-V          | **Revivir**          |
| "Cannot connect to Podman socket"                             | **Revivir**          |
| Cualquier estado raro post-actualización de Windows           | **Revivir**          |

Si no estás seguro: prueba **Revivir** primero, no es destructivo (no borra
imágenes, no borra máquinas existentes — solo crea / arranca lo que falta).

### Probarlo desde CLI sin GUI

Un agente headless o el instructor puede usar el probe equivalente:

```bash
go run ./cmd/probe-revive -tar=C:\Taller\imagenes\taller-vibe-coding.tar
```

Imprime los 4 pasos por stdout con su detalle. Útil para CI / validación
en Linux desde una tubería.

## Recrear máquina sin perder imágenes

### Conceptos básicos antes de empezar

Antes de "recrear" tu máquina Podman, conviene saber qué es cada cosa.
Mucha gente confunde **máquina**, **imagen** y **container** — son cosas
distintas y entender la diferencia evita perder trabajo.

| Concepto              | Qué es                                                                          | Quién lo crea                                       | Dónde vive                                               |
|-----------------------|---------------------------------------------------------------------------------|-----------------------------------------------------|----------------------------------------------------------|
| **Máquina Podman**    | Una mini-Linux dentro de WSL2. Es donde Podman vive. Sin ella nada funciona.    | Podman, al hacer `podman machine init`              | Una sola por equipo (`podman-machine-default`). Adentro tiene CPU y RAM asignadas. |
| **Imagen del taller** | Debian Bookworm con Python, R, fastembed, etc. preconfigurado. La "receta".     | El instructor (con `podman build`), distribuida `.tar` | **Dentro** de la máquina Podman, después de `podman load`. |
| **Container**         | Un proceso vivo de la imagen. El "horneado". VS Code lo crea.                   | VS Code al hacer "Reopen in Container"              | Dentro de la máquina Podman, mientras corre.              |

#### Analogía corta

> La **máquina Podman** es la **cocina**. La **imagen del taller** es la
> **receta + los ingredientes ya medidos**. El **container** es el **platillo
> cocinado**. Si recreas la cocina (cambias el horno por uno más grande), te
> quedas sin la receta y sin los ingredientes — se fueron con la cocina vieja.

### El problema y cómo lo evitamos

Cuando subes la memoria de la máquina con el botón **Recrear**, por debajo
ocurre `stop → rm -f → init → start`. Eso destruye la VM entera, así que
las imágenes que vivían dentro (incluida la del taller, ~1.8 GB) se pierden
y VS Code falla con `image not known` cuando intentes "Reopen in Container".

Para evitarlo, el modal de **Recrear** trae un toggle:

> ☑ **Preservar imágenes locales antes de recrear** (~1 min por GB extra)

Cuando está activado:

1. **Pre-flight de disco**: verifica que tu unidad temporal tenga `2 ×` el
   tamaño estimado libre. Si no, aborta antes de tocar la máquina.
2. **`backup_images`**: ejecuta `podman save -o <tmp>.tar <imagenes...>`
   contra la VM antigua, escribiendo el tar al filesystem **del host** (no
   adentro de la VM, que es lo que se va a borrar).
3. La secuencia normal `stop → rm → init → start` corre como siempre.
4. **`restore_images`**: ejecuta `podman load -i <tmp>.tar` contra la VM
   nueva, repoblando el image store. El tar se borra al terminar.

Heurística de qué se preserva por default: cualquier imagen cuyo nombre
**no** empiece por un registry público canónico (`docker.io/`, `quay.io/`,
`gcr.io/`, `mcr.microsoft.com/`, `ghcr.io/`, `registry.k8s.io/`). Esto cubre
imágenes locales (`localhost/...`), construidas por el alumno, y de
registries privados — que son las caras de re-obtener.

Debajo del toggle ves la lista exacta de imágenes que se van a preservar
con su tamaño individual y total estimado. Es transparencia, no decisión:
no hay checkbox por imagen.

### Si algo sale mal

Si `init` o `start` fallan después del backup, el tar **se queda en disco**
y el mensaje de error te dice exactamente cómo recuperar tus imágenes:

```
La nueva máquina no pudo arrancar. Tus imágenes están respaldadas en:

  C:\Users\<tu-usuario>\AppData\Local\Temp\podman-launcher-backup-1709234567.tar

Para restaurarlas a una máquina funcional:

  podman load -i "C:\Users\<tu-usuario>\AppData\Local\Temp\podman-launcher-backup-1709234567.tar"
```

Copia ese comando, abre PowerShell, pégalo cuando tengas una VM Podman
funcionando. Tus imágenes vuelven.

## Compilar desde cero

Esta sección detalla todo lo necesario para reproducir el `.exe` en una máquina
limpia, paso por paso, con las versiones exactas que están probadas.

### Requisitos del sistema

#### Windows (camino principal)

| Componente            | Versión mínima | Versión probada     | Para qué                              |
|-----------------------|----------------|---------------------|---------------------------------------|
| Windows               | 10 22H2        | 11 (build 26200+)   | WebView2 preinstalado                 |
| Go                    | 1.22           | **1.26.2**          | compila el backend                    |
| Wails CLI             | v2.10          | **v2.12.0**         | empaqueta el `.exe` con WebView2      |
| MinGW / gcc           | 9+             | **gcc 16.1.0 (MSYS2)** | requerido por cgo (Wails lo usa)   |
| WebView2 Runtime      | "Evergreen"    | preinstalado en Win11 | renderizado del frontend            |
| Git                   | cualquier      | 2.53                | clonar el repo                        |

#### Linux (camino secundario, Ubuntu/Debian)

| Componente                         | Versión mínima | Para qué                  |
|------------------------------------|----------------|---------------------------|
| Go                                 | 1.22           | compila el backend        |
| Wails CLI                          | v2.10          | empaqueta el binario      |
| `build-essential` + `pkg-config`   | —              | toolchain para cgo        |
| `libwebkit2gtk-4.0-dev` *(o `4.1-dev` en Ubuntu 24.04+)* | — | runtime gráfico |
| `libgtk-3-dev`                     | —              | window manager bridge     |

### Paso a paso (Windows)

#### 1. Instalar Go

```powershell
winget install --id GoLang.Go --accept-package-agreements --accept-source-agreements
```

Verificar (en una **PowerShell nueva**, para que el PATH se refresque):

```powershell
go version
# Debe imprimir: go version go1.22.x windows/amd64 (o más reciente)
```

#### 2. Instalar MinGW (gcc) — **requerido por cgo**

Wails compila con `CGO_ENABLED=1` para enlazar la WebView2. Sin gcc en PATH
verás:

```
exec: "gcc": executable file not found in %PATH%
```

Opción recomendada: **MSYS2**.

```powershell
winget install --id MSYS2.MSYS2 --accept-package-agreements --accept-source-agreements
```

Después abre **"MSYS2 MINGW64"** desde el menú de inicio y corre:

```bash
pacman -S --needed mingw-w64-x86_64-toolchain
```

(Acepta los defaults presionando Enter; bajan ~250 MB.)

Luego agrega `C:\msys64\mingw64\bin` al **PATH del sistema** (Variables de
entorno del usuario → `Path` → Editar → Nuevo). Cierra y abre PowerShell.

Verificar:

```powershell
gcc --version
# gcc.exe (Rev2, Built by MSYS2 project) 16.1.0   o equivalente
```

#### 3. Instalar Wails CLI

```powershell
go install github.com/wailsapp/wails/v2/cmd/wails@latest
```

Esto instala `wails.exe` en `%USERPROFILE%\go\bin\`. Asegúrate de tener
**`%USERPROFILE%\go\bin` en el PATH del usuario** (Go normalmente lo agrega
solo, si no, agrégalo manualmente).

Verificar:

```powershell
wails version
# v2.12.0  (o más reciente; cualquier 2.10+ funciona)
```

Wails trae auto-diagnóstico:

```powershell
wails doctor
```

Debe reportar: Go ✓, gcc ✓, WebView2 ✓, npm n/a (no usamos npm).

#### 4. WebView2 Runtime

Windows 11 lo trae preinstalado. Windows 10 22H2 también. Si `wails doctor`
reporta que falta:

> https://developer.microsoft.com/microsoft-edge/webview2/

Descarga **"Evergreen Bootstrapper"** (~2 MB) e instala.

#### 5. Clonar el repositorio

```powershell
cd C:\
git clone https://github.com/abxda/podman-go-launcher.git
cd podman-go-launcher
```

#### 6. Descargar dependencias de Go

```powershell
go mod download
go mod verify
```

Baja ~30 paquetes a `%USERPROFILE%\go\pkg\mod`. ~30 segundos la primera vez,
instantáneo después (cache).

#### 7. Compilar

```powershell
.\build.bat
```

Equivalente directo:

```powershell
wails build -platform windows/amd64 -clean -trimpath
```

Salida exitosa termina con:

```
Built 'C:\podman-go-launcher\build\bin\podman-launcher.exe' in 8.256s.
```

El `.exe` pesa **~12 MB**. La carpeta `templates/` se copia automáticamente al
lado del binario para el wizard de "Crear proyecto".

### Paso a paso (Linux Ubuntu 22.04)

```bash
# Paso 1: toolchain del sistema
sudo apt update
sudo apt install -y \
  build-essential pkg-config git \
  libwebkit2gtk-4.0-dev libgtk-3-dev

# Paso 2: Go (si no lo tienes)
sudo apt install -y golang-go   # o instala desde https://go.dev/dl/

# Paso 3: Wails CLI
go install github.com/wailsapp/wails/v2/cmd/wails@latest
export PATH="$HOME/go/bin:$PATH"   # agrégalo a ~/.bashrc / ~/.zshrc

# Paso 4: clonar y compilar
git clone https://github.com/abxda/podman-go-launcher.git
cd podman-go-launcher
./build.sh
# → build/bin/podman-launcher
```

### Verificación de salud del código

Después de cualquier cambio, antes de un commit/push:

```bash
gofmt -l .                 # vacío = OK (sin diferencias de formato)
go vet ./...               # vacío = OK (sin issues estáticos)
go run ./cmd/probe         # smoke test del backend, no requiere GUI
```

`./cmd/probe` imprime memoria del host y `wsl --status` decodificado a UTF-8 —
útil para validar el decoder UTF-16 sin abrir la app.

### Hot reload (desarrollo)

```powershell
wails dev
```

Compila y abre la app conectada al watcher de Wails. Editar `frontend/*.html`,
`*.css`, `*.js` recarga la ventana. Cambios en Go requieren matar y reabrir
`wails dev`.

### Troubleshooting

| Síntoma | Causa | Solución |
|---------|-------|----------|
| `exec: "gcc": executable file not found in %PATH%` | MinGW no instalado o no en PATH | Paso 2. Verifica con `gcc --version` desde una **PowerShell nueva** |
| `wails: command not found` (o `not recognized as cmdlet`) | `%USERPROFILE%\go\bin` no en PATH | Variables de entorno → User PATH → agregar; reabrir PowerShell |
| `open ...\wails.json: el sistema no puede encontrar el archivo` | Corriendo `wails build` desde subdirectorio | `cd` a la raíz del repo (donde vive `wails.json`) |
| `unlinkat ...\build\bin: el proceso no tiene acceso al archivo` | Defender o una instancia del `.exe` lo bloquea | Cierra cualquier `podman-launcher.exe` corriendo; reintenta sin `-clean` |
| `Warning: go.mod is using Wails 'X' but the CLI is 'Y'` | Versión del módulo distinta a la del CLI | `go get github.com/wailsapp/wails/v2@vY.Y.Y` y `go mod tidy` |
| El `.exe` abre pero la ventana se queda en blanco | Falta WebView2 Runtime | Instala el "Evergreen Bootstrapper" de Microsoft |
| Acentos rotos en la UI mostrando salida de `wsl` (`Distribuci�n`) | El binario no incluye el decoder UTF-16 | Verifica que [`podman/encoding.go`](podman/encoding.go) está presente y recompila |
| `Not found: time.Time` durante `wails build` | Generador TS de Wails no mapea `time.Time` | Benigno. El campo se serializa como string ISO en JSON; el frontend lo consume sin tipar |
| `pacman: command not found` después de instalar MSYS2 | Estás en CMD/PowerShell, no en MSYS2 MINGW64 | Abre la consola "MSYS2 MINGW64" desde el menú de inicio para `pacman` |
| Linux: `pkg-config: webkit2gtk-4.0 not found` (Ubuntu 24.04+) | El paquete cambió a `webkit2gtk-4.1` | `sudo apt install libwebkit2gtk-4.1-dev` y recompila |
| `go: go.mod requires go >= 1.22` | Tu Go es < 1.22 | Actualiza desde https://go.dev/dl/ |

### Versiones congeladas (probadas en CI manual)

Este repo se compila limpio con esta combinación específica:

```
Windows 11 Enterprise build 26200
go 1.26.2 windows/amd64
wails CLI 2.12.0
gcc 16.1.0 (MSYS2 mingw-w64-x86_64-toolchain)
WebView2 Runtime: Evergreen (preinstalado)
```

Resultado: `build/bin/podman-launcher.exe` de ~12 MB en ~5 s tras la primera
compilación (con módulos cacheados). La primera build (con descarga de deps)
toma ~30 s.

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
