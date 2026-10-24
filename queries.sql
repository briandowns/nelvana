-- Helpful queryies for development
PRAGMA foreign_keys = ON;

-- CREATE TABLE IF NOT EXISTS users (
--     id INTEGER PRIMARY KEY,
--     username TEXT NOT NULL UNIQUE,
--     email TEXT,
--     first_name TEXT,
--     last_name TEXT,
--     password TEXT
-- );
--
-- CREATE TABLE IF NOT EXISTS ssh_keys (
--     id INTEGER PRIMARY KEY,
--     user_id INTEGER NOT NULL,
--     public_key TEXT NOT NULL UNIQUE,
--     fingerprint TEXT NOT NULL UNIQUE,
--     FOREIGN KEY (user_id) REFERENCES users(id)
--         ON DELETE CASCADE
-- );
--
-- CREATE TABLE IF NOT EXISTS containers (
--     id INTEGER PRIMARY KEY,
--     user_id INTEGER NOT NULL,
--     name TEXT NOT NULL,
--     container_id TEXT,
--     image TEXT NOT NULL,
--     exec_path TEXT NOT NULL,
--     persistent INTEGER NOT NULL DEFAULT 0,
--     last_started_at INTEGER,
--     last_stopped_at INTEGER,
--     FOREIGN KEY (user_id) REFERENCES users(id)
--         ON DELETE CASCADE
-- );

-- New Roles
INSERT INTO roles (name, description) VALUES ('admin', 'Administrator role with full access');
INSERT INTO roles (name, description) VALUES ('user', 'Regular user role with limited access');

-- New Users
INSERT INTO users (username, email, first_name, last_name, token, role_id)
VALUES ('admin', 'admin@nelvana.skyisland.io', 'admin', 'admin', 'admin', 1);

INSERT INTO users (username, email, first_name, last_name, token, role_id)
VALUES ('bdowns', 'brian.downs@gmail.com', 'Brian', 'Downs', 'asdf1234', 2);

INSERT INTO users (username, email, first_name, last_name, token, role_id)
VALUES ('jchohen', 'calmcacti@gmail.com', 'Jessica', 'Cohen', 'qwerty1234', 2);

-- New Images
INSERT INTO images (name, version, linux) VALUES ('ghcr.io/freebsd/freebsd-runtime', '14.2', 0);
INSERT INTO images (name, version, linux) VALUES ('ghcr.io/freebsd/freebsd-runtime', '14.3', 0);
INSERT INTO images (name, version, linux) VALUES ('ghcr.io/freebsd/freebsd-runtime', '14.4', 0);
INSERT INTO images (name, version, linux) VALUES ('ghcr.io/freebsd/freebsd-runtime', '15.1', 0);
INSERT INTO images (name, version, linux) VALUES ('ghcr.io/freebsd/freebsd-toolchain', '15.1', 0);
INSERT INTO images (name, version, linux) VALUES ('ghcr.io/freebsd/freebsd-notoolchain', '15.1', 0);
INSERT INTO images (name, version, linux) VALUES ('ghcr.io/freebsd/freebsd-static', '14.3', 0);
INSERT INTO images (name, version, linux) VALUES ('ghcr.io/freebsd/freebsd-static', '15.1', 0);
INSERT INTO images (name, version, linux) VALUES ('ghcr.io/freebsd/freebsd-dynamic', '14.3', 0);
INSERT INTO images (name, version, linux) VALUES ('ghcr.io/freebsd/freebsd-dynamic', '15.1', 0);
INSERT INTO images (name, version, linux) VALUES ('docker.io/briandowns/freebsd-dev', '15.1', 0);
INSERT INTO images (name, version, linux) VALUES ('docker.io/briandowns/freebsd-shell', '15.1', 0);
INSERT INTO images (name, version, linux) VALUES ('registry.suse.com/bci/bci-base', '16.0', 1);
INSERT INTO images (name, version, linux) VALUES ('docker.io/library/golang', '1.26.5-alpine', 1);

-- New Containers
INSERT INTO containers (ssh_key_id, name, image, exec_path, persistent)
VALUES (1, 'bdowns-base-1', 'ghcr.io/freebsd/freebsd-runtime:15.1', '/bin/sh', 0);

INSERT INTO containers (ssh_key_id, name, image, exec_path, persistent)
VALUES (2, 'jchohen-base-1', 'ghcr.io/freebsd/freebsd-runtime:14.3', '/bin/sh', 0);

