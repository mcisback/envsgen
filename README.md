# Envsgen

**A powerful configuration management tool that transforms TOML into multiple output formats**

[![Install Envsgen Skill](https://img.shields.io/badge/INSTALL_SKILL-npx_skills_add_mcisback%2Fenvsgen-8B5CF6?style=for-the-badge&logo=terminal&logoColor=white)](https://github.com/mcisback/envsgen/tree/main/skills/envsgen)

[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Made%20with-Go-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![GitHub release](https://img.shields.io/github/v/release/mcisback/envsgen)](https://github.com/mcisback/envsgen/releases)
[![GitHub stars](https://img.shields.io/github/stars/mcisback/envsgen?style=flat&logo=github)](https://github.com/mcisback/envsgen/stargazers)
[![GitHub forks](https://img.shields.io/github/forks/mcisback/envsgen)](https://github.com/mcisback/envsgen/forks)
[![GitHub issues](https://img.shields.io/github/issues/mcisback/envsgen)](https://github.com/mcisback/envsgen/issues)
[![Last commit](https://img.shields.io/github/last-commit/mcisback/envsgen)](https://github.com/mcisback/envsgen/commits/main)
[![Downloads](https://img.shields.io/github/downloads/mcisback/envsgen/total)](https://github.com/mcisback/envsgen/releases)

[![Agent Skills](https://img.shields.io/badge/Agent%20Skills-Compatible-8B5CF6?logo=markdown&logoColor=white)](https://agentskills.io/)
[![SKILL.md](https://img.shields.io/badge/SKILL.md-Available-22C55E?logo=markdown&logoColor=white)](./skills/envsgen/SKILL.md)
[![Install Skill](https://img.shields.io/badge/npx%20skills-Install-black?logo=npm&logoColor=white)](https://github.com/mcisback/envsgen/tree/main/skills/envsgen)
[![OpenCode](https://img.shields.io/badge/OpenCode-Compatible-18181B)](https://opencode.ai/)
[![Claude Code](https://img.shields.io/badge/Claude%20Code-Compatible-D97757?logo=claude&logoColor=white)](https://code.claude.com/)
[![Codex](https://img.shields.io/badge/Codex-Compatible-10A37F)](https://developers.openai.com/codex/)
[![Pi](https://img.shields.io/badge/Pi-Compatible-A855F7)](https://github.com/badlogic/pi-mono)
[![Cursor](https://img.shields.io/badge/Cursor-Compatible-black?logo=cursor&logoColor=white)](https://cursor.com/)
[![GitHub Copilot](https://img.shields.io/badge/GitHub%20Copilot-Compatible-8957E5?logo=githubcopilot&logoColor=white)](https://github.com/features/copilot)
[![Gemini CLI](https://img.shields.io/badge/Gemini%20CLI-Compatible-4285F4?logo=googlegemini&logoColor=white)](https://github.com/google-gemini/gemini-cli)

![TOML](https://img.shields.io/badge/Input-TOML-9C4121?logo=toml&logoColor=white)
![Dotenv](https://img.shields.io/badge/Output-Dotenv-ECD53F?logo=dotenv&logoColor=black)
![JSON](https://img.shields.io/badge/Output-JSON-000000?logo=json&logoColor=white)
![YAML](https://img.shields.io/badge/Output-YAML-CB171E?logo=yaml&logoColor=white)
![Docker Compose](https://img.shields.io/badge/Output-Docker%20Compose-2496ED?logo=docker&logoColor=white)
![Caddyfile](https://img.shields.io/badge/Output-Caddyfile-1F88C0?logo=caddy&logoColor=white)
![Bash](https://img.shields.io/badge/Output-Bash-4EAA25?logo=gnubash&logoColor=white)

![Linux](https://img.shields.io/badge/Linux-Supported-FCC624?logo=linux&logoColor=black)
![macOS](https://img.shields.io/badge/macOS-Supported-000000?logo=apple&logoColor=white)
![Windows](https://img.shields.io/badge/Windows-Supported-0078D4)
![AMD64](https://img.shields.io/badge/Architecture-AMD64-555555)
![ARM64](https://img.shields.io/badge/Architecture-ARM64-0091BD?logo=arm&logoColor=white)

## WHAT IS ?

Envsgen is a lightweight CLI utility that reads TOML configuration files, resolves variable interpolations, and generates environment configurations in various formats including dotenv, JSON, YAML, Docker Compose, Caddyfile, and Bash scripts.

> 🤖 **AI Agent Ready:** Envsgen provides an official [SKILL.md](https://raw.githubusercontent.com/mcisback/envsgen/refs/heads/main/skills/envsgen/SKILL.md) file for AI coding agents, including OpenCode, Claude Code, Codex, Pi, Cursor, GitHub Copilot, and Gemini CLI. See [AI Agent Integration](#-ai-agent-integration) for setup instructions.

---

## Real World Example:

- [Tutorial](./TUTORIAL.md) - Real World Example

## 🌟 Key Features

- **Multi-format output**: Generate dotenv, JSON, YAML, Docker Compose, Caddyfile, or Bash export scripts
- **Smart variable interpolation**: Reference other TOML keys, environment variables, or shell commands
- **Modular configuration**: Import other TOML files to keep configurations DRY
- **Section-based generation**: Extract specific configuration sections for different environments
- **Hierarchical support**: Optionally expand nested sections with namespaced keys
- **Environment inheritance**: Child sections automatically inherit and override parent values
- **Safe by default**: Missing references and unset environment variables stop generation, and a failed run never touches your existing files

---

## 📋 Table of Contents

- [What's New in v1.1.0](#-whats-new-in-v110)
- [Installation](#-installation)
- [AI Agent Integration](#-ai-agent-integration)
- [Quick Start](#-quick-start)
- [Usage](#-usage)
- [Configuration Structure](#-configuration-structure)
- [Variable Interpolation](#-variable-interpolation)
- [Types and Numbers](#-types-and-numbers)
- [Output Formats](#-output-formats)
- [Advanced Features](#-advanced-features)
- [Real-World Examples](#-real-world-examples)
- [Troubleshooting](#-troubleshooting)
- [Roadmap](#-roadmap)

---

## 🆕 What's New in v1.1.0

This release fixes four bugs that could silently produce wrong configuration:

| Before (v1.0.1 and earlier)                                          | Now                                                                       |
| -------------------------------------------------------------------- | ------------------------------------------------------------------------- |
| `1.05` became `150000`; a referenced `12312322` became `1.2312322e+07` | Numbers keep their exact value                                          |
| `-o` emptied the target file even when generation failed             | The file is written only on success, and source TOML files are protected  |
| Unset `${envs.NAME}` variables silently became empty                 | Generation stops with an error                                            |
| `$(...)` and backticks in `--bash` output ran when sourced           | Values are escaped and set exactly as written                             |

**When upgrading, check that:**

- Every `${envs.NAME}` a section uses is set. For optional variables, use `export NAME=""`.
- You don't rely on `--docker` or `--ignore-missing-vars` turning unset variables into empty values. `${envs.NAME}` now stays in the output, and Docker Compose rejects it.
- You don't rely on `$HOME` and similar being expanded when a `--bash` script is sourced. Write `${envs.HOME}` in the TOML instead.

---

## 🚀 Installation

### Prerequisites

- Go 1.25 or higher (Go 1.21+ can download the required version automatically)

### Using Make (Recommended)

**Install to /usr/local/bin:**

```bash
make install
```

**Install to custom directory:**

```bash
INSTALL_DIR=$HOME/.local/bin make install
```

**Build only:**

```bash
make build
# Output: ./builds/envsgen
```

**Platform-specific builds:**

```bash
make linux      # Linux x86_64
make windows    # Windows x86_64
make darwin     # macOS x86_64
make silicon    # macOS ARM64 (M-series)
make release    # Build all platforms
```

### Using Go

**Build manually:**

```bash
go mod tidy
go build -o envsgen .
```

**Build straight into your Go bin directory:**

```bash
go build -o "$(go env GOPATH)/bin/envsgen" .
```

> Don't use `go install ./`: it installs the binary under the name `main`.

**Manual installation:**

```bash
sudo cp envsgen /usr/local/bin
```

### Updating and Checking Your Version

```bash
git pull
make install
envsgen          # without arguments: prints the version and all options
```

### Running the Tests

```bash
make test
```

---

## 🤖 AI Agent Integration

Envsgen provides an official **Agent Skill** (`SKILL.md`) that teaches AI coding agents how to use Envsgen correctly.

The skill is based on the actual Go implementation and includes CLI usage, TOML configuration patterns, variable interpolation, environment inheritance, output formats, security considerations, and implementation-specific limitations.

- [View SKILL.md](./skills/envsgen/SKILL.md)
- [Raw SKILL.md](https://raw.githubusercontent.com/mcisback/envsgen/refs/heads/main/skills/envsgen/SKILL.md)
- [Agent Skills Specification](https://agentskills.io/)

### Quick Installation (Recommended)

Using the [Skills CLI](https://github.com/vercel-labs/skills), you can install the Envsgen skill into supported AI coding agents:

```bash
npx skills add mcisback/envsgen --skill envsgen
```

Follow the interactive prompts to select your preferred agents.

To install the skill globally:

```bash
npx skills add mcisback/envsgen --skill envsgen -g
```

### Manual Installation

You can also install the skill manually without using Node.js or the Skills CLI.

Set the following variable in your terminal before running any of the installation commands below:

```bash
SKILL_URL="https://raw.githubusercontent.com/mcisback/envsgen/refs/heads/main/skills/envsgen/SKILL.md"
```

Choose either a project-level installation, which can be shared with your team through Git, or a global installation, which makes the skill available across your projects.

#### OpenCode

[Documentation](https://opencode.ai/docs/skills/)

**Project-level installation:**

```bash
mkdir -p .opencode/skills/envsgen
curl -fsSL "$SKILL_URL" -o .opencode/skills/envsgen/SKILL.md
```

**Global installation:**

```bash
mkdir -p ~/.config/opencode/skills/envsgen
curl -fsSL "$SKILL_URL" -o ~/.config/opencode/skills/envsgen/SKILL.md
```

OpenCode automatically discovers available skills and loads their instructions when needed.

#### Claude Code

[Documentation](https://code.claude.com/docs/en/skills)

**Project-level installation:**

```bash
mkdir -p .claude/skills/envsgen
curl -fsSL "$SKILL_URL" -o .claude/skills/envsgen/SKILL.md
```

**Global installation:**

```bash
mkdir -p ~/.claude/skills/envsgen
curl -fsSL "$SKILL_URL" -o ~/.claude/skills/envsgen/SKILL.md
```

Invoke the skill explicitly:

```text
/envsgen
```

Claude Code can also invoke the skill automatically when the task matches its description.

#### OpenAI Codex

[Documentation](https://developers.openai.com/codex/skills/)

**Project-level installation:**

```bash
mkdir -p .agents/skills/envsgen
curl -fsSL "$SKILL_URL" -o .agents/skills/envsgen/SKILL.md
```

**Global installation:**

```bash
mkdir -p ~/.agents/skills/envsgen
curl -fsSL "$SKILL_URL" -o ~/.agents/skills/envsgen/SKILL.md
```

Invoke the skill explicitly:

```text
$envsgen
```

Codex can also discover and use the skill automatically based on its description.

#### Pi Coding Agent

[Documentation](https://github.com/badlogic/pi-mono/blob/main/packages/coding-agent/docs/skills.md)

**Project-level installation:**

```bash
mkdir -p .pi/skills/envsgen
curl -fsSL "$SKILL_URL" -o .pi/skills/envsgen/SKILL.md
```

**Global installation:**

```bash
mkdir -p ~/.pi/agent/skills/envsgen
curl -fsSL "$SKILL_URL" -o ~/.pi/agent/skills/envsgen/SKILL.md
```

Invoke the skill explicitly:

```text
/skill:envsgen
```

#### Cursor

[Documentation](https://cursor.com/docs/context/skills)

**Project-level installation:**

```bash
mkdir -p .cursor/skills/envsgen
curl -fsSL "$SKILL_URL" -o .cursor/skills/envsgen/SKILL.md
```

**Global installation:**

```bash
mkdir -p ~/.cursor/skills/envsgen
curl -fsSL "$SKILL_URL" -o ~/.cursor/skills/envsgen/SKILL.md
```

Use `/envsgen` in Agent chat or let Cursor discover the skill automatically.

#### GitHub Copilot (VS Code)

[Documentation](https://code.visualstudio.com/docs/copilot/customization/agent-skills)

**Project-level installation:**

```bash
mkdir -p .github/skills/envsgen
curl -fsSL "$SKILL_URL" -o .github/skills/envsgen/SKILL.md
```

GitHub Copilot can discover the skill and load its instructions when relevant to the current task.

#### Gemini CLI

[Documentation](https://geminicli.com/docs/cli/skills/)

**Project-level installation:**

```bash
mkdir -p .gemini/skills/envsgen
curl -fsSL "$SKILL_URL" -o .gemini/skills/envsgen/SKILL.md
```

**Global installation:**

```bash
mkdir -p ~/.gemini/skills/envsgen
curl -fsSL "$SKILL_URL" -o ~/.gemini/skills/envsgen/SKILL.md
```

List available skills from within Gemini CLI:

```text
/skills list
```

#### Other AI Agents

The Envsgen skill follows the open Agent Skills specification and can be used with other compatible agents.

For agents supporting the shared `.agents/skills/` directory:

```bash
mkdir -p .agents/skills/envsgen
curl -fsSL "$SKILL_URL" -o .agents/skills/envsgen/SKILL.md
```

Alternatively, place the `SKILL.md` file inside the skill directory specified by your agent's documentation.

### Supported Agent Paths

| Agent                    | Project-level directory | Global directory             |
| ------------------------ | ----------------------- | ---------------------------- |
| OpenCode                 | `.opencode/skills/`     | `~/.config/opencode/skills/` |
| Claude Code              | `.claude/skills/`       | `~/.claude/skills/`          |
| OpenAI Codex             | `.agents/skills/`       | `~/.agents/skills/`          |
| Pi                       | `.pi/skills/`           | `~/.pi/agent/skills/`        |
| Cursor                   | `.cursor/skills/`       | `~/.cursor/skills/`          |
| GitHub Copilot (VS Code) | `.github/skills/`       | See agent documentation      |
| Gemini CLI               | `.gemini/skills/`       | `~/.gemini/skills/`          |

Each directory should contain an `envsgen/SKILL.md` file.

### Using the Skill

Make sure Envsgen is installed and available in your PATH:

```bash
command -v envsgen
envsgen --help
```

Start a new session with your AI coding agent after installing the skill.

**Example prompts:**

```text
Use Envsgen to create a centralized TOML configuration
for my frontend, backend, and PostgreSQL database.
Generate separate environment files for local, staging,
and production environments.
```

```text
Convert my existing .env files, Docker Compose files,
and Caddyfiles into a modular Envsgen configuration
with a single source of truth.
```

```text
Create a generation script using Envsgen that validates
required environment variables and generates all
configuration files for my production environment.
```

### Updating the Skill

If you installed the skill using the Skills CLI:

```bash
npx skills update
```

For manual installations, repeat the corresponding `curl` command to replace your local `SKILL.md` with the latest version.

> **Note:** Installing the skill does not install the Envsgen executable itself. Follow the [Installation](#-installation) instructions to install the CLI. Skill discovery and explicit invocation may vary depending on your agent version.

---

## ⚡ Quick Start

### 1. Create a configuration file

**config.toml:**

```toml
[shared]
JWT_SECRET = "supersecret"
API_HOST = "https://api.example.com"

[backend]
BASE_URL = "${shared.API_HOST}/v1"
JWT_SECRET = "${shared.JWT_SECRET}"
PORT = 8000

[backend.local]
BASE_URL = "http://localhost:8000/v1"
DEBUG = true
```

### 2. Generate environment files

```bash
# Production dotenv
envsgen config.toml backend -o .env

# Local development dotenv
envsgen config.toml backend.local -o .env.local

# JSON output
envsgen config.toml backend --json -o config.json

# YAML output
envsgen config.toml backend --yaml -o config.yaml
```

---

## 📖 Usage

### Basic Syntax

```bash
envsgen <path/to/config.toml> <section> [options]
```

### Command-Line Options

| Option                  | Alias | Description                            |
| ----------------------- | ----- | -------------------------------------- |
| `--dotenv`              | `-de` | Output dotenv format (default)         |
| `--json`                | `-j`  | Output JSON format                     |
| `--yaml`                | `-y`  | Output YAML format                     |
| `--caddy`               | `-cy` | Output Caddyfile format (beta, expands sections) |
| `--docker`              | `-d`  | Output Docker Compose YAML (expands sections, ignores missing variables) |
| `--envs`, `--bash`      | `-ev` | Output Bash export script              |
| `--output PATH`         | `-o`  | Write to file instead of stdout, only if generation succeeds |
| `--expand`              | `-e`  | Include nested sections recursively    |
| `--allow-shell`         |       | Enable shell command execution         |
| `--ignore-missing-vars` | `-iv` | Leave unresolved `${...}` in the output |
| `--strict-vars-check`   | `-sv` | Fail on unresolved variables (default) |
| `--verbose`             | `-v`  | Enable verbose output                  |
| `--help`                | `-h`  | Show help message                      |

### Important Notes

- The `<section>` argument is **required** and must refer to a TOML table (e.g., `backend`, `backend.local`)
- Single keys (e.g., `backend.local.BASE_URL`) are not supported as sections
- Child sections inherit parent values unless overridden (not with `--expand`, `--docker` or `--caddy`)
- Options go **after** the section and are read left to right. If you pass two formats, the last one wins
- `--docker` turns strict checking off. To keep it, add the flag afterwards: `--docker --strict-vars-check`
- Write `--output file`, not `--output=file`. Unknown options are silently ignored
- The format is never guessed from the file name: `-o config.json` still needs `--json`
- `--output` needs an existing directory, and refuses to overwrite your config or any file it imports
- The line order of dotenv, Bash and Caddyfile output changes between runs. JSON and YAML keys are sorted

---

## 🏗️ Configuration Structure

### Basic Structure

```toml
[shared]
# Shared variables accessible to all sections
API_VERSION = "v1"
DOMAIN = "example.com"

[backend]
# Backend-specific configuration
BASE_URL = "https://${shared.DOMAIN}/api/${shared.API_VERSION}"
PORT = 8000

[backend.local]
# Local override (inherits from [backend])
BASE_URL = "http://localhost:8000/api/${shared.API_VERSION}"
DEBUG = true
```

### Section Inheritance

When selecting `backend.local` **without** `--expand`:

- Inherits all keys from `[backend]`
- Overrides inherited keys with its own values
- Only immediate keys are output (no nested tables)

When selecting `backend` **with** `--expand`:

- Includes all nested sections
- Keys are namespaced: `LOCAL__DEBUG=true`
- Creates hierarchical structure
- Does **not** inherit values from parent sections: only the selected section and its children are included

---

## 🔗 Variable Interpolation

### Syntax: `${path.to.value}`

Envsgen supports three types of variable interpolation:

### 1. TOML Key References

Reference other keys using dot notation:

```toml
[shared]
HOST = "example.com"
PORT = 443

[api]
BASE_URL = "https://${shared.HOST}:${shared.PORT}"
# Resolves to: https://example.com:443
```

### 2. Environment Variables

Access OS environment variables using the `envs` prefix:

```toml
[secrets]
API_KEY = "${envs.SECRET_API_KEY}"
DATABASE_PASSWORD = "${envs.DB_PASSWORD}"
```

```bash
export SECRET_API_KEY="abc123"
export DB_PASSWORD="secure_pass"
envsgen config.toml secrets
```

If a variable is not set, envsgen stops instead of generating an incomplete file:

```
Error resolving variable 'envs.DB_PASSWORD': environment variable 'DB_PASSWORD' is not set
```

A variable set to an empty string is accepted, so use `export DB_PASSWORD=""` for optional values.

### 3. Shell Commands

Execute shell commands (requires `--allow-shell` flag):

```toml
[build]
GIT_COMMIT = "${`git rev-parse --short HEAD`}"
BUILD_TIME = "${`date -u +%Y-%m-%dT%H:%M:%SZ`}"
NODE_VERSION = "${`node --version`}"
```

```bash
envsgen config.toml build --allow-shell
```

Without `--allow-shell`, these values are empty. Commands can't contain a `}` character, and you should review them (including those in imported files) before enabling the flag.

### Recursive Resolution

Variables are resolved recursively:

```toml
[config]
STAGE = "production"
ENV_NAME = "${config.STAGE}"
LOG_FILE = "/var/log/${config.ENV_NAME}.log"
# Resolves to: /var/log/production.log
```

### Error Handling

**By default (strict mode):**

- Unresolved variables cause immediate exit with error
- Missing TOML keys trigger errors
- Unset OS environment variables (`${envs.NAME}`) trigger errors; variables explicitly set to an empty string are allowed
- Variables resolving to objects (not primitives) trigger errors

**With `--ignore-missing-vars`:**

- Unresolved variables remain as `${...}` literals
- Warnings printed to stderr (with `--verbose`)
- Processing continues

---

## 🔢 Types and Numbers

Numbers keep their exact value everywhere: used directly, referenced with `${...}`, or inside arrays.

| TOML                | Dotenv / Bash | JSON / YAML                  |
| ------------------- | ------------- | ---------------------------- |
| `DEBUG = true`      | `true`        | `true`                       |
| `PORT = 8000`       | `8000`        | `"8000"` (string)            |
| `RATE = 1.05`       | `1.05`        | `"1.05"` (string)            |
| `VERSION = 1.10`    | `1.1`         | `"1.1"` (string)             |
| `VERSION = "1.10"`  | `1.10`        | `"1.10"`                     |
| `PORTS = [80, 443]` | `[80 443]`    | `[80, 443]` (real numbers)   |

- Quote values whose exact text matters, such as versions: `VERSION = "1.10"`.
- Single numbers become strings in JSON and YAML. If your application needs real numbers, convert them with `jq`: `envsgen config.toml backend --json | jq '.PORT |= tonumber'`.
- Most applications can't read the `[80 443]` form in dotenv files. Use a string instead: `PORTS = "80,443"`.

---

## 📤 Output Formats

### 1. Dotenv (Default)

**TOML Source:**

```toml
[frontend]
NEXTAUTH_SECRET= "${shared.JWT_SECRET}"
GOOGLE_ID = "${shared.GOOGLE_ID}"
GOOGLE_SECRET = "${shared.GOOGLE_SECRET}"
RESEND_API_KEY = "${shared.RESEND_API_KEY}"

[frontend.local]
NEXTAUTH_URL = "http://localhost:3000"
MONGODB_URI = "${shared.mongodb.local.MONGODB_URI}"
STRIPE_PUBLIC_KEY = "${shared.stripe.test.STRIPE_PUBLIC_KEY}"
STRIPE_SECRET_KEY = "${shared.stripe.test.STRIPE_SECRET_KEY}"
STRIPE_WEBHOOK_SECRET = "${shared.stripe.test.STRIPE_WEBHOOK_SECRET}"
MY_NUMBER = "${shared.TEST_VAR}"
MY_FLOAT = "${shared.TEST_VAR_2}"
MY_ENV_SECRET = "${envs.MY_ENV_SECRET}"
MY_SHELL_VAR = "${`echo HELLO FROM SHELL`}"

[frontend.production]
NEXTAUTH_URL = "${shared.PROD_HOST}"
API_URL= "${shared.PROD_HOST}/api"
MONGODB_URI = "${shared.mongodb.production.MONGODB_URI}"

[backend]
JWT_SECRET = "${shared.JWT_SECRET}"
GOOGLE_ID = "${shared.GOOGLE_ID}"
GOOGLE_SECRET = "${shared.GOOGLE_SECRET}"

[backend.local]
# JWT_SECRET = "AMBARADILLA_LOCAL_JWT_SECRET"
BASE_URL = "http://localhost:8000/api"
FRONTEND_URL = "${frontend.local.NEXTAUTH_URL}"
MONGODB_URI = "${shared.mongodb.local.MONGODB_URI}"
PORTS = [
    "${shared.PORT}",
    "4000"
]
MYSQL_ROOT_PASSWORD = "${shared.mysql.local.MYSQL_ROOT_PASSWORD}"
MYSQL_USER = "${shared.mysql.local.MYSQL_USER}"
MYSQL_DATABASE = "${shared.mysql.local.MYSQL_DATABASE}"
MYSQL_PASSWORD = "${shared.mysql.local.MYSQL_PASSWORD}"

[backend.production]
BASE_URL = "${shared.PROD_HOST}/api"
FRONTEND_URL = "${frontend.local.NEXTAUTH_URL}"
MONGODB_URI = "${shared.mongodb.local.MONGODB_URI}"
MYSQL_ROOT_PASSWORD = "${shared.mysql.prod.MYSQL_ROOT_PASSWORD}"
MYSQL_USER = "${shared.mysql.prod.MYSQL_USER}"
MYSQL_DATABASE = "${shared.mysql.prod.MYSQL_DATABASE}"
MYSQL_PASSWORD = "${shared.mysql.prod.MYSQL_PASSWORD}"
```

**Command:**

```bash
envsgen config.toml backend
```

**Output:**

```dotenv
GOOGLE_ID=google_oauth_client_id_example
GOOGLE_SECRET=google_oauth_client_secret_example
JWT_SECRET=demo_jwt_secret_change_me
```

**With `--expand`:**

```dotenv
GOOGLE_SECRET=google_oauth_client_secret_example
JWT_SECRET=demo_jwt_secret_change_me
LOCAL__MONGODB_URI=mongodb://USER:PASSWORD@localhost:27017/myAppDatabase?authSource=admin
LOCAL__MYSQL_DATABASE=appdb
LOCAL__MYSQL_PASSWORD=appuserpass
LOCAL__MYSQL_ROOT_PASSWORD=rootpassword123
LOCAL__MYSQL_USER=appuser
LOCAL__PORTS=[8000 4000]
LOCAL__BASE_URL=http://localhost:8000/api
LOCAL__FRONTEND_URL=http://localhost:3000
PRODUCTION__MYSQL_PASSWORD=appuserprodpass
PRODUCTION__MYSQL_ROOT_PASSWORD=prodpassword123
PRODUCTION__MYSQL_USER=appuser
PRODUCTION__BASE_URL=https://www.mysite.com/api
PRODUCTION__FRONTEND_URL=http://localhost:3000
PRODUCTION__MONGODB_URI=mongodb://USER:PASSWORD@localhost:27017/myAppDatabase?authSource=admin
PRODUCTION__MYSQL_DATABASE=appdb
GOOGLE_ID=google_oauth_client_id_example
```

**Inheritance of parent + overwrite values:**

```bash
envsgen config.toml backend.local
```

**Output:**

```dotenv
PORTS=[8000 4000]
FRONTEND_URL=http://localhost:3000
MONGODB_URI=mongodb://USER:PASSWORD@localhost:27017/myAppDatabase?authSource=admin
GOOGLE_ID=google_oauth_client_id_example
MYSQL_USER=appuser
MYSQL_DATABASE=appdb
GOOGLE_SECRET=google_oauth_client_secret_example
MYSQL_PASSWORD=appuserpass
MYSQL_ROOT_PASSWORD=rootpassword123
JWT_SECRET=demo_jwt_secret_change_me
BASE_URL=http://localhost:8000/api
```

> Values are written as they are, without quotes. If your dotenv parser needs quotes (for example around `#`), include them in the TOML: `TITLE = '"My #1 App"'`.

### 2. JSON

The short examples below use the `config.toml` from [Quick Start](#-quick-start). The `--expand` examples use the longer source above.

**Command:**

```bash
envsgen config.toml backend --json
```

**Output:**

```json
{
  "BASE_URL": "https://api.example.com/v1",
  "JWT_SECRET": "supersecret",
  "PORT": "8000"
}
```

**With `--expand`:**

```json
{
  "GOOGLE_ID": "google_oauth_client_id_example",
  "GOOGLE_SECRET": "google_oauth_client_secret_example",
  "JWT_SECRET": "demo_jwt_secret_change_me",
  "local": {
    "BASE_URL": "http://localhost:8000/api",
    "FRONTEND_URL": "http://localhost:3000",
    "MONGODB_URI": "mongodb://USER:PASSWORD@localhost:27017/myAppDatabase?authSource=admin",
    "MYSQL_DATABASE": "appdb",
    "MYSQL_PASSWORD": "appuserpass",
    "MYSQL_ROOT_PASSWORD": "rootpassword123",
    "MYSQL_USER": "appuser",
    "PORTS": ["8000", "4000"]
  },
  "production": {
    "BASE_URL": "https://www.mysite.com/api",
    "FRONTEND_URL": "http://localhost:3000",
    "MONGODB_URI": "mongodb://USER:PASSWORD@localhost:27017/myAppDatabase?authSource=admin",
    "MYSQL_DATABASE": "appdb",
    "MYSQL_PASSWORD": "appuserprodpass",
    "MYSQL_ROOT_PASSWORD": "prodpassword123",
    "MYSQL_USER": "appuser"
  }
}
```

### 3. YAML

**Command:**

```bash
envsgen config.toml backend --yaml
```

**Output:**

```yaml
BASE_URL: https://api.example.com/v1
JWT_SECRET: supersecret
PORT: "8000"
```

**With `--expand`:**

```yaml
GOOGLE_ID: google_oauth_client_id_example
GOOGLE_SECRET: google_oauth_client_secret_example
JWT_SECRET: demo_jwt_secret_change_me
local:
  BASE_URL: http://localhost:8000/api
  FRONTEND_URL: http://localhost:3000
  MONGODB_URI: mongodb://USER:PASSWORD@localhost:27017/myAppDatabase?authSource=admin
  MYSQL_DATABASE: appdb
  MYSQL_PASSWORD: appuserpass
  MYSQL_ROOT_PASSWORD: rootpassword123
  MYSQL_USER: appuser
  PORTS:
    - "8000"
    - "4000"
production:
  BASE_URL: https://www.mysite.com/api
  FRONTEND_URL: http://localhost:3000
  MONGODB_URI: mongodb://USER:PASSWORD@localhost:27017/myAppDatabase?authSource=admin
  MYSQL_DATABASE: appdb
  MYSQL_PASSWORD: appuserprodpass
  MYSQL_ROOT_PASSWORD: prodpassword123
  MYSQL_USER: appuser
```

### 4. Bash Export Script

**Command:**

```bash
envsgen config.toml backend --bash -o set-env.sh
```

**Output (set-env.sh):**

```bash
#!/bin/bash

export BASE_URL="https://api.example.com/v1"
export JWT_SECRET="supersecret"
export PORT="8000"
```

**With `--expand`:**

```bash
#!/bin/bash

export LOCAL__MONGODB_URI="mongodb://USER:PASSWORD@localhost:27017/myAppDatabase?authSource=admin"
export LOCAL__MYSQL_DATABASE="appdb"
export LOCAL__MYSQL_PASSWORD="appuserpass"
export LOCAL__MYSQL_ROOT_PASSWORD="rootpassword123"
export LOCAL__MYSQL_USER="appuser"
export LOCAL__PORTS="[8000 4000]"
export LOCAL__BASE_URL="http://localhost:8000/api"
export LOCAL__FRONTEND_URL="http://localhost:3000"
export PRODUCTION__MYSQL_DATABASE="appdb"
export PRODUCTION__MYSQL_PASSWORD="appuserprodpass"
export PRODUCTION__MYSQL_ROOT_PASSWORD="prodpassword123"
export PRODUCTION__MYSQL_USER="appuser"
export PRODUCTION__BASE_URL="https://www.mysite.com/api"
export PRODUCTION__FRONTEND_URL="http://localhost:3000"
export PRODUCTION__MONGODB_URI="mongodb://USER:PASSWORD@localhost:27017/myAppDatabase?authSource=admin"
export GOOGLE_ID="google_oauth_client_id_example"
export GOOGLE_SECRET="google_oauth_client_secret_example"
export JWT_SECRET="demo_jwt_secret_change_me"
```

**Usage:**

```bash
source set-env.sh
```

Special characters (`"`, `\`, `$` and backticks) are escaped, so passwords such as `pa$$word` arrive intact and nothing in a value is executed.

### 5. Docker Compose

**Command:**

```bash
envsgen config.toml docker.local --docker -o docker-compose.yml
```

Unresolved placeholders are kept, so Docker Compose can fill in its own variables, such as `image = "myapp:${TAG:-latest}"`. If you don't use any, catch typos and missing secrets with strict checking:

```bash
envsgen config.toml docker.local --docker --strict-vars-check -o docker-compose.yml
docker compose -f docker-compose.yml config --quiet
```

See [Docker Compose Example](#docker-compose-generation) below.

### 6. Caddyfile

**Command:**

```bash
envsgen config.toml caddy --caddy -o Caddyfile
```

**Input TOML:**

```toml
[caddy."example.com"]
reverse_proxy = "localhost:8000"

[caddy."example.com".header]
X-Frame-Options = "DENY"
```

**Output (Caddyfile):**

```
example.com {
	reverse_proxy localhost:8000
	header {
		X-Frame-Options DENY
	}
}
```

For a directive without arguments, use an empty string: `file_server = ""`. Values containing spaces need inner quotes: `Cache-Control = '"public, max-age=3600"'`.

#### Multiple Values For Same Key

##### The `_` (Underscore) Syntax for Caddyfiles

Caddy configuration often requires multiple directives with the same name. Since TOML only allows unique keys within a section, envsgen uses a special `_` key with an array:

```toml
# In your TOML config:
[caddy.prod."api.example.com"."reverse_proxy /api/*".to]
_ = [
    "http://backend1:8080",
    "http://backend2:8080",
    "http://backend3:8080",
]
```

This generates:

```caddyfile
api.example.com {
  reverse_proxy /api/* {
      to http://backend1:8080
      to http://backend2:8080
      to http://backend3:8080
  }
}
```

---

## 🔧 Advanced Features

### TOML Imports

Keep configurations modular by importing other TOML files:

**shared.toml:**

```toml
[shared]
JWT_SECRET = "supersecret"
PROD_HOST = "https://api.example.com"
```

**config.toml:**

```toml
#!import ./shared

[backend]
BASE_URL = "${shared.PROD_HOST}/v1"
JWT_SECRET = "${shared.JWT_SECRET}"
```

**Features:**

- `.toml` extension is optional
- Relative paths resolved from the directory of the main config file, even for imports inside imported files
- Recursive imports supported (nested imports)
- Absolute paths supported

**Limitations:**

- Nothing can follow the path on the same line, not even a comment
- Import each file only once, and define each section (`[shared]`) in only one file: files are not merged
- When one name starts with another (`shared`, `shared-prod`), include the `.toml` extension on both

### Hierarchical Configuration

**Example structure:**

```toml
[app]
NAME = "MyApp"
VERSION = "1.0.0"

[app.database]
HOST = "localhost"
PORT = 5432

[app.database.credentials]
USER = "admin"
PASSWORD = "secret"
```

**With `--expand`:**

```bash
envsgen config.toml app --expand
```

**Output (dotenv):**

```dotenv
NAME=MyApp
VERSION=1.0.0
DATABASE__HOST=localhost
DATABASE__PORT=5432
DATABASE__CREDENTIALS__USER=admin
DATABASE__CREDENTIALS__PASSWORD=secret
```

---

## 💼 Real-World Examples

### Full-Stack Application Setup

**master.toml:**

```toml
[shared]
JWT_SECRET = "demo_jwt_secret_change_me"
PROD_HOST = "https://www.mysite.com"
GOOGLE_CLIENT_ID = "${envs.GOOGLE_OAUTH_ID}"
GOOGLE_CLIENT_SECRET = "${envs.GOOGLE_OAUTH_SECRET}"

[shared.database.local]
POSTGRES_USER = "devuser"
POSTGRES_PASSWORD = "devpass"
POSTGRES_DB = "myapp_dev"
DATABASE_URL = "postgresql://${shared.database.local.POSTGRES_USER}:${shared.database.local.POSTGRES_PASSWORD}@localhost:5432/${shared.database.local.POSTGRES_DB}"

[shared.database.prod]
POSTGRES_USER = "produser"
POSTGRES_PASSWORD = "${envs.DB_PASSWORD}"
POSTGRES_DB = "myapp_prod"
DATABASE_URL = "postgresql://${shared.database.prod.POSTGRES_USER}:${shared.database.prod.POSTGRES_PASSWORD}@db:5432/${shared.database.prod.POSTGRES_DB}"

[backend.local]
NODE_ENV = "development"
PORT = 8000
BASE_URL = "http://localhost:${backend.local.PORT}"
DATABASE_URL = "${shared.database.local.DATABASE_URL}"
JWT_SECRET = "${shared.JWT_SECRET}"
GOOGLE_CLIENT_ID = "${shared.GOOGLE_CLIENT_ID}"
GOOGLE_CLIENT_SECRET = "${shared.GOOGLE_CLIENT_SECRET}"

[backend.production]
NODE_ENV = "production"
PORT = 8000
BASE_URL = "${shared.PROD_HOST}"
DATABASE_URL = "${shared.database.prod.DATABASE_URL}"
JWT_SECRET = "${envs.JWT_SECRET_PROD}"
GOOGLE_CLIENT_ID = "${shared.GOOGLE_CLIENT_ID}"
GOOGLE_CLIENT_SECRET = "${shared.GOOGLE_CLIENT_SECRET}"

[frontend.local]
NEXT_PUBLIC_API_URL = "http://localhost:8000/api"
NEXT_PUBLIC_APP_URL = "http://localhost:3000"

[frontend.production]
NEXT_PUBLIC_API_URL = "${shared.PROD_HOST}/api"
NEXT_PUBLIC_APP_URL = "${shared.PROD_HOST}"

[docker.local.services.postgres]
image = "postgres:15-alpine"
container_name = "myapp_postgres"
restart = "unless-stopped"
ports = ["5432:5432"]
volumes = ["postgres_data:/var/lib/postgresql/data"]
networks = ["myapp"]

[docker.local.services.postgres.environment]
POSTGRES_USER = "${shared.database.local.POSTGRES_USER}"
POSTGRES_PASSWORD = "${shared.database.local.POSTGRES_PASSWORD}"
POSTGRES_DB = "${shared.database.local.POSTGRES_DB}"

[docker.local.volumes]
postgres_data = {}

[docker.local.networks.myapp]
driver = "bridge"
```

**Generate all configurations:**

```bash
# Set required environment variables
export GOOGLE_OAUTH_ID="your_google_client_id"
export GOOGLE_OAUTH_SECRET="your_google_client_secret"
export DB_PASSWORD="your_production_db_password"
export JWT_SECRET_PROD="your_production_jwt_secret"

# Backend configurations
envsgen master.toml backend.local -o backend/.env.local
envsgen master.toml backend.production -o backend/.env.production

# Frontend configurations
envsgen master.toml frontend.local -o frontend/.env.local
envsgen master.toml frontend.production -o frontend/.env.production

# Docker Compose
envsgen master.toml docker.local --docker -o docker-compose.local.yml

# Bash script for CI/CD
envsgen master.toml backend.production --bash -o scripts/set-prod-env.sh
```

### Docker Compose Generation

**Input (config.toml):**

```toml
[docker.local.services.caddy]
image = "caddy:latest"
restart = "unless-stopped"
cap_add = ["NET_ADMIN"]
ports = ["80:80", "443:443"]
volumes = ["./Caddyfile:/etc/caddy/Caddyfile", "caddy_data:/data"]
networks = ["web"]

[docker.local.services.app]
build = "./app"
depends_on = ["postgres"]
environment = { NODE_ENV = "development" }
ports = ["3000:3000"]
networks = ["web"]

[docker.local.services.postgres]
image = "postgres:15"
environment = { POSTGRES_PASSWORD = "devpass" }
volumes = ["postgres_data:/var/lib/postgresql/data"]
networks = ["web"]

[docker.local.volumes]
caddy_data = {}
postgres_data = {}

[docker.local.networks.web]
driver = "bridge"
```

**Generate Docker Compose:**

```bash
envsgen config.toml docker.local --docker -o docker-compose.yml
```

**Output (docker-compose.yml):**

```yaml
networks:
  web:
    driver: bridge
services:
  app:
    build: ./app
    depends_on:
      - postgres
    environment:
      NODE_ENV: development
    networks:
      - web
    ports:
      - 3000:3000
  caddy:
    cap_add:
      - NET_ADMIN
    image: caddy:latest
    networks:
      - web
    ports:
      - 80:80
      - 443:443
    restart: unless-stopped
    volumes:
      - ./Caddyfile:/etc/caddy/Caddyfile
      - caddy_data:/data
  postgres:
    environment:
      POSTGRES_PASSWORD: devpass
    image: postgres:15
    networks:
      - web
    volumes:
      - postgres_data:/var/lib/postgresql/data
volumes:
  caddy_data: {}
  postgres_data: {}
```

> Declare volumes as `{}`. Docker Compose rejects an empty string (`""`).

### Multi-Environment Strategy

**Project structure:**

```
project/
├── configs/
│   ├── shared.toml
│   ├── secrets.local.toml
│   └── master.toml
├── backend/
│   ├── .env.local          # Generated
│   └── .env.production     # Generated
├── frontend/
│   ├── .env.local          # Generated
│   └── .env.production     # Generated
└── docker-compose.yml      # Generated
```

**Generation script (generate-configs.sh):**

```bash
#!/bin/bash

set -e

CONFIG="configs/master.toml"

echo "🔧 Generating configurations..."

# Backend
envsgen "$CONFIG" backend.local -o backend/.env.local
envsgen "$CONFIG" backend.staging -o backend/.env.staging
envsgen "$CONFIG" backend.production -o backend/.env.production

# Frontend
envsgen "$CONFIG" frontend.local -o frontend/.env.local
envsgen "$CONFIG" frontend.staging -o frontend/.env.staging
envsgen "$CONFIG" frontend.production -o frontend/.env.production

# Docker
envsgen "$CONFIG" docker.local --docker -o docker-compose.local.yml
envsgen "$CONFIG" docker.staging --docker -o docker-compose.staging.yml

echo "✅ All configurations generated successfully!"
```

---

## 🐛 Troubleshooting

### Common Issues

**1. Variable not found**

```
Error resolving variable 'shared.MISSING_KEY': key 'MISSING_KEY' not found
```

**Solution:** Ensure the key exists in your TOML file or use `--ignore-missing-vars`

**2. Section not found**

```
Error: section 'backend.typo' not found
```

**Solution:** Check section name spelling and TOML structure

**3. Shell command returns empty**

```
GIT_SHA=
```

**Solution:** Add `--allow-shell` flag to enable command execution

**4. Import file not found**

```
Error #!import file './missing.toml': no such file or directory
```

**Solution:** Check import path is correct relative to config file location

**5. Variable resolves to object**

```
Error: variable 'shared.database' resolves to an object, expected a primitive value
```

**Solution:** Reference specific keys within the object: `${shared.database.HOST}`

**6. Environment variable is not set**

```
Error resolving variable 'envs.DB_PASSWORD': environment variable 'DB_PASSWORD' is not set
```

**Solution:** Export the variable, or use `export DB_PASSWORD=""` if it is optional

**7. Refusing to overwrite source file**

```
Error: refusing to overwrite source file 'config.toml'
```

**Solution:** `--output` points to your config or an imported file. Choose another path

**8. Table already exists**

```
Error parsing TOML: toml: table shared already exists
```

**Solution:** The section is defined twice, or a file is imported twice. Keep one definition

**9. Parent values are missing**

**Solution:** Remove `--expand`. Inheritance only applies without it

**10. Crash with `panic` or `stack overflow`**

**Solution:** For `panic: interface conversion`, select a section instead of a single key. For `stack overflow`, look for variables or files that reference each other in a circle

### Debug Tips

**Enable verbose mode:**

```bash
envsgen config.toml backend --verbose
```

**Test variable resolution:**

```bash
# Output JSON to see resolved values
envsgen config.toml backend --json --expand | jq
```

**Validate TOML syntax:**

```bash
# Use a TOML validator
toml-cli check config.toml
```

---

## 🛣️ Roadmap

### Features Ideas

- [ ] **Enhanced array handling**: CSV formatting and custom delimiters in dotenv output
- [ ] **Section name prefixes**: Optional inclusion of top-level section name in expanded keys
- [ ] **Explicit inheritance syntax**: Clearer inheritance control between sections
- [ ] **Conditional logic**: If/else expressions for environment-specific values
- [ ] **Loops and iteration**: Generate repeated configuration blocks
- [ ] **Template functions**: Built-in functions for common transformations (uppercase, lowercase, base64, etc.)
- [ ] **Validation rules**: Schema validation for configuration values
- [ ] **Encryption support**: Secure storage of sensitive values (similar to dotenvx)
- [ ] **Configuration merging**: Combine multiple TOML files with override priority
- [ ] **Watch mode**: Auto-regenerate outputs on configuration file changes

### Contributions Welcome

We welcome contributions! Areas where help is needed:

- Additional output format support (Kubernetes ConfigMap, Terraform tfvars, etc.)
- Improved documentation and examples
- Bug reports and feature requests
- Performance optimizations

---

## 📄 License

MIT License - see [LICENSE](LICENSE) file for details

---

## 🤝 Support

- **Issues**: [GitHub Issues](https://github.com/mcisback/envsgen/issues)
- **Discussions**: [GitHub Discussions](https://github.com/mcisback/envsgen/discussions)

---

**Made with ❤️ for developers who value DRY configuration management**
