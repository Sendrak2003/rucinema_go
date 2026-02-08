# RuCinema Microservices Architecture

## Обзор

RuCinema - это микросервисная платформа для управления и просмотра фильмов и сериалов, построенная на Go с использованием gRPC для межсервисного взаимодействия.

## Структура проекта

```
rucinema/
├── proto/                      # Protocol Buffers определения
│   ├── auth/                   # Auth Service proto
│   ├── cinema/                 # Cinema Service proto
│   ├── rating/                 # Rating Service proto
│   └── user/                   # User Service proto
│
├── pkg/                        # Общие пакеты
│   └── pb/                     # Сгенерированный Go код из proto
│       ├── auth/
│       ├── cinema/
│       ├── rating/
│       └── user/
│
├── services/                   # Микросервисы
│   ├── gateway/                # API Gateway (REST → gRPC)
│   │   ├── cmd/                # Точка входа
│   │   ├── handlers/           # REST handlers
│   │   └── middleware/         # JWT, CORS, Rate Limiting
│   │
│   ├── auth/                   # Auth Service (port 50051)
│   │   ├── cmd/                # Точка входа
│   │   ├── domain/             # Бизнес-сущности и интерфейсы
│   │   ├── usecase/            # Бизнес-логика
│   │   ├── repository/         # Доступ к данным (PostgreSQL, Redis)
│   │   └── delivery/           # gRPC handlers
│   │       └── grpc/
│   │
│   ├── cinema/                 # Cinema Service (port 50052)
│   │   ├── cmd/
│   │   ├── domain/
│   │   ├── usecase/
│   │   ├── repository/
│   │   └── delivery/
│   │       └── grpc/
│   │
│   ├── rating/                 # Rating Service (port 50053)
│   │   ├── cmd/
│   │   ├── domain/
│   │   ├── usecase/
│   │   ├── repository/
│   │   └── delivery/
│   │       └── grpc/
│   │
│   └── user/                   # User Service (port 50054)
│       ├── cmd/
│       ├── domain/
│       ├── usecase/
│       ├── repository/
│       └── delivery/
│           └── grpc/
│
├── scripts/                    # Утилиты и скрипты
│   ├── generate-proto.sh       # Генерация Go кода из proto
│   ├── health-check.sh         # Health check скрипт
│   ├── init-env.sh             # Инициализация окружения
│   └── wait-for-services.sh    # Ожидание готовности сервисов
│
├── tests/                      # Интеграционные тесты
│   └── docker_environment_test.go
│
├── docs/                       # Документация
│   ├── ARCHITECTURE.md         # Этот файл
│   ├── DOCKER.md               # Docker документация
│   └── swagger/                # Swagger документация
│
├── .kiro/                      # Спецификации проекта
│   └── specs/
│       └── rucinema-microservices/
│           ├── requirements.md
│           ├── design.md
│           └── tasks.md
│
├── docker-compose.yml          # Docker Compose конфигурация
├── docker-compose.prod.yml     # Production конфигурация
├── Makefile                    # Команды для управления проектом
├── go.mod                      # Go модули
└── README.md                   # Основная документация
```

## Clean Architecture

Каждый микросервис следует принципам Clean Architecture с четырьмя слоями:

### 1. Domain Layer (domain/)

**Ответственность**: Бизнес-сущности и интерфейсы без внешних зависимостей

**Содержит**:
- Доменные модели (User, Movie, Rating, etc.)
- Интерфейсы репозиториев
- Интерфейсы use cases
- Бизнес-правила и валидация

**Правила**:
- ❌ НЕ зависит от внешних библиотек
- ❌ НЕ знает о базах данных, HTTP, gRPC
- ✅ Содержит только бизнес-логику
- ✅ Определяет интерфейсы для других слоев

**Пример**:
```go
// services/auth/domain/user.go
type User struct {
    ID           string
    Email        string
    PasswordHash string
    Role         UserRole
}

// services/auth/domain/repository.go
type UserRepository interface {
    Create(ctx context.Context, user *User) error
    GetByEmail(ctx context.Context, email string) (*User, error)
}
```

### 2. UseCase Layer (usecase/)

**Ответственность**: Бизнес-логика и оркестрация операций

**Содержит**:
- Реализация use cases
- Координация между репозиториями
- Бизнес-правила и валидация
- Обработка транзакций

**Правила**:
- ✅ Зависит только от domain интерфейсов
- ✅ Реализует бизнес-сценарии
- ❌ НЕ знает о деталях доставки (HTTP, gRPC)
- ❌ НЕ знает о деталях хранения (SQL, Redis)

**Пример**:
```go
// services/auth/usecase/auth_usecase.go
type authUseCase struct {
    userRepo    domain.UserRepository
    sessionRepo domain.SessionRepository
    jwtService  domain.JWTService
}

func (uc *authUseCase) Login(ctx context.Context, email, password string) (*domain.AuthResult, error) {
    // Бизнес-логика входа
}
```

### 3. Repository Layer (repository/)

**Ответственность**: Доступ к данным (PostgreSQL, Redis)

**Содержит**:
- Реализация интерфейсов репозиториев
- SQL запросы
- Redis операции
- Маппинг между БД и доменными моделями

