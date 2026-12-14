-- +goose Up
CREATE TABLE vk.users
(
    id         UUID PRIMARY KEY         DEFAULT gen_random_uuid(),
    vk_id      BIGINT UNIQUE NOT NULL,
    first_name VARCHAR(100),
    last_name  VARCHAR(100),
    phone      VARCHAR(20),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

create index idx_users_id on vk.users (id);
create index idx_users_vk_id on vk.users (vk_id);
create index idx_users_phone on vk.users (phone);
create index idx_users_created_at on vk.users (created_at);

-- +goose Down
drop index vk.idx_users_id;
drop index vk.idx_users_vk_id;
drop index vk.idx_users_phone;
drop index vk.idx_users_created_at;
drop table vk.users