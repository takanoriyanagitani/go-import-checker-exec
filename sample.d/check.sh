#!/bin/sh

cat /dev/stdin |
	jq -c '.imports.[]' |
	jq -c '.path' |
	jq -c 'select("os" == .value)' |
	jq -c '{
		pos: .value_pos,
		end: 0,
		category: "os-finder",
		message: "os imported",
		url: "",
		suggested_fixes: [],
		related: [],
	}'
