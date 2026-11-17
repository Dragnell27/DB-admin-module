package modules

// SourceCaps describe lo que un origen permite hacer con un módulo, para que
// los handlers decidan por capacidad y no por el nombre del origen.
type SourceCaps struct {
	// ColumnDrivenForms indica que los formularios de editar y eliminar se
	// derivan de las columnas de la definición (llaves primarias y editables).
	ColumnDrivenForms bool
}

// CapabilitiesOf devuelve las capacidades del origen. Un origen desconocido no
// tiene ninguna.
func CapabilitiesOf(sourceType string) SourceCaps {
	switch sourceType {
	case SourcePostgres:
		return SourceCaps{ColumnDrivenForms: true}
	default:
		return SourceCaps{}
	}
}
