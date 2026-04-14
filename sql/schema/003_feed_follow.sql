-- +goose Up
CREATE TABLE IF NOT EXISTS feed_follows (
    id UUID NOT NULL PRIMARY KEY,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,


    feed_id uuid NOT NULL,
        CONSTRAINT fkey_feed 
        FOREIGN KEY (feed_id) 
        REFERENCES feeds(id) 
        ON DELETE CASCADE,
    user_id UUID NOT NULL,
        CONSTRAINT fkey_user
        FOREIGN KEY (user_id) 
        REFERENCES users(id) 
        ON DELETE CASCADE,
    
    CONSTRAINT uniq_user_follow_feed UNIQUE (feed_id, user_id)
);

-- +goose Down
DROP TABLE feed_follows;