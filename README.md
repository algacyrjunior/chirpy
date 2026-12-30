# Chirpy

## TODOs

- Rewrite bash script in Python as a scripting exercise.
- Create unit test to GetCleanedChirp.

## Database

Connection string to database (dev, localhost only):

Format: `protocol://username:password@host:port/database`

```text
postgres://postgres:postgres@localhost:5432/chirpy
```

Run migrations from `sql/schema`.
Replace `<connection_string>` with your db connection string from above:

```sh
cd sql/schema
goose postgres "<connection_string>" up
```

Revert the last migration:

```sh
cd sql/schema
goose postgres "<connection_string>" down
```

