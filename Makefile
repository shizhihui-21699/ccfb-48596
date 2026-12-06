.PHONY: help install-web build-web test vet build run clean

help:
	@echo "make install-web  安装前端依赖"
	@echo "make build-web    构建 Vue 到 web/dist（Go 会 embed）"
	@echo "make test         运行全部 Go 测试"
	@echo "make vet          go vet"
	@echo "make build        编译服务到 bin/aqua-server"
	@echo "make run          直接 go run .（需已有 web/dist）"

install-web:
	cd web && npm install --no-audit --no-fund

build-web:
	cd web && npm run build

test:
	go test -count=1 ./...

vet:
	go vet ./...

build:
	go build -o bin/aqua-server .

run:
	go run . -addr :8080

clean:
	rm -rf bin
