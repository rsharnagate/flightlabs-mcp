# FlightLabs MCP Server

MCP server in Go that wraps the [FlightLabs](https://goflightlabs.com) REST API as 16 tools for use with Claude and other MCP clients.

## Prerequisites

- Go 1.22+
- FlightLabs API key from [goflightlabs.com](https://goflightlabs.com)

## Build

```bash
go build -o flightlabs-mcp .
```

## Configuration

| Env Var | Required | Description |
|---|---|---|
| `FLIGHTLABS_ACCESS_KEY` | Yes | Your FlightLabs API key |
| `FLIGHTLABS_BASE_URL` | No | Override base URL (default: `https://www.goflightlabs.com`) |

## Usage with Claude Code

Add to `~/.claude/settings.json`:

```json
{
  "mcpServers": {
    "flightlabs": {
      "command": "/path/to/flightlabs-mcp",
      "env": {
        "FLIGHTLABS_ACCESS_KEY": "your_key_here"
      }
    }
  }
}
```

## Available Tools

### Flight Data

| Tool | Description |
|---|---|
| `real_time_flights` | Live flight data filtered by route, airline, flight number, registration, or hex |
| `flights_with_callsign` | Flight data by ATC callsign |
| `historical_flights` | Historical flight data for a specific date |
| `flight_schedules` | Departure/arrival schedules for an airport |
| `future_flights` | Scheduled future flights for an airport on a date |
| `flight_delay` | Delayed flights for an airport with minimum delay filter |
| `flights_by_airline` | Active flights by airline |
| `flight_data_by_date` | Flight data filtered by route/airline/number |
| `flight_info_by_number` | Flight info by IATA/ICAO flight number |
| `flight_prices` | Price estimates between two airports |

### Geography

| Tool | Description |
|---|---|
| `airports_by_filter` | Search airports by IATA/ICAO code, country, city, or name |
| `retrieve_countries` | List all countries |
| `countries_by_code` | Country info by ISO 2-letter code |
| `cities_by_iata` | City info by IATA code or country code |

### Airlines & Routes

| Tool | Description |
|---|---|
| `retrieve_airlines` | Search airlines by IATA/ICAO code, name, or country |
| `airline_routes` | Routes by airline or between airports |

## Testing

### Smoke test (stdin/stdout)

```bash
export FLIGHTLABS_ACCESS_KEY=your_key

echo '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"test","version":"1.0"}}}
{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}' | ./flightlabs-mcp
```

### Call a tool

```bash
echo '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"test","version":"1.0"}}}
{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"real_time_flights","arguments":{"depIata":"JFK","limit":"2"}}}' | ./flightlabs-mcp
```

### Interactive (mcp-cli)

```bash
go install github.com/mark3labs/mcptools/cmd/mcp-cli@latest
mcp-cli chat -- ./flightlabs-mcp
```

## Project Structure

```
├── main.go      # MCP server setup, tool registration
├── client.go    # FlightLabs HTTP client
├── tools.go     # 16 tool handler functions
├── go.mod       # Module definition
└── go.sum       # Dependency checksums
```

## License

MIT
