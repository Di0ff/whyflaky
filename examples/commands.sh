#!/bin/bash

echo "=== WhyFlaky Command Examples ==="

echo -e "\n## INIT ##"
echo "whyflaky init"

echo -e "\n## DIAGNOSE ##"
echo "whyflaky diagnose src/auth/login.test.js"
echo "whyflaky diagnose src/tests/ --framework pytest"
echo "whyflaky diagnose test.js --ai --output html"

echo -e "\n## FIX (Auto-Fix Flaky Patterns) ##"
echo "whyflaky fix test.js --dry-run"
echo "whyflaky fix test.js --mode conservative"
echo "whyflaky fix test.js --interactive --validate"

echo -e "\n## WATCH (Real-Time Monitoring) ##"
echo "whyflaky watch ."
echo "whyflaky watch src/tests/ --notify"
echo "whyflaky watch tests/ --threshold 3"

echo -e "\n## CONFIG ##"
echo "whyflaky config show"
echo "whyflaky config validate"

echo -e "\n## HISTORY ##"
echo "whyflaky history list"
echo "whyflaky history show test.js"

echo -e "\n## VERSION ##"
echo "whyflaky version"