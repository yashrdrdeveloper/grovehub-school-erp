package query

const LockTable = "LOCK TABLE registry.workloads IN SHARE ROW EXCLUSIVE MODE"

const DatabaseOwner = "SELECT pg_get_userbyid(datdba) = current_user FROM pg_database WHERE datname = current_database()"
