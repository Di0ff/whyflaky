#!/bin/bash
set -e

get_severity() {
  score=$1
  if awk "BEGIN {exit !($score < 0.1)}"; then
    echo "LOW"
  elif awk "BEGIN {exit !($score < 0.3)}"; then
    echo "MEDIUM"
  else
    echo "HIGH"
  fi
}

FRAMEWORK=$1
PROVIDER=$2
API_KEY=$3
MODEL=$4
TEST_PATTERN=$5
THRESHOLD=$6
CREATE_PR_COMMENT=$7
FAIL_ON_FLAKY=$8
WORKING_DIR=$9

echo "🔍 WhyFlaky Flaky Test Detection"
echo "================================"
echo "Framework: $FRAMEWORK"
echo "AI Provider: $PROVIDER"
echo "Working directory: $WORKING_DIR"
echo ""

cd "$WORKING_DIR"

if [ -z "$API_KEY" ] && [ "$PROVIDER" != "ollama" ]; then
  echo "❌ Error: API key must be provided for $PROVIDER"
  echo ""
  echo "Set one of these based on your provider:"
  echo "  - Anthropic: ANTHROPIC_API_KEY"
  echo "  - OpenAI: OPENAI_API_KEY"
  echo "  - OpenRouter: OPENROUTER_API_KEY"
  echo "  - Ollama: No API key needed (runs locally)"
  echo ""
  echo "Get your API key:"
  echo "  - Anthropic: https://console.anthropic.com"
  echo "  - OpenAI: https://platform.openai.com"
  echo "  - OpenRouter: https://openrouter.ai"
  exit 1
fi

if [ -z "$TEST_PATTERN" ]; then
  if [ "$FRAMEWORK" = "jest" ]; then
    TEST_PATTERN="**/*.test.{js,ts,jsx,tsx}"
  elif [ "$FRAMEWORK" = "pytest" ]; then
    TEST_PATTERN="**/test_*.py"
  elif [ "$FRAMEWORK" = "go" ]; then
    TEST_PATTERN="**/*_test.go"
  elif [ "$FRAMEWORK" = "playwright" ]; then
    TEST_PATTERN="**/*.spec.{js,ts}"
  else
    echo "❌ Error: Unknown framework: $FRAMEWORK"
    exit 1
  fi
fi

echo "🔎 Finding test files with pattern: $TEST_PATTERN"
TEST_FILES=()
while IFS= read -r -d '' file; do
  TEST_FILES+=("$file")
done < <(find . -type f \( -name "*.test.js" -o -name "*.test.ts" -o -name "test_*.py" -o -name "*_test.go" -o -name "*.spec.js" -o -name "*.spec.ts" \) -print0 2>/dev/null || true)

