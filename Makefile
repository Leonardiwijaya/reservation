include .env
export

migrate-up:
	migrate -path migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path migrations -database "$(DATABASE_URL)" down

migrate-down-1:
	migrate -path migrations -database "$(DATABASE_URL)" down 1

db:
	psql "$(DATABASE_URL)"