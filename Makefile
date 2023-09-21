install:
	go mod vendor

run:
	go run app/cmd/main_app.go

build_image:
	docker buildx build --platform=linux/amd64 -t q2/ticket-counter .

create_network:
	docker network create --driver bridge local-network

run_image:
	docker run --name some-redis -it -p 6379:6379 --network local-network -d redis:latest
	docker run --name ticket-counter -it -e 'REDIS_HOST=some-redis' -e 'REDIS_PORT=6379' -e 'REDIS_CLUSTER=false' -p 8080:8080 --network local-network -d q2/ticket-counter
