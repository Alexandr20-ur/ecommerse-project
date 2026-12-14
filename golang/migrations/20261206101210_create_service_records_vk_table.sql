-- +goose Up
CREATE TABLE vk.service_records
(
    id                 UUID PRIMARY KEY         DEFAULT gen_random_uuid(),
    car_id             UUID NOT NULL REFERENCES vk.cars (id) ON DELETE CASCADE,
    service_date       DATE NOT NULL,
    description        TEXT NOT NULL,
    mileage_at_service INT,
    act_id             UUID, -- Ссылка на акт (если есть)
    created_at         TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 1. FK-индекс (обязательно)
-- Нужен для JOIN с cars и для ON DELETE CASCADE.
-- В 99% случаев запросы идут как "история обслуживания конкретного авто",
-- поэтому композитный (car_id, service_date DESC) покрывает и FK,
-- и сортировку — отдельный индекс по car_id тогда НЕ нужен.
create index idx_service_records_car_date
    on vk.service_records (car_id, service_date desc);

-- 2. FK на act_id (если по нему будут JOIN'ы к таблице актов)
-- Обычный (не unique): один акт теоретически может покрывать несколько записей.
create index idx_service_records_act_id on vk.service_records (act_id);

-- 3. Сортировка/фильтр по дате создания (аудит, "последние записи")
create index idx_service_records_created_at on vk.service_records (created_at);

-- +goose Down
drop index vk.idx_service_records_car_date;
drop index vk.idx_service_records_act_id;
drop index vk.idx_service_records_created_at;
drop table vk.service_records;