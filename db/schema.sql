-- Схема базы данных для Quote LKM Service

-- Сеть или бренд (например, ERA Group)
CREATE TABLE IF NOT EXISTS venue_networks (
    guid UUID NOT NULL DEFAULT gen_random_uuid() UNIQUE PRIMARY KEY,
    owner_user_guid UUID NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    verified BOOLEAN DEFAULT FALSE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,

    logo_url TEXT NOT NULL DEFAULT ''
);

-- Заведение
CREATE TABLE IF NOT EXISTS venues (
    guid UUID NOT NULL DEFAULT gen_random_uuid() UNIQUE PRIMARY KEY,

    network_guid UUID,
    owner_user_guid UUID NOT NULL,
    name VARCHAR(255) NOT NULL,
    tags VARCHAR(255)[] NOT NULL DEFAULT '{}',
    description TEXT NOT NULL,
    category VARCHAR(100) NOT NULL, -- ресторан, бар, караоке и т.д.
    short_address VARCHAR(100) NOT NULL,
    address TEXT NOT NULL,
    seq INT  NOT NULL DEFAULT 1,
    latitude DECIMAL(9,6),
    longitude DECIMAL(9,6),
    delivery_radius_km NUMERIC(5,2) NOT NULL,
    booking_horizon_day INT NOT NULL DEFAULT 7,
    rating NUMERIC(3,2) NOT NULL,
    verified BOOLEAN DEFAULT FALSE,
    status VARCHAR(25) DEFAULT 'active', -- active, closed, pending

    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,

    FOREIGN KEY (network_guid) REFERENCES venue_networks(guid) ON DELETE CASCADE
);

-- Роли пользователей
CREATE TABLE IF NOT EXISTS roles (
    guid UUID NOT NULL DEFAULT gen_random_uuid() UNIQUE PRIMARY KEY,
    type VARCHAR(30) UNIQUE NOT NULL, -- guest, client, waiter, manager, admin, operator
    user_guid UUID NOT NULL,
    venue_guid UUID NOT NULL,

    FOREIGN KEY (venue_guid) REFERENCES venues(guid) ON DELETE CASCADE
);

-- Контакты заведения
CREATE TABLE IF NOT EXISTS venue_contacts (
    guid UUID NOT NULL DEFAULT gen_random_uuid() UNIQUE PRIMARY KEY,
    venue_guid UUID NOT NULL,
    type VARCHAR(20) NOT NULL DEFAULT 'other', -- phone, instagram, website, email, telegram, other
    value TEXT NOT NULL DEFAULT '',

    FOREIGN KEY (venue_guid) REFERENCES venues(guid) ON DELETE CASCADE
);

-- Медиа заведения
CREATE TABLE IF NOT EXISTS venue_media (
    guid UUID NOT NULL DEFAULT gen_random_uuid() UNIQUE PRIMARY KEY,
    venue_guid UUID NOT NULL,
    media_type VARCHAR(20) NOT NULL DEFAULT 'image', -- image, logo, plan
    url TEXT NOT NULL DEFAULT '',

    FOREIGN KEY (venue_guid) REFERENCES venues(guid) ON DELETE CASCADE
);

-- Базовые часы работы
CREATE TABLE IF NOT EXISTS venue_schedule (
    guid UUID NOT NULL DEFAULT gen_random_uuid() UNIQUE PRIMARY KEY,
    venue_guid UUID NOT NULL,
    day_of_week SMALLINT NOT NULL, -- 0=Sunday .. 6=Saturday
    open_time TIME NOT NULL,
    close_time TIME NOT NULL,

    FOREIGN KEY (venue_guid) REFERENCES venues(guid) ON DELETE CASCADE
);

-- Исключения (особые дни)
CREATE TABLE IF NOT EXISTS venue_schedule_exceptions (
    guid UUID NOT NULL DEFAULT gen_random_uuid() UNIQUE PRIMARY KEY,
    venue_guid UUID NOT NULL,
    date DATE NOT NULL,
    open_time TIME,
    close_time TIME,
    reason TEXT NOT NULL DEFAULT '',

    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,

    FOREIGN KEY (venue_guid) REFERENCES venues(guid) ON DELETE CASCADE
);

