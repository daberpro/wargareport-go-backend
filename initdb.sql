-- ENUM TYPES

CREATE TYPE user_role_enum AS ENUM (
    'admin',
    'citizen',
    'officer'
);

CREATE TYPE officer_division_enum AS ENUM (
    'lead',
    'member'
);

CREATE TYPE report_status_enum AS ENUM (
    'submitted',
    'received',
    'in_review',
    'assigned',
    'awaiting',
    'resolved',
    'closed'
);

CREATE TYPE priority_enum AS ENUM (
    'high',
    'medium',
    'low'
);

CREATE TYPE notification_category_enum AS ENUM (
    'status',
    'replied'
);

-- ACCOUNTS

CREATE TABLE accounts (
    id UUID DEFAULT gen_random_uuid(),
    email VARCHAR(255) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    role user_role_enum DEFAULT 'citizen',
    avatar TEXT,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP,
    PRIMARY KEY(id)
);

-- AGENCIES

CREATE TABLE agencies (
    id UUID DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    jurisdiction TEXT NOT NULL,
    hotline VARCHAR(200) NOT NULL,
    email VARCHAR(200) NOT NULL,
    address VARCHAR(255) NOT NULL,
    avg_response_time FLOAT NOT NULL CHECK(avg_response_time > 0),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP,
    PRIMARY KEY(id)
);

-- OFFICERS

CREATE TABLE officers (
    id UUID DEFAULT gen_random_uuid(),
    account_id UUID NOT NULL UNIQUE
        REFERENCES accounts(id) ON DELETE CASCADE,
    fullname VARCHAR(255),
    agency_id UUID NOT NULL
        REFERENCES agencies(id) ON DELETE RESTRICT,
    badge_number VARCHAR(11) NOT NULL UNIQUE,
    division officer_division_enum DEFAULT 'member',
    PRIMARY KEY(id),
    UNIQUE(agency_id, badge_number)
);

-- CITIZENS

CREATE TABLE citizens (
    id UUID DEFAULT gen_random_uuid(),
    account_id UUID NOT NULL UNIQUE
        REFERENCES accounts(id) ON DELETE CASCADE,
    fullname VARCHAR(255),
    phone VARCHAR(16) NOT NULL,
    nik VARCHAR(16) NOT NULL UNIQUE,
    email_dispatch BOOLEAN DEFAULT FALSE,
    sms_dispatch BOOLEAN DEFAULT FALSE,
    weekly_subscription BOOLEAN DEFAULT FALSE,
    updated_at TIMESTAMP,
    PRIMARY KEY(id)
);

-- ADMINS

CREATE TABLE admins (
    id UUID DEFAULT gen_random_uuid(),
    account_id UUID NOT NULL UNIQUE
        REFERENCES accounts(id) ON DELETE CASCADE,
    fullname VARCHAR(255),
    PRIMARY KEY(id)
);

-- CATEGORIES

CREATE TABLE categories (
    id UUID DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    agency_id UUID NOT NULL
        REFERENCES agencies(id) ON DELETE RESTRICT,
    sla INTEGER NOT NULL CHECK(sla > 0),
    label VARCHAR(255) NOT NULL,
    hint TEXT,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP,
    PRIMARY KEY(id)
);

-- REPORTS

CREATE TABLE reports (
    id VARCHAR(13),
    title VARCHAR(255) NOT NULL,
    details TEXT NOT NULL,
    is_anon BOOLEAN DEFAULT FALSE,
    district VARCHAR(255),
    street TEXT NOT NULL,
    coordinate POINT NOT NULL,
    email_alert BOOLEAN DEFAULT FALSE,
    sms_alert BOOLEAN DEFAULT FALSE,
    report_status report_status_enum DEFAULT 'submitted',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP,
    category_id UUID NOT NULL
        REFERENCES categories(id) ON DELETE RESTRICT,
    user_id UUID NOT NULL
        REFERENCES citizens(id) ON DELETE RESTRICT,
    officer_id UUID
        REFERENCES officers(id) ON DELETE SET NULL,
    priority priority_enum DEFAULT 'medium',
    PRIMARY KEY(id)
);

-- REPORT UPVOTES

CREATE TABLE report_upvotes (
    report_id VARCHAR(13) NOT NULL
        REFERENCES reports(id) ON DELETE CASCADE,
    user_id UUID NOT NULL
        REFERENCES citizens(id) ON DELETE CASCADE,
    PRIMARY KEY(report_id, user_id)
);

-- EVIDENCES

CREATE TABLE evidences (
    id UUID DEFAULT gen_random_uuid(),
    filename VARCHAR(255) NOT NULL,
    file_type VARCHAR(50) NOT NULL,
    size INT NOT NULL,
    report_id VARCHAR(13) NOT NULL
        REFERENCES reports(id) ON DELETE CASCADE,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP,
    PRIMARY KEY(id)
);

-- NOTIFICATIONS

CREATE TABLE notifications (
    id UUID DEFAULT gen_random_uuid(),
    report_id VARCHAR(13) NOT NULL
        REFERENCES reports(id) ON DELETE CASCADE,
    user_id UUID NOT NULL
        REFERENCES citizens(id) ON DELETE CASCADE,
    title VARCHAR(200) NOT NULL,
    category notification_category_enum,
    created_at TIMESTAMP DEFAULT NOW(),
    read_at TIMESTAMP,
    content TEXT NOT NULL,
    PRIMARY KEY(id)
);

-- ACTION HISTORIES

CREATE TABLE action_histories (
    id UUID DEFAULT gen_random_uuid(),
    action_description TEXT NOT NULL,
    report_id VARCHAR(13) NOT NULL
        REFERENCES reports(id) ON DELETE CASCADE,
    created_at TIMESTAMP DEFAULT NOW(),
    account_id UUID NOT NULL
        REFERENCES accounts(id) ON DELETE RESTRICT,
    PRIMARY KEY(id)
);

-- SESSIONS

CREATE TABLE sessions (
    id UUID DEFAULT gen_random_uuid(),
    account_id UUID NOT NULL
        REFERENCES accounts(id) ON DELETE CASCADE,
    token TEXT NOT NULL UNIQUE,
    created_at TIMESTAMP DEFAULT NOW(),
    expired_at TIMESTAMP,
    PRIMARY KEY(id)
);

table sessions;

SELECT 
    s.id, 
    
    a.id AS "account_id", 
    a.email AS "account_email",
    a.role AS "account_role"

    s.token, 
    s.created_at, 
    s.expired_at 
FROM sessions s
JOIN accounts a ON s.account_id = a.id
WHERE account_id = $1