if [ ${#TEST_FILES[@]} -eq 0 ]; then
  echo "⚠️ No test files found matching pattern: $TEST_PATTERN"
  echo "flaky-count=0" >> $GITHUB_OUTPUT
  echo "has-flaky-tests=false" >> $GITHUB_OUTPUT
  exit 0
fi

echo "✅ Found ${#TEST_FILES[@]} test files"
echo ""

FLAKY_COUNT=0
REPORT_OUTPUT=""
DETAILED_RESULTS=""

for file in "${TEST_FILES[@]}"; do
  echo "📝 Analyzing: $file"

  WHYFLAKY_CMD="whyflaky diagnose \"$file\" --json --framework \"$FRAMEWORK\""

  if [ -n "$API_KEY" ]; then
    WHYFLAKY_CMD="$WHYFLAKY_CMD --api-key \"$API_KEY\""
  fi

  if RESULT=$(eval "$WHYFLAKY_CMD" 2>&2); then
    FLAKY_SCORE=$(echo "$RESULT" | jq -r '.flaky_score // 0' 2>/dev/null || echo "0")
    HAS_ISSUES=$(echo "$RESULT" | jq -r '.has_issues // false' 2>/dev/null || echo "false")

    if [ "$HAS_ISSUES" = "true" ] && awk "BEGIN {exit !($FLAKY_SCORE >= $THRESHOLD)}"; then
      FLAKY_COUNT=$((FLAKY_COUNT + 1))

      TEST_NAME=$(echo "$RESULT" | jq -r '.test_name // ""')
      PATTERNS=$(echo "$RESULT" | jq -r '.patterns | length' 2>/dev/null || echo "0")
      ROOT_CAUSE=$(echo "$RESULT" | jq -r '.analysis.root_cause // "Unknown"' 2>/dev/null || echo "Unknown")
      SUMMARY=$(echo "$RESULT" | jq -r '.analysis.summary // ""' 2>/dev/null || echo "")

      ORDER_DEPS=$(echo "$RESULT" | jq -r '.order_dependencies // [] | length' 2>/dev/null || echo "0")

      COST_PER_MONTH=$(echo "$RESULT" | jq -r '.cost_estimate.cost_per_month // 0' 2>/dev/null || echo "0")
      MONTHLY_RERUNS=$(echo "$RESULT" | jq -r '.cost_estimate.monthly_reruns // 0' 2>/dev/null || echo "0")

      SEVERITY=$(get_severity "$FLAKY_SCORE")
      if [ "$SEVERITY" = "HIGH" ]; then
        SEVERITY_BADGE="🔴 HIGH"
      elif [ "$SEVERITY" = "MEDIUM" ]; then
        SEVERITY_BADGE="🟡 MEDIUM"
      else
        SEVERITY_BADGE="🟢 LOW"
      fi

      REPORT_OUTPUT="${REPORT_OUTPUT}
### ❌ \`${file}\`

**Flaky Score**: ${FLAKY_SCORE} ${SEVERITY_BADGE}

${SUMMARY:+📝 **Summary**: ${SUMMARY}}

🎯 **Root Cause**: ${ROOT_CAUSE}
📊 **Patterns Found**: ${PATTERNS}"

      if [ "$ORDER_DEPS" -gt 0 ]; then
        REPORT_OUTPUT="${REPORT_OUTPUT}
🔗 **Order Dependencies**: ${ORDER_DEPS} detected"
      fi

      if awk "BEGIN {exit !($COST_PER_MONTH > 0)}"; then
        REPORT_OUTPUT="${REPORT_OUTPUT}
💰 **CI Cost Impact**: \$${COST_PER_MONTH}/month (${MONTHLY_RERUNS} reruns)"
      fi

      REPORT_OUTPUT="${REPORT_OUTPUT}

<details>
<summary>📋 View Full Analysis</summary>

\`\`\`json
${RESULT}
\`\`\`

</details>
"

      echo "  ⚠️  Flaky detected (score: $FLAKY_SCORE)"
    else
      echo "  ✅ No flaky patterns detected"
    fi
  else
    echo "  ⚠️  Analysis failed: $RESULT"
  fi

  echo ""
done

echo "flaky-count=$FLAKY_COUNT" >> $GITHUB_OUTPUT
if [ $FLAKY_COUNT -gt 0 ]; then
  echo "has-flaky-tests=true" >> $GITHUB_OUTPUT
else
  echo "has-flaky-tests=false" >> $GITHUB_OUTPUT
fi

if [ "$CREATE_PR_COMMENT" = "true" ] && [ -n "$GITHUB_EVENT_PATH" ]; then
  PR_NUMBER=$(jq -r '.pull_request.number // empty' "$GITHUB_EVENT_PATH")

  if [ -n "$PR_NUMBER" ] && [ $FLAKY_COUNT -gt 0 ]; then
    COMMENT_BODY="## 🔍 WhyFlaky Flaky Test Analysis

Found **${FLAKY_COUNT} flaky test(s)** in this PR 🚨

${REPORT_OUTPUT}

---

### 💡 Recommendations

- 🔧 Fix high-severity flaky tests first
- 📚 Check patterns documentation
- 🤖 Use \`whyflaky diagnose <test-file> --ai\` locally for deeper analysis

---

<sub>🤖 Powered by [WhyFlaky](https://github.com/whyflaky/whyflaky) (Open Source) | Analyzed ${#TEST_FILES[@]} test files using ${PROVIDER}</sub>"

    if command -v gh &> /dev/null; then
      echo "$COMMENT_BODY" | gh pr comment "$PR_NUMBER" --body-file -
      echo "✅ Posted comment to PR #$PR_NUMBER"
    else
      echo "⚠️  GitHub CLI not available, skipping PR comment"
    fi
  elif [ $FLAKY_COUNT -eq 0 ]; then
    if [ -n "$PR_NUMBER" ]; then
      SUCCESS_COMMENT="## ✅ WhyFlaky Flaky Test Analysis

No flaky tests detected in this PR! 🎉

Analyzed ${#TEST_FILES[@]} test files with no issues found.

---

<sub>🤖 Powered by [WhyFlaky](https://github.com/whyflaky/whyflaky) | Keep up the great work!</sub>"

      if command -v gh &> /dev/null; then
        echo "$SUCCESS_COMMENT" | gh pr comment "$PR_NUMBER" --body-file -
        echo "✅ Posted success comment to PR #$PR_NUMBER"
      fi
    fi
    echo "✅ No flaky tests found"
  fi
fi

echo ""
echo "================================"
echo "📊 Summary"
echo "================================"
echo "Test files analyzed: ${#TEST_FILES[@]}"
echo "Flaky tests found: $FLAKY_COUNT"
echo "AI Provider: $PROVIDER"
echo ""

if [ "$FAIL_ON_FLAKY" = "true" ] && [ $FLAKY_COUNT -gt 0 ]; then
  echo "❌ Failing workflow due to flaky tests (fail-on-flaky: true)"
  exit 1
fi

if [ $FLAKY_COUNT -gt 0 ]; then
  echo "⚠️  Flaky tests detected but workflow continues (fail-on-flaky: false)"
  exit 0
else
  echo "✅ No flaky tests detected"
  exit 0
fi