-- Seed 500 parking owners, 1000 parkings spread across 100 world cities, and
-- 10000 dense San Francisco parkings for map clustering tests.
--
-- Run from the repository root:
--   psql "$DB_URL" -f backend/db/seeds/seed_world_parkings.sql
--
-- The script is idempotent: owner and parking UUIDs are deterministic, so
-- rerunning it updates the same seed records instead of creating duplicates.

BEGIN;

WITH city_seed(city_no, city_name, country, lat, lng, base_hourly_rate) AS (
    VALUES
        (1, 'New York', 'United States', 40.7128000, -74.0060000, 18.00),
        (2, 'Los Angeles', 'United States', 34.0522000, -118.2437000, 16.00),
        (3, 'Chicago', 'United States', 41.8781000, -87.6298000, 14.00),
        (4, 'Miami', 'United States', 25.7617000, -80.1918000, 13.00),
        (5, 'Toronto', 'Canada', 43.6532000, -79.3832000, 15.00),
        (6, 'Vancouver', 'Canada', 49.2827000, -123.1207000, 15.00),
        (7, 'Mexico City', 'Mexico', 19.4326000, -99.1332000, 8.00),
        (8, 'Guadalajara', 'Mexico', 20.6597000, -103.3496000, 7.00),
        (9, 'Bogota', 'Colombia', 4.7110000, -74.0721000, 6.00),
        (10, 'Lima', 'Peru', -12.0464000, -77.0428000, 6.00),
        (11, 'Sao Paulo', 'Brazil', -23.5558000, -46.6396000, 9.00),
        (12, 'Rio de Janeiro', 'Brazil', -22.9068000, -43.1729000, 8.00),
        (13, 'Buenos Aires', 'Argentina', -34.6037000, -58.3816000, 7.00),
        (14, 'Santiago', 'Chile', -33.4489000, -70.6693000, 7.00),
        (15, 'London', 'United Kingdom', 51.5074000, -0.1278000, 22.00),
        (16, 'Paris', 'France', 48.8566000, 2.3522000, 20.00),
        (17, 'Berlin', 'Germany', 52.5200000, 13.4050000, 14.00),
        (18, 'Munich', 'Germany', 48.1351000, 11.5820000, 15.00),
        (19, 'Amsterdam', 'Netherlands', 52.3676000, 4.9041000, 18.00),
        (20, 'Brussels', 'Belgium', 50.8503000, 4.3517000, 14.00),
        (21, 'Zurich', 'Switzerland', 47.3769000, 8.5417000, 24.00),
        (22, 'Vienna', 'Austria', 48.2082000, 16.3738000, 13.00),
        (23, 'Prague', 'Czechia', 50.0755000, 14.4378000, 10.00),
        (24, 'Bratislava', 'Slovakia', 48.1486000, 17.1077000, 8.00),
        (25, 'Budapest', 'Hungary', 47.4979000, 19.0402000, 8.00),
        (26, 'Warsaw', 'Poland', 52.2297000, 21.0122000, 8.00),
        (27, 'Copenhagen', 'Denmark', 55.6761000, 12.5683000, 17.00),
        (28, 'Stockholm', 'Sweden', 59.3293000, 18.0686000, 16.00),
        (29, 'Oslo', 'Norway', 59.9139000, 10.7522000, 18.00),
        (30, 'Helsinki', 'Finland', 60.1699000, 24.9384000, 14.00),
        (31, 'Dublin', 'Ireland', 53.3498000, -6.2603000, 16.00),
        (32, 'Madrid', 'Spain', 40.4168000, -3.7038000, 12.00),
        (33, 'Barcelona', 'Spain', 41.3874000, 2.1686000, 15.00),
        (34, 'Lisbon', 'Portugal', 38.7223000, -9.1393000, 11.00),
        (35, 'Rome', 'Italy', 41.9028000, 12.4964000, 13.00),
        (36, 'Milan', 'Italy', 45.4642000, 9.1900000, 16.00),
        (37, 'Athens', 'Greece', 37.9838000, 23.7275000, 9.00),
        (38, 'Istanbul', 'Turkey', 41.0082000, 28.9784000, 9.00),
        (39, 'Moscow', 'Russia', 55.7558000, 37.6173000, 10.00),
        (40, 'Kyiv', 'Ukraine', 50.4501000, 30.5234000, 6.00),
        (41, 'Cairo', 'Egypt', 30.0444000, 31.2357000, 5.00),
        (42, 'Casablanca', 'Morocco', 33.5731000, -7.5898000, 5.00),
        (43, 'Tunis', 'Tunisia', 36.8065000, 10.1815000, 5.00),
        (44, 'Lagos', 'Nigeria', 6.5244000, 3.3792000, 5.00),
        (45, 'Accra', 'Ghana', 5.6037000, -0.1870000, 4.00),
        (46, 'Nairobi', 'Kenya', -1.2921000, 36.8219000, 5.00),
        (47, 'Addis Ababa', 'Ethiopia', 8.9806000, 38.7578000, 4.00),
        (48, 'Johannesburg', 'South Africa', -26.2041000, 28.0473000, 6.00),
        (49, 'Cape Town', 'South Africa', -33.9249000, 18.4241000, 6.00),
        (50, 'Dubai', 'United Arab Emirates', 25.2048000, 55.2708000, 14.00),
        (51, 'Abu Dhabi', 'United Arab Emirates', 24.4539000, 54.3773000, 12.00),
        (52, 'Doha', 'Qatar', 25.2854000, 51.5310000, 10.00),
        (53, 'Riyadh', 'Saudi Arabia', 24.7136000, 46.6753000, 8.00),
        (54, 'Tel Aviv', 'Israel', 32.0853000, 34.7818000, 13.00),
        (55, 'Amman', 'Jordan', 31.9539000, 35.9106000, 6.00),
        (56, 'Mumbai', 'India', 19.0760000, 72.8777000, 8.00),
        (57, 'Delhi', 'India', 28.7041000, 77.1025000, 7.00),
        (58, 'Bengaluru', 'India', 12.9716000, 77.5946000, 7.00),
        (59, 'Karachi', 'Pakistan', 24.8607000, 67.0011000, 5.00),
        (60, 'Dhaka', 'Bangladesh', 23.8103000, 90.4125000, 5.00),
        (61, 'Colombo', 'Sri Lanka', 6.9271000, 79.8612000, 5.00),
        (62, 'Bangkok', 'Thailand', 13.7563000, 100.5018000, 7.00),
        (63, 'Ho Chi Minh City', 'Vietnam', 10.8231000, 106.6297000, 5.00),
        (64, 'Hanoi', 'Vietnam', 21.0278000, 105.8342000, 5.00),
        (65, 'Kuala Lumpur', 'Malaysia', 3.1390000, 101.6869000, 6.00),
        (66, 'Singapore', 'Singapore', 1.3521000, 103.8198000, 20.00),
        (67, 'Jakarta', 'Indonesia', -6.2088000, 106.8456000, 5.00),
        (68, 'Manila', 'Philippines', 14.5995000, 120.9842000, 6.00),
        (69, 'Hong Kong', 'Hong Kong', 22.3193000, 114.1694000, 24.00),
        (70, 'Taipei', 'Taiwan', 25.0330000, 121.5654000, 12.00),
        (71, 'Seoul', 'South Korea', 37.5665000, 126.9780000, 14.00),
        (72, 'Tokyo', 'Japan', 35.6762000, 139.6503000, 25.00),
        (73, 'Osaka', 'Japan', 34.6937000, 135.5023000, 18.00),
        (74, 'Beijing', 'China', 39.9042000, 116.4074000, 10.00),
        (75, 'Shanghai', 'China', 31.2304000, 121.4737000, 12.00),
        (76, 'Shenzhen', 'China', 22.5431000, 114.0579000, 11.00),
        (77, 'Guangzhou', 'China', 23.1291000, 113.2644000, 10.00),
        (78, 'Chengdu', 'China', 30.5728000, 104.0668000, 8.00),
        (79, 'Sydney', 'Australia', -33.8688000, 151.2093000, 20.00),
        (80, 'Melbourne', 'Australia', -37.8136000, 144.9631000, 18.00),
        (81, 'Brisbane', 'Australia', -27.4698000, 153.0251000, 14.00),
        (82, 'Perth', 'Australia', -31.9523000, 115.8613000, 13.00),
        (83, 'Auckland', 'New Zealand', -36.8509000, 174.7645000, 13.00),
        (84, 'Wellington', 'New Zealand', -41.2865000, 174.7762000, 12.00),
        (85, 'Honolulu', 'United States', 21.3069000, -157.8583000, 14.00),
        (86, 'Reykjavik', 'Iceland', 64.1466000, -21.9426000, 12.00),
        (87, 'Anchorage', 'United States', 61.2181000, -149.9003000, 9.00),
        (88, 'San Francisco', 'United States', 37.7749000, -122.4194000, 22.00),
        (89, 'Seattle', 'United States', 47.6062000, -122.3321000, 16.00),
        (90, 'Boston', 'United States', 42.3601000, -71.0589000, 17.00),
        (91, 'Washington', 'United States', 38.9072000, -77.0369000, 16.00),
        (92, 'Montreal', 'Canada', 45.5017000, -73.5673000, 12.00),
        (93, 'Quebec City', 'Canada', 46.8139000, -71.2080000, 10.00),
        (94, 'Havana', 'Cuba', 23.1136000, -82.3666000, 5.00),
        (95, 'San Juan', 'Puerto Rico', 18.4655000, -66.1057000, 7.00),
        (96, 'Panama City', 'Panama', 8.9824000, -79.5199000, 6.00),
        (97, 'Quito', 'Ecuador', -0.1807000, -78.4678000, 5.00),
        (98, 'Montevideo', 'Uruguay', -34.9011000, -56.1645000, 6.00),
        (99, 'Medellin', 'Colombia', 6.2442000, -75.5812000, 5.00),
        (100, 'Marrakesh', 'Morocco', 31.6295000, -7.9811000, 5.00)
),
owner_seed AS (
    SELECT
        owner_no,
        format('%s-%s-%s-%s-%s',
            substr(owner_hash, 1, 8),
            substr(owner_hash, 9, 4),
            substr(owner_hash, 13, 4),
            substr(owner_hash, 17, 4),
            substr(owner_hash, 21, 12)
        )::uuid AS id,
        'seed.owner' || lpad(owner_no::text, 3, '0') || '@parkly.test' AS email,
        'SeedOwner' || lpad(owner_no::text, 3, '0') AS first_name,
        'Parkly' AS last_name
    FROM (
        SELECT owner_no, md5('parkly-seed-owner-' || owner_no::text) AS owner_hash
        FROM generate_series(1, 500) AS gs(owner_no)
    ) hashed_owners
),
upserted_owners AS (
    INSERT INTO users (
        id,
        email,
        password,
        first_name,
        last_name,
        role,
        created_at,
        updated_at
    )
    SELECT
        id,
        email,
        '$2a$10$7EqJtq98hPqEX7fNZaFWoOhiFYgnMC47.VElNQfEqgZPuKfbw1h8O',
        first_name,
        last_name,
        'parking_owner',
        now() - (owner_no * interval '1 hour'),
        now()
    FROM owner_seed
    ON CONFLICT (email) WHERE deleted_at IS NULL DO UPDATE SET
        first_name = EXCLUDED.first_name,
        last_name = EXCLUDED.last_name,
        role = EXCLUDED.role,
        updated_at = now()
    RETURNING id, email
),
owners AS (
    SELECT os.owner_no, u.id
    FROM owner_seed os
    JOIN upserted_owners u ON u.email = os.email
),
parking_seed AS (
    SELECT
        ((o.owner_no - 1) * 2) + slot_no AS parking_no,
        o.owner_no,
        slot_no,
        o.id AS owner_id,
        city.city_name,
        city.country,
        city.lat,
        city.lng,
        city.base_hourly_rate,
        format('%s-%s-%s-%s-%s',
            substr(parking_hash, 1, 8),
            substr(parking_hash, 9, 4),
            substr(parking_hash, 13, 4),
            substr(parking_hash, 17, 4),
            substr(parking_hash, 21, 12)
        )::uuid AS id
    FROM owners o
    CROSS JOIN generate_series(1, 2) AS slots(slot_no)
    JOIN city_seed city ON city.city_no = ((o.owner_no - 1) % 100) + 1
    CROSS JOIN LATERAL (
        SELECT md5('parkly-seed-parking-' || (((o.owner_no - 1) * 2) + slot_no)::text) AS parking_hash
    ) hashed_parkings
)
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
    updated_at
)
SELECT
    id,
    owner_id,
    city_name || ' Parking ' || lpad(parking_no::text, 4, '0') AS title,
    format('Seeded %s parking in %s, %s. Owner %s listing %s of 2.',
        lower(((ARRAY['driveway', 'garage', 'street'])[((parking_no - 1) % 3) + 1])::text),
        city_name,
        country,
        owner_no,
        slot_no
    ) AS description,
    format('%s Parkly Seed Lane, %s, %s', 100 + (parking_no % 800), city_name, country) AS address,
    round((lat::double precision + sin((parking_no::double precision + slot_no::double precision) * 12.9898) * 0.035)::numeric, 7) AS latitude,
    round((lng::double precision + cos((parking_no::double precision + owner_no::double precision) * 78.2330) * 0.035)::numeric, 7) AS longitude,
    ((ARRAY['driveway', 'garage', 'street'])[((parking_no - 1) % 3) + 1])::spot_type AS spot_type,
    ((ARRAY['compact', 'suv', 'van'])[((parking_no - 1) % 3) + 1])::vehicle_size AS max_vehicle_size,
    round((base_hourly_rate + ((parking_no % 7) * 0.75))::numeric, 2) AS hourly_rate,
    round(((base_hourly_rate + ((parking_no % 7) * 0.75)) * 8)::numeric, 2) AS daily_rate,
    1 + (parking_no % 4) AS minimum_booking_duration_hours,
    CASE
        WHEN parking_no % 5 = 0 THEN 'Use the keypad at the entry gate. The seed code is shown after booking.'
        WHEN parking_no % 3 = 0 THEN 'Pull into the signed Parkly spot and keep the driveway clear.'
        ELSE 'Park in the marked space and message the owner if access is blocked.'
    END AS entry_instructions,
    parking_no % 7 = 0 AS no_overnight_parking,
    CASE WHEN parking_no % 7 = 0 THEN time '22:00' ELSE NULL END AS overnight_removal_time,
    parking_no % 11 = 0 AS requires_call_before_arrival,
    CASE WHEN parking_no % 11 = 0 THEN 10 + ((parking_no % 3) * 10) ELSE NULL END AS call_before_arrival_minutes,
    parking_no % 5 = 0 AS requires_entry_code,
    CASE WHEN parking_no % 5 = 0 THEN lpad(((1000 + parking_no) % 10000)::text, 4, '0') ELSE NULL END AS entry_code,
    now() - ((1000 - parking_no) * interval '1 hour') AS created_at,
    now() AS updated_at
