CLIENT_DIR = Client/
SERVER_DIR = LockServer/
CC = go build

build: client lockserver
client: $(CLIENT_DIR)client.go 
	$(CC) $(CLIENT_DIR)client.go 

lockserver: $(SERVER_DIR)lockserver.go 
	$(CC) $(SERVER_DIR)lockserver.go

test: build
	chmod +x tests.sh
	./tests.sh


clean:
	rm -f client
	rm -f lockserver