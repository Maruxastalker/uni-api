CREATE OR REPLACE FUNCTION get_public_venues(
    p_datetime TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
)
RETURNS TABLE (
    guid UUID,
    network_guid UUID,
    network_name VARCHAR,
    owner_user_guid UUID,
    name VARCHAR,
    tags VARCHAR[],
    description TEXT,
    category VARCHAR,
    address TEXT,
    short_address VARCHAR,
    seq INT,
    latitude NUMERIC,
    longitude NUMERIC,
    delivery_radius_km NUMERIC,
    booking_horizon_day INT,
    rating NUMERIC,
    verified BOOLEAN,
    status VARCHAR,
    open_time TIME,
    close_time TIME,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ,
    contacts JSON,
    works_day JSON,
    images TEXT[]
) AS $$
BEGIN
RETURN QUERY
    WITH current_week AS (
    SELECT
        date_seq::date AS date,
        EXTRACT(DOW FROM date_seq) AS day_of_week
    FROM generate_series(
        DATE_TRUNC('week', p_datetime)::date,
        DATE_TRUNC('week', p_datetime)::date + INTERVAL '6 days',
        '1 day'::interval
    ) AS date_seq
),
schedule_data AS (
    SELECT
        v.guid AS venue_guid,
        w.date::timestamptz,
        w.day_of_week,
        COALESCE(vse.open_time, vs.open_time) AS open_time,
        COALESCE(vse.close_time, vs.close_time) AS close_time,
        vse.reason
    FROM venues v
    CROSS JOIN current_week w
    LEFT JOIN venue_schedule_exceptions vse
        ON vse.venue_guid = v.guid
        AND vse.date = w.date
        AND vse.deleted_at IS NULL
    LEFT JOIN venue_schedule vs
        ON vs.venue_guid = v.guid
        AND vs.day_of_week = w.day_of_week
    WHERE v.deleted_at IS NULL
),
today_schedule AS (
    SELECT
        v.guid AS venue_guid,
        COALESCE(vse.open_time, vs.open_time) AS today_open_time,
        COALESCE(vse.close_time, vs.close_time) AS today_close_time
    FROM venues v
    LEFT JOIN venue_schedule_exceptions vse
        ON vse.venue_guid = v.guid
        AND vse.date = p_datetime::date
        AND vse.deleted_at IS NULL
    LEFT JOIN venue_schedule vs
        ON vs.venue_guid = v.guid
        AND vs.day_of_week = EXTRACT(DOW FROM p_datetime)
    WHERE v.deleted_at IS NULL
)
SELECT
    v.guid,
    v.network_guid,
    vn.name AS network_name,
    v.owner_user_guid,
    v.name,
    v.tags,
    v.description,
    v.category,
    v.address,
    v.short_address,
    v.seq,
    v.latitude,
    v.longitude,
    v.delivery_radius_km,
    v.booking_horizon_day,
    v.rating,
    v.verified,
    v.status,
    ts.today_open_time AS open_time,
    ts.today_close_time AS close_time,
    v.created_at,
    v.updated_at,
    v.deleted_at,

    -- Контакты
    (
        SELECT COALESCE(json_agg(vc_row), '[]'::json)
        FROM (
                 SELECT DISTINCT jsonb_build_object(
                                         'type', vc.type,
                                         'value', vc.value
                                 ) AS vc_row
                 FROM venue_contacts vc
                 WHERE vc.venue_guid = v.guid
             ) AS vc_sub
    ) AS contacts,

    -- Расписание на текущую неделю
    (
        SELECT COALESCE(json_agg(sd_row ORDER BY sd_row->>'date'), '[]'::json)
        FROM (
                 SELECT DISTINCT jsonb_build_object(
                                         'date', sd.date,
                                         'day_of_week', sd.day_of_week,
                                         'open_time', sd.open_time,
                                         'close_time', sd.close_time,
                                         'reason', sd.reason
                                 ) AS sd_row
                 FROM schedule_data sd
                 WHERE sd.venue_guid = v.guid
             ) AS sd_sub
    ) AS works_day,

    -- Изображения
    (
        SELECT COALESCE(array_agg(DISTINCT vm.url), '{}'::text[])
        FROM venue_media vm
        WHERE vm.venue_guid = v.guid AND vm.media_type = 'image'
    ) AS images

FROM venues v
         LEFT JOIN venue_networks vn ON vn.guid = v.network_guid
         LEFT JOIN today_schedule ts ON ts.venue_guid = v.guid
WHERE v.deleted_at IS NULL
  AND v.verified = TRUE
  AND v.status = 'active'
ORDER BY v.seq DESC;
END;
$$ LANGUAGE plpgsql;
