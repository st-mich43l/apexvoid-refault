# Major version of pg_dump: "pg_dump (PostgreSQL) 17.2" prints 17.
pg_dump --version | awk '{ split($3, v, "."); print v[1] }'
