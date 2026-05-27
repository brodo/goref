#!/bin/bash
# Block direct go build/go test invocations; enforce `task` usage.
# Supports both Copilot CLI (camelCase: toolArgs.command)
# and VS Code/Claude (snake_case: tool_input.command) payload formats.
INPUT=$(cat)

COMMAND=$(echo "$INPUT" | python3 -c "
import json, sys
d = json.load(sys.stdin)
cmd = (d.get('toolArgs') or d.get('tool_input') or {})
if isinstance(cmd, str):
    import json as j2
    cmd = j2.loads(cmd)
print(cmd.get('command', ''))
" 2>/dev/null)

deny() {
  python3 -c "import json,sys; print(json.dumps({'permissionDecision':'deny','permissionDecisionReason':sys.argv[1]}))" "$1"
  exit 0
}

if echo "$COMMAND" | grep -qE '(^|\s)go build(\s|$)'; then
  deny "Use \`task build\` instead of \`go build\`."
fi

if echo "$COMMAND" | grep -qE '(^|\s)go test\s+-run\s'; then
  deny "Use \`task test:single\` instead of \`go test -run TestNamePattern ./...\`."
fi

if echo "$COMMAND" | grep -qE '(^|\s)go test(\s|$)'; then
  deny "Use \`task test\` instead of \`go test\`."
fi
