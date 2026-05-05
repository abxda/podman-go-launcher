# Microcopy — Podman-Go Launcher (es-MX)

> Tono: profesional, claro, cálido. Sin muletillas (`¡Ups!`, `¡Listo!`),
> sin signos de admiración salvo en confirmaciones realmente positivas.
> Uso de tú implícito (segunda persona), instrucciones directas.

---

## 1. Chrome de la app

| Clave             | Texto                                    |
|-------------------|------------------------------------------|
| `app.title`       | Podman-Go                                |
| `app.subtitle`    | Taller INEGI · Contenedores con Podman   |
| `app.version`     | Versión 1.0.0                            |
| `app.docs`        | Documentación del taller                 |
| `tab.estado`      | Estado                                   |
| `tab.crear`       | Crear proyecto                           |
| `tab.diagnostico` | Diagnóstico                              |

---

## 2. Pestaña Estado

### Encabezado

| Clave                      | Texto                                                |
|----------------------------|------------------------------------------------------|
| `estado.title`             | Estado del entorno                                   |
| `estado.subtitle`          | Se actualiza automáticamente cada 5 segundos.        |
| `estado.refresh`           | Refrescar ahora                                      |
| `estado.polling.active`    | Sincronizando                                        |
| `estado.polling.idle`      | Sincronizado hace {n} s                              |

### Tarjetas

| Clave                          | Texto                                            |
|--------------------------------|--------------------------------------------------|
| `card.host.title`              | Equipo                                           |
| `card.host.ram`                | Memoria RAM                                      |
| `card.host.platform`           | Sistema operativo                                |
| `card.podman.title`            | Podman                                           |
| `card.podman.installed`        | Instalado                                        |
| `card.podman.notInstalled`     | No detectado                                     |
| `card.podman.version`          | Versión                                          |
| `card.wsl.title`               | WSL                                              |
| `card.wsl.distroDefault`       | Distribución predeterminada                      |
| `card.distros.title`           | Distribuciones WSL                               |
| `card.distros.podmanCreated`   | Creada por Podman                                |
| `card.distros.default`         | Predeterminada                                   |
| `card.machines.title`          | Máquinas Podman                                  |
| `card.machines.lowMemory`      | Memoria baja                                     |
| `card.machines.cpus`           | CPUs                                             |
| `card.machines.memory`         | Memoria                                          |
| `card.machines.disk`           | Disco                                            |
| `card.machines.action.start`   | Iniciar                                          |
| `card.machines.action.stop`    | Detener                                          |
| `card.machines.action.recreate`| Recrear                                          |
| `card.machines.action.delete`  | Eliminar                                         |
| `card.containers.title`        | Containers en ejecución                          |
| `card.containers.image`        | Imagen                                           |
| `card.containers.ports`        | Puertos                                          |
| `card.containers.action.logs`  | Ver logs                                         |
| `card.containers.action.stop`  | Detener                                          |
| `card.errors.title`            | Eventos recientes                                |
| `card.errors.empty`            | Sin eventos en los últimos 5 minutos.            |

### Estados vacíos

| Clave                            | Texto                                                                |
|----------------------------------|----------------------------------------------------------------------|
| `empty.machines.title`           | Aún no hay máquinas de Podman                                        |
| `empty.machines.body`            | Crea una máquina para empezar a ejecutar containers.                 |
| `empty.machines.cta`             | Crear máquina predeterminada                                         |
| `empty.containers.title`         | Ningún container en ejecución                                        |
| `empty.containers.body`          | Cuando ejecutes un container, aparecerá aquí.                        |
| `empty.distros.title`            | No se detectaron distribuciones WSL                                  |
| `empty.distros.body`             | Instala una distribución desde la Microsoft Store o desde la pestaña Diagnóstico. |

### Estados de badges

| Clave              | Texto       |
|--------------------|-------------|
| `badge.running`    | En ejecución|
| `badge.stopped`    | Detenida    |
| `badge.starting`   | Iniciando   |
| `badge.stopping`   | Deteniendo  |
| `badge.error`      | Con errores |
| `badge.default`    | Predeterminada |
| `badge.lowMem`     | Memoria baja|

