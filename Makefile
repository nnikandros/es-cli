SHELL:=/bin/bash
ES_FIELDS_YAML:=es_fields.yaml
.PHONY: test clean build build-static



build:
	@cp $(ES_FIELDS_YAML) ./cmd/$(ES_FIELDS_YAML)
	@go build -o $(HOME)/.local/bin/es
	@rm ./cmd/$(ES_FIELDS_YAML)


build-static:
	@cp $(ES_FIELDS_YAML) ./cmd/$(ES_FIELDS_YAML)
	@CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o $(HOME)/.local/bin/es
	@rm ./cmd/$(ES_FIELDS_YAML)
	
clean:
	@rm ./bin/es


unit-test:
	@go test ./test/

integration-test:
	@go test ./test -tags=integration
