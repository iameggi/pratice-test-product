.PHONY: up down logs restart migrate-create migrate-up migrate-down seed wire mock test test-cover

PWD = $(shell pwd)

DB_USER = root
DB_PASS = root
DB_HOST = host.docker.internal
DB_PORT = 8889
DB_NAME = product_db

DB_URL_MIGRATE = mysql://$(DB_USER):$(DB_PASS)@tcp($(DB_HOST):$(DB_PORT))/$(DB_NAME)

MIGRATE_CMD = docker run --rm -v $(PWD)/db/migrations:/migrations migrate/migrate

# App

setup:
	go install go.uber.org/mock/mockgen@latest
	make mock
	make wire


up:
	docker-compose up --build -d

down:
	docker-compose down

logs:
	docker-compose logs -f backend

restart:
	docker-compose restart backend

# DB

migrate-create:
	@read -p "Masukkan nama migrasi (contoh: create_products_table): " name; \
	$(MIGRATE_CMD) create -ext sql -dir /migrations -seq $$name

migrate-up:
	$(MIGRATE_CMD) -path=/migrations -database "$(DB_URL_MIGRATE)" up

migrate-down:
	$(MIGRATE_CMD) -path=/migrations -database "$(DB_URL_MIGRATE)" down 1

seed:
	docker exec -e MYSQL_PWD=$(DB_PASS) -i database \
	mysql -u$(DB_USER) $(DB_NAME) < db/seeders/seed.sql


# Dependency Injection
wire:
	go run github.com/google/wire/cmd/wire@latest ./app


# Unit test

MOCK_DIR = mocks

mock:
	go install go.uber.org/mock/mockgen@latest
	mockgen -source=usecase/productdatacreate/outport.go \
		-destination=$(MOCK_DIR)/productdatacreate/mock_outport.go \
		-package=mockproductdatacreate


test:
	go test -v ./...

test-cover:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out
	@rm coverage.out



