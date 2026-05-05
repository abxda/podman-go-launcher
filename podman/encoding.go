package podman

import (
	"encoding/binary"
	"strings"
	"unicode/utf16"
)

// decodeWSLOutput convierte la salida cruda de wsl.exe (que en Windows es
// UTF-16 LE, normalmente con BOM) a UTF-8 para que la podamos mostrar y
// parsear sin mojibake. Cae a UTF-8 si no detecta marcadores UTF-16.
func decodeWSLOutput(b []byte) string {
	if len(b) >= 2 && b[0] == 0xFF && b[1] == 0xFE {
		return decodeUTF16(b[2:], binary.LittleEndian)
	}
	if len(b) >= 2 && b[0] == 0xFE && b[1] == 0xFF {
		return decodeUTF16(b[2:], binary.BigEndian)
	}
	if looksLikeUTF16LE(b) {
		return decodeUTF16(b, binary.LittleEndian)
	}
	// Fallback: ya es UTF-8 (o ASCII, que es subset).
	return strings.TrimRight(string(b), "\x00")
}

func decodeUTF16(b []byte, order binary.ByteOrder) string {
	// El número de bytes debe ser par; si llegó impar truncamos el último.
	if len(b)%2 != 0 {
		b = b[:len(b)-1]
	}
	u16 := make([]uint16, len(b)/2)
	for i := range u16 {
		u16[i] = order.Uint16(b[i*2 : i*2+2])
	}
	return strings.TrimRight(string(utf16.Decode(u16)), "\x00")
}

// looksLikeUTF16LE: heurística para detectar UTF-16 LE sin BOM.
// Si en los primeros 64 bytes hay muchos ceros en posiciones impares (típico
// para texto ASCII/Latin-1 codificado en UTF-16 LE), asumimos UTF-16.
func looksLikeUTF16LE(b []byte) bool {
	if len(b) < 4 {
		return false
	}
	sample := len(b)
	if sample > 64 {
		sample = 64
	}
	zeros, total := 0, 0
	for i := 1; i < sample; i += 2 {
		total++
		if b[i] == 0 {
			zeros++
		}
	}
	return total > 0 && zeros*2 >= total
}
