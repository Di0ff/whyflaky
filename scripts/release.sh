#!/bin/bash

# WhyFlaky Release Script
# This script builds multi-platform binaries and prepares a GitHub release

set -e

VERSION=${1:-"v0.1.0-beta"}
REPO_NAME="whyflaky"
OUTPUT_DIR="dist"

echo "========================================="
echo "WhyFlaky Release Builder"
echo "========================================="
echo "Version: $VERSION"
echo "Output directory: $OUTPUT_DIR"
echo ""

# Clean previous builds
echo "Cleaning previous builds..."
rm -rf "$OUTPUT_DIR"
mkdir -p "$OUTPUT_DIR"

# Build information
BUILD_DATE=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
GIT_COMMIT=$(git rev-parse --short HEAD 2>/dev/null || echo "unknown")
GIT_BRANCH=$(git rev-parse --abbrev-ref HEAD 2>/dev/null || echo "unknown")

LDFLAGS="-X main.Version=$VERSION -X main.BuildDate=$BUILD_DATE -X main.GitCommit=$GIT_COMMIT"

echo "Build info:"
echo "  Version: $VERSION"
echo "  Commit: $GIT_COMMIT"
echo "  Branch: $GIT_BRANCH"
echo "  Date: $BUILD_DATE"
echo ""

# Platforms to build for
declare -a platforms=(
    "linux/amd64"
    "linux/arm64"
    "darwin/amd64"
    "darwin/arm64"
    "windows/amd64"
)

echo "Building for ${#platforms[@]} platforms..."
echo ""

# Build for each platform
for platform in "${platforms[@]}"; do
    IFS='/' read -r GOOS GOARCH <<< "$platform"

    output_name="$REPO_NAME-$GOOS-$GOARCH"
    if [ "$GOOS" = "windows" ]; then
        output_name="${output_name}.exe"
    fi

    echo "Building $output_name..."

    GOOS=$GOOS GOARCH=$GOARCH go build \
        -ldflags "$LDFLAGS" \
        -o "$OUTPUT_DIR/$output_name" \
        ./cmd/agent

    # Create checksums
    (cd "$OUTPUT_DIR" && shasum -a 256 "$output_name" > "$output_name.sha256")

    echo "  ✓ Built: $output_name"
done

echo ""
echo "========================================="
echo "Build Summary"
echo "========================================="

# List all built files with sizes
ls -lh "$OUTPUT_DIR" | tail -n +2 | awk '{print "  " $9 " (" $5 ")"}'

echo ""
echo "========================================="
echo "Release Preparation Complete!"
echo "========================================="
echo ""
echo "Next steps:"
echo "1. Test binaries in dist/ directory"
echo "2. Create GitHub release: gh release create $VERSION"
echo "3. Upload binaries: gh release upload $VERSION dist/*"
echo ""
echo "Quick test commands:"
echo "  ./dist/whyflaky-darwin-arm64 --version"
echo "  ./dist/whyflaky-linux-amd64 --version"
echo ""

# Create release notes template
cat > "$OUTPUT_DIR/RELEASE_NOTES.md" << EOF
# WhyFlaky $VERSION - Beta Release

## 🎉 What's New

This is the first beta release of WhyFlaky - AI-powered flaky test diagnostics!

### ✨ Features

- **Pattern Detection**: 15 built-in detectors for common flaky test patterns
  - Timing issues (setTimeout, hardcoded delays)
  - Race conditions (async/await, Promise handling)
  - Network flakiness (unmocked API calls)
  - Randomness (Math.random, Date.now, UUID)

- **AI Analysis**: Powered by Anthropic Claude 3.5 Haiku
  - Root cause identification
  - Code-specific recommendations
  - Confidence scores for each issue

- **BYOK Mode (100% Free)**:
  - Bring Your Own Anthropic Key
  - \$5 free credit = ~150 analyses
  - No subscription required
  - Privacy-first: all data stays local

- **Framework Support**:
  - ✅ Jest (JavaScript/TypeScript)
  - ✅ Pytest (Python)

