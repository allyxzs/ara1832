.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1832-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1832 demo
grafico:
	./bin/ara1832 grafico assets/grafico.svg
serve:
	./bin/ara1832 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1832 grafico /tmp/ara1832-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1832-grafico-check.svg
	./bin/ara1832 demo > /dev/null
	./bin/ara1832 shoot exemplo/plano.json > /dev/null
clean:
	rm -f bin/.ara1832-bin
