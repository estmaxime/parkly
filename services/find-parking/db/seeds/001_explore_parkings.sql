-- Local-run seed for the search index, to try search without parking-operation and booking-payment, whose
-- events fill it otherwise. Never load it into a shared environment.
-- Load it after the service has started once (it applies the migrations on start):
--   psql "postgres://parkly:change-me@localhost:5432/find_parking" -f db/seeds/001_explore_parkings.sql
-- Re-running it changes nothing: every row has a fixed id and conflicts are skipped.
--
-- Listings around central Kyiv. Distances are from the spec's example point (50.4501, 30.5234), and the hourly
-- price is the hourly rate, or the daily rate / 24 when there is none:
--   name                       spot type         size     hourly price   rating        distance
--   Khreshchatyk garage        garage            suv      3.50           4.60 (12)     ~60 m
--   Maidan driveway            driveway          compact  2.00           4.20 (5)      ~240 m
--   Opera street spot          street            compact  1.00 (daily)   no stats row  ~800 m
--   Lva Tolstoho EV garage     electric_vehicle  suv      5.00           4.90 (30)     ~630 m
--   Pechersk van driveway      driveway          van      4.00           no reviews    ~820 m
--   Podil garage               garage            van      2.00 (daily)   3.80 (4)      ~1.8 km, outside the 1200 m default
--   Closed listing             street            compact  1.00           -             ~30 m, deleted: never in results

insert into explore_parkings (id, title, description, address, location, cover_photo_id, spot_type, max_vehicle_size,
                              hourly_rate, daily_rate, minimum_booking_duration_hours, created_at, updated_at,
                              deleted_at)
values ('8b0f5a52-1c1e-4b55-9f0a-2d6f6c1a0001', 'Khreshchatyk garage',
        '100% covered underground garage, 24/7 access.', '22 Khreshchatyk St, Kyiv',
        ST_SetSRID(ST_MakePoint(30.5240, 50.4505), 4326)::geography, 'c0ffee00-0000-4000-8000-000000000001',
        'garage', 'suv', 3.50, 20.00, 2, '2026-11-02 09:00:00+02', '2026-11-02 09:00:00+02', null),
       ('8b0f5a52-1c1e-4b55-9f0a-2d6f6c1a0002', 'Maidan driveway',
        'Private driveway two minutes from Maidan.', '5 Mykhailivska St, Kyiv',
        ST_SetSRID(ST_MakePoint(30.5250, 50.4520), 4326)::geography, 'c0ffee00-0000-4000-8000-000000000002',
        'driveway', 'compact', 2.00, null, 1, '2026-11-10 12:30:00+02', '2026-11-10 12:30:00+02', null),
       ('8b0f5a52-1c1e-4b55-9f0a-2d6f6c1a0003', 'Opera street spot',
        'Marked street spot, day passes only.', '50 Volodymyrska St, near the Opera, Kyiv',
        ST_SetSRID(ST_MakePoint(30.5135, 50.4467), 4326)::geography, null,
        'street', 'compact', null, 24.00, 1, '2026-12-01 08:00:00+02', '2026-12-01 08:00:00+02', null),
       ('8b0f5a52-1c1e-4b55-9f0a-2d6f6c1a0004', 'Lva Tolstoho EV garage',
        'Garage with a 22 kW charger.', '9 Lva Tolstoho St, Kyiv',
        ST_SetSRID(ST_MakePoint(30.5170, 50.4540), 4326)::geography, 'c0ffee00-0000-4000-8000-000000000004',
        'electric_vehicle', 'suv', 5.00, 40.00, 1, '2026-10-15 18:00:00+02', '2026-10-15 18:00:00+02', null),
       ('8b0f5a52-1c1e-4b55-9f0a-2d6f6c1a0005', 'Pechersk van driveway',
        'Wide driveway that takes a van.', '14 Shovkovychna St, Kyiv',
        ST_SetSRID(ST_MakePoint(30.5300, 50.4440), 4326)::geography, null,
        'driveway', 'van', 4.00, 30.00, 3, '2026-12-12 10:00:00+02', '2026-12-12 10:00:00+02', null),
       ('8b0f5a52-1c1e-4b55-9f0a-2d6f6c1a0006', 'Podil garage',
        'Heated garage in Podil, daily rate only.', '3 Kontraktova Sq, Kyiv',
        ST_SetSRID(ST_MakePoint(30.5150, 50.4650), 4326)::geography, 'c0ffee00-0000-4000-8000-000000000006',
        'garage', 'van', null, 48.00, 1, '2026-09-20 07:45:00+02', '2026-09-20 07:45:00+02', null),
       ('8b0f5a52-1c1e-4b55-9f0a-2d6f6c1a0007', 'Closed listing',
        'Deleted by its owner.', '20 Khreshchatyk St, Kyiv',
        ST_SetSRID(ST_MakePoint(30.5236, 50.4503), 4326)::geography, null,
        'street', 'compact', 1.00, null, 1, '2026-08-01 09:00:00+02', '2026-12-18 09:00:00+02',
        '2026-12-18 09:00:00+02')
on conflict (id) do nothing;

insert into parking_stats (parking_id, rating_avg, rating_count, easy_access, safe, accurate_listing, great_host, clean,
                           total_bookings)
values ('8b0f5a52-1c1e-4b55-9f0a-2d6f6c1a0001', 4.60, 12, true, true, false, false, true, 37),
       ('8b0f5a52-1c1e-4b55-9f0a-2d6f6c1a0002', 4.20, 5, true, false, true, false, false, 12),
       ('8b0f5a52-1c1e-4b55-9f0a-2d6f6c1a0004', 4.90, 30, true, true, true, true, true, 120),
       ('8b0f5a52-1c1e-4b55-9f0a-2d6f6c1a0005', 0, 0, false, false, false, false, false, 3),
       ('8b0f5a52-1c1e-4b55-9f0a-2d6f6c1a0006', 3.80, 4, false, true, false, true, false, 9)
on conflict (parking_id) do nothing;
