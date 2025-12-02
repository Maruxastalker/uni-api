CREATE OR REPLACE FUNCTION get_available_tables(p_venue_guid UUID, p_date DATE)
RETURNS TABLE (
    table_guid UUID,
    free_start TIMESTAMPTZ,
    free_end TIMESTAMPTZ,
    min_guests INT,
    max_guests INT
) AS $$
DECLARE
v_dow SMALLINT;
    v_open_time TIME;
    v_close_time TIME;
    v_exception RECORD;
    v_venue_open TIMESTAMPTZ;
    v_venue_close TIMESTAMPTZ;
BEGIN
    -- Calculate day of week (0=Sunday, 6=Saturday)
    v_dow := EXTRACT(DOW FROM p_date)::SMALLINT;

    -- Check for exception
SELECT * INTO v_exception
FROM venue_schedule_exceptions
WHERE venue_guid = p_venue_guid AND date = p_date;

IF FOUND THEN
        IF v_exception.open_time IS NULL OR v_exception.close_time IS NULL THEN
            -- Assume closed, return empty
            RETURN;
ELSE
            v_open_time := v_exception.open_time;
            v_close_time := v_exception.close_time;
END IF;
ELSE
        -- Get regular schedule
SELECT open_time, close_time INTO v_open_time, v_close_time
FROM venue_schedule
WHERE venue_guid = p_venue_guid AND day_of_week = v_dow;

IF NOT FOUND THEN
    -- No schedule, assume closed
    RETURN;
END IF;
END IF;

    -- Full timestamps for the day
    v_venue_open := (p_date || ' ' || v_open_time)::TIMESTAMPTZ;
    v_venue_close := (p_date || ' ' || v_close_time)::TIMESTAMPTZ;

    -- Handle if close_time is before open_time (overnight)
    IF v_close_time < v_open_time THEN
        v_venue_close := v_venue_close + INTERVAL '1 day';
END IF;



    -- Return free slots for each table
    RETURN QUERY
    WITH active_tables AS (
        SELECT
            t.guid AS table_guid
        FROM tables t
        JOIN venue_zones z ON t.zone_guid = z.guid
        WHERE z.venue_guid = p_venue_guid AND t.is_active = TRUE
    ),
    venue_hours AS (
        SELECT v_venue_open::TIMESTAMPTZ AS open_time,
               v_venue_close::TIMESTAMPTZ AS close_time
    ),
    ordered_bookings AS (
        SELECT
            o.table_guid,
            o.start_time,
            o.end_time,
            LAG(o.end_time) OVER (PARTITION BY o.table_guid ORDER BY o.start_time) AS prev_end
        FROM active_tables at
        LEFT JOIN table_occupancy o ON at.table_guid = o.table_guid
		CROSS JOIN venue_hours vh
		WHERE o.start_time >= vh.open_time AND o.end_time <= vh.close_time
    ),
    free_intervals_base AS (
        -- Интервалы между бронями
        SELECT
            ob.table_guid,
            COALESCE(prev_end, vh.open_time) AS free_start,
            start_time AS free_end
        FROM ordered_bookings ob
        CROSS JOIN venue_hours vh
        WHERE COALESCE(prev_end, vh.open_time) < start_time

        UNION ALL

        -- Интервал после последней брони до закрытия
        SELECT
            o.table_guid,
            MAX(o.end_time) AS free_start,
            vh.close_time AS free_end
        FROM active_tables at
		LEFT JOIN table_occupancy o ON at.table_guid = o.table_guid
        CROSS JOIN venue_hours vh
		WHERE o.start_time >= vh.open_time AND o.end_time <= vh.close_time
        GROUP BY o.table_guid, vh.close_time
        HAVING MAX(o.end_time) < vh.close_time
    ),
    free_intervals AS (
        SELECT * FROM free_intervals_base
        UNION ALL
        -- Добавляем весь интервал, если вообще нет свободных интервалов
        SELECT
            at.table_guid,
            vh.open_time AS free_start,
            vh.close_time AS free_end
        FROM active_tables at
        CROSS JOIN venue_hours vh
        WHERE NOT EXISTS (SELECT 1 FROM free_intervals_base fib WHERE at.table_guid = fib.table_guid)
    )
    SELECT
        fi.table_guid as table_guid,
        fi.free_start AS start_time,
        fi.free_end AS end_time,
        t.min_guests AS min_guests,
        t.max_guests AS max_guests
    FROM free_intervals fi
             LEFT JOIN tables t on fi.table_guid = t.guid
    ORDER BY fi.table_guid, fi.free_start;

END;
$$ LANGUAGE plpgsql;