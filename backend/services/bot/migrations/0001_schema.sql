-- One forum topic per customer in the admin chat.
CREATE TABLE client_topics (
    user_id    BIGINT PRIMARY KEY,
    chat_id    BIGINT NOT NULL,
    thread_id  INT    NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX client_topics_thread_idx ON client_topics (chat_id, thread_id);

-- The message in the admin chat that shows the order and its action buttons.
CREATE TABLE order_cards (
    order_id   BIGINT PRIMARY KEY,
    chat_id    BIGINT  NOT NULL,
    thread_id  INT     NOT NULL DEFAULT 0,
    message_id INT     NOT NULL,
    is_media   BOOLEAN NOT NULL DEFAULT FALSE,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Which customer an admin-chat message belongs to: replying to it sends the
-- reply to that customer (works with and without forum topics).
CREATE TABLE relay_links (
    chat_id    BIGINT NOT NULL,
    message_id INT    NOT NULL,
    user_id    BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (chat_id, message_id)
);

-- An admin is expected to type something (requisites, reject reason).
CREATE TABLE pending_inputs (
    admin_id          BIGINT PRIMARY KEY,
    kind              TEXT   NOT NULL,
    order_id          BIGINT NOT NULL,
    chat_id           BIGINT NOT NULL,
    thread_id         INT    NOT NULL DEFAULT 0,
    prompt_message_id INT    NOT NULL DEFAULT 0,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);
