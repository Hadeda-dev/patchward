.PHONY: build run test clean

build:
	go build -o patchward ./cmd/patchward

run: build
	./patchward

test:
	go test ./... -v

clean:
	rm -f patchward
	rm -rf output/

.PHONY: docker-build docker-run
docker-build:
	docker build -t patchward .

docker-run:
	docker compose up
