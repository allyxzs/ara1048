.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1048-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1048 demo
grafico:
	./bin/ara1048 grafico assets/grafico.svg
serve:
	./bin/ara1048 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1048 grafico /tmp/ara1048-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1048-grafico-check.svg
	./bin/ara1048 demo > /dev/null
	./bin/ara1048 avaliar exemplo/entrada.json > /dev/null
clean:
	rm -f bin/.ara1048-bin
