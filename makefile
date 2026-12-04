GO_CONTAINER = go-app-ecommerce
DEBUG_BIN = /tmp/ecommerce-debug

debug: debug-stop
	docker exec $(GO_CONTAINER) go build -gcflags "all=-N -l" -o $(DEBUG_BIN) ./cmd/api
	docker exec -d $(GO_CONTAINER) dlv exec $(DEBUG_BIN) --headless --listen=:2345 --api-version=2 --accept-multiclient --continue
	@echo "Debugger listening on :2345"

debug-stop:
	-docker exec $(GO_CONTAINER) pkill -f "dlv exec"
	-docker exec $(GO_CONTAINER) pkill -f $(DEBUG_BIN)

start:
	docker-compose start

stop:
	docker-compose stop

rebuild:
	docker-compose up -d --build
