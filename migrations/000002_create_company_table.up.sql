CREATE TABLE IF NOT EXISTS tbl_company (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL,
    address VARCHAR(100) NOT NULL,
    link_location_company VARCHAR(100) NULL,
    latitude DECIMAL(9, 6) NULL,
    longitude DECIMAL(9, 6) NULL,
    instagram VARCHAR(100) NOT NULL,
    tiktok VARCHAR(100) NOT NULL,
    facebook VARCHAR(100) NOT NULL,
    website VARCHAR(100) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL
);