---

## 3. Pestaña Crear proyecto

| Clave                          | Texto                                                              |
|--------------------------------|--------------------------------------------------------------------|
| `crear.title`                  | Crear proyecto del taller                                          |
| `crear.subtitle`               | Genera una carpeta con la plantilla seleccionada y ábrela en VS Code. |
| `wizard.step1.title`           | 1. Plantilla                                                       |
| `wizard.step2.title`           | 2. Ubicación                                                       |
| `wizard.step3.title`           | 3. Resumen                                                         |
| `wizard.next`                  | Continuar                                                          |
| `wizard.back`                  | Atrás                                                              |
| `wizard.cancel`                | Cancelar                                                           |
| `wizard.finish`                | Crear y abrir en VS Code                                           |

### Paso 1 — plantillas

| Clave                          | Texto                                                              |
|--------------------------------|--------------------------------------------------------------------|
| `tpl.python.title`             | Python + Jupyter                                                   |
| `tpl.python.body`              | Notebook con pandas, numpy y matplotlib preinstalados.             |
| `tpl.python.size`              | Plantilla disponible · 84 MB                                       |
| `tpl.r.title`                  | R + RStudio Server                                                 |
| `tpl.r.body`                   | RStudio en el navegador, con tidyverse y ggplot2.                  |
| `tpl.r.size`                   | Plantilla disponible · 142 MB                                      |
| `tpl.unavailable`              | Plantilla no encontrada en el servidor del taller.                 |

### Paso 2 — ubicación

| Clave                          | Texto                                                              |
|--------------------------------|--------------------------------------------------------------------|
| `form.name.label`              | Nombre del proyecto                                                |
| `form.name.placeholder`        | mi-analisis-encuesta                                               |
| `form.name.hint`               | Solo letras, números, guión y guión bajo.                          |
| `form.name.error.invalid`      | Usa solo letras (a-z), números, guiones (-) y guiones bajos (_).   |
| `form.name.error.required`     | Escribe un nombre para el proyecto.                                |
| `form.name.error.exists`       | Ya existe una carpeta con ese nombre en la ubicación elegida.      |
| `form.folder.label`            | Carpeta destino                                                    |
| `form.folder.browse`           | Examinar...                                                        |
| `form.preview.label`           | Se creará en                                                       |

### Paso 3 — resumen

| Clave                          | Texto                                                              |
|--------------------------------|--------------------------------------------------------------------|
| `summary.template`             | Plantilla seleccionada                                             |
| `summary.location`             | Ubicación final                                                    |
| `summary.next`                 | Al continuar se descomprimirá la plantilla y se abrirá VS Code en la nueva carpeta. |

---

## 4. Pestaña Diagnóstico

| Clave                          | Texto                                                              |
|--------------------------------|--------------------------------------------------------------------|
| `diag.title`                   | Diagnóstico del entorno                                            |
| `diag.subtitle`                | Verificación automática de los componentes necesarios para el taller. |
| `diag.run`                     | Ejecutar de nuevo                                                  |
| `diag.summary.allOk`           | Todo en orden                                                      |
| `diag.summary.someIssues`      | {ok} correctos · {warn} advertencias · {err} problemas             |
| `diag.fix`                     | Arreglar                                                           |
| `diag.details`                 | Ver detalle                                                        |
| `diag.collapse`                | Ocultar detalle                                                    |

### Chequeos (títulos)

1. `diag.check.windows` — Versión de Windows compatible
2. `diag.check.virt` — Virtualización habilitada en BIOS
3. `diag.check.wsl` — WSL2 instalado y actualizado
4. `diag.check.distro` — Distribución Linux disponible
5. `diag.check.podman` — Podman instalado
6. `diag.check.machine` — Máquina Podman lista
7. `diag.check.network` — Conexión a registros de imágenes

