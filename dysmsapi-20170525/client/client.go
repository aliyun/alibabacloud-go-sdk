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
	client.ProductId = dara.String("Dysmsapi")
	gatewayClient, _err := gatewayclient.NewClient()
	if _err != nil {
		return _err
	}

	client.Spi = gatewayClient
	client.EndpointRule = dara.String("central")
	client.EndpointMap = map[string]*string{
		"ap-southeast-1": dara.String("dysmsapi.ap-southeast-1.aliyuncs.com"),
		"ap-southeast-5": dara.String("dysmsapi.ap-southeast-5.aliyuncs.com"),
		"cn-beijing":     dara.String("dysmsapi-proxy.cn-beijing.aliyuncs.com"),
		"cn-hongkong":    dara.String("dysmsapi-xman.cn-hongkong.aliyuncs.com"),
		"eu-central-1":   dara.String("dysmsapi.eu-central-1.aliyuncs.com"),
		"us-east-1":      dara.String("dysmsapi.us-east-1.aliyuncs.com"),
	}
	_err = client.CheckConfig(config)
	if _err != nil {
		return _err
	}
	client.Endpoint, _err = client.GetEndpoint(dara.String("dysmsapi"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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
// 添加验证码签名信息
//
// @param request - AddExtCodeSignRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddExtCodeSignResponse
func (client *Client) AddExtCodeSignWithOptions(request *AddExtCodeSignRequest, runtime *dara.RuntimeOptions) (_result *AddExtCodeSignResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ExtCode) {
		query["ExtCode"] = request.ExtCode
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.SignName) {
		query["SignName"] = request.SignName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddExtCodeSign"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddExtCodeSignResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 添加验证码签名信息
//
// @param request - AddExtCodeSignRequest
//
// @return AddExtCodeSignResponse
func (client *Client) AddExtCodeSign(request *AddExtCodeSignRequest) (_result *AddExtCodeSignResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddExtCodeSignResponse{}
	_body, _err := client.AddExtCodeSignWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates or modifies a fixed menu for 5G messaging.
//
// Description:
//
// ## Before you begin
//
// You have upgraded a text message signature to a 5G messaging signature by calling the [UpgradeToRCSSignature](~~UpgradeToRCSSignature~~) operation.
//
// ## Usage notes
//
// - Only one fixed menu is supported under the same signature. Repeated calls overwrite the existing menu content.
//
// ## QPS limit
//
// The queries per second (QPS) limit per user for this operation is 50. If the limit is exceeded, API calls are throttled, which may affect your services. Call this operation as needed.
//
// @param request - AddRcsSignMenuRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddRcsSignMenuResponse
func (client *Client) AddRcsSignMenuWithOptions(request *AddRcsSignMenuRequest, runtime *dara.RuntimeOptions) (_result *AddRcsSignMenuResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.MenuContent) {
		query["MenuContent"] = request.MenuContent
	}

	if !dara.IsNil(request.SignName) {
		query["SignName"] = request.SignName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddRcsSignMenu"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddRcsSignMenuResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates or modifies a fixed menu for 5G messaging.
//
// Description:
//
// ## Before you begin
//
// You have upgraded a text message signature to a 5G messaging signature by calling the [UpgradeToRCSSignature](~~UpgradeToRCSSignature~~) operation.
//
// ## Usage notes
//
// - Only one fixed menu is supported under the same signature. Repeated calls overwrite the existing menu content.
//
// ## QPS limit
//
// The queries per second (QPS) limit per user for this operation is 50. If the limit is exceeded, API calls are throttled, which may affect your services. Call this operation as needed.
//
// @param request - AddRcsSignMenuRequest
//
// @return AddRcsSignMenuResponse
func (client *Client) AddRcsSignMenu(request *AddRcsSignMenuRequest) (_result *AddRcsSignMenuResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddRcsSignMenuResponse{}
	_body, _err := client.AddRcsSignMenuWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a short URL.
//
// Description:
//
//	Notice: Short Message Service (SMS) does not currently support this operation.
//
// - You can create up to 3,000 short URLs per calendar year day.
//
// - After a short URL is generated, it must undergo a security review. The review typically takes 10 minutes to 2 hours. The short URL cannot be accessed until the security review is passed.
//
// @param request - AddShortUrlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddShortUrlResponse
func (client *Client) AddShortUrlWithOptions(request *AddShortUrlRequest, runtime *dara.RuntimeOptions) (_result *AddShortUrlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.EffectiveDays) {
		body["EffectiveDays"] = request.EffectiveDays
	}

	if !dara.IsNil(request.ShortUrlName) {
		body["ShortUrlName"] = request.ShortUrlName
	}

	if !dara.IsNil(request.SourceUrl) {
		body["SourceUrl"] = request.SourceUrl
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddShortUrl"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddShortUrlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a short URL.
//
// Description:
//
//	Notice: Short Message Service (SMS) does not currently support this operation.
//
// - You can create up to 3,000 short URLs per calendar year day.
//
// - After a short URL is generated, it must undergo a security review. The review typically takes 10 minutes to 2 hours. The short URL cannot be accessed until the security review is passed.
//
// @param request - AddShortUrlRequest
//
// @return AddShortUrlResponse
func (client *Client) AddShortUrl(request *AddShortUrlRequest) (_result *AddShortUrlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddShortUrlResponse{}
	_body, _err := client.AddShortUrlWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// This operation is deprecated.
//
// Description:
//
// - In accordance with the regulations of the Ministry of Industry and Information Technology (MIIT) and [carrier requirements](https://help.aliyun.com/document_detail/2806975.html), Alibaba Cloud has upgraded the signature-related API feature. To improve the review efficiency and approval rate of your signatures, use the new operation [CreateSmsSign](https://help.aliyun.com/document_detail/2807427.html).
//
// - Individual users can apply for one signature per calendar day per Alibaba Cloud account. Enterprise users have no limit on the number of applications. For more information about the differences between individual and enterprise user privileges, see [Before you begin](https://help.aliyun.com/document_detail/55324.html).
//
// - Signatures applied for through this operation are synchronized to the Short Message Service console. For information about how to manage signatures in the console, see [SMS signatures](https://help.aliyun.com/document_detail/108073.html).
//
// - After you submit a signature application, you can call the [QuerySmsSign](https://help.aliyun.com/document_detail/419283.html) operation to query the review status and details of the signature. You can also [configure receipt messages](https://help.aliyun.com/document_detail/101508.html) and call the [SignSmsReport](https://help.aliyun.com/document_detail/120998.html) operation to obtain the review status of the signature.
//
// ### QPS limit
//
// The single-user QPS limit for this operation is 1 call per second. If this limit is exceeded, throttling is triggered, which may affect your business. Call this operation as needed.
//
// @param request - AddSmsSignRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddSmsSignResponse
func (client *Client) AddSmsSignWithOptions(request *AddSmsSignRequest, runtime *dara.RuntimeOptions) (_result *AddSmsSignResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.Remark) {
		query["Remark"] = request.Remark
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.SignName) {
		query["SignName"] = request.SignName
	}

	if !dara.IsNil(request.SignSource) {
		query["SignSource"] = request.SignSource
	}

	if !dara.IsNil(request.SignType) {
		query["SignType"] = request.SignType
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.SignFileList) {
		body["SignFileList"] = request.SignFileList
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddSmsSign"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddSmsSignResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// This operation is deprecated.
//
// Description:
//
// - In accordance with the regulations of the Ministry of Industry and Information Technology (MIIT) and [carrier requirements](https://help.aliyun.com/document_detail/2806975.html), Alibaba Cloud has upgraded the signature-related API feature. To improve the review efficiency and approval rate of your signatures, use the new operation [CreateSmsSign](https://help.aliyun.com/document_detail/2807427.html).
//
// - Individual users can apply for one signature per calendar day per Alibaba Cloud account. Enterprise users have no limit on the number of applications. For more information about the differences between individual and enterprise user privileges, see [Before you begin](https://help.aliyun.com/document_detail/55324.html).
//
// - Signatures applied for through this operation are synchronized to the Short Message Service console. For information about how to manage signatures in the console, see [SMS signatures](https://help.aliyun.com/document_detail/108073.html).
//
// - After you submit a signature application, you can call the [QuerySmsSign](https://help.aliyun.com/document_detail/419283.html) operation to query the review status and details of the signature. You can also [configure receipt messages](https://help.aliyun.com/document_detail/101508.html) and call the [SignSmsReport](https://help.aliyun.com/document_detail/120998.html) operation to obtain the review status of the signature.
//
// ### QPS limit
//
// The single-user QPS limit for this operation is 1 call per second. If this limit is exceeded, throttling is triggered, which may affect your business. Call this operation as needed.
//
// @param request - AddSmsSignRequest
//
// @return AddSmsSignResponse
func (client *Client) AddSmsSign(request *AddSmsSignRequest) (_result *AddSmsSignResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddSmsSignResponse{}
	_body, _err := client.AddSmsSignWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Deprecated: OpenAPI AddSmsTemplate is deprecated, please use Dysmsapi::2017-05-25::CreateSmsTemplate instead.
//
// Summary:
//
// This operation has been discontinued.
//
// Description:
//
// - In accordance with the regulations of the Ministry of Industry and Information Technology and [carrier requirements](https://help.aliyun.com/document_detail/2806975.html), Alibaba Cloud has upgraded the template-related API features. To improve the review efficiency and approval rate of your templates, use the new operation [CreateSmsTemplate](https://help.aliyun.com/document_detail/2807431.html).
//
// - You can commit up to 100 SMS template applications per calendar day through the API. Wait at least 30 seconds between submissions. If you apply for SMS templates through the [console](https://dysms.console.aliyun.com/domestic/text/template), there is no limit on the number of submissions.
//
// - Template information submitted through the API is synchronized with the China Short Message Service (China SMS) console. For related operations on templates in the console, see [SMS templates](https://help.aliyun.com/document_detail/108085.html).
//
// - After you commit a template application, you can call the [QuerySmsTemplate](https://help.aliyun.com/document_detail/419289.html) operation to query the template review status and details. You can also [configure receipt messages](https://help.aliyun.com/document_detail/101508.html) and obtain the template review status through [TemplateSmsReport](https://help.aliyun.com/document_detail/120999.html).
//
// - China SMS templates and international/Hong Kong, Macao, and Taiwan SMS templates are not interchangeable. Apply for templates based on your business scenarios.
//
// - Only users who verify your identity - Enterprise account can apply for promotional SMS messages and international/Hong Kong, Macao, and Taiwan messages. For more information about the differences between individual and enterprise user privileges, see [Before you begin](https://help.aliyun.com/document_detail/55324.html).
//
// ### QPS limit
//
// The single-user QPS limit for this operation is 1,000 calls per second. If this limit is exceeded, the API calls are throttled, which may affect your business. Call this operation as appropriate.
//
// @param request - AddSmsTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddSmsTemplateResponse
func (client *Client) AddSmsTemplateWithOptions(request *AddSmsTemplateRequest, runtime *dara.RuntimeOptions) (_result *AddSmsTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.Remark) {
		query["Remark"] = request.Remark
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.TemplateContent) {
		query["TemplateContent"] = request.TemplateContent
	}

	if !dara.IsNil(request.TemplateName) {
		query["TemplateName"] = request.TemplateName
	}

	if !dara.IsNil(request.TemplateType) {
		query["TemplateType"] = request.TemplateType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddSmsTemplate"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddSmsTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Deprecated: OpenAPI AddSmsTemplate is deprecated, please use Dysmsapi::2017-05-25::CreateSmsTemplate instead.
//
// Summary:
//
// This operation has been discontinued.
//
// Description:
//
// - In accordance with the regulations of the Ministry of Industry and Information Technology and [carrier requirements](https://help.aliyun.com/document_detail/2806975.html), Alibaba Cloud has upgraded the template-related API features. To improve the review efficiency and approval rate of your templates, use the new operation [CreateSmsTemplate](https://help.aliyun.com/document_detail/2807431.html).
//
// - You can commit up to 100 SMS template applications per calendar day through the API. Wait at least 30 seconds between submissions. If you apply for SMS templates through the [console](https://dysms.console.aliyun.com/domestic/text/template), there is no limit on the number of submissions.
//
// - Template information submitted through the API is synchronized with the China Short Message Service (China SMS) console. For related operations on templates in the console, see [SMS templates](https://help.aliyun.com/document_detail/108085.html).
//
// - After you commit a template application, you can call the [QuerySmsTemplate](https://help.aliyun.com/document_detail/419289.html) operation to query the template review status and details. You can also [configure receipt messages](https://help.aliyun.com/document_detail/101508.html) and obtain the template review status through [TemplateSmsReport](https://help.aliyun.com/document_detail/120999.html).
//
// - China SMS templates and international/Hong Kong, Macao, and Taiwan SMS templates are not interchangeable. Apply for templates based on your business scenarios.
//
// - Only users who verify your identity - Enterprise account can apply for promotional SMS messages and international/Hong Kong, Macao, and Taiwan messages. For more information about the differences between individual and enterprise user privileges, see [Before you begin](https://help.aliyun.com/document_detail/55324.html).
//
// ### QPS limit
//
// The single-user QPS limit for this operation is 1,000 calls per second. If this limit is exceeded, the API calls are throttled, which may affect your business. Call this operation as appropriate.
//
// @param request - AddSmsTemplateRequest
//
// @return AddSmsTemplateResponse
// Deprecated
func (client *Client) AddSmsTemplate(request *AddSmsTemplateRequest) (_result *AddSmsTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddSmsTemplateResponse{}
	_body, _err := client.AddSmsTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Associates signatures with a template. When you use this template to send messages, the SMS service specifications corresponding to the template are applied to the associated signatures.
//
// @param request - AddTemplateSignRelRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddTemplateSignRelResponse
func (client *Client) AddTemplateSignRelWithOptions(request *AddTemplateSignRelRequest, runtime *dara.RuntimeOptions) (_result *AddTemplateSignRelResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.SignNames) {
		query["SignNames"] = request.SignNames
	}

	if !dara.IsNil(request.TemplateCode) {
		query["TemplateCode"] = request.TemplateCode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddTemplateSignRel"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddTemplateSignRelResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Associates signatures with a template. When you use this template to send messages, the SMS service specifications corresponding to the template are applied to the associated signatures.
//
// @param request - AddTemplateSignRelRequest
//
// @return AddTemplateSignRelResponse
func (client *Client) AddTemplateSignRel(request *AddTemplateSignRelRequest) (_result *AddTemplateSignRelResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddTemplateSignRelResponse{}
	_body, _err := client.AddTemplateSignRelWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Replaces the qualification and authorization letter for a signature.
//
// @param request - ChangeSignatureQualificationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ChangeSignatureQualificationResponse
func (client *Client) ChangeSignatureQualificationWithOptions(request *ChangeSignatureQualificationRequest, runtime *dara.RuntimeOptions) (_result *ChangeSignatureQualificationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AuthorizationLetterId) {
		query["AuthorizationLetterId"] = request.AuthorizationLetterId
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.QualificationId) {
		query["QualificationId"] = request.QualificationId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.SignatureName) {
		query["SignatureName"] = request.SignatureName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ChangeSignatureQualification"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ChangeSignatureQualificationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Replaces the qualification and authorization letter for a signature.
//
// @param request - ChangeSignatureQualificationRequest
//
// @return ChangeSignatureQualificationResponse
func (client *Client) ChangeSignatureQualification(request *ChangeSignatureQualificationRequest) (_result *ChangeSignatureQualificationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ChangeSignatureQualificationResponse{}
	_body, _err := client.ChangeSignatureQualificationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Checks whether a phone number supports card messages.
//
// Description:
//
// - Alibaba Cloud accounts that have not activated the card message service cannot call this API.
//
// - Card messages are currently in the internal invitation phase. Contact your Alibaba Cloud account manager to apply for activation or [contact Alibaba Cloud pre-sales consulting](https://help.aliyun.com/document_detail/464625.html).
//
// - Use the new operation [QueryMobilesCardSupport](~~QueryMobilesCardSupport~~) to query whether a phone number supports card messages.
//
// ### QPS limit
//
// The single-user QPS limit for this operation is 2,000 calls per second. If this limit is exceeded, the API calls are throttled, which may affect your business. Call this operation as needed.
//
// @param request - CheckMobilesCardSupportRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CheckMobilesCardSupportResponse
func (client *Client) CheckMobilesCardSupportWithOptions(request *CheckMobilesCardSupportRequest, runtime *dara.RuntimeOptions) (_result *CheckMobilesCardSupportResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Mobiles) {
		query["Mobiles"] = request.Mobiles
	}

	if !dara.IsNil(request.TemplateCode) {
		query["TemplateCode"] = request.TemplateCode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CheckMobilesCardSupport"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CheckMobilesCardSupportResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Checks whether a phone number supports card messages.
//
// Description:
//
// - Alibaba Cloud accounts that have not activated the card message service cannot call this API.
//
// - Card messages are currently in the internal invitation phase. Contact your Alibaba Cloud account manager to apply for activation or [contact Alibaba Cloud pre-sales consulting](https://help.aliyun.com/document_detail/464625.html).
//
// - Use the new operation [QueryMobilesCardSupport](~~QueryMobilesCardSupport~~) to query whether a phone number supports card messages.
//
// ### QPS limit
//
// The single-user QPS limit for this operation is 2,000 calls per second. If this limit is exceeded, the API calls are throttled, which may affect your business. Call this operation as needed.
//
// @param request - CheckMobilesCardSupportRequest
//
// @return CheckMobilesCardSupportResponse
func (client *Client) CheckMobilesCardSupport(request *CheckMobilesCardSupportRequest) (_result *CheckMobilesCardSupportResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CheckMobilesCardSupportResponse{}
	_body, _err := client.CheckMobilesCardSupportWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Reports SMS conversion rate statistics to the Alibaba Cloud SMS platform.
//
// Description:
//
// Metric description: Conversion rate = OTP conversions / OTP sends.
//
// - OTP sends: The number of verification codes sent.
//
// - OTP conversions: The number of verification codes converted (the user successfully obtains the verification code and reports it back).
//
// >The conversion rate feedback feature is somewhat intrusive to your business system. To prevent jitter from calling the conversion rate API from affecting your business logic, consider the following:
//
// >- Use an asynchronous mode (such as a queue or event-driven approach) to call the API.
//
// >- Add a degradable solution to protect your business logic (such as manual degradation or automatic degradation using a circuit breaker).
//
// @param request - ConversionDataIntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ConversionDataIntlResponse
func (client *Client) ConversionDataIntlWithOptions(request *ConversionDataIntlRequest, runtime *dara.RuntimeOptions) (_result *ConversionDataIntlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConversionRate) {
		query["ConversionRate"] = request.ConversionRate
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ReportTime) {
		query["ReportTime"] = request.ReportTime
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ConversionDataIntl"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ConversionDataIntlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Reports SMS conversion rate statistics to the Alibaba Cloud SMS platform.
//
// Description:
//
// Metric description: Conversion rate = OTP conversions / OTP sends.
//
// - OTP sends: The number of verification codes sent.
//
// - OTP conversions: The number of verification codes converted (the user successfully obtains the verification code and reports it back).
//
// >The conversion rate feedback feature is somewhat intrusive to your business system. To prevent jitter from calling the conversion rate API from affecting your business logic, consider the following:
//
// >- Use an asynchronous mode (such as a queue or event-driven approach) to call the API.
//
// >- Add a degradable solution to protect your business logic (such as manual degradation or automatic degradation using a circuit breaker).
//
// @param request - ConversionDataIntlRequest
//
// @return ConversionDataIntlResponse
func (client *Client) ConversionDataIntl(request *ConversionDataIntlRequest) (_result *ConversionDataIntlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ConversionDataIntlResponse{}
	_body, _err := client.ConversionDataIntlWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a card SMS template.
//
// Description:
//
// - Card SMS is currently in the internal invitation phase. Contact your Alibaba Cloud account manager to apply for activation, or contact [Alibaba Cloud pre-sales consultation](https://help.aliyun.com/document_detail/464625.html?spm=a2c4g.11186623.0.0.213273d4Xe6UEu#section-81n-72q-ybm).
//
// - Saves the card SMS template information, submits it to mobile phone manufacturers for review, and returns the template code.
//
// - When you use CreateCardSmsTemplate to create a card SMS template, if the template contains templatetypes or events that are not supported by a manufacturer, the template is not committed to that manufacturer for review. For more information, see [Template types supported by manufacturers](https://help.aliyun.com/document_detail/434611.html).
//
// - For more card SMS template examples, see [Card SMS template examples](https://help.aliyun.com/document_detail/435361.html).
//
// ### QPS limit
//
// The single-user QPS limit for this operation is 300 calls per second. If this limit is exceeded, the API invocations are throttled, which may affect your business. Invoke this operation as appropriate.
//
// @param tmpReq - CreateCardSmsTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateCardSmsTemplateResponse
func (client *Client) CreateCardSmsTemplateWithOptions(tmpReq *CreateCardSmsTemplateRequest, runtime *dara.RuntimeOptions) (_result *CreateCardSmsTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateCardSmsTemplateShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Template) {
		request.TemplateShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Template, dara.String("Template"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.Factorys) {
		query["Factorys"] = request.Factorys
	}

	if !dara.IsNil(request.Memo) {
		query["Memo"] = request.Memo
	}

	if !dara.IsNil(request.TemplateShrink) {
		query["Template"] = request.TemplateShrink
	}

	if !dara.IsNil(request.TemplateName) {
		query["TemplateName"] = request.TemplateName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateCardSmsTemplate"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateCardSmsTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a card SMS template.
//
// Description:
//
// - Card SMS is currently in the internal invitation phase. Contact your Alibaba Cloud account manager to apply for activation, or contact [Alibaba Cloud pre-sales consultation](https://help.aliyun.com/document_detail/464625.html?spm=a2c4g.11186623.0.0.213273d4Xe6UEu#section-81n-72q-ybm).
//
// - Saves the card SMS template information, submits it to mobile phone manufacturers for review, and returns the template code.
//
// - When you use CreateCardSmsTemplate to create a card SMS template, if the template contains templatetypes or events that are not supported by a manufacturer, the template is not committed to that manufacturer for review. For more information, see [Template types supported by manufacturers](https://help.aliyun.com/document_detail/434611.html).
//
// - For more card SMS template examples, see [Card SMS template examples](https://help.aliyun.com/document_detail/435361.html).
//
// ### QPS limit
//
// The single-user QPS limit for this operation is 300 calls per second. If this limit is exceeded, the API invocations are throttled, which may affect your business. Invoke this operation as appropriate.
//
// @param request - CreateCardSmsTemplateRequest
//
// @return CreateCardSmsTemplateResponse
func (client *Client) CreateCardSmsTemplate(request *CreateCardSmsTemplateRequest) (_result *CreateCardSmsTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateCardSmsTemplateResponse{}
	_body, _err := client.CreateCardSmsTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Manages operation orders for digital SMS signatures.
//
// Description:
//
// Creates, updates, or deletes a signature.
//
// @param tmpReq - CreateDigitalSignOrderRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDigitalSignOrderResponse
func (client *Client) CreateDigitalSignOrderWithOptions(tmpReq *CreateDigitalSignOrderRequest, runtime *dara.RuntimeOptions) (_result *CreateDigitalSignOrderResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateDigitalSignOrderShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.OrderContext) {
		request.OrderContextShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.OrderContext, dara.String("OrderContext"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.ExtendMessage) {
		query["ExtendMessage"] = request.ExtendMessage
	}

	if !dara.IsNil(request.OrderContextShrink) {
		query["OrderContext"] = request.OrderContextShrink
	}

	if !dara.IsNil(request.OrderType) {
		query["OrderType"] = request.OrderType
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.QualificationId) {
		query["QualificationId"] = request.QualificationId
	}

	if !dara.IsNil(request.QualificationVersion) {
		query["QualificationVersion"] = request.QualificationVersion
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.SignId) {
		query["SignId"] = request.SignId
	}

	if !dara.IsNil(request.SignIndustry) {
		query["SignIndustry"] = request.SignIndustry
	}

	if !dara.IsNil(request.SignName) {
		query["SignName"] = request.SignName
	}

	if !dara.IsNil(request.SignSource) {
		query["SignSource"] = request.SignSource
	}

	if !dara.IsNil(request.Submitter) {
		query["Submitter"] = request.Submitter
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDigitalSignOrder"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDigitalSignOrderResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Manages operation orders for digital SMS signatures.
//
// Description:
//
// Creates, updates, or deletes a signature.
//
// @param request - CreateDigitalSignOrderRequest
//
// @return CreateDigitalSignOrderResponse
func (client *Client) CreateDigitalSignOrder(request *CreateDigitalSignOrderRequest) (_result *CreateDigitalSignOrderResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateDigitalSignOrderResponse{}
	_body, _err := client.CreateDigitalSignOrderWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a digital SMS template.
//
// Description:
//
// Creates a digital SMS template.
//
// @param request - CreateDigitalSmsTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDigitalSmsTemplateResponse
func (client *Client) CreateDigitalSmsTemplateWithOptions(request *CreateDigitalSmsTemplateRequest, runtime *dara.RuntimeOptions) (_result *CreateDigitalSmsTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.Remark) {
		query["Remark"] = request.Remark
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.SignName) {
		query["SignName"] = request.SignName
	}

	if !dara.IsNil(request.TemplateContents) {
		query["TemplateContents"] = request.TemplateContents
	}

	if !dara.IsNil(request.TemplateName) {
		query["TemplateName"] = request.TemplateName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDigitalSmsTemplate"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDigitalSmsTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a digital SMS template.
//
// Description:
//
// Creates a digital SMS template.
//
// @param request - CreateDigitalSmsTemplateRequest
//
// @return CreateDigitalSmsTemplateResponse
func (client *Client) CreateDigitalSmsTemplate(request *CreateDigitalSmsTemplateRequest) (_result *CreateDigitalSmsTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateDigitalSmsTemplateResponse{}
	_body, _err := client.CreateDigitalSmsTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a 5G messaging asset.
//
// Description:
//
// ### Before you begin
//
// - You have upgraded a text message signature to a 5G messaging signature by calling the [UpgradeToRCSSignature](~~UpgradeToRCSSignature~~) operation.
//
// - You have obtained the OSS upload information by calling the [GetOSSInfoForUploadFile](~~GetOSSInfoForUploadFile~~) operation with the BusinessType parameter set to fcMediaSms, and uploaded the file directly to OSS. For more information, see [How to upload files to OSS](https://help.aliyun.com/document_detail/2833114.html).
//
// ### Usage notes
//
// - After you pass in the OSS key, an asset record is synchronously created and the asset code (assetCode) is returned. The format is ASSET_ followed by a timestamp and a random suffix. The review task is triggered asynchronously.
//
// - The maximum size of an image is 20 MB. Supported formats include JPG, JPEG, PNG, BMP, and GIF. The maximum size of an audio file is 20 MB. Supported formats include AMR, MP3, M4A, and AAC. The maximum size of a video file is 20 MB. Supported formats include 3GP, MP4, and WEBM. The maximum size of a thumbnail is 10 KB. Supported formats include JPG, JPEG, PNG, and BMP.
//
// - Thumbnails are optional for images, but required for audio and video files.
//
// ### Asset validity period and limits
//
// - If an asset is not used for more than one month, it expires. Expired assets do not count towards the asset quantity and storage capacity quotas.
//
// - Assets under a single signature are subject to the following limits:
//
//   - The total number of assets cannot exceed 100.
//
//   - The total size of assets cannot exceed 450 MB.
//
// ### Error codes
//
// If the call fails, the Success parameter returns false and the Code parameter returns the corresponding error code:
//
// - **ILLEGAL_PARAM**: Parameter verification failed. The Message parameter returns the specific verification error message.
//
// - **SIGN_NOT_FOUND**: The signature does not exist.
//
// - **SYSTEM_ERROR**: A system error occurred.
//
// ### QPS limit
//
// The QPS limit per user for this operation is 50. If the limit is exceeded, API calls are throttled, which may affect your services. Call the operation at a reasonable frequency.
//
// @param request - CreateRCSAssetRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateRCSAssetResponse
func (client *Client) CreateRCSAssetWithOptions(request *CreateRCSAssetRequest, runtime *dara.RuntimeOptions) (_result *CreateRCSAssetResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AssetFileOssKey) {
		query["AssetFileOssKey"] = request.AssetFileOssKey
	}

	if !dara.IsNil(request.AssetFileType) {
		query["AssetFileType"] = request.AssetFileType
	}

	if !dara.IsNil(request.SignName) {
		query["SignName"] = request.SignName
	}

	if !dara.IsNil(request.ThumbnailFileOssKey) {
		query["ThumbnailFileOssKey"] = request.ThumbnailFileOssKey
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateRCSAsset"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateRCSAssetResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a 5G messaging asset.
//
// Description:
//
// ### Before you begin
//
// - You have upgraded a text message signature to a 5G messaging signature by calling the [UpgradeToRCSSignature](~~UpgradeToRCSSignature~~) operation.
//
// - You have obtained the OSS upload information by calling the [GetOSSInfoForUploadFile](~~GetOSSInfoForUploadFile~~) operation with the BusinessType parameter set to fcMediaSms, and uploaded the file directly to OSS. For more information, see [How to upload files to OSS](https://help.aliyun.com/document_detail/2833114.html).
//
// ### Usage notes
//
// - After you pass in the OSS key, an asset record is synchronously created and the asset code (assetCode) is returned. The format is ASSET_ followed by a timestamp and a random suffix. The review task is triggered asynchronously.
//
// - The maximum size of an image is 20 MB. Supported formats include JPG, JPEG, PNG, BMP, and GIF. The maximum size of an audio file is 20 MB. Supported formats include AMR, MP3, M4A, and AAC. The maximum size of a video file is 20 MB. Supported formats include 3GP, MP4, and WEBM. The maximum size of a thumbnail is 10 KB. Supported formats include JPG, JPEG, PNG, and BMP.
//
// - Thumbnails are optional for images, but required for audio and video files.
//
// ### Asset validity period and limits
//
// - If an asset is not used for more than one month, it expires. Expired assets do not count towards the asset quantity and storage capacity quotas.
//
// - Assets under a single signature are subject to the following limits:
//
//   - The total number of assets cannot exceed 100.
//
//   - The total size of assets cannot exceed 450 MB.
//
// ### Error codes
//
// If the call fails, the Success parameter returns false and the Code parameter returns the corresponding error code:
//
// - **ILLEGAL_PARAM**: Parameter verification failed. The Message parameter returns the specific verification error message.
//
// - **SIGN_NOT_FOUND**: The signature does not exist.
//
// - **SYSTEM_ERROR**: A system error occurred.
//
// ### QPS limit
//
// The QPS limit per user for this operation is 50. If the limit is exceeded, API calls are throttled, which may affect your services. Call the operation at a reasonable frequency.
//
// @param request - CreateRCSAssetRequest
//
// @return CreateRCSAssetResponse
func (client *Client) CreateRCSAsset(request *CreateRCSAssetRequest) (_result *CreateRCSAssetResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateRCSAssetResponse{}
	_body, _err := client.CreateRCSAssetWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an asynchronous task to query the 5G compatibility of terminals.
//
// Description:
//
// Calls the CreateRCSMobileCapableTask operation to create a task that queries the 5G compatibility of terminals.
//
// ### Usage notes
//
// - The maximum QPS for the task submission operation is 5, and up to 100,000 mobile phone numbers can be submitted in a single request.
//
// - After submission, you must asynchronously poll the results by calling the QueryRCSMobileCapableTaskResult operation.
//
// - The task completes the query within a maximum of 1 hour.
//
// @param request - CreateRCSMobileCapableTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateRCSMobileCapableTaskResponse
func (client *Client) CreateRCSMobileCapableTaskWithOptions(request *CreateRCSMobileCapableTaskRequest, runtime *dara.RuntimeOptions) (_result *CreateRCSMobileCapableTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.PhoneNumbersFile) {
		query["PhoneNumbersFile"] = request.PhoneNumbersFile
	}

	if !dara.IsNil(request.SignName) {
		query["SignName"] = request.SignName
	}

	if !dara.IsNil(request.TemplateCode) {
		query["TemplateCode"] = request.TemplateCode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateRCSMobileCapableTask"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateRCSMobileCapableTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an asynchronous task to query the 5G compatibility of terminals.
//
// Description:
//
// Calls the CreateRCSMobileCapableTask operation to create a task that queries the 5G compatibility of terminals.
//
// ### Usage notes
//
// - The maximum QPS for the task submission operation is 5, and up to 100,000 mobile phone numbers can be submitted in a single request.
//
// - After submission, you must asynchronously poll the results by calling the QueryRCSMobileCapableTaskResult operation.
//
// - The task completes the query within a maximum of 1 hour.
//
// @param request - CreateRCSMobileCapableTaskRequest
//
// @return CreateRCSMobileCapableTaskResponse
func (client *Client) CreateRCSMobileCapableTask(request *CreateRCSMobileCapableTaskRequest) (_result *CreateRCSMobileCapableTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateRCSMobileCapableTaskResponse{}
	_body, _err := client.CreateRCSMobileCapableTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a 5G message template.
//
// Description:
//
// ## Before you begin
//
// You have upgraded a text message signature to a 5G message signature by calling the [UpgradeToRCSSignature](~~UpgradeToRCSSignature~~) operation.
//
// ## Usage notes
//
// After a template is created and submitted, it must be reviewed. You can use the template to send messages only after it passes the review. The TemplateCode returned after a successful creation can be used as an input parameter for the [SendRCS](~~SendRCS~~) and [SendRCSReply](~~SendRCSReply~~) operations to send messages. The template variable rules specified in TemplateRule must correspond one-to-one with the variables in the template content.
//
// ## QPS limit
//
// The QPS limit for a single user is 50 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate.
//
// @param request - CreateRCSTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateRCSTemplateResponse
func (client *Client) CreateRCSTemplateWithOptions(request *CreateRCSTemplateRequest, runtime *dara.RuntimeOptions) (_result *CreateRCSTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RelatedSignNames) {
		query["RelatedSignNames"] = request.RelatedSignNames
	}

	if !dara.IsNil(request.TemplateContent) {
		query["TemplateContent"] = request.TemplateContent
	}

	if !dara.IsNil(request.TemplateFormat) {
		query["TemplateFormat"] = request.TemplateFormat
	}

	if !dara.IsNil(request.TemplateMenu) {
		query["TemplateMenu"] = request.TemplateMenu
	}

	if !dara.IsNil(request.TemplateName) {
		query["TemplateName"] = request.TemplateName
	}

	if !dara.IsNil(request.TemplateRule) {
		query["TemplateRule"] = request.TemplateRule
	}

	if !dara.IsNil(request.TemplateType) {
		query["TemplateType"] = request.TemplateType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateRCSTemplate"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateRCSTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a 5G message template.
//
// Description:
//
// ## Before you begin
//
// You have upgraded a text message signature to a 5G message signature by calling the [UpgradeToRCSSignature](~~UpgradeToRCSSignature~~) operation.
//
// ## Usage notes
//
// After a template is created and submitted, it must be reviewed. You can use the template to send messages only after it passes the review. The TemplateCode returned after a successful creation can be used as an input parameter for the [SendRCS](~~SendRCS~~) and [SendRCSReply](~~SendRCSReply~~) operations to send messages. The template variable rules specified in TemplateRule must correspond one-to-one with the variables in the template content.
//
// ## QPS limit
//
// The QPS limit for a single user is 50 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate.
//
// @param request - CreateRCSTemplateRequest
//
// @return CreateRCSTemplateResponse
func (client *Client) CreateRCSTemplate(request *CreateRCSTemplateRequest) (_result *CreateRCSTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateRCSTemplateResponse{}
	_body, _err := client.CreateRCSTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 创建短链
//
// @param request - CreateSmartShortUrlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateSmartShortUrlResponse
func (client *Client) CreateSmartShortUrlWithOptions(request *CreateSmartShortUrlRequest, runtime *dara.RuntimeOptions) (_result *CreateSmartShortUrlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OutId) {
		query["OutId"] = request.OutId
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PhoneNumbers) {
		query["PhoneNumbers"] = request.PhoneNumbers
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.SourceUrl) {
		query["SourceUrl"] = request.SourceUrl
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateSmartShortUrl"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateSmartShortUrlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 创建短链
//
// @param request - CreateSmartShortUrlRequest
//
// @return CreateSmartShortUrlResponse
func (client *Client) CreateSmartShortUrl(request *CreateSmartShortUrlRequest) (_result *CreateSmartShortUrlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateSmartShortUrlResponse{}
	_body, _err := client.CreateSmartShortUrlWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an APP-ICP filing entity. Scenarios: ICP filing information must be uploaded when the signature source is APP. The signature source online APP is no longer supported.
//
// Description:
//
// <notice>The signature source **Released APP*	- is no longer supported.</notice>
//
// If you select Released APP as the signature source, you must upload an ICP filing screenshot.
//
// @param request - CreateSmsAppIcpRecordRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateSmsAppIcpRecordResponse
func (client *Client) CreateSmsAppIcpRecordWithOptions(request *CreateSmsAppIcpRecordRequest, runtime *dara.RuntimeOptions) (_result *CreateSmsAppIcpRecordResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppApprovalDate) {
		query["AppApprovalDate"] = request.AppApprovalDate
	}

	if !dara.IsNil(request.AppIcpLicenseNumber) {
		query["AppIcpLicenseNumber"] = request.AppIcpLicenseNumber
	}

	if !dara.IsNil(request.AppIcpRecordPic) {
		query["AppIcpRecordPic"] = request.AppIcpRecordPic
	}

	if !dara.IsNil(request.AppPrincipalUnitName) {
		query["AppPrincipalUnitName"] = request.AppPrincipalUnitName
	}

	if !dara.IsNil(request.AppRuntimePic) {
		query["AppRuntimePic"] = request.AppRuntimePic
	}

	if !dara.IsNil(request.AppServiceName) {
		query["AppServiceName"] = request.AppServiceName
	}

	if !dara.IsNil(request.AppStoreDownloadPic) {
		query["AppStoreDownloadPic"] = request.AppStoreDownloadPic
	}

	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateSmsAppIcpRecord"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateSmsAppIcpRecordResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an APP-ICP filing entity. Scenarios: ICP filing information must be uploaded when the signature source is APP. The signature source online APP is no longer supported.
//
// Description:
//
// <notice>The signature source **Released APP*	- is no longer supported.</notice>
//
// If you select Released APP as the signature source, you must upload an ICP filing screenshot.
//
// @param request - CreateSmsAppIcpRecordRequest
//
// @return CreateSmsAppIcpRecordResponse
func (client *Client) CreateSmsAppIcpRecord(request *CreateSmsAppIcpRecordRequest) (_result *CreateSmsAppIcpRecordResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateSmsAppIcpRecordResponse{}
	_body, _err := client.CreateSmsAppIcpRecordWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an authorization letter. If the qualification is applied for third-party use or the signature involves third-party rights, you must obtain third-party authorization and create an authorization letter before submitting the application.
//
// Description:
//
// - Before you begin, read the [Authorization letter specifications](https://help.aliyun.com/document_detail/56741.html), download the [authorization letter template](https://help-static-aliyun-doc.aliyuncs.com/file-manage-files/zh-CN/20250414/bvpcmo/%E6%8E%88%E6%9D%83%E5%A7%94%E6%89%98%E4%B9%A6%E6%A8%A1%E7%89%88.doc), fill in the template according to the specifications, stamp it, and upload it.
//
// - The authorization letter you create can be used when you apply for SMS qualifications or SMS signatures. If your qualification or signature involves third-party use, you must create and submit an authorization letter.
//
// - After creating an authorization letter, you can call [QuerySmsAuthorizationLetter](~~QuerySmsAuthorizationLetter~~) to query the details of the created authorization letter. Authorization letter information created through the API is synchronized to the Short Message Service console.
//
// @param tmpReq - CreateSmsAuthorizationLetterRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateSmsAuthorizationLetterResponse
func (client *Client) CreateSmsAuthorizationLetterWithOptions(tmpReq *CreateSmsAuthorizationLetterRequest, runtime *dara.RuntimeOptions) (_result *CreateSmsAuthorizationLetterResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateSmsAuthorizationLetterShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.SignList) {
		request.SignListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.SignList, dara.String("SignList"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.Authorization) {
		query["Authorization"] = request.Authorization
	}

	if !dara.IsNil(request.AuthorizationLetterExpDate) {
		query["AuthorizationLetterExpDate"] = request.AuthorizationLetterExpDate
	}

	if !dara.IsNil(request.AuthorizationLetterName) {
		query["AuthorizationLetterName"] = request.AuthorizationLetterName
	}

	if !dara.IsNil(request.AuthorizationLetterPic) {
		query["AuthorizationLetterPic"] = request.AuthorizationLetterPic
	}

	if !dara.IsNil(request.OrganizationCode) {
		query["OrganizationCode"] = request.OrganizationCode
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ProxyAuthorization) {
		query["ProxyAuthorization"] = request.ProxyAuthorization
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.SignListShrink) {
		query["SignList"] = request.SignListShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateSmsAuthorizationLetter"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateSmsAuthorizationLetterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an authorization letter. If the qualification is applied for third-party use or the signature involves third-party rights, you must obtain third-party authorization and create an authorization letter before submitting the application.
//
// Description:
//
// - Before you begin, read the [Authorization letter specifications](https://help.aliyun.com/document_detail/56741.html), download the [authorization letter template](https://help-static-aliyun-doc.aliyuncs.com/file-manage-files/zh-CN/20250414/bvpcmo/%E6%8E%88%E6%9D%83%E5%A7%94%E6%89%98%E4%B9%A6%E6%A8%A1%E7%89%88.doc), fill in the template according to the specifications, stamp it, and upload it.
//
// - The authorization letter you create can be used when you apply for SMS qualifications or SMS signatures. If your qualification or signature involves third-party use, you must create and submit an authorization letter.
//
// - After creating an authorization letter, you can call [QuerySmsAuthorizationLetter](~~QuerySmsAuthorizationLetter~~) to query the details of the created authorization letter. Authorization letter information created through the API is synchronized to the Short Message Service console.
//
// @param request - CreateSmsAuthorizationLetterRequest
//
// @return CreateSmsAuthorizationLetterResponse
func (client *Client) CreateSmsAuthorizationLetter(request *CreateSmsAuthorizationLetterRequest) (_result *CreateSmsAuthorizationLetterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateSmsAuthorizationLetterResponse{}
	_body, _err := client.CreateSmsAuthorizationLetterWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a text message signature. A text message signature identifies the sender of a text message. Before you send text messages, you must apply for a signature and a template. The system adds the approved signature to the beginning of the message content and sends it to the recipient along with the content.
//
// Description:
//
// - For details about the changes between the new and original API operations, see [Announcement on updating the signature and template API operations of Short Message Service](https://help.aliyun.com/document_detail/2806975.html).
//
// - Users who verify your identity - Individual account can apply for one formal signature per natural day under the same Alibaba Cloud account. Users who verify your identity - Enterprise account currently have no limits. For details about the differences in benefits between individual and enterprise users, see [Usage notes](https://help.aliyun.com/document_detail/55324.html).
//
// - Read the [Signature specifications](https://help.aliyun.com/document_detail/108076.html) to understand the specific review specifications for text message signatures.
//
// - Signature information applied through the API operation undergoes synchronization in the Short Message Service console. For console Related operations, see [Text message signatures](https://help.aliyun.com/document_detail/108073.html).
//
// - After committing a signature application, you can call the [GetSmsSign](https://help.aliyun.com/document_detail/2807429.html) API operation to query the review status and details of the signature. You can also [configure receipt messages](https://help.aliyun.com/document_detail/101508.html) to obtain the review status messages of the signature through [SignSmsReport](https://help.aliyun.com/document_detail/120998.html).
//
// @param tmpReq - CreateSmsSignRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateSmsSignResponse
func (client *Client) CreateSmsSignWithOptions(tmpReq *CreateSmsSignRequest, runtime *dara.RuntimeOptions) (_result *CreateSmsSignResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateSmsSignShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.MoreData) {
		request.MoreDataShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.MoreData, dara.String("MoreData"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppIcpRecordId) {
		query["AppIcpRecordId"] = request.AppIcpRecordId
	}

	if !dara.IsNil(request.ApplySceneContent) {
		query["ApplySceneContent"] = request.ApplySceneContent
	}

	if !dara.IsNil(request.AuthorizationLetterId) {
		query["AuthorizationLetterId"] = request.AuthorizationLetterId
	}

	if !dara.IsNil(request.MoreDataShrink) {
		query["MoreData"] = request.MoreDataShrink
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.QualificationId) {
		query["QualificationId"] = request.QualificationId
	}

	if !dara.IsNil(request.Remark) {
		query["Remark"] = request.Remark
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.SignName) {
		query["SignName"] = request.SignName
	}

	if !dara.IsNil(request.SignSource) {
		query["SignSource"] = request.SignSource
	}

	if !dara.IsNil(request.SignType) {
		query["SignType"] = request.SignType
	}

	if !dara.IsNil(request.ThirdParty) {
		query["ThirdParty"] = request.ThirdParty
	}

	if !dara.IsNil(request.TrademarkId) {
		query["TrademarkId"] = request.TrademarkId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateSmsSign"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateSmsSignResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a text message signature. A text message signature identifies the sender of a text message. Before you send text messages, you must apply for a signature and a template. The system adds the approved signature to the beginning of the message content and sends it to the recipient along with the content.
//
// Description:
//
// - For details about the changes between the new and original API operations, see [Announcement on updating the signature and template API operations of Short Message Service](https://help.aliyun.com/document_detail/2806975.html).
//
// - Users who verify your identity - Individual account can apply for one formal signature per natural day under the same Alibaba Cloud account. Users who verify your identity - Enterprise account currently have no limits. For details about the differences in benefits between individual and enterprise users, see [Usage notes](https://help.aliyun.com/document_detail/55324.html).
//
// - Read the [Signature specifications](https://help.aliyun.com/document_detail/108076.html) to understand the specific review specifications for text message signatures.
//
// - Signature information applied through the API operation undergoes synchronization in the Short Message Service console. For console Related operations, see [Text message signatures](https://help.aliyun.com/document_detail/108073.html).
//
// - After committing a signature application, you can call the [GetSmsSign](https://help.aliyun.com/document_detail/2807429.html) API operation to query the review status and details of the signature. You can also [configure receipt messages](https://help.aliyun.com/document_detail/101508.html) to obtain the review status messages of the signature through [SignSmsReport](https://help.aliyun.com/document_detail/120998.html).
//
// @param request - CreateSmsSignRequest
//
// @return CreateSmsSignResponse
func (client *Client) CreateSmsSign(request *CreateSmsSignRequest) (_result *CreateSmsSignResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateSmsSignResponse{}
	_body, _err := client.CreateSmsSignWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// An SMS template defines the content that recipients receive, including variables and template body. You can apply for verification code, notification, or promotional SMS templates based on your business needs. SMS messages can be sent only after the template is approved.
//
// Description:
//
// - For details about the changes between the new and original operations, see [Announcement on updating signature and template operations for Short Message Service](https://help.aliyun.com/document_detail/2806975.html).
//
// - When applying for SMS templates through the API, allow at least 30 seconds between consecutive requests.
//
// - Templates applied through the API are synchronized to the Short Message Service console in synchronization. For console-based operations on templates, see [SMS templates](https://help.aliyun.com/document_detail/108085.html). For related operations on templates in the console, see [SMS templates](https://help.aliyun.com/document_detail/108085.html).
//
// - After you submit a template application, you can call the [GetSmsTemplate](https://help.aliyun.com/document_detail/2807433.html) operation to query the template review status and details. You can also [configure receipt messages](https://help.aliyun.com/document_detail/101508.html) and use [TemplateSmsReport](https://help.aliyun.com/document_detail/120999.html) to obtain the template review status.
//
// - China mainland SMS templates and international/Hong Kong (China), Macao (China), and Taiwan (China) SMS templates are not interchangeable. Apply for templates based on your business scenarios.
//
// - Only users that have completed verify your identity - Enterprise account can apply for promotional SMS and international/Hong Kong (China), Macao (China), and Taiwan (China) messages. For differences between individual and enterprise user privileges, see [Usage notes](https://help.aliyun.com/document_detail/55324.html).
//
// @param tmpReq - CreateSmsTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateSmsTemplateResponse
func (client *Client) CreateSmsTemplateWithOptions(tmpReq *CreateSmsTemplateRequest, runtime *dara.RuntimeOptions) (_result *CreateSmsTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateSmsTemplateShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.MoreData) {
		request.MoreDataShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.MoreData, dara.String("MoreData"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplySceneContent) {
		query["ApplySceneContent"] = request.ApplySceneContent
	}

	if !dara.IsNil(request.IntlType) {
		query["IntlType"] = request.IntlType
	}

	if !dara.IsNil(request.MoreDataShrink) {
		query["MoreData"] = request.MoreDataShrink
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.RelatedSignName) {
		query["RelatedSignName"] = request.RelatedSignName
	}

	if !dara.IsNil(request.Remark) {
		query["Remark"] = request.Remark
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.SaleSkuCode) {
		query["SaleSkuCode"] = request.SaleSkuCode
	}

	if !dara.IsNil(request.TemplateContent) {
		query["TemplateContent"] = request.TemplateContent
	}

	if !dara.IsNil(request.TemplateName) {
		query["TemplateName"] = request.TemplateName
	}

	if !dara.IsNil(request.TemplateRule) {
		query["TemplateRule"] = request.TemplateRule
	}

	if !dara.IsNil(request.TemplateType) {
		query["TemplateType"] = request.TemplateType
	}

	if !dara.IsNil(request.TrafficDriving) {
		query["TrafficDriving"] = request.TrafficDriving
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateSmsTemplate"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateSmsTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// An SMS template defines the content that recipients receive, including variables and template body. You can apply for verification code, notification, or promotional SMS templates based on your business needs. SMS messages can be sent only after the template is approved.
//
// Description:
//
// - For details about the changes between the new and original operations, see [Announcement on updating signature and template operations for Short Message Service](https://help.aliyun.com/document_detail/2806975.html).
//
// - When applying for SMS templates through the API, allow at least 30 seconds between consecutive requests.
//
// - Templates applied through the API are synchronized to the Short Message Service console in synchronization. For console-based operations on templates, see [SMS templates](https://help.aliyun.com/document_detail/108085.html). For related operations on templates in the console, see [SMS templates](https://help.aliyun.com/document_detail/108085.html).
//
// - After you submit a template application, you can call the [GetSmsTemplate](https://help.aliyun.com/document_detail/2807433.html) operation to query the template review status and details. You can also [configure receipt messages](https://help.aliyun.com/document_detail/101508.html) and use [TemplateSmsReport](https://help.aliyun.com/document_detail/120999.html) to obtain the template review status.
//
// - China mainland SMS templates and international/Hong Kong (China), Macao (China), and Taiwan (China) SMS templates are not interchangeable. Apply for templates based on your business scenarios.
//
// - Only users that have completed verify your identity - Enterprise account can apply for promotional SMS and international/Hong Kong (China), Macao (China), and Taiwan (China) messages. For differences between individual and enterprise user privileges, see [Usage notes](https://help.aliyun.com/document_detail/55324.html).
//
// @param request - CreateSmsTemplateRequest
//
// @return CreateSmsTemplateResponse
func (client *Client) CreateSmsTemplate(request *CreateSmsTemplateRequest) (_result *CreateSmsTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateSmsTemplateResponse{}
	_body, _err := client.CreateSmsTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a trademark entity. Scenarios: Upload trademark information when the signature source is set to trademark.
//
// Description:
//
// The trademark must be searchable on the China Trademark Office website of the National Intellectual Property Administration, and the trademark owner must match the enterprise name.
//
// @param request - CreateSmsTrademarkRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateSmsTrademarkResponse
func (client *Client) CreateSmsTrademarkWithOptions(request *CreateSmsTrademarkRequest, runtime *dara.RuntimeOptions) (_result *CreateSmsTrademarkResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.TrademarkApplicantName) {
		query["TrademarkApplicantName"] = request.TrademarkApplicantName
	}

	if !dara.IsNil(request.TrademarkEffExpDate) {
		query["TrademarkEffExpDate"] = request.TrademarkEffExpDate
	}

	if !dara.IsNil(request.TrademarkName) {
		query["TrademarkName"] = request.TrademarkName
	}

	if !dara.IsNil(request.TrademarkPic) {
		query["TrademarkPic"] = request.TrademarkPic
	}

	if !dara.IsNil(request.TrademarkRegistrationNumber) {
		query["TrademarkRegistrationNumber"] = request.TrademarkRegistrationNumber
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateSmsTrademark"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateSmsTrademarkResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a trademark entity. Scenarios: Upload trademark information when the signature source is set to trademark.
//
// Description:
//
// The trademark must be searchable on the China Trademark Office website of the National Intellectual Property Administration, and the trademark owner must match the enterprise name.
//
// @param request - CreateSmsTrademarkRequest
//
// @return CreateSmsTrademarkResponse
func (client *Client) CreateSmsTrademark(request *CreateSmsTrademarkRequest) (_result *CreateSmsTrademarkResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateSmsTrademarkResponse{}
	_body, _err := client.CreateSmsTrademarkWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 删除验证码签名
//
// @param request - DeleteExtCodeSignRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteExtCodeSignResponse
func (client *Client) DeleteExtCodeSignWithOptions(request *DeleteExtCodeSignRequest, runtime *dara.RuntimeOptions) (_result *DeleteExtCodeSignResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ExtCode) {
		query["ExtCode"] = request.ExtCode
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.SignName) {
		query["SignName"] = request.SignName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteExtCodeSign"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteExtCodeSignResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 删除验证码签名
//
// @param request - DeleteExtCodeSignRequest
//
// @return DeleteExtCodeSignResponse
func (client *Client) DeleteExtCodeSign(request *DeleteExtCodeSignRequest) (_result *DeleteExtCodeSignResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteExtCodeSignResponse{}
	_body, _err := client.DeleteExtCodeSignWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a 5G message asset.
//
// Description:
//
// ### Before you begin
//
// You have uploaded a 5G message asset by calling the [CreateRCSAsset](~~CreateRCSAsset~~) operation.
//
// ### Usage notes
//
// - Synchronously marks the asset as deleted and asynchronously triggers the vendor to clean up files.
//
// - Deleted assets cannot be recovered. If you attempt to delete an already deleted asset, an error is returned.
//
// ### Error codes
//
// If the call fails, Success returns false and Code returns the corresponding error code:
//
// - **ILLEGAL_PARAM**: Parameter verification failed. The specific error message is returned in Message.
//
// - **ASSET_NOT_FOUND**: The asset does not exist.
//
// - **ASSET_ALREADY_DELETED**: The asset is already deleted.
//
// - **SYSTEM_ERROR**: A system error occurred.
//
// ### QPS limit
//
// The queries per second (QPS) limit for a single user is 50 calls per second. If the limit is exceeded, API calls are throttled, which may affect your services. Make API calls within the limit.
//
// @param request - DeleteRCSAssetRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteRCSAssetResponse
func (client *Client) DeleteRCSAssetWithOptions(request *DeleteRCSAssetRequest, runtime *dara.RuntimeOptions) (_result *DeleteRCSAssetResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AssetCode) {
		query["AssetCode"] = request.AssetCode
	}

	if !dara.IsNil(request.SignName) {
		query["SignName"] = request.SignName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteRCSAsset"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteRCSAssetResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a 5G message asset.
//
// Description:
//
// ### Before you begin
//
// You have uploaded a 5G message asset by calling the [CreateRCSAsset](~~CreateRCSAsset~~) operation.
//
// ### Usage notes
//
// - Synchronously marks the asset as deleted and asynchronously triggers the vendor to clean up files.
//
// - Deleted assets cannot be recovered. If you attempt to delete an already deleted asset, an error is returned.
//
// ### Error codes
//
// If the call fails, Success returns false and Code returns the corresponding error code:
//
// - **ILLEGAL_PARAM**: Parameter verification failed. The specific error message is returned in Message.
//
// - **ASSET_NOT_FOUND**: The asset does not exist.
//
// - **ASSET_ALREADY_DELETED**: The asset is already deleted.
//
// - **SYSTEM_ERROR**: A system error occurred.
//
// ### QPS limit
//
// The queries per second (QPS) limit for a single user is 50 calls per second. If the limit is exceeded, API calls are throttled, which may affect your services. Make API calls within the limit.
//
// @param request - DeleteRCSAssetRequest
//
// @return DeleteRCSAssetResponse
func (client *Client) DeleteRCSAsset(request *DeleteRCSAssetRequest) (_result *DeleteRCSAssetResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteRCSAssetResponse{}
	_body, _err := client.DeleteRCSAssetWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a short URL. After deletion, the short URL becomes unusable and cannot be restored to the original URL.
//
// Description:
//
//	Notice: Short Message Service (SMS) does not currently support this operation.
//
// ### QPS limit
//
// The single-user QPS limit for this operation is 100 calls per second. If this limit is exceeded, the API calls are throttled, which may affect your business. Call this operation appropriately.
//
// @param request - DeleteShortUrlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteShortUrlResponse
func (client *Client) DeleteShortUrlWithOptions(request *DeleteShortUrlRequest, runtime *dara.RuntimeOptions) (_result *DeleteShortUrlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.SourceUrl) {
		body["SourceUrl"] = request.SourceUrl
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteShortUrl"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteShortUrlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a short URL. After deletion, the short URL becomes unusable and cannot be restored to the original URL.
//
// Description:
//
//	Notice: Short Message Service (SMS) does not currently support this operation.
//
// ### QPS limit
//
// The single-user QPS limit for this operation is 100 calls per second. If this limit is exceeded, the API calls are throttled, which may affect your business. Call this operation appropriately.
//
// @param request - DeleteShortUrlRequest
//
// @return DeleteShortUrlResponse
func (client *Client) DeleteShortUrl(request *DeleteShortUrlRequest) (_result *DeleteShortUrlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteShortUrlResponse{}
	_body, _err := client.DeleteShortUrlWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an SMS qualification that is no longer needed.
//
// Description:
//
//	Warning: A deleted qualification cannot be recovered and cannot be selected when you apply for signatures later. Proceed with caution.
//
// - Qualifications under review cannot be modified or deleted. You can withdraw the application on the Short Message Service [console](https://dysms.console.aliyun.com/domestic/text/qualification) before performing the operation.
//
// - An approved qualification that is already bound to a signature cannot be deleted.
//
// - A rejected qualification can be resubmitted for review after you [update the qualification information](~~UpdateSmsQualification~~).
//
// @param request - DeleteSmsQualificationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteSmsQualificationResponse
func (client *Client) DeleteSmsQualificationWithOptions(request *DeleteSmsQualificationRequest, runtime *dara.RuntimeOptions) (_result *DeleteSmsQualificationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OrderId) {
		query["OrderId"] = request.OrderId
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.QualificationGroupId) {
		query["QualificationGroupId"] = request.QualificationGroupId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteSmsQualification"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteSmsQualificationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an SMS qualification that is no longer needed.
//
// Description:
//
//	Warning: A deleted qualification cannot be recovered and cannot be selected when you apply for signatures later. Proceed with caution.
//
// - Qualifications under review cannot be modified or deleted. You can withdraw the application on the Short Message Service [console](https://dysms.console.aliyun.com/domestic/text/qualification) before performing the operation.
//
// - An approved qualification that is already bound to a signature cannot be deleted.
//
// - A rejected qualification can be resubmitted for review after you [update the qualification information](~~UpdateSmsQualification~~).
//
// @param request - DeleteSmsQualificationRequest
//
// @return DeleteSmsQualificationResponse
func (client *Client) DeleteSmsQualification(request *DeleteSmsQualificationRequest) (_result *DeleteSmsQualificationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteSmsQualificationResponse{}
	_body, _err := client.DeleteSmsQualificationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an SMS signature that is no longer needed.
//
// Description:
//
// - You can delete signatures that have been withdrawn, failed the review, or passed the review. Signatures that are under review cannot be deleted.
//
// - Deleted SMS signatures cannot be recovered, and the deleted signature can no longer be used to send messages. Proceed with caution.
//
// - Signature deletions performed through this API are subject to synchronization with the China Short Message Service console. For related operations on templates in the console, see [SMS signatures](https://help.aliyun.com/document_detail/108073.html).
//
// @param request - DeleteSmsSignRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteSmsSignResponse
func (client *Client) DeleteSmsSignWithOptions(request *DeleteSmsSignRequest, runtime *dara.RuntimeOptions) (_result *DeleteSmsSignResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.SignName) {
		query["SignName"] = request.SignName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteSmsSign"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteSmsSignResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an SMS signature that is no longer needed.
//
// Description:
//
// - You can delete signatures that have been withdrawn, failed the review, or passed the review. Signatures that are under review cannot be deleted.
//
// - Deleted SMS signatures cannot be recovered, and the deleted signature can no longer be used to send messages. Proceed with caution.
//
// - Signature deletions performed through this API are subject to synchronization with the China Short Message Service console. For related operations on templates in the console, see [SMS signatures](https://help.aliyun.com/document_detail/108073.html).
//
// @param request - DeleteSmsSignRequest
//
// @return DeleteSmsSignResponse
func (client *Client) DeleteSmsSign(request *DeleteSmsSignRequest) (_result *DeleteSmsSignResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteSmsSignResponse{}
	_body, _err := client.DeleteSmsSignWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an SMS template that is no longer needed.
//
// Description:
//
// - You can delete templates that are withdrawn, rejected, or approved. Templates that are under review cannot be deleted.
//
// - Deleted SMS templates cannot be recovered, and the deleted template can no longer be used to send messages. Proceed with caution.
//
// - Deleting a template through this API operation is synchronized to the Short Message Service (SMS) console. For information about template-related operations in the console, see [SMS templates](https://help.aliyun.com/document_detail/108085.html).
//
// ### QPS limit
//
// The single-user QPS limit for this API is 1,000 calls per second. If this limit is exceeded, throttling is triggered, which may affect your business. Call this operation as appropriate.
//
// @param request - DeleteSmsTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteSmsTemplateResponse
func (client *Client) DeleteSmsTemplateWithOptions(request *DeleteSmsTemplateRequest, runtime *dara.RuntimeOptions) (_result *DeleteSmsTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.TemplateCode) {
		query["TemplateCode"] = request.TemplateCode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteSmsTemplate"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteSmsTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an SMS template that is no longer needed.
//
// Description:
//
// - You can delete templates that are withdrawn, rejected, or approved. Templates that are under review cannot be deleted.
//
// - Deleted SMS templates cannot be recovered, and the deleted template can no longer be used to send messages. Proceed with caution.
//
// - Deleting a template through this API operation is synchronized to the Short Message Service (SMS) console. For information about template-related operations in the console, see [SMS templates](https://help.aliyun.com/document_detail/108085.html).
//
// ### QPS limit
//
// The single-user QPS limit for this API is 1,000 calls per second. If this limit is exceeded, throttling is triggered, which may affect your business. Call this operation as appropriate.
//
// @param request - DeleteSmsTemplateRequest
//
// @return DeleteSmsTemplateResponse
func (client *Client) DeleteSmsTemplate(request *DeleteSmsTemplateRequest) (_result *DeleteSmsTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteSmsTemplateResponse{}
	_body, _err := client.DeleteSmsTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Dissociates signatures from a template. After the dissociation, the SMS service specifications associated with the signatures no longer apply when the template is used to send messages.
//
// @param request - DeleteTemplateSignRelRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteTemplateSignRelResponse
func (client *Client) DeleteTemplateSignRelWithOptions(request *DeleteTemplateSignRelRequest, runtime *dara.RuntimeOptions) (_result *DeleteTemplateSignRelResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.SignNames) {
		query["SignNames"] = request.SignNames
	}

	if !dara.IsNil(request.TemplateCode) {
		query["TemplateCode"] = request.TemplateCode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteTemplateSignRel"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteTemplateSignRelResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Dissociates signatures from a template. After the dissociation, the SMS service specifications associated with the signatures no longer apply when the template is used to send messages.
//
// @param request - DeleteTemplateSignRelRequest
//
// @return DeleteTemplateSignRelResponse
func (client *Client) DeleteTemplateSignRel(request *DeleteTemplateSignRelRequest) (_result *DeleteTemplateSignRelResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteTemplateSignRelResponse{}
	_body, _err := client.DeleteTemplateSignRelWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the sending records and sending status of card SMS messages for a single phone number.
//
// @param request - GetCardSmsDetailsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetCardSmsDetailsResponse
func (client *Client) GetCardSmsDetailsWithOptions(request *GetCardSmsDetailsRequest, runtime *dara.RuntimeOptions) (_result *GetCardSmsDetailsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BizCardId) {
		query["BizCardId"] = request.BizCardId
	}

	if !dara.IsNil(request.BizDigitId) {
		query["BizDigitId"] = request.BizDigitId
	}

	if !dara.IsNil(request.BizSmsId) {
		query["BizSmsId"] = request.BizSmsId
	}

	if !dara.IsNil(request.CurrentPage) {
		query["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.PhoneNumber) {
		query["PhoneNumber"] = request.PhoneNumber
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.SendDate) {
		query["SendDate"] = request.SendDate
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetCardSmsDetails"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetCardSmsDetailsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the sending records and sending status of card SMS messages for a single phone number.
//
// @param request - GetCardSmsDetailsRequest
//
// @return GetCardSmsDetailsResponse
func (client *Client) GetCardSmsDetails(request *GetCardSmsDetailsRequest) (_result *GetCardSmsDetailsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetCardSmsDetailsResponse{}
	_body, _err := client.GetCardSmsDetailsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the short link for a card message.
//
// Description:
//
// - Card messages are currently in the internal invitation phase. Contact your Alibaba Cloud account manager to apply for activation or contact [Alibaba Cloud pre-sales consultation](https://help.aliyun.com/document_detail/464625.html?spm=a2c4g.11186623.0.0.213273d4Xe6UEu#section-81n-72q-ybm).
//
// ### QPS limits
//
// - The QPS limit for a single user calling this API operation is 1,000 calls per second. If the limit is exceeded, API calls are throttled, which may affect your services. Call this API operation at a reasonable frequency.
//
// @param request - GetCardSmsLinkRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetCardSmsLinkResponse
func (client *Client) GetCardSmsLinkWithOptions(request *GetCardSmsLinkRequest, runtime *dara.RuntimeOptions) (_result *GetCardSmsLinkResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CardCodeType) {
		query["CardCodeType"] = request.CardCodeType
	}

	if !dara.IsNil(request.CardLinkType) {
		query["CardLinkType"] = request.CardLinkType
	}

	if !dara.IsNil(request.CardTemplateCode) {
		query["CardTemplateCode"] = request.CardTemplateCode
	}

	if !dara.IsNil(request.CardTemplateParamJson) {
		query["CardTemplateParamJson"] = request.CardTemplateParamJson
	}

	if !dara.IsNil(request.CustomShortCodeJson) {
		query["CustomShortCodeJson"] = request.CustomShortCodeJson
	}

	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
	}

	if !dara.IsNil(request.OutId) {
		query["OutId"] = request.OutId
	}

	if !dara.IsNil(request.PhoneNumberJson) {
		query["PhoneNumberJson"] = request.PhoneNumberJson
	}

	if !dara.IsNil(request.SignNameJson) {
		query["SignNameJson"] = request.SignNameJson
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetCardSmsLink"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetCardSmsLinkResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the short link for a card message.
//
// Description:
//
// - Card messages are currently in the internal invitation phase. Contact your Alibaba Cloud account manager to apply for activation or contact [Alibaba Cloud pre-sales consultation](https://help.aliyun.com/document_detail/464625.html?spm=a2c4g.11186623.0.0.213273d4Xe6UEu#section-81n-72q-ybm).
//
// ### QPS limits
//
// - The QPS limit for a single user calling this API operation is 1,000 calls per second. If the limit is exceeded, API calls are throttled, which may affect your services. Call this API operation at a reasonable frequency.
//
// @param request - GetCardSmsLinkRequest
//
// @return GetCardSmsLinkResponse
func (client *Client) GetCardSmsLink(request *GetCardSmsLinkRequest) (_result *GetCardSmsLinkResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetCardSmsLinkResponse{}
	_body, _err := client.GetCardSmsLinkWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Converts images and videos uploaded by users to the card message OSS storage into resource data for unified management, and returns resource IDs that users can manage on their own.
//
// Description:
//
// ### QPS limit
//
// The single-user QPS limit for this operation is 300 calls per second. If this limit is exceeded, the API calls are throttled, which may affect your business. Call this operation as appropriate.
//
// @param request - GetMediaResourceIdRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetMediaResourceIdResponse
func (client *Client) GetMediaResourceIdWithOptions(request *GetMediaResourceIdRequest, runtime *dara.RuntimeOptions) (_result *GetMediaResourceIdResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ExtendInfo) {
		query["ExtendInfo"] = request.ExtendInfo
	}

	if !dara.IsNil(request.FileSize) {
		query["FileSize"] = request.FileSize
	}

	if !dara.IsNil(request.Memo) {
		query["Memo"] = request.Memo
	}

	if !dara.IsNil(request.OssKey) {
		query["OssKey"] = request.OssKey
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetMediaResourceId"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetMediaResourceIdResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Converts images and videos uploaded by users to the card message OSS storage into resource data for unified management, and returns resource IDs that users can manage on their own.
//
// Description:
//
// ### QPS limit
//
// The single-user QPS limit for this operation is 300 calls per second. If this limit is exceeded, the API calls are throttled, which may affect your business. Call this operation as appropriate.
//
// @param request - GetMediaResourceIdRequest
//
// @return GetMediaResourceIdResponse
func (client *Client) GetMediaResourceId(request *GetMediaResourceIdRequest) (_result *GetMediaResourceIdResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetMediaResourceIdResponse{}
	_body, _err := client.GetMediaResourceIdWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the Object Storage Service (OSS) resource configuration information for card text messages. This configuration information is used for subsequent OSS file upload operations.
//
// Description:
//
// - Before you invoke API operations related to card text messages, you must activate the card text message feature. Currently, the card text message feature is in the internal invitation phase. Contact your Alibaba Cloud account manager to apply for activation or contact [Alibaba Cloud pre-sales consultation](https://help.aliyun.com/document_detail/464625.html).
//
// - Media assets such as images and videos used in card text message templates can be uploaded to the OSS file system for storage. For file upload operations, refer to [OSS file upload](https://help.aliyun.com/document_detail/437303.html).
//
// ### QPS limits
//
// The queries per second (QPS) limit for a single user invoking this API operation is 300. If the limit is exceeded, API invocations are throttled, which may affect your services. Invoke the API operation at a reasonable frequency.
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetOSSInfoForCardTemplateResponse
func (client *Client) GetOSSInfoForCardTemplateWithOptions(runtime *dara.RuntimeOptions) (_result *GetOSSInfoForCardTemplateResponse, _err error) {
	req := &openapiutil.OpenApiRequest{}
	params := &openapiutil.Params{
		Action:      dara.String("GetOSSInfoForCardTemplate"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetOSSInfoForCardTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the Object Storage Service (OSS) resource configuration information for card text messages. This configuration information is used for subsequent OSS file upload operations.
//
// Description:
//
// - Before you invoke API operations related to card text messages, you must activate the card text message feature. Currently, the card text message feature is in the internal invitation phase. Contact your Alibaba Cloud account manager to apply for activation or contact [Alibaba Cloud pre-sales consultation](https://help.aliyun.com/document_detail/464625.html).
//
// - Media assets such as images and videos used in card text message templates can be uploaded to the OSS file system for storage. For file upload operations, refer to [OSS file upload](https://help.aliyun.com/document_detail/437303.html).
//
// ### QPS limits
//
// The queries per second (QPS) limit for a single user invoking this API operation is 300. If the limit is exceeded, API invocations are throttled, which may affect your services. Invoke the API operation at a reasonable frequency.
//
// @return GetOSSInfoForCardTemplateResponse
func (client *Client) GetOSSInfoForCardTemplate() (_result *GetOSSInfoForCardTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetOSSInfoForCardTemplateResponse{}
	_body, _err := client.GetOSSInfoForCardTemplateWithOptions(runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the OSS resource configuration information that is used for subsequent OSS file upload operations.
//
// Description:
//
// - When you create a signature or template, you can upload materials such as login page screenshots with links, backend page screenshots, software copyright certificates, and supplementary agreements. These materials help reviewers understand your business details. If you have multiple materials, you can combine them into a single file. Supported formats include png, jpg, jpeg, doc, docx, and pdf.
//
// - Additional materials required for creating a signature or template can be uploaded to the OSS file system for storage. For file upload operations, see [Upload files to OSS](https://help.aliyun.com/document_detail/2833114.html).
//
// @param request - GetOSSInfoForUploadFileRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetOSSInfoForUploadFileResponse
func (client *Client) GetOSSInfoForUploadFileWithOptions(request *GetOSSInfoForUploadFileRequest, runtime *dara.RuntimeOptions) (_result *GetOSSInfoForUploadFileResponse, _err error) {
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

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetOSSInfoForUploadFile"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetOSSInfoForUploadFileResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the OSS resource configuration information that is used for subsequent OSS file upload operations.
//
// Description:
//
// - When you create a signature or template, you can upload materials such as login page screenshots with links, backend page screenshots, software copyright certificates, and supplementary agreements. These materials help reviewers understand your business details. If you have multiple materials, you can combine them into a single file. Supported formats include png, jpg, jpeg, doc, docx, and pdf.
//
// - Additional materials required for creating a signature or template can be uploaded to the OSS file system for storage. For file upload operations, see [Upload files to OSS](https://help.aliyun.com/document_detail/2833114.html).
//
// @param request - GetOSSInfoForUploadFileRequest
//
// @return GetOSSInfoForUploadFileResponse
func (client *Client) GetOSSInfoForUploadFile(request *GetOSSInfoForUploadFileRequest) (_result *GetOSSInfoForUploadFileResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetOSSInfoForUploadFileResponse{}
	_body, _err := client.GetOSSInfoForUploadFileWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Obtains the OSS resource configuration information for qualification materials. This configuration information will be used for subsequent uploads of qualification files such as authorization letters and enterprise certificates.
//
// Description:
//
// - When you apply for a qualification or signature, if the purpose is for other use or involves a third party, you must provide an [authorization letter](https://help.aliyun.com/document_detail/56741.html).
//
// - After you use this API to obtain the OSS resource configuration information, upload the related qualification materials through OSS. For more information, see [Upload files through OSS](https://help.aliyun.com/document_detail/2833114.html).
//
// - The names of files to be uploaded cannot contain Chinese characters or special symbols.
//
// @param request - GetQualificationOssInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetQualificationOssInfoResponse
func (client *Client) GetQualificationOssInfoWithOptions(request *GetQualificationOssInfoRequest, runtime *dara.RuntimeOptions) (_result *GetQualificationOssInfoResponse, _err error) {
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

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetQualificationOssInfo"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetQualificationOssInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Obtains the OSS resource configuration information for qualification materials. This configuration information will be used for subsequent uploads of qualification files such as authorization letters and enterprise certificates.
//
// Description:
//
// - When you apply for a qualification or signature, if the purpose is for other use or involves a third party, you must provide an [authorization letter](https://help.aliyun.com/document_detail/56741.html).
//
// - After you use this API to obtain the OSS resource configuration information, upload the related qualification materials through OSS. For more information, see [Upload files through OSS](https://help.aliyun.com/document_detail/2833114.html).
//
// - The names of files to be uploaded cannot contain Chinese characters or special symbols.
//
// @param request - GetQualificationOssInfoRequest
//
// @return GetQualificationOssInfoResponse
func (client *Client) GetQualificationOssInfo(request *GetQualificationOssInfoRequest) (_result *GetQualificationOssInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetQualificationOssInfoResponse{}
	_body, _err := client.GetQualificationOssInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of a 5G message signature.
//
// Description:
//
// ## Before you begin
//
// You have upgraded a text message signature to a 5G message signature by calling the [UpgradeToRCSSignature](~~UpgradeToRCSSignature~~) operation.
//
// ## Operation description
//
// Queries the complete information of a signature by signature name, including Chatbot information, service information, registration results, and listing results.
//
// ## Rate limit
//
// The single-user QPS limit for this operation is 50 calls per second. If this limit is exceeded, the API calls are throttled, which may affect your business. Call this operation as needed.
//
// @param request - GetRCSSignatureRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetRCSSignatureResponse
func (client *Client) GetRCSSignatureWithOptions(request *GetRCSSignatureRequest, runtime *dara.RuntimeOptions) (_result *GetRCSSignatureResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.SignName) {
		query["SignName"] = request.SignName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetRCSSignature"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetRCSSignatureResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a 5G message signature.
//
// Description:
//
// ## Before you begin
//
// You have upgraded a text message signature to a 5G message signature by calling the [UpgradeToRCSSignature](~~UpgradeToRCSSignature~~) operation.
//
// ## Operation description
//
// Queries the complete information of a signature by signature name, including Chatbot information, service information, registration results, and listing results.
//
// ## Rate limit
//
// The single-user QPS limit for this operation is 50 calls per second. If this limit is exceeded, the API calls are throttled, which may affect your business. Call this operation as needed.
//
// @param request - GetRCSSignatureRequest
//
// @return GetRCSSignatureResponse
func (client *Client) GetRCSSignature(request *GetRCSSignatureRequest) (_result *GetRCSSignatureResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetRCSSignatureResponse{}
	_body, _err := client.GetRCSSignatureWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the OSS information for OCR.
//
// @param request - GetSmsOcrOssInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSmsOcrOssInfoResponse
func (client *Client) GetSmsOcrOssInfoWithOptions(request *GetSmsOcrOssInfoRequest, runtime *dara.RuntimeOptions) (_result *GetSmsOcrOssInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.TaskType) {
		query["TaskType"] = request.TaskType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSmsOcrOssInfo"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSmsOcrOssInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the OSS information for OCR.
//
// @param request - GetSmsOcrOssInfoRequest
//
// @return GetSmsOcrOssInfoResponse
func (client *Client) GetSmsOcrOssInfo(request *GetSmsOcrOssInfoRequest) (_result *GetSmsOcrOssInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetSmsOcrOssInfoResponse{}
	_body, _err := client.GetSmsOcrOssInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the review details of a text message signature after the application is submitted.
//
// Description:
//
// - You can query only the information of signatures that are **created for the first time*	- or **most recently approved**.
//
// - For more information about the changes to the new and original API operations, see [Announcement on updating the signature and template API operations of Short Message Service](https://help.aliyun.com/document_detail/2806975.html).
//
// - Review duration: In most cases, Alibaba Cloud completes the review within 2 hours after a signature is submitted. Review working hours are 09:00 to 19:00 from Monday to Sunday. The review time is extended for statutory holidays.
//
// - If a signature fails the review, the reason for the failure is returned. Refer to [Suggestions for handling text message review failures](https://help.aliyun.com/document_detail/65990.html), call the [UpdateSmsSign](https://help.aliyun.com/document_detail/2807428.html) operation, or modify the unapproved text message signature on the [Signature Management](https://dysms.console.aliyun.com/domestic/text/sign) page.
//
// - You can call the [QuerySmsSignList](~~QuerySmsSignList~~) operation to query all signatures under your account, including the signature review status, signature type, and signature name.
//
// - The queries per second (QPS) limit for a single user on this operation is 150. If the limit is exceeded, API calls are throttled, which may affect your services. Make API calls at a reasonable frequency.
//
// @param request - GetSmsSignRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSmsSignResponse
func (client *Client) GetSmsSignWithOptions(request *GetSmsSignRequest, runtime *dara.RuntimeOptions) (_result *GetSmsSignResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.SignName) {
		query["SignName"] = request.SignName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSmsSign"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSmsSignResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the review details of a text message signature after the application is submitted.
//
// Description:
//
// - You can query only the information of signatures that are **created for the first time*	- or **most recently approved**.
//
// - For more information about the changes to the new and original API operations, see [Announcement on updating the signature and template API operations of Short Message Service](https://help.aliyun.com/document_detail/2806975.html).
//
// - Review duration: In most cases, Alibaba Cloud completes the review within 2 hours after a signature is submitted. Review working hours are 09:00 to 19:00 from Monday to Sunday. The review time is extended for statutory holidays.
//
// - If a signature fails the review, the reason for the failure is returned. Refer to [Suggestions for handling text message review failures](https://help.aliyun.com/document_detail/65990.html), call the [UpdateSmsSign](https://help.aliyun.com/document_detail/2807428.html) operation, or modify the unapproved text message signature on the [Signature Management](https://dysms.console.aliyun.com/domestic/text/sign) page.
//
// - You can call the [QuerySmsSignList](~~QuerySmsSignList~~) operation to query all signatures under your account, including the signature review status, signature type, and signature name.
//
// - The queries per second (QPS) limit for a single user on this operation is 150. If the limit is exceeded, API calls are throttled, which may affect your services. Make API calls at a reasonable frequency.
//
// @param request - GetSmsSignRequest
//
// @return GetSmsSignResponse
func (client *Client) GetSmsSign(request *GetSmsSignRequest) (_result *GetSmsSignResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetSmsSignResponse{}
	_body, _err := client.GetSmsSignWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the review details of a message template to check the review status after the template is submitted.
//
// Description:
//
// - For details about the changes between the new and original operations, see [Announcement on updating signature and template operations for Short Message Service](https://help.aliyun.com/document_detail/2806975.html).
//
// - Review time: In most cases, Alibaba Cloud completes the review within 2 hours after the template is submitted. The review working hours are 09:00 to 19:00 from Monday to Sunday, and the review time is extended for statutory holidays.
//
// - If the template fails the review, the reason for the failure is returned. Refer to [Suggestions for handling SMS review failures](https://help.aliyun.com/document_detail/65990.html), call the [UpdateSmsTemplate](~~UpdateSmsTemplate~~) operation, or modify the message template on the [Template Management](https://dysms.console.aliyun.com/domestic/text/template) page.
//
// - This operation queries the review details of a single template by template code. You can call the [QuerySmsTemplateList](https://help.aliyun.com/document_detail/419288.html) operation to query the details of all templates under your current account.
//
// @param request - GetSmsTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSmsTemplateResponse
func (client *Client) GetSmsTemplateWithOptions(request *GetSmsTemplateRequest, runtime *dara.RuntimeOptions) (_result *GetSmsTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.TemplateCode) {
		query["TemplateCode"] = request.TemplateCode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSmsTemplate"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSmsTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the review details of a message template to check the review status after the template is submitted.
//
// Description:
//
// - For details about the changes between the new and original operations, see [Announcement on updating signature and template operations for Short Message Service](https://help.aliyun.com/document_detail/2806975.html).
//
// - Review time: In most cases, Alibaba Cloud completes the review within 2 hours after the template is submitted. The review working hours are 09:00 to 19:00 from Monday to Sunday, and the review time is extended for statutory holidays.
//
// - If the template fails the review, the reason for the failure is returned. Refer to [Suggestions for handling SMS review failures](https://help.aliyun.com/document_detail/65990.html), call the [UpdateSmsTemplate](~~UpdateSmsTemplate~~) operation, or modify the message template on the [Template Management](https://dysms.console.aliyun.com/domestic/text/template) page.
//
// - This operation queries the review details of a single template by template code. You can call the [QuerySmsTemplateList](https://help.aliyun.com/document_detail/419288.html) operation to query the details of all templates under your current account.
//
// @param request - GetSmsTemplateRequest
//
// @return GetSmsTemplateResponse
func (client *Client) GetSmsTemplate(request *GetSmsTemplateRequest) (_result *GetSmsTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetSmsTemplateResponse{}
	_body, _err := client.GetSmsTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of a template list (new operation).
//
// @param tmpReq - GetSmsTemplateListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSmsTemplateListResponse
func (client *Client) GetSmsTemplateListWithOptions(tmpReq *GetSmsTemplateListRequest, runtime *dara.RuntimeOptions) (_result *GetSmsTemplateListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetSmsTemplateListShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.UsableStateList) {
		request.UsableStateListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.UsableStateList, dara.String("UsableStateList"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AuditStatus) {
		query["AuditStatus"] = request.AuditStatus
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PageIndex) {
		query["PageIndex"] = request.PageIndex
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.SignName) {
		query["SignName"] = request.SignName
	}

	if !dara.IsNil(request.TemplateCode) {
		query["TemplateCode"] = request.TemplateCode
	}

	if !dara.IsNil(request.TemplateName) {
		query["TemplateName"] = request.TemplateName
	}

	if !dara.IsNil(request.TemplateTag) {
		query["TemplateTag"] = request.TemplateTag
	}

	if !dara.IsNil(request.TemplateType) {
		query["TemplateType"] = request.TemplateType
	}

	if !dara.IsNil(request.UsableStateListShrink) {
		query["UsableStateList"] = request.UsableStateListShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSmsTemplateList"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSmsTemplateListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a template list (new operation).
//
// @param request - GetSmsTemplateListRequest
//
// @return GetSmsTemplateListResponse
func (client *Client) GetSmsTemplateList(request *GetSmsTemplateListRequest) (_result *GetSmsTemplateListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetSmsTemplateListResponse{}
	_body, _err := client.GetSmsTemplateListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Tags are markers that you add to templates. Each tag consists of a key-value pair (Key-Value). You can query the template codes bound to a tag key-value pair, or query all tags bound to a specific template.
//
// Description:
//
// You can log on to the Short Message Service (SMS) console and go to the [Template Management](https://dysms.console.aliyun.com/domestic/text/template) page to filter SMS templates that are bound to tag key-value pairs, or click **Details*	- in the Actions column to view the tags that are bound to the current template.
//
// ### QPS limit
//
// The per-user QPS limit of this operation is 50 calls per second. If the limit is exceeded, API calls will be throttled, which may affect your business. Call this operation properly.
//
// @param request - ListTagResourcesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListTagResourcesResponse
func (client *Client) ListTagResourcesWithOptions(request *ListTagResourcesRequest, runtime *dara.RuntimeOptions) (_result *ListTagResourcesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ProdCode) {
		query["ProdCode"] = request.ProdCode
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceId) {
		query["ResourceId"] = request.ResourceId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.Tag) {
		query["Tag"] = request.Tag
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListTagResources"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListTagResourcesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Tags are markers that you add to templates. Each tag consists of a key-value pair (Key-Value). You can query the template codes bound to a tag key-value pair, or query all tags bound to a specific template.
//
// Description:
//
// You can log on to the Short Message Service (SMS) console and go to the [Template Management](https://dysms.console.aliyun.com/domestic/text/template) page to filter SMS templates that are bound to tag key-value pairs, or click **Details*	- in the Actions column to view the tags that are bound to the current template.
//
// ### QPS limit
//
// The per-user QPS limit of this operation is 50 calls per second. If the limit is exceeded, API calls will be throttled, which may affect your business. Call this operation properly.
//
// @param request - ListTagResourcesRequest
//
// @return ListTagResourcesResponse
func (client *Client) ListTagResources(request *ListTagResourcesRequest) (_result *ListTagResourcesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListTagResourcesResponse{}
	_body, _err := client.ListTagResourcesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// This API operation is offline.
//
// Description:
//
// - In accordance with the regulations of the Ministry of Industry and Information Technology (MIIT) and the [relevant requirements](https://help.aliyun.com/document_detail/2806975.html) of carriers, Alibaba Cloud has upgraded the features of signature-related API operations. To improve the review efficiency and approval rate of your signatures, use the new [UpdateSmsSign - Update SMS signature](https://help.aliyun.com/document_detail/2807428.html) API operation.
//
// - You can only modify signatures that have failed the review. For more information, see [Suggestions for handling SMS review failures](https://help.aliyun.com/document_detail/65990.html). After you invoke this API operation to modify a signature, an autocommit is triggered to commit the signature for review, and the signature enters the pending review state.
//
// - Signature modifications made by invoking this API operation undergo synchronization to the Short Message Service console. For related operations on signatures in the console, see [SMS signatures](https://help.aliyun.com/document_detail/108073.html).
//
// @param request - ModifySmsSignRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifySmsSignResponse
func (client *Client) ModifySmsSignWithOptions(request *ModifySmsSignRequest, runtime *dara.RuntimeOptions) (_result *ModifySmsSignResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.Remark) {
		query["Remark"] = request.Remark
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.SignName) {
		query["SignName"] = request.SignName
	}

	if !dara.IsNil(request.SignSource) {
		query["SignSource"] = request.SignSource
	}

	if !dara.IsNil(request.SignType) {
		query["SignType"] = request.SignType
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.SignFileList) {
		body["SignFileList"] = request.SignFileList
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifySmsSign"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifySmsSignResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// This API operation is offline.
//
// Description:
//
// - In accordance with the regulations of the Ministry of Industry and Information Technology (MIIT) and the [relevant requirements](https://help.aliyun.com/document_detail/2806975.html) of carriers, Alibaba Cloud has upgraded the features of signature-related API operations. To improve the review efficiency and approval rate of your signatures, use the new [UpdateSmsSign - Update SMS signature](https://help.aliyun.com/document_detail/2807428.html) API operation.
//
// - You can only modify signatures that have failed the review. For more information, see [Suggestions for handling SMS review failures](https://help.aliyun.com/document_detail/65990.html). After you invoke this API operation to modify a signature, an autocommit is triggered to commit the signature for review, and the signature enters the pending review state.
//
// - Signature modifications made by invoking this API operation undergo synchronization to the Short Message Service console. For related operations on signatures in the console, see [SMS signatures](https://help.aliyun.com/document_detail/108073.html).
//
// @param request - ModifySmsSignRequest
//
// @return ModifySmsSignResponse
func (client *Client) ModifySmsSign(request *ModifySmsSignRequest) (_result *ModifySmsSignResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifySmsSignResponse{}
	_body, _err := client.ModifySmsSignWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Deprecated: OpenAPI ModifySmsTemplate is deprecated, please use Dysmsapi::2017-05-25::UpdateSmsTemplate instead.
//
// Summary:
//
// This API operation is offline.
//
// Description:
//
// - In accordance with the regulations of the Ministry of Industry and Information Technology (MIIT) and the [relevant requirements](https://help.aliyun.com/document_detail/2806975.html) of telecom carriers, Alibaba Cloud has upgraded the features of template-related API operations. To improve the review efficiency and approval rate of your templates, use the new [UpdateSmsTemplate - Modify SMS templates](https://help.aliyun.com/document_detail/2807432.html) API operation.
//
// - You can only modify templates that failed the review. For more information, see [Suggestions for handling SMS review failures](https://help.aliyun.com/document_detail/65990.html). After modifying the template by calling this API operation, resubmit it for review.
//
// - Template modifications made through API operations are synchronized to the Short Message Service console. For related operations on templates in the console, see [SMS templates](https://help.aliyun.com/document_detail/108085.html).
//
// ### QPS limit
//
// The QPS limit for a single user is 1,000 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable frequency.
//
// @param request - ModifySmsTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifySmsTemplateResponse
func (client *Client) ModifySmsTemplateWithOptions(request *ModifySmsTemplateRequest, runtime *dara.RuntimeOptions) (_result *ModifySmsTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.Remark) {
		query["Remark"] = request.Remark
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.TemplateCode) {
		query["TemplateCode"] = request.TemplateCode
	}

	if !dara.IsNil(request.TemplateContent) {
		query["TemplateContent"] = request.TemplateContent
	}

	if !dara.IsNil(request.TemplateName) {
		query["TemplateName"] = request.TemplateName
	}

	if !dara.IsNil(request.TemplateType) {
		query["TemplateType"] = request.TemplateType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifySmsTemplate"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifySmsTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Deprecated: OpenAPI ModifySmsTemplate is deprecated, please use Dysmsapi::2017-05-25::UpdateSmsTemplate instead.
//
// Summary:
//
// This API operation is offline.
//
// Description:
//
// - In accordance with the regulations of the Ministry of Industry and Information Technology (MIIT) and the [relevant requirements](https://help.aliyun.com/document_detail/2806975.html) of telecom carriers, Alibaba Cloud has upgraded the features of template-related API operations. To improve the review efficiency and approval rate of your templates, use the new [UpdateSmsTemplate - Modify SMS templates](https://help.aliyun.com/document_detail/2807432.html) API operation.
//
// - You can only modify templates that failed the review. For more information, see [Suggestions for handling SMS review failures](https://help.aliyun.com/document_detail/65990.html). After modifying the template by calling this API operation, resubmit it for review.
//
// - Template modifications made through API operations are synchronized to the Short Message Service console. For related operations on templates in the console, see [SMS templates](https://help.aliyun.com/document_detail/108085.html).
//
// ### QPS limit
//
// The QPS limit for a single user is 1,000 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable frequency.
//
// @param request - ModifySmsTemplateRequest
//
// @return ModifySmsTemplateResponse
// Deprecated
func (client *Client) ModifySmsTemplate(request *ModifySmsTemplateRequest) (_result *ModifySmsTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifySmsTemplateResponse{}
	_body, _err := client.ModifySmsTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the review status of a card message template and returns review information from mobile phone manufacturers.
//
// Description:
//
// - Alibaba Cloud accounts that have not activated the card message service cannot call this API.
//
// - The card message service is currently in an internal invitation phase. Contact your Alibaba Cloud account manager to apply for activation or [contact Alibaba Cloud pre-sales consulting](https://help.aliyun.com/document_detail/464625.html).
//
// - You can also log on to the console and go to the [China Card Messages](https://dysms.console.aliyun.com/domestic/card) page to view the review status of card message templates on the Template Management tab.
//
// ### QPS limit
//
// The single-user QPS limit for this API is 300 calls per second. If this limit is exceeded, the API calls are throttled, which may affect your business. Call this API appropriately.
//
// @param request - QueryCardSmsTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryCardSmsTemplateResponse
func (client *Client) QueryCardSmsTemplateWithOptions(request *QueryCardSmsTemplateRequest, runtime *dara.RuntimeOptions) (_result *QueryCardSmsTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.TemplateCode) {
		query["TemplateCode"] = request.TemplateCode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryCardSmsTemplate"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryCardSmsTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the review status of a card message template and returns review information from mobile phone manufacturers.
//
// Description:
//
// - Alibaba Cloud accounts that have not activated the card message service cannot call this API.
//
// - The card message service is currently in an internal invitation phase. Contact your Alibaba Cloud account manager to apply for activation or [contact Alibaba Cloud pre-sales consulting](https://help.aliyun.com/document_detail/464625.html).
//
// - You can also log on to the console and go to the [China Card Messages](https://dysms.console.aliyun.com/domestic/card) page to view the review status of card message templates on the Template Management tab.
//
// ### QPS limit
//
// The single-user QPS limit for this API is 300 calls per second. If this limit is exceeded, the API calls are throttled, which may affect your business. Call this API appropriately.
//
// @param request - QueryCardSmsTemplateRequest
//
// @return QueryCardSmsTemplateResponse
func (client *Client) QueryCardSmsTemplate(request *QueryCardSmsTemplateRequest) (_result *QueryCardSmsTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryCardSmsTemplateResponse{}
	_body, _err := client.QueryCardSmsTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the parsing data of a specified card SMS template. The parsing data includes the number of successful SMS parsing receipts, the number of message exposures, and the number of message clicks.
//
// Description:
//
// ### QPS limit
//
// The QPS limit on this operation is 300 calls per second per user. If the number of calls per second exceeds the limit, throttling is triggered. This may affect your business. Call this operation at a reasonable pace.
//
// @param request - QueryCardSmsTemplateReportRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryCardSmsTemplateReportResponse
func (client *Client) QueryCardSmsTemplateReportWithOptions(request *QueryCardSmsTemplateReportRequest, runtime *dara.RuntimeOptions) (_result *QueryCardSmsTemplateReportResponse, _err error) {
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

	if !dara.IsNil(request.StartDate) {
		query["StartDate"] = request.StartDate
	}

	if !dara.IsNil(request.TemplateCodes) {
		query["TemplateCodes"] = request.TemplateCodes
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryCardSmsTemplateReport"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryCardSmsTemplateReportResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the parsing data of a specified card SMS template. The parsing data includes the number of successful SMS parsing receipts, the number of message exposures, and the number of message clicks.
//
// Description:
//
// ### QPS limit
//
// The QPS limit on this operation is 300 calls per second per user. If the number of calls per second exceeds the limit, throttling is triggered. This may affect your business. Call this operation at a reasonable pace.
//
// @param request - QueryCardSmsTemplateReportRequest
//
// @return QueryCardSmsTemplateReportResponse
func (client *Client) QueryCardSmsTemplateReport(request *QueryCardSmsTemplateReportRequest) (_result *QueryCardSmsTemplateReportResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryCardSmsTemplateReportResponse{}
	_body, _err := client.QueryCardSmsTemplateReportWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the name of an approved digital SMS signature.
//
// Description:
//
// Query scope: Only digital SMS signatures applied for under the current Alibaba Cloud account can be queried.
//
// @param request - QueryDigitalSignByNameRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryDigitalSignByNameResponse
func (client *Client) QueryDigitalSignByNameWithOptions(request *QueryDigitalSignByNameRequest, runtime *dara.RuntimeOptions) (_result *QueryDigitalSignByNameResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.SignName) {
		query["SignName"] = request.SignName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryDigitalSignByName"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryDigitalSignByNameResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the name of an approved digital SMS signature.
//
// Description:
//
// Query scope: Only digital SMS signatures applied for under the current Alibaba Cloud account can be queried.
//
// @param request - QueryDigitalSignByNameRequest
//
// @return QueryDigitalSignByNameResponse
func (client *Client) QueryDigitalSignByName(request *QueryDigitalSignByNameRequest) (_result *QueryDigitalSignByNameResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryDigitalSignByNameResponse{}
	_body, _err := client.QueryDigitalSignByNameWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询验证码签名
//
// @param request - QueryExtCodeSignRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryExtCodeSignResponse
func (client *Client) QueryExtCodeSignWithOptions(request *QueryExtCodeSignRequest, runtime *dara.RuntimeOptions) (_result *QueryExtCodeSignResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ExtCode) {
		query["ExtCode"] = request.ExtCode
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PageNo) {
		query["PageNo"] = request.PageNo
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.SignName) {
		query["SignName"] = request.SignName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryExtCodeSign"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryExtCodeSignResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询验证码签名
//
// @param request - QueryExtCodeSignRequest
//
// @return QueryExtCodeSignResponse
func (client *Client) QueryExtCodeSign(request *QueryExtCodeSignRequest) (_result *QueryExtCodeSignResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryExtCodeSignResponse{}
	_body, _err := client.QueryExtCodeSignWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries whether phone numbers support card SMS.
//
// Description:
//
// - Alibaba Cloud accounts that have not activated the card SMS service cannot call this API operation.
//
// - Card SMS is currently in the internal invitation phase. Contact your Alibaba Cloud account manager to apply for activation or [contact Alibaba Cloud pre-sales consulting](https://help.aliyun.com/document_detail/464625.html).
//
// @param tmpReq - QueryMobilesCardSupportRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryMobilesCardSupportResponse
func (client *Client) QueryMobilesCardSupportWithOptions(tmpReq *QueryMobilesCardSupportRequest, runtime *dara.RuntimeOptions) (_result *QueryMobilesCardSupportResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &QueryMobilesCardSupportShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Mobiles) {
		request.MobilesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Mobiles, dara.String("Mobiles"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.EncryptType) {
		query["EncryptType"] = request.EncryptType
	}

	if !dara.IsNil(request.MobilesShrink) {
		query["Mobiles"] = request.MobilesShrink
	}

	if !dara.IsNil(request.TemplateCode) {
		query["TemplateCode"] = request.TemplateCode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryMobilesCardSupport"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryMobilesCardSupportResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries whether phone numbers support card SMS.
//
// Description:
//
// - Alibaba Cloud accounts that have not activated the card SMS service cannot call this API operation.
//
// - Card SMS is currently in the internal invitation phase. Contact your Alibaba Cloud account manager to apply for activation or [contact Alibaba Cloud pre-sales consulting](https://help.aliyun.com/document_detail/464625.html).
//
// @param request - QueryMobilesCardSupportRequest
//
// @return QueryMobilesCardSupportResponse
func (client *Client) QueryMobilesCardSupport(request *QueryMobilesCardSupportRequest) (_result *QueryMobilesCardSupportResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryMobilesCardSupportResponse{}
	_body, _err := client.QueryMobilesCardSupportWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 点击明细查询
//
// @param request - QueryPageSmartShortUrlLogRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryPageSmartShortUrlLogResponse
func (client *Client) QueryPageSmartShortUrlLogWithOptions(request *QueryPageSmartShortUrlLogRequest, runtime *dara.RuntimeOptions) (_result *QueryPageSmartShortUrlLogResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CreateDateEnd) {
		query["CreateDateEnd"] = request.CreateDateEnd
	}

	if !dara.IsNil(request.CreateDateStart) {
		query["CreateDateStart"] = request.CreateDateStart
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PageNo) {
		query["PageNo"] = request.PageNo
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.PhoneNumber) {
		query["PhoneNumber"] = request.PhoneNumber
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.ShortUrl) {
		query["ShortUrl"] = request.ShortUrl
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryPageSmartShortUrlLog"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryPageSmartShortUrlLogResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 点击明细查询
//
// @param request - QueryPageSmartShortUrlLogRequest
//
// @return QueryPageSmartShortUrlLogResponse
func (client *Client) QueryPageSmartShortUrlLog(request *QueryPageSmartShortUrlLogRequest) (_result *QueryPageSmartShortUrlLogResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryPageSmartShortUrlLogResponse{}
	_body, _err := client.QueryPageSmartShortUrlLogWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of a single 5G message asset.
//
// Description:
//
// ### Before you begin
//
// You have uploaded a 5G message asset by calling the [CreateRCSAsset](~~CreateRCSAsset~~) operation.
//
// ### Operation description
//
// - Returns basic asset information, including the file type, file size, download URL, and expiration status. The file size is in kB.
//
// - Returns a list of review statuses aggregated by carrier and product type. Review failure information is returned only when the review fails.
//
// - The download URLs for asset files and thumbnails include signatures and expiration times. Use them promptly.
//
// ### Asset validity period and limits
//
// - If an asset is not used for more than one month, it changes to the expired status. Expired assets do not count toward the asset quantity or storage capacity quota.
//
// - Assets under a single signature are subject to the following limits:
//
//   - The total number of assets cannot exceed 100.
//
//   - The total size of assets cannot exceed 450 MB.
//
// ### Error codes
//
// If the invocation fails, Success returns false and Code returns the corresponding error code:
//
// - **ILLEGAL_PARAM**: Parameter validation failed. The specific validation error message is returned in Message.
//
// - **ASSET_NOT_FOUND**: The asset does not exist.
//
// - **SYSTEM_ERROR**: A system error occurred.
//
// ### QPS limit
//
// The single-user QPS limit for this operation is 50 calls per second. If this limit is exceeded, the API call is throttled, which may affect your business. Call this operation appropriately.
//
// @param request - QueryRCSAssetDetailRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryRCSAssetDetailResponse
func (client *Client) QueryRCSAssetDetailWithOptions(request *QueryRCSAssetDetailRequest, runtime *dara.RuntimeOptions) (_result *QueryRCSAssetDetailResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AssetCode) {
		query["AssetCode"] = request.AssetCode
	}

	if !dara.IsNil(request.SignName) {
		query["SignName"] = request.SignName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryRCSAssetDetail"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryRCSAssetDetailResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a single 5G message asset.
//
// Description:
//
// ### Before you begin
//
// You have uploaded a 5G message asset by calling the [CreateRCSAsset](~~CreateRCSAsset~~) operation.
//
// ### Operation description
//
// - Returns basic asset information, including the file type, file size, download URL, and expiration status. The file size is in kB.
//
// - Returns a list of review statuses aggregated by carrier and product type. Review failure information is returned only when the review fails.
//
// - The download URLs for asset files and thumbnails include signatures and expiration times. Use them promptly.
//
// ### Asset validity period and limits
//
// - If an asset is not used for more than one month, it changes to the expired status. Expired assets do not count toward the asset quantity or storage capacity quota.
//
// - Assets under a single signature are subject to the following limits:
//
//   - The total number of assets cannot exceed 100.
//
//   - The total size of assets cannot exceed 450 MB.
//
// ### Error codes
//
// If the invocation fails, Success returns false and Code returns the corresponding error code:
//
// - **ILLEGAL_PARAM**: Parameter validation failed. The specific validation error message is returned in Message.
//
// - **ASSET_NOT_FOUND**: The asset does not exist.
//
// - **SYSTEM_ERROR**: A system error occurred.
//
// ### QPS limit
//
// The single-user QPS limit for this operation is 50 calls per second. If this limit is exceeded, the API call is throttled, which may affect your business. Call this operation appropriately.
//
// @param request - QueryRCSAssetDetailRequest
//
// @return QueryRCSAssetDetailResponse
func (client *Client) QueryRCSAssetDetail(request *QueryRCSAssetDetailRequest) (_result *QueryRCSAssetDetailResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryRCSAssetDetailResponse{}
	_body, _err := client.QueryRCSAssetDetailWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of 5G message assets in batches.
//
// Description:
//
// ### Before you begin
//
// You have uploaded 5G message assets by calling the [CreateRCSAsset](~~CreateRCSAsset~~) operation.
//
// ### Operation description
//
// - This operation performs a paged query of the asset list by signature with paging. It returns the total number of assets, total size, and the review status of each asset with aggregation by carrier and product type. The file size in the list items is in kB.
//
// - You can filter assets by expiration status. If you do not specify ExpireStatus, all assets are returned.
//
// - The download URLs for asset files and thumbnails contain signatures and expiration times. Use them promptly.
//
// ### Asset validity period and limits
//
// - An asset that has not been used for more than one month becomes expired. Expired assets do not count toward the asset quantity or storage capacity quota.
//
// - Assets under a single signature are subject to the following limits:
//
//   - The total number of assets cannot exceed 100.
//
//   - The total size of assets cannot exceed 450 MB.
//
// ### Error codes
//
// If the invoke fails, Success returns false and Code returns the corresponding error code:
//
// - **ILLEGAL_PARAM**: Parameter validation failed. The Message field returns the specific validation error message.
//
// - **SYSTEM_ERROR**: A system fault occurred.
//
// ### Rate limit
//
// The single-user queries per second (QPS) limit for this operation is 50. If this limit is exceeded, the API calls are throttled, which may affect your business. Call this operation as appropriate.
//
// @param request - QueryRCSAssetListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryRCSAssetListResponse
func (client *Client) QueryRCSAssetListWithOptions(request *QueryRCSAssetListRequest, runtime *dara.RuntimeOptions) (_result *QueryRCSAssetListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AssetCode) {
		query["AssetCode"] = request.AssetCode
	}

	if !dara.IsNil(request.ExpireStatus) {
		query["ExpireStatus"] = request.ExpireStatus
	}

	if !dara.IsNil(request.PageNo) {
		query["PageNo"] = request.PageNo
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SignName) {
		query["SignName"] = request.SignName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryRCSAssetList"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryRCSAssetListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of 5G message assets in batches.
//
// Description:
//
// ### Before you begin
//
// You have uploaded 5G message assets by calling the [CreateRCSAsset](~~CreateRCSAsset~~) operation.
//
// ### Operation description
//
// - This operation performs a paged query of the asset list by signature with paging. It returns the total number of assets, total size, and the review status of each asset with aggregation by carrier and product type. The file size in the list items is in kB.
//
// - You can filter assets by expiration status. If you do not specify ExpireStatus, all assets are returned.
//
// - The download URLs for asset files and thumbnails contain signatures and expiration times. Use them promptly.
//
// ### Asset validity period and limits
//
// - An asset that has not been used for more than one month becomes expired. Expired assets do not count toward the asset quantity or storage capacity quota.
//
// - Assets under a single signature are subject to the following limits:
//
//   - The total number of assets cannot exceed 100.
//
//   - The total size of assets cannot exceed 450 MB.
//
// ### Error codes
//
// If the invoke fails, Success returns false and Code returns the corresponding error code:
//
// - **ILLEGAL_PARAM**: Parameter validation failed. The Message field returns the specific validation error message.
//
// - **SYSTEM_ERROR**: A system fault occurred.
//
// ### Rate limit
//
// The single-user queries per second (QPS) limit for this operation is 50. If this limit is exceeded, the API calls are throttled, which may affect your business. Call this operation as appropriate.
//
// @param request - QueryRCSAssetListRequest
//
// @return QueryRCSAssetListResponse
func (client *Client) QueryRCSAssetList(request *QueryRCSAssetListRequest) (_result *QueryRCSAssetListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryRCSAssetListResponse{}
	_body, _err := client.QueryRCSAssetListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Synchronously queries the 5G message compatibility of terminals in batches.
//
// Description:
//
// ## Before you begin
//
// - You have upgraded a text message signature to a 5G message signature by calling the [UpgradeToRCSSignature](~~UpgradeToRCSSignature~~) operation.
//
// - You have created a 5G message template by calling the [CreateRCSTemplate](~~CreateRCSTemplate~~) operation.
//
// ## Usage notes
//
// - The query results are returned synchronously in the API response.
//
// - You can query up to 100 mobile phone numbers at a time. Separate multiple mobile phone numbers with commas (,).
//
// - The response includes four lists of mobile phone numbers: supported, not supported, unknown, and invalid.
//
// ## QPS limits
//
// The queries per second (QPS) limit per user for this API operation is 5. If the limit is exceeded, API calls are throttled. This may affect your business. Call the operation at a reasonable rate.
//
// @param request - QueryRCSMobileCapableRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryRCSMobileCapableResponse
func (client *Client) QueryRCSMobileCapableWithOptions(request *QueryRCSMobileCapableRequest, runtime *dara.RuntimeOptions) (_result *QueryRCSMobileCapableResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.PhoneNumbers) {
		query["PhoneNumbers"] = request.PhoneNumbers
	}

	if !dara.IsNil(request.SignName) {
		query["SignName"] = request.SignName
	}

	if !dara.IsNil(request.TemplateCode) {
		query["TemplateCode"] = request.TemplateCode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryRCSMobileCapable"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryRCSMobileCapableResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Synchronously queries the 5G message compatibility of terminals in batches.
//
// Description:
//
// ## Before you begin
//
// - You have upgraded a text message signature to a 5G message signature by calling the [UpgradeToRCSSignature](~~UpgradeToRCSSignature~~) operation.
//
// - You have created a 5G message template by calling the [CreateRCSTemplate](~~CreateRCSTemplate~~) operation.
//
// ## Usage notes
//
// - The query results are returned synchronously in the API response.
//
// - You can query up to 100 mobile phone numbers at a time. Separate multiple mobile phone numbers with commas (,).
//
// - The response includes four lists of mobile phone numbers: supported, not supported, unknown, and invalid.
//
// ## QPS limits
//
// The queries per second (QPS) limit per user for this API operation is 5. If the limit is exceeded, API calls are throttled. This may affect your business. Call the operation at a reasonable rate.
//
// @param request - QueryRCSMobileCapableRequest
//
// @return QueryRCSMobileCapableResponse
func (client *Client) QueryRCSMobileCapable(request *QueryRCSMobileCapableRequest) (_result *QueryRCSMobileCapableResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryRCSMobileCapableResponse{}
	_body, _err := client.QueryRCSMobileCapableWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the result of the terminal 5G compatibility check task.
//
// Description:
//
// Call the QueryRCSMobileCapableTaskResult operation to query the execution result of an asynchronous task.
//
// ### Usage notes
//
// - After you create a task by calling the CreateRCSMobileCapableTask operation, use this operation to poll the result.
//
// - When Finished is set to true, it indicates that the task is completed, and the result is returned as a Base64-encoded TXT file.
//
// - The task takes up to 1 hour to complete.
//
// ### QPS limit
//
// The QPS limit for a single user is 50 calls per second. If the limit is exceeded, API calls are throttled. Use the API properly.
//
// @param request - QueryRCSMobileCapableTaskResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryRCSMobileCapableTaskResultResponse
func (client *Client) QueryRCSMobileCapableTaskResultWithOptions(request *QueryRCSMobileCapableTaskResultRequest, runtime *dara.RuntimeOptions) (_result *QueryRCSMobileCapableTaskResultResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.TaskId) {
		query["TaskId"] = request.TaskId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryRCSMobileCapableTaskResult"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryRCSMobileCapableTaskResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the result of the terminal 5G compatibility check task.
//
// Description:
//
// Call the QueryRCSMobileCapableTaskResult operation to query the execution result of an asynchronous task.
//
// ### Usage notes
//
// - After you create a task by calling the CreateRCSMobileCapableTask operation, use this operation to poll the result.
//
// - When Finished is set to true, it indicates that the task is completed, and the result is returned as a Base64-encoded TXT file.
//
// - The task takes up to 1 hour to complete.
//
// ### QPS limit
//
// The QPS limit for a single user is 50 calls per second. If the limit is exceeded, API calls are throttled. Use the API properly.
//
// @param request - QueryRCSMobileCapableTaskResultRequest
//
// @return QueryRCSMobileCapableTaskResultResponse
func (client *Client) QueryRCSMobileCapableTaskResult(request *QueryRCSMobileCapableTaskResultRequest) (_result *QueryRCSMobileCapableTaskResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryRCSMobileCapableTaskResultResponse{}
	_body, _err := client.QueryRCSMobileCapableTaskResultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the sending details of 5G messages.
//
// @param request - QueryRCSSendRecordsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryRCSSendRecordsResponse
func (client *Client) QueryRCSSendRecordsWithOptions(request *QueryRCSSendRecordsRequest, runtime *dara.RuntimeOptions) (_result *QueryRCSSendRecordsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BizId) {
		query["BizId"] = request.BizId
	}

	if !dara.IsNil(request.CurrentPage) {
		query["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.PhoneNumber) {
		query["PhoneNumber"] = request.PhoneNumber
	}

	if !dara.IsNil(request.RcsId) {
		query["RcsId"] = request.RcsId
	}

	if !dara.IsNil(request.ReadStatus) {
		query["ReadStatus"] = request.ReadStatus
	}

	if !dara.IsNil(request.SendStatus) {
		query["SendStatus"] = request.SendStatus
	}

	if !dara.IsNil(request.SendTimeEnd) {
		query["SendTimeEnd"] = request.SendTimeEnd
	}

	if !dara.IsNil(request.SendTimeStart) {
		query["SendTimeStart"] = request.SendTimeStart
	}

	if !dara.IsNil(request.SendType) {
		query["SendType"] = request.SendType
	}

	if !dara.IsNil(request.SignName) {
		query["SignName"] = request.SignName
	}

	if !dara.IsNil(request.TemplateCode) {
		query["TemplateCode"] = request.TemplateCode
	}

	if !dara.IsNil(request.TemplateFormat) {
		query["TemplateFormat"] = request.TemplateFormat
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryRCSSendRecords"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryRCSSendRecordsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the sending details of 5G messages.
//
// @param request - QueryRCSSendRecordsRequest
//
// @return QueryRCSSendRecordsResponse
func (client *Client) QueryRCSSendRecords(request *QueryRCSSendRecordsRequest) (_result *QueryRCSSendRecordsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryRCSSendRecordsResponse{}
	_body, _err := client.QueryRCSSendRecordsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of a 5G message template.
//
// Description:
//
// ### Before you begin
//
// A 5G message template has been created by calling the [CreateRCSTemplate](~~CreateRCSTemplate~~) operation.
//
// ### Description
//
// You can query the complete information of a template by template code, including the template content, variable rules, floating menu, review status, and validity status.
//
// ### QPS limit
//
// The single-user QPS limit for this operation is 50 calls per second. If this limit is exceeded, the API call is throttled, which may affect your business. Call this operation as needed.
//
// @param request - QueryRCSTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryRCSTemplateResponse
func (client *Client) QueryRCSTemplateWithOptions(request *QueryRCSTemplateRequest, runtime *dara.RuntimeOptions) (_result *QueryRCSTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.TemplateCode) {
		query["TemplateCode"] = request.TemplateCode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryRCSTemplate"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryRCSTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a 5G message template.
//
// Description:
//
// ### Before you begin
//
// A 5G message template has been created by calling the [CreateRCSTemplate](~~CreateRCSTemplate~~) operation.
//
// ### Description
//
// You can query the complete information of a template by template code, including the template content, variable rules, floating menu, review status, and validity status.
//
// ### QPS limit
//
// The single-user QPS limit for this operation is 50 calls per second. If this limit is exceeded, the API call is throttled, which may affect your business. Call this operation as needed.
//
// @param request - QueryRCSTemplateRequest
//
// @return QueryRCSTemplateResponse
func (client *Client) QueryRCSTemplate(request *QueryRCSTemplateRequest) (_result *QueryRCSTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryRCSTemplateResponse{}
	_body, _err := client.QueryRCSTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of upstream 5G messages.
//
// @param request - QueryRCSUpRecordsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryRCSUpRecordsResponse
func (client *Client) QueryRCSUpRecordsWithOptions(request *QueryRCSUpRecordsRequest, runtime *dara.RuntimeOptions) (_result *QueryRCSUpRecordsResponse, _err error) {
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

	if !dara.IsNil(request.InReplyToRcsId) {
		query["InReplyToRcsId"] = request.InReplyToRcsId
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.PhoneNumber) {
		query["PhoneNumber"] = request.PhoneNumber
	}

	if !dara.IsNil(request.SendTimeEnd) {
		query["SendTimeEnd"] = request.SendTimeEnd
	}

	if !dara.IsNil(request.SendTimeStart) {
		query["SendTimeStart"] = request.SendTimeStart
	}

	if !dara.IsNil(request.SignName) {
		query["SignName"] = request.SignName
	}

	if !dara.IsNil(request.TemplateCode) {
		query["TemplateCode"] = request.TemplateCode
	}

	if !dara.IsNil(request.UpType) {
		query["UpType"] = request.UpType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryRCSUpRecords"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryRCSUpRecordsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of upstream 5G messages.
//
// @param request - QueryRCSUpRecordsRequest
//
// @return QueryRCSUpRecordsResponse
func (client *Client) QueryRCSUpRecords(request *QueryRCSUpRecordsRequest) (_result *QueryRCSUpRecordsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryRCSUpRecordsResponse{}
	_body, _err := client.QueryRCSUpRecordsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of a 5G message fixed menu for a specified version.
//
// Description:
//
// ## Before you begin
//
// You have upgraded a text message signature to a 5G message signature by calling the [UpgradeToRCSSignature](~~UpgradeToRCSSignature~~) operation, and created a fixed menu by calling the [AddRcsSignMenu](~~AddRcsSignMenu~~) operation.
//
// ## Usage notes
//
// You can only query the most recently submitted version, as well as versions that are partially or fully effective.
//
// ## QPS limit
//
// The queries per second (QPS) limit for a single user calling this operation is 50. If the limit is exceeded, API calls are throttled, which may affect your services. Make API calls at a reasonable rate.
//
// @param request - QueryRcsSignMenuByVersionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryRcsSignMenuByVersionResponse
func (client *Client) QueryRcsSignMenuByVersionWithOptions(request *QueryRcsSignMenuByVersionRequest, runtime *dara.RuntimeOptions) (_result *QueryRcsSignMenuByVersionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RcsMenuVersion) {
		query["RcsMenuVersion"] = request.RcsMenuVersion
	}

	if !dara.IsNil(request.SignName) {
		query["SignName"] = request.SignName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryRcsSignMenuByVersion"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryRcsSignMenuByVersionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a 5G message fixed menu for a specified version.
//
// Description:
//
// ## Before you begin
//
// You have upgraded a text message signature to a 5G message signature by calling the [UpgradeToRCSSignature](~~UpgradeToRCSSignature~~) operation, and created a fixed menu by calling the [AddRcsSignMenu](~~AddRcsSignMenu~~) operation.
//
// ## Usage notes
//
// You can only query the most recently submitted version, as well as versions that are partially or fully effective.
//
// ## QPS limit
//
// The queries per second (QPS) limit for a single user calling this operation is 50. If the limit is exceeded, API calls are throttled, which may affect your services. Make API calls at a reasonable rate.
//
// @param request - QueryRcsSignMenuByVersionRequest
//
// @return QueryRcsSignMenuByVersionResponse
func (client *Client) QueryRcsSignMenuByVersion(request *QueryRcsSignMenuByVersionRequest) (_result *QueryRcsSignMenuByVersionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryRcsSignMenuByVersionResponse{}
	_body, _err := client.QueryRcsSignMenuByVersionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the SMS sending records and sending status of a single phone number.
//
// Description:
//
// - This operation queries the details of SMS messages sent to a specific phone number on a specified date. You can also specify the sending serial number (BizId) to query a specific sending record for the phone number.
//
// - This operation only supports querying the sending details of a single phone number. To view the sending details of SMS messages in batches, call the [QuerySendStatistics](https://help.aliyun.com/document_detail/419276.html) operation to query the statistical details of SMS sending, or log on to the [Sending Record Query](https://dysms.console.aliyun.com/record) page in the console.
//
// ### QPS limit
//
// The QPS limit for a single user is 5,000 requests per second. If the limit is exceeded, API calls are throttled. Use the API properly.
//
// @param request - QuerySendDetailsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QuerySendDetailsResponse
func (client *Client) QuerySendDetailsWithOptions(request *QuerySendDetailsRequest, runtime *dara.RuntimeOptions) (_result *QuerySendDetailsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BizId) {
		query["BizId"] = request.BizId
	}

	if !dara.IsNil(request.CurrentPage) {
		query["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.PhoneNumber) {
		query["PhoneNumber"] = request.PhoneNumber
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.SendDate) {
		query["SendDate"] = request.SendDate
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QuerySendDetails"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QuerySendDetailsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the SMS sending records and sending status of a single phone number.
//
// Description:
//
// - This operation queries the details of SMS messages sent to a specific phone number on a specified date. You can also specify the sending serial number (BizId) to query a specific sending record for the phone number.
//
// - This operation only supports querying the sending details of a single phone number. To view the sending details of SMS messages in batches, call the [QuerySendStatistics](https://help.aliyun.com/document_detail/419276.html) operation to query the statistical details of SMS sending, or log on to the [Sending Record Query](https://dysms.console.aliyun.com/record) page in the console.
//
// ### QPS limit
//
// The QPS limit for a single user is 5,000 requests per second. If the limit is exceeded, API calls are throttled. Use the API properly.
//
// @param request - QuerySendDetailsRequest
//
// @return QuerySendDetailsResponse
func (client *Client) QuerySendDetails(request *QuerySendDetailsRequest) (_result *QuerySendDetailsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QuerySendDetailsResponse{}
	_body, _err := client.QuerySendDetailsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of SMS sending statistics, including the sending time, the number of successfully sent messages, and the number of received receipts.
//
// Description:
//
// - If the selected time range is long, you can view the records by page. Specify the number of SMS details to display on each page and the page number to view the sending records by page.
//
// - You can log on to the [Short Message Service console](https://dysms.console.aliyun.com/dysms.htm#/overview) and choose **Business Statistics*	- > **Sending Records*	- to query the sending details.
//
// @param request - QuerySendStatisticsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QuerySendStatisticsResponse
func (client *Client) QuerySendStatisticsWithOptions(request *QuerySendStatisticsRequest, runtime *dara.RuntimeOptions) (_result *QuerySendStatisticsResponse, _err error) {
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

	if !dara.IsNil(request.IsGlobe) {
		query["IsGlobe"] = request.IsGlobe
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PageIndex) {
		query["PageIndex"] = request.PageIndex
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.SignName) {
		query["SignName"] = request.SignName
	}

	if !dara.IsNil(request.SkuCode) {
		query["SkuCode"] = request.SkuCode
	}

	if !dara.IsNil(request.StartDate) {
		query["StartDate"] = request.StartDate
	}

	if !dara.IsNil(request.TemplateType) {
		query["TemplateType"] = request.TemplateType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QuerySendStatistics"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QuerySendStatisticsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of SMS sending statistics, including the sending time, the number of successfully sent messages, and the number of received receipts.
//
// Description:
//
// - If the selected time range is long, you can view the records by page. Specify the number of SMS details to display on each page and the page number to view the sending records by page.
//
// - You can log on to the [Short Message Service console](https://dysms.console.aliyun.com/dysms.htm#/overview) and choose **Business Statistics*	- > **Sending Records*	- to query the sending details.
//
// @param request - QuerySendStatisticsRequest
//
// @return QuerySendStatisticsResponse
func (client *Client) QuerySendStatistics(request *QuerySendStatisticsRequest) (_result *QuerySendStatisticsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QuerySendStatisticsResponse{}
	_body, _err := client.QuerySendStatisticsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the status of a short URL to determine whether the short URL is available.
//
// Description:
//
//	Notice: Short Message Service (SMS) does not support this operation.
//
// ### QPS limit
//
// The single-user QPS limit for this operation is 20 calls per second. If this limit is exceeded, the API calls are throttled, which may affect your business. Call this operation appropriately.
//
// @param request - QueryShortUrlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryShortUrlResponse
func (client *Client) QueryShortUrlWithOptions(request *QueryShortUrlRequest, runtime *dara.RuntimeOptions) (_result *QueryShortUrlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ShortUrl) {
		body["ShortUrl"] = request.ShortUrl
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryShortUrl"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryShortUrlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the status of a short URL to determine whether the short URL is available.
//
// Description:
//
//	Notice: Short Message Service (SMS) does not support this operation.
//
// ### QPS limit
//
// The single-user QPS limit for this operation is 20 calls per second. If this limit is exceeded, the API calls are throttled, which may affect your business. Call this operation appropriately.
//
// @param request - QueryShortUrlRequest
//
// @return QueryShortUrlResponse
func (client *Client) QueryShortUrl(request *QueryShortUrlRequest) (_result *QueryShortUrlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryShortUrlResponse{}
	_body, _err := client.QueryShortUrlWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of a single SMS qualification.
//
// Description:
//
// - This operation queries the details of a single qualification, including enterprise information, legal representative information, and administrator information.
//
// - To query all qualifications under your current account or to query review details, call [Query qualification list](~~QuerySmsQualificationRecord~~).
//
// - Due to the real-name registration requirements for SMS signatures, the volume of qualification review tickets is growing rapidly, and the review time may be extended. Please be patient. The review is expected to be completed within 2 business days (review working hours: Monday to Sunday, 09:00 to 19:00, postponed on statutory holidays). In special cases, the review time may be further extended. Please be patient.
//
// @param request - QuerySingleSmsQualificationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QuerySingleSmsQualificationResponse
func (client *Client) QuerySingleSmsQualificationWithOptions(request *QuerySingleSmsQualificationRequest, runtime *dara.RuntimeOptions) (_result *QuerySingleSmsQualificationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OrderId) {
		query["OrderId"] = request.OrderId
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.QualificationGroupId) {
		query["QualificationGroupId"] = request.QualificationGroupId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QuerySingleSmsQualification"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QuerySingleSmsQualificationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a single SMS qualification.
//
// Description:
//
// - This operation queries the details of a single qualification, including enterprise information, legal representative information, and administrator information.
//
// - To query all qualifications under your current account or to query review details, call [Query qualification list](~~QuerySmsQualificationRecord~~).
//
// - Due to the real-name registration requirements for SMS signatures, the volume of qualification review tickets is growing rapidly, and the review time may be extended. Please be patient. The review is expected to be completed within 2 business days (review working hours: Monday to Sunday, 09:00 to 19:00, postponed on statutory holidays). In special cases, the review time may be further extended. Please be patient.
//
// @param request - QuerySingleSmsQualificationRequest
//
// @return QuerySingleSmsQualificationResponse
func (client *Client) QuerySingleSmsQualification(request *QuerySingleSmsQualificationRequest) (_result *QuerySingleSmsQualificationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QuerySingleSmsQualificationResponse{}
	_body, _err := client.QuerySingleSmsQualificationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of ICP filings.
//
// Description:
//
// Queries the details of ICP filings based on a list of ICP filing IDs. For example, you can obtain ICP filing IDs by calling signature query operations such as QuerySmsSignList or GetSmsSign, and then use this operation to query the details.
//
// @param tmpReq - QuerySmsAppIcpRecordRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QuerySmsAppIcpRecordResponse
func (client *Client) QuerySmsAppIcpRecordWithOptions(tmpReq *QuerySmsAppIcpRecordRequest, runtime *dara.RuntimeOptions) (_result *QuerySmsAppIcpRecordResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &QuerySmsAppIcpRecordShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.AppIcpRecordIdList) {
		request.AppIcpRecordIdListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.AppIcpRecordIdList, dara.String("AppIcpRecordIdList"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppIcpRecordIdListShrink) {
		query["AppIcpRecordIdList"] = request.AppIcpRecordIdListShrink
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QuerySmsAppIcpRecord"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QuerySmsAppIcpRecordResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of ICP filings.
//
// Description:
//
// Queries the details of ICP filings based on a list of ICP filing IDs. For example, you can obtain ICP filing IDs by calling signature query operations such as QuerySmsSignList or GetSmsSign, and then use this operation to query the details.
//
// @param request - QuerySmsAppIcpRecordRequest
//
// @return QuerySmsAppIcpRecordResponse
func (client *Client) QuerySmsAppIcpRecord(request *QuerySmsAppIcpRecordRequest) (_result *QuerySmsAppIcpRecordResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QuerySmsAppIcpRecordResponse{}
	_body, _err := client.QuerySmsAppIcpRecordWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries created authorization letters to view the review status and authorized signature scope.
//
// Description:
//
// - Supports full query or conditional query:
//
//   - **Full query**: Queries all authorization letters under your current account. No parameters are required. This is the default query mode.
//
//   - **Conditional query**: Supports querying by authorization letter ID, signature name, and authorization letter review status. Specify the parameters that you want to use for filtering.
//
// - Review time: Due to the real-name registration requirements for SMS signatures, the volume of qualification verification tickets is increasing rapidly, which may extend the review time. The review is expected to be completed within two business days. SMS signatures and templates are expected to be reviewed within 2 hours after submission. If government or enterprise entities are involved, the review is generally completed within two business days. In case of upgraded verification, a large number of review tasks, or non-working hours, the review time may be extended (review working hours: Monday to Sunday, 09:00 to 19:00, postponed on statutory holidays).
//
// @param tmpReq - QuerySmsAuthorizationLetterRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QuerySmsAuthorizationLetterResponse
func (client *Client) QuerySmsAuthorizationLetterWithOptions(tmpReq *QuerySmsAuthorizationLetterRequest, runtime *dara.RuntimeOptions) (_result *QuerySmsAuthorizationLetterResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &QuerySmsAuthorizationLetterShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.AuthorizationLetterIdList) {
		request.AuthorizationLetterIdListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.AuthorizationLetterIdList, dara.String("AuthorizationLetterIdList"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AuthorizationLetterIdListShrink) {
		query["AuthorizationLetterIdList"] = request.AuthorizationLetterIdListShrink
	}

	if !dara.IsNil(request.OrganizationCode) {
		query["OrganizationCode"] = request.OrganizationCode
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.SignName) {
		query["SignName"] = request.SignName
	}

	if !dara.IsNil(request.State) {
		query["State"] = request.State
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QuerySmsAuthorizationLetter"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QuerySmsAuthorizationLetterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries created authorization letters to view the review status and authorized signature scope.
//
// Description:
//
// - Supports full query or conditional query:
//
//   - **Full query**: Queries all authorization letters under your current account. No parameters are required. This is the default query mode.
//
//   - **Conditional query**: Supports querying by authorization letter ID, signature name, and authorization letter review status. Specify the parameters that you want to use for filtering.
//
// - Review time: Due to the real-name registration requirements for SMS signatures, the volume of qualification verification tickets is increasing rapidly, which may extend the review time. The review is expected to be completed within two business days. SMS signatures and templates are expected to be reviewed within 2 hours after submission. If government or enterprise entities are involved, the review is generally completed within two business days. In case of upgraded verification, a large number of review tasks, or non-working hours, the review time may be extended (review working hours: Monday to Sunday, 09:00 to 19:00, postponed on statutory holidays).
//
// @param request - QuerySmsAuthorizationLetterRequest
//
// @return QuerySmsAuthorizationLetterResponse
func (client *Client) QuerySmsAuthorizationLetter(request *QuerySmsAuthorizationLetterRequest) (_result *QuerySmsAuthorizationLetterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QuerySmsAuthorizationLetterResponse{}
	_body, _err := client.QuerySmsAuthorizationLetterWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of SMS qualifications and their qualification verification details, and supports conditional filtered queries.
//
// Description:
//
// - Supports full or conditional queries:
//
//   - **Full query**: Queries all SMS qualifications under your current account. No parameters are required. This is the default query mode.
//
//   - **Conditional query**: Queries SMS qualifications based on the qualification name, enterprise name, legal representative name, review status, review ticket ID, or qualification purpose. Specify the parameters you want to filter by.
//
// - This operation is used to query qualifications and their review information. To query the specific information of a single qualification, such as enterprise information, legal representative information, and administrator information, call the [Query the details of a single SMS qualification](~~QuerySingleSmsQualification~~) operation.
//
// - Due to the real-name registration requirements for SMS signatures, the number of qualification verification tickets is growing rapidly, and the qualification verification time may be extended. Please wait patiently. The qualification verification is expected to be completed within 2 business days (qualification verification business hours: Monday to Sunday, 09:00 to 19:00, extended on statutory holidays). In special cases, the qualification verification time may be further extended. Please wait patiently.
//
// - If a qualification fails the qualification verification, the qualification verification remark `AuditRemark` returns the reason for the failure. Refer to [Suggestions for handling qualification verification failures](~~2384377#a96cc318b94x1~~), call the [Update an SMS qualification](~~UpdateSmsQualification~~) operation, or modify the qualification information on the [Qualification Management](https://dysms.console.aliyun.com/domestic/text/qualification) page in the console, and then resubmit the qualification for verification.
//
// @param request - QuerySmsQualificationRecordRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QuerySmsQualificationRecordResponse
func (client *Client) QuerySmsQualificationRecordWithOptions(request *QuerySmsQualificationRecordRequest, runtime *dara.RuntimeOptions) (_result *QuerySmsQualificationRecordResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CompanyName) {
		query["CompanyName"] = request.CompanyName
	}

	if !dara.IsNil(request.LegalPersonName) {
		query["LegalPersonName"] = request.LegalPersonName
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PageNo) {
		query["PageNo"] = request.PageNo
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.QualificationGroupName) {
		query["QualificationGroupName"] = request.QualificationGroupName
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.State) {
		query["State"] = request.State
	}

	if !dara.IsNil(request.UseBySelf) {
		query["UseBySelf"] = request.UseBySelf
	}

	if !dara.IsNil(request.WorkOrderId) {
		query["WorkOrderId"] = request.WorkOrderId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QuerySmsQualificationRecord"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QuerySmsQualificationRecordResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of SMS qualifications and their qualification verification details, and supports conditional filtered queries.
//
// Description:
//
// - Supports full or conditional queries:
//
//   - **Full query**: Queries all SMS qualifications under your current account. No parameters are required. This is the default query mode.
//
//   - **Conditional query**: Queries SMS qualifications based on the qualification name, enterprise name, legal representative name, review status, review ticket ID, or qualification purpose. Specify the parameters you want to filter by.
//
// - This operation is used to query qualifications and their review information. To query the specific information of a single qualification, such as enterprise information, legal representative information, and administrator information, call the [Query the details of a single SMS qualification](~~QuerySingleSmsQualification~~) operation.
//
// - Due to the real-name registration requirements for SMS signatures, the number of qualification verification tickets is growing rapidly, and the qualification verification time may be extended. Please wait patiently. The qualification verification is expected to be completed within 2 business days (qualification verification business hours: Monday to Sunday, 09:00 to 19:00, extended on statutory holidays). In special cases, the qualification verification time may be further extended. Please wait patiently.
//
// - If a qualification fails the qualification verification, the qualification verification remark `AuditRemark` returns the reason for the failure. Refer to [Suggestions for handling qualification verification failures](~~2384377#a96cc318b94x1~~), call the [Update an SMS qualification](~~UpdateSmsQualification~~) operation, or modify the qualification information on the [Qualification Management](https://dysms.console.aliyun.com/domestic/text/qualification) page in the console, and then resubmit the qualification for verification.
//
// @param request - QuerySmsQualificationRecordRequest
//
// @return QuerySmsQualificationRecordResponse
func (client *Client) QuerySmsQualificationRecord(request *QuerySmsQualificationRecordRequest) (_result *QuerySmsQualificationRecordResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QuerySmsQualificationRecordResponse{}
	_body, _err := client.QuerySmsQualificationRecordWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the review status of a signature.
//
// Description:
//
// - In accordance with the regulations of the Ministry of Industry and Information Technology and the [relevant requirements](https://help.aliyun.com/document_detail/2806975.html) of carriers, Alibaba Cloud has upgraded the features of signature-related API operations. Use the new [GetSmsSign - Query signature details](https://help.aliyun.com/document_detail/2807429.html) operation. The response parameters of the new operation return more signature details than the original operation.
//
// - Review time: Generally, Alibaba Cloud completes the review within 2 hours after a signature is submitted. The review working hours are from 09:00 to 19:00 (UTC+8) Monday to Sunday, excluding public holidays. Submit your application before 18:00.
//
// - If a signature fails the review, the reason for the failure is returned. Refer to [Suggestions for handling SMS review failures](https://help.aliyun.com/document_detail/65990.html), call the [ModifySmsTemplate](https://help.aliyun.com/document_detail/419287.html) operation, or modify the SMS signature on the [Signature Management](https://dysms.console.aliyun.com/domestic/text) page.
//
// - This operation queries the review details of a single signature by signature name. You can call the [QuerySmsSignList](https://help.aliyun.com/document_detail/419288.html) operation to query the details of all signatures under your current account.
//
// @param request - QuerySmsSignRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QuerySmsSignResponse
func (client *Client) QuerySmsSignWithOptions(request *QuerySmsSignRequest, runtime *dara.RuntimeOptions) (_result *QuerySmsSignResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.SignName) {
		query["SignName"] = request.SignName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QuerySmsSign"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QuerySmsSignResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the review status of a signature.
//
// Description:
//
// - In accordance with the regulations of the Ministry of Industry and Information Technology and the [relevant requirements](https://help.aliyun.com/document_detail/2806975.html) of carriers, Alibaba Cloud has upgraded the features of signature-related API operations. Use the new [GetSmsSign - Query signature details](https://help.aliyun.com/document_detail/2807429.html) operation. The response parameters of the new operation return more signature details than the original operation.
//
// - Review time: Generally, Alibaba Cloud completes the review within 2 hours after a signature is submitted. The review working hours are from 09:00 to 19:00 (UTC+8) Monday to Sunday, excluding public holidays. Submit your application before 18:00.
//
// - If a signature fails the review, the reason for the failure is returned. Refer to [Suggestions for handling SMS review failures](https://help.aliyun.com/document_detail/65990.html), call the [ModifySmsTemplate](https://help.aliyun.com/document_detail/419287.html) operation, or modify the SMS signature on the [Signature Management](https://dysms.console.aliyun.com/domestic/text) page.
//
// - This operation queries the review details of a single signature by signature name. You can call the [QuerySmsSignList](https://help.aliyun.com/document_detail/419288.html) operation to query the details of all signatures under your current account.
//
// @param request - QuerySmsSignRequest
//
// @return QuerySmsSignResponse
func (client *Client) QuerySmsSign(request *QuerySmsSignRequest) (_result *QuerySmsSignResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QuerySmsSignResponse{}
	_body, _err := client.QuerySmsSignWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries all signatures under your account, allowing you to view signature details, including the signature approval status, signature type, and signature name.
//
// Description:
//
// This operation queries the signature details that were **initially created*	- or **most recently approved*	- under your current account. To query additional information such as common scenarios content or file materials uploaded during the application, invoke the [GetSmsSign](~~GetSmsSign~~) operation to query the approval details of a single signature by signature name.
//
// @param request - QuerySmsSignListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QuerySmsSignListResponse
func (client *Client) QuerySmsSignListWithOptions(request *QuerySmsSignListRequest, runtime *dara.RuntimeOptions) (_result *QuerySmsSignListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PageIndex) {
		query["PageIndex"] = request.PageIndex
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QuerySmsSignList"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QuerySmsSignListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries all signatures under your account, allowing you to view signature details, including the signature approval status, signature type, and signature name.
//
// Description:
//
// This operation queries the signature details that were **initially created*	- or **most recently approved*	- under your current account. To query additional information such as common scenarios content or file materials uploaded during the application, invoke the [GetSmsSign](~~GetSmsSign~~) operation to query the approval details of a single signature by signature name.
//
// @param request - QuerySmsSignListRequest
//
// @return QuerySmsSignListResponse
func (client *Client) QuerySmsSignList(request *QuerySmsSignListRequest) (_result *QuerySmsSignListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QuerySmsSignListResponse{}
	_body, _err := client.QuerySmsSignListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Deprecated: OpenAPI QuerySmsTemplate is deprecated, please use Dysmsapi::2017-05-25::GetSmsTemplate instead.
//
// Summary:
//
// This API operation is offline.
//
// Description:
//
// - In accordance with the regulations of the Ministry of Industry and Information Technology (MIIT) and the [relevant requirements](https://help.aliyun.com/document_detail/2806975.html) of carriers, Alibaba Cloud has upgraded the features of template-related API operations. Use the new [GetSmsTemplate - Query template review details](https://help.aliyun.com/document_detail/2807433.html) API operation. The new API operation returns more template details in the response parameters than the original API operation.
//
// - Review time: In most cases, Alibaba Cloud completes the review within 2 hours after a template is submitted. The review working hours are from 09:00 to 19:00 from Monday to Sunday, and the time is extended for statutory holidays. Submit your application before 18:00.
//
// - If a template fails the review, the cause of the failure is returned. Refer to [Suggestions for handling SMS review failures](https://help.aliyun.com/document_detail/65990.html), call the [ModifySmsTemplate](https://help.aliyun.com/document_detail/419287.html) API operation, or modify the SMS template on the [Template Management](https://dysms.console.aliyun.com/domestic/text/template) page.
//
// - The QuerySmsTemplate API operation queries the review details of a single template by template code. The [QuerySmsTemplateList](https://help.aliyun.com/document_detail/419288.html) API operation queries the details of all templates under your current account.
//
// @param request - QuerySmsTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QuerySmsTemplateResponse
func (client *Client) QuerySmsTemplateWithOptions(request *QuerySmsTemplateRequest, runtime *dara.RuntimeOptions) (_result *QuerySmsTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.TemplateCode) {
		query["TemplateCode"] = request.TemplateCode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QuerySmsTemplate"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QuerySmsTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Deprecated: OpenAPI QuerySmsTemplate is deprecated, please use Dysmsapi::2017-05-25::GetSmsTemplate instead.
//
// Summary:
//
// This API operation is offline.
//
// Description:
//
// - In accordance with the regulations of the Ministry of Industry and Information Technology (MIIT) and the [relevant requirements](https://help.aliyun.com/document_detail/2806975.html) of carriers, Alibaba Cloud has upgraded the features of template-related API operations. Use the new [GetSmsTemplate - Query template review details](https://help.aliyun.com/document_detail/2807433.html) API operation. The new API operation returns more template details in the response parameters than the original API operation.
//
// - Review time: In most cases, Alibaba Cloud completes the review within 2 hours after a template is submitted. The review working hours are from 09:00 to 19:00 from Monday to Sunday, and the time is extended for statutory holidays. Submit your application before 18:00.
//
// - If a template fails the review, the cause of the failure is returned. Refer to [Suggestions for handling SMS review failures](https://help.aliyun.com/document_detail/65990.html), call the [ModifySmsTemplate](https://help.aliyun.com/document_detail/419287.html) API operation, or modify the SMS template on the [Template Management](https://dysms.console.aliyun.com/domestic/text/template) page.
//
// - The QuerySmsTemplate API operation queries the review details of a single template by template code. The [QuerySmsTemplateList](https://help.aliyun.com/document_detail/419288.html) API operation queries the details of all templates under your current account.
//
// @param request - QuerySmsTemplateRequest
//
// @return QuerySmsTemplateResponse
// Deprecated
func (client *Client) QuerySmsTemplate(request *QuerySmsTemplateRequest) (_result *QuerySmsTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QuerySmsTemplateResponse{}
	_body, _err := client.QuerySmsTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries all templates under your account to facilitate viewing template details, including the review status, templatetype, and template content.
//
// Description:
//
// - This operation queries the details of all templates under your current account. If you need to query more information such as the template variable content and the file materials uploaded during the application, you can call the [GetSmsTemplate](~~GetSmsTemplate~~) operation to query the review details of a single template by template code.
//
// - You can also log on to the [Template Management](https://dysms.console.aliyun.com/domestic/text/template) page in the Short Message Service console to view the details of all templates under your current account.
//
// @param request - QuerySmsTemplateListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QuerySmsTemplateListResponse
func (client *Client) QuerySmsTemplateListWithOptions(request *QuerySmsTemplateListRequest, runtime *dara.RuntimeOptions) (_result *QuerySmsTemplateListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PageIndex) {
		query["PageIndex"] = request.PageIndex
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.SkuCode) {
		query["SkuCode"] = request.SkuCode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QuerySmsTemplateList"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QuerySmsTemplateListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries all templates under your account to facilitate viewing template details, including the review status, templatetype, and template content.
//
// Description:
//
// - This operation queries the details of all templates under your current account. If you need to query more information such as the template variable content and the file materials uploaded during the application, you can call the [GetSmsTemplate](~~GetSmsTemplate~~) operation to query the review details of a single template by template code.
//
// - You can also log on to the [Template Management](https://dysms.console.aliyun.com/domestic/text/template) page in the Short Message Service console to view the details of all templates under your current account.
//
// @param request - QuerySmsTemplateListRequest
//
// @return QuerySmsTemplateListResponse
func (client *Client) QuerySmsTemplateList(request *QuerySmsTemplateListRequest) (_result *QuerySmsTemplateListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QuerySmsTemplateListResponse{}
	_body, _err := client.QuerySmsTemplateListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of trademark entities.
//
// Description:
//
// Pass in a list of trademark IDs to retrieve trademark details.
//
// If you call a signature query operation (QuerySmsSignList/GetSmsSign), the response returns trademark IDs. You can then use this operation to query the details.
//
// @param tmpReq - QuerySmsTrademarkRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QuerySmsTrademarkResponse
func (client *Client) QuerySmsTrademarkWithOptions(tmpReq *QuerySmsTrademarkRequest, runtime *dara.RuntimeOptions) (_result *QuerySmsTrademarkResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &QuerySmsTrademarkShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.TrademarkIdList) {
		request.TrademarkIdListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TrademarkIdList, dara.String("TrademarkIdList"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.TrademarkIdListShrink) {
		query["TrademarkIdList"] = request.TrademarkIdListShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QuerySmsTrademark"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QuerySmsTrademarkResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of trademark entities.
//
// Description:
//
// Pass in a list of trademark IDs to retrieve trademark details.
//
// If you call a signature query operation (QuerySmsSignList/GetSmsSign), the response returns trademark IDs. You can then use this operation to query the details.
//
// @param request - QuerySmsTrademarkRequest
//
// @return QuerySmsTrademarkResponse
func (client *Client) QuerySmsTrademark(request *QuerySmsTrademarkRequest) (_result *QuerySmsTrademarkResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QuerySmsTrademarkResponse{}
	_body, _err := client.QuerySmsTrademarkWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Obtains an SMS verification code for verifying the administrator phone number when applying for SMS qualifications.
//
// Description:
//
// - After receiving the phone verification code, pass it to the `CertifyCode` parameter of the [Apply for SMS qualifications](~~SubmitSmsQualification~~) or [Update SMS qualifications](~~UpdateSmsQualification~~) operation.
//
// - You can call the [ValidPhoneCode](~~ValidPhoneCode~~) operation to check whether the SMS verification code is correct.
//
// - This operation has [rate limits](~~44335#section-0wh-xn6-0t7~~) for obtaining SMS verification codes. Do not call this operation frequently. A maximum of 1 message per minute, 5 messages per hour, and 10 messages per day can be sent to the same phone number.
//
// @param request - RequiredPhoneCodeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RequiredPhoneCodeResponse
func (client *Client) RequiredPhoneCodeWithOptions(request *RequiredPhoneCodeRequest, runtime *dara.RuntimeOptions) (_result *RequiredPhoneCodeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PhoneNo) {
		query["PhoneNo"] = request.PhoneNo
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RequiredPhoneCode"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RequiredPhoneCodeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Obtains an SMS verification code for verifying the administrator phone number when applying for SMS qualifications.
//
// Description:
//
// - After receiving the phone verification code, pass it to the `CertifyCode` parameter of the [Apply for SMS qualifications](~~SubmitSmsQualification~~) or [Update SMS qualifications](~~UpdateSmsQualification~~) operation.
//
// - You can call the [ValidPhoneCode](~~ValidPhoneCode~~) operation to check whether the SMS verification code is correct.
//
// - This operation has [rate limits](~~44335#section-0wh-xn6-0t7~~) for obtaining SMS verification codes. Do not call this operation frequently. A maximum of 1 message per minute, 5 messages per hour, and 10 messages per day can be sent to the same phone number.
//
// @param request - RequiredPhoneCodeRequest
//
// @return RequiredPhoneCodeResponse
func (client *Client) RequiredPhoneCode(request *RequiredPhoneCodeRequest) (_result *RequiredPhoneCodeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RequiredPhoneCodeResponse{}
	_body, _err := client.RequiredPhoneCodeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Sends card messages to multiple recipients in a batch.
//
// Description:
//
// - Sending card messages is a billable operation. You are not charged if the card message fails to be sent or rendered. For more information, see [Multimedia message pricing](https://help.aliyun.com/document_detail/437951.html).
//
// - Card messages are currently in the internal invitation phase. Contact your Alibaba Cloud account manager to apply for activation or contact [Alibaba Cloud pre-sales consultation](https://help.aliyun.com/document_detail/464625.html?spm=a2c4g.11186623.0.0.213219fcSn2Ykj#section-81n-72q-ybm).
//
// - Set the timeout period for card messages to 3 seconds or more. If a timeout failure occurs, check the receipt status before deciding whether to retry. Do not enable the SDK retry logic when calling this operation. Otherwise, the message may be sent multiple times. For more information about timeout and retry settings, see [Timeout mechanism](https://help.aliyun.com/document_detail/262079.html) and [Retry mechanism](https://help.aliyun.com/document_detail/262080.html).
//
// - Domestic messages, international messages, and multimedia messages do not support idempotence. Implement idempotence control to prevent duplicate operations caused by multiple retries.
//
// - Before sending card messages, add a card message template and ensure it passes the review. This operation verifies whether the phone number supports card messages. If the phone number does not support card messages, you can configure fallback to digital messages or text messages to improve the delivery rate.
//
// - When sending card messages in a batch, each phone number can use a different signature and a different fallback. You can send card messages to up to 100 phone numbers in a single request.
//
// ### QPS limit
//
// The single-user QPS limit for this operation is 1,000 calls per second. If this limit is exceeded, the API calls are throttled, which may affect your business. Call this operation appropriately.
//
// @param request - SendBatchCardSmsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SendBatchCardSmsResponse
func (client *Client) SendBatchCardSmsWithOptions(request *SendBatchCardSmsRequest, runtime *dara.RuntimeOptions) (_result *SendBatchCardSmsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CardTemplateCode) {
		query["CardTemplateCode"] = request.CardTemplateCode
	}

	if !dara.IsNil(request.CardTemplateParamJson) {
		query["CardTemplateParamJson"] = request.CardTemplateParamJson
	}

	if !dara.IsNil(request.DigitalTemplateCode) {
		query["DigitalTemplateCode"] = request.DigitalTemplateCode
	}

	if !dara.IsNil(request.DigitalTemplateParamJson) {
		query["DigitalTemplateParamJson"] = request.DigitalTemplateParamJson
	}

	if !dara.IsNil(request.FallbackType) {
		query["FallbackType"] = request.FallbackType
	}

	if !dara.IsNil(request.OutId) {
		query["OutId"] = request.OutId
	}

	if !dara.IsNil(request.PhoneNumberJson) {
		query["PhoneNumberJson"] = request.PhoneNumberJson
	}

	if !dara.IsNil(request.SignNameJson) {
		query["SignNameJson"] = request.SignNameJson
	}

	if !dara.IsNil(request.SmsTemplateCode) {
		query["SmsTemplateCode"] = request.SmsTemplateCode
	}

	if !dara.IsNil(request.SmsTemplateParamJson) {
		query["SmsTemplateParamJson"] = request.SmsTemplateParamJson
	}

	if !dara.IsNil(request.SmsUpExtendCodeJson) {
		query["SmsUpExtendCodeJson"] = request.SmsUpExtendCodeJson
	}

	if !dara.IsNil(request.TemplateCode) {
		query["TemplateCode"] = request.TemplateCode
	}

	if !dara.IsNil(request.TemplateParamJson) {
		query["TemplateParamJson"] = request.TemplateParamJson
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SendBatchCardSms"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SendBatchCardSmsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sends card messages to multiple recipients in a batch.
//
// Description:
//
// - Sending card messages is a billable operation. You are not charged if the card message fails to be sent or rendered. For more information, see [Multimedia message pricing](https://help.aliyun.com/document_detail/437951.html).
//
// - Card messages are currently in the internal invitation phase. Contact your Alibaba Cloud account manager to apply for activation or contact [Alibaba Cloud pre-sales consultation](https://help.aliyun.com/document_detail/464625.html?spm=a2c4g.11186623.0.0.213219fcSn2Ykj#section-81n-72q-ybm).
//
// - Set the timeout period for card messages to 3 seconds or more. If a timeout failure occurs, check the receipt status before deciding whether to retry. Do not enable the SDK retry logic when calling this operation. Otherwise, the message may be sent multiple times. For more information about timeout and retry settings, see [Timeout mechanism](https://help.aliyun.com/document_detail/262079.html) and [Retry mechanism](https://help.aliyun.com/document_detail/262080.html).
//
// - Domestic messages, international messages, and multimedia messages do not support idempotence. Implement idempotence control to prevent duplicate operations caused by multiple retries.
//
// - Before sending card messages, add a card message template and ensure it passes the review. This operation verifies whether the phone number supports card messages. If the phone number does not support card messages, you can configure fallback to digital messages or text messages to improve the delivery rate.
//
// - When sending card messages in a batch, each phone number can use a different signature and a different fallback. You can send card messages to up to 100 phone numbers in a single request.
//
// ### QPS limit
//
// The single-user QPS limit for this operation is 1,000 calls per second. If this limit is exceeded, the API calls are throttled, which may affect your business. Call this operation appropriately.
//
// @param request - SendBatchCardSmsRequest
//
// @return SendBatchCardSmsResponse
func (client *Client) SendBatchCardSms(request *SendBatchCardSmsRequest) (_result *SendBatchCardSmsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SendBatchCardSmsResponse{}
	_body, _err := client.SendBatchCardSmsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// This operation sends messages to different phone numbers using a single template, with different signatures and template variables for each recipient.
//
// Description:
//
// ### Basic information
//
// - You can send messages to a maximum of 100 phone numbers in a single call.
//
// - The global [endpoint](https://help.aliyun.com/document_detail/419270.html) is `dysmsapi.aliyuncs.com`. For a list of region-specific endpoints, see [Endpoints](https://help.aliyun.com/document_detail/419270.html).
//
// ### API calls
//
// - We recommend calling this operation using an SDK. For more information, see [Make your first API call](https://help.aliyun.com/document_detail/2841024.html).
//
// - To send messages from the console, see [Send group messages](https://help.aliyun.com/document_detail/108266.html).
//
// - To build your own API requests, see [V3 request body and signature mechanism](https://help.aliyun.com/document_detail/2593177.html).
//
// ### Usage notes
//
// - For domestic SMS, we recommend setting the timeout period to 1 second or longer. If a timeout occurs, check the delivery receipt status before you retry the request. For more information about timeout and retry settings, see [timeout mechanism](https://help.aliyun.com/document_detail/262079.html) and [retry mechanism](https://help.aliyun.com/document_detail/262080.html).
//
// - This operation does not support idempotence for domestic SMS, international SMS, or Multimedia Messaging Service (MMS) messages. You must implement your own idempotence controls to prevent duplicate operations caused by multiple retries.
//
// - This is a billable operation. For domestic SMS, you are charged based on the delivery receipt status from the carrier. You are not charged for messages that are successfully submitted but fail carrier delivery. For more information, see [Billing overview](https://help.aliyun.com/document_detail/44340.html).
//
//		Warning:
//
//	Batch message delivery may be delayed due to system capacity limits. For time-sensitive messages, such as verification codes or alert notifications, use the SendSms operation to send messages individually.
//
// ### QPS limit
//
// The Queries Per Second (QPS) limit for a single user is 5,000. Calls that exceed this limit are throttled. Plan your usage accordingly.
//
// @param request - SendBatchSmsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SendBatchSmsResponse
func (client *Client) SendBatchSmsWithOptions(request *SendBatchSmsRequest, runtime *dara.RuntimeOptions) (_result *SendBatchSmsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OutId) {
		query["OutId"] = request.OutId
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.TemplateCode) {
		query["TemplateCode"] = request.TemplateCode
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.PhoneNumberJson) {
		body["PhoneNumberJson"] = request.PhoneNumberJson
	}

	if !dara.IsNil(request.SignNameJson) {
		body["SignNameJson"] = request.SignNameJson
	}

	if !dara.IsNil(request.SmsUpExtendCodeJson) {
		body["SmsUpExtendCodeJson"] = request.SmsUpExtendCodeJson
	}

	if !dara.IsNil(request.TemplateParamJson) {
		body["TemplateParamJson"] = request.TemplateParamJson
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SendBatchSms"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SendBatchSmsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// This operation sends messages to different phone numbers using a single template, with different signatures and template variables for each recipient.
//
// Description:
//
// ### Basic information
//
// - You can send messages to a maximum of 100 phone numbers in a single call.
//
// - The global [endpoint](https://help.aliyun.com/document_detail/419270.html) is `dysmsapi.aliyuncs.com`. For a list of region-specific endpoints, see [Endpoints](https://help.aliyun.com/document_detail/419270.html).
//
// ### API calls
//
// - We recommend calling this operation using an SDK. For more information, see [Make your first API call](https://help.aliyun.com/document_detail/2841024.html).
//
// - To send messages from the console, see [Send group messages](https://help.aliyun.com/document_detail/108266.html).
//
// - To build your own API requests, see [V3 request body and signature mechanism](https://help.aliyun.com/document_detail/2593177.html).
//
// ### Usage notes
//
// - For domestic SMS, we recommend setting the timeout period to 1 second or longer. If a timeout occurs, check the delivery receipt status before you retry the request. For more information about timeout and retry settings, see [timeout mechanism](https://help.aliyun.com/document_detail/262079.html) and [retry mechanism](https://help.aliyun.com/document_detail/262080.html).
//
// - This operation does not support idempotence for domestic SMS, international SMS, or Multimedia Messaging Service (MMS) messages. You must implement your own idempotence controls to prevent duplicate operations caused by multiple retries.
//
// - This is a billable operation. For domestic SMS, you are charged based on the delivery receipt status from the carrier. You are not charged for messages that are successfully submitted but fail carrier delivery. For more information, see [Billing overview](https://help.aliyun.com/document_detail/44340.html).
//
//		Warning:
//
//	Batch message delivery may be delayed due to system capacity limits. For time-sensitive messages, such as verification codes or alert notifications, use the SendSms operation to send messages individually.
//
// ### QPS limit
//
// The Queries Per Second (QPS) limit for a single user is 5,000. Calls that exceed this limit are throttled. Plan your usage accordingly.
//
// @param request - SendBatchSmsRequest
//
// @return SendBatchSmsResponse
func (client *Client) SendBatchSms(request *SendBatchSmsRequest) (_result *SendBatchSmsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SendBatchSmsResponse{}
	_body, _err := client.SendBatchSmsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Sends a card short message.
//
// Description:
//
// - Sending card short messages is a billable operation. You are not charged if the card short message fails to be sent or rendered. For more information, see [Multimedia message pricing](https://help.aliyun.com/document_detail/437951.html).
//
// - Card short messages are currently in the internal invitation phase. Contact your Alibaba Cloud account manager to apply for activation or contact [Alibaba Cloud pre-sales consultation](https://help.aliyun.com/document_detail/464625.html?spm=a2c4g.11186623.0.0.213219fcSn2Ykj#section-81n-72q-ybm).
//
// - Set the timeout period for card short messages to 3 seconds or more. If a timeout failure occurs, check the receipt status before deciding whether to retry. Do not enable the SDK retry logic when calling this operation. Otherwise, the message may be sent multiple times. For more information about timeout and retry settings, see [Timeout mechanism](https://help.aliyun.com/document_detail/262079.html) and [Retry mechanism](https://help.aliyun.com/document_detail/262080.html).
//
// - Domestic messages, international messages, and multimedia messages do not support idempotence. Implement idempotence control to prevent duplicate operations caused by multiple retries.
//
// - Before sending a card short message, add a card short message template and ensure that the template passes the review. This operation verifies whether the phone number supports card short messages. If the phone number does not support card short messages, you can specify whether to fall back to a digital short message or a text short message to improve the delivery rate.
//
// ### QPS limit
//
// The single-user QPS limit for this operation is 1,000 calls per second. If this limit is exceeded, the API calls are throttled, which may affect your business. Call this operation appropriately.
//
// @param request - SendCardSmsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SendCardSmsResponse
func (client *Client) SendCardSmsWithOptions(request *SendCardSmsRequest, runtime *dara.RuntimeOptions) (_result *SendCardSmsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CardObjects) {
		query["CardObjects"] = request.CardObjects
	}

	if !dara.IsNil(request.CardTemplateCode) {
		query["CardTemplateCode"] = request.CardTemplateCode
	}

	if !dara.IsNil(request.DigitalTemplateCode) {
		query["DigitalTemplateCode"] = request.DigitalTemplateCode
	}

	if !dara.IsNil(request.DigitalTemplateParam) {
		query["DigitalTemplateParam"] = request.DigitalTemplateParam
	}

	if !dara.IsNil(request.FallbackType) {
		query["FallbackType"] = request.FallbackType
	}

	if !dara.IsNil(request.OutId) {
		query["OutId"] = request.OutId
	}

	if !dara.IsNil(request.SignName) {
		query["SignName"] = request.SignName
	}

	if !dara.IsNil(request.SmsTemplateCode) {
		query["SmsTemplateCode"] = request.SmsTemplateCode
	}

	if !dara.IsNil(request.SmsTemplateParam) {
		query["SmsTemplateParam"] = request.SmsTemplateParam
	}

	if !dara.IsNil(request.SmsUpExtendCode) {
		query["SmsUpExtendCode"] = request.SmsUpExtendCode
	}

	if !dara.IsNil(request.TemplateCode) {
		query["TemplateCode"] = request.TemplateCode
	}

	if !dara.IsNil(request.TemplateParam) {
		query["TemplateParam"] = request.TemplateParam
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SendCardSms"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SendCardSmsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sends a card short message.
//
// Description:
//
// - Sending card short messages is a billable operation. You are not charged if the card short message fails to be sent or rendered. For more information, see [Multimedia message pricing](https://help.aliyun.com/document_detail/437951.html).
//
// - Card short messages are currently in the internal invitation phase. Contact your Alibaba Cloud account manager to apply for activation or contact [Alibaba Cloud pre-sales consultation](https://help.aliyun.com/document_detail/464625.html?spm=a2c4g.11186623.0.0.213219fcSn2Ykj#section-81n-72q-ybm).
//
// - Set the timeout period for card short messages to 3 seconds or more. If a timeout failure occurs, check the receipt status before deciding whether to retry. Do not enable the SDK retry logic when calling this operation. Otherwise, the message may be sent multiple times. For more information about timeout and retry settings, see [Timeout mechanism](https://help.aliyun.com/document_detail/262079.html) and [Retry mechanism](https://help.aliyun.com/document_detail/262080.html).
//
// - Domestic messages, international messages, and multimedia messages do not support idempotence. Implement idempotence control to prevent duplicate operations caused by multiple retries.
//
// - Before sending a card short message, add a card short message template and ensure that the template passes the review. This operation verifies whether the phone number supports card short messages. If the phone number does not support card short messages, you can specify whether to fall back to a digital short message or a text short message to improve the delivery rate.
//
// ### QPS limit
//
// The single-user QPS limit for this operation is 1,000 calls per second. If this limit is exceeded, the API calls are throttled, which may affect your business. Call this operation appropriately.
//
// @param request - SendCardSmsRequest
//
// @return SendCardSmsResponse
func (client *Client) SendCardSms(request *SendCardSmsRequest) (_result *SendCardSmsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SendCardSmsResponse{}
	_body, _err := client.SendCardSmsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 发送物流短信
//
// @param request - SendLogisticsSmsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SendLogisticsSmsResponse
func (client *Client) SendLogisticsSmsWithOptions(request *SendLogisticsSmsRequest, runtime *dara.RuntimeOptions) (_result *SendLogisticsSmsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ExpressCompanyCode) {
		query["ExpressCompanyCode"] = request.ExpressCompanyCode
	}

	if !dara.IsNil(request.MailNo) {
		query["MailNo"] = request.MailNo
	}

	if !dara.IsNil(request.OutId) {
		query["OutId"] = request.OutId
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PlatformCompanyCode) {
		query["PlatformCompanyCode"] = request.PlatformCompanyCode
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.SignName) {
		query["SignName"] = request.SignName
	}

	if !dara.IsNil(request.TemplateCode) {
		query["TemplateCode"] = request.TemplateCode
	}

	if !dara.IsNil(request.TemplateParam) {
		query["TemplateParam"] = request.TemplateParam
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SendLogisticsSms"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SendLogisticsSmsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 发送物流短信
//
// @param request - SendLogisticsSmsRequest
//
// @return SendLogisticsSmsResponse
func (client *Client) SendLogisticsSms(request *SendLogisticsSmsRequest) (_result *SendLogisticsSmsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SendLogisticsSmsResponse{}
	_body, _err := client.SendLogisticsSmsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Sends an initial outbound 5G message.
//
// Description:
//
// ### Before you begin
//
// - You have upgraded a text message signature to a 5G message signature by calling the [UpgradeToRCSSignature](~~UpgradeToRCSSignature~~) operation.
//
// - You have created a 5G message template by calling the [CreateRCSTemplate](~~CreateRCSTemplate~~) operation, and the template has been approved.
//
// ### Usage notes
//
// - Supports sending 5G message templates such as plain text and rich media cards.
//
// - Initial outbound messages do not need to be associated with an inbound message ID.
//
// - If the terminal does not support 5G messages, the message automatically falls back to a text message.
//
// - Delivery results are pushed through receipt messages, which carry the BizId and OutId.
//
// ### Supported scope
//
// - Supported carriers: China Mobile, China Unicom, and China Telecom.
//
// - Supported terminals: Requires support from the terminal operating system or SMS app, and the corresponding switches must be enabled. Supported terminal operating systems and SMS apps include:
//
//   - iPhone 11 and later, with iOS 18.1 and later.
//
//   - Huawei HarmonyOS 2.0, or EMUI 9.0 to 11.0, with Messages app version 11.1.0.551 and later.
//
//   - Xiaomi 2 to 15, with SMS app version 12.3.2.7.
//
//   - Honor Magic OS or Magic UI 4.0 and later, with Smart SMS plugin 8.0.1.300 and later.
//
//   - vivo Android 7.0 and later, FuntouchOS or OriginOS, with Quick App framework version 1.09.40900 and later, and SMS app 6.0.0 and later.
//
//   - OPPO ColorOS 11 and later, or ColorOS 7.0 and later with Android 10 to 11, Quick App 5.7 and later, and SMS app 5.17 and later.
//
//   - Samsung OneUI 4.1 and later, with SMS app 13.2.20.13.
//
// - Mobile terminals must also enable switches for 5G, RCS messaging, smart SMS recognition, rich text SMS, smart information services, and information card display based on the device model.
//
// ### QPS limits
//
// - The QPS limit for a single user calling this operation is 1,000 requests per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate.
//
// - The maximum message sending rate is 300 messages per second. Messages that exceed the maximum sending rate are queued and sent one by one.
//
// @param request - SendRCSRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SendRCSResponse
func (client *Client) SendRCSWithOptions(request *SendRCSRequest, runtime *dara.RuntimeOptions) (_result *SendRCSResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FallbackStrategy) {
		query["FallbackStrategy"] = request.FallbackStrategy
	}

	if !dara.IsNil(request.OutId) {
		query["OutId"] = request.OutId
	}

	if !dara.IsNil(request.PhoneNumbers) {
		query["PhoneNumbers"] = request.PhoneNumbers
	}

	if !dara.IsNil(request.SignName) {
		query["SignName"] = request.SignName
	}

	if !dara.IsNil(request.TemplateCode) {
		query["TemplateCode"] = request.TemplateCode
	}

	if !dara.IsNil(request.TemplateParam) {
		query["TemplateParam"] = request.TemplateParam
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SendRCS"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SendRCSResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sends an initial outbound 5G message.
//
// Description:
//
// ### Before you begin
//
// - You have upgraded a text message signature to a 5G message signature by calling the [UpgradeToRCSSignature](~~UpgradeToRCSSignature~~) operation.
//
// - You have created a 5G message template by calling the [CreateRCSTemplate](~~CreateRCSTemplate~~) operation, and the template has been approved.
//
// ### Usage notes
//
// - Supports sending 5G message templates such as plain text and rich media cards.
//
// - Initial outbound messages do not need to be associated with an inbound message ID.
//
// - If the terminal does not support 5G messages, the message automatically falls back to a text message.
//
// - Delivery results are pushed through receipt messages, which carry the BizId and OutId.
//
// ### Supported scope
//
// - Supported carriers: China Mobile, China Unicom, and China Telecom.
//
// - Supported terminals: Requires support from the terminal operating system or SMS app, and the corresponding switches must be enabled. Supported terminal operating systems and SMS apps include:
//
//   - iPhone 11 and later, with iOS 18.1 and later.
//
//   - Huawei HarmonyOS 2.0, or EMUI 9.0 to 11.0, with Messages app version 11.1.0.551 and later.
//
//   - Xiaomi 2 to 15, with SMS app version 12.3.2.7.
//
//   - Honor Magic OS or Magic UI 4.0 and later, with Smart SMS plugin 8.0.1.300 and later.
//
//   - vivo Android 7.0 and later, FuntouchOS or OriginOS, with Quick App framework version 1.09.40900 and later, and SMS app 6.0.0 and later.
//
//   - OPPO ColorOS 11 and later, or ColorOS 7.0 and later with Android 10 to 11, Quick App 5.7 and later, and SMS app 5.17 and later.
//
//   - Samsung OneUI 4.1 and later, with SMS app 13.2.20.13.
//
// - Mobile terminals must also enable switches for 5G, RCS messaging, smart SMS recognition, rich text SMS, smart information services, and information card display based on the device model.
//
// ### QPS limits
//
// - The QPS limit for a single user calling this operation is 1,000 requests per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate.
//
// - The maximum message sending rate is 300 messages per second. Messages that exceed the maximum sending rate are queued and sent one by one.
//
// @param request - SendRCSRequest
//
// @return SendRCSResponse
func (client *Client) SendRCS(request *SendRCSRequest) (_result *SendRCSResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SendRCSResponse{}
	_body, _err := client.SendRCSWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Sends an interactive downstream 5G message to reply to an upstream message from a user.
//
// Description:
//
// ### Before you begin
//
// - You have upgraded a text message signature to a 5G message signature by calling the [UpgradeToRCSSignature](~~UpgradeToRCSSignature~~) operation.
//
// - You have created a 5G message template by calling the [CreateRCSTemplate](~~CreateRCSTemplate~~) operation, and the template has been approved.
//
// - You have received the upstream message receipt from the user and obtained the rcs_id from the receipt.
//
// ### Usage notes
//
// - An interactive downstream message must be associated with the RcsID of the user\\"s upstream message.
//
// - You can only specify the rcs_id of the user\\"s upstream message for InReplyToRcsID. Do not specify the ID of a downstream message.
//
// - The sending result is pushed through a receipt message. The receipt contains BizId and OutId.
//
// ### Supported scope
//
// - Supported carriers: China Mobile, China Unicom, and China Telecom.
//
// - Supported devices: The device operating system or SMS app must support 5G messages, and the corresponding switches must be turned on. Supported operating systems and SMS apps include:
//
//   - iPhone 11 or later with iOS 18.1 or later.
//
//   - Huawei HarmonyOS 2.0, or EMUI 9.0 to 11.0, with Messages app version 11.1.0.551 or later.
//
//   - Xiaomi 2 to 15 with SMS app version 12.3.2.7.
//
//   - Honor Magic OS or Magic UI 4.0 or later with Smart SMS plugin 8.0.1.300 or later.
//
//   - vivo devices with Android 7.0 or later, running FuntouchOS or OriginOS, with Quick App framework version 1.09.40900 or later and SMS app 6.0.0 or later.
//
//   - OPPO devices with ColorOS 11 or later, or ColorOS 7.0 or later with Android 10 to 11, Quick App 5.7 or later, and SMS app 5.17 or later.
//
//   - Samsung devices with One UI 4.1 or later and SMS app 13.2.20.13.
//
// - You must also turn on switches for 5G, RCS messages, smart SMS recognition, rich media SMS, smart information services, and information card display on the mobile device based on the device model.
//
// ### QPS limits
//
// - The queries per second (QPS) limit per user for this operation is 1,000. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate.
//
// - The maximum message sending rate is 300 messages per second. If the maximum rate is exceeded, messages are queued and sent one by one.
//
// @param request - SendRCSReplyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SendRCSReplyResponse
func (client *Client) SendRCSReplyWithOptions(request *SendRCSReplyRequest, runtime *dara.RuntimeOptions) (_result *SendRCSReplyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InReplyToRcsID) {
		query["InReplyToRcsID"] = request.InReplyToRcsID
	}

	if !dara.IsNil(request.OutId) {
		query["OutId"] = request.OutId
	}

	if !dara.IsNil(request.PhoneNumbers) {
		query["PhoneNumbers"] = request.PhoneNumbers
	}

	if !dara.IsNil(request.SignName) {
		query["SignName"] = request.SignName
	}

	if !dara.IsNil(request.TemplateCode) {
		query["TemplateCode"] = request.TemplateCode
	}

	if !dara.IsNil(request.TemplateParam) {
		query["TemplateParam"] = request.TemplateParam
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SendRCSReply"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SendRCSReplyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sends an interactive downstream 5G message to reply to an upstream message from a user.
//
// Description:
//
// ### Before you begin
//
// - You have upgraded a text message signature to a 5G message signature by calling the [UpgradeToRCSSignature](~~UpgradeToRCSSignature~~) operation.
//
// - You have created a 5G message template by calling the [CreateRCSTemplate](~~CreateRCSTemplate~~) operation, and the template has been approved.
//
// - You have received the upstream message receipt from the user and obtained the rcs_id from the receipt.
//
// ### Usage notes
//
// - An interactive downstream message must be associated with the RcsID of the user\\"s upstream message.
//
// - You can only specify the rcs_id of the user\\"s upstream message for InReplyToRcsID. Do not specify the ID of a downstream message.
//
// - The sending result is pushed through a receipt message. The receipt contains BizId and OutId.
//
// ### Supported scope
//
// - Supported carriers: China Mobile, China Unicom, and China Telecom.
//
// - Supported devices: The device operating system or SMS app must support 5G messages, and the corresponding switches must be turned on. Supported operating systems and SMS apps include:
//
//   - iPhone 11 or later with iOS 18.1 or later.
//
//   - Huawei HarmonyOS 2.0, or EMUI 9.0 to 11.0, with Messages app version 11.1.0.551 or later.
//
//   - Xiaomi 2 to 15 with SMS app version 12.3.2.7.
//
//   - Honor Magic OS or Magic UI 4.0 or later with Smart SMS plugin 8.0.1.300 or later.
//
//   - vivo devices with Android 7.0 or later, running FuntouchOS or OriginOS, with Quick App framework version 1.09.40900 or later and SMS app 6.0.0 or later.
//
//   - OPPO devices with ColorOS 11 or later, or ColorOS 7.0 or later with Android 10 to 11, Quick App 5.7 or later, and SMS app 5.17 or later.
//
//   - Samsung devices with One UI 4.1 or later and SMS app 13.2.20.13.
//
// - You must also turn on switches for 5G, RCS messages, smart SMS recognition, rich media SMS, smart information services, and information card display on the mobile device based on the device model.
//
// ### QPS limits
//
// - The queries per second (QPS) limit per user for this operation is 1,000. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate.
//
// - The maximum message sending rate is 300 messages per second. If the maximum rate is exceeded, messages are queued and sent one by one.
//
// @param request - SendRCSReplyRequest
//
// @return SendRCSReplyResponse
func (client *Client) SendRCSReply(request *SendRCSReplyRequest) (_result *SendRCSReplyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SendRCSReplyResponse{}
	_body, _err := client.SendRCSReplyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Sends an SMS message to one or more specified mobile numbers.
//
// Description:
//
// Use this API to send an SMS message to a single mobile number. This API also supports sending messages with the same signature and template variables to multiple mobile numbers, up to 1,000 per request. Note that bulk sending may experience some latency. If you need to send messages with different signatures or template variables to multiple recipients, use the [SendBatchSms](https://help.aliyun.com/document_detail/419274.html) API, which supports up to 100 mobile numbers per request.
//
// ### Usage notes
//
// - For SMS messages sent to the Chinese mainland, we recommend setting the timeout period to 1 second or longer. If a timeout occurs, check the delivery receipt status before retrying the request. For more information about timeout and retry settings, see [Timeout mechanism](https://help.aliyun.com/document_detail/262079.html) and [Retry mechanism](https://help.aliyun.com/document_detail/262080.html).
//
// - This API does not support idempotence for domestic, international, or multimedia SMS messages. You must implement your own idempotence controls to prevent sending duplicate messages during retries.
//
// - This is a billable API. For messages sent to the Chinese mainland, billing is based on the delivery receipt status from the carrier. You are not charged if the API call is successful but the carrier fails to deliver the message. For more information, see [Billing](https://help.aliyun.com/document_detail/44340.html).
//
// ### QPS limit
//
// This API has a queries per second (QPS) limit of 5,000 for each user. The system throttles calls that exceed this limit. To avoid throttling, use this API within the specified limit.
//
// @param request - SendSmsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SendSmsResponse
func (client *Client) SendSmsWithOptions(request *SendSmsRequest, runtime *dara.RuntimeOptions) (_result *SendSmsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OutId) {
		query["OutId"] = request.OutId
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PhoneNumbers) {
		query["PhoneNumbers"] = request.PhoneNumbers
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.SignName) {
		query["SignName"] = request.SignName
	}

	if !dara.IsNil(request.SmsUpExtendCode) {
		query["SmsUpExtendCode"] = request.SmsUpExtendCode
	}

	if !dara.IsNil(request.TemplateCode) {
		query["TemplateCode"] = request.TemplateCode
	}

	if !dara.IsNil(request.TemplateParam) {
		query["TemplateParam"] = request.TemplateParam
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SendSms"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SendSmsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sends an SMS message to one or more specified mobile numbers.
//
// Description:
//
// Use this API to send an SMS message to a single mobile number. This API also supports sending messages with the same signature and template variables to multiple mobile numbers, up to 1,000 per request. Note that bulk sending may experience some latency. If you need to send messages with different signatures or template variables to multiple recipients, use the [SendBatchSms](https://help.aliyun.com/document_detail/419274.html) API, which supports up to 100 mobile numbers per request.
//
// ### Usage notes
//
// - For SMS messages sent to the Chinese mainland, we recommend setting the timeout period to 1 second or longer. If a timeout occurs, check the delivery receipt status before retrying the request. For more information about timeout and retry settings, see [Timeout mechanism](https://help.aliyun.com/document_detail/262079.html) and [Retry mechanism](https://help.aliyun.com/document_detail/262080.html).
//
// - This API does not support idempotence for domestic, international, or multimedia SMS messages. You must implement your own idempotence controls to prevent sending duplicate messages during retries.
//
// - This is a billable API. For messages sent to the Chinese mainland, billing is based on the delivery receipt status from the carrier. You are not charged if the API call is successful but the carrier fails to deliver the message. For more information, see [Billing](https://help.aliyun.com/document_detail/44340.html).
//
// ### QPS limit
//
// This API has a queries per second (QPS) limit of 5,000 for each user. The system throttles calls that exceed this limit. To avoid throttling, use this API within the specified limit.
//
// @param request - SendSmsRequest
//
// @return SendSmsResponse
func (client *Client) SendSms(request *SendSmsRequest) (_result *SendSmsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SendSmsResponse{}
	_body, _err := client.SendSmsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Sends a test verification code SMS message.
//
// @param request - SendTestVerificationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SendTestVerificationResponse
func (client *Client) SendTestVerificationWithOptions(request *SendTestVerificationRequest, runtime *dara.RuntimeOptions) (_result *SendTestVerificationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Phone) {
		query["Phone"] = request.Phone
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SendTestVerification"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SendTestVerificationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sends a test verification code SMS message.
//
// @param request - SendTestVerificationRequest
//
// @return SendTestVerificationResponse
func (client *Client) SendTestVerification(request *SendTestVerificationRequest) (_result *SendTestVerificationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SendTestVerificationResponse{}
	_body, _err := client.SendTestVerificationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Reports the delivery status of each message (by MessageId) to the Alibaba Cloud international SMS platform.
//
// Description:
//
// Metric description:
//
// - OTP send volume: The number of verification codes sent.
//
// - OTP conversion volume: The number of verification codes converted. (The user successfully receives the verification code and reports it back.)
//
// Conversion rate = OTP conversion volume / OTP send volume.
//
// > The conversion rate feedback feature is somewhat intrusive to your business system. To prevent jitter in conversion rate API calls from affecting your business logic, consider the following:  - Use an asynchronous mode (such as a queue or event-driven approach) to call the API.  - Add a degradable solution to protect your business logic (such as manual degradation or automatic degradation using a circuit breaker).
//
// @param request - SmsConversionIntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SmsConversionIntlResponse
func (client *Client) SmsConversionIntlWithOptions(request *SmsConversionIntlRequest, runtime *dara.RuntimeOptions) (_result *SmsConversionIntlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConversionTime) {
		query["ConversionTime"] = request.ConversionTime
	}

	if !dara.IsNil(request.Delivered) {
		query["Delivered"] = request.Delivered
	}

	if !dara.IsNil(request.MessageId) {
		query["MessageId"] = request.MessageId
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SmsConversionIntl"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SmsConversionIntlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Reports the delivery status of each message (by MessageId) to the Alibaba Cloud international SMS platform.
//
// Description:
//
// Metric description:
//
// - OTP send volume: The number of verification codes sent.
//
// - OTP conversion volume: The number of verification codes converted. (The user successfully receives the verification code and reports it back.)
//
// Conversion rate = OTP conversion volume / OTP send volume.
//
// > The conversion rate feedback feature is somewhat intrusive to your business system. To prevent jitter in conversion rate API calls from affecting your business logic, consider the following:  - Use an asynchronous mode (such as a queue or event-driven approach) to call the API.  - Add a degradable solution to protect your business logic (such as manual degradation or automatic degradation using a circuit breaker).
//
// @param request - SmsConversionIntlRequest
//
// @return SmsConversionIntlResponse
func (client *Client) SmsConversionIntl(request *SmsConversionIntlRequest) (_result *SmsConversionIntlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SmsConversionIntlResponse{}
	_body, _err := client.SmsConversionIntlWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Applies for an SMS qualification. According to the real-name registration requirements of the Ministry of Industry and Information Technology (MIIT) and carriers, qualification certificate information of the signature owner is required for domestic SMS messages. Apply for an SMS qualification before applying for signatures and templates.
//
// Description:
//
// - Before submitting an application, read the [Qualification material instructions](https://help.aliyun.com/document_detail/2384377.html) and prepare the relevant qualification materials.
//
// - Currently, only users who have completed **verify your identity - Enterprise account*	- can use the API to apply for SMS qualifications. If your current Alibaba Cloud account has completed **verify your identity - Individual account**, apply for qualifications through the SMS Service [console](https://dysms.console.aliyun.com/domestic/text/qualification/add), or [upgrade to verify your identity - Enterprise account](https://help.aliyun.com/document_detail/37178.html). [View my account verification type](https://myaccount.console.aliyun.com/cert-info)
//
// - Batch applications for SMS qualifications are not supported. Leave an interval of at least 5 seconds between applications.
//
// @param tmpReq - SubmitSmsQualificationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitSmsQualificationResponse
func (client *Client) SubmitSmsQualificationWithOptions(tmpReq *SubmitSmsQualificationRequest, runtime *dara.RuntimeOptions) (_result *SubmitSmsQualificationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &SubmitSmsQualificationShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.BusinessLicensePics) {
		request.BusinessLicensePicsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.BusinessLicensePics, dara.String("BusinessLicensePics"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.OtherFiles) {
		request.OtherFilesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.OtherFiles, dara.String("OtherFiles"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AdminIDCardExpDate) {
		query["AdminIDCardExpDate"] = request.AdminIDCardExpDate
	}

	if !dara.IsNil(request.AdminIDCardFrontFace) {
		query["AdminIDCardFrontFace"] = request.AdminIDCardFrontFace
	}

	if !dara.IsNil(request.AdminIDCardNo) {
		query["AdminIDCardNo"] = request.AdminIDCardNo
	}

	if !dara.IsNil(request.AdminIDCardPic) {
		query["AdminIDCardPic"] = request.AdminIDCardPic
	}

	if !dara.IsNil(request.AdminIDCardType) {
		query["AdminIDCardType"] = request.AdminIDCardType
	}

	if !dara.IsNil(request.AdminName) {
		query["AdminName"] = request.AdminName
	}

	if !dara.IsNil(request.AdminPhoneNo) {
		query["AdminPhoneNo"] = request.AdminPhoneNo
	}

	if !dara.IsNil(request.BusinessLicensePicsShrink) {
		query["BusinessLicensePics"] = request.BusinessLicensePicsShrink
	}

	if !dara.IsNil(request.BussinessLicenseExpDate) {
		query["BussinessLicenseExpDate"] = request.BussinessLicenseExpDate
	}

	if !dara.IsNil(request.CertifyCode) {
		query["CertifyCode"] = request.CertifyCode
	}

	if !dara.IsNil(request.CompanyName) {
		query["CompanyName"] = request.CompanyName
	}

	if !dara.IsNil(request.CompanyType) {
		query["CompanyType"] = request.CompanyType
	}

	if !dara.IsNil(request.LegalPersonIDCardNo) {
		query["LegalPersonIDCardNo"] = request.LegalPersonIDCardNo
	}

	if !dara.IsNil(request.LegalPersonIDCardType) {
		query["LegalPersonIDCardType"] = request.LegalPersonIDCardType
	}

	if !dara.IsNil(request.LegalPersonIdCardBackSide) {
		query["LegalPersonIdCardBackSide"] = request.LegalPersonIdCardBackSide
	}

	if !dara.IsNil(request.LegalPersonIdCardEffTime) {
		query["LegalPersonIdCardEffTime"] = request.LegalPersonIdCardEffTime
	}

	if !dara.IsNil(request.LegalPersonIdCardFrontSide) {
		query["LegalPersonIdCardFrontSide"] = request.LegalPersonIdCardFrontSide
	}

	if !dara.IsNil(request.LegalPersonName) {
		query["LegalPersonName"] = request.LegalPersonName
	}

	if !dara.IsNil(request.OrganizationCode) {
		query["OrganizationCode"] = request.OrganizationCode
	}

	if !dara.IsNil(request.OtherFilesShrink) {
		query["OtherFiles"] = request.OtherFilesShrink
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.QualificationName) {
		query["QualificationName"] = request.QualificationName
	}

	if !dara.IsNil(request.Remark) {
		query["Remark"] = request.Remark
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.UseBySelf) {
		query["UseBySelf"] = request.UseBySelf
	}

	if !dara.IsNil(request.WhetherShare) {
		query["WhetherShare"] = request.WhetherShare
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitSmsQualification"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitSmsQualificationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Applies for an SMS qualification. According to the real-name registration requirements of the Ministry of Industry and Information Technology (MIIT) and carriers, qualification certificate information of the signature owner is required for domestic SMS messages. Apply for an SMS qualification before applying for signatures and templates.
//
// Description:
//
// - Before submitting an application, read the [Qualification material instructions](https://help.aliyun.com/document_detail/2384377.html) and prepare the relevant qualification materials.
//
// - Currently, only users who have completed **verify your identity - Enterprise account*	- can use the API to apply for SMS qualifications. If your current Alibaba Cloud account has completed **verify your identity - Individual account**, apply for qualifications through the SMS Service [console](https://dysms.console.aliyun.com/domestic/text/qualification/add), or [upgrade to verify your identity - Enterprise account](https://help.aliyun.com/document_detail/37178.html). [View my account verification type](https://myaccount.console.aliyun.com/cert-info)
//
// - Batch applications for SMS qualifications are not supported. Leave an interval of at least 5 seconds between applications.
//
// @param request - SubmitSmsQualificationRequest
//
// @return SubmitSmsQualificationResponse
func (client *Client) SubmitSmsQualification(request *SubmitSmsQualificationRequest) (_result *SubmitSmsQualificationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitSmsQualificationResponse{}
	_body, _err := client.SubmitSmsQualificationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Tags can mark resources, allowing enterprises or individuals to categorize templates of the same type for easier search and resource aggregation. Calls this operation to attach tags to SMS templates.
//
// Description:
//
// - Each template can have up to 20 tags attached.
//
// - Tag keys must be unique for the same template. If two tags with the same key but different values are set for a template, the new value overwrites the old value.
//
// - This feature applies only to China site domestic text messages of Short Message Service.
//
// ### QPS limit
//
// The single-user QPS limit for this operation is 50 calls per second. If this limit is exceeded, the API call is throttled, which may affect your business. Call this operation appropriately.
//
// @param request - TagResourcesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return TagResourcesResponse
func (client *Client) TagResourcesWithOptions(request *TagResourcesRequest, runtime *dara.RuntimeOptions) (_result *TagResourcesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ProdCode) {
		query["ProdCode"] = request.ProdCode
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceId) {
		query["ResourceId"] = request.ResourceId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.Tag) {
		query["Tag"] = request.Tag
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("TagResources"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &TagResourcesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Tags can mark resources, allowing enterprises or individuals to categorize templates of the same type for easier search and resource aggregation. Calls this operation to attach tags to SMS templates.
//
// Description:
//
// - Each template can have up to 20 tags attached.
//
// - Tag keys must be unique for the same template. If two tags with the same key but different values are set for a template, the new value overwrites the old value.
//
// - This feature applies only to China site domestic text messages of Short Message Service.
//
// ### QPS limit
//
// The single-user QPS limit for this operation is 50 calls per second. If this limit is exceeded, the API call is throttled, which may affect your business. Call this operation appropriately.
//
// @param request - TagResourcesRequest
//
// @return TagResourcesResponse
func (client *Client) TagResources(request *TagResourcesRequest) (_result *TagResourcesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &TagResourcesResponse{}
	_body, _err := client.TagResourcesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Tags can mark resources, allowing enterprises or individuals to categorize templates of the same type for easier search and resource aggregation. If a template is no longer applicable to its currently bound tags, you can unbind the tags from the template. You can delete a single tag or delete tags in batches.
//
// Description:
//
// ### QPS limit
//
// The QPS limit per user for this operation is 50 calls per second. If the limit is exceeded, API calls will be throttled, which may affect your business. Please call the operation reasonably.
//
// @param request - UntagResourcesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UntagResourcesResponse
func (client *Client) UntagResourcesWithOptions(request *UntagResourcesRequest, runtime *dara.RuntimeOptions) (_result *UntagResourcesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.All) {
		query["All"] = request.All
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ProdCode) {
		query["ProdCode"] = request.ProdCode
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceId) {
		query["ResourceId"] = request.ResourceId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.TagKey) {
		query["TagKey"] = request.TagKey
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UntagResources"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UntagResourcesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Tags can mark resources, allowing enterprises or individuals to categorize templates of the same type for easier search and resource aggregation. If a template is no longer applicable to its currently bound tags, you can unbind the tags from the template. You can delete a single tag or delete tags in batches.
//
// Description:
//
// ### QPS limit
//
// The QPS limit per user for this operation is 50 calls per second. If the limit is exceeded, API calls will be throttled, which may affect your business. Please call the operation reasonably.
//
// @param request - UntagResourcesRequest
//
// @return UntagResourcesResponse
func (client *Client) UntagResources(request *UntagResourcesRequest) (_result *UntagResourcesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UntagResourcesResponse{}
	_body, _err := client.UntagResourcesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 修改验证码签名
//
// @param request - UpdateExtCodeSignRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateExtCodeSignResponse
func (client *Client) UpdateExtCodeSignWithOptions(request *UpdateExtCodeSignRequest, runtime *dara.RuntimeOptions) (_result *UpdateExtCodeSignResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ExistExtCode) {
		query["ExistExtCode"] = request.ExistExtCode
	}

	if !dara.IsNil(request.NewExtCode) {
		query["NewExtCode"] = request.NewExtCode
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.SignName) {
		query["SignName"] = request.SignName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateExtCodeSign"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateExtCodeSignResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 修改验证码签名
//
// @param request - UpdateExtCodeSignRequest
//
// @return UpdateExtCodeSignResponse
func (client *Client) UpdateExtCodeSign(request *UpdateExtCodeSignRequest) (_result *UpdateExtCodeSignResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateExtCodeSignResponse{}
	_body, _err := client.UpdateExtCodeSignWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the signature information of an existing 5G message signature.
//
// Description:
//
// ## Before you begin
//
// Use the [UpgradeToRCSSignature](~~UpgradeToRCSSignature~~) operation to upgrade a text SMS signature to a 5G message signature.
//
// ## Instructions
//
// - The edited signature information is resubmitted for review and takes effect after approval.
//
// - The signature name SignName cannot be modified. It is used only to locate the 5G signature to edit.
//
// ### QPS limit
//
// The QPS limit for this operation is 50 calls per second per user. Requests that exceed this limit are throttled. Use this operation responsibly.
//
// @param request - UpdateRCSSignatureRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateRCSSignatureResponse
func (client *Client) UpdateRCSSignatureWithOptions(request *UpdateRCSSignatureRequest, runtime *dara.RuntimeOptions) (_result *UpdateRCSSignatureResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Category) {
		query["Category"] = request.Category
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.Latitude) {
		query["Latitude"] = request.Latitude
	}

	if !dara.IsNil(request.Logo) {
		query["Logo"] = request.Logo
	}

	if !dara.IsNil(request.Longitude) {
		query["Longitude"] = request.Longitude
	}

	if !dara.IsNil(request.OfficeAddress) {
		query["OfficeAddress"] = request.OfficeAddress
	}

	if !dara.IsNil(request.ServiceEmail) {
		query["ServiceEmail"] = request.ServiceEmail
	}

	if !dara.IsNil(request.ServicePhone) {
		query["ServicePhone"] = request.ServicePhone
	}

	if !dara.IsNil(request.ServiceTerms) {
		query["ServiceTerms"] = request.ServiceTerms
	}

	if !dara.IsNil(request.ServiceWebsite) {
		query["ServiceWebsite"] = request.ServiceWebsite
	}

	if !dara.IsNil(request.SignName) {
		query["SignName"] = request.SignName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateRCSSignature"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateRCSSignatureResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the signature information of an existing 5G message signature.
//
// Description:
//
// ## Before you begin
//
// Use the [UpgradeToRCSSignature](~~UpgradeToRCSSignature~~) operation to upgrade a text SMS signature to a 5G message signature.
//
// ## Instructions
//
// - The edited signature information is resubmitted for review and takes effect after approval.
//
// - The signature name SignName cannot be modified. It is used only to locate the 5G signature to edit.
//
// ### QPS limit
//
// The QPS limit for this operation is 50 calls per second per user. Requests that exceed this limit are throttled. Use this operation responsibly.
//
// @param request - UpdateRCSSignatureRequest
//
// @return UpdateRCSSignatureResponse
func (client *Client) UpdateRCSSignature(request *UpdateRCSSignatureRequest) (_result *UpdateRCSSignatureResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateRCSSignatureResponse{}
	_body, _err := client.UpdateRCSSignatureWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits a modification request to update SMS qualification information. The qualification re-enters the review process after submission.
//
// Description:
//
// - Qualifications under review cannot be modified. Wait for the review process to finish or [withdraw the application](https://dysms.console.aliyun.com/domestic/text/qualification) in the Short Message Service console before making modifications.
//
// - Modified SMS qualifications **must be reviewed again*	- (including approved qualifications). Upload materials that meet the specifications according to the [qualification material instructions](https://help.aliyun.com/document_detail/2384377.html).
//
// - You **cannot modify*	- the qualification name, application purpose, or unified social credit code.
//
// - Batch modification of SMS qualifications is not supported. Leave an interval of at least 5 seconds between modifications.
//
// @param tmpReq - UpdateSmsQualificationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateSmsQualificationResponse
func (client *Client) UpdateSmsQualificationWithOptions(tmpReq *UpdateSmsQualificationRequest, runtime *dara.RuntimeOptions) (_result *UpdateSmsQualificationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpdateSmsQualificationShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.BusinessLicensePics) {
		request.BusinessLicensePicsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.BusinessLicensePics, dara.String("BusinessLicensePics"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.OtherFiles) {
		request.OtherFilesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.OtherFiles, dara.String("OtherFiles"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AdminIDCardExpDate) {
		query["AdminIDCardExpDate"] = request.AdminIDCardExpDate
	}

	if !dara.IsNil(request.AdminIDCardFrontFace) {
		query["AdminIDCardFrontFace"] = request.AdminIDCardFrontFace
	}

	if !dara.IsNil(request.AdminIDCardNo) {
		query["AdminIDCardNo"] = request.AdminIDCardNo
	}

	if !dara.IsNil(request.AdminIDCardPic) {
		query["AdminIDCardPic"] = request.AdminIDCardPic
	}

	if !dara.IsNil(request.AdminIDCardType) {
		query["AdminIDCardType"] = request.AdminIDCardType
	}

	if !dara.IsNil(request.AdminName) {
		query["AdminName"] = request.AdminName
	}

	if !dara.IsNil(request.AdminPhoneNo) {
		query["AdminPhoneNo"] = request.AdminPhoneNo
	}

	if !dara.IsNil(request.BusinessLicensePicsShrink) {
		query["BusinessLicensePics"] = request.BusinessLicensePicsShrink
	}

	if !dara.IsNil(request.BussinessLicenseExpDate) {
		query["BussinessLicenseExpDate"] = request.BussinessLicenseExpDate
	}

	if !dara.IsNil(request.CertifyCode) {
		query["CertifyCode"] = request.CertifyCode
	}

	if !dara.IsNil(request.CompanyName) {
		query["CompanyName"] = request.CompanyName
	}

	if !dara.IsNil(request.LegalPersonIDCardNo) {
		query["LegalPersonIDCardNo"] = request.LegalPersonIDCardNo
	}

	if !dara.IsNil(request.LegalPersonIDCardType) {
		query["LegalPersonIDCardType"] = request.LegalPersonIDCardType
	}

	if !dara.IsNil(request.LegalPersonIdCardBackSide) {
		query["LegalPersonIdCardBackSide"] = request.LegalPersonIdCardBackSide
	}

	if !dara.IsNil(request.LegalPersonIdCardEffTime) {
		query["LegalPersonIdCardEffTime"] = request.LegalPersonIdCardEffTime
	}

	if !dara.IsNil(request.LegalPersonIdCardFrontSide) {
		query["LegalPersonIdCardFrontSide"] = request.LegalPersonIdCardFrontSide
	}

	if !dara.IsNil(request.LegalPersonName) {
		query["LegalPersonName"] = request.LegalPersonName
	}

	if !dara.IsNil(request.OrderId) {
		query["OrderId"] = request.OrderId
	}

	if !dara.IsNil(request.OtherFilesShrink) {
		query["OtherFiles"] = request.OtherFilesShrink
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.QualificationGroupId) {
		query["QualificationGroupId"] = request.QualificationGroupId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateSmsQualification"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateSmsQualificationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits a modification request to update SMS qualification information. The qualification re-enters the review process after submission.
//
// Description:
//
// - Qualifications under review cannot be modified. Wait for the review process to finish or [withdraw the application](https://dysms.console.aliyun.com/domestic/text/qualification) in the Short Message Service console before making modifications.
//
// - Modified SMS qualifications **must be reviewed again*	- (including approved qualifications). Upload materials that meet the specifications according to the [qualification material instructions](https://help.aliyun.com/document_detail/2384377.html).
//
// - You **cannot modify*	- the qualification name, application purpose, or unified social credit code.
//
// - Batch modification of SMS qualifications is not supported. Leave an interval of at least 5 seconds between modifications.
//
// @param request - UpdateSmsQualificationRequest
//
// @return UpdateSmsQualificationResponse
func (client *Client) UpdateSmsQualification(request *UpdateSmsQualificationRequest) (_result *UpdateSmsQualificationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateSmsQualificationResponse{}
	_body, _err := client.UpdateSmsQualificationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies SMS signatures that have failed the review or have been approved. After the modification, an autocommit is performed to commit the signature for review, and the signature enters the pending review state.
//
// Description:
//
// - For details about the changes between the new and original API operations, see [Announcement on updating the signature and template API operations of Short Message Service](https://help.aliyun.com/document_detail/2806975.html).
//
// - You can modify signatures that **failed the review*	- or **have been approved**. For more information, see [Suggestions for handling SMS review failures](https://help.aliyun.com/document_detail/65990.html). Call this API operation to modify the signature and resubmit it for review.
//
// - This API operation does not support editing the name of a signature that **failed the review**. To edit the name, go to the console. [Short Message Service signature console](https://dysms.console.aliyun.com/domestic/text/sign).
//
// - Signature information applied for through API operations is synchronized to the Short Message Service console. For related operations on signatures in the console, see [SMS signatures](https://help.aliyun.com/document_detail/108073.html).
//
// @param tmpReq - UpdateSmsSignRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateSmsSignResponse
func (client *Client) UpdateSmsSignWithOptions(tmpReq *UpdateSmsSignRequest, runtime *dara.RuntimeOptions) (_result *UpdateSmsSignResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpdateSmsSignShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.MoreData) {
		request.MoreDataShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.MoreData, dara.String("MoreData"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppIcpRecordId) {
		query["AppIcpRecordId"] = request.AppIcpRecordId
	}

	if !dara.IsNil(request.ApplySceneContent) {
		query["ApplySceneContent"] = request.ApplySceneContent
	}

	if !dara.IsNil(request.AuthorizationLetterId) {
		query["AuthorizationLetterId"] = request.AuthorizationLetterId
	}

	if !dara.IsNil(request.MoreDataShrink) {
		query["MoreData"] = request.MoreDataShrink
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.QualificationId) {
		query["QualificationId"] = request.QualificationId
	}

	if !dara.IsNil(request.Remark) {
		query["Remark"] = request.Remark
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.SignName) {
		query["SignName"] = request.SignName
	}

	if !dara.IsNil(request.SignSource) {
		query["SignSource"] = request.SignSource
	}

	if !dara.IsNil(request.SignType) {
		query["SignType"] = request.SignType
	}

	if !dara.IsNil(request.ThirdParty) {
		query["ThirdParty"] = request.ThirdParty
	}

	if !dara.IsNil(request.TrademarkId) {
		query["TrademarkId"] = request.TrademarkId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateSmsSign"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateSmsSignResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies SMS signatures that have failed the review or have been approved. After the modification, an autocommit is performed to commit the signature for review, and the signature enters the pending review state.
//
// Description:
//
// - For details about the changes between the new and original API operations, see [Announcement on updating the signature and template API operations of Short Message Service](https://help.aliyun.com/document_detail/2806975.html).
//
// - You can modify signatures that **failed the review*	- or **have been approved**. For more information, see [Suggestions for handling SMS review failures](https://help.aliyun.com/document_detail/65990.html). Call this API operation to modify the signature and resubmit it for review.
//
// - This API operation does not support editing the name of a signature that **failed the review**. To edit the name, go to the console. [Short Message Service signature console](https://dysms.console.aliyun.com/domestic/text/sign).
//
// - Signature information applied for through API operations is synchronized to the Short Message Service console. For related operations on signatures in the console, see [SMS signatures](https://help.aliyun.com/document_detail/108073.html).
//
// @param request - UpdateSmsSignRequest
//
// @return UpdateSmsSignResponse
func (client *Client) UpdateSmsSign(request *UpdateSmsSignRequest) (_result *UpdateSmsSignResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateSmsSignResponse{}
	_body, _err := client.UpdateSmsSignWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies an SMS template that failed the review. The modified template is automatically submitted for review after this operation is called.
//
// Description:
//
// - For details about the changes between the new and original operations, see [Announcement on updating signature and Related operations for Short Message Service](https://help.aliyun.com/document_detail/2806975.html).
//
// - Only templates that failed the review can be modified. Refer to [Suggestions for handling SMS review failures](https://help.aliyun.com/document_detail/65990.html), modify the template by calling this operation, and resubmit it for review.
//
// - Template modifications made through this operation are synchronized to the Short Message Service console. For console-based Related operations, see [SMS templates](https://help.aliyun.com/document_detail/108085.html).
//
// ### QPS limit
//
// The single-user QPS limit for this operation is 1,000 calls per second. If this limit is exceeded, the API calls are throttled, which may affect your business. Call this operation as appropriate.
//
// @param tmpReq - UpdateSmsTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateSmsTemplateResponse
func (client *Client) UpdateSmsTemplateWithOptions(tmpReq *UpdateSmsTemplateRequest, runtime *dara.RuntimeOptions) (_result *UpdateSmsTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpdateSmsTemplateShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.MoreData) {
		request.MoreDataShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.MoreData, dara.String("MoreData"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplySceneContent) {
		query["ApplySceneContent"] = request.ApplySceneContent
	}

	if !dara.IsNil(request.IntlType) {
		query["IntlType"] = request.IntlType
	}

	if !dara.IsNil(request.MoreDataShrink) {
		query["MoreData"] = request.MoreDataShrink
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.RelatedSignName) {
		query["RelatedSignName"] = request.RelatedSignName
	}

	if !dara.IsNil(request.Remark) {
		query["Remark"] = request.Remark
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.SaleSkuCode) {
		query["SaleSkuCode"] = request.SaleSkuCode
	}

	if !dara.IsNil(request.TemplateCode) {
		query["TemplateCode"] = request.TemplateCode
	}

	if !dara.IsNil(request.TemplateContent) {
		query["TemplateContent"] = request.TemplateContent
	}

	if !dara.IsNil(request.TemplateName) {
		query["TemplateName"] = request.TemplateName
	}

	if !dara.IsNil(request.TemplateRule) {
		query["TemplateRule"] = request.TemplateRule
	}

	if !dara.IsNil(request.TemplateType) {
		query["TemplateType"] = request.TemplateType
	}

	if !dara.IsNil(request.TrafficDriving) {
		query["TrafficDriving"] = request.TrafficDriving
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateSmsTemplate"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateSmsTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies an SMS template that failed the review. The modified template is automatically submitted for review after this operation is called.
//
// Description:
//
// - For details about the changes between the new and original operations, see [Announcement on updating signature and Related operations for Short Message Service](https://help.aliyun.com/document_detail/2806975.html).
//
// - Only templates that failed the review can be modified. Refer to [Suggestions for handling SMS review failures](https://help.aliyun.com/document_detail/65990.html), modify the template by calling this operation, and resubmit it for review.
//
// - Template modifications made through this operation are synchronized to the Short Message Service console. For console-based Related operations, see [SMS templates](https://help.aliyun.com/document_detail/108085.html).
//
// ### QPS limit
//
// The single-user QPS limit for this operation is 1,000 calls per second. If this limit is exceeded, the API calls are throttled, which may affect your business. Call this operation as appropriate.
//
// @param request - UpdateSmsTemplateRequest
//
// @return UpdateSmsTemplateResponse
func (client *Client) UpdateSmsTemplate(request *UpdateSmsTemplateRequest) (_result *UpdateSmsTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateSmsTemplateResponse{}
	_body, _err := client.UpdateSmsTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Upgrades an approved SMS signature to a 5G message signature.
//
// Description:
//
// Upgrades an approved SMS signature to a 5G message signature. After a successful upgrade, the system assigns a unique SignId and ChatbotCode to the signature for use in subsequent 5G message sending.
//
// ## Before you begin
//
// - You have created an SMS signature in the SMS console, and the signature approval status is **Approved**.
//
// - You have activated the 5G message service.
//
// ## Usage notes
//
// - After you submit a signature upgrade, the carrier must review it.
//
// - The fileKey for the Logo and BackgroundImage parameters must be obtained by uploading files through the [GetOSSInfoForUploadFile](~~GetOSSInfoForUploadFile~~) operation.
//
// @param request - UpgradeToRCSSignatureRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpgradeToRCSSignatureResponse
func (client *Client) UpgradeToRCSSignatureWithOptions(request *UpgradeToRCSSignatureRequest, runtime *dara.RuntimeOptions) (_result *UpgradeToRCSSignatureResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Category) {
		query["Category"] = request.Category
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.Latitude) {
		query["Latitude"] = request.Latitude
	}

	if !dara.IsNil(request.Logo) {
		query["Logo"] = request.Logo
	}

	if !dara.IsNil(request.Longitude) {
		query["Longitude"] = request.Longitude
	}

	if !dara.IsNil(request.OfficeAddress) {
		query["OfficeAddress"] = request.OfficeAddress
	}

	if !dara.IsNil(request.ServiceEmail) {
		query["ServiceEmail"] = request.ServiceEmail
	}

	if !dara.IsNil(request.ServicePhone) {
		query["ServicePhone"] = request.ServicePhone
	}

	if !dara.IsNil(request.ServiceTerms) {
		query["ServiceTerms"] = request.ServiceTerms
	}

	if !dara.IsNil(request.ServiceWebsite) {
		query["ServiceWebsite"] = request.ServiceWebsite
	}

	if !dara.IsNil(request.SignName) {
		query["SignName"] = request.SignName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpgradeToRCSSignature"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpgradeToRCSSignatureResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Upgrades an approved SMS signature to a 5G message signature.
//
// Description:
//
// Upgrades an approved SMS signature to a 5G message signature. After a successful upgrade, the system assigns a unique SignId and ChatbotCode to the signature for use in subsequent 5G message sending.
//
// ## Before you begin
//
// - You have created an SMS signature in the SMS console, and the signature approval status is **Approved**.
//
// - You have activated the 5G message service.
//
// ## Usage notes
//
// - After you submit a signature upgrade, the carrier must review it.
//
// - The fileKey for the Logo and BackgroundImage parameters must be obtained by uploading files through the [GetOSSInfoForUploadFile](~~GetOSSInfoForUploadFile~~) operation.
//
// @param request - UpgradeToRCSSignatureRequest
//
// @return UpgradeToRCSSignatureResponse
func (client *Client) UpgradeToRCSSignature(request *UpgradeToRCSSignatureRequest) (_result *UpgradeToRCSSignatureResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpgradeToRCSSignatureResponse{}
	_body, _err := client.UpgradeToRCSSignatureWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Verifies the phone number and the verification code received when applying for SMS qualifications, which requires administrator phone number verification.
//
// Description:
//
// - Call the [Get phone verification code](~~RequiredPhoneCode~~) operation first. Alibaba Cloud will send an SMS verification code to the phone number you provided.
//
// - This operation does not affect the SMS qualification application process and is only used to verify the SMS verification code. When actually applying, pass the verification code in the `CertifyCode` parameter of the [Apply for SMS qualification](~~SubmitSmsQualification~~) operation.
//
// @param request - ValidPhoneCodeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ValidPhoneCodeResponse
func (client *Client) ValidPhoneCodeWithOptions(request *ValidPhoneCodeRequest, runtime *dara.RuntimeOptions) (_result *ValidPhoneCodeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CertifyCode) {
		query["CertifyCode"] = request.CertifyCode
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PhoneNo) {
		query["PhoneNo"] = request.PhoneNo
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ValidPhoneCode"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ValidPhoneCodeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Verifies the phone number and the verification code received when applying for SMS qualifications, which requires administrator phone number verification.
//
// Description:
//
// - Call the [Get phone verification code](~~RequiredPhoneCode~~) operation first. Alibaba Cloud will send an SMS verification code to the phone number you provided.
//
// - This operation does not affect the SMS qualification application process and is only used to verify the SMS verification code. When actually applying, pass the verification code in the `CertifyCode` parameter of the [Apply for SMS qualification](~~SubmitSmsQualification~~) operation.
//
// @param request - ValidPhoneCodeRequest
//
// @return ValidPhoneCodeResponse
func (client *Client) ValidPhoneCode(request *ValidPhoneCodeRequest) (_result *ValidPhoneCodeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ValidPhoneCodeResponse{}
	_body, _err := client.ValidPhoneCodeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 物流短信运单号校验
//
// @param request - VerifyLogisticsSmsMailNoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return VerifyLogisticsSmsMailNoResponse
func (client *Client) VerifyLogisticsSmsMailNoWithOptions(request *VerifyLogisticsSmsMailNoRequest, runtime *dara.RuntimeOptions) (_result *VerifyLogisticsSmsMailNoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ExpressCompanyCode) {
		query["ExpressCompanyCode"] = request.ExpressCompanyCode
	}

	if !dara.IsNil(request.MailNo) {
		query["MailNo"] = request.MailNo
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PlatformCompanyCode) {
		query["PlatformCompanyCode"] = request.PlatformCompanyCode
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("VerifyLogisticsSmsMailNo"),
		Version:     dara.String("2017-05-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &VerifyLogisticsSmsMailNoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 物流短信运单号校验
//
// @param request - VerifyLogisticsSmsMailNoRequest
//
// @return VerifyLogisticsSmsMailNoResponse
func (client *Client) VerifyLogisticsSmsMailNo(request *VerifyLogisticsSmsMailNoRequest) (_result *VerifyLogisticsSmsMailNoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &VerifyLogisticsSmsMailNoResponse{}
	_body, _err := client.VerifyLogisticsSmsMailNoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}
