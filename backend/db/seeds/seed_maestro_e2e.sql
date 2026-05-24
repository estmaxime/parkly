-- Deterministic local data for Parkly Maestro HTTP E2E runs.
--
-- This seed is intentionally small and idempotent. It resets only rows owned by
-- the fixed maestro.*@parkly.test accounts and fixed Maestro parking IDs.
-- Password for every seeded account: password123

BEGIN;

CREATE EXTENSION IF NOT EXISTS "pgcrypto";

WITH seed_ids AS (
    SELECT
        '00000000-0000-4000-8000-000000000101'::uuid AS driver_id,
        '00000000-0000-4000-8000-000000000102'::uuid AS reviewer_id,
        '00000000-0000-4000-8000-000000000201'::uuid AS owner_id,
        '00000000-0000-4000-8000-000000000202'::uuid AS admin_id,
        '00000000-0000-4000-8000-000000000301'::uuid AS parking_id,
        '00000000-0000-4000-8000-000000000302'::uuid AS admin_parking_id,
        '00000000-0000-4000-8000-000000000401'::uuid AS active_booking_id,
        '00000000-0000-4000-8000-000000000402'::uuid AS upcoming_booking_id,
        '00000000-0000-4000-8000-000000000404'::uuid AS approval_booking_id,
        '00000000-0000-4000-8000-000000000403'::uuid AS past_booking_id,
        '00000000-0000-4000-8000-000000000501'::uuid AS conversation_id,
        '00000000-0000-4000-8000-000000000601'::uuid AS owner_message_id,
        '00000000-0000-4000-8000-000000000602'::uuid AS driver_message_id,
        '00000000-0000-4000-8000-000000000701'::uuid AS review_id
)
DELETE FROM messages m
USING seed_ids s
WHERE m.conversation_id = s.conversation_id
   OR m.sender_id IN (s.driver_id, s.owner_id);

WITH seed_ids AS (
    SELECT
        '00000000-0000-4000-8000-000000000101'::uuid AS driver_id,
        '00000000-0000-4000-8000-000000000201'::uuid AS owner_id,
        '00000000-0000-4000-8000-000000000501'::uuid AS conversation_id
)
DELETE FROM conversations c
USING seed_ids s
WHERE c.id = s.conversation_id
   OR (c.user1_id = LEAST(s.driver_id, s.owner_id) AND c.user2_id = GREATEST(s.driver_id, s.owner_id));

WITH seed_ids AS (
    SELECT
        '00000000-0000-4000-8000-000000000301'::uuid AS parking_id,
        '00000000-0000-4000-8000-000000000302'::uuid AS admin_parking_id
)
DELETE FROM bookings b
USING seed_ids s
WHERE b.parking_id IN (s.parking_id, s.admin_parking_id);

WITH seed_ids AS (
    SELECT
        '00000000-0000-4000-8000-000000000301'::uuid AS parking_id,
        '00000000-0000-4000-8000-000000000302'::uuid AS admin_parking_id
)
DELETE FROM reviews r
USING seed_ids s
WHERE r.parking_id IN (s.parking_id, s.admin_parking_id);

INSERT INTO users (
    id,
    email,
    password,
    first_name,
    last_name,
    role,
    created_at,
    updated_at,
    deleted_at
)
VALUES
    (
        '00000000-0000-4000-8000-000000000101',
        'maestro.driver@parkly.test',
        crypt('password123', gen_salt('bf', 10)),
        'Maestro',
        'Driver',
        'normal_user',
        now() - interval '30 days',
        now(),
        NULL
    ),
    (
        '00000000-0000-4000-8000-000000000102',
        'maestro.reviewer@parkly.test',
        crypt('password123', gen_salt('bf', 10)),
        'Maestro',
        'Reviewer',
        'normal_user',
        now() - interval '29 days',
        now(),
        NULL
    ),
    (
        '00000000-0000-4000-8000-000000000201',
        'maestro.owner@parkly.test',
        crypt('password123', gen_salt('bf', 10)),
        'Maestro',
        'Owner',
        'parking_owner',
        now() - interval '28 days',
        now(),
        NULL
    ),
    (
        '00000000-0000-4000-8000-000000000202',
        'maestro.admin@parkly.test',
        crypt('password123', gen_salt('bf', 10)),
        'Maestro',
        'Admin',
        'admin',
        now() - interval '27 days',
        now(),
        NULL
    )
ON CONFLICT (id) DO UPDATE SET
    email = EXCLUDED.email,
    password = EXCLUDED.password,
    first_name = EXCLUDED.first_name,
    last_name = EXCLUDED.last_name,
    role = EXCLUDED.role,
    updated_at = now(),
    deleted_at = NULL;

