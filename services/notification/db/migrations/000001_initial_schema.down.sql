drop trigger if exists trigger_push_tokens_updated_at on push_tokens;

drop function if exists set_updated_at();

drop table if exists push_tokens;

drop table if exists processed_events;
