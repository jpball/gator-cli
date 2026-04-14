-- +goose Up
CREATE TABLE IF NOT EXISTS feeds (
    id UUID NOT NULL PRIMARY KEY,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    name VARCHAR NOT NULL,
    url VARCHAR UNIQUE NOT NULL,

    user_id UUID NOT NULL,
        CONSTRAINT fkey_user
        FOREIGN KEY (user_id) 
        REFERENCES users(id) 
        ON DELETE CASCADE
);

-- +goose Down
DROP TABLE users;
;