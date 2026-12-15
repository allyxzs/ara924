.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara924-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara924 demo

grafico:
	./bin/ara924 grafico assets/grafico.svg

serve:
	./bin/ara924 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara924 grafico /tmp/ara924-grafico-check.svg
	diff assets/grafico.svg /tmp/ara924-grafico-check.svg
	./bin/ara924 demo > /dev/null
	./bin/ara924 analisar exemplo/estudos.csv > /dev/null

clean:
	rm -f bin/.ara924-bin
