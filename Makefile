.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara652-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara652 demo

grafico:
	./bin/ara652 grafico assets/grafico.svg

serve:
	./bin/ara652 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara652 grafico /tmp/ara652-grafico-check.svg
	diff assets/grafico.svg /tmp/ara652-grafico-check.svg
	./bin/ara652 demo > /dev/null
	./bin/ara652 importar exemplo/importacao-exemplo.json > /dev/null

clean:
	rm -f bin/.ara652-bin
