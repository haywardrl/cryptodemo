BINARY := cipherplay

build:
	go build -o $(BINARY) .

run:
	go run .

demo:
	./$(BINARY) demo caesar