### Mensajes (ejemplos)

| Estado    | Mensaje                                                                  |
|-----------|--------------------------------------------------------------------------|
| OK        | Windows 11 versión 23H2 detectada.                                       |
| Advertencia| WSL está instalado pero el kernel necesita actualizarse.                |
| Problema  | No se encontró Podman. Necesitas instalarlo para continuar.              |

---

## 5. Modales

### Confirmación destructiva

| Clave                          | Texto                                                              |
|--------------------------------|--------------------------------------------------------------------|
| `modal.delete.title`           | ¿Eliminar la máquina "{nombre}"?                                   |
| `modal.delete.body`            | Esta acción detendrá la máquina y borrará todos los containers e imágenes que viven en ella. No se puede deshacer. |
| `modal.delete.confirm`         | Eliminar máquina                                                   |
| `modal.delete.cancel`          | Cancelar                                                           |

### Recrear máquina (log en vivo)

| Clave                          | Texto                                                              |
|--------------------------------|--------------------------------------------------------------------|
| `modal.recreate.title`         | Recreando "{nombre}"                                               |
| `modal.recreate.step.stop`     | Deteniendo máquina actual                                          |
| `modal.recreate.step.rm`       | Eliminando configuración previa                                    |
| `modal.recreate.step.init`     | Inicializando nueva máquina                                        |
| `modal.recreate.step.start`    | Iniciando máquina                                                  |
| `modal.recreate.success`       | Máquina recreada correctamente.                                    |
| `modal.recreate.close`         | Cerrar                                                             |

### Logs de container

| Clave                          | Texto                                                              |
|--------------------------------|--------------------------------------------------------------------|
| `modal.logs.title`             | Logs · {container}                                                 |
| `modal.logs.pause`             | Pausar                                                             |
| `modal.logs.resume`            | Reanudar                                                           |
| `modal.logs.clear`             | Limpiar pantalla                                                   |
| `modal.logs.close`             | Cerrar                                                             |
| `modal.logs.streaming`         | Transmitiendo en vivo                                              |
| `modal.logs.paused`            | Pausado                                                            |

### Modal de error

| Clave                          | Texto                                                              |
|--------------------------------|--------------------------------------------------------------------|
| `modal.error.title`            | El comando no se completó                                          |
| `modal.error.command`          | Comando ejecutado                                                  |
| `modal.error.exitCode`         | Código de salida                                                   |
| `modal.error.stdout`           | Salida estándar                                                    |
| `modal.error.stderr`           | Salida de error                                                    |
| `modal.error.copy`             | Copiar diagnóstico                                                 |
| `modal.error.copied`           | Copiado al portapapeles                                            |
| `modal.error.close`            | Cerrar                                                             |

---

## 6. Toasts y banners

| Clave                          | Texto                                                              |
|--------------------------------|--------------------------------------------------------------------|
| `toast.action.success`         | Acción completada.                                                 |
| `toast.copied`                 | Copiado al portapapeles.                                           |
| `toast.network.error`          | No se pudo conectar. Revisa tu red y vuelve a intentarlo.          |
| `toast.refresh.ok`             | Datos actualizados.                                                |
| `banner.update.available`      | Hay una nueva versión del launcher disponible.                     |
| `banner.update.cta`            | Descargar                                                          |

---

## 7. Reglas de redacción

1. **Verbos en infinitivo para acciones**: "Crear máquina", "Eliminar",
   no "Crea" ni "Eliminado".
2. **Estados en presente**: "En ejecución", "Detenida".
3. **Sin punto final** en botones, badges, labels.
4. **Con punto final** en frases completas (mensajes vacíos, errores).
5. Nunca usar "click" — usar "selecciona", "elige", "abre".
6. Errores en tono **descriptivo**, no acusatorio: "No se encontró
   Podman" en vez de "Tienes que instalar Podman".
7. Plantillas, distros y máquinas se nombran entre comillas curvas
   ("podman-default") en cuerpo, sin comillas en titles.
