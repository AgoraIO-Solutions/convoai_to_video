# Anam: session setup and wire dialect

Anam receives the same speech and the same `special` frames as any vendor on the
[generic protocol](../websocket-receive-audio/README.md), with its own session setup and a few
differences of spelling. This page lists every difference. Anything it does not mention is as
the generic protocol describes, and that document is the reference for `voice`, `voice_end`,
segment queueing and `special`.

> **Status:** preview. Applies once ConvoAI runs Anam on its generic avatar engine; until then
> Anam receives the same frames without `segment_id` and without `special`.

## At a glance

| | Generic protocol | Anam |
| --- | --- | --- |
| Session setup | `POST /session/start` with an API key header | session token, then `POST /engine/session` ([below](#session-setup)) |
| Session stop | `DELETE /session/stop` | `POST /engine/session/{sessionId}/kill` |
| WebSocket auth | `Authorization: Bearer {session_token}` header | none; the address Anam returns carries it |
| `init` | includes `area`, `agora_agent_id`; `version` from the caller | includes `event_id`; `version` is `"1.0"`; no `area`, no `agora_agent_id` |
| `voice` sample-rate field | `sampleRate` | **`sample_rate`** |
| Interrupt | `voice_interrupt` | **`voice_end`, then `voice_interrupt`** |
| Heartbeat | every 10 s | every 5 s |
| `segment_id` | on `voice`, `voice_end`, in-segment `special` | the same |
| `special` (action, transcript, state) | as documented | the same frames, byte for byte |

## Session setup

### 1. Session token

```
POST {anam_base_url}/auth/session-token
Authorization: Bearer {Anam API key}
Content-Type: application/json
```

```json
{
  "personaConfig": {
    "avatarId": "<anam avatar id>",
    "avatarModel": "cara-4"
  },
  "environment": {
    "agoraSettings": {
      "appId": "<agora app id>",
      "token": "<agora token for the avatar's uid>",
      "channel": "<channel>",
      "uid": "<avatar uid>",
      "quality": "high",
      "videoEncoding": "H264",
      "enableStringUids": false,
      "activityIdleTimeout": 120,
      "audioSampleRate": 24000,
      "width": 720,
      "height": 480
    }
  },
  "cluster": "<optional>",
  "pod": "<optional>"
}
```

| Field | Present |
| --- | --- |
| `personaConfig.avatarModel` | only when the caller sets `avatar_model` |
| `personaConfig.*` (others) | whatever the caller puts in `avatar.params.persona`, unchanged; it cannot overwrite `avatarId` or `avatarModel` |
| `agoraSettings.width`, `height` | only when the caller sets both `video_width` and `video_height` |
| `agoraSettings.*` (others) | any `avatar.params` key ConvoAI does not consume, unchanged; it cannot overwrite a field above |
| `cluster`, `pod` | only when set |

Expected answer: `{"sessionToken": "..."}`.

### 2. Streaming session

```
POST {anam_base_url}/engine/session
Authorization: Bearer {sessionToken}
Content-Type: application/json

{}
```

Expected answer: `{"sessionId": "...", "websocketAddress": "wss://..."}`. `websocket_address`
is accepted in place of `websocketAddress`.

### 3. WebSocket

ConvoAI connects to the returned address with **no** `Authorization` header, then sends:

```json
{
  "command": "init",
  "event_id": "8a5c1f9e-2b47-4d0e-9a61-3f1d2c7b8e40",
  "session_id": "<sessionId>",
  "avatar_id": "<anam avatar id>",
  "quality": "high",
  "version": "1.0",
  "video_encoding": "H264",
  "activity_idle_timeout": 120,
  "agora_settings": {
    "app_id": "<agora app id>",
    "token": "<agora token>",
    "channel": "<channel>",
    "uid": "<avatar uid>",
    "enable_string_uid": false
  }
}
```

After the first `init` of a session, audio is held for 500 ms. A reconnect does not wait again.

### 4. Stop

```
POST {anam_base_url}/engine/session/{sessionId}/kill
Authorization: Bearer {Anam API key}

{"sessionId": "<sessionId>"}
```

Sent when the agent leaves. A session ConvoAI created while it was shutting down is killed the
same way. When an agent is recovered onto a new worker, its previous `sessionId` is killed before
the new session is created.

## Frames ConvoAI sends

### `voice`

```json
{
  "command": "voice",
  "audio": "AACwBGAJ5Aw8D6APEA6MCngFAAA=",
  "sample_rate": 24000,
  "encoding": "PCM16",
  "event_id": "9232d7d3c1f84d3c9b4f0a8e6d2c1b70",
  "segment_id": "4f6c2a0d9e8b4b7f8a1d3c5e7f9a0b12"
}
```

Identical to the generic [`voice`](../websocket-receive-audio/README.md#2-voice-command) except
that the sample rate is **`sample_rate`**. Audio is 16-bit PCM, mono, at the rate in
`sample_rate` — 24000 unless the caller set another `sample_rate` in `avatar.params`. Audio
arriving from the TTS at a different rate is still sent, at its own rate and labelled with it,
and the caller is told once per reply.

### `voice_end`

```json
{
  "command": "voice_end",
  "event_id": "3593eb3447a14c6c8e5b1d9f2a7c6e01",
  "segment_id": "4f6c2a0d9e8b4b7f8a1d3c5e7f9a0b12"
}
```

As the generic [`voice_end`](../websocket-receive-audio/README.md#3-voice-end-command): it
closes the segment named by `segment_id` and means no more audio is coming for it, not that
playback has finished. It is sent after that segment's last `voice` frame, never ahead of one.

### Interrupt: `voice_end` then `voice_interrupt`

```json
{"command": "voice_end", "event_id": "...", "segment_id": "<the cancelled segment>"}
{"command": "voice_interrupt", "event_id": "..."}
```

Anam receives a `voice_end` immediately before every `voice_interrupt`. It names the segment
being cancelled, or has no `segment_id` when no segment was open. The `voice_interrupt` is the
instruction: stop and discard everything queued and playing. Audio sent after it belongs to a
new segment.

### `special`

The same frames as the generic protocol, for gestures, the spoken transcript and conversation
state, with the same rules for `segment_id`, ignoring what you do not implement, and when to act:
[Special Command](../websocket-receive-audio/README.md#6-special-command).

### `heartbeat`

```json
{"command": "heartbeat", "event_id": "...", "timestamp": 1767000000000}
```

Every 5 s. `heartbeat_ack` is accepted but not required.

## Frames ConvoAI reads from Anam

The message kind is read from `type`, or from `command` when `type` is absent.

| Kind | Effect |
| --- | --- |
| `error` | reported to the developer as error -1008, with Anam's `message` and its `code` as the vendor code |
| `session_started`, `session_ended` (with `reason`) | logged |
| `heartbeat_ack` | ignored |
| anything else | ignored |

## Reconnection

If the WebSocket drops, ConvoAI reconnects to the same address, waiting 1 s for the first four
attempts and then doubling up to 10 s, with ±20% jitter. After 3 failed connects in a row it
kills that session and creates a new streaming session with the same session token, then
connects to that; if creating it fails from the 6th attempt on, it waits 30 s before the next
attempt. It gives up after 15 attempts.

A failure whose message contains `Failed to connect to media server` or `Connection refused`
is handled apart from that count: ConvoAI waits 8 s and retries the same address, without
creating a new session and without giving up.

## Configuration

The developer sets these in `avatar.params` of the agent's join request. ConvoAI fills the Agora
channel, uid and token itself.

| Key | Default | Use |
| --- | --- | --- |
| `api_key` | required | Anam API key |
| `avatar_id` | required | `personaConfig.avatarId` |
| `avatar_model` | | `personaConfig.avatarModel` |
| `persona` | | merged into `personaConfig` |
| `quality` | `high` | `agoraSettings.quality`, `init.quality` |
| `video_encoding` | `H264` | `agoraSettings.videoEncoding`, `init.video_encoding` |
| `video_width`, `video_height` | | set together, or neither |
| `activity_idle_timeout` | `120` | seconds |
| `sample_rate` | `24000` | `agoraSettings.audioSampleRate`; the rate audio is expected at |
| `enable_string_uid` | `false` | |
| `anam_cluster`, `anam_pod` | | `cluster`, `pod` |
| `actions`, `action_patterns`, `action_after_audio` | | gestures: see [what the caller configures](../websocket-receive-audio/README.md#what-the-caller-configures) |
| `send_transcript`, `send_state` | `false` | the transcript and state `special` frames |
| `max_audio_chunk_ms`, `update_url` | | ConvoAI engine settings; not forwarded |
| any other key | | forwarded unchanged into `agoraSettings` |

## When `voice_end` arrives

ConvoAI does not hold `voice_end` back: it adds about 5 ms after the speech engine reports the
end of the utterance. The gap Anam sees after the last `voice` frame is the speech engine's own,
measured at 120–240 ms for most TTS providers, about 450 ms for some, and 1.0–1.4 s for
speech-to-speech models that report the end of a turn late. Generic vendors see the same gaps.
Because audio is sent faster than it plays, `voice_end` usually arrives well before playback of
the segment ends; see
[How early `voice_end` arrives](../websocket-receive-audio/README.md#how-early-voice_end-arrives).
The conversation `state` frame's `speaking: false` follows the real playout clock, if the end
of playback is what you need.
