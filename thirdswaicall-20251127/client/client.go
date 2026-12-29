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
	client.ProductId = dara.String("ThirdswAicall")
	gatewayClient, _err := gatewayclient.NewClient()
	if _err != nil {
		return _err
	}

	client.Spi = gatewayClient
	client.EndpointRule = dara.String("")
	_err = client.CheckConfig(config)
	if _err != nil {
		return _err
	}
	client.Endpoint, _err = client.GetEndpoint(dara.String("thirdswaicall"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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
// 发起实时外呼
//
// @param request - CreateCallOutboundInstantRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateCallOutboundInstantResponse
func (client *Client) CreateCallOutboundInstantWithOptions(request *CreateCallOutboundInstantRequest, runtime *dara.RuntimeOptions) (_result *CreateCallOutboundInstantResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.CalledNumber) {
		body["CalledNumber"] = request.CalledNumber
	}

	if !dara.IsNil(request.CallerNumber) {
		body["CallerNumber"] = request.CallerNumber
	}

	if !dara.IsNil(request.CallerUacAccountId) {
		body["CallerUacAccountId"] = request.CallerUacAccountId
	}

	if !dara.IsNil(request.CurrentWorkspaceCode) {
		body["CurrentWorkspaceCode"] = request.CurrentWorkspaceCode
	}

	if !dara.IsNil(request.CurrentWorkspaceId) {
		body["CurrentWorkspaceId"] = request.CurrentWorkspaceId
	}

	if !dara.IsNil(request.CustomerLineCode) {
		body["CustomerLineCode"] = request.CustomerLineCode
	}

	if !dara.IsNil(request.CustomerName) {
		body["CustomerName"] = request.CustomerName
	}

	if !dara.IsNil(request.EncryptCall) {
		body["EncryptCall"] = request.EncryptCall
	}

	if !dara.IsNil(request.OutBizId) {
		body["OutBizId"] = request.OutBizId
	}

	if !dara.IsNil(request.PromptVariables) {
		body["PromptVariables"] = request.PromptVariables
	}

	if !dara.IsNil(request.TaskId) {
		body["TaskId"] = request.TaskId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateCallOutboundInstant"),
		Version:     dara.String("2025-11-27"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateCallOutboundInstantResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 发起实时外呼
//
// @param request - CreateCallOutboundInstantRequest
//
// @return CreateCallOutboundInstantResponse
func (client *Client) CreateCallOutboundInstant(request *CreateCallOutboundInstantRequest) (_result *CreateCallOutboundInstantResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateCallOutboundInstantResponse{}
	_body, _err := client.CreateCallOutboundInstantWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询当前任务的并发数
//
// @param request - QueryTaskConcurrencyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryTaskConcurrencyResponse
func (client *Client) QueryTaskConcurrencyWithOptions(request *QueryTaskConcurrencyRequest, runtime *dara.RuntimeOptions) (_result *QueryTaskConcurrencyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationCode) {
		body["ApplicationCode"] = request.ApplicationCode
	}

	if !dara.IsNil(request.CallerUacAccountId) {
		body["CallerUacAccountId"] = request.CallerUacAccountId
	}

	if !dara.IsNil(request.CurrentWorkspaceCode) {
		body["CurrentWorkspaceCode"] = request.CurrentWorkspaceCode
	}

	if !dara.IsNil(request.CurrentWorkspaceId) {
		body["CurrentWorkspaceId"] = request.CurrentWorkspaceId
	}

	if !dara.IsNil(request.TaskId) {
		body["TaskId"] = request.TaskId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryTaskConcurrency"),
		Version:     dara.String("2025-11-27"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryTaskConcurrencyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询当前任务的并发数
//
// @param request - QueryTaskConcurrencyRequest
//
// @return QueryTaskConcurrencyResponse
func (client *Client) QueryTaskConcurrency(request *QueryTaskConcurrencyRequest) (_result *QueryTaskConcurrencyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryTaskConcurrencyResponse{}
	_body, _err := client.QueryTaskConcurrencyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 外呼任务通话列表查询
//
// @param tmpReq - ReadOutboundTaskCallListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ReadOutboundTaskCallListResponse
func (client *Client) ReadOutboundTaskCallListWithOptions(tmpReq *ReadOutboundTaskCallListRequest, runtime *dara.RuntimeOptions) (_result *ReadOutboundTaskCallListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ReadOutboundTaskCallListShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.DisplayStatusList) {
		request.DisplayStatusListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.DisplayStatusList, dara.String("DisplayStatusList"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.DurationRangeList) {
		request.DurationRangeListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.DurationRangeList, dara.String("DurationRangeList"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.LabelTags) {
		request.LabelTagsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.LabelTags, dara.String("LabelTags"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.StructuredLabelTags) {
		request.StructuredLabelTagsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.StructuredLabelTags, dara.String("StructuredLabelTags"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.UnconnectedReasonList) {
		request.UnconnectedReasonListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.UnconnectedReasonList, dara.String("UnconnectedReasonList"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CallEndTimeBegin) {
		body["CallEndTimeBegin"] = request.CallEndTimeBegin
	}

	if !dara.IsNil(request.CallEndTimeEnd) {
		body["CallEndTimeEnd"] = request.CallEndTimeEnd
	}

	if !dara.IsNil(request.CallId) {
		body["CallId"] = request.CallId
	}

	if !dara.IsNil(request.CallStartTimeBegin) {
		body["CallStartTimeBegin"] = request.CallStartTimeBegin
	}

	if !dara.IsNil(request.CallStartTimeEnd) {
		body["CallStartTimeEnd"] = request.CallStartTimeEnd
	}

	if !dara.IsNil(request.CallerUacAccountId) {
		body["CallerUacAccountId"] = request.CallerUacAccountId
	}

	if !dara.IsNil(request.Current) {
		body["Current"] = request.Current
	}

	if !dara.IsNil(request.CurrentWorkspaceCode) {
		body["CurrentWorkspaceCode"] = request.CurrentWorkspaceCode
	}

	if !dara.IsNil(request.CurrentWorkspaceId) {
		body["CurrentWorkspaceId"] = request.CurrentWorkspaceId
	}

	if !dara.IsNil(request.CustomerNameOrPhone) {
		body["CustomerNameOrPhone"] = request.CustomerNameOrPhone
	}

	if !dara.IsNil(request.DisplayStatusListShrink) {
		body["DisplayStatusList"] = request.DisplayStatusListShrink
	}

	if !dara.IsNil(request.DurationRangeListShrink) {
		body["DurationRangeList"] = request.DurationRangeListShrink
	}

	if !dara.IsNil(request.LabelTagsShrink) {
		body["LabelTags"] = request.LabelTagsShrink
	}

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.Size) {
		body["Size"] = request.Size
	}

	if !dara.IsNil(request.StructuredLabelTagsShrink) {
		body["StructuredLabelTags"] = request.StructuredLabelTagsShrink
	}

	if !dara.IsNil(request.TaskId) {
		body["TaskId"] = request.TaskId
	}

	if !dara.IsNil(request.UnconnectedReasonListShrink) {
		body["UnconnectedReasonList"] = request.UnconnectedReasonListShrink
	}

	if !dara.IsNil(request.UserId) {
		body["UserId"] = request.UserId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ReadOutboundTaskCallList"),
		Version:     dara.String("2025-11-27"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ReadOutboundTaskCallListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 外呼任务通话列表查询
//
// @param request - ReadOutboundTaskCallListRequest
//
// @return ReadOutboundTaskCallListResponse
func (client *Client) ReadOutboundTaskCallList(request *ReadOutboundTaskCallListRequest) (_result *ReadOutboundTaskCallListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ReadOutboundTaskCallListResponse{}
	_body, _err := client.ReadOutboundTaskCallListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}
