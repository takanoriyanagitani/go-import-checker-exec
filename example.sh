#!/bin/sh

export ENV_PASS_TO_CHECKER=./sample.d/unsafe.sh
export ENV_PASS_TO_CHECKER=./sample.d/check.sh

report_json() {
	./cmd/import-checker-exec/import-checker-exec \
		-json \
		./... |
		jq
}

report() {
	./cmd/import-checker-exec/import-checker-exec \
		./...
}

report
