CREATE OR REPLACE FUNCTION get_available_menu_for_venue(
    p_venue_guid UUID,
    p_datetime TIMESTAMPTZ,
    p_is_holiday_today BOOLEAN DEFAULT FALSE
)
RETURNS TABLE (
    category_guid UUID,
    category_name VARCHAR,
    category_description TEXT,
    menu_items JSON
) AS $$
DECLARE
p_current_date DATE := p_datetime::DATE;
    p_current_time TIME := p_datetime::TIME;
BEGIN
RETURN QUERY
    WITH available_categories AS (
        SELECT c.guid
        FROM menu_categories c
        WHERE c.is_active = TRUE
        AND c.venue_guid = p_venue_guid  -- Фильтр по заведению
        AND (
            SELECT COALESCE(
                (SELECT mar.is_available
                 FROM menu_entity_rule_links merl
                 JOIN menu_availability_rules mar ON mar.guid = merl.rule_guid
                 WHERE merl.entity_type = 'category' AND merl.entity_guid = c.guid
                 AND mar.venue_guid = p_venue_guid
                 AND (mar.start_date IS NULL OR p_current_date >= mar.start_date)
                 AND (mar.end_date IS NULL OR p_current_date <= mar.end_date)
                 AND (mar.start_time IS NULL OR p_current_time >= mar.start_time)
                 AND (mar.end_time IS NULL OR p_current_time < mar.end_time)
                 AND (mar.days_of_week IS NULL OR EXTRACT(DOW FROM p_current_date) = ANY(mar.days_of_week))
                 AND (mar.is_holiday IS NULL OR mar.is_holiday = p_is_holiday_today)
                 ORDER BY merl.priority DESC
                 LIMIT 1),
                TRUE
            )
        ) = TRUE
    ),
    available_items AS (
        SELECT mi.guid, cd.category_guid
        FROM menu_items mi
        JOIN category_menu_items cd ON cd.menu_item_guid = mi.guid
        JOIN menu_categories c ON c.guid = cd.category_guid  -- Для фильтра по venue
        WHERE mi.is_active = TRUE
        AND c.venue_guid = p_venue_guid  -- Фильтр по заведению через категорию
        AND (
            SELECT COALESCE(
                (SELECT mar.is_available
                 FROM menu_entity_rule_links merl
                 JOIN menu_availability_rules mar ON mar.guid = merl.rule_guid
                 WHERE merl.entity_type = 'item' AND merl.entity_guid = mi.guid
                 AND mar.venue_guid = p_venue_guid
                 AND (mar.start_date IS NULL OR p_current_date >= mar.start_date)
                 AND (mar.end_date IS NULL OR p_current_date <= mar.end_date)
                 AND (mar.start_time IS NULL OR p_current_time >= mar.start_time)
                 AND (mar.end_time IS NULL OR p_current_time < mar.end_time)
                 AND (mar.days_of_week IS NULL OR EXTRACT(DOW FROM p_current_date) = ANY(mar.days_of_week))
                 AND (mar.is_holiday IS NULL OR mar.is_holiday = p_is_holiday_today)
                 ORDER BY merl.priority DESC
                 LIMIT 1),
                (SELECT mar.is_available
                 FROM menu_entity_rule_links merl
                 JOIN menu_availability_rules mar ON mar.guid = merl.rule_guid
                 WHERE merl.entity_type = 'category' AND merl.entity_guid = cd.category_guid
                 AND mar.venue_guid = p_venue_guid
                 AND (mar.start_date IS NULL OR p_current_date >= mar.start_date)
                 AND (mar.end_date IS NULL OR p_current_date <= mar.end_date)
                 AND (mar.start_time IS NULL OR p_current_time >= mar.start_time)
                 AND (mar.end_time IS NULL OR p_current_time < mar.end_time)
                 AND (mar.days_of_week IS NULL OR EXTRACT(DOW FROM p_current_date) = ANY(mar.days_of_week))
                 AND (mar.is_holiday IS NULL OR mar.is_holiday = p_is_holiday_today)
                 ORDER BY merl.priority DESC
                 LIMIT 1),
                TRUE
            )
        ) = TRUE
    )
SELECT
    c.guid AS category_guid,
    c.name AS category_name,
    c.description AS category_description,
    json_agg(
            json_build_object(
                    'name', mi.name,
                    'type', mi.type,
                    'price', mi.price,
                    'guid', mi.guid,
                    'image_url', mi.image_url,
                    'description', mi.description
            )
    ) AS menu_items
FROM available_categories ac
         JOIN menu_categories c ON c.guid = ac.guid
         LEFT JOIN available_items ai ON ai.category_guid = c.guid
         LEFT JOIN menu_items mi ON mi.guid = ai.guid
GROUP BY c.guid, c.name
HAVING COUNT(mi.guid) > 0;
END;
$$ LANGUAGE plpgsql;