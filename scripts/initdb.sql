-- Create the database
CREATE DATABASE IF NOT EXISTS `identity`;

-- Create the user 'identity_user' with the specified password
CREATE USER IF NOT EXISTS 'identity_user'@'%' IDENTIFIED BY '12345678';

-- Grant all privileges to 'identity_user' on the 'identity' database
GRANT ALL PRIVILEGES ON identity.* TO 'identity_user'@'%';

-- Apply changes
FLUSH PRIVILEGES;



CREATE TABLE users (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    type VARCHAR(50) NOT NULL,
    user_name VARCHAR(100) NOT NULL,
    password VARCHAR(255) NOT NULL,
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    email VARCHAR(150) NOT NULL,
    phone VARCHAR(20),
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NULL ON UPDATE CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    PRIMARY KEY (id),
    UNIQUE KEY ux_users_email (email),
    UNIQUE KEY ux_users_username (user_name),
    INDEX ix_users_type (type),
    INDEX ix_users_created_at (created_at),
    INDEX ix_users_deleted_at (deleted_at)
);
