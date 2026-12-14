-- +goose Up
CREATE TABLE vk.acts
(
    id              UUID PRIMARY KEY         DEFAULT gen_random_uuid(),
    car_id          UUID           NOT NULL REFERENCES vk.cars (id) ON DELETE CASCADE,
    act_number      VARCHAR(50)    NOT NULL,
    service_date    DATE           NOT NULL,
    service_name    VARCHAR(100),
    service_city    VARCHAR(100),
    total_amount    NUMERIC(10, 2) NOT NULL  DEFAULT 0,
    warranty_months INT                      DEFAULT 6,
    pdf_url         TEXT,
    created_at      TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 1. FK-индекс + история по авто (заменяет отдельный (car_id))
create index idx_acts_car_date
    on vk.acts (car_id, service_date desc);

-- 2. Уникальность номера акта
-- Вопрос: номер уникален глобально или в рамках авто/сервиса?
-- Вариант A (глобально — если номера из единой системы):
create unique index idx_acts_act_number on vk.acts (act_number);
-- Вариант B (в рамках авто — если нумерация у каждого сервиса своя):
-- create unique index idx_acts_car_act_number on vk.acts(car_id, act_number);

-- 3. Сортировка/фильтр по дате создания
create index idx_acts_created_at on vk.acts (created_at);

-- +goose Down
drop index vk.idx_acts_car_date;
drop index vk.idx_acts_act_number; -- или idx_acts_car_act_number
drop index vk.idx_acts_created_at;
drop table vk.acts;