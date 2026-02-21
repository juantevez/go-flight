package rest

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
	"travel-aggregator/internal/domain/model"
	"travel-aggregator/internal/domain/service"
)

type FlightHandler struct {
	searchService *service.SearchService
}

func NewFlightHandler(s *service.SearchService) *FlightHandler {
	return &FlightHandler{searchService: s}
}

func (h *FlightHandler) SearchFlights(w http.ResponseWriter, r *http.Request) {
	// 1. Extraer parámetros (Simplificado)
	origin := r.URL.Query().Get("origin")
	dest := r.URL.Query().Get("destination")

	criteria := model.SearchCriteria{
		Origin:      origin,
		Destination: dest,
	}

	// 2. Crear un Context con Timeout Global de 3 segundos
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	// 3. Llamar al servicio (que dispara las Goroutines)
	results := h.searchService.Search(ctx, criteria)

	// 4. Responder al cliente
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}
