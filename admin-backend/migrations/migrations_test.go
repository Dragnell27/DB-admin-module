package migrations

import (
	"strings"
	"testing"
)

func readMigration(t *testing.T, name string) string {
	t.Helper()
	b, err := Files.ReadFile(name)
	if err != nil {
		t.Fatalf("no se pudo leer %s: %v", name, err)
	}
	return strings.Join(strings.Fields(string(b)), " ")
}

// 000010: el up agrega kind con DEFAULT 'postgres' y el down lo quita con guarda
// contra plantillas de otro kind. Es una comprobación estática: no ejecuta SQL.
func TestMigration000010_UpYDownCoherentes(t *testing.T) {
	up := readMigration(t, "000010_connection_template_kind.up.sql")
	down := readMigration(t, "000010_connection_template_kind.down.sql")

	for _, frag := range []string{
		"ALTER TABLE connection_templates",
		"ADD COLUMN IF NOT EXISTS kind VARCHAR(16) NOT NULL DEFAULT 'postgres'",
	} {
		if !strings.Contains(up, frag) {
			t.Errorf("el up no contiene %q", frag)
		}
	}
	if strings.Contains(up, "CHECK (") {
		t.Error("el up no debe llevar CHECK: el dominio valida los valores")
	}

	guard := strings.Index(down, "RAISE EXCEPTION")
	drop := strings.Index(down, "DROP COLUMN IF EXISTS kind")
	if guard < 0 || drop < 0 || guard > drop {
		t.Fatalf("el down debe tener la guarda antes del DROP (guard=%d drop=%d)", guard, drop)
	}
	for _, frag := range []string{
		"SELECT 1 FROM connection_templates WHERE kind <> 'postgres'",
		"ALTER TABLE connection_templates DROP COLUMN IF EXISTS kind",
	} {
		if !strings.Contains(down, frag) {
			t.Errorf("el down no contiene %q", frag)
		}
	}
}
