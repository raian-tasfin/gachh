DIR_BIN = $(HOME)/.bin
DIR_FISH_COMPLETION = $(HOME)/.config/fish/completions
PATH_FISH_COMPLETION = $(DIR_FISH_COMPLETION)/gachh.fish
PATH_EXEC = gachh

.PHONY: install uninstall

install: | $(DIR_BIN) $(DIR_FISH_COMPLETION)
	go mod tidy
	go build
	cp gachh $(DIR_BIN)
	./gachh completion fish > $(PATH_FISH_COMPLETION)


build: 
	go build -o $(PATH_EXEC) .

uninstall:
	rm -r $(DIR_BIN)/gachh
	rm -r $(PATH_FISH_COMPLETION)

docs-realtime:
	doc2go -out www ./...
	python3 -m http.server 8000 -d www &
	watchexec -e go "doc2go -out www ./..."

$(DIR_BIN):
	mkdir -p $@

$(DIR_FISH_COMPLETION):
	mkdir -p $@


