package request

// ImportLegacyBackupQuery son los parámetros de POST /migrations (el archivo va en el campo `file`).
type ImportLegacyBackupQuery struct {
	// DryRun solo revisa el archivo: devuelve lo que se migraría y no guarda nada.
	DryRun bool `form:"dry_run"`
	// Replace borra antes los datos del negocio (clientes, ventas, inventario…) que ya haya en la base.
	Replace bool `form:"replace"`
}
