-- +goose Up
CREATE TABLE vk.reminders
(
    id            UUID PRIMARY KEY         DEFAULT gen_random_uuid(),
    car_id        UUID NOT NULL REFERENCES vk.cars (id) ON DELETE CASCADE,
    reminder_type VARCHAR(50)              DEFAULT 'TO',
    due_date      DATE NOT NULL,
    status        VARCHAR(20)              DEFAULT 'pending',
    snooze_until  DATE,
    sent_at       TIMESTAMP WITH TIME ZONE,
    created_at    TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 1. FK-индекс (обязательно)
create index idx_reminders_car_id on vk.reminders (car_id);

-- 2. Главный рабочий индекс: выборка "что пора отправить"
-- Это самый частый запрос фонового воркера:
--   WHERE status = 'pending' AND due_date <= now() AND sent_at IS NULL
-- Частичный индекс резко уменьшает размер: в нём только неотправленные
-- напоминания, а не вся история.
create index idx_reminders_pending_due
    on vk.reminders (due_date)
    where status = 'pending' and sent_at is null;

-- 3. Планировщик с учётом snooze
-- Если snooze_until задан, эффективная дата = COALESCE(snooze_until, due_date).
-- Прямого индекса по выражению нет смысла — вместо этого воркер обычно пишет:
--   WHERE status = 'pending' AND COALESCE(snooze_until, due_date) <= now()
-- Для этого случая можно индекс по выражению:
create index idx_reminders_effective_due
    on vk.reminders ((coalesce(snooze_until, due_date)))
    where status = 'pending' and sent_at is null;

-- 4. История по авто (если нужен список напоминаний в карточке)
-- Покрывает и FK, и сортировку — тогда п.1 можно убрать.
-- create index idx_reminders_car_due
--     on vk.reminders(car_id, due_date desc);

-- +goose Down
drop index vk.idx_reminders_car_id;
drop index vk.idx_reminders_pending_due;
drop index vk.idx_reminders_effective_due;
drop table vk.reminders;