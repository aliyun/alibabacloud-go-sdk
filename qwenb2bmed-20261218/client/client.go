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
// 向千问医疗 Agent 提问并获取回答
//
// Description:
//
// ## 请求说明
//
// - 本接口面向千问健康 Agent，支持医疗健康问答及体检报告解读，使用阿里云 OpenAPI 鉴权，请求与响应均采用 JSON 格式。
//
// - 调用前需先通过 `QwenB2BMed / OpenService` 开通千问健康服务。
//
// ## 关键参数要点
//
// - **直达医疗 Agent**：`params.directAgent` 必填，支持 `med_qa`（医疗问答）以及已授权账号下的 `medical_report`（体检报告解读，支持图片/PDF 输入）。
//
// - **流式与深度思考**：`params.responseStreaming` 设为 `true` 可开启 SSE 流式返回（以 `complete` / `error` 事件结束）；`params.deepthink` 控制深度思考。
//
// - **会话与身份**：`communication.appId` 请填写业务应用标识，`communication.historyOwner` 支持 `CLIENT` 或 `GATEWAY`（仅当设置为 `GATEWAY` 时，千问服务才会存储历史会话信息，否则不存储）；建议保证单次请求的 `communication.requestId` 唯一，便于排查。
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
// 向千问医疗 Agent 提问并获取回答
//
// Description:
//
// ## 请求说明
//
// - 本接口面向千问健康 Agent，支持医疗健康问答及体检报告解读，使用阿里云 OpenAPI 鉴权，请求与响应均采用 JSON 格式。
//
// - 调用前需先通过 `QwenB2BMed / OpenService` 开通千问健康服务。
//
// ## 关键参数要点
//
// - **直达医疗 Agent**：`params.directAgent` 必填，支持 `med_qa`（医疗问答）以及已授权账号下的 `medical_report`（体检报告解读，支持图片/PDF 输入）。
//
// - **流式与深度思考**：`params.responseStreaming` 设为 `true` 可开启 SSE 流式返回（以 `complete` / `error` 事件结束）；`params.deepthink` 控制深度思考。
//
// - **会话与身份**：`communication.appId` 请填写业务应用标识，`communication.historyOwner` 支持 `CLIENT` 或 `GATEWAY`（仅当设置为 `GATEWAY` 时，千问服务才会存储历史会话信息，否则不存储）；建议保证单次请求的 `communication.requestId` 唯一，便于排查。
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
	if !dara.IsNil(request.AppId) {
		body["appId"] = request.AppId
	}

	if !dara.IsNil(request.AppScene) {
		body["appScene"] = request.AppScene
	}

	if !dara.IsNil(request.HistoryOwner) {
		body["historyOwner"] = request.HistoryOwner
	}

	if !dara.IsNil(request.RequestId) {
		body["requestId"] = request.RequestId
	}

	if !dara.IsNil(request.SessionId) {
		body["sessionId"] = request.SessionId
	}

	if !dara.IsNil(request.UserInfo) {
		body["userInfo"] = request.UserInfo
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
// 向千问医疗 Agent 提问并获取回答
//
// Description:
//
// ## 请求说明
//
// - 本接口面向千问健康 Agent，支持医疗健康问答及体检报告解读，使用阿里云 OpenAPI 鉴权，请求与响应均采用 JSON 格式。
//
// - 调用前需先通过 `QwenB2BMed / OpenService` 开通千问健康服务。
//
// ## 关键参数要点
//
// - **直达医疗 Agent**：`params.directAgent` 必填，支持 `med_qa`（医疗问答）以及已授权账号下的 `medical_report`（体检报告解读，支持图片/PDF 输入）。
//
// - **流式与深度思考**：`params.responseStreaming` 设为 `true` 可开启 SSE 流式返回（以 `complete` / `error` 事件结束）；`params.deepthink` 控制深度思考。
//
// - **会话与身份**：`communication.appId` 请填写业务应用标识，`communication.historyOwner` 支持 `CLIENT` 或 `GATEWAY`（仅当设置为 `GATEWAY` 时，千问服务才会存储历史会话信息，否则不存储）；建议保证单次请求的 `communication.requestId` 唯一，便于排查。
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
// 指定医疗模型进行推理
//
// Description:
//
// ## 请求说明
//
// - 本接口用于直接调用千问健康医疗大模型进行文本或图文推理，使用阿里云 OpenAPI 鉴权，请求与响应均采用 JSON 格式。
//
// - 调用前需先通过 `QwenB2BMed / OpenService` 开通千问健康服务。
//
// ## 关键参数要点
//
// - **模型选择**：`params.modelName` 必填，请传入已授权的精确模型名（例如 `med_qwen4-vl-125`、`qwen3-vl-32-fec7xzpvec`），字段需严格使用小驼峰命名。
//
// - **流式与多模态**：`params.responseStreaming` 设为 `true` 可开启 SSE 流式返回（以 `complete` / `error` 事件结束）；`data.messages[].content` 支持纯文本或图文内容块（HTTPS URL / Base64 图片）。
//
// - **会话与身份**：`communication.appId` 请填写业务应用标识，`communication.historyOwner` 支持 `CLIENT` 或 `GATEWAY`（仅当设置为 `GATEWAY` 时，千问服务才会存储历史会话信息，否则不存储）；建议保证单次请求的 `communication.requestId` 唯一，便于排查。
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
// 指定医疗模型进行推理
//
// Description:
//
// ## 请求说明
//
// - 本接口用于直接调用千问健康医疗大模型进行文本或图文推理，使用阿里云 OpenAPI 鉴权，请求与响应均采用 JSON 格式。
//
// - 调用前需先通过 `QwenB2BMed / OpenService` 开通千问健康服务。
//
// ## 关键参数要点
//
// - **模型选择**：`params.modelName` 必填，请传入已授权的精确模型名（例如 `med_qwen4-vl-125`、`qwen3-vl-32-fec7xzpvec`），字段需严格使用小驼峰命名。
//
// - **流式与多模态**：`params.responseStreaming` 设为 `true` 可开启 SSE 流式返回（以 `complete` / `error` 事件结束）；`data.messages[].content` 支持纯文本或图文内容块（HTTPS URL / Base64 图片）。
//
// - **会话与身份**：`communication.appId` 请填写业务应用标识，`communication.historyOwner` 支持 `CLIENT` 或 `GATEWAY`（仅当设置为 `GATEWAY` 时，千问服务才会存储历史会话信息，否则不存储）；建议保证单次请求的 `communication.requestId` 唯一，便于排查。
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
	if !dara.IsNil(request.AppId) {
		body["appId"] = request.AppId
	}

	if !dara.IsNil(request.AppScene) {
		body["appScene"] = request.AppScene
	}

	if !dara.IsNil(request.HistoryOwner) {
		body["historyOwner"] = request.HistoryOwner
	}

	if !dara.IsNil(request.RequestId) {
		body["requestId"] = request.RequestId
	}

	if !dara.IsNil(request.SessionId) {
		body["sessionId"] = request.SessionId
	}

	if !dara.IsNil(request.UserInfo) {
		body["userInfo"] = request.UserInfo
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
// 指定医疗模型进行推理
//
// Description:
//
// ## 请求说明
//
// - 本接口用于直接调用千问健康医疗大模型进行文本或图文推理，使用阿里云 OpenAPI 鉴权，请求与响应均采用 JSON 格式。
//
// - 调用前需先通过 `QwenB2BMed / OpenService` 开通千问健康服务。
//
// ## 关键参数要点
//
// - **模型选择**：`params.modelName` 必填，请传入已授权的精确模型名（例如 `med_qwen4-vl-125`、`qwen3-vl-32-fec7xzpvec`），字段需严格使用小驼峰命名。
//
// - **流式与多模态**：`params.responseStreaming` 设为 `true` 可开启 SSE 流式返回（以 `complete` / `error` 事件结束）；`data.messages[].content` 支持纯文本或图文内容块（HTTPS URL / Base64 图片）。
//
// - **会话与身份**：`communication.appId` 请填写业务应用标识，`communication.historyOwner` 支持 `CLIENT` 或 `GATEWAY`（仅当设置为 `GATEWAY` 时，千问服务才会存储历史会话信息，否则不存储）；建议保证单次请求的 `communication.requestId` 唯一，便于排查。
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
// 为当前阿里云主账号申请开通千问健康服务。
//
// Description:
//
// ## 使用说明
//
// - 本接口用于为当前阿里云主账号申请开通千问健康服务。
//
// - 仅需使用阿里云 OpenAPI 鉴权（`qwenb2bmed:OpenService`），支持阿里云主账号或 RAM 用户调用（**不支持 STS 临时角色**），无需额外业务凭据。
//
// - 发送空正文的 HTTPS POST 请求（或仅传空 JSON 对象 `{}`），无需传入业务参数；**调用即提交开通申请**。
//
// - 返回 `OPENING` 表示已受理，`ACTIVE` / `ALREADY_OPENED` 表示已开通。
//
// ## 常见业务错误
//
// - `400 INVALID_REQUEST`：请保持请求正文留空或 `{}`，勿传多余字段。
//
// - `403 NANTIANMEN_ACCOUNT_UNVERIFIED`：请使用主账号或获授权 RAM 用户，勿使用 STS 临时角色。
//
// - `409 NANTIANMEN_ACCOUNT_ALREADY_BOUND` / `NANTIANMEN_ORDER_OWNERSHIP_CONFLICT`：当前账号或订单存在归属冲突，请提供请求号联系支持。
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
// 为当前阿里云主账号申请开通千问健康服务。
//
// Description:
//
// ## 使用说明
//
// - 本接口用于为当前阿里云主账号申请开通千问健康服务。
//
// - 仅需使用阿里云 OpenAPI 鉴权（`qwenb2bmed:OpenService`），支持阿里云主账号或 RAM 用户调用（**不支持 STS 临时角色**），无需额外业务凭据。
//
// - 发送空正文的 HTTPS POST 请求（或仅传空 JSON 对象 `{}`），无需传入业务参数；**调用即提交开通申请**。
//
// - 返回 `OPENING` 表示已受理，`ACTIVE` / `ALREADY_OPENED` 表示已开通。
//
// ## 常见业务错误
//
// - `400 INVALID_REQUEST`：请保持请求正文留空或 `{}`，勿传多余字段。
//
// - `403 NANTIANMEN_ACCOUNT_UNVERIFIED`：请使用主账号或获授权 RAM 用户，勿使用 STS 临时角色。
//
// - `409 NANTIANMEN_ACCOUNT_ALREADY_BOUND` / `NANTIANMEN_ORDER_OWNERSHIP_CONFLICT`：当前账号或订单存在归属冲突，请提供请求号联系支持。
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
	if !dara.IsNil(request.AppId) {
		body["appId"] = request.AppId
	}

	if !dara.IsNil(request.AppScene) {
		body["appScene"] = request.AppScene
	}

	if !dara.IsNil(request.HistoryOwner) {
		body["historyOwner"] = request.HistoryOwner
	}

	if !dara.IsNil(request.RequestId) {
		body["requestId"] = request.RequestId
	}

	if !dara.IsNil(request.SessionId) {
		body["sessionId"] = request.SessionId
	}

	if !dara.IsNil(request.UserInfo) {
		body["userInfo"] = request.UserInfo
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
	if !dara.IsNil(request.AppId) {
		body["appId"] = request.AppId
	}

	if !dara.IsNil(request.AppScene) {
		body["appScene"] = request.AppScene
	}

	if !dara.IsNil(request.HistoryOwner) {
		body["historyOwner"] = request.HistoryOwner
	}

	if !dara.IsNil(request.RequestId) {
		body["requestId"] = request.RequestId
	}

	if !dara.IsNil(request.SessionId) {
		body["sessionId"] = request.SessionId
	}

	if !dara.IsNil(request.UserInfo) {
		body["userInfo"] = request.UserInfo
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
