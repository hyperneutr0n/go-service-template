main_package_path = ./cmd/api
binary_name = api

# ==================================================================================== #
# HELPERS
# ==================================================================================== #

## help: print this help message
.PHONY: help
help:
	@echo 'Usage:'
	@sed -n 's/^##//p' ${MAKEFILE_LIST} | column -t -s ':' | sed -e 's/^/ /'

.PHONY: confirm
confirm:
	@echo -n 'Are you sure? [y/N] ' && read ans && [ $${ans:-N} = y ]

.PHONY: no-dirty
no-dirty:
	@test -z "$(shell git status --porcelain)"

# ==================================================================================== #
# QUALITY CONTROL
# ==================================================================================== #

## audit: run quality control checks
.PHONY: audit
audit: test
	go mod tidy -diff
	go mod verify
	test -z "$(shell gofmt -l .)"
	go vet ./...
	go run honnef.co/go/tools/cmd/staticcheck@latest -checks=all,-ST1000,-U1000 ./...
	GOTOOLCHAIN=go1.26.2 go run golang.org/x/vuln/cmd/govulncheck@latest ./...

## test: run all tests
.PHONY: test
test:
	go test -v -race -buildvcs ./...

## test/cover: run all tests and display coverage
.PHONY: test/cover
test/cover:
	go test -v -race -buildvcs -coverprofile=/tmp/coverage.out ./...
	go tool cover -html=/tmp/coverage.out

## upgradeable: list direct dependencies that have upgrades available
.PHONY: upgradeable
upgradeable:
	go run github.com/oligot/go-mod-upgrade@latest

# ==================================================================================== #
# DEVELOPMENT
# ==================================================================================== #

## generate: generate sqlc files
.PHONY: generate
generate:
	sqlc generate

## tidy: tidy modfiles and format .go files
.PHONY: tidy
tidy:
	go mod tidy -v
	go fix ./...
	go fmt ./...

## up: start all services with docker compose
.PHONY: up
up:
	docker compose up --build

## up/detach: start all services in the background
.PHONY: up/detach
up/detach:
	docker compose up --build -d

## down: stop all services
.PHONY: down
down:
	docker compose down

## down/volumes: stop all services and remove volumes
.PHONY: down/volumes
down/volumes:
	docker compose down --volumes

## logs: tail logs for all services
.PHONY: logs
logs:
	docker compose logs -f

## logs/api: tail logs for the api service only
.PHONY: logs/api
logs/api:
	docker compose logs -f api

## ps: show status of running services
.PHONY: ps
ps:
	docker compose ps

# ==================================================================================== #
# OPERATIONS
# ==================================================================================== #

## push: push changes to the remote Git repository
.PHONY: push
push: confirm audit no-dirty
	git push

## production/deploy: build and deploy the production image
.PHONY: production/deploy
production/deploy: confirm audit no-dirty
	docker compose -f docker-compose.prod.yml up --build -d