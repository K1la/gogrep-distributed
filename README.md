# Распределенная система grep

## Обзор

Реализована распределенная версия утилиты grep с поддержкой работы в многосерверном режиме. Система состоит из координатора, серверных узлов и клиентского интерфейса.

## Архитектура

## Структура проекта

```
├── cmd/
│   ├── coordinator/          # Координатор
│   ├── server/              # Серверные узлы
│   └── distributed-grep/    # Клиентский интерфейс
├── internal/
│   ├── distributed/         # Распределенная логика
│   └── grep/               # Основная логика grep
├── scripts/                 # Скрипты для тестирования
└── README.md               # Основная документация
```

### Компоненты системы

1. **Coordinator** (`cmd/coordinator`) - координатор, распределяющий задачи между серверами
2. **Server** (`cmd/server`) - серверные узлы, обрабатывающие части данных  
3. **Client** (`cmd/distributed-grep`) - клиентский интерфейс для выполнения поиска

### Особенности

- **Кворум**: Система требует ответа от N/2+1 серверов для успешного завершения
- **Отказоустойчивость**: Работает даже при отказе части серверов
- **Масштабируемость**: Легко добавлять новые серверы
- **Параллелизм**: Использует горутины для параллельной обработки
- **Совместимость**: Полная совместимость с оригинальным grep API

## Установка и запуск

### Сборка

```powershell
# Сборка всех компонентов
go build -o coordinator.exe ./cmd/coordinator
go build -o server.exe ./cmd/server
go build -o distributed-grep.exe ./cmd/distributed-grep
```

### Быстрый запуск

```powershell
# Автоматический запуск всей системы
.\start-system.ps1
```

### Ручной запуск

1. **Запуск координатора:**
```powershell
go run ./cmd/coordinator
```

2. **Запуск серверов (в отдельных терминалах):**
```powershell
go run ./cmd/server -id server-1 -address localhost:8081
go run ./cmd/server -id server-2 -address localhost:8082  
go run ./cmd/server -id server-3 -address localhost:8083
```

3. **Использование распределенного grep:**
```powershell
go run ./cmd/distributed-grep [OPTIONS] PATTERN [FILE]
```

## Примеры использования

### Базовые команды

```powershell
# Простой поиск с игнорированием регистра
go run ./cmd/distributed-grep -i hello sample.txt

# Поиск с номерами строк и контекстом
go run ./cmd/distributed-grep -n -C 1 -i hello sample.txt

# Подсчет совпадений
go run ./cmd/distributed-grep -c -i hello sample.txt

# Инвертированный поиск
go run ./cmd/distributed-grep -v error sample.txt

# Регулярное выражение
go run ./cmd/distributed-grep "a$" sample.txt

# Поиск из STDIN
Get-Content sample.txt | go run ./cmd/distributed-grep -n -i hello
```

### Результаты тестирования

```
Тест 1: Поиск 'hello' (игнорирование регистра)
Hello world
HELLO again

Тест 2: Поиск с номерами строк и контекстом
1:Hello world
2-alpha
--
5:HELLO again
6-delta

Тест 3: Подсчет совпадений
2

Тест 4: Инвертированный поиск
Hello world
alpha
beta
gamma
HELLO again
delta
no match
```

## API

### HTTP Endpoints

#### Coordinator (localhost:8080)

- `POST /distribute` - распределение задач
- `POST /register` - регистрация сервера
- `POST /unregister` - отмена регистрации сервера
- `GET /servers` - список серверов
- `POST /result` - отправка результата
- `GET /quorum?task_id=...` - ожидание кворума

#### Server (localhost:8081-8083)

- `POST /process` - обработка задачи
- `GET /health` - проверка здоровья
- `GET /status` - статус сервера
- `POST /register` - регистрация

## Конфигурация

### Координатор

```go
type CoordinatorConfig struct {
    ListenAddress string        // Адрес координатора
    Servers       []ServerInfo  // Список серверов
    Quorum        QuorumConfig  // Конфигурация кворума
    Timeout       time.Duration // Таймаут запросов
}
```

### Кворум

```go
type QuorumConfig struct {
    TotalServers int // Общее количество серверов
    Required     int // Требуемое количество (N/2+1)
}
```

## Мониторинг

### Проверка статуса серверов

```powershell
# Проверка через API
Invoke-RestMethod -Uri "http://localhost:8080/servers" -Method Get

# Или используйте скрипт
.\test-status-en.ps1
```

### Логи

Координатор и серверы выводят подробные логи:
- Регистрация серверов
- Обработка задач
- Ошибки и предупреждения

## Производительность

### Сравнение с обычным grep

Система показывает сопоставимую производительность с обычным grep при обработке небольших файлов. Преимущества распределенной версии проявляются при:

- Обработке больших файлов
- Высокой нагрузке
- Необходимости отказоустойчивости

### Бенчмарк

```powershell
# Запуск бенчмарка
.\scripts\benchmark.ps1
```

## Отладка

### Общие проблемы

1. **Порты заняты**: Используйте `netstat -ano | findstr ":808"` для проверки
2. **Серверы не регистрируются**: Проверьте доступность координатора
3. **Кодировка в PowerShell**: Выполните `chcp 65001`

### Полезные команды

```powershell
# Освобождение портов
taskkill /f /im go.exe

# Проверка портов
netstat -ano | findstr ":808"

# Установка кодировки
chcp 65001
```

