package podman

import (
	"fmt"
	"runtime"
	"strings"
)

// Version invoca `podman --version` y devuelve la cadena.
func Version() (string, error) {
	out, err := runWithOutput("podman", "--version")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

// Info invoca `podman info --format=json`.
func Info() (string, error) {
	return runWithOutput("podman", "info", "--format=json")
}

// ImageExists devuelve true si la imagen existe localmente.
func ImageExists(reference string) bool {
	_, err := runWithOutput("podman", "image", "exists", reference)
	// `podman image exists` devuelve código 0 si existe, 1 si no.
	return err == nil
}

// WSLDistro describe una distribución WSL listada por `wsl -l -v`.
type WSLDistro struct {
	Name    string `json:"name"`
	State   string `json:"state"`
	Version string `json:"version"`
	Default bool   `json:"default"`
}

// WSLInfo agrupa lo que mostramos en el panel.
type WSLInfo struct {
	Available      bool        `json:"available"`
	Version        string      `json:"version"`        // primera línea de `wsl --version`
	StatusOutput   string      `json:"statusOutput"`   // `wsl --status` decodificado
	DefaultDistro  string      `json:"defaultDistro"`  // sacado de --status o de -l -v
	DefaultVersion string      `json:"defaultVersion"` // versión WSL por default ("1" o "2")
	Distros        []WSLDistro `json:"distros"`
	Error          string      `json:"error"`
}

// runWSL ejecuta wsl.exe y decodifica la salida (UTF-16 LE → UTF-8).
// En Linux devuelve error, esta llamada solo aplica en Windows.
func runWSL(args ...string) (string, error) {
	if runtime.GOOS != "windows" {
		return "", errNotApplicable
	}
	res := run("wsl.exe", args...)
	stdout := decodeWSLOutput([]byte(res.Stdout))
	if !res.Success {
		stderr := decodeWSLOutput([]byte(res.Stderr))
		msg := strings.TrimSpace(stderr)
		if msg == "" {
			msg = strings.TrimSpace(stdout)
		}
		if msg == "" {
			msg = res.Error
		}
		return stdout, fmt.Errorf("%s: %s", res.Command, msg)
	}
	return stdout, nil
}

// WSLStatus devuelve la salida de `wsl --status` ya decodificada.
func WSLStatus() (string, error) {
	if runtime.GOOS != "windows" {
		return "", errNotApplicable
	}
	out, err := runWSL("--status")
	if err != nil {
		// `wsl --status` antes de Windows 11 22H2 podía no existir.
		if alt, err2 := runWSL("-l", "-v"); err2 == nil {
			return strings.TrimSpace(alt), nil
		}
		return "", err
	}
	return strings.TrimSpace(out), nil
}

// WSLVersion devuelve la salida de `wsl --version` ya decodificada.
func WSLVersion() (string, error) {
	return runWSL("--version")
}

// ListWSLDistros parsea `wsl -l -v`.
func ListWSLDistros() ([]WSLDistro, error) {
	out, err := runWSL("-l", "-v")
	if err != nil {
		return nil, err
	}
	return parseWSLList(out), nil
}

// GatherWSLInfo recolecta todo lo que el frontend necesita en una llamada.
// Está diseñado para no fallar con error: cualquier problema queda en el
// campo Error del struct para que la UI siga renderizando el resto.
func GatherWSLInfo() WSLInfo {
	info := WSLInfo{}
	if runtime.GOOS != "windows" {
		info.Error = "WSL no aplica fuera de Windows"
		return info
	}

	if v, err := WSLVersion(); err == nil {
		info.Available = true
		info.Version = firstNonEmptyLine(v)
	} else {
		info.Available = false
		info.Error = err.Error()
		// Aún así intentamos obtener distros: en algunos hosts `wsl --version`
		// existe pero `wsl -l -v` también, y conviene mostrar la lista.
	}

	if status, err := runWSL("--status"); err == nil {
		info.StatusOutput = strings.TrimSpace(status)
		info.DefaultDistro, info.DefaultVersion = parseWSLStatus(status)
	}

	if distros, err := ListWSLDistros(); err == nil {
		info.Distros = distros
		// Si no obtuvimos default desde --status, lo deducimos de la lista.
		if info.DefaultDistro == "" {
			for _, d := range distros {
				if d.Default {
					info.DefaultDistro = d.Name
					info.DefaultVersion = d.Version
					break
				}
			}
		}
	}
	return info
}

// parseWSLStatus extrae el nombre de la distro default y la versión por
// default de la salida de `wsl --status`. Tolera localización (es-MX, en-US).
func parseWSLStatus(s string) (defaultDistro, defaultVersion string) {
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		// Buscamos patrones tipo "X: valor" sin asumir el lado izquierdo.
		idx := strings.Index(line, ":")
		if idx <= 0 || idx == len(line)-1 {
			continue
		}
		key := strings.ToLower(line[:idx])
		value := strings.TrimSpace(line[idx+1:])
		// es-MX: "Distribución predeterminada", "Versión predeterminada"
		// en-US: "Default Distribution", "Default Version"
		if defaultDistro == "" && (strings.Contains(key, "distribu") || strings.Contains(key, "default distribution")) {
			defaultDistro = value
		}
		if defaultVersion == "" && (strings.Contains(key, "versi") || strings.Contains(key, "default version")) {
			// Algunas localizaciones meten la palabra "Default" en ambas líneas.
			// Tomamos solo si parece un dígito.
			if len(value) > 0 && value[0] >= '0' && value[0] <= '9' {
				defaultVersion = value
			}
		}
	}
	return
}

// parseWSLList parsea la salida tabular de `wsl -l -v`. Header esperado:
//
//	  NAME                       STATE           VERSION
//	* podman-machine-default     Stopped         2
func parseWSLList(s string) []WSLDistro {
	var out []WSLDistro
	for i, line := range strings.Split(s, "\n") {
		line = strings.TrimRight(line, "\r")
		if i == 0 || strings.TrimSpace(line) == "" {
			continue
		}
		// Si la primera columna trae '*', es la default. La separamos.
		isDefault := false
		if len(line) > 0 && line[0] == '*' {
			isDefault = true
			line = " " + line[1:]
		}
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		// `wsl -l -v` puede emitir cabeceras localizadas. Si el primer campo es
		// "NAME" / "NOMBRE" lo saltamos por si nos llegó con BOM corrupto y se
		// nos coló como "fila".
		upper := strings.ToUpper(fields[0])
		if upper == "NAME" || upper == "NOMBRE" {
			continue
		}
		out = append(out, WSLDistro{
			Name:    fields[0],
			State:   fields[1],
			Version: fields[2],
			Default: isDefault,
		})
	}
	return out
}

func firstNonEmptyLine(s string) string {
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(strings.TrimRight(line, "\r"))
		if line != "" {
			return line
		}
	}
	return ""
}

type errString string

func (e errString) Error() string { return string(e) }

const errNotApplicable = errString("no aplica en esta plataforma")
