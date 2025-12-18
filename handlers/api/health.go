package api

import (
	"fmt"
	"net/http"
)

func (h *Server) HandleHealth(w http.ResponseWriter, r *http.Request) {
	// check spice db health
	// healthy, err := h.SpiceDBEndpoint(r.Context())
	// if err != nil || !healthy {
	// 	http.Error(w, "SpiceDB is unhealthy", http.StatusServiceUnavailable)
	// 	return
	// }

	// w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, `{"status":"healthy"}`)
}
