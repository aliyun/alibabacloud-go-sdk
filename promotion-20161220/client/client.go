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
	client.ProductId = dara.String("Promotion")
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
	client.Endpoint, _err = client.GetEndpoint(dara.String("promotion"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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

// @param request - CheckCodeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CheckCodeResponse
func (client *Client) CheckCodeWithOptions(request *CheckCodeRequest, runtime *dara.RuntimeOptions) (_result *CheckCodeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Aliuid) {
		query["aliuid"] = request.Aliuid
	}

	if !dara.IsNil(request.Code) {
		query["code"] = request.Code
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CheckCode"),
		Version:     dara.String("2016-12-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CheckCodeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// @param request - CheckCodeRequest
//
// @return CheckCodeResponse
func (client *Client) CheckCode(request *CheckCodeRequest) (_result *CheckCodeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CheckCodeResponse{}
	_body, _err := client.CheckCodeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// @param request - ClaimCodeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ClaimCodeResponse
func (client *Client) ClaimCodeWithOptions(request *ClaimCodeRequest, runtime *dara.RuntimeOptions) (_result *ClaimCodeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Aliuid) {
		query["aliuid"] = request.Aliuid
	}

	if !dara.IsNil(request.DefinitionCode) {
		query["definitionCode"] = request.DefinitionCode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ClaimCode"),
		Version:     dara.String("2016-12-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ClaimCodeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// @param request - ClaimCodeRequest
//
// @return ClaimCodeResponse
func (client *Client) ClaimCode(request *ClaimCodeRequest) (_result *ClaimCodeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ClaimCodeResponse{}
	_body, _err := client.ClaimCodeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// @param request - FindCodeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return FindCodeResponse
func (client *Client) FindCodeWithOptions(request *FindCodeRequest, runtime *dara.RuntimeOptions) (_result *FindCodeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Code) {
		query["code"] = request.Code
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("FindCode"),
		Version:     dara.String("2016-12-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &FindCodeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// @param request - FindCodeRequest
//
// @return FindCodeResponse
func (client *Client) FindCode(request *FindCodeRequest) (_result *FindCodeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &FindCodeResponse{}
	_body, _err := client.FindCodeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// @param request - FindLatestUserCodeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return FindLatestUserCodeResponse
func (client *Client) FindLatestUserCodeWithOptions(request *FindLatestUserCodeRequest, runtime *dara.RuntimeOptions) (_result *FindLatestUserCodeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Aliuid) {
		query["aliuid"] = request.Aliuid
	}

	if !dara.IsNil(request.DefinitionCode) {
		query["definitionCode"] = request.DefinitionCode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("FindLatestUserCode"),
		Version:     dara.String("2016-12-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &FindLatestUserCodeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// @param request - FindLatestUserCodeRequest
//
// @return FindLatestUserCodeResponse
func (client *Client) FindLatestUserCode(request *FindLatestUserCodeRequest) (_result *FindLatestUserCodeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &FindLatestUserCodeResponse{}
	_body, _err := client.FindLatestUserCodeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// @param request - GetClickDetailRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetClickDetailResponse
func (client *Client) GetClickDetailWithOptions(request *GetClickDetailRequest, runtime *dara.RuntimeOptions) (_result *GetClickDetailResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Channel) {
		query["channel"] = request.Channel
	}

	if !dara.IsNil(request.NeedToDecrypt) {
		query["needToDecrypt"] = request.NeedToDecrypt
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetClickDetail"),
		Version:     dara.String("2016-12-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetClickDetailResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// @param request - GetClickDetailRequest
//
// @return GetClickDetailResponse
func (client *Client) GetClickDetail(request *GetClickDetailRequest) (_result *GetClickDetailResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetClickDetailResponse{}
	_body, _err := client.GetClickDetailWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// @param request - GetPromotionClickDetailRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetPromotionClickDetailResponse
func (client *Client) GetPromotionClickDetailWithOptions(request *GetPromotionClickDetailRequest, runtime *dara.RuntimeOptions) (_result *GetPromotionClickDetailResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Channel) {
		query["channel"] = request.Channel
	}

	if !dara.IsNil(request.NeedToDecrypt) {
		query["needToDecrypt"] = request.NeedToDecrypt
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetPromotionClickDetail"),
		Version:     dara.String("2016-12-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetPromotionClickDetailResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// @param request - GetPromotionClickDetailRequest
//
// @return GetPromotionClickDetailResponse
func (client *Client) GetPromotionClickDetail(request *GetPromotionClickDetailRequest) (_result *GetPromotionClickDetailResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetPromotionClickDetailResponse{}
	_body, _err := client.GetPromotionClickDetailWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// @param request - SaveCodeCommonUseLogRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SaveCodeCommonUseLogResponse
func (client *Client) SaveCodeCommonUseLogWithOptions(request *SaveCodeCommonUseLogRequest, runtime *dara.RuntimeOptions) (_result *SaveCodeCommonUseLogResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CodeId) {
		query["codeId"] = request.CodeId
	}

	if !dara.IsNil(request.Memo) {
		query["memo"] = request.Memo
	}

	if !dara.IsNil(request.UsedAliyunId) {
		query["usedAliyunId"] = request.UsedAliyunId
	}

	if !dara.IsNil(request.UsedScene) {
		query["usedScene"] = request.UsedScene
	}

	if !dara.IsNil(request.UsedTime) {
		query["usedTime"] = request.UsedTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SaveCodeCommonUseLog"),
		Version:     dara.String("2016-12-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SaveCodeCommonUseLogResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// @param request - SaveCodeCommonUseLogRequest
//
// @return SaveCodeCommonUseLogResponse
func (client *Client) SaveCodeCommonUseLog(request *SaveCodeCommonUseLogRequest) (_result *SaveCodeCommonUseLogResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SaveCodeCommonUseLogResponse{}
	_body, _err := client.SaveCodeCommonUseLogWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}
