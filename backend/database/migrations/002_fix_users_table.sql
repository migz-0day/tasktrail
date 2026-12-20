ALTER TABLE users
DROP CONSTRAINT IF EXISTS users_role_check;

ALTER TABLE users
ALTER COLUMN role DROP DEFAULT;

UPDATE users
SET role = 'user'
WHERE role NOT IN ('user','admin');

ALTER TABLE users
ALTER COLUMN role SET DEFAULT 'user';

ALTER TABLE users 
ADD CONSTRAINT users_role_check CHECK (role IN ('user','admin'));

ALTER TABLE users
ADD COLUMN IF NOT EXISTS status VARCHAR(20) NOT NULL DEFAULT 'active';

ALTER TABLE users
ADD CONSTRAINT users_status_check CHECK ( status IN ('active','disabled'))





