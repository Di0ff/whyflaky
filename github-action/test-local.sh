#!/bin/bash
set -e

echo "Building whyflaky binary..."
go build -o whyflaky ../cmd/agent

echo ""
echo "Testing entrypoint.sh with example tests..."
echo ""

SCRIPT_DIR="$PWD"
export PATH="$SCRIPT_DIR:$PATH"
export GITHUB_OUTPUT="/tmp/github-output-test.txt"
rm -f "$GITHUB_OUTPUT"
touch "$GITHUB_OUTPUT"

cd ../examples/jest-example
bash ../../github-action/entrypoint.sh \
  "jest" \
  "anthropic" \
  "fake-api-key" \
  "" \
  "" \
  "0.05" \
  "false" \
  "false" \
  "."

echo ""
echo "GitHub Action outputs:"
cat "$GITHUB_OUTPUT"

echo ""
echo "Test complete!"
