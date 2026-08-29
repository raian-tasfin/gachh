DIR_BIN = $(HOME)/.bin
DIR_FISH_COMPLETION = $(HOME)/.config/fish/completions
PATH_FISH_COMPLETION = $(DIR_FISH_COMPLETION)/gachh.fish

.PHONY: install uninstall

install: | $(DIR_BIN) $(DIR_FISH_COMPLETION)
	go mod tidy
	go build
	cp gachh $(DIR_BIN)
	./gachh completion fish > $(PATH_FISH_COMPLETION)

uninstall:
	rm -r $(DIR_BIN)/gachh
	rm -r $(PATH_FISH_COMPLETION)

$(DIR_BIN):
	mkdir -p $@

$(DIR_FISH_COMPLETION):
	mkdir -p $@


