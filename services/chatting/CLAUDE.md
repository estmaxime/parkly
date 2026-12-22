# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

Chatting service: conversations, messages, real-time chat over WebSocket, and voice/video call signaling. Shared Go conventions are in `../CLAUDE.md`.

## Scope

- REST under `/v1/chat`: inbox, remove a conversation from my inbox, start a conversation, read a conversation, list and send messages, delete a conversation for both, delete a message. `GET /v1/calls/ice-servers` serves the STUN/TURN servers (`turn` config block).
- Chat WebSocket at `/v1/chat/ws`; WebRTC call signaling over the WebSocket at `/v1/calls/ws`. The README's `/api/ws` is out of date. Browsers can't set headers on a WebSocket, so both sockets take the access token as the query parameter `?token=`.
- Tables it owns: `conversations`, `messages` and `outbox`. Calls are not stored: they live in the calls server's memory while they ring or run.
- Who may do what, in one place (`ConversationService.Get` and its helpers): a conversation that doesn't exist is 404; one the caller doesn't take part in is 403; one the caller removed from their inbox is 404 for them only, until either user starts it again. Only a message's sender edits or deletes it; only its recipient marks it read. Deleting a conversation for both is open to its participants and to admins.
- No Redis. The monolith cached conversations, inboxes, messages and unread counters next to Postgres. The API reshaped both cached reads (the inbox now carries the last message and unread count, messages are keyset-paged), every write would invalidate the inbox, and both reads are single index-backed queries, so the caches were dropped.

## Layout

