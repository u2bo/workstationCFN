package topology

import (
	"context"
	"net/http"

	"workstation-cfn/internal/server/httpapi"
)

type Handlers struct {
	Load func(context.Context) (Data, error)
}

func (h Handlers) HandleResourceTopology(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		return
	}
	if h.Load == nil {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "topology loader is not configured"})
		return
	}
	data, err := h.Load(r.Context())
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, BuildResponse(data))
}
