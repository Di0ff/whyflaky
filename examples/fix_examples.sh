#!/bin/bash

echo "=== WhyFlaky Fix Command Examples ==="

echo -e "\n1. Preview fixes without applying (dry-run):"
echo "whyflaky fix src/auth/login.test.js --dry-run"

echo -e "\n2. Apply conservative fixes (high confidence only, >0.8):"
echo "whyflaky fix src/auth/login.test.js --mode conservative"

echo -e "\n3. Apply aggressive fixes (all detected patterns):"
echo "whyflaky fix src/auth/login.test.js --mode aggressive"

echo -e "\n4. Interactive mode (confirm each fix):"
echo "whyflaky fix src/auth/login.test.js --interactive"

echo -e "\n5. Apply fixes and validate with tests:"
echo "whyflaky fix src/auth/login.test.js --validate"

echo -e "\n6. Fix with specific framework:"
echo "whyflaky fix tests/test_auth.py --framework pytest"

echo -e "\n7. Fix with custom config:"
echo "whyflaky fix src/test.js --config .whyflaky.custom.yaml"

echo -e "\n=== Common Workflows ==="

echo -e "\n1. Safe workflow (preview → review → apply → validate):"
echo "whyflaky fix test.js --dry-run           # Preview"
echo "whyflaky fix test.js --mode conservative # Apply safe fixes"
echo "whyflaky fix test.js --validate          # Validate with tests"

echo -e "\n2. Interactive workflow:"
echo "whyflaky fix test.js --interactive --validate  # Review each fix + validate"

echo -e "\n3. Aggressive workflow (use with caution):"
echo "whyflaky fix test.js --mode aggressive --validate  # Fix all + validate"