package api

import (
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"

	"admin-backend/internal/engine"
)

func TestPaginationPayload_CuatroClaves(t *testing.T) {
	got := paginationPayload(engine.Pagination{TotalRecords: 42, Page: 2, RecordsPerPage: 10, TotalPages: 5})
	if len(got) != 4 {
		t.Fatalf("se esperaban exactamente 4 claves, hay %d: %v", len(got), got)
	}
	want := gin.H{"totalRecords": int64(42), "page": 2, "recordsPerPage": 10, "totalPages": 5}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %v, quería %v", k, got[k], v)
		}
	}
}

// El JSON de List es idéntico, byte a byte, al que armaban los gin.H manuales.
func TestList_JSONDePaginacionIdenticoAlHistorico(t *testing.T) {
	h := NewModulesHandler(&execListFakeRepo{def: registryDef("postgres")}, &plainExec{tag: "pg"}, nil, nil)
	rec := callHandler(h.List, http.MethodGet, "/modules/reg/list", "", gin.Params{{Key: "slug", Value: "reg"}})
	const want = `{"data":{"items":[{"origen":"pg"}],"pagination":{"page":1,"recordsPerPage":10,"totalPages":1,"totalRecords":1}},"message":"","ok":true}`
	if got := rec.Body.String(); got != want {
		t.Fatalf("JSON distinto\n got: %s\nwant: %s", got, want)
	}
}

func TestExecActionList_JSONDePaginacionIdenticoAlHistorico(t *testing.T) {
	h := NewModulesHandler(&execListFakeRepo{def: registryDef("postgres")}, &capableExec{plainExec{tag: "pg"}}, nil, nil)
	rec := callHandler(h.ExecActionList, http.MethodPost, "/modules/reg/actions/custom:buscar/list", `{}`,
		gin.Params{{Key: "slug", Value: "reg"}, {Key: "actionId", Value: "custom:buscar"}})
	const want = `{"data":{"items":[{"filtrado":"pg"}],"pagination":{"page":1,"recordsPerPage":10,"totalPages":1,"totalRecords":1}},"message":"","ok":true}`
	if got := rec.Body.String(); got != want {
		t.Fatalf("JSON distinto\n got: %s\nwant: %s", got, want)
	}
}
