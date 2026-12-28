# Tools only: this container uses pg_dump and psql, it does not run a server.
# Keep this major version equal to the db service in compose.yaml.
FROM postgres:17-alpine
ENTRYPOINT ["sh", "/app/run.sh"]
