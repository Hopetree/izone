.PHONY: web admin build run test fmt vet clean

web:
	cd web && npm ci --no-audit --no-fund && npm run build

admin:
	cd admin && npm ci --no-audit --no-fund && npm run build

build: web admin
	go build -trimpath -ldflags="-s -w" -o bin/izone .

run: build
	./bin/izone

test:
	go test ./...

fmt:
	gofmt -w main.go internal

vet:
	go vet ./...

clean:
	rm -rf bin web/dist/assets admin/dist/assets
