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
	client.ProductId = dara.String("MaxCompute")
	gatewayClient, _err := gatewayclient.NewClient()
	if _err != nil {
		return _err
	}

	client.Spi = gatewayClient
	client.EndpointRule = dara.String("regional")
	client.EndpointMap = map[string]*string{
		"ap-northeast-1":              dara.String("maxcompute.aliyuncs.com"),
		"ap-northeast-2-pop":          dara.String("maxcompute.aliyuncs.com"),
		"ap-south-1":                  dara.String("maxcompute.aliyuncs.com"),
		"ap-southeast-1":              dara.String("maxcompute.aliyuncs.com"),
		"ap-southeast-2":              dara.String("maxcompute.aliyuncs.com"),
		"ap-southeast-3":              dara.String("maxcompute.aliyuncs.com"),
		"ap-southeast-5":              dara.String("maxcompute.aliyuncs.com"),
		"cn-beijing":                  dara.String("maxcompute.aliyuncs.com"),
		"cn-beijing-finance-1":        dara.String("maxcompute.aliyuncs.com"),
		"cn-beijing-finance-pop":      dara.String("maxcompute.aliyuncs.com"),
		"cn-beijing-gov-1":            dara.String("maxcompute.aliyuncs.com"),
		"cn-beijing-nu16-b01":         dara.String("maxcompute.aliyuncs.com"),
		"cn-chengdu":                  dara.String("maxcompute.aliyuncs.com"),
		"cn-edge-1":                   dara.String("maxcompute.aliyuncs.com"),
		"cn-fujian":                   dara.String("maxcompute.aliyuncs.com"),
		"cn-haidian-cm12-c01":         dara.String("maxcompute.aliyuncs.com"),
		"cn-hangzhou":                 dara.String("maxcompute.aliyuncs.com"),
		"cn-hangzhou-bj-b01":          dara.String("maxcompute.aliyuncs.com"),
		"cn-hangzhou-finance":         dara.String("maxcompute.aliyuncs.com"),
		"cn-hangzhou-internal-prod-1": dara.String("maxcompute.aliyuncs.com"),
		"cn-hangzhou-internal-test-1": dara.String("maxcompute.aliyuncs.com"),
		"cn-hangzhou-internal-test-2": dara.String("maxcompute.aliyuncs.com"),
		"cn-hangzhou-internal-test-3": dara.String("maxcompute.aliyuncs.com"),
		"cn-hangzhou-test-306":        dara.String("maxcompute.aliyuncs.com"),
		"cn-hongkong":                 dara.String("maxcompute.aliyuncs.com"),
		"cn-hongkong-finance-pop":     dara.String("maxcompute.aliyuncs.com"),
		"cn-huhehaote":                dara.String("maxcompute.aliyuncs.com"),
		"cn-north-2-gov-1":            dara.String("maxcompute.aliyuncs.com"),
		"cn-qingdao":                  dara.String("maxcompute.aliyuncs.com"),
		"cn-qingdao-nebula":           dara.String("maxcompute.aliyuncs.com"),
		"cn-shanghai":                 dara.String("maxcompute.aliyuncs.com"),
		"cn-shanghai-et15-b01":        dara.String("maxcompute.aliyuncs.com"),
		"cn-shanghai-et2-b01":         dara.String("maxcompute.aliyuncs.com"),
		"cn-shanghai-finance-1":       dara.String("maxcompute.aliyuncs.com"),
		"cn-shanghai-inner":           dara.String("maxcompute.aliyuncs.com"),
		"cn-shanghai-internal-test-1": dara.String("maxcompute.aliyuncs.com"),
		"cn-shenzhen":                 dara.String("maxcompute.aliyuncs.com"),
		"cn-shenzhen-finance-1":       dara.String("maxcompute.aliyuncs.com"),
		"cn-shenzhen-inner":           dara.String("maxcompute.aliyuncs.com"),
		"cn-shenzhen-st4-d01":         dara.String("maxcompute.aliyuncs.com"),
		"cn-shenzhen-su18-b01":        dara.String("maxcompute.aliyuncs.com"),
		"cn-wuhan":                    dara.String("maxcompute.aliyuncs.com"),
		"cn-yushanfang":               dara.String("maxcompute.aliyuncs.com"),
		"cn-zhangbei-na61-b01":        dara.String("maxcompute.aliyuncs.com"),
		"cn-zhangjiakou":              dara.String("maxcompute.aliyuncs.com"),
		"cn-zhangjiakou-na62-a01":     dara.String("maxcompute.aliyuncs.com"),
		"cn-zhengzhou-nebula-1":       dara.String("maxcompute.aliyuncs.com"),
		"eu-central-1":                dara.String("maxcompute.aliyuncs.com"),
		"eu-west-1":                   dara.String("maxcompute.aliyuncs.com"),
		"eu-west-1-oxs":               dara.String("maxcompute.aliyuncs.com"),
		"me-east-1":                   dara.String("maxcompute.aliyuncs.com"),
		"rus-west-1-pop":              dara.String("maxcompute.aliyuncs.com"),
		"us-east-1":                   dara.String("maxcompute.aliyuncs.com"),
		"us-west-1":                   dara.String("maxcompute.aliyuncs.com"),
	}
	_err = client.CheckConfig(config)
	if _err != nil {
		return _err
	}
	client.Endpoint, _err = client.GetEndpoint(dara.String("maxcompute"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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
// Adds a custom image from Container Registry. You can call GetImage to query the initialization status.
//
// @param request - AddImageRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddImageResponse
func (client *Client) AddImageWithOptions(request *AddImageRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *AddImageResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Name) {
		query["name"] = request.Name
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    request.Body,
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddImage"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/images"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &AddImageResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds a custom image from Container Registry. You can call GetImage to query the initialization status.
//
// @param request - AddImageRequest
//
// @return AddImageResponse
func (client *Client) AddImage(request *AddImageRequest) (_result *AddImageResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &AddImageResponse{}
	_body, _err := client.AddImageWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Adds a specified MaxCompute project or quota to the focus list of the current caller. The server retrieves the caller identity and the associated tenant from the call context. Call ListMyFocusResource to view the focused resources and RemoveMyFocusResource to remove resources from the focus list.
//
// @param request - AddMyFocusResourceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddMyFocusResourceResponse
func (client *Client) AddMyFocusResourceWithOptions(request *AddMyFocusResourceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *AddMyFocusResourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ResExt) {
		body["resExt"] = request.ResExt
	}

	if !dara.IsNil(request.ResName) {
		body["resName"] = request.ResName
	}

	if !dara.IsNil(request.ResType) {
		body["resType"] = request.ResType
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddMyFocusResource"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/myFocusResource"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &AddMyFocusResourceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds a specified MaxCompute project or quota to the focus list of the current caller. The server retrieves the caller identity and the associated tenant from the call context. Call ListMyFocusResource to view the focused resources and RemoveMyFocusResource to remove resources from the focus list.
//
// @param request - AddMyFocusResourceRequest
//
// @return AddMyFocusResourceResponse
func (client *Client) AddMyFocusResource(request *AddMyFocusResourceRequest) (_result *AddMyFocusResourceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &AddMyFocusResourceResponse{}
	_body, _err := client.AddMyFocusResourceWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Adds multiple users to a specified MaxCompute tenant and optionally grants existing tenant roles to the added users.
//
// @param request - AddTenantUsersRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddTenantUsersResponse
func (client *Client) AddTenantUsersWithOptions(request *AddTenantUsersRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *AddTenantUsersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    request.Body,
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddTenantUsers"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/tenants/users"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &AddTenantUsersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds multiple users to a specified MaxCompute tenant and optionally grants existing tenant roles to the added users.
//
// @param request - AddTenantUsersRequest
//
// @return AddTenantUsersResponse
func (client *Client) AddTenantUsers(request *AddTenantUsersRequest) (_result *AddTenantUsersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &AddTenantUsersResponse{}
	_body, _err := client.AddTenantUsersWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Applies the clustering suggestions for a specified analysis batch. Only partitioned tables are supported. You can call GetAutoClusterSuggestion to view the recommended configurations and table modification SQL statements before calling this operation. This operation returns a response after the table modification is successfully executed.
//
// @param request - ApplyAutoClusterRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ApplyAutoClusterResponse
func (client *Client) ApplyAutoClusterWithOptions(project *string, table *string, request *ApplyAutoClusterRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ApplyAutoClusterResponse, _err error) {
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

	if !dara.IsNil(request.Schema) {
		query["schema"] = request.Schema
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ApplyAutoCluster"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(project)) + "/tables/" + dara.PercentEncode(dara.StringValue(table)) + "/autoCluster"),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ApplyAutoClusterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Applies the clustering suggestions for a specified analysis batch. Only partitioned tables are supported. You can call GetAutoClusterSuggestion to view the recommended configurations and table modification SQL statements before calling this operation. This operation returns a response after the table modification is successfully executed.
//
// @param request - ApplyAutoClusterRequest
//
// @return ApplyAutoClusterResponse
func (client *Client) ApplyAutoCluster(project *string, table *string, request *ApplyAutoClusterRequest) (_result *ApplyAutoClusterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ApplyAutoClusterResponse{}
	_body, _err := client.ApplyAutoClusterWithOptions(project, table, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Immediately activates a quota plan.
//
// Description:
//
// Before calling this operation, ensure that you fully understand the <props="china">[billing methods and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/computing-pricing-1)
//
// <props="intl">[billing methods and pricing](https://www.alibabacloud.com/help/maxcompute/product-overview/computing-pricing-1) of MaxCompute elastic reserved CUs.
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ApplyComputeQuotaPlanResponse
func (client *Client) ApplyComputeQuotaPlanWithOptions(nickname *string, planName *string, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ApplyComputeQuotaPlanResponse, _err error) {
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("ApplyComputeQuotaPlan"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/quotas/" + dara.PercentEncode(dara.StringValue(nickname)) + "/computeQuotaPlan/" + dara.PercentEncode(dara.StringValue(planName)) + "/apply"),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ApplyComputeQuotaPlanResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Immediately activates a quota plan.
//
// Description:
//
// Before calling this operation, ensure that you fully understand the <props="china">[billing methods and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/computing-pricing-1)
//
// <props="intl">[billing methods and pricing](https://www.alibabacloud.com/help/maxcompute/product-overview/computing-pricing-1) of MaxCompute elastic reserved CUs.
//
// @return ApplyComputeQuotaPlanResponse
func (client *Client) ApplyComputeQuotaPlan(nickname *string, planName *string) (_result *ApplyComputeQuotaPlanResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ApplyComputeQuotaPlanResponse{}
	_body, _err := client.ApplyComputeQuotaPlanWithOptions(nickname, planName, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Stops the ongoing agent generation in a specified conversation and clears pending confirmation operations.
//
// @param request - CancelAgentChatRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CancelAgentChatResponse
func (client *Client) CancelAgentChatWithOptions(request *CancelAgentChatRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CancelAgentChatResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.AgentType) {
		body["agentType"] = request.AgentType
	}

	if !dara.IsNil(request.ConversationId) {
		body["conversationId"] = request.ConversationId
	}

	if !dara.IsNil(request.ExpectedTurnId) {
		body["expectedTurnId"] = request.ExpectedTurnId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CancelAgentChat"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/ai/chat/cancel"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CancelAgentChatResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Stops the ongoing agent generation in a specified conversation and clears pending confirmation operations.
//
// @param request - CancelAgentChatRequest
//
// @return CancelAgentChatResponse
func (client *Client) CancelAgentChat(request *CancelAgentChatRequest) (_result *CancelAgentChatResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CancelAgentChatResponse{}
	_body, _err := client.CancelAgentChatWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Provides the public endpoint for the MaxAgent service.
//
// Description:
//
// Invokes the MaxAgent intelligent service, which provides features such as product consultation, business data queries, and job diagnostics for MaxCompute. The API streams the infer procedure, reply messages, and artifact events of the agent by using Server-Sent Events (SSE). Multiple calls with the same chatId share the same conversation context. You can trigger Solutions workflows by using preset commands and commit structured confirmation information for trial runs or full execute by using workflowRequest.
//
// @param request - ChatSseRequest
//
// @param headers - ChatSseHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ChatSseResponse
func (client *Client) ChatSseWithSSE(request *ChatSseRequest, headers *ChatSseHeaders, runtime *dara.RuntimeOptions, _yield chan *ChatSseResponse, _yieldErr chan error) {
	defer close(_yield)
	client.chatSseWithSSE_opYieldFunc(_yield, _yieldErr, request, headers, runtime)
	return
}

// Summary:
//
// Provides the public endpoint for the MaxAgent service.
//
// Description:
//
// Invokes the MaxAgent intelligent service, which provides features such as product consultation, business data queries, and job diagnostics for MaxCompute. The API streams the infer procedure, reply messages, and artifact events of the agent by using Server-Sent Events (SSE). Multiple calls with the same chatId share the same conversation context. You can trigger Solutions workflows by using preset commands and commit structured confirmation information for trial runs or full execute by using workflowRequest.
//
// @param request - ChatSseRequest
//
// @param headers - ChatSseHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ChatSseResponse
func (client *Client) ChatSseWithOptions(request *ChatSseRequest, headers *ChatSseHeaders, runtime *dara.RuntimeOptions) (_result *ChatSseResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AgentType) {
		query["agentType"] = request.AgentType
	}

	if !dara.IsNil(request.AnalysisMode) {
		query["analysisMode"] = request.AnalysisMode
	}

	if !dara.IsNil(request.AnalysisRunId) {
		query["analysisRunId"] = request.AnalysisRunId
	}

	if !dara.IsNil(request.ChatId) {
		query["chatId"] = request.ChatId
	}

	if !dara.IsNil(request.CommandId) {
		query["commandId"] = request.CommandId
	}

	if !dara.IsNil(request.DashboardContext) {
		query["dashboardContext"] = request.DashboardContext
	}

	if !dara.IsNil(request.ProjectName) {
		query["projectName"] = request.ProjectName
	}

	if !dara.IsNil(request.ProjectSchemaModel) {
		query["projectSchemaModel"] = request.ProjectSchemaModel
	}

	if !dara.IsNil(request.Prompt) {
		query["prompt"] = request.Prompt
	}

	if !dara.IsNil(request.ReportOnCompletion) {
		query["reportOnCompletion"] = request.ReportOnCompletion
	}

	if !dara.IsNil(request.SchemaName) {
		query["schemaName"] = request.SchemaName
	}

	if !dara.IsNil(request.SemanticPackId) {
		query["semanticPackId"] = request.SemanticPackId
	}

	if !dara.IsNil(request.Source) {
		query["source"] = request.Source
	}

	if !dara.IsNil(request.WorkflowRequest) {
		query["workflowRequest"] = request.WorkflowRequest
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.AkProven) {
		realHeaders["AkProven"] = dara.String(dara.ToString(dara.StringValue(headers.AkProven)))
	}

	if !dara.IsNil(headers.XAcsAcceptLanguage) {
		realHeaders["x-acs-accept-language"] = dara.String(dara.ToString(dara.StringValue(headers.XAcsAcceptLanguage)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ChatSse"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/ai/chat/sse"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("string"),
	}
	_result = &ChatSseResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Provides the public endpoint for the MaxAgent service.
//
// Description:
//
// Invokes the MaxAgent intelligent service, which provides features such as product consultation, business data queries, and job diagnostics for MaxCompute. The API streams the infer procedure, reply messages, and artifact events of the agent by using Server-Sent Events (SSE). Multiple calls with the same chatId share the same conversation context. You can trigger Solutions workflows by using preset commands and commit structured confirmation information for trial runs or full execute by using workflowRequest.
//
// @param request - ChatSseRequest
//
// @return ChatSseResponse
func (client *Client) ChatSse(request *ChatSseRequest) (_result *ChatSseResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &ChatSseHeaders{}
	_result = &ChatSseResponse{}
	_body, _err := client.ChatSseWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Checks whether a specified Resource Access Management (RAM) role under the current account can be assumed by MaxCompute.
//
// @param request - CheckRamRoleRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CheckRamRoleResponse
func (client *Client) CheckRamRoleWithOptions(roleName *string, request *CheckRamRoleRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CheckRamRoleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Check) {
		query["check"] = request.Check
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CheckRamRole"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/ramRole/" + dara.PercentEncode(dara.StringValue(roleName))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CheckRamRoleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Checks whether a specified Resource Access Management (RAM) role under the current account can be assumed by MaxCompute.
//
// @param request - CheckRamRoleRequest
//
// @return CheckRamRoleResponse
func (client *Client) CheckRamRole(roleName *string, request *CheckRamRoleRequest) (_result *CheckRamRoleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CheckRamRoleResponse{}
	_body, _err := client.CheckRamRoleWithOptions(roleName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries whether Tunnel overlay quota is enabled for the current tenant.
//
// @param request - CheckTunnelAdditionalRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CheckTunnelAdditionalResponse
func (client *Client) CheckTunnelAdditionalWithOptions(request *CheckTunnelAdditionalRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CheckTunnelAdditionalResponse, _err error) {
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
		Action:      dara.String("CheckTunnelAdditional"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/tunnel/additional/check"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CheckTunnelAdditionalResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries whether Tunnel overlay quota is enabled for the current tenant.
//
// @param request - CheckTunnelAdditionalRequest
//
// @return CheckTunnelAdditionalResponse
func (client *Client) CheckTunnelAdditional(request *CheckTunnelAdditionalRequest) (_result *CheckTunnelAdditionalResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CheckTunnelAdditionalResponse{}
	_body, _err := client.CheckTunnelAdditionalWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a named plan for an existing compute level-1 quota to save the compute unit (CU) allocation for the level-1 quota and all existing level-2 quotas. After the plan is created, you can use the associated scheduling operation to configure the execution time.
//
// Description:
//
// Before you call this operation, make sure that you fully understand the <props="china">[billing methods and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/computing-pricing-1)
//
// <props="intl">[billing methods and pricing](https://www.alibabacloud.com/help/maxcompute/product-overview/computing-pricing-1) of elastic reserved CUs in MaxCompute.
//
// ## Error codes and troubleshooting.
//
// ### `ILLEGAL_ARGUMENT` (HTTP 400)
//
// **Cause*	- The level-2 quota CU configuration in the request failed validation.
//
// **Solution*	- The sum of `minCU` for all level-2 quotas must equal the `minCU` of the level-1 quota, and the `maxCU` of each level-2 quota must be greater than or equal to its `minCU`. Modify the request based on the specific values in the `Message` and try again.
//
// ### `QUOTA_PLAN_DUPLICATE` (HTTP 400)
//
// **Cause*	- The sub-quota configuration of the plan to be created duplicates an existing plan.
//
// **Solution*	- The `Message` provides the names of the existing plan and the plan to be created. Call `ListComputeQuotaPlan` to query the plans under the same quota and compare the corresponding sub-quota configurations. If an existing plan meets your requirements, you can reuse it. Changing only the plan name does not resolve the configuration duplication. After using `UpdateComputeSubQuota`, re-query the Default plan and compare again.
//
// @param request - CreateComputeQuotaPlanRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateComputeQuotaPlanResponse
func (client *Client) CreateComputeQuotaPlanWithOptions(nickname *string, request *CreateComputeQuotaPlanRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateComputeQuotaPlanResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.Quota) {
		body["quota"] = request.Quota
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateComputeQuotaPlan"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/quotas/" + dara.PercentEncode(dara.StringValue(nickname)) + "/computeQuotaPlan"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateComputeQuotaPlanResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a named plan for an existing compute level-1 quota to save the compute unit (CU) allocation for the level-1 quota and all existing level-2 quotas. After the plan is created, you can use the associated scheduling operation to configure the execution time.
//
// Description:
//
// Before you call this operation, make sure that you fully understand the <props="china">[billing methods and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/computing-pricing-1)
//
// <props="intl">[billing methods and pricing](https://www.alibabacloud.com/help/maxcompute/product-overview/computing-pricing-1) of elastic reserved CUs in MaxCompute.
//
// ## Error codes and troubleshooting.
//
// ### `ILLEGAL_ARGUMENT` (HTTP 400)
//
// **Cause*	- The level-2 quota CU configuration in the request failed validation.
//
// **Solution*	- The sum of `minCU` for all level-2 quotas must equal the `minCU` of the level-1 quota, and the `maxCU` of each level-2 quota must be greater than or equal to its `minCU`. Modify the request based on the specific values in the `Message` and try again.
//
// ### `QUOTA_PLAN_DUPLICATE` (HTTP 400)
//
// **Cause*	- The sub-quota configuration of the plan to be created duplicates an existing plan.
//
// **Solution*	- The `Message` provides the names of the existing plan and the plan to be created. Call `ListComputeQuotaPlan` to query the plans under the same quota and compare the corresponding sub-quota configurations. If an existing plan meets your requirements, you can reuse it. Changing only the plan name does not resolve the configuration duplication. After using `UpdateComputeSubQuota`, re-query the Default plan and compare again.
//
// @param request - CreateComputeQuotaPlanRequest
//
// @return CreateComputeQuotaPlanResponse
func (client *Client) CreateComputeQuotaPlan(nickname *string, request *CreateComputeQuotaPlanRequest) (_result *CreateComputeQuotaPlanResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateComputeQuotaPlanResponse{}
	_body, _err := client.CreateComputeQuotaPlanWithOptions(nickname, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a cross-region replication task for a specified MaxCompute project and returns the task ID upon success. Each project can have at most one cross-region replication task. The backup region must be different from the source region, and the current tenant must have an available secondary quota in the backup region. Before creating the task, call ListAvailableReplicationRegions to query the available destination regions for the project.
//
// @param request - CreateCrossRegionReplicationRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateCrossRegionReplicationResponse
func (client *Client) CreateCrossRegionReplicationWithOptions(request *CreateCrossRegionReplicationRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateCrossRegionReplicationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.BackupRegion) {
		body["backupRegion"] = request.BackupRegion
	}

	if !dara.IsNil(request.ProjectName) {
		body["projectName"] = request.ProjectName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateCrossRegionReplication"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/crossRegionReplications"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateCrossRegionReplicationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a cross-region replication task for a specified MaxCompute project and returns the task ID upon success. Each project can have at most one cross-region replication task. The backup region must be different from the source region, and the current tenant must have an available secondary quota in the backup region. Before creating the task, call ListAvailableReplicationRegions to query the available destination regions for the project.
//
// @param request - CreateCrossRegionReplicationRequest
//
// @return CreateCrossRegionReplicationResponse
func (client *Client) CreateCrossRegionReplication(request *CreateCrossRegionReplicationRequest) (_result *CreateCrossRegionReplicationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateCrossRegionReplicationResponse{}
	_body, _err := client.CreateCrossRegionReplicationWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a zone-disaster recovery configuration for a specified MaxCompute project, enables disaster recovery, and returns the configuration ID. After the creation succeeds, you can call GetDisasterRecovery to query the disaster recovery status of the project.
//
// @param request - CreateDisasterRecoveryRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDisasterRecoveryResponse
func (client *Client) CreateDisasterRecoveryWithOptions(request *CreateDisasterRecoveryRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateDisasterRecoveryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ProjectName) {
		body["projectName"] = request.ProjectName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDisasterRecovery"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/disasterRecoveries"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDisasterRecoveryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a zone-disaster recovery configuration for a specified MaxCompute project, enables disaster recovery, and returns the configuration ID. After the creation succeeds, you can call GetDisasterRecovery to query the disaster recovery status of the project.
//
// @param request - CreateDisasterRecoveryRequest
//
// @return CreateDisasterRecoveryResponse
func (client *Client) CreateDisasterRecovery(request *CreateDisasterRecoveryRequest) (_result *CreateDisasterRecoveryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateDisasterRecoveryResponse{}
	_body, _err := client.CreateDisasterRecoveryWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a Livy server asynchronously in a specified MaxCompute project. After the creation request is returned, call GetLivyServer to query the status and wait for the server to enter the Running state.
//
// Description:
//
// Before you call this operation, make sure that you fully understand the <props="china">[billing methods and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/data-transfer-fees-hourly-billing)<props="intl">[billing methods and pricing](https://www.alibabacloud.com/help/maxcompute/product-overview/data-transfer-fees-hourly-billing) of exclusive resource groups and elastic reserved compute resources for Data Transmission Service.
//
// @param request - CreateLivyServerRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateLivyServerResponse
func (client *Client) CreateLivyServerWithOptions(request *CreateLivyServerRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateLivyServerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Config) {
		body["config"] = request.Config
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.ProjectName) {
		body["projectName"] = request.ProjectName
	}

	if !dara.IsNil(request.QuotaNickName) {
		body["quotaNickName"] = request.QuotaNickName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateLivyServer"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/livyserver"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateLivyServerResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a Livy server asynchronously in a specified MaxCompute project. After the creation request is returned, call GetLivyServer to query the status and wait for the server to enter the Running state.
//
// Description:
//
// Before you call this operation, make sure that you fully understand the <props="china">[billing methods and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/data-transfer-fees-hourly-billing)<props="intl">[billing methods and pricing](https://www.alibabacloud.com/help/maxcompute/product-overview/data-transfer-fees-hourly-billing) of exclusive resource groups and elastic reserved compute resources for Data Transmission Service.
//
// @param request - CreateLivyServerRequest
//
// @return CreateLivyServerResponse
func (client *Client) CreateLivyServer(request *CreateLivyServerRequest) (_result *CreateLivyServerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateLivyServerResponse{}
	_body, _err := client.CreateLivyServerWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a materialized view based on recommendations in a specified project and returns the instance ID of the creation job. You can call GetMaterializedViewStatus to query the creation progress.
//
// @param request - CreateMaterializedViewRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateMaterializedViewResponse
func (client *Client) CreateMaterializedViewWithOptions(projectName *string, request *CreateMaterializedViewRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateMaterializedViewResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Schema) {
		query["schema"] = request.Schema
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    request.Body,
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateMaterializedView"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/materializedViews"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateMaterializedViewResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a materialized view based on recommendations in a specified project and returns the instance ID of the creation job. You can call GetMaterializedViewStatus to query the creation progress.
//
// @param request - CreateMaterializedViewRequest
//
// @return CreateMaterializedViewResponse
func (client *Client) CreateMaterializedView(projectName *string, request *CreateMaterializedViewRequest) (_result *CreateMaterializedViewResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateMaterializedViewResponse{}
	_body, _err := client.CreateMaterializedViewWithOptions(projectName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a data source for data migration from the data source to MaxCompute by using MMA.
//
// @param request - CreateMmsDataSourceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateMmsDataSourceResponse
func (client *Client) CreateMmsDataSourceWithOptions(request *CreateMmsDataSourceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateMmsDataSourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Config) {
		body["config"] = request.Config
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.Networklink) {
		body["networklink"] = request.Networklink
	}

	if !dara.IsNil(request.Type) {
		body["type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateMmsDataSource"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/mms/datasources"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateMmsDataSourceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a data source for data migration from the data source to MaxCompute by using MMA.
//
// @param request - CreateMmsDataSourceRequest
//
// @return CreateMmsDataSourceResponse
func (client *Client) CreateMmsDataSource(request *CreateMmsDataSourceRequest) (_result *CreateMmsDataSourceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateMmsDataSourceResponse{}
	_body, _err := client.CreateMmsDataSourceWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Pulls the metadata of a data source.
//
// Description:
//
// ## Error codes and troubleshooting
//
// ### `ILLEGAL_ARGUMENT` (HTTP 400)
//
// **Cause*	- The JSON request body is missing or fails validation.
//
// **Solution*	- Send a JSON object. If you do not need to limit the scan scope, use an empty object `{}`. If you specify `dbName` or `tableNames`, make sure that the former is a string and the latter is an array of strings.
//
// @param request - CreateMmsFetchMetadataJobRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateMmsFetchMetadataJobResponse
func (client *Client) CreateMmsFetchMetadataJobWithOptions(sourceId *string, request *CreateMmsFetchMetadataJobRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateMmsFetchMetadataJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DbName) {
		body["dbName"] = request.DbName
	}

	if !dara.IsNil(request.TableNames) {
		body["tableNames"] = request.TableNames
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateMmsFetchMetadataJob"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/mms/datasources/" + dara.PercentEncode(dara.StringValue(sourceId)) + "/scans"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateMmsFetchMetadataJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Pulls the metadata of a data source.
//
// Description:
//
// ## Error codes and troubleshooting
//
// ### `ILLEGAL_ARGUMENT` (HTTP 400)
//
// **Cause*	- The JSON request body is missing or fails validation.
//
// **Solution*	- Send a JSON object. If you do not need to limit the scan scope, use an empty object `{}`. If you specify `dbName` or `tableNames`, make sure that the former is a string and the latter is an array of strings.
//
// @param request - CreateMmsFetchMetadataJobRequest
//
// @return CreateMmsFetchMetadataJobResponse
func (client *Client) CreateMmsFetchMetadataJob(sourceId *string, request *CreateMmsFetchMetadataJobRequest) (_result *CreateMmsFetchMetadataJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateMmsFetchMetadataJobResponse{}
	_body, _err := client.CreateMmsFetchMetadataJobWithOptions(sourceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a data migration task.
//
// Description:
//
// ## Error codes and troubleshooting
//
// ### `ILLEGAL_ARGUMENT` (HTTP 400)
//
// **Cause*	- The migration job parameters failed validation. For example, the source objects referenced in `srcDbName` or `tables` are not within the visible scope of the current data source.
//
// **Solution*	- If `Message` is a JSON string, parse the `errors` field to view the specific fields and causes. Verify the databases and tables based on `sourceId`. If necessary, use `ListMmsDbs` and `ListMmsTables` to query the currently visible objects, correct the parameters, and retry.
//
// @param request - CreateMmsJobRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateMmsJobResponse
func (client *Client) CreateMmsJobWithOptions(sourceId *string, request *CreateMmsJobRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateMmsJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ColumnMapping) {
		body["columnMapping"] = request.ColumnMapping
	}

	if !dara.IsNil(request.DstDbName) {
		body["dstDbName"] = request.DstDbName
	}

	if !dara.IsNil(request.DstSchemaName) {
		body["dstSchemaName"] = request.DstSchemaName
	}

	if !dara.IsNil(request.EnableDataMigration) {
		body["enableDataMigration"] = request.EnableDataMigration
	}

	if !dara.IsNil(request.EnableSchemaMigration) {
		body["enableSchemaMigration"] = request.EnableSchemaMigration
	}

	if !dara.IsNil(request.EnableVerification) {
		body["enableVerification"] = request.EnableVerification
	}

	if !dara.IsNil(request.Eta) {
		body["eta"] = request.Eta
	}

	if !dara.IsNil(request.Increment) {
		body["increment"] = request.Increment
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.Others) {
		body["others"] = request.Others
	}

	if !dara.IsNil(request.PartitionFilters) {
		body["partitionFilters"] = request.PartitionFilters
	}

	if !dara.IsNil(request.Partitions) {
		body["partitions"] = request.Partitions
	}

	if !dara.IsNil(request.SchemaOnly) {
		body["schemaOnly"] = request.SchemaOnly
	}

	if !dara.IsNil(request.SourceId) {
		body["sourceId"] = request.SourceId
	}

	if !dara.IsNil(request.SourceName) {
		body["sourceName"] = request.SourceName
	}

	if !dara.IsNil(request.SrcDbName) {
		body["srcDbName"] = request.SrcDbName
	}

	if !dara.IsNil(request.SrcSchemaName) {
		body["srcSchemaName"] = request.SrcSchemaName
	}

	if !dara.IsNil(request.TableBlackList) {
		body["tableBlackList"] = request.TableBlackList
	}

	if !dara.IsNil(request.TableMapping) {
		body["tableMapping"] = request.TableMapping
	}

	if !dara.IsNil(request.TableWhiteList) {
		body["tableWhiteList"] = request.TableWhiteList
	}

	if !dara.IsNil(request.Tables) {
		body["tables"] = request.Tables
	}

	if !dara.IsNil(request.TaskType) {
		body["taskType"] = request.TaskType
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateMmsJob"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/mms/datasources/" + dara.PercentEncode(dara.StringValue(sourceId)) + "/jobs"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateMmsJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a data migration task.
//
// Description:
//
// ## Error codes and troubleshooting
//
// ### `ILLEGAL_ARGUMENT` (HTTP 400)
//
// **Cause*	- The migration job parameters failed validation. For example, the source objects referenced in `srcDbName` or `tables` are not within the visible scope of the current data source.
//
// **Solution*	- If `Message` is a JSON string, parse the `errors` field to view the specific fields and causes. Verify the databases and tables based on `sourceId`. If necessary, use `ListMmsDbs` and `ListMmsTables` to query the currently visible objects, correct the parameters, and retry.
//
// @param request - CreateMmsJobRequest
//
// @return CreateMmsJobResponse
func (client *Client) CreateMmsJob(sourceId *string, request *CreateMmsJobRequest) (_result *CreateMmsJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateMmsJobResponse{}
	_body, _err := client.CreateMmsJobWithOptions(sourceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a scheduled task for data migration.
//
// Description:
//
// Before you call this operation, make sure that you fully understand the <props="china">[billing methods and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/data-transfer-fees-hourly-billing)
//
// <props="intl">[billing methods and pricing](https://www.alibabacloud.com/help/maxcompute/product-overview/data-transfer-fees-hourly-billing) of exclusive resource groups and elastic reserved compute resources for Data Transmission Service.
//
// ## Prerequisites
//
// `srcDbName` must be the name of a database that has been imported under the data source `sourceId`. First, call UpdateMmsDataSource (`action=START`) to start the data source. Then, call CreateMmsFetchMetadataJob to trigger a metadata scan, and use GetMmsFetchMetadataJob to confirm that the scan is complete. After the scan results are imported, call ListMmsDbs to obtain the available `srcDbName`.
//
// ## Error codes and troubleshooting.
//
// ### `ILLEGAL_ARGUMENT` (HTTP 400)
//
// **Cause*	- The parameters of the scheduled migration task failed validation. For example, `srcDbName` is missing, or the referenced database or table cannot be found in the specified data source.
//
// **Solution*	- If `Message` is a JSON string, parse the `errors` field to locate the specific field. Check whether the database and table referenced by `srcDbName` have completed metadata import based on the preceding prerequisites, and then retry.
//
// @param request - CreateMmsTimerRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateMmsTimerResponse
func (client *Client) CreateMmsTimerWithOptions(sourceId *string, request *CreateMmsTimerRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateMmsTimerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ColumnMapping) {
		body["columnMapping"] = request.ColumnMapping
	}

	if !dara.IsNil(request.EnableDataMigration) {
		body["enableDataMigration"] = request.EnableDataMigration
	}

	if !dara.IsNil(request.EnableSchemaMigration) {
		body["enableSchemaMigration"] = request.EnableSchemaMigration
	}

	if !dara.IsNil(request.EnableVerification) {
		body["enableVerification"] = request.EnableVerification
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.Others) {
		body["others"] = request.Others
	}

	if !dara.IsNil(request.PartitionFilters) {
		body["partitionFilters"] = request.PartitionFilters
	}

	if !dara.IsNil(request.Partitions) {
		body["partitions"] = request.Partitions
	}

	if !dara.IsNil(request.ScheduleType) {
		body["scheduleType"] = request.ScheduleType
	}

	if !dara.IsNil(request.SourceId) {
		body["sourceId"] = request.SourceId
	}

	if !dara.IsNil(request.SrcDbName) {
		body["srcDbName"] = request.SrcDbName
	}

	if !dara.IsNil(request.TableBlackList) {
		body["tableBlackList"] = request.TableBlackList
	}

	if !dara.IsNil(request.TableMapping) {
		body["tableMapping"] = request.TableMapping
	}

	if !dara.IsNil(request.TableWhiteList) {
		body["tableWhiteList"] = request.TableWhiteList
	}

	if !dara.IsNil(request.Tables) {
		body["tables"] = request.Tables
	}

	if !dara.IsNil(request.Value) {
		body["value"] = request.Value
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateMmsTimer"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/mms/datasources/" + dara.PercentEncode(dara.StringValue(sourceId)) + "/timers"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateMmsTimerResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a scheduled task for data migration.
//
// Description:
//
// Before you call this operation, make sure that you fully understand the <props="china">[billing methods and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/data-transfer-fees-hourly-billing)
//
// <props="intl">[billing methods and pricing](https://www.alibabacloud.com/help/maxcompute/product-overview/data-transfer-fees-hourly-billing) of exclusive resource groups and elastic reserved compute resources for Data Transmission Service.
//
// ## Prerequisites
//
// `srcDbName` must be the name of a database that has been imported under the data source `sourceId`. First, call UpdateMmsDataSource (`action=START`) to start the data source. Then, call CreateMmsFetchMetadataJob to trigger a metadata scan, and use GetMmsFetchMetadataJob to confirm that the scan is complete. After the scan results are imported, call ListMmsDbs to obtain the available `srcDbName`.
//
// ## Error codes and troubleshooting.
//
// ### `ILLEGAL_ARGUMENT` (HTTP 400)
//
// **Cause*	- The parameters of the scheduled migration task failed validation. For example, `srcDbName` is missing, or the referenced database or table cannot be found in the specified data source.
//
// **Solution*	- If `Message` is a JSON string, parse the `errors` field to locate the specific field. Check whether the database and table referenced by `srcDbName` have completed metadata import based on the preceding prerequisites, and then retry.
//
// @param request - CreateMmsTimerRequest
//
// @return CreateMmsTimerResponse
func (client *Client) CreateMmsTimer(sourceId *string, request *CreateMmsTimerRequest) (_result *CreateMmsTimerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateMmsTimerResponse{}
	_body, _err := client.CreateMmsTimerWithOptions(sourceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates network connectivity of a specified type for the current MaxCompute tenant. You can invoke GetNetworkLink to query the connectivity status.
//
// @param request - CreateNetworkLinkRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateNetworkLinkResponse
func (client *Client) CreateNetworkLinkWithOptions(request *CreateNetworkLinkRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateNetworkLinkResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    request.Body,
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateNetworkLink"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/tenants/networklinks"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateNetworkLinkResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates network connectivity of a specified type for the current MaxCompute tenant. You can invoke GetNetworkLink to query the connectivity status.
//
// @param request - CreateNetworkLinkRequest
//
// @return CreateNetworkLinkResponse
func (client *Client) CreateNetworkLink(request *CreateNetworkLinkRequest) (_result *CreateNetworkLinkResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateNetworkLinkResponse{}
	_body, _err := client.CreateNetworkLinkWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a package.
//
// @param request - CreatePackageRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreatePackageResponse
func (client *Client) CreatePackageWithOptions(projectName *string, request *CreatePackageRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreatePackageResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.IsInstall) {
		query["isInstall"] = request.IsInstall
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    request.Body,
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreatePackage"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/packages"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreatePackageResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a package.
//
// @param request - CreatePackageRequest
//
// @return CreatePackageResponse
func (client *Client) CreatePackage(projectName *string, request *CreatePackageRequest) (_result *CreatePackageResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreatePackageResponse{}
	_body, _err := client.CreatePackageWithOptions(projectName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a MaxCompute project.
//
// @param request - CreateProjectRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateProjectResponse
func (client *Client) CreateProjectWithOptions(request *CreateProjectRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateProjectResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    request.Body,
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateProject"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateProjectResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a MaxCompute project.
//
// @param request - CreateProjectRequest
//
// @return CreateProjectResponse
func (client *Client) CreateProject(request *CreateProjectRequest) (_result *CreateProjectResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateProjectResponse{}
	_body, _err := client.CreateProjectWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a quota. When you activate MaxCompute for the first time, you must first create a pay-as-you-go quota. If you create a subscription quota, fees are automatically deducted.
//
// Description:
//
// *Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://www.aliyun.com/product/maxcompute/pricing?spm=5176.30275541.J_ZGek9Blx07Hclc3Ddt9dg.2.19502f3dPPfezu&scm=20140722.S_card@@%E4%BA%A7%E5%93%81@@143540.S_new~UND~card.ID_card@@%E4%BA%A7%E5%93%81@@143540-RL_MaxCompute-LOC_2024SPSearchCard-OR_ser-PAR1_213c994b17738148516424527d0d07-V_4-RE_new9-P0_0-P1_0) of MaxCompute.**
//
// @param request - CreateQuotaRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateQuotaResponse
func (client *Client) CreateQuotaWithOptions(request *CreateQuotaRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateQuotaResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ChargeType) {
		query["chargeType"] = request.ChargeType
	}

	if !dara.IsNil(request.CommodityCode) {
		query["commodityCode"] = request.CommodityCode
	}

	if !dara.IsNil(request.CommodityData) {
		query["commodityData"] = request.CommodityData
	}

	if !dara.IsNil(request.PartNickName) {
		query["partNickName"] = request.PartNickName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateQuota"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/quotas"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateQuotaResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a quota. When you activate MaxCompute for the first time, you must first create a pay-as-you-go quota. If you create a subscription quota, fees are automatically deducted.
//
// Description:
//
// *Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://www.aliyun.com/product/maxcompute/pricing?spm=5176.30275541.J_ZGek9Blx07Hclc3Ddt9dg.2.19502f3dPPfezu&scm=20140722.S_card@@%E4%BA%A7%E5%93%81@@143540.S_new~UND~card.ID_card@@%E4%BA%A7%E5%93%81@@143540-RL_MaxCompute-LOC_2024SPSearchCard-OR_ser-PAR1_213c994b17738148516424527d0d07-V_4-RE_new9-P0_0-P1_0) of MaxCompute.**
//
// @param request - CreateQuotaRequest
//
// @return CreateQuotaResponse
func (client *Client) CreateQuota(request *CreateQuotaRequest) (_result *CreateQuotaResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateQuotaResponse{}
	_body, _err := client.CreateQuotaWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a quota plan.
//
// @param request - CreateQuotaPlanRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateQuotaPlanResponse
func (client *Client) CreateQuotaPlanWithOptions(nickname *string, request *CreateQuotaPlanRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateQuotaPlanResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    request.Body,
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateQuotaPlan"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/quotas/" + dara.PercentEncode(dara.StringValue(nickname)) + "/plans"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateQuotaPlanResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a quota plan.
//
// @param request - CreateQuotaPlanRequest
//
// @return CreateQuotaPlanResponse
func (client *Client) CreateQuotaPlan(nickname *string, request *CreateQuotaPlanRequest) (_result *CreateQuotaPlanResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateQuotaPlanResponse{}
	_body, _err := client.CreateQuotaPlanWithOptions(nickname, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a routing rule under a specified sub-quota. The rule name must be unique within the sub-quota.
//
// @param request - CreateQuotaRoutingRuleRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateQuotaRoutingRuleResponse
func (client *Client) CreateQuotaRoutingRuleWithOptions(request *CreateQuotaRoutingRuleRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateQuotaRoutingRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.PathType) {
		query["pathType"] = request.PathType
	}

	if !dara.IsNil(request.QuotaPath) {
		query["quotaPath"] = request.QuotaPath
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    request.Body,
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateQuotaRoutingRule"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/quotaRoutingRules"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateQuotaRoutingRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a routing rule under a specified sub-quota. The rule name must be unique within the sub-quota.
//
// @param request - CreateQuotaRoutingRuleRequest
//
// @return CreateQuotaRoutingRuleResponse
func (client *Client) CreateQuotaRoutingRule(request *CreateQuotaRoutingRuleRequest) (_result *CreateQuotaRoutingRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateQuotaRoutingRuleResponse{}
	_body, _err := client.CreateQuotaRoutingRuleWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a project-level role in MaxCompute.
//
// @param request - CreateRoleRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateRoleResponse
func (client *Client) CreateRoleWithOptions(projectName *string, request *CreateRoleRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateRoleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    request.Body,
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateRole"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/roles"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateRoleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a project-level role in MaxCompute.
//
// @param request - CreateRoleRequest
//
// @return CreateRoleResponse
func (client *Client) CreateRole(projectName *string, request *CreateRoleRequest) (_result *CreateRoleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateRoleResponse{}
	_body, _err := client.CreateRoleWithOptions(projectName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a schema in a specified MaxCompute project. You can add a comment to the schema.
//
// @param request - CreateSchemaRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateSchemaResponse
func (client *Client) CreateSchemaWithOptions(projectName *string, schemaName *string, request *CreateSchemaRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateSchemaResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Comment) {
		query["comment"] = request.Comment
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateSchema"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/schemas/" + dara.PercentEncode(dara.StringValue(schemaName))),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateSchemaResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a schema in a specified MaxCompute project. You can add a comment to the schema.
//
// @param request - CreateSchemaRequest
//
// @return CreateSchemaResponse
func (client *Client) CreateSchema(projectName *string, schemaName *string, request *CreateSchemaRequest) (_result *CreateSchemaResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateSchemaResponse{}
	_body, _err := client.CreateSchemaWithOptions(projectName, schemaName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a Spark session asynchronously in a specified MaxCompute project. The service binds a specified Livy server based on the request or matches an available server from the pool. Call GetSparkSession with the returned ticketId to query the result.
//
// Description:
//
// *Make sure that you fully understand the billing methods and [pricing](https://www.aliyun.com/product/maxcompute/pricing?spm=5176.30275541.J_ZGek9Blx07Hclc3Ddt9dg.2.19502f3dPPfezu&scm=20140722.S_card@@%E4%BA%A7%E5%93%81@@143540.S_new~UND~card.ID_card@@%E4%BA%A7%E5%93%81@@143540-RL_MaxCompute-LOC_2024SPSearchCard-OR_ser-PAR1_213c994b17738148516424527d0d07-V_4-RE_new9-P0_0-P1_0) of MaxCompute before you use this operation.**
//
// @param request - CreateSparkSessionRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateSparkSessionResponse
func (client *Client) CreateSparkSessionWithOptions(request *CreateSparkSessionRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateSparkSessionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.LivyConfig) {
		body["livyConfig"] = request.LivyConfig
	}

	if !dara.IsNil(request.LivyName) {
		body["livyName"] = request.LivyName
	}

	if !dara.IsNil(request.ProjectName) {
		body["projectName"] = request.ProjectName
	}

	if !dara.IsNil(request.QuotaNickName) {
		body["quotaNickName"] = request.QuotaNickName
	}

	if !dara.IsNil(request.SparkConfig) {
		body["sparkConfig"] = request.SparkConfig
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateSparkSession"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/livyserver/sparksessions"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateSparkSessionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a Spark session asynchronously in a specified MaxCompute project. The service binds a specified Livy server based on the request or matches an available server from the pool. Call GetSparkSession with the returned ticketId to query the result.
//
// Description:
//
// *Make sure that you fully understand the billing methods and [pricing](https://www.aliyun.com/product/maxcompute/pricing?spm=5176.30275541.J_ZGek9Blx07Hclc3Ddt9dg.2.19502f3dPPfezu&scm=20140722.S_card@@%E4%BA%A7%E5%93%81@@143540.S_new~UND~card.ID_card@@%E4%BA%A7%E5%93%81@@143540-RL_MaxCompute-LOC_2024SPSearchCard-OR_ser-PAR1_213c994b17738148516424527d0d07-V_4-RE_new9-P0_0-P1_0) of MaxCompute before you use this operation.**
//
// @param request - CreateSparkSessionRequest
//
// @return CreateSparkSessionResponse
func (client *Client) CreateSparkSession(request *CreateSparkSessionRequest) (_result *CreateSparkSessionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateSparkSessionResponse{}
	_body, _err := client.CreateSparkSessionWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a role in a specified MaxCompute tenant and optionally attaches a policy to the role.
//
// @param request - CreateTenantRoleRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateTenantRoleResponse
func (client *Client) CreateTenantRoleWithOptions(request *CreateTenantRoleRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateTenantRoleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    request.Body,
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateTenantRole"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/tenants/roles/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateTenantRoleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a role in a specified MaxCompute tenant and optionally attaches a policy to the role.
//
// @param request - CreateTenantRoleRequest
//
// @return CreateTenantRoleResponse
func (client *Client) CreateTenantRole(request *CreateTenantRoleRequest) (_result *CreateTenantRoleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateTenantRoleResponse{}
	_body, _err := client.CreateTenantRoleWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a MaxCompute compute quota plan.
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteComputeQuotaPlanResponse
func (client *Client) DeleteComputeQuotaPlanWithOptions(nickname *string, planName *string, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DeleteComputeQuotaPlanResponse, _err error) {
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteComputeQuotaPlan"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/quotas/" + dara.PercentEncode(dara.StringValue(nickname)) + "/computeQuotaPlan/" + dara.PercentEncode(dara.StringValue(planName))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteComputeQuotaPlanResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a MaxCompute compute quota plan.
//
// @return DeleteComputeQuotaPlanResponse
func (client *Client) DeleteComputeQuotaPlan(nickname *string, planName *string) (_result *DeleteComputeQuotaPlanResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DeleteComputeQuotaPlanResponse{}
	_body, _err := client.DeleteComputeQuotaPlanWithOptions(nickname, planName, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes the cross-region replication task for a specified MaxCompute project. The call still returns a success response if the project does not have a replication task.
//
// @param request - DeleteCrossRegionReplicationRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteCrossRegionReplicationResponse
func (client *Client) DeleteCrossRegionReplicationWithOptions(projectName *string, request *DeleteCrossRegionReplicationRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DeleteCrossRegionReplicationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteCrossRegionReplication"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/crossRegionReplications/" + dara.PercentEncode(dara.StringValue(projectName))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteCrossRegionReplicationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes the cross-region replication task for a specified MaxCompute project. The call still returns a success response if the project does not have a replication task.
//
// @param request - DeleteCrossRegionReplicationRequest
//
// @return DeleteCrossRegionReplicationResponse
func (client *Client) DeleteCrossRegionReplication(projectName *string, request *DeleteCrossRegionReplicationRequest) (_result *DeleteCrossRegionReplicationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DeleteCrossRegionReplicationResponse{}
	_body, _err := client.DeleteCrossRegionReplicationWithOptions(projectName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables zone-disaster recovery for a specified MaxCompute project. If the project passes the tenant ownership check and has no disaster recovery configuration, the API operation returns a success response directly. If disaster recovery is being initialized, wait until the initialization is complete before calling this operation. After the API operation returns a success response, background cleanup may still be in progress.
//
// @param request - DeleteDisasterRecoveryRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteDisasterRecoveryResponse
func (client *Client) DeleteDisasterRecoveryWithOptions(projectName *string, request *DeleteDisasterRecoveryRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DeleteDisasterRecoveryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDisasterRecovery"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/disasterRecoveries/" + dara.PercentEncode(dara.StringValue(projectName))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteDisasterRecoveryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables zone-disaster recovery for a specified MaxCompute project. If the project passes the tenant ownership check and has no disaster recovery configuration, the API operation returns a success response directly. If disaster recovery is being initialized, wait until the initialization is complete before calling this operation. After the API operation returns a success response, background cleanup may still be in progress.
//
// @param request - DeleteDisasterRecoveryRequest
//
// @return DeleteDisasterRecoveryResponse
func (client *Client) DeleteDisasterRecovery(projectName *string, request *DeleteDisasterRecoveryRequest) (_result *DeleteDisasterRecoveryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DeleteDisasterRecoveryResponse{}
	_body, _err := client.DeleteDisasterRecoveryWithOptions(projectName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes Livy server records that are in the Terminated or Failed state. For a running server, call UpdateLivyServer to stop the server first, and then delete the record after you confirm that the state is Terminated.
//
// Description:
//
// Before calling this operation, ensure that you fully understand the <props="china">[billing methods and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/data-transfer-fees-hourly-billing)<props="intl">[billing methods and pricing](https://www.alibabacloud.com/help/maxcompute/product-overview/data-transfer-fees-hourly-billing) of exclusive resource groups for Data Transmission Service and elastic reserved compute resources.
//
// @param request - DeleteLivyServerRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteLivyServerResponse
func (client *Client) DeleteLivyServerWithOptions(livyServerName *string, request *DeleteLivyServerRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DeleteLivyServerResponse, _err error) {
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
		Action:      dara.String("DeleteLivyServer"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/livyserver/" + dara.PercentEncode(dara.StringValue(livyServerName))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteLivyServerResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes Livy server records that are in the Terminated or Failed state. For a running server, call UpdateLivyServer to stop the server first, and then delete the record after you confirm that the state is Terminated.
//
// Description:
//
// Before calling this operation, ensure that you fully understand the <props="china">[billing methods and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/data-transfer-fees-hourly-billing)<props="intl">[billing methods and pricing](https://www.alibabacloud.com/help/maxcompute/product-overview/data-transfer-fees-hourly-billing) of exclusive resource groups for Data Transmission Service and elastic reserved compute resources.
//
// @param request - DeleteLivyServerRequest
//
// @return DeleteLivyServerResponse
func (client *Client) DeleteLivyServer(livyServerName *string, request *DeleteLivyServerRequest) (_result *DeleteLivyServerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DeleteLivyServerResponse{}
	_body, _err := client.DeleteLivyServerWithOptions(livyServerName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a materialized view from a specified project and schema, and removes the corresponding creation record.
//
// @param request - DeleteMaterializedViewRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteMaterializedViewResponse
func (client *Client) DeleteMaterializedViewWithOptions(projectName *string, name *string, request *DeleteMaterializedViewRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DeleteMaterializedViewResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Schema) {
		query["schema"] = request.Schema
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteMaterializedView"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/materializedViews/" + dara.PercentEncode(dara.StringValue(name))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteMaterializedViewResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a materialized view from a specified project and schema, and removes the corresponding creation record.
//
// @param request - DeleteMaterializedViewRequest
//
// @return DeleteMaterializedViewResponse
func (client *Client) DeleteMaterializedView(projectName *string, name *string, request *DeleteMaterializedViewRequest) (_result *DeleteMaterializedViewResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DeleteMaterializedViewResponse{}
	_body, _err := client.DeleteMaterializedViewWithOptions(projectName, name, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an MMA data source, including its migration plans and metadata.
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteMmsDataSourceResponse
func (client *Client) DeleteMmsDataSourceWithOptions(sourceId *string, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DeleteMmsDataSourceResponse, _err error) {
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteMmsDataSource"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/mms/datasources/" + dara.PercentEncode(dara.StringValue(sourceId))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteMmsDataSourceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an MMA data source, including its migration plans and metadata.
//
// @return DeleteMmsDataSourceResponse
func (client *Client) DeleteMmsDataSource(sourceId *string) (_result *DeleteMmsDataSourceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DeleteMmsDataSourceResponse{}
	_body, _err := client.DeleteMmsDataSourceWithOptions(sourceId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an MMA data migration plan.
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteMmsJobResponse
func (client *Client) DeleteMmsJobWithOptions(sourceId *string, jobId *string, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DeleteMmsJobResponse, _err error) {
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteMmsJob"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/mms/datasources/" + dara.PercentEncode(dara.StringValue(sourceId)) + "/jobs/" + dara.PercentEncode(dara.StringValue(jobId))),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteMmsJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an MMA data migration plan.
//
// @return DeleteMmsJobResponse
func (client *Client) DeleteMmsJob(sourceId *string, jobId *string) (_result *DeleteMmsJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DeleteMmsJobResponse{}
	_body, _err := client.DeleteMmsJobWithOptions(sourceId, jobId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a scheduled task.
//
// Description:
//
// Before you call this operation, make sure that you fully understand the <props="china">[billing methods and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/data-transfer-fees-hourly-billing)<props="intl">[billing methods and pricing](https://www.alibabacloud.com/help/maxcompute/product-overview/data-transfer-fees-hourly-billing) of exclusive resource groups and elastic reserved compute resources for Data Transmission.
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteMmsTimerResponse
func (client *Client) DeleteMmsTimerWithOptions(sourceId *string, timerId *string, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DeleteMmsTimerResponse, _err error) {
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteMmsTimer"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/mms/datasources/" + dara.PercentEncode(dara.StringValue(sourceId)) + "/timers/" + dara.PercentEncode(dara.StringValue(timerId))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteMmsTimerResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a scheduled task.
//
// Description:
//
// Before you call this operation, make sure that you fully understand the <props="china">[billing methods and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/data-transfer-fees-hourly-billing)<props="intl">[billing methods and pricing](https://www.alibabacloud.com/help/maxcompute/product-overview/data-transfer-fees-hourly-billing) of exclusive resource groups and elastic reserved compute resources for Data Transmission.
//
// @return DeleteMmsTimerResponse
func (client *Client) DeleteMmsTimer(sourceId *string, timerId *string) (_result *DeleteMmsTimerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DeleteMmsTimerResponse{}
	_body, _err := client.DeleteMmsTimerWithOptions(sourceId, timerId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a MaxCompute project. This operation is irreversible. Use caution when calling this API.
//
// @param request - DeleteProjectRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteProjectResponse
func (client *Client) DeleteProjectWithOptions(projectName *string, request *DeleteProjectRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DeleteProjectResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.IsLogical) {
		query["isLogical"] = request.IsLogical
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteProject"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(projectName))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteProjectResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a MaxCompute project. This operation is irreversible. Use caution when calling this API.
//
// @param request - DeleteProjectRequest
//
// @return DeleteProjectResponse
func (client *Client) DeleteProject(projectName *string, request *DeleteProjectRequest) (_result *DeleteProjectResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DeleteProjectResponse{}
	_body, _err := client.DeleteProjectWithOptions(projectName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a quota plan.
//
// @param request - DeleteQuotaPlanRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteQuotaPlanResponse
func (client *Client) DeleteQuotaPlanWithOptions(nickname *string, planName *string, request *DeleteQuotaPlanRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DeleteQuotaPlanResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteQuotaPlan"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/quotas/" + dara.PercentEncode(dara.StringValue(nickname)) + "/plans/" + dara.PercentEncode(dara.StringValue(planName))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteQuotaPlanResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a quota plan.
//
// @param request - DeleteQuotaPlanRequest
//
// @return DeleteQuotaPlanResponse
func (client *Client) DeleteQuotaPlan(nickname *string, planName *string, request *DeleteQuotaPlanRequest) (_result *DeleteQuotaPlanResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DeleteQuotaPlanResponse{}
	_body, _err := client.DeleteQuotaPlanWithOptions(nickname, planName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a project-level role in MaxCompute.
//
// @param request - DeleteRoleRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteRoleResponse
func (client *Client) DeleteRoleWithOptions(projectName *string, roleName *string, request *DeleteRoleRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DeleteRoleResponse, _err error) {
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
		Action:      dara.String("DeleteRole"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/roles/" + dara.PercentEncode(dara.StringValue(roleName))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteRoleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a project-level role in MaxCompute.
//
// @param request - DeleteRoleRequest
//
// @return DeleteRoleResponse
func (client *Client) DeleteRole(projectName *string, roleName *string, request *DeleteRoleRequest) (_result *DeleteRoleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DeleteRoleResponse{}
	_body, _err := client.DeleteRoleWithOptions(projectName, roleName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a schema in a specified MaxCompute project. The project name and schema name are used to locate the resource.
//
// @param request - DeleteSchemaRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteSchemaResponse
func (client *Client) DeleteSchemaWithOptions(projectName *string, schemaName *string, request *DeleteSchemaRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DeleteSchemaResponse, _err error) {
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
		Action:      dara.String("DeleteSchema"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/schemas/" + dara.PercentEncode(dara.StringValue(schemaName))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteSchemaResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a schema in a specified MaxCompute project. The project name and schema name are used to locate the resource.
//
// @param request - DeleteSchemaRequest
//
// @return DeleteSchemaResponse
func (client *Client) DeleteSchema(projectName *string, schemaName *string, request *DeleteSchemaRequest) (_result *DeleteSchemaResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DeleteSchemaResponse{}
	_body, _err := client.DeleteSchemaWithOptions(projectName, schemaName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of MaxCompute regions to retrieve region IDs, display names, and endpoints. The response varies based on the account used to invoke the API and the requested language.
//
// @param request - DescribeRegionsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeRegionsResponse
func (client *Client) DescribeRegionsWithOptions(request *DescribeRegionsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DescribeRegionsResponse, _err error) {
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
		Action:      dara.String("DescribeRegions"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/spi/regions"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeRegionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of MaxCompute regions to retrieve region IDs, display names, and endpoints. The response varies based on the account used to invoke the API and the requested language.
//
// @param request - DescribeRegionsRequest
//
// @return DescribeRegionsResponse
func (client *Client) DescribeRegions(request *DescribeRegionsRequest) (_result *DescribeRegionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DescribeRegionsResponse{}
	_body, _err := client.DescribeRegionsWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Checks whether the account that initiates the current call already has an instance of the specified commodity in the current region based on the commodity code.
//
// @param request - ExistLxResourcesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ExistLxResourcesResponse
func (client *Client) ExistLxResourcesWithOptions(commodityCode *string, request *ExistLxResourcesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ExistLxResourcesResponse, _err error) {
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
		Action:      dara.String("ExistLxResources"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/lxResources/" + dara.PercentEncode(dara.StringValue(commodityCode)) + "/exist"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ExistLxResourcesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Checks whether the account that initiates the current call already has an instance of the specified commodity in the current region based on the commodity code.
//
// @param request - ExistLxResourcesRequest
//
// @return ExistLxResourcesResponse
func (client *Client) ExistLxResources(commodityCode *string, request *ExistLxResourcesRequest) (_result *ExistLxResourcesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ExistLxResourcesResponse{}
	_body, _err := client.ExistLxResourcesWithOptions(commodityCode, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Checks whether the current caller identity has the ACL permissions for a specified operation on a group of objects of the same type in a specified project. Returns the check result for each object.
//
// @param request - GetAclAuthInfoRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAclAuthInfoResponse
func (client *Client) GetAclAuthInfoWithOptions(projectName *string, request *GetAclAuthInfoRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetAclAuthInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ActionType) {
		query["actionType"] = request.ActionType
	}

	if !dara.IsNil(request.ObjectType) {
		query["objectType"] = request.ObjectType
	}

	if !dara.IsNil(request.SchemaName) {
		query["schemaName"] = request.SchemaName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    request.Body,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAclAuthInfo"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/auth"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAclAuthInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Checks whether the current caller identity has the ACL permissions for a specified operation on a group of objects of the same type in a specified project. Returns the check result for each object.
//
// @param request - GetAclAuthInfoRequest
//
// @return GetAclAuthInfoResponse
func (client *Client) GetAclAuthInfo(projectName *string, request *GetAclAuthInfoRequest) (_result *GetAclAuthInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetAclAuthInfoResponse{}
	_body, _err := client.GetAclAuthInfoWithOptions(projectName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the estimated benefits of auto-clustering for the current tenant in the current region, summarizing the number of benefiting jobs and the estimated volume of saved shuffle data by analysis batch.
//
// @param request - GetAutoClusterEstimatedUtilityRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAutoClusterEstimatedUtilityResponse
func (client *Client) GetAutoClusterEstimatedUtilityWithOptions(request *GetAutoClusterEstimatedUtilityRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetAutoClusterEstimatedUtilityResponse, _err error) {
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

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAutoClusterEstimatedUtility"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/autoCluster/estimatedUtility"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAutoClusterEstimatedUtilityResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the estimated benefits of auto-clustering for the current tenant in the current region, summarizing the number of benefiting jobs and the estimated volume of saved shuffle data by analysis batch.
//
// @param request - GetAutoClusterEstimatedUtilityRequest
//
// @return GetAutoClusterEstimatedUtilityResponse
func (client *Client) GetAutoClusterEstimatedUtility(request *GetAutoClusterEstimatedUtilityRequest) (_result *GetAutoClusterEstimatedUtilityResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetAutoClusterEstimatedUtilityResponse{}
	_body, _err := client.GetAutoClusterEstimatedUtilityWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the number of optimizable jobs and the estimated volume of saved shuffle data for a project in a specified analysis batch. You can filter the results by schema and table.
//
// @param request - GetAutoClusterEstimatedUtilityByProjectRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAutoClusterEstimatedUtilityByProjectResponse
func (client *Client) GetAutoClusterEstimatedUtilityByProjectWithOptions(project *string, request *GetAutoClusterEstimatedUtilityByProjectRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetAutoClusterEstimatedUtilityByProjectResponse, _err error) {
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

	if !dara.IsNil(request.Schema) {
		query["schema"] = request.Schema
	}

	if !dara.IsNil(request.Table) {
		query["table"] = request.Table
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAutoClusterEstimatedUtilityByProject"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(project)) + "/autoCluster/estimatedUtility"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAutoClusterEstimatedUtilityByProjectResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the number of optimizable jobs and the estimated volume of saved shuffle data for a project in a specified analysis batch. You can filter the results by schema and table.
//
// @param request - GetAutoClusterEstimatedUtilityByProjectRequest
//
// @return GetAutoClusterEstimatedUtilityByProjectResponse
func (client *Client) GetAutoClusterEstimatedUtilityByProject(project *string, request *GetAutoClusterEstimatedUtilityByProjectRequest) (_result *GetAutoClusterEstimatedUtilityByProjectResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetAutoClusterEstimatedUtilityByProjectResponse{}
	_body, _err := client.GetAutoClusterEstimatedUtilityByProjectWithOptions(project, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the current clustering configuration and actual benefits of a table, including the number of benefited jobs, saved compute unit (CU) hours, and shuffle data volume. Returns the current configuration of the table even if no benefit records exist.
//
// @param request - GetAutoClusterInfoRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAutoClusterInfoResponse
func (client *Client) GetAutoClusterInfoWithOptions(project *string, table *string, request *GetAutoClusterInfoRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetAutoClusterInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Schema) {
		query["schema"] = request.Schema
	}

	if !dara.IsNil(request.SinceCreated) {
		query["sinceCreated"] = request.SinceCreated
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAutoClusterInfo"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(project)) + "/tables/" + dara.PercentEncode(dara.StringValue(table)) + "/autoCluster/info"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAutoClusterInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the current clustering configuration and actual benefits of a table, including the number of benefited jobs, saved compute unit (CU) hours, and shuffle data volume. Returns the current configuration of the table even if no benefit records exist.
//
// @param request - GetAutoClusterInfoRequest
//
// @return GetAutoClusterInfoResponse
func (client *Client) GetAutoClusterInfo(project *string, table *string, request *GetAutoClusterInfoRequest) (_result *GetAutoClusterInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetAutoClusterInfoResponse{}
	_body, _err := client.GetAutoClusterInfoWithOptions(project, table, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the current clustering configuration, recommended configuration, and estimated shuffle benefits of a specified table. You can view the corresponding table modification SQL statement when a recommendation is available.
//
// @param request - GetAutoClusterSuggestionRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAutoClusterSuggestionResponse
func (client *Client) GetAutoClusterSuggestionWithOptions(project *string, table *string, request *GetAutoClusterSuggestionRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetAutoClusterSuggestionResponse, _err error) {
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

	if !dara.IsNil(request.Schema) {
		query["schema"] = request.Schema
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAutoClusterSuggestion"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(project)) + "/tables/" + dara.PercentEncode(dara.StringValue(table)) + "/autoCluster/suggestion"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAutoClusterSuggestionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the current clustering configuration, recommended configuration, and estimated shuffle benefits of a specified table. You can view the corresponding table modification SQL statement when a recommendation is available.
//
// @param request - GetAutoClusterSuggestionRequest
//
// @return GetAutoClusterSuggestionResponse
func (client *Client) GetAutoClusterSuggestion(project *string, table *string, request *GetAutoClusterSuggestionRequest) (_result *GetAutoClusterSuggestionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetAutoClusterSuggestionResponse{}
	_body, _err := client.GetAutoClusterSuggestionWithOptions(project, table, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Summarizes the actual benefits of clustering for the current tenant in the current region, including the number of benefited jobs, saved compute unit (CU) hours, and shuffle data volume. Retrieves the benefits for the last day or the cumulative benefits since clustering was applied.
//
// @param request - GetAutoClusterUtilityRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAutoClusterUtilityResponse
func (client *Client) GetAutoClusterUtilityWithOptions(request *GetAutoClusterUtilityRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetAutoClusterUtilityResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.SinceCreated) {
		query["sinceCreated"] = request.SinceCreated
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAutoClusterUtility"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/autoCluster/utility"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAutoClusterUtilityResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Summarizes the actual benefits of clustering for the current tenant in the current region, including the number of benefited jobs, saved compute unit (CU) hours, and shuffle data volume. Retrieves the benefits for the last day or the cumulative benefits since clustering was applied.
//
// @param request - GetAutoClusterUtilityRequest
//
// @return GetAutoClusterUtilityResponse
func (client *Client) GetAutoClusterUtility(request *GetAutoClusterUtilityRequest) (_result *GetAutoClusterUtilityResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetAutoClusterUtilityResponse{}
	_body, _err := client.GetAutoClusterUtilityWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Summarizes the actual benefits of auto-clustering for a project, including the number of benefited jobs, saved compute unit (CU) hours, and shuffle data volume. You can filter the results by schema and table.
//
// @param request - GetAutoClusterUtilityByProjectRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAutoClusterUtilityByProjectResponse
func (client *Client) GetAutoClusterUtilityByProjectWithOptions(project *string, request *GetAutoClusterUtilityByProjectRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetAutoClusterUtilityByProjectResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Schema) {
		query["schema"] = request.Schema
	}

	if !dara.IsNil(request.SinceCreated) {
		query["sinceCreated"] = request.SinceCreated
	}

	if !dara.IsNil(request.Table) {
		query["table"] = request.Table
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAutoClusterUtilityByProject"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(project)) + "/autoCluster/utility"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAutoClusterUtilityByProjectResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Summarizes the actual benefits of auto-clustering for a project, including the number of benefited jobs, saved compute unit (CU) hours, and shuffle data volume. You can filter the results by schema and table.
//
// @param request - GetAutoClusterUtilityByProjectRequest
//
// @return GetAutoClusterUtilityByProjectResponse
func (client *Client) GetAutoClusterUtilityByProject(project *string, request *GetAutoClusterUtilityByProjectRequest) (_result *GetAutoClusterUtilityByProjectResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetAutoClusterUtilityByProjectResponse{}
	_body, _err := client.GetAutoClusterUtilityByProjectWithOptions(project, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the latest statistics information of an automatic materialized view in a specified project, including the definition, storage size, and row count.
//
// @param request - GetAutoMvDetailRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAutoMvDetailResponse
func (client *Client) GetAutoMvDetailWithOptions(project *string, name *string, request *GetAutoMvDetailRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetAutoMvDetailResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Schema) {
		query["schema"] = request.Schema
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAutoMvDetail"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/projects/" + dara.PercentEncode(dara.StringValue(project)) + "/autoMv/" + dara.PercentEncode(dara.StringValue(name)) + "/detail"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAutoMvDetailResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the latest statistics information of an automatic materialized view in a specified project, including the definition, storage size, and row count.
//
// @param request - GetAutoMvDetailRequest
//
// @return GetAutoMvDetailResponse
func (client *Client) GetAutoMvDetail(project *string, name *string, request *GetAutoMvDetailRequest) (_result *GetAutoMvDetailResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetAutoMvDetailResponse{}
	_body, _err := client.GetAutoMvDetailWithOptions(project, name, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Summarizes the benefits and average storage usage of automatic materialized views for the current tenant within a specified date range.
//
// @param request - GetAutoMvUtilityRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAutoMvUtilityResponse
func (client *Client) GetAutoMvUtilityWithOptions(request *GetAutoMvUtilityRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetAutoMvUtilityResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.From) {
		query["from"] = request.From
	}

	if !dara.IsNil(request.To) {
		query["to"] = request.To
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAutoMvUtility"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/projects/autoMv/utility"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAutoMvUtilityResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Summarizes the benefits and average storage usage of automatic materialized views for the current tenant within a specified date range.
//
// @param request - GetAutoMvUtilityRequest
//
// @return GetAutoMvUtilityResponse
func (client *Client) GetAutoMvUtility(request *GetAutoMvUtilityRequest) (_result *GetAutoMvUtilityResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetAutoMvUtilityResponse{}
	_body, _err := client.GetAutoMvUtilityWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Summarizes the benefits and average storage usage of automatic materialized views for a specified project within a specified date range.
//
// @param request - GetAutoMvUtilityByProjectRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAutoMvUtilityByProjectResponse
func (client *Client) GetAutoMvUtilityByProjectWithOptions(project *string, request *GetAutoMvUtilityByProjectRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetAutoMvUtilityByProjectResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.From) {
		query["from"] = request.From
	}

	if !dara.IsNil(request.To) {
		query["to"] = request.To
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAutoMvUtilityByProject"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/projects/" + dara.PercentEncode(dara.StringValue(project)) + "/autoMv/utility"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAutoMvUtilityByProjectResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Summarizes the benefits and average storage usage of automatic materialized views for a specified project within a specified date range.
//
// @param request - GetAutoMvUtilityByProjectRequest
//
// @return GetAutoMvUtilityByProjectResponse
func (client *Client) GetAutoMvUtilityByProject(project *string, request *GetAutoMvUtilityByProjectRequest) (_result *GetAutoMvUtilityByProjectResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetAutoMvUtilityByProjectResponse{}
	_body, _err := client.GetAutoMvUtilityByProjectWithOptions(project, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the daily statistics of automatic materialized view metrics for the current tenant within a specified date range. You can view daily or cumulative values.
//
// @param request - GetAutoMvUtilityTrendRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAutoMvUtilityTrendResponse
func (client *Client) GetAutoMvUtilityTrendWithOptions(request *GetAutoMvUtilityTrendRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetAutoMvUtilityTrendResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.From) {
		query["from"] = request.From
	}

	if !dara.IsNil(request.IsAccumulate) {
		query["isAccumulate"] = request.IsAccumulate
	}

	if !dara.IsNil(request.To) {
		query["to"] = request.To
	}

	if !dara.IsNil(request.Type) {
		query["type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAutoMvUtilityTrend"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/projects/autoMv/trend"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAutoMvUtilityTrendResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the daily statistics of automatic materialized view metrics for the current tenant within a specified date range. You can view daily or cumulative values.
//
// @param request - GetAutoMvUtilityTrendRequest
//
// @return GetAutoMvUtilityTrendResponse
func (client *Client) GetAutoMvUtilityTrend(request *GetAutoMvUtilityTrendRequest) (_result *GetAutoMvUtilityTrendResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetAutoMvUtilityTrendResponse{}
	_body, _err := client.GetAutoMvUtilityTrendWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the daily automatic materialized view metrics for a specified project within a specified date range, supporting both daily and cumulative values.
//
// @param request - GetAutoMvUtilityTrendByProjectRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAutoMvUtilityTrendByProjectResponse
func (client *Client) GetAutoMvUtilityTrendByProjectWithOptions(project *string, request *GetAutoMvUtilityTrendByProjectRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetAutoMvUtilityTrendByProjectResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.From) {
		query["from"] = request.From
	}

	if !dara.IsNil(request.IsAccumulate) {
		query["isAccumulate"] = request.IsAccumulate
	}

	if !dara.IsNil(request.To) {
		query["to"] = request.To
	}

	if !dara.IsNil(request.Type) {
		query["type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAutoMvUtilityTrendByProject"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/projects/" + dara.PercentEncode(dara.StringValue(project)) + "/autoMv/trend"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAutoMvUtilityTrendByProjectResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the daily automatic materialized view metrics for a specified project within a specified date range, supporting both daily and cumulative values.
//
// @param request - GetAutoMvUtilityTrendByProjectRequest
//
// @return GetAutoMvUtilityTrendByProjectResponse
func (client *Client) GetAutoMvUtilityTrendByProject(project *string, request *GetAutoMvUtilityTrendByProjectRequest) (_result *GetAutoMvUtilityTrendByProjectResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetAutoMvUtilityTrendByProjectResponse{}
	_body, _err := client.GetAutoMvUtilityTrendByProjectWithOptions(project, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the active compute quota plan.
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetComputeEffectivePlanResponse
func (client *Client) GetComputeEffectivePlanWithOptions(nickname *string, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetComputeEffectivePlanResponse, _err error) {
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetComputeEffectivePlan"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/quotas/" + dara.PercentEncode(dara.StringValue(nickname)) + "/computeEffectivePlan/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetComputeEffectivePlanResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the active compute quota plan.
//
// @return GetComputeEffectivePlanResponse
func (client *Client) GetComputeEffectivePlan(nickname *string) (_result *GetComputeEffectivePlanResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetComputeEffectivePlanResponse{}
	_body, _err := client.GetComputeEffectivePlanWithOptions(nickname, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of a single compute quota plan.
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetComputeQuotaPlanResponse
func (client *Client) GetComputeQuotaPlanWithOptions(nickname *string, planName *string, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetComputeQuotaPlanResponse, _err error) {
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetComputeQuotaPlan"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/quotas/" + dara.PercentEncode(dara.StringValue(nickname)) + "/computeQuotaPlan/" + dara.PercentEncode(dara.StringValue(planName))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetComputeQuotaPlanResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a single compute quota plan.
//
// @return GetComputeQuotaPlanResponse
func (client *Client) GetComputeQuotaPlan(nickname *string, planName *string) (_result *GetComputeQuotaPlanResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetComputeQuotaPlanResponse{}
	_body, _err := client.GetComputeQuotaPlanWithOptions(nickname, planName, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Displays the time-specific configuration of compute quota.
//
// @param request - GetComputeQuotaScheduleRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetComputeQuotaScheduleResponse
func (client *Client) GetComputeQuotaScheduleWithOptions(nickname *string, request *GetComputeQuotaScheduleRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetComputeQuotaScheduleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DisplayTimezone) {
		query["displayTimezone"] = request.DisplayTimezone
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetComputeQuotaSchedule"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/quotas/" + dara.PercentEncode(dara.StringValue(nickname)) + "/computeQuotaSchedule"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetComputeQuotaScheduleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Displays the time-specific configuration of compute quota.
//
// @param request - GetComputeQuotaScheduleRequest
//
// @return GetComputeQuotaScheduleResponse
func (client *Client) GetComputeQuotaSchedule(nickname *string, request *GetComputeQuotaScheduleRequest) (_result *GetComputeQuotaScheduleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetComputeQuotaScheduleResponse{}
	_body, _err := client.GetComputeQuotaScheduleWithOptions(nickname, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the message history of a specified session by using paging, including reply content, execution process blocks, timelines, workflow plans, and execution results, and optionally refreshes the status of analysis runs.
//
// @param request - GetConversationMessagesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetConversationMessagesResponse
func (client *Client) GetConversationMessagesWithOptions(conversationId *string, request *GetConversationMessagesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetConversationMessagesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.MaxResults) {
		query["maxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["nextToken"] = request.NextToken
	}

	if !dara.IsNil(request.RefreshRuns) {
		query["refreshRuns"] = request.RefreshRuns
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetConversationMessages"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/ai/conversations/" + dara.PercentEncode(dara.StringValue(conversationId)) + "/messages"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetConversationMessagesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the message history of a specified session by using paging, including reply content, execution process blocks, timelines, workflow plans, and execution results, and optionally refreshes the status of analysis runs.
//
// @param request - GetConversationMessagesRequest
//
// @return GetConversationMessagesResponse
func (client *Client) GetConversationMessages(conversationId *string, request *GetConversationMessagesRequest) (_result *GetConversationMessagesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetConversationMessagesResponse{}
	_body, _err := client.GetConversationMessagesWithOptions(conversationId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the daily cross-region replication trends of a specified MaxCompute project. This operation retrieves the data volume of the source project, the volume of replicated data, and the daily replication traffic. You must specify the backup region, start date, and end date. If no matching replication tasks are found, an empty list is returned.
//
// @param request - GetCrossRegionReplicationTrendsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetCrossRegionReplicationTrendsResponse
func (client *Client) GetCrossRegionReplicationTrendsWithOptions(projectName *string, request *GetCrossRegionReplicationTrendsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetCrossRegionReplicationTrendsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BackupRegion) {
		query["backupRegion"] = request.BackupRegion
	}

	if !dara.IsNil(request.EndDate) {
		query["endDate"] = request.EndDate
	}

	if !dara.IsNil(request.StartDate) {
		query["startDate"] = request.StartDate
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetCrossRegionReplicationTrends"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/crossRegionReplications/" + dara.PercentEncode(dara.StringValue(projectName)) + "/repTrends"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetCrossRegionReplicationTrendsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the daily cross-region replication trends of a specified MaxCompute project. This operation retrieves the data volume of the source project, the volume of replicated data, and the daily replication traffic. You must specify the backup region, start date, and end date. If no matching replication tasks are found, an empty list is returned.
//
// @param request - GetCrossRegionReplicationTrendsRequest
//
// @return GetCrossRegionReplicationTrendsResponse
func (client *Client) GetCrossRegionReplicationTrends(projectName *string, request *GetCrossRegionReplicationTrendsRequest) (_result *GetCrossRegionReplicationTrendsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetCrossRegionReplicationTrendsResponse{}
	_body, _err := client.GetCrossRegionReplicationTrendsWithOptions(projectName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the number of diagnostic tasks.
//
// @param request - GetDiagnosisCountRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDiagnosisCountResponse
func (client *Client) GetDiagnosisCountWithOptions(request *GetDiagnosisCountRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetDiagnosisCountResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.From) {
		query["from"] = request.From
	}

	if !dara.IsNil(request.To) {
		query["to"] = request.To
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDiagnosisCount"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/jobinsight/count"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDiagnosisCountResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the number of diagnostic tasks.
//
// @param request - GetDiagnosisCountRequest
//
// @return GetDiagnosisCountResponse
func (client *Client) GetDiagnosisCount(request *GetDiagnosisCountRequest) (_result *GetDiagnosisCountResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetDiagnosisCountResponse{}
	_body, _err := client.GetDiagnosisCountWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the zone-disaster recovery details of a specified MaxCompute project, including the storage disaster recovery status of the project, the storage and compute disaster recovery status of each zone, and the disaster recovery creation time. If the project has no disaster recovery registration records, the data field is empty.
//
// @param request - GetDisasterRecoveryRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDisasterRecoveryResponse
func (client *Client) GetDisasterRecoveryWithOptions(projectName *string, request *GetDisasterRecoveryRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetDisasterRecoveryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDisasterRecovery"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/disasterRecoveries/" + dara.PercentEncode(dara.StringValue(projectName))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDisasterRecoveryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the zone-disaster recovery details of a specified MaxCompute project, including the storage disaster recovery status of the project, the storage and compute disaster recovery status of each zone, and the disaster recovery creation time. If the project has no disaster recovery registration records, the data field is empty.
//
// @param request - GetDisasterRecoveryRequest
//
// @return GetDisasterRecoveryResponse
func (client *Client) GetDisasterRecovery(projectName *string, request *GetDisasterRecoveryRequest) (_result *GetDisasterRecoveryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetDisasterRecoveryResponse{}
	_body, _err := client.GetDisasterRecoveryWithOptions(projectName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the planned and actual resource usage of Elastic Compute Service (ECS) quotas for the tenant and region of the current call. You can aggregate CPU and memory metrics by average or maximum value. The maximum query time range is 7 days.
//
// @param request - GetEcsQuotaUsageRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetEcsQuotaUsageResponse
func (client *Client) GetEcsQuotaUsageWithOptions(nickname *string, request *GetEcsQuotaUsageRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetEcsQuotaUsageResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AggMethod) {
		query["aggMethod"] = request.AggMethod
	}

	if !dara.IsNil(request.From) {
		query["from"] = request.From
	}

	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.SubQuotaNickname) {
		query["subQuotaNickname"] = request.SubQuotaNickname
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	if !dara.IsNil(request.To) {
		query["to"] = request.To
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetEcsQuotaUsage"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/quotas/ecs/" + dara.PercentEncode(dara.StringValue(nickname)) + "/usage"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetEcsQuotaUsageResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the planned and actual resource usage of Elastic Compute Service (ECS) quotas for the tenant and region of the current call. You can aggregate CPU and memory metrics by average or maximum value. The maximum query time range is 7 days.
//
// @param request - GetEcsQuotaUsageRequest
//
// @return GetEcsQuotaUsageResponse
func (client *Client) GetEcsQuotaUsage(nickname *string, request *GetEcsQuotaUsageRequest) (_result *GetEcsQuotaUsageResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetEcsQuotaUsageResponse{}
	_body, _err := client.GetEcsQuotaUsageWithOptions(nickname, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the active plan for a specified MaxCompute quota and returns the plan name and quota group configurations. The result includes sub-quota configurations if sub-quotas exist.
//
// @param request - GetEffectivePlanRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetEffectivePlanResponse
func (client *Client) GetEffectivePlanWithOptions(nickname *string, request *GetEffectivePlanRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetEffectivePlanResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetEffectivePlan"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/quotas/" + dara.PercentEncode(dara.StringValue(nickname)) + "/effectivePlan/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetEffectivePlanResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the active plan for a specified MaxCompute quota and returns the plan name and quota group configurations. The result includes sub-quota configurations if sub-quotas exist.
//
// @param request - GetEffectivePlanRequest
//
// @return GetEffectivePlanResponse
func (client *Client) GetEffectivePlan(nickname *string, request *GetEffectivePlanRequest) (_result *GetEffectivePlanResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetEffectivePlanResponse{}
	_body, _err := client.GetEffectivePlanWithOptions(nickname, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the fault information of a job.
//
// @param tmpReq - GetErrorMsgRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetErrorMsgResponse
func (client *Client) GetErrorMsgWithOptions(project *string, instance *string, tmpReq *GetErrorMsgRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetErrorMsgResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetErrorMsgShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ExtendParams) {
		request.ExtendParamsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ExtendParams, dara.String("extendParams"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Subkeys) {
		request.SubkeysShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Subkeys, dara.String("subkeys"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AccessId) {
		query["accessId"] = request.AccessId
	}

	if !dara.IsNil(request.AccessKey) {
		query["accessKey"] = request.AccessKey
	}

	if !dara.IsNil(request.AuthType) {
		query["authType"] = request.AuthType
	}

	if !dara.IsNil(request.ExtendParamsShrink) {
		query["extendParams"] = request.ExtendParamsShrink
	}

	if !dara.IsNil(request.H) {
		query["h"] = request.H
	}

	if !dara.IsNil(request.InstanceId) {
		query["instanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ProjectName) {
		query["projectName"] = request.ProjectName
	}

	if !dara.IsNil(request.SubkeysShrink) {
		query["subkeys"] = request.SubkeysShrink
	}

	if !dara.IsNil(request.Token) {
		query["token"] = request.Token
	}

	if !dara.IsNil(request.YunKp) {
		query["yunKp"] = request.YunKp
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetErrorMsg"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/inner/logview/project/" + dara.PercentEncode(dara.StringValue(project)) + "/instance/" + dara.PercentEncode(dara.StringValue(instance)) + "/errorMsg"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetErrorMsgResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the fault information of a job.
//
// @param request - GetErrorMsgRequest
//
// @return GetErrorMsgResponse
func (client *Client) GetErrorMsg(project *string, instance *string, request *GetErrorMsgRequest) (_result *GetErrorMsgResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetErrorMsgResponse{}
	_body, _err := client.GetErrorMsgWithOptions(project, instance, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Returns a deduplicated list of regions where the current account has MaxCompute user resources. The list can be filtered by billing method and region.
//
// @param request - GetExistUserResourceRegionRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetExistUserResourceRegionResponse
func (client *Client) GetExistUserResourceRegionWithOptions(request *GetExistUserResourceRegionRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetExistUserResourceRegionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BillingMethod) {
		query["billingMethod"] = request.BillingMethod
	}

	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetExistUserResourceRegion"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/userResources/regions"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetExistUserResourceRegionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Returns a deduplicated list of regions where the current account has MaxCompute user resources. The list can be filtered by billing method and region.
//
// @param request - GetExistUserResourceRegionRequest
//
// @return GetExistUserResourceRegionResponse
func (client *Client) GetExistUserResourceRegion(request *GetExistUserResourceRegionRequest) (_result *GetExistUserResourceRegionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetExistUserResourceRegionResponse{}
	_body, _err := client.GetExistUserResourceRegionWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the metadata of a function based on the project, schema, and function name, including the implementation class, referenced resources, owner, and creation time.
//
// @param request - GetFunctionInfoRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetFunctionInfoResponse
func (client *Client) GetFunctionInfoWithOptions(projectName *string, functionName *string, request *GetFunctionInfoRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetFunctionInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.SchemaName) {
		query["schemaName"] = request.SchemaName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetFunctionInfo"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/functions/" + dara.PercentEncode(dara.StringValue(functionName))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetFunctionInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the metadata of a function based on the project, schema, and function name, including the implementation class, referenced resources, owner, and creation time.
//
// @param request - GetFunctionInfoRequest
//
// @return GetFunctionInfoResponse
func (client *Client) GetFunctionInfo(projectName *string, functionName *string, request *GetFunctionInfoRequest) (_result *GetFunctionInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetFunctionInfoResponse{}
	_body, _err := client.GetFunctionInfoWithOptions(projectName, functionName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the Fuxi Sensor data of a specified job instance by log ID and time range.
//
// @param tmpReq - GetFuxiSensorRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetFuxiSensorResponse
func (client *Client) GetFuxiSensorWithOptions(project *string, instance *string, tmpReq *GetFuxiSensorRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetFuxiSensorResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetFuxiSensorShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ExtendParams) {
		request.ExtendParamsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ExtendParams, dara.String("extendParams"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Subkeys) {
		request.SubkeysShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Subkeys, dara.String("subkeys"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AccessId) {
		query["accessId"] = request.AccessId
	}

	if !dara.IsNil(request.AccessKey) {
		query["accessKey"] = request.AccessKey
	}

	if !dara.IsNil(request.AuthType) {
		query["authType"] = request.AuthType
	}

	if !dara.IsNil(request.ExtendParamsShrink) {
		query["extendParams"] = request.ExtendParamsShrink
	}

	if !dara.IsNil(request.H) {
		query["h"] = request.H
	}

	if !dara.IsNil(request.InstanceId) {
		query["instanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ProjectName) {
		query["projectName"] = request.ProjectName
	}

	if !dara.IsNil(request.SubkeysShrink) {
		query["subkeys"] = request.SubkeysShrink
	}

	if !dara.IsNil(request.Token) {
		query["token"] = request.Token
	}

	if !dara.IsNil(request.YunKp) {
		query["yunKp"] = request.YunKp
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetFuxiSensor"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/inner/logview/project/" + dara.PercentEncode(dara.StringValue(project)) + "/instance/" + dara.PercentEncode(dara.StringValue(instance)) + "/fuxisensor"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetFuxiSensorResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the Fuxi Sensor data of a specified job instance by log ID and time range.
//
// @param request - GetFuxiSensorRequest
//
// @return GetFuxiSensorResponse
func (client *Client) GetFuxiSensor(project *string, instance *string, request *GetFuxiSensorRequest) (_result *GetFuxiSensorResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetFuxiSensorResponse{}
	_body, _err := client.GetFuxiSensorWithOptions(project, instance, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries whether the current tenant supports creating multi-zone MaxCompute projects in the requested region.
//
// @param request - GetIfSupportMultiAzRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetIfSupportMultiAzResponse
func (client *Client) GetIfSupportMultiAzWithOptions(request *GetIfSupportMultiAzRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetIfSupportMultiAzResponse, _err error) {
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
		Action:      dara.String("GetIfSupportMultiAz"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/multiAz/support"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetIfSupportMultiAzResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries whether the current tenant supports creating multi-zone MaxCompute projects in the requested region.
//
// @param request - GetIfSupportMultiAzRequest
//
// @return GetIfSupportMultiAzResponse
func (client *Client) GetIfSupportMultiAz(request *GetIfSupportMultiAzRequest) (_result *GetIfSupportMultiAzResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetIfSupportMultiAzResponse{}
	_body, _err := client.GetIfSupportMultiAzWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of an image by name and type. You can view the status and source for custom images, and the version and labels for built-in images.
//
// @param request - GetImageRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetImageResponse
func (client *Client) GetImageWithOptions(name *string, request *GetImageRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetImageResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Type) {
		query["type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetImage"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/images/" + dara.PercentEncode(dara.StringValue(name))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetImageResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of an image by name and type. You can view the status and source for custom images, and the version and labels for built-in images.
//
// @param request - GetImageRequest
//
// @return GetImageResponse
func (client *Client) GetImage(name *string, request *GetImageRequest) (_result *GetImageResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetImageResponse{}
	_body, _err := client.GetImageWithOptions(name, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// @param request - GetJobAnalyzeQuotaDistributionRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetJobAnalyzeQuotaDistributionResponse
func (client *Client) GetJobAnalyzeQuotaDistributionWithOptions(request *GetJobAnalyzeQuotaDistributionRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetJobAnalyzeQuotaDistributionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["instanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Project) {
		query["project"] = request.Project
	}

	if !dara.IsNil(request.QuotaNickname) {
		query["quotaNickname"] = request.QuotaNickname
	}

	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	if !dara.IsNil(request.Timestamp) {
		query["timestamp"] = request.Timestamp
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetJobAnalyzeQuotaDistribution"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/jobs/analyze/quota/distribution"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetJobAnalyzeQuotaDistributionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// @param request - GetJobAnalyzeQuotaDistributionRequest
//
// @return GetJobAnalyzeQuotaDistributionResponse
func (client *Client) GetJobAnalyzeQuotaDistribution(request *GetJobAnalyzeQuotaDistributionRequest) (_result *GetJobAnalyzeQuotaDistributionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetJobAnalyzeQuotaDistributionResponse{}
	_body, _err := client.GetJobAnalyzeQuotaDistributionWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// @param request - GetJobAnalyzeQuotaUsageRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetJobAnalyzeQuotaUsageResponse
func (client *Client) GetJobAnalyzeQuotaUsageWithOptions(request *GetJobAnalyzeQuotaUsageRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetJobAnalyzeQuotaUsageResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["instanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Project) {
		query["project"] = request.Project
	}

	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetJobAnalyzeQuotaUsage"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/jobs/analyze/quota/usage"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetJobAnalyzeQuotaUsageResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// @param request - GetJobAnalyzeQuotaUsageRequest
//
// @return GetJobAnalyzeQuotaUsageResponse
func (client *Client) GetJobAnalyzeQuotaUsage(request *GetJobAnalyzeQuotaUsageRequest) (_result *GetJobAnalyzeQuotaUsageResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetJobAnalyzeQuotaUsageResponse{}
	_body, _err := client.GetJobAnalyzeQuotaUsageWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// @param request - GetJobCountRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetJobCountResponse
func (client *Client) GetJobCountWithOptions(request *GetJobCountRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetJobCountResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.From) {
		query["from"] = request.From
	}

	if !dara.IsNil(request.Status) {
		query["status"] = request.Status
	}

	if !dara.IsNil(request.To) {
		query["to"] = request.To
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetJobCount"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/jobs/count"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetJobCountResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// @param request - GetJobCountRequest
//
// @return GetJobCountResponse
func (client *Client) GetJobCount(request *GetJobCountRequest) (_result *GetJobCountResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetJobCountResponse{}
	_body, _err := client.GetJobCountWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the basic information of a single job.
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetJobInfoResponse
func (client *Client) GetJobInfoWithOptions(instanceId *string, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetJobInfoResponse, _err error) {
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetJobInfo"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/jobs/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/info"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetJobInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the basic information of a single job.
//
// @return GetJobInfoResponse
func (client *Client) GetJobInfo(instanceId *string) (_result *GetJobInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetJobInfoResponse{}
	_body, _err := client.GetJobInfoWithOptions(instanceId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// @param request - GetJobLogViewRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetJobLogViewResponse
func (client *Client) GetJobLogViewWithOptions(instanceId *string, request *GetJobLogViewRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetJobLogViewResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ProjectName) {
		query["projectName"] = request.ProjectName
	}

	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetJobLogView"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/jobs/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/logView"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetJobLogViewResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// @param request - GetJobLogViewRequest
//
// @return GetJobLogViewResponse
func (client *Client) GetJobLogView(instanceId *string, request *GetJobLogViewRequest) (_result *GetJobLogViewResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetJobLogViewResponse{}
	_body, _err := client.GetJobLogViewWithOptions(instanceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs statistics on all jobs that are complete on a specified day and obtains the total resource usage of each job executor on a daily basis.
//
// @param tmpReq - GetJobResourceUsageRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetJobResourceUsageResponse
func (client *Client) GetJobResourceUsageWithOptions(tmpReq *GetJobResourceUsageRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetJobResourceUsageResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetJobResourceUsageShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.JobOwnerList) {
		request.JobOwnerListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.JobOwnerList, dara.String("jobOwnerList"), dara.String("simple"))
	}

	if !dara.IsNil(tmpReq.QuotaNicknameList) {
		request.QuotaNicknameListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.QuotaNicknameList, dara.String("quotaNicknameList"), dara.String("simple"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.Date) {
		query["date"] = request.Date
	}

	if !dara.IsNil(request.JobOwnerListShrink) {
		query["jobOwnerList"] = request.JobOwnerListShrink
	}

	if !dara.IsNil(request.PageNumber) {
		query["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.QuotaNicknameListShrink) {
		query["quotaNicknameList"] = request.QuotaNicknameListShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetJobResourceUsage"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/jobs/resourceUsage"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetJobResourceUsageResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs statistics on all jobs that are complete on a specified day and obtains the total resource usage of each job executor on a daily basis.
//
// @param request - GetJobResourceUsageRequest
//
// @return GetJobResourceUsageResponse
func (client *Client) GetJobResourceUsage(request *GetJobResourceUsageRequest) (_result *GetJobResourceUsageResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetJobResourceUsageResponse{}
	_body, _err := client.GetJobResourceUsageWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// @param request - GetJobSummaryByPreComputeRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetJobSummaryByPreComputeResponse
func (client *Client) GetJobSummaryByPreComputeWithOptions(request *GetJobSummaryByPreComputeRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetJobSummaryByPreComputeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    request.Body,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetJobSummaryByPreCompute"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/jobs/summarizeByPreCompute"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetJobSummaryByPreComputeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// @param request - GetJobSummaryByPreComputeRequest
//
// @return GetJobSummaryByPreComputeResponse
func (client *Client) GetJobSummaryByPreCompute(request *GetJobSummaryByPreComputeRequest) (_result *GetJobSummaryByPreComputeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetJobSummaryByPreComputeResponse{}
	_body, _err := client.GetJobSummaryByPreComputeWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the running status and configuration of a Livy server by name, or refreshes the access token.
//
// Description:
//
// Before you call this operation, make sure that you fully understand the billing methods and pricing of exclusive resource groups and elastic reserved compute resources for data transfer <props="china">[billing methods and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/data-transfer-fees-hourly-billing)
//
// <props="intl">[billing methods and pricing](https://www.alibabacloud.com/help/maxcompute/product-overview/data-transfer-fees-hourly-billing).
//
// @param request - GetLivyServerRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetLivyServerResponse
func (client *Client) GetLivyServerWithOptions(livyServerName *string, request *GetLivyServerRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetLivyServerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RefreshToken) {
		query["refresh_token"] = request.RefreshToken
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetLivyServer"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/livyserver/" + dara.PercentEncode(dara.StringValue(livyServerName))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetLivyServerResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the running status and configuration of a Livy server by name, or refreshes the access token.
//
// Description:
//
// Before you call this operation, make sure that you fully understand the billing methods and pricing of exclusive resource groups and elastic reserved compute resources for data transfer <props="china">[billing methods and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/data-transfer-fees-hourly-billing)
//
// <props="intl">[billing methods and pricing](https://www.alibabacloud.com/help/maxcompute/product-overview/data-transfer-fees-hourly-billing).
//
// @param request - GetLivyServerRequest
//
// @return GetLivyServerResponse
func (client *Client) GetLivyServer(livyServerName *string, request *GetLivyServerRequest) (_result *GetLivyServerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetLivyServerResponse{}
	_body, _err := client.GetLivyServerWithOptions(livyServerName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the download link for the offline Logview file of an instance in a specified MaxCompute project. The link is valid for 10 minutes from the time of generation.
//
// Description:
//
// Generates an offline Logview file for a specified MaxCompute instance and returns a presigned Object Storage Service (OSS) download URL.
//
// ## Procedure
//
// 1. Specify the project name by using the project path parameter, and specify the instance ID in the project by using the instance parameter.
//
// 2. Set useVpcEndpoint based on the download environment. If this parameter is not specified or is set to false, the default OSS endpoint is used. If it is set to true, the OSS VPC endpoint configured on the server is used. The download client must have network access to the selected endpoint.
//
// 3. Obtain the URL from the data field in the success response, and download the file within the validity period of the URL. The URL expires 10 minutes after it is generated. If the URL expires, call this operation again to obtain a new URL.
//
// ## File and usage instructions
//
// - The downloaded file is named logview_detail_{project}_{instance}.txt, and the file content is offline Logview data in UTF-8 encoded JSON format. The specific data varies based on the instance task type and available information, and is not guaranteed to include execution results.
//
// - Each call rebuilds and uploads the offline Logview data. The same file object path is used for the same project and instance, and a subsequent upload overwrites the previous content.
//
// - This operation returns a download URL upon success and does not directly return a file stream. A success response identifies the request by using requestId and returns the download URL in data. httpCode, errorCode, and errorMsg are common response fields. These fields are not assigned values when this operation is successfully processed, but they are not guaranteed to be omitted from the response.
//
// - If useVpcEndpoint is set to true and the server does not have an OSS VPC endpoint configured, URL generation fails and does not automatically fall back to the default endpoint.
//
// - The sample URL in data is masked and is used only to illustrate the format. It cannot be used for actual downloads.
//
// @param request - GetLogviewDownloadUrlRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetLogviewDownloadUrlResponse
func (client *Client) GetLogviewDownloadUrlWithOptions(project *string, instance *string, request *GetLogviewDownloadUrlRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetLogviewDownloadUrlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.UseVpcEndpoint) {
		query["useVpcEndpoint"] = request.UseVpcEndpoint
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetLogviewDownloadUrl"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/logview/project/" + dara.PercentEncode(dara.StringValue(project)) + "/instance/" + dara.PercentEncode(dara.StringValue(instance)) + "/downloadUrl"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetLogviewDownloadUrlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the download link for the offline Logview file of an instance in a specified MaxCompute project. The link is valid for 10 minutes from the time of generation.
//
// Description:
//
// Generates an offline Logview file for a specified MaxCompute instance and returns a presigned Object Storage Service (OSS) download URL.
//
// ## Procedure
//
// 1. Specify the project name by using the project path parameter, and specify the instance ID in the project by using the instance parameter.
//
// 2. Set useVpcEndpoint based on the download environment. If this parameter is not specified or is set to false, the default OSS endpoint is used. If it is set to true, the OSS VPC endpoint configured on the server is used. The download client must have network access to the selected endpoint.
//
// 3. Obtain the URL from the data field in the success response, and download the file within the validity period of the URL. The URL expires 10 minutes after it is generated. If the URL expires, call this operation again to obtain a new URL.
//
// ## File and usage instructions
//
// - The downloaded file is named logview_detail_{project}_{instance}.txt, and the file content is offline Logview data in UTF-8 encoded JSON format. The specific data varies based on the instance task type and available information, and is not guaranteed to include execution results.
//
// - Each call rebuilds and uploads the offline Logview data. The same file object path is used for the same project and instance, and a subsequent upload overwrites the previous content.
//
// - This operation returns a download URL upon success and does not directly return a file stream. A success response identifies the request by using requestId and returns the download URL in data. httpCode, errorCode, and errorMsg are common response fields. These fields are not assigned values when this operation is successfully processed, but they are not guaranteed to be omitted from the response.
//
// - If useVpcEndpoint is set to true and the server does not have an OSS VPC endpoint configured, URL generation fails and does not automatically fall back to the default endpoint.
//
// - The sample URL in data is masked and is used only to illustrate the format. It cannot be used for actual downloads.
//
// @param request - GetLogviewDownloadUrlRequest
//
// @return GetLogviewDownloadUrlResponse
func (client *Client) GetLogviewDownloadUrl(project *string, instance *string, request *GetLogviewDownloadUrlRequest) (_result *GetLogviewDownloadUrlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetLogviewDownloadUrlResponse{}
	_body, _err := client.GetLogviewDownloadUrlWithOptions(project, instance, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the download link for the LogView table.
//
// @param request - GetLogviewTableDownloadUrlRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetLogviewTableDownloadUrlResponse
func (client *Client) GetLogviewTableDownloadUrlWithOptions(project *string, instance *string, request *GetLogviewTableDownloadUrlRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetLogviewTableDownloadUrlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ExtendParams) {
		query["extendParams"] = request.ExtendParams
	}

	if !dara.IsNil(request.UseVpcEndpoint) {
		query["useVpcEndpoint"] = request.UseVpcEndpoint
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetLogviewTableDownloadUrl"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/logview/project/" + dara.PercentEncode(dara.StringValue(project)) + "/instance/" + dara.PercentEncode(dara.StringValue(instance)) + "/logviewTable/downloadUrl"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetLogviewTableDownloadUrlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the download link for the LogView table.
//
// @param request - GetLogviewTableDownloadUrlRequest
//
// @return GetLogviewTableDownloadUrlResponse
func (client *Client) GetLogviewTableDownloadUrl(project *string, instance *string, request *GetLogviewTableDownloadUrlRequest) (_result *GetLogviewTableDownloadUrlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetLogviewTableDownloadUrlResponse{}
	_body, _err := client.GetLogviewTableDownloadUrlWithOptions(project, instance, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the definition, cumulative benefits, refresh configuration, and refresh history of a specified materialized view.
//
// @param request - GetMaterializedViewRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetMaterializedViewResponse
func (client *Client) GetMaterializedViewWithOptions(projectName *string, name *string, request *GetMaterializedViewRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetMaterializedViewResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Schema) {
		query["schema"] = request.Schema
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetMaterializedView"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/materializedViews/" + dara.PercentEncode(dara.StringValue(name))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetMaterializedViewResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the definition, cumulative benefits, refresh configuration, and refresh history of a specified materialized view.
//
// @param request - GetMaterializedViewRequest
//
// @return GetMaterializedViewResponse
func (client *Client) GetMaterializedView(projectName *string, name *string, request *GetMaterializedViewRequest) (_result *GetMaterializedViewResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetMaterializedViewResponse{}
	_body, _err := client.GetMaterializedViewWithOptions(projectName, name, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Summarizes the usage count, saved computing duration, and resource usage of materialized views for the current tenant in a specified region, along with the estimated computing cost savings.
//
// @param request - GetMaterializedViewsUtilityRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetMaterializedViewsUtilityResponse
func (client *Client) GetMaterializedViewsUtilityWithOptions(request *GetMaterializedViewsUtilityRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetMaterializedViewsUtilityResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.SinceCreated) {
		query["sinceCreated"] = request.SinceCreated
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetMaterializedViewsUtility"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/projects/materializedViewsUtility"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetMaterializedViewsUtilityResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Summarizes the usage count, saved computing duration, and resource usage of materialized views for the current tenant in a specified region, along with the estimated computing cost savings.
//
// @param request - GetMaterializedViewsUtilityRequest
//
// @return GetMaterializedViewsUtilityResponse
func (client *Client) GetMaterializedViewsUtility(request *GetMaterializedViewsUtilityRequest) (_result *GetMaterializedViewsUtilityResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetMaterializedViewsUtilityResponse{}
	_body, _err := client.GetMaterializedViewsUtilityWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Summarizes the usage count, saved compute resource usage, saved duration, and estimated computing costs of materialized views in a specified project.
//
// @param request - GetMaterializedViewsUtilityByProjectRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetMaterializedViewsUtilityByProjectResponse
func (client *Client) GetMaterializedViewsUtilityByProjectWithOptions(projectName *string, request *GetMaterializedViewsUtilityByProjectRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetMaterializedViewsUtilityByProjectResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.SinceCreated) {
		query["sinceCreated"] = request.SinceCreated
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetMaterializedViewsUtilityByProject"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/materializedViewsUtility"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetMaterializedViewsUtilityByProjectResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Summarizes the usage count, saved compute resource usage, saved duration, and estimated computing costs of materialized views in a specified project.
//
// @param request - GetMaterializedViewsUtilityByProjectRequest
//
// @return GetMaterializedViewsUtilityByProjectResponse
func (client *Client) GetMaterializedViewsUtilityByProject(projectName *string, request *GetMaterializedViewsUtilityByProjectRequest) (_result *GetMaterializedViewsUtilityByProjectResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetMaterializedViewsUtilityByProjectResponse{}
	_body, _err := client.GetMaterializedViewsUtilityByProjectWithOptions(projectName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a single LogView data item of a job instance by using a specified parser. The returned content is determined by the data item.
//
// @param tmpReq - GetMatrixByParserTypeAndIdRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetMatrixByParserTypeAndIdResponse
func (client *Client) GetMatrixByParserTypeAndIdWithOptions(project *string, instance *string, parserType *string, matrixItem *string, tmpReq *GetMatrixByParserTypeAndIdRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetMatrixByParserTypeAndIdResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetMatrixByParserTypeAndIdShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ExtendParams) {
		request.ExtendParamsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ExtendParams, dara.String("extendParams"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Subkeys) {
		request.SubkeysShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Subkeys, dara.String("subkeys"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AccessId) {
		query["accessId"] = request.AccessId
	}

	if !dara.IsNil(request.AccessKey) {
		query["accessKey"] = request.AccessKey
	}

	if !dara.IsNil(request.AuthType) {
		query["authType"] = request.AuthType
	}

	if !dara.IsNil(request.ExtendParamsShrink) {
		query["extendParams"] = request.ExtendParamsShrink
	}

	if !dara.IsNil(request.H) {
		query["h"] = request.H
	}

	if !dara.IsNil(request.InstanceId) {
		query["instanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ProjectName) {
		query["projectName"] = request.ProjectName
	}

	if !dara.IsNil(request.SubkeysShrink) {
		query["subkeys"] = request.SubkeysShrink
	}

	if !dara.IsNil(request.Token) {
		query["token"] = request.Token
	}

	if !dara.IsNil(request.YunKp) {
		query["yunKp"] = request.YunKp
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetMatrixByParserTypeAndId"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/inner/logview/project/" + dara.PercentEncode(dara.StringValue(project)) + "/instance/" + dara.PercentEncode(dara.StringValue(instance)) + "/type/" + dara.PercentEncode(dara.StringValue(parserType)) + "/matrix/" + dara.PercentEncode(dara.StringValue(matrixItem))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetMatrixByParserTypeAndIdResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a single LogView data item of a job instance by using a specified parser. The returned content is determined by the data item.
//
// @param request - GetMatrixByParserTypeAndIdRequest
//
// @return GetMatrixByParserTypeAndIdResponse
func (client *Client) GetMatrixByParserTypeAndId(project *string, instance *string, parserType *string, matrixItem *string, request *GetMatrixByParserTypeAndIdRequest) (_result *GetMatrixByParserTypeAndIdResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetMatrixByParserTypeAndIdResponse{}
	_body, _err := client.GetMatrixByParserTypeAndIdWithOptions(project, instance, parserType, matrixItem, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// @param request - GetMetricRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetMetricResponse
func (client *Client) GetMetricWithOptions(category *string, metric *string, request *GetMetricRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetMetricResponse, _err error) {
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

	if !dara.IsNil(request.Period) {
		query["period"] = request.Period
	}

	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.SelectInfo) {
		query["selectInfo"] = request.SelectInfo
	}

	if !dara.IsNil(request.StartTime) {
		query["startTime"] = request.StartTime
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetMetric"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/observations/metric/" + dara.PercentEncode(dara.StringValue(category)) + "/" + dara.PercentEncode(dara.StringValue(metric))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetMetricResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// @param request - GetMetricRequest
//
// @return GetMetricResponse
func (client *Client) GetMetric(category *string, metric *string, request *GetMetricRequest) (_result *GetMetricResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetMetricResponse{}
	_body, _err := client.GetMetricWithOptions(category, metric, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a single MMA asynchronous task.
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetMmsAsyncTaskResponse
func (client *Client) GetMmsAsyncTaskWithOptions(sourceId *string, asyncTaskId *string, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetMmsAsyncTaskResponse, _err error) {
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetMmsAsyncTask"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/mms/datasources/" + dara.PercentEncode(dara.StringValue(sourceId)) + "/asyncTasks/" + dara.PercentEncode(dara.StringValue(asyncTaskId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetMmsAsyncTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a single MMA asynchronous task.
//
// @return GetMmsAsyncTaskResponse
func (client *Client) GetMmsAsyncTask(sourceId *string, asyncTaskId *string) (_result *GetMmsAsyncTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetMmsAsyncTaskResponse{}
	_body, _err := client.GetMmsAsyncTaskWithOptions(sourceId, asyncTaskId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details of a single MMA data source.
//
// @param request - GetMmsDataSourceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetMmsDataSourceResponse
func (client *Client) GetMmsDataSourceWithOptions(sourceId *string, request *GetMmsDataSourceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetMmsDataSourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Lang) {
		query["lang"] = request.Lang
	}

	if !dara.IsNil(request.WithConfig) {
		query["withConfig"] = request.WithConfig
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetMmsDataSource"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/mms/datasources/" + dara.PercentEncode(dara.StringValue(sourceId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetMmsDataSourceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of a single MMA data source.
//
// @param request - GetMmsDataSourceRequest
//
// @return GetMmsDataSourceResponse
func (client *Client) GetMmsDataSource(sourceId *string, request *GetMmsDataSourceRequest) (_result *GetMmsDataSourceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetMmsDataSourceResponse{}
	_body, _err := client.GetMmsDataSourceWithOptions(sourceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a database in an MMA data source.
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetMmsDbResponse
func (client *Client) GetMmsDbWithOptions(sourceId *string, dbId *string, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetMmsDbResponse, _err error) {
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetMmsDb"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/mms/datasources/" + dara.PercentEncode(dara.StringValue(sourceId)) + "/dbs/" + dara.PercentEncode(dara.StringValue(dbId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetMmsDbResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a database in an MMA data source.
//
// @return GetMmsDbResponse
func (client *Client) GetMmsDb(sourceId *string, dbId *string) (_result *GetMmsDbResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetMmsDbResponse{}
	_body, _err := client.GetMmsDbWithOptions(sourceId, dbId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details of a single MMA metadata retrieval task.
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetMmsFetchMetadataJobResponse
func (client *Client) GetMmsFetchMetadataJobWithOptions(sourceId *string, scanId *string, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetMmsFetchMetadataJobResponse, _err error) {
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetMmsFetchMetadataJob"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/mms/datasources/" + dara.PercentEncode(dara.StringValue(sourceId)) + "/scans/" + dara.PercentEncode(dara.StringValue(scanId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetMmsFetchMetadataJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of a single MMA metadata retrieval task.
//
// @return GetMmsFetchMetadataJobResponse
func (client *Client) GetMmsFetchMetadataJob(sourceId *string, scanId *string) (_result *GetMmsFetchMetadataJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetMmsFetchMetadataJobResponse{}
	_body, _err := client.GetMmsFetchMetadataJobWithOptions(sourceId, scanId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details of a single MMA migration plan.
//
// Description:
//
// ## Error codes and troubleshooting
//
// ### `OBJECT_NOT_EXIST` (HTTP 404)
//
// **Cause*	- The requested migration job is not found under the specified data source, or the job is not visible to the current caller.
//
// **Solution*	- Verify the sourceId, and then call ListMmsJobs to query the visible jobs under the data source. Correct the jobId based on the job ID in the Message and retry.
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetMmsJobResponse
func (client *Client) GetMmsJobWithOptions(sourceId *string, jobId *string, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetMmsJobResponse, _err error) {
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetMmsJob"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/mms/datasources/" + dara.PercentEncode(dara.StringValue(sourceId)) + "/jobs/" + dara.PercentEncode(dara.StringValue(jobId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetMmsJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of a single MMA migration plan.
//
// Description:
//
// ## Error codes and troubleshooting
//
// ### `OBJECT_NOT_EXIST` (HTTP 404)
//
// **Cause*	- The requested migration job is not found under the specified data source, or the job is not visible to the current caller.
//
// **Solution*	- Verify the sourceId, and then call ListMmsJobs to query the visible jobs under the data source. Correct the jobId based on the job ID in the Message and retry.
//
// @return GetMmsJobResponse
func (client *Client) GetMmsJob(sourceId *string, jobId *string) (_result *GetMmsJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetMmsJobResponse{}
	_body, _err := client.GetMmsJobWithOptions(sourceId, jobId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the average bandwidth, per-minute bandwidth details, and effective maximum bandwidth of a specified NetworkLink for the current user within a given time range.
//
// @param request - GetMmsNetworkBandwidthRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetMmsNetworkBandwidthResponse
func (client *Client) GetMmsNetworkBandwidthWithOptions(request *GetMmsNetworkBandwidthRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetMmsNetworkBandwidthResponse, _err error) {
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

	if !dara.IsNil(request.Networklink) {
		query["networklink"] = request.Networklink
	}

	if !dara.IsNil(request.StartTime) {
		query["startTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetMmsNetworkBandwidth"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/mms/observation/networkBandwidth"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetMmsNetworkBandwidthResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the average bandwidth, per-minute bandwidth details, and effective maximum bandwidth of a specified NetworkLink for the current user within a given time range.
//
// @param request - GetMmsNetworkBandwidthRequest
//
// @return GetMmsNetworkBandwidthResponse
func (client *Client) GetMmsNetworkBandwidth(request *GetMmsNetworkBandwidthRequest) (_result *GetMmsNetworkBandwidthResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetMmsNetworkBandwidthResponse{}
	_body, _err := client.GetMmsNetworkBandwidthWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a partition in an MMA data source.
//
// Description:
//
// ## Error codes and troubleshooting
//
// ### `OBJECT_NOT_EXIST` (HTTP 404)
//
// **Cause*	- The requested partition is not found under the specified data source, or the partition is invisible to the current caller.
//
// **Solution*	- Verify the `sourceId` and `partitionId` values. Call `ListMmsPartitions` under the corresponding table to query visible partitions, and confirm the partition ID before querying.
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetMmsPartitionResponse
func (client *Client) GetMmsPartitionWithOptions(sourceId *string, partitionId *string, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetMmsPartitionResponse, _err error) {
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetMmsPartition"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/mms/datasources/" + dara.PercentEncode(dara.StringValue(sourceId)) + "/partitions/" + dara.PercentEncode(dara.StringValue(partitionId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetMmsPartitionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a partition in an MMA data source.
//
// Description:
//
// ## Error codes and troubleshooting
//
// ### `OBJECT_NOT_EXIST` (HTTP 404)
//
// **Cause*	- The requested partition is not found under the specified data source, or the partition is invisible to the current caller.
//
// **Solution*	- Verify the `sourceId` and `partitionId` values. Call `ListMmsPartitions` under the corresponding table to query visible partitions, and confirm the partition ID before querying.
//
// @return GetMmsPartitionResponse
func (client *Client) GetMmsPartition(sourceId *string, partitionId *string) (_result *GetMmsPartitionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetMmsPartitionResponse{}
	_body, _err := client.GetMmsPartitionWithOptions(sourceId, partitionId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a specific table in an MMA data source.
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetMmsTableResponse
func (client *Client) GetMmsTableWithOptions(sourceId *string, tableId *string, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetMmsTableResponse, _err error) {
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetMmsTable"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/mms/datasources/" + dara.PercentEncode(dara.StringValue(sourceId)) + "/tables/" + dara.PercentEncode(dara.StringValue(tableId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetMmsTableResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a specific table in an MMA data source.
//
// @return GetMmsTableResponse
func (client *Client) GetMmsTable(sourceId *string, tableId *string) (_result *GetMmsTableResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetMmsTableResponse{}
	_body, _err := client.GetMmsTableWithOptions(sourceId, tableId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details of a single migration task.
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetMmsTaskResponse
func (client *Client) GetMmsTaskWithOptions(sourceId *string, taskId *string, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetMmsTaskResponse, _err error) {
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetMmsTask"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/mms/datasources/" + dara.PercentEncode(dara.StringValue(sourceId)) + "/tasks/" + dara.PercentEncode(dara.StringValue(taskId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetMmsTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of a single migration task.
//
// @return GetMmsTaskResponse
func (client *Client) GetMmsTask(sourceId *string, taskId *string) (_result *GetMmsTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetMmsTaskResponse{}
	_body, _err := client.GetMmsTaskWithOptions(sourceId, taskId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the configuration and status of a specified data migration scheduled task.
//
// Description:
//
// Before calling this operation, make sure that you fully understand the <props="china">[billing methods and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/data-transfer-fees-hourly-billing)
//
// <props="intl">[billing methods and pricing](https://www.alibabacloud.com/help/maxcompute/product-overview/data-transfer-fees-hourly-billing) of exclusive resource groups and elastic reserved compute resources for Data Transmission Service.
//
// ## Error codes and troubleshooting.
//
// ### `OBJECT_NOT_EXIST` (HTTP 404)
//
// **Cause*	- The specified data source or scheduled task cannot be found in the current call scope.
//
// **Solution*	- First, check Message to determine whether the missing item is a data source or a scheduled task. Use ListMmsDataSources to verify sourceId, and then use ListMmsTimers to verify timerId under the data source.
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetMmsTimerResponse
func (client *Client) GetMmsTimerWithOptions(sourceId *string, timerId *string, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetMmsTimerResponse, _err error) {
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetMmsTimer"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/mms/datasources/" + dara.PercentEncode(dara.StringValue(sourceId)) + "/timers/" + dara.PercentEncode(dara.StringValue(timerId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetMmsTimerResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the configuration and status of a specified data migration scheduled task.
//
// Description:
//
// Before calling this operation, make sure that you fully understand the <props="china">[billing methods and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/data-transfer-fees-hourly-billing)
//
// <props="intl">[billing methods and pricing](https://www.alibabacloud.com/help/maxcompute/product-overview/data-transfer-fees-hourly-billing) of exclusive resource groups and elastic reserved compute resources for Data Transmission Service.
//
// ## Error codes and troubleshooting.
//
// ### `OBJECT_NOT_EXIST` (HTTP 404)
//
// **Cause*	- The specified data source or scheduled task cannot be found in the current call scope.
//
// **Solution*	- First, check Message to determine whether the missing item is a data source or a scheduled task. Use ListMmsDataSources to verify sourceId, and then use ListMmsTimers to verify timerId under the data source.
//
// @return GetMmsTimerResponse
func (client *Client) GetMmsTimer(sourceId *string, timerId *string) (_result *GetMmsTimerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetMmsTimerResponse{}
	_body, _err := client.GetMmsTimerWithOptions(sourceId, timerId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a paging query on the materialized view recommendation records associated with the current tenant based on the recommendation ID.
//
// @param request - GetMvRecommendationRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetMvRecommendationResponse
func (client *Client) GetMvRecommendationWithOptions(id *string, request *GetMvRecommendationRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetMvRecommendationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.PageNumber) {
		query["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetMvRecommendation"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/mvRecommendations/" + dara.PercentEncode(dara.StringValue(id)) + "/projects"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetMvRecommendationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paging query on the materialized view recommendation records associated with the current tenant based on the recommendation ID.
//
// @param request - GetMvRecommendationRequest
//
// @return GetMvRecommendationResponse
func (client *Client) GetMvRecommendation(id *string, request *GetMvRecommendationRequest) (_result *GetMvRecommendationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetMvRecommendationResponse{}
	_body, _err := client.GetMvRecommendationWithOptions(id, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the latest daily recommendation statistics for the current tenant, including the proportion of potentially benefiting jobs and their compute resource usage, and the estimated compute volume for creating recommended materialized views.
//
// @param request - GetMvRecommendationsUtilityRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetMvRecommendationsUtilityResponse
func (client *Client) GetMvRecommendationsUtilityWithOptions(request *GetMvRecommendationsUtilityRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetMvRecommendationsUtilityResponse, _err error) {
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
		Action:      dara.String("GetMvRecommendationsUtility"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/projects/mvRecommendationsUtility"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetMvRecommendationsUtilityResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the latest daily recommendation statistics for the current tenant, including the proportion of potentially benefiting jobs and their compute resource usage, and the estimated compute volume for creating recommended materialized views.
//
// @param request - GetMvRecommendationsUtilityRequest
//
// @return GetMvRecommendationsUtilityResponse
func (client *Client) GetMvRecommendationsUtility(request *GetMvRecommendationsUtilityRequest) (_result *GetMvRecommendationsUtilityResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetMvRecommendationsUtilityResponse{}
	_body, _err := client.GetMvRecommendationsUtilityWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the recommendation statistics for the latest day of a specified project, including the proportion of jobs that may benefit and their compute resource usage, and the estimated compute volume for creating recommended materialized views.
//
// @param request - GetMvRecommendationsUtilityByProjectRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetMvRecommendationsUtilityByProjectResponse
func (client *Client) GetMvRecommendationsUtilityByProjectWithOptions(projectName *string, request *GetMvRecommendationsUtilityByProjectRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetMvRecommendationsUtilityByProjectResponse, _err error) {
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
		Action:      dara.String("GetMvRecommendationsUtilityByProject"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/mvRecommendationsUtility"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetMvRecommendationsUtilityByProjectResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the recommendation statistics for the latest day of a specified project, including the proportion of jobs that may benefit and their compute resource usage, and the estimated compute volume for creating recommended materialized views.
//
// @param request - GetMvRecommendationsUtilityByProjectRequest
//
// @return GetMvRecommendationsUtilityByProjectResponse
func (client *Client) GetMvRecommendationsUtilityByProject(projectName *string, request *GetMvRecommendationsUtilityByProjectRequest) (_result *GetMvRecommendationsUtilityByProjectResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetMvRecommendationsUtilityByProjectResponse{}
	_body, _err := client.GetMvRecommendationsUtilityByProjectWithOptions(projectName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the network connectivity in the current tenant by name and returns the connection status, associated VPC, and network configurations of the corresponding type.
//
// @param request - GetNetworkLinkRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetNetworkLinkResponse
func (client *Client) GetNetworkLinkWithOptions(networkLinkName *string, request *GetNetworkLinkRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetNetworkLinkResponse, _err error) {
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
		Action:      dara.String("GetNetworkLink"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/tenants/networklinks/" + dara.PercentEncode(dara.StringValue(networkLinkName))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetNetworkLinkResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the network connectivity in the current tenant by name and returns the connection status, associated VPC, and network configurations of the corresponding type.
//
// @param request - GetNetworkLinkRequest
//
// @return GetNetworkLinkResponse
func (client *Client) GetNetworkLink(networkLinkName *string, request *GetNetworkLinkRequest) (_result *GetNetworkLinkResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetNetworkLinkResponse{}
	_body, _err := client.GetNetworkLinkWithOptions(networkLinkName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the operation records of a specified job instance, including the operator, operation description, and timestamp.
//
// @param tmpReq - GetOperationHistoryRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetOperationHistoryResponse
func (client *Client) GetOperationHistoryWithOptions(project *string, instance *string, tmpReq *GetOperationHistoryRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetOperationHistoryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetOperationHistoryShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ExtendParams) {
		request.ExtendParamsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ExtendParams, dara.String("extendParams"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Subkeys) {
		request.SubkeysShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Subkeys, dara.String("subkeys"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AccessId) {
		query["accessId"] = request.AccessId
	}

	if !dara.IsNil(request.AccessKey) {
		query["accessKey"] = request.AccessKey
	}

	if !dara.IsNil(request.AuthType) {
		query["authType"] = request.AuthType
	}

	if !dara.IsNil(request.ExtendParamsShrink) {
		query["extendParams"] = request.ExtendParamsShrink
	}

	if !dara.IsNil(request.H) {
		query["h"] = request.H
	}

	if !dara.IsNil(request.InstanceId) {
		query["instanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ProjectName) {
		query["projectName"] = request.ProjectName
	}

	if !dara.IsNil(request.SubkeysShrink) {
		query["subkeys"] = request.SubkeysShrink
	}

	if !dara.IsNil(request.Token) {
		query["token"] = request.Token
	}

	if !dara.IsNil(request.YunKp) {
		query["yunKp"] = request.YunKp
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetOperationHistory"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/inner/logview/project/" + dara.PercentEncode(dara.StringValue(project)) + "/instance/" + dara.PercentEncode(dara.StringValue(instance)) + "/operationHistory"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetOperationHistoryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the operation records of a specified job instance, including the operator, operation description, and timestamp.
//
// @param request - GetOperationHistoryRequest
//
// @return GetOperationHistoryResponse
func (client *Client) GetOperationHistory(project *string, instance *string, request *GetOperationHistoryRequest) (_result *GetOperationHistoryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetOperationHistoryResponse{}
	_body, _err := client.GetOperationHistoryWithOptions(project, instance, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Obtains the information about a package.
//
// @param request - GetPackageRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetPackageResponse
func (client *Client) GetPackageWithOptions(projectName *string, packageName *string, request *GetPackageRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetPackageResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.SourceProject) {
		query["sourceProject"] = request.SourceProject
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetPackage"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/packages/" + dara.PercentEncode(dara.StringValue(packageName))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetPackageResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Obtains the information about a package.
//
// @param request - GetPackageRequest
//
// @return GetPackageResponse
func (client *Client) GetPackage(projectName *string, packageName *string, request *GetPackageRequest) (_result *GetPackageResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetPackageResponse{}
	_body, _err := client.GetPackageWithOptions(projectName, packageName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查看周期性任务详情
//
// @param request - GetPeriodicTaskRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetPeriodicTaskResponse
func (client *Client) GetPeriodicTaskWithOptions(project *string, name *string, request *GetPeriodicTaskRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetPeriodicTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Schema) {
		query["schema"] = request.Schema
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetPeriodicTask"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(project)) + "/periodicTasks/" + dara.PercentEncode(dara.StringValue(name))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetPeriodicTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查看周期性任务详情
//
// @param request - GetPeriodicTaskRequest
//
// @return GetPeriodicTaskResponse
func (client *Client) GetPeriodicTask(project *string, name *string, request *GetPeriodicTaskRequest) (_result *GetPeriodicTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetPeriodicTaskResponse{}
	_body, _err := client.GetPeriodicTaskWithOptions(project, name, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the migration partitions, data volume, and node progress for each data source of the current user in the current region by using paging.
//
// @param request - GetProgressRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetProgressResponse
func (client *Client) GetProgressWithOptions(request *GetProgressRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetProgressResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.PageNum) {
		query["pageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetProgress"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/mms/observation/progress"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetProgressResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the migration partitions, data volume, and node progress for each data source of the current user in the current region by using paging.
//
// @param request - GetProgressRequest
//
// @return GetProgressResponse
func (client *Client) GetProgress(request *GetProgressRequest) (_result *GetProgressResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetProgressResponse{}
	_body, _err := client.GetProgressWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the basic information of a MaxCompute project.
//
// @param request - GetProjectRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetProjectResponse
func (client *Client) GetProjectWithOptions(projectName *string, request *GetProjectRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetProjectResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Verbose) {
		query["verbose"] = request.Verbose
	}

	if !dara.IsNil(request.WithQuotaProductType) {
		query["withQuotaProductType"] = request.WithQuotaProductType
	}

	if !dara.IsNil(request.WithStorageTierInfo) {
		query["withStorageTierInfo"] = request.WithStorageTierInfo
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetProject"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(projectName))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetProjectResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the basic information of a MaxCompute project.
//
// @param request - GetProjectRequest
//
// @return GetProjectResponse
func (client *Client) GetProject(projectName *string, request *GetProjectRequest) (_result *GetProjectResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetProjectResponse{}
	_body, _err := client.GetProjectWithOptions(projectName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the information of a specified first-level quota group. Note: This API operation will be retired on July 31, 2024. The QueryQuota API operation will be provided as a replacement, with identical request parameters, response elements, and features.
//
// @param request - GetQuotaRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetQuotaResponse
func (client *Client) GetQuotaWithOptions(nickname *string, request *GetQuotaRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetQuotaResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AkProven) {
		query["AkProven"] = request.AkProven
	}

	if !dara.IsNil(request.Mock) {
		query["mock"] = request.Mock
	}

	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetQuota"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/quotas/" + dara.PercentEncode(dara.StringValue(nickname))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetQuotaResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the information of a specified first-level quota group. Note: This API operation will be retired on July 31, 2024. The QueryQuota API operation will be provided as a replacement, with identical request parameters, response elements, and features.
//
// @param request - GetQuotaRequest
//
// @return GetQuotaResponse
func (client *Client) GetQuota(nickname *string, request *GetQuotaRequest) (_result *GetQuotaResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetQuotaResponse{}
	_body, _err := client.GetQuotaWithOptions(nickname, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves quota plan information.
//
// @param request - GetQuotaPlanRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetQuotaPlanResponse
func (client *Client) GetQuotaPlanWithOptions(nickname *string, planName *string, request *GetQuotaPlanRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetQuotaPlanResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetQuotaPlan"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/quotas/" + dara.PercentEncode(dara.StringValue(nickname)) + "/plans/" + dara.PercentEncode(dara.StringValue(planName))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetQuotaPlanResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves quota plan information.
//
// @param request - GetQuotaPlanRequest
//
// @return GetQuotaPlanResponse
func (client *Client) GetQuotaPlan(nickname *string, planName *string, request *GetQuotaPlanRequest) (_result *GetQuotaPlanResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetQuotaPlanResponse{}
	_body, _err := client.GetQuotaPlanWithOptions(nickname, planName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the routing rule configurations under a specified sub-quota, including matching conditions, routing modes, and additional settings.
//
// @param request - GetQuotaRoutingRuleRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetQuotaRoutingRuleResponse
func (client *Client) GetQuotaRoutingRuleWithOptions(ruleName *string, request *GetQuotaRoutingRuleRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetQuotaRoutingRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.PathType) {
		query["pathType"] = request.PathType
	}

	if !dara.IsNil(request.QuotaPath) {
		query["quotaPath"] = request.QuotaPath
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetQuotaRoutingRule"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/quotaRoutingRules/" + dara.PercentEncode(dara.StringValue(ruleName))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetQuotaRoutingRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the routing rule configurations under a specified sub-quota, including matching conditions, routing modes, and additional settings.
//
// @param request - GetQuotaRoutingRuleRequest
//
// @return GetQuotaRoutingRuleResponse
func (client *Client) GetQuotaRoutingRule(ruleName *string, request *GetQuotaRoutingRuleRequest) (_result *GetQuotaRoutingRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetQuotaRoutingRuleResponse{}
	_body, _err := client.GetQuotaRoutingRuleWithOptions(ruleName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Obtains the scheduling plan for a quota plan.
//
// @param request - GetQuotaScheduleRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetQuotaScheduleResponse
func (client *Client) GetQuotaScheduleWithOptions(nickname *string, request *GetQuotaScheduleRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetQuotaScheduleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DisplayTimezone) {
		query["displayTimezone"] = request.DisplayTimezone
	}

	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetQuotaSchedule"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/quotas/" + dara.PercentEncode(dara.StringValue(nickname)) + "/schedule"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetQuotaScheduleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Obtains the scheduling plan for a quota plan.
//
// @param request - GetQuotaScheduleRequest
//
// @return GetQuotaScheduleResponse
func (client *Client) GetQuotaSchedule(nickname *string, request *GetQuotaScheduleRequest) (_result *GetQuotaScheduleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetQuotaScheduleResponse{}
	_body, _err := client.GetQuotaScheduleWithOptions(nickname, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries quota resource consumption information.
//
// @param tmpReq - GetQuotaUsageRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetQuotaUsageResponse
func (client *Client) GetQuotaUsageWithOptions(nickname *string, tmpReq *GetQuotaUsageRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetQuotaUsageResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetQuotaUsageShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.PlotTypes) {
		request.PlotTypesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.PlotTypes, dara.String("plotTypes"), dara.String("simple"))
	}

	if !dara.IsNil(tmpReq.YAxisTypes) {
		request.YAxisTypesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.YAxisTypes, dara.String("yAxisTypes"), dara.String("simple"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AggMethod) {
		query["aggMethod"] = request.AggMethod
	}

	if !dara.IsNil(request.From) {
		query["from"] = request.From
	}

	if !dara.IsNil(request.PlotTypesShrink) {
		query["plotTypes"] = request.PlotTypesShrink
	}

	if !dara.IsNil(request.ProductId) {
		query["productId"] = request.ProductId
	}

	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.SubQuotaNickname) {
		query["subQuotaNickname"] = request.SubQuotaNickname
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	if !dara.IsNil(request.To) {
		query["to"] = request.To
	}

	if !dara.IsNil(request.YAxisTypesShrink) {
		query["yAxisTypes"] = request.YAxisTypesShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetQuotaUsage"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/quotas/" + dara.PercentEncode(dara.StringValue(nickname)) + "/usage"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetQuotaUsageResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries quota resource consumption information.
//
// @param request - GetQuotaUsageRequest
//
// @return GetQuotaUsageResponse
func (client *Client) GetQuotaUsage(nickname *string, request *GetQuotaUsageRequest) (_result *GetQuotaUsageResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetQuotaUsageResponse{}
	_body, _err := client.GetQuotaUsageWithOptions(nickname, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the metadata of a MaxCompute resource based on the project, schema, and resource name, including the resource type, size, and owner.
//
// @param request - GetResourceInfoRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetResourceInfoResponse
func (client *Client) GetResourceInfoWithOptions(projectName *string, resourceName *string, request *GetResourceInfoRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetResourceInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.SchemaName) {
		query["schemaName"] = request.SchemaName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetResourceInfo"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/resources/" + dara.PercentEncode(dara.StringValue(resourceName))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetResourceInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the metadata of a MaxCompute resource based on the project, schema, and resource name, including the resource type, size, and owner.
//
// @param request - GetResourceInfoRequest
//
// @return GetResourceInfoResponse
func (client *Client) GetResourceInfo(projectName *string, resourceName *string, request *GetResourceInfoRequest) (_result *GetResourceInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetResourceInfoResponse{}
	_body, _err := client.GetResourceInfoWithOptions(projectName, resourceName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Obtains the ACL-based permissions that is granted to a project-level role.
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetRoleAclResponse
func (client *Client) GetRoleAclWithOptions(projectName *string, roleName *string, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetRoleAclResponse, _err error) {
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetRoleAcl"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/roles/" + dara.PercentEncode(dara.StringValue(roleName)) + "/roleAcl"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetRoleAclResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Obtains the ACL-based permissions that is granted to a project-level role.
//
// @return GetRoleAclResponse
func (client *Client) GetRoleAcl(projectName *string, roleName *string) (_result *GetRoleAclResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetRoleAclResponse{}
	_body, _err := client.GetRoleAclWithOptions(projectName, roleName, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Obtains ACL-based permissions on an object that are granted to a project-level role.
//
// @param request - GetRoleAclOnObjectRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetRoleAclOnObjectResponse
func (client *Client) GetRoleAclOnObjectWithOptions(projectName *string, roleName *string, request *GetRoleAclOnObjectRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetRoleAclOnObjectResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ObjectName) {
		query["objectName"] = request.ObjectName
	}

	if !dara.IsNil(request.ObjectType) {
		query["objectType"] = request.ObjectType
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetRoleAclOnObject"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/roles/" + dara.PercentEncode(dara.StringValue(roleName)) + "/acl"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetRoleAclOnObjectResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Obtains ACL-based permissions on an object that are granted to a project-level role.
//
// @param request - GetRoleAclOnObjectRequest
//
// @return GetRoleAclOnObjectResponse
func (client *Client) GetRoleAclOnObject(projectName *string, roleName *string, request *GetRoleAclOnObjectRequest) (_result *GetRoleAclOnObjectResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetRoleAclOnObjectResponse{}
	_body, _err := client.GetRoleAclOnObjectWithOptions(projectName, roleName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the policy authorization content of a project-level role.
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetRolePolicyResponse
func (client *Client) GetRolePolicyWithOptions(projectName *string, roleName *string, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetRolePolicyResponse, _err error) {
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetRolePolicy"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/roles/" + dara.PercentEncode(dara.StringValue(roleName)) + "/policy"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetRolePolicyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the policy authorization content of a project-level role.
//
// @return GetRolePolicyResponse
func (client *Client) GetRolePolicy(projectName *string, roleName *string) (_result *GetRolePolicyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetRolePolicyResponse{}
	_body, _err := client.GetRolePolicyWithOptions(projectName, roleName, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the runtime data of all running jobs within a specified time range.
//
// @param tmpReq - GetRunningJobsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetRunningJobsResponse
func (client *Client) GetRunningJobsWithOptions(tmpReq *GetRunningJobsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetRunningJobsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetRunningJobsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.JobOwnerList) {
		request.JobOwnerListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.JobOwnerList, dara.String("jobOwnerList"), dara.String("simple"))
	}

	if !dara.IsNil(tmpReq.QuotaNicknameList) {
		request.QuotaNicknameListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.QuotaNicknameList, dara.String("quotaNicknameList"), dara.String("simple"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.From) {
		query["from"] = request.From
	}

	if !dara.IsNil(request.JobOwnerListShrink) {
		query["jobOwnerList"] = request.JobOwnerListShrink
	}

	if !dara.IsNil(request.PageNumber) {
		query["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.QuotaNicknameListShrink) {
		query["quotaNicknameList"] = request.QuotaNicknameListShrink
	}

	if !dara.IsNil(request.To) {
		query["to"] = request.To
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetRunningJobs"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/jobs/runningJobs"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetRunningJobsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the runtime data of all running jobs within a specified time range.
//
// @param request - GetRunningJobsRequest
//
// @return GetRunningJobsResponse
func (client *Client) GetRunningJobs(request *GetRunningJobsRequest) (_result *GetRunningJobsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetRunningJobsResponse{}
	_body, _err := client.GetRunningJobsWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the diagnostic results of a SQL job. You can query by using the real-time diagnostic task ID, or by specifying both the project name and the job instance ID.
//
// @param request - GetSQLJobDiagnosisRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSQLJobDiagnosisResponse
func (client *Client) GetSQLJobDiagnosisWithOptions(request *GetSQLJobDiagnosisRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetSQLJobDiagnosisResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["instanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.JobInsightId) {
		query["jobInsightId"] = request.JobInsightId
	}

	if !dara.IsNil(request.ProjectName) {
		query["projectName"] = request.ProjectName
	}

	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSQLJobDiagnosis"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/jobinsight/sql"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSQLJobDiagnosisResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the diagnostic results of a SQL job. You can query by using the real-time diagnostic task ID, or by specifying both the project name and the job instance ID.
//
// @param request - GetSQLJobDiagnosisRequest
//
// @return GetSQLJobDiagnosisResponse
func (client *Client) GetSQLJobDiagnosis(request *GetSQLJobDiagnosisRequest) (_result *GetSQLJobDiagnosisResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetSQLJobDiagnosisResponse{}
	_body, _err := client.GetSQLJobDiagnosisWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the creation status by using the ticket ID returned by CreateSparkSession. After the creation is complete, the response includes the Spark session ID and returns the associated Livy server and Spark session information.
//
// Description:
//
// Make sure that you fully understand the <props="china">[billing methods and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/data-transfer-fees-hourly-billing)
//
// <props="intl">[billing methods and pricing](https://www.alibabacloud.com/help/maxcompute/product-overview/data-transfer-fees-hourly-billing) of exclusive resource groups and elastic reserved compute resources for Data Transmission Service before you call this API operation.
//
// @param request - GetSparkSessionRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSparkSessionResponse
func (client *Client) GetSparkSessionWithOptions(ticketId *string, request *GetSparkSessionRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetSparkSessionResponse, _err error) {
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
		Action:      dara.String("GetSparkSession"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/livyserver/sparksessions/" + dara.PercentEncode(dara.StringValue(ticketId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSparkSessionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the creation status by using the ticket ID returned by CreateSparkSession. After the creation is complete, the response includes the Spark session ID and returns the associated Livy server and Spark session information.
//
// Description:
//
// Make sure that you fully understand the <props="china">[billing methods and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/data-transfer-fees-hourly-billing)
//
// <props="intl">[billing methods and pricing](https://www.alibabacloud.com/help/maxcompute/product-overview/data-transfer-fees-hourly-billing) of exclusive resource groups and elastic reserved compute resources for Data Transmission Service before you call this API operation.
//
// @param request - GetSparkSessionRequest
//
// @return GetSparkSessionResponse
func (client *Client) GetSparkSession(ticketId *string, request *GetSparkSessionRequest) (_result *GetSparkSessionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetSparkSessionResponse{}
	_body, _err := client.GetSparkSessionWithOptions(ticketId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the statistics on the data volume of completed migration tasks for each data source in the current region by day or hour.
//
// @param request - GetSpeedRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSpeedResponse
func (client *Client) GetSpeedWithOptions(request *GetSpeedRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetSpeedResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.End) {
		query["end"] = request.End
	}

	if !dara.IsNil(request.Interval) {
		query["interval"] = request.Interval
	}

	if !dara.IsNil(request.Start) {
		query["start"] = request.Start
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSpeed"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/mms/observation/speed"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSpeedResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the statistics on the data volume of completed migration tasks for each data source in the current region by day or hour.
//
// @param request - GetSpeedRequest
//
// @return GetSpeedResponse
func (client *Client) GetSpeed(request *GetSpeedRequest) (_result *GetSpeedResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetSpeedResponse{}
	_body, _err := client.GetSpeedWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the total storage information.
//
// @param request - GetStorageAmountSummaryRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetStorageAmountSummaryResponse
func (client *Client) GetStorageAmountSummaryWithOptions(request *GetStorageAmountSummaryRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetStorageAmountSummaryResponse, _err error) {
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

	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetStorageAmountSummary"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/observations/analysis/storage/amount"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetStorageAmountSummaryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the total storage information.
//
// @param request - GetStorageAmountSummaryRequest
//
// @return GetStorageAmountSummaryResponse
func (client *Client) GetStorageAmountSummary(request *GetStorageAmountSummaryRequest) (_result *GetStorageAmountSummaryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetStorageAmountSummaryResponse{}
	_body, _err := client.GetStorageAmountSummaryWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves storage usage information.
//
// @param request - GetStorageSizeSummaryRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetStorageSizeSummaryResponse
func (client *Client) GetStorageSizeSummaryWithOptions(request *GetStorageSizeSummaryRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetStorageSizeSummaryResponse, _err error) {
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

	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetStorageSizeSummary"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/observations/analysis/storage/size"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetStorageSizeSummaryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves storage usage information.
//
// @param request - GetStorageSizeSummaryRequest
//
// @return GetStorageSizeSummaryResponse
func (client *Client) GetStorageSizeSummary(request *GetStorageSizeSummaryRequest) (_result *GetStorageSizeSummaryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetStorageSizeSummaryResponse{}
	_body, _err := client.GetStorageSizeSummaryWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Uses paging to perform a paged query on tiered storage suggestions for the current tenant by project, and compares the current billing of each project with the estimated billing after implementing the suggestions.
//
// @param request - GetStorageSuggestionRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetStorageSuggestionResponse
func (client *Client) GetStorageSuggestionWithOptions(request *GetStorageSuggestionRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetStorageSuggestionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AscOrder) {
		query["ascOrder"] = request.AscOrder
	}

	if !dara.IsNil(request.OrderColumn) {
		query["orderColumn"] = request.OrderColumn
	}

	if !dara.IsNil(request.PageNumber) {
		query["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ProjectPrefix) {
		query["projectPrefix"] = request.ProjectPrefix
	}

	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetStorageSuggestion"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/observations/analysis/storage/cost/info"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetStorageSuggestionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Uses paging to perform a paged query on tiered storage suggestions for the current tenant by project, and compares the current billing of each project with the estimated billing after implementing the suggestions.
//
// @param request - GetStorageSuggestionRequest
//
// @return GetStorageSuggestionResponse
func (client *Client) GetStorageSuggestion(request *GetStorageSuggestionRequest) (_result *GetStorageSuggestionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetStorageSuggestionResponse{}
	_body, _err := client.GetStorageSuggestionWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries storage optimization suggestions for tables or partitions in a specified project. You can filter the results by storage type and paginate the response.
//
// @param request - GetStorageSuggestionByProjectRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetStorageSuggestionByProjectResponse
func (client *Client) GetStorageSuggestionByProjectWithOptions(project *string, request *GetStorageSuggestionByProjectRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetStorageSuggestionByProjectResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AscOrder) {
		query["ascOrder"] = request.AscOrder
	}

	if !dara.IsNil(request.OrderColumn) {
		query["orderColumn"] = request.OrderColumn
	}

	if !dara.IsNil(request.PageNumber) {
		query["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Partition) {
		query["partition"] = request.Partition
	}

	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.Schema) {
		query["schema"] = request.Schema
	}

	if !dara.IsNil(request.SuggestType) {
		query["suggestType"] = request.SuggestType
	}

	if !dara.IsNil(request.Table) {
		query["table"] = request.Table
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	if !dara.IsNil(request.Type) {
		query["type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetStorageSuggestionByProject"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/observations/analysis/storage/cost/" + dara.PercentEncode(dara.StringValue(project)) + "/info"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetStorageSuggestionByProjectResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries storage optimization suggestions for tables or partitions in a specified project. You can filter the results by storage type and paginate the response.
//
// @param request - GetStorageSuggestionByProjectRequest
//
// @return GetStorageSuggestionByProjectResponse
func (client *Client) GetStorageSuggestionByProject(project *string, request *GetStorageSuggestionByProjectRequest) (_result *GetStorageSuggestionByProjectResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetStorageSuggestionByProjectResponse{}
	_body, _err := client.GetStorageSuggestionByProjectWithOptions(project, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Exports tiered storage suggestions that meet the specified conditions within a project. If both thresholds are set to -1, platform suggestions are exported. Otherwise, the estimated results of the custom plan are exported. The file is generated asynchronously.
//
// @param request - GetStorageSuggestionDownloadUrlRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetStorageSuggestionDownloadUrlResponse
func (client *Client) GetStorageSuggestionDownloadUrlWithOptions(project *string, request *GetStorageSuggestionDownloadUrlRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetStorageSuggestionDownloadUrlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AscOrder) {
		query["ascOrder"] = request.AscOrder
	}

	if !dara.IsNil(request.DayToLongTerm) {
		query["dayToLongTerm"] = request.DayToLongTerm
	}

	if !dara.IsNil(request.DayToLowFrequency) {
		query["dayToLowFrequency"] = request.DayToLowFrequency
	}

	if !dara.IsNil(request.OrderColumn) {
		query["orderColumn"] = request.OrderColumn
	}

	if !dara.IsNil(request.Partition) {
		query["partition"] = request.Partition
	}

	if !dara.IsNil(request.Schema) {
		query["schema"] = request.Schema
	}

	if !dara.IsNil(request.SuggestType) {
		query["suggestType"] = request.SuggestType
	}

	if !dara.IsNil(request.Table) {
		query["table"] = request.Table
	}

	if !dara.IsNil(request.Type) {
		query["type"] = request.Type
	}

	if !dara.IsNil(request.UseVpcEndpoint) {
		query["useVpcEndpoint"] = request.UseVpcEndpoint
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetStorageSuggestionDownloadUrl"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/observations/analysis/storage/cost/" + dara.PercentEncode(dara.StringValue(project)) + "/downloadUrl"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetStorageSuggestionDownloadUrlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Exports tiered storage suggestions that meet the specified conditions within a project. If both thresholds are set to -1, platform suggestions are exported. Otherwise, the estimated results of the custom plan are exported. The file is generated asynchronously.
//
// @param request - GetStorageSuggestionDownloadUrlRequest
//
// @return GetStorageSuggestionDownloadUrlResponse
func (client *Client) GetStorageSuggestionDownloadUrl(project *string, request *GetStorageSuggestionDownloadUrlRequest) (_result *GetStorageSuggestionDownloadUrlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetStorageSuggestionDownloadUrlResponse{}
	_body, _err := client.GetStorageSuggestionDownloadUrlWithOptions(project, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Estimates the cost changes of tables and partitions in a project based on custom infrequent access and long-term storage thresholds. The first query may trigger a calculation.
//
// @param request - GetStorageSuggestionEstimateInfoRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetStorageSuggestionEstimateInfoResponse
func (client *Client) GetStorageSuggestionEstimateInfoWithOptions(project *string, request *GetStorageSuggestionEstimateInfoRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetStorageSuggestionEstimateInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AscOrder) {
		query["ascOrder"] = request.AscOrder
	}

	if !dara.IsNil(request.DayToLongTerm) {
		query["dayToLongTerm"] = request.DayToLongTerm
	}

	if !dara.IsNil(request.DayToLowFrequency) {
		query["dayToLowFrequency"] = request.DayToLowFrequency
	}

	if !dara.IsNil(request.OrderColumn) {
		query["orderColumn"] = request.OrderColumn
	}

	if !dara.IsNil(request.PageNumber) {
		query["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Partition) {
		query["partition"] = request.Partition
	}

	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.Schema) {
		query["schema"] = request.Schema
	}

	if !dara.IsNil(request.SuggestType) {
		query["suggestType"] = request.SuggestType
	}

	if !dara.IsNil(request.Table) {
		query["table"] = request.Table
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	if !dara.IsNil(request.Type) {
		query["type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetStorageSuggestionEstimateInfo"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/observations/analysis/storage/cost/" + dara.PercentEncode(dara.StringValue(project)) + "/estimateInfo"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetStorageSuggestionEstimateInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Estimates the cost changes of tables and partitions in a project based on custom infrequent access and long-term storage thresholds. The first query may trigger a calculation.
//
// @param request - GetStorageSuggestionEstimateInfoRequest
//
// @return GetStorageSuggestionEstimateInfoResponse
func (client *Client) GetStorageSuggestionEstimateInfo(project *string, request *GetStorageSuggestionEstimateInfoRequest) (_result *GetStorageSuggestionEstimateInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetStorageSuggestionEstimateInfoResponse{}
	_body, _err := client.GetStorageSuggestionEstimateInfoWithOptions(project, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Estimates the storage and access costs of a project based on custom thresholds for infrequent access and long-term storage. The first query may trigger computation.
//
// @param request - GetStorageSuggestionEstimateSummaryRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetStorageSuggestionEstimateSummaryResponse
func (client *Client) GetStorageSuggestionEstimateSummaryWithOptions(project *string, request *GetStorageSuggestionEstimateSummaryRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetStorageSuggestionEstimateSummaryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DayToLongTerm) {
		query["dayToLongTerm"] = request.DayToLongTerm
	}

	if !dara.IsNil(request.DayToLowFrequency) {
		query["dayToLowFrequency"] = request.DayToLowFrequency
	}

	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetStorageSuggestionEstimateSummary"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/observations/analysis/storage/cost/" + dara.PercentEncode(dara.StringValue(project)) + "/estimateSummary"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetStorageSuggestionEstimateSummaryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Estimates the storage and access costs of a project based on custom thresholds for infrequent access and long-term storage. The first query may trigger computation.
//
// @param request - GetStorageSuggestionEstimateSummaryRequest
//
// @return GetStorageSuggestionEstimateSummaryResponse
func (client *Client) GetStorageSuggestionEstimateSummary(project *string, request *GetStorageSuggestionEstimateSummaryRequest) (_result *GetStorageSuggestionEstimateSummaryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetStorageSuggestionEstimateSummaryResponse{}
	_body, _err := client.GetStorageSuggestionEstimateSummaryWithOptions(project, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the tiered storage recommendation summary for the current tenant in a specified region, including the storage volume and costs for each storage type and the overall total.
//
// @param request - GetStorageSuggestionSummaryRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetStorageSuggestionSummaryResponse
func (client *Client) GetStorageSuggestionSummaryWithOptions(request *GetStorageSuggestionSummaryRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetStorageSuggestionSummaryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetStorageSuggestionSummary"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/observations/analysis/storage/cost/summary"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetStorageSuggestionSummaryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the tiered storage recommendation summary for the current tenant in a specified region, including the storage volume and costs for each storage type and the overall total.
//
// @param request - GetStorageSuggestionSummaryRequest
//
// @return GetStorageSuggestionSummaryResponse
func (client *Client) GetStorageSuggestionSummary(request *GetStorageSuggestionSummaryRequest) (_result *GetStorageSuggestionSummaryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetStorageSuggestionSummaryResponse{}
	_body, _err := client.GetStorageSuggestionSummaryWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the tiered storage suggestion summary for a specified project and compares the current storage volume and costs with the estimated results of the suggested plan.
//
// @param request - GetStorageSuggestionSummaryByProjectRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetStorageSuggestionSummaryByProjectResponse
func (client *Client) GetStorageSuggestionSummaryByProjectWithOptions(project *string, request *GetStorageSuggestionSummaryByProjectRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetStorageSuggestionSummaryByProjectResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetStorageSuggestionSummaryByProject"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/observations/analysis/storage/cost/" + dara.PercentEncode(dara.StringValue(project)) + "/summary"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetStorageSuggestionSummaryByProjectResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the tiered storage suggestion summary for a specified project and compares the current storage volume and costs with the estimated results of the suggested plan.
//
// @param request - GetStorageSuggestionSummaryByProjectRequest
//
// @return GetStorageSuggestionSummaryByProjectResponse
func (client *Client) GetStorageSuggestionSummaryByProject(project *string, request *GetStorageSuggestionSummaryByProjectRequest) (_result *GetStorageSuggestionSummaryByProjectResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetStorageSuggestionSummaryByProjectResponse{}
	_body, _err := client.GetStorageSuggestionSummaryByProjectWithOptions(project, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the year-over-year changes in storage trends.
//
// @param tmpReq - GetStorageSummaryComparedRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetStorageSummaryComparedResponse
func (client *Client) GetStorageSummaryComparedWithOptions(_type *string, tmpReq *GetStorageSummaryComparedRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetStorageSummaryComparedResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetStorageSummaryComparedShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Projects) {
		request.ProjectsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Projects, dara.String("projects"), dara.String("simple"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.BeginDate) {
		query["beginDate"] = request.BeginDate
	}

	if !dara.IsNil(request.EndDate) {
		query["endDate"] = request.EndDate
	}

	if !dara.IsNil(request.ProjectsShrink) {
		query["projects"] = request.ProjectsShrink
	}

	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetStorageSummaryCompared"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/observations/analysis/storage/" + dara.PercentEncode(dara.StringValue(_type)) + "/compared"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetStorageSummaryComparedResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the year-over-year changes in storage trends.
//
// @param request - GetStorageSummaryComparedRequest
//
// @return GetStorageSummaryComparedResponse
func (client *Client) GetStorageSummaryCompared(_type *string, request *GetStorageSummaryComparedRequest) (_result *GetStorageSummaryComparedResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetStorageSummaryComparedResponse{}
	_body, _err := client.GetStorageSummaryComparedWithOptions(_type, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the sub-statuses of a specified job instance to help you understand the execution process of the instance.
//
// @param tmpReq - GetSubStatusHistoryRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSubStatusHistoryResponse
func (client *Client) GetSubStatusHistoryWithOptions(project *string, instance *string, tmpReq *GetSubStatusHistoryRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetSubStatusHistoryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetSubStatusHistoryShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ExtendParams) {
		request.ExtendParamsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ExtendParams, dara.String("extendParams"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Subkeys) {
		request.SubkeysShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Subkeys, dara.String("subkeys"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AccessId) {
		query["accessId"] = request.AccessId
	}

	if !dara.IsNil(request.AccessKey) {
		query["accessKey"] = request.AccessKey
	}

	if !dara.IsNil(request.AuthType) {
		query["authType"] = request.AuthType
	}

	if !dara.IsNil(request.ExtendParamsShrink) {
		query["extendParams"] = request.ExtendParamsShrink
	}

	if !dara.IsNil(request.H) {
		query["h"] = request.H
	}

	if !dara.IsNil(request.InstanceId) {
		query["instanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ProjectName) {
		query["projectName"] = request.ProjectName
	}

	if !dara.IsNil(request.SubkeysShrink) {
		query["subkeys"] = request.SubkeysShrink
	}

	if !dara.IsNil(request.Token) {
		query["token"] = request.Token
	}

	if !dara.IsNil(request.YunKp) {
		query["yunKp"] = request.YunKp
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSubStatusHistory"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/inner/logview/project/" + dara.PercentEncode(dara.StringValue(project)) + "/instance/" + dara.PercentEncode(dara.StringValue(instance)) + "/subStatusHistory"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSubStatusHistoryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the sub-statuses of a specified job instance to help you understand the execution process of the instance.
//
// @param request - GetSubStatusHistoryRequest
//
// @return GetSubStatusHistoryResponse
func (client *Client) GetSubStatusHistory(project *string, instance *string, request *GetSubStatusHistoryRequest) (_result *GetSubStatusHistoryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetSubStatusHistoryResponse{}
	_body, _err := client.GetSubStatusHistoryWithOptions(project, instance, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves information about MaxCompute internal tables, views, external tables, clustered tables, or transactional tables.
//
// @param request - GetTableInfoRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetTableInfoResponse
func (client *Client) GetTableInfoWithOptions(projectName *string, tableName *string, request *GetTableInfoRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetTableInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.SchemaName) {
		query["schemaName"] = request.SchemaName
	}

	if !dara.IsNil(request.Type) {
		query["type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetTableInfo"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/tables/" + dara.PercentEncode(dara.StringValue(tableName))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetTableInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves information about MaxCompute internal tables, views, external tables, clustered tables, or transactional tables.
//
// @param request - GetTableInfoRequest
//
// @return GetTableInfoResponse
func (client *Client) GetTableInfo(projectName *string, tableName *string, request *GetTableInfoRequest) (_result *GetTableInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetTableInfoResponse{}
	_body, _err := client.GetTableInfoWithOptions(projectName, tableName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the task type of a specified job instance. For MaxFrame tasks, the return value consists of the task type, an underscore, and the execution command.
//
// @param tmpReq - GetTaskTypeRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetTaskTypeResponse
func (client *Client) GetTaskTypeWithOptions(project *string, instance *string, tmpReq *GetTaskTypeRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetTaskTypeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetTaskTypeShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ExtendParams) {
		request.ExtendParamsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ExtendParams, dara.String("extendParams"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Subkeys) {
		request.SubkeysShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Subkeys, dara.String("subkeys"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AccessId) {
		query["accessId"] = request.AccessId
	}

	if !dara.IsNil(request.AccessKey) {
		query["accessKey"] = request.AccessKey
	}

	if !dara.IsNil(request.AuthType) {
		query["authType"] = request.AuthType
	}

	if !dara.IsNil(request.ExtendParamsShrink) {
		query["extendParams"] = request.ExtendParamsShrink
	}

	if !dara.IsNil(request.H) {
		query["h"] = request.H
	}

	if !dara.IsNil(request.InstanceId) {
		query["instanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ProjectName) {
		query["projectName"] = request.ProjectName
	}

	if !dara.IsNil(request.SubkeysShrink) {
		query["subkeys"] = request.SubkeysShrink
	}

	if !dara.IsNil(request.Token) {
		query["token"] = request.Token
	}

	if !dara.IsNil(request.YunKp) {
		query["yunKp"] = request.YunKp
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetTaskType"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/inner/logview/project/" + dara.PercentEncode(dara.StringValue(project)) + "/instance/" + dara.PercentEncode(dara.StringValue(instance)) + "/taskType"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetTaskTypeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the task type of a specified job instance. For MaxFrame tasks, the return value consists of the task type, an underscore, and the execution command.
//
// @param request - GetTaskTypeRequest
//
// @return GetTaskTypeResponse
func (client *Client) GetTaskType(project *string, instance *string, request *GetTaskTypeRequest) (_result *GetTaskTypeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetTaskTypeResponse{}
	_body, _err := client.GetTaskTypeWithOptions(project, instance, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the MaxCompute tenant ID and the settings for a specified region.
//
// @param request - GetTenantRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetTenantResponse
func (client *Client) GetTenantWithOptions(request *GetTenantRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetTenantResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetTenant"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/tenants"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetTenantResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the MaxCompute tenant ID and the settings for a specified region.
//
// @param request - GetTenantRequest
//
// @return GetTenantResponse
func (client *Client) GetTenant(request *GetTenantRequest) (_result *GetTenantResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetTenantResponse{}
	_body, _err := client.GetTenantWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the policy of a specified tenant role. Returns an empty policy document if no policy is set.
//
// @param request - GetTenantRolePolicyRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetTenantRolePolicyResponse
func (client *Client) GetTenantRolePolicyWithOptions(roleName *string, request *GetTenantRolePolicyRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetTenantRolePolicyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetTenantRolePolicy"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/tenants/roles/" + dara.PercentEncode(dara.StringValue(roleName)) + "/policy"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetTenantRolePolicyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the policy of a specified tenant role. Returns an empty policy document if no policy is set.
//
// @param request - GetTenantRolePolicyRequest
//
// @return GetTenantRolePolicyResponse
func (client *Client) GetTenantRolePolicy(roleName *string, request *GetTenantRolePolicyRequest) (_result *GetTenantRolePolicyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetTenantRolePolicyResponse{}
	_body, _err := client.GetTenantRolePolicyWithOptions(roleName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the setting switches for a specified MaxCompute tenant and region.
//
// @param request - GetTenantSettingRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetTenantSettingResponse
func (client *Client) GetTenantSettingWithOptions(request *GetTenantSettingRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetTenantSettingResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetTenantSetting"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/tenants/settings"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetTenantSettingResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the setting switches for a specified MaxCompute tenant and region.
//
// @param request - GetTenantSettingRequest
//
// @return GetTenantSettingResponse
func (client *Client) GetTenantSetting(request *GetTenantSettingRequest) (_result *GetTenantSettingResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetTenantSettingResponse{}
	_body, _err := client.GetTenantSettingWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a user in the current tenant by account ID and returns the account information and associated tenant roles.
//
// @param request - GetTenantUserRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetTenantUserResponse
func (client *Client) GetTenantUserWithOptions(request *GetTenantUserRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetTenantUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AccountId) {
		query["accountId"] = request.AccountId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetTenantUser"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/tenants/user"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetTenantUserResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a user in the current tenant by account ID and returns the account information and associated tenant roles.
//
// @param request - GetTenantUserRequest
//
// @return GetTenantUserResponse
func (client *Client) GetTenantUser(request *GetTenantUserRequest) (_result *GetTenantUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetTenantUserResponse{}
	_body, _err := client.GetTenantUserWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Obtains the trusted projects of the current project.
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetTrustedProjectsResponse
func (client *Client) GetTrustedProjectsWithOptions(projectName *string, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetTrustedProjectsResponse, _err error) {
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetTrustedProjects"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/trustedProjects"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetTrustedProjectsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Obtains the trusted projects of the current project.
//
// @return GetTrustedProjectsResponse
func (client *Client) GetTrustedProjects(projectName *string) (_result *GetTrustedProjectsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetTrustedProjectsResponse{}
	_body, _err := client.GetTrustedProjectsWithOptions(projectName, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the name and security level of a single project member based on the project name and user ID.
//
// @param request - GetUserInfoByProjectRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetUserInfoByProjectResponse
func (client *Client) GetUserInfoByProjectWithOptions(projectName *string, userId *string, request *GetUserInfoByProjectRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetUserInfoByProjectResponse, _err error) {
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
		Action:      dara.String("GetUserInfoByProject"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/usersInfo/" + dara.PercentEncode(dara.StringValue(userId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetUserInfoByProjectResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the name and security level of a single project member based on the project name and user ID.
//
// @param request - GetUserInfoByProjectRequest
//
// @return GetUserInfoByProjectResponse
func (client *Client) GetUserInfoByProject(projectName *string, userId *string, request *GetUserInfoByProjectRequest) (_result *GetUserInfoByProjectResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetUserInfoByProjectResponse{}
	_body, _err := client.GetUserInfoByProjectWithOptions(projectName, userId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Stops multiple specified MaxCompute job instances in batches. Each item requires both the instance ID and the project name. Multiple instances in a single request are processed independently. If one item fails, other instances may have already been stopped.
//
// Description:
//
// ## Error codes and troubleshooting
//
// ### `ILLEGAL_ARGUMENT` (HTTP 400)
//
// **Cause**: The `instanceId` in the request did not pass the MaxQA job validation.
//
// **Solution**: If you receive `invalid MaxQA job`, use `ListJobInfos` to verify the `instanceId` and job status. Confirm that the job to be stopped is the target job and is still running before you retry.
//
// @param request - KillJobsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return KillJobsResponse
func (client *Client) KillJobsWithOptions(request *KillJobsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *KillJobsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    request.Body,
	}
	params := &openapiutil.Params{
		Action:      dara.String("KillJobs"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/jobs/kill"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &KillJobsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Stops multiple specified MaxCompute job instances in batches. Each item requires both the instance ID and the project name. Multiple instances in a single request are processed independently. If one item fails, other instances may have already been stopped.
//
// Description:
//
// ## Error codes and troubleshooting
//
// ### `ILLEGAL_ARGUMENT` (HTTP 400)
//
// **Cause**: The `instanceId` in the request did not pass the MaxQA job validation.
//
// **Solution**: If you receive `invalid MaxQA job`, use `ListJobInfos` to verify the `instanceId` and job status. Confirm that the job to be stopped is the target job and is still running before you retry.
//
// @param request - KillJobsRequest
//
// @return KillJobsResponse
func (client *Client) KillJobs(request *KillJobsRequest) (_result *KillJobsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &KillJobsResponse{}
	_body, _err := client.KillJobsWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists the names and types of roles under a specified MaxCompute tenant. You can query role policies by calling GetTenantRolePolicy.
//
// @param request - ListAllTenantRolesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAllTenantRolesResponse
func (client *Client) ListAllTenantRolesWithOptions(request *ListAllTenantRolesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListAllTenantRolesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAllTenantRoles"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/tenants/roles"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAllTenantRolesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists the names and types of roles under a specified MaxCompute tenant. You can query role policies by calling GetTenantRolePolicy.
//
// @param request - ListAllTenantRolesRequest
//
// @return ListAllTenantRolesResponse
func (client *Client) ListAllTenantRoles(request *ListAllTenantRolesRequest) (_result *ListAllTenantRolesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListAllTenantRolesResponse{}
	_body, _err := client.ListAllTenantRolesWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a paging query to retrieve the list of analysis artifacts for the current account. Supports filtering by session and artifact type.
//
// @param request - ListArtifactsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListArtifactsResponse
func (client *Client) ListArtifactsWithOptions(request *ListArtifactsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListArtifactsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Archived) {
		query["archived"] = request.Archived
	}

	if !dara.IsNil(request.ConversationId) {
		query["conversationId"] = request.ConversationId
	}

	if !dara.IsNil(request.ManagedOnly) {
		query["managedOnly"] = request.ManagedOnly
	}

	if !dara.IsNil(request.MaxResults) {
		query["maxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["nextToken"] = request.NextToken
	}

	if !dara.IsNil(request.ReportPath) {
		query["reportPath"] = request.ReportPath
	}

	if !dara.IsNil(request.Search) {
		query["search"] = request.Search
	}

	if !dara.IsNil(request.Type) {
		query["type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListArtifacts"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/ai/artifacts"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListArtifactsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paging query to retrieve the list of analysis artifacts for the current account. Supports filtering by session and artifact type.
//
// @param request - ListArtifactsRequest
//
// @return ListArtifactsResponse
func (client *Client) ListArtifacts(request *ListArtifactsRequest) (_result *ListArtifactsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListArtifactsResponse{}
	_body, _err := client.ListArtifactsWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries tables with automatic clustering benefit records for the current tenant in the current region by using paging to view the number of benefited jobs, saved compute resources, and shuffle data volume for each table.
//
// @param request - ListAutoClusterInfoRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAutoClusterInfoResponse
func (client *Client) ListAutoClusterInfoWithOptions(request *ListAutoClusterInfoRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListAutoClusterInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Order) {
		query["order"] = request.Order
	}

	if !dara.IsNil(request.PageNumber) {
		query["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SinceCreated) {
		query["sinceCreated"] = request.SinceCreated
	}

	if !dara.IsNil(request.SortField) {
		query["sortField"] = request.SortField
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAutoClusterInfo"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/autoCluster/info"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAutoClusterInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries tables with automatic clustering benefit records for the current tenant in the current region by using paging to view the number of benefited jobs, saved compute resources, and shuffle data volume for each table.
//
// @param request - ListAutoClusterInfoRequest
//
// @return ListAutoClusterInfoResponse
func (client *Client) ListAutoClusterInfo(request *ListAutoClusterInfoRequest) (_result *ListAutoClusterInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListAutoClusterInfoResponse{}
	_body, _err := client.ListAutoClusterInfoWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a paging query for tables that have actual benefit records of auto-clustering in a project, and returns the clustering application dates and actual benefits. You can filter the results by schema and table, or call GetAutoClusterInfo to view the current clustering configuration of a table.
//
// @param request - ListAutoClusterInfoByProjectRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAutoClusterInfoByProjectResponse
func (client *Client) ListAutoClusterInfoByProjectWithOptions(project *string, request *ListAutoClusterInfoByProjectRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListAutoClusterInfoByProjectResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Order) {
		query["order"] = request.Order
	}

	if !dara.IsNil(request.PageNumber) {
		query["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Schema) {
		query["schema"] = request.Schema
	}

	if !dara.IsNil(request.SinceCreated) {
		query["sinceCreated"] = request.SinceCreated
	}

	if !dara.IsNil(request.SortField) {
		query["sortField"] = request.SortField
	}

	if !dara.IsNil(request.Table) {
		query["table"] = request.Table
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAutoClusterInfoByProject"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(project)) + "/autoCluster/info"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAutoClusterInfoByProjectResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paging query for tables that have actual benefit records of auto-clustering in a project, and returns the clustering application dates and actual benefits. You can filter the results by schema and table, or call GetAutoClusterInfo to view the current clustering configuration of a table.
//
// @param request - ListAutoClusterInfoByProjectRequest
//
// @return ListAutoClusterInfoByProjectResponse
func (client *Client) ListAutoClusterInfoByProject(project *string, request *ListAutoClusterInfoByProjectRequest) (_result *ListAutoClusterInfoByProjectResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListAutoClusterInfoByProjectResponse{}
	_body, _err := client.ListAutoClusterInfoByProjectWithOptions(project, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a paged query on the actual benefits of auto-clustering for a specified table. The paging records are aggregated by job signature and include saved CU hours, shuffle data volume, and job duration.
//
// @param request - ListAutoClusterJobInfoRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAutoClusterJobInfoResponse
func (client *Client) ListAutoClusterJobInfoWithOptions(project *string, table *string, request *ListAutoClusterJobInfoRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListAutoClusterJobInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Order) {
		query["order"] = request.Order
	}

	if !dara.IsNil(request.PageNumber) {
		query["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Schema) {
		query["schema"] = request.Schema
	}

	if !dara.IsNil(request.SinceCreated) {
		query["sinceCreated"] = request.SinceCreated
	}

	if !dara.IsNil(request.SortField) {
		query["sortField"] = request.SortField
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAutoClusterJobInfo"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(project)) + "/tables/" + dara.PercentEncode(dara.StringValue(table)) + "/autoCluster/jobInfo"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAutoClusterJobInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paged query on the actual benefits of auto-clustering for a specified table. The paging records are aggregated by job signature and include saved CU hours, shuffle data volume, and job duration.
//
// @param request - ListAutoClusterJobInfoRequest
//
// @return ListAutoClusterJobInfoResponse
func (client *Client) ListAutoClusterJobInfo(project *string, table *string, request *ListAutoClusterJobInfoRequest) (_result *ListAutoClusterJobInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListAutoClusterJobInfoResponse{}
	_body, _err := client.ListAutoClusterJobInfoWithOptions(project, table, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a paged query to retrieve the clustering suggestions for tables of the current tenant in the current region. The paging results include the recommended cluster keys, bucketing count, recommendation score, and estimated shuffle data volume to be saved.
//
// @param request - ListAutoClusterSuggestionRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAutoClusterSuggestionResponse
func (client *Client) ListAutoClusterSuggestionWithOptions(request *ListAutoClusterSuggestionRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListAutoClusterSuggestionResponse, _err error) {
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

	if !dara.IsNil(request.Order) {
		query["order"] = request.Order
	}

	if !dara.IsNil(request.PageNumber) {
		query["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SortField) {
		query["sortField"] = request.SortField
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAutoClusterSuggestion"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/autoCluster/suggestion"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAutoClusterSuggestionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paged query to retrieve the clustering suggestions for tables of the current tenant in the current region. The paging results include the recommended cluster keys, bucketing count, recommendation score, and estimated shuffle data volume to be saved.
//
// @param request - ListAutoClusterSuggestionRequest
//
// @return ListAutoClusterSuggestionResponse
func (client *Client) ListAutoClusterSuggestion(request *ListAutoClusterSuggestionRequest) (_result *ListAutoClusterSuggestionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListAutoClusterSuggestionResponse{}
	_body, _err := client.ListAutoClusterSuggestionWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a paging query for the auto-clustering recommendations for a project in a specified analysis batch, and returns the recommended configurations, recommendation scores, and estimated Shuffle data savings. The results can be filtered by schema and table.
//
// @param request - ListAutoClusterSuggestionByProjectRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAutoClusterSuggestionByProjectResponse
func (client *Client) ListAutoClusterSuggestionByProjectWithOptions(project *string, request *ListAutoClusterSuggestionByProjectRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListAutoClusterSuggestionByProjectResponse, _err error) {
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

	if !dara.IsNil(request.Order) {
		query["order"] = request.Order
	}

	if !dara.IsNil(request.PageNumber) {
		query["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Schema) {
		query["schema"] = request.Schema
	}

	if !dara.IsNil(request.SortField) {
		query["sortField"] = request.SortField
	}

	if !dara.IsNil(request.Table) {
		query["table"] = request.Table
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAutoClusterSuggestionByProject"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(project)) + "/autoCluster/suggestion"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAutoClusterSuggestionByProjectResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paging query for the auto-clustering recommendations for a project in a specified analysis batch, and returns the recommended configurations, recommendation scores, and estimated Shuffle data savings. The results can be filtered by schema and table.
//
// @param request - ListAutoClusterSuggestionByProjectRequest
//
// @return ListAutoClusterSuggestionByProjectResponse
func (client *Client) ListAutoClusterSuggestionByProject(project *string, request *ListAutoClusterSuggestionByProjectRequest) (_result *ListAutoClusterSuggestionByProjectResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListAutoClusterSuggestionByProjectResponse{}
	_body, _err := client.ListAutoClusterSuggestionByProjectWithOptions(project, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a paging query to retrieve the job instances that can benefit from the specified table in a selected analysis batch and the estimated shuffle data volume that can be saved for each instance.
//
// @param request - ListAutoClusterSuggestionJobInfoRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAutoClusterSuggestionJobInfoResponse
func (client *Client) ListAutoClusterSuggestionJobInfoWithOptions(project *string, table *string, request *ListAutoClusterSuggestionJobInfoRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListAutoClusterSuggestionJobInfoResponse, _err error) {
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

	if !dara.IsNil(request.PageNumber) {
		query["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Schema) {
		query["schema"] = request.Schema
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAutoClusterSuggestionJobInfo"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(project)) + "/tables/" + dara.PercentEncode(dara.StringValue(table)) + "/autoCluster/suggestion/jobInfo"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAutoClusterSuggestionJobInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paging query to retrieve the job instances that can benefit from the specified table in a selected analysis batch and the estimated shuffle data volume that can be saved for each instance.
//
// @param request - ListAutoClusterSuggestionJobInfoRequest
//
// @return ListAutoClusterSuggestionJobInfoResponse
func (client *Client) ListAutoClusterSuggestionJobInfo(project *string, table *string, request *ListAutoClusterSuggestionJobInfoRequest) (_result *ListAutoClusterSuggestionJobInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListAutoClusterSuggestionJobInfoResponse{}
	_body, _err := client.ListAutoClusterSuggestionJobInfoWithOptions(project, table, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a paged query to retrieve the automatic materialized view benefit records for the current tenant within a specified date range, and supports paging and sorting by metrics such as the hit count.
//
// @param request - ListAutoMvRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAutoMvResponse
func (client *Client) ListAutoMvWithOptions(request *ListAutoMvRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListAutoMvResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.From) {
		query["from"] = request.From
	}

	if !dara.IsNil(request.Order) {
		query["order"] = request.Order
	}

	if !dara.IsNil(request.PageNumber) {
		query["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SortField) {
		query["sortField"] = request.SortField
	}

	if !dara.IsNil(request.To) {
		query["to"] = request.To
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAutoMv"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/projects/autoMv/info"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAutoMvResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paged query to retrieve the automatic materialized view benefit records for the current tenant within a specified date range, and supports paging and sorting by metrics such as the hit count.
//
// @param request - ListAutoMvRequest
//
// @return ListAutoMvResponse
func (client *Client) ListAutoMv(request *ListAutoMvRequest) (_result *ListAutoMvResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListAutoMvResponse{}
	_body, _err := client.ListAutoMvWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the benefit records of automatic materialized views for a specified project within a specified date range by using paging. The records support sorting by metrics such as the hit count.
//
// @param request - ListAutoMvByProjectRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAutoMvByProjectResponse
func (client *Client) ListAutoMvByProjectWithOptions(project *string, request *ListAutoMvByProjectRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListAutoMvByProjectResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.From) {
		query["from"] = request.From
	}

	if !dara.IsNil(request.Order) {
		query["order"] = request.Order
	}

	if !dara.IsNil(request.PageNumber) {
		query["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SortField) {
		query["sortField"] = request.SortField
	}

	if !dara.IsNil(request.To) {
		query["to"] = request.To
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAutoMvByProject"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/projects/" + dara.PercentEncode(dara.StringValue(project)) + "/autoMv/info"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAutoMvByProjectResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the benefit records of automatic materialized views for a specified project within a specified date range by using paging. The records support sorting by metrics such as the hit count.
//
// @param request - ListAutoMvByProjectRequest
//
// @return ListAutoMvByProjectResponse
func (client *Client) ListAutoMvByProject(project *string, request *ListAutoMvByProjectRequest) (_result *ListAutoMvByProjectResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListAutoMvByProjectResponse{}
	_body, _err := client.ListAutoMvByProjectWithOptions(project, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists the automatic materialized view settings and storage quotas for projects of the current tenant by page.
//
// @param request - ListAutoMvProjectsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAutoMvProjectsResponse
func (client *Client) ListAutoMvProjectsWithOptions(request *ListAutoMvProjectsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListAutoMvProjectsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Marker) {
		query["marker"] = request.Marker
	}

	if !dara.IsNil(request.MaxItem) {
		query["maxItem"] = request.MaxItem
	}

	if !dara.IsNil(request.Prefix) {
		query["prefix"] = request.Prefix
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAutoMvProjects"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/projects/autoMv/properties"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAutoMvProjectsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists the automatic materialized view settings and storage quotas for projects of the current tenant by page.
//
// @param request - ListAutoMvProjectsRequest
//
// @return ListAutoMvProjectsResponse
func (client *Client) ListAutoMvProjects(request *ListAutoMvProjectsRequest) (_result *ListAutoMvProjectsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListAutoMvProjectsResponse{}
	_body, _err := client.ListAutoMvProjectsWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the destination regions available for cross-region replication for a specified MaxCompute project and returns a list of region IDs. You can call this operation before configuring cross-region replication for a project to confirm the available destination regions. This operation is free of charge.
//
// @param request - ListAvailableReplicationRegionsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAvailableReplicationRegionsResponse
func (client *Client) ListAvailableReplicationRegionsWithOptions(projectName *string, request *ListAvailableReplicationRegionsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListAvailableReplicationRegionsResponse, _err error) {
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
		Action:      dara.String("ListAvailableReplicationRegions"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/crossRegionReplications/" + dara.PercentEncode(dara.StringValue(projectName)) + "/availableReplicationRegions"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAvailableReplicationRegionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the destination regions available for cross-region replication for a specified MaxCompute project and returns a list of region IDs. You can call this operation before configuring cross-region replication for a project to confirm the available destination regions. This operation is free of charge.
//
// @param request - ListAvailableReplicationRegionsRequest
//
// @return ListAvailableReplicationRegionsResponse
func (client *Client) ListAvailableReplicationRegions(projectName *string, request *ListAvailableReplicationRegionsRequest) (_result *ListAvailableReplicationRegionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListAvailableReplicationRegionsResponse{}
	_body, _err := client.ListAvailableReplicationRegionsWithOptions(projectName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists job compute usage at the instance level.
//
// @param request - ListComputeMetricsByInstanceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListComputeMetricsByInstanceResponse
func (client *Client) ListComputeMetricsByInstanceWithOptions(request *ListComputeMetricsByInstanceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListComputeMetricsByInstanceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.EndDate) {
		body["endDate"] = request.EndDate
	}

	if !dara.IsNil(request.InstanceId) {
		body["instanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.JobOwner) {
		body["jobOwner"] = request.JobOwner
	}

	if !dara.IsNil(request.PageNumber) {
		body["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		body["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ProjectNames) {
		body["projectNames"] = request.ProjectNames
	}

	if !dara.IsNil(request.Signature) {
		body["signature"] = request.Signature
	}

	if !dara.IsNil(request.SpecCodes) {
		body["specCodes"] = request.SpecCodes
	}

	if !dara.IsNil(request.StartDate) {
		body["startDate"] = request.StartDate
	}

	if !dara.IsNil(request.Types) {
		body["types"] = request.Types
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListComputeMetricsByInstance"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/computeMetrics/listByInstance"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListComputeMetricsByInstanceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists job compute usage at the instance level.
//
// @param request - ListComputeMetricsByInstanceRequest
//
// @return ListComputeMetricsByInstanceResponse
func (client *Client) ListComputeMetricsByInstance(request *ListComputeMetricsByInstanceRequest) (_result *ListComputeMetricsByInstanceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListComputeMetricsByInstanceResponse{}
	_body, _err := client.ListComputeMetricsByInstanceWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of job compute usage by signature.
//
// Description:
//
// Queries the details of jobs by signature.
//
// @param request - ListComputeMetricsBySignatureRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListComputeMetricsBySignatureResponse
func (client *Client) ListComputeMetricsBySignatureWithOptions(request *ListComputeMetricsBySignatureRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListComputeMetricsBySignatureResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.EndDate) {
		body["endDate"] = request.EndDate
	}

	if !dara.IsNil(request.InstanceId) {
		body["instanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.JobOwner) {
		body["jobOwner"] = request.JobOwner
	}

	if !dara.IsNil(request.PageNumber) {
		body["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		body["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ProjectNames) {
		body["projectNames"] = request.ProjectNames
	}

	if !dara.IsNil(request.Signature) {
		body["signature"] = request.Signature
	}

	if !dara.IsNil(request.StartDate) {
		body["startDate"] = request.StartDate
	}

	if !dara.IsNil(request.Types) {
		body["types"] = request.Types
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListComputeMetricsBySignature"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/computeMetrics/listBySignature"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListComputeMetricsBySignatureResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of job compute usage by signature.
//
// Description:
//
// Queries the details of jobs by signature.
//
// @param request - ListComputeMetricsBySignatureRequest
//
// @return ListComputeMetricsBySignatureResponse
func (client *Client) ListComputeMetricsBySignature(request *ListComputeMetricsBySignatureRequest) (_result *ListComputeMetricsBySignatureResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListComputeMetricsBySignatureResponse{}
	_body, _err := client.ListComputeMetricsBySignatureWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists compute quota plans.
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListComputeQuotaPlanResponse
func (client *Client) ListComputeQuotaPlanWithOptions(nickname *string, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListComputeQuotaPlanResponse, _err error) {
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListComputeQuotaPlan"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/quotas/" + dara.PercentEncode(dara.StringValue(nickname)) + "/computeQuotaPlan"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListComputeQuotaPlanResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists compute quota plans.
//
// @return ListComputeQuotaPlanResponse
func (client *Client) ListComputeQuotaPlan(nickname *string) (_result *ListComputeQuotaPlanResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListComputeQuotaPlanResponse{}
	_body, _err := client.ListComputeQuotaPlanWithOptions(nickname, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a paging query on the agent session list for the current account. You can filter the results by status, agent type, keyword, and session ID.
//
// @param request - ListConversationsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListConversationsResponse
func (client *Client) ListConversationsWithOptions(request *ListConversationsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListConversationsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AgentType) {
		query["agentType"] = request.AgentType
	}

	if !dara.IsNil(request.ConversationId) {
		query["conversationId"] = request.ConversationId
	}

	if !dara.IsNil(request.Keyword) {
		query["keyword"] = request.Keyword
	}

	if !dara.IsNil(request.MaxResults) {
		query["maxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["nextToken"] = request.NextToken
	}

	if !dara.IsNil(request.Status) {
		query["status"] = request.Status
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListConversations"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/ai/conversations"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListConversationsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paging query on the agent session list for the current account. You can filter the results by status, agent type, keyword, and session ID.
//
// @param request - ListConversationsRequest
//
// @return ListConversationsResponse
func (client *Client) ListConversations(request *ListConversationsRequest) (_result *ListConversationsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListConversationsResponse{}
	_body, _err := client.ListConversationsWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the internal table replication status of a specified project in the backup region by using a paged query. The results include the primary and secondary data version times, version time difference, and consistency. You can filter the results by exact schema name and table name. If no matching replication nodes are found, an empty table list is returned and paging information is omitted.
//
// @param request - ListCrossRegionRepTablesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListCrossRegionRepTablesResponse
func (client *Client) ListCrossRegionRepTablesWithOptions(projectName *string, request *ListCrossRegionRepTablesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListCrossRegionRepTablesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BackupRegion) {
		query["backupRegion"] = request.BackupRegion
	}

	if !dara.IsNil(request.PageNumber) {
		query["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SchemaName) {
		query["schemaName"] = request.SchemaName
	}

	if !dara.IsNil(request.TableName) {
		query["tableName"] = request.TableName
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListCrossRegionRepTables"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/crossRegionReplications/" + dara.PercentEncode(dara.StringValue(projectName)) + "/tables"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListCrossRegionRepTablesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the internal table replication status of a specified project in the backup region by using a paged query. The results include the primary and secondary data version times, version time difference, and consistency. You can filter the results by exact schema name and table name. If no matching replication nodes are found, an empty table list is returned and paging information is omitted.
//
// @param request - ListCrossRegionRepTablesRequest
//
// @return ListCrossRegionRepTablesResponse
func (client *Client) ListCrossRegionRepTables(projectName *string, request *ListCrossRegionRepTablesRequest) (_result *ListCrossRegionRepTablesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListCrossRegionRepTablesResponse{}
	_body, _err := client.ListCrossRegionRepTablesWithOptions(projectName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a paging query for cross-region replication tasks for which no primary/secondary switchover has been executed. The results can be filtered by source project name and backup region. The results are sorted by task ID in ascending order and include the source region, backup region, replicated data volume, and the time of the most recent security snapshot.
//
// @param request - ListCrossRegionReplicationsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListCrossRegionReplicationsResponse
func (client *Client) ListCrossRegionReplicationsWithOptions(request *ListCrossRegionReplicationsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListCrossRegionReplicationsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BackupRegion) {
		query["backupRegion"] = request.BackupRegion
	}

	if !dara.IsNil(request.Marker) {
		query["marker"] = request.Marker
	}

	if !dara.IsNil(request.MaxItem) {
		query["maxItem"] = request.MaxItem
	}

	if !dara.IsNil(request.PageNumber) {
		query["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ProjectName) {
		query["projectName"] = request.ProjectName
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListCrossRegionReplications"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/crossRegionReplications"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListCrossRegionReplicationsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paging query for cross-region replication tasks for which no primary/secondary switchover has been executed. The results can be filtered by source project name and backup region. The results are sorted by task ID in ascending order and include the source region, backup region, replicated data volume, and the time of the most recent security snapshot.
//
// @param request - ListCrossRegionReplicationsRequest
//
// @return ListCrossRegionReplicationsResponse
func (client *Client) ListCrossRegionReplications(request *ListCrossRegionReplicationsRequest) (_result *ListCrossRegionReplicationsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListCrossRegionReplicationsResponse{}
	_body, _err := client.ListCrossRegionReplicationsWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a paged query on zone-disaster recovery projects in a specified region by using paging. Supports fuzzy filtering by project name and returns the storage disaster recovery status, active zone status, and disaster recovery registration time of each project.
//
// @param request - ListDisasterRecoveriesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDisasterRecoveriesResponse
func (client *Client) ListDisasterRecoveriesWithOptions(request *ListDisasterRecoveriesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListDisasterRecoveriesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.PageNumber) {
		query["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ProjectName) {
		query["projectName"] = request.ProjectName
	}

	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDisasterRecoveries"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/disasterRecoveries"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDisasterRecoveriesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paged query on zone-disaster recovery projects in a specified region by using paging. Supports fuzzy filtering by project name and returns the storage disaster recovery status, active zone status, and disaster recovery registration time of each project.
//
// @param request - ListDisasterRecoveriesRequest
//
// @return ListDisasterRecoveriesResponse
func (client *Client) ListDisasterRecoveries(request *ListDisasterRecoveriesRequest) (_result *ListDisasterRecoveriesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListDisasterRecoveriesResponse{}
	_body, _err := client.ListDisasterRecoveriesWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the zones configured for zone-disaster recovery in a specified MaxCompute project, and retrieves the storage readiness and compute disaster recovery status of each zone. Compute quota information is also returned for the zones where the source and disaster recovery clusters reside.
//
// @param request - ListDisasterRecoveryAzRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDisasterRecoveryAzResponse
func (client *Client) ListDisasterRecoveryAzWithOptions(projectName *string, request *ListDisasterRecoveryAzRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListDisasterRecoveryAzResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDisasterRecoveryAz"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/disasterRecoveries/" + dara.PercentEncode(dara.StringValue(projectName)) + "/az"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDisasterRecoveryAzResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the zones configured for zone-disaster recovery in a specified MaxCompute project, and retrieves the storage readiness and compute disaster recovery status of each zone. Compute quota information is also returned for the zones where the source and disaster recovery clusters reside.
//
// @param request - ListDisasterRecoveryAzRequest
//
// @return ListDisasterRecoveryAzResponse
func (client *Client) ListDisasterRecoveryAz(projectName *string, request *ListDisasterRecoveryAzRequest) (_result *ListDisasterRecoveryAzResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListDisasterRecoveryAzResponse{}
	_body, _err := client.ListDisasterRecoveryAzWithOptions(projectName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a paged query on the zone-disaster recovery status of partitions in a specified MaxCompute project and table. Supports paging and exact filtering by schema name and partition name. The response includes the partition name, logical data volume, disaster recovery readiness status, and last modified time.
//
// @param request - ListDisasterRecoveryPartitionsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDisasterRecoveryPartitionsResponse
func (client *Client) ListDisasterRecoveryPartitionsWithOptions(projectName *string, tableName *string, request *ListDisasterRecoveryPartitionsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListDisasterRecoveryPartitionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.PageNumber) {
		query["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.PartitionName) {
		query["partitionName"] = request.PartitionName
	}

	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.SchemaName) {
		query["schemaName"] = request.SchemaName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDisasterRecoveryPartitions"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/disasterRecoveries/" + dara.PercentEncode(dara.StringValue(projectName)) + "/tables/" + dara.PercentEncode(dara.StringValue(tableName)) + "/partitions"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDisasterRecoveryPartitionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paged query on the zone-disaster recovery status of partitions in a specified MaxCompute project and table. Supports paging and exact filtering by schema name and partition name. The response includes the partition name, logical data volume, disaster recovery readiness status, and last modified time.
//
// @param request - ListDisasterRecoveryPartitionsRequest
//
// @return ListDisasterRecoveryPartitionsResponse
func (client *Client) ListDisasterRecoveryPartitions(projectName *string, tableName *string, request *ListDisasterRecoveryPartitionsRequest) (_result *ListDisasterRecoveryPartitionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListDisasterRecoveryPartitionsResponse{}
	_body, _err := client.ListDisasterRecoveryPartitionsWithOptions(projectName, tableName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the zone-disaster recovery status of tables in a specified MaxCompute project using paging, and supports exact filtering by schema name and table name. The returned information includes whether a table is partitioned, the logical data size, the disaster recovery coverage ratio, and the last modified time.
//
// @param request - ListDisasterRecoveryTablesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDisasterRecoveryTablesResponse
func (client *Client) ListDisasterRecoveryTablesWithOptions(projectName *string, request *ListDisasterRecoveryTablesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListDisasterRecoveryTablesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.PageNumber) {
		query["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.SchemaName) {
		query["schemaName"] = request.SchemaName
	}

	if !dara.IsNil(request.TableName) {
		query["tableName"] = request.TableName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDisasterRecoveryTables"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/disasterRecoveries/" + dara.PercentEncode(dara.StringValue(projectName)) + "/tables"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDisasterRecoveryTablesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the zone-disaster recovery status of tables in a specified MaxCompute project using paging, and supports exact filtering by schema name and table name. The returned information includes whether a table is partitioned, the logical data size, the disaster recovery coverage ratio, and the last modified time.
//
// @param request - ListDisasterRecoveryTablesRequest
//
// @return ListDisasterRecoveryTablesResponse
func (client *Client) ListDisasterRecoveryTables(projectName *string, request *ListDisasterRecoveryTablesRequest) (_result *ListDisasterRecoveryTablesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListDisasterRecoveryTablesResponse{}
	_body, _err := client.ListDisasterRecoveryTablesWithOptions(projectName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the supported MaxCompute service endpoints and Tunnel data transfer endpoints in a specified region. Results are grouped by Internet, VPC, and Alibaba Cloud product interconnect network. Only configured network types for the region are returned.
//
// @param request - ListEndpointByRegionRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListEndpointByRegionResponse
func (client *Client) ListEndpointByRegionWithOptions(request *ListEndpointByRegionRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListEndpointByRegionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListEndpointByRegion"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/endpoints"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListEndpointByRegionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the supported MaxCompute service endpoints and Tunnel data transfer endpoints in a specified region. Results are grouped by Internet, VPC, and Alibaba Cloud product interconnect network. Only configured network types for the region are returned.
//
// @param request - ListEndpointByRegionRequest
//
// @return ListEndpointByRegionResponse
func (client *Client) ListEndpointByRegion(request *ListEndpointByRegionRequest) (_result *ListEndpointByRegionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListEndpointByRegionResponse{}
	_body, _err := client.ListEndpointByRegionWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Obtains functions in a MaxCompute project.
//
// @param request - ListFunctionsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListFunctionsResponse
func (client *Client) ListFunctionsWithOptions(projectName *string, request *ListFunctionsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListFunctionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Marker) {
		query["marker"] = request.Marker
	}

	if !dara.IsNil(request.MaxItem) {
		query["maxItem"] = request.MaxItem
	}

	if !dara.IsNil(request.Prefix) {
		query["prefix"] = request.Prefix
	}

	if !dara.IsNil(request.SchemaName) {
		query["schemaName"] = request.SchemaName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListFunctions"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/functions"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListFunctionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Obtains functions in a MaxCompute project.
//
// @param request - ListFunctionsRequest
//
// @return ListFunctionsResponse
func (client *Client) ListFunctions(projectName *string, request *ListFunctionsRequest) (_result *ListFunctionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListFunctionsResponse{}
	_body, _err := client.ListFunctionsWithOptions(projectName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a paging query for images by image type and name prefix.
//
// @param request - ListImagesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListImagesResponse
func (client *Client) ListImagesWithOptions(request *ListImagesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListImagesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Marker) {
		query["marker"] = request.Marker
	}

	if !dara.IsNil(request.MaxItem) {
		query["maxItem"] = request.MaxItem
	}

	if !dara.IsNil(request.Prefix) {
		query["prefix"] = request.Prefix
	}

	if !dara.IsNil(request.Type) {
		query["type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListImages"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/images"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListImagesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paging query for images by image type and name prefix.
//
// @param request - ListImagesRequest
//
// @return ListImagesResponse
func (client *Client) ListImages(request *ListImagesRequest) (_result *ListImagesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListImagesResponse{}
	_body, _err := client.ListImagesWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the list of instances that require cost analysis for a specific time period.
//
// Description:
//
// Retrieves the projects that require cost analysis.
//
// @param request - ListInstancesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListInstancesResponse
func (client *Client) ListInstancesWithOptions(request *ListInstancesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListInstancesResponse, _err error) {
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

	if !dara.IsNil(request.StartDate) {
		query["startDate"] = request.StartDate
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListInstances"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/bills/instances"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListInstancesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the list of instances that require cost analysis for a specific time period.
//
// Description:
//
// Retrieves the projects that require cost analysis.
//
// @param request - ListInstancesRequest
//
// @return ListInstancesResponse
func (client *Client) ListInstances(request *ListInstancesRequest) (_result *ListInstancesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListInstancesResponse{}
	_body, _err := client.ListInstancesWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a list of jobs.
//
// @param request - ListJobInfosRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListJobInfosResponse
func (client *Client) ListJobInfosWithOptions(request *ListJobInfosRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListJobInfosResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AscOrder) {
		query["ascOrder"] = request.AscOrder
	}

	if !dara.IsNil(request.OrderColumn) {
		query["orderColumn"] = request.OrderColumn
	}

	if !dara.IsNil(request.PageNumber) {
		query["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ExtNodeIdList) {
		body["extNodeIdList"] = request.ExtNodeIdList
	}

	if !dara.IsNil(request.ExtNodeNameList) {
		body["extNodeNameList"] = request.ExtNodeNameList
	}

	if !dara.IsNil(request.From) {
		body["from"] = request.From
	}

	if !dara.IsNil(request.InstanceIdList) {
		body["instanceIdList"] = request.InstanceIdList
	}

	if !dara.IsNil(request.JobOwnerList) {
		body["jobOwnerList"] = request.JobOwnerList
	}

	if !dara.IsNil(request.PriorityList) {
		body["priorityList"] = request.PriorityList
	}

	if !dara.IsNil(request.ProjectList) {
		body["projectList"] = request.ProjectList
	}

	if !dara.IsNil(request.QuotaNickname) {
		body["quotaNickname"] = request.QuotaNickname
	}

	if !dara.IsNil(request.SceneTagList) {
		body["sceneTagList"] = request.SceneTagList
	}

	if !dara.IsNil(request.SignatureList) {
		body["signatureList"] = request.SignatureList
	}

	if !dara.IsNil(request.SortByList) {
		body["sortByList"] = request.SortByList
	}

	if !dara.IsNil(request.SortOrderList) {
		body["sortOrderList"] = request.SortOrderList
	}

	if !dara.IsNil(request.StatusList) {
		body["statusList"] = request.StatusList
	}

	if !dara.IsNil(request.TaskNameList) {
		body["taskNameList"] = request.TaskNameList
	}

	if !dara.IsNil(request.To) {
		body["to"] = request.To
	}

	if !dara.IsNil(request.TypeList) {
		body["typeList"] = request.TypeList
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListJobInfos"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/jobs"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListJobInfosResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of jobs.
//
// @param request - ListJobInfosRequest
//
// @return ListJobInfosResponse
func (client *Client) ListJobInfos(request *ListJobInfosRequest) (_result *ListJobInfosResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListJobInfosResponse{}
	_body, _err := client.ListJobInfosWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the performance metrics of completed jobs.
//
// @param request - ListJobMetricRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListJobMetricResponse
func (client *Client) ListJobMetricWithOptions(request *ListJobMetricRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListJobMetricResponse, _err error) {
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

	if !dara.IsNil(request.StartTime) {
		query["startTime"] = request.StartTime
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Group) {
		body["group"] = request.Group
	}

	if !dara.IsNil(request.Metric) {
		body["metric"] = request.Metric
	}

	if !dara.IsNil(request.Period) {
		body["period"] = request.Period
	}

	if !dara.IsNil(request.Project) {
		body["project"] = request.Project
	}

	if !dara.IsNil(request.Quota) {
		body["quota"] = request.Quota
	}

	if !dara.IsNil(request.Type) {
		body["type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListJobMetric"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/jobs/metric"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListJobMetricResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the performance metrics of completed jobs.
//
// @param request - ListJobMetricRequest
//
// @return ListJobMetricResponse
func (client *Client) ListJobMetric(request *ListJobMetricRequest) (_result *ListJobMetricResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListJobMetricResponse{}
	_body, _err := client.ListJobMetricWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves job snapshot data at a specific point in time.
//
// @param request - ListJobSnapshotInfosRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListJobSnapshotInfosResponse
func (client *Client) ListJobSnapshotInfosWithOptions(request *ListJobSnapshotInfosRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListJobSnapshotInfosResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AscOrder) {
		query["ascOrder"] = request.AscOrder
	}

	if !dara.IsNil(request.OrderColumn) {
		query["orderColumn"] = request.OrderColumn
	}

	if !dara.IsNil(request.PageNumber) {
		query["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ExtNodeIdList) {
		body["extNodeIdList"] = request.ExtNodeIdList
	}

	if !dara.IsNil(request.From) {
		body["from"] = request.From
	}

	if !dara.IsNil(request.InstanceIdList) {
		body["instanceIdList"] = request.InstanceIdList
	}

	if !dara.IsNil(request.JobOwnerList) {
		body["jobOwnerList"] = request.JobOwnerList
	}

	if !dara.IsNil(request.PriorityList) {
		body["priorityList"] = request.PriorityList
	}

	if !dara.IsNil(request.ProjectList) {
		body["projectList"] = request.ProjectList
	}

	if !dara.IsNil(request.QuotaNickname) {
		body["quotaNickname"] = request.QuotaNickname
	}

	if !dara.IsNil(request.SignatureList) {
		body["signatureList"] = request.SignatureList
	}

	if !dara.IsNil(request.SortByList) {
		body["sortByList"] = request.SortByList
	}

	if !dara.IsNil(request.SortOrderList) {
		body["sortOrderList"] = request.SortOrderList
	}

	if !dara.IsNil(request.StatusList) {
		body["statusList"] = request.StatusList
	}

	if !dara.IsNil(request.To) {
		body["to"] = request.To
	}

	if !dara.IsNil(request.TypeList) {
		body["typeList"] = request.TypeList
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListJobSnapshotInfos"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/jobs/snapshot"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListJobSnapshotInfosResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves job snapshot data at a specific point in time.
//
// @param request - ListJobSnapshotInfosRequest
//
// @return ListJobSnapshotInfosResponse
func (client *Client) ListJobSnapshotInfos(request *ListJobSnapshotInfosRequest) (_result *ListJobSnapshotInfosResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListJobSnapshotInfosResponse{}
	_body, _err := client.ListJobSnapshotInfosWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists the Livy servers of the current caller. Supports filtering by status, project, compute quota, image type, and configuration.
//
// @param request - ListLivyServerRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListLivyServerResponse
func (client *Client) ListLivyServerWithOptions(request *ListLivyServerRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListLivyServerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ImageType) {
		query["imageType"] = request.ImageType
	}

	if !dara.IsNil(request.LivyConfig) {
		query["livyConfig"] = request.LivyConfig
	}

	if !dara.IsNil(request.ProjectName) {
		query["projectName"] = request.ProjectName
	}

	if !dara.IsNil(request.QuotaNickName) {
		query["quotaNickName"] = request.QuotaNickName
	}

	if !dara.IsNil(request.Status) {
		query["status"] = request.Status
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListLivyServer"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/livyserver"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListLivyServerResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists the Livy servers of the current caller. Supports filtering by status, project, compute quota, image type, and configuration.
//
// @param request - ListLivyServerRequest
//
// @return ListLivyServerResponse
func (client *Client) ListLivyServer(request *ListLivyServerRequest) (_result *ListLivyServerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListLivyServerResponse{}
	_body, _err := client.ListLivyServerWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a paging query on the jobs that use a specified materialized view, and the compute resources consumed and saved by using the view.
//
// @param request - ListMaterializedViewJobInfoRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListMaterializedViewJobInfoResponse
func (client *Client) ListMaterializedViewJobInfoWithOptions(projectName *string, name *string, request *ListMaterializedViewJobInfoRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListMaterializedViewJobInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.From) {
		query["from"] = request.From
	}

	if !dara.IsNil(request.PageNumber) {
		query["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListMaterializedViewJobInfo"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/materializedViews/" + dara.PercentEncode(dara.StringValue(name)) + "/jobs"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListMaterializedViewJobInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paging query on the jobs that use a specified materialized view, and the compute resources consumed and saved by using the view.
//
// @param request - ListMaterializedViewJobInfoRequest
//
// @return ListMaterializedViewJobInfoResponse
func (client *Client) ListMaterializedViewJobInfo(projectName *string, name *string, request *ListMaterializedViewJobInfoRequest) (_result *ListMaterializedViewJobInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListMaterializedViewJobInfoResponse{}
	_body, _err := client.ListMaterializedViewJobInfoWithOptions(projectName, name, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a paged query to retrieve materialized views, creation statuses, and benefit statistics in a specified project. You can filter the results by name prefix, owner, or status during paging.
//
// @param request - ListMaterializedViewsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListMaterializedViewsResponse
func (client *Client) ListMaterializedViewsWithOptions(projectName *string, request *ListMaterializedViewsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListMaterializedViewsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.From) {
		query["from"] = request.From
	}

	if !dara.IsNil(request.Id) {
		query["id"] = request.Id
	}

	if !dara.IsNil(request.MvFilter) {
		query["mvFilter"] = request.MvFilter
	}

	if !dara.IsNil(request.Order) {
		query["order"] = request.Order
	}

	if !dara.IsNil(request.Owner) {
		query["owner"] = request.Owner
	}

	if !dara.IsNil(request.PageNumber) {
		query["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SortField) {
		query["sortField"] = request.SortField
	}

	if !dara.IsNil(request.Status) {
		query["status"] = request.Status
	}

	if !dara.IsNil(request.To) {
		query["to"] = request.To
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListMaterializedViews"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/materializedViews"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListMaterializedViewsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paged query to retrieve materialized views, creation statuses, and benefit statistics in a specified project. You can filter the results by name prefix, owner, or status during paging.
//
// @param request - ListMaterializedViewsRequest
//
// @return ListMaterializedViewsResponse
func (client *Client) ListMaterializedViews(projectName *string, request *ListMaterializedViewsRequest) (_result *ListMaterializedViewsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListMaterializedViewsResponse{}
	_body, _err := client.ListMaterializedViewsWithOptions(projectName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists the configuration items for a specified data source type.
//
// Description:
//
// Before calling this API operation, make sure that you fully understand the <props="china">[billing methods and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/computing-pricing-1)<props="intl">[billing methods and pricing](https://www.alibabacloud.com/help/maxcompute/product-overview/computing-pricing-1) of MaxCompute elastic reserved CUs.
//
// @param request - ListMmsDataSourceConfigItemsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListMmsDataSourceConfigItemsResponse
func (client *Client) ListMmsDataSourceConfigItemsWithOptions(request *ListMmsDataSourceConfigItemsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListMmsDataSourceConfigItemsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Lang) {
		query["lang"] = request.Lang
	}

	if !dara.IsNil(request.SourceType) {
		query["sourceType"] = request.SourceType
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListMmsDataSourceConfigItems"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/mms/configItems"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListMmsDataSourceConfigItemsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists the configuration items for a specified data source type.
//
// Description:
//
// Before calling this API operation, make sure that you fully understand the <props="china">[billing methods and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/computing-pricing-1)<props="intl">[billing methods and pricing](https://www.alibabacloud.com/help/maxcompute/product-overview/computing-pricing-1) of MaxCompute elastic reserved CUs.
//
// @param request - ListMmsDataSourceConfigItemsRequest
//
// @return ListMmsDataSourceConfigItemsResponse
func (client *Client) ListMmsDataSourceConfigItems(request *ListMmsDataSourceConfigItemsRequest) (_result *ListMmsDataSourceConfigItemsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListMmsDataSourceConfigItemsResponse{}
	_body, _err := client.ListMmsDataSourceConfigItemsWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists MMA data sources.
//
// @param request - ListMmsDataSourcesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListMmsDataSourcesResponse
func (client *Client) ListMmsDataSourcesWithOptions(request *ListMmsDataSourcesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListMmsDataSourcesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Name) {
		query["name"] = request.Name
	}

	if !dara.IsNil(request.PageNum) {
		query["pageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.Type) {
		query["type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListMmsDataSources"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/mms/datasources"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListMmsDataSourcesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists MMA data sources.
//
// @param request - ListMmsDataSourcesRequest
//
// @return ListMmsDataSourcesResponse
func (client *Client) ListMmsDataSources(request *ListMmsDataSourcesRequest) (_result *ListMmsDataSourcesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListMmsDataSourcesResponse{}
	_body, _err := client.ListMmsDataSourcesWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists the databases in an MMA data source.
//
// @param tmpReq - ListMmsDbsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListMmsDbsResponse
func (client *Client) ListMmsDbsWithOptions(sourceId *string, tmpReq *ListMmsDbsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListMmsDbsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListMmsDbsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Sorter) {
		request.SorterShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Sorter, dara.String("sorter"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.Name) {
		query["name"] = request.Name
	}

	if !dara.IsNil(request.PageNum) {
		query["pageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SorterShrink) {
		query["sorter"] = request.SorterShrink
	}

	if !dara.IsNil(request.Status) {
		query["status"] = request.Status
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListMmsDbs"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/mms/datasources/" + dara.PercentEncode(dara.StringValue(sourceId)) + "/dbs"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListMmsDbsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists the databases in an MMA data source.
//
// @param request - ListMmsDbsRequest
//
// @return ListMmsDbsResponse
func (client *Client) ListMmsDbs(sourceId *string, request *ListMmsDbsRequest) (_result *ListMmsDbsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListMmsDbsResponse{}
	_body, _err := client.ListMmsDbsWithOptions(sourceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of migration jobs.
//
// @param request - ListMmsJobsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListMmsJobsResponse
func (client *Client) ListMmsJobsWithOptions(sourceId *string, request *ListMmsJobsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListMmsJobsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DstDbName) {
		query["dstDbName"] = request.DstDbName
	}

	if !dara.IsNil(request.DstTableName) {
		query["dstTableName"] = request.DstTableName
	}

	if !dara.IsNil(request.Name) {
		query["name"] = request.Name
	}

	if !dara.IsNil(request.PageNum) {
		query["pageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SrcDbName) {
		query["srcDbName"] = request.SrcDbName
	}

	if !dara.IsNil(request.SrcTableName) {
		query["srcTableName"] = request.SrcTableName
	}

	if !dara.IsNil(request.Status) {
		query["status"] = request.Status
	}

	if !dara.IsNil(request.Stopped) {
		query["stopped"] = request.Stopped
	}

	if !dara.IsNil(request.TimerId) {
		query["timerId"] = request.TimerId
	}

	if !dara.IsNil(request.Sorter) {
		query["sorter"] = request.Sorter
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListMmsJobs"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/mms/datasources/" + dara.PercentEncode(dara.StringValue(sourceId)) + "/jobs"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListMmsJobsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of migration jobs.
//
// @param request - ListMmsJobsRequest
//
// @return ListMmsJobsResponse
func (client *Client) ListMmsJobs(sourceId *string, request *ListMmsJobsRequest) (_result *ListMmsJobsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListMmsJobsResponse{}
	_body, _err := client.ListMmsJobsWithOptions(sourceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists the partitions in an MMA data source.
//
// @param tmpReq - ListMmsPartitionsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListMmsPartitionsResponse
func (client *Client) ListMmsPartitionsWithOptions(sourceId *string, tmpReq *ListMmsPartitionsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListMmsPartitionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListMmsPartitionsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Status) {
		request.StatusShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Status, dara.String("status"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.DbId) {
		query["dbId"] = request.DbId
	}

	if !dara.IsNil(request.DbName) {
		query["dbName"] = request.DbName
	}

	if !dara.IsNil(request.LastDdlTimeEnd) {
		query["lastDdlTimeEnd"] = request.LastDdlTimeEnd
	}

	if !dara.IsNil(request.LastDdlTimeStart) {
		query["lastDdlTimeStart"] = request.LastDdlTimeStart
	}

	if !dara.IsNil(request.PageNum) {
		query["pageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.StatusShrink) {
		query["status"] = request.StatusShrink
	}

	if !dara.IsNil(request.TableId) {
		query["tableId"] = request.TableId
	}

	if !dara.IsNil(request.TableName) {
		query["tableName"] = request.TableName
	}

	if !dara.IsNil(request.Updated) {
		query["updated"] = request.Updated
	}

	if !dara.IsNil(request.Value) {
		query["value"] = request.Value
	}

	if !dara.IsNil(request.Sorter) {
		query["sorter"] = request.Sorter
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListMmsPartitions"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/mms/datasources/" + dara.PercentEncode(dara.StringValue(sourceId)) + "/partitions"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListMmsPartitionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists the partitions in an MMA data source.
//
// @param request - ListMmsPartitionsRequest
//
// @return ListMmsPartitionsResponse
func (client *Client) ListMmsPartitions(sourceId *string, request *ListMmsPartitionsRequest) (_result *ListMmsPartitionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListMmsPartitionsResponse{}
	_body, _err := client.ListMmsPartitionsWithOptions(sourceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists the tables in a MaxCompute Migration Assist (MMA) data source.
//
// @param tmpReq - ListMmsTablesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListMmsTablesResponse
func (client *Client) ListMmsTablesWithOptions(sourceId *string, tmpReq *ListMmsTablesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListMmsTablesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListMmsTablesShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Status) {
		request.StatusShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Status, dara.String("status"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.DbId) {
		query["dbId"] = request.DbId
	}

	if !dara.IsNil(request.DbName) {
		query["dbName"] = request.DbName
	}

	if !dara.IsNil(request.DstName) {
		query["dstName"] = request.DstName
	}

	if !dara.IsNil(request.DstProjectName) {
		query["dstProjectName"] = request.DstProjectName
	}

	if !dara.IsNil(request.DstSchemaName) {
		query["dstSchemaName"] = request.DstSchemaName
	}

	if !dara.IsNil(request.HasPartitions) {
		query["hasPartitions"] = request.HasPartitions
	}

	if !dara.IsNil(request.LastDdlTimeEnd) {
		query["lastDdlTimeEnd"] = request.LastDdlTimeEnd
	}

	if !dara.IsNil(request.LastDdlTimeStart) {
		query["lastDdlTimeStart"] = request.LastDdlTimeStart
	}

	if !dara.IsNil(request.Name) {
		query["name"] = request.Name
	}

	if !dara.IsNil(request.OnlyName) {
		query["onlyName"] = request.OnlyName
	}

	if !dara.IsNil(request.PageNum) {
		query["pageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.StatusShrink) {
		query["status"] = request.StatusShrink
	}

	if !dara.IsNil(request.Type) {
		query["type"] = request.Type
	}

	if !dara.IsNil(request.Sorter) {
		query["sorter"] = request.Sorter
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListMmsTables"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/mms/datasources/" + dara.PercentEncode(dara.StringValue(sourceId)) + "/tables"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListMmsTablesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists the tables in a MaxCompute Migration Assist (MMA) data source.
//
// @param request - ListMmsTablesRequest
//
// @return ListMmsTablesResponse
func (client *Client) ListMmsTables(sourceId *string, request *ListMmsTablesRequest) (_result *ListMmsTablesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListMmsTablesResponse{}
	_body, _err := client.ListMmsTablesWithOptions(sourceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists the execution logs for a single migration task.
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListMmsTaskLogsResponse
func (client *Client) ListMmsTaskLogsWithOptions(sourceId *string, taskId *string, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListMmsTaskLogsResponse, _err error) {
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListMmsTaskLogs"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/mms/datasources/" + dara.PercentEncode(dara.StringValue(sourceId)) + "/tasks/" + dara.PercentEncode(dara.StringValue(taskId)) + "/logs"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListMmsTaskLogsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists the execution logs for a single migration task.
//
// @return ListMmsTaskLogsResponse
func (client *Client) ListMmsTaskLogs(sourceId *string, taskId *string) (_result *ListMmsTaskLogsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListMmsTaskLogsResponse{}
	_body, _err := client.ListMmsTaskLogsWithOptions(sourceId, taskId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a list of migration tasks.
//
// @param request - ListMmsTasksRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListMmsTasksResponse
func (client *Client) ListMmsTasksWithOptions(sourceId *string, request *ListMmsTasksRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListMmsTasksResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DstDbName) {
		query["dstDbName"] = request.DstDbName
	}

	if !dara.IsNil(request.DstTableName) {
		query["dstTableName"] = request.DstTableName
	}

	if !dara.IsNil(request.JobId) {
		query["jobId"] = request.JobId
	}

	if !dara.IsNil(request.JobName) {
		query["jobName"] = request.JobName
	}

	if !dara.IsNil(request.PageNum) {
		query["pageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Partition) {
		query["partition"] = request.Partition
	}

	if !dara.IsNil(request.SrcDbName) {
		query["srcDbName"] = request.SrcDbName
	}

	if !dara.IsNil(request.SrcTableName) {
		query["srcTableName"] = request.SrcTableName
	}

	if !dara.IsNil(request.Status) {
		query["status"] = request.Status
	}

	if !dara.IsNil(request.Sorter) {
		query["sorter"] = request.Sorter
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListMmsTasks"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/mms/datasources/" + dara.PercentEncode(dara.StringValue(sourceId)) + "/tasks"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListMmsTasksResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of migration tasks.
//
// @param request - ListMmsTasksRequest
//
// @return ListMmsTasksResponse
func (client *Client) ListMmsTasks(sourceId *string, request *ListMmsTasksRequest) (_result *ListMmsTasksResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListMmsTasksResponse{}
	_body, _err := client.ListMmsTasksWithOptions(sourceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// # ListMmsTimerLogs
//
// Description:
//
// Before calling this operation, ensure that you fully understand the <props="china">[billing methods and pricing](https://www.alibabacloud.com/help/zh/maxcompute/product-overview/data-transfer-fees-hourly-billing)<props="intl">[billing methods and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/data-transfer-fees-hourly-billing) of exclusive resource groups and elastic reserved compute resources for data transfer.
//
// @param request - ListMmsTimerLogsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListMmsTimerLogsResponse
func (client *Client) ListMmsTimerLogsWithOptions(sourceId *string, timerId *string, request *ListMmsTimerLogsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListMmsTimerLogsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.PageNum) {
		query["pageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListMmsTimerLogs"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/mms/datasources/" + dara.PercentEncode(dara.StringValue(sourceId)) + "/timers/" + dara.PercentEncode(dara.StringValue(timerId)) + "/logs"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListMmsTimerLogsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// # ListMmsTimerLogs
//
// Description:
//
// Before calling this operation, ensure that you fully understand the <props="china">[billing methods and pricing](https://www.alibabacloud.com/help/zh/maxcompute/product-overview/data-transfer-fees-hourly-billing)<props="intl">[billing methods and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/data-transfer-fees-hourly-billing) of exclusive resource groups and elastic reserved compute resources for data transfer.
//
// @param request - ListMmsTimerLogsRequest
//
// @return ListMmsTimerLogsResponse
func (client *Client) ListMmsTimerLogs(sourceId *string, timerId *string, request *ListMmsTimerLogsRequest) (_result *ListMmsTimerLogsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListMmsTimerLogsResponse{}
	_body, _err := client.ListMmsTimerLogsWithOptions(sourceId, timerId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// # ListMmsTimers
//
// Description:
//
// Before you call this operation, make sure that you fully understand the <props="china">[billing methods and pricing](https://www.alibabacloud.com/help/zh/maxcompute/product-overview/data-transfer-fees-hourly-billing)<props="intl">[billing methods and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/data-transfer-fees-hourly-billing) of exclusive resource groups and elastic reserved compute resources for the data transmission service.
//
// @param request - ListMmsTimersRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListMmsTimersResponse
func (client *Client) ListMmsTimersWithOptions(sourceId *string, request *ListMmsTimersRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListMmsTimersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Name) {
		query["name"] = request.Name
	}

	if !dara.IsNil(request.PageNum) {
		query["pageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SrcDbName) {
		query["srcDbName"] = request.SrcDbName
	}

	if !dara.IsNil(request.SrcTableName) {
		query["srcTableName"] = request.SrcTableName
	}

	if !dara.IsNil(request.Stopped) {
		query["stopped"] = request.Stopped
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListMmsTimers"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/mms/datasources/" + dara.PercentEncode(dara.StringValue(sourceId)) + "/timers"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListMmsTimersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// # ListMmsTimers
//
// Description:
//
// Before you call this operation, make sure that you fully understand the <props="china">[billing methods and pricing](https://www.alibabacloud.com/help/zh/maxcompute/product-overview/data-transfer-fees-hourly-billing)<props="intl">[billing methods and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/data-transfer-fees-hourly-billing) of exclusive resource groups and elastic reserved compute resources for the data transmission service.
//
// @param request - ListMmsTimersRequest
//
// @return ListMmsTimersResponse
func (client *Client) ListMmsTimers(sourceId *string, request *ListMmsTimersRequest) (_result *ListMmsTimersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListMmsTimersResponse{}
	_body, _err := client.ListMmsTimersWithOptions(sourceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the job instances in a specified project that may benefit from the materialized view recommendation by using paging.
//
// @param request - ListMvRecommendationJobInfoRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListMvRecommendationJobInfoResponse
func (client *Client) ListMvRecommendationJobInfoWithOptions(projectName *string, id *string, request *ListMvRecommendationJobInfoRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListMvRecommendationJobInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.From) {
		query["from"] = request.From
	}

	if !dara.IsNil(request.PageNumber) {
		query["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListMvRecommendationJobInfo"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/mvRecommendations/" + dara.PercentEncode(dara.StringValue(id)) + "/jobs"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListMvRecommendationJobInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the job instances in a specified project that may benefit from the materialized view recommendation by using paging.
//
// @param request - ListMvRecommendationJobInfoRequest
//
// @return ListMvRecommendationJobInfoResponse
func (client *Client) ListMvRecommendationJobInfo(projectName *string, id *string, request *ListMvRecommendationJobInfoRequest) (_result *ListMvRecommendationJobInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListMvRecommendationJobInfoResponse{}
	_body, _err := client.ListMvRecommendationJobInfoWithOptions(projectName, id, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the materialized view recommendations for the current tenant by using paging. You can filter the results by analysis date and query operation type.
//
// @param request - ListMvRecommendationsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListMvRecommendationsResponse
func (client *Client) ListMvRecommendationsWithOptions(request *ListMvRecommendationsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListMvRecommendationsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.From) {
		query["from"] = request.From
	}

	if !dara.IsNil(request.Order) {
		query["order"] = request.Order
	}

	if !dara.IsNil(request.PageNumber) {
		query["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SortField) {
		query["sortField"] = request.SortField
	}

	if !dara.IsNil(request.To) {
		query["to"] = request.To
	}

	if !dara.IsNil(request.Type) {
		query["type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListMvRecommendations"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/mvRecommendations/projects"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListMvRecommendationsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the materialized view recommendations for the current tenant by using paging. You can filter the results by analysis date and query operation type.
//
// @param request - ListMvRecommendationsRequest
//
// @return ListMvRecommendationsResponse
func (client *Client) ListMvRecommendations(request *ListMvRecommendationsRequest) (_result *ListMvRecommendationsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListMvRecommendationsResponse{}
	_body, _err := client.ListMvRecommendationsWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a paged query on the materialized view recommendations associated with a specified project. You can filter the paging results by analysis date and query operation type.
//
// @param request - ListMvRecommendationsByProjectRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListMvRecommendationsByProjectResponse
func (client *Client) ListMvRecommendationsByProjectWithOptions(projectName *string, request *ListMvRecommendationsByProjectRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListMvRecommendationsByProjectResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.From) {
		query["from"] = request.From
	}

	if !dara.IsNil(request.Order) {
		query["order"] = request.Order
	}

	if !dara.IsNil(request.PageNumber) {
		query["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SortField) {
		query["sortField"] = request.SortField
	}

	if !dara.IsNil(request.To) {
		query["to"] = request.To
	}

	if !dara.IsNil(request.Type) {
		query["type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListMvRecommendationsByProject"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/mvRecommendations/projects/" + dara.PercentEncode(dara.StringValue(projectName))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListMvRecommendationsByProjectResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paged query on the materialized view recommendations associated with a specified project. You can filter the paging results by analysis date and query operation type.
//
// @param request - ListMvRecommendationsByProjectRequest
//
// @return ListMvRecommendationsByProjectResponse
func (client *Client) ListMvRecommendationsByProject(projectName *string, request *ListMvRecommendationsByProjectRequest) (_result *ListMvRecommendationsByProjectResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListMvRecommendationsByProjectResponse{}
	_body, _err := client.ListMvRecommendationsByProjectWithOptions(projectName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the watchlist of the current caller. You can filter the results by resource type. If no watched resources match the filter conditions, an empty list is returned.
//
// @param tmpReq - ListMyFocusResourceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListMyFocusResourceResponse
func (client *Client) ListMyFocusResourceWithOptions(tmpReq *ListMyFocusResourceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListMyFocusResourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListMyFocusResourceShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ResTypes) {
		request.ResTypesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ResTypes, dara.String("resTypes"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.ResTypesShrink) {
		query["resTypes"] = request.ResTypesShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListMyFocusResource"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/myFocusResource"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListMyFocusResourceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the watchlist of the current caller. You can filter the results by resource type. If no watched resources match the filter conditions, an empty list is returned.
//
// @param request - ListMyFocusResourceRequest
//
// @return ListMyFocusResourceResponse
func (client *Client) ListMyFocusResource(request *ListMyFocusResourceRequest) (_result *ListMyFocusResourceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListMyFocusResourceResponse{}
	_body, _err := client.ListMyFocusResourceWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the network connectivity of the current tenant in a specified region and returns the connectivity name, type, status, and associated VPC. To retrieve the connectivity configuration, invoke GetNetworkLink.
//
// @param request - ListNetworkLinksRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListNetworkLinksResponse
func (client *Client) ListNetworkLinksWithOptions(request *ListNetworkLinksRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListNetworkLinksResponse, _err error) {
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
		Action:      dara.String("ListNetworkLinks"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/tenants/networklinks"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListNetworkLinksResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the network connectivity of the current tenant in a specified region and returns the connectivity name, type, status, and associated VPC. To retrieve the connectivity configuration, invoke GetNetworkLink.
//
// @param request - ListNetworkLinksRequest
//
// @return ListNetworkLinksResponse
func (client *Client) ListNetworkLinks(request *ListNetworkLinksRequest) (_result *ListNetworkLinksResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListNetworkLinksResponse{}
	_body, _err := client.ListNetworkLinksWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the accessible internet addresses configured for a specified MaxCompute project.
//
// @param request - ListOutboundInternetAddressRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListOutboundInternetAddressResponse
func (client *Client) ListOutboundInternetAddressWithOptions(projectName *string, request *ListOutboundInternetAddressRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListOutboundInternetAddressResponse, _err error) {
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
		Action:      dara.String("ListOutboundInternetAddress"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/outboundInternetAddress"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListOutboundInternetAddressResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the accessible internet addresses configured for a specified MaxCompute project.
//
// @param request - ListOutboundInternetAddressRequest
//
// @return ListOutboundInternetAddressResponse
func (client *Client) ListOutboundInternetAddress(projectName *string, request *ListOutboundInternetAddressRequest) (_result *ListOutboundInternetAddressResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListOutboundInternetAddressResponse{}
	_body, _err := client.ListOutboundInternetAddressWithOptions(projectName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the list of packages in a MaxCompute project.
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListPackagesResponse
func (client *Client) ListPackagesWithOptions(projectName *string, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListPackagesResponse, _err error) {
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListPackages"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/packages"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListPackagesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the list of packages in a MaxCompute project.
//
// @return ListPackagesResponse
func (client *Client) ListPackages(projectName *string) (_result *ListPackagesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListPackagesResponse{}
	_body, _err := client.ListPackagesWithOptions(projectName, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查看周期性任务作业列表
//
// @param request - ListPeriodicTaskJobsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListPeriodicTaskJobsResponse
func (client *Client) ListPeriodicTaskJobsWithOptions(project *string, name *string, request *ListPeriodicTaskJobsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListPeriodicTaskJobsResponse, _err error) {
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

	if !dara.IsNil(request.Marker) {
		query["marker"] = request.Marker
	}

	if !dara.IsNil(request.MaxItem) {
		query["maxItem"] = request.MaxItem
	}

	if !dara.IsNil(request.Order) {
		query["order"] = request.Order
	}

	if !dara.IsNil(request.Schema) {
		query["schema"] = request.Schema
	}

	if !dara.IsNil(request.SortField) {
		query["sortField"] = request.SortField
	}

	if !dara.IsNil(request.StartTime) {
		query["startTime"] = request.StartTime
	}

	if !dara.IsNil(request.Status) {
		query["status"] = request.Status
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListPeriodicTaskJobs"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(project)) + "/periodicTasks/" + dara.PercentEncode(dara.StringValue(name)) + "/jobs"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListPeriodicTaskJobsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查看周期性任务作业列表
//
// @param request - ListPeriodicTaskJobsRequest
//
// @return ListPeriodicTaskJobsResponse
func (client *Client) ListPeriodicTaskJobs(project *string, name *string, request *ListPeriodicTaskJobsRequest) (_result *ListPeriodicTaskJobsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListPeriodicTaskJobsResponse{}
	_body, _err := client.ListPeriodicTaskJobsWithOptions(project, name, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查看周期性任务列表
//
// @param request - ListPeriodicTasksRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListPeriodicTasksResponse
func (client *Client) ListPeriodicTasksWithOptions(project *string, request *ListPeriodicTasksRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListPeriodicTasksResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Marker) {
		query["marker"] = request.Marker
	}

	if !dara.IsNil(request.MaxItem) {
		query["maxItem"] = request.MaxItem
	}

	if !dara.IsNil(request.Order) {
		query["order"] = request.Order
	}

	if !dara.IsNil(request.Schema) {
		query["schema"] = request.Schema
	}

	if !dara.IsNil(request.SortField) {
		query["sortField"] = request.SortField
	}

	if !dara.IsNil(request.Status) {
		query["status"] = request.Status
	}

	if !dara.IsNil(request.TaskNamePrefix) {
		query["taskNamePrefix"] = request.TaskNamePrefix
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListPeriodicTasks"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(project)) + "/periodicTasks"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListPeriodicTasksResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查看周期性任务列表
//
// @param request - ListPeriodicTasksRequest
//
// @return ListPeriodicTasksResponse
func (client *Client) ListPeriodicTasks(project *string, request *ListPeriodicTasksRequest) (_result *ListPeriodicTasksResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListPeriodicTasksResponse{}
	_body, _err := client.ListPeriodicTasksWithOptions(project, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists the disaster recovery transition progress of disaster recovery projects.
//
// @param request - ListProjectDrProgressRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListProjectDrProgressResponse
func (client *Client) ListProjectDrProgressWithOptions(request *ListProjectDrProgressRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListProjectDrProgressResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.PageNumber) {
		query["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ProjectName) {
		query["projectName"] = request.ProjectName
	}

	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListProjectDrProgress"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/disasterRecoveriesProgress"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListProjectDrProgressResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists the disaster recovery transition progress of disaster recovery projects.
//
// @param request - ListProjectDrProgressRequest
//
// @return ListProjectDrProgressResponse
func (client *Client) ListProjectDrProgress(request *ListProjectDrProgressRequest) (_result *ListProjectDrProgressResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListProjectDrProgressResponse{}
	_body, _err := client.ListProjectDrProgressWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a paged query for materialized view recommendations in a specified project. You can further filter the paging results by the source tables involved in the recommended queries.
//
// @param request - ListProjectMvRecommendationsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListProjectMvRecommendationsResponse
func (client *Client) ListProjectMvRecommendationsWithOptions(projectName *string, request *ListProjectMvRecommendationsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListProjectMvRecommendationsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.From) {
		query["from"] = request.From
	}

	if !dara.IsNil(request.Order) {
		query["order"] = request.Order
	}

	if !dara.IsNil(request.PageNumber) {
		query["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SortField) {
		query["sortField"] = request.SortField
	}

	if !dara.IsNil(request.TableName) {
		query["tableName"] = request.TableName
	}

	if !dara.IsNil(request.To) {
		query["to"] = request.To
	}

	if !dara.IsNil(request.Type) {
		query["type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListProjectMvRecommendations"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/mvRecommendations"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListProjectMvRecommendationsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paged query for materialized view recommendations in a specified project. You can further filter the paging results by the source tables involved in the recommended queries.
//
// @param request - ListProjectMvRecommendationsRequest
//
// @return ListProjectMvRecommendationsResponse
func (client *Client) ListProjectMvRecommendations(projectName *string, request *ListProjectMvRecommendationsRequest) (_result *ListProjectMvRecommendationsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListProjectMvRecommendationsResponse{}
	_body, _err := client.ListProjectMvRecommendationsWithOptions(projectName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the list of users in a project.
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListProjectUsersResponse
func (client *Client) ListProjectUsersWithOptions(projectName *string, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListProjectUsersResponse, _err error) {
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListProjectUsers"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/users"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListProjectUsersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the list of users in a project.
//
// @return ListProjectUsersResponse
func (client *Client) ListProjectUsers(projectName *string) (_result *ListProjectUsersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListProjectUsersResponse{}
	_body, _err := client.ListProjectUsersWithOptions(projectName, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a list of MaxCompute projects.
//
// @param request - ListProjectsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListProjectsResponse
func (client *Client) ListProjectsWithOptions(request *ListProjectsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListProjectsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ListSystemCatalog) {
		query["listSystemCatalog"] = request.ListSystemCatalog
	}

	if !dara.IsNil(request.Marker) {
		query["marker"] = request.Marker
	}

	if !dara.IsNil(request.MaxItem) {
		query["maxItem"] = request.MaxItem
	}

	if !dara.IsNil(request.Prefix) {
		query["prefix"] = request.Prefix
	}

	if !dara.IsNil(request.QuotaName) {
		query["quotaName"] = request.QuotaName
	}

	if !dara.IsNil(request.QuotaNickName) {
		query["quotaNickName"] = request.QuotaNickName
	}

	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.SaleTags) {
		query["saleTags"] = request.SaleTags
	}

	if !dara.IsNil(request.SortBy) {
		query["sortBy"] = request.SortBy
	}

	if !dara.IsNil(request.SortOrder) {
		query["sortOrder"] = request.SortOrder
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	if !dara.IsNil(request.Type) {
		query["type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListProjects"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListProjectsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of MaxCompute projects.
//
// @param request - ListProjectsRequest
//
// @return ListProjectsResponse
func (client *Client) ListProjects(request *ListProjectsRequest) (_result *ListProjectsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListProjectsResponse{}
	_body, _err := client.ListProjectsWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the names of the routing rules configured for a specified sub-quota of the current tenant in the requested region.
//
// @param request - ListQuotaRoutingRulesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListQuotaRoutingRulesResponse
func (client *Client) ListQuotaRoutingRulesWithOptions(request *ListQuotaRoutingRulesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListQuotaRoutingRulesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.PathType) {
		query["pathType"] = request.PathType
	}

	if !dara.IsNil(request.QuotaPath) {
		query["quotaPath"] = request.QuotaPath
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListQuotaRoutingRules"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/quotaRoutingRules"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListQuotaRoutingRulesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the names of the routing rules configured for a specified sub-quota of the current tenant in the requested region.
//
// @param request - ListQuotaRoutingRulesRequest
//
// @return ListQuotaRoutingRulesResponse
func (client *Client) ListQuotaRoutingRules(request *ListQuotaRoutingRulesRequest) (_result *ListQuotaRoutingRulesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListQuotaRoutingRulesResponse{}
	_body, _err := client.ListQuotaRoutingRulesWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a list of quotas.
//
// @param request - ListQuotasRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListQuotasResponse
func (client *Client) ListQuotasWithOptions(request *ListQuotasRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListQuotasResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BillingType) {
		query["billingType"] = request.BillingType
	}

	if !dara.IsNil(request.Marker) {
		query["marker"] = request.Marker
	}

	if !dara.IsNil(request.MaxItem) {
		query["maxItem"] = request.MaxItem
	}

	if !dara.IsNil(request.ProductId) {
		query["productId"] = request.ProductId
	}

	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.SaleTags) {
		query["saleTags"] = request.SaleTags
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListQuotas"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/quotas"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListQuotasResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of quotas.
//
// @param request - ListQuotasRequest
//
// @return ListQuotasResponse
func (client *Client) ListQuotas(request *ListQuotasRequest) (_result *ListQuotasResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListQuotasResponse{}
	_body, _err := client.ListQuotasWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries existing plans under a specified quota and returns the plan names, creation time, and quota configurations. You can use the returned plan names to update plans or configure scheduling.
//
// @param request - ListQuotasPlansRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListQuotasPlansResponse
func (client *Client) ListQuotasPlansWithOptions(nickname *string, request *ListQuotasPlansRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListQuotasPlansResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListQuotasPlans"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/quotas/" + dara.PercentEncode(dara.StringValue(nickname)) + "/plans"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListQuotasPlansResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries existing plans under a specified quota and returns the plan names, creation time, and quota configurations. You can use the returned plan names to update plans or configure scheduling.
//
// @param request - ListQuotasPlansRequest
//
// @return ListQuotasPlansResponse
func (client *Client) ListQuotasPlans(nickname *string, request *ListQuotasPlansRequest) (_result *ListQuotasPlansResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListQuotasPlansResponse{}
	_body, _err := client.ListQuotasPlansWithOptions(nickname, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the MaxCompute resource plans and the instance status of resource plan instances that belong to the current Alibaba Cloud account.
//
// @param request - ListResourcePackageRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListResourcePackageResponse
func (client *Client) ListResourcePackageWithOptions(request *ListResourcePackageRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListResourcePackageResponse, _err error) {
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
		Action:      dara.String("ListResourcePackage"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/resourcePackages/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListResourcePackageResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the MaxCompute resource plans and the instance status of resource plan instances that belong to the current Alibaba Cloud account.
//
// @param request - ListResourcePackageRequest
//
// @return ListResourcePackageResponse
func (client *Client) ListResourcePackage(request *ListResourcePackageRequest) (_result *ListResourcePackageResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListResourcePackageResponse{}
	_body, _err := client.ListResourcePackageWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a list of resources in a MaxCompute project.
//
// @param request - ListResourcesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListResourcesResponse
func (client *Client) ListResourcesWithOptions(projectName *string, request *ListResourcesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListResourcesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Marker) {
		query["marker"] = request.Marker
	}

	if !dara.IsNil(request.MaxItem) {
		query["maxItem"] = request.MaxItem
	}

	if !dara.IsNil(request.Name) {
		query["name"] = request.Name
	}

	if !dara.IsNil(request.SchemaName) {
		query["schemaName"] = request.SchemaName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListResources"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/resources"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListResourcesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of resources in a MaxCompute project.
//
// @param request - ListResourcesRequest
//
// @return ListResourcesResponse
func (client *Client) ListResources(projectName *string, request *ListResourcesRequest) (_result *ListResourcesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListResourcesResponse{}
	_body, _err := client.ListResourcesWithOptions(projectName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the list of project-level roles in a MaxCompute project.
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListRolesResponse
func (client *Client) ListRolesWithOptions(projectName *string, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListRolesResponse, _err error) {
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListRoles"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/roles"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListRolesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the list of project-level roles in a MaxCompute project.
//
// @return ListRolesResponse
func (client *Client) ListRoles(projectName *string) (_result *ListRolesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListRolesResponse{}
	_body, _err := client.ListRolesWithOptions(projectName, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a list of schemas in a project. You can filter the schemas by name prefix and use a pagination cursor to retrieve subsequent results.
//
// @param request - ListSchemasRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListSchemasResponse
func (client *Client) ListSchemasWithOptions(projectName *string, request *ListSchemasRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListSchemasResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Marker) {
		query["marker"] = request.Marker
	}

	if !dara.IsNil(request.MaxItem) {
		query["maxItem"] = request.MaxItem
	}

	if !dara.IsNil(request.Prefix) {
		query["prefix"] = request.Prefix
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListSchemas"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/schemas"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListSchemasResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of schemas in a project. You can filter the schemas by name prefix and use a pagination cursor to retrieve subsequent results.
//
// @param request - ListSchemasRequest
//
// @return ListSchemasResponse
func (client *Client) ListSchemas(projectName *string, request *ListSchemasRequest) (_result *ListSchemasResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListSchemasResponse{}
	_body, _err := client.ListSchemasWithOptions(projectName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查看相似性作业列表
//
// @param request - ListSimilarJobInfosRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListSimilarJobInfosResponse
func (client *Client) ListSimilarJobInfosWithOptions(request *ListSimilarJobInfosRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListSimilarJobInfosResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AscOrder) {
		query["ascOrder"] = request.AscOrder
	}

	if !dara.IsNil(request.From) {
		query["from"] = request.From
	}

	if !dara.IsNil(request.Id) {
		query["id"] = request.Id
	}

	if !dara.IsNil(request.InstanceId) {
		query["instanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.OrderColumn) {
		query["orderColumn"] = request.OrderColumn
	}

	if !dara.IsNil(request.PageNumber) {
		query["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.To) {
		query["to"] = request.To
	}

	if !dara.IsNil(request.Type) {
		query["type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListSimilarJobInfos"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/jobs/similarJobs"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListSimilarJobInfosResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查看相似性作业列表
//
// @param request - ListSimilarJobInfosRequest
//
// @return ListSimilarJobInfosResponse
func (client *Client) ListSimilarJobInfos(request *ListSimilarJobInfosRequest) (_result *ListSimilarJobInfosResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListSimilarJobInfosResponse{}
	_body, _err := client.ListSimilarJobInfosWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the storage details of each partition in a partitioned table within a specified MaxCompute project.
//
// @param tmpReq - ListStoragePartitionsInfoRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListStoragePartitionsInfoResponse
func (client *Client) ListStoragePartitionsInfoWithOptions(project *string, table *string, tmpReq *ListStoragePartitionsInfoRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListStoragePartitionsInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListStoragePartitionsInfoShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Types) {
		request.TypesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Types, dara.String("types"), dara.String("simple"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AscOrder) {
		query["ascOrder"] = request.AscOrder
	}

	if !dara.IsNil(request.Date) {
		query["date"] = request.Date
	}

	if !dara.IsNil(request.OrderColumn) {
		query["orderColumn"] = request.OrderColumn
	}

	if !dara.IsNil(request.PageNumber) {
		query["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.PartitionPrefix) {
		query["partitionPrefix"] = request.PartitionPrefix
	}

	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.Schema) {
		query["schema"] = request.Schema
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	if !dara.IsNil(request.TypesShrink) {
		query["types"] = request.TypesShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListStoragePartitionsInfo"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/observations/analysis/storage/projects/" + dara.PercentEncode(dara.StringValue(project)) + "/tables/" + dara.PercentEncode(dara.StringValue(table)) + "/partitionsInfo"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListStoragePartitionsInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the storage details of each partition in a partitioned table within a specified MaxCompute project.
//
// @param request - ListStoragePartitionsInfoRequest
//
// @return ListStoragePartitionsInfoResponse
func (client *Client) ListStoragePartitionsInfo(project *string, table *string, request *ListStoragePartitionsInfoRequest) (_result *ListStoragePartitionsInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListStoragePartitionsInfoResponse{}
	_body, _err := client.ListStoragePartitionsInfoWithOptions(project, table, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the storage details of a project.
//
// @param request - ListStorageProjectsInfoRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListStorageProjectsInfoResponse
func (client *Client) ListStorageProjectsInfoWithOptions(request *ListStorageProjectsInfoRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListStorageProjectsInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AscOrder) {
		query["ascOrder"] = request.AscOrder
	}

	if !dara.IsNil(request.Date) {
		query["date"] = request.Date
	}

	if !dara.IsNil(request.OrderColumn) {
		query["orderColumn"] = request.OrderColumn
	}

	if !dara.IsNil(request.PageNumber) {
		query["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ProjectPrefix) {
		query["projectPrefix"] = request.ProjectPrefix
	}

	if !dara.IsNil(request.RecentDays) {
		query["recentDays"] = request.RecentDays
	}

	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListStorageProjectsInfo"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/observations/analysis/storage/projectsInfo"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListStorageProjectsInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the storage details of a project.
//
// @param request - ListStorageProjectsInfoRequest
//
// @return ListStorageProjectsInfoResponse
func (client *Client) ListStorageProjectsInfo(request *ListStorageProjectsInfoRequest) (_result *ListStorageProjectsInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListStorageProjectsInfoResponse{}
	_body, _err := client.ListStorageProjectsInfoWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the table storage details within a MaxCompute project and schema for a specified statistical date. Supports filtering by table name and storage type, and returns paginated results. The response includes storage usage, file count, access volume, and the storage change rate compared to historical snapshots.
//
// @param tmpReq - ListStorageTablesInfoRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListStorageTablesInfoResponse
func (client *Client) ListStorageTablesInfoWithOptions(project *string, tmpReq *ListStorageTablesInfoRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListStorageTablesInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListStorageTablesInfoShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Types) {
		request.TypesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Types, dara.String("types"), dara.String("simple"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AscOrder) {
		query["ascOrder"] = request.AscOrder
	}

	if !dara.IsNil(request.Date) {
		query["date"] = request.Date
	}

	if !dara.IsNil(request.OrderColumn) {
		query["orderColumn"] = request.OrderColumn
	}

	if !dara.IsNil(request.PageNumber) {
		query["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RecentDays) {
		query["recentDays"] = request.RecentDays
	}

	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.Schema) {
		query["schema"] = request.Schema
	}

	if !dara.IsNil(request.TablePrefix) {
		query["tablePrefix"] = request.TablePrefix
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	if !dara.IsNil(request.TypesShrink) {
		query["types"] = request.TypesShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListStorageTablesInfo"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/observations/analysis/storage/projects/" + dara.PercentEncode(dara.StringValue(project)) + "/tablesInfo"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListStorageTablesInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the table storage details within a MaxCompute project and schema for a specified statistical date. Supports filtering by table name and storage type, and returns paginated results. The response includes storage usage, file count, access volume, and the storage change rate compared to historical snapshots.
//
// @param request - ListStorageTablesInfoRequest
//
// @return ListStorageTablesInfoResponse
func (client *Client) ListStorageTablesInfo(project *string, request *ListStorageTablesInfoRequest) (_result *ListStorageTablesInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListStorageTablesInfoResponse{}
	_body, _err := client.ListStorageTablesInfoWithOptions(project, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the partitions of a specified table. You can filter results by partition specification and use a pagination cursor to retrieve subsequent results.
//
// @param request - ListTablePartitionsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListTablePartitionsResponse
func (client *Client) ListTablePartitionsWithOptions(projectName *string, tableName *string, request *ListTablePartitionsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListTablePartitionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Marker) {
		query["marker"] = request.Marker
	}

	if !dara.IsNil(request.MaxItem) {
		query["maxItem"] = request.MaxItem
	}

	if !dara.IsNil(request.PartitionSpec) {
		query["partitionSpec"] = request.PartitionSpec
	}

	if !dara.IsNil(request.SchemaName) {
		query["schemaName"] = request.SchemaName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListTablePartitions"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/tables/" + dara.PercentEncode(dara.StringValue(tableName)) + "/partitions"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListTablePartitionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the partitions of a specified table. You can filter results by partition specification and use a pagination cursor to retrieve subsequent results.
//
// @param request - ListTablePartitionsRequest
//
// @return ListTablePartitionsResponse
func (client *Client) ListTablePartitions(projectName *string, tableName *string, request *ListTablePartitionsRequest) (_result *ListTablePartitionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListTablePartitionsResponse{}
	_body, _err := client.ListTablePartitionsWithOptions(projectName, tableName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a list of tables in a MaxCompute project.
//
// @param request - ListTablesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListTablesResponse
func (client *Client) ListTablesWithOptions(projectName *string, request *ListTablesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListTablesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Marker) {
		query["marker"] = request.Marker
	}

	if !dara.IsNil(request.MaxItem) {
		query["maxItem"] = request.MaxItem
	}

	if !dara.IsNil(request.Prefix) {
		query["prefix"] = request.Prefix
	}

	if !dara.IsNil(request.SchemaName) {
		query["schemaName"] = request.SchemaName
	}

	if !dara.IsNil(request.Type) {
		query["type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListTables"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/tables"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListTablesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of tables in a MaxCompute project.
//
// @param request - ListTablesRequest
//
// @return ListTablesResponse
func (client *Client) ListTables(projectName *string, request *ListTablesRequest) (_result *ListTablesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListTablesResponse{}
	_body, _err := client.ListTablesWithOptions(projectName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the tag bindings of MaxCompute resources by region and resource type. You can filter the results by resource ID or tag, and use NextToken to query the next page.
//
// @param tmpReq - ListTagResourcesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListTagResourcesResponse
func (client *Client) ListTagResourcesWithOptions(tmpReq *ListTagResourcesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListTagResourcesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListTagResourcesShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ResourceId) {
		request.ResourceIdShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ResourceId, dara.String("ResourceId"), dara.String("simple"))
	}

	if !dara.IsNil(tmpReq.Tag) {
		request.TagShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Tag, dara.String("Tag"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceIdShrink) {
		query["ResourceId"] = request.ResourceIdShrink
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.TagShrink) {
		query["Tag"] = request.TagShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListTagResources"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/tags"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListTagResourcesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the tag bindings of MaxCompute resources by region and resource type. You can filter the results by resource ID or tag, and use NextToken to query the next page.
//
// @param request - ListTagResourcesRequest
//
// @return ListTagResourcesResponse
func (client *Client) ListTagResources(request *ListTagResourcesRequest) (_result *ListTagResourcesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListTagResourcesResponse{}
	_body, _err := client.ListTagResourcesWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries resources bound to a project, or projects bound to a tenant resource. The server reads association details in parallel and returns the current page of results in a single call.
//
// @param request - ListTenantObjectBindingsByAsyncRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListTenantObjectBindingsByAsyncResponse
func (client *Client) ListTenantObjectBindingsByAsyncWithOptions(request *ListTenantObjectBindingsByAsyncRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListTenantObjectBindingsByAsyncResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Key) {
		query["key"] = request.Key
	}

	if !dara.IsNil(request.Marker) {
		query["marker"] = request.Marker
	}

	if !dara.IsNil(request.MaxItem) {
		query["maxItem"] = request.MaxItem
	}

	if !dara.IsNil(request.Name) {
		query["name"] = request.Name
	}

	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	if !dara.IsNil(request.Type) {
		query["type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListTenantObjectBindingsByAsync"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/tenants/objectBindingsByAsync"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListTenantObjectBindingsByAsyncResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries resources bound to a project, or projects bound to a tenant resource. The server reads association details in parallel and returns the current page of results in a single call.
//
// @param request - ListTenantObjectBindingsByAsyncRequest
//
// @return ListTenantObjectBindingsByAsyncResponse
func (client *Client) ListTenantObjectBindingsByAsync(request *ListTenantObjectBindingsByAsyncRequest) (_result *ListTenantObjectBindingsByAsyncResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListTenantObjectBindingsByAsyncResponse{}
	_body, _err := client.ListTenantObjectBindingsByAsyncWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the users and their granted tenant roles in a specified MaxCompute tenant.
//
// @param request - ListTenantUsersRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListTenantUsersResponse
func (client *Client) ListTenantUsersWithOptions(request *ListTenantUsersRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListTenantUsersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListTenantUsers"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/tenants/users"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListTenantUsersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the users and their granted tenant roles in a specified MaxCompute tenant.
//
// @param request - ListTenantUsersRequest
//
// @return ListTenantUsersResponse
func (client *Client) ListTenantUsers(request *ListTenantUsersRequest) (_result *ListTenantUsersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListTenantUsersResponse{}
	_body, _err := client.ListTenantUsersWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// @param tmpReq - ListTopJobInfoRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListTopJobInfoResponse
func (client *Client) ListTopJobInfoWithOptions(metric *string, tmpReq *ListTopJobInfoRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListTopJobInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListTopJobInfoShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ProjectList) {
		request.ProjectListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ProjectList, dara.String("projectList"), dara.String("simple"))
	}

	if !dara.IsNil(tmpReq.QuotaNicknameList) {
		request.QuotaNicknameListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.QuotaNicknameList, dara.String("quotaNicknameList"), dara.String("simple"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.EndTime) {
		query["endTime"] = request.EndTime
	}

	if !dara.IsNil(request.JobInfoType) {
		query["jobInfoType"] = request.JobInfoType
	}

	if !dara.IsNil(request.ProjectListShrink) {
		query["projectList"] = request.ProjectListShrink
	}

	if !dara.IsNil(request.QuotaNicknameListShrink) {
		query["quotaNicknameList"] = request.QuotaNicknameListShrink
	}

	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.StartTime) {
		query["startTime"] = request.StartTime
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	if !dara.IsNil(request.TopN) {
		query["topN"] = request.TopN
	}

	if !dara.IsNil(request.Type) {
		query["type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListTopJobInfo"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/observations/analysis/job/" + dara.PercentEncode(dara.StringValue(metric)) + "/topN"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListTopJobInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// @param request - ListTopJobInfoRequest
//
// @return ListTopJobInfoResponse
func (client *Client) ListTopJobInfo(metric *string, request *ListTopJobInfoRequest) (_result *ListTopJobInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListTopJobInfoResponse{}
	_body, _err := client.ListTopJobInfoWithOptions(metric, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the MaxCompute user resources of the current account. You can filter the resources by billing method and region ID.
//
// @param request - ListUserResourceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListUserResourceResponse
func (client *Client) ListUserResourceWithOptions(request *ListUserResourceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListUserResourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BillingMethod) {
		query["billingMethod"] = request.BillingMethod
	}

	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListUserResource"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/userResources/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListUserResourceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the MaxCompute user resources of the current account. You can filter the resources by billing method and region ID.
//
// @param request - ListUserResourceRequest
//
// @return ListUserResourceResponse
func (client *Client) ListUserResource(request *ListUserResourceRequest) (_result *ListUserResourceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListUserResourceResponse{}
	_body, _err := client.ListUserResourceWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves all users under a tenant.
//
// @param request - ListUsersRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListUsersResponse
func (client *Client) ListUsersWithOptions(request *ListUsersRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListUsersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.PageNumber) {
		query["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListUsers"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/users"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListUsersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves all users under a tenant.
//
// @param request - ListUsersRequest
//
// @return ListUsersResponse
func (client *Client) ListUsers(request *ListUsersRequest) (_result *ListUsersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListUsersResponse{}
	_body, _err := client.ListUsersWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the list of users bound to a project-level role.
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListUsersByRoleResponse
func (client *Client) ListUsersByRoleWithOptions(projectName *string, roleName *string, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListUsersByRoleResponse, _err error) {
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListUsersByRole"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/roles/" + dara.PercentEncode(dara.StringValue(roleName)) + "/users"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListUsersByRoleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the list of users bound to a project-level role.
//
// @return ListUsersByRoleResponse
func (client *Client) ListUsersByRole(projectName *string, roleName *string) (_result *ListUsersByRoleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListUsersByRoleResponse{}
	_body, _err := client.ListUsersByRoleWithOptions(projectName, roleName, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the members of a project along with their user IDs and names. To filter by user conditions and paginate the results, use PageQueryProjectUserInfo.
//
// @param request - ListUsersInfoByProjectRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListUsersInfoByProjectResponse
func (client *Client) ListUsersInfoByProjectWithOptions(projectName *string, request *ListUsersInfoByProjectRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListUsersInfoByProjectResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Marker) {
		query["marker"] = request.Marker
	}

	if !dara.IsNil(request.MaxItem) {
		query["maxItem"] = request.MaxItem
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListUsersInfoByProject"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/usersInfo"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListUsersInfoByProjectResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the members of a project along with their user IDs and names. To filter by user conditions and paginate the results, use PageQueryProjectUserInfo.
//
// @param request - ListUsersInfoByProjectRequest
//
// @return ListUsersInfoByProjectResponse
func (client *Client) ListUsersInfoByProject(projectName *string, request *ListUsersInfoByProjectRequest) (_result *ListUsersInfoByProjectResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListUsersInfoByProjectResponse{}
	_body, _err := client.ListUsersInfoByProjectWithOptions(projectName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the vSwitch zones supported in a specified region for configuring external server networks. If the region is omitted, the region of the current request is used.
//
// @param request - ListVswZonesByRegionRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListVswZonesByRegionResponse
func (client *Client) ListVswZonesByRegionWithOptions(request *ListVswZonesByRegionRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListVswZonesByRegionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListVswZonesByRegion"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/listVswZonesByRegion"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListVswZonesByRegionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the vSwitch zones supported in a specified region for configuring external server networks. If the region is omitted, the region of the current request is used.
//
// @param request - ListVswZonesByRegionRequest
//
// @return ListVswZonesByRegionResponse
func (client *Client) ListVswZonesByRegion(request *ListVswZonesByRegionRequest) (_result *ListVswZonesByRegionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListVswZonesByRegionResponse{}
	_body, _err := client.ListVswZonesByRegionWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Forwards supported requests to a Livy server in the Running state for the current calling user. Determines the result of the Livy request based on the data.code field in the response.
//
// Description:
//
// Retrieves instances that require cost analysis.
//
// @param request - LivyProxyRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return LivyProxyResponse
func (client *Client) LivyProxyWithOptions(livyServerName *string, request *LivyProxyRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *LivyProxyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Body) {
		body["body"] = request.Body
	}

	if !dara.IsNil(request.Headers) {
		body["headers"] = request.Headers
	}

	if !dara.IsNil(request.Method) {
		body["method"] = request.Method
	}

	if !dara.IsNil(request.Uri) {
		body["uri"] = request.Uri
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("LivyProxy"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/livyserver/" + dara.PercentEncode(dara.StringValue(livyServerName)) + "/livy-proxy"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &LivyProxyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Forwards supported requests to a Livy server in the Running state for the current calling user. Determines the result of the Livy request based on the data.code field in the response.
//
// Description:
//
// Retrieves instances that require cost analysis.
//
// @param request - LivyProxyRequest
//
// @return LivyProxyResponse
func (client *Client) LivyProxy(livyServerName *string, request *LivyProxyRequest) (_result *LivyProxyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &LivyProxyResponse{}
	_body, _err := client.LivyProxyWithOptions(livyServerName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries job rerun prompts. Returns prompt messages and help links when a job falls back from MaxCompute SQL 2.0 to 1.0.
//
// @param tmpReq - MessageInfoRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return MessageInfoResponse
func (client *Client) MessageInfoWithOptions(project *string, instance *string, tmpReq *MessageInfoRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *MessageInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &MessageInfoShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ExtendParams) {
		request.ExtendParamsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ExtendParams, dara.String("extendParams"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Subkeys) {
		request.SubkeysShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Subkeys, dara.String("subkeys"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AccessId) {
		query["accessId"] = request.AccessId
	}

	if !dara.IsNil(request.AccessKey) {
		query["accessKey"] = request.AccessKey
	}

	if !dara.IsNil(request.AuthType) {
		query["authType"] = request.AuthType
	}

	if !dara.IsNil(request.ExtendParamsShrink) {
		query["extendParams"] = request.ExtendParamsShrink
	}

	if !dara.IsNil(request.H) {
		query["h"] = request.H
	}

	if !dara.IsNil(request.InstanceId) {
		query["instanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ProjectName) {
		query["projectName"] = request.ProjectName
	}

	if !dara.IsNil(request.SubkeysShrink) {
		query["subkeys"] = request.SubkeysShrink
	}

	if !dara.IsNil(request.Token) {
		query["token"] = request.Token
	}

	if !dara.IsNil(request.YunKp) {
		query["yunKp"] = request.YunKp
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("MessageInfo"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/inner/logview/project/" + dara.PercentEncode(dara.StringValue(project)) + "/instance/" + dara.PercentEncode(dara.StringValue(instance)) + "/message"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &MessageInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries job rerun prompts. Returns prompt messages and help links when a job falls back from MaxCompute SQL 2.0 to 1.0.
//
// @param request - MessageInfoRequest
//
// @return MessageInfoResponse
func (client *Client) MessageInfo(project *string, instance *string, request *MessageInfoRequest) (_result *MessageInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &MessageInfoResponse{}
	_body, _err := client.MessageInfoWithOptions(project, instance, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Forwards a request with the specified method, path, and parameters to MaxCompute Catalog and returns the catalog response. This operation can be used for semantic models, data scanning, and connections.
//
// @param request - OperateOdpsCatalogRequest
//
// @param headers - OperateOdpsCatalogHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return OperateOdpsCatalogResponse
func (client *Client) OperateOdpsCatalogWithOptions(request *OperateOdpsCatalogRequest, headers *OperateOdpsCatalogHeaders, runtime *dara.RuntimeOptions) (_result *OperateOdpsCatalogResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Body) {
		body["body"] = request.Body
	}

	if !dara.IsNil(request.Headers) {
		body["headers"] = request.Headers
	}

	if !dara.IsNil(request.Method) {
		body["method"] = request.Method
	}

	if !dara.IsNil(request.PathName) {
		body["pathName"] = request.PathName
	}

	if !dara.IsNil(request.SearchParams) {
		body["searchParams"] = request.SearchParams
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.AkProven) {
		realHeaders["AkProven"] = dara.String(dara.ToString(dara.StringValue(headers.AkProven)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("OperateOdpsCatalog"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/odpsCatalogs"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &OperateOdpsCatalogResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Forwards a request with the specified method, path, and parameters to MaxCompute Catalog and returns the catalog response. This operation can be used for semantic models, data scanning, and connections.
//
// @param request - OperateOdpsCatalogRequest
//
// @return OperateOdpsCatalogResponse
func (client *Client) OperateOdpsCatalog(request *OperateOdpsCatalogRequest) (_result *OperateOdpsCatalogResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &OperateOdpsCatalogHeaders{}
	_result = &OperateOdpsCatalogResponse{}
	_body, _err := client.OperateOdpsCatalogWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Filters project members by name or user ID, sorts them by username, and returns a specified page. If both filter conditions are specified, members matching either condition are returned.
//
// @param request - PageQueryProjectUserInfoRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return PageQueryProjectUserInfoResponse
func (client *Client) PageQueryProjectUserInfoWithOptions(projectName *string, request *PageQueryProjectUserInfoRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *PageQueryProjectUserInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.PageNumber) {
		query["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.UserId) {
		query["userId"] = request.UserId
	}

	if !dara.IsNil(request.UserName) {
		query["userName"] = request.UserName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("PageQueryProjectUserInfo"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/userInfo/pageQuery"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &PageQueryProjectUserInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Filters project members by name or user ID, sorts them by username, and returns a specified page. If both filter conditions are specified, members matching either condition are returned.
//
// @param request - PageQueryProjectUserInfoRequest
//
// @return PageQueryProjectUserInfoResponse
func (client *Client) PageQueryProjectUserInfo(projectName *string, request *PageQueryProjectUserInfoRequest) (_result *PageQueryProjectUserInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &PageQueryProjectUserInfoResponse{}
	_body, _err := client.PageQueryProjectUserInfoWithOptions(projectName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries partial data and column information of a specified table to view the table structure and sample results. You can specify the maximum number of rows to return.
//
// @param request - PreviewTableRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return PreviewTableResponse
func (client *Client) PreviewTableWithOptions(projectName *string, tableName *string, request *PreviewTableRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *PreviewTableResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.MaxItem) {
		query["maxItem"] = request.MaxItem
	}

	if !dara.IsNil(request.SchemaName) {
		query["schemaName"] = request.SchemaName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("PreviewTable"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/tables/" + dara.PercentEncode(dara.StringValue(tableName)) + "/rows"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &PreviewTableResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries partial data and column information of a specified table to view the table structure and sample results. You can specify the maximum number of rows to return.
//
// @param request - PreviewTableRequest
//
// @return PreviewTableResponse
func (client *Client) PreviewTable(projectName *string, tableName *string, request *PreviewTableRequest) (_result *PreviewTableResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &PreviewTableResponse{}
	_body, _err := client.PreviewTableWithOptions(projectName, tableName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the data analytics graph. If the operation parameter is not specified, the full graph is returned based on the data source. If the operation parameter is specified, the corresponding incremental graph operation is executed, such as business domain query, node expansion, search, and data source directory.
//
// @param request - QueryDataAnalysisGraphRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryDataAnalysisGraphResponse
func (client *Client) QueryDataAnalysisGraphWithOptions(request *QueryDataAnalysisGraphRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *QueryDataAnalysisGraphResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DatasourceId) {
		body["datasourceId"] = request.DatasourceId
	}

	if !dara.IsNil(request.DatasourceName) {
		body["datasourceName"] = request.DatasourceName
	}

	if !dara.IsNil(request.DatasourceType) {
		body["datasourceType"] = request.DatasourceType
	}

	if !dara.IsNil(request.Direction) {
		body["direction"] = request.Direction
	}

	if !dara.IsNil(request.Domain) {
		body["domain"] = request.Domain
	}

	if !dara.IsNil(request.DomainRootsOnly) {
		body["domainRootsOnly"] = request.DomainRootsOnly
	}

	if !dara.IsNil(request.Hops) {
		body["hops"] = request.Hops
	}

	if !dara.IsNil(request.Key) {
		body["key"] = request.Key
	}

	if !dara.IsNil(request.Label) {
		body["label"] = request.Label
	}

	if !dara.IsNil(request.Limit) {
		body["limit"] = request.Limit
	}

	if !dara.IsNil(request.MatchMode) {
		body["matchMode"] = request.MatchMode
	}

	if !dara.IsNil(request.MaxEdges) {
		body["maxEdges"] = request.MaxEdges
	}

	if !dara.IsNil(request.MaxNodes) {
		body["maxNodes"] = request.MaxNodes
	}

	if !dara.IsNil(request.MaxTaskRoots) {
		body["maxTaskRoots"] = request.MaxTaskRoots
	}

	if !dara.IsNil(request.Operation) {
		body["operation"] = request.Operation
	}

	if !dara.IsNil(request.Page) {
		body["page"] = request.Page
	}

	if !dara.IsNil(request.Query) {
		body["query"] = request.Query
	}

	if !dara.IsNil(request.RelationType) {
		body["relationType"] = request.RelationType
	}

	if !dara.IsNil(request.Scope) {
		body["scope"] = request.Scope
	}

	if !dara.IsNil(request.Size) {
		body["size"] = request.Size
	}

	if !dara.IsNil(request.Skeleton) {
		body["skeleton"] = request.Skeleton
	}

	if !dara.IsNil(request.SourceKey) {
		body["sourceKey"] = request.SourceKey
	}

	if !dara.IsNil(request.TargetKey) {
		body["targetKey"] = request.TargetKey
	}

	if !dara.IsNil(request.TaskRoots) {
		body["taskRoots"] = request.TaskRoots
	}

	if !dara.IsNil(request.UsageFilter) {
		body["usageFilter"] = request.UsageFilter
	}

	if !dara.IsNil(request.View) {
		body["view"] = request.View
	}

	if !dara.IsNil(request.Zone) {
		body["zone"] = request.Zone
	}

	if !dara.IsNil(request.ZoneMode) {
		body["zoneMode"] = request.ZoneMode
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryDataAnalysisGraph"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/ai/data-graphs/global-graph"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryDataAnalysisGraphResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the data analytics graph. If the operation parameter is not specified, the full graph is returned based on the data source. If the operation parameter is specified, the corresponding incremental graph operation is executed, such as business domain query, node expansion, search, and data source directory.
//
// @param request - QueryDataAnalysisGraphRequest
//
// @return QueryDataAnalysisGraphResponse
func (client *Client) QueryDataAnalysisGraph(request *QueryDataAnalysisGraphRequest) (_result *QueryDataAnalysisGraphResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryDataAnalysisGraphResponse{}
	_body, _err := client.QueryDataAnalysisGraphWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the level-1 Tunnel slot usage or limit for the current tenant in the requested region, and returns a time-sampled metric series. The request body must contain at least an empty object.
//
// @param request - QueryParentTunnelMetricRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryParentTunnelMetricResponse
func (client *Client) QueryParentTunnelMetricWithOptions(metric *string, request *QueryParentTunnelMetricRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *QueryParentTunnelMetricResponse, _err error) {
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

	if !dara.IsNil(request.StartTime) {
		query["startTime"] = request.StartTime
	}

	if !dara.IsNil(request.Strategy) {
		query["strategy"] = request.Strategy
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.GroupList) {
		body["groupList"] = request.GroupList
	}

	if !dara.IsNil(request.Interval) {
		body["interval"] = request.Interval
	}

	if !dara.IsNil(request.ParentQuotaNickname) {
		body["parentQuotaNickname"] = request.ParentQuotaNickname
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryParentTunnelMetric"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/observations/tunnel/" + dara.PercentEncode(dara.StringValue(metric)) + "/forParent"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryParentTunnelMetricResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the level-1 Tunnel slot usage or limit for the current tenant in the requested region, and returns a time-sampled metric series. The request body must contain at least an empty object.
//
// @param request - QueryParentTunnelMetricRequest
//
// @return QueryParentTunnelMetricResponse
func (client *Client) QueryParentTunnelMetric(metric *string, request *QueryParentTunnelMetricRequest) (_result *QueryParentTunnelMetricResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryParentTunnelMetricResponse{}
	_body, _err := client.QueryParentTunnelMetricWithOptions(metric, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the information about a specified level-1 quota group.
//
// @param request - QueryQuotaRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryQuotaResponse
func (client *Client) QueryQuotaWithOptions(nickname *string, request *QueryQuotaRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *QueryQuotaResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AkProven) {
		query["AkProven"] = request.AkProven
	}

	if !dara.IsNil(request.Mock) {
		query["mock"] = request.Mock
	}

	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryQuota"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/quotas/" + dara.PercentEncode(dara.StringValue(nickname)) + "/query"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryQuotaResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the information about a specified level-1 quota group.
//
// @param request - QueryQuotaRequest
//
// @return QueryQuotaResponse
func (client *Client) QueryQuota(nickname *string, request *QueryQuotaRequest) (_result *QueryQuotaResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryQuotaResponse{}
	_body, _err := client.QueryQuotaWithOptions(nickname, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the time series information of quota resource consumption.
//
// @param request - QueryQuotaMetricRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryQuotaMetricResponse
func (client *Client) QueryQuotaMetricWithOptions(metric *string, request *QueryQuotaMetricRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *QueryQuotaMetricResponse, _err error) {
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

	if !dara.IsNil(request.StartTime) {
		query["startTime"] = request.StartTime
	}

	if !dara.IsNil(request.Strategy) {
		query["strategy"] = request.Strategy
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Interval) {
		body["interval"] = request.Interval
	}

	if !dara.IsNil(request.Nickname) {
		body["nickname"] = request.Nickname
	}

	if !dara.IsNil(request.SubMetric) {
		body["subMetric"] = request.SubMetric
	}

	if !dara.IsNil(request.SubQuotaNickname) {
		body["subQuotaNickname"] = request.SubQuotaNickname
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryQuotaMetric"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/observations/quota/" + dara.PercentEncode(dara.StringValue(metric))),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryQuotaMetricResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the time series information of quota resource consumption.
//
// @param request - QueryQuotaMetricRequest
//
// @return QueryQuotaMetricResponse
func (client *Client) QueryQuotaMetric(metric *string, request *QueryQuotaMetricRequest) (_result *QueryQuotaMetricResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryQuotaMetricResponse{}
	_body, _err := client.QueryQuotaMetricWithOptions(metric, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the time series metrics for storage data.
//
// @param request - QueryStorageMetricRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryStorageMetricResponse
func (client *Client) QueryStorageMetricWithOptions(metric *string, request *QueryStorageMetricRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *QueryStorageMetricResponse, _err error) {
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

	if !dara.IsNil(request.StartTime) {
		query["startTime"] = request.StartTime
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ProjectList) {
		body["projectList"] = request.ProjectList
	}

	if !dara.IsNil(request.TypeList) {
		body["typeList"] = request.TypeList
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryStorageMetric"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/observations/storage/" + dara.PercentEncode(dara.StringValue(metric))),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryStorageMetricResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the time series metrics for storage data.
//
// @param request - QueryStorageMetricRequest
//
// @return QueryStorageMetricResponse
func (client *Client) QueryStorageMetric(metric *string, request *QueryStorageMetricRequest) (_result *QueryStorageMetricResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryStorageMetricResponse{}
	_body, _err := client.QueryStorageMetricWithOptions(metric, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the metric data of the Tunnel data transfer service within a specified time range.
//
// Description:
//
// ## Request description
//
// - This API supports querying various Tunnel metrics, including slot usage (slot_usage), maximum slot limit (slot_max), throughput (throughput), throughput speed (throughput_speed), and request count (request).
//
// - startTime and endTime are required parameters, representing the start and end timestamps (in seconds) of the query time range, respectively.
//
// - The metric parameter is also required and is used to specify the exact metric type to query.
//
// - Depending on the metric value, additional filter parameters such as quotaNickname, project, tableList, operationList, codeList, groupList, and topN may be required to further refine the query conditions.
//
// - Note that for certain specific metric values (for example, when groupList includes table or ip), you must specify the related project (project) and other required parameters, and the system will forcibly return the Top N results.
//
// - The strategy parameter defines the data aggregation logic when the adaptive step size exceeds 60 seconds over a long time range. The default value is max.
//
// - Make sure all provided parameters meet the requirements listed in the documentation to avoid request failures.
//
// @param request - QueryTunnelMetricRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryTunnelMetricResponse
func (client *Client) QueryTunnelMetricWithOptions(metric *string, request *QueryTunnelMetricRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *QueryTunnelMetricResponse, _err error) {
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

	if !dara.IsNil(request.StartTime) {
		query["startTime"] = request.StartTime
	}

	if !dara.IsNil(request.Strategy) {
		query["strategy"] = request.Strategy
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CodeList) {
		body["codeList"] = request.CodeList
	}

	if !dara.IsNil(request.GroupList) {
		body["groupList"] = request.GroupList
	}

	if !dara.IsNil(request.OperationList) {
		body["operationList"] = request.OperationList
	}

	if !dara.IsNil(request.Project) {
		body["project"] = request.Project
	}

	if !dara.IsNil(request.QuotaNickname) {
		body["quotaNickname"] = request.QuotaNickname
	}

	if !dara.IsNil(request.TableList) {
		body["tableList"] = request.TableList
	}

	if !dara.IsNil(request.TopN) {
		body["topN"] = request.TopN
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryTunnelMetric"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/observations/tunnel/" + dara.PercentEncode(dara.StringValue(metric))),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryTunnelMetricResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the metric data of the Tunnel data transfer service within a specified time range.
//
// Description:
//
// ## Request description
//
// - This API supports querying various Tunnel metrics, including slot usage (slot_usage), maximum slot limit (slot_max), throughput (throughput), throughput speed (throughput_speed), and request count (request).
//
// - startTime and endTime are required parameters, representing the start and end timestamps (in seconds) of the query time range, respectively.
//
// - The metric parameter is also required and is used to specify the exact metric type to query.
//
// - Depending on the metric value, additional filter parameters such as quotaNickname, project, tableList, operationList, codeList, groupList, and topN may be required to further refine the query conditions.
//
// - Note that for certain specific metric values (for example, when groupList includes table or ip), you must specify the related project (project) and other required parameters, and the system will forcibly return the Top N results.
//
// - The strategy parameter defines the data aggregation logic when the adaptive step size exceeds 60 seconds over a long time range. The default value is max.
//
// - Make sure all provided parameters meet the requirements listed in the documentation to avoid request failures.
//
// @param request - QueryTunnelMetricRequest
//
// @return QueryTunnelMetricResponse
func (client *Client) QueryTunnelMetric(metric *string, request *QueryTunnelMetricRequest) (_result *QueryTunnelMetricResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryTunnelMetricResponse{}
	_body, _err := client.QueryTunnelMetricWithOptions(metric, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the detailed data of the Tunnel data transfer service within a specified time range.
//
// Description:
//
// ## Request description
//
// - This API supports querying various Tunnel metrics, including slot usage details (`slot_usage_detail`), throughput details (`throughput_detail`), and throughput summary (`throughput_summary`).
//
// - The `quotaNickname` and `project` parameters cannot be empty at the same time.
//
// - When `groupList` contains `table` or `ip`, the `project` parameter must be specified. If it contains `ip`, the `tableList` parameter must also be specified.
//
// - `orderColumn` supports `maxValue`, `minValue`, `avgValue`, and `sumValue` (only applicable to `throughput_summary`). The default value is empty, which means no sorting is applied.
//
// - The default value of `ascOrder` is `false`, which indicates descending order.
//
// - The `limit` parameter defines the maximum number of returned results. The default value is 10, and the maximum value is 100.
//
// @param request - QueryTunnelMetricDetailRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryTunnelMetricDetailResponse
func (client *Client) QueryTunnelMetricDetailWithOptions(metric *string, request *QueryTunnelMetricDetailRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *QueryTunnelMetricDetailResponse, _err error) {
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

	if !dara.IsNil(request.StartTime) {
		query["startTime"] = request.StartTime
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AscOrder) {
		body["ascOrder"] = request.AscOrder
	}

	if !dara.IsNil(request.CodeList) {
		body["codeList"] = request.CodeList
	}

	if !dara.IsNil(request.GroupList) {
		body["groupList"] = request.GroupList
	}

	if !dara.IsNil(request.Limit) {
		body["limit"] = request.Limit
	}

	if !dara.IsNil(request.OperationList) {
		body["operationList"] = request.OperationList
	}

	if !dara.IsNil(request.OrderColumn) {
		body["orderColumn"] = request.OrderColumn
	}

	if !dara.IsNil(request.Project) {
		body["project"] = request.Project
	}

	if !dara.IsNil(request.QuotaNickname) {
		body["quotaNickname"] = request.QuotaNickname
	}

	if !dara.IsNil(request.TableList) {
		body["tableList"] = request.TableList
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryTunnelMetricDetail"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/observations/tunnel/" + dara.PercentEncode(dara.StringValue(metric)) + "/detail"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryTunnelMetricDetailResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the detailed data of the Tunnel data transfer service within a specified time range.
//
// Description:
//
// ## Request description
//
// - This API supports querying various Tunnel metrics, including slot usage details (`slot_usage_detail`), throughput details (`throughput_detail`), and throughput summary (`throughput_summary`).
//
// - The `quotaNickname` and `project` parameters cannot be empty at the same time.
//
// - When `groupList` contains `table` or `ip`, the `project` parameter must be specified. If it contains `ip`, the `tableList` parameter must also be specified.
//
// - `orderColumn` supports `maxValue`, `minValue`, `avgValue`, and `sumValue` (only applicable to `throughput_summary`). The default value is empty, which means no sorting is applied.
//
// - The default value of `ascOrder` is `false`, which indicates descending order.
//
// - The `limit` parameter defines the maximum number of returned results. The default value is 10, and the maximum value is 100.
//
// @param request - QueryTunnelMetricDetailRequest
//
// @return QueryTunnelMetricDetailResponse
func (client *Client) QueryTunnelMetricDetail(metric *string, request *QueryTunnelMetricDetailRequest) (_result *QueryTunnelMetricDetailResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryTunnelMetricDetailResponse{}
	_body, _err := client.QueryTunnelMetricDetailWithOptions(metric, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Synchronizes the RAM user information of the current Alibaba Cloud account to the MaxCompute tenant. You can call this operation after adding new RAM users to the tenant.
//
// @param request - RefreshSubUsersRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RefreshSubUsersResponse
func (client *Client) RefreshSubUsersWithOptions(request *RefreshSubUsersRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *RefreshSubUsersResponse, _err error) {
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
		Action:      dara.String("RefreshSubUsers"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/user/refreshSubUsers"),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &RefreshSubUsersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Synchronizes the RAM user information of the current Alibaba Cloud account to the MaxCompute tenant. You can call this operation after adding new RAM users to the tenant.
//
// @param request - RefreshSubUsersRequest
//
// @return RefreshSubUsersResponse
func (client *Client) RefreshSubUsers(request *RefreshSubUsersRequest) (_result *RefreshSubUsersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &RefreshSubUsersResponse{}
	_body, _err := client.RefreshSubUsersWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Removes a custom image registered by the current tenant in MaxCompute by name.
//
// @param request - RemoveImageRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RemoveImageResponse
func (client *Client) RemoveImageWithOptions(name *string, request *RemoveImageRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *RemoveImageResponse, _err error) {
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
		Action:      dara.String("RemoveImage"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/images/" + dara.PercentEncode(dara.StringValue(name))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &RemoveImageResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Removes a custom image registered by the current tenant in MaxCompute by name.
//
// @param request - RemoveImageRequest
//
// @return RemoveImageResponse
func (client *Client) RemoveImage(name *string, request *RemoveImageRequest) (_result *RemoveImageResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &RemoveImageResponse{}
	_body, _err := client.RemoveImageWithOptions(name, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Removes a specified project or quota from the watchlist of the current caller. It locates the watchlist entry based on the resource type and resource name without deleting the actual resource.
//
// @param request - RemoveMyFocusResourceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RemoveMyFocusResourceResponse
func (client *Client) RemoveMyFocusResourceWithOptions(request *RemoveMyFocusResourceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *RemoveMyFocusResourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ResName) {
		query["resName"] = request.ResName
	}

	if !dara.IsNil(request.ResType) {
		query["resType"] = request.ResType
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RemoveMyFocusResource"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/myFocusResource"),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &RemoveMyFocusResourceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Removes a specified project or quota from the watchlist of the current caller. It locates the watchlist entry based on the resource type and resource name without deleting the actual resource.
//
// @param request - RemoveMyFocusResourceRequest
//
// @return RemoveMyFocusResourceResponse
func (client *Client) RemoveMyFocusResource(request *RemoveMyFocusResourceRequest) (_result *RemoveMyFocusResourceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &RemoveMyFocusResourceResponse{}
	_body, _err := client.RemoveMyFocusResourceWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Removes the network connectivity of the current tenant by name. Before you delete the network connectivity, you can call GetNetworkLink to verify the target network connectivity.
//
// @param request - RemoveNetworkLinkRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RemoveNetworkLinkResponse
func (client *Client) RemoveNetworkLinkWithOptions(networkLinkName *string, request *RemoveNetworkLinkRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *RemoveNetworkLinkResponse, _err error) {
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
		Action:      dara.String("RemoveNetworkLink"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/tenants/networklinks/" + dara.PercentEncode(dara.StringValue(networkLinkName))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &RemoveNetworkLinkResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Removes the network connectivity of the current tenant by name. Before you delete the network connectivity, you can call GetNetworkLink to verify the target network connectivity.
//
// @param request - RemoveNetworkLinkRequest
//
// @return RemoveNetworkLinkResponse
func (client *Client) RemoveNetworkLink(networkLinkName *string, request *RemoveNetworkLinkRequest) (_result *RemoveNetworkLinkResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &RemoveNetworkLinkResponse{}
	_body, _err := client.RemoveNetworkLinkWithOptions(networkLinkName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a specified routing rule based on the sub-quota path and rule name.
//
// @param request - RemoveQuotaRoutingRuleRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RemoveQuotaRoutingRuleResponse
func (client *Client) RemoveQuotaRoutingRuleWithOptions(ruleName *string, request *RemoveQuotaRoutingRuleRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *RemoveQuotaRoutingRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.PathType) {
		query["pathType"] = request.PathType
	}

	if !dara.IsNil(request.QuotaPath) {
		query["quotaPath"] = request.QuotaPath
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RemoveQuotaRoutingRule"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/quotaRoutingRules/" + dara.PercentEncode(dara.StringValue(ruleName))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &RemoveQuotaRoutingRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a specified routing rule based on the sub-quota path and rule name.
//
// @param request - RemoveQuotaRoutingRuleRequest
//
// @return RemoveQuotaRoutingRuleResponse
func (client *Client) RemoveQuotaRoutingRule(ruleName *string, request *RemoveQuotaRoutingRuleRequest) (_result *RemoveQuotaRoutingRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &RemoveQuotaRoutingRuleResponse{}
	_body, _err := client.RemoveQuotaRoutingRuleWithOptions(ruleName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Removes a specified role from a specified MaxCompute tenant.
//
// @param request - RemoveTenantRoleRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RemoveTenantRoleResponse
func (client *Client) RemoveTenantRoleWithOptions(roleName *string, request *RemoveTenantRoleRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *RemoveTenantRoleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RemoveTenantRole"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/tenants/roles/" + dara.PercentEncode(dara.StringValue(roleName))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &RemoveTenantRoleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Removes a specified role from a specified MaxCompute tenant.
//
// @param request - RemoveTenantRoleRequest
//
// @return RemoveTenantRoleResponse
func (client *Client) RemoveTenantRole(roleName *string, request *RemoveTenantRoleRequest) (_result *RemoveTenantRoleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &RemoveTenantRoleResponse{}
	_body, _err := client.RemoveTenantRoleWithOptions(roleName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Removes users from a specified MaxCompute tenant in batches by account ID.
//
// @param request - RemoveTenantUsersRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RemoveTenantUsersResponse
func (client *Client) RemoveTenantUsersWithOptions(request *RemoveTenantUsersRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *RemoveTenantUsersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    request.Body,
	}
	params := &openapiutil.Params{
		Action:      dara.String("RemoveTenantUsers"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/tenants/users"),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &RemoveTenantUsersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Removes users from a specified MaxCompute tenant in batches by account ID.
//
// @param request - RemoveTenantUsersRequest
//
// @return RemoveTenantUsersResponse
func (client *Client) RemoveTenantUsers(request *RemoveTenantUsersRequest) (_result *RemoveTenantUsersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &RemoveTenantUsersResponse{}
	_body, _err := client.RemoveTenantUsersWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Responds to pending confirmation actions (approvals) or clarification questions generated during an agent run to allow the agent to continue execution.
//
// @param request - RespondAgentActionRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RespondAgentActionResponse
func (client *Client) RespondAgentActionWithOptions(request *RespondAgentActionRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *RespondAgentActionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ActionId) {
		body["actionId"] = request.ActionId
	}

	if !dara.IsNil(request.ActionKind) {
		body["actionKind"] = request.ActionKind
	}

	if !dara.IsNil(request.AgentType) {
		body["agentType"] = request.AgentType
	}

	if !dara.IsNil(request.ConversationId) {
		body["conversationId"] = request.ConversationId
	}

	if !dara.IsNil(request.Decision) {
		body["decision"] = request.Decision
	}

	if !dara.IsNil(request.FreeText) {
		body["freeText"] = request.FreeText
	}

	if !dara.IsNil(request.OptionIds) {
		body["optionIds"] = request.OptionIds
	}

	if !dara.IsNil(request.ResponseText) {
		body["responseText"] = request.ResponseText
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RespondAgentAction"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/ai/chat/respond"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &RespondAgentActionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Responds to pending confirmation actions (approvals) or clarification questions generated during an agent run to allow the agent to continue execution.
//
// @param request - RespondAgentActionRequest
//
// @return RespondAgentActionResponse
func (client *Client) RespondAgentAction(request *RespondAgentActionRequest) (_result *RespondAgentActionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &RespondAgentActionResponse{}
	_body, _err := client.RespondAgentActionWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retries a data migration job.
//
// Description:
//
// ## Error codes and troubleshooting
//
// ### `OBJECT_NOT_EXIST` (HTTP 404)
//
// **Cause*	- The migration job to be retried is not found under the specified data source, or the job is not visible to the current caller.
//
// **Solution*	- Use `ListMmsJobs` to verify that the `jobId` belongs to the current `sourceId`. Check the job status and destination before calling the retry operation.
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RetryMmsJobResponse
func (client *Client) RetryMmsJobWithOptions(sourceId *string, jobId *string, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *RetryMmsJobResponse, _err error) {
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("RetryMmsJob"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/mms/datasources/" + dara.PercentEncode(dara.StringValue(sourceId)) + "/jobs/" + dara.PercentEncode(dara.StringValue(jobId)) + "/retry"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &RetryMmsJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retries a data migration job.
//
// Description:
//
// ## Error codes and troubleshooting
//
// ### `OBJECT_NOT_EXIST` (HTTP 404)
//
// **Cause*	- The migration job to be retried is not found under the specified data source, or the job is not visible to the current caller.
//
// **Solution*	- Use `ListMmsJobs` to verify that the `jobId` belongs to the current `sourceId`. Check the job status and destination before calling the retry operation.
//
// @return RetryMmsJobResponse
func (client *Client) RetryMmsJob(sourceId *string, jobId *string) (_result *RetryMmsJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &RetryMmsJobResponse{}
	_body, _err := client.RetryMmsJobWithOptions(sourceId, jobId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retries a data migration task.
//
// Description:
//
// Before calling this operation, ensure that you fully understand the <props="china">[billing methods and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/data-transfer-fees-hourly-billing)<props="intl">[billing methods and pricing](https://www.alibabacloud.com/help/maxcompute/product-overview/data-transfer-fees-hourly-billing) of exclusive resource groups and elastic reserved compute resources for the data transmission service.
//
// @param request - RetryMmsTaskRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RetryMmsTaskResponse
func (client *Client) RetryMmsTaskWithOptions(sourceId *string, taskId *string, request *RetryMmsTaskRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *RetryMmsTaskResponse, _err error) {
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
		Action:      dara.String("RetryMmsTask"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/mms/datasources/" + dara.PercentEncode(dara.StringValue(sourceId)) + "/tasks/" + dara.PercentEncode(dara.StringValue(taskId)) + "/retry"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &RetryMmsTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retries a data migration task.
//
// Description:
//
// Before calling this operation, ensure that you fully understand the <props="china">[billing methods and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/data-transfer-fees-hourly-billing)<props="intl">[billing methods and pricing](https://www.alibabacloud.com/help/maxcompute/product-overview/data-transfer-fees-hourly-billing) of exclusive resource groups and elastic reserved compute resources for the data transmission service.
//
// @param request - RetryMmsTaskRequest
//
// @return RetryMmsTaskResponse
func (client *Client) RetryMmsTask(sourceId *string, taskId *string, request *RetryMmsTaskRequest) (_result *RetryMmsTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &RetryMmsTaskResponse{}
	_body, _err := client.RetryMmsTaskWithOptions(sourceId, taskId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Downloads the offline LogView file of a specified job instance. Returns a binary file as an attachment upon success. Save the response body as a file.
//
// @param tmpReq - SaveLogviewRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SaveLogviewResponse
func (client *Client) SaveLogviewWithOptions(project *string, instance *string, tmpReq *SaveLogviewRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *SaveLogviewResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &SaveLogviewShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ExtendParams) {
		request.ExtendParamsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ExtendParams, dara.String("extendParams"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Subkeys) {
		request.SubkeysShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Subkeys, dara.String("subkeys"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AccessId) {
		query["accessId"] = request.AccessId
	}

	if !dara.IsNil(request.AccessKey) {
		query["accessKey"] = request.AccessKey
	}

	if !dara.IsNil(request.AuthType) {
		query["authType"] = request.AuthType
	}

	if !dara.IsNil(request.ExtendParamsShrink) {
		query["extendParams"] = request.ExtendParamsShrink
	}

	if !dara.IsNil(request.H) {
		query["h"] = request.H
	}

	if !dara.IsNil(request.InstanceId) {
		query["instanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ProjectName) {
		query["projectName"] = request.ProjectName
	}

	if !dara.IsNil(request.SubkeysShrink) {
		query["subkeys"] = request.SubkeysShrink
	}

	if !dara.IsNil(request.Token) {
		query["token"] = request.Token
	}

	if !dara.IsNil(request.YunKp) {
		query["yunKp"] = request.YunKp
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SaveLogview"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/inner/logview/project/" + dara.PercentEncode(dara.StringValue(project)) + "/instance/" + dara.PercentEncode(dara.StringValue(instance)) + "/save"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &SaveLogviewResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Downloads the offline LogView file of a specified job instance. Returns a binary file as an attachment upon success. Save the response body as a file.
//
// @param request - SaveLogviewRequest
//
// @return SaveLogviewResponse
func (client *Client) SaveLogview(project *string, instance *string, request *SaveLogviewRequest) (_result *SaveLogviewResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &SaveLogviewResponse{}
	_body, _err := client.SaveLogviewWithOptions(project, instance, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Sets the storage tiers for tables or partitions in batches within the same project. Returns the tables or partitions that failed to be processed along with the failure reasons. Returns an empty list if all operations succeed.
//
// @param request - SetTableStorageTierRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetTableStorageTierResponse
func (client *Client) SetTableStorageTierWithOptions(projectName *string, request *SetTableStorageTierRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *SetTableStorageTierResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ToArray(request.Body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetTableStorageTier"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/tables/storageTier"),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &SetTableStorageTierResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sets the storage tiers for tables or partitions in batches within the same project. Returns the tables or partitions that failed to be processed along with the failure reasons. Returns an empty list if all operations succeed.
//
// @param request - SetTableStorageTierRequest
//
// @return SetTableStorageTierResponse
func (client *Client) SetTableStorageTier(projectName *string, request *SetTableStorageTierRequest) (_result *SetTableStorageTierResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &SetTableStorageTierResponse{}
	_body, _err := client.SetTableStorageTierWithOptions(projectName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Starts a data migration job.
//
// Description:
//
// ## Error codes and troubleshooting
//
// ### `OBJECT_NOT_EXIST` (HTTP 404)
//
// **Cause*	- The specified data source or the migration job to be started cannot be found in the current call scope.
//
// **Solution*	- Identify the object to check based on the `Message`. First, verify the `sourceId`, and then use `ListMmsJobs` to confirm that the `jobId` belongs to the data source.
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StartMmsJobResponse
func (client *Client) StartMmsJobWithOptions(sourceId *string, jobId *string, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *StartMmsJobResponse, _err error) {
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("StartMmsJob"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/mms/datasources/" + dara.PercentEncode(dara.StringValue(sourceId)) + "/jobs/" + dara.PercentEncode(dara.StringValue(jobId)) + "/start"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &StartMmsJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Starts a data migration job.
//
// Description:
//
// ## Error codes and troubleshooting
//
// ### `OBJECT_NOT_EXIST` (HTTP 404)
//
// **Cause*	- The specified data source or the migration job to be started cannot be found in the current call scope.
//
// **Solution*	- Identify the object to check based on the `Message`. First, verify the `sourceId`, and then use `ListMmsJobs` to confirm that the `jobId` belongs to the data source.
//
// @return StartMmsJobResponse
func (client *Client) StartMmsJob(sourceId *string, jobId *string) (_result *StartMmsJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &StartMmsJobResponse{}
	_body, _err := client.StartMmsJobWithOptions(sourceId, jobId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Stops a data migration job.
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StopMmsJobResponse
func (client *Client) StopMmsJobWithOptions(sourceId *string, jobId *string, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *StopMmsJobResponse, _err error) {
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("StopMmsJob"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/mms/datasources/" + dara.PercentEncode(dara.StringValue(sourceId)) + "/jobs/" + dara.PercentEncode(dara.StringValue(jobId)) + "/stop"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &StopMmsJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Stops a data migration job.
//
// @return StopMmsJobResponse
func (client *Client) StopMmsJob(sourceId *string, jobId *string) (_result *StopMmsJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &StopMmsJobResponse{}
	_body, _err := client.StopMmsJobWithOptions(sourceId, jobId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries cost information by instance or billable item.
//
// Description:
//
// Queries cost information by instance or billable item.
//
// @param request - SumBillsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SumBillsResponse
func (client *Client) SumBillsWithOptions(request *SumBillsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *SumBillsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.EndDate) {
		body["endDate"] = request.EndDate
	}

	if !dara.IsNil(request.ProjectNames) {
		body["projectNames"] = request.ProjectNames
	}

	if !dara.IsNil(request.StartDate) {
		body["startDate"] = request.StartDate
	}

	if !dara.IsNil(request.StatsType) {
		body["statsType"] = request.StatsType
	}

	if !dara.IsNil(request.TopN) {
		body["topN"] = request.TopN
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SumBills"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/bills/sum"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &SumBillsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries cost information by instance or billable item.
//
// Description:
//
// Queries cost information by instance or billable item.
//
// @param request - SumBillsRequest
//
// @return SumBillsResponse
func (client *Client) SumBills(request *SumBillsRequest) (_result *SumBillsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &SumBillsResponse{}
	_body, _err := client.SumBillsWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Aggregates daily costs by instance or billing item.
//
// Description:
//
// Aggregates daily costs by instance or billing item.
//
// @param request - SumBillsByDateRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SumBillsByDateResponse
func (client *Client) SumBillsByDateWithOptions(request *SumBillsByDateRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *SumBillsByDateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.EndDate) {
		body["endDate"] = request.EndDate
	}

	if !dara.IsNil(request.ProjectNames) {
		body["projectNames"] = request.ProjectNames
	}

	if !dara.IsNil(request.StartDate) {
		body["startDate"] = request.StartDate
	}

	if !dara.IsNil(request.StatsType) {
		body["statsType"] = request.StatsType
	}

	if !dara.IsNil(request.TopN) {
		body["topN"] = request.TopN
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SumBillsByDate"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/bills/sumByDate"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &SumBillsByDateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Aggregates daily costs by instance or billing item.
//
// Description:
//
// Aggregates daily costs by instance or billing item.
//
// @param request - SumBillsByDateRequest
//
// @return SumBillsByDateResponse
func (client *Client) SumBillsByDate(request *SumBillsByDateRequest) (_result *SumBillsByDateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &SumBillsByDateResponse{}
	_body, _err := client.SumBillsByDateWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Counts the number of usage records.
//
// Description:
//
// Counts the number of usage records.
//
// @param request - SumComputeMetricsByRecordRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SumComputeMetricsByRecordResponse
func (client *Client) SumComputeMetricsByRecordWithOptions(request *SumComputeMetricsByRecordRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *SumComputeMetricsByRecordResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.EndDate) {
		body["endDate"] = request.EndDate
	}

	if !dara.IsNil(request.ProjectNames) {
		body["projectNames"] = request.ProjectNames
	}

	if !dara.IsNil(request.StartDate) {
		body["startDate"] = request.StartDate
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SumComputeMetricsByRecord"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/computeMetrics/sumByRecord"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &SumComputeMetricsByRecordResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Counts the number of usage records.
//
// Description:
//
// Counts the number of usage records.
//
// @param request - SumComputeMetricsByRecordRequest
//
// @return SumComputeMetricsByRecordResponse
func (client *Client) SumComputeMetricsByRecord(request *SumComputeMetricsByRecordRequest) (_result *SumComputeMetricsByRecordResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &SumComputeMetricsByRecordResponse{}
	_body, _err := client.SumComputeMetricsByRecordWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the usage statistics of scan-based computing or CU-hour computing.
//
// Description:
//
// Queries the usage statistics of scan-based computing or CU-hour computing.
//
// @param request - SumComputeMetricsByUsageRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SumComputeMetricsByUsageResponse
func (client *Client) SumComputeMetricsByUsageWithOptions(request *SumComputeMetricsByUsageRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *SumComputeMetricsByUsageResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.EndDate) {
		body["endDate"] = request.EndDate
	}

	if !dara.IsNil(request.ProjectNames) {
		body["projectNames"] = request.ProjectNames
	}

	if !dara.IsNil(request.StartDate) {
		body["startDate"] = request.StartDate
	}

	if !dara.IsNil(request.UsageType) {
		body["usageType"] = request.UsageType
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SumComputeMetricsByUsage"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/computeMetrics/sumByUsage"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &SumComputeMetricsByUsageResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the usage statistics of scan-based computing or CU-hour computing.
//
// Description:
//
// Queries the usage statistics of scan-based computing or CU-hour computing.
//
// @param request - SumComputeMetricsByUsageRequest
//
// @return SumComputeMetricsByUsageResponse
func (client *Client) SumComputeMetricsByUsage(request *SumComputeMetricsByUsageRequest) (_result *SumComputeMetricsByUsageResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &SumComputeMetricsByUsageResponse{}
	_body, _err := client.SumComputeMetricsByUsageWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the daily billing details by instance or billable item.
//
// Description:
//
// Queries the daily billing details by instance or billable item.
//
// @param request - SumDailyBillsByItemRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SumDailyBillsByItemResponse
func (client *Client) SumDailyBillsByItemWithOptions(request *SumDailyBillsByItemRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *SumDailyBillsByItemResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.EndDate) {
		body["endDate"] = request.EndDate
	}

	if !dara.IsNil(request.PageNumber) {
		body["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		body["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ProjectNames) {
		body["projectNames"] = request.ProjectNames
	}

	if !dara.IsNil(request.StartDate) {
		body["startDate"] = request.StartDate
	}

	if !dara.IsNil(request.StatsType) {
		body["statsType"] = request.StatsType
	}

	if !dara.IsNil(request.Types) {
		body["types"] = request.Types
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SumDailyBillsByItem"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/dailyBills/sumByItem"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &SumDailyBillsByItemResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the daily billing details by instance or billable item.
//
// Description:
//
// Queries the daily billing details by instance or billable item.
//
// @param request - SumDailyBillsByItemRequest
//
// @return SumDailyBillsByItemResponse
func (client *Client) SumDailyBillsByItem(request *SumDailyBillsByItemRequest) (_result *SumDailyBillsByItemResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &SumDailyBillsByItemResponse{}
	_body, _err := client.SumDailyBillsByItemWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the storage information for each category or project on a specified date.
//
// @param request - SumStorageMetricsByDateRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SumStorageMetricsByDateResponse
func (client *Client) SumStorageMetricsByDateWithOptions(request *SumStorageMetricsByDateRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *SumStorageMetricsByDateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.EndDate) {
		body["endDate"] = request.EndDate
	}

	if !dara.IsNil(request.ProjectNames) {
		body["projectNames"] = request.ProjectNames
	}

	if !dara.IsNil(request.StartDate) {
		body["startDate"] = request.StartDate
	}

	if !dara.IsNil(request.StatsType) {
		body["statsType"] = request.StatsType
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SumStorageMetricsByDate"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/storageMetrics/sumByDate"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &SumStorageMetricsByDateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the storage information for each category or project on a specified date.
//
// @param request - SumStorageMetricsByDateRequest
//
// @return SumStorageMetricsByDateResponse
func (client *Client) SumStorageMetricsByDate(request *SumStorageMetricsByDateRequest) (_result *SumStorageMetricsByDateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &SumStorageMetricsByDateResponse{}
	_body, _err := client.SumStorageMetricsByDateWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the storage usage by storage type.
//
// Description:
//
// Queries the storage usage by storage type.
//
// @param request - SumStorageMetricsByTypeRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SumStorageMetricsByTypeResponse
func (client *Client) SumStorageMetricsByTypeWithOptions(request *SumStorageMetricsByTypeRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *SumStorageMetricsByTypeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.EndDate) {
		body["endDate"] = request.EndDate
	}

	if !dara.IsNil(request.ProjectNames) {
		body["projectNames"] = request.ProjectNames
	}

	if !dara.IsNil(request.StartDate) {
		body["startDate"] = request.StartDate
	}

	if !dara.IsNil(request.StatsType) {
		body["statsType"] = request.StatsType
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SumStorageMetricsByType"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/storageMetrics/sumByType"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &SumStorageMetricsByTypeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the storage usage by storage type.
//
// Description:
//
// Queries the storage usage by storage type.
//
// @param request - SumStorageMetricsByTypeRequest
//
// @return SumStorageMetricsByTypeResponse
func (client *Client) SumStorageMetricsByType(request *SumStorageMetricsByTypeRequest) (_result *SumStorageMetricsByTypeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &SumStorageMetricsByTypeResponse{}
	_body, _err := client.SumStorageMetricsByTypeWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Switches the specified MaxCompute project to the backup cluster configured for its cross-region replication tasks and marks the tasks as switched. If the project passes tenant verification and has no replication tasks pending switchover, the API operation directly returns ok. To switch the compute quota, configure the quota of the destination cluster separately.
//
// @param request - SwitchCrossRegionReplicationRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SwitchCrossRegionReplicationResponse
func (client *Client) SwitchCrossRegionReplicationWithOptions(projectName *string, request *SwitchCrossRegionReplicationRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *SwitchCrossRegionReplicationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SwitchCrossRegionReplication"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/crossRegionReplications/" + dara.PercentEncode(dara.StringValue(projectName)) + "/switch"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &SwitchCrossRegionReplicationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Switches the specified MaxCompute project to the backup cluster configured for its cross-region replication tasks and marks the tasks as switched. If the project passes tenant verification and has no replication tasks pending switchover, the API operation directly returns ok. To switch the compute quota, configure the quota of the destination cluster separately.
//
// @param request - SwitchCrossRegionReplicationRequest
//
// @return SwitchCrossRegionReplicationResponse
func (client *Client) SwitchCrossRegionReplication(projectName *string, request *SwitchCrossRegionReplicationRequest) (_result *SwitchCrossRegionReplicationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &SwitchCrossRegionReplicationResponse{}
	_body, _err := client.SwitchCrossRegionReplicationWithOptions(projectName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Attaches tags to multiple MaxCompute resources in a specified region. The request includes the resource type, a list of resource IDs, and tag key-value pairs.
//
// @param request - TagResourcesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return TagResourcesResponse
func (client *Client) TagResourcesWithOptions(request *TagResourcesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *TagResourcesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceId) {
		body["ResourceId"] = request.ResourceId
	}

	if !dara.IsNil(request.ResourceType) {
		body["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.Tag) {
		body["Tag"] = request.Tag
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("TagResources"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/tags"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &TagResourcesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Attaches tags to multiple MaxCompute resources in a specified region. The request includes the resource type, a list of resource IDs, and tag key-value pairs.
//
// @param request - TagResourcesRequest
//
// @return TagResourcesResponse
func (client *Client) TagResources(request *TagResourcesRequest) (_result *TagResourcesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &TagResourcesResponse{}
	_body, _err := client.TagResourcesWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Triggers a scheduled data migration task immediately.
//
// Description:
//
// ## Error codes and troubleshooting
//
// ### `OBJECT_NOT_EXIST` (HTTP 404)
//
// **Cause*	- The specified data source or the scheduled task to be triggered cannot be found in the current call scope.
//
// **Solution*	- Verify the `sourceId` based on the `Message`, and then call `ListMmsTimers` to query the visible `timerId` under the data source. Confirm the target task before triggering it.
//
// @param request - TriggerMmsTimerRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return TriggerMmsTimerResponse
func (client *Client) TriggerMmsTimerWithOptions(sourceId *string, timerId *string, request *TriggerMmsTimerRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *TriggerMmsTimerResponse, _err error) {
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
		Action:      dara.String("TriggerMmsTimer"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/mms/datasources/" + dara.PercentEncode(dara.StringValue(sourceId)) + "/timers/" + dara.PercentEncode(dara.StringValue(timerId)) + "/trigger"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &TriggerMmsTimerResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Triggers a scheduled data migration task immediately.
//
// Description:
//
// ## Error codes and troubleshooting
//
// ### `OBJECT_NOT_EXIST` (HTTP 404)
//
// **Cause*	- The specified data source or the scheduled task to be triggered cannot be found in the current call scope.
//
// **Solution*	- Verify the `sourceId` based on the `Message`, and then call `ListMmsTimers` to query the visible `timerId` under the data source. Confirm the target task before triggering it.
//
// @param request - TriggerMmsTimerRequest
//
// @return TriggerMmsTimerResponse
func (client *Client) TriggerMmsTimer(sourceId *string, timerId *string, request *TriggerMmsTimerRequest) (_result *TriggerMmsTimerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &TriggerMmsTimerResponse{}
	_body, _err := client.TriggerMmsTimerWithOptions(sourceId, timerId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Initiates real-time diagnosis for a SQL job instance in a specified MaxCompute project and returns the diagnostic task ID. You can call GetSQLJobDiagnosis to query the diagnosis results.
//
// @param request - TriggerSQLJobDiagnosisRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return TriggerSQLJobDiagnosisResponse
func (client *Client) TriggerSQLJobDiagnosisWithOptions(request *TriggerSQLJobDiagnosisRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *TriggerSQLJobDiagnosisResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["instanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ProjectName) {
		query["projectName"] = request.ProjectName
	}

	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("TriggerSQLJobDiagnosis"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/jobinsight/sql"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &TriggerSQLJobDiagnosisResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Initiates real-time diagnosis for a SQL job instance in a specified MaxCompute project and returns the diagnostic task ID. You can call GetSQLJobDiagnosis to query the diagnosis results.
//
// @param request - TriggerSQLJobDiagnosisRequest
//
// @return TriggerSQLJobDiagnosisResponse
func (client *Client) TriggerSQLJobDiagnosis(request *TriggerSQLJobDiagnosisRequest) (_result *TriggerSQLJobDiagnosisResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &TriggerSQLJobDiagnosisResponse{}
	_body, _err := client.TriggerSQLJobDiagnosisWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Removes tags from MaxCompute resources of a specified type in a specified region. You can specify tag keys or request to remove all tags from the resources.
//
// @param tmpReq - UntagResourcesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UntagResourcesResponse
func (client *Client) UntagResourcesWithOptions(tmpReq *UntagResourcesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UntagResourcesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UntagResourcesShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ResourceId) {
		request.ResourceIdShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ResourceId, dara.String("ResourceId"), dara.String("simple"))
	}

	if !dara.IsNil(tmpReq.TagKey) {
		request.TagKeyShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TagKey, dara.String("TagKey"), dara.String("simple"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.All) {
		query["All"] = request.All
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceIdShrink) {
		query["ResourceId"] = request.ResourceIdShrink
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.TagKeyShrink) {
		query["TagKey"] = request.TagKeyShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UntagResources"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/tags"),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UntagResourcesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Removes tags from MaxCompute resources of a specified type in a specified region. You can specify tag keys or request to remove all tags from the resources.
//
// @param request - UntagResourcesRequest
//
// @return UntagResourcesResponse
func (client *Client) UntagResources(request *UntagResourcesRequest) (_result *UntagResourcesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UntagResourcesResponse{}
	_body, _err := client.UntagResourcesWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Configures the automatic materialized view switch for a specified project and updates the storage quota. You can call ListAutoMvProjects to query the configuration results.
//
// @param request - UpdateAutoMvProjectRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateAutoMvProjectResponse
func (client *Client) UpdateAutoMvProjectWithOptions(project *string, request *UpdateAutoMvProjectRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateAutoMvProjectResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Enable) {
		query["enable"] = request.Enable
	}

	if !dara.IsNil(request.StorageSize) {
		query["storageSize"] = request.StorageSize
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateAutoMvProject"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v2/projects/" + dara.PercentEncode(dara.StringValue(project)) + "/autoMv/properties"),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateAutoMvProjectResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Configures the automatic materialized view switch for a specified project and updates the storage quota. You can call ListAutoMvProjects to query the configuration results.
//
// @param request - UpdateAutoMvProjectRequest
//
// @return UpdateAutoMvProjectResponse
func (client *Client) UpdateAutoMvProject(project *string, request *UpdateAutoMvProjectRequest) (_result *UpdateAutoMvProjectResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateAutoMvProjectResponse{}
	_body, _err := client.UpdateAutoMvProjectWithOptions(project, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the scheduling configuration of a sub-quota under a pay-as-you-go compute quota, including job priority and the maximum number of compute units (CUs) per job.
//
// @param request - UpdateComputePayAsYouGoQuotaRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateComputePayAsYouGoQuotaResponse
func (client *Client) UpdateComputePayAsYouGoQuotaWithOptions(nickname *string, request *UpdateComputePayAsYouGoQuotaRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateComputePayAsYouGoQuotaResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.EnablePriority) {
		body["enablePriority"] = request.EnablePriority
	}

	if !dara.IsNil(request.ForceReservedMin) {
		body["forceReservedMin"] = request.ForceReservedMin
	}

	if !dara.IsNil(request.Nickname) {
		body["nickname"] = request.Nickname
	}

	if !dara.IsNil(request.SchedulerType) {
		body["schedulerType"] = request.SchedulerType
	}

	if !dara.IsNil(request.SingleJobCULimit) {
		body["singleJobCULimit"] = request.SingleJobCULimit
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateComputePayAsYouGoQuota"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/quotas/PayAsYouGo/" + dara.PercentEncode(dara.StringValue(nickname))),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateComputePayAsYouGoQuotaResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the scheduling configuration of a sub-quota under a pay-as-you-go compute quota, including job priority and the maximum number of compute units (CUs) per job.
//
// @param request - UpdateComputePayAsYouGoQuotaRequest
//
// @return UpdateComputePayAsYouGoQuotaResponse
func (client *Client) UpdateComputePayAsYouGoQuota(nickname *string, request *UpdateComputePayAsYouGoQuotaRequest) (_result *UpdateComputePayAsYouGoQuotaResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateComputePayAsYouGoQuotaResponse{}
	_body, _err := client.UpdateComputePayAsYouGoQuotaWithOptions(nickname, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates a quota plan.
//
// Description:
//
// Make sure that you fully understand the <props="china">[billing methods and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/computing-pricing-1)<props="intl">[billing methods and pricing](https://www.alibabacloud.com/help/maxcompute/product-overview/computing-pricing-1) of MaxCompute elastic reserved CUs before you call this operation.
//
// @param request - UpdateComputeQuotaPlanRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateComputeQuotaPlanResponse
func (client *Client) UpdateComputeQuotaPlanWithOptions(nickname *string, request *UpdateComputeQuotaPlanRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateComputeQuotaPlanResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.Quota) {
		body["quota"] = request.Quota
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateComputeQuotaPlan"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/quotas/" + dara.PercentEncode(dara.StringValue(nickname)) + "/computeQuotaPlan"),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateComputeQuotaPlanResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a quota plan.
//
// Description:
//
// Make sure that you fully understand the <props="china">[billing methods and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/computing-pricing-1)<props="intl">[billing methods and pricing](https://www.alibabacloud.com/help/maxcompute/product-overview/computing-pricing-1) of MaxCompute elastic reserved CUs before you call this operation.
//
// @param request - UpdateComputeQuotaPlanRequest
//
// @return UpdateComputeQuotaPlanResponse
func (client *Client) UpdateComputeQuotaPlan(nickname *string, request *UpdateComputeQuotaPlanRequest) (_result *UpdateComputeQuotaPlanResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateComputeQuotaPlanResponse{}
	_body, _err := client.UpdateComputeQuotaPlanWithOptions(nickname, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the time-based plan for a compute quota.
//
// Description:
//
// Make sure that you fully understand the <props="china">[billing methods and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/computing-pricing-1)<props="intl">[billing methods and pricing](https://www.alibabacloud.com/help/maxcompute/product-overview/computing-pricing-1) of MaxCompute elastic reserved CUs before you call this operation.
//
// @param request - UpdateComputeQuotaScheduleRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateComputeQuotaScheduleResponse
func (client *Client) UpdateComputeQuotaScheduleWithOptions(nickname *string, request *UpdateComputeQuotaScheduleRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateComputeQuotaScheduleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ScheduleTimezone) {
		query["scheduleTimezone"] = request.ScheduleTimezone
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ToArray(request.Body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateComputeQuotaSchedule"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/quotas/" + dara.PercentEncode(dara.StringValue(nickname)) + "/computeQuotaSchedule"),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateComputeQuotaScheduleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the time-based plan for a compute quota.
//
// Description:
//
// Make sure that you fully understand the <props="china">[billing methods and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/computing-pricing-1)<props="intl">[billing methods and pricing](https://www.alibabacloud.com/help/maxcompute/product-overview/computing-pricing-1) of MaxCompute elastic reserved CUs before you call this operation.
//
// @param request - UpdateComputeQuotaScheduleRequest
//
// @return UpdateComputeQuotaScheduleResponse
func (client *Client) UpdateComputeQuotaSchedule(nickname *string, request *UpdateComputeQuotaScheduleRequest) (_result *UpdateComputeQuotaScheduleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateComputeQuotaScheduleResponse{}
	_body, _err := client.UpdateComputeQuotaScheduleWithOptions(nickname, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the complete secondary quota configuration under a compute primary quota. This operation supports adding, retaining, modifying, or deleting secondary quotas. Read the current configuration and retain all secondary quotas that are still in use before you submit the request.
//
// Description:
//
// Before you call this operation, make sure that you fully understand the <props="china">[billing methods and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/computing-pricing-1)<props="intl">[billing methods and pricing](https://www.alibabacloud.com/help/maxcompute/product-overview/computing-pricing-1) of MaxCompute elastic reserved CUs.
//
// @param request - UpdateComputeSubQuotaRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateComputeSubQuotaResponse
func (client *Client) UpdateComputeSubQuotaWithOptions(nickname *string, request *UpdateComputeSubQuotaRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateComputeSubQuotaResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.SubQuotaInfoList) {
		body["subQuotaInfoList"] = request.SubQuotaInfoList
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateComputeSubQuota"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/quotas/" + dara.PercentEncode(dara.StringValue(nickname)) + "/computeSubQuota"),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateComputeSubQuotaResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the complete secondary quota configuration under a compute primary quota. This operation supports adding, retaining, modifying, or deleting secondary quotas. Read the current configuration and retain all secondary quotas that are still in use before you submit the request.
//
// Description:
//
// Before you call this operation, make sure that you fully understand the <props="china">[billing methods and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/computing-pricing-1)<props="intl">[billing methods and pricing](https://www.alibabacloud.com/help/maxcompute/product-overview/computing-pricing-1) of MaxCompute elastic reserved CUs.
//
// @param request - UpdateComputeSubQuotaRequest
//
// @return UpdateComputeSubQuotaResponse
func (client *Client) UpdateComputeSubQuota(nickname *string, request *UpdateComputeSubQuotaRequest) (_result *UpdateComputeSubQuotaResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateComputeSubQuotaResponse{}
	_body, _err := client.UpdateComputeSubQuotaWithOptions(nickname, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Stops or restarts a specified Livy server, or marks the server as failed. Call GetLivyServer to query the status after the operation.
//
// Description:
//
// *Before calling this operation, make sure that you fully understand the <props="china">[pay-as-you-go billing method and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/billing-1)
//
// <props="intl">[pay-as-you-go billing method and pricing](https://www.alibabacloud.com/help/zh/maxcompute/product-overview/computing-pricing-pay-as-you-go) for Spark jobs.**
//
// If you set status to Terminated, this operation stops the Livy server. If you call this operation when the Livy server is in the Running state, the state is updated to Terminating and the system attempts to stop the Livy server asynchronously. If the Livy server is in the Failed, Terminating, or Terminated state, the stop request is ignored. If the Livy server is in any other state, a 400 Bad Request exception is thrown.
//
// If you set status to Restarting, this operation restarts the Livy server. If you call this operation when the Livy server is in the Failed or Terminated state, the Livy server is restarted. If the Livy server is in any other state, a 400 Bad Request exception is thrown.
//
// @param request - UpdateLivyServerRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateLivyServerResponse
func (client *Client) UpdateLivyServerWithOptions(livyServerName *string, request *UpdateLivyServerRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateLivyServerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ErrMsg) {
		body["errMsg"] = request.ErrMsg
	}

	if !dara.IsNil(request.Status) {
		body["status"] = request.Status
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateLivyServer"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/livyserver/" + dara.PercentEncode(dara.StringValue(livyServerName))),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateLivyServerResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Stops or restarts a specified Livy server, or marks the server as failed. Call GetLivyServer to query the status after the operation.
//
// Description:
//
// *Before calling this operation, make sure that you fully understand the <props="china">[pay-as-you-go billing method and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/billing-1)
//
// <props="intl">[pay-as-you-go billing method and pricing](https://www.alibabacloud.com/help/zh/maxcompute/product-overview/computing-pricing-pay-as-you-go) for Spark jobs.**
//
// If you set status to Terminated, this operation stops the Livy server. If you call this operation when the Livy server is in the Running state, the state is updated to Terminating and the system attempts to stop the Livy server asynchronously. If the Livy server is in the Failed, Terminating, or Terminated state, the stop request is ignored. If the Livy server is in any other state, a 400 Bad Request exception is thrown.
//
// If you set status to Restarting, this operation restarts the Livy server. If you call this operation when the Livy server is in the Failed or Terminated state, the Livy server is restarted. If the Livy server is in any other state, a 400 Bad Request exception is thrown.
//
// @param request - UpdateLivyServerRequest
//
// @return UpdateLivyServerResponse
func (client *Client) UpdateLivyServer(livyServerName *string, request *UpdateLivyServerRequest) (_result *UpdateLivyServerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateLivyServerResponse{}
	_body, _err := client.UpdateLivyServerWithOptions(livyServerName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Refetches the metadata of an MMA data source.
//
// @param request - UpdateMmsDataSourceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateMmsDataSourceResponse
func (client *Client) UpdateMmsDataSourceWithOptions(sourceId *string, request *UpdateMmsDataSourceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateMmsDataSourceResponse, _err error) {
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

	if !dara.IsNil(request.Config) {
		body["config"] = request.Config
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.Test) {
		body["test"] = request.Test
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateMmsDataSource"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/mms/datasources/" + dara.PercentEncode(dara.StringValue(sourceId))),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateMmsDataSourceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Refetches the metadata of an MMA data source.
//
// @param request - UpdateMmsDataSourceRequest
//
// @return UpdateMmsDataSourceResponse
func (client *Client) UpdateMmsDataSource(sourceId *string, request *UpdateMmsDataSourceRequest) (_result *UpdateMmsDataSourceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateMmsDataSourceResponse{}
	_body, _err := client.UpdateMmsDataSourceWithOptions(sourceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the destination and status of an MMS database.
//
// Description:
//
// Before calling this operation, make sure that you fully understand the <props="china">[billing methods and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/data-transfer-fees-hourly-billing)
//
// <props="intl">[billing methods and pricing](https://www.alibabacloud.com/help/maxcompute/product-overview/data-transfer-fees-hourly-billing) of exclusive resource groups and elastic reserved compute resources for Data Transfer.
//
// ## Before you begin
//
// 1. Call CreateMmsDataSource to create a data source and obtain the `sourceId`.
//
// 2. Make sure that the data source is in the `STARTED` state. You can call UpdateMmsDataSource and set `action=START` to start the data source. CreateMmsFetchMetadataJob also automatically starts data sources that are not running when automatic start and stop is enabled.
//
// 3. Call CreateMmsFetchMetadataJob to initiate a metadata scan, and wait for the scan to complete by calling GetMmsFetchMetadataJob.
//
// 4. Call ListMmsDbs to query the database records generated by the scan and obtain the `dbId`, and then call this operation.
//
// MMS does not provide the CreateMmsDb operation. Database records are automatically generated by metadata scans based on the databases in the actual data source.
//
// ## Error codes and troubleshooting.
//
// ### `OBJECT_NOT_EXIST` (HTTP 404)
//
// **Cause*	- The database to be updated cannot be found under the specified data source, or the database is not visible to the current caller.
//
// **Solution*	- Verify the `sourceId`. Use `ListMmsDbs` to obtain the IDs of databases visible under this data source, and confirm the `dbId` before updating.
//
// @param request - UpdateMmsDbRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateMmsDbResponse
func (client *Client) UpdateMmsDbWithOptions(sourceId *string, dbId *string, request *UpdateMmsDbRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateMmsDbResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DstName) {
		body["dstName"] = request.DstName
	}

	if !dara.IsNil(request.DstProjectName) {
		body["dstProjectName"] = request.DstProjectName
	}

	if !dara.IsNil(request.Status) {
		body["status"] = request.Status
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateMmsDb"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/mms/datasources/" + dara.PercentEncode(dara.StringValue(sourceId)) + "/dbs/" + dara.PercentEncode(dara.StringValue(dbId))),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateMmsDbResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the destination and status of an MMS database.
//
// Description:
//
// Before calling this operation, make sure that you fully understand the <props="china">[billing methods and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/data-transfer-fees-hourly-billing)
//
// <props="intl">[billing methods and pricing](https://www.alibabacloud.com/help/maxcompute/product-overview/data-transfer-fees-hourly-billing) of exclusive resource groups and elastic reserved compute resources for Data Transfer.
//
// ## Before you begin
//
// 1. Call CreateMmsDataSource to create a data source and obtain the `sourceId`.
//
// 2. Make sure that the data source is in the `STARTED` state. You can call UpdateMmsDataSource and set `action=START` to start the data source. CreateMmsFetchMetadataJob also automatically starts data sources that are not running when automatic start and stop is enabled.
//
// 3. Call CreateMmsFetchMetadataJob to initiate a metadata scan, and wait for the scan to complete by calling GetMmsFetchMetadataJob.
//
// 4. Call ListMmsDbs to query the database records generated by the scan and obtain the `dbId`, and then call this operation.
//
// MMS does not provide the CreateMmsDb operation. Database records are automatically generated by metadata scans based on the databases in the actual data source.
//
// ## Error codes and troubleshooting.
//
// ### `OBJECT_NOT_EXIST` (HTTP 404)
//
// **Cause*	- The database to be updated cannot be found under the specified data source, or the database is not visible to the current caller.
//
// **Solution*	- Verify the `sourceId`. Use `ListMmsDbs` to obtain the IDs of databases visible under this data source, and confirm the `dbId` before updating.
//
// @param request - UpdateMmsDbRequest
//
// @return UpdateMmsDbResponse
func (client *Client) UpdateMmsDb(sourceId *string, dbId *string, request *UpdateMmsDbRequest) (_result *UpdateMmsDbResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateMmsDbResponse{}
	_body, _err := client.UpdateMmsDbWithOptions(sourceId, dbId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates table metadata.
//
// Description:
//
// Before you call this operation, make sure that you fully understand the <props="china">[billing methods and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/data-transfer-fees-hourly-billing)
//
// <props="intl">[billing methods and pricing](https://www.alibabacloud.com/help/maxcompute/product-overview/data-transfer-fees-hourly-billing) of exclusive resource groups for data transmission and elastic reserved compute resources.
//
// ## Error codes and troubleshooting.
//
// ### `OBJECT_NOT_EXIST` (HTTP 404)
//
// **Cause*	- The table to be updated is not found in the specified data source, or the table is invisible to the current caller.
//
// **Solution*	- Check the `sourceId` and use `ListMmsTables` to obtain the visible `tableId`. If the table does not appear in the result, check whether the metadata scan of the corresponding database is complete, and then refresh the list.
//
// @param request - UpdateMmsTableRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateMmsTableResponse
func (client *Client) UpdateMmsTableWithOptions(sourceId *string, tableId *string, request *UpdateMmsTableRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateMmsTableResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DstName) {
		body["dstName"] = request.DstName
	}

	if !dara.IsNil(request.DstProjectName) {
		body["dstProjectName"] = request.DstProjectName
	}

	if !dara.IsNil(request.DstSchemaName) {
		body["dstSchemaName"] = request.DstSchemaName
	}

	if !dara.IsNil(request.Status) {
		body["status"] = request.Status
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateMmsTable"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/mms/datasources/" + dara.PercentEncode(dara.StringValue(sourceId)) + "/tables/" + dara.PercentEncode(dara.StringValue(tableId))),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateMmsTableResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates table metadata.
//
// Description:
//
// Before you call this operation, make sure that you fully understand the <props="china">[billing methods and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/data-transfer-fees-hourly-billing)
//
// <props="intl">[billing methods and pricing](https://www.alibabacloud.com/help/maxcompute/product-overview/data-transfer-fees-hourly-billing) of exclusive resource groups for data transmission and elastic reserved compute resources.
//
// ## Error codes and troubleshooting.
//
// ### `OBJECT_NOT_EXIST` (HTTP 404)
//
// **Cause*	- The table to be updated is not found in the specified data source, or the table is invisible to the current caller.
//
// **Solution*	- Check the `sourceId` and use `ListMmsTables` to obtain the visible `tableId`. If the table does not appear in the result, check whether the metadata scan of the corresponding database is complete, and then refresh the list.
//
// @param request - UpdateMmsTableRequest
//
// @return UpdateMmsTableResponse
func (client *Client) UpdateMmsTable(sourceId *string, tableId *string, request *UpdateMmsTableRequest) (_result *UpdateMmsTableResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateMmsTableResponse{}
	_body, _err := client.UpdateMmsTableWithOptions(sourceId, tableId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates table metadata.
//
// Description:
//
// Make sure that you fully understand the <props="china">[billing methods and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/data-transfer-fees-hourly-billing)<props="intl">[billing methods and pricing](https://www.alibabacloud.com/help/maxcompute/product-overview/data-transfer-fees-hourly-billing) of exclusive resource groups and elastic reserved compute resources for Data Transmission Service before you call this operation.
//
// ## Error codes and troubleshooting.
//
// ### `ILLEGAL_ARGUMENT` (HTTP 400)
//
// **Cause*	- The structure or fields in the request body for updating tables failed validation.
//
// **Solution*	- Include `dbName`, `tableNames`, and the `status` to be updated in the JSON request body. Check whether `dbName` and `tableNames` are complete, correct the request, and try again.
//
// @param request - UpdateMmsTablesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateMmsTablesResponse
func (client *Client) UpdateMmsTablesWithOptions(sourceId *string, request *UpdateMmsTablesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateMmsTablesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DbName) {
		body["dbName"] = request.DbName
	}

	if !dara.IsNil(request.DstProjectName) {
		body["dstProjectName"] = request.DstProjectName
	}

	if !dara.IsNil(request.DstSchemaName) {
		body["dstSchemaName"] = request.DstSchemaName
	}

	if !dara.IsNil(request.Status) {
		body["status"] = request.Status
	}

	if !dara.IsNil(request.TableNames) {
		body["tableNames"] = request.TableNames
	}

	if !dara.IsNil(request.Tables) {
		body["tables"] = request.Tables
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateMmsTables"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/mms/datasources/" + dara.PercentEncode(dara.StringValue(sourceId)) + "/tables"),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateMmsTablesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates table metadata.
//
// Description:
//
// Make sure that you fully understand the <props="china">[billing methods and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/data-transfer-fees-hourly-billing)<props="intl">[billing methods and pricing](https://www.alibabacloud.com/help/maxcompute/product-overview/data-transfer-fees-hourly-billing) of exclusive resource groups and elastic reserved compute resources for Data Transmission Service before you call this operation.
//
// ## Error codes and troubleshooting.
//
// ### `ILLEGAL_ARGUMENT` (HTTP 400)
//
// **Cause*	- The structure or fields in the request body for updating tables failed validation.
//
// **Solution*	- Include `dbName`, `tableNames`, and the `status` to be updated in the JSON request body. Check whether `dbName` and `tableNames` are complete, correct the request, and try again.
//
// @param request - UpdateMmsTablesRequest
//
// @return UpdateMmsTablesResponse
func (client *Client) UpdateMmsTables(sourceId *string, request *UpdateMmsTablesRequest) (_result *UpdateMmsTablesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateMmsTablesResponse{}
	_body, _err := client.UpdateMmsTablesWithOptions(sourceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// # UpdateMmsTimer
//
// Description:
//
// Before you call this operation, make sure that you fully understand the <props="china">[billing methods and pricing](https://www.alibabacloud.com/help/zh/maxcompute/product-overview/data-transfer-fees-hourly-billing)<props="intl">[billing methods and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/data-transfer-fees-hourly-billing) of dedicated resource groups and elastic reserved compute resources for Data Transmission Service.
//
// @param request - UpdateMmsTimerRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateMmsTimerResponse
func (client *Client) UpdateMmsTimerWithOptions(sourceId *string, timerId *string, request *UpdateMmsTimerRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateMmsTimerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ScheduleType) {
		body["scheduleType"] = request.ScheduleType
	}

	if !dara.IsNil(request.Stopped) {
		body["stopped"] = request.Stopped
	}

	if !dara.IsNil(request.TableBlackList) {
		body["tableBlackList"] = request.TableBlackList
	}

	if !dara.IsNil(request.TableWhiteList) {
		body["tableWhiteList"] = request.TableWhiteList
	}

	if !dara.IsNil(request.Value) {
		body["value"] = request.Value
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateMmsTimer"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/mms/datasources/" + dara.PercentEncode(dara.StringValue(sourceId)) + "/timers/" + dara.PercentEncode(dara.StringValue(timerId))),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateMmsTimerResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// # UpdateMmsTimer
//
// Description:
//
// Before you call this operation, make sure that you fully understand the <props="china">[billing methods and pricing](https://www.alibabacloud.com/help/zh/maxcompute/product-overview/data-transfer-fees-hourly-billing)<props="intl">[billing methods and pricing](https://www.alibabacloud.com/help/en/maxcompute/product-overview/data-transfer-fees-hourly-billing) of dedicated resource groups and elastic reserved compute resources for Data Transmission Service.
//
// @param request - UpdateMmsTimerRequest
//
// @return UpdateMmsTimerResponse
func (client *Client) UpdateMmsTimer(sourceId *string, timerId *string, request *UpdateMmsTimerRequest) (_result *UpdateMmsTimerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateMmsTimerResponse{}
	_body, _err := client.UpdateMmsTimerWithOptions(sourceId, timerId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the outbound internet addresses configured for a specified MaxCompute project. New entries must comply with the outbound internet access rules of the project.
//
// @param request - UpdateOutboundInternetAddressRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateOutboundInternetAddressResponse
func (client *Client) UpdateOutboundInternetAddressWithOptions(projectName *string, request *UpdateOutboundInternetAddressRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateOutboundInternetAddressResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    request.Body,
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateOutboundInternetAddress"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/outboundInternetAddress"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateOutboundInternetAddressResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the outbound internet addresses configured for a specified MaxCompute project. New entries must comply with the outbound internet access rules of the project.
//
// @param request - UpdateOutboundInternetAddressRequest
//
// @return UpdateOutboundInternetAddressResponse
func (client *Client) UpdateOutboundInternetAddress(projectName *string, request *UpdateOutboundInternetAddressRequest) (_result *UpdateOutboundInternetAddressResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateOutboundInternetAddressResponse{}
	_body, _err := client.UpdateOutboundInternetAddressWithOptions(projectName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the objects in a package and projects in which the package can be installed.
//
// @param request - UpdatePackageRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdatePackageResponse
func (client *Client) UpdatePackageWithOptions(projectName *string, packageName *string, request *UpdatePackageRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdatePackageResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    request.Body,
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdatePackage"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/packages/" + dara.PercentEncode(dara.StringValue(packageName))),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdatePackageResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the objects in a package and projects in which the package can be installed.
//
// @param request - UpdatePackageRequest
//
// @return UpdatePackageResponse
func (client *Client) UpdatePackage(projectName *string, packageName *string, request *UpdatePackageRequest) (_result *UpdatePackageResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdatePackageResponse{}
	_body, _err := client.UpdatePackageWithOptions(projectName, packageName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the basic information of a project.
//
// @param request - UpdateProjectBasicMetaRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateProjectBasicMetaResponse
func (client *Client) UpdateProjectBasicMetaWithOptions(projectName *string, request *UpdateProjectBasicMetaRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateProjectBasicMetaResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Comment) {
		body["comment"] = request.Comment
	}

	if !dara.IsNil(request.Properties) {
		body["properties"] = request.Properties
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateProjectBasicMeta"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/meta"),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateProjectBasicMetaResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the basic information of a project.
//
// @param request - UpdateProjectBasicMetaRequest
//
// @return UpdateProjectBasicMetaResponse
func (client *Client) UpdateProjectBasicMeta(projectName *string, request *UpdateProjectBasicMetaRequest) (_result *UpdateProjectBasicMetaResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateProjectBasicMetaResponse{}
	_body, _err := client.UpdateProjectBasicMetaWithOptions(projectName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the default computing quota of a project.
//
// @param request - UpdateProjectDefaultQuotaRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateProjectDefaultQuotaResponse
func (client *Client) UpdateProjectDefaultQuotaWithOptions(projectName *string, request *UpdateProjectDefaultQuotaRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateProjectDefaultQuotaResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Quota) {
		body["quota"] = request.Quota
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateProjectDefaultQuota"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/quota"),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateProjectDefaultQuotaResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the default computing quota of a project.
//
// @param request - UpdateProjectDefaultQuotaRequest
//
// @return UpdateProjectDefaultQuotaResponse
func (client *Client) UpdateProjectDefaultQuota(projectName *string, request *UpdateProjectDefaultQuotaRequest) (_result *UpdateProjectDefaultQuotaResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateProjectDefaultQuotaResponse{}
	_body, _err := client.UpdateProjectDefaultQuotaWithOptions(projectName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the IP address whitelist for a MaxCompute project.
//
// @param request - UpdateProjectIpWhiteListRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateProjectIpWhiteListResponse
func (client *Client) UpdateProjectIpWhiteListWithOptions(projectName *string, request *UpdateProjectIpWhiteListRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateProjectIpWhiteListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    request.Body,
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateProjectIpWhiteList"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/ipWhiteList"),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateProjectIpWhiteListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the IP address whitelist for a MaxCompute project.
//
// @param request - UpdateProjectIpWhiteListRequest
//
// @return UpdateProjectIpWhiteListResponse
func (client *Client) UpdateProjectIpWhiteList(projectName *string, request *UpdateProjectIpWhiteListRequest) (_result *UpdateProjectIpWhiteListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateProjectIpWhiteListResponse{}
	_body, _err := client.UpdateProjectIpWhiteListWithOptions(projectName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Upgrades the two-level model of a project to a three-level model.
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateProjectModelTierResponse
func (client *Client) UpdateProjectModelTierWithOptions(projectName *string, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateProjectModelTierResponse, _err error) {
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateProjectModelTier"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/modelTier"),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateProjectModelTierResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Upgrades the two-level model of a project to a three-level model.
//
// @return UpdateProjectModelTierResponse
func (client *Client) UpdateProjectModelTier(projectName *string) (_result *UpdateProjectModelTierResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateProjectModelTierResponse{}
	_body, _err := client.UpdateProjectModelTierWithOptions(projectName, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the permission properties of MaxCompute.
//
// @param request - UpdateProjectSecurityRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateProjectSecurityResponse
func (client *Client) UpdateProjectSecurityWithOptions(projectName *string, request *UpdateProjectSecurityRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateProjectSecurityResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    request.Body,
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateProjectSecurity"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/security"),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateProjectSecurityResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the permission properties of MaxCompute.
//
// @param request - UpdateProjectSecurityRequest
//
// @return UpdateProjectSecurityResponse
func (client *Client) UpdateProjectSecurity(projectName *string, request *UpdateProjectSecurityRequest) (_result *UpdateProjectSecurityResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateProjectSecurityResponse{}
	_body, _err := client.UpdateProjectSecurityWithOptions(projectName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the status of a MaxCompute project.
//
// @param request - UpdateProjectStatusRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateProjectStatusResponse
func (client *Client) UpdateProjectStatusWithOptions(projectName *string, request *UpdateProjectStatusRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateProjectStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Status) {
		body["status"] = request.Status
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateProjectStatus"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/status"),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateProjectStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the status of a MaxCompute project.
//
// @param request - UpdateProjectStatusRequest
//
// @return UpdateProjectStatusResponse
func (client *Client) UpdateProjectStatus(projectName *string, request *UpdateProjectStatusRequest) (_result *UpdateProjectStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateProjectStatusResponse{}
	_body, _err := client.UpdateProjectStatusWithOptions(projectName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the trust settings of a project, specifically the list of trusted projects for a specified project.
//
// @param request - UpdateProjectTrustedProjectsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateProjectTrustedProjectsResponse
func (client *Client) UpdateProjectTrustedProjectsWithOptions(projectName *string, request *UpdateProjectTrustedProjectsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateProjectTrustedProjectsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    request.Body,
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateProjectTrustedProjects"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/trustedProjects"),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateProjectTrustedProjectsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the trust settings of a project, specifically the list of trusted projects for a specified project.
//
// @param request - UpdateProjectTrustedProjectsRequest
//
// @return UpdateProjectTrustedProjectsResponse
func (client *Client) UpdateProjectTrustedProjects(projectName *string, request *UpdateProjectTrustedProjectsRequest) (_result *UpdateProjectTrustedProjectsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateProjectTrustedProjectsResponse{}
	_body, _err := client.UpdateProjectTrustedProjectsWithOptions(projectName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the existing plan for a specified quota, including the compute unit (CU) configurations for the primary quota and secondary quotas. The plan name in the request must match the planName in the path.
//
// @param request - UpdateQuotaPlanRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateQuotaPlanResponse
func (client *Client) UpdateQuotaPlanWithOptions(nickname *string, planName *string, request *UpdateQuotaPlanRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateQuotaPlanResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    request.Body,
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateQuotaPlan"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/quotas/" + dara.PercentEncode(dara.StringValue(nickname)) + "/plans/" + dara.PercentEncode(dara.StringValue(planName))),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateQuotaPlanResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the existing plan for a specified quota, including the compute unit (CU) configurations for the primary quota and secondary quotas. The plan name in the request must match the planName in the path.
//
// @param request - UpdateQuotaPlanRequest
//
// @return UpdateQuotaPlanResponse
func (client *Client) UpdateQuotaPlan(nickname *string, planName *string, request *UpdateQuotaPlanRequest) (_result *UpdateQuotaPlanResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateQuotaPlanResponse{}
	_body, _err := client.UpdateQuotaPlanWithOptions(nickname, planName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the configuration of a routing rule based on the sub-quota path and the existing rule name. If a different rule name is specified in the request body, the rule is renamed.
//
// @param request - UpdateQuotaRoutingRuleRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateQuotaRoutingRuleResponse
func (client *Client) UpdateQuotaRoutingRuleWithOptions(ruleName *string, request *UpdateQuotaRoutingRuleRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateQuotaRoutingRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.PathType) {
		query["pathType"] = request.PathType
	}

	if !dara.IsNil(request.QuotaPath) {
		query["quotaPath"] = request.QuotaPath
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    request.Body,
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateQuotaRoutingRule"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/quotaRoutingRules/" + dara.PercentEncode(dara.StringValue(ruleName))),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateQuotaRoutingRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the configuration of a routing rule based on the sub-quota path and the existing rule name. If a different rule name is specified in the request body, the rule is renamed.
//
// @param request - UpdateQuotaRoutingRuleRequest
//
// @return UpdateQuotaRoutingRuleResponse
func (client *Client) UpdateQuotaRoutingRule(ruleName *string, request *UpdateQuotaRoutingRuleRequest) (_result *UpdateQuotaRoutingRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateQuotaRoutingRuleResponse{}
	_body, _err := client.UpdateQuotaRoutingRuleWithOptions(ruleName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the daily schedule of a quota or triggers a scheduled execution. Use daily for daily schedules and once for manual triggers. Submit the two operations in separate requests.
//
// @param request - UpdateQuotaScheduleRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateQuotaScheduleResponse
func (client *Client) UpdateQuotaScheduleWithOptions(nickname *string, request *UpdateQuotaScheduleRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateQuotaScheduleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    request.Body,
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateQuotaSchedule"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/quotas/" + dara.PercentEncode(dara.StringValue(nickname)) + "/schedule"),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateQuotaScheduleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the daily schedule of a quota or triggers a scheduled execution. Use daily for daily schedules and once for manual triggers. Submit the two operations in separate requests.
//
// @param request - UpdateQuotaScheduleRequest
//
// @return UpdateQuotaScheduleResponse
func (client *Client) UpdateQuotaSchedule(nickname *string, request *UpdateQuotaScheduleRequest) (_result *UpdateQuotaScheduleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateQuotaScheduleResponse{}
	_body, _err := client.UpdateQuotaScheduleWithOptions(nickname, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Replaces the policy of a specified tenant role. Set the policy to an empty string or the string {} to clear the policy.
//
// @param request - UpdateTenantRolePolicyRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateTenantRolePolicyResponse
func (client *Client) UpdateTenantRolePolicyWithOptions(roleName *string, request *UpdateTenantRolePolicyRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateTenantRolePolicyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    request.Body,
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateTenantRolePolicy"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/tenants/roles/" + dara.PercentEncode(dara.StringValue(roleName)) + "/policy"),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateTenantRolePolicyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Replaces the policy of a specified tenant role. Set the policy to an empty string or the string {} to clear the policy.
//
// @param request - UpdateTenantRolePolicyRequest
//
// @return UpdateTenantRolePolicyResponse
func (client *Client) UpdateTenantRolePolicy(roleName *string, request *UpdateTenantRolePolicyRequest) (_result *UpdateTenantRolePolicyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateTenantRolePolicyResponse{}
	_body, _err := client.UpdateTenantRolePolicyWithOptions(roleName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Grants or revokes tenant roles for a specified tenant user. You can specify the roles to grant and revoke in a single call.
//
// @param request - UpdateTenantRolesToUserRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateTenantRolesToUserResponse
func (client *Client) UpdateTenantRolesToUserWithOptions(request *UpdateTenantRolesToUserRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateTenantRolesToUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    request.Body,
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateTenantRolesToUser"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/tenants/user/roles"),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateTenantRolesToUserResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Grants or revokes tenant roles for a specified tenant user. You can specify the roles to grant and revoke in a single call.
//
// @param request - UpdateTenantRolesToUserRequest
//
// @return UpdateTenantRolesToUserResponse
func (client *Client) UpdateTenantRolesToUser(request *UpdateTenantRolesToUserRequest) (_result *UpdateTenantRolesToUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateTenantRolesToUserResponse{}
	_body, _err := client.UpdateTenantRolesToUserWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables or disables a setting for a specified tenant and region. You can call GetTenantSetting to query the result.
//
// @param request - UpdateTenantSettingRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateTenantSettingResponse
func (client *Client) UpdateTenantSettingWithOptions(key *string, request *UpdateTenantSettingRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateTenantSettingResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.IsOpen) {
		query["isOpen"] = request.IsOpen
	}

	if !dara.IsNil(request.Region) {
		query["region"] = request.Region
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateTenantSetting"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/tenants/settings/" + dara.PercentEncode(dara.StringValue(key))),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateTenantSettingResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables or disables a setting for a specified tenant and region. You can call GetTenantSetting to query the result.
//
// @param request - UpdateTenantSettingRequest
//
// @return UpdateTenantSettingResponse
func (client *Client) UpdateTenantSetting(key *string, request *UpdateTenantSettingRequest) (_result *UpdateTenantSettingResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateTenantSettingResponse{}
	_body, _err := client.UpdateTenantSettingWithOptions(key, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Grants or revokes specified tenant roles for a user in the current tenant by account ID. The request parameters list the roles to be granted and revoked separately. If an eligible account has not joined the tenant, the API adds the user first.
//
// @param request - UpdateTenantUserRolesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateTenantUserRolesResponse
func (client *Client) UpdateTenantUserRolesWithOptions(request *UpdateTenantUserRolesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateTenantUserRolesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.AccountId) {
		body["accountId"] = request.AccountId
	}

	if !dara.IsNil(request.Grant) {
		body["grant"] = request.Grant
	}

	if !dara.IsNil(request.Revoke) {
		body["revoke"] = request.Revoke
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateTenantUserRoles"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/tenants/user/roles/new"),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateTenantUserRolesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Grants or revokes specified tenant roles for a user in the current tenant by account ID. The request parameters list the roles to be granted and revoked separately. If an eligible account has not joined the tenant, the API adds the user first.
//
// @param request - UpdateTenantUserRolesRequest
//
// @return UpdateTenantUserRolesResponse
func (client *Client) UpdateTenantUserRoles(request *UpdateTenantUserRolesRequest) (_result *UpdateTenantUserRolesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateTenantUserRolesResponse{}
	_body, _err := client.UpdateTenantUserRolesWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Adds or removes users from a project role.
//
// @param request - UpdateUsersToRoleRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateUsersToRoleResponse
func (client *Client) UpdateUsersToRoleWithOptions(projectName *string, roleName *string, request *UpdateUsersToRoleRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateUsersToRoleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Add) {
		body["add"] = request.Add
	}

	if !dara.IsNil(request.Remove) {
		body["remove"] = request.Remove
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateUsersToRole"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/projects/" + dara.PercentEncode(dara.StringValue(projectName)) + "/roles/" + dara.PercentEncode(dara.StringValue(roleName)) + "/users"),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateUsersToRoleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds or removes users from a project role.
//
// @param request - UpdateUsersToRoleRequest
//
// @return UpdateUsersToRoleResponse
func (client *Client) UpdateUsersToRole(projectName *string, roleName *string, request *UpdateUsersToRoleRequest) (_result *UpdateUsersToRoleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateUsersToRoleResponse{}
	_body, _err := client.UpdateUsersToRoleWithOptions(projectName, roleName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

func (client *Client) chatSseWithSSE_opYieldFunc(_yield chan *ChatSseResponse, _yieldErr chan error, request *ChatSseRequest, headers *ChatSseHeaders, runtime *dara.RuntimeOptions) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err := request.Validate()
		if _err != nil {
			_yieldErr <- _err
			return
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AgentType) {
		query["agentType"] = request.AgentType
	}

	if !dara.IsNil(request.AnalysisMode) {
		query["analysisMode"] = request.AnalysisMode
	}

	if !dara.IsNil(request.AnalysisRunId) {
		query["analysisRunId"] = request.AnalysisRunId
	}

	if !dara.IsNil(request.ChatId) {
		query["chatId"] = request.ChatId
	}

	if !dara.IsNil(request.CommandId) {
		query["commandId"] = request.CommandId
	}

	if !dara.IsNil(request.DashboardContext) {
		query["dashboardContext"] = request.DashboardContext
	}

	if !dara.IsNil(request.ProjectName) {
		query["projectName"] = request.ProjectName
	}

	if !dara.IsNil(request.ProjectSchemaModel) {
		query["projectSchemaModel"] = request.ProjectSchemaModel
	}

	if !dara.IsNil(request.Prompt) {
		query["prompt"] = request.Prompt
	}

	if !dara.IsNil(request.ReportOnCompletion) {
		query["reportOnCompletion"] = request.ReportOnCompletion
	}

	if !dara.IsNil(request.SchemaName) {
		query["schemaName"] = request.SchemaName
	}

	if !dara.IsNil(request.SemanticPackId) {
		query["semanticPackId"] = request.SemanticPackId
	}

	if !dara.IsNil(request.Source) {
		query["source"] = request.Source
	}

	if !dara.IsNil(request.WorkflowRequest) {
		query["workflowRequest"] = request.WorkflowRequest
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.AkProven) {
		realHeaders["AkProven"] = dara.String(dara.ToString(dara.StringValue(headers.AkProven)))
	}

	if !dara.IsNil(headers.XAcsAcceptLanguage) {
		realHeaders["x-acs-accept-language"] = dara.String(dara.ToString(dara.StringValue(headers.XAcsAcceptLanguage)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ChatSse"),
		Version:     dara.String("2022-01-04"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/ai/chat/sse"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("string"),
	}
	sseResp := make(chan *openapi.SSEResponse, 1)
	go client.CallSSEApi(params, req, runtime, sseResp, _yieldErr)
	for resp := range sseResp {
		if !dara.IsNil(resp.Event) && !dara.IsNil(resp.Event.Data) {
			data := dara.StringValue(resp.Event.Data)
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
