-- The reference is what the customer's receipt shows.
CREATE TABLE orders (
    number integer PRIMARY KEY,
    reference uuid NOT NULL UNIQUE,
    customer text NOT NULL,
    item text NOT NULL,
    pence integer NOT NULL,
    taken_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE last_number (number integer NOT NULL);
INSERT INTO last_number VALUES (1000);
CREATE ROLE shop LOGIN;
GRANT SELECT, INSERT ON orders TO shop;
GRANT SELECT, UPDATE ON last_number TO shop;
