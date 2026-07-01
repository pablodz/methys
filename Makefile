.PHONY: run

run:
	docker build -t methys .
	docker run -it --init --rm \
		-p 4096:4096 \
		-e GITLAB_TOKEN=test \
		-e OPENCODE_SERVER_PASSWORD=incident \
		methys
