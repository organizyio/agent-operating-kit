.PHONY: check test lint setup verify-environment

check:
	python3 scripts/check_repository.py
	./scripts/aok validate
	go build -o /dev/null ./cmd/aok

test: check
	python3 -m unittest discover -s tests
	TMPDIR="$$(cd /tmp && pwd -P)" go test -p 1 ./...

lint:
	./scripts/precommit.sh run --all-files

setup:
	./scripts/bootstrap.sh

verify-environment:
	./scripts/verify-environment.sh --full
