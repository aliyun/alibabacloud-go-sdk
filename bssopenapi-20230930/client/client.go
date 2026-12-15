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
	client.ProductId = dara.String("BssOpenApi")
	gatewayClient, _err := gatewayclient.NewClient()
	if _err != nil {
		return _err
	}

	client.Spi = gatewayClient
	client.EndpointRule = dara.String("regional")
	client.EndpointMap = map[string]*string{
		"cn-hangzhou":                 dara.String("business.aliyuncs.com"),
		"cn-shanghai":                 dara.String("business.aliyuncs.com"),
		"ap-southeast-1":              dara.String("business.ap-southeast-1.aliyuncs.com"),
		"ap-northeast-1":              dara.String("business.ap-southeast-1.aliyuncs.com"),
		"ap-northeast-2":              dara.String("business.ap-southeast-1.aliyuncs.com"),
		"ap-northeast-2-pop":          dara.String("business.ap-southeast-1.aliyuncs.com"),
		"ap-south-1":                  dara.String("business.ap-southeast-1.aliyuncs.com"),
		"ap-southeast-2":              dara.String("business.ap-southeast-1.aliyuncs.com"),
		"ap-southeast-3":              dara.String("business.ap-southeast-1.aliyuncs.com"),
		"ap-southeast-5":              dara.String("business.ap-southeast-1.aliyuncs.com"),
		"cn-beijing":                  dara.String("business.aliyuncs.com"),
		"cn-beijing-finance-1":        dara.String("business.aliyuncs.com"),
		"cn-beijing-finance-pop":      dara.String("business.aliyuncs.com"),
		"cn-beijing-gov-1":            dara.String("business.aliyuncs.com"),
		"cn-beijing-nu16-b01":         dara.String("business.aliyuncs.com"),
		"cn-chengdu":                  dara.String("business.aliyuncs.com"),
		"cn-edge-1":                   dara.String("business.aliyuncs.com"),
		"cn-fujian":                   dara.String("business.aliyuncs.com"),
		"cn-haidian-cm12-c01":         dara.String("business.aliyuncs.com"),
		"cn-hangzhou-bj-b01":          dara.String("business.aliyuncs.com"),
		"cn-hangzhou-finance":         dara.String("business.aliyuncs.com"),
		"cn-hangzhou-internal-prod-1": dara.String("business.aliyuncs.com"),
		"cn-hangzhou-internal-test-1": dara.String("business.aliyuncs.com"),
		"cn-hangzhou-internal-test-2": dara.String("business.aliyuncs.com"),
		"cn-hangzhou-internal-test-3": dara.String("business.aliyuncs.com"),
		"cn-hangzhou-test-306":        dara.String("business.aliyuncs.com"),
		"cn-hongkong":                 dara.String("business.aliyuncs.com"),
		"cn-hongkong-finance-pop":     dara.String("business.aliyuncs.com"),
		"cn-huhehaote":                dara.String("business.aliyuncs.com"),
		"cn-huhehaote-nebula-1":       dara.String("business.aliyuncs.com"),
		"cn-north-2-gov-1":            dara.String("business.aliyuncs.com"),
		"cn-qingdao":                  dara.String("business.aliyuncs.com"),
		"cn-qingdao-nebula":           dara.String("business.aliyuncs.com"),
		"cn-shanghai-et15-b01":        dara.String("business.aliyuncs.com"),
		"cn-shanghai-et2-b01":         dara.String("business.aliyuncs.com"),
		"cn-shanghai-finance-1":       dara.String("business.aliyuncs.com"),
		"cn-shanghai-inner":           dara.String("business.aliyuncs.com"),
		"cn-shanghai-internal-test-1": dara.String("business.aliyuncs.com"),
		"cn-shenzhen":                 dara.String("business.aliyuncs.com"),
		"cn-shenzhen-finance-1":       dara.String("business.aliyuncs.com"),
		"cn-shenzhen-inner":           dara.String("business.aliyuncs.com"),
		"cn-shenzhen-st4-d01":         dara.String("business.aliyuncs.com"),
		"cn-shenzhen-su18-b01":        dara.String("business.aliyuncs.com"),
		"cn-wuhan":                    dara.String("business.aliyuncs.com"),
		"cn-wulanchabu":               dara.String("business.aliyuncs.com"),
		"cn-yushanfang":               dara.String("business.aliyuncs.com"),
		"cn-zhangbei":                 dara.String("business.aliyuncs.com"),
		"cn-zhangbei-na61-b01":        dara.String("business.aliyuncs.com"),
		"cn-zhangjiakou":              dara.String("business.aliyuncs.com"),
		"cn-zhangjiakou-na62-a01":     dara.String("business.aliyuncs.com"),
		"cn-zhengzhou-nebula-1":       dara.String("business.aliyuncs.com"),
		"eu-central-1":                dara.String("business.ap-southeast-1.aliyuncs.com"),
		"eu-west-1":                   dara.String("business.ap-southeast-1.aliyuncs.com"),
		"eu-west-1-oxs":               dara.String("business.ap-southeast-1.aliyuncs.com"),
		"me-east-1":                   dara.String("business.ap-southeast-1.aliyuncs.com"),
		"rus-west-1-pop":              dara.String("business.ap-southeast-1.aliyuncs.com"),
		"us-east-1":                   dara.String("business.ap-southeast-1.aliyuncs.com"),
		"us-west-1":                   dara.String("business.ap-southeast-1.aliyuncs.com"),
	}
	_err = client.CheckConfig(config)
	if _err != nil {
		return _err
	}
	client.Endpoint, _err = client.GetEndpoint(dara.String("bssopenapi"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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
// 添加优惠券抵扣标签
//
// @param tmpReq - AddCouponDeductTagRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddCouponDeductTagResponse
func (client *Client) AddCouponDeductTagWithOptions(tmpReq *AddCouponDeductTagRequest, runtime *dara.RuntimeOptions) (_result *AddCouponDeductTagResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &AddCouponDeductTagShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.EcIdAccountIds) {
		request.EcIdAccountIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.EcIdAccountIds, dara.String("EcIdAccountIds"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Tags) {
		request.TagsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Tags, dara.String("Tags"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CouponId) {
		query["CouponId"] = request.CouponId
	}

	if !dara.IsNil(request.EcIdAccountIdsShrink) {
		query["EcIdAccountIds"] = request.EcIdAccountIdsShrink
	}

	if !dara.IsNil(request.Nbid) {
		query["Nbid"] = request.Nbid
	}

	if !dara.IsNil(request.TagsShrink) {
		query["Tags"] = request.TagsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddCouponDeductTag"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddCouponDeductTagResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 添加优惠券抵扣标签
//
// @param request - AddCouponDeductTagRequest
//
// @return AddCouponDeductTagResponse
func (client *Client) AddCouponDeductTag(request *AddCouponDeductTagRequest) (_result *AddCouponDeductTagResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddCouponDeductTagResponse{}
	_body, _err := client.AddCouponDeductTagWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 席位新增
//
// @param request - AddCreditSeatsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddCreditSeatsResponse
func (client *Client) AddCreditSeatsWithOptions(request *AddCreditSeatsRequest, runtime *dara.RuntimeOptions) (_result *AddCreditSeatsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.Configs) {
		query["Configs"] = request.Configs
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.ProductType) {
		query["ProductType"] = request.ProductType
	}

	if !dara.IsNil(request.Seats) {
		query["Seats"] = request.Seats
	}

	if !dara.IsNil(request.SubscriptionType) {
		query["SubscriptionType"] = request.SubscriptionType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddCreditSeats"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddCreditSeatsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 席位新增
//
// @param request - AddCreditSeatsRequest
//
// @return AddCreditSeatsResponse
func (client *Client) AddCreditSeats(request *AddCreditSeatsRequest) (_result *AddCreditSeatsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddCreditSeatsResponse{}
	_body, _err := client.AddCreditSeatsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Allocates resource instances (instance-based and attached-resource-based) from a source cost center to a destination cost center.
//
// @param tmpReq - AllocateCostCenterResourceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AllocateCostCenterResourceResponse
func (client *Client) AllocateCostCenterResourceWithOptions(tmpReq *AllocateCostCenterResourceRequest, runtime *dara.RuntimeOptions) (_result *AllocateCostCenterResourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &AllocateCostCenterResourceShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ResourceInstanceList) {
		request.ResourceInstanceListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ResourceInstanceList, dara.String("ResourceInstanceList"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.Nbid) {
		query["Nbid"] = request.Nbid
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.FromCostCenterId) {
		body["FromCostCenterId"] = request.FromCostCenterId
	}

	if !dara.IsNil(request.FromOwnerAccountId) {
		body["FromOwnerAccountId"] = request.FromOwnerAccountId
	}

	if !dara.IsNil(request.ResourceInstanceListShrink) {
		body["ResourceInstanceList"] = request.ResourceInstanceListShrink
	}

	if !dara.IsNil(request.ToCostCenterId) {
		body["ToCostCenterId"] = request.ToCostCenterId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AllocateCostCenterResource"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AllocateCostCenterResourceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Allocates resource instances (instance-based and attached-resource-based) from a source cost center to a destination cost center.
//
// @param request - AllocateCostCenterResourceRequest
//
// @return AllocateCostCenterResourceResponse
func (client *Client) AllocateCostCenterResource(request *AllocateCostCenterResourceRequest) (_result *AllocateCostCenterResourceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AllocateCostCenterResourceResponse{}
	_body, _err := client.AllocateCostCenterResourceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Cancels the low balance alert for a fund account.
//
// Description:
//
// Cancels the low balance alert for a fund account.
//
// @param request - CancelFundAccountLowAvailableAmountAlarmRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CancelFundAccountLowAvailableAmountAlarmResponse
func (client *Client) CancelFundAccountLowAvailableAmountAlarmWithOptions(request *CancelFundAccountLowAvailableAmountAlarmRequest, runtime *dara.RuntimeOptions) (_result *CancelFundAccountLowAvailableAmountAlarmResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.FundAccountId) {
		body["FundAccountId"] = request.FundAccountId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CancelFundAccountLowAvailableAmountAlarm"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CancelFundAccountLowAvailableAmountAlarmResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Cancels the low balance alert for a fund account.
//
// Description:
//
// Cancels the low balance alert for a fund account.
//
// @param request - CancelFundAccountLowAvailableAmountAlarmRequest
//
// @return CancelFundAccountLowAvailableAmountAlarmResponse
func (client *Client) CancelFundAccountLowAvailableAmountAlarm(request *CancelFundAccountLowAvailableAmountAlarmRequest) (_result *CancelFundAccountLowAvailableAmountAlarmResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CancelFundAccountLowAvailableAmountAlarmResponse{}
	_body, _err := client.CancelFundAccountLowAvailableAmountAlarmWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 提货券账户检查是否存在
//
// @param request - CheckAccountExistRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CheckAccountExistResponse
func (client *Client) CheckAccountExistWithOptions(request *CheckAccountExistRequest, runtime *dara.RuntimeOptions) (_result *CheckAccountExistResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EcIdAccountIds) {
		query["EcIdAccountIds"] = request.EcIdAccountIds
	}

	if !dara.IsNil(request.Nbid) {
		query["Nbid"] = request.Nbid
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ToUserType) {
		body["ToUserType"] = request.ToUserType
	}

	if !dara.IsNil(request.TransferAccount) {
		body["TransferAccount"] = request.TransferAccount
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CheckAccountExist"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CheckAccountExistResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 提货券账户检查是否存在
//
// @param request - CheckAccountExistRequest
//
// @return CheckAccountExistResponse
func (client *Client) CheckAccountExist(request *CheckAccountExistRequest) (_result *CheckAccountExistResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CheckAccountExistResponse{}
	_body, _err := client.CheckAccountExistWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates cost centers.
//
// Description:
//
// Creates one or more cost centers.
//
// @param tmpReq - CreateCostCenterRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateCostCenterResponse
func (client *Client) CreateCostCenterWithOptions(tmpReq *CreateCostCenterRequest, runtime *dara.RuntimeOptions) (_result *CreateCostCenterResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateCostCenterShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CostCenterEntityList) {
		request.CostCenterEntityListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CostCenterEntityList, dara.String("CostCenterEntityList"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CostCenterEntityListShrink) {
		query["CostCenterEntityList"] = request.CostCenterEntityListShrink
	}

	if !dara.IsNil(request.Nbid) {
		query["Nbid"] = request.Nbid
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateCostCenter"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateCostCenterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates cost centers.
//
// Description:
//
// Creates one or more cost centers.
//
// @param request - CreateCostCenterRequest
//
// @return CreateCostCenterResponse
func (client *Client) CreateCostCenter(request *CreateCostCenterRequest) (_result *CreateCostCenterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateCostCenterResponse{}
	_body, _err := client.CreateCostCenterWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an automatic allocation rule for a financial unit.
//
// @param tmpReq - CreateCostCenterRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateCostCenterRuleResponse
func (client *Client) CreateCostCenterRuleWithOptions(tmpReq *CreateCostCenterRuleRequest, runtime *dara.RuntimeOptions) (_result *CreateCostCenterRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateCostCenterRuleShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.FilterExpression) {
		request.FilterExpressionShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.FilterExpression, dara.String("FilterExpression"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.FilterExpressionShrink) {
		query["FilterExpression"] = request.FilterExpressionShrink
	}

	if !dara.IsNil(request.Nbid) {
		query["Nbid"] = request.Nbid
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CostCenterId) {
		body["CostCenterId"] = request.CostCenterId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateCostCenterRule"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateCostCenterRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an automatic allocation rule for a financial unit.
//
// @param request - CreateCostCenterRuleRequest
//
// @return CreateCostCenterRuleResponse
func (client *Client) CreateCostCenterRule(request *CreateCostCenterRuleRequest) (_result *CreateCostCenterRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateCostCenterRuleResponse{}
	_body, _err := client.CreateCostCenterRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 创建坐席
//
// @param request - CreateCreditSeatRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateCreditSeatResponse
func (client *Client) CreateCreditSeatWithOptions(request *CreateCreditSeatRequest, runtime *dara.RuntimeOptions) (_result *CreateCreditSeatResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AutoRenew) {
		query["AutoRenew"] = request.AutoRenew
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.Period) {
		query["Period"] = request.Period
	}

	if !dara.IsNil(request.PeriodUnit) {
		query["PeriodUnit"] = request.PeriodUnit
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.ProductType) {
		query["ProductType"] = request.ProductType
	}

	if !dara.IsNil(request.SubscriptionConfigs) {
		query["SubscriptionConfigs"] = request.SubscriptionConfigs
	}

	if !dara.IsNil(request.SubscriptionType) {
		query["SubscriptionType"] = request.SubscriptionType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateCreditSeat"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateCreditSeatResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 创建坐席
//
// @param request - CreateCreditSeatRequest
//
// @return CreateCreditSeatResponse
func (client *Client) CreateCreditSeat(request *CreateCreditSeatRequest) (_result *CreateCreditSeatResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateCreditSeatResponse{}
	_body, _err := client.CreateCreditSeatWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates the payment relationship for a fund account.
//
// @param tmpReq - CreateFundAccountPayRelationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateFundAccountPayRelationResponse
func (client *Client) CreateFundAccountPayRelationWithOptions(tmpReq *CreateFundAccountPayRelationRequest, runtime *dara.RuntimeOptions) (_result *CreateFundAccountPayRelationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateFundAccountPayRelationShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.EcIdAccountIds) {
		request.EcIdAccountIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.EcIdAccountIds, dara.String("EcIdAccountIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.EcIdAccountIdsShrink) {
		query["EcIdAccountIds"] = request.EcIdAccountIdsShrink
	}

	if !dara.IsNil(request.Nbid) {
		query["Nbid"] = request.Nbid
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.FundAccountId) {
		body["FundAccountId"] = request.FundAccountId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateFundAccountPayRelation"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateFundAccountPayRelationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates the payment relationship for a fund account.
//
// @param request - CreateFundAccountPayRelationRequest
//
// @return CreateFundAccountPayRelationResponse
func (client *Client) CreateFundAccountPayRelation(request *CreateFundAccountPayRelationRequest) (_result *CreateFundAccountPayRelationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateFundAccountPayRelationResponse{}
	_body, _err := client.CreateFundAccountPayRelationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a fund allocation or revocation for an account.
//
// @param request - CreateFundAccountTransferRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateFundAccountTransferResponse
func (client *Client) CreateFundAccountTransferWithOptions(request *CreateFundAccountTransferRequest, runtime *dara.RuntimeOptions) (_result *CreateFundAccountTransferResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Amount) {
		body["Amount"] = request.Amount
	}

	if !dara.IsNil(request.Currency) {
		body["Currency"] = request.Currency
	}

	if !dara.IsNil(request.FinanceType) {
		body["FinanceType"] = request.FinanceType
	}

	if !dara.IsNil(request.FromFundAccountId) {
		body["FromFundAccountId"] = request.FromFundAccountId
	}

	if !dara.IsNil(request.Remark) {
		body["Remark"] = request.Remark
	}

	if !dara.IsNil(request.ToFundAccountId) {
		body["ToFundAccountId"] = request.ToFundAccountId
	}

	if !dara.IsNil(request.TransferType) {
		body["TransferType"] = request.TransferType
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateFundAccountTransfer"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateFundAccountTransferResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a fund allocation or revocation for an account.
//
// @param request - CreateFundAccountTransferRequest
//
// @return CreateFundAccountTransferResponse
func (client *Client) CreateFundAccountTransfer(request *CreateFundAccountTransferRequest) (_result *CreateFundAccountTransferResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateFundAccountTransferResponse{}
	_body, _err := client.CreateFundAccountTransferWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Applies for an invoice.
//
// @param tmpReq - CreateInvoiceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateInvoiceResponse
func (client *Client) CreateInvoiceWithOptions(tmpReq *CreateInvoiceRequest, runtime *dara.RuntimeOptions) (_result *CreateInvoiceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateInvoiceShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.EcIdAccountIds) {
		request.EcIdAccountIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.EcIdAccountIds, dara.String("EcIdAccountIds"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.InvoiceCandidateIds) {
		request.InvoiceCandidateIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.InvoiceCandidateIds, dara.String("InvoiceCandidateIds"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.RecipientEmails) {
		request.RecipientEmailsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.RecipientEmails, dara.String("RecipientEmails"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.Amount) {
		query["Amount"] = request.Amount
	}

	if !dara.IsNil(request.EcIdAccountIdsShrink) {
		query["EcIdAccountIds"] = request.EcIdAccountIdsShrink
	}

	if !dara.IsNil(request.InvoiceCandidateIdsShrink) {
		query["InvoiceCandidateIds"] = request.InvoiceCandidateIdsShrink
	}

	if !dara.IsNil(request.InvoiceMode) {
		query["InvoiceMode"] = request.InvoiceMode
	}

	if !dara.IsNil(request.InvoiceRemark) {
		query["InvoiceRemark"] = request.InvoiceRemark
	}

	if !dara.IsNil(request.InvoiceTitleId) {
		query["InvoiceTitleId"] = request.InvoiceTitleId
	}

	if !dara.IsNil(request.InvoiceType) {
		query["InvoiceType"] = request.InvoiceType
	}

	if !dara.IsNil(request.Nbid) {
		query["Nbid"] = request.Nbid
	}

	if !dara.IsNil(request.RecipientEmailsShrink) {
		query["RecipientEmails"] = request.RecipientEmailsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateInvoice"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateInvoiceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Applies for an invoice.
//
// @param request - CreateInvoiceRequest
//
// @return CreateInvoiceResponse
func (client *Client) CreateInvoice(request *CreateInvoiceRequest) (_result *CreateInvoiceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateInvoiceResponse{}
	_body, _err := client.CreateInvoiceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a billing report subscription.
//
// Description:
//
// When you call this operation, note the following items:
//
// - You can subscribe to only one type of billing file at a time.
//
// - Except for monthly billing PDF files, starting from the day after the subscription is created, a billing file that contains all detailed data from the beginning of the current month to the current day is pushed every day. A full billing file for the entire previous billing cycle is pushed before the 4th day of each month.
//
// - Monthly billing PDF files for the previous month are pushed before the 4th day of each month.
//
// - Billing files generated on a daily basis may be delayed. Delayed billing files are pushed on the day after they are generated, and may also include billing files that were delayed and generated on the previous day. Pull the full files for the previous month at the beginning of each month.
//
// > Apply for permissions by following the instructions in [Billing subscription](https://www.alibabacloud.com/help/en/user-center/user-guide/billing-subscription).
//
// - This subscription and the billing subscription feature in Expenses and Costs are the same feature, and subscriptions are interoperable.
//
// - When you subscribe to a directory under a bucket, make sure that the directory naming conventions are met:
//
//   - Do not use emojis. Use valid UTF-8 characters.
//
//   - Use forward slashes (/) to separate paths and quickly create subdirectories. Do not start a path with a forward slash (/) or a backslash (\\), and do not use consecutive forward slashes.
//
//   - Do not use subdirectories named `..`.
//
//   - Limit the total length to 1 to 254 characters.
//
// - File names:
//
//   - Example: **consumeDetailBillV2*	- (billing item details)
//
//   - Format of the file name pushed every day: `{Account UID}_{Site ID}_{Billing type}_{YYYYMM|YYYYMMDD}`. Example: `169**_2688801000001_consumeDetailBillV2_20190312`.
//
//   - Format of the complete file name pushed at the beginning of the next month: `{Account UID}_{Site ID}_{Billing type}_{YYYYMM|YYYYMM}`. Example: `169**_2688801000001_consumeDetailBillV2_201903`.
//
// - Monthly billing PDF files are in the .pdf format, and other files are in the .csv format. When the data volume is large, the system automatically splits an exported bill into multiple files and compresses them into one or more ZIP files. The ZIP file names follow the same format.
//
// @param request - CreateReportDefinitionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateReportDefinitionResponse
func (client *Client) CreateReportDefinitionWithOptions(request *CreateReportDefinitionRequest, runtime *dara.RuntimeOptions) (_result *CreateReportDefinitionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BeginBillingCycle) {
		query["BeginBillingCycle"] = request.BeginBillingCycle
	}

	if !dara.IsNil(request.IncludeMembers) {
		query["IncludeMembers"] = request.IncludeMembers
	}

	if !dara.IsNil(request.Nbid) {
		query["Nbid"] = request.Nbid
	}

	if !dara.IsNil(request.NotSendOnNoData) {
		query["NotSendOnNoData"] = request.NotSendOnNoData
	}

	if !dara.IsNil(request.OssBucketName) {
		query["OssBucketName"] = request.OssBucketName
	}

	if !dara.IsNil(request.OssBucketOwnerAccountId) {
		query["OssBucketOwnerAccountId"] = request.OssBucketOwnerAccountId
	}

	if !dara.IsNil(request.OssBucketPath) {
		query["OssBucketPath"] = request.OssBucketPath
	}

	if !dara.IsNil(request.ReportType) {
		query["ReportType"] = request.ReportType
	}

	if !dara.IsNil(request.SendWithAttach) {
		query["SendWithAttach"] = request.SendWithAttach
	}

	if !dara.IsNil(request.SplitFileOnUserId) {
		query["SplitFileOnUserId"] = request.SplitFileOnUserId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.McProject) {
		body["McProject"] = request.McProject
	}

	if !dara.IsNil(request.McTableName) {
		body["McTableName"] = request.McTableName
	}

	if !dara.IsNil(request.ReportSourceType) {
		body["ReportSourceType"] = request.ReportSourceType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateReportDefinition"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateReportDefinitionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a billing report subscription.
//
// Description:
//
// When you call this operation, note the following items:
//
// - You can subscribe to only one type of billing file at a time.
//
// - Except for monthly billing PDF files, starting from the day after the subscription is created, a billing file that contains all detailed data from the beginning of the current month to the current day is pushed every day. A full billing file for the entire previous billing cycle is pushed before the 4th day of each month.
//
// - Monthly billing PDF files for the previous month are pushed before the 4th day of each month.
//
// - Billing files generated on a daily basis may be delayed. Delayed billing files are pushed on the day after they are generated, and may also include billing files that were delayed and generated on the previous day. Pull the full files for the previous month at the beginning of each month.
//
// > Apply for permissions by following the instructions in [Billing subscription](https://www.alibabacloud.com/help/en/user-center/user-guide/billing-subscription).
//
// - This subscription and the billing subscription feature in Expenses and Costs are the same feature, and subscriptions are interoperable.
//
// - When you subscribe to a directory under a bucket, make sure that the directory naming conventions are met:
//
//   - Do not use emojis. Use valid UTF-8 characters.
//
//   - Use forward slashes (/) to separate paths and quickly create subdirectories. Do not start a path with a forward slash (/) or a backslash (\\), and do not use consecutive forward slashes.
//
//   - Do not use subdirectories named `..`.
//
//   - Limit the total length to 1 to 254 characters.
//
// - File names:
//
//   - Example: **consumeDetailBillV2*	- (billing item details)
//
//   - Format of the file name pushed every day: `{Account UID}_{Site ID}_{Billing type}_{YYYYMM|YYYYMMDD}`. Example: `169**_2688801000001_consumeDetailBillV2_20190312`.
//
//   - Format of the complete file name pushed at the beginning of the next month: `{Account UID}_{Site ID}_{Billing type}_{YYYYMM|YYYYMM}`. Example: `169**_2688801000001_consumeDetailBillV2_201903`.
//
// - Monthly billing PDF files are in the .pdf format, and other files are in the .csv format. When the data volume is large, the system automatically splits an exported bill into multiple files and compresses them into one or more ZIP files. The ZIP file names follow the same format.
//
// @param request - CreateReportDefinitionRequest
//
// @return CreateReportDefinitionResponse
func (client *Client) CreateReportDefinition(request *CreateReportDefinitionRequest) (_result *CreateReportDefinitionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateReportDefinitionResponse{}
	_body, _err := client.CreateReportDefinitionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a cost center.
//
// Description:
//
// This operation is in canary release and is available only to specific whitelisted users. Calling this operation too frequently may cause performance issues such as response timeouts.
//
// @param request - DeleteCostCenterRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteCostCenterResponse
func (client *Client) DeleteCostCenterWithOptions(request *DeleteCostCenterRequest, runtime *dara.RuntimeOptions) (_result *DeleteCostCenterResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CostCenterId) {
		query["CostCenterId"] = request.CostCenterId
	}

	if !dara.IsNil(request.Nbid) {
		query["Nbid"] = request.Nbid
	}

	if !dara.IsNil(request.OwnerAccountId) {
		query["OwnerAccountId"] = request.OwnerAccountId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteCostCenter"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteCostCenterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a cost center.
//
// Description:
//
// This operation is in canary release and is available only to specific whitelisted users. Calling this operation too frequently may cause performance issues such as response timeouts.
//
// @param request - DeleteCostCenterRequest
//
// @return DeleteCostCenterResponse
func (client *Client) DeleteCostCenter(request *DeleteCostCenterRequest) (_result *DeleteCostCenterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteCostCenterResponse{}
	_body, _err := client.DeleteCostCenterWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an automatic allocation rule for a cost center.
//
// Description:
//
// This API is in canary release and is available only to specific whitelisted users. Calling this API too frequently may cause performance issues such as response timeouts.
//
// @param tmpReq - DeleteCostCenterRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteCostCenterRuleResponse
func (client *Client) DeleteCostCenterRuleWithOptions(tmpReq *DeleteCostCenterRuleRequest, runtime *dara.RuntimeOptions) (_result *DeleteCostCenterRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DeleteCostCenterRuleShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.FilterExpression) {
		request.FilterExpressionShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.FilterExpression, dara.String("FilterExpression"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.FilterExpressionShrink) {
		query["FilterExpression"] = request.FilterExpressionShrink
	}

	if !dara.IsNil(request.Nbid) {
		query["Nbid"] = request.Nbid
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CostCenterId) {
		body["CostCenterId"] = request.CostCenterId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteCostCenterRule"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteCostCenterRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an automatic allocation rule for a cost center.
//
// Description:
//
// This API is in canary release and is available only to specific whitelisted users. Calling this API too frequently may cause performance issues such as response timeouts.
//
// @param request - DeleteCostCenterRuleRequest
//
// @return DeleteCostCenterRuleResponse
func (client *Client) DeleteCostCenterRule(request *DeleteCostCenterRuleRequest) (_result *DeleteCostCenterRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteCostCenterRuleResponse{}
	_body, _err := client.DeleteCostCenterRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 删除优惠券的抵扣标签
//
// @param tmpReq - DeleteCouponDeductTagRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteCouponDeductTagResponse
func (client *Client) DeleteCouponDeductTagWithOptions(tmpReq *DeleteCouponDeductTagRequest, runtime *dara.RuntimeOptions) (_result *DeleteCouponDeductTagResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DeleteCouponDeductTagShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.EcIdAccountIds) {
		request.EcIdAccountIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.EcIdAccountIds, dara.String("EcIdAccountIds"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.TagKeys) {
		request.TagKeysShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TagKeys, dara.String("TagKeys"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CouponId) {
		query["CouponId"] = request.CouponId
	}

	if !dara.IsNil(request.EcIdAccountIdsShrink) {
		query["EcIdAccountIds"] = request.EcIdAccountIdsShrink
	}

	if !dara.IsNil(request.Nbid) {
		query["Nbid"] = request.Nbid
	}

	if !dara.IsNil(request.TagKeysShrink) {
		query["TagKeys"] = request.TagKeysShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteCouponDeductTag"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteCouponDeductTagResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 删除优惠券的抵扣标签
//
// @param request - DeleteCouponDeductTagRequest
//
// @return DeleteCouponDeductTagResponse
func (client *Client) DeleteCouponDeductTag(request *DeleteCouponDeductTagRequest) (_result *DeleteCouponDeductTagResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteCouponDeductTagResponse{}
	_body, _err := client.DeleteCouponDeductTagWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a bill report export subscription.
//
// @param request - DeleteReportDefinitionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteReportDefinitionResponse
func (client *Client) DeleteReportDefinitionWithOptions(request *DeleteReportDefinitionRequest, runtime *dara.RuntimeOptions) (_result *DeleteReportDefinitionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Nbid) {
		query["Nbid"] = request.Nbid
	}

	if !dara.IsNil(request.ReportTaskId) {
		query["ReportTaskId"] = request.ReportTaskId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteReportDefinition"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteReportDefinitionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a bill report export subscription.
//
// @param request - DeleteReportDefinitionRequest
//
// @return DeleteReportDefinitionResponse
func (client *Client) DeleteReportDefinition(request *DeleteReportDefinitionRequest) (_result *DeleteReportDefinitionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteReportDefinitionResponse{}
	_body, _err := client.DeleteReportDefinitionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of coupons.
//
// @param tmpReq - DescribeCouponRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeCouponResponse
func (client *Client) DescribeCouponWithOptions(tmpReq *DescribeCouponRequest, runtime *dara.RuntimeOptions) (_result *DescribeCouponResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DescribeCouponShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CouponTemplateIdList) {
		request.CouponTemplateIdListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CouponTemplateIdList, dara.String("CouponTemplateIdList"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.EcIdAccountIds) {
		request.EcIdAccountIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.EcIdAccountIds, dara.String("EcIdAccountIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CouponId) {
		query["CouponId"] = request.CouponId
	}

	if !dara.IsNil(request.CouponNo) {
		query["CouponNo"] = request.CouponNo
	}

	if !dara.IsNil(request.CouponTemplateIdListShrink) {
		query["CouponTemplateIdList"] = request.CouponTemplateIdListShrink
	}

	if !dara.IsNil(request.CouponType) {
		query["CouponType"] = request.CouponType
	}

	if !dara.IsNil(request.CurrentPage) {
		query["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.EcIdAccountIdsShrink) {
		query["EcIdAccountIds"] = request.EcIdAccountIdsShrink
	}

	if !dara.IsNil(request.EffectiveEndTime) {
		query["EffectiveEndTime"] = request.EffectiveEndTime
	}

	if !dara.IsNil(request.EffectiveStartTime) {
		query["EffectiveStartTime"] = request.EffectiveStartTime
	}

	if !dara.IsNil(request.ExpireEndDate) {
		query["ExpireEndDate"] = request.ExpireEndDate
	}

	if !dara.IsNil(request.ExpireStartDate) {
		query["ExpireStartDate"] = request.ExpireStartDate
	}

	if !dara.IsNil(request.IncludeShare) {
		query["IncludeShare"] = request.IncludeShare
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.Nbid) {
		query["Nbid"] = request.Nbid
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeCoupon"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeCouponResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of coupons.
//
// @param request - DescribeCouponRequest
//
// @return DescribeCouponResponse
func (client *Client) DescribeCoupon(request *DescribeCouponRequest) (_result *DescribeCouponResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeCouponResponse{}
	_body, _err := client.DescribeCouponWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the products available for a coupon.
//
// @param tmpReq - DescribeCouponItemListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeCouponItemListResponse
func (client *Client) DescribeCouponItemListWithOptions(tmpReq *DescribeCouponItemListRequest, runtime *dara.RuntimeOptions) (_result *DescribeCouponItemListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DescribeCouponItemListShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.EcIdAccountIds) {
		request.EcIdAccountIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.EcIdAccountIds, dara.String("EcIdAccountIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CouponId) {
		query["CouponId"] = request.CouponId
	}

	if !dara.IsNil(request.CurrentPage) {
		query["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.EcIdAccountIdsShrink) {
		query["EcIdAccountIds"] = request.EcIdAccountIdsShrink
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.Nbid) {
		query["Nbid"] = request.Nbid
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeCouponItemList"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeCouponItemListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the products available for a coupon.
//
// @param request - DescribeCouponItemListRequest
//
// @return DescribeCouponItemListResponse
func (client *Client) DescribeCouponItemList(request *DescribeCouponItemListRequest) (_result *DescribeCouponItemListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeCouponItemListResponse{}
	_body, _err := client.DescribeCouponItemListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the deduction records of resource plans.
//
// @param tmpReq - DescribeDeductLogsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDeductLogsResponse
func (client *Client) DescribeDeductLogsWithOptions(tmpReq *DescribeDeductLogsRequest, runtime *dara.RuntimeOptions) (_result *DescribeDeductLogsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DescribeDeductLogsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.EcIdAccountIds) {
		request.EcIdAccountIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.EcIdAccountIds, dara.String("EcIdAccountIds"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.RelationAccountIds) {
		request.RelationAccountIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.RelationAccountIds, dara.String("RelationAccountIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.BillInstanceId) {
		query["BillInstanceId"] = request.BillInstanceId
	}

	if !dara.IsNil(request.EcIdAccountIdsShrink) {
		query["EcIdAccountIds"] = request.EcIdAccountIdsShrink
	}

	if !dara.IsNil(request.Nbid) {
		query["Nbid"] = request.Nbid
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.BillingCommodityCode) {
		body["BillingCommodityCode"] = request.BillingCommodityCode
	}

	if !dara.IsNil(request.BillingEndTime) {
		body["BillingEndTime"] = request.BillingEndTime
	}

	if !dara.IsNil(request.BillingStartTime) {
		body["BillingStartTime"] = request.BillingStartTime
	}

	if !dara.IsNil(request.CommodityCode) {
		body["CommodityCode"] = request.CommodityCode
	}

	if !dara.IsNil(request.Group) {
		body["Group"] = request.Group
	}

	if !dara.IsNil(request.InstanceId) {
		body["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.PageNum) {
		body["PageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RelationAccountIdsShrink) {
		body["RelationAccountIds"] = request.RelationAccountIdsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDeductLogs"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDeductLogsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the deduction records of resource plans.
//
// @param request - DescribeDeductLogsRequest
//
// @return DescribeDeductLogsResponse
func (client *Client) DescribeDeductLogs(request *DescribeDeductLogsRequest) (_result *DescribeDeductLogsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDeductLogsResponse{}
	_body, _err := client.DescribeDeductLogsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries resource plan instances.
//
// @param tmpReq - DescribeFrInstancesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeFrInstancesResponse
func (client *Client) DescribeFrInstancesWithOptions(tmpReq *DescribeFrInstancesRequest, runtime *dara.RuntimeOptions) (_result *DescribeFrInstancesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DescribeFrInstancesShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.EcIdAccountIds) {
		request.EcIdAccountIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.EcIdAccountIds, dara.String("EcIdAccountIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.EcIdAccountIdsShrink) {
		query["EcIdAccountIds"] = request.EcIdAccountIdsShrink
	}

	if !dara.IsNil(request.InstanceTag) {
		query["InstanceTag"] = request.InstanceTag
	}

	if !dara.IsNil(request.Nbid) {
		query["Nbid"] = request.Nbid
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CapacityType) {
		body["CapacityType"] = request.CapacityType
	}

	if !dara.IsNil(request.CommodityCode) {
		body["CommodityCode"] = request.CommodityCode
	}

	if !dara.IsNil(request.CycleType) {
		body["CycleType"] = request.CycleType
	}

	if !dara.IsNil(request.EndTime) {
		body["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.Group) {
		body["Group"] = request.Group
	}

	if !dara.IsNil(request.InstanceId) {
		body["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.PageNum) {
		body["PageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ProductCode) {
		body["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.SortField) {
		body["SortField"] = request.SortField
	}

	if !dara.IsNil(request.SortRule) {
		body["SortRule"] = request.SortRule
	}

	if !dara.IsNil(request.Spec) {
		body["Spec"] = request.Spec
	}

	if !dara.IsNil(request.StartTime) {
		body["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.Status) {
		body["Status"] = request.Status
	}

	if !dara.IsNil(request.TemplateCode) {
		body["TemplateCode"] = request.TemplateCode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeFrInstances"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeFrInstancesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries resource plan instances.
//
// @param request - DescribeFrInstancesRequest
//
// @return DescribeFrInstancesResponse
func (client *Client) DescribeFrInstances(request *DescribeFrInstancesRequest) (_result *DescribeFrInstancesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeFrInstancesResponse{}
	_body, _err := client.DescribeFrInstancesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 获取客户使用SPN的概述信息
//
// @param tmpReq - DescribeUserSpnSummaryInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeUserSpnSummaryInfoResponse
func (client *Client) DescribeUserSpnSummaryInfoWithOptions(tmpReq *DescribeUserSpnSummaryInfoRequest, runtime *dara.RuntimeOptions) (_result *DescribeUserSpnSummaryInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DescribeUserSpnSummaryInfoShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.EcIdAccountIds) {
		request.EcIdAccountIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.EcIdAccountIds, dara.String("EcIdAccountIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.EcIdAccountIdsShrink) {
		query["EcIdAccountIds"] = request.EcIdAccountIdsShrink
	}

	if !dara.IsNil(request.Nbid) {
		query["Nbid"] = request.Nbid
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeUserSpnSummaryInfo"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeUserSpnSummaryInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 获取客户使用SPN的概述信息
//
// @param request - DescribeUserSpnSummaryInfoRequest
//
// @return DescribeUserSpnSummaryInfoResponse
func (client *Client) DescribeUserSpnSummaryInfo(request *DescribeUserSpnSummaryInfoRequest) (_result *DescribeUserSpnSummaryInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeUserSpnSummaryInfoResponse{}
	_body, _err := client.DescribeUserSpnSummaryInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// # Query available balance of fund account
//
// @param request - GetFundAccountAvailableAmountRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetFundAccountAvailableAmountResponse
func (client *Client) GetFundAccountAvailableAmountWithOptions(request *GetFundAccountAvailableAmountRequest, runtime *dara.RuntimeOptions) (_result *GetFundAccountAvailableAmountResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.FundAccountId) {
		body["FundAccountId"] = request.FundAccountId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetFundAccountAvailableAmount"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetFundAccountAvailableAmountResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// # Query available balance of fund account
//
// @param request - GetFundAccountAvailableAmountRequest
//
// @return GetFundAccountAvailableAmountResponse
func (client *Client) GetFundAccountAvailableAmount(request *GetFundAccountAvailableAmountRequest) (_result *GetFundAccountAvailableAmountResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetFundAccountAvailableAmountResponse{}
	_body, _err := client.GetFundAccountAvailableAmountWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// # Query allocatable credit limit of a fund account
//
// @param request - GetFundAccountCanAllocateCreditAmountRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetFundAccountCanAllocateCreditAmountResponse
func (client *Client) GetFundAccountCanAllocateCreditAmountWithOptions(request *GetFundAccountCanAllocateCreditAmountRequest, runtime *dara.RuntimeOptions) (_result *GetFundAccountCanAllocateCreditAmountResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.FundAccountId) {
		body["FundAccountId"] = request.FundAccountId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetFundAccountCanAllocateCreditAmount"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetFundAccountCanAllocateCreditAmountResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// # Query allocatable credit limit of a fund account
//
// @param request - GetFundAccountCanAllocateCreditAmountRequest
//
// @return GetFundAccountCanAllocateCreditAmountResponse
func (client *Client) GetFundAccountCanAllocateCreditAmount(request *GetFundAccountCanAllocateCreditAmountRequest) (_result *GetFundAccountCanAllocateCreditAmountResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetFundAccountCanAllocateCreditAmountResponse{}
	_body, _err := client.GetFundAccountCanAllocateCreditAmountWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the reclaimable amount of a fund account.
//
// @param request - GetFundAccountCanRecycleAmountRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetFundAccountCanRecycleAmountResponse
func (client *Client) GetFundAccountCanRecycleAmountWithOptions(request *GetFundAccountCanRecycleAmountRequest, runtime *dara.RuntimeOptions) (_result *GetFundAccountCanRecycleAmountResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Currency) {
		body["Currency"] = request.Currency
	}

	if !dara.IsNil(request.RecycleFromFundAccountId) {
		body["RecycleFromFundAccountId"] = request.RecycleFromFundAccountId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetFundAccountCanRecycleAmount"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetFundAccountCanRecycleAmountResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the reclaimable amount of a fund account.
//
// @param request - GetFundAccountCanRecycleAmountRequest
//
// @return GetFundAccountCanRecycleAmountResponse
func (client *Client) GetFundAccountCanRecycleAmount(request *GetFundAccountCanRecycleAmountRequest) (_result *GetFundAccountCanRecycleAmountResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetFundAccountCanRecycleAmountResponse{}
	_body, _err := client.GetFundAccountCanRecycleAmountWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the transferable amount of a fund account.
//
// @param request - GetFundAccountCanTransferAmountRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetFundAccountCanTransferAmountResponse
func (client *Client) GetFundAccountCanTransferAmountWithOptions(request *GetFundAccountCanTransferAmountRequest, runtime *dara.RuntimeOptions) (_result *GetFundAccountCanTransferAmountResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Currency) {
		body["Currency"] = request.Currency
	}

	if !dara.IsNil(request.FundAccountId) {
		body["FundAccountId"] = request.FundAccountId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetFundAccountCanTransferAmount"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetFundAccountCanTransferAmountResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the transferable amount of a fund account.
//
// @param request - GetFundAccountCanTransferAmountRequest
//
// @return GetFundAccountCanTransferAmountResponse
func (client *Client) GetFundAccountCanTransferAmount(request *GetFundAccountCanTransferAmountRequest) (_result *GetFundAccountCanTransferAmountResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetFundAccountCanTransferAmountResponse{}
	_body, _err := client.GetFundAccountCanTransferAmountWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// # Query Withdrawable Amount of Fund Account
//
// @param request - GetFundAccountCanWithdrawAmountRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetFundAccountCanWithdrawAmountResponse
func (client *Client) GetFundAccountCanWithdrawAmountWithOptions(request *GetFundAccountCanWithdrawAmountRequest, runtime *dara.RuntimeOptions) (_result *GetFundAccountCanWithdrawAmountResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.FundAccountId) {
		body["FundAccountId"] = request.FundAccountId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetFundAccountCanWithdrawAmount"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetFundAccountCanWithdrawAmountResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// # Query Withdrawable Amount of Fund Account
//
// @param request - GetFundAccountCanWithdrawAmountRequest
//
// @return GetFundAccountCanWithdrawAmountResponse
func (client *Client) GetFundAccountCanWithdrawAmount(request *GetFundAccountCanWithdrawAmountRequest) (_result *GetFundAccountCanWithdrawAmountResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetFundAccountCanWithdrawAmountResponse{}
	_body, _err := client.GetFundAccountCanWithdrawAmountWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the low balance alert for a fund account.
//
// @param request - GetFundAccountLowAvailableAmountAlarmRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetFundAccountLowAvailableAmountAlarmResponse
func (client *Client) GetFundAccountLowAvailableAmountAlarmWithOptions(request *GetFundAccountLowAvailableAmountAlarmRequest, runtime *dara.RuntimeOptions) (_result *GetFundAccountLowAvailableAmountAlarmResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.FundAccountId) {
		body["FundAccountId"] = request.FundAccountId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetFundAccountLowAvailableAmountAlarm"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetFundAccountLowAvailableAmountAlarmResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the low balance alert for a fund account.
//
// @param request - GetFundAccountLowAvailableAmountAlarmRequest
//
// @return GetFundAccountLowAvailableAmountAlarmResponse
func (client *Client) GetFundAccountLowAvailableAmountAlarm(request *GetFundAccountLowAvailableAmountAlarmRequest) (_result *GetFundAccountLowAvailableAmountAlarmResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetFundAccountLowAvailableAmountAlarmResponse{}
	_body, _err := client.GetFundAccountLowAvailableAmountAlarmWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the transaction details of a fund account.
//
// @param tmpReq - GetFundAccountTransactionDetailsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetFundAccountTransactionDetailsResponse
func (client *Client) GetFundAccountTransactionDetailsWithOptions(tmpReq *GetFundAccountTransactionDetailsRequest, runtime *dara.RuntimeOptions) (_result *GetFundAccountTransactionDetailsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetFundAccountTransactionDetailsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.TransactionChannelList) {
		request.TransactionChannelListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TransactionChannelList, dara.String("TransactionChannelList"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.TransactionTypeList) {
		request.TransactionTypeListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TransactionTypeList, dara.String("TransactionTypeList"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CurrentPage) {
		query["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.BillNumber) {
		body["BillNumber"] = request.BillNumber
	}

	if !dara.IsNil(request.ChannelTransactionNumber) {
		body["ChannelTransactionNumber"] = request.ChannelTransactionNumber
	}

	if !dara.IsNil(request.EndTime) {
		body["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.FundAccountId) {
		body["FundAccountId"] = request.FundAccountId
	}

	if !dara.IsNil(request.StartTime) {
		body["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.TransactionChannelListShrink) {
		body["TransactionChannelList"] = request.TransactionChannelListShrink
	}

	if !dara.IsNil(request.TransactionDirection) {
		body["TransactionDirection"] = request.TransactionDirection
	}

	if !dara.IsNil(request.TransactionNumber) {
		body["TransactionNumber"] = request.TransactionNumber
	}

	if !dara.IsNil(request.TransactionType) {
		body["TransactionType"] = request.TransactionType
	}

	if !dara.IsNil(request.TransactionTypeListShrink) {
		body["TransactionTypeList"] = request.TransactionTypeListShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetFundAccountTransactionDetails"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetFundAccountTransactionDetailsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the transaction details of a fund account.
//
// @param request - GetFundAccountTransactionDetailsRequest
//
// @return GetFundAccountTransactionDetailsResponse
func (client *Client) GetFundAccountTransactionDetails(request *GetFundAccountTransactionDetailsRequest) (_result *GetFundAccountTransactionDetailsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetFundAccountTransactionDetailsResponse{}
	_body, _err := client.GetFundAccountTransactionDetailsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of a specific order for a user or a distribution customer.
//
// @param request - GetOrderDetailRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetOrderDetailResponse
func (client *Client) GetOrderDetailWithOptions(request *GetOrderDetailRequest, runtime *dara.RuntimeOptions) (_result *GetOrderDetailResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.MemberUid) {
		query["MemberUid"] = request.MemberUid
	}

	if !dara.IsNil(request.OrderId) {
		query["OrderId"] = request.OrderId
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetOrderDetail"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetOrderDetailResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a specific order for a user or a distribution customer.
//
// @param request - GetOrderDetailRequest
//
// @return GetOrderDetailResponse
func (client *Client) GetOrderDetail(request *GetOrderDetailRequest) (_result *GetOrderDetailResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetOrderDetailResponse{}
	_body, _err := client.GetOrderDetailWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the orders of users or reseller customers. By default, this operation queries orders created within the last hour. To query orders over a longer period, specify the CreateTimeStart and CreateTimeEnd parameters.
//
// @param request - GetOrdersRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetOrdersResponse
func (client *Client) GetOrdersWithOptions(request *GetOrdersRequest, runtime *dara.RuntimeOptions) (_result *GetOrdersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CreateTimeEnd) {
		query["CreateTimeEnd"] = request.CreateTimeEnd
	}

	if !dara.IsNil(request.CreateTimeStart) {
		query["CreateTimeStart"] = request.CreateTimeStart
	}

	if !dara.IsNil(request.MemberUid) {
		query["MemberUid"] = request.MemberUid
	}

	if !dara.IsNil(request.OrderType) {
		query["OrderType"] = request.OrderType
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PageNum) {
		query["PageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.PaymentStatus) {
		query["PaymentStatus"] = request.PaymentStatus
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.ProductType) {
		query["ProductType"] = request.ProductType
	}

	if !dara.IsNil(request.SubscriptionType) {
		query["SubscriptionType"] = request.SubscriptionType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetOrders"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetOrdersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the orders of users or reseller customers. By default, this operation queries orders created within the last hour. To query orders over a longer period, specify the CreateTimeStart and CreateTimeEnd parameters.
//
// @param request - GetOrdersRequest
//
// @return GetOrdersResponse
func (client *Client) GetOrders(request *GetOrdersRequest) (_result *GetOrdersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetOrdersResponse{}
	_body, _err := client.GetOrdersWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 获取节省计划及可抵扣商品信息
//
// @param tmpReq - GetSavingPlanDeductableCommodityRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSavingPlanDeductableCommodityResponse
func (client *Client) GetSavingPlanDeductableCommodityWithOptions(tmpReq *GetSavingPlanDeductableCommodityRequest, runtime *dara.RuntimeOptions) (_result *GetSavingPlanDeductableCommodityResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetSavingPlanDeductableCommodityShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.EcIdAccountIds) {
		request.EcIdAccountIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.EcIdAccountIds, dara.String("EcIdAccountIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.EcIdAccountIdsShrink) {
		query["EcIdAccountIds"] = request.EcIdAccountIdsShrink
	}

	if !dara.IsNil(request.Nbid) {
		query["Nbid"] = request.Nbid
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSavingPlanDeductableCommodity"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSavingPlanDeductableCommodityResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 获取节省计划及可抵扣商品信息
//
// @param request - GetSavingPlanDeductableCommodityRequest
//
// @return GetSavingPlanDeductableCommodityResponse
func (client *Client) GetSavingPlanDeductableCommodity(request *GetSavingPlanDeductableCommodityRequest) (_result *GetSavingPlanDeductableCommodityResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetSavingPlanDeductableCommodityResponse{}
	_body, _err := client.GetSavingPlanDeductableCommodityWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 获取节省计划实例共享账号信息
//
// @param tmpReq - GetSavingPlanShareAccountsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSavingPlanShareAccountsResponse
func (client *Client) GetSavingPlanShareAccountsWithOptions(tmpReq *GetSavingPlanShareAccountsRequest, runtime *dara.RuntimeOptions) (_result *GetSavingPlanShareAccountsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetSavingPlanShareAccountsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.EcIdAccountIds) {
		request.EcIdAccountIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.EcIdAccountIds, dara.String("EcIdAccountIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CurrentPage) {
		query["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.EcIdAccountIdsShrink) {
		query["EcIdAccountIds"] = request.EcIdAccountIdsShrink
	}

	if !dara.IsNil(request.Nbid) {
		query["Nbid"] = request.Nbid
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SpnInstanceCode) {
		query["SpnInstanceCode"] = request.SpnInstanceCode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSavingPlanShareAccounts"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSavingPlanShareAccountsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 获取节省计划实例共享账号信息
//
// @param request - GetSavingPlanShareAccountsRequest
//
// @return GetSavingPlanShareAccountsResponse
func (client *Client) GetSavingPlanShareAccounts(request *GetSavingPlanShareAccountsRequest) (_result *GetSavingPlanShareAccountsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetSavingPlanShareAccountsResponse{}
	_body, _err := client.GetSavingPlanShareAccountsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 获取节省计划实例客户自定义规则
//
// @param tmpReq - GetSavingPlanUserDeductRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSavingPlanUserDeductRuleResponse
func (client *Client) GetSavingPlanUserDeductRuleWithOptions(tmpReq *GetSavingPlanUserDeductRuleRequest, runtime *dara.RuntimeOptions) (_result *GetSavingPlanUserDeductRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetSavingPlanUserDeductRuleShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.EcIdAccountIds) {
		request.EcIdAccountIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.EcIdAccountIds, dara.String("EcIdAccountIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CurrentPage) {
		query["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.EcIdAccountIdsShrink) {
		query["EcIdAccountIds"] = request.EcIdAccountIdsShrink
	}

	if !dara.IsNil(request.Nbid) {
		query["Nbid"] = request.Nbid
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SpnInstanceCode) {
		query["SpnInstanceCode"] = request.SpnInstanceCode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSavingPlanUserDeductRule"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSavingPlanUserDeductRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 获取节省计划实例客户自定义规则
//
// @param request - GetSavingPlanUserDeductRuleRequest
//
// @return GetSavingPlanUserDeductRuleResponse
func (client *Client) GetSavingPlanUserDeductRule(request *GetSavingPlanUserDeductRuleRequest) (_result *GetSavingPlanUserDeductRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetSavingPlanUserDeductRuleResponse{}
	_body, _err := client.GetSavingPlanUserDeductRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the consumption summary for a specified billing month or billing date, and supports viewing expenses by dimensions such as billing item, resource, product, and account.
//
// Description:
//
// 1. The final billing details for the current month are generated at 12:00 on the 3rd day of the following month. Query results before this time are for reference only and must not be used as the basis for reconciliation. Minor scenarios may occur during the month, including but not limited to delayed billing, refunds, adjustments, and overdue payment write-offs.
//
// 2. Billing details are updated with a 24-hour delay compared to actual expense consumption. Information related to instance IDs, such as resource names, is updated with a 48-hour delay.
//
// 3. Billing data does not support providing the specific expenses for each attached resource, such as domain names, buckets, and EIPs, of cloud products that support split billing, such as CDN, OSS, and Internet Shared Bandwidth. To view statistics that include attached resource data, go to the split bill details.
//
// 4. Data for the last 18 months is supported.
//
// 5. Amounts, usage, and durations are returned as character strings. Use decimal numeric types to process amounts to avoid precision loss caused by binary floating-point numbers.
//
// 6. Whether a field has a value depends on the aggregation dimension, product billing methods, and billing data. A null value or an unreturned field does not indicate that the value is zero.
//
// 7. This operation uses the field glossary of the new billing version. For related concepts, refer to [Differences and field descriptions of the new billing version](https://www.alibabacloud.com/help/en/user-center/v2-version-bill-field-description). The English paths in the help documentation are OSS subscribe fields. The parameter names, field names, and return structures of this operation are subject to this topic.
//
// @param tmpReq - ListConsumeDetailSummaryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListConsumeDetailSummaryResponse
func (client *Client) ListConsumeDetailSummaryWithOptions(tmpReq *ListConsumeDetailSummaryRequest, runtime *dara.RuntimeOptions) (_result *ListConsumeDetailSummaryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListConsumeDetailSummaryShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CommonFilters) {
		request.CommonFiltersShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CommonFilters, dara.String("CommonFilters"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.EcIdAccountIds) {
		request.EcIdAccountIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.EcIdAccountIds, dara.String("EcIdAccountIds"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Period) {
		request.PeriodShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Period, dara.String("Period"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CommonFiltersShrink) {
		query["CommonFilters"] = request.CommonFiltersShrink
	}

	if !dara.IsNil(request.DimensionType) {
		query["DimensionType"] = request.DimensionType
	}

	if !dara.IsNil(request.EcIdAccountIdsShrink) {
		query["EcIdAccountIds"] = request.EcIdAccountIdsShrink
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.Nbid) {
		query["Nbid"] = request.Nbid
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.PeriodShrink) {
		query["Period"] = request.PeriodShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListConsumeDetailSummary"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListConsumeDetailSummaryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the consumption summary for a specified billing month or billing date, and supports viewing expenses by dimensions such as billing item, resource, product, and account.
//
// Description:
//
// 1. The final billing details for the current month are generated at 12:00 on the 3rd day of the following month. Query results before this time are for reference only and must not be used as the basis for reconciliation. Minor scenarios may occur during the month, including but not limited to delayed billing, refunds, adjustments, and overdue payment write-offs.
//
// 2. Billing details are updated with a 24-hour delay compared to actual expense consumption. Information related to instance IDs, such as resource names, is updated with a 48-hour delay.
//
// 3. Billing data does not support providing the specific expenses for each attached resource, such as domain names, buckets, and EIPs, of cloud products that support split billing, such as CDN, OSS, and Internet Shared Bandwidth. To view statistics that include attached resource data, go to the split bill details.
//
// 4. Data for the last 18 months is supported.
//
// 5. Amounts, usage, and durations are returned as character strings. Use decimal numeric types to process amounts to avoid precision loss caused by binary floating-point numbers.
//
// 6. Whether a field has a value depends on the aggregation dimension, product billing methods, and billing data. A null value or an unreturned field does not indicate that the value is zero.
//
// 7. This operation uses the field glossary of the new billing version. For related concepts, refer to [Differences and field descriptions of the new billing version](https://www.alibabacloud.com/help/en/user-center/v2-version-bill-field-description). The English paths in the help documentation are OSS subscribe fields. The parameter names, field names, and return structures of this operation are subject to this topic.
//
// @param request - ListConsumeDetailSummaryRequest
//
// @return ListConsumeDetailSummaryResponse
func (client *Client) ListConsumeDetailSummary(request *ListConsumeDetailSummaryRequest) (_result *ListConsumeDetailSummaryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListConsumeDetailSummaryResponse{}
	_body, _err := client.ListConsumeDetailSummaryWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the consumption summary for a specified billing month or date. You can view expenses by dimensions such as billing item, resource, product, and account. We recommend that you use the ListConsumeDetailSummary operation because this operation is scheduled to be deprecated.
//
// Description:
//
// 1. The final bill detail data for the current month is generated at 12:00 on the 3rd day of the next month. Query results before this time are for reference only and cannot be used as the basis for reconciliation. During the month, a few scenarios may occur, including but not limited to delayed billing, refunds, adjustments, and overdue payment write-offs.
//
// 2. Bill detail data is updated with a 24-hour delay compared to actual expense consumption. Information related to instance IDs (resource names) is updated with a 48-hour delay.
//
// 3. Bill data does not support providing specific expenses for each attached resource (such as domain name, bucket, and EIP) of cloud products that support split billing (such as CDN, OSS, and Internet Shared Bandwidth). To view statistics that include attached resource data, go to the split bill details.
//
// 4. Data for the last 18 months is supported.
//
// 5. Amounts, usage, and durations are returned as character strings. Use decimal numeric types to process amounts to avoid precision loss caused by binary floating-point numbers.
//
// 6. Whether a field has a value depends on the aggregation dimension, product Billable methods, and bill data. A null value or an unreturned field does not indicate that the value is zero.
//
// 7. This operation uses the field Glossary of the new version of bills. For related concepts, refer to [Differences and field descriptions of the new version of bills](https://www.alibabacloud.com/help/en/user-center/v2-version-bill-field-description). The English path in the help documentation refers to OSS subscribe fields. For the parameter names, field names, and return structure of this operation, refer to this topic.
//
// @param tmpReq - ListConsumeSummaryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListConsumeSummaryResponse
func (client *Client) ListConsumeSummaryWithOptions(tmpReq *ListConsumeSummaryRequest, runtime *dara.RuntimeOptions) (_result *ListConsumeSummaryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListConsumeSummaryShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CommonFilters) {
		request.CommonFiltersShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CommonFilters, dara.String("CommonFilters"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.EcIdAccountIds) {
		request.EcIdAccountIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.EcIdAccountIds, dara.String("EcIdAccountIds"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Period) {
		request.PeriodShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Period, dara.String("Period"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CommonFiltersShrink) {
		query["CommonFilters"] = request.CommonFiltersShrink
	}

	if !dara.IsNil(request.DimensionType) {
		query["DimensionType"] = request.DimensionType
	}

	if !dara.IsNil(request.EcIdAccountIdsShrink) {
		query["EcIdAccountIds"] = request.EcIdAccountIdsShrink
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.PeriodShrink) {
		query["Period"] = request.PeriodShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListConsumeSummary"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListConsumeSummaryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the consumption summary for a specified billing month or date. You can view expenses by dimensions such as billing item, resource, product, and account. We recommend that you use the ListConsumeDetailSummary operation because this operation is scheduled to be deprecated.
//
// Description:
//
// 1. The final bill detail data for the current month is generated at 12:00 on the 3rd day of the next month. Query results before this time are for reference only and cannot be used as the basis for reconciliation. During the month, a few scenarios may occur, including but not limited to delayed billing, refunds, adjustments, and overdue payment write-offs.
//
// 2. Bill detail data is updated with a 24-hour delay compared to actual expense consumption. Information related to instance IDs (resource names) is updated with a 48-hour delay.
//
// 3. Bill data does not support providing specific expenses for each attached resource (such as domain name, bucket, and EIP) of cloud products that support split billing (such as CDN, OSS, and Internet Shared Bandwidth). To view statistics that include attached resource data, go to the split bill details.
//
// 4. Data for the last 18 months is supported.
//
// 5. Amounts, usage, and durations are returned as character strings. Use decimal numeric types to process amounts to avoid precision loss caused by binary floating-point numbers.
//
// 6. Whether a field has a value depends on the aggregation dimension, product Billable methods, and bill data. A null value or an unreturned field does not indicate that the value is zero.
//
// 7. This operation uses the field Glossary of the new version of bills. For related concepts, refer to [Differences and field descriptions of the new version of bills](https://www.alibabacloud.com/help/en/user-center/v2-version-bill-field-description). The English path in the help documentation refers to OSS subscribe fields. For the parameter names, field names, and return structure of this operation, refer to this topic.
//
// @param request - ListConsumeSummaryRequest
//
// @return ListConsumeSummaryResponse
func (client *Client) ListConsumeSummary(request *ListConsumeSummaryRequest) (_result *ListConsumeSummaryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListConsumeSummaryResponse{}
	_body, _err := client.ListConsumeSummaryWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询优惠券设置的抵扣标签
//
// @param tmpReq - ListCouponDeductTagRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListCouponDeductTagResponse
func (client *Client) ListCouponDeductTagWithOptions(tmpReq *ListCouponDeductTagRequest, runtime *dara.RuntimeOptions) (_result *ListCouponDeductTagResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListCouponDeductTagShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.EcIdAccountIds) {
		request.EcIdAccountIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.EcIdAccountIds, dara.String("EcIdAccountIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CouponId) {
		query["CouponId"] = request.CouponId
	}

	if !dara.IsNil(request.EcIdAccountIdsShrink) {
		query["EcIdAccountIds"] = request.EcIdAccountIdsShrink
	}

	if !dara.IsNil(request.Nbid) {
		query["Nbid"] = request.Nbid
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListCouponDeductTag"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListCouponDeductTagResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询优惠券设置的抵扣标签
//
// @param request - ListCouponDeductTagRequest
//
// @return ListCouponDeductTagResponse
func (client *Client) ListCouponDeductTag(request *ListCouponDeductTagRequest) (_result *ListCouponDeductTagResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListCouponDeductTagResponse{}
	_body, _err := client.ListCouponDeductTagWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of fund accounts.
//
// @param request - ListFundAccountRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListFundAccountResponse
func (client *Client) ListFundAccountWithOptions(request *ListFundAccountRequest, runtime *dara.RuntimeOptions) (_result *ListFundAccountResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Nbid) {
		query["Nbid"] = request.Nbid
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.QueryOnlyInUse) {
		body["QueryOnlyInUse"] = request.QueryOnlyInUse
	}

	if !dara.IsNil(request.QueryOnlyManage) {
		body["QueryOnlyManage"] = request.QueryOnlyManage
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListFundAccount"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListFundAccountResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of fund accounts.
//
// @param request - ListFundAccountRequest
//
// @return ListFundAccountResponse
func (client *Client) ListFundAccount(request *ListFundAccountRequest) (_result *ListFundAccountResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListFundAccountResponse{}
	_body, _err := client.ListFundAccountWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the payment relationships of an account.
//
// @param request - ListFundAccountPayRelationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListFundAccountPayRelationResponse
func (client *Client) ListFundAccountPayRelationWithOptions(request *ListFundAccountPayRelationRequest, runtime *dara.RuntimeOptions) (_result *ListFundAccountPayRelationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CurrentPage) {
		query["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.Nbid) {
		query["Nbid"] = request.Nbid
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.FundAccountId) {
		body["FundAccountId"] = request.FundAccountId
	}

	if !dara.IsNil(request.Status) {
		body["Status"] = request.Status
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListFundAccountPayRelation"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListFundAccountPayRelationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the payment relationships of an account.
//
// @param request - ListFundAccountPayRelationRequest
//
// @return ListFundAccountPayRelationResponse
func (client *Client) ListFundAccountPayRelation(request *ListFundAccountPayRelationRequest) (_result *ListFundAccountPayRelationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListFundAccountPayRelationResponse{}
	_body, _err := client.ListFundAccountPayRelationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries invoice object data that can be used for invoicing.
//
// @param tmpReq - ListInvoiceCandidateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListInvoiceCandidateResponse
func (client *Client) ListInvoiceCandidateWithOptions(tmpReq *ListInvoiceCandidateRequest, runtime *dara.RuntimeOptions) (_result *ListInvoiceCandidateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListInvoiceCandidateShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.BillingCycles) {
		request.BillingCyclesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.BillingCycles, dara.String("BillingCycles"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.BusinessIds) {
		request.BusinessIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.BusinessIds, dara.String("BusinessIds"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.EcIdAccountIds) {
		request.EcIdAccountIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.EcIdAccountIds, dara.String("EcIdAccountIds"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.InvoiceIssuers) {
		request.InvoiceIssuersShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.InvoiceIssuers, dara.String("InvoiceIssuers"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Status) {
		request.StatusShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Status, dara.String("Status"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Types) {
		request.TypesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Types, dara.String("Types"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.BillingCyclesShrink) {
		query["BillingCycles"] = request.BillingCyclesShrink
	}

	if !dara.IsNil(request.BusinessIdsShrink) {
		query["BusinessIds"] = request.BusinessIdsShrink
	}

	if !dara.IsNil(request.CurrentPage) {
		query["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.EcIdAccountIdsShrink) {
		query["EcIdAccountIds"] = request.EcIdAccountIdsShrink
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.InvoiceIssuersShrink) {
		query["InvoiceIssuers"] = request.InvoiceIssuersShrink
	}

	if !dara.IsNil(request.Nbid) {
		query["Nbid"] = request.Nbid
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.StatusShrink) {
		query["Status"] = request.StatusShrink
	}

	if !dara.IsNil(request.TypesShrink) {
		query["Types"] = request.TypesShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListInvoiceCandidate"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListInvoiceCandidateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries invoice object data that can be used for invoicing.
//
// @param request - ListInvoiceCandidateRequest
//
// @return ListInvoiceCandidateResponse
func (client *Client) ListInvoiceCandidate(request *ListInvoiceCandidateRequest) (_result *ListInvoiceCandidateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListInvoiceCandidateResponse{}
	_body, _err := client.ListInvoiceCandidateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries available invoice titles.
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListInvoiceTitleResponse
func (client *Client) ListInvoiceTitleWithOptions(runtime *dara.RuntimeOptions) (_result *ListInvoiceTitleResponse, _err error) {
	req := &openapiutil.OpenApiRequest{}
	params := &openapiutil.Params{
		Action:      dara.String("ListInvoiceTitle"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListInvoiceTitleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries available invoice titles.
//
// @return ListInvoiceTitleResponse
func (client *Client) ListInvoiceTitle() (_result *ListInvoiceTitleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListInvoiceTitleResponse{}
	_body, _err := client.ListInvoiceTitleWithOptions(runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of subscribed reports.
//
// @param request - ListReportDefinitionsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListReportDefinitionsResponse
func (client *Client) ListReportDefinitionsWithOptions(request *ListReportDefinitionsRequest, runtime *dara.RuntimeOptions) (_result *ListReportDefinitionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Nbid) {
		query["Nbid"] = request.Nbid
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListReportDefinitions"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListReportDefinitionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of subscribed reports.
//
// @param request - ListReportDefinitionsRequest
//
// @return ListReportDefinitionsResponse
func (client *Client) ListReportDefinitions(request *ListReportDefinitionsRequest) (_result *ListReportDefinitionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListReportDefinitionsResponse{}
	_body, _err := client.ListReportDefinitionsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the split bill summary for a specified billing month or billing date, allowing you to view the costs of resources and split items and filter by product, account, financial unit, resource group, and tag.
//
// Description:
//
// 1. This operation aggregates split bill records by day or by month, and can be used to view the cost attribution of split resources. For products that support automatic splitting, you can view costs by attached resource, such as OSS buckets, CDN domain names, and EIPs of Internet Shared Bandwidth. For the supported scope, refer to [Split bill details](https://www.alibabacloud.com/help/en/user-center/splitting-bill).
//
// 2. The final split bill data for the current month is generated at 12:00 on the 4th day of the following month. Query results before this time are for reference only and shall not be used as the final basis for reconciliation. The generation of attached resource costs is delayed. If the data is incomplete, query again after the data is updated.
//
// 3. Amounts, usage, and durations are returned as character strings. Use decimal numeric types to process amounts to avoid precision loss caused by binary floating-point numbers.
//
// 4. Whether a field has a value depends on the product billing method, splitting rules, and bill data. A null value or an unreturned field does not mean the value is zero. Information such as public IP, private IP, and resource names also depends on the resource information query capability of the product.
//
// 5. This operation uses the field terminology of the new version of bills. For related concepts, see [Differences and field descriptions of the new version of bills](https://www.alibabacloud.com/help/en/user-center/v2-version-bill-field-description). The parameter names and response structure of this operation are subject to this topic.
//
// @param tmpReq - ListSplitDetailSummaryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListSplitDetailSummaryResponse
func (client *Client) ListSplitDetailSummaryWithOptions(tmpReq *ListSplitDetailSummaryRequest, runtime *dara.RuntimeOptions) (_result *ListSplitDetailSummaryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListSplitDetailSummaryShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CommonFilters) {
		request.CommonFiltersShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CommonFilters, dara.String("CommonFilters"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.CostCategoriesFilters) {
		request.CostCategoriesFiltersShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CostCategoriesFilters, dara.String("CostCategoriesFilters"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.EcIdAccountIds) {
		request.EcIdAccountIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.EcIdAccountIds, dara.String("EcIdAccountIds"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Period) {
		request.PeriodShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Period, dara.String("Period"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.TagFilters) {
		request.TagFiltersShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TagFilters, dara.String("TagFilters"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CommonFiltersShrink) {
		query["CommonFilters"] = request.CommonFiltersShrink
	}

	if !dara.IsNil(request.CostCategoriesFiltersShrink) {
		query["CostCategoriesFilters"] = request.CostCategoriesFiltersShrink
	}

	if !dara.IsNil(request.EcIdAccountIdsShrink) {
		query["EcIdAccountIds"] = request.EcIdAccountIdsShrink
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.Nbid) {
		query["Nbid"] = request.Nbid
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.PeriodShrink) {
		query["Period"] = request.PeriodShrink
	}

	if !dara.IsNil(request.TagFiltersShrink) {
		query["TagFilters"] = request.TagFiltersShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListSplitDetailSummary"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListSplitDetailSummaryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the split bill summary for a specified billing month or billing date, allowing you to view the costs of resources and split items and filter by product, account, financial unit, resource group, and tag.
//
// Description:
//
// 1. This operation aggregates split bill records by day or by month, and can be used to view the cost attribution of split resources. For products that support automatic splitting, you can view costs by attached resource, such as OSS buckets, CDN domain names, and EIPs of Internet Shared Bandwidth. For the supported scope, refer to [Split bill details](https://www.alibabacloud.com/help/en/user-center/splitting-bill).
//
// 2. The final split bill data for the current month is generated at 12:00 on the 4th day of the following month. Query results before this time are for reference only and shall not be used as the final basis for reconciliation. The generation of attached resource costs is delayed. If the data is incomplete, query again after the data is updated.
//
// 3. Amounts, usage, and durations are returned as character strings. Use decimal numeric types to process amounts to avoid precision loss caused by binary floating-point numbers.
//
// 4. Whether a field has a value depends on the product billing method, splitting rules, and bill data. A null value or an unreturned field does not mean the value is zero. Information such as public IP, private IP, and resource names also depends on the resource information query capability of the product.
//
// 5. This operation uses the field terminology of the new version of bills. For related concepts, see [Differences and field descriptions of the new version of bills](https://www.alibabacloud.com/help/en/user-center/v2-version-bill-field-description). The parameter names and response structure of this operation are subject to this topic.
//
// @param request - ListSplitDetailSummaryRequest
//
// @return ListSplitDetailSummaryResponse
func (client *Client) ListSplitDetailSummary(request *ListSplitDetailSummaryRequest) (_result *ListSplitDetailSummaryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListSplitDetailSummaryResponse{}
	_body, _err := client.ListSplitDetailSummaryWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the split bill summary for a specified billing month or billing date. This operation allows you to view the costs of resources and split items, and filter the results by product, account, financial unit, resource group, and tag. We recommend that you use the ListSplitDetailSummary operation because the current operation is scheduled to be deprecated.
//
// Description:
//
// 1. This operation aggregates split bill records by day or by month, and can be actively used to view the cost attribution of split resources. For products that support automatic splitting, you can view costs by attached resource, such as OSS buckets, CDN domain names, and EIPs of Internet Shared Bandwidth. The supported scope is subject to the [Split bill details](https://www.alibabacloud.com/help/en/user-center/splitting-bill) documentation.
//
// 2. The final split bill data for the current month is generated at 12:00 on the 4th day of the following month. Query results before this time are for reference only and shall not be used as the final basis for reconciliation. The generation of attached resource costs is delayed. If the data is incomplete, query again after the data is updated.
//
// 3. Amounts, usage, and durations are returned as strings. Use decimal numeric types to process amounts to avoid precision loss caused by binary floating-point numbers.
//
// 4. Whether a field has a value depends on the billing methods of the product, splitting rules, and bill data. Null values or unreturned fields do not indicate that the value is zero. Information such as public IP addresses, private IP addresses, and resource names also depends on the resource information query capability of the product.
//
// 5. This operation uses the field Glossary of the new version of bills. For related concepts, refer to [Differences and field descriptions of the new version of bills](https://www.alibabacloud.com/help/en/user-center/v2-version-bill-field-description). The parameter names and response structure of this operation are subject to this topic.
//
// @param tmpReq - ListSplitSummaryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListSplitSummaryResponse
func (client *Client) ListSplitSummaryWithOptions(tmpReq *ListSplitSummaryRequest, runtime *dara.RuntimeOptions) (_result *ListSplitSummaryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListSplitSummaryShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CommonFilters) {
		request.CommonFiltersShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CommonFilters, dara.String("CommonFilters"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.CostCategoriesFilters) {
		request.CostCategoriesFiltersShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CostCategoriesFilters, dara.String("CostCategoriesFilters"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.EcIdAccountIds) {
		request.EcIdAccountIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.EcIdAccountIds, dara.String("EcIdAccountIds"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Period) {
		request.PeriodShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Period, dara.String("Period"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.TagFilters) {
		request.TagFiltersShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TagFilters, dara.String("TagFilters"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CommonFiltersShrink) {
		query["CommonFilters"] = request.CommonFiltersShrink
	}

	if !dara.IsNil(request.CostCategoriesFiltersShrink) {
		query["CostCategoriesFilters"] = request.CostCategoriesFiltersShrink
	}

	if !dara.IsNil(request.EcIdAccountIdsShrink) {
		query["EcIdAccountIds"] = request.EcIdAccountIdsShrink
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.PeriodShrink) {
		query["Period"] = request.PeriodShrink
	}

	if !dara.IsNil(request.TagFiltersShrink) {
		query["TagFilters"] = request.TagFiltersShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListSplitSummary"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListSplitSummaryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the split bill summary for a specified billing month or billing date. This operation allows you to view the costs of resources and split items, and filter the results by product, account, financial unit, resource group, and tag. We recommend that you use the ListSplitDetailSummary operation because the current operation is scheduled to be deprecated.
//
// Description:
//
// 1. This operation aggregates split bill records by day or by month, and can be actively used to view the cost attribution of split resources. For products that support automatic splitting, you can view costs by attached resource, such as OSS buckets, CDN domain names, and EIPs of Internet Shared Bandwidth. The supported scope is subject to the [Split bill details](https://www.alibabacloud.com/help/en/user-center/splitting-bill) documentation.
//
// 2. The final split bill data for the current month is generated at 12:00 on the 4th day of the following month. Query results before this time are for reference only and shall not be used as the final basis for reconciliation. The generation of attached resource costs is delayed. If the data is incomplete, query again after the data is updated.
//
// 3. Amounts, usage, and durations are returned as strings. Use decimal numeric types to process amounts to avoid precision loss caused by binary floating-point numbers.
//
// 4. Whether a field has a value depends on the billing methods of the product, splitting rules, and bill data. Null values or unreturned fields do not indicate that the value is zero. Information such as public IP addresses, private IP addresses, and resource names also depends on the resource information query capability of the product.
//
// 5. This operation uses the field Glossary of the new version of bills. For related concepts, refer to [Differences and field descriptions of the new version of bills](https://www.alibabacloud.com/help/en/user-center/v2-version-bill-field-description). The parameter names and response structure of this operation are subject to this topic.
//
// @param request - ListSplitSummaryRequest
//
// @return ListSplitSummaryResponse
func (client *Client) ListSplitSummary(request *ListSplitSummaryRequest) (_result *ListSplitSummaryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListSplitSummaryResponse{}
	_body, _err := client.ListSplitSummaryWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies one or more cost centers.
//
// Description:
//
// Modifies one or more cost centers.
//
// @param tmpReq - ModifyCostCenterRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyCostCenterResponse
func (client *Client) ModifyCostCenterWithOptions(tmpReq *ModifyCostCenterRequest, runtime *dara.RuntimeOptions) (_result *ModifyCostCenterResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ModifyCostCenterShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CostCenterEntityList) {
		request.CostCenterEntityListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CostCenterEntityList, dara.String("CostCenterEntityList"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CostCenterEntityListShrink) {
		query["CostCenterEntityList"] = request.CostCenterEntityListShrink
	}

	if !dara.IsNil(request.Nbid) {
		query["Nbid"] = request.Nbid
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyCostCenter"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyCostCenterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies one or more cost centers.
//
// Description:
//
// Modifies one or more cost centers.
//
// @param request - ModifyCostCenterRequest
//
// @return ModifyCostCenterResponse
func (client *Client) ModifyCostCenter(request *ModifyCostCenterRequest) (_result *ModifyCostCenterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyCostCenterResponse{}
	_body, _err := client.ModifyCostCenterWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the automatic allocation rule of a financial unit.
//
// Description:
//
// Modifies one or more financial units.
//
// @param tmpReq - ModifyCostCenterRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyCostCenterRuleResponse
func (client *Client) ModifyCostCenterRuleWithOptions(tmpReq *ModifyCostCenterRuleRequest, runtime *dara.RuntimeOptions) (_result *ModifyCostCenterRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ModifyCostCenterRuleShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.FilterExpression) {
		request.FilterExpressionShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.FilterExpression, dara.String("FilterExpression"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.FilterExpressionShrink) {
		query["FilterExpression"] = request.FilterExpressionShrink
	}

	if !dara.IsNil(request.Nbid) {
		query["Nbid"] = request.Nbid
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CostCenterId) {
		body["CostCenterId"] = request.CostCenterId
	}

	if !dara.IsNil(request.OwnerAccountId) {
		body["OwnerAccountId"] = request.OwnerAccountId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyCostCenterRule"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyCostCenterRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the automatic allocation rule of a financial unit.
//
// Description:
//
// Modifies one or more financial units.
//
// @param request - ModifyCostCenterRuleRequest
//
// @return ModifyCostCenterRuleResponse
func (client *Client) ModifyCostCenterRule(request *ModifyCostCenterRuleRequest) (_result *ModifyCostCenterRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyCostCenterRuleResponse{}
	_body, _err := client.ModifyCostCenterRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 对客订单支付接口
//
// @param request - PayOrderRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return PayOrderResponse
func (client *Client) PayOrderWithOptions(request *PayOrderRequest, runtime *dara.RuntimeOptions) (_result *PayOrderResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BuyerId) {
		query["BuyerId"] = request.BuyerId
	}

	if !dara.IsNil(request.EcIdAccountIds) {
		query["EcIdAccountIds"] = request.EcIdAccountIds
	}

	if !dara.IsNil(request.Nbid) {
		query["Nbid"] = request.Nbid
	}

	if !dara.IsNil(request.OrderId) {
		query["OrderId"] = request.OrderId
	}

	if !dara.IsNil(request.PaySubmitUid) {
		query["PaySubmitUid"] = request.PaySubmitUid
	}

	if !dara.IsNil(request.PayerId) {
		query["PayerId"] = request.PayerId
	}

	if !dara.IsNil(request.Token) {
		query["Token"] = request.Token
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("PayOrder"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &PayOrderResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 对客订单支付接口
//
// @param request - PayOrderRequest
//
// @return PayOrderResponse
func (client *Client) PayOrder(request *PayOrderRequest) (_result *PayOrderResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &PayOrderResponse{}
	_body, _err := client.PayOrderWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the cost overview of financial units.
//
// Description:
//
// Queries the cost overview results of a financial unit for a specified billing cycle.
//
// @param request - QueryCostByCostCenterRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryCostByCostCenterResponse
func (client *Client) QueryCostByCostCenterWithOptions(request *QueryCostByCostCenterRequest, runtime *dara.RuntimeOptions) (_result *QueryCostByCostCenterResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BillingMonth) {
		query["BillingMonth"] = request.BillingMonth
	}

	if !dara.IsNil(request.DisplayZeroAmountBills) {
		query["DisplayZeroAmountBills"] = request.DisplayZeroAmountBills
	}

	if !dara.IsNil(request.GroupByCostCenterLevel) {
		query["GroupByCostCenterLevel"] = request.GroupByCostCenterLevel
	}

	if !dara.IsNil(request.Metrics) {
		query["Metrics"] = request.Metrics
	}

	if !dara.IsNil(request.OwnerAccountId) {
		query["OwnerAccountId"] = request.OwnerAccountId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryCostByCostCenter"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryCostByCostCenterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the cost overview of financial units.
//
// Description:
//
// Queries the cost overview results of a financial unit for a specified billing cycle.
//
// @param request - QueryCostByCostCenterRequest
//
// @return QueryCostByCostCenterResponse
func (client *Client) QueryCostByCostCenter(request *QueryCostByCostCenterRequest) (_result *QueryCostByCostCenterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryCostByCostCenterResponse{}
	_body, _err := client.QueryCostByCostCenterWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries cost centers.
//
// Description:
//
// Queries parent cost centers and their child cost centers.
//
// @param tmpReq - QueryCostCenterRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryCostCenterResponse
func (client *Client) QueryCostCenterWithOptions(tmpReq *QueryCostCenterRequest, runtime *dara.RuntimeOptions) (_result *QueryCostCenterResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &QueryCostCenterShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.EcIdAccountIds) {
		request.EcIdAccountIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.EcIdAccountIds, dara.String("EcIdAccountIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CurrentPage) {
		query["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.EcIdAccountIdsShrink) {
		query["EcIdAccountIds"] = request.EcIdAccountIdsShrink
	}

	if !dara.IsNil(request.Nbid) {
		query["Nbid"] = request.Nbid
	}

	if !dara.IsNil(request.OwnerAccountId) {
		query["OwnerAccountId"] = request.OwnerAccountId
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ParentCostCenterId) {
		query["ParentCostCenterId"] = request.ParentCostCenterId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryCostCenter"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryCostCenterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries cost centers.
//
// Description:
//
// Queries parent cost centers and their child cost centers.
//
// @param request - QueryCostCenterRequest
//
// @return QueryCostCenterResponse
func (client *Client) QueryCostCenter(request *QueryCostCenterRequest) (_result *QueryCostCenterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryCostCenterResponse{}
	_body, _err := client.QueryCostCenterWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the resource instances associated with a financial unit. If CostCenterId is set to 0, the operation queries unassigned parent and child resource instances.
//
// @param request - QueryCostCenterResourceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryCostCenterResourceResponse
func (client *Client) QueryCostCenterResourceWithOptions(request *QueryCostCenterResourceRequest, runtime *dara.RuntimeOptions) (_result *QueryCostCenterResourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EcIdAccountIds) {
		query["EcIdAccountIds"] = request.EcIdAccountIds
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.Nbid) {
		query["Nbid"] = request.Nbid
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CostCenterId) {
		body["CostCenterId"] = request.CostCenterId
	}

	if !dara.IsNil(request.OwnerAccountId) {
		body["OwnerAccountId"] = request.OwnerAccountId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryCostCenterResource"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryCostCenterResourceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the resource instances associated with a financial unit. If CostCenterId is set to 0, the operation queries unassigned parent and child resource instances.
//
// @param request - QueryCostCenterResourceRequest
//
// @return QueryCostCenterResourceResponse
func (client *Client) QueryCostCenterResource(request *QueryCostCenterResourceRequest) (_result *QueryCostCenterResourceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryCostCenterResourceResponse{}
	_body, _err := client.QueryCostCenterResourceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries cost center rules.
//
// Description:
//
// Queries the parent cost center and its child cost centers.
//
// @param request - QueryCostCenterRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryCostCenterRuleResponse
func (client *Client) QueryCostCenterRuleWithOptions(request *QueryCostCenterRuleRequest, runtime *dara.RuntimeOptions) (_result *QueryCostCenterRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EcIdAccountIds) {
		query["EcIdAccountIds"] = request.EcIdAccountIds
	}

	if !dara.IsNil(request.Nbid) {
		query["Nbid"] = request.Nbid
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CostCenterId) {
		body["CostCenterId"] = request.CostCenterId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryCostCenterRule"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryCostCenterRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries cost center rules.
//
// Description:
//
// Queries the parent cost center and its child cost centers.
//
// @param request - QueryCostCenterRuleRequest
//
// @return QueryCostCenterRuleResponse
func (client *Client) QueryCostCenterRule(request *QueryCostCenterRuleRequest) (_result *QueryCostCenterRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryCostCenterRuleResponse{}
	_body, _err := client.QueryCostCenterRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the cost allocation rules of financial units.
//
// Description:
//
// Queries the cost allocation rules of a user\\"s financial units.
//
// @param request - QueryCostCenterShareRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryCostCenterShareRuleResponse
func (client *Client) QueryCostCenterShareRuleWithOptions(request *QueryCostCenterShareRuleRequest, runtime *dara.RuntimeOptions) (_result *QueryCostCenterShareRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EcIdAccountIds) {
		query["EcIdAccountIds"] = request.EcIdAccountIds
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.Nbid) {
		query["Nbid"] = request.Nbid
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.OwnerAccountId) {
		query["OwnerAccountId"] = request.OwnerAccountId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryCostCenterShareRule"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryCostCenterShareRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the cost allocation rules of financial units.
//
// Description:
//
// Queries the cost allocation rules of a user\\"s financial units.
//
// @param request - QueryCostCenterShareRuleRequest
//
// @return QueryCostCenterShareRuleResponse
func (client *Client) QueryCostCenterShareRule(request *QueryCostCenterShareRuleRequest) (_result *QueryCostCenterShareRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryCostCenterShareRuleResponse{}
	_body, _err := client.QueryCostCenterShareRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the SLA compensation list for users.
//
// Description:
//
// Provides the list of SLA compensation details for users, including only data from the last two months.
//
// @param request - QueryMonthlySlaListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryMonthlySlaListResponse
func (client *Client) QueryMonthlySlaListWithOptions(request *QueryMonthlySlaListRequest, runtime *dara.RuntimeOptions) (_result *QueryMonthlySlaListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CurrentPage) {
		query["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.EcIdAccountIds) {
		query["EcIdAccountIds"] = request.EcIdAccountIds
	}

	if !dara.IsNil(request.Nbid) {
		query["Nbid"] = request.Nbid
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.InstanceIds) {
		body["InstanceIds"] = request.InstanceIds
	}

	if !dara.IsNil(request.Months) {
		body["Months"] = request.Months
	}

	if !dara.IsNil(request.PayStatuses) {
		body["PayStatuses"] = request.PayStatuses
	}

	if !dara.IsNil(request.ProductCodes) {
		body["ProductCodes"] = request.ProductCodes
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryMonthlySlaList"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryMonthlySlaListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the SLA compensation list for users.
//
// Description:
//
// Provides the list of SLA compensation details for users, including only data from the last two months.
//
// @param request - QueryMonthlySlaListRequest
//
// @return QueryMonthlySlaListResponse
func (client *Client) QueryMonthlySlaList(request *QueryMonthlySlaListRequest) (_result *QueryMonthlySlaListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryMonthlySlaListResponse{}
	_body, _err := client.QueryMonthlySlaListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 减席位
//
// @param request - ReduceCreditSeatsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ReduceCreditSeatsResponse
func (client *Client) ReduceCreditSeatsWithOptions(request *ReduceCreditSeatsRequest, runtime *dara.RuntimeOptions) (_result *ReduceCreditSeatsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.ProductType) {
		query["ProductType"] = request.ProductType
	}

	if !dara.IsNil(request.SubscriptionType) {
		query["SubscriptionType"] = request.SubscriptionType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ReduceCreditSeats"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ReduceCreditSeatsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 减席位
//
// @param request - ReduceCreditSeatsRequest
//
// @return ReduceCreditSeatsResponse
func (client *Client) ReduceCreditSeats(request *ReduceCreditSeatsRequest) (_result *ReduceCreditSeatsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ReduceCreditSeatsResponse{}
	_body, _err := client.ReduceCreditSeatsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 整体续费席位
//
// @param request - RenewCreditSeatRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RenewCreditSeatResponse
func (client *Client) RenewCreditSeatWithOptions(request *RenewCreditSeatRequest, runtime *dara.RuntimeOptions) (_result *RenewCreditSeatResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AutoRenew) {
		query["AutoRenew"] = request.AutoRenew
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.Period) {
		query["Period"] = request.Period
	}

	if !dara.IsNil(request.PeriodUnit) {
		query["PeriodUnit"] = request.PeriodUnit
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.ProductType) {
		query["ProductType"] = request.ProductType
	}

	if !dara.IsNil(request.SubscriptionType) {
		query["SubscriptionType"] = request.SubscriptionType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RenewCreditSeat"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RenewCreditSeatResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 整体续费席位
//
// @param request - RenewCreditSeatRequest
//
// @return RenewCreditSeatResponse
func (client *Client) RenewCreditSeat(request *RenewCreditSeatRequest) (_result *RenewCreditSeatResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RenewCreditSeatResponse{}
	_body, _err := client.RenewCreditSeatWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies cost allocation rules for financial units, including creating, updating, and deleting allocation rules.
//
// @param tmpReq - SaveCostCenterShareRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SaveCostCenterShareRuleResponse
func (client *Client) SaveCostCenterShareRuleWithOptions(tmpReq *SaveCostCenterShareRuleRequest, runtime *dara.RuntimeOptions) (_result *SaveCostCenterShareRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &SaveCostCenterShareRuleShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CreateShareRuleList) {
		request.CreateShareRuleListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CreateShareRuleList, dara.String("CreateShareRuleList"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.ModifyShareRuleList) {
		request.ModifyShareRuleListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ModifyShareRuleList, dara.String("ModifyShareRuleList"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.RemoveShareRuleList) {
		request.RemoveShareRuleListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.RemoveShareRuleList, dara.String("RemoveShareRuleList"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CreateShareRuleListShrink) {
		query["CreateShareRuleList"] = request.CreateShareRuleListShrink
	}

	if !dara.IsNil(request.ModifyShareRuleListShrink) {
		query["ModifyShareRuleList"] = request.ModifyShareRuleListShrink
	}

	if !dara.IsNil(request.Nbid) {
		query["Nbid"] = request.Nbid
	}

	if !dara.IsNil(request.OwnerAccountId) {
		query["OwnerAccountId"] = request.OwnerAccountId
	}

	if !dara.IsNil(request.RemoveShareRuleListShrink) {
		query["RemoveShareRuleList"] = request.RemoveShareRuleListShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SaveCostCenterShareRule"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SaveCostCenterShareRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies cost allocation rules for financial units, including creating, updating, and deleting allocation rules.
//
// @param request - SaveCostCenterShareRuleRequest
//
// @return SaveCostCenterShareRuleResponse
func (client *Client) SaveCostCenterShareRule(request *SaveCostCenterShareRuleRequest) (_result *SaveCostCenterShareRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SaveCostCenterShareRuleResponse{}
	_body, _err := client.SaveCostCenterShareRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Sets the credit limit for a fund account.
//
// @param request - SetFundAccountCreditAmountRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetFundAccountCreditAmountResponse
func (client *Client) SetFundAccountCreditAmountWithOptions(request *SetFundAccountCreditAmountRequest, runtime *dara.RuntimeOptions) (_result *SetFundAccountCreditAmountResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.CancelCredit) {
		body["CancelCredit"] = request.CancelCredit
	}

	if !dara.IsNil(request.CreditAmount) {
		body["CreditAmount"] = request.CreditAmount
	}

	if !dara.IsNil(request.Currency) {
		body["Currency"] = request.Currency
	}

	if !dara.IsNil(request.FundAccountId) {
		body["FundAccountId"] = request.FundAccountId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetFundAccountCreditAmount"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetFundAccountCreditAmountResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sets the credit limit for a fund account.
//
// @param request - SetFundAccountCreditAmountRequest
//
// @return SetFundAccountCreditAmountResponse
func (client *Client) SetFundAccountCreditAmount(request *SetFundAccountCreditAmountRequest) (_result *SetFundAccountCreditAmountResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SetFundAccountCreditAmountResponse{}
	_body, _err := client.SetFundAccountCreditAmountWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// # Set Fund Account Low Balance Alert
//
// @param request - SetFundAccountLowAvailableAmountAlarmRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetFundAccountLowAvailableAmountAlarmResponse
func (client *Client) SetFundAccountLowAvailableAmountAlarmWithOptions(request *SetFundAccountLowAvailableAmountAlarmRequest, runtime *dara.RuntimeOptions) (_result *SetFundAccountLowAvailableAmountAlarmResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.FundAccountId) {
		body["FundAccountId"] = request.FundAccountId
	}

	if !dara.IsNil(request.ThresholdAmount) {
		body["ThresholdAmount"] = request.ThresholdAmount
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetFundAccountLowAvailableAmountAlarm"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetFundAccountLowAvailableAmountAlarmResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// # Set Fund Account Low Balance Alert
//
// @param request - SetFundAccountLowAvailableAmountAlarmRequest
//
// @return SetFundAccountLowAvailableAmountAlarmResponse
func (client *Client) SetFundAccountLowAvailableAmountAlarm(request *SetFundAccountLowAvailableAmountAlarmRequest) (_result *SetFundAccountLowAvailableAmountAlarmResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SetFundAccountLowAvailableAmountAlarmResponse{}
	_body, _err := client.SetFundAccountLowAvailableAmountAlarmWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 设置节省计划用户级抵扣规则
//
// @param tmpReq - SetSavingPlanUserDeductRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetSavingPlanUserDeductRuleResponse
func (client *Client) SetSavingPlanUserDeductRuleWithOptions(tmpReq *SetSavingPlanUserDeductRuleRequest, runtime *dara.RuntimeOptions) (_result *SetSavingPlanUserDeductRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &SetSavingPlanUserDeductRuleShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.EcIdAccountIds) {
		request.EcIdAccountIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.EcIdAccountIds, dara.String("EcIdAccountIds"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.UserDeductRules) {
		request.UserDeductRulesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.UserDeductRules, dara.String("UserDeductRules"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.EcIdAccountIdsShrink) {
		query["EcIdAccountIds"] = request.EcIdAccountIdsShrink
	}

	if !dara.IsNil(request.Nbid) {
		query["Nbid"] = request.Nbid
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.SpnInstanceCode) {
		body["SpnInstanceCode"] = request.SpnInstanceCode
	}

	if !dara.IsNil(request.UserDeductRulesShrink) {
		body["UserDeductRules"] = request.UserDeductRulesShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetSavingPlanUserDeductRule"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetSavingPlanUserDeductRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 设置节省计划用户级抵扣规则
//
// @param request - SetSavingPlanUserDeductRuleRequest
//
// @return SetSavingPlanUserDeductRuleResponse
func (client *Client) SetSavingPlanUserDeductRule(request *SetSavingPlanUserDeductRuleRequest) (_result *SetSavingPlanUserDeductRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SetSavingPlanUserDeductRuleResponse{}
	_body, _err := client.SetSavingPlanUserDeductRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Claims SLA compensation coupons for the recent two months.
//
// Description:
//
// 1. Call QueryMonthlySlaList to obtain the claimable months and records.
//
// 2. Claim by month or by record.
//
// Note: You can only claim compensation for the recent two months. Historical compensation has been automatically issued.
//
// @param request - SubmitSlaCouponApplyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitSlaCouponApplyResponse
func (client *Client) SubmitSlaCouponApplyWithOptions(request *SubmitSlaCouponApplyRequest, runtime *dara.RuntimeOptions) (_result *SubmitSlaCouponApplyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EcIdAccountIds) {
		query["EcIdAccountIds"] = request.EcIdAccountIds
	}

	if !dara.IsNil(request.Nbid) {
		query["Nbid"] = request.Nbid
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DamagedIds) {
		body["DamagedIds"] = request.DamagedIds
	}

	if !dara.IsNil(request.Month) {
		body["Month"] = request.Month
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitSlaCouponApply"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitSlaCouponApplyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Claims SLA compensation coupons for the recent two months.
//
// Description:
//
// 1. Call QueryMonthlySlaList to obtain the claimable months and records.
//
// 2. Claim by month or by record.
//
// Note: You can only claim compensation for the recent two months. Historical compensation has been automatically issued.
//
// @param request - SubmitSlaCouponApplyRequest
//
// @return SubmitSlaCouponApplyResponse
func (client *Client) SubmitSlaCouponApply(request *SubmitSlaCouponApplyRequest) (_result *SubmitSlaCouponApplyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitSlaCouponApplyResponse{}
	_body, _err := client.SubmitSlaCouponApplyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 升级席位
//
// @param request - UpgradeCreditSeatRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpgradeCreditSeatResponse
func (client *Client) UpgradeCreditSeatWithOptions(request *UpgradeCreditSeatRequest, runtime *dara.RuntimeOptions) (_result *UpgradeCreditSeatResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.Configs) {
		query["Configs"] = request.Configs
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.ProductType) {
		query["ProductType"] = request.ProductType
	}

	if !dara.IsNil(request.SubscriptionType) {
		query["SubscriptionType"] = request.SubscriptionType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpgradeCreditSeat"),
		Version:     dara.String("2023-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpgradeCreditSeatResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 升级席位
//
// @param request - UpgradeCreditSeatRequest
//
// @return UpgradeCreditSeatResponse
func (client *Client) UpgradeCreditSeat(request *UpgradeCreditSeatRequest) (_result *UpgradeCreditSeatResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpgradeCreditSeatResponse{}
	_body, _err := client.UpgradeCreditSeatWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}
