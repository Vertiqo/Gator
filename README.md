1. Prerequisites:

In order to use Gator, Postgres and Go need to be installed on your system.

2. Installation:

To install the latest version of Gator use this line in the terminal:

`go install github.com/vertiqo/gator@latest`

This will compile the binary and place it in your Go bin directory
(typically ~/go/bin) allowing you to run Gator from the Terminal.



3. Setup:

You need a config JSON file named .gatorconfig.json in your home directory,
inside you need to follow this schema to tell the program where your database will be running and with what credentials to log in:

{"db_url":"postgres://<username>:<password>@localhost:5432/gator?sslmode=disable","current_user_name":""}

Now the database has to be created in Postgres, open Postgres with psql in your terminal and run `CREATE DATABASE gator;`

Last step is to run the migrations:
``` goose postgres "postgres://<username>:<password>@localhost:5432/gator" up ```

4. Commands:

Here are a few terminal commands gator can run to get you started:

`gator register <username>`
(registers a new user in the database)
`gator addfeed <url>`
(adds a new feed to the database)
`gator follow <url>`
(lets the current logged in user follow a specific feed)
`gator agg <intervall>`
(starts the aggregator that scrapes all added feeds for new articles with the frequency of the given intervall)