-- Таблица для категорий (без изменений)
CREATE TABLE IF NOT EXISTS menu_categories (

    guid UUID NOT NULL DEFAULT gen_random_uuid() UNIQUE PRIMARY KEY,
    venue_guid UUID NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    is_active BOOLEAN DEFAULT TRUE,


    FOREIGN KEY (venue_guid) REFERENCES venues(guid) ON DELETE CASCADE
);

-- Таблица для блюд (без изменений)
CREATE TABLE IF NOT EXISTS menu_items (
    guid UUID NOT NULL DEFAULT gen_random_uuid() UNIQUE PRIMARY KEY,

    name VARCHAR(255) NOT NULL,
    type VARCHAR(255) NOT NULL,
    venue_guid UUID NOT NULL,
    description TEXT,
    price NUMERIC(10,2) NOT NULL,
    image_url TEXT,
    is_available BOOLEAN DEFAULT TRUE,
    allergens TEXT[],
    calories INT,
    is_active BOOLEAN DEFAULT TRUE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,

    FOREIGN KEY (venue_guid) REFERENCES venues(guid) ON DELETE CASCADE
);

-- Таблица для связи категорий и блюд (без изменений)
CREATE TABLE IF NOT EXISTS category_menu_items (
    category_guid UUID NOT NULL,
    menu_item_guid UUID NOT NULL,
    PRIMARY KEY (category_guid, menu_item_guid),

    FOREIGN KEY (category_guid) REFERENCES menu_categories(guid) ON DELETE CASCADE,
    FOREIGN KEY (menu_item_guid) REFERENCES menu_items(guid) ON DELETE CASCADE
);

-- Новая таблица для общих правил доступности (однотипные, переиспользуемые)
-- Поля те же, но без entity_type и entity_guid
CREATE TABLE IF NOT EXISTS menu_availability_rules (
    guid UUID NOT NULL DEFAULT gen_random_uuid() UNIQUE PRIMARY KEY,

    name VARCHAR(255) NOT NULL DEFAULT '',
    venue_guid UUID NOT NULL,
    is_available BOOLEAN NOT NULL DEFAULT TRUE,  -- Доступно или нет в этот период
    is_system_rule BOOLEAN NOT NULL DEFAULT FALSE,  -- Создан системой
    start_time TIME,                -- Начало времени суток
    end_time TIME,                  -- Конец времени суток
    days_of_week SMALLINT[],         -- Массив дней недели (1-7)
    is_holiday BOOLEAN,             -- Только для праздников? (NULL для всех)
    start_date DATE,                -- Начало периода
    end_date DATE,                   -- Конец периода

    FOREIGN KEY (venue_guid) REFERENCES venues(guid) ON DELETE CASCADE
);

-- Новая таблица для привязки правил к сущностям (категориям или блюдам)
-- entity_type: 'category' или 'item'
-- priority: INTEGER, DEFAULT 0 — приоритет, выше = важнее
CREATE TABLE IF NOT EXISTS menu_entity_rule_links (
    guid UUID NOT NULL DEFAULT gen_random_uuid() UNIQUE PRIMARY KEY,

    is_system_relationship BOOLEAN NOT NULL DEFAULT FALSE,  -- Создан системой
    entity_type VARCHAR(50) NOT NULL CHECK (entity_type IN ('category', 'item')),
    entity_guid UUID NOT NULL,
    rule_guid UUID NOT NULL,
    priority INT DEFAULT 0,  -- Приоритет для разрешения конфликтов

    UNIQUE (entity_type, entity_guid, rule_guid),  -- Не дублировать привязки

    FOREIGN KEY (rule_guid) REFERENCES menu_availability_rules(guid) ON DELETE CASCADE
);

