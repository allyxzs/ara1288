.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1288-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1288 demo
grafico:
	./bin/ara1288 grafico assets/grafico.svg
serve:
	./bin/ara1288 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1288 grafico "$${TMPDIR:-/tmp}/ara1288-grafico-check.svg"
	diff assets/grafico.svg "$${TMPDIR:-/tmp}/ara1288-grafico-check.svg"
	./bin/ara1288 demo > /dev/null
	./bin/ara1288 plan exemplo/tarefas.json > /dev/null
clean:
	rm -f bin/.ara1288-bin
