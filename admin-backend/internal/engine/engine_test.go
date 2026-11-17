package engine

import "testing"

// Aserciones de compilación: *PGExecutor satisface las capacidades opcionales.
var (
	_ OptionsProvider = (*PGExecutor)(nil)
	_ FilteredLister  = (*PGExecutor)(nil)
	_ PoolInvalidator = InvalidatorSet(nil)
)

type recordingInvalidator struct{ slugs []string }

func (r *recordingInvalidator) Invalidate(slug string) { r.slugs = append(r.slugs, slug) }

func TestInvalidatorSet_InvocaATodos(t *testing.T) {
	a, b := &recordingInvalidator{}, &recordingInvalidator{}
	InvalidatorSet{a, b}.Invalidate("mod-x")

	for name, r := range map[string]*recordingInvalidator{"a": a, "b": b} {
		if len(r.slugs) != 1 || r.slugs[0] != "mod-x" {
			t.Errorf("invalidador %s: slugs = %v, quería [mod-x]", name, r.slugs)
		}
	}
}

func TestInvalidatorSet_VacioNoFalla(t *testing.T) {
	InvalidatorSet{}.Invalidate("x")
	InvalidatorSet(nil).Invalidate("x")
}
