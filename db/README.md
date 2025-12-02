# База данных Profile Service

## Обзор

База данных PostgreSQL для сервиса профилей, созданная на основе моделей из `models/profile.go` и `models/company.go`.

## Структура таблиц

### Основные таблицы

#### `profiles` - Профили пользователей
- **Primary Key**: `user_id` (BIGINT)
- **Unique**: `handle` (VARCHAR(255))
- Основная информация о пользователе: имя, фамилия, описание, навыки, теги
- Связь с компанией через `company_id`
- Версионирование через `version` (optimistic locking)

#### `companies` - Компании (ЮЛ/ИП)
- **Primary Key**: `user_id` (BIGINT)
- **Unique**: `inn` (VARCHAR(12))
- Поддержка двух типов: `LEGAL_ENTITY` (ЮЛ) и `SOLE_PROP` (ИП)
- Адреса, банковские реквизиты, контакты хранятся в JSONB
- Специфичные данные для ЮЛ и ИП в отдельных JSONB полях

### Таблицы интересов

#### `open_interests` - Открытые интересы
- **Primary Key**: `(profile_id, guid)`
- **Foreign Key**: `profile_id` → `profiles.user_id`
- Типы: `business_need`, `expert_topic`, `collaboration`
- Видимость: `public`, `private`, `limited`

#### `planned_interests` - Планируемые интересы
- **Primary Key**: `(profile_id, guid)`
- **Foreign Key**: `profile_id` → `profiles.user_id`
- Планируемые интересы с целевой датой

#### `interest_proposals` - Предложения интересов
- **Primary Key**: `guid`
- **Foreign Keys**: `from_profile`, `to_profile` → `profiles.user_id`
- Статусы: `pending`, `accepted`, `declined`, `later`

### Таблицы репутации

#### `reputations` - Репутация профилей
- **Primary Key**: `profile_id`
- **Foreign Key**: `profile_id` → `profiles.user_id`
- Счетчики: завершенные сделки, полезные отметки, жалобы

#### `badges` - Бейджи и достижения
- **Primary Key**: `(profile_id, guid)`
- **Foreign Key**: `profile_id` → `profiles.user_id`
- Код бейджа, название, описание, дата награждения

#### `review_summaries` - Сводки отзывов
- **Primary Key**: `profile_id`
- **Foreign Key**: `profile_id` → `profiles.user_id`
- Агрегированные данные отзывов

### Таблицы контента и активности

#### `content_refs` - Ссылки на контент
- **Primary Key**: `profile_id`
- **Foreign Key**: `profile_id` → `profiles.user_id`
- Ссылки на посты и кейсы в JSONB

#### `activity_metrics` - Метрики активности
- **Primary Key**: `profile_id`
- **Foreign Key**: `profile_id` → `profiles.user_id`
- Счетчики просмотров, кликов, запросов контактов

### Таблицы настроек

#### `social_links` - Социальные ссылки
- **Primary Key**: `profile_id`
- **Foreign Key**: `profile_id` → `profiles.user_id`
- Ссылки на социальные сети и контакты

#### `contact_preferences` - Настройки контактов
- **Primary Key**: `profile_id`
- **Foreign Key**: `profile_id` → `profiles.user_id`
- Разрешения на DM, предложения интересов, приглашения

#### `visibility_settings` - Настройки видимости
- **Primary Key**: `profile_id`
- **Foreign Key**: `profile_id` → `profiles.user_id`
- Кто может видеть контакты, планируемые интересы

#### `safety_settings` - Настройки безопасности
- **Primary Key**: `profile_id`
- **Foreign Key**: `profile_id` → `profiles.user_id`
- Блокировка спама, заблокированные профили

## Особенности реализации

### Первичные ключи
- Основные таблицы (`profiles`, `companies`) используют `user_id` как Primary Key
- Связанные таблицы используют `profile_id` как Primary Key или часть составного ключа
- Для таблиц с множественными записями на профиль используется составной ключ `(profile_id, guid)`

### JSONB поля
- Сложные структуры данных (адреса, банковские реквизиты, навыки, теги) хранятся в JSONB
- Это позволяет гибко расширять структуру без изменения схемы

### Автоматическое обновление
- Триггеры автоматически обновляют `updated_at` при изменении записей
- Функция `update_updated_at_column()` используется всеми таблицами

### Индексы
- Уникальные индексы на `handle` (профили) и `inn` (компании)
- Индексы на часто используемые поля: `type`, `active`, `status`
- Индексы для внешних ключей

### Каскадное удаление
- Все связанные таблицы настроены на CASCADE при удалении профиля
- Это обеспечивает целостность данных

## Использование

### Создание профиля
```sql
INSERT INTO profiles (user_id, handle, first_name, last_name, full_name) 
VALUES (123, 'john_doe', 'John', 'Doe', 'John Doe');
```

### Создание связанных записей
```sql
-- Репутация
INSERT INTO reputations (profile_id, score, verified) 
VALUES (123, 0.0, false);

-- Настройки видимости
INSERT INTO visibility_settings (profile_id, show_contacts_to, show_planned_interests_to) 
VALUES (123, 'all', 'self');
```

### Поиск активных интересов
```sql
SELECT oi.*, p.handle 
FROM open_interests oi 
JOIN profiles p ON oi.profile_id = p.user_id 
WHERE oi.active = true;
```

## Миграции

Для применения схемы используйте файл `schema.sql`:

```bash
psql -d your_database -f db/schema.sql
```

## Мониторинг

Для мониторинга производительности используйте:

```sql
-- Размер таблиц
SELECT schemaname, tablename, pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename)) as size
FROM pg_tables 
WHERE schemaname = 'public' 
ORDER BY pg_total_relation_size(schemaname||'.'||tablename) DESC;

-- Статистика использования индексов
SELECT schemaname, tablename, indexname, idx_scan, idx_tup_read, idx_tup_fetch
FROM pg_stat_user_indexes 
ORDER BY idx_scan DESC;
```


