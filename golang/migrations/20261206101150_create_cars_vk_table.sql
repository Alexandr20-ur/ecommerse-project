-- +goose Up
CREATE TABLE vk.cars
(
    id            UUID PRIMARY KEY         DEFAULT gen_random_uuid(),
    user_id       UUID        NOT NULL REFERENCES vk.users (id) ON DELETE CASCADE,
    brand         VARCHAR(50) NOT NULL,
    model         VARCHAR(50) NOT NULL,
    year          INT         NOT NULL,
    license_plate VARCHAR(20),
    vin           VARCHAR(17),
    mileage       INT                      DEFAULT 0,
    created_at    TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at    TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 1. Индекс по внешнему ключу (обязательно!)
-- PostgreSQL НЕ создаёт индексы на FK автоматически.
-- Без него будут медленными: JOIN с users, а также DELETE/UPDATE пользователя
-- (из-за ON DELETE CASCADE проверка дочерних строк идёт seq scan'ом).
create index idx_cars_user_id on vk.cars (user_id);

-- 2. Уникальные индексы для естественных ключей
-- VIN обязан быть уникальным (по стандарту 17 символов), но может быть NULL —
-- в PostgreSQL UNIQUE допускает несколько NULL, это то, что нужно.
create unique index idx_cars_vin on vk.cars (vin);

-- Номерной знак: в рамках страны/региона уникален, но в вашей модели
-- нет поля region/country, поэтому глобально UNIQUE рискует ложно срабатывать.
-- Если уверены, что номера уникальны глобально — делайте UNIQUE,
-- иначе оставьте обычный индекс для поиска.
create unique index idx_cars_license_plate on vk.cars (license_plate);
-- Альтернатива, если номера не глобально уникальны:
-- create index idx_cars_license_plate on vk.cars(license_plate);

-- 3. Частые фильтры/сортировки
create index idx_cars_brand_model on vk.cars (brand, model);
create index idx_cars_created_at on vk.cars (created_at);
create index idx_cars_year on vk.cars (year);

-- +goose Down
drop index vk.idx_cars_user_id;
drop index vk.idx_cars_vin;
drop index vk.idx_cars_license_plate;
drop index vk.idx_cars_brand_model;
drop index vk.idx_cars_created_at;
drop index vk.idx_cars_year;
drop table vk.cars;