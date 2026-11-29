-- Session generations are owned exclusively by Platform Registry.
DROP TRIGGER school_session_generation ON school_registry.schools;
DROP FUNCTION school_registry.advance_session_generation();
ALTER TABLE school_registry.schools DROP COLUMN session_generation;
