# Keycloak na pis07

Playbook `keycloak.yml` jest przeznaczony dla istniejących projektów
`gostream-big-env` i `jenkins` w /opt. Wymaga działającego Nginx i sieci
`gostream-tools`. Uruchamia Keycloak i jego PostgreSQL, sprawdza składnię
Nginx i aktualizuje tylko proxy w projekcie CI. Odtworzenie Nginx może na
chwilę przerwać dostęp przez tunel. Playbook aktualizuje pliki compose.yaml
i nginx.conf z repozytorium i tworzy kopie zastępowanych plików.

## Ustawienie hasła przed pierwszym wdrożeniem

Na VM utwórz plik z własnym hasłem. Wpisz samo hasło w jednej linii.
Poniższe polecenie ukrywa wpisywane znaki i zastępuje zawartość pliku
dopiero po podaniu niepustej wartości.

```sh
sudo bash -c '
set -eu
umask 077
file=/opt/gostream-big-env/keycloak-admin-password
read -rsp "Hasło admina Keycloak: " password
echo
[[ "$password" =~ [^[:space:]] ]] || exit 1
printf "%s\n" "$password" > "$file"
chown root:root "$file"
chmod 0440 "$file"
'
```

Katalog /opt/gostream-big-env musi istnieć. Ansible sprawdza plik i ustawia
uprawnienia bez generowania lub zmiany jego zawartości. Brak pliku, pusta
wartość lub wiele linii zatrzymają wdrożenie. Hasło jest używane przy
pierwszej inicjalizacji bazy Keycloaka. Późniejsze zmiany hasła wykonaj
w panelu administracyjnym i osobno zaktualizuj plik.

## Uruchomienie z katalogu repozytorium

Po skonfigurowaniu SSH do mion i pis07 oraz zainstalowaniu ansible-core
ustaw JENKINS_SSH_USER na swój login uczelniany. Opcja -K pyta o hasło sudo
na VM. Przy logowaniu hasłem do serwera pośredniego najpierw zestaw połączenie
SSH do mion z multipleksowaniem lub użyj klucza.

```sh
export JENKINS_SSH_USER=LOGIN
ansible-playbook -i infra/ansible/inventory.yml infra/ansible/keycloak.yml -K
```

Dla SSH z hasłami na obu hostach można zamiast tego otworzyć w pierwszym terminalu
tunel do portu SSH VM i skierować Ansible na ten lokalny port w drugim terminalu.
Zweryfikuj klucze hostów przy pierwszym połączeniu.

```sh
ssh -N -o ExitOnForwardFailure=yes -L 127.0.0.1:2222:192.168.162.227:22 LOGIN@mion.elka.pw.edu.pl
```

```sh
export JENKINS_SSH_USER=LOGIN
ssh -p 2222 LOGIN@127.0.0.1 hostname
ansible-playbook -i infra/ansible/inventory.yml infra/ansible/keycloak.yml -kK \
  -e ansible_host=127.0.0.1 -e ansible_port=2222 -e 'ansible_ssh_common_args='
```

## Weryfikacja

```sh
ssh -N -o ExitOnForwardFailure=yes -L 127.0.0.1:8088:127.0.0.1:80 \
  -J LOGIN@mion.elka.pw.edu.pl LOGIN@192.168.162.227
```

W drugim terminalu sprawdź adres wystawcy.

```sh
curl -fsS http://localhost:8088/keycloak/realms/gostream/.well-known/openid-configuration
```

- Panel administratora jest dostępny pod http://localhost:8088/keycloak/admin/.
- Issuer to `http://localhost:8088/keycloak/realms/gostream`.
- Klient poufny `gostream-backend` wymaga PKCE S256 i callbacku
  `http://localhost:8088/api/auth/callback`. Korzystaj z nazwy localhost.
- HTTP jest przeznaczone tylko dla środowiska dostępnego przez tunel SSH.
  Przy udostępnieniu publicznym wymagane są HTTPS i zmiana adresów.
- Keycloak pracuje jako pojedyncza instancja z lokalnym cache. PostgreSQL
  używa prywatnej sieci identity i wolumenu keycloak_data. Porty usług
  tożsamości nie są publikowane na hoście.

## Sekrety i kolejne wdrożenia

Plik zawiera samo hasło. Katalog jest dostępny dla roota, a Compose montuje
plik tylko do odczytu w kontenerze Keycloaka. Hasło nie trafia do plików
.env. Po zmianie hasła w panelu plik nadal zawiera wartość startową.
Plik keycloak-db.env przechowuje dane bazy, a keycloak.env zawiera wyłącznie
GOSTREAM_CLIENT_SECRET. Utwórz stałe konto administracyjne w master
i usuń tymczasowe konto po sprawdzeniu dostępu. Zachowaj kopie sekretów
i bazy. Import przy starcie pomija istniejący realm. Edycja pliku JSON
lub zmiana hasła w pliku env nie aktualizuje istniejących kont ani klienta.

Osobny krok po wdrożeniu infrastruktury to konfiguracja aplikacji ze STREAM-30.
Backend potrzebuje dostępu do sieci gostream-tools, OIDC_DIAL_ADDR=keycloak:8080,
OIDC_ISSUER, OIDC_REDIRECT_URL, OIDC_CLIENT_ID i OIDC_CLIENT_SECRET.
Ścieżka /keycloak jest zachowana również wewnątrz sieci. Ten playbook
nie wdraża backendu ani nie zmienia poświadczeń Jenkinsa.
