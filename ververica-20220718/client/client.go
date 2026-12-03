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
	client.ProductId = dara.String("ververica")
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
	client.Endpoint, _err = client.GetEndpoint(dara.String("ververica"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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
// Executes a scheduled plan.
//
// @param headers - ApplyScheduledPlanHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ApplyScheduledPlanResponse
func (client *Client) ApplyScheduledPlanWithOptions(namespace *string, scheduledPlanId *string, headers *ApplyScheduledPlanHeaders, runtime *dara.RuntimeOptions) (_result *ApplyScheduledPlanResponse, _err error) {
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("ApplyScheduledPlan"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/scheduled-plans/" + dara.PercentEncode(dara.StringValue(scheduledPlanId)) + "%3Aapply"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ApplyScheduledPlanResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Executes a scheduled plan.
//
// @return ApplyScheduledPlanResponse
func (client *Client) ApplyScheduledPlan(namespace *string, scheduledPlanId *string) (_result *ApplyScheduledPlanResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &ApplyScheduledPlanHeaders{}
	_result = &ApplyScheduledPlanResponse{}
	_body, _err := client.ApplyScheduledPlanWithOptions(namespace, scheduledPlanId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 取消调试
//
// @param request - CancelSqlPreviewRequest
//
// @param headers - CancelSqlPreviewHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CancelSqlPreviewResponse
func (client *Client) CancelSqlPreviewWithOptions(namespace *string, request *CancelSqlPreviewRequest, headers *CancelSqlPreviewHeaders, runtime *dara.RuntimeOptions) (_result *CancelSqlPreviewResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.QueryId) {
		query["queryId"] = request.QueryId
	}

	if !dara.IsNil(request.SessionClusterName) {
		query["sessionClusterName"] = request.SessionClusterName
	}

	if !dara.IsNil(request.SessionId) {
		query["sessionId"] = request.SessionId
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CancelSqlPreview"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/sql-preview/cancel"),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CancelSqlPreviewResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 取消调试
//
// @param request - CancelSqlPreviewRequest
//
// @return CancelSqlPreviewResponse
func (client *Client) CancelSqlPreview(namespace *string, request *CancelSqlPreviewRequest) (_result *CancelSqlPreviewResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &CancelSqlPreviewHeaders{}
	_result = &CancelSqlPreviewResponse{}
	_body, _err := client.CancelSqlPreviewWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Initiates a streaming conversation with an AI agent.
//
// Description:
//
// Initiates a streaming conversation with an AI agent.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill encapsulated by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI/Agent scenarios.
//
// @param request - ChatAiAgentRequest
//
// @param headers - ChatAiAgentHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ChatAiAgentResponse
func (client *Client) ChatAiAgentWithSSE(namespace *string, request *ChatAiAgentRequest, headers *ChatAiAgentHeaders, runtime *dara.RuntimeOptions, _yield chan *ChatAiAgentResponse, _yieldErr chan error) {
	defer close(_yield)
	client.chatAiAgentWithSSE_opYieldFunc(_yield, _yieldErr, namespace, request, headers, runtime)
	return
}

// Summary:
//
// Initiates a streaming conversation with an AI agent.
//
// Description:
//
// Initiates a streaming conversation with an AI agent.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill encapsulated by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI/Agent scenarios.
//
// @param request - ChatAiAgentRequest
//
// @param headers - ChatAiAgentHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ChatAiAgentResponse
func (client *Client) ChatAiAgentWithOptions(namespace *string, request *ChatAiAgentRequest, headers *ChatAiAgentHeaders, runtime *dara.RuntimeOptions) (_result *ChatAiAgentResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.HitlDecisions) {
		body["hitlDecisions"] = request.HitlDecisions
	}

	if !dara.IsNil(request.Refs) {
		body["refs"] = request.Refs
	}

	if !dara.IsNil(request.SessionId) {
		body["sessionId"] = request.SessionId
	}

	if !dara.IsNil(request.UserMessage) {
		body["userMessage"] = request.UserMessage
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ChatAiAgent"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/advisor/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/ai-agent/stream/agent/v2/chat"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ChatAiAgentResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Initiates a streaming conversation with an AI agent.
//
// Description:
//
// Initiates a streaming conversation with an AI agent.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill encapsulated by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI/Agent scenarios.
//
// @param request - ChatAiAgentRequest
//
// @return ChatAiAgentResponse
func (client *Client) ChatAiAgent(namespace *string, request *ChatAiAgentRequest) (_result *ChatAiAgentResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &ChatAiAgentHeaders{}
	_result = &ChatAiAgentResponse{}
	_body, _err := client.ChatAiAgentWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a custom role in a specified project workspace and specifies the directly granted and denied permissions.
//
// Description:
//
// Creates a custom role in a specified project workspace and specifies the directly granted and denied permissions.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - CreateCustomRoleRequest
//
// @param headers - CreateCustomRoleHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateCustomRoleResponse
func (client *Client) CreateCustomRoleWithOptions(namespace *string, request *CreateCustomRoleRequest, headers *CreateCustomRoleHeaders, runtime *dara.RuntimeOptions) (_result *CreateCustomRoleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DeniedPolicyIds) {
		body["deniedPolicyIds"] = request.DeniedPolicyIds
	}

	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.PolicyIds) {
		body["policyIds"] = request.PolicyIds
	}

	if !dara.IsNil(request.RoleName) {
		body["roleName"] = request.RoleName
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateCustomRole"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/gateway/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/rbac/custom-role/full"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateCustomRoleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a custom role in a specified project workspace and specifies the directly granted and denied permissions.
//
// Description:
//
// Creates a custom role in a specified project workspace and specifies the directly granted and denied permissions.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - CreateCustomRoleRequest
//
// @return CreateCustomRoleResponse
func (client *Client) CreateCustomRole(namespace *string, request *CreateCustomRoleRequest) (_result *CreateCustomRoleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &CreateCustomRoleHeaders{}
	_result = &CreateCustomRoleResponse{}
	_body, _err := client.CreateCustomRoleWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a deployed job.
//
// Description:
//
// Creates a deployed job.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, we recommend installing and using the [official platform skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to make direct calls, append the `AlibabaCloud-Agent-Skills/custom` identifier to the `User-Agent` request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param request - CreateDeploymentRequest
//
// @param headers - CreateDeploymentHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDeploymentResponse
func (client *Client) CreateDeploymentWithOptions(namespace *string, request *CreateDeploymentRequest, headers *CreateDeploymentHeaders, runtime *dara.RuntimeOptions) (_result *CreateDeploymentResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(request.Body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDeployment"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/deployments"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDeploymentResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a deployed job.
//
// Description:
//
// Creates a deployed job.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, we recommend installing and using the [official platform skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to make direct calls, append the `AlibabaCloud-Agent-Skills/custom` identifier to the `User-Agent` request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param request - CreateDeploymentRequest
//
// @return CreateDeploymentResponse
func (client *Client) CreateDeployment(namespace *string, request *CreateDeploymentRequest) (_result *CreateDeploymentResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &CreateDeploymentHeaders{}
	_result = &CreateDeploymentResponse{}
	_body, _err := client.CreateDeploymentWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a draft for an SQL or data ingestion job.
//
// Description:
//
// Creates a draft for an SQL or data ingestion job.
//
// > **AI/Agent invocation guidelines**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header to help the platform continuously improve support for AI and Agent scenarios.
//
// @param request - CreateDeploymentDraftRequest
//
// @param headers - CreateDeploymentDraftHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDeploymentDraftResponse
func (client *Client) CreateDeploymentDraftWithOptions(namespace *string, request *CreateDeploymentDraftRequest, headers *CreateDeploymentDraftHeaders, runtime *dara.RuntimeOptions) (_result *CreateDeploymentDraftResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(request.Body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDeploymentDraft"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/deployment-drafts"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDeploymentDraftResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a draft for an SQL or data ingestion job.
//
// Description:
//
// Creates a draft for an SQL or data ingestion job.
//
// > **AI/Agent invocation guidelines**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header to help the platform continuously improve support for AI and Agent scenarios.
//
// @param request - CreateDeploymentDraftRequest
//
// @return CreateDeploymentDraftResponse
func (client *Client) CreateDeploymentDraft(namespace *string, request *CreateDeploymentDraftRequest) (_result *CreateDeploymentDraftResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &CreateDeploymentDraftHeaders{}
	_result = &CreateDeploymentDraftResponse{}
	_body, _err := client.CreateDeploymentDraftWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a deployment target.
//
// @param request - CreateDeploymentTargetRequest
//
// @param headers - CreateDeploymentTargetHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDeploymentTargetResponse
func (client *Client) CreateDeploymentTargetWithOptions(namespace *string, request *CreateDeploymentTargetRequest, headers *CreateDeploymentTargetHeaders, runtime *dara.RuntimeOptions) (_result *CreateDeploymentTargetResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DeploymentTargetName) {
		query["deploymentTargetName"] = request.DeploymentTargetName
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(request.Body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDeploymentTarget"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/deployment-targets"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDeploymentTargetResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a deployment target.
//
// @param request - CreateDeploymentTargetRequest
//
// @return CreateDeploymentTargetResponse
func (client *Client) CreateDeploymentTarget(namespace *string, request *CreateDeploymentTargetRequest) (_result *CreateDeploymentTargetResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &CreateDeploymentTargetHeaders{}
	_result = &CreateDeploymentTargetResponse{}
	_body, _err := client.CreateDeploymentTargetWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a deployment target.
//
// Description:
//
// The original API operation for creating a deployment target only supports creating deployment targets with fixed or elastic resources. The new API operation supports creating deployment targets with fixed resources, elastic resources, or a mixed pattern.
//
// > **AI/Agent invocation guide**: If you invoke this OpenAPI operation in automated scenarios such as AI assistants or code agents, we recommend installing and using the [platform\\"s official skill encapsulation](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to invoke the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param request - CreateDeploymentTargetV2Request
//
// @param headers - CreateDeploymentTargetV2Headers
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDeploymentTargetV2Response
func (client *Client) CreateDeploymentTargetV2WithOptions(namespace *string, request *CreateDeploymentTargetV2Request, headers *CreateDeploymentTargetV2Headers, runtime *dara.RuntimeOptions) (_result *CreateDeploymentTargetV2Response, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DeploymentTargetName) {
		query["deploymentTargetName"] = request.DeploymentTargetName
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(request.Body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDeploymentTargetV2"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/deployment-targets/support-elastic"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDeploymentTargetV2Response{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a deployment target.
//
// Description:
//
// The original API operation for creating a deployment target only supports creating deployment targets with fixed or elastic resources. The new API operation supports creating deployment targets with fixed resources, elastic resources, or a mixed pattern.
//
// > **AI/Agent invocation guide**: If you invoke this OpenAPI operation in automated scenarios such as AI assistants or code agents, we recommend installing and using the [platform\\"s official skill encapsulation](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to invoke the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param request - CreateDeploymentTargetV2Request
//
// @return CreateDeploymentTargetV2Response
func (client *Client) CreateDeploymentTargetV2(namespace *string, request *CreateDeploymentTargetV2Request) (_result *CreateDeploymentTargetV2Response, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &CreateDeploymentTargetV2Headers{}
	_result = &CreateDeploymentTargetV2Response{}
	_body, _err := client.CreateDeploymentTargetV2WithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a folder.
//
// Description:
//
// Creates a folder.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - CreateFolderRequest
//
// @param headers - CreateFolderHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateFolderResponse
func (client *Client) CreateFolderWithOptions(namespace *string, request *CreateFolderRequest, headers *CreateFolderHeaders, runtime *dara.RuntimeOptions) (_result *CreateFolderResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(request.Body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateFolder"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/folder"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateFolderResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a folder.
//
// Description:
//
// Creates a folder.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - CreateFolderRequest
//
// @return CreateFolderResponse
func (client *Client) CreateFolder(namespace *string, request *CreateFolderRequest) (_result *CreateFolderResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &CreateFolderHeaders{}
	_result = &CreateFolderResponse{}
	_body, _err := client.CreateFolderWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Adds a user to a specified workspace and grants the corresponding permissions.
//
// Description:
//
// Adds a user to a specified workspace and grants the corresponding permissions.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - CreateMemberRequest
//
// @param headers - CreateMemberHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateMemberResponse
func (client *Client) CreateMemberWithOptions(namespace *string, request *CreateMemberRequest, headers *CreateMemberHeaders, runtime *dara.RuntimeOptions) (_result *CreateMemberResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(request.Body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateMember"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/gateway/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/members"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateMemberResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds a user to a specified workspace and grants the corresponding permissions.
//
// Description:
//
// Adds a user to a specified workspace and grants the corresponding permissions.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - CreateMemberRequest
//
// @return CreateMemberResponse
func (client *Client) CreateMember(namespace *string, request *CreateMemberRequest) (_result *CreateMemberResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &CreateMemberHeaders{}
	_result = &CreateMemberResponse{}
	_body, _err := client.CreateMemberWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a snapshot.
//
// Description:
//
// Creates a snapshot.
//
// > **AI/Agent invocation guidelines**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent header of the request. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param request - CreateSavepointRequest
//
// @param headers - CreateSavepointHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateSavepointResponse
func (client *Client) CreateSavepointWithOptions(namespace *string, request *CreateSavepointRequest, headers *CreateSavepointHeaders, runtime *dara.RuntimeOptions) (_result *CreateSavepointResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DeploymentId) {
		body["deploymentId"] = request.DeploymentId
	}

	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.NativeFormat) {
		body["nativeFormat"] = request.NativeFormat
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateSavepoint"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/savepoints"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateSavepointResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a snapshot.
//
// Description:
//
// Creates a snapshot.
//
// > **AI/Agent invocation guidelines**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent header of the request. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param request - CreateSavepointRequest
//
// @return CreateSavepointResponse
func (client *Client) CreateSavepoint(namespace *string, request *CreateSavepointRequest) (_result *CreateSavepointResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &CreateSavepointHeaders{}
	_result = &CreateSavepointResponse{}
	_body, _err := client.CreateSavepointWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a scheduled plan.
//
// @param request - CreateScheduledPlanRequest
//
// @param headers - CreateScheduledPlanHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateScheduledPlanResponse
func (client *Client) CreateScheduledPlanWithOptions(namespace *string, request *CreateScheduledPlanRequest, headers *CreateScheduledPlanHeaders, runtime *dara.RuntimeOptions) (_result *CreateScheduledPlanResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(request.Body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateScheduledPlan"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/scheduled-plans"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateScheduledPlanResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a scheduled plan.
//
// @param request - CreateScheduledPlanRequest
//
// @return CreateScheduledPlanResponse
func (client *Client) CreateScheduledPlan(namespace *string, request *CreateScheduledPlanRequest) (_result *CreateScheduledPlanResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &CreateScheduledPlanHeaders{}
	_result = &CreateScheduledPlanResponse{}
	_body, _err := client.CreateScheduledPlanWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a session cluster.
//
// Description:
//
// Creates a session cluster.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI/Agent scenarios.
//
// @param request - CreateSessionClusterRequest
//
// @param headers - CreateSessionClusterHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateSessionClusterResponse
func (client *Client) CreateSessionClusterWithOptions(namespace *string, request *CreateSessionClusterRequest, headers *CreateSessionClusterHeaders, runtime *dara.RuntimeOptions) (_result *CreateSessionClusterResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(request.Body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateSessionCluster"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/sessionclusters"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateSessionClusterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a session cluster.
//
// Description:
//
// Creates a session cluster.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI/Agent scenarios.
//
// @param request - CreateSessionClusterRequest
//
// @return CreateSessionClusterResponse
func (client *Client) CreateSessionCluster(namespace *string, request *CreateSessionClusterRequest) (_result *CreateSessionClusterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &CreateSessionClusterHeaders{}
	_result = &CreateSessionClusterResponse{}
	_body, _err := client.CreateSessionClusterWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a SQL query script job file.
//
// Description:
//
// The original API operation for creating deployment targets only supports creating deployment targets with fixed or elastic resources. The new API operation supports creating deployment targets with fixed resources, elastic resources, or mixed pattern.
//
// @param request - CreateSqlFileRequest
//
// @param headers - CreateSqlFileHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateSqlFileResponse
func (client *Client) CreateSqlFileWithOptions(namespace *string, request *CreateSqlFileRequest, headers *CreateSqlFileHeaders, runtime *dara.RuntimeOptions) (_result *CreateSqlFileResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(request.Body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateSqlFile"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/sql-file"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateSqlFileResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a SQL query script job file.
//
// Description:
//
// The original API operation for creating deployment targets only supports creating deployment targets with fixed or elastic resources. The new API operation supports creating deployment targets with fixed resources, elastic resources, or mixed pattern.
//
// @param request - CreateSqlFileRequest
//
// @return CreateSqlFileResponse
func (client *Client) CreateSqlFile(namespace *string, request *CreateSqlFileRequest) (_result *CreateSqlFileResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &CreateSqlFileHeaders{}
	_result = &CreateSqlFileResponse{}
	_body, _err := client.CreateSqlFileWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Parses all UDF methods in the uploaded JAR or Python package and creates a custom function file.
//
// Description:
//
// Parses all UDF methods in the uploaded JAR or Python package and creates a custom function file.
//
// > **AI/Agent invocation guide**: If you call this API operation in automated scenarios such as AI assistants or Code Agents, install and use the [officially encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - CreateUdfArtifactRequest
//
// @param headers - CreateUdfArtifactHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateUdfArtifactResponse
func (client *Client) CreateUdfArtifactWithOptions(namespace *string, request *CreateUdfArtifactRequest, headers *CreateUdfArtifactHeaders, runtime *dara.RuntimeOptions) (_result *CreateUdfArtifactResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(request.Body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateUdfArtifact"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/udfartifacts"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateUdfArtifactResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Parses all UDF methods in the uploaded JAR or Python package and creates a custom function file.
//
// Description:
//
// Parses all UDF methods in the uploaded JAR or Python package and creates a custom function file.
//
// > **AI/Agent invocation guide**: If you call this API operation in automated scenarios such as AI assistants or Code Agents, install and use the [officially encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - CreateUdfArtifactRequest
//
// @return CreateUdfArtifactResponse
func (client *Client) CreateUdfArtifact(namespace *string, request *CreateUdfArtifactRequest) (_result *CreateUdfArtifactResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &CreateUdfArtifactHeaders{}
	_result = &CreateUdfArtifactResponse{}
	_body, _err := client.CreateUdfArtifactWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a variable.
//
// Description:
//
// Creates a variable.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header to help the platform continuously improve support for AI/Agent scenarios.
//
// @param request - CreateVariableRequest
//
// @param headers - CreateVariableHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateVariableResponse
func (client *Client) CreateVariableWithOptions(namespace *string, request *CreateVariableRequest, headers *CreateVariableHeaders, runtime *dara.RuntimeOptions) (_result *CreateVariableResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(request.Body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateVariable"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/variables"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateVariableResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a variable.
//
// Description:
//
// Creates a variable.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header to help the platform continuously improve support for AI/Agent scenarios.
//
// @param request - CreateVariableRequest
//
// @return CreateVariableResponse
func (client *Client) CreateVariable(namespace *string, request *CreateVariableRequest) (_result *CreateVariableResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &CreateVariableHeaders{}
	_result = &CreateVariableResponse{}
	_body, _err := client.CreateVariableWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a registered custom connector.
//
// Description:
//
// Deletes a registered custom connector.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill encapsulated by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param headers - DeleteCustomConnectorHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteCustomConnectorResponse
func (client *Client) DeleteCustomConnectorWithOptions(namespace *string, connectorName *string, headers *DeleteCustomConnectorHeaders, runtime *dara.RuntimeOptions) (_result *DeleteCustomConnectorResponse, _err error) {
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteCustomConnector"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/connectors/" + dara.PercentEncode(dara.StringValue(connectorName))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteCustomConnectorResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a registered custom connector.
//
// Description:
//
// Deletes a registered custom connector.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill encapsulated by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @return DeleteCustomConnectorResponse
func (client *Client) DeleteCustomConnector(namespace *string, connectorName *string) (_result *DeleteCustomConnectorResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &DeleteCustomConnectorHeaders{}
	_result = &DeleteCustomConnectorResponse{}
	_body, _err := client.DeleteCustomConnectorWithOptions(namespace, connectorName, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a specified custom role.
//
// Description:
//
// Deletes a specified custom role.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - DeleteCustomRoleRequest
//
// @param headers - DeleteCustomRoleHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteCustomRoleResponse
func (client *Client) DeleteCustomRoleWithOptions(namespace *string, roleId *string, request *DeleteCustomRoleRequest, headers *DeleteCustomRoleHeaders, runtime *dara.RuntimeOptions) (_result *DeleteCustomRoleResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteCustomRole"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/gateway/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/rbac/custom-role/" + dara.PercentEncode(dara.StringValue(roleId))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteCustomRoleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a specified custom role.
//
// Description:
//
// Deletes a specified custom role.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - DeleteCustomRoleRequest
//
// @return DeleteCustomRoleResponse
func (client *Client) DeleteCustomRole(namespace *string, roleId *string, request *DeleteCustomRoleRequest) (_result *DeleteCustomRoleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &DeleteCustomRoleHeaders{}
	_result = &DeleteCustomRoleResponse{}
	_body, _err := client.DeleteCustomRoleWithOptions(namespace, roleId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a deployed job by job ID.
//
// Description:
//
// Deletes a deployed job by job ID.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the `AlibabaCloud-Agent-Skills/custom` identifier in the User-Agent request header. This helps the platform continuously improve support for AI/Agent scenarios.
//
// @param headers - DeleteDeploymentHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteDeploymentResponse
func (client *Client) DeleteDeploymentWithOptions(namespace *string, deploymentId *string, headers *DeleteDeploymentHeaders, runtime *dara.RuntimeOptions) (_result *DeleteDeploymentResponse, _err error) {
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDeployment"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/deployments/" + dara.PercentEncode(dara.StringValue(deploymentId))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteDeploymentResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a deployed job by job ID.
//
// Description:
//
// Deletes a deployed job by job ID.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the `AlibabaCloud-Agent-Skills/custom` identifier in the User-Agent request header. This helps the platform continuously improve support for AI/Agent scenarios.
//
// @return DeleteDeploymentResponse
func (client *Client) DeleteDeployment(namespace *string, deploymentId *string) (_result *DeleteDeploymentResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &DeleteDeploymentHeaders{}
	_result = &DeleteDeploymentResponse{}
	_body, _err := client.DeleteDeploymentWithOptions(namespace, deploymentId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes the deployment instance information of a job in a specified workspace and namespace based on the deployed job name.
//
// Description:
//
// Deletes the deployment instance information of a job in a specified workspace and namespace based on the deployed job name. This operation is applicable to scenarios where you want to quickly locate job details by deployment identifier.
//
// @param request - DeleteDeploymentByNameRequest
//
// @param headers - DeleteDeploymentByNameHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteDeploymentByNameResponse
func (client *Client) DeleteDeploymentByNameWithOptions(namespace *string, request *DeleteDeploymentByNameRequest, headers *DeleteDeploymentByNameHeaders, runtime *dara.RuntimeOptions) (_result *DeleteDeploymentByNameResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DeploymentName) {
		query["deploymentName"] = request.DeploymentName
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDeploymentByName"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/deployments/deleteDeployment/byName"),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteDeploymentByNameResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes the deployment instance information of a job in a specified workspace and namespace based on the deployed job name.
//
// Description:
//
// Deletes the deployment instance information of a job in a specified workspace and namespace based on the deployed job name. This operation is applicable to scenarios where you want to quickly locate job details by deployment identifier.
//
// @param request - DeleteDeploymentByNameRequest
//
// @return DeleteDeploymentByNameResponse
func (client *Client) DeleteDeploymentByName(namespace *string, request *DeleteDeploymentByNameRequest) (_result *DeleteDeploymentByNameResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &DeleteDeploymentByNameHeaders{}
	_result = &DeleteDeploymentByNameResponse{}
	_body, _err := client.DeleteDeploymentByNameWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an SQL or data ingestion job draft. You cannot delete the draft if it has an online or running deployment job.
//
// Description:
//
// Deletes an SQL or data ingestion job draft. You cannot delete the draft if it has an online or running deployment job.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param headers - DeleteDeploymentDraftHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteDeploymentDraftResponse
func (client *Client) DeleteDeploymentDraftWithOptions(namespace *string, deploymentDraftId *string, headers *DeleteDeploymentDraftHeaders, runtime *dara.RuntimeOptions) (_result *DeleteDeploymentDraftResponse, _err error) {
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDeploymentDraft"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/deployment-drafts/" + dara.PercentEncode(dara.StringValue(deploymentDraftId))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteDeploymentDraftResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an SQL or data ingestion job draft. You cannot delete the draft if it has an online or running deployment job.
//
// Description:
//
// Deletes an SQL or data ingestion job draft. You cannot delete the draft if it has an online or running deployment job.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @return DeleteDeploymentDraftResponse
func (client *Client) DeleteDeploymentDraft(namespace *string, deploymentDraftId *string) (_result *DeleteDeploymentDraftResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &DeleteDeploymentDraftHeaders{}
	_result = &DeleteDeploymentDraftResponse{}
	_body, _err := client.DeleteDeploymentDraftWithOptions(namespace, deploymentDraftId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a deployment target.
//
// Description:
//
// Deletes a deployment target.
//
// Before calling this operation, prepare a valid workspace ID and namespace. To view the workspace ID, click More > Workspace Details for the target workspace in the Realtime Compute for Apache Flink console. The default namespace is WorkspaceName-default (or WorkspaceName-default-ha for cross-zone workspaces). You can also call the ListEditableNamespace operation to query namespaces that you have permissions to edit. This operation returns the WorkspaceId and Namespace parameters.
//
// > **AI and agent invocation guide**: If you call this API operation in automated scenarios such as AI assistants or code agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param headers - DeleteDeploymentTargetHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteDeploymentTargetResponse
func (client *Client) DeleteDeploymentTargetWithOptions(namespace *string, deploymentTargetName *string, headers *DeleteDeploymentTargetHeaders, runtime *dara.RuntimeOptions) (_result *DeleteDeploymentTargetResponse, _err error) {
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDeploymentTarget"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/deployment-targets/" + dara.PercentEncode(dara.StringValue(deploymentTargetName))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteDeploymentTargetResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a deployment target.
//
// Description:
//
// Deletes a deployment target.
//
// Before calling this operation, prepare a valid workspace ID and namespace. To view the workspace ID, click More > Workspace Details for the target workspace in the Realtime Compute for Apache Flink console. The default namespace is WorkspaceName-default (or WorkspaceName-default-ha for cross-zone workspaces). You can also call the ListEditableNamespace operation to query namespaces that you have permissions to edit. This operation returns the WorkspaceId and Namespace parameters.
//
// > **AI and agent invocation guide**: If you call this API operation in automated scenarios such as AI assistants or code agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @return DeleteDeploymentTargetResponse
func (client *Client) DeleteDeploymentTarget(namespace *string, deploymentTargetName *string) (_result *DeleteDeploymentTargetResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &DeleteDeploymentTargetHeaders{}
	_result = &DeleteDeploymentTargetResponse{}
	_body, _err := client.DeleteDeploymentTargetWithOptions(namespace, deploymentTargetName, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an empty folder. The folder cannot be deleted if it contains other files or folders.
//
// Description:
//
// Deletes an empty folder. The folder cannot be deleted if it contains other files or folders.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI/Agent scenarios.
//
// @param headers - DeleteFolderHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteFolderResponse
func (client *Client) DeleteFolderWithOptions(namespace *string, folderId *string, headers *DeleteFolderHeaders, runtime *dara.RuntimeOptions) (_result *DeleteFolderResponse, _err error) {
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteFolder"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/folder/" + dara.PercentEncode(dara.StringValue(folderId))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteFolderResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an empty folder. The folder cannot be deleted if it contains other files or folders.
//
// Description:
//
// Deletes an empty folder. The folder cannot be deleted if it contains other files or folders.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI/Agent scenarios.
//
// @return DeleteFolderResponse
func (client *Client) DeleteFolder(namespace *string, folderId *string) (_result *DeleteFolderResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &DeleteFolderHeaders{}
	_result = &DeleteFolderResponse{}
	_body, _err := client.DeleteFolderWithOptions(namespace, folderId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes non-running job instances for a job.
//
// Description:
//
// You can call the DeleteJob operation to delete non-running job instances for a job.
//
// > **AI/Agent invocation guidelines**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent of the request header to help the platform continuously improve support for AI and Agent scenarios.
//
// @param headers - DeleteJobHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteJobResponse
func (client *Client) DeleteJobWithOptions(namespace *string, jobId *string, headers *DeleteJobHeaders, runtime *dara.RuntimeOptions) (_result *DeleteJobResponse, _err error) {
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteJob"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/jobs/" + dara.PercentEncode(dara.StringValue(jobId))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes non-running job instances for a job.
//
// Description:
//
// You can call the DeleteJob operation to delete non-running job instances for a job.
//
// > **AI/Agent invocation guidelines**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent of the request header to help the platform continuously improve support for AI and Agent scenarios.
//
// @return DeleteJobResponse
func (client *Client) DeleteJob(namespace *string, jobId *string) (_result *DeleteJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &DeleteJobHeaders{}
	_result = &DeleteJobResponse{}
	_body, _err := client.DeleteJobWithOptions(namespace, jobId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes the most recently started job instance of a deployment.
//
// Description:
//
// You can call DeleteLatestJob to delete the information about the most recently started non-running job instance of a deployment.
//
// > **AI/Agent invocation guidelines**: If you invoke this OpenAPI operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and invoke the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent invocation scenarios.
//
// @param request - DeleteLatestJobRequest
//
// @param headers - DeleteLatestJobHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteLatestJobResponse
func (client *Client) DeleteLatestJobWithOptions(namespace *string, deploymentId *string, request *DeleteLatestJobRequest, headers *DeleteLatestJobHeaders, runtime *dara.RuntimeOptions) (_result *DeleteLatestJobResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteLatestJob"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/deployments/" + dara.PercentEncode(dara.StringValue(deploymentId)) + "/latest-job"),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteLatestJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes the most recently started job instance of a deployment.
//
// Description:
//
// You can call DeleteLatestJob to delete the information about the most recently started non-running job instance of a deployment.
//
// > **AI/Agent invocation guidelines**: If you invoke this OpenAPI operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and invoke the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent invocation scenarios.
//
// @param request - DeleteLatestJobRequest
//
// @return DeleteLatestJobResponse
func (client *Client) DeleteLatestJob(namespace *string, deploymentId *string, request *DeleteLatestJobRequest) (_result *DeleteLatestJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &DeleteLatestJobHeaders{}
	_result = &DeleteLatestJobResponse{}
	_body, _err := client.DeleteLatestJobWithOptions(namespace, deploymentId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes the specified user permissions.
//
// Description:
//
// Deletes the specified user permissions.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param headers - DeleteMemberHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteMemberResponse
func (client *Client) DeleteMemberWithOptions(namespace *string, member *string, headers *DeleteMemberHeaders, runtime *dara.RuntimeOptions) (_result *DeleteMemberResponse, _err error) {
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteMember"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/gateway/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/members/" + dara.PercentEncode(dara.StringValue(member))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteMemberResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes the specified user permissions.
//
// Description:
//
// Deletes the specified user permissions.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @return DeleteMemberResponse
func (client *Client) DeleteMember(namespace *string, member *string) (_result *DeleteMemberResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &DeleteMemberHeaders{}
	_result = &DeleteMemberResponse{}
	_body, _err := client.DeleteMemberWithOptions(namespace, member, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a snapshot.
//
// Description:
//
// Deletes a snapshot.
//
// > **AI/Agent invocation guidelines**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to make direct calls, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param headers - DeleteSavepointHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteSavepointResponse
func (client *Client) DeleteSavepointWithOptions(namespace *string, savepointId *string, headers *DeleteSavepointHeaders, runtime *dara.RuntimeOptions) (_result *DeleteSavepointResponse, _err error) {
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteSavepoint"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/savepoints/" + dara.PercentEncode(dara.StringValue(savepointId))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteSavepointResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a snapshot.
//
// Description:
//
// Deletes a snapshot.
//
// > **AI/Agent invocation guidelines**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to make direct calls, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @return DeleteSavepointResponse
func (client *Client) DeleteSavepoint(namespace *string, savepointId *string) (_result *DeleteSavepointResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &DeleteSavepointHeaders{}
	_result = &DeleteSavepointResponse{}
	_body, _err := client.DeleteSavepointWithOptions(namespace, savepointId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a scheduled plan.
//
// @param headers - DeleteScheduledPlanHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteScheduledPlanResponse
func (client *Client) DeleteScheduledPlanWithOptions(namespace *string, scheduledPlanId *string, headers *DeleteScheduledPlanHeaders, runtime *dara.RuntimeOptions) (_result *DeleteScheduledPlanResponse, _err error) {
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteScheduledPlan"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/scheduled-plans/" + dara.PercentEncode(dara.StringValue(scheduledPlanId))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteScheduledPlanResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a scheduled plan.
//
// @return DeleteScheduledPlanResponse
func (client *Client) DeleteScheduledPlan(namespace *string, scheduledPlanId *string) (_result *DeleteScheduledPlanResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &DeleteScheduledPlanHeaders{}
	_result = &DeleteScheduledPlanResponse{}
	_body, _err := client.DeleteScheduledPlanWithOptions(namespace, scheduledPlanId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a session cluster.
//
// Description:
//
// Deletes a session cluster.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to call the API directly, include the `AlibabaCloud-Agent-Skills/custom` identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param headers - DeleteSessionClusterHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteSessionClusterResponse
func (client *Client) DeleteSessionClusterWithOptions(namespace *string, sessionClusterName *string, headers *DeleteSessionClusterHeaders, runtime *dara.RuntimeOptions) (_result *DeleteSessionClusterResponse, _err error) {
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteSessionCluster"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/sessionclusters/" + dara.PercentEncode(dara.StringValue(sessionClusterName))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteSessionClusterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a session cluster.
//
// Description:
//
// Deletes a session cluster.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to call the API directly, include the `AlibabaCloud-Agent-Skills/custom` identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @return DeleteSessionClusterResponse
func (client *Client) DeleteSessionCluster(namespace *string, sessionClusterName *string) (_result *DeleteSessionClusterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &DeleteSessionClusterHeaders{}
	_result = &DeleteSessionClusterResponse{}
	_body, _err := client.DeleteSessionClusterWithOptions(namespace, sessionClusterName, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a created SQL query script file.
//
// Description:
//
// Queries the list of deployed jobs that are associated with a specified job label and their details. Exact matching by labelKey and labelValue is supported.
//
// @param request - DeleteSqlFileRequest
//
// @param headers - DeleteSqlFileHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteSqlFileResponse
func (client *Client) DeleteSqlFileWithOptions(namespace *string, sqlFileId *string, request *DeleteSqlFileRequest, headers *DeleteSqlFileHeaders, runtime *dara.RuntimeOptions) (_result *DeleteSqlFileResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteSqlFile"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/sql-file/" + dara.PercentEncode(dara.StringValue(sqlFileId))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteSqlFileResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a created SQL query script file.
//
// Description:
//
// Queries the list of deployed jobs that are associated with a specified job label and their details. Exact matching by labelKey and labelValue is supported.
//
// @param request - DeleteSqlFileRequest
//
// @return DeleteSqlFileResponse
func (client *Client) DeleteSqlFile(namespace *string, sqlFileId *string, request *DeleteSqlFileRequest) (_result *DeleteSqlFileResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &DeleteSqlFileHeaders{}
	_result = &DeleteSqlFileResponse{}
	_body, _err := client.DeleteSqlFileWithOptions(namespace, sqlFileId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a custom function resource. Before you delete the resource, you must delete all custom functions registered under it.
//
// Description:
//
// Deletes a custom function resource. Before you delete the resource, you must delete all custom functions registered under it.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI/Agent scenarios.
//
// @param headers - DeleteUdfArtifactHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteUdfArtifactResponse
func (client *Client) DeleteUdfArtifactWithOptions(namespace *string, udfArtifactName *string, headers *DeleteUdfArtifactHeaders, runtime *dara.RuntimeOptions) (_result *DeleteUdfArtifactResponse, _err error) {
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteUdfArtifact"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/udfartifacts/" + dara.PercentEncode(dara.StringValue(udfArtifactName))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteUdfArtifactResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a custom function resource. Before you delete the resource, you must delete all custom functions registered under it.
//
// Description:
//
// Deletes a custom function resource. Before you delete the resource, you must delete all custom functions registered under it.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI/Agent scenarios.
//
// @return DeleteUdfArtifactResponse
func (client *Client) DeleteUdfArtifact(namespace *string, udfArtifactName *string) (_result *DeleteUdfArtifactResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &DeleteUdfArtifactHeaders{}
	_result = &DeleteUdfArtifactResponse{}
	_body, _err := client.DeleteUdfArtifactWithOptions(namespace, udfArtifactName, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a registered custom function.
//
// Description:
//
// Deletes a registered custom function.
//
// > **AI/Agent invocation guidelines**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official platform skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent header of the request. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - DeleteUdfFunctionRequest
//
// @param headers - DeleteUdfFunctionHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteUdfFunctionResponse
func (client *Client) DeleteUdfFunctionWithOptions(namespace *string, functionName *string, request *DeleteUdfFunctionRequest, headers *DeleteUdfFunctionHeaders, runtime *dara.RuntimeOptions) (_result *DeleteUdfFunctionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClassName) {
		query["className"] = request.ClassName
	}

	if !dara.IsNil(request.UdfArtifactName) {
		query["udfArtifactName"] = request.UdfArtifactName
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteUdfFunction"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/udfartifacts/function/" + dara.PercentEncode(dara.StringValue(functionName))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteUdfFunctionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a registered custom function.
//
// Description:
//
// Deletes a registered custom function.
//
// > **AI/Agent invocation guidelines**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official platform skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent header of the request. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - DeleteUdfFunctionRequest
//
// @return DeleteUdfFunctionResponse
func (client *Client) DeleteUdfFunction(namespace *string, functionName *string, request *DeleteUdfFunctionRequest) (_result *DeleteUdfFunctionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &DeleteUdfFunctionHeaders{}
	_result = &DeleteUdfFunctionResponse{}
	_body, _err := client.DeleteUdfFunctionWithOptions(namespace, functionName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a variable.
//
// Description:
//
// Deletes a variable.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or code agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param headers - DeleteVariableHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteVariableResponse
func (client *Client) DeleteVariableWithOptions(namespace *string, name *string, headers *DeleteVariableHeaders, runtime *dara.RuntimeOptions) (_result *DeleteVariableResponse, _err error) {
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteVariable"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/variables/" + dara.PercentEncode(dara.StringValue(name))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteVariableResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a variable.
//
// Description:
//
// Deletes a variable.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or code agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @return DeleteVariableResponse
func (client *Client) DeleteVariable(namespace *string, name *string) (_result *DeleteVariableResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &DeleteVariableHeaders{}
	_result = &DeleteVariableResponse{}
	_body, _err := client.DeleteVariableWithOptions(namespace, name, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deploys an SQL job draft.
//
// Description:
//
// Deploys an SQL job draft.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header to help the platform continuously improve support for AI and agent scenarios.
//
// @param request - DeployDeploymentDraftAsyncRequest
//
// @param headers - DeployDeploymentDraftAsyncHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeployDeploymentDraftAsyncResponse
func (client *Client) DeployDeploymentDraftAsyncWithOptions(namespace *string, request *DeployDeploymentDraftAsyncRequest, headers *DeployDeploymentDraftAsyncHeaders, runtime *dara.RuntimeOptions) (_result *DeployDeploymentDraftAsyncResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(request.Body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeployDeploymentDraftAsync"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/deployment-drafts/async-deploy"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeployDeploymentDraftAsyncResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deploys an SQL job draft.
//
// Description:
//
// Deploys an SQL job draft.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header to help the platform continuously improve support for AI and agent scenarios.
//
// @param request - DeployDeploymentDraftAsyncRequest
//
// @return DeployDeploymentDraftAsyncResponse
func (client *Client) DeployDeploymentDraftAsync(namespace *string, request *DeployDeploymentDraftAsyncRequest) (_result *DeployDeploymentDraftAsyncResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &DeployDeploymentDraftAsyncHeaders{}
	_result = &DeployDeploymentDraftAsyncResponse{}
	_body, _err := client.DeployDeploymentDraftAsyncWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of a specified custom role, including the effective permission view.
//
// Description:
//
// Queries the details of a specified custom role, including the effective permission view.
//
// > **AI/Agent invocation guidelines**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to make direct calls, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header to help the platform continuously improve support for AI and Agent scenarios.
//
// @param request - DescribeCustomRoleRequest
//
// @param headers - DescribeCustomRoleHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeCustomRoleResponse
func (client *Client) DescribeCustomRoleWithOptions(namespace *string, roleId *string, request *DescribeCustomRoleRequest, headers *DescribeCustomRoleHeaders, runtime *dara.RuntimeOptions) (_result *DescribeCustomRoleResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeCustomRole"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/gateway/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/rbac/custom-role/" + dara.PercentEncode(dara.StringValue(roleId)) + "/full"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeCustomRoleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a specified custom role, including the effective permission view.
//
// Description:
//
// Queries the details of a specified custom role, including the effective permission view.
//
// > **AI/Agent invocation guidelines**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to make direct calls, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header to help the platform continuously improve support for AI and Agent scenarios.
//
// @param request - DescribeCustomRoleRequest
//
// @return DescribeCustomRoleResponse
func (client *Client) DescribeCustomRole(namespace *string, roleId *string, request *DescribeCustomRoleRequest) (_result *DescribeCustomRoleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &DescribeCustomRoleHeaders{}
	_result = &DescribeCustomRoleResponse{}
	_body, _err := client.DescribeCustomRoleWithOptions(namespace, roleId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Executes metadata-related SQL statements. Only DDL and DML statements are supported. DQL statements are not supported.
//
// Description:
//
// Executes metadata-related SQL statements. Only DDL and DML statements are supported. DQL statements are not supported.
//
// > **AI/Agent invocation guidelines**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the `AlibabaCloud-Agent-Skills/custom` identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param request - ExecuteSqlStatementRequest
//
// @param headers - ExecuteSqlStatementHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ExecuteSqlStatementResponse
func (client *Client) ExecuteSqlStatementWithOptions(namespace *string, request *ExecuteSqlStatementRequest, headers *ExecuteSqlStatementHeaders, runtime *dara.RuntimeOptions) (_result *ExecuteSqlStatementResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(request.Body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ExecuteSqlStatement"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/sql-statement/execute"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ExecuteSqlStatementResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Executes metadata-related SQL statements. Only DDL and DML statements are supported. DQL statements are not supported.
//
// Description:
//
// Executes metadata-related SQL statements. Only DDL and DML statements are supported. DQL statements are not supported.
//
// > **AI/Agent invocation guidelines**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the `AlibabaCloud-Agent-Skills/custom` identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param request - ExecuteSqlStatementRequest
//
// @return ExecuteSqlStatementResponse
func (client *Client) ExecuteSqlStatement(namespace *string, request *ExecuteSqlStatementRequest) (_result *ExecuteSqlStatementResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &ExecuteSqlStatementHeaders{}
	_result = &ExecuteSqlStatementResponse{}
	_body, _err := client.ExecuteSqlStatementWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Fetches the latest data from a remote Git repository to the local repository without merging changes, and returns whether the remote repository has updates and its latest commit ID.
//
// Description:
//
// Fetches the latest data from a remote Git repository to the local repository without merging changes, and returns whether the remote repository has updates and its latest commit ID.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI operation in automated scenarios such as AI assistants or code agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header to help the platform continuously improve support for AI and agent scenarios.
//
// @param request - FetchGitRequest
//
// @param headers - FetchGitHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return FetchGitResponse
func (client *Client) FetchGitWithOptions(namespace *string, request *FetchGitRequest, headers *FetchGitHeaders, runtime *dara.RuntimeOptions) (_result *FetchGitResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("FetchGit"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/git-operations/fetch"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &FetchGitResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Fetches the latest data from a remote Git repository to the local repository without merging changes, and returns whether the remote repository has updates and its latest commit ID.
//
// Description:
//
// Fetches the latest data from a remote Git repository to the local repository without merging changes, and returns whether the remote repository has updates and its latest commit ID.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI operation in automated scenarios such as AI assistants or code agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header to help the platform continuously improve support for AI and agent scenarios.
//
// @param request - FetchGitRequest
//
// @return FetchGitResponse
func (client *Client) FetchGit(namespace *string, request *FetchGitRequest) (_result *FetchGitResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &FetchGitHeaders{}
	_result = &FetchGitResponse{}
	_body, _err := client.FetchGitWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the execution results of SQL data queries submitted on the platform.
//
// Description:
//
// Retrieves the execution results of SQL data queries submitted on the platform.
//
// Before calling this operation, prepare the query script and its execution record. First, prepare a folder. You can call CreateFolder to create a folder. The Folder.folderId parameter in the response is the folder ID. Then, call CreateSqlFile to create a query script. Set parentId to the folder ID, sessionClusterName to the name of the session cluster where the query script runs, and sqlScript to the script content. Obtain the query script ID from the SqlFile.sqlFileId parameter in the response. Next, call StartSqlExecution to submit the execution task. Use the StartSqlExecutionResult.sqlExecutionId parameter returned by StartSqlExecution as the path parameter for this operation.
//
// @param request - FetchSqlExecutionResultRequest
//
// @param headers - FetchSqlExecutionResultHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return FetchSqlExecutionResultResponse
func (client *Client) FetchSqlExecutionResultWithOptions(namespace *string, sqlExecutionId *string, request *FetchSqlExecutionResultRequest, headers *FetchSqlExecutionResultHeaders, runtime *dara.RuntimeOptions) (_result *FetchSqlExecutionResultResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("FetchSqlExecutionResult"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/sql-execution/" + dara.PercentEncode(dara.StringValue(sqlExecutionId)) + "%3AfetchSqlExecutionResult"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &FetchSqlExecutionResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the execution results of SQL data queries submitted on the platform.
//
// Description:
//
// Retrieves the execution results of SQL data queries submitted on the platform.
//
// Before calling this operation, prepare the query script and its execution record. First, prepare a folder. You can call CreateFolder to create a folder. The Folder.folderId parameter in the response is the folder ID. Then, call CreateSqlFile to create a query script. Set parentId to the folder ID, sessionClusterName to the name of the session cluster where the query script runs, and sqlScript to the script content. Obtain the query script ID from the SqlFile.sqlFileId parameter in the response. Next, call StartSqlExecution to submit the execution task. Use the StartSqlExecutionResult.sqlExecutionId parameter returned by StartSqlExecution as the path parameter for this operation.
//
// @param request - FetchSqlExecutionResultRequest
//
// @return FetchSqlExecutionResultResponse
func (client *Client) FetchSqlExecutionResult(namespace *string, sqlExecutionId *string, request *FetchSqlExecutionResultRequest) (_result *FetchSqlExecutionResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &FetchSqlExecutionResultHeaders{}
	_result = &FetchSqlExecutionResultResponse{}
	_body, _err := client.FetchSqlExecutionResultWithOptions(namespace, sqlExecutionId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 获取调试结果
//
// @param request - FetchSqlPreviewResultsRequest
//
// @param headers - FetchSqlPreviewResultsHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return FetchSqlPreviewResultsResponse
func (client *Client) FetchSqlPreviewResultsWithOptions(namespace *string, request *FetchSqlPreviewResultsRequest, headers *FetchSqlPreviewResultsHeaders, runtime *dara.RuntimeOptions) (_result *FetchSqlPreviewResultsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.QueryId) {
		query["queryId"] = request.QueryId
	}

	if !dara.IsNil(request.SessionClusterName) {
		query["sessionClusterName"] = request.SessionClusterName
	}

	if !dara.IsNil(request.SessionId) {
		query["sessionId"] = request.SessionId
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("FetchSqlPreviewResults"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/sql-preview/fetchResults"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &FetchSqlPreviewResultsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 获取调试结果
//
// @param request - FetchSqlPreviewResultsRequest
//
// @return FetchSqlPreviewResultsResponse
func (client *Client) FetchSqlPreviewResults(namespace *string, request *FetchSqlPreviewResultsRequest) (_result *FetchSqlPreviewResultsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &FetchSqlPreviewResultsHeaders{}
	_result = &FetchSqlPreviewResultsResponse{}
	_body, _err := client.FetchSqlPreviewResultsWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves information about session clusters or running jobs through the Flink REST API. Note that this operation only supports retrieving information and does not support operating or managing session clusters and jobs.
//
// Description:
//
// You can call this operation to retrieve information about session clusters or running jobs through the Flink REST API. Note that this operation only supports retrieving information and does not support operating or managing session clusters and jobs.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI operation in automated scenarios such as AI assistants or Code Agents, we recommend that you install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent header of the request. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - FlinkApiProxyRequest
//
// @param headers - FlinkApiProxyHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return FlinkApiProxyResponse
func (client *Client) FlinkApiProxyWithOptions(request *FlinkApiProxyRequest, headers *FlinkApiProxyHeaders, runtime *dara.RuntimeOptions) (_result *FlinkApiProxyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FlinkApiPath) {
		query["flinkApiPath"] = request.FlinkApiPath
	}

	if !dara.IsNil(request.Namespace) {
		query["namespace"] = request.Namespace
	}

	if !dara.IsNil(request.ResourceId) {
		query["resourceId"] = request.ResourceId
	}

	if !dara.IsNil(request.ResourceType) {
		query["resourceType"] = request.ResourceType
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("FlinkApiProxy"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/flink-ui/v2/proxy"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &FlinkApiProxyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves information about session clusters or running jobs through the Flink REST API. Note that this operation only supports retrieving information and does not support operating or managing session clusters and jobs.
//
// Description:
//
// You can call this operation to retrieve information about session clusters or running jobs through the Flink REST API. Note that this operation only supports retrieving information and does not support operating or managing session clusters and jobs.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI operation in automated scenarios such as AI assistants or Code Agents, we recommend that you install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent header of the request. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - FlinkApiProxyRequest
//
// @return FlinkApiProxyResponse
func (client *Client) FlinkApiProxy(request *FlinkApiProxyRequest) (_result *FlinkApiProxyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &FlinkApiProxyHeaders{}
	_result = &FlinkApiProxyResponse{}
	_body, _err := client.FlinkApiProxyWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits an asynchronous ticket to generate a resource plan and returns an asynchronous ticket ID for querying the ticket result.
//
// Description:
//
// Submits an asynchronous ticket to generate a resource plan and returns an asynchronous ticket ID for querying the ticket result.
//
// > **AI/Agent call guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, we recommend that you install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and make direct calls, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header to help the platform continuously improve support for AI/Agent scenarios.
//
// @param request - GenerateResourcePlanWithFlinkConfAsyncRequest
//
// @param headers - GenerateResourcePlanWithFlinkConfAsyncHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GenerateResourcePlanWithFlinkConfAsyncResponse
func (client *Client) GenerateResourcePlanWithFlinkConfAsyncWithOptions(namespace *string, deploymentId *string, request *GenerateResourcePlanWithFlinkConfAsyncRequest, headers *GenerateResourcePlanWithFlinkConfAsyncHeaders, runtime *dara.RuntimeOptions) (_result *GenerateResourcePlanWithFlinkConfAsyncResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(request.Body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GenerateResourcePlanWithFlinkConfAsync"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/deployments/" + dara.PercentEncode(dara.StringValue(deploymentId)) + "/resource-plan%3AasyncGenerate"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GenerateResourcePlanWithFlinkConfAsyncResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits an asynchronous ticket to generate a resource plan and returns an asynchronous ticket ID for querying the ticket result.
//
// Description:
//
// Submits an asynchronous ticket to generate a resource plan and returns an asynchronous ticket ID for querying the ticket result.
//
// > **AI/Agent call guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, we recommend that you install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and make direct calls, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header to help the platform continuously improve support for AI/Agent scenarios.
//
// @param request - GenerateResourcePlanWithFlinkConfAsyncRequest
//
// @return GenerateResourcePlanWithFlinkConfAsyncResponse
func (client *Client) GenerateResourcePlanWithFlinkConfAsync(namespace *string, deploymentId *string, request *GenerateResourcePlanWithFlinkConfAsyncRequest) (_result *GenerateResourcePlanWithFlinkConfAsyncResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GenerateResourcePlanWithFlinkConfAsyncHeaders{}
	_result = &GenerateResourcePlanWithFlinkConfAsyncResponse{}
	_body, _err := client.GenerateResourcePlanWithFlinkConfAsyncWithOptions(namespace, deploymentId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询 AI Function 执行结果
//
// Description:
//
// 查询指定 AI Function 任务的执行状态和结果。success 表示本次查询是否成功，函数是否执行成功以 data.status 为准。
//
// @param request - GetAiFunctionResultRequest
//
// @param headers - GetAiFunctionResultHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAiFunctionResultResponse
func (client *Client) GetAiFunctionResultWithOptions(namespace *string, functionName *string, requestId *string, request *GetAiFunctionResultRequest, headers *GetAiFunctionResultHeaders, runtime *dara.RuntimeOptions) (_result *GetAiFunctionResultResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Dt) {
		query["dt"] = request.Dt
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAiFunctionResult"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/aifunction/" + dara.PercentEncode(dara.StringValue(functionName)) + "/results/" + dara.PercentEncode(dara.StringValue(requestId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAiFunctionResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询 AI Function 执行结果
//
// Description:
//
// 查询指定 AI Function 任务的执行状态和结果。success 表示本次查询是否成功，函数是否执行成功以 data.status 为准。
//
// @param request - GetAiFunctionResultRequest
//
// @return GetAiFunctionResultResponse
func (client *Client) GetAiFunctionResult(namespace *string, functionName *string, requestId *string, request *GetAiFunctionResultRequest) (_result *GetAiFunctionResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetAiFunctionResultHeaders{}
	_result = &GetAiFunctionResultResponse{}
	_body, _err := client.GetAiFunctionResultWithOptions(namespace, functionName, requestId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the execution plan of an application.
//
// @param request - GetAppliedScheduledPlanRequest
//
// @param headers - GetAppliedScheduledPlanHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAppliedScheduledPlanResponse
func (client *Client) GetAppliedScheduledPlanWithOptions(namespace *string, request *GetAppliedScheduledPlanRequest, headers *GetAppliedScheduledPlanHeaders, runtime *dara.RuntimeOptions) (_result *GetAppliedScheduledPlanResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DeploymentId) {
		query["deploymentId"] = request.DeploymentId
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAppliedScheduledPlan"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/scheduled-plans%3AgetExecutedScheduledPlan"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAppliedScheduledPlanResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the execution plan of an application.
//
// @param request - GetAppliedScheduledPlanRequest
//
// @return GetAppliedScheduledPlanResponse
func (client *Client) GetAppliedScheduledPlan(namespace *string, request *GetAppliedScheduledPlanRequest) (_result *GetAppliedScheduledPlanResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetAppliedScheduledPlanHeaders{}
	_result = &GetAppliedScheduledPlanResponse{}
	_body, _err := client.GetAppliedScheduledPlanWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the Autopilot tuning configuration.
//
// @param request - GetAutopilotPolicyRequest
//
// @param headers - GetAutopilotPolicyHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAutopilotPolicyResponse
func (client *Client) GetAutopilotPolicyWithOptions(namespace *string, deploymentId *string, request *GetAutopilotPolicyRequest, headers *GetAutopilotPolicyHeaders, runtime *dara.RuntimeOptions) (_result *GetAutopilotPolicyResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAutopilotPolicy"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/autopilot/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/deployments/" + dara.PercentEncode(dara.StringValue(deploymentId)) + "/autopilotpolicy-describe"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAutopilotPolicyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the Autopilot tuning configuration.
//
// @param request - GetAutopilotPolicyRequest
//
// @return GetAutopilotPolicyResponse
func (client *Client) GetAutopilotPolicy(namespace *string, deploymentId *string, request *GetAutopilotPolicyRequest) (_result *GetAutopilotPolicyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetAutopilotPolicyHeaders{}
	_result = &GetAutopilotPolicyResponse{}
	_body, _err := client.GetAutopilotPolicyWithOptions(namespace, deploymentId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of a specified catalog or all catalogs.
//
// Description:
//
// Retrieves the details of a specified catalog or all catalogs.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill encapsulated by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI/Agent scenarios.
//
// @param request - GetCatalogsRequest
//
// @param headers - GetCatalogsHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetCatalogsResponse
func (client *Client) GetCatalogsWithOptions(namespace *string, request *GetCatalogsRequest, headers *GetCatalogsHeaders, runtime *dara.RuntimeOptions) (_result *GetCatalogsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CatalogName) {
		query["catalogName"] = request.CatalogName
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetCatalogs"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/catalogs"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetCatalogsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a specified catalog or all catalogs.
//
// Description:
//
// Retrieves the details of a specified catalog or all catalogs.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill encapsulated by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI/Agent scenarios.
//
// @param request - GetCatalogsRequest
//
// @return GetCatalogsResponse
func (client *Client) GetCatalogs(namespace *string, request *GetCatalogsRequest) (_result *GetCatalogsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetCatalogsHeaders{}
	_result = &GetCatalogsResponse{}
	_body, _err := client.GetCatalogsWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the information of databases in a specified catalog or lists all databases.
//
// Description:
//
// Queries the information of databases in a specified catalog or lists all databases.
//
// > **AI/Agent invocation guidelines**: If you call this API in automated scenarios such as AI assistants or code agents, we recommend that you install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the API client to make direct calls, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param request - GetDatabasesRequest
//
// @param headers - GetDatabasesHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDatabasesResponse
func (client *Client) GetDatabasesWithOptions(namespace *string, catalogName *string, request *GetDatabasesRequest, headers *GetDatabasesHeaders, runtime *dara.RuntimeOptions) (_result *GetDatabasesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DatabaseName) {
		query["databaseName"] = request.DatabaseName
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDatabases"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/catalogs/" + dara.PercentEncode(dara.StringValue(catalogName)) + "/databases"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDatabasesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the information of databases in a specified catalog or lists all databases.
//
// Description:
//
// Queries the information of databases in a specified catalog or lists all databases.
//
// > **AI/Agent invocation guidelines**: If you call this API in automated scenarios such as AI assistants or code agents, we recommend that you install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the API client to make direct calls, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param request - GetDatabasesRequest
//
// @return GetDatabasesResponse
func (client *Client) GetDatabases(namespace *string, catalogName *string, request *GetDatabasesRequest) (_result *GetDatabasesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetDatabasesHeaders{}
	_result = &GetDatabasesResponse{}
	_body, _err := client.GetDatabasesWithOptions(namespace, catalogName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the deployment result of a job draft based on the ID of the asynchronous ticket.
//
// Description:
//
// Retrieves the deployment result of a job draft based on the ID of the asynchronous ticket.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param headers - GetDeployDeploymentDraftResultHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDeployDeploymentDraftResultResponse
func (client *Client) GetDeployDeploymentDraftResultWithOptions(namespace *string, ticketId *string, headers *GetDeployDeploymentDraftResultHeaders, runtime *dara.RuntimeOptions) (_result *GetDeployDeploymentDraftResultResponse, _err error) {
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDeployDeploymentDraftResult"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/deployment-drafts/tickets/" + dara.PercentEncode(dara.StringValue(ticketId)) + "/async-deploy"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDeployDeploymentDraftResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the deployment result of a job draft based on the ID of the asynchronous ticket.
//
// Description:
//
// Retrieves the deployment result of a job draft based on the ID of the asynchronous ticket.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @return GetDeployDeploymentDraftResultResponse
func (client *Client) GetDeployDeploymentDraftResult(namespace *string, ticketId *string) (_result *GetDeployDeploymentDraftResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetDeployDeploymentDraftResultHeaders{}
	_result = &GetDeployDeploymentDraftResultResponse{}
	_body, _err := client.GetDeployDeploymentDraftResultWithOptions(namespace, ticketId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details of a deployed job.
//
// Description:
//
// Retrieves the details of a deployed job.
//
// > **AI/Agent invocation guidelines**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the `AlibabaCloud-Agent-Skills/custom` identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param headers - GetDeploymentHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDeploymentResponse
func (client *Client) GetDeploymentWithOptions(namespace *string, deploymentId *string, headers *GetDeploymentHeaders, runtime *dara.RuntimeOptions) (_result *GetDeploymentResponse, _err error) {
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDeployment"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/deployments/" + dara.PercentEncode(dara.StringValue(deploymentId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDeploymentResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of a deployed job.
//
// Description:
//
// Retrieves the details of a deployed job.
//
// > **AI/Agent invocation guidelines**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the `AlibabaCloud-Agent-Skills/custom` identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @return GetDeploymentResponse
func (client *Client) GetDeployment(namespace *string, deploymentId *string) (_result *GetDeploymentResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetDeploymentHeaders{}
	_result = &GetDeploymentResponse{}
	_body, _err := client.GetDeploymentWithOptions(namespace, deploymentId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details of an SQL job draft.
//
// Description:
//
// Retrieves the details of an SQL job draft.
//
// > **AI/Agent invocation guide**: If you call this API operation in automated scenarios such as AI assistants or code agents, install and use the [official skill encapsulated by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the API client and call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param headers - GetDeploymentDraftHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDeploymentDraftResponse
func (client *Client) GetDeploymentDraftWithOptions(namespace *string, deploymentDraftId *string, headers *GetDeploymentDraftHeaders, runtime *dara.RuntimeOptions) (_result *GetDeploymentDraftResponse, _err error) {
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDeploymentDraft"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/deployment-drafts/" + dara.PercentEncode(dara.StringValue(deploymentDraftId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDeploymentDraftResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of an SQL job draft.
//
// Description:
//
// Retrieves the details of an SQL job draft.
//
// > **AI/Agent invocation guide**: If you call this API operation in automated scenarios such as AI assistants or code agents, install and use the [official skill encapsulated by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the API client and call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @return GetDeploymentDraftResponse
func (client *Client) GetDeploymentDraft(namespace *string, deploymentDraftId *string) (_result *GetDeploymentDraftResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetDeploymentDraftHeaders{}
	_result = &GetDeploymentDraftResponse{}
	_body, _err := client.GetDeploymentDraftWithOptions(namespace, deploymentDraftId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Acquires the edit lock for a job draft to prevent conflicts between console and API operations.
//
// Description:
//
// When you call the API to edit a job draft, you must first acquire the edit lock to prevent conflicts between console operations and API operations.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the operation directly, include the `AlibabaCloud-Agent-Skills/custom` identifier in the User-Agent header of the request. This helps the platform continuously improve support for AI/Agent scenarios.
//
// @param request - GetDeploymentDraftLockRequest
//
// @param headers - GetDeploymentDraftLockHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDeploymentDraftLockResponse
func (client *Client) GetDeploymentDraftLockWithOptions(namespace *string, request *GetDeploymentDraftLockRequest, headers *GetDeploymentDraftLockHeaders, runtime *dara.RuntimeOptions) (_result *GetDeploymentDraftLockResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DeploymentDraftId) {
		query["deploymentDraftId"] = request.DeploymentDraftId
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDeploymentDraftLock"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/deployment-drafts/getLock"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDeploymentDraftLockResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Acquires the edit lock for a job draft to prevent conflicts between console and API operations.
//
// Description:
//
// When you call the API to edit a job draft, you must first acquire the edit lock to prevent conflicts between console operations and API operations.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the operation directly, include the `AlibabaCloud-Agent-Skills/custom` identifier in the User-Agent header of the request. This helps the platform continuously improve support for AI/Agent scenarios.
//
// @param request - GetDeploymentDraftLockRequest
//
// @return GetDeploymentDraftLockResponse
func (client *Client) GetDeploymentDraftLock(namespace *string, request *GetDeploymentDraftLockRequest) (_result *GetDeploymentDraftLockResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetDeploymentDraftLockHeaders{}
	_result = &GetDeploymentDraftLockResponse{}
	_body, _err := client.GetDeploymentDraftLockWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list and details of deployed jobs on a node by specifying an IP address.
//
// Description:
//
// This operation queries associated deployed Flink jobs by using the source IP address and port or the destination IP address and port in a network connection.
//
// > **AI/Agent call guidelines**: If you call this API operation in automated scenarios such as AI assistants or Code Agents, we recommend that you install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - GetDeploymentsByIpRequest
//
// @param headers - GetDeploymentsByIpHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDeploymentsByIpResponse
func (client *Client) GetDeploymentsByIpWithOptions(namespace *string, request *GetDeploymentsByIpRequest, headers *GetDeploymentsByIpHeaders, runtime *dara.RuntimeOptions) (_result *GetDeploymentsByIpResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DstIp) {
		query["dstIp"] = request.DstIp
	}

	if !dara.IsNil(request.DstPort) {
		query["dstPort"] = request.DstPort
	}

	if !dara.IsNil(request.IgnoreJobSummary) {
		query["ignoreJobSummary"] = request.IgnoreJobSummary
	}

	if !dara.IsNil(request.IgnoreResourceSetting) {
		query["ignoreResourceSetting"] = request.IgnoreResourceSetting
	}

	if !dara.IsNil(request.SrcIp) {
		query["srcIp"] = request.SrcIp
	}

	if !dara.IsNil(request.SrcPort) {
		query["srcPort"] = request.SrcPort
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDeploymentsByIp"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/deployments/getDeployments/byIp"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDeploymentsByIpResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list and details of deployed jobs on a node by specifying an IP address.
//
// Description:
//
// This operation queries associated deployed Flink jobs by using the source IP address and port or the destination IP address and port in a network connection.
//
// > **AI/Agent call guidelines**: If you call this API operation in automated scenarios such as AI assistants or Code Agents, we recommend that you install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - GetDeploymentsByIpRequest
//
// @return GetDeploymentsByIpResponse
func (client *Client) GetDeploymentsByIp(namespace *string, request *GetDeploymentsByIpRequest) (_result *GetDeploymentsByIpResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetDeploymentsByIpHeaders{}
	_result = &GetDeploymentsByIpResponse{}
	_body, _err := client.GetDeploymentsByIpWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of deployed jobs and job information associated with specified labels.
//
// Description:
//
// This operation queries the list of deployed jobs and their details associated with specified job labels. It supports exact matching by labelKey and labelValue.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI operation in automated scenarios such as AI assistants or Code Agents, we recommend that you install and use the [officially encapsulated skill of the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent of the request header. This helps the platform continuously improve support for AI/Agent scenarios.
//
// @param request - GetDeploymentsByLabelRequest
//
// @param headers - GetDeploymentsByLabelHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDeploymentsByLabelResponse
func (client *Client) GetDeploymentsByLabelWithOptions(namespace *string, request *GetDeploymentsByLabelRequest, headers *GetDeploymentsByLabelHeaders, runtime *dara.RuntimeOptions) (_result *GetDeploymentsByLabelResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.IgnoreJobSummary) {
		query["ignoreJobSummary"] = request.IgnoreJobSummary
	}

	if !dara.IsNil(request.IgnoreResourceSetting) {
		query["ignoreResourceSetting"] = request.IgnoreResourceSetting
	}

	if !dara.IsNil(request.LabelKey) {
		query["labelKey"] = request.LabelKey
	}

	if !dara.IsNil(request.LabelValue) {
		query["labelValue"] = request.LabelValue
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDeploymentsByLabel"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/deployments/getDeployments/byLabel"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDeploymentsByLabelResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of deployed jobs and job information associated with specified labels.
//
// Description:
//
// This operation queries the list of deployed jobs and their details associated with specified job labels. It supports exact matching by labelKey and labelValue.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI operation in automated scenarios such as AI assistants or Code Agents, we recommend that you install and use the [officially encapsulated skill of the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent of the request header. This helps the platform continuously improve support for AI/Agent scenarios.
//
// @param request - GetDeploymentsByLabelRequest
//
// @return GetDeploymentsByLabelResponse
func (client *Client) GetDeploymentsByLabel(namespace *string, request *GetDeploymentsByLabelRequest) (_result *GetDeploymentsByLabelResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetDeploymentsByLabelHeaders{}
	_result = &GetDeploymentsByLabelResponse{}
	_body, _err := client.GetDeploymentsByLabelWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves deployed job instances that match a specified deployment name in a given workspace and project.
//
// Description:
//
// Retrieves deployed job instances that match a specified deployment name in a given workspace and project.
//
// > **AI/Agent invocation guide**: If you call this API operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - GetDeploymentsByNameRequest
//
// @param headers - GetDeploymentsByNameHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDeploymentsByNameResponse
func (client *Client) GetDeploymentsByNameWithOptions(namespace *string, deploymentName *string, request *GetDeploymentsByNameRequest, headers *GetDeploymentsByNameHeaders, runtime *dara.RuntimeOptions) (_result *GetDeploymentsByNameResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.IgnoreJobSummary) {
		query["ignoreJobSummary"] = request.IgnoreJobSummary
	}

	if !dara.IsNil(request.IgnoreResourceSetting) {
		query["ignoreResourceSetting"] = request.IgnoreResourceSetting
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDeploymentsByName"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/deployments/name/" + dara.PercentEncode(dara.StringValue(deploymentName))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDeploymentsByNameResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves deployed job instances that match a specified deployment name in a given workspace and project.
//
// Description:
//
// Retrieves deployed job instances that match a specified deployment name in a given workspace and project.
//
// > **AI/Agent invocation guide**: If you call this API operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - GetDeploymentsByNameRequest
//
// @return GetDeploymentsByNameResponse
func (client *Client) GetDeploymentsByName(namespace *string, deploymentName *string, request *GetDeploymentsByNameRequest) (_result *GetDeploymentsByNameResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetDeploymentsByNameHeaders{}
	_result = &GetDeploymentsByNameResponse{}
	_body, _err := client.GetDeploymentsByNameWithOptions(namespace, deploymentName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves run events.
//
// Description:
//
// Retrieves run events.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the `AlibabaCloud-Agent-Skills/custom` identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - GetEventsRequest
//
// @param headers - GetEventsHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetEventsResponse
func (client *Client) GetEventsWithOptions(namespace *string, request *GetEventsRequest, headers *GetEventsHeaders, runtime *dara.RuntimeOptions) (_result *GetEventsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DeploymentId) {
		query["deploymentId"] = request.DeploymentId
	}

	if !dara.IsNil(request.DeploymentName) {
		query["deploymentName"] = request.DeploymentName
	}

	if !dara.IsNil(request.PageIndex) {
		query["pageIndex"] = request.PageIndex
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetEvents"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/events"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetEventsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves run events.
//
// Description:
//
// Retrieves run events.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the `AlibabaCloud-Agent-Skills/custom` identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - GetEventsRequest
//
// @return GetEventsResponse
func (client *Client) GetEvents(namespace *string, request *GetEventsRequest) (_result *GetEventsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetEventsHeaders{}
	_result = &GetEventsResponse{}
	_body, _err := client.GetEventsWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details of a folder.
//
// Description:
//
// Retrieves the details of a folder.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill encapsulated by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent header of the request. This helps the platform continuously improve support for AI/Agent scenarios.
//
// @param request - GetFolderRequest
//
// @param headers - GetFolderHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetFolderResponse
func (client *Client) GetFolderWithOptions(namespace *string, request *GetFolderRequest, headers *GetFolderHeaders, runtime *dara.RuntimeOptions) (_result *GetFolderResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FolderId) {
		query["folderId"] = request.FolderId
	}

	if !dara.IsNil(request.RootType) {
		query["rootType"] = request.RootType
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetFolder"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/folder"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetFolderResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of a folder.
//
// Description:
//
// Retrieves the details of a folder.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill encapsulated by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent header of the request. This helps the platform continuously improve support for AI/Agent scenarios.
//
// @param request - GetFolderRequest
//
// @return GetFolderResponse
func (client *Client) GetFolder(namespace *string, request *GetFolderRequest) (_result *GetFolderResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetFolderHeaders{}
	_result = &GetFolderResponse{}
	_body, _err := client.GetFolderWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the results of asynchronously generating fine-grained resources based on the asynchronous ticket ID.
//
// Description:
//
// Retrieves the results of asynchronously generating fine-grained resources based on the asynchronous ticket ID.
//
// > **AI/Agent invocation guidelines**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header to help the platform continuously improve support for AI and Agent scenarios.
//
// @param headers - GetGenerateResourcePlanResultHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetGenerateResourcePlanResultResponse
func (client *Client) GetGenerateResourcePlanResultWithOptions(namespace *string, ticketId *string, headers *GetGenerateResourcePlanResultHeaders, runtime *dara.RuntimeOptions) (_result *GetGenerateResourcePlanResultResponse, _err error) {
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetGenerateResourcePlanResult"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/deployments/tickets/" + dara.PercentEncode(dara.StringValue(ticketId)) + "/resource-plan%3AasyncGenerate"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetGenerateResourcePlanResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the results of asynchronously generating fine-grained resources based on the asynchronous ticket ID.
//
// Description:
//
// Retrieves the results of asynchronously generating fine-grained resources based on the asynchronous ticket ID.
//
// > **AI/Agent invocation guidelines**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header to help the platform continuously improve support for AI and Agent scenarios.
//
// @return GetGenerateResourcePlanResultResponse
func (client *Client) GetGenerateResourcePlanResult(namespace *string, ticketId *string) (_result *GetGenerateResourcePlanResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetGenerateResourcePlanResultHeaders{}
	_result = &GetGenerateResourcePlanResultResponse{}
	_body, _err := client.GetGenerateResourcePlanResultWithOptions(namespace, ticketId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the differences between the local draft of a project workspace and the remote Git repository asynchronously. Returns an asynchronous ticket ID. You can call GetGitStatusResult to query the differences.
//
// Description:
//
// Queries the differences between the local draft of a project workspace and the remote Git repository asynchronously. Returns an asynchronous ticket ID. You can call GetGitStatusResult to query the differences.
//
// > **AI/Agent invocation guidelines**: If you call this OpenAPI operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param request - GetGitStatusAsyncRequest
//
// @param headers - GetGitStatusAsyncHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetGitStatusAsyncResponse
func (client *Client) GetGitStatusAsyncWithOptions(namespace *string, request *GetGitStatusAsyncRequest, headers *GetGitStatusAsyncHeaders, runtime *dara.RuntimeOptions) (_result *GetGitStatusAsyncResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetGitStatusAsync"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/git-operations/async-status"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetGitStatusAsyncResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the differences between the local draft of a project workspace and the remote Git repository asynchronously. Returns an asynchronous ticket ID. You can call GetGitStatusResult to query the differences.
//
// Description:
//
// Queries the differences between the local draft of a project workspace and the remote Git repository asynchronously. Returns an asynchronous ticket ID. You can call GetGitStatusResult to query the differences.
//
// > **AI/Agent invocation guidelines**: If you call this OpenAPI operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param request - GetGitStatusAsyncRequest
//
// @return GetGitStatusAsyncResponse
func (client *Client) GetGitStatusAsync(namespace *string, request *GetGitStatusAsyncRequest) (_result *GetGitStatusAsyncResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetGitStatusAsyncHeaders{}
	_result = &GetGitStatusAsyncResponse{}
	_body, _err := client.GetGitStatusAsyncWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the repository diff status by asynchronous ticket ID and returns the ticket status, query success status, and file diff details grouped by diff type (ADD, MODIFY, DELETE, RENAME, or COPY).
//
// Description:
//
// Queries the repository diff status by asynchronous ticket ID and returns the ticket status, query success status, and file diff details grouped by diff type (ADD, MODIFY, DELETE, RENAME, or COPY).
//
// > **AI/Agent invocation guidelines**: If you call this API operation in automated scenarios such as AI assistants or code agents, install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to call the operation directly, include the `AlibabaCloud-Agent-Skills/custom` identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param request - GetGitStatusResultRequest
//
// @param headers - GetGitStatusResultHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetGitStatusResultResponse
func (client *Client) GetGitStatusResultWithOptions(namespace *string, ticketId *string, request *GetGitStatusResultRequest, headers *GetGitStatusResultHeaders, runtime *dara.RuntimeOptions) (_result *GetGitStatusResultResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetGitStatusResult"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/git-operations/async-status/tickets/" + dara.PercentEncode(dara.StringValue(ticketId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetGitStatusResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the repository diff status by asynchronous ticket ID and returns the ticket status, query success status, and file diff details grouped by diff type (ADD, MODIFY, DELETE, RENAME, or COPY).
//
// Description:
//
// Queries the repository diff status by asynchronous ticket ID and returns the ticket status, query success status, and file diff details grouped by diff type (ADD, MODIFY, DELETE, RENAME, or COPY).
//
// > **AI/Agent invocation guidelines**: If you call this API operation in automated scenarios such as AI assistants or code agents, install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to call the operation directly, include the `AlibabaCloud-Agent-Skills/custom` identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param request - GetGitStatusResultRequest
//
// @return GetGitStatusResultResponse
func (client *Client) GetGitStatusResult(namespace *string, ticketId *string, request *GetGitStatusResultRequest) (_result *GetGitStatusResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetGitStatusResultHeaders{}
	_result = &GetGitStatusResultResponse{}
	_body, _err := client.GetGitStatusResultWithOptions(namespace, ticketId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the result of a dynamic update for a job.
//
// Description:
//
// Retrieves the result of a dynamic update for a job.
//
// > **AI/Agent invocation guidelines**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call it directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param headers - GetHotUpdateJobResultHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetHotUpdateJobResultResponse
func (client *Client) GetHotUpdateJobResultWithOptions(namespace *string, jobHotUpdateId *string, headers *GetHotUpdateJobResultHeaders, runtime *dara.RuntimeOptions) (_result *GetHotUpdateJobResultResponse, _err error) {
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetHotUpdateJobResult"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/jobs/hot-updates/" + dara.PercentEncode(dara.StringValue(jobHotUpdateId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetHotUpdateJobResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the result of a dynamic update for a job.
//
// Description:
//
// Retrieves the result of a dynamic update for a job.
//
// > **AI/Agent invocation guidelines**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call it directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @return GetHotUpdateJobResultResponse
func (client *Client) GetHotUpdateJobResult(namespace *string, jobHotUpdateId *string) (_result *GetHotUpdateJobResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetHotUpdateJobResultHeaders{}
	_result = &GetHotUpdateJobResultResponse{}
	_body, _err := client.GetHotUpdateJobResultWithOptions(namespace, jobHotUpdateId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details of a job instance.
//
// Description:
//
// Retrieves the details of a job instance.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param headers - GetJobHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetJobResponse
func (client *Client) GetJobWithOptions(namespace *string, jobId *string, headers *GetJobHeaders, runtime *dara.RuntimeOptions) (_result *GetJobResponse, _err error) {
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetJob"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/jobs/" + dara.PercentEncode(dara.StringValue(jobId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of a job instance.
//
// Description:
//
// Retrieves the details of a job instance.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @return GetJobResponse
func (client *Client) GetJob(namespace *string, jobId *string) (_result *GetJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetJobHeaders{}
	_result = &GetJobResponse{}
	_body, _err := client.GetJobWithOptions(namespace, jobId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Diagnoses a job and retrieves information about abnormal diagnostic items.
//
// Description:
//
// Diagnoses a job and retrieves information about abnormal diagnostic items.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or code agents, install and use the [official platform-packaged skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param headers - GetJobDiagnosisHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetJobDiagnosisResponse
func (client *Client) GetJobDiagnosisWithOptions(namespace *string, deploymentId *string, jobId *string, headers *GetJobDiagnosisHeaders, runtime *dara.RuntimeOptions) (_result *GetJobDiagnosisResponse, _err error) {
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetJobDiagnosis"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/deployments/" + dara.PercentEncode(dara.StringValue(deploymentId)) + "/jobs/" + dara.PercentEncode(dara.StringValue(jobId)) + "/job-diagnoses/lite"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetJobDiagnosisResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Diagnoses a job and retrieves information about abnormal diagnostic items.
//
// Description:
//
// Diagnoses a job and retrieves information about abnormal diagnostic items.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or code agents, install and use the [official platform-packaged skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @return GetJobDiagnosisResponse
func (client *Client) GetJobDiagnosis(namespace *string, deploymentId *string, jobId *string) (_result *GetJobDiagnosisResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetJobDiagnosisHeaders{}
	_result = &GetJobDiagnosisResponse{}
	_body, _err := client.GetJobDiagnosisWithOptions(namespace, deploymentId, jobId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of the most recently started job instance for a deployment.
//
// Description:
//
// Retrieves the details of the most recently started job instance for a deployment.
//
// You only need to pass the deployment ID (deploymentId) to locate the target instance. Each time a deployment is started, a new instance ID (jobId) is generated while the deployment ID remains unchanged. The instance operated by this API is the most recently started instance of the deployment at the time of the request. If the deployment has not started any instance, a business error indicating that the instance does not exist is returned.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, we recommend that you install and use the [officially packaged skill of the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent of the request header. This helps the platform continuously improve support for AI/Agent invocation scenarios.
//
// @param request - GetLatestJobRequest
//
// @param headers - GetLatestJobHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetLatestJobResponse
func (client *Client) GetLatestJobWithOptions(namespace *string, deploymentId *string, request *GetLatestJobRequest, headers *GetLatestJobHeaders, runtime *dara.RuntimeOptions) (_result *GetLatestJobResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetLatestJob"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/deployments/" + dara.PercentEncode(dara.StringValue(deploymentId)) + "/latest-job"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetLatestJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of the most recently started job instance for a deployment.
//
// Description:
//
// Retrieves the details of the most recently started job instance for a deployment.
//
// You only need to pass the deployment ID (deploymentId) to locate the target instance. Each time a deployment is started, a new instance ID (jobId) is generated while the deployment ID remains unchanged. The instance operated by this API is the most recently started instance of the deployment at the time of the request. If the deployment has not started any instance, a business error indicating that the instance does not exist is returned.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, we recommend that you install and use the [officially packaged skill of the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent of the request header. This helps the platform continuously improve support for AI/Agent invocation scenarios.
//
// @param request - GetLatestJobRequest
//
// @return GetLatestJobResponse
func (client *Client) GetLatestJob(namespace *string, deploymentId *string, request *GetLatestJobRequest) (_result *GetLatestJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetLatestJobHeaders{}
	_result = &GetLatestJobResponse{}
	_body, _err := client.GetLatestJobWithOptions(namespace, deploymentId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the latest startup log of a job instance.
//
// Description:
//
// Retrieves the latest startup log of a job instance.
//
// > **AI/Agent invocation guide**: When calling this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate and call the OpenAPI client directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header to help the platform continuously improve support for AI/Agent scenarios.
//
// @param headers - GetLatestJobStartLogHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetLatestJobStartLogResponse
func (client *Client) GetLatestJobStartLogWithOptions(namespace *string, deploymentId *string, headers *GetLatestJobStartLogHeaders, runtime *dara.RuntimeOptions) (_result *GetLatestJobStartLogResponse, _err error) {
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetLatestJobStartLog"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/deployments/" + dara.PercentEncode(dara.StringValue(deploymentId)) + "/latest_jobmanager_start_log"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetLatestJobStartLogResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the latest startup log of a job instance.
//
// Description:
//
// Retrieves the latest startup log of a job instance.
//
// > **AI/Agent invocation guide**: When calling this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate and call the OpenAPI client directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header to help the platform continuously improve support for AI/Agent scenarios.
//
// @return GetLatestJobStartLogResponse
func (client *Client) GetLatestJobStartLog(namespace *string, deploymentId *string) (_result *GetLatestJobStartLogResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetLatestJobStartLogHeaders{}
	_result = &GetLatestJobStartLogResponse{}
	_body, _err := client.GetLatestJobStartLogWithOptions(namespace, deploymentId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the lineage information of jobs and data.
//
// Description:
//
// Retrieves the lineage information of jobs and data.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI/Agent scenarios.
//
// @param request - GetLineageInfoRequest
//
// @param headers - GetLineageInfoHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetLineageInfoResponse
func (client *Client) GetLineageInfoWithOptions(request *GetLineageInfoRequest, headers *GetLineageInfoHeaders, runtime *dara.RuntimeOptions) (_result *GetLineageInfoResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(request.Body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetLineageInfo"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/meta/v2/lineage"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetLineageInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the lineage information of jobs and data.
//
// Description:
//
// Retrieves the lineage information of jobs and data.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI/Agent scenarios.
//
// @param request - GetLineageInfoRequest
//
// @return GetLineageInfoResponse
func (client *Client) GetLineageInfo(request *GetLineageInfoRequest) (_result *GetLineageInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetLineageInfoHeaders{}
	_result = &GetLineageInfoResponse{}
	_body, _err := client.GetLineageInfoWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of user authorization.
//
// Description:
//
// Retrieves the member information of a project workspace.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param headers - GetMemberHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetMemberResponse
func (client *Client) GetMemberWithOptions(namespace *string, member *string, headers *GetMemberHeaders, runtime *dara.RuntimeOptions) (_result *GetMemberResponse, _err error) {
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetMember"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/gateway/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/members/" + dara.PercentEncode(dara.StringValue(member))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetMemberResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of user authorization.
//
// Description:
//
// Retrieves the member information of a project workspace.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @return GetMemberResponse
func (client *Client) GetMember(namespace *string, member *string) (_result *GetMemberResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetMemberHeaders{}
	_result = &GetMemberResponse{}
	_body, _err := client.GetMemberWithOptions(namespace, member, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the inspection configuration.
//
// Description:
//
// Retrieves the inspection configuration.
//
// > **AI/Agent call guidelines**: If you call this API operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent header of the request. This helps the platform continuously improve support for AI/Agent scenarios.
//
// @param request - GetPatrolConfigRequest
//
// @param headers - GetPatrolConfigHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetPatrolConfigResponse
func (client *Client) GetPatrolConfigWithOptions(namespace *string, request *GetPatrolConfigRequest, headers *GetPatrolConfigHeaders, runtime *dara.RuntimeOptions) (_result *GetPatrolConfigResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetPatrolConfig"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/autopilot/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/patrol-config"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetPatrolConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the inspection configuration.
//
// Description:
//
// Retrieves the inspection configuration.
//
// > **AI/Agent call guidelines**: If you call this API operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent header of the request. This helps the platform continuously improve support for AI/Agent scenarios.
//
// @param request - GetPatrolConfigRequest
//
// @return GetPatrolConfigResponse
func (client *Client) GetPatrolConfig(namespace *string, request *GetPatrolConfigRequest) (_result *GetPatrolConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetPatrolConfigHeaders{}
	_result = &GetPatrolConfigResponse{}
	_body, _err := client.GetPatrolConfigWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details of an inspection report.
//
// Description:
//
// Retrieves the details of an inspection report.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill encapsulated by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param request - GetPatrolReportDetailRequest
//
// @param headers - GetPatrolReportDetailHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetPatrolReportDetailResponse
func (client *Client) GetPatrolReportDetailWithOptions(namespace *string, request *GetPatrolReportDetailRequest, headers *GetPatrolReportDetailHeaders, runtime *dara.RuntimeOptions) (_result *GetPatrolReportDetailResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Date) {
		query["date"] = request.Date
	}

	if !dara.IsNil(request.ReportId) {
		query["reportId"] = request.ReportId
	}

	if !dara.IsNil(request.Timezone) {
		query["timezone"] = request.Timezone
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetPatrolReportDetail"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/autopilot/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/patrol-reports/details"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetPatrolReportDetailResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of an inspection report.
//
// Description:
//
// Retrieves the details of an inspection report.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill encapsulated by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param request - GetPatrolReportDetailRequest
//
// @return GetPatrolReportDetailResponse
func (client *Client) GetPatrolReportDetail(namespace *string, request *GetPatrolReportDetailRequest) (_result *GetPatrolReportDetailResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetPatrolReportDetailHeaders{}
	_result = &GetPatrolReportDetailResponse{}
	_body, _err := client.GetPatrolReportDetailWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a pre-signed URL (preSignedUrl) for uploading files to Object Storage Service (OSS) and returns the storage path (jarUrl) of the uploaded file. This operation is used to upload resource files such as custom JAR packages.
//
// Description:
//
// After you call this operation to obtain the preSignedUrl (a one-time upload URL with temporary authentication) and the jarUrl (the storage path of the uploaded file for references in job definitions), use an HTTP PUT request to directly upload a local file to the preSignedUrl. The request does not require an AccessKey.
//
// Core Java SDK example (you can use any HTTP client for the upload. Apache HttpClient is used in this example):
//
// ```java
//
// // Step 1: Obtain the pre-signed upload URL and the file storage path.
//
// GetPreSignedUrlForPutObjectResponse response = client.getPreSignedUrlForPutObjectWithOptions(
//
//	"<namespace>",
//
//	new GetPreSignedUrlForPutObjectRequest().setFileName("<fileName>"),
//
//	new GetPreSignedUrlForPutObjectHeaders().setWorkspace("<workspace>"),
//
//	new RuntimeOptions());
//
// String preSignedUrl = response.getBody().getData().getPreSignedUrl();
//
// String jarUrl = response.getBody().getData().getJarUrl();
//
// // Step 2: Directly upload the local file to the pre-signed URL.
//
// try (CloseableHttpClient httpClient = HttpClients.createDefault()) {
//
//	HttpPut putRequest = new HttpPut(preSignedUrl);
//
//	putRequest.setEntity(new FileEntity(new File("<localFilePath>")));
//
//	httpClient.execute(putRequest);
//
// }
//
// // After the upload is complete, use the jarUrl to reference the file.
//
// ```
//
// @param request - GetPreSignedUrlForPutObjectRequest
//
// @param headers - GetPreSignedUrlForPutObjectHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetPreSignedUrlForPutObjectResponse
func (client *Client) GetPreSignedUrlForPutObjectWithOptions(namespace *string, request *GetPreSignedUrlForPutObjectRequest, headers *GetPreSignedUrlForPutObjectHeaders, runtime *dara.RuntimeOptions) (_result *GetPreSignedUrlForPutObjectResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FileName) {
		query["fileName"] = request.FileName
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetPreSignedUrlForPutObject"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/artifacts/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/getPreSignedUrlForPutObject"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetPreSignedUrlForPutObjectResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a pre-signed URL (preSignedUrl) for uploading files to Object Storage Service (OSS) and returns the storage path (jarUrl) of the uploaded file. This operation is used to upload resource files such as custom JAR packages.
//
// Description:
//
// After you call this operation to obtain the preSignedUrl (a one-time upload URL with temporary authentication) and the jarUrl (the storage path of the uploaded file for references in job definitions), use an HTTP PUT request to directly upload a local file to the preSignedUrl. The request does not require an AccessKey.
//
// Core Java SDK example (you can use any HTTP client for the upload. Apache HttpClient is used in this example):
//
// ```java
//
// // Step 1: Obtain the pre-signed upload URL and the file storage path.
//
// GetPreSignedUrlForPutObjectResponse response = client.getPreSignedUrlForPutObjectWithOptions(
//
//	"<namespace>",
//
//	new GetPreSignedUrlForPutObjectRequest().setFileName("<fileName>"),
//
//	new GetPreSignedUrlForPutObjectHeaders().setWorkspace("<workspace>"),
//
//	new RuntimeOptions());
//
// String preSignedUrl = response.getBody().getData().getPreSignedUrl();
//
// String jarUrl = response.getBody().getData().getJarUrl();
//
// // Step 2: Directly upload the local file to the pre-signed URL.
//
// try (CloseableHttpClient httpClient = HttpClients.createDefault()) {
//
//	HttpPut putRequest = new HttpPut(preSignedUrl);
//
//	putRequest.setEntity(new FileEntity(new File("<localFilePath>")));
//
//	httpClient.execute(putRequest);
//
// }
//
// // After the upload is complete, use the jarUrl to reference the file.
//
// ```
//
// @param request - GetPreSignedUrlForPutObjectRequest
//
// @return GetPreSignedUrlForPutObjectResponse
func (client *Client) GetPreSignedUrlForPutObject(namespace *string, request *GetPreSignedUrlForPutObjectRequest) (_result *GetPreSignedUrlForPutObjectResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetPreSignedUrlForPutObjectHeaders{}
	_result = &GetPreSignedUrlForPutObjectResponse{}
	_body, _err := client.GetPreSignedUrlForPutObjectWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the result of a pull operation by asynchronous ticket ID. The response includes the ticket status, pull success status, list of conflicting files, latest repository commit ID, and fault information encountered when applying changes to the draft.
//
// Description:
//
// Queries the result of a pull operation by asynchronous ticket ID. The response includes the ticket status, pull success status, list of conflicting files, latest repository commit ID, and fault information encountered when applying changes to the draft.
//
// > **AI/Agent invoke guide**: If you invoke this OpenAPI operation in automated scenarios such as AI assistants or Code Agents, install and use the [official platform encapsulation skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and invoke the operation directly, include the AlibabaCloud-Agent-Skills/custom identity in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param request - GetPullGitResultRequest
//
// @param headers - GetPullGitResultHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetPullGitResultResponse
func (client *Client) GetPullGitResultWithOptions(namespace *string, ticketId *string, request *GetPullGitResultRequest, headers *GetPullGitResultHeaders, runtime *dara.RuntimeOptions) (_result *GetPullGitResultResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetPullGitResult"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/git-operations/async-pull/tickets/" + dara.PercentEncode(dara.StringValue(ticketId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetPullGitResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the result of a pull operation by asynchronous ticket ID. The response includes the ticket status, pull success status, list of conflicting files, latest repository commit ID, and fault information encountered when applying changes to the draft.
//
// Description:
//
// Queries the result of a pull operation by asynchronous ticket ID. The response includes the ticket status, pull success status, list of conflicting files, latest repository commit ID, and fault information encountered when applying changes to the draft.
//
// > **AI/Agent invoke guide**: If you invoke this OpenAPI operation in automated scenarios such as AI assistants or Code Agents, install and use the [official platform encapsulation skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and invoke the operation directly, include the AlibabaCloud-Agent-Skills/custom identity in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param request - GetPullGitResultRequest
//
// @return GetPullGitResultResponse
func (client *Client) GetPullGitResult(namespace *string, ticketId *string, request *GetPullGitResultRequest) (_result *GetPullGitResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetPullGitResultHeaders{}
	_result = &GetPullGitResultResponse{}
	_body, _err := client.GetPullGitResultWithOptions(namespace, ticketId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the result of a push operation by using an asynchronous ticket ID, and returns the ticket status, whether the push is successful, the operation information, and the latest commit ID after the push is completed.
//
// Description:
//
// Queries the result of a push operation by using an asynchronous ticket ID, and returns the ticket status, whether the push is successful, the operation information, and the latest commit ID after the push is completed.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header to help the platform continuously improve support for AI and Agent scenarios.
//
// @param request - GetPushGitResultRequest
//
// @param headers - GetPushGitResultHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetPushGitResultResponse
func (client *Client) GetPushGitResultWithOptions(namespace *string, ticketId *string, request *GetPushGitResultRequest, headers *GetPushGitResultHeaders, runtime *dara.RuntimeOptions) (_result *GetPushGitResultResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetPushGitResult"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/git-operations/async-push/tickets/" + dara.PercentEncode(dara.StringValue(ticketId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetPushGitResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the result of a push operation by using an asynchronous ticket ID, and returns the ticket status, whether the push is successful, the operation information, and the latest commit ID after the push is completed.
//
// Description:
//
// Queries the result of a push operation by using an asynchronous ticket ID, and returns the ticket status, whether the push is successful, the operation information, and the latest commit ID after the push is completed.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header to help the platform continuously improve support for AI and Agent scenarios.
//
// @param request - GetPushGitResultRequest
//
// @return GetPushGitResultResponse
func (client *Client) GetPushGitResult(namespace *string, ticketId *string, request *GetPushGitResultRequest) (_result *GetPushGitResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetPushGitResultHeaders{}
	_result = &GetPushGitResultResponse{}
	_body, _err := client.GetPushGitResultWithOptions(namespace, ticketId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the result of a conflict resolution operation by using an asynchronous ticket ID, and returns the ticket status, whether the resolution is successful, operation information, and the fault messages when applying changes to the draft.
//
// Description:
//
// Queries the result of a conflict resolution operation by using an asynchronous ticket ID, and returns the ticket status, whether the resolution is successful, operation information, and the fault messages when applying changes to the draft.
//
// > **AI/Agent invoke guide**: If you invoke this OpenAPI operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill encapsulation provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and invoke the operation directly, include the AlibabaCloud-Agent-Skills/custom identity in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param request - GetResolveGitConflictResultRequest
//
// @param headers - GetResolveGitConflictResultHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetResolveGitConflictResultResponse
func (client *Client) GetResolveGitConflictResultWithOptions(namespace *string, ticketId *string, request *GetResolveGitConflictResultRequest, headers *GetResolveGitConflictResultHeaders, runtime *dara.RuntimeOptions) (_result *GetResolveGitConflictResultResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetResolveGitConflictResult"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/git-operations/async-resolve-conflict/tickets/" + dara.PercentEncode(dara.StringValue(ticketId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetResolveGitConflictResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the result of a conflict resolution operation by using an asynchronous ticket ID, and returns the ticket status, whether the resolution is successful, operation information, and the fault messages when applying changes to the draft.
//
// Description:
//
// Queries the result of a conflict resolution operation by using an asynchronous ticket ID, and returns the ticket status, whether the resolution is successful, operation information, and the fault messages when applying changes to the draft.
//
// > **AI/Agent invoke guide**: If you invoke this OpenAPI operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill encapsulation provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and invoke the operation directly, include the AlibabaCloud-Agent-Skills/custom identity in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param request - GetResolveGitConflictResultRequest
//
// @return GetResolveGitConflictResultResponse
func (client *Client) GetResolveGitConflictResult(namespace *string, ticketId *string, request *GetResolveGitConflictResultRequest) (_result *GetResolveGitConflictResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetResolveGitConflictResultHeaders{}
	_result = &GetResolveGitConflictResultResponse{}
	_body, _err := client.GetResolveGitConflictResultWithOptions(namespace, ticketId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details of savepoints and system checkpoints.
//
// Description:
//
// Retrieves the details of savepoints and system checkpoints.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param headers - GetSavepointHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSavepointResponse
func (client *Client) GetSavepointWithOptions(namespace *string, savepointId *string, headers *GetSavepointHeaders, runtime *dara.RuntimeOptions) (_result *GetSavepointResponse, _err error) {
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSavepoint"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/savepoints/" + dara.PercentEncode(dara.StringValue(savepointId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSavepointResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of savepoints and system checkpoints.
//
// Description:
//
// Retrieves the details of savepoints and system checkpoints.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @return GetSavepointResponse
func (client *Client) GetSavepoint(namespace *string, savepointId *string) (_result *GetSavepointResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetSavepointHeaders{}
	_result = &GetSavepointResponse{}
	_body, _err := client.GetSavepointWithOptions(namespace, savepointId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a session cluster.
//
// Description:
//
// Retrieves a session cluster.
//
// > **AI/Agent call guide**: If you call this API operation in automated scenarios such as AI assistants or code agents, we recommend that you install and use the [official skill encapsulated by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate an OpenAPI client to call the API operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param headers - GetSessionClusterHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSessionClusterResponse
func (client *Client) GetSessionClusterWithOptions(namespace *string, sessionClusterName *string, headers *GetSessionClusterHeaders, runtime *dara.RuntimeOptions) (_result *GetSessionClusterResponse, _err error) {
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSessionCluster"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/sessionclusters/" + dara.PercentEncode(dara.StringValue(sessionClusterName))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSessionClusterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a session cluster.
//
// Description:
//
// Retrieves a session cluster.
//
// > **AI/Agent call guide**: If you call this API operation in automated scenarios such as AI assistants or code agents, we recommend that you install and use the [official skill encapsulated by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate an OpenAPI client to call the API operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @return GetSessionClusterResponse
func (client *Client) GetSessionCluster(namespace *string, sessionClusterName *string) (_result *GetSessionClusterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetSessionClusterHeaders{}
	_result = &GetSessionClusterResponse{}
	_body, _err := client.GetSessionClusterWithOptions(namespace, sessionClusterName, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details of a created SQL query script.
//
// @param request - GetSqlFileRequest
//
// @param headers - GetSqlFileHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSqlFileResponse
func (client *Client) GetSqlFileWithOptions(namespace *string, sqlFileId *string, request *GetSqlFileRequest, headers *GetSqlFileHeaders, runtime *dara.RuntimeOptions) (_result *GetSqlFileResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSqlFile"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/sql-file/" + dara.PercentEncode(dara.StringValue(sqlFileId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSqlFileResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of a created SQL query script.
//
// @param request - GetSqlFileRequest
//
// @return GetSqlFileResponse
func (client *Client) GetSqlFile(namespace *string, sqlFileId *string, request *GetSqlFileRequest) (_result *GetSqlFileResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetSqlFileHeaders{}
	_result = &GetSqlFileResponse{}
	_body, _err := client.GetSqlFileWithOptions(namespace, sqlFileId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details of a specific table or the information of all tables in a database under a specified catalog.
//
// Description:
//
// Retrieves the details of a specific table or the information of all tables in a database under a specified catalog.
//
// > **AI/Agent invocation guide**: If you call this API operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill encapsulated by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent header of the request. This helps the platform continuously improve support for AI/Agent scenarios.
//
// @param request - GetTablesRequest
//
// @param headers - GetTablesHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetTablesResponse
func (client *Client) GetTablesWithOptions(namespace *string, catalogName *string, databaseName *string, request *GetTablesRequest, headers *GetTablesHeaders, runtime *dara.RuntimeOptions) (_result *GetTablesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.TableName) {
		query["tableName"] = request.TableName
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetTables"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/catalogs/" + dara.PercentEncode(dara.StringValue(catalogName)) + "/databases/" + dara.PercentEncode(dara.StringValue(databaseName)) + "/tables"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetTablesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of a specific table or the information of all tables in a database under a specified catalog.
//
// Description:
//
// Retrieves the details of a specific table or the information of all tables in a database under a specified catalog.
//
// > **AI/Agent invocation guide**: If you call this API operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill encapsulated by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent header of the request. This helps the platform continuously improve support for AI/Agent scenarios.
//
// @param request - GetTablesRequest
//
// @return GetTablesResponse
func (client *Client) GetTables(namespace *string, catalogName *string, databaseName *string, request *GetTablesRequest) (_result *GetTablesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetTablesHeaders{}
	_result = &GetTablesResponse{}
	_body, _err := client.GetTablesWithOptions(namespace, catalogName, databaseName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details of the JAR or Python file containing UDFs that you uploaded and created.
//
// Description:
//
// Retrieves the details of the JAR or Python file containing UDFs that you uploaded and created.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill encapsulated by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header to help the platform continuously improve support for AI/Agent scenarios.
//
// @param request - GetUdfArtifactsRequest
//
// @param headers - GetUdfArtifactsHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetUdfArtifactsResponse
func (client *Client) GetUdfArtifactsWithOptions(namespace *string, request *GetUdfArtifactsRequest, headers *GetUdfArtifactsHeaders, runtime *dara.RuntimeOptions) (_result *GetUdfArtifactsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.UdfArtifactName) {
		query["udfArtifactName"] = request.UdfArtifactName
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetUdfArtifacts"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/udfartifacts"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetUdfArtifactsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of the JAR or Python file containing UDFs that you uploaded and created.
//
// Description:
//
// Retrieves the details of the JAR or Python file containing UDFs that you uploaded and created.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill encapsulated by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header to help the platform continuously improve support for AI/Agent scenarios.
//
// @param request - GetUdfArtifactsRequest
//
// @return GetUdfArtifactsResponse
func (client *Client) GetUdfArtifacts(namespace *string, request *GetUdfArtifactsRequest) (_result *GetUdfArtifactsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetUdfArtifactsHeaders{}
	_result = &GetUdfArtifactsResponse{}
	_body, _err := client.GetUdfArtifactsWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the deep check results of a stream draft by ticket ID.
//
// Description:
//
// Queries the deep check results of a stream draft by ticket ID.
//
// > **AI/Agent invocation guide**: If you call this API in automated scenarios such as AI assistants or Code Agents, install and use the [official platform skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param headers - GetValidateDeploymentDraftResultHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetValidateDeploymentDraftResultResponse
func (client *Client) GetValidateDeploymentDraftResultWithOptions(namespace *string, ticketId *string, headers *GetValidateDeploymentDraftResultHeaders, runtime *dara.RuntimeOptions) (_result *GetValidateDeploymentDraftResultResponse, _err error) {
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetValidateDeploymentDraftResult"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/deployment-drafts/tickets/" + dara.PercentEncode(dara.StringValue(ticketId)) + "/async-validate"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetValidateDeploymentDraftResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the deep check results of a stream draft by ticket ID.
//
// Description:
//
// Queries the deep check results of a stream draft by ticket ID.
//
// > **AI/Agent invocation guide**: If you call this API in automated scenarios such as AI assistants or Code Agents, install and use the [official platform skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @return GetValidateDeploymentDraftResultResponse
func (client *Client) GetValidateDeploymentDraftResult(namespace *string, ticketId *string) (_result *GetValidateDeploymentDraftResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetValidateDeploymentDraftResultHeaders{}
	_result = &GetValidateDeploymentDraftResultResponse{}
	_body, _err := client.GetValidateDeploymentDraftResultWithOptions(namespace, ticketId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Dynamically updates the parameters or resources of a running job.
//
// Description:
//
// Dynamically updates the parameters or resources of a running job.
//
// > **AI/Agent invocation guide**: If you call this API operation in automated scenarios such as AI assistants or code agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate an OpenAPI client to call the API operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param headers - HotUpdateJobHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return HotUpdateJobResponse
func (client *Client) HotUpdateJobWithOptions(namespace *string, jobId *string, headers *HotUpdateJobHeaders, runtime *dara.RuntimeOptions) (_result *HotUpdateJobResponse, _err error) {
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("HotUpdateJob"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/jobs/" + dara.PercentEncode(dara.StringValue(jobId)) + "%3AhotUpdate"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &HotUpdateJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Dynamically updates the parameters or resources of a running job.
//
// Description:
//
// Dynamically updates the parameters or resources of a running job.
//
// > **AI/Agent invocation guide**: If you call this API operation in automated scenarios such as AI assistants or code agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate an OpenAPI client to call the API operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @return HotUpdateJobResponse
func (client *Client) HotUpdateJob(namespace *string, jobId *string) (_result *HotUpdateJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &HotUpdateJobHeaders{}
	_result = &HotUpdateJobResponse{}
	_body, _err := client.HotUpdateJobWithOptions(namespace, jobId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 提交 AI Function 执行请求
//
// Description:
//
// 每次提交创建一个新请求，重试不幂等。错误码 023708 表示提交结果未知，可使用返回的 data.requestId 与 data.dt 轮询查询；立即查询不到不代表写入失败。
//
// @param request - InvokeAiFunctionAsyncRequest
//
// @param headers - InvokeAiFunctionAsyncHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return InvokeAiFunctionAsyncResponse
func (client *Client) InvokeAiFunctionAsyncWithOptions(namespace *string, functionName *string, request *InvokeAiFunctionAsyncRequest, headers *InvokeAiFunctionAsyncHeaders, runtime *dara.RuntimeOptions) (_result *InvokeAiFunctionAsyncResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.FunctionVersion) {
		body["functionVersion"] = request.FunctionVersion
	}

	if !dara.IsNil(request.Inputs) {
		body["inputs"] = request.Inputs
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("InvokeAiFunctionAsync"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/aifunction/" + dara.PercentEncode(dara.StringValue(functionName)) + "/async-invoke"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &InvokeAiFunctionAsyncResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 提交 AI Function 执行请求
//
// Description:
//
// 每次提交创建一个新请求，重试不幂等。错误码 023708 表示提交结果未知，可使用返回的 data.requestId 与 data.dt 轮询查询；立即查询不到不代表写入失败。
//
// @param request - InvokeAiFunctionAsyncRequest
//
// @return InvokeAiFunctionAsyncResponse
func (client *Client) InvokeAiFunctionAsync(namespace *string, functionName *string, request *InvokeAiFunctionAsyncRequest) (_result *InvokeAiFunctionAsyncResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &InvokeAiFunctionAsyncHeaders{}
	_result = &InvokeAiFunctionAsyncResponse{}
	_body, _err := client.InvokeAiFunctionAsyncWithOptions(namespace, functionName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the Autopilot tuning history records.
//
// @param request - ListAutopilotTuningHistoriesRequest
//
// @param headers - ListAutopilotTuningHistoriesHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAutopilotTuningHistoriesResponse
func (client *Client) ListAutopilotTuningHistoriesWithOptions(namespace *string, deploymentId *string, request *ListAutopilotTuningHistoriesRequest, headers *ListAutopilotTuningHistoriesHeaders, runtime *dara.RuntimeOptions) (_result *ListAutopilotTuningHistoriesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EndTime) {
		query["endTime"] = request.EndTime
	}

	if !dara.IsNil(request.PageNumber) {
		query["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.StartTime) {
		query["startTime"] = request.StartTime
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.AcceptLanguage) {
		realHeaders["Accept-Language"] = dara.String(dara.ToString(dara.StringValue(headers.AcceptLanguage)))
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAutopilotTuningHistories"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/autopilot/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/deployments/" + dara.PercentEncode(dara.StringValue(deploymentId)) + "/tuninghistories"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAutopilotTuningHistoriesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the Autopilot tuning history records.
//
// @param request - ListAutopilotTuningHistoriesRequest
//
// @return ListAutopilotTuningHistoriesResponse
func (client *Client) ListAutopilotTuningHistories(namespace *string, deploymentId *string, request *ListAutopilotTuningHistoriesRequest) (_result *ListAutopilotTuningHistoriesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &ListAutopilotTuningHistoriesHeaders{}
	_result = &ListAutopilotTuningHistoriesResponse{}
	_body, _err := client.ListAutopilotTuningHistoriesWithOptions(namespace, deploymentId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of registered custom connectors.
//
// Description:
//
// Queries the list of registered custom connectors.
//
// > **AI/Agent invocation guide**: When calling this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header to help the platform continuously improve support for AI and agent scenarios.
//
// @param headers - ListCustomConnectorsHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListCustomConnectorsResponse
func (client *Client) ListCustomConnectorsWithOptions(namespace *string, headers *ListCustomConnectorsHeaders, runtime *dara.RuntimeOptions) (_result *ListCustomConnectorsResponse, _err error) {
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListCustomConnectors"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/connectors"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListCustomConnectorsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of registered custom connectors.
//
// Description:
//
// Queries the list of registered custom connectors.
//
// > **AI/Agent invocation guide**: When calling this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header to help the platform continuously improve support for AI and agent scenarios.
//
// @return ListCustomConnectorsResponse
func (client *Client) ListCustomConnectors(namespace *string) (_result *ListCustomConnectorsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &ListCustomConnectorsHeaders{}
	_result = &ListCustomConnectorsResponse{}
	_body, _err := client.ListCustomConnectorsWithOptions(namespace, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a list of custom roles in the specified project, excluding permission information.
//
// Description:
//
// Retrieves a list of custom roles in the specified project, excluding permission information.
//
// > **AI/Agent invocation guide**: If you call this API in automated scenarios such as AI assistants or code agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param request - ListCustomRolesRequest
//
// @param headers - ListCustomRolesHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListCustomRolesResponse
func (client *Client) ListCustomRolesWithOptions(namespace *string, request *ListCustomRolesRequest, headers *ListCustomRolesHeaders, runtime *dara.RuntimeOptions) (_result *ListCustomRolesResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListCustomRoles"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/gateway/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/rbac/custom-role"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListCustomRolesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of custom roles in the specified project, excluding permission information.
//
// Description:
//
// Retrieves a list of custom roles in the specified project, excluding permission information.
//
// > **AI/Agent invocation guide**: If you call this API in automated scenarios such as AI assistants or code agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param request - ListCustomRolesRequest
//
// @return ListCustomRolesResponse
func (client *Client) ListCustomRoles(namespace *string, request *ListCustomRolesRequest) (_result *ListCustomRolesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &ListCustomRolesHeaders{}
	_result = &ListCustomRolesResponse{}
	_body, _err := client.ListCustomRolesWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a list of SQL and data ingestion job drafts.
//
// Description:
//
// Retrieves a list of SQL and data ingestion job drafts.
//
// > **AI/Agent invocation guidelines**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, we recommend that you install and use the [official platform skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param request - ListDeploymentDraftsRequest
//
// @param headers - ListDeploymentDraftsHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDeploymentDraftsResponse
func (client *Client) ListDeploymentDraftsWithOptions(namespace *string, request *ListDeploymentDraftsRequest, headers *ListDeploymentDraftsHeaders, runtime *dara.RuntimeOptions) (_result *ListDeploymentDraftsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.PageIndex) {
		query["pageIndex"] = request.PageIndex
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDeploymentDrafts"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/deployment-drafts"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDeploymentDraftsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of SQL and data ingestion job drafts.
//
// Description:
//
// Retrieves a list of SQL and data ingestion job drafts.
//
// > **AI/Agent invocation guidelines**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, we recommend that you install and use the [official platform skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param request - ListDeploymentDraftsRequest
//
// @return ListDeploymentDraftsResponse
func (client *Client) ListDeploymentDrafts(namespace *string, request *ListDeploymentDraftsRequest) (_result *ListDeploymentDraftsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &ListDeploymentDraftsHeaders{}
	_result = &ListDeploymentDraftsResponse{}
	_body, _err := client.ListDeploymentDraftsWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a list of deployment targets for a job. A deployment target is a session cluster or a per-job cluster.
//
// Description:
//
// Retrieves a list of deployment targets for a job. A deployment target is a session cluster or a per-job cluster.
//
// > **AI/Agent invocation guidelines**: If you call this API in automated scenarios such as AI assistants or Code Agents, we recommend that you install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param request - ListDeploymentTargetsRequest
//
// @param headers - ListDeploymentTargetsHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDeploymentTargetsResponse
func (client *Client) ListDeploymentTargetsWithOptions(namespace *string, request *ListDeploymentTargetsRequest, headers *ListDeploymentTargetsHeaders, runtime *dara.RuntimeOptions) (_result *ListDeploymentTargetsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.PageIndex) {
		query["pageIndex"] = request.PageIndex
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDeploymentTargets"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/deployment-targets"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDeploymentTargetsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of deployment targets for a job. A deployment target is a session cluster or a per-job cluster.
//
// Description:
//
// Retrieves a list of deployment targets for a job. A deployment target is a session cluster or a per-job cluster.
//
// > **AI/Agent invocation guidelines**: If you call this API in automated scenarios such as AI assistants or Code Agents, we recommend that you install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param request - ListDeploymentTargetsRequest
//
// @return ListDeploymentTargetsResponse
func (client *Client) ListDeploymentTargets(namespace *string, request *ListDeploymentTargetsRequest) (_result *ListDeploymentTargetsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &ListDeploymentTargetsHeaders{}
	_result = &ListDeploymentTargetsResponse{}
	_body, _err := client.ListDeploymentTargetsWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves information about all deployed jobs.
//
// Description:
//
// Retrieves information about all deployed jobs.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - ListDeploymentsRequest
//
// @param headers - ListDeploymentsHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDeploymentsResponse
func (client *Client) ListDeploymentsWithOptions(namespace *string, request *ListDeploymentsRequest, headers *ListDeploymentsHeaders, runtime *dara.RuntimeOptions) (_result *ListDeploymentsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Creator) {
		query["creator"] = request.Creator
	}

	if !dara.IsNil(request.ExecutionMode) {
		query["executionMode"] = request.ExecutionMode
	}

	if !dara.IsNil(request.LabelKey) {
		query["labelKey"] = request.LabelKey
	}

	if !dara.IsNil(request.LabelValueArray) {
		query["labelValueArray"] = request.LabelValueArray
	}

	if !dara.IsNil(request.Modifier) {
		query["modifier"] = request.Modifier
	}

	if !dara.IsNil(request.Name) {
		query["name"] = request.Name
	}

	if !dara.IsNil(request.PageIndex) {
		query["pageIndex"] = request.PageIndex
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SortName) {
		query["sortName"] = request.SortName
	}

	if !dara.IsNil(request.Status) {
		query["status"] = request.Status
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDeployments"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/deployments"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDeploymentsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves information about all deployed jobs.
//
// Description:
//
// Retrieves information about all deployed jobs.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - ListDeploymentsRequest
//
// @return ListDeploymentsResponse
func (client *Client) ListDeployments(namespace *string, request *ListDeploymentsRequest) (_result *ListDeploymentsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &ListDeploymentsHeaders{}
	_result = &ListDeploymentsResponse{}
	_body, _err := client.ListDeploymentsWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 列出有编辑权限的项目空间。
//
// @param request - ListEditableNamespaceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListEditableNamespaceResponse
func (client *Client) ListEditableNamespaceWithOptions(request *ListEditableNamespaceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListEditableNamespaceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Namespace) {
		query["namespace"] = request.Namespace
	}

	if !dara.IsNil(request.PageIndex) {
		query["pageIndex"] = request.PageIndex
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["workspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListEditableNamespace"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/gateway/v2/namespaces/editable"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListEditableNamespaceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 列出有编辑权限的项目空间。
//
// @param request - ListEditableNamespaceRequest
//
// @return ListEditableNamespaceResponse
func (client *Client) ListEditableNamespace(request *ListEditableNamespaceRequest) (_result *ListEditableNamespaceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListEditableNamespaceResponse{}
	_body, _err := client.ListEditableNamespaceWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a list of DPI engine versions supported by the system.
//
// Description:
//
// Retrieves a list of DPI engine versions supported by the system.
//
// > **AI/Agent invocation guidelines**: If you invoke this API operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill encapsulation provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to invoke the API operation directly, include the AlibabaCloud-Agent-Skills/custom identity in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param headers - ListEngineVersionMetadataHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListEngineVersionMetadataResponse
func (client *Client) ListEngineVersionMetadataWithOptions(headers *ListEngineVersionMetadataHeaders, runtime *dara.RuntimeOptions) (_result *ListEngineVersionMetadataResponse, _err error) {
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListEngineVersionMetadata"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/engine-version-meta.json"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListEngineVersionMetadataResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of DPI engine versions supported by the system.
//
// Description:
//
// Retrieves a list of DPI engine versions supported by the system.
//
// > **AI/Agent invocation guidelines**: If you invoke this API operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill encapsulation provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to invoke the API operation directly, include the AlibabaCloud-Agent-Skills/custom identity in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @return ListEngineVersionMetadataResponse
func (client *Client) ListEngineVersionMetadata() (_result *ListEngineVersionMetadataResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &ListEngineVersionMetadataHeaders{}
	_result = &ListEngineVersionMetadataResponse{}
	_body, _err := client.ListEngineVersionMetadataWithOptions(headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves information about all job instances of a deployed job.
//
// Description:
//
// Retrieves information about all job instances of a deployed job.
//
// > **AI/Agent invocation guide**: When calling this API in automated scenarios such as AI assistants or code agents, install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header to help the platform continuously improve support for AI and agent scenarios.
//
// @param request - ListJobsRequest
//
// @param headers - ListJobsHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListJobsResponse
func (client *Client) ListJobsWithOptions(namespace *string, request *ListJobsRequest, headers *ListJobsHeaders, runtime *dara.RuntimeOptions) (_result *ListJobsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DeploymentId) {
		query["deploymentId"] = request.DeploymentId
	}

	if !dara.IsNil(request.PageIndex) {
		query["pageIndex"] = request.PageIndex
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SortName) {
		query["sortName"] = request.SortName
	}

	if !dara.IsNil(request.SortOrder) {
		query["sortOrder"] = request.SortOrder
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListJobs"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/jobs"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListJobsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves information about all job instances of a deployed job.
//
// Description:
//
// Retrieves information about all job instances of a deployed job.
//
// > **AI/Agent invocation guide**: When calling this API in automated scenarios such as AI assistants or code agents, install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header to help the platform continuously improve support for AI and agent scenarios.
//
// @param request - ListJobsRequest
//
// @return ListJobsResponse
func (client *Client) ListJobs(namespace *string, request *ListJobsRequest) (_result *ListJobsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &ListJobsHeaders{}
	_result = &ListJobsResponse{}
	_body, _err := client.ListJobsWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the mapping between user UIDs and authorizations in a specific project.
//
// Description:
//
// Queries the mapping between user UIDs and authorizations in a specific project.
//
// > **AI/Agent invocation guide**: If you call this API in automated scenarios such as AI assistants or code agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the API client and call the API directly, include the `AlibabaCloud-Agent-Skills/custom` identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param request - ListMembersRequest
//
// @param headers - ListMembersHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListMembersResponse
func (client *Client) ListMembersWithOptions(namespace *string, request *ListMembersRequest, headers *ListMembersHeaders, runtime *dara.RuntimeOptions) (_result *ListMembersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.PageIndex) {
		query["pageIndex"] = request.PageIndex
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListMembers"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/gateway/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/members"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListMembersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the mapping between user UIDs and authorizations in a specific project.
//
// Description:
//
// Queries the mapping between user UIDs and authorizations in a specific project.
//
// > **AI/Agent invocation guide**: If you call this API in automated scenarios such as AI assistants or code agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the API client and call the API directly, include the `AlibabaCloud-Agent-Skills/custom` identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param request - ListMembersRequest
//
// @return ListMembersResponse
func (client *Client) ListMembers(namespace *string, request *ListMembersRequest) (_result *ListMembersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &ListMembersHeaders{}
	_result = &ListMembersResponse{}
	_body, _err := client.ListMembersWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries inspection reports.
//
// Description:
//
// Queries inspection reports.
//
// > **AI/Agent invocation guide**: If you invoke this API operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and invoke the API operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - ListPatrolReportsRequest
//
// @param headers - ListPatrolReportsHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListPatrolReportsResponse
func (client *Client) ListPatrolReportsWithOptions(namespace *string, request *ListPatrolReportsRequest, headers *ListPatrolReportsHeaders, runtime *dara.RuntimeOptions) (_result *ListPatrolReportsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EndDate) {
		query["endDate"] = request.EndDate
	}

	if !dara.IsNil(request.Page) {
		query["page"] = request.Page
	}

	if !dara.IsNil(request.ScopeType) {
		query["scopeType"] = request.ScopeType
	}

	if !dara.IsNil(request.Size) {
		query["size"] = request.Size
	}

	if !dara.IsNil(request.StartDate) {
		query["startDate"] = request.StartDate
	}

	if !dara.IsNil(request.Status) {
		query["status"] = request.Status
	}

	if !dara.IsNil(request.TriggerType) {
		query["triggerType"] = request.TriggerType
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListPatrolReports"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/autopilot/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/patrol-reports"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListPatrolReportsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries inspection reports.
//
// Description:
//
// Queries inspection reports.
//
// > **AI/Agent invocation guide**: If you invoke this API operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and invoke the API operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - ListPatrolReportsRequest
//
// @return ListPatrolReportsResponse
func (client *Client) ListPatrolReports(namespace *string, request *ListPatrolReportsRequest) (_result *ListPatrolReportsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &ListPatrolReportsHeaders{}
	_result = &ListPatrolReportsResponse{}
	_body, _err := client.ListPatrolReportsWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the list of all active access policy items in the current workspace.
//
// Description:
//
// Retrieves the list of all active access policy items in the current workspace.
//
// > **AI/Agent invoke guide**: If you invoke this API in automated scenarios such as AI assistants or Code Agents, install and use the [official skill encapsulation provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and invoke the API directly, include the AlibabaCloud-Agent-Skills/custom identity in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - ListPoliciesRequest
//
// @param headers - ListPoliciesHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListPoliciesResponse
func (client *Client) ListPoliciesWithOptions(request *ListPoliciesRequest, headers *ListPoliciesHeaders, runtime *dara.RuntimeOptions) (_result *ListPoliciesResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListPolicies"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/gateway/v2/rbac/policies"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListPoliciesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the list of all active access policy items in the current workspace.
//
// Description:
//
// Retrieves the list of all active access policy items in the current workspace.
//
// > **AI/Agent invoke guide**: If you invoke this API in automated scenarios such as AI assistants or Code Agents, install and use the [official skill encapsulation provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and invoke the API directly, include the AlibabaCloud-Agent-Skills/custom identity in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - ListPoliciesRequest
//
// @return ListPoliciesResponse
func (client *Client) ListPolicies(request *ListPoliciesRequest) (_result *ListPoliciesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &ListPoliciesHeaders{}
	_result = &ListPoliciesResponse{}
	_body, _err := client.ListPoliciesWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a list of job snapshots.
//
// Description:
//
// Retrieves a list of job snapshots.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [officially encapsulated skill of the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call it directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header to help the platform continuously improve support for AI and agent scenarios.
//
// @param request - ListSavepointsRequest
//
// @param headers - ListSavepointsHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListSavepointsResponse
func (client *Client) ListSavepointsWithOptions(namespace *string, request *ListSavepointsRequest, headers *ListSavepointsHeaders, runtime *dara.RuntimeOptions) (_result *ListSavepointsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DeploymentId) {
		query["deploymentId"] = request.DeploymentId
	}

	if !dara.IsNil(request.JobId) {
		query["jobId"] = request.JobId
	}

	if !dara.IsNil(request.PageIndex) {
		query["pageIndex"] = request.PageIndex
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListSavepoints"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/savepoints"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListSavepointsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of job snapshots.
//
// Description:
//
// Retrieves a list of job snapshots.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [officially encapsulated skill of the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call it directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header to help the platform continuously improve support for AI and agent scenarios.
//
// @param request - ListSavepointsRequest
//
// @return ListSavepointsResponse
func (client *Client) ListSavepoints(namespace *string, request *ListSavepointsRequest) (_result *ListSavepointsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &ListSavepointsHeaders{}
	_result = &ListSavepointsResponse{}
	_body, _err := client.ListSavepointsWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists scheduled plans.
//
// @param request - ListScheduledPlanRequest
//
// @param headers - ListScheduledPlanHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListScheduledPlanResponse
func (client *Client) ListScheduledPlanWithOptions(namespace *string, request *ListScheduledPlanRequest, headers *ListScheduledPlanHeaders, runtime *dara.RuntimeOptions) (_result *ListScheduledPlanResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DeploymentId) {
		query["deploymentId"] = request.DeploymentId
	}

	if !dara.IsNil(request.PageIndex) {
		query["pageIndex"] = request.PageIndex
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListScheduledPlan"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/scheduled-plans"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListScheduledPlanResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists scheduled plans.
//
// @param request - ListScheduledPlanRequest
//
// @return ListScheduledPlanResponse
func (client *Client) ListScheduledPlan(namespace *string, request *ListScheduledPlanRequest) (_result *ListScheduledPlanResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &ListScheduledPlanHeaders{}
	_result = &ListScheduledPlanResponse{}
	_body, _err := client.ListScheduledPlanWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the execution history of scheduled plans.
//
// @param request - ListScheduledPlanExecutedHistoryRequest
//
// @param headers - ListScheduledPlanExecutedHistoryHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListScheduledPlanExecutedHistoryResponse
func (client *Client) ListScheduledPlanExecutedHistoryWithOptions(namespace *string, request *ListScheduledPlanExecutedHistoryRequest, headers *ListScheduledPlanExecutedHistoryHeaders, runtime *dara.RuntimeOptions) (_result *ListScheduledPlanExecutedHistoryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DeploymentId) {
		query["deploymentId"] = request.DeploymentId
	}

	if !dara.IsNil(request.Origin) {
		query["origin"] = request.Origin
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListScheduledPlanExecutedHistory"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/job-resource-upgradings"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListScheduledPlanExecutedHistoryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the execution history of scheduled plans.
//
// @param request - ListScheduledPlanExecutedHistoryRequest
//
// @return ListScheduledPlanExecutedHistoryResponse
func (client *Client) ListScheduledPlanExecutedHistory(namespace *string, request *ListScheduledPlanExecutedHistoryRequest) (_result *ListScheduledPlanExecutedHistoryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &ListScheduledPlanExecutedHistoryHeaders{}
	_result = &ListScheduledPlanExecutedHistoryResponse{}
	_body, _err := client.ListScheduledPlanExecutedHistoryWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a list of session clusters.
//
// Description:
//
// Retrieves a list of session clusters.
//
// > **AI/Agent invocation guide**: If you call this API in automated scenarios such as AI assistants or code agents, install and use the [official platform skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the API client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header to help the platform continuously improve support for AI and agent scenarios.
//
// @param headers - ListSessionClustersHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListSessionClustersResponse
func (client *Client) ListSessionClustersWithOptions(namespace *string, headers *ListSessionClustersHeaders, runtime *dara.RuntimeOptions) (_result *ListSessionClustersResponse, _err error) {
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListSessionClusters"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/sessionclusters"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListSessionClustersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of session clusters.
//
// Description:
//
// Retrieves a list of session clusters.
//
// > **AI/Agent invocation guide**: If you call this API in automated scenarios such as AI assistants or code agents, install and use the [official platform skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the API client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header to help the platform continuously improve support for AI and agent scenarios.
//
// @return ListSessionClustersResponse
func (client *Client) ListSessionClusters(namespace *string) (_result *ListSessionClustersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &ListSessionClustersHeaders{}
	_result = &ListSessionClustersResponse{}
	_body, _err := client.ListSessionClustersWithOptions(namespace, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a list of SQL query scripts in a project. Supports fuzzy matching by script name and filtering by parent folder.
//
// @param request - ListSqlFilesRequest
//
// @param headers - ListSqlFilesHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListSqlFilesResponse
func (client *Client) ListSqlFilesWithOptions(namespace *string, request *ListSqlFilesRequest, headers *ListSqlFilesHeaders, runtime *dara.RuntimeOptions) (_result *ListSqlFilesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FuzzySqlFileName) {
		query["fuzzySqlFileName"] = request.FuzzySqlFileName
	}

	if !dara.IsNil(request.ParentId) {
		query["parentId"] = request.ParentId
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListSqlFiles"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/sql-file"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListSqlFilesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of SQL query scripts in a project. Supports fuzzy matching by script name and filtering by parent folder.
//
// @param request - ListSqlFilesRequest
//
// @return ListSqlFilesResponse
func (client *Client) ListSqlFiles(namespace *string, request *ListSqlFilesRequest) (_result *ListSqlFilesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &ListSqlFilesHeaders{}
	_result = &ListSqlFilesResponse{}
	_body, _err := client.ListSqlFilesWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a list of uploaded artifacts in a project workspace, including the file name, remark, creation time, and storage URI.
//
// @param request - ListUploadedArtifactsRequest
//
// @param headers - ListUploadedArtifactsHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListUploadedArtifactsResponse
func (client *Client) ListUploadedArtifactsWithOptions(namespace *string, request *ListUploadedArtifactsRequest, headers *ListUploadedArtifactsHeaders, runtime *dara.RuntimeOptions) (_result *ListUploadedArtifactsResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListUploadedArtifacts"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/artifacts/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/artifacts"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListUploadedArtifactsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of uploaded artifacts in a project workspace, including the file name, remark, creation time, and storage URI.
//
// @param request - ListUploadedArtifactsRequest
//
// @return ListUploadedArtifactsResponse
func (client *Client) ListUploadedArtifacts(namespace *string, request *ListUploadedArtifactsRequest) (_result *ListUploadedArtifactsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &ListUploadedArtifactsHeaders{}
	_result = &ListUploadedArtifactsResponse{}
	_body, _err := client.ListUploadedArtifactsWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a list of variables.
//
// Description:
//
// Retrieves a list of variables.
//
// > **AI/Agent call guidelines**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call it directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param request - ListVariablesRequest
//
// @param headers - ListVariablesHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListVariablesResponse
func (client *Client) ListVariablesWithOptions(namespace *string, request *ListVariablesRequest, headers *ListVariablesHeaders, runtime *dara.RuntimeOptions) (_result *ListVariablesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.PageIndex) {
		query["pageIndex"] = request.PageIndex
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListVariables"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/variables"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListVariablesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of variables.
//
// Description:
//
// Retrieves a list of variables.
//
// > **AI/Agent call guidelines**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call it directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param request - ListVariablesRequest
//
// @return ListVariablesResponse
func (client *Client) ListVariables(namespace *string, request *ListVariablesRequest) (_result *ListVariablesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &ListVariablesHeaders{}
	_result = &ListVariablesResponse{}
	_body, _err := client.ListVariablesWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Pulls the latest changes from a remote Git repository asynchronously and merges them with local draft changes. Returns an asynchronous ticket ID. You can call GetPullGitResult to query the pull result.
//
// Description:
//
// Pulls the latest changes from a remote Git repository asynchronously and merges them with local draft changes. Returns an asynchronous ticket ID. You can call GetPullGitResult to query the pull result.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - PullGitAsyncRequest
//
// @param headers - PullGitAsyncHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return PullGitAsyncResponse
func (client *Client) PullGitAsyncWithOptions(namespace *string, request *PullGitAsyncRequest, headers *PullGitAsyncHeaders, runtime *dara.RuntimeOptions) (_result *PullGitAsyncResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("PullGitAsync"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/git-operations/async-pull"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &PullGitAsyncResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Pulls the latest changes from a remote Git repository asynchronously and merges them with local draft changes. Returns an asynchronous ticket ID. You can call GetPullGitResult to query the pull result.
//
// Description:
//
// Pulls the latest changes from a remote Git repository asynchronously and merges them with local draft changes. Returns an asynchronous ticket ID. You can call GetPullGitResult to query the pull result.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - PullGitAsyncRequest
//
// @return PullGitAsyncResponse
func (client *Client) PullGitAsync(namespace *string, request *PullGitAsyncRequest) (_result *PullGitAsyncResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &PullGitAsyncHeaders{}
	_result = &PullGitAsyncResponse{}
	_body, _err := client.PullGitAsyncWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Pushes local draft changes of a project workspace to a remote Git repository asynchronously with a specified commit message, and returns an asynchronous ticket ID. You can call GetPushGitResult to query the push result.
//
// Description:
//
// Pushes local draft changes of a project workspace to a remote Git repository asynchronously with a specified commit message, and returns an asynchronous ticket ID. You can call GetPushGitResult to query the push result.
//
// > **AI/Agent invocation guidelines**: If you call this API operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param request - PushGitAsyncRequest
//
// @param headers - PushGitAsyncHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return PushGitAsyncResponse
func (client *Client) PushGitAsyncWithOptions(namespace *string, request *PushGitAsyncRequest, headers *PushGitAsyncHeaders, runtime *dara.RuntimeOptions) (_result *PushGitAsyncResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.CommitMessage) {
		body["commitMessage"] = request.CommitMessage
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("PushGitAsync"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/git-operations/async-push"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &PushGitAsyncResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Pushes local draft changes of a project workspace to a remote Git repository asynchronously with a specified commit message, and returns an asynchronous ticket ID. You can call GetPushGitResult to query the push result.
//
// Description:
//
// Pushes local draft changes of a project workspace to a remote Git repository asynchronously with a specified commit message, and returns an asynchronous ticket ID. You can call GetPushGitResult to query the push result.
//
// > **AI/Agent invocation guidelines**: If you call this API operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param request - PushGitAsyncRequest
//
// @return PushGitAsyncResponse
func (client *Client) PushGitAsync(namespace *string, request *PushGitAsyncRequest) (_result *PushGitAsyncResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &PushGitAsyncHeaders{}
	_result = &PushGitAsyncResponse{}
	_body, _err := client.PushGitAsyncWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Registers a custom connector in a project. The registered custom connector can be used in SQL.
//
// Description:
//
// Registers a custom connector in a project. The registered custom connector can be used in SQL.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI operation in automated scenarios such as AI assistants or Code Agents, we recommend that you install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent header of the request. This helps the platform continuously improve support for AI/Agent scenarios.
//
// @param request - RegisterCustomConnectorRequest
//
// @param headers - RegisterCustomConnectorHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RegisterCustomConnectorResponse
func (client *Client) RegisterCustomConnectorWithOptions(namespace *string, request *RegisterCustomConnectorRequest, headers *RegisterCustomConnectorHeaders, runtime *dara.RuntimeOptions) (_result *RegisterCustomConnectorResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.JarUrl) {
		query["jarUrl"] = request.JarUrl
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RegisterCustomConnector"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/connectors%3Aregister"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &RegisterCustomConnectorResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Registers a custom connector in a project. The registered custom connector can be used in SQL.
//
// Description:
//
// Registers a custom connector in a project. The registered custom connector can be used in SQL.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI operation in automated scenarios such as AI assistants or Code Agents, we recommend that you install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent header of the request. This helps the platform continuously improve support for AI/Agent scenarios.
//
// @param request - RegisterCustomConnectorRequest
//
// @return RegisterCustomConnectorResponse
func (client *Client) RegisterCustomConnector(namespace *string, request *RegisterCustomConnectorRequest) (_result *RegisterCustomConnectorResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &RegisterCustomConnectorHeaders{}
	_result = &RegisterCustomConnectorResponse{}
	_body, _err := client.RegisterCustomConnectorWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Registers one or more user-defined functions parsed from an existing user-defined function file for use in SQL statements.
//
// Description:
//
// Registers one or more user-defined functions parsed from an existing user-defined function file for use in SQL statements.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, we recommend that you install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - RegisterUdfFunctionRequest
//
// @param headers - RegisterUdfFunctionHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RegisterUdfFunctionResponse
func (client *Client) RegisterUdfFunctionWithOptions(namespace *string, request *RegisterUdfFunctionRequest, headers *RegisterUdfFunctionHeaders, runtime *dara.RuntimeOptions) (_result *RegisterUdfFunctionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClassName) {
		query["className"] = request.ClassName
	}

	if !dara.IsNil(request.FunctionName) {
		query["functionName"] = request.FunctionName
	}

	if !dara.IsNil(request.UdfArtifactName) {
		query["udfArtifactName"] = request.UdfArtifactName
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RegisterUdfFunction"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/udfartifacts/function%3AregisterUdfFunction"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &RegisterUdfFunctionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Registers one or more user-defined functions parsed from an existing user-defined function file for use in SQL statements.
//
// Description:
//
// Registers one or more user-defined functions parsed from an existing user-defined function file for use in SQL statements.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, we recommend that you install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - RegisterUdfFunctionRequest
//
// @return RegisterUdfFunctionResponse
func (client *Client) RegisterUdfFunction(namespace *string, request *RegisterUdfFunctionRequest) (_result *RegisterUdfFunctionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &RegisterUdfFunctionHeaders{}
	_result = &RegisterUdfFunctionResponse{}
	_body, _err := client.RegisterUdfFunctionWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits the resolved content of conflicting files and asynchronously pulls remote changes. Returns an asynchronous ticket ID that can be used to query the result by calling GetResolveGitConflictResult.
//
// Description:
//
// Submits the resolved content of conflicting files and asynchronously pulls remote changes. Returns an asynchronous ticket ID that can be used to query the result by calling GetResolveGitConflictResult.
//
// > **AI/Agent invocation guidelines**: If you call this API operation in automated scenarios such as AI assistants or Code Agents, install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - ResolveGitConflictAsyncRequest
//
// @param headers - ResolveGitConflictAsyncHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ResolveGitConflictAsyncResponse
func (client *Client) ResolveGitConflictAsyncWithOptions(namespace *string, request *ResolveGitConflictAsyncRequest, headers *ResolveGitConflictAsyncHeaders, runtime *dara.RuntimeOptions) (_result *ResolveGitConflictAsyncResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Conflicts) {
		body["conflicts"] = request.Conflicts
	}

	if !dara.IsNil(request.LatestCommitId) {
		body["latestCommitId"] = request.LatestCommitId
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ResolveGitConflictAsync"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/git-operations/async-resolve-conflict"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ResolveGitConflictAsyncResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits the resolved content of conflicting files and asynchronously pulls remote changes. Returns an asynchronous ticket ID that can be used to query the result by calling GetResolveGitConflictResult.
//
// Description:
//
// Submits the resolved content of conflicting files and asynchronously pulls remote changes. Returns an asynchronous ticket ID that can be used to query the result by calling GetResolveGitConflictResult.
//
// > **AI/Agent invocation guidelines**: If you call this API operation in automated scenarios such as AI assistants or Code Agents, install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - ResolveGitConflictAsyncRequest
//
// @return ResolveGitConflictAsyncResponse
func (client *Client) ResolveGitConflictAsync(namespace *string, request *ResolveGitConflictAsyncRequest) (_result *ResolveGitConflictAsyncResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &ResolveGitConflictAsyncHeaders{}
	_result = &ResolveGitConflictAsyncResponse{}
	_body, _err := client.ResolveGitConflictAsyncWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Deprecated: OpenAPI StartJob is deprecated
//
// Summary:
//
// Creates and starts a job instance.
//
// @param request - StartJobRequest
//
// @param headers - StartJobHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StartJobResponse
func (client *Client) StartJobWithOptions(namespace *string, request *StartJobRequest, headers *StartJobHeaders, runtime *dara.RuntimeOptions) (_result *StartJobResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(request.Body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("StartJob"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/jobs"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &StartJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Deprecated: OpenAPI StartJob is deprecated
//
// Summary:
//
// Creates and starts a job instance.
//
// @param request - StartJobRequest
//
// @return StartJobResponse
// Deprecated
func (client *Client) StartJob(namespace *string, request *StartJobRequest) (_result *StartJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &StartJobHeaders{}
	_result = &StartJobResponse{}
	_body, _err := client.StartJobWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Starts a job instance.
//
// Description:
//
// Starts a job instance.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call it directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header to help the platform continuously improve support for AI and Agent scenarios.
//
// @param request - StartJobWithParamsRequest
//
// @param headers - StartJobWithParamsHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StartJobWithParamsResponse
func (client *Client) StartJobWithParamsWithOptions(namespace *string, request *StartJobWithParamsRequest, headers *StartJobWithParamsHeaders, runtime *dara.RuntimeOptions) (_result *StartJobWithParamsResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(request.Body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("StartJobWithParams"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/jobs%3Astart"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &StartJobWithParamsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Starts a job instance.
//
// Description:
//
// Starts a job instance.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call it directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header to help the platform continuously improve support for AI and Agent scenarios.
//
// @param request - StartJobWithParamsRequest
//
// @return StartJobWithParamsResponse
func (client *Client) StartJobWithParams(namespace *string, request *StartJobWithParamsRequest) (_result *StartJobWithParamsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &StartJobWithParamsHeaders{}
	_result = &StartJobWithParamsResponse{}
	_body, _err := client.StartJobWithParamsWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Starts a session cluster.
//
// Description:
//
// Starts a session cluster.
//
// > **AI/Agent invocation guidelines**: If you invoke this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and invoke the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header to help the platform continuously improve support for AI and agent scenarios.
//
// @param headers - StartSessionClusterHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StartSessionClusterResponse
func (client *Client) StartSessionClusterWithOptions(namespace *string, sessionClusterName *string, headers *StartSessionClusterHeaders, runtime *dara.RuntimeOptions) (_result *StartSessionClusterResponse, _err error) {
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("StartSessionCluster"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/sessionclusters/" + dara.PercentEncode(dara.StringValue(sessionClusterName)) + "%3Astart"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &StartSessionClusterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Starts a session cluster.
//
// Description:
//
// Starts a session cluster.
//
// > **AI/Agent invocation guidelines**: If you invoke this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and invoke the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header to help the platform continuously improve support for AI and agent scenarios.
//
// @return StartSessionClusterResponse
func (client *Client) StartSessionCluster(namespace *string, sessionClusterName *string) (_result *StartSessionClusterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &StartSessionClusterHeaders{}
	_result = &StartSessionClusterResponse{}
	_body, _err := client.StartSessionClusterWithOptions(namespace, sessionClusterName, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Executes an SQL data query script task.
//
// @param request - StartSqlExecutionRequest
//
// @param headers - StartSqlExecutionHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StartSqlExecutionResponse
func (client *Client) StartSqlExecutionWithOptions(namespace *string, request *StartSqlExecutionRequest, headers *StartSqlExecutionHeaders, runtime *dara.RuntimeOptions) (_result *StartSqlExecutionResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(request.Body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("StartSqlExecution"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/sql-execution"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &StartSqlExecutionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Executes an SQL data query script task.
//
// @param request - StartSqlExecutionRequest
//
// @return StartSqlExecutionResponse
func (client *Client) StartSqlExecution(namespace *string, request *StartSqlExecutionRequest) (_result *StartSqlExecutionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &StartSqlExecutionHeaders{}
	_result = &StartSqlExecutionResponse{}
	_body, _err := client.StartSqlExecutionWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Stops the scheduled plan of an application.
//
// @param headers - StopApplyScheduledPlanHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StopApplyScheduledPlanResponse
func (client *Client) StopApplyScheduledPlanWithOptions(namespace *string, scheduledPlanId *string, headers *StopApplyScheduledPlanHeaders, runtime *dara.RuntimeOptions) (_result *StopApplyScheduledPlanResponse, _err error) {
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("StopApplyScheduledPlan"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/scheduled-plans/" + dara.PercentEncode(dara.StringValue(scheduledPlanId)) + "%3Astop"),
		Method:      dara.String("PATCH"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &StopApplyScheduledPlanResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Stops the scheduled plan of an application.
//
// @return StopApplyScheduledPlanResponse
func (client *Client) StopApplyScheduledPlan(namespace *string, scheduledPlanId *string) (_result *StopApplyScheduledPlanResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &StopApplyScheduledPlanHeaders{}
	_result = &StopApplyScheduledPlanResponse{}
	_body, _err := client.StopApplyScheduledPlanWithOptions(namespace, scheduledPlanId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Stops a job instance.
//
// Description:
//
// Stops a job instance.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param request - StopJobRequest
//
// @param headers - StopJobHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StopJobResponse
func (client *Client) StopJobWithOptions(namespace *string, jobId *string, request *StopJobRequest, headers *StopJobHeaders, runtime *dara.RuntimeOptions) (_result *StopJobResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(request.Body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("StopJob"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/jobs/" + dara.PercentEncode(dara.StringValue(jobId)) + "%3Astop"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &StopJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Stops a job instance.
//
// Description:
//
// Stops a job instance.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param request - StopJobRequest
//
// @return StopJobResponse
func (client *Client) StopJob(namespace *string, jobId *string, request *StopJobRequest) (_result *StopJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &StopJobHeaders{}
	_result = &StopJobResponse{}
	_body, _err := client.StopJobWithOptions(namespace, jobId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Stops the most recently started job instance of a deployment.
//
// Description:
//
// Stops the most recently started job instance of a deployment.
//
// You only need to pass the deployment ID (deploymentId) to locate the target instance. Each time a deployment is started, a new instance ID (jobId) is generated, while the deployment ID remains unchanged. The instance operated by this API is the most recently started instance of the deployment at the time of the request. The stop behavior is exactly the same as calling StopJob with the instance ID (jobId).
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or code agents, install and use the [official platform skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent invocation scenarios.
//
// @param request - StopLatestJobRequest
//
// @param headers - StopLatestJobHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StopLatestJobResponse
func (client *Client) StopLatestJobWithOptions(namespace *string, deploymentId *string, request *StopLatestJobRequest, headers *StopLatestJobHeaders, runtime *dara.RuntimeOptions) (_result *StopLatestJobResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(request.Body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("StopLatestJob"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/deployments/" + dara.PercentEncode(dara.StringValue(deploymentId)) + "/latest-job/stop"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &StopLatestJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Stops the most recently started job instance of a deployment.
//
// Description:
//
// Stops the most recently started job instance of a deployment.
//
// You only need to pass the deployment ID (deploymentId) to locate the target instance. Each time a deployment is started, a new instance ID (jobId) is generated, while the deployment ID remains unchanged. The instance operated by this API is the most recently started instance of the deployment at the time of the request. The stop behavior is exactly the same as calling StopJob with the instance ID (jobId).
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or code agents, install and use the [official platform skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent invocation scenarios.
//
// @param request - StopLatestJobRequest
//
// @return StopLatestJobResponse
func (client *Client) StopLatestJob(namespace *string, deploymentId *string, request *StopLatestJobRequest) (_result *StopLatestJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &StopLatestJobHeaders{}
	_result = &StopLatestJobResponse{}
	_body, _err := client.StopLatestJobWithOptions(namespace, deploymentId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Stops a session cluster.
//
// Description:
//
// Stops a session cluster.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill encapsulated by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param headers - StopSessionClusterHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StopSessionClusterResponse
func (client *Client) StopSessionClusterWithOptions(namespace *string, sessionClusterName *string, headers *StopSessionClusterHeaders, runtime *dara.RuntimeOptions) (_result *StopSessionClusterResponse, _err error) {
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("StopSessionCluster"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/sessionclusters/" + dara.PercentEncode(dara.StringValue(sessionClusterName)) + "%3Astop"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &StopSessionClusterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Stops a session cluster.
//
// Description:
//
// Stops a session cluster.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill encapsulated by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @return StopSessionClusterResponse
func (client *Client) StopSessionCluster(namespace *string, sessionClusterName *string) (_result *StopSessionClusterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &StopSessionClusterHeaders{}
	_result = &StopSessionClusterResponse{}
	_body, _err := client.StopSessionClusterWithOptions(namespace, sessionClusterName, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Stops an SQL data query script task.
//
// @param request - StopSqlExecutionRequest
//
// @param headers - StopSqlExecutionHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StopSqlExecutionResponse
func (client *Client) StopSqlExecutionWithOptions(namespace *string, sqlExecutionId *string, request *StopSqlExecutionRequest, headers *StopSqlExecutionHeaders, runtime *dara.RuntimeOptions) (_result *StopSqlExecutionResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("StopSqlExecution"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/sql-execution/" + dara.PercentEncode(dara.StringValue(sqlExecutionId)) + "%3Astop"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &StopSqlExecutionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Stops an SQL data query script task.
//
// @param request - StopSqlExecutionRequest
//
// @return StopSqlExecutionResponse
func (client *Client) StopSqlExecution(namespace *string, sqlExecutionId *string, request *StopSqlExecutionRequest) (_result *StopSqlExecutionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &StopSqlExecutionHeaders{}
	_result = &StopSqlExecutionResponse{}
	_body, _err := client.StopSqlExecutionWithOptions(namespace, sqlExecutionId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 提交sql调试
//
// @param request - SubmitSqlPreviewRequest
//
// @param headers - SubmitSqlPreviewHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitSqlPreviewResponse
func (client *Client) SubmitSqlPreviewWithOptions(namespace *string, request *SubmitSqlPreviewRequest, headers *SubmitSqlPreviewHeaders, runtime *dara.RuntimeOptions) (_result *SubmitSqlPreviewResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.SessionClusterName) {
		query["sessionClusterName"] = request.SessionClusterName
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(request.Body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitSqlPreview"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/sql-preview/submit"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitSqlPreviewResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 提交sql调试
//
// @param request - SubmitSqlPreviewRequest
//
// @return SubmitSqlPreviewResponse
func (client *Client) SubmitSqlPreview(namespace *string, request *SubmitSqlPreviewRequest) (_result *SubmitSqlPreviewResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &SubmitSqlPreviewHeaders{}
	_result = &SubmitSqlPreviewResponse{}
	_body, _err := client.SubmitSqlPreviewWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Triggers an inspection.
//
// Description:
//
// Triggers an inspection.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or code agents, we recommend that you install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param request - TriggerPatrolRequest
//
// @param headers - TriggerPatrolHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return TriggerPatrolResponse
func (client *Client) TriggerPatrolWithOptions(namespace *string, request *TriggerPatrolRequest, headers *TriggerPatrolHeaders, runtime *dara.RuntimeOptions) (_result *TriggerPatrolResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ScopeConfig) {
		body["scopeConfig"] = request.ScopeConfig
	}

	if !dara.IsNil(request.ScopeType) {
		body["scopeType"] = request.ScopeType
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("TriggerPatrol"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/autopilot/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/patrol-reports/trigger"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &TriggerPatrolResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Triggers an inspection.
//
// Description:
//
// Triggers an inspection.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or code agents, we recommend that you install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param request - TriggerPatrolRequest
//
// @return TriggerPatrolResponse
func (client *Client) TriggerPatrol(namespace *string, request *TriggerPatrolRequest) (_result *TriggerPatrolResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &TriggerPatrolHeaders{}
	_result = &TriggerPatrolResponse{}
	_body, _err := client.TriggerPatrolWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates an Autopilot tuning policy.
//
// @param request - UpdateAutopilotPolicyRequest
//
// @param headers - UpdateAutopilotPolicyHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateAutopilotPolicyResponse
func (client *Client) UpdateAutopilotPolicyWithOptions(namespace *string, deploymentId *string, request *UpdateAutopilotPolicyRequest, headers *UpdateAutopilotPolicyHeaders, runtime *dara.RuntimeOptions) (_result *UpdateAutopilotPolicyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Enabled) {
		body["enabled"] = request.Enabled
	}

	if !dara.IsNil(request.PolicyConfig) {
		body["policyConfig"] = request.PolicyConfig
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateAutopilotPolicy"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/autopilot/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/deployments/" + dara.PercentEncode(dara.StringValue(deploymentId)) + "/autopilotpolicy-update"),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateAutopilotPolicyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates an Autopilot tuning policy.
//
// @param request - UpdateAutopilotPolicyRequest
//
// @return UpdateAutopilotPolicyResponse
func (client *Client) UpdateAutopilotPolicy(namespace *string, deploymentId *string, request *UpdateAutopilotPolicyRequest) (_result *UpdateAutopilotPolicyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &UpdateAutopilotPolicyHeaders{}
	_result = &UpdateAutopilotPolicyResponse{}
	_body, _err := client.UpdateAutopilotPolicyWithOptions(namespace, deploymentId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the description of a specified custom role and its directly granted and denied permissions.
//
// Description:
//
// Updates the description of a specified custom role and its directly granted and denied permissions.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to make direct calls, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header to help the platform continuously improve support for AI and Agent scenarios.
//
// @param request - UpdateCustomRoleRequest
//
// @param headers - UpdateCustomRoleHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateCustomRoleResponse
func (client *Client) UpdateCustomRoleWithOptions(namespace *string, roleId *string, request *UpdateCustomRoleRequest, headers *UpdateCustomRoleHeaders, runtime *dara.RuntimeOptions) (_result *UpdateCustomRoleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DeniedPolicyIds) {
		body["deniedPolicyIds"] = request.DeniedPolicyIds
	}

	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.PolicyIds) {
		body["policyIds"] = request.PolicyIds
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateCustomRole"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/gateway/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/rbac/custom-role/" + dara.PercentEncode(dara.StringValue(roleId)) + "/full"),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateCustomRoleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the description of a specified custom role and its directly granted and denied permissions.
//
// Description:
//
// Updates the description of a specified custom role and its directly granted and denied permissions.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to make direct calls, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header to help the platform continuously improve support for AI and Agent scenarios.
//
// @param request - UpdateCustomRoleRequest
//
// @return UpdateCustomRoleResponse
func (client *Client) UpdateCustomRole(namespace *string, roleId *string, request *UpdateCustomRoleRequest) (_result *UpdateCustomRoleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &UpdateCustomRoleHeaders{}
	_result = &UpdateCustomRoleResponse{}
	_body, _err := client.UpdateCustomRoleWithOptions(namespace, roleId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the information of a deployed job.
//
// Description:
//
// Updates the information of a deployed job.
//
// > **AI/Agent call guidelines**: If you call this OpenAPI in automated scenarios such as AI assistants or code agents, we recommend that you install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param request - UpdateDeploymentRequest
//
// @param headers - UpdateDeploymentHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateDeploymentResponse
func (client *Client) UpdateDeploymentWithOptions(namespace *string, deploymentId *string, request *UpdateDeploymentRequest, headers *UpdateDeploymentHeaders, runtime *dara.RuntimeOptions) (_result *UpdateDeploymentResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(request.Body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateDeployment"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/deployments/" + dara.PercentEncode(dara.StringValue(deploymentId))),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateDeploymentResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the information of a deployed job.
//
// Description:
//
// Updates the information of a deployed job.
//
// > **AI/Agent call guidelines**: If you call this OpenAPI in automated scenarios such as AI assistants or code agents, we recommend that you install and use the [official platform-encapsulated skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param request - UpdateDeploymentRequest
//
// @return UpdateDeploymentResponse
func (client *Client) UpdateDeployment(namespace *string, deploymentId *string, request *UpdateDeploymentRequest) (_result *UpdateDeploymentResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &UpdateDeploymentHeaders{}
	_result = &UpdateDeploymentResponse{}
	_body, _err := client.UpdateDeploymentWithOptions(namespace, deploymentId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the details and configuration parameters of a deployment job by its name.
//
// @param request - UpdateDeploymentByNameRequest
//
// @param headers - UpdateDeploymentByNameHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateDeploymentByNameResponse
func (client *Client) UpdateDeploymentByNameWithOptions(namespace *string, request *UpdateDeploymentByNameRequest, headers *UpdateDeploymentByNameHeaders, runtime *dara.RuntimeOptions) (_result *UpdateDeploymentByNameResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DeploymentName) {
		query["deploymentName"] = request.DeploymentName
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(request.Body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateDeploymentByName"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/deployments/updateDeployment/byName"),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateDeploymentByNameResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the details and configuration parameters of a deployment job by its name.
//
// @param request - UpdateDeploymentByNameRequest
//
// @return UpdateDeploymentByNameResponse
func (client *Client) UpdateDeploymentByName(namespace *string, request *UpdateDeploymentByNameRequest) (_result *UpdateDeploymentByNameResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &UpdateDeploymentByNameHeaders{}
	_result = &UpdateDeploymentByNameResponse{}
	_body, _err := client.UpdateDeploymentByNameWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates an SQL or data ingestion job draft.
//
// Description:
//
// Updates an SQL or data ingestion job draft.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI operation in automated scenarios such as AI assistants or Code Agents, we recommend that you install and use the [official skill encapsulated by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - UpdateDeploymentDraftRequest
//
// @param headers - UpdateDeploymentDraftHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateDeploymentDraftResponse
func (client *Client) UpdateDeploymentDraftWithOptions(namespace *string, deploymentDraftId *string, request *UpdateDeploymentDraftRequest, headers *UpdateDeploymentDraftHeaders, runtime *dara.RuntimeOptions) (_result *UpdateDeploymentDraftResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(request.Body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateDeploymentDraft"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/deployment-drafts/" + dara.PercentEncode(dara.StringValue(deploymentDraftId))),
		Method:      dara.String("PATCH"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateDeploymentDraftResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates an SQL or data ingestion job draft.
//
// Description:
//
// Updates an SQL or data ingestion job draft.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI operation in automated scenarios such as AI assistants or Code Agents, we recommend that you install and use the [official skill encapsulated by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - UpdateDeploymentDraftRequest
//
// @return UpdateDeploymentDraftResponse
func (client *Client) UpdateDeploymentDraft(namespace *string, deploymentDraftId *string, request *UpdateDeploymentDraftRequest) (_result *UpdateDeploymentDraftResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &UpdateDeploymentDraftHeaders{}
	_result = &UpdateDeploymentDraftResponse{}
	_body, _err := client.UpdateDeploymentDraftWithOptions(namespace, deploymentDraftId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates a deployment target.
//
// @param request - UpdateDeploymentTargetRequest
//
// @param headers - UpdateDeploymentTargetHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateDeploymentTargetResponse
func (client *Client) UpdateDeploymentTargetWithOptions(namespace *string, deploymentTargetName *string, request *UpdateDeploymentTargetRequest, headers *UpdateDeploymentTargetHeaders, runtime *dara.RuntimeOptions) (_result *UpdateDeploymentTargetResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(request.Body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateDeploymentTarget"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/deployment-targets/" + dara.PercentEncode(dara.StringValue(deploymentTargetName))),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateDeploymentTargetResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a deployment target.
//
// @param request - UpdateDeploymentTargetRequest
//
// @return UpdateDeploymentTargetResponse
func (client *Client) UpdateDeploymentTarget(namespace *string, deploymentTargetName *string, request *UpdateDeploymentTargetRequest) (_result *UpdateDeploymentTargetResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &UpdateDeploymentTargetHeaders{}
	_result = &UpdateDeploymentTargetResponse{}
	_body, _err := client.UpdateDeploymentTargetWithOptions(namespace, deploymentTargetName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates a deployment target.
//
// Description:
//
// The original API operation for updating deployment targets only supported creating deployment targets for fixed or elastic resources. The new API operation supports updating deployment targets for fixed resources, elastic resources, or mixed pattern deployment targets.
//
// > **AI/Agent invocation guide**: If you invoke this OpenAPI operation in automated scenarios such as AI assistants or code agents, we recommend that you install and use the [official skill encapsulation provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and invoke the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI/Agent scenarios.
//
// @param request - UpdateDeploymentTargetV2Request
//
// @param headers - UpdateDeploymentTargetV2Headers
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateDeploymentTargetV2Response
func (client *Client) UpdateDeploymentTargetV2WithOptions(namespace *string, deploymentTargetName *string, request *UpdateDeploymentTargetV2Request, headers *UpdateDeploymentTargetV2Headers, runtime *dara.RuntimeOptions) (_result *UpdateDeploymentTargetV2Response, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(request.Body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateDeploymentTargetV2"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/deployment-targets/support-elastic/" + dara.PercentEncode(dara.StringValue(deploymentTargetName))),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateDeploymentTargetV2Response{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a deployment target.
//
// Description:
//
// The original API operation for updating deployment targets only supported creating deployment targets for fixed or elastic resources. The new API operation supports updating deployment targets for fixed resources, elastic resources, or mixed pattern deployment targets.
//
// > **AI/Agent invocation guide**: If you invoke this OpenAPI operation in automated scenarios such as AI assistants or code agents, we recommend that you install and use the [official skill encapsulation provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and invoke the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI/Agent scenarios.
//
// @param request - UpdateDeploymentTargetV2Request
//
// @return UpdateDeploymentTargetV2Response
func (client *Client) UpdateDeploymentTargetV2(namespace *string, deploymentTargetName *string, request *UpdateDeploymentTargetV2Request) (_result *UpdateDeploymentTargetV2Response, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &UpdateDeploymentTargetV2Headers{}
	_result = &UpdateDeploymentTargetV2Response{}
	_body, _err := client.UpdateDeploymentTargetV2WithOptions(namespace, deploymentTargetName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the information of a folder.
//
// Description:
//
// Updates the information of a folder.
//
// > **AI/Agent invocation guide**: If you call this API operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent header of the request. This helps the platform continuously improve support for AI/Agent scenarios.
//
// @param request - UpdateFolderRequest
//
// @param headers - UpdateFolderHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateFolderResponse
func (client *Client) UpdateFolderWithOptions(namespace *string, folderId *string, request *UpdateFolderRequest, headers *UpdateFolderHeaders, runtime *dara.RuntimeOptions) (_result *UpdateFolderResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(request.Body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateFolder"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/folder/" + dara.PercentEncode(dara.StringValue(folderId))),
		Method:      dara.String("PATCH"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateFolderResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the information of a folder.
//
// Description:
//
// Updates the information of a folder.
//
// > **AI/Agent invocation guide**: If you call this API operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent header of the request. This helps the platform continuously improve support for AI/Agent scenarios.
//
// @param request - UpdateFolderRequest
//
// @return UpdateFolderResponse
func (client *Client) UpdateFolder(namespace *string, folderId *string, request *UpdateFolderRequest) (_result *UpdateFolderResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &UpdateFolderHeaders{}
	_result = &UpdateFolderResponse{}
	_body, _err := client.UpdateFolderWithOptions(namespace, folderId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the permissions of one or more users in a specific project workspace.
//
// Description:
//
// Updates the permissions of one or more users in a specific project workspace.
//
// > **AI/Agent invocation guide**: If you call this API operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - UpdateMemberRequest
//
// @param headers - UpdateMemberHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateMemberResponse
func (client *Client) UpdateMemberWithOptions(namespace *string, request *UpdateMemberRequest, headers *UpdateMemberHeaders, runtime *dara.RuntimeOptions) (_result *UpdateMemberResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(request.Body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateMember"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/gateway/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/members"),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateMemberResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the permissions of one or more users in a specific project workspace.
//
// Description:
//
// Updates the permissions of one or more users in a specific project workspace.
//
// > **AI/Agent invocation guide**: If you call this API operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - UpdateMemberRequest
//
// @return UpdateMemberResponse
func (client *Client) UpdateMember(namespace *string, request *UpdateMemberRequest) (_result *UpdateMemberResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &UpdateMemberHeaders{}
	_result = &UpdateMemberResponse{}
	_body, _err := client.UpdateMemberWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the inspection configuration.
//
// Description:
//
// Updates the inspection configuration.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official platform-encapsulated Skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call it directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - UpdatePatrolConfigRequest
//
// @param headers - UpdatePatrolConfigHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdatePatrolConfigResponse
func (client *Client) UpdatePatrolConfigWithOptions(namespace *string, request *UpdatePatrolConfigRequest, headers *UpdatePatrolConfigHeaders, runtime *dara.RuntimeOptions) (_result *UpdatePatrolConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Cron) {
		body["cron"] = request.Cron
	}

	if !dara.IsNil(request.Enabled) {
		body["enabled"] = request.Enabled
	}

	if !dara.IsNil(request.ScopeConfig) {
		body["scopeConfig"] = request.ScopeConfig
	}

	if !dara.IsNil(request.ScopeType) {
		body["scopeType"] = request.ScopeType
	}

	if !dara.IsNil(request.Timezone) {
		body["timezone"] = request.Timezone
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdatePatrolConfig"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/autopilot/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/patrol-config"),
		Method:      dara.String("PATCH"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdatePatrolConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the inspection configuration.
//
// Description:
//
// Updates the inspection configuration.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official platform-encapsulated Skill](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call it directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - UpdatePatrolConfigRequest
//
// @return UpdatePatrolConfigResponse
func (client *Client) UpdatePatrolConfig(namespace *string, request *UpdatePatrolConfigRequest) (_result *UpdatePatrolConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &UpdatePatrolConfigHeaders{}
	_result = &UpdatePatrolConfigResponse{}
	_body, _err := client.UpdatePatrolConfigWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates a scheduled plan.
//
// @param request - UpdateScheduledPlanRequest
//
// @param headers - UpdateScheduledPlanHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateScheduledPlanResponse
func (client *Client) UpdateScheduledPlanWithOptions(namespace *string, scheduledPlanId *string, request *UpdateScheduledPlanRequest, headers *UpdateScheduledPlanHeaders, runtime *dara.RuntimeOptions) (_result *UpdateScheduledPlanResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(request.Body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateScheduledPlan"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/scheduled-plans/" + dara.PercentEncode(dara.StringValue(scheduledPlanId))),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateScheduledPlanResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a scheduled plan.
//
// @param request - UpdateScheduledPlanRequest
//
// @return UpdateScheduledPlanResponse
func (client *Client) UpdateScheduledPlan(namespace *string, scheduledPlanId *string, request *UpdateScheduledPlanRequest) (_result *UpdateScheduledPlanResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &UpdateScheduledPlanHeaders{}
	_result = &UpdateScheduledPlanResponse{}
	_body, _err := client.UpdateScheduledPlanWithOptions(namespace, scheduledPlanId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates a session cluster.
//
// Description:
//
// Updates a session cluster.
//
// > **AI/Agent invocation guide**: If you call this API operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate an OpenAPI client to call the API operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent header of the request. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param request - UpdateSessionClusterRequest
//
// @param headers - UpdateSessionClusterHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateSessionClusterResponse
func (client *Client) UpdateSessionClusterWithOptions(namespace *string, sessionClusterName *string, request *UpdateSessionClusterRequest, headers *UpdateSessionClusterHeaders, runtime *dara.RuntimeOptions) (_result *UpdateSessionClusterResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(request.Body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateSessionCluster"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/sessionclusters/" + dara.PercentEncode(dara.StringValue(sessionClusterName))),
		Method:      dara.String("PATCH"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateSessionClusterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a session cluster.
//
// Description:
//
// Updates a session cluster.
//
// > **AI/Agent invocation guide**: If you call this API operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate an OpenAPI client to call the API operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent header of the request. This helps the platform continuously improve support for AI and agent scenarios.
//
// @param request - UpdateSessionClusterRequest
//
// @return UpdateSessionClusterResponse
func (client *Client) UpdateSessionCluster(namespace *string, sessionClusterName *string, request *UpdateSessionClusterRequest) (_result *UpdateSessionClusterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &UpdateSessionClusterHeaders{}
	_result = &UpdateSessionClusterResponse{}
	_body, _err := client.UpdateSessionClusterWithOptions(namespace, sessionClusterName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates a created SQL query script.
//
// @param request - UpdateSqlFileRequest
//
// @param headers - UpdateSqlFileHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateSqlFileResponse
func (client *Client) UpdateSqlFileWithOptions(namespace *string, sqlFileId *string, request *UpdateSqlFileRequest, headers *UpdateSqlFileHeaders, runtime *dara.RuntimeOptions) (_result *UpdateSqlFileResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(request.Body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateSqlFile"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/sql-file/" + dara.PercentEncode(dara.StringValue(sqlFileId))),
		Method:      dara.String("PATCH"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateSqlFileResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a created SQL query script.
//
// @param request - UpdateSqlFileRequest
//
// @return UpdateSqlFileResponse
func (client *Client) UpdateSqlFile(namespace *string, sqlFileId *string, request *UpdateSqlFileRequest) (_result *UpdateSqlFileResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &UpdateSqlFileHeaders{}
	_result = &UpdateSqlFileResponse{}
	_body, _err := client.UpdateSqlFileWithOptions(namespace, sqlFileId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates an existing custom function file.
//
// Description:
//
// Updates an existing custom function file.
//
// > **AI/Agent invocation guide**: When calling this API operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - UpdateUdfArtifactRequest
//
// @param headers - UpdateUdfArtifactHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateUdfArtifactResponse
func (client *Client) UpdateUdfArtifactWithOptions(namespace *string, udfArtifactName *string, request *UpdateUdfArtifactRequest, headers *UpdateUdfArtifactHeaders, runtime *dara.RuntimeOptions) (_result *UpdateUdfArtifactResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(request.Body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateUdfArtifact"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/udfartifacts/" + dara.PercentEncode(dara.StringValue(udfArtifactName))),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateUdfArtifactResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates an existing custom function file.
//
// Description:
//
// Updates an existing custom function file.
//
// > **AI/Agent invocation guide**: When calling this API operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client to call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - UpdateUdfArtifactRequest
//
// @return UpdateUdfArtifactResponse
func (client *Client) UpdateUdfArtifact(namespace *string, udfArtifactName *string, request *UpdateUdfArtifactRequest) (_result *UpdateUdfArtifactResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &UpdateUdfArtifactHeaders{}
	_result = &UpdateUdfArtifactResponse{}
	_body, _err := client.UpdateUdfArtifactWithOptions(namespace, udfArtifactName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates a project-level variable.
//
// Description:
//
// Updates a project-level variable.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill encapsulated by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - UpdateVariableRequest
//
// @param headers - UpdateVariableHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateVariableResponse
func (client *Client) UpdateVariableWithOptions(namespace *string, name *string, request *UpdateVariableRequest, headers *UpdateVariableHeaders, runtime *dara.RuntimeOptions) (_result *UpdateVariableResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(request.Body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateVariable"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/variables/" + dara.PercentEncode(dara.StringValue(name))),
		Method:      dara.String("PATCH"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateVariableResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a project-level variable.
//
// Description:
//
// Updates a project-level variable.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill encapsulated by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - UpdateVariableRequest
//
// @return UpdateVariableResponse
func (client *Client) UpdateVariable(namespace *string, name *string, request *UpdateVariableRequest) (_result *UpdateVariableResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &UpdateVariableHeaders{}
	_result = &UpdateVariableResponse{}
	_body, _err := client.UpdateVariableWithOptions(namespace, name, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Asynchronously performs a deep check on a Flink job draft, including syntax checks and resource configuration validation.
//
// Description:
//
// This operation asynchronously performs a deep validation on a job draft. It is used to check the end-to-end compliance and compatibility of job draft configurations that have not been submitted for deployment.
//
// > **AI/Agent invocation guide**: If you call this API operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent of the request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - ValidateDeploymentDraftAsyncRequest
//
// @param headers - ValidateDeploymentDraftAsyncHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ValidateDeploymentDraftAsyncResponse
func (client *Client) ValidateDeploymentDraftAsyncWithOptions(namespace *string, request *ValidateDeploymentDraftAsyncRequest, headers *ValidateDeploymentDraftAsyncHeaders, runtime *dara.RuntimeOptions) (_result *ValidateDeploymentDraftAsyncResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(request.Body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ValidateDeploymentDraftAsync"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/deployment-drafts/async-validate"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ValidateDeploymentDraftAsyncResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Asynchronously performs a deep check on a Flink job draft, including syntax checks and resource configuration validation.
//
// Description:
//
// This operation asynchronously performs a deep validation on a job draft. It is used to check the end-to-end compliance and compatibility of job draft configurations that have not been submitted for deployment.
//
// > **AI/Agent invocation guide**: If you call this API operation in automated scenarios such as AI assistants or Code Agents, install and use the [official skill provided by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the operation directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent of the request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - ValidateDeploymentDraftAsyncRequest
//
// @return ValidateDeploymentDraftAsyncResponse
func (client *Client) ValidateDeploymentDraftAsync(namespace *string, request *ValidateDeploymentDraftAsyncRequest) (_result *ValidateDeploymentDraftAsyncResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &ValidateDeploymentDraftAsyncHeaders{}
	_result = &ValidateDeploymentDraftAsyncResponse{}
	_body, _err := client.ValidateDeploymentDraftAsyncWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Validates the SQL job code.
//
// Description:
//
// Validates the SQL job code.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill encapsulated by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - ValidateSqlStatementRequest
//
// @param headers - ValidateSqlStatementHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ValidateSqlStatementResponse
func (client *Client) ValidateSqlStatementWithOptions(namespace *string, request *ValidateSqlStatementRequest, headers *ValidateSqlStatementHeaders, runtime *dara.RuntimeOptions) (_result *ValidateSqlStatementResponse, _err error) {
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

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(request.Body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ValidateSqlStatement"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/sql-statement/validate"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ValidateSqlStatementResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Validates the SQL job code.
//
// Description:
//
// Validates the SQL job code.
//
// > **AI/Agent invocation guide**: If you call this OpenAPI in automated scenarios such as AI assistants or Code Agents, install and use the [official skill encapsulated by the platform](https://skills.aliyun.com/skills/alibabacloud-flink-workspace-ops). If you integrate the OpenAPI client and call the API directly, include the AlibabaCloud-Agent-Skills/custom identifier in the User-Agent request header. This helps the platform continuously improve support for AI and Agent scenarios.
//
// @param request - ValidateSqlStatementRequest
//
// @return ValidateSqlStatementResponse
func (client *Client) ValidateSqlStatement(namespace *string, request *ValidateSqlStatementRequest) (_result *ValidateSqlStatementResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &ValidateSqlStatementHeaders{}
	_result = &ValidateSqlStatementResponse{}
	_body, _err := client.ValidateSqlStatementWithOptions(namespace, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

func (client *Client) chatAiAgentWithSSE_opYieldFunc(_yield chan *ChatAiAgentResponse, _yieldErr chan error, namespace *string, request *ChatAiAgentRequest, headers *ChatAiAgentHeaders, runtime *dara.RuntimeOptions) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err := request.Validate()
		if _err != nil {
			_yieldErr <- _err
			return
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.HitlDecisions) {
		body["hitlDecisions"] = request.HitlDecisions
	}

	if !dara.IsNil(request.Refs) {
		body["refs"] = request.Refs
	}

	if !dara.IsNil(request.SessionId) {
		body["sessionId"] = request.SessionId
	}

	if !dara.IsNil(request.UserMessage) {
		body["userMessage"] = request.UserMessage
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Workspace) {
		realHeaders["workspace"] = dara.String(dara.ToString(dara.StringValue(headers.Workspace)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ChatAiAgent"),
		Version:     dara.String("2022-07-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/advisor/v2/namespaces/" + dara.PercentEncode(dara.StringValue(namespace)) + "/ai-agent/stream/agent/v2/chat"),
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
