.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1736-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1736 demo
grafico:
	./bin/ara1736 grafico assets/grafico.svg
serve:
	./bin/ara1736 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1736 grafico /tmp/ara1736-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1736-grafico-check.svg
	./bin/ara1736 demo > /dev/null
	./bin/ara1736 plan exemplo/equipe.json > /dev/null
clean:
	rm -f bin/.ara1736-bin
