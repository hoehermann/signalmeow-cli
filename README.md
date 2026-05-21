# signalmeow-cli

A minimal command-line Signal client built on top of the [signalmeow](https://github.com/mautrix/signal/tree/main/pkg/signalmeow) package from the [mautrix-signal](https://github.com/mautrix/signal) bridge project.

## What it does

- Links to an existing Signal account by scanning a QR code (like Signal Desktop)
- Receives incoming messages and prints them to stdout
- Reads lines from stdin and sends them as "Note to Self" messages to your own account

## Prerequisites

### libsignal_ffi.a

The `libsignalgo` package wraps Signal's official Rust library via FFI. You need to provide the compiled static library `libsignal_ffi.a` before building.

See [libsignalgo](https://github.com/mautrix/signal/tree/main/pkg/libsignalgo) for instructions on how to build or obtain `libsignal_ffi.a`.

## Building

```sh
go build
```

## Usage

On first run, a QR code is printed to stderr. Scan it in the Signal app under **Settings → Linked Devices** to link this client as a secondary device.

```sh
./signalmeow-cli
```

The device credentials are stored in `signalmeow.db` (SQLite). Subsequent runs reuse the linked device automatically.

To send a message, type a line and press Enter. Messages are sent to yourself (Note to Self).

To re-pair, delete `signalmeow.db` and restart.

## Contributions

Claude wrote this. I contributed.
