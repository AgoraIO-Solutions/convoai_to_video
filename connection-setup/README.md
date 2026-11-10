# Connection Setup API Documentation
This document describes the REST API endpoints you should create for managing video generation sessions and providing WebSocket connection details to Agora convoAI platform.

## Endpoints Overview
- `POST /session/start` - Start a new session
- `DELETE /session/stop` - Stop an existing session

## Start Session Endpoint
```
POST /session/start
```

## Headers
```json
{
  "accept": "application/json",
  "content-type": "application/json",
  "x-api-key": "YOUR_API_KEY"
}
```

## Request Format
```json
{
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

## Request Fields

### Headers
| Field | Type | Required | Description |
|-------|------|----------|-------------|
| x-api-key | string | Yes | API authentication key for accessing the service. Passed in the request header for security. |

### Body Fields
| Field | Type | Required | Description |
|-------|------|----------|-------------|
| avatar_id | string | Yes | Unique identifier for the avatar to be used in the session. This ID determines which virtual avatar will be rendered and animated during the video stream. |
| quality | string | Yes | Video quality setting for the avatar stream. Accepted values: `"low"`, `"medium"`, `"high"`. Higher quality settings provide better visual fidelity but require more bandwidth. |
| version | string | Yes | API version identifier. Currently supports `"v1"`. This ensures compatibility between client and server implementations. |
| video_encoding | string | Yes | Video codec to be used for encoding the avatar stream. Supported values: `"H264"`, `"VP8"`, `"AV1"`. Publish the codec requested here. H264 provides the widest compatibility across devices and browsers; see [Choosing a codec](../README.md#choosing-a-codec) for the trade-offs, including a colour shift H264 can show in Chrome after a renegotiation. |
| activity_idle_timeout | number | No | Session timeout in seconds after which the session will be automatically terminated if no activity is detected. Default is 120 seconds. Set to 0 to disable timeout. |
| area | string | No | Geographic hint for avatar provider server selection. The provider can use this to route to nearby infrastructure and minimize latency. Valid values: `"GLOBAL"`, `"NORTH_AMERICA"`, `"EUROPE"`, `"ASIA"`, `"INDIA"`, `"JAPAN"`. Default is `"GLOBAL"`. |
| agora_agent_id | string | No | Identifier of the convoAI agent this session is serving, sent by the platform. Stable for the life of the agent, and the handle to quote when either side asks "which session was this?" — nothing else in this protocol identifies it. It is **not** the `session_id` you return (that is yours), and **not** the RTC `uid`. Providers are encouraged to log it against their own session id. |
| video_width | number | No | Desired output frame **width** in pixels. Optional size hint; providers honor it where their renderer allows, otherwise ignore it. Send together with `video_height`. |
| video_height | number | No | Desired output frame **height** in pixels. Paired with `video_width`. |
| aspect_ratio | string | No | Desired output **aspect ratio** as `"W:H"` (e.g. `"16:9"`, `"1:1"`, `"9:16"`), used when exact `video_width`/`video_height` are not given. Optional; ignored by providers that cannot vary aspect. |
| agora_settings | object | Yes | Configuration object for Agora RTC (Real-Time Communication) integration. Contains all necessary parameters for establishing the video/audio channel. |

### Agora Settings Object
| Field | Type | Required | Description |
|-------|------|----------|-------------|
| app_id | string | Yes | Agora application identifier. |
| token | string | Yes | Agora authentication token for secure channel access. |
| channel | string | Yes | Name of the Agora channel to join. |
| uid | string | Yes | User ID within the Agora channel. |
| enable_string_uid | boolean | Yes | Determines whether the uid field should be treated as a string or numeric value. |

## Response Format

### Success Response (200 OK)
```json
{
  "session_id": "550e8400-e29b-41d4-a716-446655440000",
  "websocket_address": "wss://api.example.com/v1/websocket",
  "session_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiaWF0IjoxNTE2MjM5MDIyfQ.SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c"
}
```

### Response Fields
| Field | Type | Description |
|-------|------|-------------|
| session_id | string | Unique identifier for this session. Used for session management and stopping the session later. |
| websocket_address | string | WebSocket URL to connect to for audio streaming. Use this address to establish the WebSocket connection. |
| session_token | string | JWT token for WebSocket authentication. Include this in the WebSocket connection headers as `Authorization: Bearer {session_token}`. |

### Error Response (400 Bad Request)
```json
{
  "error": "Invalid request",
  "message": "Missing required field: avatar_id",
  "code": "VALIDATION_ERROR"
}
```

### Error Response (401 Unauthorized)
```json
{
  "error": "Unauthorized", 
  "message": "Invalid API key",
  "code": "INVALID_API_KEY"
}
```

### Error Response (403 Forbidden)
```json
{
  "error": "Forbidden",
  "message": "API key header missing",
  "code": "MISSING_API_KEY"
}
```

## Usage Flow
1. **Send POST request** to `/session/start` with session configuration and API key in header
2. **Receive response** containing `session_id`, `websocket_address` and `session_token`
3. **Connect to WebSocket** using the provided address and token
4. **Send init command** via WebSocket with the same configuration
5. **Stream audio data** using voice commands
6. **Send DELETE request** to `/session/stop` when finished to clean up resources

---

## Stop Session Endpoint
```
DELETE /session/stop
```

### Headers
```json
{
  "accept": "application/json",
  "content-type": "application/json",
  "x-api-key": "YOUR_API_KEY"
}
```

### Request Format
```json
{
  "session_id": "550e8400-e29b-41d4-a716-446655440000",
  "session_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiaWF0IjoxNTE2MjM5MDIyfQ.SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c"
}
```

### Request Fields
| Field | Type | Required | Description |
|-------|------|----------|-------------|
| session_id | string | Yes | The session ID received from the `/session/start` endpoint. Used to identify which session to terminate. |
| session_token | string | Yes | The session token received from the `/session/start` endpoint. Used for authentication and session validation. |

### Response Format

#### Success Response (200 OK)
```json
{
  "status": "success",
  "message": "Session terminated successfully"
}
```

#### Error Response (400 Bad Request)
```json
{
  "error": "Invalid request",
  "message": "Missing required field: session_id",
  "code": "VALIDATION_ERROR"
}
```

#### Error Response (401 Unauthorized)
```json
{
  "error": "Unauthorized", 
  "message": "Invalid API key",
  "code": "INVALID_API_KEY"
}
```

#### Error Response (404 Not Found)
```json
{
  "error": "Not found",
  "message": "Session not found or already terminated",
  "code": "SESSION_NOT_FOUND"
}
```

---

## Video Dimensions (Optional)

An optional, backward-compatible way to request the output size. All fields are
**optional** — omitting them preserves each provider's current default behavior, so
existing implementations are unaffected.

- `video_width` + `video_height` (numbers, px) — an exact size request. Send both.
- `aspect_ratio` (string `"W:H"`, e.g. `"16:9"`, `"1:1"`, `"9:16"`) — a shape request
  when an exact pixel size isn't needed. Ignored if `video_width`/`video_height` are set.

Providers honor these where their renderer allows and otherwise ignore them (a provider
with a single fixed output size may ignore them entirely). `quality`
(`low`/`medium`/`high`) is unrelated — it controls bitrate/fidelity, not size.

## Vendor Params Passthrough

The start request body accepts additional vendor-specific top-level fields
beyond the standard fields listed above. Unknown fields are forwarded to the
avatar provider unchanged and must not be rejected by the service layer as
long as all required standard fields are present.

### Reserved vs passthrough fields

**Reserved (fixed schema):**
`avatar_id`, `quality`, `version`, `video_encoding`, `activity_idle_timeout`,
`area`, `video_width`, `video_height`, `aspect_ratio`, `agora_settings`

**Platform-set:**
`agora_agent_id` is set by the platform, not by the caller, and is always sent
when available. Treat it as informational: log it, do not validate it, and do
not require it.

**Passthrough (vendor-specific):**
Any other top-level key is forwarded to the provider. Vendor-specific params
should be top-level, not nested inside `agora_settings` — that object has a
fixed schema for Agora RTC configuration only.

> **Naming.** Fields the platform adds are prefixed `agora_` for a reason: an
> unprefixed name may already mean something else in your API. A bare
> `agent_id` has been rejected by a provider that already used that name for
> one of its own mutually exclusive options, and the session never started.
> Passthrough is not a safe namespace, whatever this document says about
> unknown fields being forwarded.

### Example with vendor-specific fields

```json
{
  "avatar_id": "16cb73e7de08",
  "quality": "high",
  "version": "v1",
  "video_encoding": "H264",
  "activity_idle_timeout": 120,
  "area": "NORTH_AMERICA",
  "model": "avatar-v3",
  "style": "professional",
  "agora_settings": {
    "app_id": "dllkSlkdmmppollalepls",
    "token": "lkmmopplek",
    "channel": "room1",
    "uid": "333",
    "enable_string_uid": false
  }
}
```

In this example, `model` and `style` are vendor-specific fields that the
service layer forwards to the provider without modification.

---

## Security Notes
- The API key travels in the `x-api-key` header, not the request body or the URL
- A header keeps it out of body logs and out of URL parameters, but **not out of
  header logs**. The mock redacts it; make sure your own logging does too
- Always use HTTPS in production to protect the API key in transit

## Testing
Use the provided manual check scripts to verify the REST endpoints. No unit-test
suite is included. Each client exits with status 0 only if all of its checks pass,
and status 1 if any check fails or the server cannot be reached.

### Mock Server
First, start the mock server for local testing:
```bash
python session_test_receiver.py
```
This will start a mock server on `http://localhost:8764` that simulates the session management endpoints.

### Individual Component Testing
```bash
# Test session start endpoint (requires mock server running)
python session_start.py

# Test session stop endpoint (requires mock server running)
python session_stop.py
```

### Complete Session Flow Testing
```bash
# Start mock server in background, then test the full flow
python session_test_receiver.py &
python session_start.py && python session_stop.py

# Or run sequentially in separate terminals:
# Terminal 1: python session_test_receiver.py
# Terminal 2: python session_start.py && python session_stop.py
```

### Testing Against Your Own Implementation
To test against your own API implementation instead of the mock server:

1. Update the `API_ENDPOINT` variable in both test scripts:
   - In `session_start.py`: Change to your start endpoint URL
   - In `session_stop.py`: Change to your stop endpoint URL

2. Update the `API_KEY` variable with your actual API key

3. Run the test scripts normally

### Testing Notes
- The mock server (`session_test_receiver.py`) uses API key `test-api-key-123` by default
- You can set a custom API key via environment variable: `export TEST_API_KEY='your-custom-key'`
- The clients check basic success responses and selected invalid requests;
  they do not provide comprehensive protocol coverage
- The mock server provides detailed logging for debugging
