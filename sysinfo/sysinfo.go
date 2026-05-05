// Package sysinfo expone información del host (RAM total, disponible) que
// el launcher muestra para que el usuario sepa cuánto puede asignar a la
// máquina Podman sin asfixiar a Windows.
package sysinfo

// HostMemory describe la RAM física del sistema.
type HostMemory struct {
	TotalMB     uint64 `json:"totalMB"`
	AvailableMB uint64 `json:"availableMB"`
}
