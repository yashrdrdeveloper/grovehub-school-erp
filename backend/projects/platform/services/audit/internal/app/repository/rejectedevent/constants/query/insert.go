package query

const Insert = "INSERT INTO audit.rejected_events(fingerprint,event_type,reason,payload_bytes) VALUES (?,?,?,?) ON CONFLICT (fingerprint) DO NOTHING"
