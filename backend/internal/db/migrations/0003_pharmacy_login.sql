-- Optional email/password login for pharmacies, used for testing/seeded
-- accounts so a pharmacy can sign in on the web without going through Telegram.
-- Real pharmacies still authenticate via the Telegram Mini App; these columns
-- are simply NULL for them.

ALTER TABLE pharmacies
    ADD COLUMN IF NOT EXISTS login_email         text,
    ADD COLUMN IF NOT EXISTS login_password_hash text;

CREATE UNIQUE INDEX IF NOT EXISTS pharmacies_login_email_uidx
    ON pharmacies (lower(login_email)) WHERE login_email IS NOT NULL;
