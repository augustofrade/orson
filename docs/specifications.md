# Specifications

## CLI

### File serving

Command: `orson serve <path> [-c ask-for-confirmation] [--text <value>]`

Makes file(s), directory or text available through LAN.

1. The program publishes its local network service through mDNS
2. Its HTTP server is ready for incoming requests
3. The passed content is set to be sent through HTTP server incoming requests
4. Other orson instances can make requests through their HTTP clients
5. File transfer must be accepted by the client after the handshake. If the `-c` flag is passed, the user must also confirm to transfer files to the requesting client.
6. If `--text`is passed, a text is transfered instead of a file or directory.

Needed components:

- [`filehttp/filehttpserver.go`](internal/filehttp/filehttpserver.go)
- [`lan/lanserver.go`](internal/lan/lanserver.go)

### File transfer

Command: `orson scan [-y accept-and-skips-prompt] [-s | --save-to <path>]`

Scans the network and requests files, directories or text from found orson serving instances.

1. The program scans the local network through mDNS for orson services
2. When a service is found, a handshake is made between this and the serving orson instance
3. Basic information such as host and version are displayed
4. The user is prompted for confirmation before the transfer. If the `-y` flag is passed, the prompt is skipped and accepted automatically.
5. The HTTP client makes a request to the found orson instance to receive the published content. If `-s` is passed, the received file(s) or directory must be saved to the provided path instead of the default configured path.

Needed components:

- [`filehttp/filehttpclient.go`](internal/filehttp/filehttpclient.go)
- [`lan/lanclient.go`](internal/lan/lanclient.go)
