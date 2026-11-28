.PHONY: build test race vet migrate run verify
build:
	mkdir -p dist
	cd backend && CGO_ENABLED=1 go build -trimpath -o ../dist/silpancheria-servidor-linux-amd64 ./cmd/api
	cd backend && CGO_ENABLED=1 go build -trimpath -o ../dist/migrar ./cmd/migrar
	cd backend && CGO_ENABLED=1 go build -trimpath -o ../dist/crear_usuario ./cmd/crear_usuario
test:
	cd backend && go test -v ./...
race:
	cd backend && go test -race ./...
vet:
	cd backend && go vet ./...
migrate:
	cd backend && go run ./cmd/migrar
run:
	cd backend && go run ./cmd/api
verify:
	bash infraestructura/scripts/verificar_demo.sh
