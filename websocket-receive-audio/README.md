# WebSocket API Documentation

This document describes the WebSocket API for driving remote audio and video generation sessions with streaming audio.

## Connection Setup

### Headers

Required headers for establishing the WebSocket connection:

```python
headers = {
    "authorization": "Bearer {session_token}"
}

# Use with websockets library:
websocket = await websockets.connect(
    "ws://localhost:8765", 
    extra_headers=headers
)
```

#### Header Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| authorization | string | Yes | Bearer token authentication. Format: `Bearer {session_token}` where `{session_token}` is the token obtained from the initial connection setup endpoint. |

## Message Protocol

All messages are sent as JSON strings over the WebSocket connection. The API uses a command-based protocol where each message contains a `command` field that specifies the message type.

### 1. Initialization Command

The first message sent after establishing the WebSocket connection must be an initialization command.

#### Request Format

```json
{
  "command": "init",
  "session_id": "session_12345",
  "avatar_id": "16cb73e7de08",
  "quality": "high",
  "version": "v1",
  "video_encoding": "H264",
  "activity_idle_timeout": 120,
  "area": "NORTH_AMERICA",
  "agora_agent_id": "396306370FFD480A824574B3263E021E",
  "agora_settings": {
    "app_id": "dllkSlkdmmppollalepls",
    "token": "lkmmopplek",
    "channel": "room1",
    "uid": "333",
    "enable_string_uid": false
  }
}
```

