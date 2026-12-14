-- +goose Up
-- 1. Слоты (рабочие окошки сервиса)
CREATE TABLE vk.slots
(
    id         UUID PRIMARY KEY         DEFAULT gen_random_uuid(),
    slot_date  DATE                                    NOT NULL,
    start_time TIME                                    NOT NULL,
    end_time   TIME                                    NOT NULL,
    status     VARCHAR(20)              DEFAULT 'free' NOT NULL, -- 'free', 'booked', 'canceled'
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    -- Защита от создания двух одинаковых слотов
    CONSTRAINT unique_slot_time UNIQUE (slot_date, start_time),
    CONSTRAINT check_slot_status CHECK (status IN ('free', 'booked', 'canceled'))
);

-- 2. Записи на ТО (связка слота, машины и клиента)
CREATE TABLE vk.appointments
(
    id         UUID PRIMARY KEY         DEFAULT gen_random_uuid(),
    slot_id    UUID                                       NOT NULL REFERENCES vk.slots (id) ON DELETE CASCADE,
    car_id     UUID                                       NOT NULL REFERENCES vk.cars (id) ON DELETE CASCADE,
    user_id    UUID                                       NOT NULL REFERENCES vk.users (id) ON DELETE CASCADE,
    status     VARCHAR(20)              DEFAULT 'pending' NOT NULL, -- 'pending', 'confirmed', 'canceled'
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    -- Один слот = одна запись (защита на уровне БД)
    CONSTRAINT unique_slot_appointment UNIQUE (slot_id),
    CONSTRAINT check_appointment_status CHECK (status IN ('pending', 'confirmed', 'canceled'))
);

-- 3. Индексы для слотов
-- Главный запрос: "Покажи свободные слоты начиная с сегодня"
create index idx_slots_date_status on vk.slots (slot_date, status);
create index idx_slots_created_at on vk.slots (created_at);

-- 4. Индексы для записей
create index idx_appointments_slot_id on vk.appointments (slot_id);
create index idx_appointments_car_id on vk.appointments (car_id);
create index idx_appointments_user_id on vk.appointments (user_id);
create index idx_appointments_status on vk.appointments (status);

-- +goose Down
drop index vk.idx_appointments_status;
drop index vk.idx_appointments_user_id;
drop index vk.idx_appointments_car_id;
drop index vk.idx_appointments_slot_id;
drop index vk.idx_slots_created_at;
drop index vk.idx_slots_date_status;
drop table vk.appointments;
drop table vk.slots;