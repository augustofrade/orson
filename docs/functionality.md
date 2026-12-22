# Functionality

## HTTP Routes

### `POST /handshake`

Information exchange about client and server in different orson instances.

Client sends:

- Hostname
- Orson version
- Local IP

Server sends:

- Hostname
- Orson version
- Local IP

### `GET /content`

Server responds client with the following information about the served content:

- For `file`:
  - Name
  - Size
- For `folder`:
  - Name
  - List of files in it with their name and size
- For `text`:
  - Length

### `GET /transfer`

Transfers served data by the server to a client.
If served content is `folder`, multiple calls are made.
