
BIN_OUTPUT_PATH = bin/$(shell uname -s)-$(shell uname -m)

TAGS = $(shell sh etc/gotags.sh)

binsetup:
	mkdir -p ${BIN_OUTPUT_PATH}

goformat:
	go install golang.org/x/tools/cmd/goimports
	gofmt -s -w .
	goimports -w -local=go.aegonrobots.com/robotcore `go list -f '{{.Dir}}' ./... | grep -Ev "proto"`

format: goformat
	clang-format -i --style="{BasedOnStyle: Google, IndentWidth: 4}" `find samples utils -iname "*.cpp" -or -iname "*.h" -or -iname "*.ino"`

setup:
	bash etc/setup.sh

build: buf build-web build-go

build-go:
	go build $(TAGS) ./...

build-web:
	cd robot/web/frontend && npm install && npx webpack

buf:
	buf lint
	buf generate
	buf generate --template buf.web.gen.yaml buf.build/beta/googleapis

lint: goformat
	go install google.golang.org/protobuf/cmd/protoc-gen-go \
      google.golang.org/grpc/cmd/protoc-gen-go-grpc \
      github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway \
      github.com/pseudomuto/protoc-gen-doc/cmd/protoc-gen-doc
	buf lint
	go install github.com/edaniels/golinters/cmd/combined
	go install github.com/golangci/golangci-lint/cmd/golangci-lint
	go install github.com/polyfloyd/go-errorlint
	go list -f '{{.Dir}}' ./... | grep -v gen | grep -v proto | xargs go vet -vettool=`go env GOPATH`/bin/combined
	go list -f '{{.Dir}}' ./... | grep -v gen | grep -v proto | xargs `go env GOPATH`/bin/go-errorlint -errorf
	go list -f '{{.Dir}}' ./... | grep -v gen | grep -v proto | xargs go run github.com/golangci/golangci-lint/cmd/golangci-lint run -v

cover:
	(trap 'kill 0' INT;\
		go test -race -coverprofile=coverage.txt `go list ./... | grep -Ev "go.aegonrobots.com/robotcore/(vision|rimage)"` &\
		go test -coverprofile=coverage2.txt go.aegonrobots.com/robotcore/vision/... go.aegonrobots.com/robotcore/rimage/...)
	sed '1d' coverage2.txt >> coverage.txt

test:
	(trap 'kill 0' INT;\
		go test -race `go list ./... | grep -Ev "go.aegonrobots.com/robotcore/(vision|rimage)"` &\
		go test go.aegonrobots.com/robotcore/vision/... go.aegonrobots.com/robotcore/rimage/...)

testpi:
	sudo go test $(TAGS) -race -coverprofile=coverage.txt go.aegonrobots.com/robotcore/board/pi

dockerlocal:
	docker build -f Dockerfile.fortest -t 'echolabs/robotcoretest:latest' .

docker: dockerlocal
	docker push 'echolabs/robotcoretest:latest'

python-macos:
	sudo mkdir -p /usr/local/lib/pkgconfig
	sudo cp etc/darwin/python-2.7.pc /usr/local/lib/pkgconfig/

server:
	go build $(TAGS) -o $(BIN_OUTPUT_PATH)/server robot/cmd/server/main.go

deb-server: server
	rm -rf etc/packaging/work/
	mkdir etc/packaging/work/
	cp -r etc/packaging/aegn-server-0.1/ etc/packaging/work/
	install -D $(BIN_OUTPUT_PATH)/server etc/packaging/work/aegn-server-0.1/usr/bin/aegn-server
	install -m 644 -D robot/web/runtime-shared/templates/* --target-directory=etc/packaging/work/aegn-server-0.1/usr/share/aegn/templates/
	install -m 644 -D robot/web/runtime-shared/static/* --target-directory=etc/packaging/work/aegn-server-0.1/usr/share/aegn/static/
	cd etc/packaging/work/aegn-server-0.1/ \
	&& dch -v 0.1+`date -u '+%Y%m%d%H%M'` "Auto-build from commit `git log --pretty=format:'%h' -n 1`" \
	&& dch -r aegn \
	&& dpkg-buildpackage -us -uc -b \

deb-install: deb-server
	sudo dpkg -i etc/packaging/work/aegn-server_0.1+*.deb

boat: samples/boat1/cmd.go
	go build $(TAGS) -o $(BIN_OUTPUT_PATH)/boat samples/boat1/cmd.go

