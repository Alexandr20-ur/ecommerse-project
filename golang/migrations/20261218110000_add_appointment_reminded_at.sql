-- +goose Up
ALTER TABLE vk.appointments
    ADD COLUMN IF NOT EXISTS reminded_at TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS idx_appointments_visit_reminder
    ON vk.appointments (reminded_at)
    WHERE reminded_at IS NULL
      AND status IN ('pending', 'confirmed');

COMMENT ON COLUMN vk.appointments.reminded_at IS
    'Когда клиенту отправили напоминание о визите (обычно за день до слота)';

-- +goose Down
DROP INDEX IF EXISTS vk.idx_appointments_visit_reminder;

ALTER TABLE vk.appointments
    DROP COLUMN IF EXISTS reminded_at;
