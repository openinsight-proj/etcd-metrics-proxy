PROJECT := etcd-metrics-proxy
ORG ?= openinsight-proj
REG ?= quay.io
TAG ?= 0.6.0
IMAGE ?= $(REG)/$(ORG)/$(PROJECT):$(TAG)
PLATFORMS ?= linux/amd64,linux/arm64,linux/s390x,linux/ppc64le

.PHONY: build check test tidy image/build image/buildx image/push
build:
	CGO_ENABLED=0 GOOS=linux go build -trimpath -o $(PROJECT) .

check:
	go vet ./...

test:
	go test -race -cover ./...

tidy:
	go mod tidy

image/build:
	docker build --tag $(IMAGE) .

image/buildx:
	docker buildx build --platform $(PLATFORMS) --tag $(IMAGE) --push .

image/push:
	docker push $(IMAGE)
