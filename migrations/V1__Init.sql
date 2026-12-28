CREATE TABLE users (
    id CHAR(36) PRIMARY KEY
) ENGINE = InnoDB;

CREATE TABLE models (
    id           CHAR(36) PRIMARY KEY,
    user_id      CHAR(36) NOT NULL,
    display_name TEXT NOT NULL,
    description  TEXT NOT NULL,
    provider     TINYINT UNSIGNED NOT NULL,
    base_url     TEXT NOT NULL,
    base_model   TEXT NOT NULL,
    api_key      VARBINARY(1024),
    create_time  TIMESTAMP(6) NOT NULL,
    update_time  TIMESTAMP(6) NOT NULL,
    version      INT NOT NULL,

    INDEX idx_models_user_id_create_time (user_id, create_time),

    CONSTRAINT fk_models_user_id
        FOREIGN KEY (user_id)
        REFERENCES users (id)
        ON DELETE CASCADE
) ENGINE = InnoDB;

CREATE TABLE agents (
    id                                CHAR(36) PRIMARY KEY,
    user_id                           CHAR(36) NOT NULL,
    alias                             TEXT NOT NULL,
    description                       TEXT NOT NULL,
    internal_system_prompt            MEDIUMTEXT NOT NULL,
    internal_system_prompt_visibility TINYINT UNSIGNED NOT NULL,
    external_system_prompt            MEDIUMTEXT NOT NULL,
    external_system_prompt_visibility TINYINT UNSIGNED NOT NULL,
    create_time                       TIMESTAMP(6) NOT NULL,
    update_time                       TIMESTAMP(6) NOT NULL,
    version                           INT NOT NULL,

    INDEX idx_agents_user_id_create_time (user_id, create_time),

    CONSTRAINT fk_agents_user_id
        FOREIGN KEY (user_id)
        REFERENCES users (id)
        ON DELETE CASCADE
) ENGINE = InnoDB;

CREATE TABLE user_models (
    id          CHAR(36) PRIMARY KEY,
    user_id     CHAR(36) NOT NULL,
    model_id    CHAR(36) NOT NULL,
    create_time TIMESTAMP(6) NOT NULL,
    update_time TIMESTAMP(6) NOT NULL,
    version     INT NOT NULL,

    UNIQUE KEY uq_user_models_user_id_model_id (user_id, model_id),
    INDEX idx_user_models_user_id_create_time (user_id, create_time),

    CONSTRAINT fk_user_models_user_id
        FOREIGN KEY (user_id)
        REFERENCES users (id)
        ON DELETE CASCADE,
    CONSTRAINT fk_user_models_model_id
        FOREIGN KEY (model_id)
        REFERENCES models (id)
        ON DELETE CASCADE
) ENGINE = InnoDB;

CREATE TABLE user_agents (
    id          CHAR(36) PRIMARY KEY,
    user_id     CHAR(36) NOT NULL,
    agent_id    CHAR(36) NOT NULL,
    create_time TIMESTAMP(6) NOT NULL,
    update_time TIMESTAMP(6) NOT NULL,
    version     INT NOT NULL,

    UNIQUE KEY uq_user_agents_user_id_agent_id (user_id, agent_id),
    INDEX idx_user_agents_user_id_create_time (user_id, create_time),

    CONSTRAINT fk_user_agents_user_id
        FOREIGN KEY (user_id)
        REFERENCES users (id)
        ON DELETE CASCADE,
    CONSTRAINT fk_user_agents_agent_id
        FOREIGN KEY (agent_id)
        REFERENCES agents (id)
        ON DELETE CASCADE
) ENGINE = InnoDB;

CREATE TABLE outbox_events (
    id             CHAR(36) PRIMARY KEY,
    type           TEXT NOT NULL,
    aggregate_id   TEXT NOT NULL,
    aggregate_type TEXT NOT NULL,
    payload        JSON NOT NULL,
    occur_time     DATETIME(6) NOT NULL,

    INDEX idx_outbox_events_occur_time (occur_time)
) ENGINE = InnoDB;
