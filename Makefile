.PHONY: web build run test clean

web:
	cd web && npm install --no-audit --no-fund && npm run build

build: web
	go build -o bin/izone .

run: build
	./bin/izone

test:
	go test ./...

clean:
	rm -rf bin web/dist/assets