-- Зоны/залы
CREATE TABLE IF NOT EXISTS venue_zones (
    guid UUID NOT NULL DEFAULT gen_random_uuid() UNIQUE PRIMARY KEY,
    venue_guid UUID NOT NULL,
    pos_x INT NOT NULL DEFAULT 0,
    pos_y INT NOT NULL DEFAULT 0,
    width INT NOT NULL DEFAULT 0,
    height INT NOT NULL DEFAULT 0,
    name VARCHAR(255) NOT NULL,
    type VARCHAR(255) NOT NULL, -- основной зал, VIP и т.д.

    FOREIGN KEY (venue_guid) REFERENCES venues(guid) ON DELETE CASCADE
);

-- Столы
CREATE TABLE IF NOT EXISTS tables (
    guid UUID NOT NULL DEFAULT gen_random_uuid() UNIQUE PRIMARY KEY,
    zone_guid UUID NOT NULL,
    name VARCHAR(255) NOT NULL DEFAULT '',
    seats INT NOT NULL,
    pos_x INT NOT NULL DEFAULT 0,
    pos_y INT NOT NULL DEFAULT 0,
    width INT NOT NULL DEFAULT 0,
    height INT NOT NULL DEFAULT 0,
    min_guests INT NOT NULL DEFAULT 0,
    max_guests INT NOT NULL DEFAULT 0,
    rotation NUMERIC(6,2) NOT NULL DEFAULT 0.0,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    FOREIGN KEY (zone_guid) REFERENCES venue_zones(guid) ON DELETE CASCADE
);

-- Основная таблица акций
CREATE TABLE IF NOT EXISTS promotions (
                                          guid UUID NOT NULL DEFAULT gen_random_uuid() UNIQUE PRIMARY KEY,
    venue_guid UUID NOT NULL,
    user_guid UUID NOT NULL,
    start_time TIMESTAMPTZ NOT NULL,
    end_time TIMESTAMPTZ NOT NULL,
    status VARCHAR(20) DEFAULT 'pending', -- pending, confirmed, checked_in, finished, cancelled, no_show
    seq INT DEFAULT 1,
    title VARCHAR(400) NOT NULL DEFAULT '',
    first_title VARCHAR(20) NOT NULL DEFAULT '',
    two_title VARCHAR(20) NOT NULL DEFAULT '',
    three_title VARCHAR(20) NOT NULL DEFAULT '',
    type VARCHAR(20) NOT NULL DEFAULT 'promos', -- main_top, main_center
    description TEXT NOT NULL DEFAULT '',
    image_url TEXT NOT NULL DEFAULT '',

    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,

    FOREIGN KEY (venue_guid) REFERENCES venues(guid) ON DELETE CASCADE
    );

-- Основная таблица броней
CREATE TABLE IF NOT EXISTS bookings (
    guid UUID NOT NULL DEFAULT gen_random_uuid() UNIQUE PRIMARY KEY,
    venue_guid UUID NOT NULL,
    promo_guid UUID,
    user_guid UUID NOT NULL,
    start_time TIMESTAMPTZ NOT NULL,
    expected_end_time TIMESTAMPTZ NOT NULL,
    actual_end_time TIMESTAMPTZ,
    status VARCHAR(20) DEFAULT 'pending', -- pending, confirmed, checked_in, finished, cancelled, no_show
    phone VARCHAR(20) DEFAULT '', --
    venue_name VARCHAR(255) DEFAULT '', --
    venue_short_address VARCHAR(255) DEFAULT '', --
    guest_name VARCHAR(30) DEFAULT '', --
    guest_count INT NOT NULL,
    special_request TEXT NOT NULL DEFAULT '',
    performed_by_guid UUID,
    performed_by_name VARCHAR(255),

    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,

    amount NUMERIC(6,2),
    paid_at TIMESTAMPTZ,
    payment_guid UUID,
    payment_status VARCHAR(255),

    FOREIGN KEY (venue_guid) REFERENCES venues(guid) ON DELETE CASCADE,
    FOREIGN KEY (promo_guid) REFERENCES promotions(guid) ON DELETE SET NULL
);
-- Основная таблица броней
CREATE TABLE IF NOT EXISTS booking_menu_items (
    booking_guid UUID NOT NULL,
    menu_item_guid UUID NOT NULL,
    type VARCHAR(40) DEFAULT '',
    title VARCHAR(80) DEFAULT '',
    price NUMERIC(6,2) DEFAULT 0.0,
    quantity INT DEFAULT 0,
    PRIMARY KEY (booking_guid, menu_item_guid),

    FOREIGN KEY (booking_guid) REFERENCES bookings(guid) ON DELETE CASCADE,
    FOREIGN KEY (menu_item_guid) REFERENCES menu_items(guid) ON DELETE SET NULL
);

