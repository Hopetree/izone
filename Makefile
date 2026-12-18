.PHONY: web admin build run test clean

web:
	cd web && npm install --no-audit --no-fund && npm run build

admin:
	cd admin && npm install --no-audit --no-fund && npm run build

build: web admin
	go build -o bin/izone .

run: build
	./bin/izone

test:
	go test ./...

clean:
	rm -rf bin web/dist/assets admin/dist/assets
