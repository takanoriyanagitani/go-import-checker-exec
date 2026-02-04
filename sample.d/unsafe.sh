#!/bin/sh

cat /dev/stdin |
	jq -c '.imports.[]' |
	jq -c '
		select(
			("unsafe" == .path.value)
			and (
				any(
					.comment.list.[];
					.text | contains("nolint")
				)
			)
		)
	' |
	jq -c '{
		pos: .path.value_pos,
		end: 0,
		category: "unsafe-finder",
		message: "hidden unsafe found",
		url: "",
		suggested_fixes: [],
		related: [],
	}'