FROM parking_seed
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
    updated_at = now();

WITH sf_owners AS (
    SELECT
        (row_number() OVER (ORDER BY email))::integer AS owner_no,
        id
    FROM users
    WHERE email LIKE 'seed.owner%@parkly.test'
      AND deleted_at IS NULL
),
sf_parking_seed AS (
    SELECT
        gs.parking_no,
        ((gs.parking_no - 1) / 100) AS row_no,
        ((gs.parking_no - 1) % 100) AS col_no,
        o.owner_no,
        o.id AS owner_id,
        format('%s-%s-%s-%s-%s',
            substr(parking_hash, 1, 8),
            substr(parking_hash, 9, 4),
            substr(parking_hash, 13, 4),
            substr(parking_hash, 17, 4),
            substr(parking_hash, 21, 12)
        )::uuid AS id
    FROM generate_series(1, 10000) AS gs(parking_no)
    JOIN sf_owners o ON o.owner_no = ((gs.parking_no - 1) % 500) + 1
    CROSS JOIN LATERAL (
        SELECT md5('parkly-sf-cluster-parking-' || gs.parking_no::text) AS parking_hash
    ) hashed_parkings
)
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
    updated_at
)
SELECT
    id,
    owner_id,
    'San Francisco Cluster Parking ' || lpad(parking_no::text, 5, '0') AS title,
    format('Synthetic San Francisco cluster test parking %s. Owner %s listing for dense map rendering.',
        parking_no,
        owner_no
    ) AS description,
    format('%s Cluster Test Lane, San Francisco, CA', 1000 + (parking_no % 9000)) AS address,
    round((37.7040000::double precision + (row_no::double precision * 0.00125) + sin(parking_no::double precision * 12.9898) * 0.00025)::numeric, 7) AS latitude,
    round((-122.5130000::double precision + (col_no::double precision * 0.00155) + cos(parking_no::double precision * 78.2330) * 0.00025)::numeric, 7) AS longitude,
    ((ARRAY['driveway', 'garage', 'street'])[((parking_no - 1) % 3) + 1])::spot_type AS spot_type,
    ((ARRAY['compact', 'suv', 'van'])[((parking_no - 1) % 3) + 1])::vehicle_size AS max_vehicle_size,
    round((8.00 + ((parking_no % 19) * 0.50))::numeric, 2) AS hourly_rate,
    round(((8.00 + ((parking_no % 19) * 0.50)) * 8)::numeric, 2) AS daily_rate,
    1 + (parking_no % 4) AS minimum_booking_duration_hours,
    CASE
        WHEN parking_no % 13 = 0 THEN 'Use the side gate and park only in the numbered cluster test space.'
        WHEN parking_no % 5 = 0 THEN 'Enter from the alley and keep the driveway apron clear.'
        ELSE 'Park in the marked cluster test space.'
    END AS entry_instructions,
    parking_no % 23 = 0 AS no_overnight_parking,
    CASE WHEN parking_no % 23 = 0 THEN time '23:00' ELSE NULL END AS overnight_removal_time,
    parking_no % 29 = 0 AS requires_call_before_arrival,
    CASE WHEN parking_no % 29 = 0 THEN 10 + ((parking_no % 3) * 10) ELSE NULL END AS call_before_arrival_minutes,
    parking_no % 7 = 0 AS requires_entry_code,
    CASE WHEN parking_no % 7 = 0 THEN lpad(((2000 + parking_no) % 10000)::text, 4, '0') ELSE NULL END AS entry_code,
    now() - ((10000 - parking_no) * interval '2 seconds') AS created_at,
    now() AS updated_at
FROM sf_parking_seed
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
    updated_at = now();

SELECT
    (
        SELECT count(*)
        FROM users
        WHERE email LIKE 'seed.owner%@parkly.test'
          AND deleted_at IS NULL
    ) AS seed_owner_count,
    (
        SELECT count(*)
        FROM parkings p
        JOIN users u ON u.id = p.owner_id
        WHERE u.email LIKE 'seed.owner%@parkly.test'
          AND p.deleted_at IS NULL
    ) AS seed_parking_count,
    (
        SELECT count(*)
        FROM parkings
        WHERE title LIKE 'San Francisco Cluster Parking %'
          AND deleted_at IS NULL
    ) AS san_francisco_cluster_parking_count;

COMMIT;
