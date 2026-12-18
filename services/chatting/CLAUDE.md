# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

Chatting service: conversations, messages, real-time chat over WebSocket, and voice/video call signaling. Shared Go conventions are in `../CLAUDE.md`.

## Scope

- REST under `/chat`: inbox, create conversation, read a conversation with its messages, send a message, delete a conversation (for everyone or just for me), delete a message.
- Chat WebSocket at `/chat/ws`. WebRTC call signaling over the WebSocket at `/calls/ws`, with TURN/STUN servers served from `/calls/ice-servers` (`turn` config block). The README's `/api/ws` is out of date. Mobile clients can't set headers on a WebSocket, so both sockets take the access token as the query parameter `?token=`.
- Tables it owns: `conversations` and `messages`. Calls are not stored: the monolith's `CallPersister` does nothing.

## Code to take over from `../backend`

`internal/application/{conversation,message}.go`, `handler/{chat,call}.go`, everything under `internal/transport/http-server/ws/` (`chat`, `calls`, `session`), and `repository/{postgres,redis}/{conversation,message}.go`. `internal/domain/` already holds the `Conversation` and `Message` aggregates, `MessageStatus`, the conversation, message and user IDs, the message errors. Roles, `JWTAuth` and `RequireRole` come from `shared/auth`.

## Running more than one pod

`ws/session.Hub` keeps connections in process memory, at most one per user. Once this service runs more than one replica, a message or call signal for a user connected to another pod never arrives. Fan-out between pods (Redis pub/sub is the plan noted in the code's TODO) has to exist before scaling past one replica.

## Crossing service boundaries

- Checks that the recipient exists and looks up caller display names from the user service, over gRPC.
- Each new message triggers a push for the recipient. Today `MessageService` calls the notifier directly; after the split it publishes an event for the notification service.

## State

Skeleton only: `cmd/main.go` just logs. There is no `go.mod` yet.
