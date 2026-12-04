-- Demo schema for ajm-gorm-gen with MySQL 8 / MariaDB. Load into an empty database:
--   mysql -u root -p -e 'CREATE DATABASE schemagen_demo CHARACTER SET utf8mb4'
--   mysql -u root -p schemagen_demo < testdata/demo_mysql.sql
-- (type the password at the prompt or use MYSQL_PWD; never put it on the command line)
SET NAMES utf8mb4;

CREATE TABLE departments (
    department_id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    name          VARCHAR(100) NOT NULL UNIQUE,
    description   TEXT NULL,                        -- NULL-able, no default
    created_at    TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE users (
    user_id       INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    department_id INT NULL,
    manager_id    INT NULL,                         -- self reference
    email         VARCHAR(255) NOT NULL UNIQUE,
    full_name     VARCHAR(255) NOT NULL,
    nickname      VARCHAR(50) NULL DEFAULT NULL,    -- explicit DEFAULT NULL
    is_active     TINYINT(1) NOT NULL DEFAULT 1,
    salary        DECIMAL(10,2) NULL,
    login_count   INT UNSIGNED NOT NULL DEFAULT 0,
    status        ENUM('active','suspended') NOT NULL DEFAULT 'active',
    settings      JSON NULL,
    created_at    TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at    TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    CONSTRAINT fk_users_department FOREIGN KEY (department_id) REFERENCES departments (department_id) ON DELETE SET NULL,
    CONSTRAINT fk_users_manager    FOREIGN KEY (manager_id)    REFERENCES users (user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- unique FK => HasOne on User
CREATE TABLE authentication (
    auth_id       INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    user_id       INT NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    created_at    TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uq_authentication_user (user_id),
    CONSTRAINT fk_authentication_user FOREIGN KEY (user_id) REFERENCES users (user_id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- plain FK => HasMany on User
CREATE TABLE sessions (
    session_id         INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    user_id            INT NOT NULL,
    refresh_token_hash CHAR(64) NOT NULL UNIQUE,
    user_agent         VARCHAR(255) NULL,
    ip_address         VARCHAR(45) NULL,
    expires_at         TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    revoked_at         TIMESTAMP NULL,
    created_at         TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
    KEY idx_sessions_user_id (user_id),
    CONSTRAINT fk_sessions_user FOREIGN KEY (user_id) REFERENCES users (user_id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE roles (
    role_id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    name    VARCHAR(50) NOT NULL UNIQUE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- pure join table => Many2Many between User and Role
CREATE TABLE user_roles (
    user_id INT NOT NULL,
    role_id INT NOT NULL,
    PRIMARY KEY (user_id, role_id),
    CONSTRAINT fk_user_roles_user FOREIGN KEY (user_id) REFERENCES users (user_id) ON DELETE CASCADE,
    CONSTRAINT fk_user_roles_role FOREIGN KEY (role_id) REFERENCES roles (role_id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- views are not entities
CREATE VIEW active_users AS SELECT user_id, email FROM users WHERE is_active = 1;

INSERT INTO departments (name, description) VALUES ('Computer Science', NULL), ('Math', 'Mathematics');
INSERT INTO users (department_id, manager_id, email, full_name) VALUES (1, NULL, 'a@example.com', 'A'), (2, 1, 'b@example.com', 'B');
INSERT INTO roles (name) VALUES ('admin'), ('teacher');
INSERT INTO user_roles (user_id, role_id) VALUES (1, 1), (2, 2);
