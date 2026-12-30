-- The library's lending records, made up.
create table loans (id serial primary key, borrower text not null, title text not null, due date not null);
insert into loans (borrower, title, due)
select 'borrower-' || (n % 900), 'title-' || (n % 2600), date '2026-11-01' + (n % 60)
from generate_series(1, 4213) as n;
