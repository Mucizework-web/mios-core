.PHONY: build test lint run clean

build:
	go build -o mios-server-production.exe ./cmd/mios-server
	go build -o mios.exe ./cmd/mios

test:
	go test ./...
	cd web && npm test

lint:
	go vet ./...

run:
	go run ./cmd/mios-server

clean:
	-powershell -Command "Remove-Item -Force mios.exe, mios-server-production.exe -ErrorAction SilentlyContinue"
