.PHONY: test lint

SCRIPTS = keychain-backup.sh keychain-restore.sh install.sh

test:
	@for f in $(SCRIPTS); do bash -n $$f && echo "$$f: OK"; done

lint:
	shellcheck $(SCRIPTS)
