package api

import (
	"encoding/json"
	"net/http"
	"time"

	"drydock/internal/sensor"
)

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}

func decodeJSON(r *http.Request, value any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(value)
}

func (s *Server) listEquipment(w http.ResponseWriter, r *http.Request) {
	flow, owned := s.runtime.ActiveFlow()
	latest, latestPresent := s.runtime.LatestSensor("draft-fore")
	writeJSON(w, http.StatusOK, map[string]any{"equipment": s.runtime.Equipment(), "water": s.runtime.Water(), "water_history": s.runtime.WaterHistory(), "at_target": s.runtime.WaterAtTarget(), "pumps": s.runtime.Pumps(), "sensors": s.runtime.Sensors(), "latest_draft": latest, "latest_draft_present": latestPresent, "attitude": s.runtime.Attitude(), "flow": flow, "flow_owned": owned})
}

func (s *Server) stopBallast(w http.ResponseWriter, r *http.Request) {
	if err := s.runtime.StopBallast(r.Context()); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "stopped"})
}

func (s *Server) observeLevel(w http.ResponseWriter, r *http.Request) {
	var input struct {
		OperationID string  `json:"operation_id"`
		SensorID    string  `json:"sensor_id"`
		SourceID    string  `json:"source_id"`
		Revision    string  `json:"revision"`
		Value       float64 `json:"value"`
		Equal       bool    `json:"equal"`
	}
	if err := decodeJSON(r, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	sample := sensor.Sample{SensorID: input.SensorID, SourceID: input.SourceID, Kind: "level", Revision: input.Revision, Value: input.Value, At: time.Now().UTC()}
	complete, err := s.runtime.ObserveLevel(input.OperationID, sample, input.Equal)
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"equalization_complete": complete})
}

func (s *Server) recalibrateDatum(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Revision string `json:"revision"`
	}
	if err := decodeJSON(r, &input); err != nil || input.Revision == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "revision is required"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"previous": s.runtime.RecalibrateDatum(input.Revision), "revision": input.Revision})
}

func (s *Server) openCaisson(w http.ResponseWriter, r *http.Request) {
	if err := s.runtime.ReleaseCaisson(r.Context()); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"status": "opening"})
}

func (s *Server) transferBallast(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Source string `json:"source"`
		Target string `json:"target"`
	}
	if err := decodeJSON(r, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := s.runtime.TransferBallast(r.Context(), input.Source, input.Target); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"status": "transferring"})
}

func (s *Server) listInterlocks(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"interlocks": s.runtime.Overview().Interlocks, "audit": s.runtime.Audit()})
}

func (s *Server) listIncidents(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"incidents": s.runtime.Incidents()})
}
