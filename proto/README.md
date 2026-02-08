# gRPC Proto Definitions

Этот каталог содержит определения Protocol Buffers для всех gRPC сервисов RuCinema.

## Структура

```
proto/
├── auth/           # Auth Service - Аутентификация и управление пользователями
│   └── auth.proto
├── cinema/         # Cinema Service - Управление фильмами и справочниками
│   └── cinema.proto
├── rating/         # Rating Service - Рейтинги, отзывы и комментарии
│   └── rating.proto
└── user/           # User Service - Пользовательские данные (избранное, загрузки)
    └── user.proto
```

## Генерация Go кода

### Предварительные требования

1. Установите `protoc` (Protocol Buffers compiler):
   - macOS: `brew install protobuf`
   - Ubuntu: `sudo apt install protobuf-compiler`
   - Windows: Скачайте с https://github.com/protocolbuffers/protobuf/releases

2. Установите Go плагины для protoc:
   ```bash
   make proto-install
   ```

### Генерация кода

Для генерации Go кода из proto файлов выполните:

```bash
make proto-gen
```

Сгенерированный код будет размещен в `pkg/pb/`:
- `pkg/pb/auth/` - Auth Service
- `pkg/pb/cinema/` - Cinema Service
- `pkg/pb/rating/` - Rating Service
- `pkg/pb/user/` - User Service

### Очистка сгенерированного кода

Для удаления сгенерированных файлов:

```bash
make proto-clean
```

## Версионирование

Proto файлы версионируются вместе с кодом. При изменении proto файлов:

1. Обновите proto файл
2. Регенерируйте Go код: `make proto-gen`
3. Обновите реализацию сервисов
4. Закоммитьте изменения в proto файлах и сгенерированном коде

## Соглашения

### Именование

- **Сервисы**: `ServiceNameService` (например, `AuthService`)
- **RPC методы**: `VerbNoun` (например, `GetUser`, `CreateMovie`)
- **Сообщения**: `NounVerb` (например, `GetUserRequest`, `CreateMovieResponse`)
- **Поля**: `snake_case` (например, `user_id`, `movie_title`)

### Типы данных

- **ID**: `string` (UUID)
- **Даты**: `google.protobuf.Timestamp`
- **Опциональные поля**: `optional` keyword
- **Списки**: `repeated` keyword

### Примеры

```protobuf
// Хорошо
message GetMovieRequest {
  string id = 1;
}

message GetMovieResponse {
  Movie movie = 1;
}

// Плохо
message MovieGetRequest {
  string movieId = 1;
}
```

## Документация сервисов

### Auth Service (port 50051)

Управление аутентификацией и пользователями:
- Регистрация и вход пользователей
- JWT токены и сессии в Redis
- Управление профилями
- Загрузка фото профиля

### Cinema Service (port 50052)

Управление фильмами и справочниками:
- CRUD операции для фильмов
- Управление актерами, режиссерами, жанрами
- Эпизоды и фрагменты
- Объявления и награды
- Кэширование в Redis

### Rating Service (port 50053)

Управление рейтингами и отзывами:
- Рейтинги фильмов (1-10)
- Отзывы и комментарии
- Вычисление средних рейтингов
- Предотвращение дублирования

### User Service (port 50054)

Управление пользовательскими данными:
- Избранные фильмы
- История загрузок
- Статистика пользователя
- Экспорт данных

## Ссылки

- [Protocol Buffers Documentation](https://developers.google.com/protocol-buffers)
- [gRPC Go Documentation](https://grpc.io/docs/languages/go/)
- [gRPC Best Practices](https://grpc.io/docs/guides/performance/)
