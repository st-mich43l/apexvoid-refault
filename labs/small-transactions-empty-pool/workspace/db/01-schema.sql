CREATE EXTENSION pg_stat_statements;

CREATE ROLE gatepost LOGIN PASSWORD 'lab-only-password';

CREATE TABLE events (
    id   int  PRIMARY KEY,
    name text NOT NULL
);

CREATE TABLE tickets (
    code     text PRIMARY KEY,
    event_id int  NOT NULL REFERENCES events,
    order_id int  NOT NULL,
    holder   text NOT NULL,
    seat     text NOT NULL,
    used_at  timestamptz
);
CREATE INDEX ON tickets (order_id);
CREATE INDEX ON tickets (event_id) WHERE used_at IS NOT NULL;

CREATE TABLE wallet_passes (
    id          bigserial PRIMARY KEY,
    ticket_code text NOT NULL REFERENCES tickets,
    signature   text
);
CREATE INDEX ON wallet_passes (ticket_code);

INSERT INTO events VALUES
    (1, 'Harbour Lights, Friday'),
    (2, 'Harbour Lights, Saturday');

-- Six tickets to an order. Friday is A-0001 to A-0240, Saturday B-00001 to B-30000.
INSERT INTO tickets (code, event_id, order_id, holder, seat)
SELECT code, event_id, order_id,
       (ARRAY['Ada','Bo','Cam','Dee','Eli','Fay','Gus','Hal','Ivy','Jun','Kit'])[1 + n % 11] || ' ' ||
       (ARRAY['Archer','Brook','Castle','Dunn','Ellis','Frost','Grey'])[1 + n % 7],
       'Row ' || (1 + (n - 1) / 30) || ', seat ' || (1 + (n - 1) % 30)
FROM (
    SELECT n, 'A-' || lpad(n::text, 4, '0') AS code, 1 AS event_id, 1 + (n - 1) / 6 AS order_id
    FROM generate_series(1, 240) AS n
    UNION ALL
    SELECT n, 'B-' || lpad(n::text, 5, '0'), 2, 1000 + (n - 1) / 6
    FROM generate_series(1, 30000) AS n
) AS seed;

GRANT SELECT ON events TO gatepost;
GRANT SELECT, UPDATE ON tickets TO gatepost;
GRANT SELECT, INSERT, UPDATE ON wallet_passes TO gatepost;
GRANT USAGE ON SEQUENCE wallet_passes_id_seq TO gatepost;
