.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1960-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1960 demo
grafico:
	./bin/ara1960 grafico assets/grafico.svg
serve:
	./bin/ara1960 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1960 grafico /tmp/ara1960-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1960-grafico-check.svg
	./bin/ara1960 demo > /dev/null
	./bin/ara1960 week exemplo/week.json > /dev/null
clean:
	rm -f bin/.ara1960-bin
