CREATE TABLE companies (
	id SERIAL PRIMARY KEY,
	created_at TIMESTAMPTZ DEFAULT NOW(),
	updated_at TIMESTAMPTZ DEFAULT NOW(),
	deleted_at TIMESTAMPTZ,
	name VARCHAR(255) NOT NULL,
	phone VARCHAR(20) UNIQUE NOT NULL,
	email VARCHAR(255) NOT NULL
);

CREATE TABLE admins (
    id SERIAL PRIMARY KEY,
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    phone VARCHAR(20) NOT NULL UNIQUE,
    username VARCHAR(50) NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE company_users (
    id SERIAL PRIMARY KEY,
    company_id VARCHAR(100) NOT NULL,
    user_id VARCHAR(100) NOT NULL,
    customer_id VARCHAR(255) NOT NULL,
    status VARCHAR(20) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE users (
	id SERIAL PRIMARY KEY,
	created_at TIMESTAMPTZ DEFAULT NOW(),
	updated_at TIMESTAMPTZ DEFAULT NOW(),
	deleted_at TIMESTAMPTZ,
	company_id INT REFERENCES companies(id),
	first_name VARCHAR(100) NOT NULL,
	last_name VARCHAR(100) NOT NULL,
	email VARCHAR(255) UNIQUE NOT NULL,
	phone VARCHAR(20) UNIQUE NOT NULL,
	username VARCHAR(50) UNIQUE NOT NULL,
	password_hash TEXT NOT NULL,
	primary_role_key VARCHAR(50) NOT NULL,
	is_email_verified BOOLEAN DEFAULT FALSE
);

CREATE TABLE roles (
    id BIGSERIAL PRIMARY KEY,

    key VARCHAR(255) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    scope VARCHAR(50) NOT NULL DEFAULT 'global',

    company_id BIGINT REFERENCES companies(id),

    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX idx_roles_deleted_at ON roles(deleted_at);

CREATE TABLE permissions (
	id SERIAL PRIMARY KEY,
	created_at TIMESTAMPTZ DEFAULT NOW(),
	updated_at TIMESTAMPTZ DEFAULT NOW(),
	deleted_at TIMESTAMPTZ,
	key VARCHAR(100) UNIQUE NOT NULL,
	name VARCHAR(150) NOT NULL,
	description VARCHAR(255),
	path VARCHAR(255) NOT NULL,
	method VARCHAR(20) NOT NULL
);

CREATE TABLE role_permissions (
	id SERIAL PRIMARY KEY,
	created_at TIMESTAMPTZ DEFAULT NOW(),
	updated_at TIMESTAMPTZ DEFAULT NOW(),
	deleted_at TIMESTAMPTZ,
	role_id INT NOT NULL REFERENCES roles(id),
	permission_id INT NOT NULL REFERENCES permissions(id)
);

CREATE TABLE user_roles (
    user_id BIGINT NOT NULL,
    role_id BIGINT NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,

    PRIMARY KEY (user_id, role_id),

    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (role_id) REFERENCES roles(id) ON DELETE CASCADE
);

CREATE TABLE otps (
	id SERIAL PRIMARY KEY,
	created_at TIMESTAMPTZ DEFAULT NOW(),
	updated_at TIMESTAMPTZ DEFAULT NOW(),
	deleted_at TIMESTAMPTZ,
	email VARCHAR(255) NOT NULL,
	user_id INT NOT NULL REFERENCES users(id),
	code VARCHAR(10) NOT NULL,
	purpose VARCHAR(50) NOT NULL,
	expires_at TIMESTAMPTZ NOT NULL,
	consumed BOOLEAN DEFAULT FALSE
);

-- casbin_rules table (gorm-adapter default)
CREATE TABLE IF NOT EXISTS casbin_rules (
	id SERIAL PRIMARY KEY,
	ptype VARCHAR(100),
	v0 VARCHAR(100),
	v1 VARCHAR(100),
	v2 VARCHAR(100),
	v3 VARCHAR(100),
	v4 VARCHAR(100),
	v5 VARCHAR(100)
);

CREATE INDEX idx_casbin_rules_ptype ON casbin_rules(ptype);
CREATE INDEX idx_casbin_rules_v0 ON casbin_rules(v0);
CREATE INDEX idx_casbin_rules_v1 ON casbin_rules(v1);
CREATE INDEX idx_casbin_rules_v2 ON casbin_rules(v2);
CREATE INDEX idx_casbin_rules_v3 ON casbin_rules(v3);
CREATE INDEX idx_casbin_rules_v4 ON casbin_rules(v4);
CREATE INDEX idx_casbin_rules_v5 ON casbin_rules(v5);

-- seed base roles
INSERT INTO roles (key, name, description, scope)
VALUES
	('superadmin', 'Super Admin', 'Global system administrator', 'global'),
	('company_admin', 'Company Admin', 'Company administrator', 'company'),
	('customer', 'Customer', 'End customer', 'global')
ON CONFLICT (key) DO NOTHING;

CREATE TABLE auth_tokens (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id),

    token TEXT NOT NULL,
    device VARCHAR(255),
    ip VARCHAR(100),
    user_agent TEXT,

    expires_at TIMESTAMP,

    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,

    -- Indexes
    CONSTRAINT uq_token UNIQUE (token)
);

CREATE INDEX idx_auth_tokens_user_id ON auth_tokens (user_id);
CREATE INDEX idx_auth_tokens_token ON auth_tokens (token);
