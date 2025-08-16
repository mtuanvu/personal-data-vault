include configs/.env
export

run-server:
	cd cmd\api && go run .

migrate-create:
	migrate create -ext sql -dir migrations -seq $(NAME)

migrate-up:
	migrate -path migrations -database "${CONNECT_DB_STR}" up

migrate-down:
	migrate -path migrations -database "${CONNECT_DB_STR}" down 1

migrate-down-n:
	migrate -path migrations -database "${CONNECT_DB_STR}" down $(N)

migrate-force:
	migrate -path migrations -database "${CONNECT_DB_STR}" force $(VERSION)

migrate-drop:
	migrate -path migrations -database "${CONNECT_DB_STR}" drop

migrate-goto:
	migrate -path migrations -database "${CONNECT_DB_STR}" goto $(VERSION)

.PHONY: run-server migrate-create migrate-up migrate-down migrate-down-n migrate-force migrate-drop migrate-goto