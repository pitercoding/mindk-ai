DROP INDEX IF EXISTS idx_chat_messages_session_id;

ALTER TABLE chat_messages DROP COLUMN sources;
