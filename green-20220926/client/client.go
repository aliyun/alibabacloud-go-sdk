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
	client.ProductId = dara.String("Green")
	gatewayClient, _err := gatewayclient.NewClient()
	if _err != nil {
		return _err
	}

	client.Spi = gatewayClient
	client.EndpointRule = dara.String("regional")
	client.EndpointMap = map[string]*string{
		"ap-northeast-1":        dara.String("green.ap-southeast-1.aliyuncs.com"),
		"ap-south-1":            dara.String("green.ap-southeast-1.aliyuncs.com"),
		"ap-southeast-2":        dara.String("green.ap-southeast-1.aliyuncs.com"),
		"ap-southeast-3":        dara.String("green.ap-southeast-1.aliyuncs.com"),
		"ap-southeast-5":        dara.String("green.ap-southeast-1.aliyuncs.com"),
		"cn-chengdu":            dara.String("green.aliyuncs.com"),
		"cn-hongkong":           dara.String("green.aliyuncs.com"),
		"cn-huhehaote":          dara.String("green.aliyuncs.com"),
		"cn-qingdao":            dara.String("green.aliyuncs.com"),
		"cn-zhangjiakou":        dara.String("green.aliyuncs.com"),
		"eu-central-1":          dara.String("green.ap-southeast-1.aliyuncs.com"),
		"eu-west-1":             dara.String("green.ap-southeast-1.aliyuncs.com"),
		"me-east-1":             dara.String("green.ap-southeast-1.aliyuncs.com"),
		"us-east-1":             dara.String("green.ap-southeast-1.aliyuncs.com"),
		"cn-hangzhou-finance":   dara.String("green.aliyuncs.com"),
		"cn-shenzhen-finance-1": dara.String("green.aliyuncs.com"),
		"cn-shanghai-finance-1": dara.String("green.aliyuncs.com"),
		"cn-north-2-gov-1":      dara.String("green.aliyuncs.com"),
		"cn-shenzhen":           dara.String("green-cip.cn-shenzhen.aliyuncs.com"),
		"cn-beijing":            dara.String("green-cip.cn-beijing.aliyuncs.com"),
		"cn-shanghai":           dara.String("green-cip.cn-shanghai.aliyuncs.com"),
		"ap-southeast-1":        dara.String("green-cip.ap-southeast-1.aliyuncs.com"),
		"cn-hangzhou":           dara.String("green-cip.cn-hangzhou.aliyuncs.com"),
	}
	_err = client.CheckConfig(config)
	if _err != nil {
		return _err
	}
	client.Endpoint, _err = client.GetEndpoint(dara.String("green"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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
// Adds fallback answers.
//
// @param request - AddAnswerSampleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddAnswerSampleResponse
func (client *Client) AddAnswerSampleWithOptions(request *AddAnswerSampleRequest, runtime *dara.RuntimeOptions) (_result *AddAnswerSampleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.LibId) {
		query["LibId"] = request.LibId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SampleObject) {
		query["SampleObject"] = request.SampleObject
	}

	if !dara.IsNil(request.Samples) {
		query["Samples"] = request.Samples
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddAnswerSample"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddAnswerSampleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds fallback answers.
//
// @param request - AddAnswerSampleRequest
//
// @return AddAnswerSampleResponse
func (client *Client) AddAnswerSample(request *AddAnswerSampleRequest) (_result *AddAnswerSampleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddAnswerSampleResponse{}
	_body, _err := client.AddAnswerSampleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Adds agent configurations to an application.
//
// @param request - AddAppAgentRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddAppAgentResponse
func (client *Client) AddAppAgentWithOptions(request *AddAppAgentRequest, runtime *dara.RuntimeOptions) (_result *AddAppAgentResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AgentId) {
		query["AgentId"] = request.AgentId
	}

	if !dara.IsNil(request.AgentName) {
		query["AgentName"] = request.AgentName
	}

	if !dara.IsNil(request.AppId) {
		query["AppId"] = request.AppId
	}

	if !dara.IsNil(request.Enable) {
		query["Enable"] = request.Enable
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddAppAgent"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddAppAgentResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds agent configurations to an application.
//
// @param request - AddAppAgentRequest
//
// @return AddAppAgentResponse
func (client *Client) AddAppAgent(request *AddAppAgentRequest) (_result *AddAppAgentResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddAppAgentResponse{}
	_body, _err := client.AddAppAgentWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an application configuration.
//
// @param request - AddAppConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddAppConfigResponse
func (client *Client) AddAppConfigWithOptions(request *AddAppConfigRequest, runtime *dara.RuntimeOptions) (_result *AddAppConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Classify) {
		query["Classify"] = request.Classify
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.SysAppId) {
		query["SysAppId"] = request.SysAppId
	}

	if !dara.IsNil(request.Type) {
		query["Type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddAppConfig"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddAppConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an application configuration.
//
// @param request - AddAppConfigRequest
//
// @return AddAppConfigResponse
func (client *Client) AddAppConfig(request *AddAppConfigRequest) (_result *AddAppConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddAppConfigResponse{}
	_body, _err := client.AddAppConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an image library.
//
// @param request - AddImageLibRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddImageLibResponse
func (client *Client) AddImageLibWithOptions(request *AddImageLibRequest, runtime *dara.RuntimeOptions) (_result *AddImageLibResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Comment) {
		body["Comment"] = request.Comment
	}

	if !dara.IsNil(request.LibName) {
		body["LibName"] = request.LibName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddImageLib"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddImageLibResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an image library.
//
// @param request - AddImageLibRequest
//
// @return AddImageLibResponse
func (client *Client) AddImageLib(request *AddImageLibRequest) (_result *AddImageLibResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddImageLibResponse{}
	_body, _err := client.AddImageLibWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Adds multiple images to an image library.
//
// Description:
//
// Adds multiple images to an image library. Before calling this operation, call GetUploadInfo to obtain the Object Storage Service (OSS) upload credentials (Host, Policy, Signature, SecurityToken, and Key). Use the credentials to upload images to the returned Host. Finally, pass the Key value returned by GetUploadInfo as the ImgUrl parameter to this operation.
//
// @param request - AddImages2LibRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddImages2LibResponse
func (client *Client) AddImages2LibWithOptions(request *AddImages2LibRequest, runtime *dara.RuntimeOptions) (_result *AddImages2LibResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ImgUrl) {
		body["ImgUrl"] = request.ImgUrl
	}

	if !dara.IsNil(request.LibId) {
		body["LibId"] = request.LibId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddImages2Lib"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddImages2LibResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds multiple images to an image library.
//
// Description:
//
// Adds multiple images to an image library. Before calling this operation, call GetUploadInfo to obtain the Object Storage Service (OSS) upload credentials (Host, Policy, Signature, SecurityToken, and Key). Use the credentials to upload images to the returned Host. Finally, pass the Key value returned by GetUploadInfo as the ImgUrl parameter to this operation.
//
// @param request - AddImages2LibRequest
//
// @return AddImages2LibResponse
func (client *Client) AddImages2Lib(request *AddImages2LibRequest) (_result *AddImages2LibResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddImages2LibResponse{}
	_body, _err := client.AddImages2LibWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a keyword library.
//
// @param request - AddKeywordLibRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddKeywordLibResponse
func (client *Client) AddKeywordLibWithOptions(request *AddKeywordLibRequest, runtime *dara.RuntimeOptions) (_result *AddKeywordLibResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Properties) {
		query["Properties"] = request.Properties
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TenantCode) {
		query["TenantCode"] = request.TenantCode
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Keywords) {
		body["Keywords"] = request.Keywords
	}

	if !dara.IsNil(request.KeywordsObject) {
		body["KeywordsObject"] = request.KeywordsObject
	}

	if !dara.IsNil(request.LibName) {
		body["LibName"] = request.LibName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddKeywordLib"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddKeywordLibResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a keyword library.
//
// @param request - AddKeywordLibRequest
//
// @return AddKeywordLibResponse
func (client *Client) AddKeywordLib(request *AddKeywordLibRequest) (_result *AddKeywordLibResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddKeywordLibResponse{}
	_body, _err := client.AddKeywordLibWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Adds keywords.
//
// @param request - AddKeywordsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddKeywordsResponse
func (client *Client) AddKeywordsWithOptions(request *AddKeywordsRequest, runtime *dara.RuntimeOptions) (_result *AddKeywordsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TenantCode) {
		query["TenantCode"] = request.TenantCode
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Keywords) {
		body["Keywords"] = request.Keywords
	}

	if !dara.IsNil(request.KeywordsObject) {
		body["KeywordsObject"] = request.KeywordsObject
	}

	if !dara.IsNil(request.LibId) {
		body["LibId"] = request.LibId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddKeywords"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddKeywordsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds keywords.
//
// @param request - AddKeywordsRequest
//
// @return AddKeywordsResponse
func (client *Client) AddKeywords(request *AddKeywordsRequest) (_result *AddKeywordsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddKeywordsResponse{}
	_body, _err := client.AddKeywordsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Adds keywords.
//
// @param request - AddKeywordsToLibRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddKeywordsToLibResponse
func (client *Client) AddKeywordsToLibWithOptions(request *AddKeywordsToLibRequest, runtime *dara.RuntimeOptions) (_result *AddKeywordsToLibResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Properties) {
		query["Properties"] = request.Properties
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TenantCode) {
		query["TenantCode"] = request.TenantCode
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Keywords) {
		body["Keywords"] = request.Keywords
	}

	if !dara.IsNil(request.KeywordsObject) {
		body["KeywordsObject"] = request.KeywordsObject
	}

	if !dara.IsNil(request.LibId) {
		body["LibId"] = request.LibId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddKeywordsToLib"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddKeywordsToLibResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds keywords.
//
// @param request - AddKeywordsToLibRequest
//
// @return AddKeywordsToLibResponse
func (client *Client) AddKeywordsToLib(request *AddKeywordsToLibRequest) (_result *AddKeywordsToLibResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddKeywordsToLibResponse{}
	_body, _err := client.AddKeywordsToLibWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Cancels an OSS scan task.
//
// @param request - CancelStockOssCheckTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CancelStockOssCheckTaskResponse
func (client *Client) CancelStockOssCheckTaskWithOptions(request *CancelStockOssCheckTaskRequest, runtime *dara.RuntimeOptions) (_result *CancelStockOssCheckTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TaskId) {
		query["TaskId"] = request.TaskId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CancelStockOssCheckTask"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CancelStockOssCheckTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Cancels an OSS scan task.
//
// @param request - CancelStockOssCheckTaskRequest
//
// @return CancelStockOssCheckTaskResponse
func (client *Client) CancelStockOssCheckTask(request *CancelStockOssCheckTaskRequest) (_result *CancelStockOssCheckTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CancelStockOssCheckTaskResponse{}
	_body, _err := client.CancelStockOssCheckTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Confirms the activation of AI application protection.
//
// @param request - ConfirmAiAppScanRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ConfirmAiAppScanResponse
func (client *Client) ConfirmAiAppScanWithOptions(request *ConfirmAiAppScanRequest, runtime *dara.RuntimeOptions) (_result *ConfirmAiAppScanResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CommodityCode) {
		query["CommodityCode"] = request.CommodityCode
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ConfirmAiAppScan"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ConfirmAiAppScanResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Confirms the activation of AI application protection.
//
// @param request - ConfirmAiAppScanRequest
//
// @return ConfirmAiAppScanResponse
func (client *Client) ConfirmAiAppScan(request *ConfirmAiAppScanRequest) (_result *ConfirmAiAppScanResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ConfirmAiAppScanResponse{}
	_body, _err := client.ConfirmAiAppScanWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Copies the app configuration.
//
// @param request - CopyAppConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CopyAppConfigResponse
func (client *Client) CopyAppConfigWithOptions(request *CopyAppConfigRequest, runtime *dara.RuntimeOptions) (_result *CopyAppConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppId) {
		query["AppId"] = request.AppId
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CopyAppConfig"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CopyAppConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Copies the app configuration.
//
// @param request - CopyAppConfigRequest
//
// @return CopyAppConfigResponse
func (client *Client) CopyAppConfig(request *CopyAppConfigRequest) (_result *CopyAppConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CopyAppConfigResponse{}
	_body, _err := client.CopyAppConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Copies a service.
//
// @param request - CopyServiceConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CopyServiceConfigResponse
func (client *Client) CopyServiceConfigWithOptions(request *CopyServiceConfigRequest, runtime *dara.RuntimeOptions) (_result *CopyServiceConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ResourceType) {
		body["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.ServiceCode) {
		body["ServiceCode"] = request.ServiceCode
	}

	if !dara.IsNil(request.ServiceDesc) {
		body["ServiceDesc"] = request.ServiceDesc
	}

	if !dara.IsNil(request.ServiceName) {
		body["ServiceName"] = request.ServiceName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CopyServiceConfig"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CopyServiceConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Copies a service.
//
// @param request - CopyServiceConfigRequest
//
// @return CopyServiceConfigResponse
func (client *Client) CopyServiceConfig(request *CopyServiceConfigRequest) (_result *CopyServiceConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CopyServiceConfigResponse{}
	_body, _err := client.CopyServiceConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an OSS scan task.
//
// @param request - CreatStockOssCheckTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreatStockOssCheckTaskResponse
func (client *Client) CreatStockOssCheckTaskWithOptions(request *CreatStockOssCheckTaskRequest, runtime *dara.RuntimeOptions) (_result *CreatStockOssCheckTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BucketPrefixFilterConfig) {
		query["BucketPrefixFilterConfig"] = request.BucketPrefixFilterConfig
	}

	if !dara.IsNil(request.Buckets) {
		query["Buckets"] = request.Buckets
	}

	if !dara.IsNil(request.CallbackId) {
		query["CallbackId"] = request.CallbackId
	}

	if !dara.IsNil(request.DistinctHistoryTasks) {
		query["DistinctHistoryTasks"] = request.DistinctHistoryTasks
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.ExecuteDate) {
		query["ExecuteDate"] = request.ExecuteDate
	}

	if !dara.IsNil(request.ExecuteTime) {
		query["ExecuteTime"] = request.ExecuteTime
	}

	if !dara.IsNil(request.Freeze) {
		query["Freeze"] = request.Freeze
	}

	if !dara.IsNil(request.FreezeHighRisk1) {
		query["FreezeHighRisk1"] = request.FreezeHighRisk1
	}

	if !dara.IsNil(request.FreezeHighRisk2) {
		query["FreezeHighRisk2"] = request.FreezeHighRisk2
	}

	if !dara.IsNil(request.FreezeMediumRisk1) {
		query["FreezeMediumRisk1"] = request.FreezeMediumRisk1
	}

	if !dara.IsNil(request.FreezeMediumRisk2) {
		query["FreezeMediumRisk2"] = request.FreezeMediumRisk2
	}

	if !dara.IsNil(request.FreezeRestorePath) {
		query["FreezeRestorePath"] = request.FreezeRestorePath
	}

	if !dara.IsNil(request.FreezeType) {
		query["FreezeType"] = request.FreezeType
	}

	if !dara.IsNil(request.IsInc) {
		query["IsInc"] = request.IsInc
	}

	if !dara.IsNil(request.MediaType) {
		query["MediaType"] = request.MediaType
	}

	if !dara.IsNil(request.PrefixFilterType) {
		query["PrefixFilterType"] = request.PrefixFilterType
	}

	if !dara.IsNil(request.PrefixFilters) {
		query["PrefixFilters"] = request.PrefixFilters
	}

	if !dara.IsNil(request.Priority) {
		query["Priority"] = request.Priority
	}

	if !dara.IsNil(request.Referer) {
		query["Referer"] = request.Referer
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ScanLimit) {
		query["ScanLimit"] = request.ScanLimit
	}

	if !dara.IsNil(request.ScanNoFileType) {
		query["ScanNoFileType"] = request.ScanNoFileType
	}

	if !dara.IsNil(request.ScanResourceType) {
		query["ScanResourceType"] = request.ScanResourceType
	}

	if !dara.IsNil(request.ScanService) {
		query["ScanService"] = request.ScanService
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.TaskCycle) {
		query["TaskCycle"] = request.TaskCycle
	}

	if !dara.IsNil(request.TaskName) {
		query["TaskName"] = request.TaskName
	}

	if !dara.IsNil(request.TaskType) {
		query["TaskType"] = request.TaskType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreatStockOssCheckTask"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreatStockOssCheckTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an OSS scan task.
//
// @param request - CreatStockOssCheckTaskRequest
//
// @return CreatStockOssCheckTaskResponse
func (client *Client) CreatStockOssCheckTask(request *CreatStockOssCheckTaskRequest) (_result *CreatStockOssCheckTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreatStockOssCheckTaskResponse{}
	_body, _err := client.CreatStockOssCheckTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a fallback answer library.
//
// @param request - CreateAnswerLibRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateAnswerLibResponse
func (client *Client) CreateAnswerLibWithOptions(request *CreateAnswerLibRequest, runtime *dara.RuntimeOptions) (_result *CreateAnswerLibResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.LibName) {
		body["LibName"] = request.LibName
	}

	if !dara.IsNil(request.SampleBucket) {
		body["SampleBucket"] = request.SampleBucket
	}

	if !dara.IsNil(request.SampleObject) {
		body["SampleObject"] = request.SampleObject
	}

	if !dara.IsNil(request.Samples) {
		body["Samples"] = request.Samples
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateAnswerLib"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateAnswerLibResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a fallback answer library.
//
// @param request - CreateAnswerLibRequest
//
// @return CreateAnswerLibResponse
func (client *Client) CreateAnswerLib(request *CreateAnswerLibRequest) (_result *CreateAnswerLibResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateAnswerLibResponse{}
	_body, _err := client.CreateAnswerLibWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an app configuration.
//
// @param request - CreateAppConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateAppConfigResponse
func (client *Client) CreateAppConfigWithOptions(request *CreateAppConfigRequest, runtime *dara.RuntimeOptions) (_result *CreateAppConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.SysAppId) {
		query["SysAppId"] = request.SysAppId
	}

	if !dara.IsNil(request.Type) {
		query["Type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateAppConfig"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateAppConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an app configuration.
//
// @param request - CreateAppConfigRequest
//
// @return CreateAppConfigResponse
func (client *Client) CreateAppConfig(request *CreateAppConfigRequest) (_result *CreateAppConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateAppConfigResponse{}
	_body, _err := client.CreateAppConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a message notification.
//
// @param request - CreateCallbackRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateCallbackResponse
func (client *Client) CreateCallbackWithOptions(request *CreateCallbackRequest, runtime *dara.RuntimeOptions) (_result *CreateCallbackResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CryptType) {
		body["CryptType"] = request.CryptType
	}

	if !dara.IsNil(request.Name) {
		body["Name"] = request.Name
	}

	if !dara.IsNil(request.Scope) {
		body["Scope"] = request.Scope
	}

	if !dara.IsNil(request.Url) {
		body["Url"] = request.Url
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateCallback"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateCallbackResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a message notification.
//
// @param request - CreateCallbackRequest
//
// @return CreateCallbackResponse
func (client *Client) CreateCallback(request *CreateCallbackRequest) (_result *CreateCallbackResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateCallbackResponse{}
	_body, _err := client.CreateCallbackWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an image library.
//
// Description:
//
// Before you call this operation, make sure that the following conditions are met:
//
// 1. You have activated [Content Moderation Enhanced Edition](https://common-buy.aliyun.com/?commodityCode=lvwang_cip_public_cn).
//
// 2. You fully understand the [billing methods and pricing](https://help.aliyun.com/document_detail/467826.html?#section-h06-qz6-1pt) of Image Moderation Enhanced Edition.
//
// 3. For more information about how to use the API operation and its parameters, refer to the [API reference](https://help.aliyun.com/document_detail/467829.html).
//
// @param request - CreateImageLibRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateImageLibResponse
func (client *Client) CreateImageLibWithOptions(request *CreateImageLibRequest, runtime *dara.RuntimeOptions) (_result *CreateImageLibResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Comment) {
		body["Comment"] = request.Comment
	}

	if !dara.IsNil(request.LibName) {
		body["LibName"] = request.LibName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateImageLib"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateImageLibResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an image library.
//
// Description:
//
// Before you call this operation, make sure that the following conditions are met:
//
// 1. You have activated [Content Moderation Enhanced Edition](https://common-buy.aliyun.com/?commodityCode=lvwang_cip_public_cn).
//
// 2. You fully understand the [billing methods and pricing](https://help.aliyun.com/document_detail/467826.html?#section-h06-qz6-1pt) of Image Moderation Enhanced Edition.
//
// 3. For more information about how to use the API operation and its parameters, refer to the [API reference](https://help.aliyun.com/document_detail/467829.html).
//
// @param request - CreateImageLibRequest
//
// @return CreateImageLibResponse
func (client *Client) CreateImageLib(request *CreateImageLibRequest) (_result *CreateImageLibResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateImageLibResponse{}
	_body, _err := client.CreateImageLibWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an online detection task.
//
// @param request - CreateOnlineTestRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateOnlineTestResponse
func (client *Client) CreateOnlineTestWithOptions(request *CreateOnlineTestRequest, runtime *dara.RuntimeOptions) (_result *CreateOnlineTestResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DataId) {
		query["DataId"] = request.DataId
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.ServiceCode) {
		query["ServiceCode"] = request.ServiceCode
	}

	if !dara.IsNil(request.Url) {
		query["Url"] = request.Url
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateOnlineTest"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateOnlineTestResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an online detection task.
//
// @param request - CreateOnlineTestRequest
//
// @return CreateOnlineTestResponse
func (client *Client) CreateOnlineTest(request *CreateOnlineTestRequest) (_result *CreateOnlineTestResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateOnlineTestResponse{}
	_body, _err := client.CreateOnlineTestWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs pre-checks before creating an OSS scan task.
//
// @param request - CreatePreCheckRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreatePreCheckResponse
func (client *Client) CreatePreCheckWithOptions(request *CreatePreCheckRequest, runtime *dara.RuntimeOptions) (_result *CreatePreCheckResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.BucketPrefixFilterConfig) {
		body["BucketPrefixFilterConfig"] = request.BucketPrefixFilterConfig
	}

	if !dara.IsNil(request.Buckets) {
		body["Buckets"] = request.Buckets
	}

	if !dara.IsNil(request.DistinctHistoryTasks) {
		body["DistinctHistoryTasks"] = request.DistinctHistoryTasks
	}

	if !dara.IsNil(request.EndTime) {
		body["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.IsInc) {
		body["IsInc"] = request.IsInc
	}

	if !dara.IsNil(request.MediaType) {
		body["MediaType"] = request.MediaType
	}

	if !dara.IsNil(request.PrefixFilterType) {
		body["PrefixFilterType"] = request.PrefixFilterType
	}

	if !dara.IsNil(request.PrefixFilters) {
		body["PrefixFilters"] = request.PrefixFilters
	}

	if !dara.IsNil(request.Priority) {
		body["Priority"] = request.Priority
	}

	if !dara.IsNil(request.ScanLimit) {
		body["ScanLimit"] = request.ScanLimit
	}

	if !dara.IsNil(request.ScanNoFileType) {
		body["ScanNoFileType"] = request.ScanNoFileType
	}

	if !dara.IsNil(request.ScanService) {
		body["ScanService"] = request.ScanService
	}

	if !dara.IsNil(request.StartTime) {
		body["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.TaskName) {
		body["TaskName"] = request.TaskName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreatePreCheck"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreatePreCheckResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs pre-checks before creating an OSS scan task.
//
// @param request - CreatePreCheckRequest
//
// @return CreatePreCheckResponse
func (client *Client) CreatePreCheck(request *CreatePreCheckRequest) (_result *CreatePreCheckResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreatePreCheckResponse{}
	_body, _err := client.CreatePreCheckWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a proxy answer library.
//
// @param request - DeleteAnswerLibRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteAnswerLibResponse
func (client *Client) DeleteAnswerLibWithOptions(request *DeleteAnswerLibRequest, runtime *dara.RuntimeOptions) (_result *DeleteAnswerLibResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.LibId) {
		query["LibId"] = request.LibId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteAnswerLib"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteAnswerLibResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a proxy answer library.
//
// @param request - DeleteAnswerLibRequest
//
// @return DeleteAnswerLibResponse
func (client *Client) DeleteAnswerLib(request *DeleteAnswerLibRequest) (_result *DeleteAnswerLibResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteAnswerLibResponse{}
	_body, _err := client.DeleteAnswerLibWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes proxy answers.
//
// @param request - DeleteAnswerSampleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteAnswerSampleResponse
func (client *Client) DeleteAnswerSampleWithOptions(request *DeleteAnswerSampleRequest, runtime *dara.RuntimeOptions) (_result *DeleteAnswerSampleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Ids) {
		body["Ids"] = request.Ids
	}

	if !dara.IsNil(request.LibId) {
		body["LibId"] = request.LibId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteAnswerSample"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteAnswerSampleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes proxy answers.
//
// @param request - DeleteAnswerSampleRequest
//
// @return DeleteAnswerSampleResponse
func (client *Client) DeleteAnswerSample(request *DeleteAnswerSampleRequest) (_result *DeleteAnswerSampleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteAnswerSampleResponse{}
	_body, _err := client.DeleteAnswerSampleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes the agent configuration.
//
// @param request - DeleteAppAgentRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteAppAgentResponse
func (client *Client) DeleteAppAgentWithOptions(request *DeleteAppAgentRequest, runtime *dara.RuntimeOptions) (_result *DeleteAppAgentResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AgentId) {
		query["AgentId"] = request.AgentId
	}

	if !dara.IsNil(request.AppId) {
		query["AppId"] = request.AppId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteAppAgent"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteAppAgentResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes the agent configuration.
//
// @param request - DeleteAppAgentRequest
//
// @return DeleteAppAgentResponse
func (client *Client) DeleteAppAgent(request *DeleteAppAgentRequest) (_result *DeleteAppAgentResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteAppAgentResponse{}
	_body, _err := client.DeleteAppAgentWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a message notification.
//
// @param request - DeleteCallbackRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteCallbackResponse
func (client *Client) DeleteCallbackWithOptions(request *DeleteCallbackRequest, runtime *dara.RuntimeOptions) (_result *DeleteCallbackResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Id) {
		body["Id"] = request.Id
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteCallback"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteCallbackResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a message notification.
//
// @param request - DeleteCallbackRequest
//
// @return DeleteCallbackResponse
func (client *Client) DeleteCallback(request *DeleteCallbackRequest) (_result *DeleteCallbackResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteCallbackResponse{}
	_body, _err := client.DeleteCallbackWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// # Delete feature configuration
//
// @param request - DeleteFeatureConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteFeatureConfigResponse
func (client *Client) DeleteFeatureConfigWithOptions(request *DeleteFeatureConfigRequest, runtime *dara.RuntimeOptions) (_result *DeleteFeatureConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Field) {
		body["Field"] = request.Field
	}

	if !dara.IsNil(request.ResourceType) {
		body["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.ServiceCode) {
		body["ServiceCode"] = request.ServiceCode
	}

	if !dara.IsNil(request.Type) {
		body["Type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteFeatureConfig"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteFeatureConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// # Delete feature configuration
//
// @param request - DeleteFeatureConfigRequest
//
// @return DeleteFeatureConfigResponse
func (client *Client) DeleteFeatureConfig(request *DeleteFeatureConfigRequest) (_result *DeleteFeatureConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteFeatureConfigResponse{}
	_body, _err := client.DeleteFeatureConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes images in batches.
//
// @param request - DeleteImagesFromLibRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteImagesFromLibResponse
func (client *Client) DeleteImagesFromLibWithOptions(request *DeleteImagesFromLibRequest, runtime *dara.RuntimeOptions) (_result *DeleteImagesFromLibResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ImageIds) {
		body["ImageIds"] = request.ImageIds
	}

	if !dara.IsNil(request.LibId) {
		body["LibId"] = request.LibId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteImagesFromLib"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteImagesFromLibResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes images in batches.
//
// @param request - DeleteImagesFromLibRequest
//
// @return DeleteImagesFromLibResponse
func (client *Client) DeleteImagesFromLib(request *DeleteImagesFromLibRequest) (_result *DeleteImagesFromLibResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteImagesFromLibResponse{}
	_body, _err := client.DeleteImagesFromLibWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes keywords.
//
// @param request - DeleteKeywordRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteKeywordResponse
func (client *Client) DeleteKeywordWithOptions(request *DeleteKeywordRequest, runtime *dara.RuntimeOptions) (_result *DeleteKeywordResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TenantCode) {
		query["TenantCode"] = request.TenantCode
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.KeywordIdList) {
		body["KeywordIdList"] = request.KeywordIdList
	}

	if !dara.IsNil(request.KeywordIds) {
		body["KeywordIds"] = request.KeywordIds
	}

	if !dara.IsNil(request.LibId) {
		body["LibId"] = request.LibId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteKeyword"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteKeywordResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes keywords.
//
// @param request - DeleteKeywordRequest
//
// @return DeleteKeywordResponse
func (client *Client) DeleteKeyword(request *DeleteKeywordRequest) (_result *DeleteKeywordResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteKeywordResponse{}
	_body, _err := client.DeleteKeywordWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a keyword library.
//
// @param request - DeleteKeywordLibRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteKeywordLibResponse
func (client *Client) DeleteKeywordLibWithOptions(request *DeleteKeywordLibRequest, runtime *dara.RuntimeOptions) (_result *DeleteKeywordLibResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TenantCode) {
		query["TenantCode"] = request.TenantCode
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.LibId) {
		body["LibId"] = request.LibId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteKeywordLib"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteKeywordLibResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a keyword library.
//
// @param request - DeleteKeywordLibRequest
//
// @return DeleteKeywordLibResponse
func (client *Client) DeleteKeywordLib(request *DeleteKeywordLibRequest) (_result *DeleteKeywordLibResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteKeywordLibResponse{}
	_body, _err := client.DeleteKeywordLibWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an online detection task.
//
// @param request - DeleteOnlineTestRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteOnlineTestResponse
func (client *Client) DeleteOnlineTestWithOptions(request *DeleteOnlineTestRequest, runtime *dara.RuntimeOptions) (_result *DeleteOnlineTestResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteOnlineTest"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteOnlineTestResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an online detection task.
//
// @param request - DeleteOnlineTestRequest
//
// @return DeleteOnlineTestResponse
func (client *Client) DeleteOnlineTest(request *DeleteOnlineTestRequest) (_result *DeleteOnlineTestResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteOnlineTestResponse{}
	_body, _err := client.DeleteOnlineTestWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the online detection results.
//
// @param request - DescribeOnlineTestResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeOnlineTestResultResponse
func (client *Client) DescribeOnlineTestResultWithOptions(request *DescribeOnlineTestResultRequest, runtime *dara.RuntimeOptions) (_result *DescribeOnlineTestResultResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.ServiceCode) {
		query["ServiceCode"] = request.ServiceCode
	}

	if !dara.IsNil(request.TaskId) {
		query["TaskId"] = request.TaskId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeOnlineTestResult"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeOnlineTestResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the online detection results.
//
// @param request - DescribeOnlineTestResultRequest
//
// @return DescribeOnlineTestResultResponse
func (client *Client) DescribeOnlineTestResult(request *DescribeOnlineTestResultRequest) (_result *DescribeOnlineTestResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeOnlineTestResultResponse{}
	_body, _err := client.DescribeOnlineTestResultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves OSS scan results V2.
//
// Description:
//
// API operation must be used in conjunction with the Image Moderation Enhancement Edition API. After you call the Image Moderation Enhancement Edition API, you can call API operation to obtain more scan information. API operation is free of charge.
//
// @param request - DescribeOssV2ResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeOssV2ResultResponse
func (client *Client) DescribeOssV2ResultWithOptions(request *DescribeOssV2ResultRequest, runtime *dara.RuntimeOptions) (_result *DescribeOssV2ResultResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Bucket) {
		query["Bucket"] = request.Bucket
	}

	if !dara.IsNil(request.CurrentPage) {
		query["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.EndDate) {
		query["EndDate"] = request.EndDate
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RiskLevel) {
		query["RiskLevel"] = request.RiskLevel
	}

	if !dara.IsNil(request.StartDate) {
		query["StartDate"] = request.StartDate
	}

	if !dara.IsNil(request.TaskName) {
		query["TaskName"] = request.TaskName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeOssV2Result"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeOssV2ResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves OSS scan results V2.
//
// Description:
//
// API operation must be used in conjunction with the Image Moderation Enhancement Edition API. After you call the Image Moderation Enhancement Edition API, you can call API operation to obtain more scan information. API operation is free of charge.
//
// @param request - DescribeOssV2ResultRequest
//
// @return DescribeOssV2ResultResponse
func (client *Client) DescribeOssV2Result(request *DescribeOssV2ResultRequest) (_result *DescribeOssV2ResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeOssV2ResultResponse{}
	_body, _err := client.DescribeOssV2ResultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Exports proxy answer responses.
//
// @param request - ExportAnswerSampleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ExportAnswerSampleResponse
func (client *Client) ExportAnswerSampleWithOptions(request *ExportAnswerSampleRequest, runtime *dara.RuntimeOptions) (_result *ExportAnswerSampleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.LibId) {
		body["LibId"] = request.LibId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ExportAnswerSample"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ExportAnswerSampleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Exports proxy answer responses.
//
// @param request - ExportAnswerSampleRequest
//
// @return ExportAnswerSampleResponse
func (client *Client) ExportAnswerSample(request *ExportAnswerSampleRequest) (_result *ExportAnswerSampleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ExportAnswerSampleResponse{}
	_body, _err := client.ExportAnswerSampleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Exports the usage data.
//
// @param request - ExportCipStatsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ExportCipStatsResponse
func (client *Client) ExportCipStatsWithOptions(request *ExportCipStatsRequest, runtime *dara.RuntimeOptions) (_result *ExportCipStatsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ByMonth) {
		body["ByMonth"] = request.ByMonth
	}

	if !dara.IsNil(request.EndDate) {
		body["EndDate"] = request.EndDate
	}

	if !dara.IsNil(request.ExportType) {
		body["ExportType"] = request.ExportType
	}

	if !dara.IsNil(request.Label) {
		body["Label"] = request.Label
	}

	if !dara.IsNil(request.Query) {
		body["Query"] = request.Query
	}

	if !dara.IsNil(request.ResourceType) {
		body["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.ServiceCode) {
		body["ServiceCode"] = request.ServiceCode
	}

	if !dara.IsNil(request.StartDate) {
		body["StartDate"] = request.StartDate
	}

	if !dara.IsNil(request.SubUid) {
		body["SubUid"] = request.SubUid
	}

	if !dara.IsNil(request.Type) {
		body["Type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ExportCipStats"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ExportCipStatsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Exports the usage data.
//
// @param request - ExportCipStatsRequest
//
// @return ExportCipStatsResponse
func (client *Client) ExportCipStats(request *ExportCipStatsRequest) (_result *ExportCipStatsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ExportCipStatsResponse{}
	_body, _err := client.ExportCipStatsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Exports keywords.
//
// @param request - ExportKeywordRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ExportKeywordResponse
func (client *Client) ExportKeywordWithOptions(request *ExportKeywordRequest, runtime *dara.RuntimeOptions) (_result *ExportKeywordResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TenantCode) {
		query["TenantCode"] = request.TenantCode
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.LibId) {
		body["LibId"] = request.LibId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ExportKeyword"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ExportKeywordResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Exports keywords.
//
// @param request - ExportKeywordRequest
//
// @return ExportKeywordResponse
func (client *Client) ExportKeyword(request *ExportKeywordRequest) (_result *ExportKeywordResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ExportKeywordResponse{}
	_body, _err := client.ExportKeywordWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Exports OSS usage statistics.
//
// @param request - ExportOssCheckStatRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ExportOssCheckStatResponse
func (client *Client) ExportOssCheckStatWithOptions(request *ExportOssCheckStatRequest, runtime *dara.RuntimeOptions) (_result *ExportOssCheckStatResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ByMonth) {
		body["ByMonth"] = request.ByMonth
	}

	if !dara.IsNil(request.EndDate) {
		body["EndDate"] = request.EndDate
	}

	if !dara.IsNil(request.ParentTaskId) {
		body["ParentTaskId"] = request.ParentTaskId
	}

	if !dara.IsNil(request.StartDate) {
		body["StartDate"] = request.StartDate
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ExportOssCheckStat"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ExportOssCheckStatResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Exports OSS usage statistics.
//
// @param request - ExportOssCheckStatRequest
//
// @return ExportOssCheckStatResponse
func (client *Client) ExportOssCheckStat(request *ExportOssCheckStatRequest) (_result *ExportOssCheckStatResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ExportOssCheckStatResponse{}
	_body, _err := client.ExportOssCheckStatWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Exports the OSS scan results.
//
// @param tmpReq - ExportResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ExportResultResponse
func (client *Client) ExportResultWithOptions(tmpReq *ExportResultRequest, runtime *dara.RuntimeOptions) (_result *ExportResultResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ExportResultShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Sort) {
		request.SortShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Sort, dara.String("Sort"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CurrentPage) {
		body["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.EndDate) {
		body["EndDate"] = request.EndDate
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Query) {
		body["Query"] = request.Query
	}

	if !dara.IsNil(request.SortShrink) {
		body["Sort"] = request.SortShrink
	}

	if !dara.IsNil(request.Source) {
		body["Source"] = request.Source
	}

	if !dara.IsNil(request.StartDate) {
		body["StartDate"] = request.StartDate
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ExportResult"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ExportResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Exports the OSS scan results.
//
// @param request - ExportResultRequest
//
// @return ExportResultResponse
func (client *Client) ExportResult(request *ExportResultRequest) (_result *ExportResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ExportResultResponse{}
	_body, _err := client.ExportResultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Exports the call results to an Excel file.
//
// @param tmpReq - ExportScanResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ExportScanResultResponse
func (client *Client) ExportScanResultWithOptions(tmpReq *ExportScanResultRequest, runtime *dara.RuntimeOptions) (_result *ExportScanResultResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ExportScanResultShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Query) {
		request.QueryShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Query, dara.String("Query"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Sort) {
		request.SortShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Sort, dara.String("Sort"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CurrentPage) {
		body["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.EndDate) {
		body["EndDate"] = request.EndDate
	}

	if !dara.IsNil(request.ExportMode) {
		body["ExportMode"] = request.ExportMode
	}

	if !dara.IsNil(request.ExportName) {
		body["ExportName"] = request.ExportName
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.QueryShrink) {
		body["Query"] = request.QueryShrink
	}

	if !dara.IsNil(request.ResourceType) {
		body["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.Scene) {
		body["Scene"] = request.Scene
	}

	if !dara.IsNil(request.SortShrink) {
		body["Sort"] = request.SortShrink
	}

	if !dara.IsNil(request.StartDate) {
		body["StartDate"] = request.StartDate
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ExportScanResult"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ExportScanResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Exports the call results to an Excel file.
//
// @param request - ExportScanResultRequest
//
// @return ExportScanResultResponse
func (client *Client) ExportScanResult(request *ExportScanResultRequest) (_result *ExportScanResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ExportScanResultResponse{}
	_body, _err := client.ExportScanResultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Exports call results to an Excel file.
//
// @param tmpReq - ExportTextScanResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ExportTextScanResultResponse
func (client *Client) ExportTextScanResultWithOptions(tmpReq *ExportTextScanResultRequest, runtime *dara.RuntimeOptions) (_result *ExportTextScanResultResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ExportTextScanResultShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Query) {
		request.QueryShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Query, dara.String("Query"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.EndDate) {
		body["EndDate"] = request.EndDate
	}

	if !dara.IsNil(request.QueryShrink) {
		body["Query"] = request.QueryShrink
	}

	if !dara.IsNil(request.StartDate) {
		body["StartDate"] = request.StartDate
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ExportTextScanResult"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ExportTextScanResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Exports call results to an Excel file.
//
// @param request - ExportTextScanResultRequest
//
// @return ExportTextScanResultResponse
func (client *Client) ExportTextScanResult(request *ExportTextScanResultRequest) (_result *ExportTextScanResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ExportTextScanResultResponse{}
	_body, _err := client.ExportTextScanResultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details of an AI application.
//
// @param request - GetAiAppDetailRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAiAppDetailResponse
func (client *Client) GetAiAppDetailWithOptions(request *GetAiAppDetailRequest, runtime *dara.RuntimeOptions) (_result *GetAiAppDetailResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppId) {
		query["AppId"] = request.AppId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAiAppDetail"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAiAppDetailResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of an AI application.
//
// @param request - GetAiAppDetailRequest
//
// @return GetAiAppDetailResponse
func (client *Client) GetAiAppDetail(request *GetAiAppDetailRequest) (_result *GetAiAppDetailResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetAiAppDetailResponse{}
	_body, _err := client.GetAiAppDetailWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the statistical data of an AI application.
//
// @param request - GetAiAppDetailStatRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAiAppDetailStatResponse
func (client *Client) GetAiAppDetailStatWithOptions(request *GetAiAppDetailStatRequest, runtime *dara.RuntimeOptions) (_result *GetAiAppDetailStatResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppId) {
		query["AppId"] = request.AppId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAiAppDetailStat"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAiAppDetailStatResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the statistical data of an AI application.
//
// @param request - GetAiAppDetailStatRequest
//
// @return GetAiAppDetailStatResponse
func (client *Client) GetAiAppDetailStat(request *GetAiAppDetailStatRequest) (_result *GetAiAppDetailStatResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetAiAppDetailStatResponse{}
	_body, _err := client.GetAiAppDetailStatWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the topology of an AI application.
//
// @param tmpReq - GetAiAppDetailTopoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAiAppDetailTopoResponse
func (client *Client) GetAiAppDetailTopoWithOptions(tmpReq *GetAiAppDetailTopoRequest, runtime *dara.RuntimeOptions) (_result *GetAiAppDetailTopoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetAiAppDetailTopoShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.TimeQuery) {
		request.TimeQueryShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TimeQuery, dara.String("TimeQuery"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppId) {
		query["AppId"] = request.AppId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TimeQueryShrink) {
		query["TimeQuery"] = request.TimeQueryShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAiAppDetailTopo"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAiAppDetailTopoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the topology of an AI application.
//
// @param request - GetAiAppDetailTopoRequest
//
// @return GetAiAppDetailTopoResponse
func (client *Client) GetAiAppDetailTopo(request *GetAiAppDetailTopoRequest) (_result *GetAiAppDetailTopoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetAiAppDetailTopoResponse{}
	_body, _err := client.GetAiAppDetailTopoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details of an app node.
//
// Description:
//
// AI applications must be created through the Model Studio or Dify platform. Call chain: ListAiAppByPage (obtain AppId) → GetAiAppDetailTopo (obtain NodeId, NodeName, and NodeType) → GetAiAppNodeDetail.
//
// @param request - GetAiAppNodeDetailRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAiAppNodeDetailResponse
func (client *Client) GetAiAppNodeDetailWithOptions(request *GetAiAppNodeDetailRequest, runtime *dara.RuntimeOptions) (_result *GetAiAppNodeDetailResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppId) {
		query["AppId"] = request.AppId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.NodeId) {
		query["NodeId"] = request.NodeId
	}

	if !dara.IsNil(request.NodeName) {
		query["NodeName"] = request.NodeName
	}

	if !dara.IsNil(request.NodeType) {
		query["NodeType"] = request.NodeType
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAiAppNodeDetail"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAiAppNodeDetailResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of an app node.
//
// Description:
//
// AI applications must be created through the Model Studio or Dify platform. Call chain: ListAiAppByPage (obtain AppId) → GetAiAppDetailTopo (obtain NodeId, NodeName, and NodeType) → GetAiAppNodeDetail.
//
// @param request - GetAiAppNodeDetailRequest
//
// @return GetAiAppNodeDetailResponse
func (client *Client) GetAiAppNodeDetail(request *GetAiAppNodeDetailRequest) (_result *GetAiAppNodeDetailResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetAiAppNodeDetailResponse{}
	_body, _err := client.GetAiAppNodeDetailWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the overview of AI applications.
//
// @param request - GetAiAppOverviewRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAiAppOverviewResponse
func (client *Client) GetAiAppOverviewWithOptions(request *GetAiAppOverviewRequest, runtime *dara.RuntimeOptions) (_result *GetAiAppOverviewResponse, _err error) {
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

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAiAppOverview"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAiAppOverviewResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the overview of AI applications.
//
// @param request - GetAiAppOverviewRequest
//
// @return GetAiAppOverviewResponse
func (client *Client) GetAiAppOverview(request *GetAiAppOverviewRequest) (_result *GetAiAppOverviewResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetAiAppOverviewResponse{}
	_body, _err := client.GetAiAppOverviewWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves statistical data for AI applications.
//
// @param request - GetAiAppStatsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAiAppStatsResponse
func (client *Client) GetAiAppStatsWithOptions(request *GetAiAppStatsRequest, runtime *dara.RuntimeOptions) (_result *GetAiAppStatsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ByMonth) {
		query["ByMonth"] = request.ByMonth
	}

	if !dara.IsNil(request.EndDate) {
		query["EndDate"] = request.EndDate
	}

	if !dara.IsNil(request.Query) {
		query["Query"] = request.Query
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.StartDate) {
		query["StartDate"] = request.StartDate
	}

	if !dara.IsNil(request.Type) {
		query["Type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAiAppStats"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAiAppStatsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves statistical data for AI applications.
//
// @param request - GetAiAppStatsRequest
//
// @return GetAiAppStatsResponse
func (client *Client) GetAiAppStats(request *GetAiAppStatsRequest) (_result *GetAiAppStatsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetAiAppStatsResponse{}
	_body, _err := client.GetAiAppStatsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details of an application alert.
//
// @param request - GetAiAppTraceDetailRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAiAppTraceDetailResponse
func (client *Client) GetAiAppTraceDetailWithOptions(request *GetAiAppTraceDetailRequest, runtime *dara.RuntimeOptions) (_result *GetAiAppTraceDetailResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppId) {
		query["AppId"] = request.AppId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.TraceId) {
		query["TraceId"] = request.TraceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAiAppTraceDetail"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAiAppTraceDetailResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of an application alert.
//
// @param request - GetAiAppTraceDetailRequest
//
// @return GetAiAppTraceDetailResponse
func (client *Client) GetAiAppTraceDetail(request *GetAiAppTraceDetailRequest) (_result *GetAiAppTraceDetailResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetAiAppTraceDetailResponse{}
	_body, _err := client.GetAiAppTraceDetailWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the import progress of fallback answer samples.
//
// @param request - GetAnswerImportProgressRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAnswerImportProgressResponse
func (client *Client) GetAnswerImportProgressWithOptions(request *GetAnswerImportProgressRequest, runtime *dara.RuntimeOptions) (_result *GetAnswerImportProgressResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TaskId) {
		query["TaskId"] = request.TaskId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAnswerImportProgress"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAnswerImportProgressResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the import progress of fallback answer samples.
//
// @param request - GetAnswerImportProgressRequest
//
// @return GetAnswerImportProgressResponse
func (client *Client) GetAnswerImportProgress(request *GetAnswerImportProgressRequest) (_result *GetAnswerImportProgressResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetAnswerImportProgressResponse{}
	_body, _err := client.GetAnswerImportProgressWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of an application configuration.
//
// @param request - GetAppConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAppConfigResponse
func (client *Client) GetAppConfigWithOptions(request *GetAppConfigRequest, runtime *dara.RuntimeOptions) (_result *GetAppConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AgentId) {
		query["AgentId"] = request.AgentId
	}

	if !dara.IsNil(request.AppId) {
		query["AppId"] = request.AppId
	}

	if !dara.IsNil(request.AppVersion) {
		query["AppVersion"] = request.AppVersion
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAppConfig"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAppConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of an application configuration.
//
// @param request - GetAppConfigRequest
//
// @return GetAppConfigResponse
func (client *Client) GetAppConfig(request *GetAppConfigRequest) (_result *GetAppConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetAppConfigResponse{}
	_body, _err := client.GetAppConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the list of user buckets for evidence dumping.
//
// @param request - GetBackupBucketsListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetBackupBucketsListResponse
func (client *Client) GetBackupBucketsListWithOptions(request *GetBackupBucketsListRequest, runtime *dara.RuntimeOptions) (_result *GetBackupBucketsListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetBackupBucketsList"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetBackupBucketsListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the list of user buckets for evidence dumping.
//
// @param request - GetBackupBucketsListRequest
//
// @return GetBackupBucketsListResponse
func (client *Client) GetBackupBucketsList(request *GetBackupBucketsListRequest) (_result *GetBackupBucketsListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetBackupBucketsListResponse{}
	_body, _err := client.GetBackupBucketsListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// # Get Evidence Backup Configuration
//
// @param request - GetBackupConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetBackupConfigResponse
func (client *Client) GetBackupConfigWithOptions(request *GetBackupConfigRequest, runtime *dara.RuntimeOptions) (_result *GetBackupConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.ServiceCode) {
		query["ServiceCode"] = request.ServiceCode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetBackupConfig"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetBackupConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// # Get Evidence Backup Configuration
//
// @param request - GetBackupConfigRequest
//
// @return GetBackupConfigResponse
func (client *Client) GetBackupConfig(request *GetBackupConfigRequest) (_result *GetBackupConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetBackupConfigResponse{}
	_body, _err := client.GetBackupConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Verifies user authorization.
//
// @param request - GetBackupStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetBackupStatusResponse
func (client *Client) GetBackupStatusWithOptions(request *GetBackupStatusRequest, runtime *dara.RuntimeOptions) (_result *GetBackupStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetBackupStatus"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetBackupStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Verifies user authorization.
//
// @param request - GetBackupStatusRequest
//
// @return GetBackupStatusResponse
func (client *Client) GetBackupStatus(request *GetBackupStatusRequest) (_result *GetBackupStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetBackupStatusResponse{}
	_body, _err := client.GetBackupStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists buckets.
//
// @param request - GetBucketsListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetBucketsListResponse
func (client *Client) GetBucketsListWithOptions(request *GetBucketsListRequest, runtime *dara.RuntimeOptions) (_result *GetBucketsListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetBucketsList"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetBucketsListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists buckets.
//
// @param request - GetBucketsListRequest
//
// @return GetBucketsListResponse
func (client *Client) GetBucketsList(request *GetBucketsListRequest) (_result *GetBucketsListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetBucketsListResponse{}
	_body, _err := client.GetBucketsListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the call volume.
//
// @param request - GetCipStatsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetCipStatsResponse
func (client *Client) GetCipStatsWithOptions(request *GetCipStatsRequest, runtime *dara.RuntimeOptions) (_result *GetCipStatsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Query) {
		query["Query"] = request.Query
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ServiceCode) {
		query["ServiceCode"] = request.ServiceCode
	}

	if !dara.IsNil(request.Type) {
		query["Type"] = request.Type
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ByMonth) {
		body["ByMonth"] = request.ByMonth
	}

	if !dara.IsNil(request.EndDate) {
		body["EndDate"] = request.EndDate
	}

	if !dara.IsNil(request.Label) {
		body["Label"] = request.Label
	}

	if !dara.IsNil(request.ResourceType) {
		body["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.StartDate) {
		body["StartDate"] = request.StartDate
	}

	if !dara.IsNil(request.SubUid) {
		body["SubUid"] = request.SubUid
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetCipStats"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetCipStatsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the call volume.
//
// @param request - GetCipStatsRequest
//
// @return GetCipStatsResponse
func (client *Client) GetCipStats(request *GetCipStatsRequest) (_result *GetCipStatsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetCipStatsResponse{}
	_body, _err := client.GetCipStatsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the estimated execution time of a scheduled task.
//
// @param request - GetExecuteTimeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetExecuteTimeResponse
func (client *Client) GetExecuteTimeWithOptions(request *GetExecuteTimeRequest, runtime *dara.RuntimeOptions) (_result *GetExecuteTimeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetExecuteTime"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetExecuteTimeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the estimated execution time of a scheduled task.
//
// @param request - GetExecuteTimeRequest
//
// @return GetExecuteTimeResponse
func (client *Client) GetExecuteTime(request *GetExecuteTimeRequest) (_result *GetExecuteTimeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetExecuteTimeResponse{}
	_body, _err := client.GetExecuteTimeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves feature configurations.
//
// @param request - GetFeatureConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetFeatureConfigResponse
func (client *Client) GetFeatureConfigWithOptions(request *GetFeatureConfigRequest, runtime *dara.RuntimeOptions) (_result *GetFeatureConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Query) {
		body["Query"] = request.Query
	}

	if !dara.IsNil(request.ResourceType) {
		body["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.ServiceCode) {
		body["ServiceCode"] = request.ServiceCode
	}

	if !dara.IsNil(request.Type) {
		body["Type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetFeatureConfig"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetFeatureConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves feature configurations.
//
// @param request - GetFeatureConfigRequest
//
// @return GetFeatureConfigResponse
func (client *Client) GetFeatureConfig(request *GetFeatureConfigRequest) (_result *GetFeatureConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetFeatureConfigResponse{}
	_body, _err := client.GetFeatureConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the statistics of AI security guardrail logs.
//
// @param request - GetGuardLogStatsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetGuardLogStatsResponse
func (client *Client) GetGuardLogStatsWithOptions(request *GetGuardLogStatsRequest, runtime *dara.RuntimeOptions) (_result *GetGuardLogStatsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CommodityCode) {
		query["CommodityCode"] = request.CommodityCode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetGuardLogStats"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetGuardLogStatsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the statistics of AI security guardrail logs.
//
// @param request - GetGuardLogStatsRequest
//
// @return GetGuardLogStatsResponse
func (client *Client) GetGuardLogStats(request *GetGuardLogStatsRequest) (_result *GetGuardLogStatsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetGuardLogStatsResponse{}
	_body, _err := client.GetGuardLogStatsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the statistics information on AI application protection data.
//
// @param request - GetGuardStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetGuardStatusResponse
func (client *Client) GetGuardStatusWithOptions(request *GetGuardStatusRequest, runtime *dara.RuntimeOptions) (_result *GetGuardStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CommodityCode) {
		query["CommodityCode"] = request.CommodityCode
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetGuardStatus"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetGuardStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the statistics information on AI application protection data.
//
// @param request - GetGuardStatusRequest
//
// @return GetGuardStatusResponse
func (client *Client) GetGuardStatus(request *GetGuardStatusRequest) (_result *GetGuardStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetGuardStatusResponse{}
	_body, _err := client.GetGuardStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves image rule tag information.
//
// @param request - GetImageSceneLabelConfRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetImageSceneLabelConfResponse
func (client *Client) GetImageSceneLabelConfWithOptions(request *GetImageSceneLabelConfRequest, runtime *dara.RuntimeOptions) (_result *GetImageSceneLabelConfResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetImageSceneLabelConf"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetImageSceneLabelConfResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves image rule tag information.
//
// @param request - GetImageSceneLabelConfRequest
//
// @return GetImageSceneLabelConfResponse
func (client *Client) GetImageSceneLabelConf(request *GetImageSceneLabelConfRequest) (_result *GetImageSceneLabelConfResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetImageSceneLabelConfResponse{}
	_body, _err := client.GetImageSceneLabelConfWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves image rule tag information.
//
// @param request - GetImageSceneLabelListConfRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetImageSceneLabelListConfResponse
func (client *Client) GetImageSceneLabelListConfWithOptions(request *GetImageSceneLabelListConfRequest, runtime *dara.RuntimeOptions) (_result *GetImageSceneLabelListConfResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ImageServiceCode) {
		query["ImageServiceCode"] = request.ImageServiceCode
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetImageSceneLabelListConf"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetImageSceneLabelListConfResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves image rule tag information.
//
// @param request - GetImageSceneLabelListConfRequest
//
// @return GetImageSceneLabelListConfResponse
func (client *Client) GetImageSceneLabelListConf(request *GetImageSceneLabelListConfRequest) (_result *GetImageSceneLabelListConfResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetImageSceneLabelListConfResponse{}
	_body, _err := client.GetImageSceneLabelListConfWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the scheduled scan detection cycle for OSS.
//
// @param tmpReq - GetJobNameListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetJobNameListResponse
func (client *Client) GetJobNameListWithOptions(tmpReq *GetJobNameListRequest, runtime *dara.RuntimeOptions) (_result *GetJobNameListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetJobNameListShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Sort) {
		request.SortShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Sort, dara.String("Sort"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.EndDate) {
		query["EndDate"] = request.EndDate
	}

	if !dara.IsNil(request.Query) {
		query["Query"] = request.Query
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SortShrink) {
		query["Sort"] = request.SortShrink
	}

	if !dara.IsNil(request.StartDate) {
		query["StartDate"] = request.StartDate
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetJobNameList"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetJobNameListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the scheduled scan detection cycle for OSS.
//
// @param request - GetJobNameListRequest
//
// @return GetJobNameListResponse
func (client *Client) GetJobNameList(request *GetJobNameListRequest) (_result *GetJobNameListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetJobNameListResponse{}
	_body, _err := client.GetJobNameListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the keyword import results.
//
// @param request - GetKeywordImportResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetKeywordImportResultResponse
func (client *Client) GetKeywordImportResultWithOptions(request *GetKeywordImportResultRequest, runtime *dara.RuntimeOptions) (_result *GetKeywordImportResultResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.TaskId) {
		body["TaskId"] = request.TaskId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetKeywordImportResult"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetKeywordImportResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the keyword import results.
//
// @param request - GetKeywordImportResultRequest
//
// @return GetKeywordImportResultResponse
func (client *Client) GetKeywordImportResult(request *GetKeywordImportResultRequest) (_result *GetKeywordImportResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetKeywordImportResultResponse{}
	_body, _err := client.GetKeywordImportResultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the information about a keyword library.
//
// @param request - GetKeywordLibRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetKeywordLibResponse
func (client *Client) GetKeywordLibWithOptions(request *GetKeywordLibRequest, runtime *dara.RuntimeOptions) (_result *GetKeywordLibResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TenantCode) {
		query["TenantCode"] = request.TenantCode
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.LibId) {
		body["LibId"] = request.LibId
	}

	if !dara.IsNil(request.ServiceCode) {
		body["ServiceCode"] = request.ServiceCode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetKeywordLib"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetKeywordLibResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the information about a keyword library.
//
// @param request - GetKeywordLibRequest
//
// @return GetKeywordLibResponse
func (client *Client) GetKeywordLib(request *GetKeywordLibRequest) (_result *GetKeywordLibResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetKeywordLibResponse{}
	_body, _err := client.GetKeywordLibWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the freezing results of OSS detection.
//
// Description:
//
// Queries the freezing disposal results of OSS detection tasks.
//
// Prerequisites: Before calling this operation, you must call CreatStockOssCheckTask to create an OSS inventory detection task and generate freezing results. Then, call GetStockOssCheckTasksList to obtain an available TaskId and pass it as a query parameter to this operation.
//
// @param tmpReq - GetOssCheckFreezeResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetOssCheckFreezeResultResponse
func (client *Client) GetOssCheckFreezeResultWithOptions(tmpReq *GetOssCheckFreezeResultRequest, runtime *dara.RuntimeOptions) (_result *GetOssCheckFreezeResultResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetOssCheckFreezeResultShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Sort) {
		request.SortShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Sort, dara.String("Sort"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CurrentPage) {
		query["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.EndDate) {
		query["EndDate"] = request.EndDate
	}

	if !dara.IsNil(request.FinishNum) {
		query["FinishNum"] = request.FinishNum
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Query) {
		query["Query"] = request.Query
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SortShrink) {
		query["Sort"] = request.SortShrink
	}

	if !dara.IsNil(request.StartDate) {
		query["StartDate"] = request.StartDate
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetOssCheckFreezeResult"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetOssCheckFreezeResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the freezing results of OSS detection.
//
// Description:
//
// Queries the freezing disposal results of OSS detection tasks.
//
// Prerequisites: Before calling this operation, you must call CreatStockOssCheckTask to create an OSS inventory detection task and generate freezing results. Then, call GetStockOssCheckTasksList to obtain an available TaskId and pass it as a query parameter to this operation.
//
// @param request - GetOssCheckFreezeResultRequest
//
// @return GetOssCheckFreezeResultResponse
func (client *Client) GetOssCheckFreezeResult(request *GetOssCheckFreezeResultRequest) (_result *GetOssCheckFreezeResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetOssCheckFreezeResultResponse{}
	_body, _err := client.GetOssCheckFreezeResultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details of OSS inspection results.
//
// @param request - GetOssCheckResultDetailRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetOssCheckResultDetailResponse
func (client *Client) GetOssCheckResultDetailWithOptions(request *GetOssCheckResultDetailRequest, runtime *dara.RuntimeOptions) (_result *GetOssCheckResultDetailResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Bucket) {
		query["Bucket"] = request.Bucket
	}

	if !dara.IsNil(request.MediaType) {
		query["MediaType"] = request.MediaType
	}

	if !dara.IsNil(request.Object) {
		query["Object"] = request.Object
	}

	if !dara.IsNil(request.ParentTaskId) {
		query["ParentTaskId"] = request.ParentTaskId
	}

	if !dara.IsNil(request.QueryRequestId) {
		query["QueryRequestId"] = request.QueryRequestId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ServiceCode) {
		query["ServiceCode"] = request.ServiceCode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetOssCheckResultDetail"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetOssCheckResultDetailResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of OSS inspection results.
//
// @param request - GetOssCheckResultDetailRequest
//
// @return GetOssCheckResultDetailResponse
func (client *Client) GetOssCheckResultDetail(request *GetOssCheckResultDetailRequest) (_result *GetOssCheckResultDetailResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetOssCheckResultDetailResponse{}
	_body, _err := client.GetOssCheckResultDetailWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the usage statistics of OSS.
//
// @param request - GetOssCheckStatRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetOssCheckStatResponse
func (client *Client) GetOssCheckStatWithOptions(request *GetOssCheckStatRequest, runtime *dara.RuntimeOptions) (_result *GetOssCheckStatResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ByMonth) {
		body["ByMonth"] = request.ByMonth
	}

	if !dara.IsNil(request.EndDate) {
		body["EndDate"] = request.EndDate
	}

	if !dara.IsNil(request.ParentTaskId) {
		body["ParentTaskId"] = request.ParentTaskId
	}

	if !dara.IsNil(request.StartDate) {
		body["StartDate"] = request.StartDate
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetOssCheckStat"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetOssCheckStatResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the usage statistics of OSS.
//
// @param request - GetOssCheckStatRequest
//
// @return GetOssCheckStatResponse
func (client *Client) GetOssCheckStat(request *GetOssCheckStatRequest) (_result *GetOssCheckStatResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetOssCheckStatResponse{}
	_body, _err := client.GetOssCheckStatWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the user status for OSS detection.
//
// @param request - GetOssCheckStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetOssCheckStatusResponse
func (client *Client) GetOssCheckStatusWithOptions(request *GetOssCheckStatusRequest, runtime *dara.RuntimeOptions) (_result *GetOssCheckStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetOssCheckStatus"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetOssCheckStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the user status for OSS detection.
//
// @param request - GetOssCheckStatusRequest
//
// @return GetOssCheckStatusResponse
func (client *Client) GetOssCheckStatus(request *GetOssCheckStatusRequest) (_result *GetOssCheckStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetOssCheckStatusResponse{}
	_body, _err := client.GetOssCheckStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of an OSS scan task.
//
// @param request - GetOssCheckTaskInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetOssCheckTaskInfoResponse
func (client *Client) GetOssCheckTaskInfoWithOptions(request *GetOssCheckTaskInfoRequest, runtime *dara.RuntimeOptions) (_result *GetOssCheckTaskInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ParentTaskId) {
		query["ParentTaskId"] = request.ParentTaskId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetOssCheckTaskInfo"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetOssCheckTaskInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of an OSS scan task.
//
// @param request - GetOssCheckTaskInfoRequest
//
// @return GetOssCheckTaskInfoResponse
func (client *Client) GetOssCheckTaskInfo(request *GetOssCheckTaskInfoRequest) (_result *GetOssCheckTaskInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetOssCheckTaskInfoResponse{}
	_body, _err := client.GetOssCheckTaskInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Tests the feature configuration.
//
// @param request - GetPromptTestResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetPromptTestResultResponse
func (client *Client) GetPromptTestResultWithOptions(request *GetPromptTestResultRequest, runtime *dara.RuntimeOptions) (_result *GetPromptTestResultResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Config) {
		query["Config"] = request.Config
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.ServiceCode) {
		query["ServiceCode"] = request.ServiceCode
	}

	if !dara.IsNil(request.Text) {
		query["Text"] = request.Text
	}

	if !dara.IsNil(request.Type) {
		query["Type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetPromptTestResult"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetPromptTestResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Tests the feature configuration.
//
// @param request - GetPromptTestResultRequest
//
// @return GetPromptTestResultResponse
func (client *Client) GetPromptTestResult(request *GetPromptTestResultRequest) (_result *GetPromptTestResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetPromptTestResultResponse{}
	_body, _err := client.GetPromptTestResultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the queries per second (QPS) statistics information.
//
// @param request - GetQpsStatsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetQpsStatsResponse
func (client *Client) GetQpsStatsWithOptions(request *GetQpsStatsRequest, runtime *dara.RuntimeOptions) (_result *GetQpsStatsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Query) {
		query["Query"] = request.Query
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetQpsStats"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetQpsStatsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the queries per second (QPS) statistics information.
//
// @param request - GetQpsStatsRequest
//
// @return GetQpsStatsResponse
func (client *Client) GetQpsStats(request *GetQpsStatsRequest) (_result *GetQpsStatsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetQpsStatsResponse{}
	_body, _err := client.GetQpsStatsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves risk posture statistics.
//
// @param request - GetRiskStatsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetRiskStatsResponse
func (client *Client) GetRiskStatsWithOptions(request *GetRiskStatsRequest, runtime *dara.RuntimeOptions) (_result *GetRiskStatsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Channel) {
		query["Channel"] = request.Channel
	}

	if !dara.IsNil(request.Classify) {
		query["Classify"] = request.Classify
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.Type) {
		query["Type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetRiskStats"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetRiskStatsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves risk posture statistics.
//
// @param request - GetRiskStatsRequest
//
// @return GetRiskStatsResponse
func (client *Client) GetRiskStats(request *GetRiskStatsRequest) (_result *GetRiskStatsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetRiskStatsResponse{}
	_body, _err := client.GetRiskStatsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the pending detection information of the user.
//
// @param request - GetScanNumRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetScanNumResponse
func (client *Client) GetScanNumWithOptions(request *GetScanNumRequest, runtime *dara.RuntimeOptions) (_result *GetScanNumResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Buckets) {
		query["Buckets"] = request.Buckets
	}

	if !dara.IsNil(request.MediaType) {
		query["MediaType"] = request.MediaType
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetScanNum"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetScanNumResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the pending detection information of the user.
//
// @param request - GetScanNumRequest
//
// @return GetScanNumResponse
func (client *Client) GetScanNum(request *GetScanNumRequest) (_result *GetScanNumResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetScanNumResponse{}
	_body, _err := client.GetScanNumWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the invocation results.
//
// @param tmpReq - GetScanResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetScanResultResponse
func (client *Client) GetScanResultWithOptions(tmpReq *GetScanResultRequest, runtime *dara.RuntimeOptions) (_result *GetScanResultResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetScanResultShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Query) {
		request.QueryShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Query, dara.String("Query"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Sort) {
		request.SortShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Sort, dara.String("Sort"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CurrentPage) {
		body["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.EndDate) {
		body["EndDate"] = request.EndDate
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.QueryShrink) {
		body["Query"] = request.QueryShrink
	}

	if !dara.IsNil(request.ResourceType) {
		body["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.SortShrink) {
		body["Sort"] = request.SortShrink
	}

	if !dara.IsNil(request.StartDate) {
		body["StartDate"] = request.StartDate
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetScanResult"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetScanResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the invocation results.
//
// @param request - GetScanResultRequest
//
// @return GetScanResultResponse
func (client *Client) GetScanResult(request *GetScanResultRequest) (_result *GetScanResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetScanResultResponse{}
	_body, _err := client.GetScanResultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// # Get a Single Service
//
// @param request - GetServiceConfRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetServiceConfResponse
func (client *Client) GetServiceConfWithOptions(request *GetServiceConfRequest, runtime *dara.RuntimeOptions) (_result *GetServiceConfResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ByDefault) {
		body["ByDefault"] = request.ByDefault
	}

	if !dara.IsNil(request.ResourceType) {
		body["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.Scene) {
		body["Scene"] = request.Scene
	}

	if !dara.IsNil(request.ServiceCode) {
		body["ServiceCode"] = request.ServiceCode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetServiceConf"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetServiceConfResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// # Get a Single Service
//
// @param request - GetServiceConfRequest
//
// @return GetServiceConfResponse
func (client *Client) GetServiceConf(request *GetServiceConfRequest) (_result *GetServiceConfResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetServiceConfResponse{}
	_body, _err := client.GetServiceConfWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a single service.
//
// @param request - GetServiceConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetServiceConfigResponse
func (client *Client) GetServiceConfigWithOptions(request *GetServiceConfigRequest, runtime *dara.RuntimeOptions) (_result *GetServiceConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ResourceType) {
		body["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.ServiceCode) {
		body["ServiceCode"] = request.ServiceCode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetServiceConfig"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetServiceConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a single service.
//
// @param request - GetServiceConfigRequest
//
// @return GetServiceConfigResponse
func (client *Client) GetServiceConfig(request *GetServiceConfigRequest) (_result *GetServiceConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetServiceConfigResponse{}
	_body, _err := client.GetServiceConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the tag configuration of a single service.
//
// @param request - GetServiceLabelConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetServiceLabelConfigResponse
func (client *Client) GetServiceLabelConfigWithOptions(request *GetServiceLabelConfigRequest, runtime *dara.RuntimeOptions) (_result *GetServiceLabelConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ResourceType) {
		body["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.ServiceCode) {
		body["ServiceCode"] = request.ServiceCode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetServiceLabelConfig"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetServiceLabelConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the tag configuration of a single service.
//
// @param request - GetServiceLabelConfigRequest
//
// @return GetServiceLabelConfigResponse
func (client *Client) GetServiceLabelConfig(request *GetServiceLabelConfigRequest) (_result *GetServiceLabelConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetServiceLabelConfigResponse{}
	_body, _err := client.GetServiceLabelConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of OSS scan tasks.
//
// @param tmpReq - GetStockOssCheckTasksListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetStockOssCheckTasksListResponse
func (client *Client) GetStockOssCheckTasksListWithOptions(tmpReq *GetStockOssCheckTasksListRequest, runtime *dara.RuntimeOptions) (_result *GetStockOssCheckTasksListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetStockOssCheckTasksListShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Sort) {
		request.SortShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Sort, dara.String("Sort"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.IsInc) {
		query["IsInc"] = request.IsInc
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TaskType) {
		query["TaskType"] = request.TaskType
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CurrentPage) {
		body["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.EndTime) {
		body["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.MediaType) {
		body["MediaType"] = request.MediaType
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SortShrink) {
		body["Sort"] = request.SortShrink
	}

	if !dara.IsNil(request.StartTime) {
		body["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetStockOssCheckTasksList"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetStockOssCheckTasksListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of OSS scan tasks.
//
// @param request - GetStockOssCheckTasksListRequest
//
// @return GetStockOssCheckTasksListResponse
func (client *Client) GetStockOssCheckTasksList(request *GetStockOssCheckTasksListRequest) (_result *GetStockOssCheckTasksListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetStockOssCheckTasksListResponse{}
	_body, _err := client.GetStockOssCheckTasksListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the invocation results.
//
// @param tmpReq - GetTextScanResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetTextScanResultResponse
func (client *Client) GetTextScanResultWithOptions(tmpReq *GetTextScanResultRequest, runtime *dara.RuntimeOptions) (_result *GetTextScanResultResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetTextScanResultShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Query) {
		request.QueryShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Query, dara.String("Query"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Sort) {
		request.SortShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Sort, dara.String("Sort"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CurrentPage) {
		body["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.EndDate) {
		body["EndDate"] = request.EndDate
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.QueryShrink) {
		body["Query"] = request.QueryShrink
	}

	if !dara.IsNil(request.SortShrink) {
		body["Sort"] = request.SortShrink
	}

	if !dara.IsNil(request.StartDate) {
		body["StartDate"] = request.StartDate
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetTextScanResult"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetTextScanResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the invocation results.
//
// @param request - GetTextScanResultRequest
//
// @return GetTextScanResultResponse
func (client *Client) GetTextScanResult(request *GetTextScanResultRequest) (_result *GetTextScanResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetTextScanResultResponse{}
	_body, _err := client.GetTextScanResultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves tuning recommendations for switch configurations.
//
// Description:
//
// API operation must be used in conjunction with the enhanced image moderation API. After you call the enhanced image moderation API, you can call API operation to retrieve additional detection information. API operation is free of charge.
//
// @param request - GetTuneProposalByIdRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetTuneProposalByIdResponse
func (client *Client) GetTuneProposalByIdWithOptions(request *GetTuneProposalByIdRequest, runtime *dara.RuntimeOptions) (_result *GetTuneProposalByIdResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Id) {
		query["Id"] = request.Id
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetTuneProposalById"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetTuneProposalByIdResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves tuning recommendations for switch configurations.
//
// Description:
//
// API operation must be used in conjunction with the enhanced image moderation API. After you call the enhanced image moderation API, you can call API operation to retrieve additional detection information. API operation is free of charge.
//
// @param request - GetTuneProposalByIdRequest
//
// @return GetTuneProposalByIdResponse
func (client *Client) GetTuneProposalById(request *GetTuneProposalByIdRequest) (_result *GetTuneProposalByIdResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetTuneProposalByIdResponse{}
	_body, _err := client.GetTuneProposalByIdWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the text content of an uploaded file.
//
// @param request - GetUploadContentRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetUploadContentResponse
func (client *Client) GetUploadContentWithOptions(request *GetUploadContentRequest, runtime *dara.RuntimeOptions) (_result *GetUploadContentResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.UploadUrl) {
		query["UploadUrl"] = request.UploadUrl
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetUploadContent"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetUploadContentResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the text content of an uploaded file.
//
// @param request - GetUploadContentRequest
//
// @return GetUploadContentResponse
func (client *Client) GetUploadContent(request *GetUploadContentRequest) (_result *GetUploadContentResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetUploadContentResponse{}
	_body, _err := client.GetUploadContentWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the information required for file upload.
//
// @param request - GetUploadInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetUploadInfoResponse
func (client *Client) GetUploadInfoWithOptions(request *GetUploadInfoRequest, runtime *dara.RuntimeOptions) (_result *GetUploadInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Name) {
		body["Name"] = request.Name
	}

	if !dara.IsNil(request.ResourceType) {
		body["ResourceType"] = request.ResourceType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetUploadInfo"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetUploadInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the information required for file upload.
//
// @param request - GetUploadInfoRequest
//
// @return GetUploadInfoResponse
func (client *Client) GetUploadInfo(request *GetUploadInfoRequest) (_result *GetUploadInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetUploadInfoResponse{}
	_body, _err := client.GetUploadInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves an upload URL.
//
// @param request - GetUploadLinkRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetUploadLinkResponse
func (client *Client) GetUploadLinkWithOptions(request *GetUploadLinkRequest, runtime *dara.RuntimeOptions) (_result *GetUploadLinkResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.UploadUrl) {
		query["UploadUrl"] = request.UploadUrl
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetUploadLink"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetUploadLinkResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves an upload URL.
//
// @param request - GetUploadLinkRequest
//
// @return GetUploadLinkResponse
func (client *Client) GetUploadLink(request *GetUploadLinkRequest) (_result *GetUploadLinkResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetUploadLinkResponse{}
	_body, _err := client.GetUploadLinkWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the purchase status of a user.
//
// @param request - GetUserBuyStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetUserBuyStatusResponse
func (client *Client) GetUserBuyStatusWithOptions(request *GetUserBuyStatusRequest, runtime *dara.RuntimeOptions) (_result *GetUserBuyStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CommodityCode) {
		body["CommodityCode"] = request.CommodityCode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetUserBuyStatus"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetUserBuyStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the purchase status of a user.
//
// @param request - GetUserBuyStatusRequest
//
// @return GetUserBuyStatusResponse
func (client *Client) GetUserBuyStatus(request *GetUserBuyStatusRequest) (_result *GetUserBuyStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetUserBuyStatusResponse{}
	_body, _err := client.GetUserBuyStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Initializes AI application log scanning and activates the service.
//
// @param request - InitAiAppScanRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return InitAiAppScanResponse
func (client *Client) InitAiAppScanWithOptions(request *InitAiAppScanRequest, runtime *dara.RuntimeOptions) (_result *InitAiAppScanResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Channel) {
		query["Channel"] = request.Channel
	}

	if !dara.IsNil(request.CommodityCode) {
		query["CommodityCode"] = request.CommodityCode
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("InitAiAppScan"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &InitAiAppScanResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Initializes AI application log scanning and activates the service.
//
// @param request - InitAiAppScanRequest
//
// @return InitAiAppScanResponse
func (client *Client) InitAiAppScan(request *InitAiAppScanRequest) (_result *InitAiAppScanResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &InitAiAppScanResponse{}
	_body, _err := client.InitAiAppScanWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a paginated list of AI applications.
//
// @param request - ListAiAppByPageRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAiAppByPageResponse
func (client *Client) ListAiAppByPageWithOptions(request *ListAiAppByPageRequest, runtime *dara.RuntimeOptions) (_result *ListAiAppByPageResponse, _err error) {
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

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Query) {
		query["Query"] = request.Query
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAiAppByPage"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAiAppByPageResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a paginated list of AI applications.
//
// @param request - ListAiAppByPageRequest
//
// @return ListAiAppByPageResponse
func (client *Client) ListAiAppByPage(request *ListAiAppByPageRequest) (_result *ListAiAppByPageResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListAiAppByPageResponse{}
	_body, _err := client.ListAiAppByPageWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a list of risk events for AI applications.
//
// @param request - ListAiAppRiskEventRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAiAppRiskEventResponse
func (client *Client) ListAiAppRiskEventWithOptions(request *ListAiAppRiskEventRequest, runtime *dara.RuntimeOptions) (_result *ListAiAppRiskEventResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppId) {
		query["AppId"] = request.AppId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAiAppRiskEvent"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAiAppRiskEventResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of risk events for AI applications.
//
// @param request - ListAiAppRiskEventRequest
//
// @return ListAiAppRiskEventResponse
func (client *Client) ListAiAppRiskEvent(request *ListAiAppRiskEventRequest) (_result *ListAiAppRiskEventResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListAiAppRiskEventResponse{}
	_body, _err := client.ListAiAppRiskEventWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a paginated list of risk events for AI applications.
//
// @param request - ListAiAppRiskEventByPageRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAiAppRiskEventByPageResponse
func (client *Client) ListAiAppRiskEventByPageWithOptions(request *ListAiAppRiskEventByPageRequest, runtime *dara.RuntimeOptions) (_result *ListAiAppRiskEventByPageResponse, _err error) {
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

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Query) {
		query["Query"] = request.Query
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAiAppRiskEventByPage"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAiAppRiskEventByPageResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a paginated list of risk events for AI applications.
//
// @param request - ListAiAppRiskEventByPageRequest
//
// @return ListAiAppRiskEventByPageResponse
func (client *Client) ListAiAppRiskEventByPage(request *ListAiAppRiskEventByPageRequest) (_result *ListAiAppRiskEventByPageResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListAiAppRiskEventByPageResponse{}
	_body, _err := client.ListAiAppRiskEventByPageWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a paginated list of application alerts.
//
// @param request - ListAiAppWarningByPageRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAiAppWarningByPageResponse
func (client *Client) ListAiAppWarningByPageWithOptions(request *ListAiAppWarningByPageRequest, runtime *dara.RuntimeOptions) (_result *ListAiAppWarningByPageResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppId) {
		query["AppId"] = request.AppId
	}

	if !dara.IsNil(request.CurrentPage) {
		query["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Query) {
		query["Query"] = request.Query
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAiAppWarningByPage"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAiAppWarningByPageResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a paginated list of application alerts.
//
// @param request - ListAiAppWarningByPageRequest
//
// @return ListAiAppWarningByPageResponse
func (client *Client) ListAiAppWarningByPage(request *ListAiAppWarningByPageRequest) (_result *ListAiAppWarningByPageResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListAiAppWarningByPageResponse{}
	_body, _err := client.ListAiAppWarningByPageWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of proxy answer libraries.
//
// @param request - ListAnswerLibRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAnswerLibResponse
func (client *Client) ListAnswerLibWithOptions(request *ListAnswerLibRequest, runtime *dara.RuntimeOptions) (_result *ListAnswerLibResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAnswerLib"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAnswerLibResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of proxy answer libraries.
//
// @param request - ListAnswerLibRequest
//
// @return ListAnswerLibResponse
func (client *Client) ListAnswerLib(request *ListAnswerLibRequest) (_result *ListAnswerLibResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListAnswerLibResponse{}
	_body, _err := client.ListAnswerLibWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the historical versions of an app.
//
// @param request - ListAppConfigHistoryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAppConfigHistoryResponse
func (client *Client) ListAppConfigHistoryWithOptions(request *ListAppConfigHistoryRequest, runtime *dara.RuntimeOptions) (_result *ListAppConfigHistoryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppId) {
		query["AppId"] = request.AppId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAppConfigHistory"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAppConfigHistoryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the historical versions of an app.
//
// @param request - ListAppConfigHistoryRequest
//
// @return ListAppConfigHistoryResponse
func (client *Client) ListAppConfigHistory(request *ListAppConfigHistoryRequest) (_result *ListAppConfigHistoryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListAppConfigHistoryResponse{}
	_body, _err := client.ListAppConfigHistoryWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a list of application configurations.
//
// @param request - ListAppConfigsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAppConfigsResponse
func (client *Client) ListAppConfigsWithOptions(request *ListAppConfigsRequest, runtime *dara.RuntimeOptions) (_result *ListAppConfigsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Classify) {
		query["Classify"] = request.Classify
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAppConfigs"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAppConfigsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of application configurations.
//
// @param request - ListAppConfigsRequest
//
// @return ListAppConfigsResponse
func (client *Client) ListAppConfigs(request *ListAppConfigsRequest) (_result *ListAppConfigsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListAppConfigsResponse{}
	_body, _err := client.ListAppConfigsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of message notifications.
//
// @param request - ListCallbackRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListCallbackResponse
func (client *Client) ListCallbackWithOptions(request *ListCallbackRequest, runtime *dara.RuntimeOptions) (_result *ListCallbackResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListCallback"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListCallbackResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of message notifications.
//
// @param request - ListCallbackRequest
//
// @return ListCallbackResponse
func (client *Client) ListCallback(request *ListCallbackRequest) (_result *ListCallbackResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListCallbackResponse{}
	_body, _err := client.ListCallbackWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a list of provisioning configurations without returning the config details.
//
// @param request - ListGuardAccessRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListGuardAccessResponse
func (client *Client) ListGuardAccessWithOptions(request *ListGuardAccessRequest, runtime *dara.RuntimeOptions) (_result *ListGuardAccessResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Channel) {
		query["Channel"] = request.Channel
	}

	if !dara.IsNil(request.Protocol) {
		query["Protocol"] = request.Protocol
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListGuardAccess"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListGuardAccessResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of provisioning configurations without returning the config details.
//
// @param request - ListGuardAccessRequest
//
// @return ListGuardAccessResponse
func (client *Client) ListGuardAccess(request *ListGuardAccessRequest) (_result *ListGuardAccessResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListGuardAccessResponse{}
	_body, _err := client.ListGuardAccessWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a list of image libraries.
//
// @param request - ListImageLibRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListImageLibResponse
func (client *Client) ListImageLibWithOptions(request *ListImageLibRequest, runtime *dara.RuntimeOptions) (_result *ListImageLibResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ServiceCode) {
		body["ServiceCode"] = request.ServiceCode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListImageLib"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListImageLibResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of image libraries.
//
// @param request - ListImageLibRequest
//
// @return ListImageLibResponse
func (client *Client) ListImageLib(request *ListImageLibRequest) (_result *ListImageLibResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListImageLibResponse{}
	_body, _err := client.ListImageLibWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a paginated list of images.
//
// @param tmpReq - ListImagesFromLibRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListImagesFromLibResponse
func (client *Client) ListImagesFromLibWithOptions(tmpReq *ListImagesFromLibRequest, runtime *dara.RuntimeOptions) (_result *ListImagesFromLibResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListImagesFromLibShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Sort) {
		request.SortShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Sort, dara.String("Sort"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CurrentPage) {
		body["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.EndDate) {
		body["EndDate"] = request.EndDate
	}

	if !dara.IsNil(request.ImgId) {
		body["ImgId"] = request.ImgId
	}

	if !dara.IsNil(request.LibId) {
		body["LibId"] = request.LibId
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SortShrink) {
		body["Sort"] = request.SortShrink
	}

	if !dara.IsNil(request.StartDate) {
		body["StartDate"] = request.StartDate
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListImagesFromLib"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListImagesFromLibResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a paginated list of images.
//
// @param request - ListImagesFromLibRequest
//
// @return ListImagesFromLibResponse
func (client *Client) ListImagesFromLib(request *ListImagesFromLibRequest) (_result *ListImagesFromLibResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListImagesFromLibResponse{}
	_body, _err := client.ListImagesFromLibWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists keyword libraries.
//
// @param request - ListKeywordLibsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListKeywordLibsResponse
func (client *Client) ListKeywordLibsWithOptions(request *ListKeywordLibsRequest, runtime *dara.RuntimeOptions) (_result *ListKeywordLibsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ServiceCode) {
		query["ServiceCode"] = request.ServiceCode
	}

	if !dara.IsNil(request.TenantCode) {
		query["TenantCode"] = request.TenantCode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListKeywordLibs"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListKeywordLibsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists keyword libraries.
//
// @param request - ListKeywordLibsRequest
//
// @return ListKeywordLibsResponse
func (client *Client) ListKeywordLibs(request *ListKeywordLibsRequest) (_result *ListKeywordLibsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListKeywordLibsResponse{}
	_body, _err := client.ListKeywordLibsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a list of keywords.
//
// @param tmpReq - ListKeywordsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListKeywordsResponse
func (client *Client) ListKeywordsWithOptions(tmpReq *ListKeywordsRequest, runtime *dara.RuntimeOptions) (_result *ListKeywordsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListKeywordsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Sort) {
		request.SortShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Sort, dara.String("Sort"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TenantCode) {
		query["TenantCode"] = request.TenantCode
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CurrentPage) {
		body["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.LibId) {
		body["LibId"] = request.LibId
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SortShrink) {
		body["Sort"] = request.SortShrink
	}

	if !dara.IsNil(request.Word) {
		body["Word"] = request.Word
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListKeywords"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListKeywordsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of keywords.
//
// @param request - ListKeywordsRequest
//
// @return ListKeywordsResponse
func (client *Client) ListKeywords(request *ListKeywordsRequest) (_result *ListKeywordsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListKeywordsResponse{}
	_body, _err := client.ListKeywordsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the OSS scan results.
//
// @param tmpReq - ListOssCheckResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListOssCheckResultResponse
func (client *Client) ListOssCheckResultWithOptions(tmpReq *ListOssCheckResultRequest, runtime *dara.RuntimeOptions) (_result *ListOssCheckResultResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListOssCheckResultShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Sort) {
		request.SortShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Sort, dara.String("Sort"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CurrentPage) {
		query["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.EndDate) {
		query["EndDate"] = request.EndDate
	}

	if !dara.IsNil(request.FinishNum) {
		query["FinishNum"] = request.FinishNum
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Query) {
		query["Query"] = request.Query
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SortShrink) {
		query["Sort"] = request.SortShrink
	}

	if !dara.IsNil(request.StartDate) {
		query["StartDate"] = request.StartDate
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListOssCheckResult"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListOssCheckResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the OSS scan results.
//
// @param request - ListOssCheckResultRequest
//
// @return ListOssCheckResultResponse
func (client *Client) ListOssCheckResult(request *ListOssCheckResultRequest) (_result *ListOssCheckResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListOssCheckResultResponse{}
	_body, _err := client.ListOssCheckResultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a list of services.
//
// @param request - ListServiceConfigsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListServiceConfigsResponse
func (client *Client) ListServiceConfigsWithOptions(request *ListServiceConfigsRequest, runtime *dara.RuntimeOptions) (_result *ListServiceConfigsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Classify) {
		query["Classify"] = request.Classify
	}

	if !dara.IsNil(request.ProtectionType) {
		query["ProtectionType"] = request.ProtectionType
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.UseStatus) {
		query["UseStatus"] = request.UseStatus
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ResourceType) {
		body["ResourceType"] = request.ResourceType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListServiceConfigs"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListServiceConfigsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of services.
//
// @param request - ListServiceConfigsRequest
//
// @return ListServiceConfigsResponse
func (client *Client) ListServiceConfigs(request *ListServiceConfigsRequest) (_result *ListServiceConfigsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListServiceConfigsResponse{}
	_body, _err := client.ListServiceConfigsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Invokes a large language model in streaming mode by using the Server-Sent Events (SSE) API.
//
// @param request - LlmStreamChatRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return LlmStreamChatResponse
func (client *Client) LlmStreamChatWithSSE(request *LlmStreamChatRequest, runtime *dara.RuntimeOptions, _yield chan *LlmStreamChatResponse, _yieldErr chan error) {
	defer close(_yield)
	client.llmStreamChatWithSSE_opYieldFunc(_yield, _yieldErr, request, runtime)
	return
}

// Summary:
//
// Invokes a large language model in streaming mode by using the Server-Sent Events (SSE) API.
//
// @param request - LlmStreamChatRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return LlmStreamChatResponse
func (client *Client) LlmStreamChatWithOptions(request *LlmStreamChatRequest, runtime *dara.RuntimeOptions) (_result *LlmStreamChatResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Channel) {
		body["Channel"] = request.Channel
	}

	if !dara.IsNil(request.Messages) {
		body["Messages"] = request.Messages
	}

	if !dara.IsNil(request.Temperature) {
		body["Temperature"] = request.Temperature
	}

	if !dara.IsNil(request.TopP) {
		body["TopP"] = request.TopP
	}

	if !dara.IsNil(request.Type) {
		body["Type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("LlmStreamChat"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &LlmStreamChatResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Invokes a large language model in streaming mode by using the Server-Sent Events (SSE) API.
//
// @param request - LlmStreamChatRequest
//
// @return LlmStreamChatResponse
func (client *Client) LlmStreamChat(request *LlmStreamChatRequest) (_result *LlmStreamChatResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &LlmStreamChatResponse{}
	_body, _err := client.LlmStreamChatWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Provides feedback on OSS detection results.
//
// Description:
//
// This API operation is free of charge. Set the query interval to 30 seconds (that is, query the results 30 seconds after submitting the asynchronous detection task). The maximum interval must not exceed 24 hours. Otherwise, the results are automatically deleted.
//
// @param request - MarkOssV2ResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return MarkOssV2ResultResponse
func (client *Client) MarkOssV2ResultWithOptions(request *MarkOssV2ResultRequest, runtime *dara.RuntimeOptions) (_result *MarkOssV2ResultResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EndDate) {
		query["EndDate"] = request.EndDate
	}

	if !dara.IsNil(request.FreezeType) {
		query["FreezeType"] = request.FreezeType
	}

	if !dara.IsNil(request.Operation) {
		query["Operation"] = request.Operation
	}

	if !dara.IsNil(request.RequestIds) {
		query["RequestIds"] = request.RequestIds
	}

	if !dara.IsNil(request.StartDate) {
		query["StartDate"] = request.StartDate
	}

	if !dara.IsNil(request.TaskName) {
		query["TaskName"] = request.TaskName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("MarkOssV2Result"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &MarkOssV2ResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Provides feedback on OSS detection results.
//
// Description:
//
// This API operation is free of charge. Set the query interval to 30 seconds (that is, query the results 30 seconds after submitting the asynchronous detection task). The maximum interval must not exceed 24 hours. Otherwise, the results are automatically deleted.
//
// @param request - MarkOssV2ResultRequest
//
// @return MarkOssV2ResultResponse
func (client *Client) MarkOssV2Result(request *MarkOssV2ResultRequest) (_result *MarkOssV2ResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &MarkOssV2ResultResponse{}
	_body, _err := client.MarkOssV2ResultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates a fallback library.
//
// @param request - ModifyAnswerLibRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyAnswerLibResponse
func (client *Client) ModifyAnswerLibWithOptions(request *ModifyAnswerLibRequest, runtime *dara.RuntimeOptions) (_result *ModifyAnswerLibResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.LibId) {
		query["LibId"] = request.LibId
	}

	if !dara.IsNil(request.LibName) {
		query["LibName"] = request.LibName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyAnswerLib"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyAnswerLibResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a fallback library.
//
// @param request - ModifyAnswerLibRequest
//
// @return ModifyAnswerLibResponse
func (client *Client) ModifyAnswerLib(request *ModifyAnswerLibRequest) (_result *ModifyAnswerLibResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyAnswerLibResponse{}
	_body, _err := client.ModifyAnswerLibWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the configuration of an agent.
//
// @param request - ModifyAppAgentRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyAppAgentResponse
func (client *Client) ModifyAppAgentWithOptions(request *ModifyAppAgentRequest, runtime *dara.RuntimeOptions) (_result *ModifyAppAgentResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.AgentId) {
		body["AgentId"] = request.AgentId
	}

	if !dara.IsNil(request.AgentName) {
		body["AgentName"] = request.AgentName
	}

	if !dara.IsNil(request.AppId) {
		body["AppId"] = request.AppId
	}

	if !dara.IsNil(request.Config) {
		body["Config"] = request.Config
	}

	if !dara.IsNil(request.Enable) {
		body["Enable"] = request.Enable
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceType) {
		body["ResourceType"] = request.ResourceType
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyAppAgent"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyAppAgentResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the configuration of an agent.
//
// @param request - ModifyAppAgentRequest
//
// @return ModifyAppAgentResponse
func (client *Client) ModifyAppAgent(request *ModifyAppAgentRequest) (_result *ModifyAppAgentResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyAppAgentResponse{}
	_body, _err := client.ModifyAppAgentWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the information of an app.
//
// @param request - ModifyAppInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyAppInfoResponse
func (client *Client) ModifyAppInfoWithOptions(request *ModifyAppInfoRequest, runtime *dara.RuntimeOptions) (_result *ModifyAppInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppId) {
		query["AppId"] = request.AppId
	}

	if !dara.IsNil(request.CustomOrderNum) {
		query["CustomOrderNum"] = request.CustomOrderNum
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyAppInfo"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyAppInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the information of an app.
//
// @param request - ModifyAppInfoRequest
//
// @return ModifyAppInfoResponse
func (client *Client) ModifyAppInfo(request *ModifyAppInfoRequest) (_result *ModifyAppInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyAppInfoResponse{}
	_body, _err := client.ModifyAppInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates message notifications.
//
// @param request - ModifyCallbackRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyCallbackResponse
func (client *Client) ModifyCallbackWithOptions(request *ModifyCallbackRequest, runtime *dara.RuntimeOptions) (_result *ModifyCallbackResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CryptType) {
		body["CryptType"] = request.CryptType
	}

	if !dara.IsNil(request.Id) {
		body["Id"] = request.Id
	}

	if !dara.IsNil(request.Name) {
		body["Name"] = request.Name
	}

	if !dara.IsNil(request.Scope) {
		body["Scope"] = request.Scope
	}

	if !dara.IsNil(request.Url) {
		body["Url"] = request.Url
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyCallback"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyCallbackResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates message notifications.
//
// @param request - ModifyCallbackRequest
//
// @return ModifyCallbackResponse
func (client *Client) ModifyCallback(request *ModifyCallbackRequest) (_result *ModifyCallbackResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyCallbackResponse{}
	_body, _err := client.ModifyCallbackWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Saves the feature configuration.
//
// Description:
//
// Prerequisites: Before you call ModifyFeatureConfig, call GetFeatureConfig to query valid Type and Field combinations and their corresponding Config structures. Submit modifications based on the query results to prevent configuration update failures caused by invalid combinations.
//
// @param request - ModifyFeatureConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyFeatureConfigResponse
func (client *Client) ModifyFeatureConfigWithOptions(request *ModifyFeatureConfigRequest, runtime *dara.RuntimeOptions) (_result *ModifyFeatureConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Config) {
		body["Config"] = request.Config
	}

	if !dara.IsNil(request.Description) {
		body["Description"] = request.Description
	}

	if !dara.IsNil(request.Field) {
		body["Field"] = request.Field
	}

	if !dara.IsNil(request.ResourceType) {
		body["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.ServiceCode) {
		body["ServiceCode"] = request.ServiceCode
	}

	if !dara.IsNil(request.Type) {
		body["Type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyFeatureConfig"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyFeatureConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Saves the feature configuration.
//
// Description:
//
// Prerequisites: Before you call ModifyFeatureConfig, call GetFeatureConfig to query valid Type and Field combinations and their corresponding Config structures. Submit modifications based on the query results to prevent configuration update failures caused by invalid combinations.
//
// @param request - ModifyFeatureConfigRequest
//
// @return ModifyFeatureConfigResponse
func (client *Client) ModifyFeatureConfig(request *ModifyFeatureConfigRequest) (_result *ModifyFeatureConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyFeatureConfigResponse{}
	_body, _err := client.ModifyFeatureConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies a service.
//
// @param request - ModifyServiceInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyServiceInfoResponse
func (client *Client) ModifyServiceInfoWithOptions(request *ModifyServiceInfoRequest, runtime *dara.RuntimeOptions) (_result *ModifyServiceInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ResourceType) {
		body["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.ServiceCode) {
		body["ServiceCode"] = request.ServiceCode
	}

	if !dara.IsNil(request.ServiceDesc) {
		body["ServiceDesc"] = request.ServiceDesc
	}

	if !dara.IsNil(request.ServiceName) {
		body["ServiceName"] = request.ServiceName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyServiceInfo"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyServiceInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies a service.
//
// @param request - ModifyServiceInfoRequest
//
// @return ModifyServiceInfoResponse
func (client *Client) ModifyServiceInfo(request *ModifyServiceInfoRequest) (_result *ModifyServiceInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyServiceInfoResponse{}
	_body, _err := client.ModifyServiceInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a list of OSS scan results.
//
// @param tmpReq - OssCheckResultListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return OssCheckResultListResponse
func (client *Client) OssCheckResultListWithOptions(tmpReq *OssCheckResultListRequest, runtime *dara.RuntimeOptions) (_result *OssCheckResultListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &OssCheckResultListShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Sort) {
		request.SortShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Sort, dara.String("Sort"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CurrentPage) {
		query["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.EndDate) {
		query["EndDate"] = request.EndDate
	}

	if !dara.IsNil(request.FinishNum) {
		query["FinishNum"] = request.FinishNum
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Query) {
		query["Query"] = request.Query
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SortShrink) {
		query["Sort"] = request.SortShrink
	}

	if !dara.IsNil(request.StartDate) {
		query["StartDate"] = request.StartDate
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("OssCheckResultList"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &OssCheckResultListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of OSS scan results.
//
// @param request - OssCheckResultListRequest
//
// @return OssCheckResultListResponse
func (client *Client) OssCheckResultList(request *OssCheckResultListRequest) (_result *OssCheckResultListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &OssCheckResultListResponse{}
	_body, _err := client.OssCheckResultListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Saves and publishes the app configuration.
//
// @param request - PublishAppConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return PublishAppConfigResponse
func (client *Client) PublishAppConfigWithOptions(request *PublishAppConfigRequest, runtime *dara.RuntimeOptions) (_result *PublishAppConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AgentId) {
		query["AgentId"] = request.AgentId
	}

	if !dara.IsNil(request.AgentName) {
		query["AgentName"] = request.AgentName
	}

	if !dara.IsNil(request.AppId) {
		query["AppId"] = request.AppId
	}

	if !dara.IsNil(request.Config) {
		query["Config"] = request.Config
	}

	if !dara.IsNil(request.Enable) {
		query["Enable"] = request.Enable
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("PublishAppConfig"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &PublishAppConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Saves and publishes the app configuration.
//
// @param request - PublishAppConfigRequest
//
// @return PublishAppConfigResponse
func (client *Client) PublishAppConfig(request *PublishAppConfigRequest) (_result *PublishAppConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &PublishAppConfigResponse{}
	_body, _err := client.PublishAppConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a paged query for fallback answer samples with paging.
//
// @param tmpReq - QueryAnswerSampleByPageRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryAnswerSampleByPageResponse
func (client *Client) QueryAnswerSampleByPageWithOptions(tmpReq *QueryAnswerSampleByPageRequest, runtime *dara.RuntimeOptions) (_result *QueryAnswerSampleByPageResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &QueryAnswerSampleByPageShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Sort) {
		request.SortShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Sort, dara.String("Sort"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.Answer) {
		query["Answer"] = request.Answer
	}

	if !dara.IsNil(request.CurrentPage) {
		query["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.LibId) {
		query["LibId"] = request.LibId
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SortShrink) {
		query["Sort"] = request.SortShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryAnswerSampleByPage"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryAnswerSampleByPageResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paged query for fallback answer samples with paging.
//
// @param request - QueryAnswerSampleByPageRequest
//
// @return QueryAnswerSampleByPageResponse
func (client *Client) QueryAnswerSampleByPage(request *QueryAnswerSampleByPageRequest) (_result *QueryAnswerSampleByPageResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryAnswerSampleByPageResponse{}
	_body, _err := client.QueryAnswerSampleByPageWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a callback configuration.
//
// @param request - QueryCallbackRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryCallbackResponse
func (client *Client) QueryCallbackWithOptions(request *QueryCallbackRequest, runtime *dara.RuntimeOptions) (_result *QueryCallbackResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CheckForOss) {
		body["CheckForOss"] = request.CheckForOss
	}

	if !dara.IsNil(request.Id) {
		body["Id"] = request.Id
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryCallback"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryCallbackResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a callback configuration.
//
// @param request - QueryCallbackRequest
//
// @return QueryCallbackResponse
func (client *Client) QueryCallback(request *QueryCallbackRequest) (_result *QueryCallbackResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryCallbackResponse{}
	_body, _err := client.QueryCallbackWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the message notification list with paging.
//
// @param request - QueryCallbackByPageRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryCallbackByPageResponse
func (client *Client) QueryCallbackByPageWithOptions(request *QueryCallbackByPageRequest, runtime *dara.RuntimeOptions) (_result *QueryCallbackByPageResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CurrentPage) {
		body["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryCallbackByPage"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryCallbackByPageResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the message notification list with paging.
//
// @param request - QueryCallbackByPageRequest
//
// @return QueryCallbackByPageResponse
func (client *Client) QueryCallbackByPage(request *QueryCallbackByPageRequest) (_result *QueryCallbackByPageResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryCallbackByPageResponse{}
	_body, _err := client.QueryCallbackByPageWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the tag configuration.
//
// @param request - QueryLabelConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryLabelConfigResponse
func (client *Client) QueryLabelConfigWithOptions(request *QueryLabelConfigRequest, runtime *dara.RuntimeOptions) (_result *QueryLabelConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Classify) {
		query["Classify"] = request.Classify
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.ServiceCode) {
		query["ServiceCode"] = request.ServiceCode
	}

	if !dara.IsNil(request.Type) {
		query["Type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryLabelConfig"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryLabelConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the tag configuration.
//
// @param request - QueryLabelConfigRequest
//
// @return QueryLabelConfigResponse
func (client *Client) QueryLabelConfig(request *QueryLabelConfigRequest) (_result *QueryLabelConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryLabelConfigResponse{}
	_body, _err := client.QueryLabelConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Restores an app to a historical version.
//
// @param request - RecoverAppConfigHistoryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RecoverAppConfigHistoryResponse
func (client *Client) RecoverAppConfigHistoryWithOptions(request *RecoverAppConfigHistoryRequest, runtime *dara.RuntimeOptions) (_result *RecoverAppConfigHistoryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppId) {
		query["AppId"] = request.AppId
	}

	if !dara.IsNil(request.AppVersion) {
		query["AppVersion"] = request.AppVersion
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RecoverAppConfigHistory"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RecoverAppConfigHistoryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Restores an app to a historical version.
//
// @param request - RecoverAppConfigHistoryRequest
//
// @return RecoverAppConfigHistoryResponse
func (client *Client) RecoverAppConfigHistory(request *RecoverAppConfigHistoryRequest) (_result *RecoverAppConfigHistoryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RecoverAppConfigHistoryResponse{}
	_body, _err := client.RecoverAppConfigHistoryWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Aborts an online detection task.
//
// @param request - StopOnlineTestRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StopOnlineTestResponse
func (client *Client) StopOnlineTestWithOptions(request *StopOnlineTestRequest, runtime *dara.RuntimeOptions) (_result *StopOnlineTestResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.ServiceCode) {
		query["ServiceCode"] = request.ServiceCode
	}

	if !dara.IsNil(request.TaskId) {
		query["TaskId"] = request.TaskId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("StopOnlineTest"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &StopOnlineTestResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Aborts an online detection task.
//
// @param request - StopOnlineTestRequest
//
// @return StopOnlineTestResponse
func (client *Client) StopOnlineTest(request *StopOnlineTestRequest) (_result *StopOnlineTestResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &StopOnlineTestResponse{}
	_body, _err := client.StopOnlineTestWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the scan status of AI applications.
//
// @param request - UpdateAiAppScanStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateAiAppScanStatusResponse
func (client *Client) UpdateAiAppScanStatusWithOptions(request *UpdateAiAppScanStatusRequest, runtime *dara.RuntimeOptions) (_result *UpdateAiAppScanStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppIds) {
		query["AppIds"] = request.AppIds
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateAiAppScanStatus"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateAiAppScanStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the scan status of AI applications.
//
// @param request - UpdateAiAppScanStatusRequest
//
// @return UpdateAiAppScanStatusResponse
func (client *Client) UpdateAiAppScanStatus(request *UpdateAiAppScanStatusRequest) (_result *UpdateAiAppScanStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateAiAppScanStatusResponse{}
	_body, _err := client.UpdateAiAppScanStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the evidence transfer configuration.
//
// @param request - UpdateBackupConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateBackupConfigResponse
func (client *Client) UpdateBackupConfigWithOptions(request *UpdateBackupConfigRequest, runtime *dara.RuntimeOptions) (_result *UpdateBackupConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BackupConfig) {
		query["BackupConfig"] = request.BackupConfig
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.ServiceCode) {
		query["ServiceCode"] = request.ServiceCode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateBackupConfig"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateBackupConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the evidence transfer configuration.
//
// @param request - UpdateBackupConfigRequest
//
// @return UpdateBackupConfigResponse
func (client *Client) UpdateBackupConfig(request *UpdateBackupConfigRequest) (_result *UpdateBackupConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateBackupConfigResponse{}
	_body, _err := client.UpdateBackupConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the handling status of risk events for a specified application.
//
// @param tmpReq - UpdateEventStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateEventStatusResponse
func (client *Client) UpdateEventStatusWithOptions(tmpReq *UpdateEventStatusRequest, runtime *dara.RuntimeOptions) (_result *UpdateEventStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpdateEventStatusShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.EventIds) {
		request.EventIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.EventIds, dara.String("EventIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppId) {
		query["AppId"] = request.AppId
	}

	if !dara.IsNil(request.EventIdsShrink) {
		query["EventIds"] = request.EventIdsShrink
	}

	if !dara.IsNil(request.OperationCode) {
		query["OperationCode"] = request.OperationCode
	}

	if !dara.IsNil(request.OperationParams) {
		query["OperationParams"] = request.OperationParams
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Source) {
		query["Source"] = request.Source
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateEventStatus"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateEventStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the handling status of risk events for a specified application.
//
// @param request - UpdateEventStatusRequest
//
// @return UpdateEventStatusResponse
func (client *Client) UpdateEventStatus(request *UpdateEventStatusRequest) (_result *UpdateEventStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateEventStatusResponse{}
	_body, _err := client.UpdateEventStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies an image library.
//
// @param request - UpdateImageLibRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateImageLibResponse
func (client *Client) UpdateImageLibWithOptions(request *UpdateImageLibRequest, runtime *dara.RuntimeOptions) (_result *UpdateImageLibResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Comment) {
		body["Comment"] = request.Comment
	}

	if !dara.IsNil(request.FreeInspection) {
		body["FreeInspection"] = request.FreeInspection
	}

	if !dara.IsNil(request.LibId) {
		body["LibId"] = request.LibId
	}

	if !dara.IsNil(request.LibName) {
		body["LibName"] = request.LibName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateImageLib"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateImageLibResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies an image library.
//
// @param request - UpdateImageLibRequest
//
// @return UpdateImageLibResponse
func (client *Client) UpdateImageLib(request *UpdateImageLibRequest) (_result *UpdateImageLibResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateImageLibResponse{}
	_body, _err := client.UpdateImageLibWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the inspection exemption configuration for an image library.
//
// @param tmpReq - UpdateImageLibFreeInspectionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateImageLibFreeInspectionResponse
func (client *Client) UpdateImageLibFreeInspectionWithOptions(tmpReq *UpdateImageLibFreeInspectionRequest, runtime *dara.RuntimeOptions) (_result *UpdateImageLibFreeInspectionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpdateImageLibFreeInspectionShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Config) {
		request.ConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Config, dara.String("Config"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ConfigShrink) {
		body["Config"] = request.ConfigShrink
	}

	if !dara.IsNil(request.ServiceCode) {
		body["ServiceCode"] = request.ServiceCode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateImageLibFreeInspection"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateImageLibFreeInspectionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the inspection exemption configuration for an image library.
//
// @param request - UpdateImageLibFreeInspectionRequest
//
// @return UpdateImageLibFreeInspectionResponse
func (client *Client) UpdateImageLibFreeInspection(request *UpdateImageLibFreeInspectionRequest) (_result *UpdateImageLibFreeInspectionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateImageLibFreeInspectionResponse{}
	_body, _err := client.UpdateImageLibFreeInspectionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates a keyword library.
//
// @param request - UpdateKeywordLibRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateKeywordLibResponse
func (client *Client) UpdateKeywordLibWithOptions(request *UpdateKeywordLibRequest, runtime *dara.RuntimeOptions) (_result *UpdateKeywordLibResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DistanceEnabled) {
		query["DistanceEnabled"] = request.DistanceEnabled
	}

	if !dara.IsNil(request.DistanceValue) {
		query["DistanceValue"] = request.DistanceValue
	}

	if !dara.IsNil(request.MatchMode) {
		query["MatchMode"] = request.MatchMode
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TenantCode) {
		query["TenantCode"] = request.TenantCode
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.LibId) {
		body["LibId"] = request.LibId
	}

	if !dara.IsNil(request.LibName) {
		body["LibName"] = request.LibName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateKeywordLib"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateKeywordLibResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a keyword library.
//
// @param request - UpdateKeywordLibRequest
//
// @return UpdateKeywordLibResponse
func (client *Client) UpdateKeywordLib(request *UpdateKeywordLibRequest) (_result *UpdateKeywordLibResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateKeywordLibResponse{}
	_body, _err := client.UpdateKeywordLibWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the metadata log information.
//
// @param request - UpdateMetaLogRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateMetaLogResponse
func (client *Client) UpdateMetaLogWithOptions(request *UpdateMetaLogRequest, runtime *dara.RuntimeOptions) (_result *UpdateMetaLogResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CommodityCode) {
		query["CommodityCode"] = request.CommodityCode
	}

	if !dara.IsNil(request.DeliveryRegion) {
		query["DeliveryRegion"] = request.DeliveryRegion
	}

	if !dara.IsNil(request.Storage) {
		query["Storage"] = request.Storage
	}

	if !dara.IsNil(request.Ttl) {
		query["Ttl"] = request.Ttl
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateMetaLog"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateMetaLogResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the metadata log information.
//
// @param request - UpdateMetaLogRequest
//
// @return UpdateMetaLogResponse
func (client *Client) UpdateMetaLog(request *UpdateMetaLogRequest) (_result *UpdateMetaLogResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateMetaLogResponse{}
	_body, _err := client.UpdateMetaLogWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates feedback for OSS detection results in batches.
//
// @param request - UpdateOssCheckResultsBatchFeedbackRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateOssCheckResultsBatchFeedbackResponse
func (client *Client) UpdateOssCheckResultsBatchFeedbackWithOptions(request *UpdateOssCheckResultsBatchFeedbackRequest, runtime *dara.RuntimeOptions) (_result *UpdateOssCheckResultsBatchFeedbackResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Feedback) {
		query["Feedback"] = request.Feedback
	}

	if !dara.IsNil(request.Items) {
		query["Items"] = request.Items
	}

	if !dara.IsNil(request.ParentTaskId) {
		query["ParentTaskId"] = request.ParentTaskId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateOssCheckResultsBatchFeedback"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateOssCheckResultsBatchFeedbackResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates feedback for OSS detection results in batches.
//
// @param request - UpdateOssCheckResultsBatchFeedbackRequest
//
// @return UpdateOssCheckResultsBatchFeedbackResponse
func (client *Client) UpdateOssCheckResultsBatchFeedback(request *UpdateOssCheckResultsBatchFeedbackRequest) (_result *UpdateOssCheckResultsBatchFeedbackResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateOssCheckResultsBatchFeedbackResponse{}
	_body, _err := client.UpdateOssCheckResultsBatchFeedbackWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the feedback for OSS detection results.
//
// @param request - UpdateOssCheckResultsFeedBackRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateOssCheckResultsFeedBackResponse
func (client *Client) UpdateOssCheckResultsFeedBackWithOptions(request *UpdateOssCheckResultsFeedBackRequest, runtime *dara.RuntimeOptions) (_result *UpdateOssCheckResultsFeedBackResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Feedback) {
		query["Feedback"] = request.Feedback
	}

	if !dara.IsNil(request.QueryRequestId) {
		query["QueryRequestId"] = request.QueryRequestId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ServiceCode) {
		query["ServiceCode"] = request.ServiceCode
	}

	if !dara.IsNil(request.TaskId) {
		query["TaskId"] = request.TaskId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateOssCheckResultsFeedBack"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateOssCheckResultsFeedBackResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the feedback for OSS detection results.
//
// @param request - UpdateOssCheckResultsFeedBackRequest
//
// @return UpdateOssCheckResultsFeedBackResponse
func (client *Client) UpdateOssCheckResultsFeedBack(request *UpdateOssCheckResultsFeedBackRequest) (_result *UpdateOssCheckResultsFeedBackResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateOssCheckResultsFeedBackResponse{}
	_body, _err := client.UpdateOssCheckResultsFeedBackWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Freezes OSS scan results in batches.
//
// @param request - UpdateOssCheckResultsFreezeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateOssCheckResultsFreezeResponse
func (client *Client) UpdateOssCheckResultsFreezeWithOptions(request *UpdateOssCheckResultsFreezeRequest, runtime *dara.RuntimeOptions) (_result *UpdateOssCheckResultsFreezeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EndDate) {
		query["EndDate"] = request.EndDate
	}

	if !dara.IsNil(request.FreezeItems) {
		query["FreezeItems"] = request.FreezeItems
	}

	if !dara.IsNil(request.FreezeRestorePath) {
		query["FreezeRestorePath"] = request.FreezeRestorePath
	}

	if !dara.IsNil(request.FreezeType) {
		query["FreezeType"] = request.FreezeType
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.StartDate) {
		query["StartDate"] = request.StartDate
	}

	if !dara.IsNil(request.TaskId) {
		query["TaskId"] = request.TaskId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateOssCheckResultsFreeze"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateOssCheckResultsFreezeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Freezes OSS scan results in batches.
//
// @param request - UpdateOssCheckResultsFreezeRequest
//
// @return UpdateOssCheckResultsFreezeResponse
func (client *Client) UpdateOssCheckResultsFreeze(request *UpdateOssCheckResultsFreezeRequest) (_result *UpdateOssCheckResultsFreezeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateOssCheckResultsFreezeResponse{}
	_body, _err := client.UpdateOssCheckResultsFreezeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Unfreezes OSS detection results in batches.
//
// @param request - UpdateOssCheckResultsUnfreezeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateOssCheckResultsUnfreezeResponse
func (client *Client) UpdateOssCheckResultsUnfreezeWithOptions(request *UpdateOssCheckResultsUnfreezeRequest, runtime *dara.RuntimeOptions) (_result *UpdateOssCheckResultsUnfreezeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EndDate) {
		query["EndDate"] = request.EndDate
	}

	if !dara.IsNil(request.FreezeItems) {
		query["FreezeItems"] = request.FreezeItems
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.StartDate) {
		query["StartDate"] = request.StartDate
	}

	if !dara.IsNil(request.TaskId) {
		query["TaskId"] = request.TaskId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateOssCheckResultsUnfreeze"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateOssCheckResultsUnfreezeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Unfreezes OSS detection results in batches.
//
// @param request - UpdateOssCheckResultsUnfreezeRequest
//
// @return UpdateOssCheckResultsUnfreezeResponse
func (client *Client) UpdateOssCheckResultsUnfreeze(request *UpdateOssCheckResultsUnfreezeRequest) (_result *UpdateOssCheckResultsUnfreezeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateOssCheckResultsUnfreezeResponse{}
	_body, _err := client.UpdateOssCheckResultsUnfreezeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits feedback on detection results.
//
// @param request - UpdateScanResultFeedbackRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateScanResultFeedbackResponse
func (client *Client) UpdateScanResultFeedbackWithOptions(request *UpdateScanResultFeedbackRequest, runtime *dara.RuntimeOptions) (_result *UpdateScanResultFeedbackResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Feedback) {
		body["Feedback"] = request.Feedback
	}

	if !dara.IsNil(request.Labels) {
		body["Labels"] = request.Labels
	}

	if !dara.IsNil(request.QueryRequestId) {
		body["QueryRequestId"] = request.QueryRequestId
	}

	if !dara.IsNil(request.ResourceType) {
		body["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.RiskLevel) {
		body["RiskLevel"] = request.RiskLevel
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateScanResultFeedback"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateScanResultFeedbackResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits feedback on detection results.
//
// @param request - UpdateScanResultFeedbackRequest
//
// @return UpdateScanResultFeedbackResponse
func (client *Client) UpdateScanResultFeedback(request *UpdateScanResultFeedbackRequest) (_result *UpdateScanResultFeedbackResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateScanResultFeedbackResponse{}
	_body, _err := client.UpdateScanResultFeedbackWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates a service.
//
// @param request - UpdateServiceConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateServiceConfigResponse
func (client *Client) UpdateServiceConfigWithOptions(request *UpdateServiceConfigRequest, runtime *dara.RuntimeOptions) (_result *UpdateServiceConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.DryRun) {
		body["DryRun"] = request.DryRun
	}

	if !dara.IsNil(request.FileConfig) {
		body["FileConfig"] = request.FileConfig
	}

	if !dara.IsNil(request.KeywordFilterLibs) {
		body["KeywordFilterLibs"] = request.KeywordFilterLibs
	}

	if !dara.IsNil(request.KeywordHitLibs) {
		body["KeywordHitLibs"] = request.KeywordHitLibs
	}

	if !dara.IsNil(request.KeywordLibProcessConf) {
		body["KeywordLibProcessConf"] = request.KeywordLibProcessConf
	}

	if !dara.IsNil(request.ManualMachineConfig) {
		body["ManualMachineConfig"] = request.ManualMachineConfig
	}

	if !dara.IsNil(request.ResourceType) {
		body["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.Scene) {
		body["Scene"] = request.Scene
	}

	if !dara.IsNil(request.SceneConfig) {
		body["SceneConfig"] = request.SceneConfig
	}

	if !dara.IsNil(request.ServiceCode) {
		body["ServiceCode"] = request.ServiceCode
	}

	if !dara.IsNil(request.ServiceConfig) {
		body["ServiceConfig"] = request.ServiceConfig
	}

	if !dara.IsNil(request.VideoConfig) {
		body["VideoConfig"] = request.VideoConfig
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateServiceConfig"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateServiceConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a service.
//
// @param request - UpdateServiceConfigRequest
//
// @return UpdateServiceConfigResponse
func (client *Client) UpdateServiceConfig(request *UpdateServiceConfigRequest) (_result *UpdateServiceConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateServiceConfigResponse{}
	_body, _err := client.UpdateServiceConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

func (client *Client) llmStreamChatWithSSE_opYieldFunc(_yield chan *LlmStreamChatResponse, _yieldErr chan error, request *LlmStreamChatRequest, runtime *dara.RuntimeOptions) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err := request.Validate()
		if _err != nil {
			_yieldErr <- _err
			return
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Channel) {
		body["Channel"] = request.Channel
	}

	if !dara.IsNil(request.Messages) {
		body["Messages"] = request.Messages
	}

	if !dara.IsNil(request.Temperature) {
		body["Temperature"] = request.Temperature
	}

	if !dara.IsNil(request.TopP) {
		body["TopP"] = request.TopP
	}

	if !dara.IsNil(request.Type) {
		body["Type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("LlmStreamChat"),
		Version:     dara.String("2022-09-26"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	sseResp := make(chan *openapi.SSEResponse, 1)
	go client.CallSSEApi(params, req, runtime, sseResp, _yieldErr)
	for resp := range sseResp {
		if !dara.IsNil(resp.Event) && !dara.IsNil(resp.Event.Data) {
			data := dara.ToMap(dara.ParseJSON(dara.StringValue(resp.Event.Data)))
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
