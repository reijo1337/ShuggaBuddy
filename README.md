# ShuggaBuddy

[![Build](https://github.com/reijo1337/ShuggaBuddy/actions/workflows/build.yml/badge.svg)](https://github.com/reijo1337/ShuggaBuddy/actions/workflows/build.yml)
[![Tests](https://github.com/reijo1337/ShuggaBuddy/actions/workflows/test.yml/badge.svg)](https://github.com/reijo1337/ShuggaBuddy/actions/workflows/test.yml)
[![E2e](https://github.com/reijo1337/ShuggaBuddy/actions/workflows/e2e.yml/badge.svg)](https://github.com/reijo1337/ShuggaBuddy/actions/workflows/e2e.yml)

Telegram-бот — карманный помощник для людей с сахарным диабетом 1 типа.

Ключевая идея: бот не заменяет врача, но существенно снижает когнитивную нагрузку на пациента — освобождает от ручного ведения записей,
помогает «на месте» оценить еду и подобрать дозу, выявляет паттерны в данных и своевременно предупреждает о рисках.

## Ключевые принципы

* Простота использования — минимум шагов для записи любого события
* Персонализация — бот учитывается индивидуальные настройки: ИЧ, КИ, целевой диапазон
* Прозрачность рекомендаций — бот объясняет логику каждого расчёта
* Безопасность — все рекомендации сопровождаются оговоркой о консультации с врачом
* LLM-центричность — ключевые смысловые задачи выполняет языковая модель

## Стек

- Go 1.25+
- PostgreSQL 14+
- [goose](https://github.com/pressly/goose) — для миграций

## Запуск

### 1. Создание базы данных

```bash
createdb shuggabuddy
```

### 2. Настройка окружения

```bash
cp .env.example .env
# Заполни TELEGRAM_BOT_TOKEN и DATABASE_URL
```

### 3. Применение миграций

```bash
# Установка goose (если ещё не установлен)
go install github.com/pressly/goose/v3/cmd/goose@latest

# Применение миграций
make migrate
```

### 4. Запуск бота

```bash
make run
```

## Разработка по спецификациям

Сценарии бота и их связи с тестами описаны в [OpenSpec](openspec/specs/).
Порядок работы и пример изменения есть в [SDD.md](SDD.md).
Для проверок нужны Go, Docker и Node.js 22 с npm.

```bash
make spec-status             # сводка покрытия
make spec-cover cap=glucose  # сценарии и тесты одного раздела
make spec-check              # проверка спецификаций и изменений кода
make pre-push                # полная проверка перед отправкой
make install-hooks           # по желанию, автоматическая проверка в этом клоне
```

## Тесты

```bash
make test
```
