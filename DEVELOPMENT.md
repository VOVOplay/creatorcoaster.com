# Development

## Prerequisites:
- Go 1.26+
- [templ](https://templ.guide/quick-start/installation)
- [wgo](https://github.com/bokwoon95/wgo) (optional)

## Running locally:
1) Run the shorthand command from `./src`. This will handle automatic recompilation & reloads when you save a Go file.
```bash
templ generate -watch -proxy="http://localhost:3000" -cmd="go run ."
```
In a code-server instance:
```bash
templ generate -watch -cmd="go run ." --open-browser=false
```

2) In another terminal window, run:
```bash
wgo -file=.css templ generate --notify-proxy
```

3) This project uses MariaDB, but you can also use MySQL with no issues. The provided `docker-compose.yml` an example configuration for a staging database
The database schema is tightly coupled to our discord bot. I recommend you to remake that part to fit your needs, if you're interested in ours, it's in /migrations/
```bash
sudo docker compose --env-file ./src/.env up
```
Running SQL statements directly:
```
sudo docker compose --env-file ./src/.env exec mariadb mariadb -u root -p
```

4) `.env`: The `.env` must be in `./src/.env`. It looks like this:
```bash
INTERNAL_PORT=:3000 # The port used for this web-server

DOMAIN="" # The domain it is on, used as an absolute path for discord cv2 embeds

INVITE_CODE="" # The invite code for your server (not the whole link)

DB_USER="" # Your database user
DB_ADDRESS="" # The host and port your database is hosted on (e.g. 127.0.0.1:3306)
DB_NAME="" # Which database to use on that DB server
DB_PASSWORD="" # The password to that database
DISCORD_CLIENT_ID="" # The OAuth client ID
DISCORD_CLIENT_SECRET="" # The OAuth client secret
REDIRECT_URL="" # The url you set in the discord dev portal as the redirect URL for OAuth
DISCORD_LOGIN_URL="" # The url for logging in, can be generated at "OAuth2 URL Generator" in the discord dev portal

COOKIE_SECRET="" # A randomly generated string for generating cookie hashes

DISCORD_LOGGING_WEBHOOK_URL="" # The webhook URL for sending logs to

WIKI_FIRST_ARTICLE_NAME="" # The name of the first (default) wiki article that should open when loading the wiki page. If an article with this name doesn't exist in the database, the wiki doesn't load.

CHANNEL_PARTIAL_URL="https://discord.com/channels/<YOUR_DISCORD_GUILD_ID>/" # The part of a channel URL before the actual channel ID. Used in generating channel variables for HTML

LOG_DIRECTORY="" # The directory path for where to save log files.
STATIC_MD_CONTENT_DIRECTORY="" # The directory for static markdown files (Resources, About This Website...)
STATIC_FILES_DIRECTORY="" # The directory of statically served files (JS, CSS, fonts...)

IS_PRODUCTION=0 # or 1 if it is production

DB_DOCKER_PORT=WHATEVER:3306 # The valid docker-compose syntax for ports. The part before : is the port used to access it, and the part after is the internal port the database uses.
```
On the server, the .env file must be right next to the running binary

## Compiling the code:
```
# In the root dir:
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o cc_website_bin ./src
```

## Example .env:
```bash
DB_NAME=your_database
DB_PASSWORD=your_password
DB_USER=your_user

DB_DOCKER_PORT=3306:3306
DB_ADDRESS=127.0.0.1:3306

INTERNAL_PORT=:3000

DOMAIN=https://creatorcoaster.com/

INVITE_CODE=creatorcoaster

DISCORD_CLIENT_ID=your_discord_client_id
DISCORD_CLIENT_SECRET=your_discord_client_secret
REDIRECT_URL=http://127.0.0.1:3000/auth/discord/callback
COOKIE_SECRET=random_string

DISCORD_LOGIN_URL=your_oauth_url
DISCORD_LOGGING_WEBHOOK_URL=your_webhook

WIKI_FIRST_ARTICLE_NAME=introduction
CHANNEL_PARTIAL_URL=https://discord.com/channels/your_guild_id/

LOG_DIRECTORY=./logs/
STATIC_MD_CONTENT_DIRECTORY=./static-md-content/
STATIC_FILES_DIRECTORY=./static/

IS_PRODUCTION=1
```