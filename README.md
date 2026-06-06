# Google Calendar MCP Server

A **Go** MCP server that lets AI agents read your Google Calendar over stdio — built for [Cursor](https://cursor.com) and any MCP-compatible client.

## Highlights

- **Model Context Protocol** server using the official [`go-sdk`](https://github.com/modelcontextprotocol/go-sdk)
- **Google Calendar API** integration with OAuth 2.0 (refresh tokens, loopback auth flow)
- Exposes `list_meetings` — upcoming events with time, location, and links
- Standard Go layout: `cmd/` entrypoints, `internal/` packages, env-based config

## Stack

Go · MCP SDK · Google Calendar API · OAuth 2.0 · stdio transport

## Quick start

```bash
go run ./cmd/auth
go run ./cmd/client
```

**Cursor:** `.cursor/mcp.json` is included — restart Cursor and use `list_meetings` in chat.

## Structure

```
cmd/server   MCP server (stdio)
cmd/auth     OAuth setup
cmd/client   CLI test client
internal/    calendar, auth, config
```

## Setup (Google Cloud)

1. Enable **Google Calendar API**
2. Create **OAuth Desktop** credentials → `credentials.json`
3. Run `go run ./cmd/auth` once

Secrets (`.env`, `token.json`, `credentials.json`) are gitignored.
