include .env
export

migrate-up:
	migrate -path migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path migrations -database "$(DATABASE_URL)" down

migrate-down-1:
	migrate -path migrations -database "$(DATABASE_URL)" down 1

VERSION ?= 1

migrate-force:
	migrate -path ./migrations -database "$(DATABASE_URL)" force $(VERSION)
db:
	psql "$(DATABASE_URL)"