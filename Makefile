.PHONY: run run-persistent

run:
	docker build -t methys .
	docker run -it --init --rm \
		-p 4096:4096 \
		-e GITLAB_TOKEN=test \
		-e OPENCODE_SERVER_PASSWORD=incident \
		methys

run-persistent:
	docker build -t methys .
	docker run -it --init --rm \
		-p 4096:4096 \
		-v methys-opencode:/root/.opencode \
		-e GITLAB_TOKEN=test \
		-e OPENCODE_SERVER_PASSWORD=incident \
		methys
