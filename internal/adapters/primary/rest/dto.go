package rest

import "travel-aggregator/internal/domain/model"

// SearchRequest representa el JSON que envía el cliente
type SearchRequest struct {
	Origin      string `json:"origin"`
	Destination string `json:"destination"`
	FromDate    string `json:"from_date"` // Usamos string para validar el formato luego
}

// FlightResponse representa el JSON que devolvemos al cliente
type FlightResponse struct {
	ID      string  `json:"flight_id"`
	Airline string  `json:"airline"`
	Price   float64 `json:"price"`
	Origin  string  `json:"origin"`
	Dest    string  `json:"destination"`
}

// MapToDomain convierte el DTO al modelo de negocio
func (r *SearchRequest) MapToDomain() model.SearchCriteria {
	// Aquí podrías parsear la fecha o aplicar lógica de transformación
	return model.SearchCriteria{
		Origin:      r.Origin,
		Destination: r.Destination,
	}
}

// MapFromDomain convierte el modelo de negocio al DTO de salida
func MapFromDomain(f model.Flight) FlightResponse {
	return FlightResponse{
		ID:      f.ID,
		Airline: f.Airline,
		Price:   f.Price,
		Origin:  f.Origin,
		Dest:    f.Destination,
	}
}
