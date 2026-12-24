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
	client.ProductId = dara.String("Qwen2BScan")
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
	client.Endpoint, _err = client.GetEndpoint(dara.String("qwen2bscan"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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
// # Qwen2BScan 服务开通：按签名主账号免开通实例，返回实例与订单信息，不执行识别
//
// @param request - OpenQwenScanServiceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return OpenQwenScanServiceResponse
func (client *Client) OpenQwenScanServiceWithOptions(request *OpenQwenScanServiceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *OpenQwenScanServiceResponse, _err error) {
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
		Action:      dara.String("OpenQwenScanService"),
		Version:     dara.String("2026-11-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/qwenscan/open"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &OpenQwenScanServiceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// # Qwen2BScan 服务开通：按签名主账号免开通实例，返回实例与订单信息，不执行识别
//
// @param request - OpenQwenScanServiceRequest
//
// @return OpenQwenScanServiceResponse
func (client *Client) OpenQwenScanService(request *OpenQwenScanServiceRequest) (_result *OpenQwenScanServiceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &OpenQwenScanServiceResponse{}
	_body, _err := client.OpenQwenScanServiceWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 千问文档大模型
//
// @param request - QwenScanDocRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QwenScanDocResponse
func (client *Client) QwenScanDocWithOptions(request *QwenScanDocRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *QwenScanDocResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DataBase64) {
		body["dataBase64"] = request.DataBase64
	}

	if !dara.IsNil(request.DataType) {
		body["dataType"] = request.DataType
	}

	if !dara.IsNil(request.DataUrl) {
		body["dataUrl"] = request.DataUrl
	}

	if !dara.IsNil(request.InputConfigs) {
		body["inputConfigs"] = request.InputConfigs
	}

	if !dara.IsNil(request.ServiceOption) {
		body["serviceOption"] = request.ServiceOption
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QwenScanDoc"),
		Version:     dara.String("2026-11-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/qwenscan/doc"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QwenScanDocResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 千问文档大模型
//
// @param request - QwenScanDocRequest
//
// @return QwenScanDocResponse
func (client *Client) QwenScanDoc(request *QwenScanDocRequest) (_result *QwenScanDocResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QwenScanDocResponse{}
	_body, _err := client.QwenScanDocWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 千问AI套件智能扫描
//
// @param request - QwenScanOcrRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QwenScanOcrResponse
func (client *Client) QwenScanOcrWithOptions(request *QwenScanOcrRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *QwenScanOcrResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DataBase64) {
		body["dataBase64"] = request.DataBase64
	}

	if !dara.IsNil(request.DataType) {
		body["dataType"] = request.DataType
	}

	if !dara.IsNil(request.DataUrl) {
		body["dataUrl"] = request.DataUrl
	}

	if !dara.IsNil(request.InputConfigs) {
		body["inputConfigs"] = request.InputConfigs
	}

	if !dara.IsNil(request.ServiceOption) {
		body["serviceOption"] = request.ServiceOption
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QwenScanOcr"),
		Version:     dara.String("2026-11-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/qwenscan/ocr"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QwenScanOcrResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 千问AI套件智能扫描
//
// @param request - QwenScanOcrRequest
//
// @return QwenScanOcrResponse
func (client *Client) QwenScanOcr(request *QwenScanOcrRequest) (_result *QwenScanOcrResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QwenScanOcrResponse{}
	_body, _err := client.QwenScanOcrWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}
