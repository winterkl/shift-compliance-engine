-- =============================================================================
-- Shift Compliance & Exchange Engine - Database Schema (PostgreSQL)
-- =============================================================================

-- -----------------------------------------------------------------------------
-- 1. Employees & Organizational Structure
-- -----------------------------------------------------------------------------

CREATE TABLE employee_locations (
    id         SERIAL PRIMARY KEY,
    name       VARCHAR(255) NOT NULL,
    timezone   INTEGER      NOT NULL DEFAULT 3,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE employee_posts (
    id         SERIAL PRIMARY KEY,
    name       VARCHAR(100) NOT NULL,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ
);

CREATE TABLE employee_roles (
    id         SERIAL PRIMARY KEY,
    name       VARCHAR(50) NOT NULL,
    title      VARCHAR(50) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE project_groups (
    id         SERIAL PRIMARY KEY,
    name       VARCHAR(100) NOT NULL,
    status     SMALLINT     NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE projects (
    id          SERIAL PRIMARY KEY,
    group_id    INTEGER      REFERENCES project_groups (id) ON UPDATE CASCADE ON DELETE SET NULL,
    name        VARCHAR(100) NOT NULL,
    begin_at    DATE         NOT NULL,
    end_at      DATE,
    status      SMALLINT     NOT NULL DEFAULT 1,
    description VARCHAR(255),
    has_norm    BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at  TIMESTAMPTZ
);

CREATE TABLE employees (
    id               INTEGER PRIMARY KEY,
    parent_id        INTEGER      REFERENCES employees (id) ON UPDATE CASCADE ON DELETE SET NULL,
    post_id          INTEGER      REFERENCES employee_posts (id) ON UPDATE CASCADE ON DELETE SET NULL,
    role_id          INTEGER      REFERENCES employee_roles (id) ON UPDATE CASCADE ON DELETE SET NULL,
    location_id      INTEGER      REFERENCES employee_locations (id) ON UPDATE CASCADE ON DELETE SET NULL,
    project_id       INTEGER      REFERENCES projects (id) ON UPDATE CASCADE ON DELETE SET NULL,
    project_group_id INTEGER      REFERENCES project_groups (id) ON UPDATE CASCADE ON DELETE SET NULL,
    fio              VARCHAR(150) NOT NULL,
    login            VARCHAR(50)  NOT NULL,
    email            VARCHAR(50),
    rate             REAL         NOT NULL DEFAULT 1,
    status_id        INTEGER      NOT NULL DEFAULT 1,
    hired_at         DATE,
    fired_at         DATE,
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at       TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_employees_project_id ON employees (project_id);
CREATE INDEX idx_employees_parent_id ON employees (parent_id);
CREATE INDEX idx_employees_status_id ON employees (status_id);

CREATE TABLE employee_limit_exchanges (
    id          SERIAL PRIMARY KEY,
    employee_id INTEGER     NOT NULL UNIQUE REFERENCES employees (id) ON UPDATE CASCADE ON DELETE CASCADE,
    month_count SMALLINT    NOT NULL,
    author_id   INTEGER     NOT NULL REFERENCES employees (id) ON UPDATE CASCADE,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- -----------------------------------------------------------------------------
-- 2. Project Exchange Settings & Limits
-- -----------------------------------------------------------------------------

CREATE TABLE project_employee_role (
    id          SERIAL PRIMARY KEY,
    project_id  INTEGER     NOT NULL REFERENCES projects (id) ON UPDATE CASCADE ON DELETE CASCADE,
    employee_id INTEGER     NOT NULL REFERENCES employees (id) ON UPDATE CASCADE ON DELETE CASCADE,
    role_id     INTEGER     NOT NULL REFERENCES employee_roles (id) ON UPDATE CASCADE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (project_id, employee_id, role_id)
);

CREATE TABLE project_limit_exchanges (
    id         SERIAL PRIMARY KEY,
    project_id INTEGER     NOT NULL UNIQUE REFERENCES projects (id) ON UPDATE CASCADE ON DELETE CASCADE,
    day_count  SMALLINT    NOT NULL,
    author_id  INTEGER     NOT NULL REFERENCES employees (id) ON UPDATE CASCADE,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE project_link_exchanges (
    id                SERIAL PRIMARY KEY,
    project_id        INTEGER     NOT NULL REFERENCES projects (id) ON UPDATE CASCADE ON DELETE CASCADE,
    linked_project_id INTEGER     NOT NULL REFERENCES projects (id) ON UPDATE CASCADE ON DELETE CASCADE,
    author_id         INTEGER     NOT NULL REFERENCES employees (id) ON UPDATE CASCADE,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (project_id, linked_project_id)
);

CREATE TABLE project_settings_exchanges (
    id                  SERIAL PRIMARY KEY,
    project_id          INTEGER     NOT NULL UNIQUE REFERENCES projects (id) ON UPDATE CASCADE ON DELETE CASCADE,
    next_days           SMALLINT    NOT NULL,
    is_change_duration  BOOLEAN     NOT NULL DEFAULT FALSE,
    is_auto_approve     BOOLEAN     NOT NULL DEFAULT FALSE,
    auto_cancel_minutes SMALLINT    NOT NULL DEFAULT 15,
    author_id           INTEGER     NOT NULL REFERENCES employees (id) ON UPDATE CASCADE,
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- -----------------------------------------------------------------------------
-- 3. Employee Schedules, Shift Days, Work Shifts & Intraday Events
-- -----------------------------------------------------------------------------

CREATE TABLE schedule_day_types (
    id         SERIAL PRIMARY KEY,
    name       VARCHAR(100) NOT NULL,
    short_name VARCHAR(10)  NOT NULL,
    color      VARCHAR(7)   NOT NULL,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE schedule_event_types (
    id         SERIAL PRIMARY KEY,
    name       VARCHAR(100) NOT NULL,
    color      VARCHAR(7)   NOT NULL,
    is_work    BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE schedule_shifts (
    id               SERIAL PRIMARY KEY,
    project_id       INTEGER      NOT NULL REFERENCES projects (id) ON UPDATE CASCADE,
    employee_id      INTEGER      NOT NULL REFERENCES employees (id) ON UPDATE CASCADE,
    month            DATE         NOT NULL,
    post             VARCHAR(100) NOT NULL,
    agent            VARCHAR(150) NOT NULL,
    parent           VARCHAR(150),
    skill            VARCHAR(50)  NOT NULL,
    rate             REAL         NOT NULL DEFAULT 1,
    work_seconds     INTEGER      NOT NULL DEFAULT 0,
    norm_work_second INTEGER      NOT NULL DEFAULT 0,
    lunch_seconds    INTEGER      NOT NULL DEFAULT 0,
    dinner_seconds   INTEGER      NOT NULL DEFAULT 0,
    status           SMALLINT     NOT NULL DEFAULT 0,
    published_at     TIMESTAMPTZ,
    confirm_at       TIMESTAMPTZ,
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at       TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_schedule_shifts_employee_month ON schedule_shifts (employee_id, month);
CREATE INDEX idx_schedule_shifts_project_month ON schedule_shifts (project_id, month);

CREATE TABLE schedule_shift_days (
    id             SERIAL PRIMARY KEY,
    shift_id       INTEGER     NOT NULL REFERENCES schedule_shifts (id) ON UPDATE CASCADE ON DELETE CASCADE,
    day            DATE        NOT NULL,
    day_type_id    INTEGER     NOT NULL REFERENCES schedule_day_types (id) ON UPDATE CASCADE,
    work_seconds   INTEGER     NOT NULL DEFAULT 0,
    lunch_seconds  INTEGER     NOT NULL DEFAULT 0,
    dinner_seconds INTEGER     NOT NULL DEFAULT 0,
    is_output_work BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (shift_id, day)
);

CREATE INDEX idx_schedule_shift_days_day ON schedule_shift_days (day);
CREATE INDEX idx_schedule_shift_days_shift_id ON schedule_shift_days (shift_id);

CREATE TABLE schedule_work_shifts (
    id             SERIAL PRIMARY KEY,
    shift_day_id   INTEGER     NOT NULL REFERENCES schedule_shift_days (id) ON UPDATE CASCADE ON DELETE CASCADE,
    begin_at       TIMESTAMPTZ NOT NULL,
    end_at         TIMESTAMPTZ NOT NULL,
    work_seconds   INTEGER     NOT NULL DEFAULT 0,
    lunch_seconds  INTEGER     NOT NULL DEFAULT 0,
    dinner_seconds INTEGER     NOT NULL DEFAULT 0,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_schedule_work_shifts_shift_day_id ON schedule_work_shifts (shift_day_id);
CREATE INDEX idx_schedule_work_shifts_begin_end ON schedule_work_shifts (begin_at, end_at);

CREATE TABLE schedule_shift_day_events (
    id            SERIAL PRIMARY KEY,
    shift_day_id  INTEGER      NOT NULL REFERENCES schedule_shift_days (id) ON UPDATE CASCADE ON DELETE CASCADE,
    work_shift_id INTEGER      REFERENCES schedule_work_shifts (id) ON UPDATE CASCADE ON DELETE CASCADE,
    event_type_id INTEGER      NOT NULL REFERENCES schedule_event_types (id) ON UPDATE CASCADE,
    begin_at      TIMESTAMPTZ  NOT NULL,
    end_at        TIMESTAMPTZ  NOT NULL,
    duration      INTEGER      NOT NULL,
    comment       VARCHAR(500),
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_schedule_shift_day_events_shift_day_id ON schedule_shift_day_events (shift_day_id);

-- -----------------------------------------------------------------------------
-- 4. Labor Compliance Rule Engine (tk_template)
-- -----------------------------------------------------------------------------

CREATE TABLE tk_types (
    id         SERIAL PRIMARY KEY,
    name       VARCHAR(100) NOT NULL,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE tk_settings (
    id                 SERIAL PRIMARY KEY,
    type_id            INTEGER     NOT NULL UNIQUE REFERENCES tk_types (id) ON UPDATE CASCADE,
    month_balance      BOOLEAN     NOT NULL DEFAULT FALSE,
    week_rest_minutes  INTEGER     NOT NULL DEFAULT 0,
    shift_rest_minutes INTEGER     NOT NULL DEFAULT 0,
    author_id          INTEGER     NOT NULL REFERENCES employees (id) ON UPDATE CASCADE,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE tk_setting_work_balances (
    id         SERIAL PRIMARY KEY,
    setting_id INTEGER NOT NULL REFERENCES tk_settings (id) ON UPDATE CASCADE ON DELETE CASCADE,
    rate       REAL    NOT NULL,
    deviation  INTEGER NOT NULL
);

CREATE TABLE tk_templates (
    id                 SERIAL PRIMARY KEY,
    name               VARCHAR(100) NOT NULL,
    type_id            INTEGER      NOT NULL REFERENCES tk_types (id) ON UPDATE CASCADE,
    month_balance      BOOLEAN      NOT NULL DEFAULT FALSE,
    week_rest_minutes  INTEGER      NOT NULL DEFAULT 0,
    shift_rest_minutes INTEGER      NOT NULL DEFAULT 0,
    status             SMALLINT     NOT NULL DEFAULT 1,
    author_id          INTEGER      NOT NULL REFERENCES employees (id) ON UPDATE CASCADE,
    created_at         TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at         TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at         TIMESTAMPTZ
);

CREATE TABLE tk_template_work_balance (
    id          SERIAL PRIMARY KEY,
    template_id INTEGER NOT NULL REFERENCES tk_templates (id) ON UPDATE CASCADE ON DELETE CASCADE,
    rate        REAL    NOT NULL,
    deviation   INTEGER NOT NULL
);

CREATE TABLE tk_template_day_types (
    template_id INTEGER NOT NULL REFERENCES tk_templates (id) ON UPDATE CASCADE ON DELETE CASCADE,
    day_type_id INTEGER NOT NULL REFERENCES schedule_day_types (id) ON UPDATE CASCADE ON DELETE CASCADE,
    PRIMARY KEY (template_id, day_type_id)
);

CREATE TABLE tk_employee_templates (
    employee_id INTEGER NOT NULL UNIQUE REFERENCES employees (id) ON UPDATE CASCADE ON DELETE CASCADE,
    template_id INTEGER NOT NULL REFERENCES tk_templates (id) ON UPDATE CASCADE ON DELETE CASCADE,
    PRIMARY KEY (employee_id, template_id)
);

CREATE TABLE tk_project_templates (
    project_id  INTEGER NOT NULL UNIQUE REFERENCES projects (id) ON UPDATE CASCADE ON DELETE CASCADE,
    template_id INTEGER NOT NULL REFERENCES tk_templates (id) ON UPDATE CASCADE ON DELETE CASCADE,
    PRIMARY KEY (project_id, template_id)
);

-- -----------------------------------------------------------------------------
-- 5. Petitions (exchange_shift, correction_schedule, planned_activity)
-- -----------------------------------------------------------------------------

CREATE TABLE petition_types (
    id         SERIAL PRIMARY KEY,
    name       VARCHAR(100) NOT NULL,
    title      VARCHAR(100) NOT NULL,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE petition_statuses (
    id         SERIAL PRIMARY KEY,
    name       VARCHAR(50) NOT NULL,
    color      VARCHAR(7)  NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE petitions (
    id           SERIAL PRIMARY KEY,
    project_id   INTEGER     NOT NULL REFERENCES projects (id) ON UPDATE CASCADE,
    author_id    INTEGER     NOT NULL REFERENCES employees (id) ON UPDATE CASCADE,
    performer_id INTEGER     REFERENCES employees (id) ON UPDATE CASCADE ON DELETE SET NULL,
    type_id      INTEGER     NOT NULL REFERENCES petition_types (id) ON UPDATE CASCADE,
    status_id    INTEGER     NOT NULL REFERENCES petition_statuses (id) ON UPDATE CASCADE,
    begin_at     TIMESTAMPTZ NOT NULL,
    end_at       TIMESTAMPTZ NOT NULL,
    active_to    TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at   TIMESTAMPTZ
);

CREATE INDEX idx_petitions_project_type_status ON petitions (project_id, type_id, status_id);
CREATE INDEX idx_petitions_author_id ON petitions (author_id);
CREATE INDEX idx_petitions_performer_id ON petitions (performer_id);
CREATE INDEX idx_petitions_begin_end ON petitions (begin_at, end_at);

CREATE TABLE petition_approvers (
    petition_id INTEGER     NOT NULL REFERENCES petitions (id) ON UPDATE CASCADE ON DELETE CASCADE,
    employee_id INTEGER     NOT NULL REFERENCES employees (id) ON UPDATE CASCADE ON DELETE CASCADE,
    status      SMALLINT    NOT NULL DEFAULT 0,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (petition_id, employee_id)
);

CREATE TABLE petition_watchers (
    petition_id INTEGER NOT NULL REFERENCES petitions (id) ON UPDATE CASCADE ON DELETE CASCADE,
    employee_id INTEGER NOT NULL REFERENCES employees (id) ON UPDATE CASCADE ON DELETE CASCADE,
    PRIMARY KEY (petition_id, employee_id)
);

CREATE TABLE petition_changes (
    id          SERIAL PRIMARY KEY,
    petition_id INTEGER      NOT NULL REFERENCES petitions (id) ON UPDATE CASCADE ON DELETE CASCADE,
    author_id   INTEGER      NOT NULL REFERENCES employees (id) ON UPDATE CASCADE,
    field       VARCHAR(50)  NOT NULL,
    old_value   VARCHAR(255) NOT NULL,
    new_value   VARCHAR(255) NOT NULL,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_petition_changes_petition_id ON petition_changes (petition_id);

CREATE TABLE petition_comments (
    id          SERIAL PRIMARY KEY,
    petition_id INTEGER       NOT NULL REFERENCES petitions (id) ON UPDATE CASCADE ON DELETE CASCADE,
    author_id   INTEGER       NOT NULL REFERENCES employees (id) ON UPDATE CASCADE,
    text        VARCHAR(1000) NOT NULL,
    created_at  TIMESTAMPTZ   NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at  TIMESTAMPTZ
);

CREATE INDEX idx_petition_comments_petition_id ON petition_comments (petition_id);

CREATE TABLE petition_comment_changes (
    comment_id INTEGER NOT NULL REFERENCES petition_comments (id) ON UPDATE CASCADE ON DELETE CASCADE,
    change_id  INTEGER NOT NULL REFERENCES petition_changes (id) ON UPDATE CASCADE ON DELETE CASCADE,
    PRIMARY KEY (comment_id, change_id)
);

CREATE TABLE petition_schedule_shifts (
    petition_id INTEGER NOT NULL REFERENCES petitions (id) ON UPDATE CASCADE ON DELETE CASCADE,
    shift_id    INTEGER NOT NULL REFERENCES schedule_shifts (id) ON UPDATE CASCADE ON DELETE CASCADE,
    PRIMARY KEY (petition_id, shift_id)
);

CREATE TABLE petition_exchange_shifts (
    id                 SERIAL PRIMARY KEY,
    petition_id        INTEGER     NOT NULL REFERENCES petitions (id) ON UPDATE CASCADE ON DELETE CASCADE,
    shift_day_id       INTEGER     NOT NULL REFERENCES schedule_shift_days (id) ON UPDATE CASCADE,
    work_shift_id      INTEGER     REFERENCES schedule_work_shifts (id) ON UPDATE CASCADE ON DELETE SET NULL,
    initiator_day      DATE        NOT NULL,
    initiator_begin_at TIMESTAMPTZ,
    initiator_end_at   TIMESTAMPTZ,
    status             SMALLINT    NOT NULL DEFAULT 1,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_petition_exchange_shifts_petition_id ON petition_exchange_shifts (petition_id);
CREATE INDEX idx_petition_exchange_shifts_shift_day_id ON petition_exchange_shifts (shift_day_id);

CREATE TABLE petition_exchange_participants (
    id                SERIAL PRIMARY KEY,
    exchange_shift_id INTEGER     NOT NULL REFERENCES petition_exchange_shifts (id) ON UPDATE CASCADE ON DELETE CASCADE,
    employee_id       INTEGER     NOT NULL REFERENCES employees (id) ON UPDATE CASCADE,
    shift_day_id      INTEGER     NOT NULL REFERENCES schedule_shift_days (id) ON UPDATE CASCADE,
    work_shift_id     INTEGER     REFERENCES schedule_work_shifts (id) ON UPDATE CASCADE ON DELETE SET NULL,
    target_day        DATE        NOT NULL,
    target_begin_at   TIMESTAMPTZ,
    target_end_at     TIMESTAMPTZ,
    status            SMALLINT    NOT NULL DEFAULT 1,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_petition_exchange_participants_exchange_shift_id
    ON petition_exchange_participants (exchange_shift_id);
CREATE INDEX idx_petition_exchange_participants_employee_id
    ON petition_exchange_participants (employee_id);

CREATE TABLE petition_correction_schedules (
    id          SERIAL PRIMARY KEY,
    petition_id INTEGER NOT NULL UNIQUE REFERENCES petitions (id) ON UPDATE CASCADE ON DELETE CASCADE,
    operator_id INTEGER NOT NULL REFERENCES employees (id) ON UPDATE CASCADE
);

CREATE INDEX idx_petition_correction_schedules_petition_id
    ON petition_correction_schedules (petition_id);
CREATE INDEX idx_petition_correction_schedules_operator_id
    ON petition_correction_schedules (operator_id);

CREATE TABLE petition_planned_activities (
    id          SERIAL PRIMARY KEY,
    petition_id INTEGER NOT NULL UNIQUE REFERENCES petitions (id) ON UPDATE CASCADE ON DELETE CASCADE
);

CREATE TABLE petition_planned_activity_events (
    id                  SERIAL PRIMARY KEY,
    planned_activity_id INTEGER     NOT NULL REFERENCES petition_planned_activities (id) ON UPDATE CASCADE ON DELETE CASCADE,
    event_type_id       INTEGER     NOT NULL REFERENCES schedule_event_types (id) ON UPDATE CASCADE,
    begin               TIMESTAMPTZ NOT NULL,
    "end"               TIMESTAMPTZ NOT NULL
);

CREATE INDEX idx_petition_planned_activity_events_planned_activity_id
    ON petition_planned_activity_events (planned_activity_id);

CREATE TABLE petition_planned_activity_employees (
    planned_activity_event_id INTEGER NOT NULL REFERENCES petition_planned_activity_events (id) ON UPDATE CASCADE ON DELETE CASCADE,
    employee_id               INTEGER NOT NULL REFERENCES employees (id) ON UPDATE CASCADE ON DELETE CASCADE,
    PRIMARY KEY (planned_activity_event_id, employee_id)
);

-- -----------------------------------------------------------------------------
-- 6. Audit Logs & Notifications
-- -----------------------------------------------------------------------------

CREATE TABLE log_actions (
    id         SERIAL PRIMARY KEY,
    section    VARCHAR(50)  NOT NULL,
    action     VARCHAR(50)  NOT NULL,
    title      VARCHAR(100) NOT NULL,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (section, action)
);

CREATE TABLE log_events (
    id          BIGSERIAL PRIMARY KEY,
    action_id   INTEGER     NOT NULL REFERENCES log_actions (id) ON UPDATE CASCADE,
    employee_id INTEGER     REFERENCES employees (id) ON UPDATE CASCADE ON DELETE SET NULL,
    ip          VARCHAR(45),
    data        JSONB       NOT NULL DEFAULT '{}'::jsonb,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_log_events_action_created ON log_events (action_id, created_at DESC);

CREATE TABLE notifications (
    id           BIGSERIAL PRIMARY KEY,
    recipient_id INTEGER      NOT NULL REFERENCES employees (id) ON UPDATE CASCADE ON DELETE CASCADE,
    sender_id    INTEGER      REFERENCES employees (id) ON UPDATE CASCADE ON DELETE SET NULL,
    title        VARCHAR(255) NOT NULL,
    message      TEXT         NOT NULL,
    link         VARCHAR(255),
    is_read      BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_notifications_recipient_unread ON notifications (recipient_id, is_read, created_at DESC);