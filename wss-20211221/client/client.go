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
	client.ProductId = dara.String("wss")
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
	client.Endpoint, _err = client.GetEndpoint(dara.String("wss"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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
// Places, renews, or modifies orders for specific products such as the monthly duration package of Wuying Workspace Enterprise Edition.
//
// Description:
//
// <props="china">Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://www.aliyun.com/price/product?#/gws/detail/gws) of Wuying Workspace.
//
// <props="intl">Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://www.alibabacloud.com/zh/product/cloud-desktop?#J_8623712560) of Wuying Workspace.
//
// If automatic payment is not specified, this operation does not process the payment. You must use the order ID returned by this operation to construct a payment URL and complete the payment. The order takes effect and resources are provisioned only after the payment is completed.
//
// @param tmpReq - CreateMultiOrderRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateMultiOrderResponse
func (client *Client) CreateMultiOrderWithOptions(tmpReq *CreateMultiOrderRequest, runtime *dara.RuntimeOptions) (_result *CreateMultiOrderResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateMultiOrderShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Properties) {
		request.PropertiesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Properties, dara.String("Properties"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.ChannelCookie) {
		query["ChannelCookie"] = request.ChannelCookie
	}

	if !dara.IsNil(request.OrderItems) {
		query["OrderItems"] = request.OrderItems
	}

	if !dara.IsNil(request.OrderType) {
		query["OrderType"] = request.OrderType
	}

	if !dara.IsNil(request.PropertiesShrink) {
		query["Properties"] = request.PropertiesShrink
	}

	if !dara.IsNil(request.ResellerOwnerUid) {
		query["ResellerOwnerUid"] = request.ResellerOwnerUid
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateMultiOrder"),
		Version:     dara.String("2021-12-21"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateMultiOrderResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Places, renews, or modifies orders for specific products such as the monthly duration package of Wuying Workspace Enterprise Edition.
//
// Description:
//
// <props="china">Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://www.aliyun.com/price/product?#/gws/detail/gws) of Wuying Workspace.
//
// <props="intl">Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://www.alibabacloud.com/zh/product/cloud-desktop?#J_8623712560) of Wuying Workspace.
//
// If automatic payment is not specified, this operation does not process the payment. You must use the order ID returned by this operation to construct a payment URL and complete the payment. The order takes effect and resources are provisioned only after the payment is completed.
//
// @param request - CreateMultiOrderRequest
//
// @return CreateMultiOrderResponse
func (client *Client) CreateMultiOrder(request *CreateMultiOrderRequest) (_result *CreateMultiOrderResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateMultiOrderResponse{}
	_body, _err := client.CreateMultiOrderWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a paging query for AI model invocation records that meet specified conditions.
//
// Description:
//
// ## Request description
//
// - This operation performs a paging query for AI model invocation details of a specified business edition, region, and time range under the current Alibaba Cloud account.
//
// - You can filter the results by model invocation request ID, requested model, and user ID.
//
// - Paging query results are returned in descending order of invocation time.
//
// - By default, the operation queries data from 00:00:00 of the current day in UTC+8 to the current time. The query time range cannot exceed 30 days and cannot be earlier than three calendar months before the current time.
//
// - The caller can only query data of the primary account to which the current caller identity belongs. You cannot specify other accounts.
//
// - The product of `PageNumber` and `PageSize` cannot exceed 1,000,000.
//
// - If `BizType` is not specified, the default value is Enterprise Edition.
//
// - If `GatewayRegion` is not specified, the default value is Shanghai for the China site and Singapore for the international site.
//
// @param request - DescribeAICallDetailsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAICallDetailsResponse
func (client *Client) DescribeAICallDetailsWithOptions(request *DescribeAICallDetailsRequest, runtime *dara.RuntimeOptions) (_result *DescribeAICallDetailsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BizType) {
		query["BizType"] = request.BizType
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.GatewayRegion) {
		query["GatewayRegion"] = request.GatewayRegion
	}

	if !dara.IsNil(request.ModelId) {
		query["ModelId"] = request.ModelId
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SearchRequestId) {
		query["SearchRequestId"] = request.SearchRequestId
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.WyIds) {
		query["WyIds"] = request.WyIds
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeAICallDetails"),
		Version:     dara.String("2021-12-21"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAICallDetailsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paging query for AI model invocation records that meet specified conditions.
//
// Description:
//
// ## Request description
//
// - This operation performs a paging query for AI model invocation details of a specified business edition, region, and time range under the current Alibaba Cloud account.
//
// - You can filter the results by model invocation request ID, requested model, and user ID.
//
// - Paging query results are returned in descending order of invocation time.
//
// - By default, the operation queries data from 00:00:00 of the current day in UTC+8 to the current time. The query time range cannot exceed 30 days and cannot be earlier than three calendar months before the current time.
//
// - The caller can only query data of the primary account to which the current caller identity belongs. You cannot specify other accounts.
//
// - The product of `PageNumber` and `PageSize` cannot exceed 1,000,000.
//
// - If `BizType` is not specified, the default value is Enterprise Edition.
//
// - If `GatewayRegion` is not specified, the default value is Shanghai for the China site and Singapore for the international site.
//
// @param request - DescribeAICallDetailsRequest
//
// @return DescribeAICallDetailsResponse
func (client *Client) DescribeAICallDetails(request *DescribeAICallDetailsRequest) (_result *DescribeAICallDetailsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeAICallDetailsResponse{}
	_body, _err := client.DescribeAICallDetailsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of agents and usage summary information for the current user.
//
// Description:
//
// ## Request description
//
// - **Paging support**: Paging is implemented by using the `NextToken` and `MaxResults` parameters. For the first request, set `NextToken` to an empty string.
//
// - **Filter conditions**: You can use the `AgentType` and `AgentIds` parameters to filter the returned list of agents.
//
// - **Status filtering**: You can use the `Status` parameter to filter agents by status. Valid values: 0 (deleted) and 1 (active).
//
// - **Sorting**: By default, the results are sorted in ascending order by `id`.
//
// - **Additional parameters for the anonymous version**: The `FillInstance` parameter is used to automatically populate the bound JVS_COPILOT AgentId for the current logged-on user.
//
// @param request - DescribeCreditPackageAgentsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeCreditPackageAgentsResponse
func (client *Client) DescribeCreditPackageAgentsWithOptions(request *DescribeCreditPackageAgentsRequest, runtime *dara.RuntimeOptions) (_result *DescribeCreditPackageAgentsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AgentIds) {
		query["AgentIds"] = request.AgentIds
	}

	if !dara.IsNil(request.AgentType) {
		query["AgentType"] = request.AgentType
	}

	if !dara.IsNil(request.BizType) {
		query["BizType"] = request.BizType
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeCreditPackageAgents"),
		Version:     dara.String("2021-12-21"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeCreditPackageAgentsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of agents and usage summary information for the current user.
//
// Description:
//
// ## Request description
//
// - **Paging support**: Paging is implemented by using the `NextToken` and `MaxResults` parameters. For the first request, set `NextToken` to an empty string.
//
// - **Filter conditions**: You can use the `AgentType` and `AgentIds` parameters to filter the returned list of agents.
//
// - **Status filtering**: You can use the `Status` parameter to filter agents by status. Valid values: 0 (deleted) and 1 (active).
//
// - **Sorting**: By default, the results are sorted in ascending order by `id`.
//
// - **Additional parameters for the anonymous version**: The `FillInstance` parameter is used to automatically populate the bound JVS_COPILOT AgentId for the current logged-on user.
//
// @param request - DescribeCreditPackageAgentsRequest
//
// @return DescribeCreditPackageAgentsResponse
func (client *Client) DescribeCreditPackageAgents(request *DescribeCreditPackageAgentsRequest) (_result *DescribeCreditPackageAgentsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeCreditPackageAgentsResponse{}
	_body, _err := client.DescribeCreditPackageAgentsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the credit usage of users, credit packages, or agents by specified dimension.
//
// Description:
//
// ## Request description
//
// This API queries credit usage details based on the dimension specified by `UsageType` (User, CreditPackage, Agent, or EndUser). The response includes the total amount, remaining amount, and used amount of the current credit package, hourly consumption samples, alert thresholds, and periodic quotas.
//
// - **User**: The user dimension. Returns the total used amount and remaining amount of all active credit packages for the current user.
//
// - **CreditPackage**: The credit package dimension. Returns the total amount, remaining amount, and consumption samples of the specified credit package instance.
//
// - **Agent**: The agent dimension. Returns the cumulative used amount, current period used amount, quota, and alerts for the specified agent.
//
// - **EndUser**: The Wuying user dimension. Returns the shared credit usage, pay-as-you-go credit usage, and total credit usage for the current period of the Wuying user.
//
// **Note**:
//
// - The `InstanceIds` parameter can be omitted when `UsageType=User`. Pass the credit package instance ID when `UsageType=CreditPackage`, the `AgentId` when `UsageType=Agent`, and the `WyId` when `UsageType=EndUser`.
//
// - Anonymous requests support the `FillInstance` parameter. If `InstanceIds` is not explicitly passed and `FillInstance=true`, the server automatically fills in the bound `JVS_COPILOT` AgentId based on the currently logged-in `wyId`.
//
// - Time window constants: The statistical window for `dayUsedCredit` is `now - ONE_DAY_MILLIS`, and the statistical window for `weekUsedCredit` is `now - ONE_WEEK_MILLIS`.
//
// - The consumption samples in `currentCreditConsumeList` are aggregated by hour and may have an asynchronous synchronization delay of up to 5 minutes.
//
// @param request - DescribeCreditUsageInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeCreditUsageInfoResponse
func (client *Client) DescribeCreditUsageInfoWithOptions(request *DescribeCreditUsageInfoRequest, runtime *dara.RuntimeOptions) (_result *DescribeCreditUsageInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BizType) {
		query["BizType"] = request.BizType
	}

	if !dara.IsNil(request.InstanceIds) {
		query["InstanceIds"] = request.InstanceIds
	}

	if !dara.IsNil(request.SceneType) {
		query["SceneType"] = request.SceneType
	}

	if !dara.IsNil(request.UsageType) {
		query["UsageType"] = request.UsageType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeCreditUsageInfo"),
		Version:     dara.String("2021-12-21"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeCreditUsageInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the credit usage of users, credit packages, or agents by specified dimension.
//
// Description:
//
// ## Request description
//
// This API queries credit usage details based on the dimension specified by `UsageType` (User, CreditPackage, Agent, or EndUser). The response includes the total amount, remaining amount, and used amount of the current credit package, hourly consumption samples, alert thresholds, and periodic quotas.
//
// - **User**: The user dimension. Returns the total used amount and remaining amount of all active credit packages for the current user.
//
// - **CreditPackage**: The credit package dimension. Returns the total amount, remaining amount, and consumption samples of the specified credit package instance.
//
// - **Agent**: The agent dimension. Returns the cumulative used amount, current period used amount, quota, and alerts for the specified agent.
//
// - **EndUser**: The Wuying user dimension. Returns the shared credit usage, pay-as-you-go credit usage, and total credit usage for the current period of the Wuying user.
//
// **Note**:
//
// - The `InstanceIds` parameter can be omitted when `UsageType=User`. Pass the credit package instance ID when `UsageType=CreditPackage`, the `AgentId` when `UsageType=Agent`, and the `WyId` when `UsageType=EndUser`.
//
// - Anonymous requests support the `FillInstance` parameter. If `InstanceIds` is not explicitly passed and `FillInstance=true`, the server automatically fills in the bound `JVS_COPILOT` AgentId based on the currently logged-in `wyId`.
//
// - Time window constants: The statistical window for `dayUsedCredit` is `now - ONE_DAY_MILLIS`, and the statistical window for `weekUsedCredit` is `now - ONE_WEEK_MILLIS`.
//
// - The consumption samples in `currentCreditConsumeList` are aggregated by hour and may have an asynchronous synchronization delay of up to 5 minutes.
//
// @param request - DescribeCreditUsageInfoRequest
//
// @return DescribeCreditUsageInfoResponse
func (client *Client) DescribeCreditUsageInfo(request *DescribeCreditUsageInfoRequest) (_result *DescribeCreditUsageInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeCreditUsageInfoResponse{}
	_body, _err := client.DescribeCreditUsageInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves statistics on resource deductions and usage under specified conditions.
//
// Description:
//
// ## Request description
//
// - This operation supports the GET and POST methods.
//
// - The periods parameter is in JSON array format. Each element is a PeriodParam object that contains the periodUnit and baseTime fields.
//
// - The resourceTypes parameter is in JSON array format and contains multiple resource type strings.
//
// - The startTime and endTime parameters are in timestamp format and specify the time range for the query.
//
// - The pagination parameters include nextToken, maxResults, pageNo, and pageSize, which are used to control the number of returned results and pagination.
//
// - If the resourceTypes parameter contains invalid values or the JSON parsing of the periods parameter fails, a SalesClientException is thrown.
//
// @param request - DescribeDeductionStatisticRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDeductionStatisticResponse
func (client *Client) DescribeDeductionStatisticWithOptions(request *DescribeDeductionStatisticRequest, runtime *dara.RuntimeOptions) (_result *DescribeDeductionStatisticResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.InstanceIds) {
		query["InstanceIds"] = request.InstanceIds
	}

	if !dara.IsNil(request.Periods) {
		query["Periods"] = request.Periods
	}

	if !dara.IsNil(request.ResourceTypes) {
		query["ResourceTypes"] = request.ResourceTypes
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDeductionStatistic"),
		Version:     dara.String("2021-12-21"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDeductionStatisticResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves statistics on resource deductions and usage under specified conditions.
//
// Description:
//
// ## Request description
//
// - This operation supports the GET and POST methods.
//
// - The periods parameter is in JSON array format. Each element is a PeriodParam object that contains the periodUnit and baseTime fields.
//
// - The resourceTypes parameter is in JSON array format and contains multiple resource type strings.
//
// - The startTime and endTime parameters are in timestamp format and specify the time range for the query.
//
// - The pagination parameters include nextToken, maxResults, pageNo, and pageSize, which are used to control the number of returned results and pagination.
//
// - If the resourceTypes parameter contains invalid values or the JSON parsing of the periods parameter fails, a SalesClientException is thrown.
//
// @param request - DescribeDeductionStatisticRequest
//
// @return DescribeDeductionStatisticResponse
func (client *Client) DescribeDeductionStatistic(request *DescribeDeductionStatisticRequest) (_result *DescribeDeductionStatisticResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDeductionStatisticResponse{}
	_body, _err := client.DescribeDeductionStatisticWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries logistics address information.
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDeliveryAddressResponse
func (client *Client) DescribeDeliveryAddressWithOptions(runtime *dara.RuntimeOptions) (_result *DescribeDeliveryAddressResponse, _err error) {
	req := &openapiutil.OpenApiRequest{}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDeliveryAddress"),
		Version:     dara.String("2021-12-21"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDeliveryAddressResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries logistics address information.
//
// @return DescribeDeliveryAddressResponse
func (client *Client) DescribeDeliveryAddress() (_result *DescribeDeliveryAddressResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDeliveryAddressResponse{}
	_body, _err := client.DescribeDeliveryAddressWithOptions(runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the information about deduction groups.
//
// Description:
//
// <props="china">Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://www.aliyun.com/price/product?#/gws/detail/gws) of Wuying.
//
// @param request - DescribeGroupsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeGroupsResponse
func (client *Client) DescribeGroupsWithOptions(request *DescribeGroupsRequest, runtime *dara.RuntimeOptions) (_result *DescribeGroupsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.GroupResourceTypes) {
		query["GroupResourceTypes"] = request.GroupResourceTypes
	}

	if !dara.IsNil(request.GroupType) {
		query["GroupType"] = request.GroupType
	}

	if !dara.IsNil(request.InstanceIds) {
		query["InstanceIds"] = request.InstanceIds
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.ResourceIds) {
		query["ResourceIds"] = request.ResourceIds
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.States) {
		query["States"] = request.States
	}

	if !dara.IsNil(request.TimeUsingPeriod) {
		query["TimeUsingPeriod"] = request.TimeUsingPeriod
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeGroups"),
		Version:     dara.String("2021-12-21"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeGroupsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the information about deduction groups.
//
// Description:
//
// <props="china">Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://www.aliyun.com/price/product?#/gws/detail/gws) of Wuying.
//
// @param request - DescribeGroupsRequest
//
// @return DescribeGroupsResponse
func (client *Client) DescribeGroups(request *DescribeGroupsRequest) (_result *DescribeGroupsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeGroupsResponse{}
	_body, _err := client.DescribeGroupsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the renewal methods.
//
// Description:
//
// Filters instances by resource type, instance, and region, and performs a paging query for the auto-renewal status.
//
// @param request - DescribeInstanceAutoRenewalAttributeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeInstanceAutoRenewalAttributeResponse
func (client *Client) DescribeInstanceAutoRenewalAttributeWithOptions(request *DescribeInstanceAutoRenewalAttributeRequest, runtime *dara.RuntimeOptions) (_result *DescribeInstanceAutoRenewalAttributeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AutoRenewal) {
		query["AutoRenewal"] = request.AutoRenewal
	}

	if !dara.IsNil(request.InstanceIdList) {
		query["InstanceIdList"] = request.InstanceIdList
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.PageNo) {
		query["PageNo"] = request.PageNo
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.ResourceTypeList) {
		query["ResourceTypeList"] = request.ResourceTypeList
	}

	if !dara.IsNil(request.SearchRegionId) {
		query["SearchRegionId"] = request.SearchRegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeInstanceAutoRenewalAttribute"),
		Version:     dara.String("2021-12-21"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeInstanceAutoRenewalAttributeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the renewal methods.
//
// Description:
//
// Filters instances by resource type, instance, and region, and performs a paging query for the auto-renewal status.
//
// @param request - DescribeInstanceAutoRenewalAttributeRequest
//
// @return DescribeInstanceAutoRenewalAttributeResponse
func (client *Client) DescribeInstanceAutoRenewalAttribute(request *DescribeInstanceAutoRenewalAttributeRequest) (_result *DescribeInstanceAutoRenewalAttributeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeInstanceAutoRenewalAttributeResponse{}
	_body, _err := client.DescribeInstanceAutoRenewalAttributeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries sold instances and their quotas and property by page based on the resource type, instance ID, business resource ID, and status.
//
// Description:
//
// Queries sold instances and their quotas and property by page based on the resource type, instance ID, business resource ID, and status.
//
// @param request - DescribeInstancesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeInstancesResponse
func (client *Client) DescribeInstancesWithOptions(request *DescribeInstancesRequest, runtime *dara.RuntimeOptions) (_result *DescribeInstancesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceIds) {
		query["InstanceIds"] = request.InstanceIds
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.NoResourceId) {
		query["NoResourceId"] = request.NoResourceId
	}

	if !dara.IsNil(request.PropertyKeyList) {
		query["PropertyKeyList"] = request.PropertyKeyList
	}

	if !dara.IsNil(request.ResourceIds) {
		query["ResourceIds"] = request.ResourceIds
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.StateList) {
		query["StateList"] = request.StateList
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeInstances"),
		Version:     dara.String("2021-12-21"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeInstancesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries sold instances and their quotas and property by page based on the resource type, instance ID, business resource ID, and status.
//
// Description:
//
// Queries sold instances and their quotas and property by page based on the resource type, instance ID, business resource ID, and status.
//
// @param request - DescribeInstancesRequest
//
// @return DescribeInstancesResponse
func (client *Client) DescribeInstances(request *DescribeInstancesRequest) (_result *DescribeInstancesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeInstancesResponse{}
	_body, _err := client.DescribeInstancesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the prices of Wuying Workspace products for order types such as new purchases, renewals, configuration changes, and unsubscriptions.
//
// Description:
//
// <props="china">Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://www.aliyun.com/price/product?#/gws/detail/gws) of Wuying Workspace.
//
// @param request - DescribeMultiPriceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeMultiPriceResponse
func (client *Client) DescribeMultiPriceWithOptions(request *DescribeMultiPriceRequest, runtime *dara.RuntimeOptions) (_result *DescribeMultiPriceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OrderItems) {
		query["OrderItems"] = request.OrderItems
	}

	if !dara.IsNil(request.OrderType) {
		query["OrderType"] = request.OrderType
	}

	if !dara.IsNil(request.PackageCode) {
		query["PackageCode"] = request.PackageCode
	}

	if !dara.IsNil(request.ResellerOwnerUid) {
		query["ResellerOwnerUid"] = request.ResellerOwnerUid
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeMultiPrice"),
		Version:     dara.String("2021-12-21"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeMultiPriceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the prices of Wuying Workspace products for order types such as new purchases, renewals, configuration changes, and unsubscriptions.
//
// Description:
//
// <props="china">Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://www.aliyun.com/price/product?#/gws/detail/gws) of Wuying Workspace.
//
// @param request - DescribeMultiPriceRequest
//
// @return DescribeMultiPriceResponse
func (client *Client) DescribeMultiPrice(request *DescribeMultiPriceRequest) (_result *DescribeMultiPriceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeMultiPriceResponse{}
	_body, _err := client.DescribeMultiPriceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the deduction details of core-hour packages.
//
// @param request - DescribePackageDeductionsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribePackageDeductionsResponse
func (client *Client) DescribePackageDeductionsWithOptions(request *DescribePackageDeductionsRequest, runtime *dara.RuntimeOptions) (_result *DescribePackageDeductionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AgentType) {
		query["AgentType"] = request.AgentType
	}

	if !dara.IsNil(request.AgentTypes) {
		query["AgentTypes"] = request.AgentTypes
	}

	if !dara.IsNil(request.BizType) {
		query["BizType"] = request.BizType
	}

	if !dara.IsNil(request.ConsumeWyId) {
		query["ConsumeWyId"] = request.ConsumeWyId
	}

	if !dara.IsNil(request.ConsumeWyIds) {
		query["ConsumeWyIds"] = request.ConsumeWyIds
	}

	if !dara.IsNil(request.DeductionRequestId) {
		query["DeductionRequestId"] = request.DeductionRequestId
	}

	if !dara.IsNil(request.DeductionTypes) {
		query["DeductionTypes"] = request.DeductionTypes
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.GroupResourceTypes) {
		query["GroupResourceTypes"] = request.GroupResourceTypes
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.InstanceIdType) {
		query["InstanceIdType"] = request.InstanceIdType
	}

	if !dara.IsNil(request.InstanceIds) {
		query["InstanceIds"] = request.InstanceIds
	}

	if !dara.IsNil(request.Model) {
		query["Model"] = request.Model
	}

	if !dara.IsNil(request.PackageIds) {
		query["PackageIds"] = request.PackageIds
	}

	if !dara.IsNil(request.PageNum) {
		query["PageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.ResourceTypes) {
		query["ResourceTypes"] = request.ResourceTypes
	}

	if !dara.IsNil(request.RunId) {
		query["RunId"] = request.RunId
	}

	if !dara.IsNil(request.RunIdList) {
		query["RunIdList"] = request.RunIdList
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.WyId) {
		query["WyId"] = request.WyId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribePackageDeductions"),
		Version:     dara.String("2021-12-21"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribePackageDeductionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the deduction details of core-hour packages.
//
// @param request - DescribePackageDeductionsRequest
//
// @return DescribePackageDeductionsResponse
func (client *Client) DescribePackageDeductions(request *DescribePackageDeductionsRequest) (_result *DescribePackageDeductionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribePackageDeductionsResponse{}
	_body, _err := client.DescribePackageDeductionsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries AI credit deductions.
//
// Description:
//
// ## Request description
//
// - This operation supports the GET and POST methods.
//
// - The `periods` parameter is in JSON array format. Each element is a `PeriodParam` object that contains the `periodUnit` and `baseTime` fields.
//
// - The `resourceTypes` parameter is in JSON array format and contains multiple resource type strings.
//
// - The `startTime` and `endTime` parameters are in timestamp format and specify the time range for the query.
//
// - The pagination parameters include `nextToken`, `maxResults`, `pageNo`, and `pageSize`, which are used to control the number of returned results and pagination.
//
// - If the `resourceTypes` parameter contains invalid values or the JSON parsing of the `periods` parameter fails, a `SalesClientException` is thrown.
//
// @param request - DescribeRunIdDeductionsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeRunIdDeductionsResponse
func (client *Client) DescribeRunIdDeductionsWithOptions(request *DescribeRunIdDeductionsRequest, runtime *dara.RuntimeOptions) (_result *DescribeRunIdDeductionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AgentType) {
		query["AgentType"] = request.AgentType
	}

	if !dara.IsNil(request.AgentTypes) {
		query["AgentTypes"] = request.AgentTypes
	}

	if !dara.IsNil(request.AliUid) {
		query["AliUid"] = request.AliUid
	}

	if !dara.IsNil(request.BizType) {
		query["BizType"] = request.BizType
	}

	if !dara.IsNil(request.ConsumeWyId) {
		query["ConsumeWyId"] = request.ConsumeWyId
	}

	if !dara.IsNil(request.ConsumeWyIds) {
		query["ConsumeWyIds"] = request.ConsumeWyIds
	}

	if !dara.IsNil(request.DeductionRequestId) {
		query["DeductionRequestId"] = request.DeductionRequestId
	}

	if !dara.IsNil(request.DeductionTypes) {
		query["DeductionTypes"] = request.DeductionTypes
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.GroupByFields) {
		query["GroupByFields"] = request.GroupByFields
	}

	if !dara.IsNil(request.GroupResourceTypes) {
		query["GroupResourceTypes"] = request.GroupResourceTypes
	}

	if !dara.IsNil(request.GroupSeparator) {
		query["GroupSeparator"] = request.GroupSeparator
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.InstanceIdType) {
		query["InstanceIdType"] = request.InstanceIdType
	}

	if !dara.IsNil(request.InstanceIds) {
		query["InstanceIds"] = request.InstanceIds
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.Model) {
		query["Model"] = request.Model
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.PackageIds) {
		query["PackageIds"] = request.PackageIds
	}

	if !dara.IsNil(request.PageNum) {
		query["PageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.ResourceTypes) {
		query["ResourceTypes"] = request.ResourceTypes
	}

	if !dara.IsNil(request.RunId) {
		query["RunId"] = request.RunId
	}

	if !dara.IsNil(request.RunIdList) {
		query["RunIdList"] = request.RunIdList
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.WyId) {
		query["WyId"] = request.WyId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeRunIdDeductions"),
		Version:     dara.String("2021-12-21"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeRunIdDeductionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries AI credit deductions.
//
// Description:
//
// ## Request description
//
// - This operation supports the GET and POST methods.
//
// - The `periods` parameter is in JSON array format. Each element is a `PeriodParam` object that contains the `periodUnit` and `baseTime` fields.
//
// - The `resourceTypes` parameter is in JSON array format and contains multiple resource type strings.
//
// - The `startTime` and `endTime` parameters are in timestamp format and specify the time range for the query.
//
// - The pagination parameters include `nextToken`, `maxResults`, `pageNo`, and `pageSize`, which are used to control the number of returned results and pagination.
//
// - If the `resourceTypes` parameter contains invalid values or the JSON parsing of the `periods` parameter fails, a `SalesClientException` is thrown.
//
// @param request - DescribeRunIdDeductionsRequest
//
// @return DescribeRunIdDeductionsResponse
func (client *Client) DescribeRunIdDeductions(request *DescribeRunIdDeductionsRequest) (_result *DescribeRunIdDeductionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeRunIdDeductionsResponse{}
	_body, _err := client.DescribeRunIdDeductionsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the attributes of an instance.
//
// @param request - ModifyInstancePropertiesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyInstancePropertiesResponse
func (client *Client) ModifyInstancePropertiesWithOptions(request *ModifyInstancePropertiesRequest, runtime *dara.RuntimeOptions) (_result *ModifyInstancePropertiesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.InstanceIds) {
		query["InstanceIds"] = request.InstanceIds
	}

	if !dara.IsNil(request.Key) {
		query["Key"] = request.Key
	}

	if !dara.IsNil(request.Properties) {
		query["Properties"] = request.Properties
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.Value) {
		query["Value"] = request.Value
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyInstanceProperties"),
		Version:     dara.String("2021-12-21"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyInstancePropertiesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the attributes of an instance.
//
// @param request - ModifyInstancePropertiesRequest
//
// @return ModifyInstancePropertiesResponse
func (client *Client) ModifyInstanceProperties(request *ModifyInstancePropertiesRequest) (_result *ModifyInstancePropertiesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyInstancePropertiesResponse{}
	_body, _err := client.ModifyInstancePropertiesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Sets the credit quota for specified agents.
//
// Description:
//
// ## Request description
//
// You can use this API to set the credit quota for agents of a specific type. Batch configuration for multiple agents is supported.
//
// ### Precautions
//
// - The AgentType parameter specifies the type of agent for which you want to set the quota, such as JVSClaw or OpenClaw.
//
// - The AgentIds parameter is an array that can contain up to 100 agent IDs.
//
// - The CreditQuota parameter specifies the credit quota for each agent.
//
// ### Examples
//
// @param request - SetAgentCreditQuotaRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetAgentCreditQuotaResponse
func (client *Client) SetAgentCreditQuotaWithOptions(request *SetAgentCreditQuotaRequest, runtime *dara.RuntimeOptions) (_result *SetAgentCreditQuotaResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AgentIds) {
		query["AgentIds"] = request.AgentIds
	}

	if !dara.IsNil(request.AgentType) {
		query["AgentType"] = request.AgentType
	}

	if !dara.IsNil(request.BizType) {
		query["BizType"] = request.BizType
	}

	if !dara.IsNil(request.CreditQuota) {
		query["CreditQuota"] = request.CreditQuota
	}

	if !dara.IsNil(request.SceneType) {
		query["SceneType"] = request.SceneType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetAgentCreditQuota"),
		Version:     dara.String("2021-12-21"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetAgentCreditQuotaResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sets the credit quota for specified agents.
//
// Description:
//
// ## Request description
//
// You can use this API to set the credit quota for agents of a specific type. Batch configuration for multiple agents is supported.
//
// ### Precautions
//
// - The AgentType parameter specifies the type of agent for which you want to set the quota, such as JVSClaw or OpenClaw.
//
// - The AgentIds parameter is an array that can contain up to 100 agent IDs.
//
// - The CreditQuota parameter specifies the credit quota for each agent.
//
// ### Examples
//
// @param request - SetAgentCreditQuotaRequest
//
// @return SetAgentCreditQuotaResponse
func (client *Client) SetAgentCreditQuota(request *SetAgentCreditQuotaRequest) (_result *SetAgentCreditQuotaResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SetAgentCreditQuotaResponse{}
	_body, _err := client.SetAgentCreditQuotaWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}
