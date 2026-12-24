// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"context"
	openapiutil "github.com/alibabacloud-go/darabonba-openapi/v2/utils"
	"github.com/alibabacloud-go/tea/dara"
)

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
func (client *Client) OpenQwenScanServiceWithContext(ctx context.Context, request *OpenQwenScanServiceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *OpenQwenScanServiceResponse, _err error) {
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
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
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
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QwenScanDocResponse
func (client *Client) QwenScanDocWithContext(ctx context.Context, request *QwenScanDocRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *QwenScanDocResponse, _err error) {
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
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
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
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QwenScanOcrResponse
func (client *Client) QwenScanOcrWithContext(ctx context.Context, request *QwenScanOcrRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *QwenScanOcrResponse, _err error) {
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
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}
