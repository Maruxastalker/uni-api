-- =========================================================
-- 1) Пересчет компонентов слоя: fn_recalc_layer_components
-- =========================================================
-- Назначение: по слою вычислить расход смеси через укрывистость и
-- разложить на Material / Hardener / Diluent, записав в layer_component_aggregates.
-- Ключи назначения: (quote_guid, layer_guid, nomenclature_guid). :contentReference[oaicite:4]{index=4}
--
-- Источники (по схеме):
--  layers: surface_guid, specification_guid, diluent_guid, diluent_percent,
--          loss_factor, percent_from_area, require_dft, guid. :contentReference[oaicite:5]{index=5}
--  quote_surfaces: area, quote_guid, guid. :contentReference[oaicite:6]{index=6}
--  specifications: dry_residue, dry_layer_thickness_min, numerator_ratio_liter,
--                  denominator_ratio_liter, material_guid, hardener_guid, percent_diluent. :contentReference[oaicite:7]{index=7}
--  nomenclatures: guid, liters, weight, price_per_piece. :contentReference[oaicite:8]{index=8}
--
-- Формулы (чек-лист):
--  H_theor = 1000 * VS / d ;  H_pr = H_theor / LF
--  V_mix   = S_eff / H_pr   (эквивалентно S_eff * (d/VS)/1000 * LF)
--  V_dil   = V_mix * D/100  ; V_total = V_mix + V_dil
--  Разбиение V_mix по ratio_liter: R_m:R_h
--  m = V * rho;  rho = weight_per_piece / liters_per_piece
--
CREATE OR REPLACE FUNCTION refresh_table_occupancy_for_venue(p_venue_guid UUID)
RETURNS void AS $$
BEGIN
    -- 1️⃣ Очистим таблицу
    DELETE FROM table_occupancy WHERE venue_guid = p_venue_guid;

    -- 2️⃣ Создаём временную таблицу с бронями
    CREATE TEMP TABLE tmp_occupancy AS
    SELECT
        bt.table_guid,
        b.venue_guid,
        b.start_time,
        COALESCE(b.actual_end_time, b.expected_end_time) AS end_time,
        CASE
            WHEN b.status IN ('finish', 'no_show') THEN 'occupied'
            ELSE 'reserved'
            END AS status,
        b.guest_count as guest_count
    FROM bookings b
    INNER JOIN booking_tables bt ON bt.booking_guid = b.guid
    WHERE b.deleted_at IS NULL
        AND p_venue_guid = b.venue_guid
        AND b.status NOT IN ('cancelled_user', 'cancelled_venue')
        AND COALESCE(b.expected_end_time, b.actual_end_time) IS NOT NULL
        AND b.start_time::date >= current_date;

    -- 3️⃣ Подготовим данные с LAG в отдельном подзапросе
    WITH ordered AS (
        SELECT
            table_guid,
            venue_guid,
            start_time,
            end_time,
            status,
            LAG(end_time) OVER (PARTITION BY table_guid ORDER BY start_time) AS prev_end_time,
            guest_count
        FROM tmp_occupancy
    ),
         grouped AS (
             SELECT
                 table_guid,
                 venue_guid,
                 start_time,
                 end_time,
                 status,
                 SUM(
                         CASE
                             WHEN prev_end_time IS NULL OR start_time > prev_end_time THEN 1
                             ELSE 0
                             END
                 ) OVER (PARTITION BY table_guid ORDER BY start_time) AS grp,
                 guest_count
             FROM ordered
         )
    INSERT INTO table_occupancy (table_guid, venue_guid, start_time, end_time, status, guest_count)
    SELECT
        table_guid,
        venue_guid,
        MIN(start_time) AS start_time,
        MAX(end_time) AS end_time,
        CASE
            WHEN BOOL_OR(status = 'occupied') THEN 'occupied'
            ELSE 'reserved'
            END AS status,
        MAX(guest_count)
    FROM grouped
    GROUP BY table_guid, venue_guid, grp;

    -- 5️⃣ Удаляем временные данные
    DROP TABLE tmp_occupancy;
END;
$$ LANGUAGE plpgsql;

