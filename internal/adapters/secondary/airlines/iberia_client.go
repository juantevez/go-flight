package airlines

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"travel-aggregator/internal/domain/model"
)

// IberiaResponse es el DTO (Data Transfer Object) específico de Iberia
type IberiaResponse struct {
	VueloID string  `json:"vuelo_no"`
	Precio  float64 `json:"costo"`
	Desde   string  `json:"origen"`
	Hacia   string  `json:"destino"`
}

type IberiaClient struct {
	BaseURL string
	Client  *http.Client
}

func NewIberiaClient(url string) *IberiaClient {
	return &IberiaClient{
		BaseURL: url,
		Client:  &http.Client{},
	}
}

func (c *IberiaClient) GetName() string {
	return "Iberia"
}

func (c *IberiaClient) GetFlights(ctx context.Context, criteria model.SearchCriteria) ([]model.Flight, error) {
	// Construimos la URL (simplificado)
	url := fmt.Sprintf("%s/search?from=%s&to=%s", c.BaseURL, criteria.Origin, criteria.Destination)

	// Creamos la petición usando el context para permitir cancelaciones
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var iberiaData []IberiaResponse
	if err := json.NewDecoder(resp.Body).Decode(&iberiaData); err != nil {
		return nil, err
	}

	// TRADUCCIÓN: De DTO Externo a Modelo de Dominio
	var flights []model.Flight
	for _, f := range iberiaData {
		flights = append(flights, model.Flight{
			ID:          f.VueloID,
			Airline:     "Iberia",
			Origin:      f.Desde,
			Destination: f.Hacia,
			Price:       f.Precio,
			Currency:    "EUR",
		})
	}

	return flights, nil
}
