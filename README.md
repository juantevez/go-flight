# ✈️ Travel Aggregator Go

Un agregador de vuelos de alto rendimiento construido en **Go**, siguiendo los principios de la **Arquitectura Hexagonal** y el modelo de concurrencia **CSP (Fan-out/Fan-in)**.

Este servicio consulta múltiples aerolíneas simultáneamente, gestiona timeouts para evitar bloqueos y utiliza un sistema de caché con bloqueos de lectura/escritura optimizados.

## 🏗️ Arquitectura

El proyecto sigue una estructura de **Puertos y Adaptadores**:

* **Domain**: Contiene la lógica de negocio pura y las interfaces (puertos). No tiene dependencias externas.
* **Internal/Services**: Implementa los casos de uso (orquestación de goroutines).
* **Adapters (Primary)**: Entrada de datos via REST (Handlers y DTOs).
* **Adapters (Secondary)**: Salida de datos (Clientes de aerolíneas y Repositorios de caché).

---

## ⚡ Características Técnicas

* **Concurrencia Fan-out/Fan-in**: Dispara peticiones paralelas a todas las aerolíneas configuradas.
* **Context Propagation**: Gestión estricta de timeouts para cancelar procesos lentos y liberar recursos.
* **Thread-Safe Cache**: Implementación de caché en memoria usando `sync.RWMutex` para maximizar el rendimiento en lecturas concurrentes.
* **Dockerized**: Construcción multi-etapa para una imagen de producción ultra-ligera.

---

## 🚀 Instalación y Uso

### Requisitos

* Go 1.21+ (opcional si usas Docker)
* Docker (recomendado)

### Ejecución Local

```bash
go mod tidy
go run cmd/api/main.go

```

### Ejecución con Docker

```bash
# Construir la imagen
docker build -t travel-aggregator .

# Correr el contenedor
docker run -p 8080:8080 travel-aggregator

```

---

## 🛠️ API Reference

### Buscar Vuelos

**Endpoint:** `GET /search`

**Parámetros:**

* `from`: Código de origen (ej: EZE)
* `to`: Código de destino (ej: MAD)

**Ejemplo de Petición (cURL):**

```bash
curl "http://localhost:8080/search?from=EZE&to=MAD"

```

**Ejemplo de Respuesta:**

```json
[
  {
    "flight_id": "Iberia-123",
    "airline": "Iberia",
    "price": 450.0,
    "origin": "EZE",
    "destination": "MAD"
  }
]

```

---

## 🧪 Escenarios de Prueba

1. **Timeout**: El sistema tiene un timeout de 2 segundos. La aerolínea *Latam* está configurada con un delay de 4s, por lo que verás cómo el sistema la ignora automáticamente sin fallar la petición global.
2. **Caché**: La primera búsqueda tardará ~500ms (Iberia). La segunda búsqueda idéntica responderá en <1ms gracias al caché inyectado.

---

## 👤 Autor

* **Tu Nombre** - *Backend Developer* - [Tu GitHub/LinkedIn]

---

### ¿Te gustaría que agregue una sección de "Roadmap" con mejoras futuras (como métricas con Prometheus o trazabilidad con OpenTelemetry) para que el README se vea aún más ambicioso?
