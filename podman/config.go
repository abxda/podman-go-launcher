package podman

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// ProviderConfig describe la configuración de provider de Podman.
type ProviderConfig struct {
	Provider   string `json:"provider"`   // "wsl", "hyperv", "qemu", "applehv" o ""
	ConfigPath string `json:"configPath"` // ruta absoluta del containers.conf
	Exists     bool   `json:"exists"`     // true si el archivo existe en disco
}

// ContainersConfPath devuelve la ruta del containers.conf por usuario,
// usando la convención moderna en cada plataforma.
func ContainersConfPath() string {
	if runtime.GOOS == "windows" {
		// Podman 5.x en Windows lee de %APPDATA%\containers\containers.conf.
		return filepath.Join(os.Getenv("APPDATA"), "containers", "containers.conf")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".config", "containers", "containers.conf")
	}
	return filepath.Join(home, ".config", "containers", "containers.conf")
}

// DetectProvider lee el containers.conf y extrae el valor de [machine] provider.
// Si el archivo no existe o no declara provider, devuelve cadena vacía.
func DetectProvider() (ProviderConfig, error) {
	path := ContainersConfPath()
	cfg := ProviderConfig{ConfigPath: path}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return cfg, err
	}
	cfg.Exists = true

	// Mini-parser TOML acotado: solo sabe de secciones [name] y de
	// líneas tipo "key = valor". No depende de un parser TOML completo.
	inMachine := false
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimRight(line, "\r")
		stripped := strings.TrimSpace(line)
		if stripped == "" || strings.HasPrefix(stripped, "#") {
			continue
		}
		if strings.HasPrefix(stripped, "[") && strings.HasSuffix(stripped, "]") {
			inMachine = stripped == "[machine]"
			continue
		}
		if !inMachine {
			continue
		}
		// busca "provider"
		if eq := strings.Index(stripped, "="); eq > 0 {
			key := strings.TrimSpace(stripped[:eq])
			if key != "provider" {
				continue
			}
			val := strings.TrimSpace(stripped[eq+1:])
			val = strings.Trim(val, `"'`)
			cfg.Provider = val
			break
		}
	}
	return cfg, nil
}

// ForceWSLProvider escribe (o sobreescribe) la entrada [machine] / provider
// en containers.conf para forzar el uso del provider WSL en Windows. Resto
// del archivo (otras secciones / settings) se preserva intacto.
//
// Devuelve la ruta donde se escribió y la configuración resultante.
func ForceWSLProvider() (ProviderConfig, error) {
	path := ContainersConfPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return ProviderConfig{ConfigPath: path}, err
	}

	existing, _ := os.ReadFile(path)
	merged := mergeProviderWSL(string(existing))

	if err := os.WriteFile(path, []byte(merged), 0o644); err != nil {
		return ProviderConfig{ConfigPath: path}, err
	}
	return ProviderConfig{Provider: "wsl", ConfigPath: path, Exists: true}, nil
}

// mergeProviderWSL inserta o reemplaza la línea `provider = "wsl"` dentro
// de la sección [machine] del contenido dado, preservando el resto. Si no
// hay sección [machine], la añade al final.
func mergeProviderWSL(existing string) string {
	const wslLine = `provider = "wsl"`
	const machineSec = "[machine]"

	if existing == "" {
		return "# Generado por Podman-Go (pestaña Revivir)\n" +
			machineSec + "\n" + wslLine + "\n"
	}

	lines := strings.Split(existing, "\n")
	out := make([]string, 0, len(lines)+2)
	inMachine := false
	machineSeen := false
	providerWritten := false

	flushMachineProviderIfNeeded := func() {
		if inMachine && !providerWritten {
			out = append(out, wslLine)
			providerWritten = true
		}
	}

	for _, line := range lines {
		stripped := strings.TrimSpace(strings.TrimRight(line, "\r"))

		// ¿inicio de otra sección? cerramos la actual.
		if strings.HasPrefix(stripped, "[") && strings.HasSuffix(stripped, "]") {
			flushMachineProviderIfNeeded()
			inMachine = stripped == machineSec
			if inMachine {
				machineSeen = true
			}
			out = append(out, line)
			continue
		}

		// dentro de [machine], dropear cualquier provider existente.
		if inMachine && strings.HasPrefix(stripped, "provider") &&
			strings.Contains(stripped, "=") {
			out = append(out, wslLine)
			providerWritten = true
			continue
		}

		out = append(out, line)
	}
	// fin de archivo estando aún en [machine] sin haber escrito provider.
	flushMachineProviderIfNeeded()

	if !machineSeen {
		// añadimos la sección al final.
		if len(out) > 0 && strings.TrimSpace(out[len(out)-1]) != "" {
			out = append(out, "")
		}
		out = append(out, machineSec, wslLine)
	}
	result := strings.Join(out, "\n")
	if !strings.HasSuffix(result, "\n") {
		result += "\n"
	}
	return result
}
