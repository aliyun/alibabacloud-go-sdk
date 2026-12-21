// This file is auto-generated, don't edit it. Thanks.
package client

import (
	gatewayclient "github.com/alibabacloud-go/alibabacloud-gateway-pop/client"
	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	openapiutil "github.com/alibabacloud-go/darabonba-openapi/v2/utils"
	websocketutils "github.com/alibabacloud-go/darabonba-openapi/v2/websocketUtils"
	"github.com/alibabacloud-go/tea/dara"
)

type Client struct {
	openapi.Client
	DisableSDKError *bool
	EnableValidate  *bool
}

func NewClient(config *openapiutil.Config) (*Client, error) {
	client := new(Client)
	err := client.Init(config)
	return client, err
}

func (client *Client) Init(config *openapiutil.Config) (_err error) {
	_err = client.Client.Init(config)
	if _err != nil {
		return _err
	}
	client.ProductId = dara.String("QwenB2BChat")
	gatewayClient, _err := gatewayclient.NewClient()
	if _err != nil {
		return _err
	}

	client.Spi = gatewayClient
	client.EndpointRule = dara.String("regional")
	_err = client.CheckConfig(config)
	if _err != nil {
		return _err
	}
	client.Endpoint, _err = client.GetEndpoint(dara.String("qwenb2bchat"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
	if _err != nil {
		return _err
	}

	return nil
}

func (client *Client) GetEndpoint(productId *string, regionId *string, endpointRule *string, network *string, suffix *string, endpointMap map[string]*string, endpoint *string) (_result *string, _err error) {
	if !dara.IsNil(endpoint) {
		_result = endpoint
		return _result, _err
	}

	if !dara.IsNil(endpointMap) && !dara.IsNil(endpointMap[dara.StringValue(regionId)]) {
		_result = endpointMap[dara.StringValue(regionId)]
		return _result, _err
	}

	_body, _err := openapiutil.GetEndpointRules(productId, regionId, endpointRule, network, suffix)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Sends text or multimodal messages to initiate internet-connected conversations. Supports deep thinking, session history management, and full JSON and Server-Sent Events (SSE) streaming responses. Specific agent and media capabilities depend on the activated service plan.
//
// Description:
//
// ## Request description
//
// - This operation initiates multi-turn text or multimodal (image or file, depending on the activated plan) conversations with an internet-connected agent. It uses Alibaba Cloud OpenAPI authentication. Requests and responses use the JSON format by default.
//
// - You must call OpenService to activate the service first. Specific available capabilities (such as deep thinking, image and text input, voice broadcast, and direct agent access) are subject to the currently active plan.
//
// ## Streaming and key capabilities
//
// - **Streaming output (SSE)**: Set params.responseStreaming to true. The server pushes incremental content as an event stream, ending with a complete or error event.
//
// - **Session history**: communication.historyOwner supports CLIENT or GATEWAY. The Qwen service stores historical session information by sessionId only when it is set to GATEWAY. When set to CLIENT, the server does not store session history, and the client must pass multi-turn messages.
//
// - **Extension parameters**: params.deepthink controls deep thinking, params.outputAudio controls voice broadcast output, and params.directAgent specifies an authorized direct agent (such as study_qa).
//
// - Make sure that communication.requestId is unique for each request to facilitate troubleshooting and reconciliation.
//
// @param request - ChatRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ChatResponse
func (client *Client) ChatWithSSE(request *ChatRequest, headers map[string]*string, runtime *dara.RuntimeOptions, _yield chan *ChatResponse, _yieldErr chan error) {
	defer close(_yield)
	client.chatWithSSE_opYieldFunc(_yield, _yieldErr, request, headers, runtime)
	return
}

// Summary:
//
// Sends text or multimodal messages to initiate internet-connected conversations. Supports deep thinking, session history management, and full JSON and Server-Sent Events (SSE) streaming responses. Specific agent and media capabilities depend on the activated service plan.
//
// Description:
//
// ## Request description
//
// - This operation initiates multi-turn text or multimodal (image or file, depending on the activated plan) conversations with an internet-connected agent. It uses Alibaba Cloud OpenAPI authentication. Requests and responses use the JSON format by default.
//
// - You must call OpenService to activate the service first. Specific available capabilities (such as deep thinking, image and text input, voice broadcast, and direct agent access) are subject to the currently active plan.
//
// ## Streaming and key capabilities
//
// - **Streaming output (SSE)**: Set params.responseStreaming to true. The server pushes incremental content as an event stream, ending with a complete or error event.
//
// - **Session history**: communication.historyOwner supports CLIENT or GATEWAY. The Qwen service stores historical session information by sessionId only when it is set to GATEWAY. When set to CLIENT, the server does not store session history, and the client must pass multi-turn messages.
//
// - **Extension parameters**: params.deepthink controls deep thinking, params.outputAudio controls voice broadcast output, and params.directAgent specifies an authorized direct agent (such as study_qa).
//
// - Make sure that communication.requestId is unique for each request to facilitate troubleshooting and reconciliation.
//
// @param request - ChatRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ChatResponse
func (client *Client) ChatWithOptions(request *ChatRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ChatResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Communication) {
		body["communication"] = request.Communication
	}

	if !dara.IsNil(request.Data) {
		body["data"] = request.Data
	}

	if !dara.IsNil(request.Params) {
		body["params"] = request.Params
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("Chat"),
		Version:     dara.String("2026-12-19"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v1/api/chat"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ChatResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sends text or multimodal messages to initiate internet-connected conversations. Supports deep thinking, session history management, and full JSON and Server-Sent Events (SSE) streaming responses. Specific agent and media capabilities depend on the activated service plan.
//
// Description:
//
// ## Request description
//
// - This operation initiates multi-turn text or multimodal (image or file, depending on the activated plan) conversations with an internet-connected agent. It uses Alibaba Cloud OpenAPI authentication. Requests and responses use the JSON format by default.
//
// - You must call OpenService to activate the service first. Specific available capabilities (such as deep thinking, image and text input, voice broadcast, and direct agent access) are subject to the currently active plan.
//
// ## Streaming and key capabilities
//
// - **Streaming output (SSE)**: Set params.responseStreaming to true. The server pushes incremental content as an event stream, ending with a complete or error event.
//
// - **Session history**: communication.historyOwner supports CLIENT or GATEWAY. The Qwen service stores historical session information by sessionId only when it is set to GATEWAY. When set to CLIENT, the server does not store session history, and the client must pass multi-turn messages.
//
// - **Extension parameters**: params.deepthink controls deep thinking, params.outputAudio controls voice broadcast output, and params.directAgent specifies an authorized direct agent (such as study_qa).
//
// - Make sure that communication.requestId is unique for each request to facilitate troubleshooting and reconciliation.
//
// @param request - ChatRequest
//
// @return ChatResponse
func (client *Client) Chat(request *ChatRequest) (_result *ChatResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ChatResponse{}
	_body, _err := client.ChatWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries, upgrades, or downgrades the edition entitlements of a web-enabled Agent.
//
// Description:
//
// ## Usage notes
//
// - This operation queries the current activation status and effective edition of a web-enabled Agent, or upgrades and downgrades the edition among `BASIC` (Basic Edition), `FLAGSHIP` (Ultimate Edition), and `PROFESSIONAL` (Professional Edition).
//
// - This operation uses Alibaba Cloud OpenAPI authentication. You must have the `qwenb2bchat:ManageAgentEntitlements` permission. Both requests and responses use the JSON format.
//
// ## Request and status highlights
//
// - Query entitlements: Set `action` to `QUERY`. You do not need to specify `edition` or `operationId`.
//
// - Upgrade or downgrade: Set `action` to `UPGRADE` or `DOWNGRADE`, and specify the target `edition` and the idempotency token `operationId` (1 to 64 characters in length, including letters, digits, periods (.), underscores (_), and hyphens (-)).
//
// - If the returned `status` is `ACTIVE` and `effective` is `true`, the corresponding plan entitlements have taken effect.
//
// @param request - ManageAgentEntitlementsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ManageAgentEntitlementsResponse
func (client *Client) ManageAgentEntitlementsWithOptions(request *ManageAgentEntitlementsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ManageAgentEntitlementsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Action) {
		body["action"] = request.Action
	}

	if !dara.IsNil(request.Edition) {
		body["edition"] = request.Edition
	}

	if !dara.IsNil(request.OperationId) {
		body["operationId"] = request.OperationId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ManageAgentEntitlements"),
		Version:     dara.String("2026-12-19"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v1/api/agent/entitlements"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ManageAgentEntitlementsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries, upgrades, or downgrades the edition entitlements of a web-enabled Agent.
//
// Description:
//
// ## Usage notes
//
// - This operation queries the current activation status and effective edition of a web-enabled Agent, or upgrades and downgrades the edition among `BASIC` (Basic Edition), `FLAGSHIP` (Ultimate Edition), and `PROFESSIONAL` (Professional Edition).
//
// - This operation uses Alibaba Cloud OpenAPI authentication. You must have the `qwenb2bchat:ManageAgentEntitlements` permission. Both requests and responses use the JSON format.
//
// ## Request and status highlights
//
// - Query entitlements: Set `action` to `QUERY`. You do not need to specify `edition` or `operationId`.
//
// - Upgrade or downgrade: Set `action` to `UPGRADE` or `DOWNGRADE`, and specify the target `edition` and the idempotency token `operationId` (1 to 64 characters in length, including letters, digits, periods (.), underscores (_), and hyphens (-)).
//
// - If the returned `status` is `ACTIVE` and `effective` is `true`, the corresponding plan entitlements have taken effect.
//
// @param request - ManageAgentEntitlementsRequest
//
// @return ManageAgentEntitlementsResponse
func (client *Client) ManageAgentEntitlements(request *ManageAgentEntitlementsRequest) (_result *ManageAgentEntitlementsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ManageAgentEntitlementsResponse{}
	_body, _err := client.ManageAgentEntitlementsWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits an application to activate the Internet-connected Agent service for the current Alibaba Cloud account for the first time.
//
// Description:
//
// ## Usage notes
//
// - This operation applies for the initial activation of the Internet-connected Agent service for the current Alibaba Cloud account. After activation, the Basic Edition (`BASIC`) is available.
//
// - Only Alibaba Cloud OpenAPI authentication (`qwenb2bchat:OpenService`) is required. Both Alibaba Cloud accounts and RAM users can call this operation. No additional business credentials are required.
//
// - Send an HTTPS POST request with an empty body (or only an empty JSON object `{}`). No business parameters are required. **Calling this operation submits the activation application**.
//
// - A return value of `OPENING` indicates that the application is accepted. Call `ManageAgentEntitlements` to query the activation progress. A return value of `ALREADY_OPENED` indicates that the service is already activated.
//
// ## Common business errors
//
// - `400 INVALID_REQUEST`: Keep the request body empty or `{}`. Do not pass extra fields.
//
// - `403 NANTIANMEN_ACCOUNT_UNVERIFIED`: Check the identity of the calling account and the `qwenb2bchat:OpenService` RAM permissions.
//
// - `409 NANTIANMEN_ACCOUNT_ALREADY_BOUND` / `NANTIANMEN_ORDER_OWNERSHIP_CONFLICT`: An ownership conflict exists for the current account or order. Provide the request ID and contact support.
//
// @param request - OpenServiceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return OpenServiceResponse
func (client *Client) OpenServiceWithOptions(request *OpenServiceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *OpenServiceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("OpenService"),
		Version:     dara.String("2026-12-19"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v1/api/openService"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &OpenServiceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits an application to activate the Internet-connected Agent service for the current Alibaba Cloud account for the first time.
//
// Description:
//
// ## Usage notes
//
// - This operation applies for the initial activation of the Internet-connected Agent service for the current Alibaba Cloud account. After activation, the Basic Edition (`BASIC`) is available.
//
// - Only Alibaba Cloud OpenAPI authentication (`qwenb2bchat:OpenService`) is required. Both Alibaba Cloud accounts and RAM users can call this operation. No additional business credentials are required.
//
// - Send an HTTPS POST request with an empty body (or only an empty JSON object `{}`). No business parameters are required. **Calling this operation submits the activation application**.
//
// - A return value of `OPENING` indicates that the application is accepted. Call `ManageAgentEntitlements` to query the activation progress. A return value of `ALREADY_OPENED` indicates that the service is already activated.
//
// ## Common business errors
//
// - `400 INVALID_REQUEST`: Keep the request body empty or `{}`. Do not pass extra fields.
//
// - `403 NANTIANMEN_ACCOUNT_UNVERIFIED`: Check the identity of the calling account and the `qwenb2bchat:OpenService` RAM permissions.
//
// - `409 NANTIANMEN_ACCOUNT_ALREADY_BOUND` / `NANTIANMEN_ORDER_OWNERSHIP_CONFLICT`: An ownership conflict exists for the current account or order. Provide the request ID and contact support.
//
// @param request - OpenServiceRequest
//
// @return OpenServiceResponse
func (client *Client) OpenService(request *OpenServiceRequest) (_result *OpenServiceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &OpenServiceResponse{}
	_body, _err := client.OpenServiceWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Uploads voice audio over WebSocket and receives recognized text, agent responses, and synthesized audio, supporting image and text auxiliary input, recognition context, and multi-turn conversations.
//
// Description:
//
// > **Read before you begin**
//
// > 1. This API is based on the **WebSocket*	- protocol (`wss://qwenb2bchat.cn-zhangjiakou.aliyuncs.com/v1/api/voice`). Use a WebSocket client that supports custom handshake request headers on the server side for integration. OpenAPI online debugging, standard HTTP SDKs, and native browser WebSocket cannot complete the handshake.
//
// > 2. Before using this API for the first time, invoke OpenService to activate the service, and use ManageAgentEntitlements to confirm that a plan supporting real-time voice (`FLAGSHIP` or `PROFESSIONAL` with `effective=true`) is activated.
//
// > 3. Each WebSocket connection processes only **one turn*	- of interactive voice response. For the next turn, you must re-establish the connection and re-sign the request. Reuse communication.sessionId to continue multi-turn conversations.
//
// ## 1. Basic API information
//
// | Item | Description |
//
// | :--- | :--- |
//
// | Connection endpoint | `wss://qwenb2bchat.cn-zhangjiakou.aliyuncs.com/v1/api/voice` |
//
// | Protocol and method | `GET /v1/api/voice` (HTTP Upgrade to WebSocket, returns `101 Switching Protocols` upon successful handshake) |
//
// | API name and version | StreamVoice / `2026-12-19` |
//
// | RAM action | `qwenb2bchat:StreamVoice` |
//
// | Upstream frame types | UTF-8 JSON text control frames (`run-task` / `finish-audio` / `cancel-task`) and binary audio frames |
//
// | Downstream frame types | UTF-8 JSON event frames (VoiceEvent) and binary TTS synthesized audio frames |
//
// | Capability boundaries | Sequentially completes final ASR recognition, agent responses, cards, and progress messages, and sentence-by-sentence TTS synthesis. Does not support partial ASR results, full-duplex interruption, multi-turn conversations over a single connection, or resumable transmission after disconnection. |
//
// ---
//
// ## 2. Handshake request headers and authentication
//
// The handshake phase uses the Alibaba Cloud OpenAPI **ACS3-HMAC-SHA256*	- signature (business gateway signature is not required). The HTTP body is an empty byte string.
//
// | Header | Type | Required | Description |
//
// | :--- | :--- | :---: | :--- |
//
// | Authorization | string | Yes | Alibaba Cloud POP ACS3 signature (`ACS3-HMAC-SHA256 Credential=...,SignedHeaders=...,Signature=...`). |
//
// | x-acs-action | string | Yes | Set to StreamVoice. |
//
// | x-acs-version | string | Yes | Set to `2026-12-19`. |
//
// | x-acs-date | string | Yes | UTC ISO 8601 time, accurate to seconds, such as `2026-12-19T08:00:00Z`. |
//
// | x-acs-signature-nonce | string | Yes | A unique random string for each handshake (UUID or random hexadecimal string). |
//
// | x-acs-content-sha256 | string | Yes | SHA-256 digest of an empty body: `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`. |
//
// | x-acs-security-token | string | No | Required when using STS temporary credentials. Must be included in the signature. |
//
// ---
//
// ## 3. Upstream frame protocol (client to server)
//
// The standard upstream sequence for one turn of interaction is: **1. Send a `run-task` text frame -> 2. Continuously send binary audio frames after receiving `task-started` -> 3. Send a `finish-audio` text frame*	- (send `cancel-task` if you need to cancel midway).
//
// ### 3.1 `run-task`: Start a task
//
// Send within **10 seconds*	- after a successful handshake. Each connection allows only one such frame.
//
// | Field | Type | Required | Default value | Description |
//
// | :--- | :--- | :---: | :---: | :--- |
//
// | header.action | string | Yes | - | Set to `"run-task"`. |
//
// | communication.appId | string | Yes | - | The ID of the authorization business application (1 to 128 characters). |
//
// | communication.sessionId | string | Yes | - | The session ID (`[A-Za-z0-9._-]{1,128}`). Reuse this ID for multi-turn conversations. |
//
// | communication.requestId | string | Yes | - | The business request ID for the current turn (`[A-Za-z0-9._-]{1,128}`). The `gw-ingress-` prefix is not allowed. |
//
// | communication.historyOwner | string | Yes | - | The session information host: `CLIENT` or `GATEWAY`. **The Qwen service stores session information only when the Settings is `GATEWAY`. Otherwise, it does not store session information**. This value cannot be switched within the same session. |
//
// | communication.userId | string | No | anonymity | The user ID within the application (up to 256 characters). |
//
// | params | object | No | `{}` | The business parameters passed through to the agent (for example, pass `"deepthink": "true"` if deep thinking is enabled). Do not pass `directAgent` for interactive voice response. |
//
// | data.messages | array | No | `[]` | The additional image and text `user` messages for the current turn (limited to 1 message, supports content blocks such as `text` and `image_url`, and supports URLs or Base64 data URLs). Do not include historical messages here. |
//
// | payload.taskGroup | string | Yes | - | Set to `"audio"`. |
//
// | payload.task | string | Yes | - | Set to `"voice"`. |
//
// | payload.parameters.asr.format | string | Yes | - | The format of the input binary audio: `pcm`, `wav`, or `opus`. |
//
// | payload.parameters.asr.sampleRate | integer | Yes | - | The sampling rate of the input audio in Hz, such as `16000` or `8000`. This must match the actual audio. |
//
// | payload.parameters.asr.languageHints | string[] | No | `[]` | The language hints (up to 4 items), such as `["zh"]`. |
//
// | payload.parameters.tts.voice | string | No | Default voice of the service | The identity of the active voice. |
//
// | payload.parameters.tts.format | string | No | `"mp3"` | The format of the output synthesized audio: `mp3` or `pcm`. |
//
// | payload.parameters.tts.sampleRate | integer | No | `22050` | The output sampling rate in Hz: `8000`, `16000`, `22050`, `24000`, `44100`, or `48000`. |
//
// | payload.parameters.tts.volume | integer | No | `50` | The volume (`0` to `100`). |
//
// | payload.parameters.tts.rate | number | No | `1.0` | The speech rate multiplier (`0.5` to `2.0`). |
//
// | payload.input.context | array | No | `[]` | The ASR recognition context hints (such as names and Glossary). These are not used as agent history. |
//
// | payload.input.history | array | No | `[]` | Can be passed only when `historyOwner=CLIENT`. Include the complete previous `user`/`assistant` question-and-answer pairs (excluding the current turn). Omit this field in `GATEWAY` pattern. |
//
// **Minimum request example (`run-task`)**:
//
// ```json
//
// {
//
//	"header": { "action": "run-task" },
//
//	"communication": {
//
//	  "appId": "your-app",
//
//	  "sessionId": "session-001",
//
//	  "requestId": "voice-001",
//
//	  "historyOwner": "GATEWAY"
//
//	},
//
//	"payload": {
//
//	  "taskGroup": "audio",
//
//	  "task": "voice",
//
//	  "parameters": {
//
//	    "asr": { "format": "pcm", "sampleRate": 16000 },
//
//	    "tts": { "format": "mp3", "sampleRate": 22050 }
//
//	  }
//
//	}
//
// }
//
// ```
//
// ### 3.2 Upload audio frames and end/cancel control frames
//
// - **Audio upload (WebSocket binary frame)**: After receiving `task-started` from the server, continuously send raw audio byte streams in chunks of approximately 100 ms (about 3,200 bytes for 16 kHz 16-bit mono PCM). Each frame must not exceed 64 KiB, and the rate must not exceed 50 frames per second.
//
// - **End audio input (text frame)**: Send this after all audio is sent. Note: Do not close the connection after sending this frame. Continue to read downstream recognition, responses, and synthesized audio.
//
// ```json
//
// { "header": { "action": "finish-audio" }, "payload": {} }
//
// ```
//
// - **Actively cancel the current turn (text frame)**:
//
// ```json
//
// { "header": { "action": "cancel-task" }, "payload": {} }
//
// ```
//
// ---
//
// ## 4. Downstream response protocol (server to client)
//
// The server pushes **UTF-8 JSON event frames*	- and **binary TTS audio frames**. After each `tts / sentence-synthesis` event, the immediately following WebSocket **binary frame*	- contains the audio bytes for that sentence (decode and play according to `tts.format` and `tts.sampleRate`).
//
// ### 4.1 Event field descriptions
//
// | Field | Type | Occurrence | Description |
//
// | :--- | :--- | :--- | :--- |
//
// | header.event | string | Always | The event type: `task-started`, `result-generated`, `heartbeat`, `task-finished`, `task-failed`, or `task-canceled`. |
//
// | communication.requestId | string | When a valid request ID is known | The same as the requestId in the `run-task` frame for the current turn. |
//
// | payload.stage | string | `task-started`, `task-failed`, or `task-canceled` | The current or terminated stage: `request`, `asr`, `agent`, or `tts`. |
//
// | payload.status | string | `task-canceled` | Fixed to `"CANCELED"`. |
//
// | payload.retryable | boolean | `task-failed` | Specifies whether you can retry by creating a new connection. Even if this is `true`, you must reconnect and re-sign the request. Resuming the original task is not supported. |
//
// | payload.output.stage | string | `result-generated` | The stage to which the output belongs: `asr`, `agent`, or `tts`. |
//
// | payload.output.type | string | `agent` or `tts` | For `agent`: `response` (complete response, recommended) or `progress` (progress status bar). For `tts`: `sentence-begin`, `sentence-synthesis`, or `sentence-end`. |
//
// | payload.output.text | string | Final `asr` transcript or `agent` compatible final text | The final speech recognition text or the complete response text. |
//
// | payload.output.delta | string | `agent` compatible incremental text | The incremental text fragment of the response. Do not concatenate this repeatedly if you have already consumed `type=response`. |
//
// | payload.output.response | object | `agent` (`type=response`) | The business response object with the same structure as the Chat API (including data.messages). |
//
// | payload.output.sentence | object | `tts` | The sentence information: `index` (sentence sequence number). Includes the `text` of the sentence during `sentence-begin`. |
//
// | error | object | `task-failed` | The error details, including `code`, `message`, and `requestId`. |
//
// ### 4.2 Typical downstream event examples
//
// ```json
//
// // 1. Task accepted (start uploading binary audio after receiving this)
//
// {"header":{"event":"task-started"},"communication":{"requestId":"voice-001"},"payload":{"stage":"asr"}}
//
// // 2. Final ASR recognition result
//
// {"header":{"event":"result-generated"},"communication":{"requestId":"voice-001"},"payload":{"output":{"stage":"asr","text":"How is the weather in Hangzhou today?","final":true}}}
//
// // 3. Agent response (recommended to consume type=response)
//
// {"header":{"event":"result-generated"},"communication":{"requestId":"voice-001"},"payload":{"output":{"stage":"agent","type":"response","event":"message","response":{"communication":{"requestId":"voice-001","sessionId":"session-001","appId":"your-app","responseId":1},"data":{"messages":[{"mimeType":"multi_load/iframe","status":"processing","content":"It is cloudy in Hangzhou today, with a temperature of 18°C."}]}}}}}
//
// // 4. TTS sentence start -> synthesis header (followed immediately by a binary audio frame) -> sentence end
//
// {"header":{"event":"result-generated"},"communication":{"requestId":"voice-001"},"payload":{"output":{"stage":"tts","type":"sentence-begin","sentence":{"index":0,"text":"It is cloudy in Hangzhou today, with a temperature of 18°C."}}}}
//
// {"header":{"event":"result-generated"},"communication":{"requestId":"voice-001"},"payload":{"output":{"stage":"tts","type":"sentence-synthesis","sentence":{"index":0}}}}
//
// // [Followed immediately by a WebSocket binary audio data frame]
//
// {"header":{"event":"result-generated"},"communication":{"requestId":"voice-001"},"payload":{"output":{"stage":"tts","type":"sentence-end","sentence":{"index":0}}}}
//
// // 5. Entire turn completed (the server then closes the connection)
//
// {"header":{"event":"task-finished"},"communication":{"requestId":"voice-001"},"payload":{}}
//
// // 6. Entire turn failed
//
// {"header":{"event":"task-failed"},"communication":{"requestId":"voice-001"},"payload":{"stage":"asr","retryable":false},"error":{"code":"INVALID_REQUEST_ERROR","message":"No valid speech recognized","requestId":"voice-001"}}
//
// ```
//
// ---
//
// ## 5. Error codes and connection constraints.
//
// ### 5.1 Common error codes (`task-failed`)
//
// | error.code | Common cause | Solution |
//
// | :--- | :--- | :--- |
//
// | `AUTHENTICATION_ERROR` | Authentication failed | Verify your Alibaba Cloud AccessKey ID/AccessKey secret or STS credentials and signature, then reconnect. |
//
// | `INVALID_REQUEST_ERROR` | Incorrect parameters or frame sequence, audio exceeds limits or times out, no valid speech recognized, or content moderation rejected | Check the input parameters and audio data based on payload.stage and error.message. |
//
// | `PERMISSION_ERROR` | Service not activated, plan not upgraded to support voice, or no application permissions | Check the entitlement status in OpenService and ManageAgentEntitlements. |
//
// | `QUOTA_EXCEED_ERROR` | Concurrency, rate, or quota exceeded | Reduce the concurrency rate and check your quota. |
//
// | `SERVER_ERROR` | ASR, agent, or TTS processing exception | Record the requestId and payload.stage, and decide whether to reconnect and retry based on retryable. |
//
// > If the handshake phase does not return `101` (such as `401`, `403`, `429`, or `5xx`), check the error code and `x-acs-request-id` in the HTTP response.
//
// ### 5.2 Default timeout and quota values
//
// | Constraint | Default rule |
//
// | :--- | :--- |
//
// | Waiting for `run-task` after handshake, waiting for the first audio frame after `task-started`, interval between audio frames, and time from the last frame to `finish-audio` | 10 seconds for each |
//
// | Upstream audio frame size and rate | Maximum 64 KiB per frame and up to 50 frames per second |
//
// | Cumulative upstream audio size per turn | Default maximum of 2.4 MB (also subject to an estimated byte limit of approximately 75 seconds) |
//
// | Maximum connection keep-alive time | Default 300 seconds |
//
// | Idle heartbeat | Sends a `heartbeat` text frame approximately every 10 seconds (no reply required). Native WebSocket Ping is sent approximately every 20 seconds (the client library automatically replies with Pong). |
//
// @param request - StreamVoiceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StreamVoiceResponse
func (client *Client) StreamVoiceWithOptions(request *StreamVoiceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *StreamVoiceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:               dara.String("StreamVoice"),
		Version:              dara.String("2026-12-19"),
		Protocol:             dara.String("wss"),
		Pathname:             dara.String("/v1/api/voice"),
		Method:               dara.String("GET"),
		AuthType:             dara.String("AK"),
		Style:                dara.String("ROA"),
		ReqBodyType:          dara.String("json"),
		BodyType:             dara.String("json"),
		WebsocketSubProtocol: dara.String("general"),
	}
	res := &StreamVoiceResponse{}
	callApiTmp, err := client.CallApi(params, req, runtime)
	if err != nil {
		_err = err
		return _result, _err
	}
	tmp := dara.ToMap(callApiTmp)
	if !dara.IsNil(tmp["webSocketClient"]) {
		res.WebSocketClient = websocketutils.CreateWebSocketClient(tmp["webSocketClient"])
	}

	_result = res
	return _result, _err
}

// Summary:
//
// Uploads voice audio over WebSocket and receives recognized text, agent responses, and synthesized audio, supporting image and text auxiliary input, recognition context, and multi-turn conversations.
//
// Description:
//
// > **Read before you begin**
//
// > 1. This API is based on the **WebSocket*	- protocol (`wss://qwenb2bchat.cn-zhangjiakou.aliyuncs.com/v1/api/voice`). Use a WebSocket client that supports custom handshake request headers on the server side for integration. OpenAPI online debugging, standard HTTP SDKs, and native browser WebSocket cannot complete the handshake.
//
// > 2. Before using this API for the first time, invoke OpenService to activate the service, and use ManageAgentEntitlements to confirm that a plan supporting real-time voice (`FLAGSHIP` or `PROFESSIONAL` with `effective=true`) is activated.
//
// > 3. Each WebSocket connection processes only **one turn*	- of interactive voice response. For the next turn, you must re-establish the connection and re-sign the request. Reuse communication.sessionId to continue multi-turn conversations.
//
// ## 1. Basic API information
//
// | Item | Description |
//
// | :--- | :--- |
//
// | Connection endpoint | `wss://qwenb2bchat.cn-zhangjiakou.aliyuncs.com/v1/api/voice` |
//
// | Protocol and method | `GET /v1/api/voice` (HTTP Upgrade to WebSocket, returns `101 Switching Protocols` upon successful handshake) |
//
// | API name and version | StreamVoice / `2026-12-19` |
//
// | RAM action | `qwenb2bchat:StreamVoice` |
//
// | Upstream frame types | UTF-8 JSON text control frames (`run-task` / `finish-audio` / `cancel-task`) and binary audio frames |
//
// | Downstream frame types | UTF-8 JSON event frames (VoiceEvent) and binary TTS synthesized audio frames |
//
// | Capability boundaries | Sequentially completes final ASR recognition, agent responses, cards, and progress messages, and sentence-by-sentence TTS synthesis. Does not support partial ASR results, full-duplex interruption, multi-turn conversations over a single connection, or resumable transmission after disconnection. |
//
// ---
//
// ## 2. Handshake request headers and authentication
//
// The handshake phase uses the Alibaba Cloud OpenAPI **ACS3-HMAC-SHA256*	- signature (business gateway signature is not required). The HTTP body is an empty byte string.
//
// | Header | Type | Required | Description |
//
// | :--- | :--- | :---: | :--- |
//
// | Authorization | string | Yes | Alibaba Cloud POP ACS3 signature (`ACS3-HMAC-SHA256 Credential=...,SignedHeaders=...,Signature=...`). |
//
// | x-acs-action | string | Yes | Set to StreamVoice. |
//
// | x-acs-version | string | Yes | Set to `2026-12-19`. |
//
// | x-acs-date | string | Yes | UTC ISO 8601 time, accurate to seconds, such as `2026-12-19T08:00:00Z`. |
//
// | x-acs-signature-nonce | string | Yes | A unique random string for each handshake (UUID or random hexadecimal string). |
//
// | x-acs-content-sha256 | string | Yes | SHA-256 digest of an empty body: `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`. |
//
// | x-acs-security-token | string | No | Required when using STS temporary credentials. Must be included in the signature. |
//
// ---
//
// ## 3. Upstream frame protocol (client to server)
//
// The standard upstream sequence for one turn of interaction is: **1. Send a `run-task` text frame -> 2. Continuously send binary audio frames after receiving `task-started` -> 3. Send a `finish-audio` text frame*	- (send `cancel-task` if you need to cancel midway).
//
// ### 3.1 `run-task`: Start a task
//
// Send within **10 seconds*	- after a successful handshake. Each connection allows only one such frame.
//
// | Field | Type | Required | Default value | Description |
//
// | :--- | :--- | :---: | :---: | :--- |
//
// | header.action | string | Yes | - | Set to `"run-task"`. |
//
// | communication.appId | string | Yes | - | The ID of the authorization business application (1 to 128 characters). |
//
// | communication.sessionId | string | Yes | - | The session ID (`[A-Za-z0-9._-]{1,128}`). Reuse this ID for multi-turn conversations. |
//
// | communication.requestId | string | Yes | - | The business request ID for the current turn (`[A-Za-z0-9._-]{1,128}`). The `gw-ingress-` prefix is not allowed. |
//
// | communication.historyOwner | string | Yes | - | The session information host: `CLIENT` or `GATEWAY`. **The Qwen service stores session information only when the Settings is `GATEWAY`. Otherwise, it does not store session information**. This value cannot be switched within the same session. |
//
// | communication.userId | string | No | anonymity | The user ID within the application (up to 256 characters). |
//
// | params | object | No | `{}` | The business parameters passed through to the agent (for example, pass `"deepthink": "true"` if deep thinking is enabled). Do not pass `directAgent` for interactive voice response. |
//
// | data.messages | array | No | `[]` | The additional image and text `user` messages for the current turn (limited to 1 message, supports content blocks such as `text` and `image_url`, and supports URLs or Base64 data URLs). Do not include historical messages here. |
//
// | payload.taskGroup | string | Yes | - | Set to `"audio"`. |
//
// | payload.task | string | Yes | - | Set to `"voice"`. |
//
// | payload.parameters.asr.format | string | Yes | - | The format of the input binary audio: `pcm`, `wav`, or `opus`. |
//
// | payload.parameters.asr.sampleRate | integer | Yes | - | The sampling rate of the input audio in Hz, such as `16000` or `8000`. This must match the actual audio. |
//
// | payload.parameters.asr.languageHints | string[] | No | `[]` | The language hints (up to 4 items), such as `["zh"]`. |
//
// | payload.parameters.tts.voice | string | No | Default voice of the service | The identity of the active voice. |
//
// | payload.parameters.tts.format | string | No | `"mp3"` | The format of the output synthesized audio: `mp3` or `pcm`. |
//
// | payload.parameters.tts.sampleRate | integer | No | `22050` | The output sampling rate in Hz: `8000`, `16000`, `22050`, `24000`, `44100`, or `48000`. |
//
// | payload.parameters.tts.volume | integer | No | `50` | The volume (`0` to `100`). |
//
// | payload.parameters.tts.rate | number | No | `1.0` | The speech rate multiplier (`0.5` to `2.0`). |
//
// | payload.input.context | array | No | `[]` | The ASR recognition context hints (such as names and Glossary). These are not used as agent history. |
//
// | payload.input.history | array | No | `[]` | Can be passed only when `historyOwner=CLIENT`. Include the complete previous `user`/`assistant` question-and-answer pairs (excluding the current turn). Omit this field in `GATEWAY` pattern. |
//
// **Minimum request example (`run-task`)**:
//
// ```json
//
// {
//
//	"header": { "action": "run-task" },
//
//	"communication": {
//
//	  "appId": "your-app",
//
//	  "sessionId": "session-001",
//
//	  "requestId": "voice-001",
//
//	  "historyOwner": "GATEWAY"
//
//	},
//
//	"payload": {
//
//	  "taskGroup": "audio",
//
//	  "task": "voice",
//
//	  "parameters": {
//
//	    "asr": { "format": "pcm", "sampleRate": 16000 },
//
//	    "tts": { "format": "mp3", "sampleRate": 22050 }
//
//	  }
//
//	}
//
// }
//
// ```
//
// ### 3.2 Upload audio frames and end/cancel control frames
//
// - **Audio upload (WebSocket binary frame)**: After receiving `task-started` from the server, continuously send raw audio byte streams in chunks of approximately 100 ms (about 3,200 bytes for 16 kHz 16-bit mono PCM). Each frame must not exceed 64 KiB, and the rate must not exceed 50 frames per second.
//
// - **End audio input (text frame)**: Send this after all audio is sent. Note: Do not close the connection after sending this frame. Continue to read downstream recognition, responses, and synthesized audio.
//
// ```json
//
// { "header": { "action": "finish-audio" }, "payload": {} }
//
// ```
//
// - **Actively cancel the current turn (text frame)**:
//
// ```json
//
// { "header": { "action": "cancel-task" }, "payload": {} }
//
// ```
//
// ---
//
// ## 4. Downstream response protocol (server to client)
//
// The server pushes **UTF-8 JSON event frames*	- and **binary TTS audio frames**. After each `tts / sentence-synthesis` event, the immediately following WebSocket **binary frame*	- contains the audio bytes for that sentence (decode and play according to `tts.format` and `tts.sampleRate`).
//
// ### 4.1 Event field descriptions
//
// | Field | Type | Occurrence | Description |
//
// | :--- | :--- | :--- | :--- |
//
// | header.event | string | Always | The event type: `task-started`, `result-generated`, `heartbeat`, `task-finished`, `task-failed`, or `task-canceled`. |
//
// | communication.requestId | string | When a valid request ID is known | The same as the requestId in the `run-task` frame for the current turn. |
//
// | payload.stage | string | `task-started`, `task-failed`, or `task-canceled` | The current or terminated stage: `request`, `asr`, `agent`, or `tts`. |
//
// | payload.status | string | `task-canceled` | Fixed to `"CANCELED"`. |
//
// | payload.retryable | boolean | `task-failed` | Specifies whether you can retry by creating a new connection. Even if this is `true`, you must reconnect and re-sign the request. Resuming the original task is not supported. |
//
// | payload.output.stage | string | `result-generated` | The stage to which the output belongs: `asr`, `agent`, or `tts`. |
//
// | payload.output.type | string | `agent` or `tts` | For `agent`: `response` (complete response, recommended) or `progress` (progress status bar). For `tts`: `sentence-begin`, `sentence-synthesis`, or `sentence-end`. |
//
// | payload.output.text | string | Final `asr` transcript or `agent` compatible final text | The final speech recognition text or the complete response text. |
//
// | payload.output.delta | string | `agent` compatible incremental text | The incremental text fragment of the response. Do not concatenate this repeatedly if you have already consumed `type=response`. |
//
// | payload.output.response | object | `agent` (`type=response`) | The business response object with the same structure as the Chat API (including data.messages). |
//
// | payload.output.sentence | object | `tts` | The sentence information: `index` (sentence sequence number). Includes the `text` of the sentence during `sentence-begin`. |
//
// | error | object | `task-failed` | The error details, including `code`, `message`, and `requestId`. |
//
// ### 4.2 Typical downstream event examples
//
// ```json
//
// // 1. Task accepted (start uploading binary audio after receiving this)
//
// {"header":{"event":"task-started"},"communication":{"requestId":"voice-001"},"payload":{"stage":"asr"}}
//
// // 2. Final ASR recognition result
//
// {"header":{"event":"result-generated"},"communication":{"requestId":"voice-001"},"payload":{"output":{"stage":"asr","text":"How is the weather in Hangzhou today?","final":true}}}
//
// // 3. Agent response (recommended to consume type=response)
//
// {"header":{"event":"result-generated"},"communication":{"requestId":"voice-001"},"payload":{"output":{"stage":"agent","type":"response","event":"message","response":{"communication":{"requestId":"voice-001","sessionId":"session-001","appId":"your-app","responseId":1},"data":{"messages":[{"mimeType":"multi_load/iframe","status":"processing","content":"It is cloudy in Hangzhou today, with a temperature of 18°C."}]}}}}}
//
// // 4. TTS sentence start -> synthesis header (followed immediately by a binary audio frame) -> sentence end
//
// {"header":{"event":"result-generated"},"communication":{"requestId":"voice-001"},"payload":{"output":{"stage":"tts","type":"sentence-begin","sentence":{"index":0,"text":"It is cloudy in Hangzhou today, with a temperature of 18°C."}}}}
//
// {"header":{"event":"result-generated"},"communication":{"requestId":"voice-001"},"payload":{"output":{"stage":"tts","type":"sentence-synthesis","sentence":{"index":0}}}}
//
// // [Followed immediately by a WebSocket binary audio data frame]
//
// {"header":{"event":"result-generated"},"communication":{"requestId":"voice-001"},"payload":{"output":{"stage":"tts","type":"sentence-end","sentence":{"index":0}}}}
//
// // 5. Entire turn completed (the server then closes the connection)
//
// {"header":{"event":"task-finished"},"communication":{"requestId":"voice-001"},"payload":{}}
//
// // 6. Entire turn failed
//
// {"header":{"event":"task-failed"},"communication":{"requestId":"voice-001"},"payload":{"stage":"asr","retryable":false},"error":{"code":"INVALID_REQUEST_ERROR","message":"No valid speech recognized","requestId":"voice-001"}}
//
// ```
//
// ---
//
// ## 5. Error codes and connection constraints.
//
// ### 5.1 Common error codes (`task-failed`)
//
// | error.code | Common cause | Solution |
//
// | :--- | :--- | :--- |
//
// | `AUTHENTICATION_ERROR` | Authentication failed | Verify your Alibaba Cloud AccessKey ID/AccessKey secret or STS credentials and signature, then reconnect. |
//
// | `INVALID_REQUEST_ERROR` | Incorrect parameters or frame sequence, audio exceeds limits or times out, no valid speech recognized, or content moderation rejected | Check the input parameters and audio data based on payload.stage and error.message. |
//
// | `PERMISSION_ERROR` | Service not activated, plan not upgraded to support voice, or no application permissions | Check the entitlement status in OpenService and ManageAgentEntitlements. |
//
// | `QUOTA_EXCEED_ERROR` | Concurrency, rate, or quota exceeded | Reduce the concurrency rate and check your quota. |
//
// | `SERVER_ERROR` | ASR, agent, or TTS processing exception | Record the requestId and payload.stage, and decide whether to reconnect and retry based on retryable. |
//
// > If the handshake phase does not return `101` (such as `401`, `403`, `429`, or `5xx`), check the error code and `x-acs-request-id` in the HTTP response.
//
// ### 5.2 Default timeout and quota values
//
// | Constraint | Default rule |
//
// | :--- | :--- |
//
// | Waiting for `run-task` after handshake, waiting for the first audio frame after `task-started`, interval between audio frames, and time from the last frame to `finish-audio` | 10 seconds for each |
//
// | Upstream audio frame size and rate | Maximum 64 KiB per frame and up to 50 frames per second |
//
// | Cumulative upstream audio size per turn | Default maximum of 2.4 MB (also subject to an estimated byte limit of approximately 75 seconds) |
//
// | Maximum connection keep-alive time | Default 300 seconds |
//
// | Idle heartbeat | Sends a `heartbeat` text frame approximately every 10 seconds (no reply required). Native WebSocket Ping is sent approximately every 20 seconds (the client library automatically replies with Pong). |
//
// @param request - StreamVoiceRequest
//
// @return StreamVoiceResponse
func (client *Client) StreamVoice(request *StreamVoiceRequest) (_result *StreamVoiceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &StreamVoiceResponse{}
	_body, _err := client.StreamVoiceWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

func (client *Client) chatWithSSE_opYieldFunc(_yield chan *ChatResponse, _yieldErr chan error, request *ChatRequest, headers map[string]*string, runtime *dara.RuntimeOptions) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err := request.Validate()
		if _err != nil {
			_yieldErr <- _err
			return
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Communication) {
		body["communication"] = request.Communication
	}

	if !dara.IsNil(request.Data) {
		body["data"] = request.Data
	}

	if !dara.IsNil(request.Params) {
		body["params"] = request.Params
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("Chat"),
		Version:     dara.String("2026-12-19"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v1/api/chat"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	sseResp := make(chan *openapi.SSEResponse, 1)
	go client.CallSSEApi(params, req, runtime, sseResp, _yieldErr)
	for resp := range sseResp {
		if !dara.IsNil(resp.Event) && !dara.IsNil(resp.Event.Data) {
			data := dara.ToMap(dara.ParseJSON(dara.StringValue(resp.Event.Data)))
			_err := dara.ConvertChan(map[string]interface{}{
				"statusCode": dara.IntValue(resp.StatusCode),
				"headers":    resp.Headers,
				"id":         dara.StringValue(resp.Event.Id),
				"event":      dara.StringValue(resp.Event.Event),
				"body":       data,
			}, _yield)
			if _err != nil {
				_yieldErr <- _err
				return
			}
		}

	}
}
