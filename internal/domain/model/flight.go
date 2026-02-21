package model

import "time"

// Flight representa un tramo aéreo
type Flight struct {
	ID            string
	Airline       string
	Origin        string
	Destination   string
	DepartureTime time.Time
	ArrivalTime   time.Time
	Price         float64
	Currency      string
}

// SearchCriteria define lo que el usuario busca
type SearchCriteria struct {
	Origin      string
	Destination string
	Date        time.Time
	Adults      int
}
