# DS4 Tray Icon

A cross-platform desktop tray icon that monitors the DS4 inference server
and shows what it's currently doing with colored animated icons.

## States and Colors

| State | Color | Icon |
|-------|-------|------|
| Idle | Green outline | Empty circle, no pulse |
| Prefill | Blue | Filled circle, pulsing |
| Thinking | Green + bubble | Filled circle with thinking bubble, pulsing |
| Generating | Green (no bubble) | Filled circle, pulsing |
| Saving KV | Yellow | Filled circle, pulsing |
| Error | Red | Filled circle, pulsing |

## How It Works

The tray icon connects to `http://127.0.0.1:8080/status` (configurable) and
polls every 500ms.  The DS4 server was modified to expose a `/status` endpoint
that returns JSON:

```json
{
  "state": "prefill",
  "detail": "prefill",
  "model": "deepseek-v4-flash",
  "uptime": 12.3,
  "status_since": 1234567890.0
}
```

## Building

Requires Go 1.21+.

```bash
cd ds4-tray
go build -o ds4-tray.exe .
```

On macOS, the output is `ds4-tray` (no extension).  On Linux, same.

## Usage

```bash
# Default port 8080:
./ds4-tray

# Custom URL:
./ds4-tray http://127.0.0.1:8081

# Or set environment variable:
export DS4_SERVER_URL=http://127.0.0.1:8081
./ds4-tray
```

## Server Setup

The DS4 server must be compiled with the tray-icon changes in `ds4_server.c`.
Start the server normally — it will automatically expose the `/status` endpoint.
