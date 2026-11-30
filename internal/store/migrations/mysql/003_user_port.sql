ALTER TABLE clients ADD COLUMN kind VARCHAR(16) NOT NULL DEFAULT 'agent';

CREATE TABLE IF NOT EXISTS proxy_grants (
    proxy_id   VARCHAR(36)  NOT NULL,
    client_id  VARCHAR(36)  NOT NULL,
    created_at BIGINT       NOT NULL,
    PRIMARY KEY (proxy_id, client_id),
    KEY idx_grants_client (client_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

ALTER TABLE conn_logs ADD COLUMN user_id   VARCHAR(64)  NOT NULL DEFAULT '';
ALTER TABLE conn_logs ADD COLUMN user_name VARCHAR(128) NOT NULL DEFAULT '';