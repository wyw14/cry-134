package api

import (
	"net/http"
	"path/filepath"

	"drydock/internal/emergency"
	"drydock/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Server struct {
	runtime *service.Runtime
	monitor *emergency.Monitor
	webRoot string
}

func NewServer(runtime *service.Runtime, webRoot string) *Server {
	return &Server{runtime: runtime, monitor: emergency.NewMonitor(runtime, 0.4, 0.35), webRoot: webRoot}
}

func (s *Server) Router() http.Handler {
	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Recoverer)
	router.Get("/healthz", s.health)
	router.Route("/api", func(api chi.Router) {
		api.Get("/operations", s.listOperations)
		api.Post("/operations", s.createOperation)
		api.Post("/operations/{operationID}/dewater", s.beginDewatering)
		api.Post("/operations/{operationID}/suspend", s.suspendOperation)
		api.Post("/operations/{operationID}/refloat", s.beginRefloat)
		api.Post("/operations/{operationID}/support", s.commitSupport)
		api.Post("/operations/{operationID}/complete", s.completeDewatering)
		api.Post("/operations/{operationID}/attitude", s.observeAttitude)
		api.Get("/equipment", s.listEquipment)
		api.Post("/equipment/ballast", s.transferBallast)
		api.Post("/equipment/ballast/stop", s.stopBallast)
		api.Post("/equipment/datum", s.recalibrateDatum)
		api.Post("/equipment/level", s.observeLevel)
		api.Post("/equipment/caisson/open", s.openCaisson)
		api.Get("/interlocks", s.listInterlocks)
		api.Get("/incidents", s.listIncidents)
		api.Post("/recovery", s.runRecovery)
	})
	for _, page := range []string{"operations", "equipment", "interlocks", "incidents"} {
		name := page
		router.Get("/"+name, func(w http.ResponseWriter, r *http.Request) {
			http.ServeFile(w, r, filepath.Join(s.webRoot, name+".html"))
		})
	}
	router.Get("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/operations", http.StatusTemporaryRedirect)
	})
	return router
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	trim, heel := s.monitor.Limits()
	response := map[string]any{"status": "ok", "operations": len(s.runtime.Operations()), "atomic_snapshot": s.runtime.HasAtomicSnapshot(), "attitude_limits": map[string]float64{"trim": trim, "heel": heel}, "audit": s.runtime.AuditSummary()}
	if s.runtime.HasAtomicSnapshot() {
		if snapshot, err := s.runtime.LoadAtomicSnapshot(); err == nil {
			response["snapshot_at"] = snapshot.CapturedAt
		}
	}
	writeJSON(w, http.StatusOK, response)
}
