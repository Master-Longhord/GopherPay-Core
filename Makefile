DB_URL=postgresql://root:secret@127.0.0.1:5432/gopherpay?sslmode=disable

postgres:
	docker-compose up -d

createdb:
	docker exec -it gopherpay-postgres-1 createdb --username=root --owner=root gopherpay

dropdb:
	docker exec -it gopherpay-postgres-1 dropdb gopherpay

migrateup:
	migrate -path sql/schema -database "$(DB_URL)" -verbose up

migratedown:
	migrate -path sql/schema -database "$(DB_URL)" -verbose down

sqlc:
	sqlc generate

run:
	go run cmd/api/main.go

.PHONY: postgres createdb dropdb migrateup migratedown sqlc run