- `api/spec.go`: `api.Spec()` loads the bundled spec, embedded. Use it, not `oapi.GetSpec()`: `exclude-operation-ids` drops the two socket operations from the generated embedded spec, so their middlewares and frame schemas can't come from it.
- `internal/transport/http/handler`: implements `oapi.StrictServerInterface`. `handler.go` declares the `ConversationService`, `MessageService` and `Realtime` it needs; one file per spec tag (`inbox.go`, `conversations.go`, `calls.go`); `convert.go` (Inbox, ICE servers, `TURNConfig`); `errors.go` (`MapError`, `callerID`).
- `internal/transport/http/server`: `server.New` puts the generated routes and the two socket routes on `shared/httpserver`, all with the middlewares `httpserver.OperationMiddlewares` derives from `api.Spec()`. `server_test.go` tests every operation over HTTP with mocked services (`mocks/handler`); `socket_test.go` runs the whole server on a port and drives both sockets with a gorilla client (`mocks/ws`).
- `internal/transport/ws/session`: `Hub` (gorilla/websocket) holds one socket per user per protocol (a new one replaces the old with close code 4000), writes through a single goroutine per socket with a bounded queue, pings every 54 s, and closes every socket on `Shutdown` (code 1001). `FrameValidator` checks each client frame against its schema in the spec (`ChatClientFrame` / `CallClientFrame` by `type`), like the request validator does for REST.
- `internal/transport/ws/chat`: the chat socket. It also implements `handler.Realtime`, so REST changes reach sockets: `new_message` (then `MarkDelivered` and `marked_delivered` to the sender once the frame reached the recipient's socket), `deleted_message`, `conversation_updated` and presence when a conversation starts or is deleted.
- `internal/transport/ws/calls`: the call signaling socket, with the in-memory `callStore` (25 s ring timeout, `no_answer`; a closed socket ends its calls with `disconnected`).
- `internal/transport/apiconv`: aggregates to generated API types, shared by the handler and the sockets.
- `internal/service`: `ConversationService` and `MessageService`, with `errs/` (`AppError`, sentinels, `MapRepoError`) and `dto/`. `UserService` (user service), `EventPublisher` and `Transactor` are declared here.
- `internal/repository/postgres`: `ConversationRepository` (get-or-create with a created flag via `xmax = 0`, the inbox in one query, partners for presence) and `MessageRepository` (idempotent create on `(sender_id, client_message_id)`, `(sent_at, id)` keyset paging); `errs/` translates Postgres errors into sentinels.
- `internal/events`: `Publisher`, the implementation of `EventPublisher`: it turns a message into the event in `../protos/parkly/chatting/v1/events.proto` and saves it with `shared/outbox`. `internal/transport/kafka/handler`: handles the events this service reads.
- `internal/api`: the gRPC client of the user service (`user.go`). `app/di.go` imports the root `api` package (the embedded spec) as `apispec` to tell the two apart.
- `internal/config`: `Config` (`http_server`, `service_key`, `user_service`, `db`, `kafka`, `auth`, `turn`). `internal/app`: `di.go` and `app.go`; on shutdown the outbox relay and the Kafka consumer stop, then the HTTP server, then the chat and call sockets close, then the database. `cmd/main.go` takes `-config` (default `configs/config.yaml`).

## HTTP API

`api/openapi.yaml` is the contract; `task generate` and `task api-lint` work as described in `../CLAUDE.md`.

**WebSockets in the spec.** OpenAPI can't describe what goes over a WebSocket, so `openChatSocket` and `openCallSocket` describe only the handshake (`101`, or `401`). Their frames are schemas: `ChatClientFrame`, `ChatServerFrame`, `CallClientFrame` and `CallServerFrame`, unions told apart by `type`, linked from each operation's `x-websocket-frames`. `api/oapi-codegen.yaml` leaves the two handshakes out of the generated server (a strict handler can't upgrade a connection, so write them by hand) and sets `skip-prune` so the frame types are still generated for that hand-written code. Redocly flags both as warnings; `../.redocly.lint-ignore.yaml` ignores exactly those six spots.

`handler.MapError` gives the service's errors a status: 400 for invalid input, empty or too long content and a conversation with yourself; 403 for someone else's conversation or message; 404 for a missing user, conversation or message; 409 for a reused `client_message_id` and constraint violations; 503 when the user service can't be asked; anything else is a 500 without internal text. On the chat socket the same errors become `error` frames with the `AppError` message. The spec's `call_error` has no code for a malformed call frame, so those are logged and dropped, as in the monolith.

Differences from the monolith's routes:

- **Paths:** `/api/chat/...` and `/api/calls/...` became `/v1/chat/...` and `/v1/calls/...`.
- **Inbox:** each item carries the conversation, its `last_message` and the caller's `unread_count`. The app builds its inbox by fetching every conversation's messages, one request per conversation (`http-chat-repository.ts`); it no longer needs to.
- **Delete for me** moved from `DELETE /chat/conversations/:id/me` to `DELETE /v1/chat/inbox/{conversation_id}`: it removes the conversation from the caller's inbox only. `DELETE /v1/chat/conversations/{conversation_id}` still deletes it for both (a participant or an admin).
- **Messages:** `GET .../conversations/{id}` returns only the conversation. Messages are at `GET .../conversations/{id}/messages`, newest first and paged by a `before` cursor (a message id) instead of offset, because new messages shift every offset.
- **Shapes:** `Conversation` has `participant_ids` instead of `user1_id`/`user2_id`. `Message` drops `is_edited`; `edited_at` is null until an edit.
- **Starting a conversation** returns 200 with the existing one and 201 for a new one (the monolith always said 201), and 404 when the recipient doesn't exist (checked with the user service).
- **Sending over REST** takes an optional `client_message_id`, like the socket: a repeat returns the stored message (200), a reuse for a different message gets 409. REST send and delete now also push `new_message` / `deleted_message` to the other participant's socket. The monolith's REST endpoints didn't, so the recipient only saw those changes after refetching.
- **Socket frames:**
  - New `message_sent` frame back to the sender, with their `client_message_id` and the stored message. The monolith told the sender nothing, so the app polls the conversation over REST after every send until its message appears (`pollRemoteThread`); with the ack it can stop.
  - The `mark_delivered` client frame is gone. The monolith let only a message's sender mark it delivered, and the app never sends it. The server now marks a message delivered when it reaches the recipient's socket, and tells the sender with `marked_delivered`.
  - Server frames are `{type, data}`. The human-readable `message` text and the `id` duplicated next to `message_id` are dropped. `error` frames carry the `client_message_id` of the failed send, so the app knows which pending message failed. The frame type names are the monolith's, so the app's handlers keep matching.

Open questions, not decided:
- The access token is in the socket URL. This service leaves query strings out of its logs and traces, but the gateway's access log must leave them out too, for `/v1/chat/ws` and `/v1/calls/ws`. Decide that before deploying. At the gateway, Envoy Gateway's JWT provider can read the token from a query parameter (`extractFrom.params`).
- `GET /v1/calls/ice-servers` hands every signed-in user the static TURN username and password from config, so anyone who signs in once can keep using the TURN relay. Time-limited TURN credentials (coturn's `use-auth-secret`) would fix that.

## Crossing service boundaries

- The user service: `startConversation` checks that the recipient exists (`UserService.UserExists`), and `incoming_call` carries the caller's display name. Both go over gRPC (`api.UserClient`). While the user service is unavailable, `startConversation` is 503 and `caller_name` is an empty string.
- The notification service: `MessageService.Send` stores a new message and its `MessageSent` event (`parkly.chat-messages`) in one transaction, and the notification service pushes to the recipient. A repeated `client_message_id` sends no event. The event holds at most the first 180 characters of the message, what a push shows.
- `UserDeleted` (`parkly.users`): deletes the user's conversations with their messages, for the other participants too. A socket the deleted user still has open isn't closed: it stays open until they disconnect.

## State

- The HTTP API and both sockets work end to end: run against a local Postgres with migrations applied, checked with curl (401, 403, 400 from the validator, 503, 404, the send / resend / list with `before` / inbox / delete path, all errors as `application/problem+json`) and with a Go client on both sockets (`message_sent`, `new_message`, `marked_delivered`, `marked_read`, `edited_message`, `deleted_message`, presence, invite / ring / answer / ICE / renegotiate / end, refused handshakes, close code 1001 on shutdown).
- `startConversation` was run against the user service itself over gRPC (known and unknown recipient, and an outage). The caller's name on a call was tested only against a fake.
- One replica only. Sockets and active calls live in process memory, so a frame for a user connected to another pod never arrives. Fan-out between pods (Redis pub/sub, say) has to exist before scaling past one replica.
- `configs/config.example.yaml` and `.env.example` list every setting. Copy them to `configs/config.yaml` and `.env`. `auth.public_key_files` must point at the user service's Ed25519 public key(s).
