.PHONY: build-win integration-test

build-win:
	go test -v ./...
# 	gate_ws
	cd app/cmd/gate_ws && goversioninfo versioninfo.json
	go build -o gate_ws.exe ./app/cmd/gate_ws
	rm -f app/cmd/gate_ws/resource.syso
	
integration-test:
	WS_WAIT_SECONDS=6 go test -count=1 -p=1 -tags=integration ./... -v 2>&1
	