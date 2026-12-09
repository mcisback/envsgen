---
name: envsgen
description: Manage application and infrastructure configuration using the Envsgen CLI. Use when creating or editing Envsgen TOML files, generating dotenv, JSON, YAML, Docker Compose, Caddyfiles or Bash exports, migrating duplicated environment configs to a single source of truth, or debugging imports, interpolation and environment inheritance.
---

# Envsgen

Envsgen is a lightweight Go CLI that transforms TOML configuration into multiple output formats. Maintain TOML as the source of truth and treat generated files as derived artifacts.

## Workflow

1. Inspect existing TOML files, `#!import` directives, generation scripts, target applications and output paths. Preserve existing naming conventions (for example, `prod` versus `production`).
2. Check that the CLI is available with `command -v envsgen` and use `envsgen --help` to confirm the installed version's options when necessary.
3. Identify the target TOML table, output format and environment. Move common values into shared tables or parent sections; put environment-specific overrides in child sections.
4. Reference shared values instead of duplicating them. Use OS environment variables for secrets.
5. Generate only the requested outputs, keeping strict TOML reference checking enabled (for Docker, explicitly pass `--strict-vars-check` after `--docker`). Check required OS variables separately. Check existing destination files before replacing them.
6. Validate the generated configuration with the consuming application or its validator. Report changed source files, generated paths, missing prerequisites and validation results without exposing secrets.

## CLI reference

```bash
envsgen <config.toml> <section> [options]
```

The section is required and must be a TOML table, such as `backend.local`, not an individual key. Without `-o`, output goes to stdout. Do not rely on filename extensions to select the output format.

| Option                  | Alias | Purpose                                                                    |
| ----------------------- | ----- | -------------------------------------------------------------------------- |
| `--dotenv`              | `-de` | Dotenv output (default)                                                    |
| `--json`                | `-j`  | JSON output                                                                |
| `--yaml`                | `-y`  | YAML output                                                                |
| `--docker`              | `-d`  | Docker Compose YAML; enables expansion and ignores missing TOML references |
| `--caddy`               | `-cy` | Caddyfile (beta); enables expansion                                        |
| `--bash`, `--envs`      | `-ev` | Bash export script                                                         |
| `--output PATH`         | `-o`  | Write to a file                                                            |
| `--expand`              | `-e`  | Recursively include nested tables                                          |
| `--allow-shell`         |       | Enable shell command interpolation                                         |
| `--ignore-missing-vars` | `-iv` | Preserve placeholders when TOML path lookup fails                          |
| `--strict-vars-check`   | `-sv` | Fail on TOML path lookup errors (default except Docker)                    |
| `--verbose`             | `-v`  | Verbose diagnostics                                                        |
| `--help`                | `-h`  | Show help (also available with no arguments)                               |

Options are parsed left to right after the section. Unknown options are silently ignored; help omits the implemented `--expand` flag. Use one output format flag. `--output` creates or truncates its destination before reading or validating the input; never target a source file. Generate into a protected temporary file, validate, then replace the destination when preserving existing files matters. Errors may be printed to stdout; check exit status as well as output.

If the binary is missing, build from the Envsgen source checkout with `make build` (output: `./builds/envsgen`) or `go build -o envsgen .`. Install with `make install`, `INSTALL_DIR=$HOME/.local/bin make install`, or `go install ./`. The documented prerequisite is Go 1.18+ (1.20+ recommended). Do not install system-wide or fetch an unverified repository automatically.

## Configuration and inheritance

```toml
[shared]
DOMAIN = "example.com"
API_VERSION = "v1"

[backend]
PORT = 8000
BASE_URL = "https://${shared.DOMAIN}/api/${shared.API_VERSION}"

[backend.local]
BASE_URL = "http://localhost:8000/api/${shared.API_VERSION}"
DEBUG = true

[backend.production]
DEBUG = false
JWT_SECRET = "${envs.JWT_SECRET_PROD}"
```

Generate local configuration:

```bash
envsgen config.toml backend.local -o .env.local
```

Expected dotenv values (ordering is not significant):

```dotenv
PORT=8000
BASE_URL=http://localhost:8000/api/v1
DEBUG=true
```

