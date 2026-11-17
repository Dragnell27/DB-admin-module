package modules

import (
	"context"
	"errors"
	"strings"
	"testing"

	"admin-backend/internal/connections"
)

// fakeConnRepo es un doble de connections.Repository donde solo TemplateKind es
// programable; el resto no se ejercita en estas pruebas.
type fakeConnRepo struct {
	kind string
	err  error
	// calls cuenta las consultas a TemplateKind.
	calls int
}

func (f *fakeConnRepo) List(context.Context) ([]connections.Template, error) { return nil, nil }
func (f *fakeConnRepo) Get(context.Context, string) (*connections.Template, error) {
	return nil, nil
}
func (f *fakeConnRepo) Create(context.Context, string, string, []connections.TemplateField, connections.FixedValues) (*connections.Template, error) {
	return nil, nil
}
func (f *fakeConnRepo) Update(context.Context, string, string, string, []connections.TemplateField, connections.FixedValues) (*connections.Template, error) {
	return nil, nil
}
func (f *fakeConnRepo) Delete(context.Context, string) error { return nil }
func (f *fakeConnRepo) SlugsUsingTemplate(context.Context, string) ([]string, error) {
	return nil, nil
}
func (f *fakeConnRepo) TemplateKind(context.Context, string) (string, error) {
	f.calls++
	return f.kind, f.err
}
func (f *fakeConnRepo) VariableKeys(context.Context, string) ([]string, error) { return nil, nil }
func (f *fakeConnRepo) RevealTemplate(context.Context, string) (connections.RevealedTemplate, error) {
	return connections.RevealedTemplate{}, nil
}

func TestValidateTemplateRef(t *testing.T) {
	generic := errors.New("db caída")
	cases := []struct {
		name       string
		templateID string
		sourceType string
		kind       string
		kindErr    error
		check      func(t *testing.T, err error, calls int)
	}{
		{"a) id vacío ⇒ ErrTemplateRequired sin consultar", "", SourcePostgres, "", nil,
			func(t *testing.T, err error, calls int) {
				if !errors.Is(err, ErrTemplateRequired) || calls != 0 {
					t.Fatalf("err=%v calls=%d", err, calls)
				}
			}},
		{"b) ErrNotFound ⇒ ErrTemplateRequired", "t1", SourcePostgres, "", connections.ErrNotFound,
			func(t *testing.T, err error, _ int) {
				if !errors.Is(err, ErrTemplateRequired) {
					t.Fatalf("err=%v", err)
				}
			}},
		{"c) error genérico ⇒ envoltorio actual", "t1", SourcePostgres, "", generic,
			func(t *testing.T, err error, _ int) {
				if err == nil || errors.Is(err, ErrTemplateRequired) || !errors.Is(err, generic) ||
					!strings.Contains(err.Error(), "modules: error validando la plantilla de conexión") {
					t.Fatalf("err=%v", err)
				}
			}},
		{"d) kind dynamodb con módulo postgres ⇒ ErrSourceValidation", "t1", SourcePostgres, connections.KindDynamoDB, nil,
			func(t *testing.T, err error, _ int) {
				if !errors.Is(err, ErrSourceValidation) ||
					!strings.Contains(err.Error(), "la plantilla es de tipo dynamodb y el módulo de tipo postgres") {
					t.Fatalf("err=%v", err)
				}
			}},
		{"e) kind postgres ⇒ sin error", "t1", SourcePostgres, connections.KindPostgres, nil,
			func(t *testing.T, err error, _ int) {
				if err != nil {
					t.Fatalf("err=%v", err)
				}
			}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fake := &fakeConnRepo{kind: c.kind, err: c.kindErr}
			r := &gormRepository{connRepo: fake}
			err := r.validateTemplateRef(context.Background(), c.templateID, c.sourceType)
			c.check(t, err, fake.calls)
		})
	}
}

// Con dos validadores registrados, el mensaje de origen no soportado lista las
// claves en orden alfabético y cada origen usa su validador.
func TestValidateDefinition_ValidadoresPorOrigen(t *testing.T) {
	called := ""
	sentinel := errors.New("rechazo del origen b")
	originValidators["zz-b"] = func(*Definition) error { called = "zz-b"; return sentinel }
	originValidators["aa-a"] = func(*Definition) error { called = "aa-a"; return nil }
	t.Cleanup(func() { delete(originValidators, "zz-b"); delete(originValidators, "aa-a") })

	if err := validateDefinition(validDef("aa-a")); err != nil || called != "aa-a" {
		t.Fatalf("aa-a: err=%v called=%q", err, called)
	}
	if err := validateDefinition(validDef("zz-b")); !errors.Is(err, sentinel) || called != "zz-b" {
		t.Fatalf("zz-b: err=%v called=%q", err, called)
	}
	err := validateDefinition(validDef("graphql"))
	if err == nil {
		t.Fatal("se esperaba rechazo del origen desconocido")
	}
	const want = `modules: tipo de origen no soportado "graphql"; solo se permiten "aa-a", "postgres", "zz-b"`
	if err.Error() != want {
		t.Fatalf("mensaje:\n got: %s\nwant: %s", err.Error(), want)
	}
}

// Con solo Postgres registrado el mensaje es el histórico.
func TestValidateDefinition_MensajeHistoricoConUnOrigen(t *testing.T) {
	err := validateDefinition(validDef("api"))
	const want = `modules: tipo de origen no soportado "api"; solo se permite "postgres"`
	if err == nil || err.Error() != want {
		t.Fatalf("mensaje: %v", err)
	}
}
