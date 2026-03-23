.PHONY: test lint

test:
	bash -n permission-guard-pre.sh
	bash -n permission-guard-post.sh
	bash -n install.sh

lint:
	shellcheck permission-guard-pre.sh permission-guard-post.sh install.sh
