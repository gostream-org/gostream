# GoStream user-service

Moduł Go z routerem Chi. Kontener zachowuje nazwę backend w Compose i nasłuchuje
na porcie 8080. Dockerfile znajduje się w katalogu backend. Logowanie przez
Keycloak będzie dodane w kolejnym etapie.

## Uruchomienie z katalogu repozytorium

```sh
docker compose up -d --build --wait database backend
docker compose exec backend wget -qO- http://localhost:8080/api/health
```

GET i HEAD /api/health sprawdzają połączenie z PostgreSQL (200 lub 503).
GET /api/hello pozostaje testem przejścia przez proxy na wdrożeniu.

## Praca z modułem

W katalogu backend/user-service ustaw DATABASE_URL na adres PostgreSQL.
PORT domyślnie wynosi 8080. Przy starcie serwis wykonuje migracje Goose
z db/migrations. Uruchamiaj jedną instancję podczas migracji.

```sh
go run ./cmd/api
go test ./...
go vet ./...
docker run --rm -v "$PWD:/src" -w /src sqlc/sqlc:1.30.0 generate
```

Test integracyjny wymaga TEST_DATABASE_URL wskazującego na osobną bazę
testową. Test uruchamia migracje i wycofuje transakcję z danymi profilu.
Po zmianie SQL wygeneruj ponownie pliki internal/database/sqlc.

## Preview

Przed pierwszym wdrożeniem ustaw trwały sekret USER_DB_PASSWORD w środowisku
agenta wdrożeniowego. Compose używa go do inicjalizacji user-db i przekazuje
go do pgx przez PGPASSWORD. Zachowaj tę samą wartość przy kolejnych wdrożeniach.
Zmiana zmiennej nie aktualizuje hasła w istniejącym wolumenie PostgreSQL.
