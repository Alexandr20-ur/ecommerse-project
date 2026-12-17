-- +goose Up
ALTER TABLE vk.appointments
    DROP CONSTRAINT IF EXISTS check_appointment_status;

ALTER TABLE vk.appointments
    ADD CONSTRAINT check_appointment_status
        CHECK (status IN ('pending', 'confirmed', 'canceled', 'completed'));

ALTER TABLE vk.acts
    ADD COLUMN IF NOT EXISTS appointment_id UUID UNIQUE REFERENCES vk.appointments (id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS receipt_key TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_acts_appointment_id ON vk.acts (appointment_id);

ALTER TABLE vk.service_records
    DROP CONSTRAINT IF EXISTS service_records_act_id_fkey;

ALTER TABLE vk.service_records
    ADD CONSTRAINT service_records_act_id_fkey
        FOREIGN KEY (act_id) REFERENCES vk.acts (id) ON DELETE SET NULL;

-- +goose Down
ALTER TABLE vk.service_records
    DROP CONSTRAINT IF EXISTS service_records_act_id_fkey;

DROP INDEX IF EXISTS vk.idx_acts_appointment_id;

ALTER TABLE vk.acts
    DROP COLUMN IF EXISTS receipt_key,
    DROP COLUMN IF EXISTS appointment_id;

ALTER TABLE vk.appointments
    DROP CONSTRAINT IF EXISTS check_appointment_status;

ALTER TABLE vk.appointments
    ADD CONSTRAINT check_appointment_status
        CHECK (status IN ('pending', 'confirmed', 'canceled'));
