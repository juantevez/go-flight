package main

import (
	"context"
	"encoding/json"
	"log" // Usaremos el logger estándar para tener timestamps
	"net/http"
	"time"
	"travel-aggregator/internal/adapters/secondary/airlines"
	"travel-aggregator/internal/domain/model"
	"travel-aggregator/internal/domain/ports"
	"travel-aggregator/internal/domain/service"
)

func main() {
	log.Println("🔧 Inicializando configuración...")

	// 1. Configuramos proveedores
	iberia := &airlines.MockAirline{Name: "Iberia", Delay: 500 * time.Millisecond}
	latam := &airlines.MockAirline{Name: "Latam", Delay: 4 * time.Second}

	providers := []ports.AirlineProvider{iberia, latam}
	searchService := service.NewSearchService(providers)

	// 2. Definimos el Handler HTTP
	http.HandleFunc("/search", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("📥 Petición recibida: %s desde %s", r.Method, r.RemoteAddr)

		// Timeout de 2 segundos.
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		criteria := model.SearchCriteria{
			Origin:      r.URL.Query().Get("from"),
			Destination: r.URL.Query().Get("to"),
		}

		log.Printf("🔎 Buscando vuelos de %s a %s...", criteria.Origin, criteria.Destination)

		start := time.Now()
		results := searchService.Search(ctx, criteria)
		duration := time.Since(start)

		log.Printf("✅ Búsqueda finalizada en %v. Resultados encontrados: %d", duration, len(results))

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(results); err != nil {
			log.Printf("❌ Error al codificar respuesta: %v", err)
		}
	})

	// 3. Servidor con captura de errores
	port := ":8080"
	log.Printf("🚀 Servidor escuchando en http://localhost%s/search", port)

	// IMPORTANTE: ListenAndServe siempre devuelve un error no nulo (salvo que se detenga a propósito)
	//err := http.ListenAndServe(port, nil)
	err := http.ListenAndServe("0.0.0.0:8080", nil)
	if err != nil {
		log.Fatalf("🚨 ERROR CRÍTICO: No se pudo iniciar el servidor: %v", err)
	}
}