#### Root Level Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| command | string | Yes | Must be set to `"init"` for initialization messages |
| session_id | string | Yes | Session identifier received from the initial POST /session/start response. Used to link the WebSocket connection to the session. |
| avatar_id | string | Yes | Unique identifier for the avatar to be used in the session. This ID determines which virtual avatar will be rendered and animated during the video stream. |
| quality | string | Yes | Video quality setting for the avatar stream. Accepted values: `"low"`, `"medium"`, `"high"`. Higher quality settings provide better visual fidelity but require more bandwidth. |
| version | string | Yes | API version identifier. Currently supports `"v1"`. This ensures compatibility between client and server implementations. |
| video_encoding | string | Yes | Video codec to be used for encoding the avatar stream. Supported values: `"H264"`, `"VP8"`, `"AV1"`. H264 provides the widest compatibility across devices and browsers. |
| activity_idle_timeout | number | No | Session timeout in seconds after which the session will be automatically terminated if no activity is detected. Default is 120 seconds. Set to 0 to disable timeout. |
| area | string | No | Geographic hint for avatar provider server selection. The provider can use this to route to nearby infrastructure and minimize latency. Valid values: `"GLOBAL"`, `"NORTH_AMERICA"`, `"EUROPE"`, `"ASIA"`, `"INDIA"`, `"JAPAN"`. Default is `"GLOBAL"`. |
| agora_agent_id | string | No | Identifier of the convoAI agent this session is serving, sent by the platform. Same value as in `POST /session/start`, repeated here so a WebSocket connection can be correlated on its own. It is **not** the `session_id` (that is yours) and **not** the RTC `uid`. |
| video_width / video_height | number | No | Optional output size request in pixels; send the **same** values as in `POST /session/start`. See [Video Dimensions](../connection-setup/README.md#video-dimensions-optional). |
| aspect_ratio | string | No | Optional shape request (`"W:H"`) used when exact width/height are not given; send the **same** value as in `/session/start`. |
| agora_settings | object | Yes | Configuration object for Agora RTC (Real-Time Communication) integration. Contains all necessary parameters for establishing the video/audio channel. |

#### Agora Settings Object

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| app_id | string | Yes | Agora application identifier. |
| token | string | Yes | Agora authentication token for secure channel access. |
| channel | string | Yes | Name of the Agora channel to join. |
| uid | string | Yes | User ID within the Agora channel. |
| enable_string_uid | boolean | Yes | Determines whether the uid field should be treated as a string or numeric value. The Golang SDK for publishing back into Agora should be configured with serviceCfg.UseStringUid = enable_string_uid |

#### Vendor Params Passthrough

The init message accepts additional vendor-specific top-level fields beyond
the standard fields listed above. Unknown fields are forwarded to the avatar
provider unchanged. The same vendor-specific fields sent in the session start
request should also be included here — the provider may be stateless between
HTTP session setup and WebSocket connect.

**Reserved (fixed schema):**
`command`, `session_id`, `avatar_id`, `quality`, `version`, `video_encoding`,
`activity_idle_timeout`, `area`, `video_width`, `video_height`, `aspect_ratio`,
`agora_settings`

**Platform-set:**
`agora_agent_id` — set by the platform, always sent when available. Log it, do
not validate it, do not require it. Platform-added fields are prefixed `agora_`
because an unprefixed name can collide with one the provider already uses; see
the note in `connection-setup/README.md`.

**Passthrough (vendor-specific):**
Any other top-level key. Vendor-specific params should be top-level, not
nested inside `agora_settings`.

Example with vendor-specific fields:

```json
{
  "command": "init",
  "session_id": "session_12345",
  "avatar_id": "16cb73e7de08",
  "quality": "high",
  "version": "v1",
  "video_encoding": "H264",
  "area": "NORTH_AMERICA",
  "model": "avatar-v3",
  "style": "professional",
  "agora_settings": { ... }
}
```

### 2. Voice Command

After successful initialization, audio data can be streamed using voice commands.

#### Request Format

```json
{
  "command": "voice",
  "audio": "AACwBGAJ5Aw8D6APEA6MCngFAAA=",
  "sampleRate": 24000,
  "encoding": "PCM16",
  "segment_id": "seg-7f3a1c",
  "event_id": "550e8400-e29b-41d4-a716-446655440000"
}
```

#### Request Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| command | string | Yes | Must be set to `"voice"` for audio messages |
| audio | string | Yes | Base64-encoded audio data. The audio should be in the format specified by the `encoding` field. |
| sampleRate | number | Yes | Sample rate of the audio data in Hz. Common values: `16000`, `24000`, `44100`, `48000` |
| encoding | string | Yes | Audio encoding format. Supported values: `"PCM16"` (16-bit PCM), `"PCM8"` (8-bit PCM), `"OPUS"` |
| segment_id | string | Yes | Identifies the segment this audio belongs to. Shared with its `voice_end` and any `special` bound to it. |
| event_id | string | Yes | Unique identifier for this audio chunk. Should be a UUID or similar unique string for tracking purposes. |

### 3. Voice End Command

Signals that transmission of the current speech segment is complete. It is a
boundary, not a playback instruction: it must not stop or discard audio.

#### Request Format

```json
{
  "command": "voice_end",
  "segment_id": "seg-7f3a1c",
  "event_id": "550e8400-e29b-41d4-a716-446655440001"
}
```

#### Request Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| command | string | Yes | Must be set to `"voice_end"` for end-of-speech messages |
| segment_id | string | Yes | Identifies the segment this marker closes. Shared with its `voice` frames and any `special` bound to it. |
| event_id | string | Yes | Unique identifier for this voice_end event. Should be a UUID or similar unique string for tracking purposes. |

#### Segment Queueing

A **segment** is one run of `voice` frames terminated by a `voice_end` (the run can be empty).
Implementations **MUST**:

1. Queue segments and play them in arrival order. A `voice` frame arriving while an earlier
   segment is playing is appended, never a signal to stop, replace, or discard.
2. Stop playback only on `voice_interrupt`.

Senders predating `segment_id` omit it; treat each `voice_end`-delimited run as one segment.

#### How early `voice_end` arrives

Audio is sent as fast as it is produced, not in real time, so a segment's `voice_end` can arrive
**long before** the audio you hold has finished playing. Measured across 31 segments: delivery
ran **3.8x to 17x faster than real time**, and on a 40-word reply 41.2 s of audio arrived in
12.8 s — so `voice_end` closed the segment **28 seconds** before the avatar stopped speaking.

`voice_end` therefore means *no more audio is coming for this segment*. It does not mean the
avatar has finished speaking, and it is not a cue to return to idle. Your own playout position
is the only thing that knows when speech ends.

#### Publishing audio into RTC

Audio may arrive in bursts, faster than real time, or close to real time, and its timing on the
WebSocket is never even. Publish on your own real-time clock rather than as audio arrives. When
the buffer runs out, increase the delay and keep it, so after one or two underruns the glitches
stop.

Implementations **SHOULD**:

1. **Publish on your own clock**, in fixed 10 ms or 20 ms frames, close to real time. Never
   publish a frame because it just arrived.
2. **Hold a small delay before the first frame** of a segment, about 60-100 ms, so a slightly
   late packet is already in hand when it is needed.
3. **Grow the delay when you run out.** If the buffer empties mid-segment, wait for the next
   audio and carry on from where you stopped; do not skip ahead to catch up. The wait becomes
   extra delay, sized to the shortfall you just saw plus a small margin.
4. **Keep that delay for the rest of the session.** Every later segment starts with the delay
   built up so far, so a jittery connection settles after one or two underruns instead of
   glitching on every reply. Cap it (about 1-2 s) so latency stays bounded. Optionally let it
   shrink very slowly over long clean stretches, between segments only.
5. **Do not fill a mid-segment gap with silence.** The receiving client's own jitter buffer
   conceals a short late gap better than an inserted hole in a word does.

`voice_interrupt` still discards everything buffered and playing; the built-up delay is kept.

### 4. Voice Interrupt Command

Immediately interrupts any ongoing avatar speech. 

#### Request Format

```json
{
  "command": "voice_interrupt",
  "event_id": "550e8400-e29b-41d4-a716-446655440002"
}
```

#### Request Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| command | string | Yes | Must be set to `"voice_interrupt"` for interrupt messages |
| event_id | string | Yes | Unique identifier for this interrupt event. Should be a UUID or similar unique string for tracking purposes. |

**Scope.** Applies to everything buffered and playing — the segment in
progress, every segment queued behind it, and any `special` bound to them.
Never partial.

### 5. Heartbeat Command

Periodic heartbeat message sent every 10 seconds to maintain connection during periods of no activity.

#### Request Format

```json
{
  "command": "heartbeat",
  "event_id": "550e8400-e29b-41d4-a716-446655440003",
  "timestamp": 1673456789000
}
```

#### Request Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| command | string | Yes | Must be set to `"heartbeat"` for heartbeat messages |
| event_id | string | Yes | Unique identifier for this heartbeat event. Should be a UUID or similar unique string for tracking purposes. |
| timestamp | number | Yes | Unix timestamp in milliseconds when the heartbeat was sent. |

#### Response Format

The server may optionally respond with a heartbeat acknowledgment:

```json
{
  "command": "heartbeat_ack",
  "event_id": "550e8400-e29b-41d4-a716-446655440003",
  "timestamp": 1673456789000
}
```

### 6. Special Command

Sends special instructions or notifications. `content` is a string whose format depends on the
instruction; every use today puts a JSON string in it, with a `type` naming which one:

| `type` | What it carries | Bound to a segment |
|--------|-----------------|--------------------|
| `action` | A gesture or cue for the avatar to perform | Yes, when it belongs to speech |
| `transcript` | The words the agent is about to say | Yes |
| `state` | Whether the agent is listening, thinking or speaking | No |

Each is described below. A receiver may implement any subset — see the ignore rule.

#### Request Format

```json
{
  "command": "special",
  "content": "{\"type\":\"action\",\"action\":\"wave\"}",
  "segment_id": "seg-7f3a1c",
  "event_id": "550e8400-e29b-41d4-a716-446655440005"
}
```

#### Request Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| command | string | Yes | Must be set to `"special"` for special instruction messages |
| content | string | Yes | The instruction, as a string. For avatar actions it is a JSON string — see below. |
| segment_id | string | No | Binds this instruction to a segment. Absence is meaningful: act immediately. |
| event_id | string | Yes | Unique identifier for this special instruction event. Should be a UUID or similar unique string for tracking purposes. |

#### Avatar Actions

Available in development; not yet released.

```json
{
  "command": "special",
  "content": "{\"type\":\"action\",\"action\":\"wave\"}",
  "segment_id": "seg-7f3a1c",
  "event_id": "cd3c81e682af4bd5a63d60be07b0b537"
}
```

Decode the outer message, then decode the JSON string in `content`. For `type: "action"`,
handle the gesture named by `action`. The vendor defines the gesture names; ignore unsupported
names and document how actions overlap and stop.

#### Spoken Transcript

*Available in development; not yet released. Off unless the caller enables it.*

The words the agent is about to say, as they are produced:

```json
{
  "command": "special",
  "content": "{\"type\":\"transcript\",\"text\":\" There\"}",
  "segment_id": "seg-7f3a1c",
  "event_id": "18ef35b7075d419a"
}
```

One frame per piece of text as the reply is generated, not one per sentence — expect many small
frames, including single words and bare punctuation, and concatenate them yourself. Each carries
the `segment_id` of the speech it describes, so you can match words to the audio you are about
to play.

**It arrives ahead of the audio.** Measured: the first piece lands **385–1060 ms before** the
first `voice` frame of that segment, and the lead does not shrink with reply length. The *last*
piece of a long reply can arrive after audio has started, so do not wait for the full text
before beginning playback.

**A lead means text can be sent for speech that never happens.** If the user interrupts, you may
have received the words and then get a `voice_end` or `voice_interrupt` for a segment that never
carried a single `voice` frame. Nothing is retracted — that empty segment is the signal. Treat
text as provisional until its audio arrives.

#### Conversation State

*Available in development; not yet released. Off unless the caller enables it.*

Where the conversation has got to, so the avatar can prepare before it has to speak:

```json
{
  "command": "special",
  "content": "{\"type\":\"state\",\"listening\":false,\"thinking\":true,\"speaking\":false,\"effective_state\":\"thinking\"}",
  "event_id": "5958000e2e5b4af7"
}
```

| Field | Meaning |
|-------|---------|
| `listening` | The user is speaking. |
| `thinking` | The agent is composing a reply. |
| `speaking` | The agent's audio is playing, by the sender's playout clock. |
| `effective_state` | One value resolved from the three: `speaking` > `listening` > `thinking`, otherwise `silent`. |

**No `segment_id`.** State belongs to no segment: `thinking` is true before a segment exists,
and `speaking` goes false after the segment it describes has closed.

The whole snapshot is sent on every change, so a dropped frame costs you nothing — the next one
is complete. **More than one flag can be true at once**, which is normal rather than a glitch:
the user talking over a reply is `listening` and `speaking` together, and a reply still being
written while its first audio plays is `thinking` and `speaking`.

Two things that are worth designing around:

- **`thinking` is the early warning.** It becomes true when the reply is first requested, which
  is **roughly 1–2.5 s before** the first `voice` frame — measured between 0.9 s and 2.3 s
  across runs. Treat that as an order of magnitude rather than a budget: it depends on the
  language model and on how long a reply it is composing, so design for "about a second or two
  of notice", not for a fixed number. `speaking: true`, by contrast, lands **within a few
  milliseconds** of the first `voice` frame (13 ms on the most recent run), so it confirms
  rather than warns.

  `thinking` can also go false and true again within the same turn, which is why the flag is
  worth reading as a level rather than an edge.
- **`speaking: false` is the honest end of speech**, unlike `voice_end` — see *How early
  `voice_end` arrives* above. It follows the real playout clock, so on a long reply it can come
  tens of seconds after the segment closed.

A brief `silent` can appear mid-turn, between a reply being finished and its audio starting.
Driving an animation straight from `effective_state` will flicker to idle there; the three flags
are sent alongside it so you do not have to.

#### Where an action comes from

Two routes produce the same frame. You receive identical messages either way, so nothing here
changes what you implement — it is background for the integration, and it explains why
`segment_id` is sometimes present and sometimes not.

**Inline in the reply.** The model writes the action in its own reply text, wrapped in brackets.
The wrapper is removed before speech synthesis, so it is never spoken, and the action is sent
bound to the speech it was written in.

The model produces:

```
[wave] Hello there!
```

You receive, in this order:

```json
{"command":"voice","audio":"<base64 PCM of \"Hello there!\">","segment_id":"seg-7f3a1c","event_id":"9232d7d3"}
{"command":"special","content":"{\"type\":\"action\",\"action\":\"wave\"}","segment_id":"seg-7f3a1c","event_id":"cd3c81e6"}
{"command":"voice_end","segment_id":"seg-7f3a1c","event_id":"3593eb34"}
```

The action carries the **same `segment_id` as the audio it belongs to**. By default it is sent
just after its segment's first `voice` frame, so an avatar that is idle does not start a gesture
that the arriving speech then cuts off. With `action_after_audio: false` it is sent as soon as it
is parsed, usually before the audio, and you hold it with the audio rather than play it against
what is on screen now.

**A tool call.** The model calls a function instead of writing in its reply. That action is a
live instruction, tied to no utterance, so it arrives with **no `segment_id`** — act on it
immediately:

```json
{"command":"special","content":"{\"type\":\"action\",\"action\":\"happy\",\"params\":{\"in_seconds\":3}}","event_id":"7065b5fe"}
```

#### What the caller configures

Both routes are driven by one list, in the avatar block of the session request:

```json
"avatar": {
  "params": {
    "actions": [
      "wave",
      "smile",
      {"name": "happy", "params": {"in_seconds": {"min": 0, "max": 60}}}
    ],
    "action_patterns": [4]
  }
}
```

| Key | Effect |
|-----|--------|
| `actions` | The names you accept. A plain string, or an object declaring the parameters that name takes and the range of each. Nothing outside this list is sent. |
| `action_patterns` | Which bracket pair marks an action in the reply text, by id: `1` = `（）`, `2` = `【】`, `3` = `()`, `4` = `[]`, `5` = `{}` — the same ids `tts.skip_patterns` takes. **Omit it and the inline route is off**; the tool route still works. |

Declaring `actions` is also what offers the model the function for the tool route, with your
names as the only permitted values and each declared parameter as an optional number inside
your range. A name you did not declare, or a value outside a declared range, is not sent.

**Set `tts.skip_patterns` to the same id as `action_patterns`.** `action_patterns` says what
marks an action; `skip_patterns` is what keeps it out of the speech. With the first and not the
second, the avatar performs the gesture and the voice says "wave".

**Ignore what you do not implement.** This applies to the whole `content` object and is the
rule that lets it grow without breaking a receiver:

- a `type` you do not handle — skip the message;
- a key beside `type` and `action` that you do not recognise — ignore the key, and still handle
  the action;
- an `action` name you do not implement — ignore the message.

A receiver that errors or disconnects on any of those will break when a field is added.

**Optional parameters.** An action may carry a `params` object. It is absent unless the sender
has something to put in it, so a receiver that does not use parameters sees exactly the message
it sees today.

```json
{
  "command": "special",
  "content": "{\"type\":\"action\",\"action\":\"happy\",\"params\":{\"in_seconds\":3}}",
  "segment_id": "seg-7f3a1c",
  "event_id": "cd3c81e682af4bd5a63d60be07b0b537"
}
```

The parameter names, their units and their effect are the vendor's to define, the same way the
gesture names are — nothing upstream interprets them. Values are numbers. Declare the names you
accept and the range of each; a value outside a declared range, or a name you did not declare,
is not sent. A `params` object you do not expect follows the ignore rule above: handle the
action and ignore the object.

A cue that sets a style until the end of a response and a one-shot gesture are both just names
here. There is no separate command for either, and none is needed.

**When to act:**

| `segment_id` | Act |
| --- | --- |
| present | when that segment **begins playing** — it may be queued behind other speech |
| absent | **immediately** |

Sent before the segment's `voice_end`; the id is authoritative.
Discarded with its segment on `voice_interrupt`.

**Optional offset within the segment.** When the speech engine reports word timings, an
in-segment action written mid-sentence also carries `offset_ms`: milliseconds from the start of
the segment's first spoken word to the start of the word it was written before.

```json
{"type":"action","action":"nod","offset_ms":987}
```

Perform it that far into the segment's playback. Such an action arrives after the segment's
audio has started, which is why it needs the offset. Without `offset_ms`, act when the segment
begins playing, as above. The offset is only as fine as the speech engine's timings: some
report a chunk of several words at once.

Actions can be triggered in three ways. The first two belong to a specific line of speech and
carry a `segment_id`; the third does not.

- **Inline in an LLM reply:** a text LLM writes `Hello. [wave]`. Configure
  `avatar.params.action_patterns: [4]` in the join properties and list the vendor's names in
  the prompt. Add `tts.skip_patterns: [4]` to keep the brackets out of the spoken audio; it is
  independent and does not affect whether the action fires.
- **Inline text from a developer:** the same syntax through the `speak` API or typed text over
  RTM, with the same configuration. No LLM is required.
- **The built-in gesture tool:** a text LLM or speech-to-speech model calls `perform_gesture`
  with `{"action":"wave"}`. Configure `avatar.params.actions` with the vendor's names and
  `advanced_features.enable_tools: true`. ConvoAI handles the call internally and rejects names
  outside that list. No external tool server is required, and no `segment_id` is sent.

All three routes send the same frame. Avatar providers implement action handling; the reference
receiver demonstrates audio and control messages only.

## Testing

No unit-test suite is included. The sender exits non-zero if sending or listening
fails. Its success confirms transmission only; verify the saved WAV manually.

### Prerequisites
Before running the tests, you need an audio file:
1. Create or obtain a WAV file named `input.wav` in the `websocket-receive-audio` directory
2. The WAV file should be PCM 16-bit format for best compatibility

### Steps to Run the Test

To test the WebSocket API locally:

1. **Start the test receiver**:
   ```bash
   python websocket_test_receiver.py
   ```
   This starts a WebSocket server on `ws://localhost:8765` that will:
   - Validate session tokens
   - Log all received commands
   - Save received audio as `received_audio_<timestamp>.wav`

2. **In a new terminal, run the audio sender**:
   ```bash
   python websocket_audio_sender.py
   ```
   This will:
   - Connect to the WebSocket server
   - Send an `init` command with session configuration including session_id
   - Stream audio chunks from `input.wav`
   - Send a `voice_end` command when complete

3. **Verify the test**: 
   - Check the receiver terminal for logged messages
   - Verify that a `received_audio_<timestamp>.wav` is created in your directory
   - Compare the original `input.wav` with the `received_audio_<timestamp>.wav`

### Testing Against Your Own Implementation

To test against your own WebSocket server instead of the mock receiver:

1. **Update the WebSocket address** in `websocket_audio_sender.py`:
   ```python
   WEBSOCKET_ADDRESS = "wss://your-api.com/v1/websocket"
   ```

2. **Update the session token** with a real token from your connection setup API:
   ```python
   SESSION_TOKEN = "your_real_session_token_here"
   ```

3. **Update configuration values** as needed:
   ```python
   APP_ID = "your_agora_app_id"
   TOKEN = "your_agora_token"  
   CHANNEL = "your_channel_name"
   UID = "your_user_id"
   AVATAR_ID = "your_avatar_id"
   ```

4. Run the sender script normally

### Testing Notes
- The mock receiver expects session token `test_session_token_12345` by default
- The sender demonstrates `init` (including session_id), `voice`, `voice_end`, and
  `heartbeat`; it does not automatically check receiver output
- The sender scripts predate `segment_id` and do not send it; a receiver must still treat each `voice_end`-delimited run as one segment
- All commands are logged with detailed information for debugging
- Audio is saved in PCM 16-bit WAV format
- The sender demonstrates the core message flow needed for audio streaming with proper session identification
