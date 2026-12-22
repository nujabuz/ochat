CREATE TABLE IF NOT EXISTS chats (
  id BIGSERIAL NOT NULL PRIMARY KEY,
  low_user_id BIGINT NOT NULL REFERENCES users (id),
  high_user_id BIGINT NOT NULL REFERENCES users (id),
  is_low_user_id_deleted BOOLEAN NOT NULL,
  is_high_user_id_deleted BOOLEAN NOT NULL,
  last_chat TIMESTAMPTZ NOT NULL,
  created_at TIMESTAMPTZ NOT NULL
);
