// Package projects implementa el wizard de creación de proyectos del taller.
// La fuente de plantillas son archivos .zip dentro de la carpeta `templates/`
// junto al ejecutable.
package projects

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Template describe una plantilla disponible para el wizard.
type Template struct {
	ID          string `json:"id"`          // identificador estable, p.ej. "desestacionalizador"
	Title       string `json:"title"`       // nombre amigable mostrado en UI
	Description string `json:"description"` // descripción corta
	ZipFile     string `json:"zipFile"`     // nombre del .zip dentro de templates/
	Available   bool   `json:"available"`   // true si el zip existe en disco
}

// catálogo fijo: lo que el frontend ofrece como opciones.
var catalog = []Template{
	{
		ID:          "desestacionalizador",
		Title:       "Proyecto desestacionalizador",
		Description: "Ejercicio 1 del taller: serie temporal con desestacionalización.",
		ZipFile:     "desestacionalizador.zip",
	},
	{
		ID:          "rag",
		Title:       "Proyecto RAG con documentos",
		Description: "Ejercicio 2 del taller: pipeline RAG con LLM local.",
		ZipFile:     "taller_rag_plantilla.zip",
	},
}

// Available devuelve el catálogo, marcando si el .zip está presente en disco.
func Available() []Template {
	dir := templatesDir()
	out := make([]Template, len(catalog))
	for i, t := range catalog {
		t.Available = fileExists(filepath.Join(dir, t.ZipFile))
		out[i] = t
	}
	return out
}

// CreateResult es el retorno del wizard.
type CreateResult struct {
	Success      bool   `json:"success"`
	ProjectPath  string `json:"projectPath"`
	Message      string `json:"message"`
	VSCodeOpened bool   `json:"vscodeOpened"`
	VSCodeError  string `json:"vscodeError"`
}

// Create extrae el zip de la plantilla en destDir/<projectName> y lanza VS Code.
//
// - templateID: id de la plantilla (catálogo).
// - destDir:    carpeta padre donde se creará la subcarpeta del proyecto.
// - projectName: nombre de la subcarpeta (si está vacío, usa el id de plantilla).
func Create(templateID, destDir, projectName string) CreateResult {
	tpl, ok := findTemplate(templateID)
	if !ok {
		return CreateResult{Message: fmt.Sprintf("plantilla desconocida: %q", templateID)}
	}

	zipPath := filepath.Join(templatesDir(), tpl.ZipFile)
	if !fileExists(zipPath) {
		return CreateResult{
			Message: fmt.Sprintf("falta el archivo %s en la carpeta templates/ junto al ejecutable.", tpl.ZipFile),
		}
	}

	if destDir == "" {
		return CreateResult{Message: "no elegiste carpeta destino."}
	}
	cleanName := sanitizeName(projectName)
	if cleanName == "" {
		cleanName = tpl.ID
	}

	target := filepath.Join(destDir, cleanName)
	if fileExists(target) {
		return CreateResult{
			Message: fmt.Sprintf("ya existe %s. Elige otro nombre o borra esa carpeta.", target),
		}
	}

	if err := os.MkdirAll(target, 0o755); err != nil {
		return CreateResult{Message: "no se pudo crear la carpeta destino: " + err.Error()}
	}

	if err := unzipInto(zipPath, target); err != nil {
		// limpieza mejor-esfuerzo: si la extracción falla, borramos la carpeta
		// vacía/parcial para no dejar basura.
		_ = os.RemoveAll(target)
		return CreateResult{Message: "fallo al descomprimir la plantilla: " + err.Error()}
	}

	res := CreateResult{
		Success:     true,
		ProjectPath: target,
		Message:     "Plantilla extraída en " + target,
	}

	if err := launchVSCode(target); err != nil {
		res.VSCodeError = err.Error()
	} else {
		res.VSCodeOpened = true
	}
	return res
}

// templatesDir resuelve la ruta `templates/` junto al ejecutable. Si la app
// se está ejecutando con `wails dev` (binario en una temp), usamos cwd como
// fallback, lo cual es útil en desarrollo.
func templatesDir() string {
	exe, err := os.Executable()
	if err == nil {
		dir := filepath.Join(filepath.Dir(exe), "templates")
		if dirExists(dir) {
			return dir
		}
	}
	// fallback: cwd/templates
	if cwd, err := os.Getwd(); err == nil {
		dir := filepath.Join(cwd, "templates")
		if dirExists(dir) {
			return dir
		}
	}
	// último recurso: devolvemos el path al lado del ejecutable, aunque no
	// exista, para que el mensaje de error apunte a la ubicación correcta.
	exe, _ = os.Executable()
	return filepath.Join(filepath.Dir(exe), "templates")
}

func findTemplate(id string) (Template, bool) {
	for _, t := range catalog {
		if t.ID == id {
			return t, true
		}
	}
	return Template{}, false
}

func sanitizeName(s string) string {
	s = strings.TrimSpace(s)
	// reemplazamos separadores y caracteres reservados de Windows.
	repl := func(r rune) rune {
		switch r {
		case '/', '\\', ':', '*', '?', '"', '<', '>', '|':
			return '-'
		}
		if r < 0x20 {
			return '-'
		}
		return r
	}
	return strings.Map(repl, s)
}

func fileExists(p string) bool {
	info, err := os.Stat(p)
	return err == nil && !info.IsDir()
}

func dirExists(p string) bool {
	info, err := os.Stat(p)
	return err == nil && info.IsDir()
}

// unzipInto extrae todo el contenido de zipPath dentro de targetDir.
// Protegido contra zip-slip (rutas con `..`).
func unzipInto(zipPath, targetDir string) error {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer r.Close()

	cleanTarget, err := filepath.Abs(targetDir)
	if err != nil {
		return err
	}

	for _, f := range r.File {
		if err := extractZipEntry(f, cleanTarget); err != nil {
			return err
		}
	}
	return nil
}

func extractZipEntry(f *zip.File, targetDir string) error {
	cleanedName := filepath.Clean(f.Name)
	if cleanedName == "." {
		return nil
	}
	if strings.HasPrefix(cleanedName, "..") || strings.Contains(cleanedName, string(os.PathSeparator)+"..") {
		return fmt.Errorf("entrada del zip con ruta sospechosa: %q", f.Name)
	}

	dst := filepath.Join(targetDir, cleanedName)
	relCheck, err := filepath.Rel(targetDir, dst)
	if err != nil || strings.HasPrefix(relCheck, "..") {
		return fmt.Errorf("entrada del zip fuera del destino: %q", f.Name)
	}

	if f.FileInfo().IsDir() {
		return os.MkdirAll(dst, f.Mode()|0o755)
	}

	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}

	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode()|0o644)
	if err != nil {
		return err
	}
	defer out.Close()

	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()

	_, err = io.Copy(out, rc)
	return err
}

// launchVSCode invoca `code <path>`. Devuelve error si no encuentra el binario
// o si el lanzamiento falló.
func launchVSCode(path string) error {
	bin, err := exec.LookPath(codeBinaryName())
	if err != nil {
		return fmt.Errorf("no se encontró VS Code en el PATH (%s)", codeBinaryName())
	}
	cmd := exec.Command(bin, path)
	hideWindow(cmd)
	if err := cmd.Start(); err != nil {
		return err
	}
	// VS Code arranca y se desentiende; no esperamos a Wait.
	return nil
}

func codeBinaryName() string {
	// En Windows `code` es un .cmd; exec.LookPath usa PATHEXT y lo encuentra
	// automáticamente. En Linux es un binario o symlink simple.
	return "code"
}
