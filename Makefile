.PHONY: run run-persistent

run:
	docker build -t methys .
	docker run -it --init --rm \
		-p 4096:4096 \
		-p 4097:4097 \
		-e GITLAB_TOKEN=test \
		-e OPENCODE_SERVER_PASSWORD=incident \
		methys

# KUBECONFIG_CONTENT se pasa con $$(cat ...) para archivos efímeros.
# Si no se pasa, usa el que tenga el volumen montado en /root/.kube/config.
# En runtime, abre http://localhost:4097 para actualizar kubeconfig vía web.
run-persistent:
	docker build -t methys .
	docker run -it --init --rm \
		-p 4096:4096 \
		-p 4097:4097 \
		-v methys-opencode:/root/.opencode \
		-e KUBECONFIG_CONTENT=$$(cat ../vps-deploy/kubeconfig) \
		-e GITLAB_TOKEN=test \
		-e OPENCODE_SERVER_PASSWORD=incident \
		methys
