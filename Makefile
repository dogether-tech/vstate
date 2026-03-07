run:
	go run ./cmd/vstate run -t ../teste_vstate
init:
	go run ./cmd/vstate init -t ../teste_vstate
clear:
	go run ./cmd/vstate clear project -t ../teste_vstate

test:
	go test ./...