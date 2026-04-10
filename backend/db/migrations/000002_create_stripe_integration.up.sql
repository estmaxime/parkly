ALTER TABLE users
    ADD COLUMN stripe_customer_id VARCHAR(255) UNIQUE;

CREATE TABLE parking_sessions
(
    id                       UUID PRIMARY KEY,
    user_id                  UUID REFERENCES users (id),
    spot_id                  UUID,
    status                   VARCHAR(50) DEFAULT 'pending',
    stripe_payment_intent_id VARCHAR(255),
    price_cents              INT NOT NULL,
    created_at               TIMESTAMP   DEFAULT NOW()
);

CREATE TABLE processed_stripe_events
(
    stripe_event_id VARCHAR(255) PRIMARY KEY,
    event_type      VARCHAR(255) NOT NULL,
    processed_at    TIMESTAMP DEFAULT NOW()
);