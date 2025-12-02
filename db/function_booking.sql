CREATE OR REPLACE FUNCTION get_bookings_for_user(
    p_user_guid UUID
)
RETURNS TABLE (
    guid UUID,
    venue_guid UUID,
    venue_name VARCHAR,
    venue_short_address VARCHAR,
    promo_guid UUID,
    user_guid UUID,
    start_time TIMESTAMPTZ,
    expected_end_time TIMESTAMPTZ,
    actual_end_time TIMESTAMPTZ,
    status VARCHAR, -- pending, confirmed, checked_in, finished, cancelled, no_show
    phone VARCHAR, --
    guest_name VARCHAR, --
    guest_count INT,
    special_request TEXT,
    performed_by_guid UUID,
    performed_by_name VARCHAR,

    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ,

    amount NUMERIC,
    paid_at TIMESTAMPTZ,
    payment_guid UUID,
    payment_status VARCHAR,
    menu_items JSON,
    tables JSON
) AS $$
BEGIN
RETURN QUERY
    SELECT
        b.guid,
        b.venue_guid,
        v.name as venue_name,
        v.short_address as venue_short_address,
        b.promo_guid,
        b.user_guid,
        b.start_time,
        b.expected_end_time,
        b.actual_end_time,
        b.status, -- pending, confirmed, checked_in, finished, cancelled, no_show
        b.phone, --
        b.guest_name, --
        b.guest_count,
        b.special_request,
        b.performed_by_guid,
        b.performed_by_name,

        b.created_at,
        b.updated_at,
        b.deleted_at,

        b.amount,
        b.paid_at,
        b.payment_guid,
        b.payment_status,

        -- Меню
        (
            SELECT COALESCE(json_agg(
                                    json_build_object(
                                            'booking_guid', bmi.booking_guid,
                                            'menu_item_guid', bmi.menu_item_guid,
                                            'type', bmi.type,
                                            'title', bmi.title,
                                            'price', bmi.price,
                                            'quantity', bmi.quantity
                                    )
                            ), '[]'::json)
            FROM booking_menu_items bmi
            WHERE bmi.booking_guid = b.guid
        ) as menu_items,

        -- Столы
        (
            SELECT COALESCE(json_agg(
                                    json_build_object(
                                            'booking_guid', bt.booking_guid,
                                            'table_guid', bt.table_guid,
                                            'title', bt.title
                                    )
                            ), '[]'::json)
            FROM booking_tables bt
            WHERE bt.booking_guid = b.guid
        ) as tables

    FROM bookings b
    JOIN venues v ON v.guid = b.venue_guid
    WHERE b.deleted_at IS NULL AND b.user_guid = p_user_guid
    ORDER BY b.start_time DESC;
END;
$$ LANGUAGE plpgsql;