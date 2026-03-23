.PHONY: test lint

test:
	bash -n bg-task-limiter.sh
	bash -n install.sh

lint:
	shellcheck bg-task-limiter.sh install.sh
