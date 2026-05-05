package podman

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// Machine refleja los campos estables de `podman machine list --format json`.
// El JSON real de Podman incluye más campos; mantenemos solo los útiles.
type Machine struct {
	Name     string `json:"name"`
	Default  bool   `json:"default"`
	Running  bool   `json:"running"`
	Starting bool   `json:"starting"`
	VMType   string `json:"vmType"`
	CPUs     int    `json:"cpus"`
	MemoryMB int    `json:"memoryMB"`
	DiskGB   int    `json:"diskGB"`
	LastUp   string `json:"lastUp"`
	UserMode bool   `json:"userMode"`
}

// Container refleja los campos relevantes de `podman ps --format json`.
type Container struct {
	ID         string   `json:"id"`
	Names      []string `json:"names"`
	Image      string   `json:"image"`
	State      string   `json:"state"`
	Status     string   `json:"status"`
	StartedAt  int64    `json:"startedAt"`
	CreatedAt  int64    `json:"createdAt"`
	Command    []string `json:"command"`
	Ports      []string `json:"ports"`
	MemLimitMB int      `json:"memLimitMB"`
}

// rawMachine es un buffer flexible: Podman cambia de tipos entre versiones
// (a veces Memory llega como string, a veces como número, a veces como
// estructura {Number,Unit}). Lo aceptamos todo y normalizamos.
type rawMachine struct {
	Name     string          `json:"Name"`
	Default  bool            `json:"Default"`
	Running  bool            `json:"Running"`
	Starting bool            `json:"Starting"`
	VMType   string          `json:"VMType"`
	CPUs     json.Number     `json:"CPUs"`
	Memory   json.RawMessage `json:"Memory"`
	DiskSize json.RawMessage `json:"DiskSize"`
	LastUp   string          `json:"LastUp"`
	UserMode bool            `json:"UserModeNetworking"`
}

func parseMachines(jsonText string) ([]Machine, error) {
	jsonText = strings.TrimSpace(jsonText)
	if jsonText == "" || jsonText == "null" {
		return []Machine{}, nil
	}

	var raw []rawMachine
	if err := json.Unmarshal([]byte(jsonText), &raw); err != nil {
		return nil, fmt.Errorf("json de machines inválido: %w", err)
	}

	machines := make([]Machine, 0, len(raw))
	for _, r := range raw {
		cpus, _ := strconv.Atoi(r.CPUs.String())
		machines = append(machines, Machine{
			Name:     r.Name,
			Default:  r.Default,
			Running:  r.Running,
			Starting: r.Starting,
			VMType:   r.VMType,
			CPUs:     cpus,
			MemoryMB: bytesFieldToMB(r.Memory),
			DiskGB:   bytesFieldToGB(r.DiskSize),
			LastUp:   r.LastUp,
			UserMode: r.UserMode,
		})
	}
	return machines, nil
}

// bytesFieldToMB convierte cualquiera de las representaciones que Podman ha
// emitido para Memory a megabytes. Devuelve 0 si no se puede interpretar.
func bytesFieldToMB(raw json.RawMessage) int {
	bytes := bytesField(raw)
	if bytes == 0 {
		return 0
	}
	return int(bytes / (1024 * 1024))
}

func bytesFieldToGB(raw json.RawMessage) int {
	bytes := bytesField(raw)
	if bytes == 0 {
		return 0
	}
	return int(bytes / (1024 * 1024 * 1024))
}

func bytesField(raw json.RawMessage) uint64 {
	if len(raw) == 0 {
		return 0
	}
	// 1) número directo
	var asNum json.Number
	if err := json.Unmarshal(raw, &asNum); err == nil {
		if v, err := strconv.ParseUint(asNum.String(), 10, 64); err == nil {
			return v
		}
	}
	// 2) string "2147483648" o "2147483648b"
	var asStr string
	if err := json.Unmarshal(raw, &asStr); err == nil {
		asStr = strings.TrimSuffix(strings.TrimSpace(asStr), "b")
		if v, err := strconv.ParseUint(asStr, 10, 64); err == nil {
			return v
		}
	}
	// 3) {"Number":2147483648,"Unit":"B"}
	var asObj struct {
		Number uint64 `json:"Number"`
		Unit   string `json:"Unit"`
	}
	if err := json.Unmarshal(raw, &asObj); err == nil && asObj.Number > 0 {
		switch strings.ToUpper(asObj.Unit) {
		case "", "B":
			return asObj.Number
		case "KB":
			return asObj.Number * 1024
		case "MB":
			return asObj.Number * 1024 * 1024
		case "GB":
			return asObj.Number * 1024 * 1024 * 1024
		}
	}
	return 0
}

// rawContainer absorbe el JSON de podman ps con cierta flexibilidad.
type rawContainer struct {
	ID        string           `json:"Id"`
	Names     []string         `json:"Names"`
	Image     string           `json:"Image"`
	State     string           `json:"State"`
	Status    string           `json:"Status"`
	StartedAt int64            `json:"StartedAt"`
	CreatedAt int64            `json:"CreatedAt"`
	Command   []string         `json:"Command"`
	Ports     []rawPortMapping `json:"Ports"`
}

type rawPortMapping struct {
	HostIP        string `json:"host_ip"`
	ContainerPort uint16 `json:"container_port"`
	HostPort      uint16 `json:"host_port"`
	Protocol      string `json:"protocol"`
}

func parseContainers(jsonText string) ([]Container, error) {
	jsonText = strings.TrimSpace(jsonText)
	if jsonText == "" || jsonText == "null" {
		return []Container{}, nil
	}

	var raw []rawContainer
	if err := json.Unmarshal([]byte(jsonText), &raw); err != nil {
		return nil, fmt.Errorf("json de containers inválido: %w", err)
	}

	containers := make([]Container, 0, len(raw))
	for _, r := range raw {
		ports := make([]string, 0, len(r.Ports))
		for _, p := range r.Ports {
			ports = append(ports, fmt.Sprintf("%d->%d/%s", p.HostPort, p.ContainerPort, p.Protocol))
		}
		containers = append(containers, Container{
			ID:        r.ID,
			Names:     r.Names,
			Image:     r.Image,
			State:     r.State,
			Status:    r.Status,
			StartedAt: r.StartedAt,
			CreatedAt: r.CreatedAt,
			Command:   r.Command,
			Ports:     ports,
		})
	}
	return containers, nil
}
