GO_CONTAINER = go-app-ecommerce
DEBUG_BIN = /tmp/ecommerce-debug
DEBUG_LOG = /app/tmp/debug.log

debug: debug-stop
	docker exec $(GO_CONTAINER) go build -gcflags "all=-N -l" -o $(DEBUG_BIN) ./cmd/api
	docker exec $(GO_CONTAINER) sh -c "mkdir -p $$(dirname $(DEBUG_LOG)) && echo \"=== debug started $$(date '+%F %T') ===\" > $(DEBUG_LOG)"
	docker exec -d $(GO_CONTAINER) sh -c "exec dlv exec $(DEBUG_BIN) --headless --listen=:2345 --api-version=2 --accept-multiclient >> $(DEBUG_LOG) 2>&1"
	docker exec $(GO_CONTAINER) sh -c "for i in $$(seq 50); do grep -qE ':0929 [0-9A-F]+:[0-9A-F]+ 0A' /proc/net/tcp /proc/net/tcp6 && exit 0; sleep 0.2; done; echo 'dlv did not start'; cat $(DEBUG_LOG); exit 1"
	docker exec $(GO_CONTAINER) cat $(DEBUG_LOG)

debug-stop:
	-docker exec $(GO_CONTAINER) pkill -f "dlv exec"
	-docker exec $(GO_CONTAINER) pkill -f $(DEBUG_BIN)

debug-status:
	-docker exec $(GO_CONTAINER) sh -c "ps -o pid,args -e | grep -E 'dlv exec|$(DEBUG_BIN)' | grep -v grep || echo 'dlv is not running'"
	-docker exec $(GO_CONTAINER) tail -n 20 $(DEBUG_LOG)

debug-logs:
	docker exec $(GO_CONTAINER) tail -n 50 -f $(DEBUG_LOG)

start:
	docker-compose start

stop:
	docker-compose stop

rebuild:
	docker-compose up -d --build

# Интервалы и команды — в cron/reminders.crontab (контейнер ecommerse-reminders).
# Поднять планировщик: docker compose up -d reminders
# Ручной прогон:
remind-appointments:
	docker exec $(GO_CONTAINER) go run ./cmd/appointment_reminder

remind-to:
	docker exec $(GO_CONTAINER) go run ./cmd/to_reminder

remind-logs:
	docker logs -f ecommerse-reminders
