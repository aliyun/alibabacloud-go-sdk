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
	client.ProductId = dara.String("Workorder")
	gatewayClient, _err := gatewayclient.NewClient()
	if _err != nil {
		return _err
	}

	client.Spi = gatewayClient
	client.EndpointRule = dara.String("central")
	client.EndpointMap = map[string]*string{
		"ap-northeast-1":      dara.String("workorder.ap-northeast-1.aliyuncs.com"),
		"ap-southeast-1":      dara.String("workorder.ap-southeast-1.aliyuncs.com"),
		"ap-northeast-2":      dara.String("pai-dlc.ap-northeast-2.aliyuncs.com"),
		"ap-southeast-6":      dara.String("r-kvstore.ap-southeast-6.aliyuncs.com"),
		"ap-southeast-7":      dara.String("clickhouse.aliyuncs.com"),
		"ap-southeast-8":      dara.String("mongodb.ap-southeast-8.aliyuncs.com"),
		"cn-fuzhou":           dara.String("cs.cn-fuzhou.aliyuncs.com"),
		"cn-guangzhou":        dara.String("imm.cn-guangzhou.aliyuncs.com"),
		"cn-heyuan":           dara.String("vpc.cn-heyuan.aliyuncs.com"),
		"cn-nanjing":          dara.String("nlb.cn-nanjing.aliyuncs.com"),
		"cn-wuhan-lr":         dara.String("dts.cn-wuhan-lr.aliyuncs.com"),
		"cn-wulanchabu":       dara.String("paillmtrace.cn-wulanchabu.aliyuncs.com"),
		"cn-zhengzhou-jva":    dara.String("mse.cn-zhengzhou-jva.aliyuncs.com"),
		"cn-zhongwei":         dara.String("eflo-controller.cn-zhongwei.aliyuncs.com"),
		"mq-internet-access":  dara.String("ons-share.aliyuncs.com"),
		"us-southeast-1":      dara.String("oos.us-southeast-1.aliyuncs.com"),
		"sa-east-1":           dara.String("acc.sa-east-1.aliyuncs.com"),
		"na-south-1":          dara.String("mongodb.na-south-1.aliyuncs.com"),
		"eu-west-3":           dara.String("kms.eu-west-3.aliyuncs.com"),
		"eu-west-2":           dara.String("nas.eu-west-2.aliyuncs.com"),
		"public":              dara.String("acm.public.aliyuncs.com"),
		"me-central-1":        dara.String("mse.me-central-1.aliyuncs.com"),
		"cn-wulanchabu-gic-1": dara.String("cs.cn-wulanchabu-gic-1.aliyuncs.com"),
		"cn-heyuan-acdr-1":    dara.String("ros.aliyuncs.com"),
	}
	_err = client.CheckConfig(config)
	if _err != nil {
		return _err
	}
	client.Endpoint, _err = client.GetEndpoint(dara.String("workorder"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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

// @param request - GetAttachTempURLRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAttachTempURLResponse
func (client *Client) GetAttachTempURLWithOptions(request *GetAttachTempURLRequest, runtime *dara.RuntimeOptions) (_result *GetAttachTempURLResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AttachId) {
		query["AttachId"] = request.AttachId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAttachTempURL"),
		Version:     dara.String("2018-10-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAttachTempURLResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// @param request - GetAttachTempURLRequest
//
// @return GetAttachTempURLResponse
func (client *Client) GetAttachTempURL(request *GetAttachTempURLRequest) (_result *GetAttachTempURLResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetAttachTempURLResponse{}
	_body, _err := client.GetAttachTempURLWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}
