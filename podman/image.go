package podman

import (
	"encoding/json"
	"fmt"
	"strings"
)

// ImageRef es la representación serializable de una imagen local que se
// muestra al frontend.
type ImageRef struct {
	ID         string `json:"id"`         // sha256:abc...
	FullName   string `json:"fullName"`   // referencia completa: localhost/foo:v1
	Repository string `json:"repository"` // localhost/foo
	Tag        string `json:"tag"`        // v1
	SizeBytes  int64  `json:"sizeBytes"`
	SizeMB     int    `json:"sizeMB"`
}

// rawImage absorbe el JSON de `podman images --format=json`. Ignora campos
// que no usamos.
type rawImage struct {
	ID    string   `json:"Id"`
	Names []string `json:"Names"` // ["localhost/foo:v1", "localhost/foo:latest"]
	Size  int64    `json:"Size"`  // en bytes
}

// ListImages ejecuta `podman images --format=json` y devuelve una entrada por
// cada (repo, tag) único. Las imágenes "dangling" (sin nombre) se descartan
// porque no se pueden referir por nombre en `podman save`.
func ListImages() ([]ImageRef, error) {
	out, err := runWithOutput("podman", "images", "--format=json")
	if err != nil {
		return nil, err
	}
	jsonText := strings.TrimSpace(out)
	if jsonText == "" || jsonText == "null" {
		return []ImageRef{}, nil
	}

	var raw []rawImage
	if err := json.Unmarshal([]byte(jsonText), &raw); err != nil {
		return nil, fmt.Errorf("json de images inválido: %w", err)
	}

	images := make([]ImageRef, 0, len(raw))
	for _, r := range raw {
		for _, name := range r.Names {
			repo, tag := splitRef(name)
			images = append(images, ImageRef{
				ID:         r.ID,
				FullName:   name,
				Repository: repo,
				Tag:        tag,
				SizeBytes:  r.Size,
				SizeMB:     int(r.Size / (1024 * 1024)),
			})
		}
	}
	return images, nil
}

// splitRef parte "localhost/foo:v1" en ("localhost/foo", "v1"). Si la entrada
// trae un digest "@sha256:..." en vez de tag, lo regresa como tag.
func splitRef(ref string) (repository, tag string) {
	// El digest usa '@', el tag usa ':'. Buscamos el último ':' que no esté
	// dentro de un puerto del registry (el registry puede traer ':5000').
	if at := strings.LastIndex(ref, "@"); at > 0 {
		return ref[:at], ref[at+1:]
	}
	// Para evitar confundir 'localhost:5000/foo' con un tag ':5000', solo
	// consideramos ':' después del último '/'.
	slash := strings.LastIndex(ref, "/")
	colonSearchFrom := 0
	if slash > 0 {
		colonSearchFrom = slash
	}
	if colon := strings.Index(ref[colonSearchFrom:], ":"); colon >= 0 {
		idx := colonSearchFrom + colon
		return ref[:idx], ref[idx+1:]
	}
	return ref, "latest"
}

// publicRegistries son las nubes públicas cuyas imágenes se asumen
// re-descargables. Las imágenes ahí NO se preservan por default.
var publicRegistries = []string{
	"docker.io/",
	"quay.io/",
	"gcr.io/",
	"mcr.microsoft.com/",
	"ghcr.io/",
	"registry.k8s.io/",
}

// ShouldPreserveByDefault decide, por heurística, si una imagen debería
// quedar marcada por default en el toggle "Preservar imágenes locales".
// Conservadora: preserva todo lo que no sea de un registry público canónico,
// asumiendo que lo demás (locales, registries privados, builds locales) es
// caro de re-obtener.
func ShouldPreserveByDefault(fullName string) bool {
	for _, prefix := range publicRegistries {
		if strings.HasPrefix(fullName, prefix) {
			return false
		}
	}
	return true
}

// FilterByDefaultPreserve devuelve solo las imágenes que la heurística
// recomienda preservar.
func FilterByDefaultPreserve(images []ImageRef) []ImageRef {
	out := make([]ImageRef, 0, len(images))
	for _, img := range images {
		if ShouldPreserveByDefault(img.FullName) {
			out = append(out, img)
		}
	}
	return out
}
