# WhyFlaky

AI-инструмент для диагностики нестабильных (flaky) тестов.

Анализирует код тестов, находит паттерны нестабильности и предлагает исправления с использованием AI.

## Возможности

- **15+ детекторов паттернов** — timing issues, race conditions, network flakiness, randomness
- **AI-анализ** — Anthropic Claude, OpenAI GPT, Ollama (локально), OpenRouter
- **Авто-исправления** — консервативный и агрессивный режимы
- **Real-time мониторинг** — watch режим для разработки
- **Поддержка фреймворков** — Jest, Pytest, Go testing, Playwright

## Быстрый старт

### 1. Установка

**Из исходников (требуется Go 1.24+):**

```bash
git clone https://github.com/Di0ff/whyflaky.git
cd whyflaky
go build -o whyflaky ./cmd/agent
sudo mv whyflaky /usr/local/bin/
```

**Проверка установки:**

```bash
whyflaky version
```

### 2. Настройка API ключа

**Вариант A: Anthropic (рекомендуется)**
```bash
export ANTHROPIC_API_KEY='sk-ant-...'
# Получить ключ: https://console.anthropic.com
# $5 бесплатно = ~150 анализов
```

**Вариант B: Ollama (бесплатно, локально)**
```bash
# Установить: https://ollama.com/download
ollama pull llama3.2
# API ключ не нужен
```

**Вариант C: OpenAI**
```bash
export OPENAI_API_KEY='sk-...'
# Получить ключ: https://platform.openai.com
```

### 3. Использование

```bash
# Создать конфиг
whyflaky init

# Диагностировать тест
whyflaky diagnose src/auth/login.test.js

# С AI-анализом
whyflaky diagnose src/auth/login.test.js --ai

# HTML отчёт
whyflaky diagnose src/auth/login.test.js --ai --output html --save

# Авто-исправление (dry-run)
whyflaky fix src/auth/login.test.js --dry-run

# Авто-исправление (применить)
whyflaky fix src/auth/login.test.js --mode conservative --validate

# Watch режим
whyflaky watch src/tests/ --notify
```

## Команды

### diagnose

Анализ нестабильного теста.

```bash
whyflaky diagnose <test-file> [flags]

# Примеры
whyflaky diagnose src/auth/login.test.js
whyflaky diagnose tests/test_auth.py --framework pytest
whyflaky diagnose src/auth/login.test.js --ai --output html
whyflaky diagnose src/auth/login.test.js --api-key sk-ant-...
```

**Флаги:**
- `--framework, -f` — фреймворк (jest, pytest, go, playwright)
- `--output, -o` — формат (terminal, html, json)
- `--ai` — включить AI-анализ
- `--api-key` — API ключ провайдера
- `--save` — сохранить отчёт
- `--config, -c` — путь к конфигу

### fix

Автоматическое исправление паттернов.

```bash
whyflaky fix <test-file> [flags]

# Примеры
whyflaky fix src/auth/login.test.js --dry-run
whyflaky fix src/auth/login.test.js --mode conservative
whyflaky fix src/auth/login.test.js --mode aggressive --validate
whyflaky fix src/auth/login.test.js --interactive
```

**Флаги:**
- `--dry-run` — предпросмотр без применения
- `--mode` — режим (conservative, aggressive)
- `--validate` — запустить тесты после применения
- `--interactive` — подтверждать каждое исправление

### watch

Мониторинг файлов в реальном времени.

```bash
whyflaky watch <paths...> [flags]

# Примеры
whyflaky watch .
whyflaky watch src/tests/ --notify
whyflaky watch tests/ --threshold 3
```

**Флаги:**
- `--notify` — desktop уведомления
- `--threshold` — минимальное количество паттернов для отчёта
- `--framework, -f` — фреймворк

### history

Управление историей запусков тестов.

```bash
whyflaky history show <test-name> [--limit 20]
whyflaky history stats <test-name>
whyflaky history clean --older-than 90
```

### config

Управление конфигурацией.

```bash
whyflaky config show
whyflaky config validate
```

### ai

Управление AI кэшем и статистикой.

```bash
whyflaky ai stats
whyflaky ai stats --json
whyflaky ai cache show
whyflaky ai cache clear --yes
```

## Конфигурация

Создайте файл `.whyflaky.yaml` в корне проекта:

```yaml
version: "1.0"

project:
  name: "My Project"
  framework: "jest"

ai:
  provider: "anthropic"
  model: "claude-3-5-sonnet-20241022"
  fallbackModel: "claude-3-5-haiku-20241022"
  apiKey: "${ANTHROPIC_API_KEY}"
  maxTokens: 4096
  temperature: 0.7

collector:
  ciProvider: "local"
  logPath: "./test-results"
  gitAnalysis: true
  ciHistoryLimit: 10

patterns:
  timing:
    enabled: true
    minConfidence: 0.6
  race:
    enabled: true
    minConfidence: 0.5
  network:
    enabled: true
    minConfidence: 0.7
  random:
    enabled: true
    minConfidence: 0.6

output:
  format: "terminal"
  verbose: true
  saveReport: true
  reportDir: "./whyflaky-reports"
  colors: true
```

## AI провайдеры

| Провайдер | Модель | Стоимость | Получение ключа |
|-----------|--------|-----------|-----------------|
| **Anthropic** | claude-3-5-sonnet | ~$0.03/анализ | [console.anthropic.com](https://console.anthropic.com) |
| **OpenAI** | gpt-4o-mini | ~$0.01/анализ | [platform.openai.com](https://platform.openai.com) |
| **Ollama** | llama3.2 | Бесплатно | [ollama.com/download](https://ollama.com/download) |
| **OpenRouter** | разные | зависит от модели | [openrouter.ai](https://openrouter.ai) |

### Стоимость (BYOK режим)

- **Small тест** (~200 строк): $0.01-0.02 за анализ
- **Medium тест** (~500 строк): $0.03-0.05 за анализ
- **Large тест** (~1000 строк): $0.05-0.10 за анализ

**$5 бесплатный кредит Anthropic = ~150 анализов**

## Примеры

### Jest (JavaScript/TypeScript)

```bash
whyflaky diagnose examples/jest-example/login.test.js --ai
```

### Pytest (Python)

```bash
whyflaky diagnose examples/pytest-example/test_login.py --framework pytest --ai
```

### Go

```bash
whyflaky diagnose examples/go-example/flaky_test.go --framework go --ai
```

### Playwright

```bash
whyflaky diagnose examples/playwright-example/flaky.spec.ts --framework playwright --ai
```

Больше примеров в директории [`examples/`](examples/).

## Детектируемые паттерны

### Timing Issues
- `setTimeout` / `time.Sleep`
- Хардкод задержек
- Короткие таймауты
- `waitForTimeout` (Playwright)

### Race Conditions
- Async без await
- Missing Promise.all error handling
- Shared state между тестами
- Goroutines без синхронизации

### Network Flakiness
- Unmocked HTTP запросы
- External API вызовы
- Missing retry logic

### Randomness
- `Math.random()` / `random.random()`
- `Date.now()` / `time.Now()`
- `uuid.uuid4()` / `crypto.randomUUID()`
- Map iteration order (Go)

## Лицензия

MIT License — см. файл [LICENSE](LICENSE).

---

**Статус:** Beta  
**Версия:** 0.1.0  
**Язык:** Go 1.24+
