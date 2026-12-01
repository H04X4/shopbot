-- Everyone who opened the Mini App or wrote to the bot.
CREATE TABLE users (
    user_id       BIGINT PRIMARY KEY,
    username      TEXT    NOT NULL DEFAULT '',
    first_name    TEXT    NOT NULL DEFAULT '',
    last_name     TEXT    NOT NULL DEFAULT '',
    language_code TEXT    NOT NULL DEFAULT '',
    is_premium    BOOLEAN NOT NULL DEFAULT FALSE,
    source        TEXT    NOT NULL DEFAULT '', -- where the user came from first: app | bot
    first_seen    TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_seen     TIMESTAMPTZ NOT NULL DEFAULT now(),
    visits        INT     NOT NULL DEFAULT 1
);
CREATE INDEX users_first_seen_idx ON users (first_seen DESC);

-- One row per user per day of activity (shop time zone): active-user statistics.
CREATE TABLE user_days (
    day     DATE   NOT NULL,
    user_id BIGINT NOT NULL,
    PRIMARY KEY (day, user_id)
);
