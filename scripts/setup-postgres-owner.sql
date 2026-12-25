-- Run as a PostgreSQL superuser while connected to db_netverse.
-- The application role must already exist.
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'app_netverse') THEN
        RAISE EXCEPTION 'Role app_netverse does not exist';
    END IF;
END
$$;

ALTER DATABASE db_netverse OWNER TO app_netverse;
ALTER SCHEMA public OWNER TO app_netverse;
GRANT ALL ON SCHEMA public TO app_netverse;

DO $$
DECLARE
    item RECORD;
BEGIN
    FOR item IN
        SELECT tablename FROM pg_tables WHERE schemaname = 'public'
    LOOP
        EXECUTE format(
            'ALTER TABLE public.%I OWNER TO app_netverse',
            item.tablename
        );
    END LOOP;

    FOR item IN
        SELECT sequencename FROM pg_sequences WHERE schemaname = 'public'
    LOOP
        EXECUTE format(
            'ALTER SEQUENCE public.%I OWNER TO app_netverse',
            item.sequencename
        );
    END LOOP;
END
$$;
