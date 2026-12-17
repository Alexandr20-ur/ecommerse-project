-- +goose Up
ALTER TABLE vk.appointments
    ADD COLUMN work_type VARCHAR(20) NOT NULL DEFAULT '',
    ADD COLUMN work_request TEXT NOT NULL DEFAULT '';

ALTER TABLE vk.appointments
    ADD CONSTRAINT check_appointment_work_type
        CHECK (work_type IN ('', 'oil', 'inspection', 'custom'));

-- +goose Down
ALTER TABLE vk.appointments
    DROP CONSTRAINT check_appointment_work_type;

ALTER TABLE vk.appointments
    DROP COLUMN work_request,
    DROP COLUMN work_type;
