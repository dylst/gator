# gator

`gator` is a CLI tool for managing RSS feeds and posts. This guide will help you get started.

## Prerequisites

- **PostgreSQL**: You need a running PostgreSQL instance. [Download PostgreSQL](https://www.postgresql.org/download/)
- **Go**: Install Go (version 1.20 or newer recommended). [Download Go](https://go.dev/dl/)

## Installation

Install the `gator` CLI using the following command:

```sh
go install github.com/your-github-username/gator@latest
```

Replace `your-github-username` with your actual GitHub username if you have forked or cloned the repository.

## Configuration

Create a configuration file (e.g., `config.yaml`) in the root directory. Example:

```yaml
database_url: 'postgres://user:password@localhost:5432/gator_db?sslmode=disable'
```

Update the values to match your PostgreSQL setup.

## Usage

Run the program from the command line:

```sh
gator --config config.yaml <command>
```

Some example commands:

- `gator feeds list` — List all RSS feeds
- `gator feeds add <url>` — Add a new RSS feed
- `gator posts list` — List recent posts
- `gator users create <username>` — Create a new user

Run `gator --help` to see all available commands.
