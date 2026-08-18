.PHONY: build test lint run clean

build:
	go build -o mios.exe ./cmd/mios

test:
	go test ./...

lint:
	go vet ./...

run:
	go run ./cmd/mios-server

clean:
	-powershell -Command "Remove-Item -Force mios.exe, mios-server-production.exe -ErrorAction SilentlyContinue"
