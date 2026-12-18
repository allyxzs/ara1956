.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1956-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1956 demo
grafico:
	./bin/ara1956 grafico assets/grafico.svg
serve:
	./bin/ara1956 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1956 grafico /tmp/ara1956-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1956-grafico-check.svg
	./bin/ara1956 demo > /dev/null
	./bin/ara1956 temperatures exemplo/temperatures.json > /dev/null
clean:
	rm -f bin/.ara1956-bin
