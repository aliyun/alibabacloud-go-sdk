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
	client.ProductId = dara.String("AnyTrans")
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
	client.Endpoint, _err = client.GetEndpoint(dara.String("anytrans"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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
// Translates text in batches by using the Qwen multimodal translation model.
//
// @param tmpReq - BatchTranslateRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BatchTranslateResponse
func (client *Client) BatchTranslateWithOptions(tmpReq *BatchTranslateRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *BatchTranslateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &BatchTranslateShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Ext) {
		request.ExtShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Ext, dara.String("ext"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Text) {
		request.TextShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Text, dara.String("text"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AppName) {
		body["appName"] = request.AppName
	}

	if !dara.IsNil(request.ExtShrink) {
		body["ext"] = request.ExtShrink
	}

	if !dara.IsNil(request.Format) {
		body["format"] = request.Format
	}

	if !dara.IsNil(request.Scene) {
		body["scene"] = request.Scene
	}

	if !dara.IsNil(request.SourceLanguage) {
		body["sourceLanguage"] = request.SourceLanguage
	}

	if !dara.IsNil(request.TargetLanguage) {
		body["targetLanguage"] = request.TargetLanguage
	}

	if !dara.IsNil(request.TextShrink) {
		body["text"] = request.TextShrink
	}

	if !dara.IsNil(request.WorkspaceId) {
		body["workspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("BatchTranslate"),
		Version:     dara.String("2025-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/anytrans/translate/batch"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &BatchTranslateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Translates text in batches by using the Qwen multimodal translation model.
//
// @param request - BatchTranslateRequest
//
// @return BatchTranslateResponse
func (client *Client) BatchTranslate(request *BatchTranslateRequest) (_result *BatchTranslateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &BatchTranslateResponse{}
	_body, _err := client.BatchTranslateWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 通义多模态翻译批量翻译(供js sdk使用)
//
// @param tmpReq - BatchTranslateForHtmlRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BatchTranslateForHtmlResponse
func (client *Client) BatchTranslateForHtmlWithOptions(tmpReq *BatchTranslateForHtmlRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *BatchTranslateForHtmlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &BatchTranslateForHtmlShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Ext) {
		request.ExtShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Ext, dara.String("ext"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Text) {
		request.TextShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Text, dara.String("text"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AppName) {
		body["appName"] = request.AppName
	}

	if !dara.IsNil(request.ExtShrink) {
		body["ext"] = request.ExtShrink
	}

	if !dara.IsNil(request.Format) {
		body["format"] = request.Format
	}

	if !dara.IsNil(request.Scene) {
		body["scene"] = request.Scene
	}

	if !dara.IsNil(request.SourceLanguage) {
		body["sourceLanguage"] = request.SourceLanguage
	}

	if !dara.IsNil(request.TargetLanguage) {
		body["targetLanguage"] = request.TargetLanguage
	}

	if !dara.IsNil(request.TextShrink) {
		body["text"] = request.TextShrink
	}

	if !dara.IsNil(request.WorkspaceId) {
		body["workspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("BatchTranslateForHtml"),
		Version:     dara.String("2025-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/anytrans/translate/batchForHtml"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &BatchTranslateForHtmlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 通义多模态翻译批量翻译(供js sdk使用)
//
// @param request - BatchTranslateForHtmlRequest
//
// @return BatchTranslateForHtmlResponse
func (client *Client) BatchTranslateForHtml(request *BatchTranslateForHtmlRequest) (_result *BatchTranslateForHtmlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &BatchTranslateForHtmlResponse{}
	_body, _err := client.BatchTranslateForHtmlWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 翻译结果缓存
//
// @param request - CacheTranslateRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CacheTranslateResponse
func (client *Client) CacheTranslateWithOptions(request *CacheTranslateRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CacheTranslateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Model) {
		body["model"] = request.Model
	}

	if !dara.IsNil(request.Operation) {
		body["operation"] = request.Operation
	}

	if !dara.IsNil(request.SrcText) {
		body["srcText"] = request.SrcText
	}

	if !dara.IsNil(request.TgtLang) {
		body["tgtLang"] = request.TgtLang
	}

	if !dara.IsNil(request.TgtText) {
		body["tgtText"] = request.TgtText
	}

	if !dara.IsNil(request.WorkspaceId) {
		body["workspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CacheTranslate"),
		Version:     dara.String("2025-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/pop/anytrans/translate/cache"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CacheTranslateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 翻译结果缓存
//
// @param request - CacheTranslateRequest
//
// @return CacheTranslateResponse
func (client *Client) CacheTranslate(request *CacheTranslateRequest) (_result *CacheTranslateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CacheTranslateResponse{}
	_body, _err := client.CacheTranslateWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Gets the results of a document translation task from Tongyi Multimodal Translation.
//
// Description:
//
// Gets the results of a document translation task.
//
// @param request - GetDocTranslateTaskRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDocTranslateTaskResponse
func (client *Client) GetDocTranslateTaskWithOptions(request *GetDocTranslateTaskRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetDocTranslateTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.TaskId) {
		body["taskId"] = request.TaskId
	}

	if !dara.IsNil(request.WorkspaceId) {
		body["workspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDocTranslateTask"),
		Version:     dara.String("2025-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/anytrans/translate/doc/get"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDocTranslateTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Gets the results of a document translation task from Tongyi Multimodal Translation.
//
// Description:
//
// Gets the results of a document translation task.
//
// @param request - GetDocTranslateTaskRequest
//
// @return GetDocTranslateTaskResponse
func (client *Client) GetDocTranslateTask(request *GetDocTranslateTaskRequest) (_result *GetDocTranslateTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetDocTranslateTaskResponse{}
	_body, _err := client.GetDocTranslateTaskWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the result of an HTML translation task from Tongyi Multimodal Translation.
//
// @param request - GetHtmlTranslateTaskRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetHtmlTranslateTaskResponse
func (client *Client) GetHtmlTranslateTaskWithOptions(request *GetHtmlTranslateTaskRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetHtmlTranslateTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.TaskId) {
		body["taskId"] = request.TaskId
	}

	if !dara.IsNil(request.WorkspaceId) {
		body["workspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetHtmlTranslateTask"),
		Version:     dara.String("2025-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/anytrans/translate/html/get"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetHtmlTranslateTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the result of an HTML translation task from Tongyi Multimodal Translation.
//
// @param request - GetHtmlTranslateTaskRequest
//
// @return GetHtmlTranslateTaskResponse
func (client *Client) GetHtmlTranslateTask(request *GetHtmlTranslateTaskRequest) (_result *GetHtmlTranslateTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetHtmlTranslateTaskResponse{}
	_body, _err := client.GetHtmlTranslateTaskWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Tongyi Multimodal Translation: Getting image translation results
//
// @param request - GetImageTranslateTaskRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetImageTranslateTaskResponse
func (client *Client) GetImageTranslateTaskWithOptions(request *GetImageTranslateTaskRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetImageTranslateTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.TaskId) {
		body["taskId"] = request.TaskId
	}

	if !dara.IsNil(request.WorkspaceId) {
		body["workspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetImageTranslateTask"),
		Version:     dara.String("2025-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/anytrans/translate/image/get"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetImageTranslateTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Tongyi Multimodal Translation: Getting image translation results
//
// @param request - GetImageTranslateTaskRequest
//
// @return GetImageTranslateTaskResponse
func (client *Client) GetImageTranslateTask(request *GetImageTranslateTaskRequest) (_result *GetImageTranslateTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetImageTranslateTaskResponse{}
	_body, _err := client.GetImageTranslateTaskWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Get document translations from Tongyi Multimodal Translation.
//
// @param request - GetLongTextTranslateTaskRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetLongTextTranslateTaskResponse
func (client *Client) GetLongTextTranslateTaskWithOptions(request *GetLongTextTranslateTaskRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetLongTextTranslateTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.TaskId) {
		body["taskId"] = request.TaskId
	}

	if !dara.IsNil(request.WorkspaceId) {
		body["workspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetLongTextTranslateTask"),
		Version:     dara.String("2025-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/anytrans/translate/longText/get"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetLongTextTranslateTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Get document translations from Tongyi Multimodal Translation.
//
// @param request - GetLongTextTranslateTaskRequest
//
// @return GetLongTextTranslateTaskResponse
func (client *Client) GetLongTextTranslateTask(request *GetLongTextTranslateTaskRequest) (_result *GetLongTextTranslateTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetLongTextTranslateTaskResponse{}
	_body, _err := client.GetLongTextTranslateTaskWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits a document translation task.
//
// @param tmpReq - SubmitDocTranslateTaskRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitDocTranslateTaskResponse
func (client *Client) SubmitDocTranslateTaskWithOptions(tmpReq *SubmitDocTranslateTaskRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *SubmitDocTranslateTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &SubmitDocTranslateTaskShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Ext) {
		request.ExtShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Ext, dara.String("ext"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ExtShrink) {
		body["ext"] = request.ExtShrink
	}

	if !dara.IsNil(request.Format) {
		body["format"] = request.Format
	}

	if !dara.IsNil(request.Scene) {
		body["scene"] = request.Scene
	}

	if !dara.IsNil(request.SourceLanguage) {
		body["sourceLanguage"] = request.SourceLanguage
	}

	if !dara.IsNil(request.TargetLanguage) {
		body["targetLanguage"] = request.TargetLanguage
	}

	if !dara.IsNil(request.Text) {
		body["text"] = request.Text
	}

	if !dara.IsNil(request.WorkspaceId) {
		body["workspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitDocTranslateTask"),
		Version:     dara.String("2025-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/anytrans/translate/doc/submit"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitDocTranslateTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits a document translation task.
//
// @param request - SubmitDocTranslateTaskRequest
//
// @return SubmitDocTranslateTaskResponse
func (client *Client) SubmitDocTranslateTask(request *SubmitDocTranslateTaskRequest) (_result *SubmitDocTranslateTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &SubmitDocTranslateTaskResponse{}
	_body, _err := client.SubmitDocTranslateTaskWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// # Submitting an HTML translation task with Tongyi Multimodal Translation
//
// @param tmpReq - SubmitHtmlTranslateTaskRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitHtmlTranslateTaskResponse
func (client *Client) SubmitHtmlTranslateTaskWithOptions(tmpReq *SubmitHtmlTranslateTaskRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *SubmitHtmlTranslateTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &SubmitHtmlTranslateTaskShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Ext) {
		request.ExtShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Ext, dara.String("ext"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ExtShrink) {
		body["ext"] = request.ExtShrink
	}

	if !dara.IsNil(request.Format) {
		body["format"] = request.Format
	}

	if !dara.IsNil(request.Scene) {
		body["scene"] = request.Scene
	}

	if !dara.IsNil(request.SourceLanguage) {
		body["sourceLanguage"] = request.SourceLanguage
	}

	if !dara.IsNil(request.TargetLanguage) {
		body["targetLanguage"] = request.TargetLanguage
	}

	if !dara.IsNil(request.Text) {
		body["text"] = request.Text
	}

	if !dara.IsNil(request.WorkspaceId) {
		body["workspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitHtmlTranslateTask"),
		Version:     dara.String("2025-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/anytrans/translate/html/submit"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitHtmlTranslateTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// # Submitting an HTML translation task with Tongyi Multimodal Translation
//
// @param request - SubmitHtmlTranslateTaskRequest
//
// @return SubmitHtmlTranslateTaskResponse
func (client *Client) SubmitHtmlTranslateTask(request *SubmitHtmlTranslateTaskRequest) (_result *SubmitHtmlTranslateTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &SubmitHtmlTranslateTaskResponse{}
	_body, _err := client.SubmitHtmlTranslateTaskWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Use Tongyi multimodal translation to submit an image for translation.
//
// @param tmpReq - SubmitImageTranslateTaskRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitImageTranslateTaskResponse
func (client *Client) SubmitImageTranslateTaskWithOptions(tmpReq *SubmitImageTranslateTaskRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *SubmitImageTranslateTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &SubmitImageTranslateTaskShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Ext) {
		request.ExtShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Ext, dara.String("ext"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.TargetLanguage) {
		request.TargetLanguageShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TargetLanguage, dara.String("targetLanguage"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ExtShrink) {
		body["ext"] = request.ExtShrink
	}

	if !dara.IsNil(request.Format) {
		body["format"] = request.Format
	}

	if !dara.IsNil(request.Scene) {
		body["scene"] = request.Scene
	}

	if !dara.IsNil(request.SourceLanguage) {
		body["sourceLanguage"] = request.SourceLanguage
	}

	if !dara.IsNil(request.TargetLanguageShrink) {
		body["targetLanguage"] = request.TargetLanguageShrink
	}

	if !dara.IsNil(request.Text) {
		body["text"] = request.Text
	}

	if !dara.IsNil(request.WorkspaceId) {
		body["workspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitImageTranslateTask"),
		Version:     dara.String("2025-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/anytrans/translate/image/submit"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitImageTranslateTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Use Tongyi multimodal translation to submit an image for translation.
//
// @param request - SubmitImageTranslateTaskRequest
//
// @return SubmitImageTranslateTaskResponse
func (client *Client) SubmitImageTranslateTask(request *SubmitImageTranslateTaskRequest) (_result *SubmitImageTranslateTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &SubmitImageTranslateTaskResponse{}
	_body, _err := client.SubmitImageTranslateTaskWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits a long text translation task.
//
// @param tmpReq - SubmitLongTextTranslateTaskRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitLongTextTranslateTaskResponse
func (client *Client) SubmitLongTextTranslateTaskWithOptions(tmpReq *SubmitLongTextTranslateTaskRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *SubmitLongTextTranslateTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &SubmitLongTextTranslateTaskShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Ext) {
		request.ExtShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Ext, dara.String("ext"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ExtShrink) {
		body["ext"] = request.ExtShrink
	}

	if !dara.IsNil(request.Format) {
		body["format"] = request.Format
	}

	if !dara.IsNil(request.Scene) {
		body["scene"] = request.Scene
	}

	if !dara.IsNil(request.SourceLanguage) {
		body["sourceLanguage"] = request.SourceLanguage
	}

	if !dara.IsNil(request.TargetLanguage) {
		body["targetLanguage"] = request.TargetLanguage
	}

	if !dara.IsNil(request.Text) {
		body["text"] = request.Text
	}

	if !dara.IsNil(request.WorkspaceId) {
		body["workspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitLongTextTranslateTask"),
		Version:     dara.String("2025-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/anytrans/translate/longText/submit"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitLongTextTranslateTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits a long text translation task.
//
// @param request - SubmitLongTextTranslateTaskRequest
//
// @return SubmitLongTextTranslateTaskResponse
func (client *Client) SubmitLongTextTranslateTask(request *SubmitLongTextTranslateTaskRequest) (_result *SubmitLongTextTranslateTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &SubmitLongTextTranslateTaskResponse{}
	_body, _err := client.SubmitLongTextTranslateTaskWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Edits the glossary for Tongyi multimodal translation.
//
// @param tmpReq - TermEditRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return TermEditResponse
func (client *Client) TermEditWithOptions(tmpReq *TermEditRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *TermEditResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &TermEditShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Ext) {
		request.ExtShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Ext, dara.String("ext"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Action) {
		body["action"] = request.Action
	}

	if !dara.IsNil(request.ExtShrink) {
		body["ext"] = request.ExtShrink
	}

	if !dara.IsNil(request.Scene) {
		body["scene"] = request.Scene
	}

	if !dara.IsNil(request.SourceLanguage) {
		body["sourceLanguage"] = request.SourceLanguage
	}

	if !dara.IsNil(request.TargetLanguage) {
		body["targetLanguage"] = request.TargetLanguage
	}

	if !dara.IsNil(request.WorkspaceId) {
		body["workspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("TermEdit"),
		Version:     dara.String("2025-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/anytrans/translate/intervene/edit"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &TermEditResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Edits the glossary for Tongyi multimodal translation.
//
// @param request - TermEditRequest
//
// @return TermEditResponse
func (client *Client) TermEdit(request *TermEditRequest) (_result *TermEditResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &TermEditResponse{}
	_body, _err := client.TermEditWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the glossary for Tongyi multimodal translation.
//
// @param tmpReq - TermQueryRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return TermQueryResponse
func (client *Client) TermQueryWithOptions(tmpReq *TermQueryRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *TermQueryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &TermQueryShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Ext) {
		request.ExtShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Ext, dara.String("ext"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ExtShrink) {
		body["ext"] = request.ExtShrink
	}

	if !dara.IsNil(request.Scene) {
		body["scene"] = request.Scene
	}

	if !dara.IsNil(request.SourceLanguage) {
		body["sourceLanguage"] = request.SourceLanguage
	}

	if !dara.IsNil(request.TargetLanguage) {
		body["targetLanguage"] = request.TargetLanguage
	}

	if !dara.IsNil(request.Text) {
		body["text"] = request.Text
	}

	if !dara.IsNil(request.WorkspaceId) {
		body["workspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("TermQuery"),
		Version:     dara.String("2025-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/anytrans/translate/intervene/query"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &TermQueryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the glossary for Tongyi multimodal translation.
//
// @param request - TermQueryRequest
//
// @return TermQueryResponse
func (client *Client) TermQuery(request *TermQueryRequest) (_result *TermQueryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &TermQueryResponse{}
	_body, _err := client.TermQueryWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Translates text by using the Tongyi multimodal translation model.
//
// @param tmpReq - TextTranslateRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return TextTranslateResponse
func (client *Client) TextTranslateWithOptions(tmpReq *TextTranslateRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *TextTranslateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &TextTranslateShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Ext) {
		request.ExtShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Ext, dara.String("ext"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ExtShrink) {
		body["ext"] = request.ExtShrink
	}

	if !dara.IsNil(request.Format) {
		body["format"] = request.Format
	}

	if !dara.IsNil(request.Scene) {
		body["scene"] = request.Scene
	}

	if !dara.IsNil(request.SourceLanguage) {
		body["sourceLanguage"] = request.SourceLanguage
	}

	if !dara.IsNil(request.TargetLanguage) {
		body["targetLanguage"] = request.TargetLanguage
	}

	if !dara.IsNil(request.Text) {
		body["text"] = request.Text
	}

	if !dara.IsNil(request.WorkspaceId) {
		body["workspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("TextTranslate"),
		Version:     dara.String("2025-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/anytrans/translate/text"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &TextTranslateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Translates text by using the Tongyi multimodal translation model.
//
// @param request - TextTranslateRequest
//
// @return TextTranslateResponse
func (client *Client) TextTranslate(request *TextTranslateRequest) (_result *TextTranslateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &TextTranslateResponse{}
	_body, _err := client.TextTranslateWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 通义多模态文档翻译查询Usage
//
// @param request - UsageQueryRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UsageQueryResponse
func (client *Client) UsageQueryWithOptions(request *UsageQueryRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UsageQueryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.EndTime) {
		body["endTime"] = request.EndTime
	}

	if !dara.IsNil(request.StartTime) {
		body["startTime"] = request.StartTime
	}

	if !dara.IsNil(request.WorkspaceId) {
		body["workspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UsageQuery"),
		Version:     dara.String("2025-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/anytrans/translate/doc/usage/query"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UsageQueryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 通义多模态文档翻译查询Usage
//
// @param request - UsageQueryRequest
//
// @return UsageQueryResponse
func (client *Client) UsageQuery(request *UsageQueryRequest) (_result *UsageQueryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UsageQueryResponse{}
	_body, _err := client.UsageQueryWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}
