# Calart REST API

## Mocks

go install github.com/vektra/mockery/v2@latest

TODO: Create bash script to run all mocks when adding a new one.
mockery --name=DogRepository --output=internal/mocks --outpkg=mocks --dir=internal/ports
mockery --name=UserRepository --output=internal/mocks --outpkg=mocks --dir=internal/ports
mockery --name=ReportService --output=internal/mocks --outpkg=mocks --dir=internal/application

Registrar un usuario (POST /users)
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "PerritoPanzon",
    "email": "perritopanzon@example.com",
    "latitude": 19.4326,
    "longitude": -99.1332,
    "phone": "5793750295",
    "radius_km": 10
  }'

2. Registrar un perro (POST /dogs)
curl -X POST http://localhost:8080/dogs \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Firulais",
    "breed": "Labrador",
    "description": "Todo panzon, todo bonito",
    "photo_url": "https://ejemplo.com/foto.jpg"
  }'

3. Registrar un reporte de perro perdido/encontrado (POST /reports)
curl -X POST http://localhost:8080/reports \
  -H "Content-Type: application/json" \
  -d '{
    "dog_id": "a2b85c94-7939-4cb8-94e1-210626da9c4a",
    "type": "lost",
    "location": "19.4326,-99.1332",
    "details": "Se perdió cerca del parque"
  }'

4. Consultar reportes cercanos (GET /reports?location=LAT,LON&radius_km=KM)
curl "http://localhost:8080/reports?location=19.4326,-99.1332&radius_km=10"

Consulta desde la API (GET /reports)
curl "http://localhost:8080/reports?location=19.4326,-99.1332&radius_km=10"

A. Consulta de usuarios cercanos a un punto (en SQL):
SELECT *, earth_distance(
    ll_to_earth(19.4326, -99.1332),
    ll_to_earth(latitude, longitude)
) AS distance_m
FROM users
WHERE earth_distance(
    ll_to_earth(19.4326, -99.1332),
    ll_to_earth(latitude, longitude)
) <= 10000; -- 10 km

curl "http://localhost:8080/dogs/a2b85c94-7939-4cb8-94e1-210626da9c4a"

curl -N http://localhost:8080/alerts/stream

# Front
const evtSource = new EventSource("http://localhost:8080/alerts/stream");
evtSource.onmessage = function(event) {
    const alert = JSON.parse(event.data);
    // Show alert in UI
};


POST http://localhost:8080/users
POST http://localhost:8080/dogs
POST http://localhost:8080/reports
GET /reports?location=LAT,LON&radius_km=KM
Necesito poder crear un usuario y tener un home global donde el usuario creado (y usuarios no registrados, osea anonimos) puedan crear un reporte donde suben la ubicacion y el perro que encontraron. Tambien se necesita ver las alertas cerca de ti basados en tu ubicacion



CreatedAt
: 
"0001-01-01T00:00:00Z"
DeletedAt
: 
null
ID
: 
"00000000-0000-0000-0000-000000000000"
ReportID
: 
"17478095-8ee7-4706-917e-cff1d5e0ae74"
SentAt
: 
"2025-07-16T14:55:55.638901-06:00"
UpdatedAt
: 
"0001-01-01T00:00:00Z"
UserID
: 
"a8e37b27-620f-4e70-b4b3-bb9c2d96db14"