INSERT INTO parkings (
    id,
    owner_id,
    title,
    description,
    address,
    latitude,
    longitude,
    spot_type,
    max_vehicle_size,
    hourly_rate,
    daily_rate,
    minimum_booking_duration_hours,
    entry_instructions,
    no_overnight_parking,
    overnight_removal_time,
    requires_call_before_arrival,
    call_before_arrival_minutes,
    requires_entry_code,
    entry_code,
    created_at,
    updated_at,
    deleted_at
)
VALUES
    (
        '00000000-0000-4000-8000-000000000301',
        '00000000-0000-4000-8000-000000000201',
        'Maestro Main Street Garage',
        'Deterministic HTTP E2E parking used by the local Maestro comprehensive suite.',
        '100 Maestro Main Street, San Francisco, CA',
        37.7761000,
        -122.4189000,
        'garage',
        'suv',
        6.25,
        42.00,
        1,
        'Use the side gate and park in the marked Maestro E2E bay.',
        false,
        NULL,
        false,
        NULL,
        true,
        '8391',
        now() - interval '20 days',
        now(),
        NULL
    ),
    (
        '00000000-0000-4000-8000-000000000302',
        '00000000-0000-4000-8000-000000000201',
        'Maestro Admin Main Street Lot',
        'Unbooked deterministic HTTP E2E parking used by the admin modal checks.',
        '102 Maestro Main Street, San Francisco, CA',
        37.7763000,
        -122.4191000,
        'driveway',
        'suv',
        5.75,
        38.00,
        1,
        'Admin-only E2E listing. Use the marked driveway space.',
        false,
        NULL,
        false,
        NULL,
        false,
        NULL,
        now() - interval '3650 days',
        now(),
        NULL
    )
ON CONFLICT (id) DO UPDATE SET
    owner_id = EXCLUDED.owner_id,
    title = EXCLUDED.title,
    description = EXCLUDED.description,
    address = EXCLUDED.address,
    latitude = EXCLUDED.latitude,
    longitude = EXCLUDED.longitude,
    spot_type = EXCLUDED.spot_type,
    max_vehicle_size = EXCLUDED.max_vehicle_size,
    hourly_rate = EXCLUDED.hourly_rate,
    daily_rate = EXCLUDED.daily_rate,
    minimum_booking_duration_hours = EXCLUDED.minimum_booking_duration_hours,
    entry_instructions = EXCLUDED.entry_instructions,
    no_overnight_parking = EXCLUDED.no_overnight_parking,
    overnight_removal_time = EXCLUDED.overnight_removal_time,
    requires_call_before_arrival = EXCLUDED.requires_call_before_arrival,
    call_before_arrival_minutes = EXCLUDED.call_before_arrival_minutes,
    requires_entry_code = EXCLUDED.requires_entry_code,
    entry_code = EXCLUDED.entry_code,
    updated_at = now(),
    deleted_at = NULL;

INSERT INTO bookings (
    id,
    parking_id,
    user_id,
    status,
    start_time,
    end_time,
    gate_code,
    parking_instructions,
    total_price,
    created_at,
    updated_at,
    deleted_at
)
VALUES
    (
        '00000000-0000-4000-8000-000000000401',
        '00000000-0000-4000-8000-000000000301',
        '00000000-0000-4000-8000-000000000101',
        'active',
        date_trunc('minute', now()) - interval '30 minutes',
        date_trunc('minute', now()) + interval '90 minutes',
        '8391',
        'Use the side gate and park in the marked Maestro E2E bay.',
        12.50,
        now() - interval '2 hours',
        now(),
        NULL
    ),
    (
        '00000000-0000-4000-8000-000000000402',
        '00000000-0000-4000-8000-000000000301',
        '00000000-0000-4000-8000-000000000101',
        'pending',
        date_trunc('minute', now()) + interval '1 day',
        date_trunc('minute', now()) + interval '1 day 2 hours',
        '8391',
        'Use the side gate and park in the marked Maestro E2E bay.',
        12.50,
        now() - interval '1 hour',
        now(),
        NULL
    ),
    (
        '00000000-0000-4000-8000-000000000404',
        '00000000-0000-4000-8000-000000000301',
        '00000000-0000-4000-8000-000000000101',
        'pending',
        date_trunc('minute', now()) + interval '3 days',
        date_trunc('minute', now()) + interval '3 days 2 hours',
        '8391',
        'Use the side gate and park in the marked Maestro E2E bay.',
        12.50,
        now() - interval '30 minutes',
        now(),
        NULL
    ),
    (
        '00000000-0000-4000-8000-000000000403',
        '00000000-0000-4000-8000-000000000301',
        '00000000-0000-4000-8000-000000000101',
        'completed',
        date_trunc('minute', now()) - interval '7 days',
        date_trunc('minute', now()) - interval '7 days' + interval '2 hours',
        '8391',
        'Use the side gate and park in the marked Maestro E2E bay.',
        12.50,
        now() - interval '8 days',
        now(),
        NULL
    )
ON CONFLICT (id) DO UPDATE SET
    parking_id = EXCLUDED.parking_id,
    user_id = EXCLUDED.user_id,
    status = EXCLUDED.status,
    start_time = EXCLUDED.start_time,
    end_time = EXCLUDED.end_time,
    gate_code = EXCLUDED.gate_code,
    parking_instructions = EXCLUDED.parking_instructions,
    total_price = EXCLUDED.total_price,
    updated_at = now(),
    deleted_at = NULL;

