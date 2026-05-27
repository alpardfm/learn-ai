.PHONY: run-model run-backend run-cli infra-up infra-down

run-model:
	cd model && python app.py

run-backend:
	cd backend && go run main.go

run-cli:
	cd cli && ./cli.sh "$(TEXT)"

infra-up:
	docker compose up -d --build

infra-down:
	docker compose down
