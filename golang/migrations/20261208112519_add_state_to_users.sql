-- +goose Up
-- 1. Роль (клиент или админ сервиса)
ALTER TABLE vk.users
    ADD COLUMN role VARCHAR(20) DEFAULT 'client' NOT NULL;

-- 2. Стейт для машины состояний (idle, awaiting_plate, awaiting_brand...)
ALTER TABLE vk.users
    ADD COLUMN state VARCHAR(50) DEFAULT 'idle' NOT NULL;

-- 3. Временные данные для регистрации
-- Когда юзер введет госномер, он попадет сюда: {"plate": "A123BC 18"}
-- Пока не соберем все данные, не создаем запись в cars.
ALTER TABLE vk.users
    ADD COLUMN temp_data JSONB DEFAULT '{}'::jsonb NOT NULL;

-- +goose Down
ALTER TABLE vk.users
    DROP COLUMN role;
ALTER TABLE vk.users
    DROP COLUMN state;
ALTER TABLE vk.users
    DROP COLUMN temp_data;