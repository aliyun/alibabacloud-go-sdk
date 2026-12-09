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
	client.ProductId = dara.String("Drds")
	gatewayClient, _err := gatewayclient.NewClient()
	if _err != nil {
		return _err
	}

	client.Spi = gatewayClient
	client.EndpointRule = dara.String("regional")
	client.EndpointMap = map[string]*string{
		"ap-northeast-1":              dara.String("drds.ap-southeast-1.aliyuncs.com"),
		"ap-northeast-2-pop":          dara.String("drds.ap-southeast-1.aliyuncs.com"),
		"ap-south-1":                  dara.String("drds.ap-southeast-1.aliyuncs.com"),
		"ap-southeast-2":              dara.String("drds.ap-southeast-1.aliyuncs.com"),
		"ap-southeast-3":              dara.String("drds.ap-southeast-1.aliyuncs.com"),
		"ap-southeast-5":              dara.String("drds.ap-southeast-1.aliyuncs.com"),
		"cn-beijing-finance-1":        dara.String("drds.aliyuncs.com"),
		"cn-beijing-finance-pop":      dara.String("drds.aliyuncs.com"),
		"cn-beijing-gov-1":            dara.String("drds.aliyuncs.com"),
		"cn-beijing-nu16-b01":         dara.String("drds.aliyuncs.com"),
		"cn-chengdu":                  dara.String("drds.aliyuncs.com"),
		"cn-edge-1":                   dara.String("drds.aliyuncs.com"),
		"cn-fujian":                   dara.String("drds.aliyuncs.com"),
		"cn-haidian-cm12-c01":         dara.String("drds.aliyuncs.com"),
		"cn-hangzhou-bj-b01":          dara.String("drds.aliyuncs.com"),
		"cn-hangzhou-finance":         dara.String("drds.aliyuncs.com"),
		"cn-hangzhou-internal-prod-1": dara.String("drds.aliyuncs.com"),
		"cn-hangzhou-internal-test-1": dara.String("drds.aliyuncs.com"),
		"cn-hangzhou-internal-test-2": dara.String("drds.aliyuncs.com"),
		"cn-hangzhou-internal-test-3": dara.String("drds.aliyuncs.com"),
		"cn-hangzhou-test-306":        dara.String("drds.aliyuncs.com"),
		"cn-hongkong-finance-pop":     dara.String("drds.aliyuncs.com"),
		"cn-qingdao-nebula":           dara.String("drds.aliyuncs.com"),
		"cn-shanghai-et15-b01":        dara.String("drds.aliyuncs.com"),
		"cn-shanghai-et2-b01":         dara.String("drds.aliyuncs.com"),
		"cn-shanghai-inner":           dara.String("drds.aliyuncs.com"),
		"cn-shanghai-internal-test-1": dara.String("drds.aliyuncs.com"),
		"cn-shenzhen-inner":           dara.String("drds.aliyuncs.com"),
		"cn-shenzhen-st4-d01":         dara.String("drds.aliyuncs.com"),
		"cn-shenzhen-su18-b01":        dara.String("drds.aliyuncs.com"),
		"cn-wuhan":                    dara.String("drds.aliyuncs.com"),
		"cn-yushanfang":               dara.String("drds.aliyuncs.com"),
		"cn-zhangbei-na61-b01":        dara.String("drds.aliyuncs.com"),
		"cn-zhangjiakou-na62-a01":     dara.String("drds.aliyuncs.com"),
		"cn-zhengzhou-nebula-1":       dara.String("drds.aliyuncs.com"),
		"eu-central-1":                dara.String("drds.ap-southeast-1.aliyuncs.com"),
		"eu-west-1":                   dara.String("drds.ap-southeast-1.aliyuncs.com"),
		"eu-west-1-oxs":               dara.String("drds.ap-southeast-1.aliyuncs.com"),
		"me-east-1":                   dara.String("drds.ap-southeast-1.aliyuncs.com"),
		"rus-west-1-pop":              dara.String("drds.ap-southeast-1.aliyuncs.com"),
		"us-west-1":                   dara.String("drds.ap-southeast-1.aliyuncs.com"),
	}
	_err = client.CheckConfig(config)
	if _err != nil {
		return _err
	}
	client.Endpoint, _err = client.GetEndpoint(dara.String("drds"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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

// @param request - OrderRefundRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return OrderRefundResponse
func (client *Client) OrderRefundWithOptions(request *OrderRefundRequest, runtime *dara.RuntimeOptions) (_result *OrderRefundResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Data) {
		query["data"] = request.Data
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("OrderRefund"),
		Version:     dara.String("2016-05-06"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &OrderRefundResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// @param request - OrderRefundRequest
//
// @return OrderRefundResponse
func (client *Client) OrderRefund(request *OrderRefundRequest) (_result *OrderRefundResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &OrderRefundResponse{}
	_body, _err := client.OrderRefundWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}
