# Anam: session setup and wire dialect

Anam receives the same speech and the same `special` frames as any vendor on the
[generic protocol](../websocket-receive-audio/README.md), with its own session setup and a few
differences of spelling. This page lists every difference. Anything it does not mention is as
the generic protocol describes, and that document is the reference for `voice`, `voice_end`,
segment queueing and `special`.

> **Status:** preview. Applies once ConvoAI runs Anam on its generic avatar engine. Until then
> Anam gets the previous behaviour: no `segment_id`, no `special`, 8-bit audio labelled `PCM16`,
> the 500 ms hold after the first `init` only, and a replaced session is not killed first.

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

`{anam_base_url}` is `https://api.anam.ai/v1`; a join cannot change it. Every request below
also sends `Accept: application/json` and times out after 30 s.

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
| `agoraSettings.*` (others) | any `avatar.params` key ConvoAI does not consume, unchanged; it cannot overwrite a field above, and `width`/`height` cannot be passed this way |
| `cluster`, `pod` | only when set |

Expected answer: `{"sessionToken": "..."}`.

### 2. Streaming session

```
POST {anam_base_url}/engine/session
Authorization: Bearer {sessionToken}
Content-Type: application/json

{}
```

Expected answer: `{"sessionId": "...", "websocketAddress": "wss://..."}`. `sessionId` is
required. `websocket_address` is also accepted, and wins if both are present.

### 3. WebSocket

ConvoAI connects to the returned address with **no** `Authorization` header, no extra headers
and no subprotocol (open timeout 30 s, close timeout 10 s), then sends:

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

After every `init`, on the first connection and on each reconnect, audio, `voice_end` and
in-segment `special` frames are held for 500 ms. Heartbeats, conversation `state` frames and
gestures from a tool call are not held and may arrive within those 500 ms.

If the first connection has not completed `init` and the 500 ms within 10 s, the developer is
told (error -1008, "WebSocket connection timeout", reported twice); ConvoAI keeps trying to
connect.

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
that the sample rate is **`sample_rate`**. `encoding` is `PCM16` (`PCM8` if the speech engine
produces 8-bit audio). `sample_rate` is always the audio's actual rate. ConvoAI expects 24000,
or the `sample_rate` the caller set in `avatar.params`; audio at a different rate is still
sent, labelled with its own rate, and the developer is told once per reply. By default each
`voice` carries one frame from the speech engine; `max_audio_chunk_ms` caps its length.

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
A segment can close without any `voice` frame (a reply that produced no audio); treat it as
empty.

### Interrupt: `voice_end` then `voice_interrupt`

```json
{"command": "voice_end", "event_id": "...", "segment_id": "<the cancelled segment>"}
{"command": "voice_interrupt", "event_id": "..."}
```

Anam receives a `voice_end` immediately before every `voice_interrupt`. It names the segment
being cancelled, or has no `segment_id` when no segment was open. The `voice_interrupt` is the
instruction: stop and discard everything queued and playing. Audio sent after it belongs to a
new segment. An interrupt that happens while the WebSocket is reconnecting, or within the 500 ms
after `init`, is not sent; what was queued for Anam is dropped on ConvoAI's side.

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
| `error` | reported to the developer as error -1008, with Anam's `message` and its `code` (`unknown` if absent) as the vendor code; the socket stays open |
| `session_started`, `session_ended` (with `reason`) | logged |
| `heartbeat_ack` | ignored |
| other JSON objects | ignored |
| text that is not JSON | reported to the developer as error -1004 |

A refused HTTP request (session token, streaming session or kill) is reported as error -1006,
with Anam's JSON `message`, and its `code` as the vendor code (the HTTP status when there is no
`code` or the body is not JSON). A failed session token is also reported as -1007, a failed
streaming session as -1008, and a failed kill when the agent leaves as -1009. A failed kill of a
session being replaced is only logged.

## Reconnection

If an open WebSocket drops, ConvoAI reconnects to the same address at once and sends `init`
again. Only a failed connect waits, and failures are counted until a connect succeeds:

- after failed connects 1–4 it waits 1 s; from the 5th, 1, 2, 4, 8, then 10 s, each ±20%;
- from the 3rd failed connect on, before each retry it kills the current session and creates a
  new streaming session with the same session token, then connects to the new address; if the
  kill fails it still creates the new one; if creating it fails, it retries the previous address,
  and from the 6th failure on it waits 30 s instead of the delay above;
- on the 15th failed connect in a row it stops and the developer is told (error -1003).

A failure whose message contains `Failed to connect to media server` or `Connection refused`
waits 8 s and retries the same address. It still counts toward the 15, but on its own never
creates a new session or gives up.

## Configuration

The developer sets these in `avatar.params` of the agent's join request. ConvoAI fills the Agora
app id and channel; the developer supplies the avatar's own Agora uid and token.

| Key | Default | Use |
| --- | --- | --- |
| `api_key` | required | Anam API key |
| `avatar_id` | required | `personaConfig.avatarId` |
| `agora_uid` | required | the avatar's Agora uid: `agoraSettings.uid`, `init.agora_settings.uid` |
| `agora_token` | | the RTC token for that uid: `agoraSettings.token`, `init.agora_settings.token` |
| `agora_appid`, `agora_channel` | from the join | `appId`/`app_id`, `channel` |
| `avatar_model` | | `personaConfig.avatarModel` |
| `persona` | | merged into `personaConfig` |
| `quality` | `high` | `agoraSettings.quality`, `init.quality` |
| `video_encoding` | `H264` | `agoraSettings.videoEncoding`, `init.video_encoding` |
| `video_width`, `video_height` | | set together, or neither |
| `activity_idle_timeout` | `120` | seconds |
| `sample_rate` | `24000` | `agoraSettings.audioSampleRate`; the rate audio is expected at |
| `enable_string_uid` | the agent's `enable_string_uid` | `agoraSettings.enableStringUids`, `init.agora_settings.enable_string_uid` |
| `anam_cluster`, `anam_pod` | | `cluster`, `pod` |
| `actions`, `action_patterns`, `action_after_audio` | | gestures: see [what the caller configures](../websocket-receive-audio/README.md#what-the-caller-configures) |
| `send_transcript`, `send_state` | `false` | the transcript and state `special` frames |
| `max_audio_chunk_ms` | `0` | longest `voice` frame in ms; 0 sends each speech-engine frame as one `voice` |
| `update_url` | | optional: an `api.anam.ai` URL containing `{session_id}`; mid-call avatar changes declared in `actions` are POSTed there with the API key |
| `anam_base_url`, `dump`, `dump_path` | | ignored |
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
