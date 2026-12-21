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

## Lokalny Keycloak

W głównym pliku .env ustaw trzy niezależne sekrety wskazane w .env.example.
Dla każdego uruchom osobno `openssl rand -hex 32`. Następnie z katalogu repozytorium wykonaj

```sh
docker compose up -d --build --wait backend
docker compose logs backend
```

Konsola administratora jest dostępna na http://localhost:8180/admin/ (admin,
KEYCLOAK_ADMIN_PASSWORD). Tryb start-dev służy wyłącznie do pracy lokalnej.
Keycloak importuje infra/keycloak/gostream-realm.json przy pierwszym uruchomieniu.
Istniejący realm jest pomijany. Zmiany klienta, w tym zmianę sekretu, wprowadź
również w konsoli. Baza Keycloaka ma osobny wolumen keycloak_data.

Issuer to http://localhost:8180/realms/gostream. OIDC_DIAL_ADDR kieruje ruch
z kontenera do keycloak:8080 bez zmiany identyfikatora wystawcy. Przy uruchomieniu
Go na hoście pomiń OIDC_DIAL_ADDR. Bez zmiennych OIDC serwis działa bez discovery
(np. preview). Przy częściowej konfiguracji zwraca błąd startowy.

Klient gostream-backend używa Authorization Code z PKCE S256.
Adres http://localhost:3000/api/auth/callback jest zarezerwowany dla kolejnego
etapu. Obecnie backend sprawdza discovery podczas startu. Test integracyjny
wykonuje wymianę kodu bez uruchamiania callbacku i sesji aplikacji.

Aby uruchomić test na jednorazowym realmie lokalnym, utwórz zwykłego użytkownika
check@example.com z uzupełnionym imieniem, nazwiskiem i stałym hasłem testowym.
Ustaw zmienne środowiskowe TEST_KEYCLOAK_PASSWORD i GOSTREAM_CLIENT_SECRET.
Z katalogu modułu uruchom `go test -count=1 -v ./internal/auth`.