**Правила**:
- ✅ Реализует domain интерфейсы
- ✅ Знает о деталях хранения данных
- ❌ НЕ содержит бизнес-логику
- ❌ НЕ знает о деталях доставки

**Пример**:
```go
// services/auth/repository/postgres/user_repository.go
type userRepository struct {
    db *sql.DB
}

func (r *userRepository) Create(ctx context.Context, user *domain.User) error {
    // SQL запрос для создания пользователя
}
```

### 4. Delivery Layer (delivery/)

**Ответственность**: Обработка входящих запросов (gRPC, REST)

**Содержит**:
- gRPC handlers
- REST handlers (только в Gateway)
- Маппинг между proto/REST и доменными моделями
- Валидация входных данных

**Правила**:
- ✅ Зависит от domain интерфейсов
- ✅ Преобразует запросы в вызовы use cases
- ❌ НЕ содержит бизнес-логику
- ❌ НЕ знает о деталях хранения

**Пример**:
```go
// services/auth/delivery/grpc/auth_handler.go
type authHandler struct {
    authUseCase domain.AuthUseCase
}

func (h *authHandler) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
    // Преобразование proto → domain
    // Вызов use case
    // Преобразование domain → proto
}
```

## SOLID Principles

### Single Responsibility Principle (SRP)
- Каждый UseCase отвечает за один бизнес-сценарий
- Каждый Repository отвечает за один тип данных
- Каждый Handler отвечает за один протокол

### Open/Closed Principle (OCP)
- Новые типы хранилищ добавляются через интерфейсы
- Новые протоколы добавляются через новые handlers
- Бизнес-логика расширяется без изменения существующего кода

### Liskov Substitution Principle (LSP)
- Все реализации Repository интерфейсов взаимозаменяемы
- Mock реализации для тестирования полностью совместимы

### Interface Segregation Principle (ISP)
- Интерфейсы разделены по функциональности (MovieReader, MovieWriter)
- Клиенты зависят только от используемых методов

### Dependency Inversion Principle (DIP)
- UseCase слой зависит от абстракций Repository
- Конкретные реализации внедряются через dependency injection

## Dependency Flow

```
Delivery Layer (gRPC/REST)
        ↓ (зависит от)
UseCase Layer (бизнес-логика)
        ↓ (зависит от)
Domain Layer (интерфейсы)
        ↑ (реализует)
Repository Layer (PostgreSQL/Redis)
```

## Сервисы

### API Gateway (port 8080)
- REST API для клиентов
- Маршрутизация к gRPC сервисам
- JWT валидация
- Rate limiting через Redis
- CORS поддержка
- Swagger документация

### Auth Service (port 50051)
- Аутентификация и авторизация
- Управление пользователями
- JWT токены с Redis сессиями
- Загрузка файлов профиля
- Распределенные блокировки Redis

### Cinema Service (port 50052)
- Управление фильмами
- Актеры, режиссеры, жанры
- Эпизоды и фрагменты
- Объявления и награды
- Кэширование в Redis
- Pub/Sub уведомления

### Rating Service (port 50053)
- Рейтинги фильмов (1-10)
- Отзывы и комментарии
- Вычисление средних рейтингов
- Предотвращение дублирования

### User Service (port 50054)
- Избранные фильмы
- История загрузок
- Статистика пользователя
- Экспорт данных

## Redis Usage

Redis используется как центральное хранилище для:

1. **Кэширование** (TTL 5 мин - 1 час):
   - Списки фильмов
   - Жанры и справочники
   - Детали фильмов

2. **Сессии** (TTL 24 часа):
   - JWT токены
   - Данные пользователей

3. **Rate Limiting** (TTL 1 час):
   - Счетчики по IP
   - Счетчики по пользователю

4. **Pub/Sub**:
   - Уведомления об изменениях фильмов
   - Межсервисная коммуникация

5. **Распределенные блокировки** (TTL 10-30 сек):
   - Критические операции
   - Предотвращение race conditions

## Тестирование

### Unit Tests
- Тестирование бизнес-логики в usecase слое
- Мокирование зависимостей
- Проверка граничных случаев

### Property-Based Tests
- Использование gopter
- Минимум 100 итераций
- Валидация универсальных свойств

### Integration Tests
- Использование testcontainers
- Тестирование с реальными PostgreSQL и Redis
- End-to-end сценарии

## Команды

```bash
# Proto generation
make proto-gen          # Генерация Go кода из proto
make proto-install      # Установка protoc плагинов
make proto-clean        # Удаление сгенерированного кода

# Dependencies
make deps               # Скачать зависимости
make deps-tidy          # Очистить зависимости

# Docker
make up                 # Запустить все сервисы
make down               # Остановить все сервисы
make logs               # Просмотр логов
make health             # Проверка здоровья сервисов

# Testing
make test               # Запустить все тесты
make test-property      # Запустить property-based тесты
make test-integration   # Запустить интеграционные тесты
```

## Ссылки

- [Requirements Document](.kiro/specs/rucinema-microservices/requirements.md)
- [Design Document](.kiro/specs/rucinema-microservices/design.md)
- [Tasks Document](.kiro/specs/rucinema-microservices/tasks.md)
- [Docker Documentation](DOCKER.md)
- [Proto Documentation](../proto/README.md)