-- New Keys
INSERT INTO ssh_keys (user_id, public_key, fingerprint)
VALUES (1, 'ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAACAQDSW+nhuQErdU3HXQhOZnTp+yup6NokeMEiPbvAHkxQXJS7b8wUK1amVCydfMMpFG/UGNA1E6i/1ZDZTidRH5WGcChBVhF1tSwa6/AqIh/4EjPn00nlJIm/tFWMMUfrfVVH35qaQjVMLWquwW9999b1Pl+32Sc5+mmTbi3LjxGRornscbuxTcC+ZjYGfDs0+fc2njW8bVRHwqRl88AnBo07IdlqWzbj3rxp2og+AC1CoDreyoG8dtbMiwawk2I2dL+VGMmp/fjQPc+rw1TRmsDbiIuwbMfQYhTNtI6L65XltZyYkPOf3okTHouco52w2Lfd1eLYmucOi0yWZoM2fxdi63TNkr7X/JV06SmnrfstyF/UqKXTSpbfEMk5YxpetgfHaCdYe9chrGPKeGg/9Wjx0JlQZ4xJzsOGQbrG2kNn8CeLWlSV3w3hmtr7E/JKaPE7wPcT807JPfzygMGNOMHI8zbt6Ky4ZkWSK0SmQR3qBUUEYlgQxxX6LQjzJ1yInBIv7itnBSZ/80O2ZijrXDD+kntyhfH/WBCoriH23aIvuEMGrQOUJLGX1wMP/Q0iNAy0nOhf3R7mkWATtmi41V+x2xUTQujT0HkR5DVBsWpGnVcw3Z6/Tcs3CZvE/KV1I/71+6Tnlbc7y74sRyUqiUJMYc01HelQY5ASTGp51Z7X6w== bdowns@wks01', 'SHA256:QgNYPCODXNubeSliEsXwcx3z3JrHC8rpmIWFDAxVEys');

INSERT INTO ssh_keys (user_id, public_key, fingerprint)
VALUES (2, 'ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAABgQCppV+NhBMudZyiv/Sfr6mAcoaddXKEg/2mcj8LEIwXQ3ORjd36y7CvW6D6eAjBFFNbZ7/Py7QaX8rv1vpU/b9ijf8FJ5ZoO4Digb/+3Vh0Hi71ulpx+80d0lXLN295f8p+SBHWYXbwpOaiEKx00UyrqzmXXnu1wsa4TkF/BK45vrcEdkTVBCTeA2dPrz0D5G/eA/MfDumxqyGZSe1ARn4W0+u5T09/NCDqjEvy7hc7uXaweK8edRrU2HL1Nv4oqceY42lUj3eCauAZsFR9gHgK2X2XrVk/xwHqXiTo3J6DLMssE2x1akCtt2fCnxJsUTq0XEDnCwBjmFMB9YDdGdUbNuOFmcOVRXC1pTmk7k6JaVr0ODXk+3uDyDr3b1bqcBU9PTNbGPmftUDD1XTo96AcjvhIagOHoaBDwBm+rP15JBTlJKjvEZUA0bgBcZkDZYidpFU83Px+03bVF4lq0SJNrdFuNMfZ+QbmU9b7Iv3acnT3HfDBWnheEpO2ylEnUV8= bdowns@nlpt01', 'SHA256:S29Id6pGeYxh/re8Hn0WYDdwwR4VTkCAWUgnloPFr/w');

INSERT INTO ssh_keys (user_id, public_key, fingerprint)
VALUES (1, 'ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAABgQCcoGvrNnP+KfwqMXoCuJfjI3Tgbbqbbm6sMeuQbUXs6ym7cc3tJRk01m1feUAPDUl0r9x/Wrd+vUde8mIFZm6oHxdhiqY+WC2w5pj42LaMoZ3UyLQFBW8nORllKofUI4TqbTy2jZsoUx/bscIZsZpR0RvOA+KYg4Kdq0tc5aDOQ3BpsmsnCvz5oyGC/nrP3MaMvZEy9ClwE43cb9ERHMlOFeEWPQ3uD6LgqC3HhTBil9CEX0/cKEDBKiYyUgx5R8CAfQVeNZjFSQHGm5CpKHjJiVgCGXUwMIZsHDXuN1IWPuO6IphHDO0ZUSPqfmzz0voy0Oxeek3VQXJVebTyC2onhXdUuha8/8wLt+G0JJtTZPnS3J3dX5uXIaCZdT2kfYiHsPXsfyi3GmLF/Iys/9ceyNIw6PtUIOU+DIYmLPmVUxut1G+vN+fb9t/AQ33HhCRieESwaacfjymYYLscw2+b21mDV01OVYhvkNIbuIdqcIyibi8Ah3sjqq8laBku4RU= bdowns@nlpt01', 'SHA256:zygYS5r+l6FcXxtuvJndGDMpwDp96nplyiZ0ofAyh8I');

