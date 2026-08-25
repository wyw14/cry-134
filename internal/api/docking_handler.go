package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (s *Server) listOperations(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"operations": s.runtime.Operations()})
}

func (s *Server) createOperation(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Vessel string `json:"vessel"`
	}
	if err := decodeJSON(r, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	operation, err := s.runtime.CreateOperation(input.Vessel)
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, operation)
}

func (s *Server) beginDewatering(w http.ResponseWriter, r *http.Request) {
	operation, err := s.runtime.BeginDewatering(r.Context(), chi.URLParam(r, "operationID"))
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusAccepted, operation)
}

func (s *Server) suspendOperation(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Reason string `json:"reason"`
	}
	if err := decodeJSON(r, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	operation, err := s.runtime.Suspend(r.Context(), chi.URLParam(r, "operationID"), input.Reason)
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, operation)
}

func (s *Server) beginRefloat(w http.ResponseWriter, r *http.Request) {
	operation, err := s.runtime.BeginRefloat(r.Context(), chi.URLParam(r, "operationID"))
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusAccepted, operation)
}

func (s *Server) commitSupport(w http.ResponseWriter, r *http.Request) {
	operation, err := s.runtime.CommitSupport(chi.URLParam(r, "operationID"))
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, operation)
}

func (s *Server) completeDewatering(w http.ResponseWriter, r *http.Request) {
	operation, err := s.runtime.CompleteDewatering(chi.URLParam(r, "operationID"))
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, operation)
}

func (s *Server) observeAttitude(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Trim float64 `json:"trim"`
		Heel float64 `json:"heel"`
	}
	if err := decodeJSON(r, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	for _, operation := range s.runtime.Operations() {
		if operation.ID == chi.URLParam(r, "operationID") {
			result, err := s.monitor.Observe(r.Context(), operation, input.Trim, input.Heel)
			if err != nil {
				writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
				return
			}
			writeJSON(w, http.StatusOK, result)
			return
		}
	}
	writeJSON(w, http.StatusNotFound, map[string]string{"error": "operation not found"})
}
