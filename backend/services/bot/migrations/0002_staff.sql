-- Shop administrators who may open the admin panel in the Mini App.
CREATE TABLE admins (
    user_id    BIGINT PRIMARY KEY,
    username   TEXT   NOT NULL DEFAULT '',
    first_name TEXT   NOT NULL DEFAULT '',
    added_by   BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Runtime settings editable from the admin panel (admin chat, default requisites).
CREATE TABLE settings (
    key        TEXT PRIMARY KEY,
    value      TEXT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Groups the bot was added to: candidates for the admin chat.
CREATE TABLE known_chats (
    chat_id           BIGINT PRIMARY KEY,
    title             TEXT    NOT NULL DEFAULT '',
    type              TEXT    NOT NULL DEFAULT '',
    is_forum          BOOLEAN NOT NULL DEFAULT FALSE,
    bot_status        TEXT    NOT NULL DEFAULT '',
    can_manage_topics BOOLEAN NOT NULL DEFAULT FALSE,
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);
