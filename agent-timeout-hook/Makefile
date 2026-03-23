.PHONY: test lint

test:
	bash -n agent-timeout.sh
	bash -n install.sh

lint:
	shellcheck agent-timeout.sh install.sh
