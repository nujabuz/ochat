CREATE TABLE IF NOT EXISTS messages (
  id BIGSERIAL NOT NULL PRIMARY KEY,
  room_id BIGINT NOT NULL,
  sender_id BIGINT NOT NULL,
  message TEXT,

  created_at TIMESTAMPTZ NOT NULL,
  is_updated TIMESTAMPTZ NOT NULL,

  CONSTRAINT fk_message_users FOREIGN KEY (sender_id) REFERENCES users(id) ON DELETE NO ACTION
);

CREATE INDEX idx_room_id ON messages (room_id);
