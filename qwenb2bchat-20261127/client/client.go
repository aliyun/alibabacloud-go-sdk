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
// Sends text or multimodal messages for web-enabled conversations, supporting deep thinking, session history management, and full JSON or Server-Sent Events (SSE) streaming responses. Available agents and media capabilities depend on your activated services.
//
// @param request - ChatRequest
//
// @param headers - ChatHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ChatResponse
func (client *Client) ChatWithSSE(request *ChatRequest, headers *ChatHeaders, runtime *dara.RuntimeOptions, _yield chan *ChatResponse, _yieldErr chan error) {
	defer close(_yield)
	client.chatWithSSE_opYieldFunc(_yield, _yieldErr, request, headers, runtime)
	return
}

// Summary:
//
// Sends text or multimodal messages for web-enabled conversations, supporting deep thinking, session history management, and full JSON or Server-Sent Events (SSE) streaming responses. Available agents and media capabilities depend on your activated services.
//
// @param request - ChatRequest
//
// @param headers - ChatHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ChatResponse
func (client *Client) ChatWithOptions(request *ChatRequest, headers *ChatHeaders, runtime *dara.RuntimeOptions) (_result *ChatResponse, _err error) {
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

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Accept) {
		realHeaders["Accept"] = dara.String(dara.ToString(dara.StringValue(headers.Accept)))
	}

	if !dara.IsNil(headers.XDashScopeSSE) {
		realHeaders["X-DashScope-SSE"] = dara.String(dara.ToString(dara.StringValue(headers.XDashScopeSSE)))
	}

	if !dara.IsNil(headers.XGWAccess) {
		realHeaders["X-GW-Access"] = dara.String(dara.ToString(dara.StringValue(headers.XGWAccess)))
	}

	if !dara.IsNil(headers.XGWNonce) {
		realHeaders["X-GW-Nonce"] = dara.String(dara.ToString(dara.StringValue(headers.XGWNonce)))
	}

	if !dara.IsNil(headers.XGWProtocol) {
		realHeaders["X-GW-Protocol"] = dara.String(dara.ToString(dara.StringValue(headers.XGWProtocol)))
	}

	if !dara.IsNil(headers.XGWSignature) {
		realHeaders["X-GW-Signature"] = dara.String(dara.ToString(dara.StringValue(headers.XGWSignature)))
	}

	if !dara.IsNil(headers.XGWTimestamp) {
		realHeaders["X-GW-Timestamp"] = dara.String(dara.ToString(dara.StringValue(headers.XGWTimestamp)))
	}

	if !dara.IsNil(headers.XRequestId) {
		realHeaders["X-Request-Id"] = dara.String(dara.ToString(dara.StringValue(headers.XRequestId)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("Chat"),
		Version:     dara.String("2026-11-27"),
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
// Sends text or multimodal messages for web-enabled conversations, supporting deep thinking, session history management, and full JSON or Server-Sent Events (SSE) streaming responses. Available agents and media capabilities depend on your activated services.
//
// @param request - ChatRequest
//
// @return ChatResponse
func (client *Client) Chat(request *ChatRequest) (_result *ChatResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &ChatHeaders{}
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
// Queries, upgrades, or downgrades the edition entitlements for the network-connected agent.
//
// Description:
//
// # Query and manage network-connected agent entitlements
//
// Customers who have activated the service through self-service can query their current entitlements or adjust the edition. Zhenyuan uses Alibaba Cloud OpenAPI for authentication. Customers also sign requests with the tenant AccessKey ID and AccessKey secret issued by OpenService. The management console identifies the tenant based on the tenant AccessKey ID.
//
// | Item | Content |
//
// | --- | --- |
//
// | API | `QwenB2BChat.ManageAgentEntitlements` |
//
// | Request | `POST /v1/api/agent/entitlements`, HTTPS, JSON body, no query parameters |
//
// | Zhenyuan permission | `qwenb2bchat:ManageAgentEntitlements` |
//
// ## Request parameters
//
// | Field | Type | Required | Default value | Description |
//
// | --- | --- | --- | --- | --- |
//
// | `action` | string | Yes | None | `QUERY` to query, `UPGRADE` to upgrade, or `DOWNGRADE` to downgrade. |
//
// | `edition` | string | Required for upgrade or downgrade | None | The target edition. The order is Basic Edition (`BASIC`), Flagship Edition (`FLAGSHIP`), and Professional Edition (`PROFESSIONAL`). You can specify any edition that matches the upgrade or downgrade direction. |
//
// | `operationId` | string | Required for upgrade or downgrade | None | A string of 1 to 64 characters, including letters, digits, and `._-`. Use the same value for retries of the same operation. |
//
// Set the `Content-Type: application/json` request header. Set `X-GW-Access` to the tenant AccessKey ID, `X-GW-Timestamp` to the current UNIX timestamp in milliseconds, `X-GW-Nonce` to a random string for the current request, and `X-GW-Signature` to the signature. Use the tenant AccessKey secret to calculate the HMAC-SHA256 signature for the UTF-8 bytes of the following content, and format the result in lowercase hexadecimal. Connect each segment with a line break. Do not add a line break after the last segment.
//
// ```text
//
// # POST
//
// /v1/api/agent/entitlements
//
// <SHA-256 lowercase hexadecimal digest of the raw bytes of the request body>
//
// <X-GW-Timestamp>
//
// <X-GW-Nonce>
//
// ```
//
// ## Examples
//
// Query: `{"action":"QUERY"}`. If the Basic Edition is active, the response is `{"status":"ACTIVE","edition":"BASIC","effective":true}`.
//
// Upgrade: `{"action":"UPGRADE","edition":"PROFESSIONAL","operationId":"upgrade-001"}`. Downgrade: `{"action":"DOWNGRADE","edition":"BASIC","operationId":"downgrade-001"}`. Upgrades and downgrades require an active SP instance. If the direction conflicts with the current edition, an HTTP 409 `CONFLICT` error is returned.
//
// ## Response fields
//
// | Field | Type | Description |
//
// | --- | --- | --- |
//
// | `status` | string | The current entitlement status, such as `OPENING`, `ACTIVE`, `INACTIVE`, or `CLOSED`. |
//
// | `edition` | string | The current entitlement edition. The value is `NONE` if no edition is granted or the entitlement is disabled. |
//
// | `effective` | boolean | Indicates whether the current entitlement is available. |
//
// | `error` | object | The error object, which includes `code`, `message`, and `requestId` when an error occurs. |
//
// @param request - ManageAgentEntitlementsRequest
//
// @param headers - ManageAgentEntitlementsHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ManageAgentEntitlementsResponse
func (client *Client) ManageAgentEntitlementsWithOptions(request *ManageAgentEntitlementsRequest, headers *ManageAgentEntitlementsHeaders, runtime *dara.RuntimeOptions) (_result *ManageAgentEntitlementsResponse, _err error) {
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

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.XGWAccess) {
		realHeaders["X-GW-Access"] = dara.String(dara.ToString(dara.StringValue(headers.XGWAccess)))
	}

	if !dara.IsNil(headers.XGWNonce) {
		realHeaders["X-GW-Nonce"] = dara.String(dara.ToString(dara.StringValue(headers.XGWNonce)))
	}

	if !dara.IsNil(headers.XGWSignature) {
		realHeaders["X-GW-Signature"] = dara.String(dara.ToString(dara.StringValue(headers.XGWSignature)))
	}

	if !dara.IsNil(headers.XGWTimestamp) {
		realHeaders["X-GW-Timestamp"] = dara.String(dara.ToString(dara.StringValue(headers.XGWTimestamp)))
	}

	if !dara.IsNil(headers.XRequestId) {
		realHeaders["X-Request-Id"] = dara.String(dara.ToString(dara.StringValue(headers.XRequestId)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ManageAgentEntitlements"),
		Version:     dara.String("2026-11-27"),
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
// Queries, upgrades, or downgrades the edition entitlements for the network-connected agent.
//
// Description:
//
// # Query and manage network-connected agent entitlements
//
// Customers who have activated the service through self-service can query their current entitlements or adjust the edition. Zhenyuan uses Alibaba Cloud OpenAPI for authentication. Customers also sign requests with the tenant AccessKey ID and AccessKey secret issued by OpenService. The management console identifies the tenant based on the tenant AccessKey ID.
//
// | Item | Content |
//
// | --- | --- |
//
// | API | `QwenB2BChat.ManageAgentEntitlements` |
//
// | Request | `POST /v1/api/agent/entitlements`, HTTPS, JSON body, no query parameters |
//
// | Zhenyuan permission | `qwenb2bchat:ManageAgentEntitlements` |
//
// ## Request parameters
//
// | Field | Type | Required | Default value | Description |
//
// | --- | --- | --- | --- | --- |
//
// | `action` | string | Yes | None | `QUERY` to query, `UPGRADE` to upgrade, or `DOWNGRADE` to downgrade. |
//
// | `edition` | string | Required for upgrade or downgrade | None | The target edition. The order is Basic Edition (`BASIC`), Flagship Edition (`FLAGSHIP`), and Professional Edition (`PROFESSIONAL`). You can specify any edition that matches the upgrade or downgrade direction. |
//
// | `operationId` | string | Required for upgrade or downgrade | None | A string of 1 to 64 characters, including letters, digits, and `._-`. Use the same value for retries of the same operation. |
//
// Set the `Content-Type: application/json` request header. Set `X-GW-Access` to the tenant AccessKey ID, `X-GW-Timestamp` to the current UNIX timestamp in milliseconds, `X-GW-Nonce` to a random string for the current request, and `X-GW-Signature` to the signature. Use the tenant AccessKey secret to calculate the HMAC-SHA256 signature for the UTF-8 bytes of the following content, and format the result in lowercase hexadecimal. Connect each segment with a line break. Do not add a line break after the last segment.
//
// ```text
//
// # POST
//
// /v1/api/agent/entitlements
//
// <SHA-256 lowercase hexadecimal digest of the raw bytes of the request body>
//
// <X-GW-Timestamp>
//
// <X-GW-Nonce>
//
// ```
//
// ## Examples
//
// Query: `{"action":"QUERY"}`. If the Basic Edition is active, the response is `{"status":"ACTIVE","edition":"BASIC","effective":true}`.
//
// Upgrade: `{"action":"UPGRADE","edition":"PROFESSIONAL","operationId":"upgrade-001"}`. Downgrade: `{"action":"DOWNGRADE","edition":"BASIC","operationId":"downgrade-001"}`. Upgrades and downgrades require an active SP instance. If the direction conflicts with the current edition, an HTTP 409 `CONFLICT` error is returned.
//
// ## Response fields
//
// | Field | Type | Description |
//
// | --- | --- | --- |
//
// | `status` | string | The current entitlement status, such as `OPENING`, `ACTIVE`, `INACTIVE`, or `CLOSED`. |
//
// | `edition` | string | The current entitlement edition. The value is `NONE` if no edition is granted or the entitlement is disabled. |
//
// | `effective` | boolean | Indicates whether the current entitlement is available. |
//
// | `error` | object | The error object, which includes `code`, `message`, and `requestId` when an error occurs. |
//
// @param request - ManageAgentEntitlementsRequest
//
// @return ManageAgentEntitlementsResponse
func (client *Client) ManageAgentEntitlements(request *ManageAgentEntitlementsRequest) (_result *ManageAgentEntitlementsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &ManageAgentEntitlementsHeaders{}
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
// Validates the Internet-enabled agent activation API, or applies for initial activation for the current Alibaba Cloud account.
//
// @param request - OpenServiceRequest
//
// @param headers - OpenServiceHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return OpenServiceResponse
func (client *Client) OpenServiceWithOptions(request *OpenServiceRequest, headers *OpenServiceHeaders, runtime *dara.RuntimeOptions) (_result *OpenServiceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.OpenBenefits) {
		body["openBenefits"] = request.OpenBenefits
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.XGWAccess) {
		realHeaders["X-GW-Access"] = dara.String(dara.ToString(dara.StringValue(headers.XGWAccess)))
	}

	if !dara.IsNil(headers.XGWNonce) {
		realHeaders["X-GW-Nonce"] = dara.String(dara.ToString(dara.StringValue(headers.XGWNonce)))
	}

	if !dara.IsNil(headers.XGWSignature) {
		realHeaders["X-GW-Signature"] = dara.String(dara.ToString(dara.StringValue(headers.XGWSignature)))
	}

	if !dara.IsNil(headers.XGWTimestamp) {
		realHeaders["X-GW-Timestamp"] = dara.String(dara.ToString(dara.StringValue(headers.XGWTimestamp)))
	}

	if !dara.IsNil(headers.XRequestId) {
		realHeaders["X-Request-Id"] = dara.String(dara.ToString(dara.StringValue(headers.XRequestId)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("OpenService"),
		Version:     dara.String("2026-11-27"),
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
// Validates the Internet-enabled agent activation API, or applies for initial activation for the current Alibaba Cloud account.
//
// @param request - OpenServiceRequest
//
// @return OpenServiceResponse
func (client *Client) OpenService(request *OpenServiceRequest) (_result *OpenServiceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &OpenServiceHeaders{}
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
// Streams voice audio over a WebSocket connection to receive recognized text, agent responses, and synthesized audio. Supports auxiliary image and text input, recognition context, and session history. The operation description covers the complete handshake, control frames, audio frames, response events, and error handling protocols.
//
// @param request - StreamVoiceRequest
//
// @param headers - StreamVoiceHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StreamVoiceResponse
func (client *Client) StreamVoiceWithOptions(request *StreamVoiceRequest, headers *StreamVoiceHeaders, runtime *dara.RuntimeOptions) (_result *StreamVoiceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.XGWAccess) {
		realHeaders["X-GW-Access"] = dara.String(dara.ToString(dara.StringValue(headers.XGWAccess)))
	}

	if !dara.IsNil(headers.XGWNonce) {
		realHeaders["X-GW-Nonce"] = dara.String(dara.ToString(dara.StringValue(headers.XGWNonce)))
	}

	if !dara.IsNil(headers.XGWProtocol) {
		realHeaders["X-GW-Protocol"] = dara.String(dara.ToString(dara.StringValue(headers.XGWProtocol)))
	}

	if !dara.IsNil(headers.XGWSignature) {
		realHeaders["X-GW-Signature"] = dara.String(dara.ToString(dara.StringValue(headers.XGWSignature)))
	}

	if !dara.IsNil(headers.XGWTimestamp) {
		realHeaders["X-GW-Timestamp"] = dara.String(dara.ToString(dara.StringValue(headers.XGWTimestamp)))
	}

	if !dara.IsNil(headers.XRequestId) {
		realHeaders["X-Request-Id"] = dara.String(dara.ToString(dara.StringValue(headers.XRequestId)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:               dara.String("StreamVoice"),
		Version:              dara.String("2026-11-27"),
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
// Streams voice audio over a WebSocket connection to receive recognized text, agent responses, and synthesized audio. Supports auxiliary image and text input, recognition context, and session history. The operation description covers the complete handshake, control frames, audio frames, response events, and error handling protocols.
//
// @param request - StreamVoiceRequest
//
// @return StreamVoiceResponse
func (client *Client) StreamVoice(request *StreamVoiceRequest) (_result *StreamVoiceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &StreamVoiceHeaders{}
	_result = &StreamVoiceResponse{}
	_body, _err := client.StreamVoiceWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

func (client *Client) chatWithSSE_opYieldFunc(_yield chan *ChatResponse, _yieldErr chan error, request *ChatRequest, headers *ChatHeaders, runtime *dara.RuntimeOptions) {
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

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Accept) {
		realHeaders["Accept"] = dara.String(dara.ToString(dara.StringValue(headers.Accept)))
	}

	if !dara.IsNil(headers.XDashScopeSSE) {
		realHeaders["X-DashScope-SSE"] = dara.String(dara.ToString(dara.StringValue(headers.XDashScopeSSE)))
	}

	if !dara.IsNil(headers.XGWAccess) {
		realHeaders["X-GW-Access"] = dara.String(dara.ToString(dara.StringValue(headers.XGWAccess)))
	}

	if !dara.IsNil(headers.XGWNonce) {
		realHeaders["X-GW-Nonce"] = dara.String(dara.ToString(dara.StringValue(headers.XGWNonce)))
	}

	if !dara.IsNil(headers.XGWProtocol) {
		realHeaders["X-GW-Protocol"] = dara.String(dara.ToString(dara.StringValue(headers.XGWProtocol)))
	}

	if !dara.IsNil(headers.XGWSignature) {
		realHeaders["X-GW-Signature"] = dara.String(dara.ToString(dara.StringValue(headers.XGWSignature)))
	}

	if !dara.IsNil(headers.XGWTimestamp) {
		realHeaders["X-GW-Timestamp"] = dara.String(dara.ToString(dara.StringValue(headers.XGWTimestamp)))
	}

	if !dara.IsNil(headers.XRequestId) {
		realHeaders["X-Request-Id"] = dara.String(dara.ToString(dara.StringValue(headers.XRequestId)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("Chat"),
		Version:     dara.String("2026-11-27"),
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
