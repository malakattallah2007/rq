build:
	go build -o bin/rq.exe ./cmd/rq

test:
	go vet ./...
	go test -race ./...

clean:
	rmdir /s /q bin