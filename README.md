# HappyRobot fork of livekit/protocol

## Branches

- `hr-v1.56` is upstream `v1.56.0` plus the HappyRobot changes. livekit-sip pins it. New work goes here.
- `hr-v1.53` is upstream `v1.53.1` plus the same changes. livekit-server pins it, because upstream server `v1.13.11` does not build against a newer protocol.
- `hr-main` is the previous line, based on upstream `v1.45.8`. It carries the `v1.45.9-hr.*` tags.

## Tags

- `v<upstream version>-hr.<n>`, for example `v1.56.0-hr.0`. Consumers pin these with a `replace` directive.

## HappyRobot changes

- Individual dispatch room names use a guid in place of the caller's phone number.
- Webhook events `participant_update` and `sip_transfer_ended`, with `sip_transfer_info` on `WebhookEvent`.
- Affinity on the internal `CreateSIPParticipant` RPC.
- `SipInfo` data packet.

Fork-private proto fields use numbers 100 and up so they cannot collide with upstream.

## Regenerating

Use protoc 35.1 and the Go version in `go.mod`, then run `go tool mage proto`.
