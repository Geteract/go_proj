CREATE TABLE IF NOT EXISTS test_items (
                                          id SERIAL PRIMARY KEY,
                                          content TEXT NOT NULL,
                                          created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);