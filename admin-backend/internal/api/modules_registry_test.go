package api

import (
	"fmt"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"admin-backend/internal/engine"
	"admin-backend/internal/modules"
)

// plainExec es un executor mínimo SIN capacidades opcionales. Marca en tag qué
// instancia atendió la petición.
type plainExec struct{ tag string }

func (e *plainExec) List(context.Context, modules.Definition, string, engine.ListQuery) ([]map[string]any, engine.Pagination, error) {
	return []map[string]any{{"origen": e.tag}}, engine.Pagination{Page: 1, RecordsPerPage: 10, TotalPages: 1, TotalRecords: 1}, nil
}
func (e *plainExec) Exec(context.Context, modules.Definition, string, modules.Action, map[string]any) (any, string, error) {
	return map[string]any{"origen": e.tag}, "", nil
}

// capableExec agrega las capacidades OptionsProvider y FilteredLister.
type capableExec struct{ plainExec }

func (e *capableExec) Options(context.Context, modules.Definition, modules.DynamicSource) ([]engine.Option, error) {
	return []engine.Option{{ID: "1", Label: e.tag}}, nil
}
func (e *capableExec) ListFiltered(context.Context, modules.Definition, string, engine.ListQuery, modules.Action, map[string]any) ([]map[string]any, engine.Pagination, error) {
	return []map[string]any{{"filtrado": e.tag}}, engine.Pagination{Page: 1, RecordsPerPage: 10, TotalPages: 1, TotalRecords: 1}, nil
}

type recordingInv struct{ slugs []string }

func (r *recordingInv) Invalidate(slug string) { r.slugs = append(r.slugs, slug) }

func registryDef(sourceType string) *modules.Definition {
	return &modules.Definition{
		Slug:       "reg",
		Name:       "Registro",
		SourceType: sourceType,
		Actions: []modules.Action{
			{ActionKey: "list", Kind: modules.ActionKindList, SQLOp: "SELECT"},
			{ActionKey: "custom:buscar", Kind: modules.ActionKindCustom, SQLOp: "SELECT",
				InputFields: []modules.FieldSpec{
					{Name: "estado", Type: "string"},
					{Name: "cat", Type: "string", Source: modules.FieldSourceDynamic,
						DynamicSource: &modules.DynamicSource{Table: "t", IDColumn: "id", LabelColumn: "n"}},
				}},
		},
	}
}

func callHandler(h gin.HandlerFunc, method, target, body string, params gin.Params) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Params = params
	c.Request = httptest.NewRequest(method, target, strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	h(c)
	return rec
}

// AC-F0-4: dos executors falsos enrutan por sourceType.
func TestModulesHandler_EnrutaPorSourceType(t *testing.T) {
	pg := &plainExec{tag: "pg"}
	other := &plainExec{tag: "otro"}
	h := NewModulesHandler(&execListFakeRepo{def: registryDef(modules.SourcePostgres)}, pg, nil, nil)
	h.RegisterExecutor("otro", other)

	rec := callHandler(h.List, http.MethodGet, "/modules/reg/list", "", gin.Params{{Key: "slug", Value: "reg"}})
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"origen":"pg"`) {
		t.Fatalf("postgres: status %d body %s", rec.Code, rec.Body.String())
	}

	h2 := NewModulesHandler(&execListFakeRepo{def: registryDef("otro")}, pg, nil, nil)
	h2.RegisterExecutor("otro", other)
	rec = callHandler(h2.List, http.MethodGet, "/modules/reg/list", "", gin.Params{{Key: "slug", Value: "reg"}})
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"origen":"otro"`) {
		t.Fatalf("otro: status %d body %s", rec.Code, rec.Body.String())
	}
}

// Un origen sin executor registrado devuelve el error vigente, sin pánico.
func TestModulesHandler_OrigenNoRegistrado(t *testing.T) {
	h := NewModulesHandler(&execListFakeRepo{def: registryDef("desconocido")}, &plainExec{tag: "pg"}, nil, nil)
	rec := callHandler(h.List, http.MethodGet, "/modules/reg/list", "", gin.Params{{Key: "slug", Value: "reg"}})
	if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), "Tipo de origen no soportado") {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}

	// Handler vacío (mapa nulo): sin pánico y mismo error.
	empty := &ModulesHandler{repo: &execListFakeRepo{def: registryDef(modules.SourcePostgres)}}
	rec = callHandler(empty.List, http.MethodGet, "/modules/reg/list", "", gin.Params{{Key: "slug", Value: "reg"}})
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("handler vacío: status %d body %s", rec.Code, rec.Body.String())
	}
}

