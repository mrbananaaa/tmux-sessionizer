.PHONY: run
run:
	@go build -o tmp/tmux-sessionizer . && ./tmp/tmux-sessionizer $(ARGS)
