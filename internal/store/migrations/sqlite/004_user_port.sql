-- 用户端：clients 表区分内网客户端(agent)与用户端(user)
ALTER TABLE clients ADD COLUMN kind TEXT NOT NULL DEFAULT 'agent';

-- 代理授权：哪些用户端可以使用哪些代理
CREATE TABLE IF NOT EXISTS proxy_grants (
    proxy_id   TEXT NOT NULL,
    client_id  TEXT NOT NULL,
    created_at INTEGER NOT NULL,
    PRIMARY KEY (proxy_id, client_id)
);
CREATE INDEX IF NOT EXISTS idx_grants_client ON proxy_grants(client_id);

-- 连接审计补充用户归属（agent 直连时为空）
ALTER TABLE conn_logs ADD COLUMN user_id TEXT NOT NULL DEFAULT '';
ALTER TABLE conn_logs ADD COLUMN user_name TEXT NOT NULL DEFAULT '';