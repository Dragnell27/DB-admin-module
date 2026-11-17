package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// writeSourceError traduce los errores de dominio propios de un origen a
// respuestas con mensaje fijo. Devuelve false si el error no es uno de ellos
// (el llamador sigue con su switch actual). Los errores de Postgres no
// envuelven ninguna sentinela de origen, así que siempre devuelve false para
// ellos.
func writeSourceError(c *gin.Context, err error) bool {
	return false
}

// writeNotSupported responde 501 cuando el executor del origen del módulo no
// implementa la capacidad pedida (opciones dinámicas o filtrado por acción).
func writeNotSupported(c *gin.Context) {
	writeError(c, http.StatusNotImplemented, "E501_NOT_SUPPORTED", "El origen del módulo no soporta esta operación")
}
