-- JSON array with the documents an assistant answer was based on. It is a copy
-- taken when the answer was given, so it survives the document being deleted.
ALTER TABLE chat_messages ADD COLUMN sources TEXT;

CREATE INDEX idx_chat_messages_session_id ON chat_messages(session_id);
