# Functionality

## HTTP Routes

### `GET /info`

Information about an orson instance with a running httpserver. The server returns:

- Local username
- Local IP

### `POST /handshake`

Information exchange about client and server in different orson instances.

The server expects the client's `applicationVersion`. If equal in both instances, returns a
valid 256 bit `token` string to be used in the following requests.

Subsequent calls to this endpoint regenerate the token, thus invalidating the previous one.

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
