-- +goose Up
CREATE TABLE vk.act_items
(
    id         UUID PRIMARY KEY         DEFAULT gen_random_uuid(),
    act_id     UUID           NOT NULL REFERENCES vk.acts (id) ON DELETE CASCADE,
    item_type  VARCHAR(20)    NOT NULL, -- 'work' или 'part'
    name       VARCHAR(255)   NOT NULL,
    price      NUMERIC(10, 2) NOT NULL,
    quantity   INT                      DEFAULT 1,
    total      NUMERIC(10, 2) GENERATED ALWAYS AS (price * quantity) STORED,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 1. FK-индекс (обязательно)
-- Единственный реально нужный индекс: строки всегда читаются/удаляются
-- в разрезе акта (JOIN + ON DELETE CASCADE).
create index idx_act_items_act_id on vk.act_items (act_id);

-- +goose Down
drop index vk.idx_act_items_act_id;
drop table vk.act_items;