INSERT INTO reviews (
    id,
    parking_id,
    user_id,
    rating,
    review_text,
    easy_access,
    safe,
    accurate_listing,
    great_host,
    clean,
    created_at,
    updated_at,
    deleted_at
)
VALUES (
    '00000000-0000-4000-8000-000000000701',
    '00000000-0000-4000-8000-000000000301',
    '00000000-0000-4000-8000-000000000102',
    5,
    'Seeded Maestro review for the HTTP comprehensive parking detail journey.',
    true,
    true,
    true,
    true,
    true,
    now() - interval '5 days',
    now(),
    NULL
)
ON CONFLICT (id) DO UPDATE SET
    parking_id = EXCLUDED.parking_id,
    user_id = EXCLUDED.user_id,
    rating = EXCLUDED.rating,
    review_text = EXCLUDED.review_text,
    easy_access = EXCLUDED.easy_access,
    safe = EXCLUDED.safe,
    accurate_listing = EXCLUDED.accurate_listing,
    great_host = EXCLUDED.great_host,
    clean = EXCLUDED.clean,
    updated_at = now(),
    deleted_at = NULL;

INSERT INTO conversations (
    id,
    user1_id,
    user2_id,
    created_at,
    updated_at,
    deleted_at_user1,
    deleted_at_user2
)
VALUES (
    '00000000-0000-4000-8000-000000000501',
    '00000000-0000-4000-8000-000000000101',
    '00000000-0000-4000-8000-000000000201',
    now() - interval '3 days',
    now() - interval '5 minutes',
    NULL,
    NULL
)
ON CONFLICT (id) DO UPDATE SET
    user1_id = EXCLUDED.user1_id,
    user2_id = EXCLUDED.user2_id,
    updated_at = EXCLUDED.updated_at,
    deleted_at_user1 = NULL,
    deleted_at_user2 = NULL;

INSERT INTO messages (
    id,
    conversation_id,
    sender_id,
    content,
    status,
    sent_at,
    is_edited,
    edited_at,
    deleted_at
)
VALUES
    (
        '00000000-0000-4000-8000-000000000601',
        '00000000-0000-4000-8000-000000000501',
        '00000000-0000-4000-8000-000000000201',
        'The Maestro E2E parking bay is ready for your booking.',
        'read',
        now() - interval '10 minutes',
        false,
        NULL,
        NULL
    ),
    (
        '00000000-0000-4000-8000-000000000602',
        '00000000-0000-4000-8000-000000000501',
        '00000000-0000-4000-8000-000000000101',
        'Thanks, I will use the side gate.',
        'delivered',
        now() - interval '5 minutes',
        false,
        NULL,
        NULL
    )
ON CONFLICT (id) DO UPDATE SET
    conversation_id = EXCLUDED.conversation_id,
    sender_id = EXCLUDED.sender_id,
    content = EXCLUDED.content,
    status = EXCLUDED.status,
    sent_at = EXCLUDED.sent_at,
    is_edited = EXCLUDED.is_edited,
    edited_at = EXCLUDED.edited_at,
    deleted_at = NULL;

SELECT *
FROM (
    VALUES
        ('MAESTRO_HTTP_USER_EMAIL', 'maestro.driver@parkly.test'),
        ('MAESTRO_HTTP_USER_PASSWORD', 'password123'),
        ('MAESTRO_HTTP_OWNER_EMAIL', 'maestro.owner@parkly.test'),
        ('MAESTRO_HTTP_OWNER_PASSWORD', 'password123'),
        ('MAESTRO_HTTP_ADMIN_EMAIL', 'maestro.admin@parkly.test'),
        ('MAESTRO_HTTP_ADMIN_PASSWORD', 'password123'),
        ('MAESTRO_HTTP_PARKING_ID', '00000000-0000-4000-8000-000000000301'),
        ('MAESTRO_HTTP_OWNER_PARKING_ID', '00000000-0000-4000-8000-000000000301'),
        ('MAESTRO_HTTP_ADMIN_PARKING_ID', '00000000-0000-4000-8000-000000000302'),
        ('MAESTRO_HTTP_ADMIN_USER_ID', '00000000-0000-4000-8000-000000000201'),
        ('MAESTRO_HTTP_BOOKING_ID', '00000000-0000-4000-8000-000000000401'),
        ('MAESTRO_HTTP_ACTIVE_BOOKING_ID', '00000000-0000-4000-8000-000000000401'),
        ('MAESTRO_HTTP_UPCOMING_BOOKING_ID', '00000000-0000-4000-8000-000000000402'),
        ('MAESTRO_HTTP_APPROVAL_BOOKING_ID', '00000000-0000-4000-8000-000000000404'),
        ('MAESTRO_HTTP_OWNER_BOOKING_ID', '00000000-0000-4000-8000-000000000402'),
        ('MAESTRO_HTTP_PAST_BOOKING_ID', '00000000-0000-4000-8000-000000000403'),
        ('MAESTRO_HTTP_CONVERSATION_ID', '00000000-0000-4000-8000-000000000501'),
        ('MAESTRO_HTTP_REVIEW_ID', '00000000-0000-4000-8000-000000000701')
) AS seeded(key, value)
ORDER BY key;

COMMIT;