- **Multiple Output Formats**:
  - Terminal (colorized, readable)
  - HTML (interactive report)
  - JSON (CI/CD integration)

- **GitHub Action**:
  - Automatic flaky test detection in CI
  - PR comments with analysis results
  - BYOK mode support

### 📦 Installation

#### macOS (Apple Silicon)
\`\`\`bash
curl -L https://github.com/Di0ff/whyflaky/releases/download/$VERSION/whyflaky-darwin-arm64 -o whyflaky
chmod +x whyflaky
sudo mv whyflaky /usr/local/bin/
\`\`\`

#### macOS (Intel)
\`\`\`bash
curl -L https://github.com/Di0ff/whyflaky/releases/download/$VERSION/whyflaky-darwin-amd64 -o whyflaky
chmod +x whyflaky
sudo mv whyflaky /usr/local/bin/
\`\`\`

#### Linux (x86_64)
\`\`\`bash
curl -L https://github.com/Di0ff/whyflaky/releases/download/$VERSION/whyflaky-linux-amd64 -o whyflaky
chmod +x whyflaky
sudo mv whyflaky /usr/local/bin/
\`\`\`

#### Windows
Download \`whyflaky-windows-amd64.exe\` and add to PATH.

### 🚀 Quick Start

\`\`\`bash
# 1. Get your Anthropic API key (includes \$5 free credit)
# Visit: https://console.anthropic.com

# 2. Set up environment
export ANTHROPIC_API_KEY='sk-ant-...'

# 3. Initialize config
whyflaky init

# 4. Diagnose a flaky test
whyflaky diagnose src/auth/login.test.js --ai

# 5. Generate HTML report
whyflaky diagnose test.js --ai --output html --save
\`\`\`

### 💰 Cost Estimation (BYOK)

- Small test (~200 lines): \$0.01-0.02 per analysis
- Medium test (~500 lines): \$0.03-0.05 per analysis
- Large test (~1000 lines): \$0.05-0.10 per analysis

**Average: \$0.03 per analysis**

With Anthropic's \$5 free credit, you get ~150 free analyses!

### 📊 Example Output

\`\`\`
🔍 Diagnosing flaky test: login.test.js

✓ Found test: Login functionality > should login successfully
✓ Detected 5 potential issues

📊 Detected 5 potential issues:

1. 🔴 Math.random() used - generates non-deterministic values (95%)
   Lines: [17]
   Evidence: const sessionId = Math.random().toString(36);

2. 🔴 setTimeout - timing issue (90%)
   Lines: [3]
   Evidence: setTimeout(() => { expect(true).toBe(true); }, 1000);

3. 🔴 External API without mocking (90%)
   Lines: [8]
   Evidence: fetch('https://api.example.com/login')

💡 Recommendations:
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
1. Eliminate randomness - Seed random generators or use fixed test data
2. Fix timing dependencies - Use waitFor or jest.useFakeTimers()
3. Mock network calls - Use jest.mock() or MSW
\`\`\`

### 🐛 Known Issues

- Limited to Jest and Pytest (more frameworks in development)

### 🔮 Coming Soon

- Local history tracking improvements
- Real flaky scores from CI data
- Order dependency detection
- CI cost estimation
- Support for Playwright, Cypress, Go testing

### 📝 Feedback

This is a beta release! Please report issues and feedback:
- 🐛 Bug reports: https://github.com/Di0ff/whyflaky/issues
- 💬 Discussions: https://github.com/Di0ff/whyflaky/discussions
- 📧 Email: hello@whyflaky.dev

### 📄 Documentation

- README: https://github.com/Di0ff/whyflaky#readme
- Contributing: https://github.com/Di0ff/whyflaky/blob/main/CONTRIBUTING.md
- Examples: https://github.com/Di0ff/whyflaky/tree/main/examples

### 🙏 Acknowledgments

Built with ❤️ using Go and powered by Anthropic Claude AI.

---

**Full Changelog**: https://github.com/Di0ff/whyflaky/commits/$VERSION
EOF

echo "Release notes template created: $OUTPUT_DIR/RELEASE_NOTES.md"
echo ""
echo "Done! 🎉"
