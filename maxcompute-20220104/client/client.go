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
// Calls this API to use the MaxAgent intelligent service, which provides features such as product consultation, business data query, and job diagnostics for MaxCompute. The API streams the agent\\"s reasoning process, reply messages, and artifact events by using Server-Sent Events (SSE). Multiple calls with the same chatId share the same conversation context.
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
// Calls this API to use the MaxAgent intelligent service, which provides features such as product consultation, business data query, and job diagnostics for MaxCompute. The API streams the agent\\"s reasoning process, reply messages, and artifact events by using Server-Sent Events (SSE). Multiple calls with the same chatId share the same conversation context.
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
// Calls this API to use the MaxAgent intelligent service, which provides features such as product consultation, business data query, and job diagnostics for MaxCompute. The API streams the agent\\"s reasoning process, reply messages, and artifact events by using Server-Sent Events (SSE). Multiple calls with the same chatId share the same conversation context.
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
// Performs a paging query to retrieve the message history of a specified session, including reply content, execution process blocks, and timelines, and optionally refreshes the status of analysis runs.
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
// Performs a paging query to retrieve the message history of a specified session, including reply content, execution process blocks, and timelines, and optionally refreshes the status of analysis runs.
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
// Obtains the running state data of jobs that are in the running state in a specified period of time.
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
// Obtains the running state data of jobs that are in the running state in a specified period of time.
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
// Performs a paging query on the list of analysis artifacts for the current account. You can filter the results by session and artifact type.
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
// Performs a paging query on the list of analysis artifacts for the current account. You can filter the results by session and artifact type.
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
