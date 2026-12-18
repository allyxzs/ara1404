.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1404-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1404 demo
grafico:
	./bin/ara1404 grafico assets/grafico.svg
serve:
	./bin/ara1404 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1404 grafico /tmp/ara1404-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1404-grafico-check.svg
	./bin/ara1404 demo > /dev/null
	./bin/ara1404 find exemplo/sky.json > /dev/null
clean:
	rm -f bin/.ara1404-bin
