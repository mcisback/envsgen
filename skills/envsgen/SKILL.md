---
name: envsgen
description: Manage application and infrastructure configuration using the Envsgen CLI. Use when creating or editing Envsgen TOML files, generating dotenv, JSON, YAML, Docker Compose, Caddyfiles or Bash exports, migrating duplicated environment configs to a single source of truth, or debugging imports, interpolation and environment inheritance.
---

# Envsgen

Envsgen is a Go CLI that reads one TOML configuration (optionally split across imported files), selects one table, resolves `${...}` references and prints it as dotenv, JSON, YAML, Docker Compose, Caddyfile or a Bash export script.

TOML is the source of truth. Generated files are derived artifacts: change the TOML and regenerate, never patch the output.

**Contents:** [Quick start](#quick-start) · [Rules that prevent most mistakes](#rules-that-prevent-most-mistakes) · [Workflow](#workflow) · [Installation](#installation) · [CLI reference](#cli-reference) · [Sections and inheritance](#sections-and-inheritance) · [Expansion](#expansion---expand) · [Interpolation](#interpolation) · [Types and numbers](#types-and-numbers) · [Imports](#imports) · [Output formats](#output-formats) · [Docker Compose](#docker-compose) · [Caddyfile](#caddyfile) · [Complete project example](#complete-project-example) · [Migrating existing configs](#migrating-existing-configs) · [Troubleshooting](#troubleshooting) · [Safety](#safety) · [Unsupported features](#unsupported-features)

## Quick start

`config.toml`:

```toml
[shared]
DOMAIN = "example.com"
API_VERSION = "v1"

[backend]
PORT = "8000"
LOG_LEVEL = "info"
BASE_URL = "https://${shared.DOMAIN}/api/${shared.API_VERSION}"

[backend.local]
BASE_URL = "http://localhost:${backend.PORT}/api/${shared.API_VERSION}"
DEBUG = true

[backend.production]
DEBUG = false
JWT_SECRET = "${envs.JWT_SECRET_PROD}"
```

```bash
envsgen config.toml backend.local                      # dotenv to stdout
envsgen config.toml backend.local -o .env.local        # dotenv to a file
envsgen config.toml backend.local --json               # JSON to stdout
JWT_SECRET_PROD=... envsgen config.toml backend.production -o .env.production
```

Output of the first command (`PORT` and `LOG_LEVEL` are inherited from `[backend]`; `BASE_URL` is overridden):

```dotenv
PORT=8000
LOG_LEVEL=info
BASE_URL=http://localhost:8000/api/v1
DEBUG=true
```

Dotenv, Bash and Caddy line order is random on every run. JSON and YAML keys are sorted.

## Rules that prevent most mistakes

1. **Argument order is fixed:** `envsgen <config.toml> <section> [options]`. Options before the section do not work.
2. **The section must be a table** (`backend.local`), never a key (`backend.local.PORT`, which panics).
3. **Quote numbers whose text matters:** `VERSION = "1.10"`. Unquoted, it becomes `1.1`; see [Types and numbers](#types-and-numbers).
4. **`-o` replaces an existing file without asking**, but only after generation succeeds. A failed run leaves it unchanged, and Envsgen refuses to overwrite the config or any imported file.
5. **Unset OS variables are errors in strict mode; empty ones are not.** Under `--docker` or `-iv`, an unset `${envs.NAME}` stays in the output as literal text.
6. **`--docker` turns strict checking off.** Put `--strict-vars-check` *after* `--docker` to turn it back on.
7. **`--expand`, `--docker` and `--caddy` disable parent inheritance.** Only the selected subtree is output.
8. **Unknown options are ignored without an error.** `--output=file` and `-o=file` do nothing; write `--output file`.
9. **Dotenv values are written raw, without quoting.** Inspect values containing quotes, `$`, backticks, `#`, or newlines.

### Older versions

This file describes v1.1.0 and later. Version **v1.0.1 and earlier** (shown by running `envsgen` with no arguments) has these bugs; upgrade, or work around them:

| Bug in v1.0.1 and earlier                                                          | Workaround                                      |
| ---------------------------------------------------------------------------------- | ----------------------------------------------- |
| Unquoted decimals and referenced integers from 1,000,000 are corrupted             | Quote every number                              |
| `-o` empties its target before reading the config, even if it is the source TOML   | Generate to a temporary file, then move it      |
| Unset `${envs.NAME}` silently becomes an empty string                              | Check variables before generating               |
| `--bash` values are not escaped, so `$(...)` and backticks run when sourced        | Do not source values you have not inspected     |

## Workflow

1. Inspect existing TOML files, `#!import` lines, generation scripts, consumers and output paths. Keep existing naming conventions (for example `prod` versus `production`).
2. Run `command -v envsgen`. Running `envsgen` with no arguments prints the version and options.
3. Identify the section, format and environment required. Put common values in shared tables or parent sections, and differences in child sections.
4. Reference shared values with `${...}` instead of duplicating them. Read secrets from `${envs.NAME}`.
5. Verify required OS variables are set and not empty, without printing their values.
6. Generate. A failed run leaves the destination unchanged, but a successful one replaces it: use a temporary file when the result must be validated before it goes live.
7. Validate with the consumer (`docker compose config`, `caddy validate`, `jq`, `bash -n`, or the application itself).
8. Report changed sources, generated paths, missing prerequisites and what was or was not validated. Do not print secrets.

## Installation

Requires Go 1.25+ (Go 1.21+ can download the required toolchain automatically). From an Envsgen source checkout:

```bash
make build                                  # ./builds/envsgen
make install                                # /usr/local/bin/envsgen
INSTALL_DIR=$HOME/.local/bin make install   # custom directory
go build -o envsgen .                       # without make
go build -o "$(go env GOPATH)/bin/envsgen" . # into the Go bin directory
make test                                   # run the test suite
make uninstall                              # remove the detected installation
```

Cross-compile into `builds/` with `make linux` (amd64), `make darwin` (Intel macOS), `make silicon` (Apple Silicon), `make windows` (amd64), or `make release` (cleans `builds/`, then builds all four). `make clean` deletes `builds/`.

Do not use `go install ./`: the module is named `main`, so it installs a binary called `main`. For the same reason, `go test ./...` fails; use `make test`.

Installing this skill does not install the CLI. Do not install system-wide or fetch a binary without the user's agreement.

## CLI reference

```text
envsgen <path/to/config.toml> <section> [options]
```

| Option                  | Alias           | Effect                                                                          |
| ----------------------- | --------------- | ------------------------------------------------------------------------------- |
| `--dotenv`              | `-de`           | `KEY=value` lines (default)                                                     |
| `--json`                | `-j`            | Indented JSON                                                                   |
| `--yaml`                | `-y`            | YAML                                                                            |
| `--bash`                | `--envs`, `-ev` | Bash script of `export KEY="value"` lines                                       |
| `--docker`              | `-d`            | YAML for Compose; also enables expansion and ignores missing references         |
| `--caddy`               | `-cy`           | Caddyfile (beta); also enables expansion                                        |
| `--output PATH`         | `-o PATH`       | Write to a file; the parent directory must exist                                |
| `--expand`              | `-e`            | Include nested tables recursively (implemented, but missing from `--help`)      |
| `--allow-shell`         |                 | Run commands in `` ${`...`} ``                                                  |
| `--ignore-missing-vars` | `-iv`           | Leave unresolved `${...}` text in place                                         |
| `--strict-vars-check`   | `-sv`           | Fail on missing references and unset OS variables (default, except `--docker`)  |
| `--verbose`             | `-v`            | Print skipped shell commands and ignored references to stderr                   |
| `--help`                | `-h`            | Show version and usage                                                          |

### Option order matters

Options are applied left to right:

```bash
envsgen config.toml docker.local --docker --strict-vars-check   # strict
envsgen config.toml docker.local --strict-vars-check --docker   # NOT strict
envsgen config.toml backend --json --yaml                       # YAML: last format wins
envsgen config.toml docker.local --docker --json                # Compose data as expanded JSON
```

Short options cannot be combined (`-jv` is silently ignored). The output format is never inferred from the filename: `-o config.json` without `--json` writes dotenv.

### Exit status and errors

| Situation                                                | Exit code |
| -------------------------------------------------------- | --------- |
| Success, help, or **no section given**                   | 0         |
| Read, parse, lookup, unset variable, shell or output error | 1       |
| Section points at a scalar, or references form a cycle   | 2 (crash) |

Most error messages go to **stdout**, so `envsgen ... > .env` can write an error message into `.env`. Always check the exit status, and remember that omitting the section prints usage and still exits 0.

## Sections and inheritance

Without expansion, selecting `a.b.c` merges the direct values of `[a]`, then `[a.b]`, then `[a.b.c]`. The deepest value wins, at any depth. Nested tables are omitted.

```toml
[app]
NAME = "demo"
LOG_LEVEL = "info"

[app.production]
LOG_LEVEL = "warn"
REPLICAS = "3"

[app.production.eu]
REGION = "eu-west-1"
```

```bash
envsgen config.toml app.production.eu
```

```dotenv
NAME=demo
LOG_LEVEL=warn
REPLICAS=3
REGION=eu-west-1
```

Details that matter:

- Overriding replaces the whole value. Arrays are not merged.
- Siblings never affect each other: `app.production` gets nothing from `app.local`.
- Keys above the first table header are not inherited and cannot be selected, because a section name is required. They can still be referenced, for example `${ROOT_KEY}`.
- Ancestors always contribute. Selecting `shared.mysql.local` also outputs every direct value of `[shared]`, possibly including secrets.
- A parent value is resolved as written, not against the child's overrides:

```toml
[api]
HOST = "example.com"
URL = "https://${api.HOST}"

[api.local]
HOST = "localhost"
# api.local still outputs URL=https://example.com, so override URL as well:
# URL = "http://${api.local.HOST}"
```

## Expansion (`--expand`)

```toml
[app]
NAME = "MyApp"

[app.database]
host = "localhost"
port = "5432"

[app.database.credentials]
user = "admin"
```

```bash
envsgen config.toml app --expand
```

```dotenv
NAME=MyApp
DATABASE__HOST=localhost
DATABASE__PORT=5432
DATABASE__CREDENTIALS__USER=admin
```

`envsgen config.toml app --expand --json` keeps the structure and the original key case:

```json
{
  "NAME": "MyApp",
  "database": {
    "credentials": {
      "user": "admin"
    },
    "host": "localhost",
    "port": "5432"
  }
}
```

| Behaviour                | Without `--expand`               | With `--expand`                                |
| ------------------------ | -------------------------------- | ---------------------------------------------- |
| Values from ancestors    | Inherited                        | Not included                                   |
| Nested tables            | Omitted                          | Included                                       |
| Dotenv and Bash keys     | Case preserved                   | Uppercased, joined with `__`                   |
| JSON and YAML keys       | Case preserved                   | Case preserved, nested                         |

The selected section's own name is never part of the key. Use expansion for structured data; for an environment file such as `backend.local`, select the child **without** `--expand`, or the parent values disappear.

## Interpolation

Placeholders work inside string values and strings directly inside arrays. A string can contain several, and results are resolved recursively.

### TOML references

Always use the full path from the root, even within the same table:

```toml
[db]
USER = "dev"
HOST = "localhost"
URL = "postgresql://${db.USER}@${db.HOST}:5432/app"

[backend]
DATABASE_URL = "${db.URL}"
ALLOWED_HOSTS = ["${db.HOST}", "127.0.0.1"]
```

- `${USER}` does not mean "`USER` in this table"; it looks for a root-level key.
- A reference must reach a string, number or boolean. References to tables or arrays fail, even with `--ignore-missing-vars`.
- References read the exact table named. `${backend.local.PORT}` fails if `PORT` is only inherited from `[backend]`; use `${backend.PORT}`.
- Paths split on every dot, so a quoted key containing a dot (`"example.com"`) cannot be referenced.
- Keys and table names are not interpolated.
- Circular references crash with a stack overflow.
- There is no escape syntax. Both `$${a.b}` and `\${a.b}` are still interpolated.

### OS environment variables

```toml
[backend.production]
JWT_SECRET = "${envs.JWT_SECRET_PROD}"
```

| Variable          | Strict (default)                                       | `--docker` or `-iv`                  |
| ----------------- | ------------------------------------------------------ | ------------------------------------ |
| Set               | Its value                                              | Its value                            |
| Set to `""`       | Empty string                                           | Empty string                         |
| Unset             | `environment variable 'NAME' is not set`, exit 1       | `${envs.NAME}` remains in the output |

For an optional variable, set it to empty explicitly: `export NAME=""`. Compose rejects a leftover `${envs.NAME}` as an invalid interpolation, so a missing secret does not go unnoticed there.

Envsgen stops at the first unset variable and accepts empty ones. To report all missing or empty variables at once, without revealing values:

```bash
missing=0
for name in JWT_SECRET_PROD DB_PASSWORD; do
  if [ -z "$(printenv "$name")" ]; then
    echo "Missing required variable: $name" >&2
    missing=1
  fi
done
[ "$missing" -eq 0 ] || exit 1
```

List every variable the sources use:

```bash
grep -rhoE '\$\{envs\.[A-Za-z0-9_]+\}' configs/ | sort -u
```

Values from the environment and from shell commands are themselves scanned for `${...}`. A secret containing a literal `${text}` is therefore changed or causes an error; a plain `$` is safe at this stage.

### Shell commands

```toml
[build]
GIT_COMMIT = "${`git rev-parse --short HEAD`}"
BUILD_TIME = "${`date -u +%Y-%m-%dT%H:%M:%SZ`}"
```

```bash
envsgen config.toml build --allow-shell
```

- Without `--allow-shell` the value is an empty string and the run succeeds. `--verbose` reports it.
- Commands run with `bash -c` in the caller's current directory, not the config's directory.
- stdout **and stderr** are captured, and surrounding whitespace is trimmed. Add `2>/dev/null` if warnings could leak into the value.
- A failing command stops generation with exit code 1.
- A command cannot contain `}`, so `awk '{print $1}'` and `${VAR}` fail. Backticks within the command are removed. Use `cut -d' ' -f1`, `$VAR` and `$(...)`, or move the logic into a script.
- Only enable it after reviewing every command, including those in imported files.

### Missing references

```toml
[demo]
IMAGE = "app:${build.TAG}"
```

| Command                                      | Result                                                              |
| -------------------------------------------- | ------------------------------------------------------------------- |
| `envsgen config.toml demo`                   | `Error resolving variable 'build.TAG': ...`, exit 1                 |
| `envsgen config.toml demo -iv`               | `IMAGE=app:${build.TAG}`                                            |
| `envsgen config.toml demo -iv -v`            | Same output, plus the lookup error on stderr                        |

Fallback syntax such as `${NAME:-default}` is not an Envsgen feature: it is treated as a missing key.

## Types and numbers

| TOML value                         | Dotenv / Bash     | JSON                   | YAML                   |
| ---------------------------------- | ----------------- | ---------------------- | ---------------------- |
| `T = true`                         | `true`            | `true`                 | `true`                 |
| `N = 8000`                         | `8000`            | `"8000"` (string)      | `"8000"` (string)      |
| `F = 1.05`                         | `1.05`            | `"1.05"`               | `"1.05"`               |
| `F = 10.0`                         | `10`              | `"10"`                 | `"10"`                 |
| `S = "1.05"`                       | `1.05`            | `"1.05"`               | `"1.05"`               |
| `D = 2024-01-02`                   | `2024-01-02`      | `"2024-01-02"`         | `"2024-01-02"`         |
| `A = ["a", "b"]`                   | `[a b]`           | `["a", "b"]`           | list                   |
| `A = [80, 443]`                    | `[80 443]`        | `[80, 443]` (numbers)  | list of numbers        |

Integers and decimals keep their exact value, whether used directly, referenced with `${...}` or placed in an array.

Consequences:

- Quote numbers whose *text* matters: `VERSION = 1.10` gives `1.1`, and `10.0` gives `10`. Use `VERSION = "1.10"`.
- Scalar numbers always become strings in JSON and YAML. There is no way to emit a scalar JSON number, so the consumer must convert it, or post-process: `envsgen config.toml app --json | jq '.PORT |= tonumber'`.
- Interpolated booleans also become strings: `DEBUG = "${shared.DEBUG}"` gives JSON `"true"`.
- Numbers in arrays stay numbers in JSON and YAML.
- Dotenv and Bash arrays use Go's `[a b]` form, which most applications cannot parse. When a list is needed, write a string: `ALLOWED_HOSTS = "a.com,b.com"`.
- Nested arrays, inline tables in arrays and `[[array.of.tables]]` are output, but `${...}` inside them is **not** resolved and does not raise an error.

## Imports

`configs/master.toml`:

```toml
#!import shared
#!import ./apps.toml
#!import /etc/company/common.toml

[extra]
KEY = "${shared.DOMAIN}"
```

The `.toml` extension is optional. Imports are pasted in as text before TOML parsing, and nested imports work.

**Path resolution:** every relative path, including one inside an imported file, resolves from the directory of the **entry-point** file given on the command line.

```text
configs/
  master.toml          #!import services/api
  services/
    api.toml           #!import services/db    <- correct
                       #!import db             <- fails: looks for configs/db.toml
    db.toml
```

**Pitfalls:**

- Nothing else may follow the path. `#!import shared # note` and `#!import "shared"` both look for a file with that literal name.
- Importing the same file twice, directly or through nested imports, fails with `table ... already exists`. Import each file once, from the master file.
- There is no merging or overriding. Two files cannot both define `[shared]`, but one can define `[shared]` and another `[shared.mysql]`.
- If one import line is a prefix of another, the shorter one corrupts the longer. `#!import shared` followed by `#!import shared-prod` fails; include the extension on both (`shared.toml`, `shared-prod.toml`).
- Keys placed after an import but before a table header join the last table of the imported file. Start with a `[table]` header after imports.
- `# #!import shared` is still processed. To disable an import, delete the line or break the marker (`# import shared`). Do not write the marker in ordinary comments.
- Circular imports are not detected.

Import order does not affect `${...}` references, which are resolved after everything is loaded. Placing shared files first is a readability convention.

## Output formats

The examples use this source:

```toml
[web]
APP_NAME = "My App"
DEBUG = true
HOSTS = ["a.com", "b.com"]
```

### Dotenv (default)

```bash
envsgen config.toml web -o .env
```

```dotenv
APP_NAME=My App
DEBUG=true
HOSTS=[a.com b.com]
```

Values are written raw. If the consumer's parser needs quotes (spaces, `#`), include them in the TOML value: `APP_NAME = '"My App"'`. Those quotes then also appear in the other formats, so keep such keys in a dotenv-only section. Avoid multi-line values.

### JSON

```bash
envsgen config.toml web --json -o config.json
jq -e . config.json >/dev/null
```

```json
{
  "APP_NAME": "My App",
  "DEBUG": true,
  "HOSTS": [
    "a.com",
    "b.com"
  ]
}
```

### YAML

```bash
envsgen config.toml web --yaml -o config.yaml
```

```yaml
APP_NAME: My App
DEBUG: true
HOSTS:
  - a.com
  - b.com
```

### Bash export script

```bash
envsgen config.toml web --bash -o set-env.sh
bash -n set-env.sh      # syntax check only
source set-env.sh       # after reviewing it
```

```bash
#!/bin/bash

export APP_NAME="My App"
export DEBUG="true"
export HOSTS="[a.com b.com]"
```

Values are escaped (`\`, `"`, `$` and backticks), so sourcing sets them literally: `$(...)`, backticks and `$HOME` are **not** evaluated. To use a value from the environment, reference it as `${envs.HOME}` when generating. Variable names are not escaped, so do not generate from untrusted TOML. The file is not marked executable, and running it instead of sourcing it does not affect the current shell.

## Docker Compose

Select the table that directly contains `services`, `volumes` and `networks`.

```toml
[shared.mysql.local]
MYSQL_DATABASE = "appdb"
MYSQL_USER = "appuser"
MYSQL_PASSWORD = "local-only-password"

[docker.local.services.app]
image = "nginx:alpine"
restart = "unless-stopped"
ports = ["8080:80", "8443:443"]
depends_on = ["mysql"]
networks = ["web"]
healthcheck = { test = ["CMD", "nginx", "-t"], interval = "30s", retries = 3 }

[docker.local.services.app.environment]
APP_ENV = "local"
APP_DEBUG = "true"
DB_HOST = "mysql"
DB_NAME = "${shared.mysql.local.MYSQL_DATABASE}"

[docker.local.services.mysql]
image = "mysql:8.0"
volumes = ["mysql_data:/var/lib/mysql"]
networks = ["web"]

[docker.local.services.mysql.environment]
MYSQL_RANDOM_ROOT_PASSWORD = "yes"
MYSQL_DATABASE = "${shared.mysql.local.MYSQL_DATABASE}"
MYSQL_USER = "${shared.mysql.local.MYSQL_USER}"
MYSQL_PASSWORD = "${shared.mysql.local.MYSQL_PASSWORD}"

[docker.local.volumes]
mysql_data = {}

[docker.local.networks.web]
driver = "bridge"
```

```bash
envsgen config.toml docker.local --docker --strict-vars-check -o docker-compose.yml
docker compose -f docker-compose.yml config --quiet
```

Guidelines:

- Declare default volumes and networks as `{}`. **An empty string (`mysql_data = ""`) is rejected by Compose** with `must be a mapping or null`.
- Quote port mappings and environment values. Some Compose versions reject unquoted booleans in `environment`, so write `APP_DEBUG = "true"`.
- Scalar integers such as `retries = 3` become the string `"3"`. Compose accepts this for fields such as `retries` and `replicas`; check others with `docker compose config`.
- `docker.prod` does not inherit from `docker.local` or `[docker]`. Define each stack in full, sharing values through `${shared...}`.
- Relative `build` and volume paths are resolved by Compose from the generated file's directory, not the TOML's.
- Prefer `ports = [...]` strings over `[[...ports]]` tables, because placeholders inside tables in arrays are not resolved.
- Generating does not start anything, and Envsgen does not check the Compose schema.

### Leaving variables for Compose to resolve

`--docker` leaves unresolved placeholders in place, so Compose can substitute them at runtime:

```toml
[docker.local.services.api]
image = "myorg/api:${TAG:-latest}"
```

```yaml
services:
  api:
    image: myorg/api:${TAG:-latest}
```

This cannot be combined with `--strict-vars-check`, which would reject `TAG`. Without strict mode, typos in TOML references also survive, so review what remains:

```bash
grep -nE '\$\{[^}]+\}' docker-compose.yml
```

A Compose variable whose name matches a root-level TOML key or table is captured by Envsgen instead. Compose also interprets `$` in final values, so a literal `$` in a password must be `$$` in the generated file.

## Caddyfile

Select the table whose children are site addresses. Every direct child must be a table.

| TOML                                      | Caddyfile                                      |
| ----------------------------------------- | ---------------------------------------------- |
| `[caddy.prod."example.com"]`              | `example.com { ... }`                          |
| `reverse_proxy = "app:3000"`              | `reverse_proxy app:3000`                       |
| `file_server = ""`                        | `file_server` (no arguments)                   |
| `encode = ["gzip", "zstd"]`               | `encode gzip zstd` (one line)                  |
| `header_up = { _ = ["A 1", "B 2"] }`      | `header_up A 1` and `header_up B 2` (repeated) |
| `[... ."handle /api/*"]`                  | `handle /api/* { ... }`                        |
| `"@static" = { path = ["*.css"] }`        | `@static { path *.css }` (as a block)          |
| `X-Frame-Options = '"DENY"'`              | `X-Frame-Options "DENY"`                       |

Quote any TOML key containing dots, spaces, `@`, `/`, `*` or `:`. Values are written verbatim, so arguments with spaces need their own inner quotes: use a single-quoted TOML string around a double-quoted value.

```toml
[shared]
APP_UPSTREAM = "app:3000"

[caddy.prod."example.com"]
redir = "https://www.example.com{uri}"

[caddy.prod."www.example.com"]
encode = ["gzip", "zstd"]
reverse_proxy = "${shared.APP_UPSTREAM}"

[caddy.prod."www.example.com".header]
Strict-Transport-Security = '"max-age=31536000; includeSubDomains"'
X-Content-Type-Options = '"nosniff"'

[caddy.prod."api.example.com"."reverse_proxy /v1/*"]
lb_policy = "round_robin"
health_uri = "/health"
header_up = { _ = ["X-Real-IP {remote_host}", "X-Service api"] }

[caddy.prod."api.example.com"."reverse_proxy /v1/*".to]
_ = ["http://backend1:8080", "http://backend2:8080"]

[caddy.prod."api.example.com"."reverse_proxy /v1/*"."transport http"]
dial_timeout = "5s"
```

```bash
envsgen config.toml caddy.prod --caddy -o Caddyfile
caddy fmt --overwrite Caddyfile      # optional
caddy validate --config Caddyfile --adapter caddyfile
```

Generated (order varies, blank lines trimmed):

```caddyfile
example.com {
	redir https://www.example.com{uri}
}

www.example.com {
	encode gzip zstd
	reverse_proxy app:3000
	header {
		Strict-Transport-Security "max-age=31536000; includeSubDomains"
		X-Content-Type-Options "nosniff"
	}
}

api.example.com {
	reverse_proxy /v1/* {
		lb_policy round_robin
		health_uri /health
		header_up X-Real-IP {remote_host}
		header_up X-Service api
		to http://backend1:8080
		to http://backend2:8080
		transport http {
			dial_timeout 5s
		}
	}
}
```

### Repeated directives with `_`

TOML keys are unique, so a table containing a `_` array prints its own name once per item. Rules:

- `_` must be an array. Any other type only writes an `# unexpected '_' type` comment, without failing.
- Other keys in the same table are dropped.
- It must be inside a directive table, not directly under the site address.
- It is only special with `--caddy`; other formats output a normal `_` key.

For repeated *blocks*, give each a distinct key by including its matcher: `"handle /api/*"`, `"handle /static/*"`.

### Ordering

Sites and directives are printed in random order. Caddy sorts most directives itself, but do not generate content where file order matters, such as `route` blocks or global options, together with other entries. The global options block must come first, so generate it separately using an empty key:

```toml
[caddy_global.""]
email = "admin@example.com"
```

```bash
envsgen config.toml caddy_global --caddy -o Caddyfile.global
envsgen config.toml caddy.prod --caddy -o Caddyfile.sites
cat Caddyfile.global Caddyfile.sites > Caddyfile
```

Snippets (`[caddy_snippets."(common)"]`) can be placed before the sites in the same way.

Caddy placeholders such as `{uri}`, `{host}` and `{$DOMAIN}` pass through untouched; only `${...}` belongs to Envsgen. Unlike `--docker`, `--caddy` keeps strict reference checking on.

## Complete project example

```text
project/
  configs/
    master.toml
    shared.toml
    apps.toml
    docker.toml
    caddy.toml
  backend/
  generate.sh
```

`configs/master.toml`:

```toml
#!import shared.toml
#!import apps.toml
#!import docker.toml
#!import caddy.toml
```

`configs/shared.toml`:

```toml
[shared]
DOMAIN = "example.com"
BACKEND_PORT = "8000"

[shared.db.local]
USER = "dev"
PASSWORD = "dev"
NAME = "app_dev"

[shared.db.production]
USER = "app"
PASSWORD = "${envs.DB_PASSWORD}"
NAME = "app"
```

`configs/apps.toml`:

```toml
[backend]
PORT = "${shared.BACKEND_PORT}"
LOG_LEVEL = "info"

[backend.local]
LOG_LEVEL = "debug"
BASE_URL = "http://localhost:${shared.BACKEND_PORT}"
DATABASE_URL = "postgresql://${shared.db.local.USER}:${shared.db.local.PASSWORD}@localhost:5432/${shared.db.local.NAME}"

[backend.production]
BASE_URL = "https://api.${shared.DOMAIN}"
DATABASE_URL = "postgresql://${shared.db.production.USER}:${shared.db.production.PASSWORD}@db:5432/${shared.db.production.NAME}"
JWT_SECRET = "${envs.JWT_SECRET_PROD}"
```

`configs/docker.toml`:

```toml
[docker.local.services.db]
image = "postgres:16-alpine"
ports = ["5432:5432"]
volumes = ["db_data:/var/lib/postgresql/data"]

[docker.local.services.db.environment]
POSTGRES_USER = "${shared.db.local.USER}"
POSTGRES_PASSWORD = "${shared.db.local.PASSWORD}"
POSTGRES_DB = "${shared.db.local.NAME}"

[docker.local.volumes]
db_data = {}
```

`configs/caddy.toml` (the site address is written out because keys are not interpolated):

```toml
[caddy.production."api.example.com"]
reverse_proxy = "backend:${shared.BACKEND_PORT}"
```

`generate.sh` checks required variables and replaces each file atomically:

```bash
#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")"
umask 077   # generated files may contain secrets

CONFIG="configs/master.toml"

require_env() {
  local name missing=0
  for name in "$@"; do
    if [ -z "$(printenv "$name" || true)" ]; then
      echo "Missing required variable: $name" >&2
      missing=1
    fi
  done
  return "$missing"
}

# generate <section> <destination> [envsgen options...]
generate() {
  local section="$1" dest="$2" tmp
  shift 2
  mkdir -p "$(dirname "$dest")"
  tmp="$(mktemp "$dest.XXXXXX")"
  if ! envsgen "$CONFIG" "$section" "$@" -o "$tmp" >&2; then
    rm -f "$tmp"
    echo "Failed to generate $dest" >&2
    return 1
  fi
  mv "$tmp" "$dest"
  echo "Generated $dest"
}

case "${1:-local}" in
  local)
    generate backend.local backend/.env.local
    generate docker.local docker-compose.local.yml --docker --strict-vars-check
    ;;
  production)
    require_env DB_PASSWORD JWT_SECRET_PROD
    generate backend.production backend/.env.production
    generate caddy.production Caddyfile --caddy
    chmod 644 Caddyfile   # must be readable by the Caddy process
    ;;
  *)
    echo "Usage: $0 [local|production]" >&2
    exit 2
    ;;
esac
```

```bash
./generate.sh local
docker compose -f docker-compose.local.yml config --quiet
DB_PASSWORD=... JWT_SECRET_PROD=... ./generate.sh production
```

Ignore generated files that contain secrets:

```gitignore
.env.*
backend/.env.*
docker-compose.local.yml
```

## Migrating existing configs

1. List the existing `.env*`, Compose and Caddy files, and compare **key names** without printing secret values.
2. Classify each key:

| Key                                         | Destination                               |
| ------------------------------------------- | ----------------------------------------- |
| Same value in several apps                  | `[shared]`, referenced as `${shared.KEY}` |
| Same value in every environment of one app  | `[app]`                                   |
| Differs by environment                      | `[app.local]`, `[app.production]`         |
| Secret                                      | `${envs.NAME}`                            |

3. Example. Given `.env.local` (`PORT=3000`, `API_KEY=dev`) and `.env.production` (`PORT=3000`, `API_KEY=<secret>`):

```toml
[app]
PORT = "3000"

[app.local]
API_KEY = "dev"

[app.production]
API_KEY = "${envs.APP_API_KEY}"
```

4. Compare the result with the original, sorting both because output order is random. For files with secrets, compare only names:

```bash
diff <(sort .env.local) <(envsgen config.toml app.local | sort)
diff <(cut -d= -f1 .env.production | sort) <(envsgen config.toml app.production | cut -d= -f1 | sort)
```

Comments, blank lines and quotes in the original show up as differences; check that they are not significant.

5. Replace the originals only when the differences are understood, and keep a backup of untracked files.

## Troubleshooting

| Symptom                                                        | Cause and fix                                                                                              |
| -------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------- |
| `section --json is probably a flag option...`                  | Section missing. Use `envsgen config.toml SECTION --json`.                                                 |
| Usage text is printed instead of output                        | No section given (exit code 0).                                                                            |
| `Error: section 'x' not found`                                 | Check the spelling, the full dotted path and the imports.                                                  |
| `panic: interface conversion ... not map[string]interface {}`  | The section is a key. Select its table.                                                                    |
| `fatal error: stack overflow`                                  | Circular `${...}` references, or circular imports.                                                         |
| `Error resolving variable 'a.b'`                               | Use the full path from the root, and the table where the key is actually defined.                          |
| `resolves to an object`                                        | Reference a key in the table, not the table.                                                               |
| `is not supported (type []interface {})`                       | Arrays cannot be referenced. Repeat the array or use a delimited string.                                   |
| `Error #!import file`                                          | Path is relative to the entry-point file; remove trailing comments and quotes.                             |
| `table ... already exists`                                     | Duplicate table, file imported twice, or import names sharing a prefix.                                    |
| `${...}` remains in the output                                 | Missing reference with `--docker` or `-iv`, or a placeholder in a table inside an array.                   |
| Value is empty                                                 | OS variable set to empty, or a shell command without `--allow-shell` (use `--verbose` for the latter).            |
| `environment variable 'X' is not set`                          | Export it, or `export X=""` if it is optional.                                                             |
| Number is wrong, or shows `e+06`                               | Envsgen v1.0.1 or earlier: upgrade, or quote it in the TOML.                                               |
| Parent values missing                                          | Remove `--expand`; it disables inheritance.                                                                |
| Nested values missing                                          | Add `--expand`.                                                                                            |
| Wrong format                                                   | Pass a format option; the extension is not used. The last format option wins.                              |
| `refusing to overwrite source file`                            | `-o` points to the config or an imported file. Choose another path.                                        |
| Output file is empty after a failure                           | Envsgen v1.0.1 or earlier: upgrade, or use a temporary file.                                               |
| Option has no effect                                           | Misspelled, combined, or written as `--option=value`.                                                      |
| Compose: `volumes.x must be a mapping or null`                 | Use `x = {}` instead of `x = ""`.                                                                          |
| Caddy: `x y is not an object`                                  | Selected one level too deep. Select the parent of the site addresses.                                      |
| Diff changes on every run                                      | Dotenv, Bash and Caddy order is random. Sort dotenv before comparing.                                      |

To inspect non-sensitive configuration:

```bash
envsgen config.toml backend.local --json | jq .           # one environment, with inheritance
envsgen config.toml backend --expand --json | jq 'keys'   # what the section contains
envsgen config.toml backend.local -iv -v >/dev/null       # list all missing references
```

## Safety

- Never commit real credentials, or print resolved secrets to chat or logs. Check for presence only.
- Treat every generated file as potentially containing plaintext secrets: restrict permissions and add it to the ignore rules.
- Do not use `--allow-shell` or source generated Bash before reviewing the sources, including imports.
- Check existing destination files before replacing them. If generated files contain manual edits, move those edits into the TOML first.
- Do not start containers, reload Caddy or deploy merely to validate generation.
- If Envsgen or a validator is unavailable, say that the output was not validated.

## Unsupported features

Do not write these; they are ideas or roadmap items: conditionals (`#!if`), explicit inheritance (`#!extends`), loops, template functions, default values, schema validation, encryption, configurable array delimiters, section-name prefixes on expanded keys, override priority between imported files, and watch mode. `#!if`, `#!endif` and `#!extends` lines are ordinary TOML comments and have no effect.

In an Envsgen checkout, `README.md`, `TUTORIAL.md` and `examples/` contain further material. If they disagree with this file, trust the behaviour of the installed CLI.
