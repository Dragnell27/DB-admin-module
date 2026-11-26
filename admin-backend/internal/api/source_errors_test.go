package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"admin-backend/internal/engine"
	"admin-backend/internal/modules"
)

const sensitiveDriverErr = "failed to connect to `user=secreto database=basesecreta`: 10.0.0.1:5432 password=claveultra"

// failingExec devuelve siempre el mismo error en todas las operaciones.
type failingExec struct{ err error }

func (e failingExec) List(context.Context, modules.Definition, string, engine.ListQuery) ([]map[string]any, engine.Pagination, error) {
	return nil, engine.Pagination{}, e.err
}
func (e failingExec) Exec(context.Context, modules.Definition, string, modules.Action, map[string]any) (any, string, error) {
	return nil, "", e.err
}
func (e failingExec) Options(context.Context, modules.Definition, modules.DynamicSource) ([]engine.Option, error) {
	return nil, e.err
}
func (e failingExec) ListFiltered(context.Context, modules.Definition, string, engine.ListQuery, modules.Action, map[string]any) ([]map[string]any, engine.Pagination, error) {
	return nil, engine.Pagination{}, e.err
}

func TestSourceInfraErrors_OcultanDetalleYRegistranConReferencia(t *testing.T) {
	cases := []struct {
		name    string
		handler func(h *ModulesHandler) gin.HandlerFunc
		method  string
		target  string
		body    string
		params  gin.Params
		action  string
	}{
		{"List", func(h *ModulesHandler) gin.HandlerFunc { return h.List }, http.MethodGet, "/modules/reg/list", "",
			gin.Params{{Key: "slug", Value: "reg"}}, ""},
		{"ExecActionList", func(h *ModulesHandler) gin.HandlerFunc { return h.ExecActionList }, http.MethodPost,
			"/modules/reg/actions/custom:buscar/list", `{}`,
			gin.Params{{Key: "slug", Value: "reg"}, {Key: "actionId", Value: "custom:buscar"}}, "custom:buscar"},
		{"FieldOptions", func(h *ModulesHandler) gin.HandlerFunc { return h.FieldOptions }, http.MethodGet,
			"/modules/reg/options/cat?action=custom:buscar", "",
			gin.Params{{Key: "slug", Value: "reg"}, {Key: "field", Value: "cat"}}, "custom:buscar"},
		{"ExecAction", func(h *ModulesHandler) gin.HandlerFunc { return h.ExecAction }, http.MethodPost,
			"/modules/reg/actions/custom:buscar", `{}`,
			gin.Params{{Key: "slug", Value: "reg"}, {Key: "actionId", Value: "custom:buscar"}}, "custom:buscar"},
	}
	refRe := regexp.MustCompile(`\(ref: ([0-9a-f]{8})\)`)

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var logBuf bytes.Buffer
			prev := log.Writer()
			log.SetOutput(&logBuf)
			defer log.SetOutput(prev)

			h := NewModulesHandler(&execListFakeRepo{def: registryDef(modules.SourcePostgres)},
				failingExec{err: errors.New(sensitiveDriverErr)}, nil, nil)
			rec := callHandler(tc.handler(h), tc.method, tc.target, tc.body, tc.params)

			if rec.Code != http.StatusBadGateway {
				t.Fatalf("status: got %d want 502 (body=%s)", rec.Code, rec.Body.String())
			}
			var body struct {
				OK        bool   `json:"ok"`
				ErrorCode string `json:"errorCode"`
				Message   string `json:"message"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("no es JSON: %v", err)
			}
			if body.OK || body.ErrorCode != "E502" {
				t.Fatalf("contrato: ok=%v errorCode=%q", body.OK, body.ErrorCode)
			}
			for _, secret := range []string{"secreto", "basesecreta", "10.0.0.1", "claveultra", "failed to connect"} {
				if strings.Contains(rec.Body.String(), secret) {
					t.Fatalf("el body filtra %q: %s", secret, rec.Body.String())
				}
			}
			m := refRe.FindStringSubmatch(body.Message)
			if m == nil {
				t.Fatalf("el mensaje no trae referencia: %q", body.Message)
			}
			ref := m[1]
			logged := logBuf.String()
			for _, want := range []string{"ref=" + ref, "slug=reg", "basesecreta", "10.0.0.1", "***"} {
				if !strings.Contains(logged, want) {
					t.Fatalf("el log no contiene %q: %s", want, logged)
				}
			}
			if tc.action != "" && !strings.Contains(logged, `action="`+tc.action+`"`) {
				t.Fatalf("el log no contiene la acción %q: %s", tc.action, logged)
			}
			if strings.Contains(logged, "claveultra") {
				t.Fatalf("el log filtra la contraseña: %s", logged)
			}
		})
	}
}

func TestRedactSecrets(t *testing.T) {
	got := redactSecrets("dial postgres://app:s3cr3t@10.0.0.1:5432/db host=x password=abc pwd=zzz")
	for _, leaked := range []string{"s3cr3t", "abc", "zzz"} {
		if strings.Contains(got, leaked) {
			t.Fatalf("no se enmascaró %q: %s", leaked, got)
		}
	}
}
