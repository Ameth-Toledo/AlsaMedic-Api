package legacy

import (
	"crypto/sha1" //nolint:gosec // no es seguridad: solo deriva un UUID estable (v5) del id anterior
	"fmt"
)

// namespace fija el espacio de los UUID de la migración; no debe cambiar nunca.
var namespace = [16]byte{0xa1, 0x5a, 0x4d, 0xed, 0x1c, 0x0a, 0x4b, 0x6e, 0x9d, 0x31, 0x7c, 0x02, 0xe4, 0x8f, 0x55, 0x19}

// NewID deriva un UUID v5 del tipo de registro y su id en el sistema anterior. Es estable:
// migrar dos veces el mismo respaldo produce los mismos UUID.
func NewID(kind string, legacyID string) string {
	hash := sha1.New() //nolint:gosec // ver arriba
	hash.Write(namespace[:])
	hash.Write([]byte(kind + ":" + legacyID))
	sum := hash.Sum(nil)[:16]
	sum[6] = (sum[6] & 0x0f) | 0x50
	sum[8] = (sum[8] & 0x3f) | 0x80

	return fmt.Sprintf("%x-%x-%x-%x-%x", sum[0:4], sum[4:6], sum[6:8], sum[8:10], sum[10:16])
}