- Without expansion, a selected child table inherits non-table values from its ancestors and overrides matching keys. With expansion (including Docker and Caddy), only the selected subtree is used; ancestor values are not merged. Selecting a scalar rather than a table may panic.
- Without `--expand`, ordinary output includes immediate values, not nested tables.
- With `--expand`, dotenv and Bash flatten nested keys using uppercase keys at every level and double underscores (e.g. `LOCAL__DEBUG`, `DATABASE__CREDENTIALS__USER`). JSON and YAML retain nested objects.
- Expanded keys are relative to the selected section; do not assume the selected section name is included.
- Docker and Caddy have dedicated output modes; their documented commands do not require `--expand`.
- For inherited environment output, select a child directly without expansion. Interpolation resolves against the original root, not the inherited view; reference the actual defining table. Dotted lookups split on every dot and cannot address literal dotted keys as a single segment.

## Interpolation

```toml
[shared]
HOST = "example.com"
PORT = 443
URL = "https://${shared.HOST}:${shared.PORT}"

[app]
API_URL = "${shared.URL}/api"
API_KEY = "${envs.API_KEY}"

[build]
GIT_COMMIT = "${`git rev-parse --short HEAD`}"
```

- `${shared.HOST}` references a TOML key by dotted path.
- `${envs.API_KEY}` references an OS environment variable.
- Shell interpolation uses a command enclosed in backticks inside `${...}` and requires `--allow-shell`.
- Resolution is recursive, and multiple placeholders can appear in a string.
- Reference primitive values, not entire TOML tables. Do not invent fallback, conditional or transformation syntax.
- Strict mode fails on missing TOML paths. `--ignore-missing-vars` leaves those placeholders intact and `--verbose` reports lookup errors. Missing OS variables return an empty string even in strict mode; disabled shell interpolation also returns an empty string (verbose mode reports it). Check required OS variables independently. Docker enables ignore mode automatically; pass `--docker --strict-vars-check` in that order to restore strict lookup checking. Object and unsupported-type references fail regardless of ignore mode. Shell commands run via `bash -c`, use trimmed combined stdout/stderr, and exit on failure. Avoid circular references: no cycle detection is implemented.
- Output typing is not fully preserved: scalar numbers are converted to strings through a float formatter, booleans remain booleans, and interpolated values are strings. The numeric cleanup regex `\.0+` can corrupt fractional values such as `1.05`; validate numeric output or use carefully chosen strings when exact text matters. Array elements retain their decoded types, but only direct string elements are interpolated; maps and nested arrays inside arrays are not traversed. References to entire arrays are unsupported. Dotenv/Bash arrays use Go-style `[8000 4000]`, not CSV or JSON. Use JSON/YAML for structured output and validate the resulting types.

## Modular configuration

Recommended layout for multi-service projects:

```text
configs/
  master.toml
  shared.toml
  apps.toml
  docker.toml
  caddy.toml
```

`configs/master.toml`:

```toml
#!import shared
#!import apps
#!import docker
#!import caddy
```

Imports support optional `.toml` extensions, absolute paths and recursive imports. Relative paths, including nested imports, resolve from the original entry-point TOML directory (not each importing file). Absolute paths are recognized by a leading `/`. Imports are textual substitutions before TOML parsing; there is no cycle detection or merge/override mechanism. Keep shared imports first, as in the documented tutorial. Avoid circular imports and conflicting definitions; duplicate definitions can cause TOML parse errors. Use existing file organization rather than forcing this layout on small projects.

## Generate outputs

```bash
envsgen configs/master.toml backend.local -o backend/.env.local
envsgen configs/master.toml backend.production --dotenv -o backend/.env.production
envsgen configs/master.toml frontend.local --json -o frontend/config.json
envsgen configs/master.toml backend.local --yaml -o backend/config.yaml
envsgen configs/master.toml backend.local --bash -o scripts/set-env-local.sh
envsgen configs/master.toml docker.local --docker --strict-vars-check -o docker-compose.local.yml
envsgen configs/master.toml caddy.local --caddy -o Caddyfile
```

These are example paths and sections; substitute actual project values and ensure output directories exist. For repeated generation, prefer a script with `set -e` and explicit commands for each target. Keep Bash generation separate from sourcing the generated script; inspect and validate before executing it.

## Docker Compose

Represent Compose structure with nested TOML tables and arrays. Preserve service, volume and network names and verify that paths resolve relative to the generated Compose file as intended.

```toml
[docker.local.services.app]
image = "nginx:alpine"
ports = ["8080:80"]
networks = ["web"]

[docker.local.services.app.environment]
APP_ENV = "local"

[docker.local.networks.web]
driver = "bridge"
```

```bash
envsgen config.toml docker.local --docker --strict-vars-check -o docker-compose.yml
docker compose -f docker-compose.yml config --quiet
```

