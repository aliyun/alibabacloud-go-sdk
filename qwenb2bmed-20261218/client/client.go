// This file is auto-generated, don't edit it. Thanks.
package client

import (
	gatewayclient "github.com/alibabacloud-go/alibabacloud-gateway-pop/client"
	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	openapiutil "github.com/alibabacloud-go/darabonba-openapi/v2/utils"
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
	client.ProductId = dara.String("QwenB2BMed")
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
	client.Endpoint, _err = client.GetEndpoint(dara.String("qwenb2bmed"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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
// Sends a query to the Qwen medical agent and retrieves the response.
//
// Description:
//
// ## Request description
//
// - This operation is designed for the Qwen health agent and supports medical and health Q&A and physical examination report interpretation. It uses Alibaba Cloud OpenAPI for authentication, and both requests and responses are in JSON format.
//
// - Before calling this operation, activate the Qwen health service through `QwenB2BMed / OpenService`.
//
// ## Key parameter guidelines
//
// - **Direct access to the medical agent**: `params.directAgent` is required. Valid values: `med_qa` for medical Q&A, and `medical_report` for physical examination report interpretation (supports image and PDF input) for accounts with authorization.
//
// - **Streaming and deep thinking**: Set `params.responseStreaming` to `true` to enable Server-Sent Events (SSE) streaming responses (which end with a `complete` or `error` event). Use `params.deepthink` to control deep thinking.
//
// - **Session and identity**: Specify the business application ID in `communication.appId`. `communication.historyOwner` supports `CLIENT` or `GATEWAY`. The Qwen service stores historical session information only when it is set to `GATEWAY`. Ensure the `communication.requestId` is unique for each request to facilitate troubleshooting.
//
// @param request - MedicalAgentChatRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return MedicalAgentChatResponse
func (client *Client) MedicalAgentChatWithSSE(request *MedicalAgentChatRequest, headers map[string]*string, runtime *dara.RuntimeOptions, _yield chan *MedicalAgentChatResponse, _yieldErr chan error) {
	defer close(_yield)
	client.medicalAgentChatWithSSE_opYieldFunc(_yield, _yieldErr, request, headers, runtime)
	return
}

// Summary:
//
// Sends a query to the Qwen medical agent and retrieves the response.
//
// Description:
//
// ## Request description
//
// - This operation is designed for the Qwen health agent and supports medical and health Q&A and physical examination report interpretation. It uses Alibaba Cloud OpenAPI for authentication, and both requests and responses are in JSON format.
//
// - Before calling this operation, activate the Qwen health service through `QwenB2BMed / OpenService`.
//
// ## Key parameter guidelines
//
// - **Direct access to the medical agent**: `params.directAgent` is required. Valid values: `med_qa` for medical Q&A, and `medical_report` for physical examination report interpretation (supports image and PDF input) for accounts with authorization.
//
// - **Streaming and deep thinking**: Set `params.responseStreaming` to `true` to enable Server-Sent Events (SSE) streaming responses (which end with a `complete` or `error` event). Use `params.deepthink` to control deep thinking.
//
// - **Session and identity**: Specify the business application ID in `communication.appId`. `communication.historyOwner` supports `CLIENT` or `GATEWAY`. The Qwen service stores historical session information only when it is set to `GATEWAY`. Ensure the `communication.requestId` is unique for each request to facilitate troubleshooting.
//
// @param request - MedicalAgentChatRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return MedicalAgentChatResponse
func (client *Client) MedicalAgentChatWithOptions(request *MedicalAgentChatRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *MedicalAgentChatResponse, _err error) {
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
		Action:      dara.String("MedicalAgentChat"),
		Version:     dara.String("2026-12-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v1/api/medicalQa"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &MedicalAgentChatResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sends a query to the Qwen medical agent and retrieves the response.
//
// Description:
//
// ## Request description
//
// - This operation is designed for the Qwen health agent and supports medical and health Q&A and physical examination report interpretation. It uses Alibaba Cloud OpenAPI for authentication, and both requests and responses are in JSON format.
//
// - Before calling this operation, activate the Qwen health service through `QwenB2BMed / OpenService`.
//
// ## Key parameter guidelines
//
// - **Direct access to the medical agent**: `params.directAgent` is required. Valid values: `med_qa` for medical Q&A, and `medical_report` for physical examination report interpretation (supports image and PDF input) for accounts with authorization.
//
// - **Streaming and deep thinking**: Set `params.responseStreaming` to `true` to enable Server-Sent Events (SSE) streaming responses (which end with a `complete` or `error` event). Use `params.deepthink` to control deep thinking.
//
// - **Session and identity**: Specify the business application ID in `communication.appId`. `communication.historyOwner` supports `CLIENT` or `GATEWAY`. The Qwen service stores historical session information only when it is set to `GATEWAY`. Ensure the `communication.requestId` is unique for each request to facilitate troubleshooting.
//
// @param request - MedicalAgentChatRequest
//
// @return MedicalAgentChatResponse
func (client *Client) MedicalAgentChat(request *MedicalAgentChatRequest) (_result *MedicalAgentChatResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &MedicalAgentChatResponse{}
	_body, _err := client.MedicalAgentChatWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs inference by using a specified medical model.
//
// Description:
//
// ## Request description
//
// - This operation directly invokes the Qwen Health medical large language model for text or image-text inference. It uses Alibaba Cloud OpenAPI authentication. Both requests and responses use the JSON format.
//
// - Before you call this operation, you must activate the Qwen Health service by using `QwenB2BMed / OpenService`.
//
// ## Key parameter guidelines
//
// - **Model selection**: `params.modelName` is required. Specify an authorized exact model name, such as `med_qwen4-vl-125` or `qwen3-vl-32-fec7xzpvec`. The field must strictly use lower camel case.
//
// - **Streaming and multimodality**: Set `params.responseStreaming` to `true` to enable Server-Sent Events (SSE) streaming responses, which end with a `complete` or `error` event. `data.messages[].content` supports plain text or image-text content blocks, such as HTTPS URLs or Base64-encoded images.
//
// - **Session and identity**: Specify the business application ID in `communication.appId`. `communication.historyOwner` supports `CLIENT` or `GATEWAY`. The Qwen service stores historical session information only when this parameter is set to `GATEWAY`. We recommend that you ensure the `communication.requestId` of each request is unique to facilitate troubleshooting.
//
// @param request - MedicalModelInferenceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return MedicalModelInferenceResponse
func (client *Client) MedicalModelInferenceWithSSE(request *MedicalModelInferenceRequest, headers map[string]*string, runtime *dara.RuntimeOptions, _yield chan *MedicalModelInferenceResponse, _yieldErr chan error) {
	defer close(_yield)
	client.medicalModelInferenceWithSSE_opYieldFunc(_yield, _yieldErr, request, headers, runtime)
	return
}

// Summary:
//
// Performs inference by using a specified medical model.
//
// Description:
//
// ## Request description
//
// - This operation directly invokes the Qwen Health medical large language model for text or image-text inference. It uses Alibaba Cloud OpenAPI authentication. Both requests and responses use the JSON format.
//
// - Before you call this operation, you must activate the Qwen Health service by using `QwenB2BMed / OpenService`.
//
// ## Key parameter guidelines
//
// - **Model selection**: `params.modelName` is required. Specify an authorized exact model name, such as `med_qwen4-vl-125` or `qwen3-vl-32-fec7xzpvec`. The field must strictly use lower camel case.
//
// - **Streaming and multimodality**: Set `params.responseStreaming` to `true` to enable Server-Sent Events (SSE) streaming responses, which end with a `complete` or `error` event. `data.messages[].content` supports plain text or image-text content blocks, such as HTTPS URLs or Base64-encoded images.
//
// - **Session and identity**: Specify the business application ID in `communication.appId`. `communication.historyOwner` supports `CLIENT` or `GATEWAY`. The Qwen service stores historical session information only when this parameter is set to `GATEWAY`. We recommend that you ensure the `communication.requestId` of each request is unique to facilitate troubleshooting.
//
// @param request - MedicalModelInferenceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return MedicalModelInferenceResponse
func (client *Client) MedicalModelInferenceWithOptions(request *MedicalModelInferenceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *MedicalModelInferenceResponse, _err error) {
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
		Action:      dara.String("MedicalModelInference"),
		Version:     dara.String("2026-12-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v1/api/directModel"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &MedicalModelInferenceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs inference by using a specified medical model.
//
// Description:
//
// ## Request description
//
// - This operation directly invokes the Qwen Health medical large language model for text or image-text inference. It uses Alibaba Cloud OpenAPI authentication. Both requests and responses use the JSON format.
//
// - Before you call this operation, you must activate the Qwen Health service by using `QwenB2BMed / OpenService`.
//
// ## Key parameter guidelines
//
// - **Model selection**: `params.modelName` is required. Specify an authorized exact model name, such as `med_qwen4-vl-125` or `qwen3-vl-32-fec7xzpvec`. The field must strictly use lower camel case.
//
// - **Streaming and multimodality**: Set `params.responseStreaming` to `true` to enable Server-Sent Events (SSE) streaming responses, which end with a `complete` or `error` event. `data.messages[].content` supports plain text or image-text content blocks, such as HTTPS URLs or Base64-encoded images.
//
// - **Session and identity**: Specify the business application ID in `communication.appId`. `communication.historyOwner` supports `CLIENT` or `GATEWAY`. The Qwen service stores historical session information only when this parameter is set to `GATEWAY`. We recommend that you ensure the `communication.requestId` of each request is unique to facilitate troubleshooting.
//
// @param request - MedicalModelInferenceRequest
//
// @return MedicalModelInferenceResponse
func (client *Client) MedicalModelInference(request *MedicalModelInferenceRequest) (_result *MedicalModelInferenceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &MedicalModelInferenceResponse{}
	_body, _err := client.MedicalModelInferenceWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits an activation request for the Qwen Health service for the current Alibaba Cloud account.
//
// Description:
//
// ## Usage notes
//
// - This operation submits an activation request for the Qwen Health service for the current Alibaba Cloud account.
//
// - Only Alibaba Cloud OpenAPI authentication (`qwenb2bmed:OpenService`) is required. This operation can be called by an Alibaba Cloud account or a RAM user (**STS temporary roles are not supported**). No additional business credentials are required.
//
// - Send an HTTPS POST request with an empty body (or only an empty JSON object `{}`). No business parameters are required. **Calling this operation submits the activation request**.
//
// - A return value of `OPENING` indicates that the request is accepted. `ACTIVE` or `ALREADY_OPENED` indicates that the service is activated.
//
// ## Common business errors
//
// - `400 INVALID_REQUEST`: Keep the request body empty or set it to `{}`. Do not pass extra fields.
//
// - `403 NANTIANMEN_ACCOUNT_UNVERIFIED`: Use an Alibaba Cloud account or an authorized RAM user. Do not use an STS temporary role.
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
		Version:     dara.String("2026-12-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v1/api/medical/openService"),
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
// Submits an activation request for the Qwen Health service for the current Alibaba Cloud account.
//
// Description:
//
// ## Usage notes
//
// - This operation submits an activation request for the Qwen Health service for the current Alibaba Cloud account.
//
// - Only Alibaba Cloud OpenAPI authentication (`qwenb2bmed:OpenService`) is required. This operation can be called by an Alibaba Cloud account or a RAM user (**STS temporary roles are not supported**). No additional business credentials are required.
//
// - Send an HTTPS POST request with an empty body (or only an empty JSON object `{}`). No business parameters are required. **Calling this operation submits the activation request**.
//
// - A return value of `OPENING` indicates that the request is accepted. `ACTIVE` or `ALREADY_OPENED` indicates that the service is activated.
//
// ## Common business errors
//
// - `400 INVALID_REQUEST`: Keep the request body empty or set it to `{}`. Do not pass extra fields.
//
// - `403 NANTIANMEN_ACCOUNT_UNVERIFIED`: Use an Alibaba Cloud account or an authorized RAM user. Do not use an STS temporary role.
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

func (client *Client) medicalAgentChatWithSSE_opYieldFunc(_yield chan *MedicalAgentChatResponse, _yieldErr chan error, request *MedicalAgentChatRequest, headers map[string]*string, runtime *dara.RuntimeOptions) {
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
		Action:      dara.String("MedicalAgentChat"),
		Version:     dara.String("2026-12-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v1/api/medicalQa"),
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

func (client *Client) medicalModelInferenceWithSSE_opYieldFunc(_yield chan *MedicalModelInferenceResponse, _yieldErr chan error, request *MedicalModelInferenceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) {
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
		Action:      dara.String("MedicalModelInference"),
		Version:     dara.String("2026-12-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v1/api/directModel"),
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
