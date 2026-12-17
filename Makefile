.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1116-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1116 demo
grafico:
	./bin/ara1116 grafico assets/grafico.svg
serve:
	./bin/ara1116 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1116 grafico /tmp/ara1116-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1116-grafico-check.svg
	./bin/ara1116 demo > /dev/null
	./bin/ara1116 guide exemplo/topicos.json > /dev/null
clean:
	rm -f bin/.ara1116-bin