// AC-F0-5: sin capacidades, FieldOptions y ExecActionList responden 501.
func TestModulesHandler_SinCapacidadesResponde501(t *testing.T) {
	h := NewModulesHandler(&execListFakeRepo{def: registryDef(modules.SourcePostgres)}, &plainExec{tag: "pg"}, nil, nil)

	rec := callHandler(h.FieldOptions, http.MethodGet, "/modules/reg/options/cat?action=custom:buscar", "",
		gin.Params{{Key: "slug", Value: "reg"}, {Key: "field", Value: "cat"}})
	assertNotSupported501(t, rec)

	rec = callHandler(h.ExecActionList, http.MethodPost, "/modules/reg/actions/custom:buscar/list", `{}`,
		gin.Params{{Key: "slug", Value: "reg"}, {Key: "actionId", Value: "custom:buscar"}})
	assertNotSupported501(t, rec)
}

// Con capacidades, ambas rutas usan el executor del origen.
func TestModulesHandler_ConCapacidades(t *testing.T) {
	h := NewModulesHandler(&execListFakeRepo{def: registryDef(modules.SourcePostgres)}, &capableExec{plainExec{tag: "cap"}}, nil, nil)

	rec := callHandler(h.FieldOptions, http.MethodGet, "/modules/reg/options/cat?action=custom:buscar", "",
		gin.Params{{Key: "slug", Value: "reg"}, {Key: "field", Value: "cat"}})
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"label":"cap"`) {
		t.Fatalf("options: status %d body %s", rec.Code, rec.Body.String())
	}

	rec = callHandler(h.ExecActionList, http.MethodPost, "/modules/reg/actions/custom:buscar/list", `{}`,
		gin.Params{{Key: "slug", Value: "reg"}, {Key: "actionId", Value: "custom:buscar"}})
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"filtrado":"cap"`) {
		t.Fatalf("listFiltered: status %d body %s", rec.Code, rec.Body.String())
	}
}

func assertNotSupported501(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("status: got %d want 501 (body=%s)", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if !strings.Contains(body, "E501_NOT_SUPPORTED") || !strings.Contains(body, "El origen del módulo no soporta esta operación") {
		t.Fatalf("cuerpo inesperado: %s", body)
	}
}

// DeleteDef invalida el slug y no falla con invalidador nil.
func TestModulesHandler_DeleteDefInvalida(t *testing.T) {
	inv := &recordingInv{}
	h := NewModulesHandler(&execListFakeRepo{def: registryDef(modules.SourcePostgres)}, &plainExec{}, inv, nil)
	rec := callHandler(h.DeleteDef, http.MethodDelete, "/module-defs/reg", "", gin.Params{{Key: "slug", Value: "reg"}})
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	if len(inv.slugs) != 1 || inv.slugs[0] != "reg" {
		t.Fatalf("invalidaciones: %v", inv.slugs)
	}

	hNil := NewModulesHandler(&execListFakeRepo{def: registryDef(modules.SourcePostgres)}, &plainExec{}, nil, nil)
	rec = callHandler(hNil.DeleteDef, http.MethodDelete, "/module-defs/reg", "", gin.Params{{Key: "slug", Value: "reg"}})
	if rec.Code != http.StatusOK {
		t.Fatalf("invalidador nil: status %d body %s", rec.Code, rec.Body.String())
	}
}

// ErrSourceValidation se mapea a 422 E422_VALIDATION con el mensaje del error.
func TestWriteDefError_SourceValidation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	(&ModulesHandler{}).writeDefError(c, fmt.Errorf("%w: la plantilla es de tipo dynamodb y el módulo de tipo postgres", modules.ErrSourceValidation))
	assertValidation422(t, rec)
	if !strings.Contains(rec.Body.String(), "la plantilla es de tipo dynamodb") {
		t.Fatalf("mensaje ausente: %s", rec.Body.String())
	}
}
