package api

import "net/http"

func (s *Server) runRecovery(w http.ResponseWriter, r *http.Request) {
	if err := s.runtime.Restore(r.Context()); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, s.runtime.Overview())
}
