from locust import HttpUser, task, between

class FlightSearchUser(HttpUser):
    # Simula un tiempo de espera entre 1 y 2 segundos entre cada búsqueda
    wait_time = between(1, 2)

    # ESTO DEBE ESTAR IDENTADO DENTRO DE LA CLASE
    @task
    def search_flights(self):
        # Al usar siempre la misma query, el caché DEBE responder tras la primera vez
        self.client.get("/search?from=EZE&to=MAD")