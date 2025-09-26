CREATE TABLE links (
    id BIGSERIAL PRIMARY KEY,           
    hash VARCHAR(100) UNIQUE NOT NULL,  
    original_url TEXT NOT NULL,
    short_link TEXT NOT NULL,       
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    clicks BIGINT DEFAULT 0            
);

CREATE UNIQUE INDEX idx_links_hash_btree ON links USING BTREE (hash);