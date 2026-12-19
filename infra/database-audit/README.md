# Optional database-owned audit

This is a separately gated infrastructure track. It does not modify, replace, or feed the existing GrooveHub Audit service automatically.

Before any trigger is installed, review table ownership, allowed fields, sensitive-data redaction, transactional effects, permissions, partition lifecycle, and performance. Obtain explicit approval for database-side changes. Database triggers can record trustworthy database context and allowed row changes; they cannot infer an authenticated application actor unless the existing transaction already supplies trustworthy actor context.

No production tables, triggers, migrations, or audit buckets are configured here.