Use strings for port mappings and environment values that must remain strings. `--docker` uses the same YAML serializer as `--yaml`, but automatically enables expansion and ignores missing TOML references unless overridden by a later strict flag. It performs no Compose-specific schema conversion or validation. Generation does not start containers. Verify Compose semantics separately from TOML syntax.

## Caddyfile

Use quoted TOML keys for domain names and directive names containing dots, spaces, matchers or arguments. Nested tables represent directive blocks; scalar values represent directive arguments.

```toml
[caddy.local."localhost:8080"]
reverse_proxy = "app:3000"

[caddy.production."example.com"]
reverse_proxy = "app:3000"
```

```bash
envsgen config.toml caddy.local --caddy -o Caddyfile
caddy validate --config Caddyfile --adapter caddyfile
```

For repeated directives, Envsgen supports a special `_` array:

```toml
[caddy.production."api.example.com"."reverse_proxy /api/*".to]
_ = ["http://backend1:8080", "http://backend2:8080"]
```

Documented generated structure:

```caddyfile
api.example.com {
    reverse_proxy /api/* {
        to http://backend1:8080
        to http://backend2:8080
    }
}
```

A normal array emits one directive line with space-separated arguments; an empty string emits a bare directive. A nested block with `_` emits repeated lines and ignores its other keys; `_` must be an array. Caddy output uses Go map iteration, so directive/site ordering is not guaranteed. The `_` syntax is an Envsgen Caddy serialization feature, not a general-purpose TOML repetition mechanism. Validate the resulting Caddyfile against the installed Caddy version and modules; successful generation does not establish that every directive is supported. Preserve Caddy placeholders such as `{host}` and `{uri}`; they are distinct from Envsgen `${...}` interpolation.

## Troubleshooting and verification

| Problem                        | Action                                                                                                                |
| ------------------------------ | --------------------------------------------------------------------------------------------------------------------- |
| Section not found              | Check exact dotted table name and imports.                                                                            |
| Variable not found             | Check the TOML path; separately verify OS variable presence because strict mode does not detect missing OS variables. |
| Variable resolves to an object | Reference a primitive leaf instead of a table.                                                                        |
| Shell interpolation is empty   | Inspect the command, permissions and whether `--allow-shell` was deliberately enabled.                                |
| Import not found               | Check the path relative to the original entry-point TOML file.                                                        |
| Nested fields missing          | Select the correct table or use `--expand` for ordinary formats.                                                      |
| Consumer rejects output        | Check types, quoting, paths and format-specific syntax; correct the TOML source and regenerate.                       |

Use a TOML parser to validate each source file, and the CLI to verify import and interpolation behavior. For non-sensitive test data, inspect resolved JSON with `envsgen config.toml backend.local --json | jq .` and use `--verbose` when needed. For Bash output, use `bash -n` on the generated script, but also inspect for unsafe expansions: the serializer does not escape values inside double quotes. Dotenv output is likewise raw and unquoted. Neither format guarantees safe handling of quotes, dollar signs, backticks, newlines or shell metacharacters. Do not source untrusted output. For dotenv, check compatibility with the actual application's parser. If validators or Envsgen are unavailable, state that runtime validation was not performed.

## Safety and maintenance rules

- Never hardcode real credentials in examples, commit secrets or print resolved secret values in chat or logs. Use `${envs.NAME}` and check variable presence without displaying values.
- Generated dotenv, JSON, YAML, Compose and shell files can contain plaintext secrets. Use appropriate file permissions and project ignore rules; only commit generated artifacts intentionally.
- Treat imported files and shell interpolations as untrusted until reviewed. Do not enable `--allow-shell` by default, execute arbitrary embedded commands or source generated Bash automatically.
- Do not silently overwrite unrelated configuration, deploy infrastructure, reload Caddy or start containers just to validate generation.
- Edit TOML sources rather than patching derived outputs. If the project has existing manual changes in generated files, reconcile them before regenerating.
- Do not claim support for roadmap-only features: conditionals, loops, template functions, schema validation, encryption, configurable array delimiters, explicit inheritance, merge priority or watch mode.

## Further documentation

When available in the Envsgen repository, consult `README.md` for the CLI contract and `TUTORIAL.md` for the PHP/MySQL/Caddy multi-service example. Prefer actual installed CLI behavior and source code when documentation is ambiguous. The implementation details above were verified by static inspection of the supplied Go source; runtime behavior has not been tested. Do not invent flags or unsupported syntax.