-- Привязка броней к столам (многие ко многим)
CREATE TABLE IF NOT EXISTS booking_tables (
    booking_guid UUID NOT NULL,
    title VARCHAR(80) DEFAULT '',
    table_guid UUID NOT NULL,
    PRIMARY KEY (booking_guid, table_guid),

    FOREIGN KEY (booking_guid) REFERENCES bookings(guid) ON DELETE CASCADE,
    FOREIGN KEY (table_guid) REFERENCES tables(guid) ON DELETE CASCADE
);

-- Основная таблица акций
CREATE TABLE IF NOT EXISTS notifications (
    guid UUID NOT NULL DEFAULT gen_random_uuid() UNIQUE PRIMARY KEY,
    user_guid UUID NOT NULL,
    is_checked BOOLEAN DEFAULT FALSE, -- pending, confirmed, checked_in, finished, cancelled, no_show
    title VARCHAR(400) NOT NULL DEFAULT '',
    type VARCHAR(20) NOT NULL DEFAULT 'info', -- cancel_booking, decline_booking etd...
    description TEXT NOT NULL DEFAULT '',

    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- История пересадок
CREATE TABLE IF NOT EXISTS booking_transfers (
    guid UUID NOT NULL DEFAULT gen_random_uuid() UNIQUE PRIMARY KEY,
    booking_guid UUID NOT NULL,
    from_table_guid UUID NOT NULL,
    from_table_title VARCHAR(255) NOT NULL,
    to_table_guid UUID NOT NULL,
    to_table_title VARCHAR(255) NOT NULL,
    transfer_time TIMESTAMPTZ,
    status VARCHAR(20) NOT NULL DEFAULT 'pending', -- pending, confirmed, refused
    performed_by_guid UUID,
    performed_by_name VARCHAR(255),

    FOREIGN KEY (booking_guid) REFERENCES bookings(guid) ON DELETE CASCADE,
    FOREIGN KEY (from_table_guid) REFERENCES tables(guid) ON DELETE CASCADE,
    FOREIGN KEY (to_table_guid) REFERENCES tables(guid) ON DELETE CASCADE
);

-- Политики депозитов
CREATE TABLE IF NOT EXISTS deposit_policies (
    guid UUID NOT NULL DEFAULT gen_random_uuid() UNIQUE PRIMARY KEY,
    venue_guid UUID NOT NULL,
    type VARCHAR(20) NOT NULL, -- per_person, per_table, fixed
    active_type VARCHAR(20) NOT NULL, -- every_day,
    amount NUMERIC(10,2) NOT NULL,
    active_from DATE,
    active_to DATE,
    days_of_week SMALLINT[],
    start_time TIME,
    end_time TIME,

    FOREIGN KEY (venue_guid) REFERENCES venues(guid) ON DELETE CASCADE
);

-- Оплаты
CREATE TABLE IF NOT EXISTS payments (
    guid UUID NOT NULL DEFAULT gen_random_uuid() UNIQUE PRIMARY KEY,
    user_guid UUID NOT NULL,
    booking_guid UUID NOT NULL,
    amount NUMERIC(10,2) NOT NULL DEFAULT 0.0,
    status TEXT NOT NULL DEFAULT 'pending', -- pending, paid, refunded
    payment_method TEXT NOT NULL, -- card, cash, link
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    paid_at TIMESTAMPTZ,

    FOREIGN KEY (booking_guid) REFERENCES bookings(guid) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS table_occupancy (
    guid UUID NOT NULL DEFAULT gen_random_uuid() UNIQUE PRIMARY KEY,
    venue_guid UUID NOT NULL,
    table_guid UUID NOT NULL,
    guest_count INT NOT NULL,
    start_time TIMESTAMPTZ NOT NULL,
    end_time TIMESTAMPTZ NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'reserved', -- reserved / occupied
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    FOREIGN KEY (venue_guid) REFERENCES venues(guid) ON DELETE CASCADE,
    FOREIGN KEY (table_guid) REFERENCES tables(guid) ON DELETE CASCADE
);

-- CREATE TABLE IF NOT EXISTS table_availability (
--     guid UUID NOT NULL DEFAULT gen_random_uuid() UNIQUE PRIMARY KEY,
--     venue_guid UUID NOT NULL,
--     table_guid UUID NOT NULL,
--     min_guests INT NOT NULL,
--     max_guests INT NOT NULL,
--     start_time TIMESTAMPTZ NOT NULL,
--     end_time TIMESTAMPTZ NOT NULL,
--     updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
--
--     FOREIGN KEY (venue_guid) REFERENCES venues(guid) ON DELETE CASCADE,
--     FOREIGN KEY (table_guid) REFERENCES tables(guid) ON DELETE CASCADE
-- );


-- Лог действий персонала
CREATE TABLE IF NOT EXISTS activity_logs (
    guid UUID NOT NULL DEFAULT gen_random_uuid() UNIQUE PRIMARY KEY,
    user_guid UUID NOT NULL,
    venue_guid UUID NOT NULL,
    action VARCHAR(255) NOT NULL,
    details JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    FOREIGN KEY (venue_guid) REFERENCES venues(guid) ON DELETE CASCADE
);

-- Индексы для улучшения производительности
-- CREATE INDEX IF NOT EXISTS idx_nomenclatures_name ON nomenclatures(name);
-- CREATE INDEX IF NOT EXISTS idx_specifications_name ON specifications(name);
-- CREATE INDEX IF NOT EXISTS idx_spec_material_guid  ON specifications(material_guid);
-- CREATE INDEX IF NOT EXISTS idx_spec_hardener_guid ON specifications(hardener_guid);

-- Функция для автоматического обновления updated_at
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Триггеры для автоматического обновления updated_at

CREATE TRIGGER update_venue_networks_updated_at
    BEFORE UPDATE ON venue_networks
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_venues_colors_updated_at
    BEFORE UPDATE ON venues
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_venue_schedule_exceptions_updated_at
    BEFORE UPDATE ON venue_schedule_exceptions
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_menu_items_updated_at
    BEFORE UPDATE ON menu_items
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_bookings_updated_at
    BEFORE UPDATE ON bookings
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_table_occupancy_updated_at
    BEFORE UPDATE ON table_occupancy
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_promotions_updated_at
    BEFORE UPDATE ON promotions
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();


-- Комментарии к таблицам
COMMENT ON TABLE venue_networks IS 'Сеть заведений';
COMMENT ON TABLE venues IS 'Заведения';
COMMENT ON TABLE roles IS 'Роли пользователей';
COMMENT ON TABLE venue_contacts IS 'Контактные данные заведения';
COMMENT ON TABLE venue_media IS 'Медиа заведения';
COMMENT ON TABLE venue_schedule IS 'Базовые часы работы';
COMMENT ON TABLE venue_schedule_exceptions IS 'Исключения рабочего времени заведения';
COMMENT ON TABLE menu_categories IS 'Категория меню';
COMMENT ON TABLE menu_items IS 'Элемент меню';
COMMENT ON TABLE venue_zones IS 'Зоны заведения';
COMMENT ON TABLE tables IS 'Столы';
COMMENT ON TABLE bookings IS 'Брони';
COMMENT ON TABLE booking_tables IS 'Привязки столов к брони';
COMMENT ON TABLE booking_transfers IS 'Пересадки';
COMMENT ON TABLE deposit_policies IS 'Политиика депозитов';
COMMENT ON TABLE payments IS 'Платежи';
COMMENT ON TABLE table_occupancy IS 'Агрегаты занятости столов';
COMMENT ON TABLE activity_logs IS 'Лог сотрудников';
COMMENT ON TABLE promotions IS 'Акции';
COMMENT ON TABLE notifications IS 'Уведомления';