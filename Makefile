.PHONY: build backend run test vet demo docker clean

build:
	go build -trimpath -o bin/pulse ./cmd/pulse

backend:
	go build -trimpath -o bin/demo-backend ./examples/backend

run: build
	./bin/pulse -config config.json

test:
	go test ./...

vet:
	go vet ./...

demo:
	./scripts/linux/run-demo.sh

docker:
	docker build -t pulse:latest .

clean:
	rm -rf bin logs
