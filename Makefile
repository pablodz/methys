.PHONY: run run-persistent

run:
	docker build -t methys .
	docker run -it --init --rm \
		-p 4096:4096 \
		-p 4097:4097 \
		-e OPENCODE_SERVER_PASSWORD=incident \
		-e SYNC_REPOS="" \
		methys

run-persistent:
	docker build -t methys .
	docker run -it --init --rm \
		-p 4096:4096 \
		-p 4097:4097 \
		-v methys-opencode:/root/.opencode \
		-e KUBECONFIG_CONTENT=$$(cat ../path/to/kubeconfig) \
		-e GITLAB_TOKEN=test \
		-e OPENCODE_SERVER_PASSWORD=incident \
		methys
