#!/bin/bash

echo "=== WhyFlaky Watch Command Examples ==="

echo -e "\n1. Watch current directory:"
echo "whyflaky watch ."

echo -e "\n2. Watch specific directories:"
echo "whyflaky watch src/tests/ tests/"

echo -e "\n3. Watch with desktop notifications:"
echo "whyflaky watch src/tests/ --notify"

echo -e "\n4. Watch with threshold (only report if >= 3 patterns):"
echo "whyflaky watch . --threshold 3"

echo -e "\n5. Watch with specific framework:"
echo "whyflaky watch tests/ --framework pytest"

echo -e "\n6. Watch with custom config:"
echo "whyflaky watch . --config .whyflaky.custom.yaml"

echo -e "\n=== Common Workflows ==="

echo -e "\n1. Development workflow:"
echo "# Terminal 1: Run your tests"
echo "npm test -- --watch"
echo ""
echo "# Terminal 2: Watch for flaky patterns"
echo "whyflaky watch src/ --notify"

echo -e "\n2. TDD workflow:"
echo "# Write tests, get instant feedback on flakiness"
echo "whyflaky watch tests/ --threshold 1 --notify"

echo -e "\n3. Python development:"
echo "whyflaky watch tests/ --framework pytest --notify"

echo -e "\n4. Playwright development:"
echo "whyflaky watch e2e/ --framework playwright --notify"