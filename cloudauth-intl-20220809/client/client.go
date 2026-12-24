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
	client.ProductId = dara.String("Cloudauth-intl")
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
	client.Endpoint, _err = client.GetEndpoint(dara.String("cloudauth-intl"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
	if _err != nil {
		return _err
	}

	return nil
}

func (client *Client) _postOSSObject(bucketName *string, form map[string]interface{}, runtime *dara.RuntimeOptions) (_result map[string]interface{}, _err error) {
	_runtime := dara.NewRuntimeObject(map[string]interface{}{
		"key":            dara.ToString(dara.Default(dara.StringValue(runtime.Key), dara.StringValue(client.Key))),
		"cert":           dara.ToString(dara.Default(dara.StringValue(runtime.Cert), dara.StringValue(client.Cert))),
		"ca":             dara.ToString(dara.Default(dara.StringValue(runtime.Ca), dara.StringValue(client.Ca))),
		"readTimeout":    dara.ForceInt(dara.Default(dara.IntValue(runtime.ReadTimeout), dara.IntValue(client.ReadTimeout))),
		"connectTimeout": dara.ForceInt(dara.Default(dara.IntValue(runtime.ConnectTimeout), dara.IntValue(client.ConnectTimeout))),
		"httpProxy":      dara.ToString(dara.Default(dara.StringValue(runtime.HttpProxy), dara.StringValue(client.HttpProxy))),
		"httpsProxy":     dara.ToString(dara.Default(dara.StringValue(runtime.HttpsProxy), dara.StringValue(client.HttpsProxy))),
		"noProxy":        dara.ToString(dara.Default(dara.StringValue(runtime.NoProxy), dara.StringValue(client.NoProxy))),
		"socks5Proxy":    dara.ToString(dara.Default(dara.StringValue(runtime.Socks5Proxy), dara.StringValue(client.Socks5Proxy))),
		"socks5NetWork":  dara.ToString(dara.Default(dara.StringValue(runtime.Socks5NetWork), dara.StringValue(client.Socks5NetWork))),
		"maxIdleConns":   dara.ForceInt(dara.Default(dara.IntValue(runtime.MaxIdleConns), dara.IntValue(client.MaxIdleConns))),
		"retryOptions":   client.RetryOptions,
		"ignoreSSL":      dara.ForceBoolean(dara.Default(dara.BoolValue(runtime.IgnoreSSL), false)),
		"tlsMinVersion":  dara.StringValue(client.TlsMinVersion),
	})

	var retryPolicyContext *dara.RetryPolicyContext
	var request_ *dara.Request
	var response_ *dara.Response
	var _resultErr error
	retriesAttempted := int(0)
	retryPolicyContext = &dara.RetryPolicyContext{
		RetriesAttempted: retriesAttempted,
	}

	_result = make(map[string]interface{})
	for dara.ShouldRetry(_runtime.RetryOptions, retryPolicyContext) {
		_resultErr = nil
		_backoffDelayTime := dara.GetBackoffDelay(_runtime.RetryOptions, retryPolicyContext)
		dara.Sleep(_backoffDelayTime)

		request_ = dara.NewRequest()
		boundary := dara.GetBoundary()
		tmp := dara.ToString(form["host"])
		host := dara.StringValue(bucketName) + "." + tmp
		request_.Protocol = dara.String("HTTPS")
		request_.Method = dara.String("POST")
		request_.Pathname = dara.String("/")
		request_.Headers = map[string]*string{
			"host":       dara.String(host),
			"date":       openapiutil.GetDateUTCString(),
			"user-agent": openapiutil.GetUserAgent(dara.String("")),
		}
		request_.Headers["content-type"] = dara.String("multipart/form-data; boundary=" + boundary)
		request_.Body = dara.ToFileForm(form, boundary)
		response_, _err = dara.DoRequest(request_, _runtime)
		if _err != nil {
			retriesAttempted++
			retryPolicyContext = &dara.RetryPolicyContext{
				RetriesAttempted: retriesAttempted,
				HttpRequest:      request_,
				HttpResponse:     response_,
				Exception:        _err,
			}
			_resultErr = _err
			continue
		}

		_result, _err = _postOSSObject_opResponse(response_)
		if _err != nil {
			retriesAttempted++
			retryPolicyContext = &dara.RetryPolicyContext{
				RetriesAttempted: retriesAttempted,
				HttpRequest:      request_,
				HttpResponse:     response_,
				Exception:        _err,
			}
			_resultErr = _err
			continue
		}

		return _result, _err
	}
	if dara.BoolValue(client.DisableSDKError) != true {
		_resultErr = dara.TeaSDKError(_resultErr)
	}
	return _result, _resultErr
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
// Adds a face image to a specified face group.
//
// @param request - AddFaceRecordRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddFaceRecordResponse
func (client *Client) AddFaceRecordWithOptions(request *AddFaceRecordRequest, runtime *dara.RuntimeOptions) (_result *AddFaceRecordResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.FaceGroupCode) {
		body["FaceGroupCode"] = request.FaceGroupCode
	}

	if !dara.IsNil(request.FacePicture) {
		body["FacePicture"] = request.FacePicture
	}

	if !dara.IsNil(request.FacePictureFile) {
		body["FacePictureFile"] = request.FacePictureFile
	}

	if !dara.IsNil(request.FacePictureUrl) {
		body["FacePictureUrl"] = request.FacePictureUrl
	}

	if !dara.IsNil(request.FaceQualityCheck) {
		body["FaceQualityCheck"] = request.FaceQualityCheck
	}

	if !dara.IsNil(request.MerchantUserId) {
		body["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.ProductCode) {
		body["ProductCode"] = request.ProductCode
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddFaceRecord"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddFaceRecordResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds a face image to a specified face group.
//
// @param request - AddFaceRecordRequest
//
// @return AddFaceRecordResponse
func (client *Client) AddFaceRecord(request *AddFaceRecordRequest) (_result *AddFaceRecordResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddFaceRecordResponse{}
	_body, _err := client.AddFaceRecordWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

func (client *Client) AddFaceRecordAdvance(request *AddFaceRecordAdvanceRequest, runtime *dara.RuntimeOptions) (_result *AddFaceRecordResponse, _err error) {
	// Step 0: init client
	if dara.IsNil(client.Credential) {
		_err = &openapi.ClientError{
			Code:    dara.String("InvalidCredentials"),
			Message: dara.String("Please set up the credentials correctly. If you are setting them through environment variables, please ensure that ALIBABA_CLOUD_ACCESS_KEY_ID and ALIBABA_CLOUD_ACCESS_KEY_SECRET are set correctly. See https://help.aliyun.com/zh/sdk/developer-reference/configure-the-alibaba-cloud-accesskey-environment-variable-on-linux-macos-and-windows-systems for more details."),
		}
		return _result, _err
	}

	credentialModel, _err := client.Credential.GetCredential()
	if _err != nil {
		return _result, _err
	}

	accessKeyId := dara.StringValue(credentialModel.AccessKeyId)
	accessKeySecret := dara.StringValue(credentialModel.AccessKeySecret)
	securityToken := dara.StringValue(credentialModel.SecurityToken)
	credentialType := dara.StringValue(credentialModel.Type)
	openPlatformEndpoint := dara.StringValue(client.OpenPlatformEndpoint)
	if dara.IsNil(dara.String(openPlatformEndpoint)) || openPlatformEndpoint == "" {
		openPlatformEndpoint = "openplatform.aliyuncs.com"
	}

	if dara.IsNil(dara.String(credentialType)) {
		credentialType = "access_key"
	}

	authConfig := &openapiutil.Config{
		AccessKeyId:     dara.String(accessKeyId),
		AccessKeySecret: dara.String(accessKeySecret),
		SecurityToken:   dara.String(securityToken),
		Type:            dara.String(credentialType),
		Endpoint:        dara.String(openPlatformEndpoint),
		Protocol:        client.Protocol,
		RegionId:        client.RegionId,
	}
	authClient, _err := openapi.NewClient(authConfig)
	if _err != nil {
		return _result, _err
	}

	authRequest := map[string]*string{
		"Product":  dara.String("Cloudauth-intl"),
		"RegionId": client.RegionId,
	}
	authReq := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(authRequest),
	}
	authParams := &openapiutil.Params{
		Action:      dara.String("AuthorizeFileUpload"),
		Version:     dara.String("2019-12-19"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	authResponse := map[string]interface{}{}
	fileObj := &dara.FileField{}
	ossHeader := map[string]interface{}{}
	tmpBody := map[string]interface{}{}
	useAccelerate := false
	authResponseBody := make(map[string]*string)
	addFaceRecordReq := &AddFaceRecordRequest{}
	openapiutil.Convert(request, addFaceRecordReq)
	if !dara.IsNil(request.FacePictureFileObject) {
		authResponse, _err = authClient.CallApi(authParams, authReq, runtime)
		if _err != nil {
			return _result, _err
		}

		tmpBody = dara.ToMap(authResponse["body"])
		useAccelerate = dara.ForceBoolean(tmpBody["UseAccelerate"])
		authResponseBody = openapiutil.StringifyMapValue(tmpBody)
		fileObj = &dara.FileField{
			Filename:    authResponseBody["ObjectKey"],
			Content:     request.FacePictureFileObject,
			ContentType: dara.String(""),
		}
		ossHeader = map[string]interface{}{
			"host":                  dara.StringValue(authResponseBody["Endpoint"]),
			"OSSAccessKeyId":        dara.StringValue(authResponseBody["AccessKeyId"]),
			"policy":                dara.StringValue(authResponseBody["EncodedPolicy"]),
			"Signature":             dara.StringValue(authResponseBody["Signature"]),
			"key":                   dara.StringValue(authResponseBody["ObjectKey"]),
			"file":                  fileObj,
			"success_action_status": "201",
		}
		_, _err = client._uploadOSSObject(authResponseBody["Bucket"], ossHeader, dara.Bool(useAccelerate), runtime)
		if _err != nil {
			return _result, _err
		}
		addFaceRecordReq.FacePictureFile = dara.String("http://" + dara.StringValue(authResponseBody["Bucket"]) + "." + dara.StringValue(authResponseBody["Endpoint"]) + "/" + dara.StringValue(authResponseBody["ObjectKey"]))
	}

	addFaceRecordResp, _err := client.AddFaceRecordWithOptions(addFaceRecordReq, runtime)
	if _err != nil {
		return _result, _err
	}

	_result = addFaceRecordResp
	return _result, _err
}

// Summary:
//
// Compares the similarity of addresses.
//
// Description:
//
// Standardizes and compares two addresses to check for consistency.
//
// @param request - AddressCompareIntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddressCompareIntlResponse
func (client *Client) AddressCompareIntlWithOptions(request *AddressCompareIntlRequest, runtime *dara.RuntimeOptions) (_result *AddressCompareIntlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DefaultCountry) {
		query["DefaultCountry"] = request.DefaultCountry
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.Text1) {
		query["Text1"] = request.Text1
	}

	if !dara.IsNil(request.Text2) {
		query["Text2"] = request.Text2
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddressCompareIntl"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddressCompareIntlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Compares the similarity of addresses.
//
// Description:
//
// Standardizes and compares two addresses to check for consistency.
//
// @param request - AddressCompareIntlRequest
//
// @return AddressCompareIntlResponse
func (client *Client) AddressCompareIntl(request *AddressCompareIntlRequest) (_result *AddressCompareIntlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddressCompareIntlResponse{}
	_body, _err := client.AddressCompareIntlWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Deprecated: OpenAPI AddressVerifyIntl is deprecated, please use Cloudauth-intl::2022-08-09::AddressVerifyV2Intl instead.
//
// Summary:
//
// Verifies whether a provided address belongs to the regular residence of a user based on carrier capabilities by using a mobile phone number and an address or coordinates.
//
// Description:
//
// Verifies whether a provided address belongs to the regular residence of a user based on carrier capabilities by using a mobile phone number and an address or coordinates.
//
// @param request - AddressVerifyIntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddressVerifyIntlResponse
func (client *Client) AddressVerifyIntlWithOptions(request *AddressVerifyIntlRequest, runtime *dara.RuntimeOptions) (_result *AddressVerifyIntlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AddressType) {
		query["AddressType"] = request.AddressType
	}

	if !dara.IsNil(request.DefaultCity) {
		query["DefaultCity"] = request.DefaultCity
	}

	if !dara.IsNil(request.DefaultCountry) {
		query["DefaultCountry"] = request.DefaultCountry
	}

	if !dara.IsNil(request.DefaultDistrict) {
		query["DefaultDistrict"] = request.DefaultDistrict
	}

	if !dara.IsNil(request.DefaultProvince) {
		query["DefaultProvince"] = request.DefaultProvince
	}

	if !dara.IsNil(request.Latitude) {
		query["Latitude"] = request.Latitude
	}

	if !dara.IsNil(request.Longitude) {
		query["Longitude"] = request.Longitude
	}

	if !dara.IsNil(request.Mobile) {
		query["Mobile"] = request.Mobile
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.Text) {
		query["Text"] = request.Text
	}

	if !dara.IsNil(request.VerifyType) {
		query["VerifyType"] = request.VerifyType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddressVerifyIntl"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddressVerifyIntlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Deprecated: OpenAPI AddressVerifyIntl is deprecated, please use Cloudauth-intl::2022-08-09::AddressVerifyV2Intl instead.
//
// Summary:
//
// Verifies whether a provided address belongs to the regular residence of a user based on carrier capabilities by using a mobile phone number and an address or coordinates.
//
// Description:
//
// Verifies whether a provided address belongs to the regular residence of a user based on carrier capabilities by using a mobile phone number and an address or coordinates.
//
// @param request - AddressVerifyIntlRequest
//
// @return AddressVerifyIntlResponse
// Deprecated
func (client *Client) AddressVerifyIntl(request *AddressVerifyIntlRequest) (_result *AddressVerifyIntlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddressVerifyIntlResponse{}
	_body, _err := client.AddressVerifyIntlWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Verifies the device address.
//
// Description:
//
// Determines whether the current device is located in an allowed country based on device-related information.
//
// @param request - AddressVerifyProRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddressVerifyProResponse
func (client *Client) AddressVerifyProWithOptions(request *AddressVerifyProRequest, runtime *dara.RuntimeOptions) (_result *AddressVerifyProResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.AllowedCountry) {
		body["AllowedCountry"] = request.AllowedCountry
	}

	if !dara.IsNil(request.DeviceToken) {
		body["DeviceToken"] = request.DeviceToken
	}

	if !dara.IsNil(request.ProductCode) {
		body["ProductCode"] = request.ProductCode
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddressVerifyPro"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddressVerifyProResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Verifies the device address.
//
// Description:
//
// Determines whether the current device is located in an allowed country based on device-related information.
//
// @param request - AddressVerifyProRequest
//
// @return AddressVerifyProResponse
func (client *Client) AddressVerifyPro(request *AddressVerifyProRequest) (_result *AddressVerifyProResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddressVerifyProResponse{}
	_body, _err := client.AddressVerifyProWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Verifies an address.
//
// @param request - AddressVerifyV2IntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddressVerifyV2IntlResponse
func (client *Client) AddressVerifyV2IntlWithOptions(request *AddressVerifyV2IntlRequest, runtime *dara.RuntimeOptions) (_result *AddressVerifyV2IntlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DeviceToken) {
		query["DeviceToken"] = request.DeviceToken
	}

	if !dara.IsNil(request.Mobile) {
		query["Mobile"] = request.Mobile
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.RegCountry) {
		query["RegCountry"] = request.RegCountry
	}

	if !dara.IsNil(request.Text) {
		query["Text"] = request.Text
	}

	if !dara.IsNil(request.VerifyType) {
		query["VerifyType"] = request.VerifyType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddressVerifyV2Intl"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddressVerifyV2IntlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Verifies an address.
//
// @param request - AddressVerifyV2IntlRequest
//
// @return AddressVerifyV2IntlResponse
func (client *Client) AddressVerifyV2Intl(request *AddressVerifyV2IntlRequest) (_result *AddressVerifyV2IntlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddressVerifyV2IntlResponse{}
	_body, _err := client.AddressVerifyV2IntlWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Provides the API operation for bank card elements, including two-element, three-element, and four-element bank card information.
//
// Description:
//
// Verifies bank card information, including two-element verification (name and bank card number), three-element verification (name, ID card number, and bank card number), and four-element verification (name, ID card number, mobile phone number, and bank card number).
//
// @param request - BankMetaVerifyIntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BankMetaVerifyIntlResponse
func (client *Client) BankMetaVerifyIntlWithOptions(request *BankMetaVerifyIntlRequest, runtime *dara.RuntimeOptions) (_result *BankMetaVerifyIntlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BankCard) {
		query["BankCard"] = request.BankCard
	}

	if !dara.IsNil(request.IdentifyNum) {
		query["IdentifyNum"] = request.IdentifyNum
	}

	if !dara.IsNil(request.IdentityType) {
		query["IdentityType"] = request.IdentityType
	}

	if !dara.IsNil(request.Mobile) {
		query["Mobile"] = request.Mobile
	}

	if !dara.IsNil(request.ParamType) {
		query["ParamType"] = request.ParamType
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.ProductType) {
		query["ProductType"] = request.ProductType
	}

	if !dara.IsNil(request.UserName) {
		query["UserName"] = request.UserName
	}

	if !dara.IsNil(request.VerifyMode) {
		query["VerifyMode"] = request.VerifyMode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("BankMetaVerifyIntl"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &BankMetaVerifyIntlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Provides the API operation for bank card elements, including two-element, three-element, and four-element bank card information.
//
// Description:
//
// Verifies bank card information, including two-element verification (name and bank card number), three-element verification (name, ID card number, and bank card number), and four-element verification (name, ID card number, mobile phone number, and bank card number).
//
// @param request - BankMetaVerifyIntlRequest
//
// @return BankMetaVerifyIntlResponse
func (client *Client) BankMetaVerifyIntl(request *BankMetaVerifyIntlRequest) (_result *BankMetaVerifyIntlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &BankMetaVerifyIntlResponse{}
	_body, _err := client.BankMetaVerifyIntlWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Deprecated: OpenAPI CardOcr is deprecated, please use Cloudauth-intl::2022-08-09::DocOcr instead.
//
// Summary:
//
// Performs OCR on ID cards and certificates through a server-side API.
//
// @param request - CardOcrRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CardOcrResponse
func (client *Client) CardOcrWithOptions(request *CardOcrRequest, runtime *dara.RuntimeOptions) (_result *CardOcrResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DocType) {
		query["DocType"] = request.DocType
	}

	if !dara.IsNil(request.IdFaceQuality) {
		query["IdFaceQuality"] = request.IdFaceQuality
	}

	if !dara.IsNil(request.IdOcrPictureUrl) {
		query["IdOcrPictureUrl"] = request.IdOcrPictureUrl
	}

	if !dara.IsNil(request.MerchantBizId) {
		query["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.MerchantUserId) {
		query["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.Ocr) {
		query["Ocr"] = request.Ocr
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.Spoof) {
		query["Spoof"] = request.Spoof
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.IdOcrPictureBase64) {
		body["IdOcrPictureBase64"] = request.IdOcrPictureBase64
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CardOcr"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CardOcrResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Deprecated: OpenAPI CardOcr is deprecated, please use Cloudauth-intl::2022-08-09::DocOcr instead.
//
// Summary:
//
// Performs OCR on ID cards and certificates through a server-side API.
//
// @param request - CardOcrRequest
//
// @return CardOcrResponse
// Deprecated
func (client *Client) CardOcr(request *CardOcrRequest) (_result *CardOcrResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CardOcrResponse{}
	_body, _err := client.CardOcrWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the detailed results of an authentication transaction. This operation is part of the SDK integration solution and must be used with the client SDK. Calling this operation alone cannot complete identity verification. (Product solutions: eKYC_PRO, eKYC, eKYC_NDI, FACE_IDU, FACE_VERIFY, FACE_LIVENESS_PRO, and ID_OCR_PRO). Purpose: After client-side authentication is completed, your server calls this operation by using the TransactionId to query the detailed authentication results from Alibaba Cloud. This operation only queries the results and does not trigger or perform verification.
//
// @param request - CheckResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CheckResultResponse
func (client *Client) CheckResultWithOptions(request *CheckResultRequest, runtime *dara.RuntimeOptions) (_result *CheckResultResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ExtraImageControlList) {
		query["ExtraImageControlList"] = request.ExtraImageControlList
	}

	if !dara.IsNil(request.IsReturnImage) {
		query["IsReturnImage"] = request.IsReturnImage
	}

	if !dara.IsNil(request.MerchantBizId) {
		query["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.ReturnFiveCategorySpoofResult) {
		query["ReturnFiveCategorySpoofResult"] = request.ReturnFiveCategorySpoofResult
	}

	if !dara.IsNil(request.TransactionId) {
		query["TransactionId"] = request.TransactionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CheckResult"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CheckResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the detailed results of an authentication transaction. This operation is part of the SDK integration solution and must be used with the client SDK. Calling this operation alone cannot complete identity verification. (Product solutions: eKYC_PRO, eKYC, eKYC_NDI, FACE_IDU, FACE_VERIFY, FACE_LIVENESS_PRO, and ID_OCR_PRO). Purpose: After client-side authentication is completed, your server calls this operation by using the TransactionId to query the detailed authentication results from Alibaba Cloud. This operation only queries the results and does not trigger or perform verification.
//
// @param request - CheckResultRequest
//
// @return CheckResultResponse
func (client *Client) CheckResult(request *CheckResultRequest) (_result *CheckResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CheckResultResponse{}
	_body, _err := client.CheckResultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the authentication log query.
//
// @param request - CheckVerifyLogRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CheckVerifyLogResponse
func (client *Client) CheckVerifyLogWithOptions(request *CheckVerifyLogRequest, runtime *dara.RuntimeOptions) (_result *CheckVerifyLogResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.MerchantBizId) {
		body["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.TransactionId) {
		body["TransactionId"] = request.TransactionId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CheckVerifyLog"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CheckVerifyLogResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the authentication log query.
//
// @param request - CheckVerifyLogRequest
//
// @return CheckVerifyLogResponse
func (client *Client) CheckVerifyLog(request *CheckVerifyLogRequest) (_result *CheckVerifyLogResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CheckVerifyLogResponse{}
	_body, _err := client.CheckVerifyLogWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the credential recognition results.
//
// Description:
//
// After you obtain the TransactionId, you can call this operation on the server to retrieve the corresponding authentication results.
//
// @param request - CredentialGetResultIntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CredentialGetResultIntlResponse
func (client *Client) CredentialGetResultIntlWithOptions(request *CredentialGetResultIntlRequest, runtime *dara.RuntimeOptions) (_result *CredentialGetResultIntlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.TransactionId) {
		query["TransactionId"] = request.TransactionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CredentialGetResultIntl"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CredentialGetResultIntlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the credential recognition results.
//
// Description:
//
// After you obtain the TransactionId, you can call this operation on the server to retrieve the corresponding authentication results.
//
// @param request - CredentialGetResultIntlRequest
//
// @return CredentialGetResultIntlResponse
func (client *Client) CredentialGetResultIntl(request *CredentialGetResultIntlRequest) (_result *CredentialGetResultIntlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CredentialGetResultIntlResponse{}
	_body, _err := client.CredentialGetResultIntlWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Uploads credential images, such as utility and credit card bills, and uses Qwen-VL to intelligently fetch the billing address and name through this API operation.
//
// Description:
//
// Uses AI technology to detect whether credentials, such as electronic utility and credit card bills, are forged, and extracts key information from the credentials.
//
// @param request - CredentialRecognitionIntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CredentialRecognitionIntlResponse
func (client *Client) CredentialRecognitionIntlWithOptions(request *CredentialRecognitionIntlRequest, runtime *dara.RuntimeOptions) (_result *CredentialRecognitionIntlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DocType) {
		query["DocType"] = request.DocType
	}

	if !dara.IsNil(request.FileInputType) {
		query["FileInputType"] = request.FileInputType
	}

	if !dara.IsNil(request.FraudCheck) {
		query["FraudCheck"] = request.FraudCheck
	}

	if !dara.IsNil(request.IdQuality) {
		query["IdQuality"] = request.IdQuality
	}

	if !dara.IsNil(request.OcrArea) {
		query["OcrArea"] = request.OcrArea
	}

	if !dara.IsNil(request.OcrTranslation) {
		query["OcrTranslation"] = request.OcrTranslation
	}

	if !dara.IsNil(request.OcrValueStandard) {
		query["OcrValueStandard"] = request.OcrValueStandard
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CheckRuleConfig) {
		body["CheckRuleConfig"] = request.CheckRuleConfig
	}

	if !dara.IsNil(request.CredentialOcrPictureBase64) {
		body["CredentialOcrPictureBase64"] = request.CredentialOcrPictureBase64
	}

	if !dara.IsNil(request.CredentialOcrPictureUrl) {
		body["CredentialOcrPictureUrl"] = request.CredentialOcrPictureUrl
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CredentialRecognitionIntl"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CredentialRecognitionIntlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Uploads credential images, such as utility and credit card bills, and uses Qwen-VL to intelligently fetch the billing address and name through this API operation.
//
// Description:
//
// Uses AI technology to detect whether credentials, such as electronic utility and credit card bills, are forged, and extracts key information from the credentials.
//
// @param request - CredentialRecognitionIntlRequest
//
// @return CredentialRecognitionIntlResponse
func (client *Client) CredentialRecognitionIntl(request *CredentialRecognitionIntlRequest) (_result *CredentialRecognitionIntlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CredentialRecognitionIntlResponse{}
	_body, _err := client.CredentialRecognitionIntlWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Provides an API operation to upload credential images, such as utility bills and credit card statements, and uses Qwen-VL to intelligently fetch the billing address and name.
//
// Description:
//
// Uses AI technology to detect whether credentials, such as electronic utility bills and credit card statements, are forged, and extracts key information from the credentials.
//
// @param request - CredentialRecognitionIntlV2Request
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CredentialRecognitionIntlV2Response
func (client *Client) CredentialRecognitionIntlV2WithOptions(request *CredentialRecognitionIntlV2Request, runtime *dara.RuntimeOptions) (_result *CredentialRecognitionIntlV2Response, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CredentialOcrPictureFile) {
		query["CredentialOcrPictureFile"] = request.CredentialOcrPictureFile
	}

	if !dara.IsNil(request.DocType) {
		query["DocType"] = request.DocType
	}

	if !dara.IsNil(request.FileInputType) {
		query["FileInputType"] = request.FileInputType
	}

	if !dara.IsNil(request.FraudCheck) {
		query["FraudCheck"] = request.FraudCheck
	}

	if !dara.IsNil(request.IdQuality) {
		query["IdQuality"] = request.IdQuality
	}

	if !dara.IsNil(request.OcrArea) {
		query["OcrArea"] = request.OcrArea
	}

	if !dara.IsNil(request.OcrTranslation) {
		query["OcrTranslation"] = request.OcrTranslation
	}

	if !dara.IsNil(request.OcrValueStandard) {
		query["OcrValueStandard"] = request.OcrValueStandard
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CheckRuleConfig) {
		body["CheckRuleConfig"] = request.CheckRuleConfig
	}

	if !dara.IsNil(request.CredentialOcrPictureBase64) {
		body["CredentialOcrPictureBase64"] = request.CredentialOcrPictureBase64
	}

	if !dara.IsNil(request.CredentialOcrPictureUrl) {
		body["CredentialOcrPictureUrl"] = request.CredentialOcrPictureUrl
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CredentialRecognitionIntlV2"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CredentialRecognitionIntlV2Response{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Provides an API operation to upload credential images, such as utility bills and credit card statements, and uses Qwen-VL to intelligently fetch the billing address and name.
//
// Description:
//
// Uses AI technology to detect whether credentials, such as electronic utility bills and credit card statements, are forged, and extracts key information from the credentials.
//
// @param request - CredentialRecognitionIntlV2Request
//
// @return CredentialRecognitionIntlV2Response
func (client *Client) CredentialRecognitionIntlV2(request *CredentialRecognitionIntlV2Request) (_result *CredentialRecognitionIntlV2Response, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CredentialRecognitionIntlV2Response{}
	_body, _err := client.CredentialRecognitionIntlV2WithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

func (client *Client) CredentialRecognitionIntlV2Advance(request *CredentialRecognitionIntlV2AdvanceRequest, runtime *dara.RuntimeOptions) (_result *CredentialRecognitionIntlV2Response, _err error) {
	// Step 0: init client
	if dara.IsNil(client.Credential) {
		_err = &openapi.ClientError{
			Code:    dara.String("InvalidCredentials"),
			Message: dara.String("Please set up the credentials correctly. If you are setting them through environment variables, please ensure that ALIBABA_CLOUD_ACCESS_KEY_ID and ALIBABA_CLOUD_ACCESS_KEY_SECRET are set correctly. See https://help.aliyun.com/zh/sdk/developer-reference/configure-the-alibaba-cloud-accesskey-environment-variable-on-linux-macos-and-windows-systems for more details."),
		}
		return _result, _err
	}

	credentialModel, _err := client.Credential.GetCredential()
	if _err != nil {
		return _result, _err
	}

	accessKeyId := dara.StringValue(credentialModel.AccessKeyId)
	accessKeySecret := dara.StringValue(credentialModel.AccessKeySecret)
	securityToken := dara.StringValue(credentialModel.SecurityToken)
	credentialType := dara.StringValue(credentialModel.Type)
	openPlatformEndpoint := dara.StringValue(client.OpenPlatformEndpoint)
	if dara.IsNil(dara.String(openPlatformEndpoint)) || openPlatformEndpoint == "" {
		openPlatformEndpoint = "openplatform.aliyuncs.com"
	}

	if dara.IsNil(dara.String(credentialType)) {
		credentialType = "access_key"
	}

	authConfig := &openapiutil.Config{
		AccessKeyId:     dara.String(accessKeyId),
		AccessKeySecret: dara.String(accessKeySecret),
		SecurityToken:   dara.String(securityToken),
		Type:            dara.String(credentialType),
		Endpoint:        dara.String(openPlatformEndpoint),
		Protocol:        client.Protocol,
		RegionId:        client.RegionId,
	}
	authClient, _err := openapi.NewClient(authConfig)
	if _err != nil {
		return _result, _err
	}

	authRequest := map[string]*string{
		"Product":  dara.String("Cloudauth-intl"),
		"RegionId": client.RegionId,
	}
	authReq := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(authRequest),
	}
	authParams := &openapiutil.Params{
		Action:      dara.String("AuthorizeFileUpload"),
		Version:     dara.String("2019-12-19"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	authResponse := map[string]interface{}{}
	fileObj := &dara.FileField{}
	ossHeader := map[string]interface{}{}
	tmpBody := map[string]interface{}{}
	useAccelerate := false
	authResponseBody := make(map[string]*string)
	credentialRecognitionIntlV2Req := &CredentialRecognitionIntlV2Request{}
	openapiutil.Convert(request, credentialRecognitionIntlV2Req)
	if !dara.IsNil(request.CredentialOcrPictureFileObject) {
		authResponse, _err = authClient.CallApi(authParams, authReq, runtime)
		if _err != nil {
			return _result, _err
		}

		tmpBody = dara.ToMap(authResponse["body"])
		useAccelerate = dara.ForceBoolean(tmpBody["UseAccelerate"])
		authResponseBody = openapiutil.StringifyMapValue(tmpBody)
		fileObj = &dara.FileField{
			Filename:    authResponseBody["ObjectKey"],
			Content:     request.CredentialOcrPictureFileObject,
			ContentType: dara.String(""),
		}
		ossHeader = map[string]interface{}{
			"host":                  dara.StringValue(authResponseBody["Endpoint"]),
			"OSSAccessKeyId":        dara.StringValue(authResponseBody["AccessKeyId"]),
			"policy":                dara.StringValue(authResponseBody["EncodedPolicy"]),
			"Signature":             dara.StringValue(authResponseBody["Signature"]),
			"key":                   dara.StringValue(authResponseBody["ObjectKey"]),
			"file":                  fileObj,
			"success_action_status": "201",
		}
		_, _err = client._uploadOSSObject(authResponseBody["Bucket"], ossHeader, dara.Bool(useAccelerate), runtime)
		if _err != nil {
			return _result, _err
		}
		credentialRecognitionIntlV2Req.CredentialOcrPictureFile = dara.String("http://" + dara.StringValue(authResponseBody["Bucket"]) + "." + dara.StringValue(authResponseBody["Endpoint"]) + "/" + dara.StringValue(authResponseBody["ObjectKey"]))
	}

	credentialRecognitionIntlV2Resp, _err := client.CredentialRecognitionIntlV2WithOptions(credentialRecognitionIntlV2Req, runtime)
	if _err != nil {
		return _result, _err
	}

	_result = credentialRecognitionIntlV2Resp
	return _result, _err
}

// Summary:
//
// Submits credential recognition information.
//
// Description:
//
// Initializes the credential recognition OCR operation to obtain a transactionId.
//
// @param request - CredentialSubmitIntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CredentialSubmitIntlResponse
func (client *Client) CredentialSubmitIntlWithOptions(request *CredentialSubmitIntlRequest, runtime *dara.RuntimeOptions) (_result *CredentialSubmitIntlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DocType) {
		query["DocType"] = request.DocType
	}

	if !dara.IsNil(request.FileInputType) {
		query["FileInputType"] = request.FileInputType
	}

	if !dara.IsNil(request.FraudCheck) {
		query["FraudCheck"] = request.FraudCheck
	}

	if !dara.IsNil(request.IdQuality) {
		query["IdQuality"] = request.IdQuality
	}

	if !dara.IsNil(request.MerchantBizId) {
		query["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.OcrArea) {
		query["OcrArea"] = request.OcrArea
	}

	if !dara.IsNil(request.OcrTranslation) {
		query["OcrTranslation"] = request.OcrTranslation
	}

	if !dara.IsNil(request.OcrValueStandard) {
		query["OcrValueStandard"] = request.OcrValueStandard
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.SceneCode) {
		query["SceneCode"] = request.SceneCode
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CheckRuleConfig) {
		body["CheckRuleConfig"] = request.CheckRuleConfig
	}

	if !dara.IsNil(request.CredentialOcrPictureBase64) {
		body["CredentialOcrPictureBase64"] = request.CredentialOcrPictureBase64
	}

	if !dara.IsNil(request.CredentialOcrPictureUrl) {
		body["CredentialOcrPictureUrl"] = request.CredentialOcrPictureUrl
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CredentialSubmitIntl"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CredentialSubmitIntlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits credential recognition information.
//
// Description:
//
// Initializes the credential recognition OCR operation to obtain a transactionId.
//
// @param request - CredentialSubmitIntlRequest
//
// @return CredentialSubmitIntlResponse
func (client *Client) CredentialSubmitIntl(request *CredentialSubmitIntlRequest) (_result *CredentialSubmitIntlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CredentialSubmitIntlResponse{}
	_body, _err := client.CredentialSubmitIntlWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits credential recognition information.
//
// Description:
//
// Initializes the credential recognition OCR operation to obtain a transactionId.
//
// @param request - CredentialSubmitIntlV2Request
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CredentialSubmitIntlV2Response
func (client *Client) CredentialSubmitIntlV2WithOptions(request *CredentialSubmitIntlV2Request, runtime *dara.RuntimeOptions) (_result *CredentialSubmitIntlV2Response, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CredentialOcrPictureFile) {
		query["CredentialOcrPictureFile"] = request.CredentialOcrPictureFile
	}

	if !dara.IsNil(request.DocType) {
		query["DocType"] = request.DocType
	}

	if !dara.IsNil(request.FileInputType) {
		query["FileInputType"] = request.FileInputType
	}

	if !dara.IsNil(request.FraudCheck) {
		query["FraudCheck"] = request.FraudCheck
	}

	if !dara.IsNil(request.IdQuality) {
		query["IdQuality"] = request.IdQuality
	}

	if !dara.IsNil(request.MerchantBizId) {
		query["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.OcrArea) {
		query["OcrArea"] = request.OcrArea
	}

	if !dara.IsNil(request.OcrTranslation) {
		query["OcrTranslation"] = request.OcrTranslation
	}

	if !dara.IsNil(request.OcrValueStandard) {
		query["OcrValueStandard"] = request.OcrValueStandard
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.SceneCode) {
		query["SceneCode"] = request.SceneCode
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CheckRuleConfig) {
		body["CheckRuleConfig"] = request.CheckRuleConfig
	}

	if !dara.IsNil(request.CredentialOcrPictureBase64) {
		body["CredentialOcrPictureBase64"] = request.CredentialOcrPictureBase64
	}

	if !dara.IsNil(request.CredentialOcrPictureUrl) {
		body["CredentialOcrPictureUrl"] = request.CredentialOcrPictureUrl
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CredentialSubmitIntlV2"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CredentialSubmitIntlV2Response{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits credential recognition information.
//
// Description:
//
// Initializes the credential recognition OCR operation to obtain a transactionId.
//
// @param request - CredentialSubmitIntlV2Request
//
// @return CredentialSubmitIntlV2Response
func (client *Client) CredentialSubmitIntlV2(request *CredentialSubmitIntlV2Request) (_result *CredentialSubmitIntlV2Response, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CredentialSubmitIntlV2Response{}
	_body, _err := client.CredentialSubmitIntlV2WithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

func (client *Client) CredentialSubmitIntlV2Advance(request *CredentialSubmitIntlV2AdvanceRequest, runtime *dara.RuntimeOptions) (_result *CredentialSubmitIntlV2Response, _err error) {
	// Step 0: init client
	if dara.IsNil(client.Credential) {
		_err = &openapi.ClientError{
			Code:    dara.String("InvalidCredentials"),
			Message: dara.String("Please set up the credentials correctly. If you are setting them through environment variables, please ensure that ALIBABA_CLOUD_ACCESS_KEY_ID and ALIBABA_CLOUD_ACCESS_KEY_SECRET are set correctly. See https://help.aliyun.com/zh/sdk/developer-reference/configure-the-alibaba-cloud-accesskey-environment-variable-on-linux-macos-and-windows-systems for more details."),
		}
		return _result, _err
	}

	credentialModel, _err := client.Credential.GetCredential()
	if _err != nil {
		return _result, _err
	}

	accessKeyId := dara.StringValue(credentialModel.AccessKeyId)
	accessKeySecret := dara.StringValue(credentialModel.AccessKeySecret)
	securityToken := dara.StringValue(credentialModel.SecurityToken)
	credentialType := dara.StringValue(credentialModel.Type)
	openPlatformEndpoint := dara.StringValue(client.OpenPlatformEndpoint)
	if dara.IsNil(dara.String(openPlatformEndpoint)) || openPlatformEndpoint == "" {
		openPlatformEndpoint = "openplatform.aliyuncs.com"
	}

	if dara.IsNil(dara.String(credentialType)) {
		credentialType = "access_key"
	}

	authConfig := &openapiutil.Config{
		AccessKeyId:     dara.String(accessKeyId),
		AccessKeySecret: dara.String(accessKeySecret),
		SecurityToken:   dara.String(securityToken),
		Type:            dara.String(credentialType),
		Endpoint:        dara.String(openPlatformEndpoint),
		Protocol:        client.Protocol,
		RegionId:        client.RegionId,
	}
	authClient, _err := openapi.NewClient(authConfig)
	if _err != nil {
		return _result, _err
	}

	authRequest := map[string]*string{
		"Product":  dara.String("Cloudauth-intl"),
		"RegionId": client.RegionId,
	}
	authReq := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(authRequest),
	}
	authParams := &openapiutil.Params{
		Action:      dara.String("AuthorizeFileUpload"),
		Version:     dara.String("2019-12-19"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	authResponse := map[string]interface{}{}
	fileObj := &dara.FileField{}
	ossHeader := map[string]interface{}{}
	tmpBody := map[string]interface{}{}
	useAccelerate := false
	authResponseBody := make(map[string]*string)
	credentialSubmitIntlV2Req := &CredentialSubmitIntlV2Request{}
	openapiutil.Convert(request, credentialSubmitIntlV2Req)
	if !dara.IsNil(request.CredentialOcrPictureFileObject) {
		authResponse, _err = authClient.CallApi(authParams, authReq, runtime)
		if _err != nil {
			return _result, _err
		}

		tmpBody = dara.ToMap(authResponse["body"])
		useAccelerate = dara.ForceBoolean(tmpBody["UseAccelerate"])
		authResponseBody = openapiutil.StringifyMapValue(tmpBody)
		fileObj = &dara.FileField{
			Filename:    authResponseBody["ObjectKey"],
			Content:     request.CredentialOcrPictureFileObject,
			ContentType: dara.String(""),
		}
		ossHeader = map[string]interface{}{
			"host":                  dara.StringValue(authResponseBody["Endpoint"]),
			"OSSAccessKeyId":        dara.StringValue(authResponseBody["AccessKeyId"]),
			"policy":                dara.StringValue(authResponseBody["EncodedPolicy"]),
			"Signature":             dara.StringValue(authResponseBody["Signature"]),
			"key":                   dara.StringValue(authResponseBody["ObjectKey"]),
			"file":                  fileObj,
			"success_action_status": "201",
		}
		_, _err = client._uploadOSSObject(authResponseBody["Bucket"], ossHeader, dara.Bool(useAccelerate), runtime)
		if _err != nil {
			return _result, _err
		}
		credentialSubmitIntlV2Req.CredentialOcrPictureFile = dara.String("http://" + dara.StringValue(authResponseBody["Bucket"]) + "." + dara.StringValue(authResponseBody["Endpoint"]) + "/" + dara.StringValue(authResponseBody["ObjectKey"]))
	}

	credentialSubmitIntlV2Resp, _err := client.CredentialSubmitIntlV2WithOptions(credentialSubmitIntlV2Req, runtime)
	if _err != nil {
		return _result, _err
	}

	_result = credentialSubmitIntlV2Resp
	return _result, _err
}

// Summary:
//
// Detects image tampering, forgery, and quality issues in credential images by using large models for the credential verification API operation.
//
// Description:
//
// Submits credential image information to detect image quality, tampering, and forgery, and returns the detection results.
//
// @param request - CredentialVerifyIntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CredentialVerifyIntlResponse
func (client *Client) CredentialVerifyIntlWithOptions(request *CredentialVerifyIntlRequest, runtime *dara.RuntimeOptions) (_result *CredentialVerifyIntlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CredName) {
		query["CredName"] = request.CredName
	}

	if !dara.IsNil(request.CredType) {
		query["CredType"] = request.CredType
	}

	if !dara.IsNil(request.ImageUrl) {
		query["ImageUrl"] = request.ImageUrl
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ImageFile) {
		body["ImageFile"] = request.ImageFile
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CredentialVerifyIntl"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CredentialVerifyIntlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Detects image tampering, forgery, and quality issues in credential images by using large models for the credential verification API operation.
//
// Description:
//
// Submits credential image information to detect image quality, tampering, and forgery, and returns the detection results.
//
// @param request - CredentialVerifyIntlRequest
//
// @return CredentialVerifyIntlResponse
func (client *Client) CredentialVerifyIntl(request *CredentialVerifyIntlRequest) (_result *CredentialVerifyIntlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CredentialVerifyIntlResponse{}
	_body, _err := client.CredentialVerifyIntlWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

func (client *Client) CredentialVerifyIntlAdvance(request *CredentialVerifyIntlAdvanceRequest, runtime *dara.RuntimeOptions) (_result *CredentialVerifyIntlResponse, _err error) {
	// Step 0: init client
	if dara.IsNil(client.Credential) {
		_err = &openapi.ClientError{
			Code:    dara.String("InvalidCredentials"),
			Message: dara.String("Please set up the credentials correctly. If you are setting them through environment variables, please ensure that ALIBABA_CLOUD_ACCESS_KEY_ID and ALIBABA_CLOUD_ACCESS_KEY_SECRET are set correctly. See https://help.aliyun.com/zh/sdk/developer-reference/configure-the-alibaba-cloud-accesskey-environment-variable-on-linux-macos-and-windows-systems for more details."),
		}
		return _result, _err
	}

	credentialModel, _err := client.Credential.GetCredential()
	if _err != nil {
		return _result, _err
	}

	accessKeyId := dara.StringValue(credentialModel.AccessKeyId)
	accessKeySecret := dara.StringValue(credentialModel.AccessKeySecret)
	securityToken := dara.StringValue(credentialModel.SecurityToken)
	credentialType := dara.StringValue(credentialModel.Type)
	openPlatformEndpoint := dara.StringValue(client.OpenPlatformEndpoint)
	if dara.IsNil(dara.String(openPlatformEndpoint)) || openPlatformEndpoint == "" {
		openPlatformEndpoint = "openplatform.aliyuncs.com"
	}

	if dara.IsNil(dara.String(credentialType)) {
		credentialType = "access_key"
	}

	authConfig := &openapiutil.Config{
		AccessKeyId:     dara.String(accessKeyId),
		AccessKeySecret: dara.String(accessKeySecret),
		SecurityToken:   dara.String(securityToken),
		Type:            dara.String(credentialType),
		Endpoint:        dara.String(openPlatformEndpoint),
		Protocol:        client.Protocol,
		RegionId:        client.RegionId,
	}
	authClient, _err := openapi.NewClient(authConfig)
	if _err != nil {
		return _result, _err
	}

	authRequest := map[string]*string{
		"Product":  dara.String("Cloudauth-intl"),
		"RegionId": client.RegionId,
	}
	authReq := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(authRequest),
	}
	authParams := &openapiutil.Params{
		Action:      dara.String("AuthorizeFileUpload"),
		Version:     dara.String("2019-12-19"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	authResponse := map[string]interface{}{}
	fileObj := &dara.FileField{}
	ossHeader := map[string]interface{}{}
	tmpBody := map[string]interface{}{}
	useAccelerate := false
	authResponseBody := make(map[string]*string)
	credentialVerifyIntlReq := &CredentialVerifyIntlRequest{}
	openapiutil.Convert(request, credentialVerifyIntlReq)
	if !dara.IsNil(request.ImageFileObject) {
		authResponse, _err = authClient.CallApi(authParams, authReq, runtime)
		if _err != nil {
			return _result, _err
		}

		tmpBody = dara.ToMap(authResponse["body"])
		useAccelerate = dara.ForceBoolean(tmpBody["UseAccelerate"])
		authResponseBody = openapiutil.StringifyMapValue(tmpBody)
		fileObj = &dara.FileField{
			Filename:    authResponseBody["ObjectKey"],
			Content:     request.ImageFileObject,
			ContentType: dara.String(""),
		}
		ossHeader = map[string]interface{}{
			"host":                  dara.StringValue(authResponseBody["Endpoint"]),
			"OSSAccessKeyId":        dara.StringValue(authResponseBody["AccessKeyId"]),
			"policy":                dara.StringValue(authResponseBody["EncodedPolicy"]),
			"Signature":             dara.StringValue(authResponseBody["Signature"]),
			"key":                   dara.StringValue(authResponseBody["ObjectKey"]),
			"file":                  fileObj,
			"success_action_status": "201",
		}
		_, _err = client._uploadOSSObject(authResponseBody["Bucket"], ossHeader, dara.Bool(useAccelerate), runtime)
		if _err != nil {
			return _result, _err
		}
		credentialVerifyIntlReq.ImageFile = dara.String("http://" + dara.StringValue(authResponseBody["Bucket"]) + "." + dara.StringValue(authResponseBody["Endpoint"]) + "/" + dara.StringValue(authResponseBody["ObjectKey"]))
	}

	credentialVerifyIntlResp, _err := client.CredentialVerifyIntlWithOptions(credentialVerifyIntlReq, runtime)
	if _err != nil {
		return _result, _err
	}

	_result = credentialVerifyIntlResp
	return _result, _err
}

// Summary:
//
// Detects deepfake risks in facial images.
//
// Description:
//
// Detects deepfake risks in facial images by using algorithms. It covers risk scenarios such as AI-generated content (AIGC) faces, deepfake face swaps, template faces, and recaptured faces, and outputs risk tags and confidence scores.
//
// @param request - DeepfakeDetectIntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeepfakeDetectIntlResponse
func (client *Client) DeepfakeDetectIntlWithOptions(request *DeepfakeDetectIntlRequest, runtime *dara.RuntimeOptions) (_result *DeepfakeDetectIntlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FaceInputType) {
		query["FaceInputType"] = request.FaceInputType
	}

	if !dara.IsNil(request.FaceUrl) {
		query["FaceUrl"] = request.FaceUrl
	}

	if !dara.IsNil(request.MerchantBizId) {
		query["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.SceneCode) {
		query["SceneCode"] = request.SceneCode
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.FaceBase64) {
		body["FaceBase64"] = request.FaceBase64
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeepfakeDetectIntl"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeepfakeDetectIntlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Detects deepfake risks in facial images.
//
// Description:
//
// Detects deepfake risks in facial images by using algorithms. It covers risk scenarios such as AI-generated content (AIGC) faces, deepfake face swaps, template faces, and recaptured faces, and outputs risk tags and confidence scores.
//
// @param request - DeepfakeDetectIntlRequest
//
// @return DeepfakeDetectIntlResponse
func (client *Client) DeepfakeDetectIntl(request *DeepfakeDetectIntlRequest) (_result *DeepfakeDetectIntlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeepfakeDetectIntlResponse{}
	_body, _err := client.DeepfakeDetectIntlWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Provides face deepfake detection capabilities for ID Verification, which can be independently integrated through API operations.
//
// Description:
//
// Uploads a face image and uses algorithms to detect deepfake risks. This operation covers risk scenarios such as AI-generated content (AIGC) faces, deepfake face swaps, template faces, and recaptured faces, and outputs risk tags and confidence scores.
//
// @param request - DeepfakeDetectIntlStreamRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeepfakeDetectIntlStreamResponse
func (client *Client) DeepfakeDetectIntlStreamWithOptions(request *DeepfakeDetectIntlStreamRequest, runtime *dara.RuntimeOptions) (_result *DeepfakeDetectIntlStreamResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.FaceBase64) {
		body["FaceBase64"] = request.FaceBase64
	}

	if !dara.IsNil(request.FaceFile) {
		body["FaceFile"] = request.FaceFile
	}

	if !dara.IsNil(request.FaceInputType) {
		body["FaceInputType"] = request.FaceInputType
	}

	if !dara.IsNil(request.FaceUrl) {
		body["FaceUrl"] = request.FaceUrl
	}

	if !dara.IsNil(request.MerchantBizId) {
		body["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.ProductCode) {
		body["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.SceneCode) {
		body["SceneCode"] = request.SceneCode
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeepfakeDetectIntlStream"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeepfakeDetectIntlStreamResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Provides face deepfake detection capabilities for ID Verification, which can be independently integrated through API operations.
//
// Description:
//
// Uploads a face image and uses algorithms to detect deepfake risks. This operation covers risk scenarios such as AI-generated content (AIGC) faces, deepfake face swaps, template faces, and recaptured faces, and outputs risk tags and confidence scores.
//
// @param request - DeepfakeDetectIntlStreamRequest
//
// @return DeepfakeDetectIntlStreamResponse
func (client *Client) DeepfakeDetectIntlStream(request *DeepfakeDetectIntlStreamRequest) (_result *DeepfakeDetectIntlStreamResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeepfakeDetectIntlStreamResponse{}
	_body, _err := client.DeepfakeDetectIntlStreamWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

func (client *Client) DeepfakeDetectIntlStreamAdvance(request *DeepfakeDetectIntlStreamAdvanceRequest, runtime *dara.RuntimeOptions) (_result *DeepfakeDetectIntlStreamResponse, _err error) {
	// Step 0: init client
	if dara.IsNil(client.Credential) {
		_err = &openapi.ClientError{
			Code:    dara.String("InvalidCredentials"),
			Message: dara.String("Please set up the credentials correctly. If you are setting them through environment variables, please ensure that ALIBABA_CLOUD_ACCESS_KEY_ID and ALIBABA_CLOUD_ACCESS_KEY_SECRET are set correctly. See https://help.aliyun.com/zh/sdk/developer-reference/configure-the-alibaba-cloud-accesskey-environment-variable-on-linux-macos-and-windows-systems for more details."),
		}
		return _result, _err
	}

	credentialModel, _err := client.Credential.GetCredential()
	if _err != nil {
		return _result, _err
	}

	accessKeyId := dara.StringValue(credentialModel.AccessKeyId)
	accessKeySecret := dara.StringValue(credentialModel.AccessKeySecret)
	securityToken := dara.StringValue(credentialModel.SecurityToken)
	credentialType := dara.StringValue(credentialModel.Type)
	openPlatformEndpoint := dara.StringValue(client.OpenPlatformEndpoint)
	if dara.IsNil(dara.String(openPlatformEndpoint)) || openPlatformEndpoint == "" {
		openPlatformEndpoint = "openplatform.aliyuncs.com"
	}

	if dara.IsNil(dara.String(credentialType)) {
		credentialType = "access_key"
	}

	authConfig := &openapiutil.Config{
		AccessKeyId:     dara.String(accessKeyId),
		AccessKeySecret: dara.String(accessKeySecret),
		SecurityToken:   dara.String(securityToken),
		Type:            dara.String(credentialType),
		Endpoint:        dara.String(openPlatformEndpoint),
		Protocol:        client.Protocol,
		RegionId:        client.RegionId,
	}
	authClient, _err := openapi.NewClient(authConfig)
	if _err != nil {
		return _result, _err
	}

	authRequest := map[string]*string{
		"Product":  dara.String("Cloudauth-intl"),
		"RegionId": client.RegionId,
	}
	authReq := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(authRequest),
	}
	authParams := &openapiutil.Params{
		Action:      dara.String("AuthorizeFileUpload"),
		Version:     dara.String("2019-12-19"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	authResponse := map[string]interface{}{}
	fileObj := &dara.FileField{}
	ossHeader := map[string]interface{}{}
	tmpBody := map[string]interface{}{}
	useAccelerate := false
	authResponseBody := make(map[string]*string)
	deepfakeDetectIntlStreamReq := &DeepfakeDetectIntlStreamRequest{}
	openapiutil.Convert(request, deepfakeDetectIntlStreamReq)
	if !dara.IsNil(request.FaceFileObject) {
		authResponse, _err = authClient.CallApi(authParams, authReq, runtime)
		if _err != nil {
			return _result, _err
		}

		tmpBody = dara.ToMap(authResponse["body"])
		useAccelerate = dara.ForceBoolean(tmpBody["UseAccelerate"])
		authResponseBody = openapiutil.StringifyMapValue(tmpBody)
		fileObj = &dara.FileField{
			Filename:    authResponseBody["ObjectKey"],
			Content:     request.FaceFileObject,
			ContentType: dara.String(""),
		}
		ossHeader = map[string]interface{}{
			"host":                  dara.StringValue(authResponseBody["Endpoint"]),
			"OSSAccessKeyId":        dara.StringValue(authResponseBody["AccessKeyId"]),
			"policy":                dara.StringValue(authResponseBody["EncodedPolicy"]),
			"Signature":             dara.StringValue(authResponseBody["Signature"]),
			"key":                   dara.StringValue(authResponseBody["ObjectKey"]),
			"file":                  fileObj,
			"success_action_status": "201",
		}
		_, _err = client._uploadOSSObject(authResponseBody["Bucket"], ossHeader, dara.Bool(useAccelerate), runtime)
		if _err != nil {
			return _result, _err
		}
		deepfakeDetectIntlStreamReq.FaceFile = dara.String("http://" + dara.StringValue(authResponseBody["Bucket"]) + "." + dara.StringValue(authResponseBody["Endpoint"]) + "/" + dara.StringValue(authResponseBody["ObjectKey"]))
	}

	deepfakeDetectIntlStreamResp, _err := client.DeepfakeDetectIntlStreamWithOptions(deepfakeDetectIntlStreamReq, runtime)
	if _err != nil {
		return _result, _err
	}

	_result = deepfakeDetectIntlStreamResp
	return _result, _err
}

// Summary:
//
// Deletes a face library.
//
// @param request - DeleteFaceGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteFaceGroupResponse
func (client *Client) DeleteFaceGroupWithOptions(request *DeleteFaceGroupRequest, runtime *dara.RuntimeOptions) (_result *DeleteFaceGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Id) {
		body["Id"] = request.Id
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteFaceGroup"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteFaceGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a face library.
//
// @param request - DeleteFaceGroupRequest
//
// @return DeleteFaceGroupResponse
func (client *Client) DeleteFaceGroup(request *DeleteFaceGroupRequest) (_result *DeleteFaceGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteFaceGroupResponse{}
	_body, _err := client.DeleteFaceGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes face records.
//
// @param request - DeleteFaceRecordRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteFaceRecordResponse
func (client *Client) DeleteFaceRecordWithOptions(request *DeleteFaceRecordRequest, runtime *dara.RuntimeOptions) (_result *DeleteFaceRecordResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Id) {
		body["Id"] = request.Id
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteFaceRecord"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteFaceRecordResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes face records.
//
// @param request - DeleteFaceRecordRequest
//
// @return DeleteFaceRecordResponse
func (client *Client) DeleteFaceRecord(request *DeleteFaceRecordRequest) (_result *DeleteFaceRecordResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteFaceRecordResponse{}
	_body, _err := client.DeleteFaceRecordWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a face record.
//
// @param request - DeleteFaceRecordV2Request
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteFaceRecordV2Response
func (client *Client) DeleteFaceRecordV2WithOptions(request *DeleteFaceRecordV2Request, runtime *dara.RuntimeOptions) (_result *DeleteFaceRecordV2Response, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FaceGroupCode) {
		query["FaceGroupCode"] = request.FaceGroupCode
	}

	if !dara.IsNil(request.MerchantUserId) {
		query["MerchantUserId"] = request.MerchantUserId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteFaceRecordV2"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteFaceRecordV2Response{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a face record.
//
// @param request - DeleteFaceRecordV2Request
//
// @return DeleteFaceRecordV2Response
func (client *Client) DeleteFaceRecordV2(request *DeleteFaceRecordV2Request) (_result *DeleteFaceRecordV2Response, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteFaceRecordV2Response{}
	_body, _err := client.DeleteFaceRecordV2WithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes data related to user authentication records.
//
// @param request - DeleteVerifyResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteVerifyResultResponse
func (client *Client) DeleteVerifyResultWithOptions(request *DeleteVerifyResultRequest, runtime *dara.RuntimeOptions) (_result *DeleteVerifyResultResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DeleteAfterQuery) {
		query["DeleteAfterQuery"] = request.DeleteAfterQuery
	}

	if !dara.IsNil(request.DeleteType) {
		query["DeleteType"] = request.DeleteType
	}

	if !dara.IsNil(request.TransactionId) {
		query["TransactionId"] = request.TransactionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteVerifyResult"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteVerifyResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes data related to user authentication records.
//
// @param request - DeleteVerifyResultRequest
//
// @return DeleteVerifyResultResponse
func (client *Client) DeleteVerifyResult(request *DeleteVerifyResultRequest) (_result *DeleteVerifyResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteVerifyResultResponse{}
	_body, _err := client.DeleteVerifyResultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs server-side OCR for ID cards and certificates.
//
// @param request - DocOcrRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DocOcrResponse
func (client *Client) DocOcrWithOptions(request *DocOcrRequest, runtime *dara.RuntimeOptions) (_result *DocOcrResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CardSide) {
		query["CardSide"] = request.CardSide
	}

	if !dara.IsNil(request.DocType) {
		query["DocType"] = request.DocType
	}

	if !dara.IsNil(request.IdFaceQuality) {
		query["IdFaceQuality"] = request.IdFaceQuality
	}

	if !dara.IsNil(request.IdOcrPictureUrl) {
		query["IdOcrPictureUrl"] = request.IdOcrPictureUrl
	}

	if !dara.IsNil(request.IdThreshold) {
		query["IdThreshold"] = request.IdThreshold
	}

	if !dara.IsNil(request.MerchantBizId) {
		query["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.MerchantUserId) {
		query["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.Ocr) {
		query["Ocr"] = request.Ocr
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.Spoof) {
		query["Spoof"] = request.Spoof
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.IdOcrPictureBase64) {
		body["IdOcrPictureBase64"] = request.IdOcrPictureBase64
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DocOcr"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DocOcrResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs server-side OCR for ID cards and certificates.
//
// @param request - DocOcrRequest
//
// @return DocOcrResponse
func (client *Client) DocOcr(request *DocOcrRequest) (_result *DocOcrResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DocOcrResponse{}
	_body, _err := client.DocOcrWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Recognizes global identity documents by using OCR.
//
// @param request - DocOcrMaxRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DocOcrMaxResponse
func (client *Client) DocOcrMaxWithOptions(request *DocOcrMaxRequest, runtime *dara.RuntimeOptions) (_result *DocOcrMaxResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OcrValueStandard) {
		query["OcrValueStandard"] = request.OcrValueStandard
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Authorize) {
		body["Authorize"] = request.Authorize
	}

	if !dara.IsNil(request.DocPage) {
		body["DocPage"] = request.DocPage
	}

	if !dara.IsNil(request.DocType) {
		body["DocType"] = request.DocType
	}

	if !dara.IsNil(request.IdOcrPictureBase64) {
		body["IdOcrPictureBase64"] = request.IdOcrPictureBase64
	}

	if !dara.IsNil(request.IdOcrPictureUrl) {
		body["IdOcrPictureUrl"] = request.IdOcrPictureUrl
	}

	if !dara.IsNil(request.IdSpoof) {
		body["IdSpoof"] = request.IdSpoof
	}

	if !dara.IsNil(request.IdThreshold) {
		body["IdThreshold"] = request.IdThreshold
	}

	if !dara.IsNil(request.MerchantBizId) {
		body["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.MerchantUserId) {
		body["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.OcrModel) {
		body["OcrModel"] = request.OcrModel
	}

	if !dara.IsNil(request.ProductCode) {
		body["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.Prompt) {
		body["Prompt"] = request.Prompt
	}

	if !dara.IsNil(request.SceneCode) {
		body["SceneCode"] = request.SceneCode
	}

	if !dara.IsNil(request.Spoof) {
		body["Spoof"] = request.Spoof
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DocOcrMax"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DocOcrMaxResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Recognizes global identity documents by using OCR.
//
// @param request - DocOcrMaxRequest
//
// @return DocOcrMaxResponse
func (client *Client) DocOcrMax(request *DocOcrMaxRequest) (_result *DocOcrMaxResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DocOcrMaxResponse{}
	_body, _err := client.DocOcrMaxWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Recognizes global ID documents by using OCR.
//
// @param request - DocOcrMaxV2Request
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DocOcrMaxV2Response
func (client *Client) DocOcrMaxV2WithOptions(request *DocOcrMaxV2Request, runtime *dara.RuntimeOptions) (_result *DocOcrMaxV2Response, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OcrValueStandard) {
		query["OcrValueStandard"] = request.OcrValueStandard
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Authorize) {
		body["Authorize"] = request.Authorize
	}

	if !dara.IsNil(request.DocPage) {
		body["DocPage"] = request.DocPage
	}

	if !dara.IsNil(request.DocType) {
		body["DocType"] = request.DocType
	}

	if !dara.IsNil(request.IdOcrPictureBase64) {
		body["IdOcrPictureBase64"] = request.IdOcrPictureBase64
	}

	if !dara.IsNil(request.IdOcrPictureFile) {
		body["IdOcrPictureFile"] = request.IdOcrPictureFile
	}

	if !dara.IsNil(request.IdOcrPictureUrl) {
		body["IdOcrPictureUrl"] = request.IdOcrPictureUrl
	}

	if !dara.IsNil(request.IdSpoof) {
		body["IdSpoof"] = request.IdSpoof
	}

	if !dara.IsNil(request.IdThreshold) {
		body["IdThreshold"] = request.IdThreshold
	}

	if !dara.IsNil(request.MerchantBizId) {
		body["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.MerchantUserId) {
		body["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.OcrModel) {
		body["OcrModel"] = request.OcrModel
	}

	if !dara.IsNil(request.ProductCode) {
		body["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.SceneCode) {
		body["SceneCode"] = request.SceneCode
	}

	if !dara.IsNil(request.SceneId) {
		body["SceneId"] = request.SceneId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DocOcrMaxV2"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DocOcrMaxV2Response{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Recognizes global ID documents by using OCR.
//
// @param request - DocOcrMaxV2Request
//
// @return DocOcrMaxV2Response
func (client *Client) DocOcrMaxV2(request *DocOcrMaxV2Request) (_result *DocOcrMaxV2Response, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DocOcrMaxV2Response{}
	_body, _err := client.DocOcrMaxV2WithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

func (client *Client) DocOcrMaxV2Advance(request *DocOcrMaxV2AdvanceRequest, runtime *dara.RuntimeOptions) (_result *DocOcrMaxV2Response, _err error) {
	// Step 0: init client
	if dara.IsNil(client.Credential) {
		_err = &openapi.ClientError{
			Code:    dara.String("InvalidCredentials"),
			Message: dara.String("Please set up the credentials correctly. If you are setting them through environment variables, please ensure that ALIBABA_CLOUD_ACCESS_KEY_ID and ALIBABA_CLOUD_ACCESS_KEY_SECRET are set correctly. See https://help.aliyun.com/zh/sdk/developer-reference/configure-the-alibaba-cloud-accesskey-environment-variable-on-linux-macos-and-windows-systems for more details."),
		}
		return _result, _err
	}

	credentialModel, _err := client.Credential.GetCredential()
	if _err != nil {
		return _result, _err
	}

	accessKeyId := dara.StringValue(credentialModel.AccessKeyId)
	accessKeySecret := dara.StringValue(credentialModel.AccessKeySecret)
	securityToken := dara.StringValue(credentialModel.SecurityToken)
	credentialType := dara.StringValue(credentialModel.Type)
	openPlatformEndpoint := dara.StringValue(client.OpenPlatformEndpoint)
	if dara.IsNil(dara.String(openPlatformEndpoint)) || openPlatformEndpoint == "" {
		openPlatformEndpoint = "openplatform.aliyuncs.com"
	}

	if dara.IsNil(dara.String(credentialType)) {
		credentialType = "access_key"
	}

	authConfig := &openapiutil.Config{
		AccessKeyId:     dara.String(accessKeyId),
		AccessKeySecret: dara.String(accessKeySecret),
		SecurityToken:   dara.String(securityToken),
		Type:            dara.String(credentialType),
		Endpoint:        dara.String(openPlatformEndpoint),
		Protocol:        client.Protocol,
		RegionId:        client.RegionId,
	}
	authClient, _err := openapi.NewClient(authConfig)
	if _err != nil {
		return _result, _err
	}

	authRequest := map[string]*string{
		"Product":  dara.String("Cloudauth-intl"),
		"RegionId": client.RegionId,
	}
	authReq := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(authRequest),
	}
	authParams := &openapiutil.Params{
		Action:      dara.String("AuthorizeFileUpload"),
		Version:     dara.String("2019-12-19"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	authResponse := map[string]interface{}{}
	fileObj := &dara.FileField{}
	ossHeader := map[string]interface{}{}
	tmpBody := map[string]interface{}{}
	useAccelerate := false
	authResponseBody := make(map[string]*string)
	docOcrMaxV2Req := &DocOcrMaxV2Request{}
	openapiutil.Convert(request, docOcrMaxV2Req)
	if !dara.IsNil(request.IdOcrPictureFileObject) {
		authResponse, _err = authClient.CallApi(authParams, authReq, runtime)
		if _err != nil {
			return _result, _err
		}

		tmpBody = dara.ToMap(authResponse["body"])
		useAccelerate = dara.ForceBoolean(tmpBody["UseAccelerate"])
		authResponseBody = openapiutil.StringifyMapValue(tmpBody)
		fileObj = &dara.FileField{
			Filename:    authResponseBody["ObjectKey"],
			Content:     request.IdOcrPictureFileObject,
			ContentType: dara.String(""),
		}
		ossHeader = map[string]interface{}{
			"host":                  dara.StringValue(authResponseBody["Endpoint"]),
			"OSSAccessKeyId":        dara.StringValue(authResponseBody["AccessKeyId"]),
			"policy":                dara.StringValue(authResponseBody["EncodedPolicy"]),
			"Signature":             dara.StringValue(authResponseBody["Signature"]),
			"key":                   dara.StringValue(authResponseBody["ObjectKey"]),
			"file":                  fileObj,
			"success_action_status": "201",
		}
		_, _err = client._uploadOSSObject(authResponseBody["Bucket"], ossHeader, dara.Bool(useAccelerate), runtime)
		if _err != nil {
			return _result, _err
		}
		docOcrMaxV2Req.IdOcrPictureFile = dara.String("http://" + dara.StringValue(authResponseBody["Bucket"]) + "." + dara.StringValue(authResponseBody["Endpoint"]) + "/" + dara.StringValue(authResponseBody["ObjectKey"]))
	}

	docOcrMaxV2Resp, _err := client.DocOcrMaxV2WithOptions(docOcrMaxV2Req, runtime)
	if _err != nil {
		return _result, _err
	}

	_result = docOcrMaxV2Resp
	return _result, _err
}

// Summary:
//
// Performs server-side optical character recognition (OCR) on ID cards.
//
// @param request - DocOcrV2Request
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DocOcrV2Response
func (client *Client) DocOcrV2WithOptions(request *DocOcrV2Request, runtime *dara.RuntimeOptions) (_result *DocOcrV2Response, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CardSide) {
		query["CardSide"] = request.CardSide
	}

	if !dara.IsNil(request.DocType) {
		query["DocType"] = request.DocType
	}

	if !dara.IsNil(request.IdFaceQuality) {
		query["IdFaceQuality"] = request.IdFaceQuality
	}

	if !dara.IsNil(request.IdOcrPictureUrl) {
		query["IdOcrPictureUrl"] = request.IdOcrPictureUrl
	}

	if !dara.IsNil(request.IdThreshold) {
		query["IdThreshold"] = request.IdThreshold
	}

	if !dara.IsNil(request.MerchantBizId) {
		query["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.MerchantUserId) {
		query["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.Ocr) {
		query["Ocr"] = request.Ocr
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.Spoof) {
		query["Spoof"] = request.Spoof
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.IdOcrPictureBase64) {
		body["IdOcrPictureBase64"] = request.IdOcrPictureBase64
	}

	if !dara.IsNil(request.IdOcrPictureFile) {
		body["IdOcrPictureFile"] = request.IdOcrPictureFile
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DocOcrV2"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DocOcrV2Response{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs server-side optical character recognition (OCR) on ID cards.
//
// @param request - DocOcrV2Request
//
// @return DocOcrV2Response
func (client *Client) DocOcrV2(request *DocOcrV2Request) (_result *DocOcrV2Response, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DocOcrV2Response{}
	_body, _err := client.DocOcrV2WithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

func (client *Client) DocOcrV2Advance(request *DocOcrV2AdvanceRequest, runtime *dara.RuntimeOptions) (_result *DocOcrV2Response, _err error) {
	// Step 0: init client
	if dara.IsNil(client.Credential) {
		_err = &openapi.ClientError{
			Code:    dara.String("InvalidCredentials"),
			Message: dara.String("Please set up the credentials correctly. If you are setting them through environment variables, please ensure that ALIBABA_CLOUD_ACCESS_KEY_ID and ALIBABA_CLOUD_ACCESS_KEY_SECRET are set correctly. See https://help.aliyun.com/zh/sdk/developer-reference/configure-the-alibaba-cloud-accesskey-environment-variable-on-linux-macos-and-windows-systems for more details."),
		}
		return _result, _err
	}

	credentialModel, _err := client.Credential.GetCredential()
	if _err != nil {
		return _result, _err
	}

	accessKeyId := dara.StringValue(credentialModel.AccessKeyId)
	accessKeySecret := dara.StringValue(credentialModel.AccessKeySecret)
	securityToken := dara.StringValue(credentialModel.SecurityToken)
	credentialType := dara.StringValue(credentialModel.Type)
	openPlatformEndpoint := dara.StringValue(client.OpenPlatformEndpoint)
	if dara.IsNil(dara.String(openPlatformEndpoint)) || openPlatformEndpoint == "" {
		openPlatformEndpoint = "openplatform.aliyuncs.com"
	}

	if dara.IsNil(dara.String(credentialType)) {
		credentialType = "access_key"
	}

	authConfig := &openapiutil.Config{
		AccessKeyId:     dara.String(accessKeyId),
		AccessKeySecret: dara.String(accessKeySecret),
		SecurityToken:   dara.String(securityToken),
		Type:            dara.String(credentialType),
		Endpoint:        dara.String(openPlatformEndpoint),
		Protocol:        client.Protocol,
		RegionId:        client.RegionId,
	}
	authClient, _err := openapi.NewClient(authConfig)
	if _err != nil {
		return _result, _err
	}

	authRequest := map[string]*string{
		"Product":  dara.String("Cloudauth-intl"),
		"RegionId": client.RegionId,
	}
	authReq := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(authRequest),
	}
	authParams := &openapiutil.Params{
		Action:      dara.String("AuthorizeFileUpload"),
		Version:     dara.String("2019-12-19"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	authResponse := map[string]interface{}{}
	fileObj := &dara.FileField{}
	ossHeader := map[string]interface{}{}
	tmpBody := map[string]interface{}{}
	useAccelerate := false
	authResponseBody := make(map[string]*string)
	docOcrV2Req := &DocOcrV2Request{}
	openapiutil.Convert(request, docOcrV2Req)
	if !dara.IsNil(request.IdOcrPictureFileObject) {
		authResponse, _err = authClient.CallApi(authParams, authReq, runtime)
		if _err != nil {
			return _result, _err
		}

		tmpBody = dara.ToMap(authResponse["body"])
		useAccelerate = dara.ForceBoolean(tmpBody["UseAccelerate"])
		authResponseBody = openapiutil.StringifyMapValue(tmpBody)
		fileObj = &dara.FileField{
			Filename:    authResponseBody["ObjectKey"],
			Content:     request.IdOcrPictureFileObject,
			ContentType: dara.String(""),
		}
		ossHeader = map[string]interface{}{
			"host":                  dara.StringValue(authResponseBody["Endpoint"]),
			"OSSAccessKeyId":        dara.StringValue(authResponseBody["AccessKeyId"]),
			"policy":                dara.StringValue(authResponseBody["EncodedPolicy"]),
			"Signature":             dara.StringValue(authResponseBody["Signature"]),
			"key":                   dara.StringValue(authResponseBody["ObjectKey"]),
			"file":                  fileObj,
			"success_action_status": "201",
		}
		_, _err = client._uploadOSSObject(authResponseBody["Bucket"], ossHeader, dara.Bool(useAccelerate), runtime)
		if _err != nil {
			return _result, _err
		}
		docOcrV2Req.IdOcrPictureFile = dara.String("http://" + dara.StringValue(authResponseBody["Bucket"]) + "." + dara.StringValue(authResponseBody["Endpoint"]) + "/" + dara.StringValue(authResponseBody["ObjectKey"]))
	}

	docOcrV2Resp, _err := client.DocOcrV2WithOptions(docOcrV2Req, runtime)
	if _err != nil {
		return _result, _err
	}

	_result = docOcrV2Resp
	return _result, _err
}

// Summary:
//
// Downloads a verification task.
//
// @param request - DownloadVerifyRecordIntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DownloadVerifyRecordIntlResponse
func (client *Client) DownloadVerifyRecordIntlWithOptions(request *DownloadVerifyRecordIntlRequest, runtime *dara.RuntimeOptions) (_result *DownloadVerifyRecordIntlResponse, _err error) {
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

	if !dara.IsNil(request.Code) {
		query["Code"] = request.Code
	}

	if !dara.IsNil(request.DownloadMode) {
		query["DownloadMode"] = request.DownloadMode
	}

	if !dara.IsNil(request.Param) {
		query["Param"] = request.Param
	}

	if !dara.IsNil(request.ProductType) {
		query["ProductType"] = request.ProductType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DownloadVerifyRecordIntl"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DownloadVerifyRecordIntlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Downloads a verification task.
//
// @param request - DownloadVerifyRecordIntlRequest
//
// @return DownloadVerifyRecordIntlResponse
func (client *Client) DownloadVerifyRecordIntl(request *DownloadVerifyRecordIntlRequest) (_result *DownloadVerifyRecordIntlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DownloadVerifyRecordIntlResponse{}
	_body, _err := client.DownloadVerifyRecordIntlWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs server-side eKYC authentication.
//
// Description:
//
// Submits the portrait-side photo of an ID document and a face photo to synchronously perform ID OCR recognition, ID quality and anti-spoofing checks, passive liveness detection, and face comparison on the server. This operation also supports optional verification against authoritative data sources and returns the authentication result in a single response. No SDK or H5 page integration is required.
//
// @param request - EkycMinVerifyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EkycMinVerifyResponse
func (client *Client) EkycMinVerifyWithOptions(request *EkycMinVerifyRequest, runtime *dara.RuntimeOptions) (_result *EkycMinVerifyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.AuthorizationTime) {
		body["AuthorizationTime"] = request.AuthorizationTime
	}

	if !dara.IsNil(request.Authorize) {
		body["Authorize"] = request.Authorize
	}

	if !dara.IsNil(request.DocType) {
		body["DocType"] = request.DocType
	}

	if !dara.IsNil(request.Email) {
		body["Email"] = request.Email
	}

	if !dara.IsNil(request.FaceAttributeCheck) {
		body["FaceAttributeCheck"] = request.FaceAttributeCheck
	}

	if !dara.IsNil(request.FacePicture) {
		body["FacePicture"] = request.FacePicture
	}

	if !dara.IsNil(request.FacePictureFile) {
		body["FacePictureFile"] = request.FacePictureFile
	}

	if !dara.IsNil(request.FacePictureUrl) {
		body["FacePictureUrl"] = request.FacePictureUrl
	}

	if !dara.IsNil(request.FaceQualityCheck) {
		body["FaceQualityCheck"] = request.FaceQualityCheck
	}

	if !dara.IsNil(request.IdOcrPicture) {
		body["IdOcrPicture"] = request.IdOcrPicture
	}

	if !dara.IsNil(request.IdOcrPictureFile) {
		body["IdOcrPictureFile"] = request.IdOcrPictureFile
	}

	if !dara.IsNil(request.IdOcrPictureUrl) {
		body["IdOcrPictureUrl"] = request.IdOcrPictureUrl
	}

	if !dara.IsNil(request.IdSpoof) {
		body["IdSpoof"] = request.IdSpoof
	}

	if !dara.IsNil(request.IdThreshold) {
		body["IdThreshold"] = request.IdThreshold
	}

	if !dara.IsNil(request.MerchantUserId) {
		body["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.Mobile) {
		body["Mobile"] = request.Mobile
	}

	if !dara.IsNil(request.OcrValueStandard) {
		body["OcrValueStandard"] = request.OcrValueStandard
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EkycMinVerify"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EkycMinVerifyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs server-side eKYC authentication.
//
// Description:
//
// Submits the portrait-side photo of an ID document and a face photo to synchronously perform ID OCR recognition, ID quality and anti-spoofing checks, passive liveness detection, and face comparison on the server. This operation also supports optional verification against authoritative data sources and returns the authentication result in a single response. No SDK or H5 page integration is required.
//
// @param request - EkycMinVerifyRequest
//
// @return EkycMinVerifyResponse
func (client *Client) EkycMinVerify(request *EkycMinVerifyRequest) (_result *EkycMinVerifyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EkycMinVerifyResponse{}
	_body, _err := client.EkycMinVerifyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

func (client *Client) EkycMinVerifyAdvance(request *EkycMinVerifyAdvanceRequest, runtime *dara.RuntimeOptions) (_result *EkycMinVerifyResponse, _err error) {
	// Step 0: init client
	if dara.IsNil(client.Credential) {
		_err = &openapi.ClientError{
			Code:    dara.String("InvalidCredentials"),
			Message: dara.String("Please set up the credentials correctly. If you are setting them through environment variables, please ensure that ALIBABA_CLOUD_ACCESS_KEY_ID and ALIBABA_CLOUD_ACCESS_KEY_SECRET are set correctly. See https://help.aliyun.com/zh/sdk/developer-reference/configure-the-alibaba-cloud-accesskey-environment-variable-on-linux-macos-and-windows-systems for more details."),
		}
		return _result, _err
	}

	credentialModel, _err := client.Credential.GetCredential()
	if _err != nil {
		return _result, _err
	}

	accessKeyId := dara.StringValue(credentialModel.AccessKeyId)
	accessKeySecret := dara.StringValue(credentialModel.AccessKeySecret)
	securityToken := dara.StringValue(credentialModel.SecurityToken)
	credentialType := dara.StringValue(credentialModel.Type)
	openPlatformEndpoint := dara.StringValue(client.OpenPlatformEndpoint)
	if dara.IsNil(dara.String(openPlatformEndpoint)) || openPlatformEndpoint == "" {
		openPlatformEndpoint = "openplatform.aliyuncs.com"
	}

	if dara.IsNil(dara.String(credentialType)) {
		credentialType = "access_key"
	}

	authConfig := &openapiutil.Config{
		AccessKeyId:     dara.String(accessKeyId),
		AccessKeySecret: dara.String(accessKeySecret),
		SecurityToken:   dara.String(securityToken),
		Type:            dara.String(credentialType),
		Endpoint:        dara.String(openPlatformEndpoint),
		Protocol:        client.Protocol,
		RegionId:        client.RegionId,
	}
	authClient, _err := openapi.NewClient(authConfig)
	if _err != nil {
		return _result, _err
	}

	authRequest := map[string]*string{
		"Product":  dara.String("Cloudauth-intl"),
		"RegionId": client.RegionId,
	}
	authReq := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(authRequest),
	}
	authParams := &openapiutil.Params{
		Action:      dara.String("AuthorizeFileUpload"),
		Version:     dara.String("2019-12-19"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	authResponse := map[string]interface{}{}
	fileObj := &dara.FileField{}
	ossHeader := map[string]interface{}{}
	tmpBody := map[string]interface{}{}
	useAccelerate := false
	authResponseBody := make(map[string]*string)
	ekycMinVerifyReq := &EkycMinVerifyRequest{}
	openapiutil.Convert(request, ekycMinVerifyReq)
	if !dara.IsNil(request.FacePictureFileObject) {
		authResponse, _err = authClient.CallApi(authParams, authReq, runtime)
		if _err != nil {
			return _result, _err
		}

		tmpBody = dara.ToMap(authResponse["body"])
		useAccelerate = dara.ForceBoolean(tmpBody["UseAccelerate"])
		authResponseBody = openapiutil.StringifyMapValue(tmpBody)
		fileObj = &dara.FileField{
			Filename:    authResponseBody["ObjectKey"],
			Content:     request.FacePictureFileObject,
			ContentType: dara.String(""),
		}
		ossHeader = map[string]interface{}{
			"host":                  dara.StringValue(authResponseBody["Endpoint"]),
			"OSSAccessKeyId":        dara.StringValue(authResponseBody["AccessKeyId"]),
			"policy":                dara.StringValue(authResponseBody["EncodedPolicy"]),
			"Signature":             dara.StringValue(authResponseBody["Signature"]),
			"key":                   dara.StringValue(authResponseBody["ObjectKey"]),
			"file":                  fileObj,
			"success_action_status": "201",
		}
		_, _err = client._uploadOSSObject(authResponseBody["Bucket"], ossHeader, dara.Bool(useAccelerate), runtime)
		if _err != nil {
			return _result, _err
		}
		ekycMinVerifyReq.FacePictureFile = dara.String("http://" + dara.StringValue(authResponseBody["Bucket"]) + "." + dara.StringValue(authResponseBody["Endpoint"]) + "/" + dara.StringValue(authResponseBody["ObjectKey"]))
	}

	if !dara.IsNil(request.IdOcrPictureFileObject) {
		authResponse, _err = authClient.CallApi(authParams, authReq, runtime)
		if _err != nil {
			return _result, _err
		}

		tmpBody = dara.ToMap(authResponse["body"])
		useAccelerate = dara.ForceBoolean(tmpBody["UseAccelerate"])
		authResponseBody = openapiutil.StringifyMapValue(tmpBody)
		fileObj = &dara.FileField{
			Filename:    authResponseBody["ObjectKey"],
			Content:     request.IdOcrPictureFileObject,
			ContentType: dara.String(""),
		}
		ossHeader = map[string]interface{}{
			"host":                  dara.StringValue(authResponseBody["Endpoint"]),
			"OSSAccessKeyId":        dara.StringValue(authResponseBody["AccessKeyId"]),
			"policy":                dara.StringValue(authResponseBody["EncodedPolicy"]),
			"Signature":             dara.StringValue(authResponseBody["Signature"]),
			"key":                   dara.StringValue(authResponseBody["ObjectKey"]),
			"file":                  fileObj,
			"success_action_status": "201",
		}
		_, _err = client._uploadOSSObject(authResponseBody["Bucket"], ossHeader, dara.Bool(useAccelerate), runtime)
		if _err != nil {
			return _result, _err
		}
		ekycMinVerifyReq.IdOcrPictureFile = dara.String("http://" + dara.StringValue(authResponseBody["Bucket"]) + "." + dara.StringValue(authResponseBody["Endpoint"]) + "/" + dara.StringValue(authResponseBody["ObjectKey"]))
	}

	ekycMinVerifyResp, _err := client.EkycMinVerifyWithOptions(ekycMinVerifyReq, runtime)
	if _err != nil {
		return _result, _err
	}

	_result = ekycMinVerifyResp
	return _result, _err
}

// Summary:
//
// Provides a server-side-only API for the eKYC solution.
//
// @param request - EkycVerifyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EkycVerifyResponse
func (client *Client) EkycVerifyWithOptions(request *EkycVerifyRequest, runtime *dara.RuntimeOptions) (_result *EkycVerifyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Authorize) {
		query["Authorize"] = request.Authorize
	}

	if !dara.IsNil(request.Crop) {
		query["Crop"] = request.Crop
	}

	if !dara.IsNil(request.DocName) {
		query["DocName"] = request.DocName
	}

	if !dara.IsNil(request.DocNo) {
		query["DocNo"] = request.DocNo
	}

	if !dara.IsNil(request.DocType) {
		query["DocType"] = request.DocType
	}

	if !dara.IsNil(request.FacePictureUrl) {
		query["FacePictureUrl"] = request.FacePictureUrl
	}

	if !dara.IsNil(request.FaceQualityCheck) {
		query["FaceQualityCheck"] = request.FaceQualityCheck
	}

	if !dara.IsNil(request.IdOcrPictureUrl) {
		query["IdOcrPictureUrl"] = request.IdOcrPictureUrl
	}

	if !dara.IsNil(request.IdSpoof) {
		query["IdSpoof"] = request.IdSpoof
	}

	if !dara.IsNil(request.IdThreshold) {
		query["IdThreshold"] = request.IdThreshold
	}

	if !dara.IsNil(request.MerchantBizId) {
		query["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.MerchantUserId) {
		query["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.FacePictureBase64) {
		body["FacePictureBase64"] = request.FacePictureBase64
	}

	if !dara.IsNil(request.IdOcrPictureBase64) {
		body["IdOcrPictureBase64"] = request.IdOcrPictureBase64
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EkycVerify"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EkycVerifyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Provides a server-side-only API for the eKYC solution.
//
// @param request - EkycVerifyRequest
//
// @return EkycVerifyResponse
func (client *Client) EkycVerify(request *EkycVerifyRequest) (_result *EkycVerifyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EkycVerifyResponse{}
	_body, _err := client.EkycVerifyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Provides a server-side API for the eKYC solution.
//
// @param request - EkycVerifyV2Request
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EkycVerifyV2Response
func (client *Client) EkycVerifyV2WithOptions(request *EkycVerifyV2Request, runtime *dara.RuntimeOptions) (_result *EkycVerifyV2Response, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Authorize) {
		query["Authorize"] = request.Authorize
	}

	if !dara.IsNil(request.Crop) {
		query["Crop"] = request.Crop
	}

	if !dara.IsNil(request.DocName) {
		query["DocName"] = request.DocName
	}

	if !dara.IsNil(request.DocNo) {
		query["DocNo"] = request.DocNo
	}

	if !dara.IsNil(request.DocType) {
		query["DocType"] = request.DocType
	}

	if !dara.IsNil(request.FacePictureUrl) {
		query["FacePictureUrl"] = request.FacePictureUrl
	}

	if !dara.IsNil(request.FaceQualityCheck) {
		query["FaceQualityCheck"] = request.FaceQualityCheck
	}

	if !dara.IsNil(request.IdOcrPictureUrl) {
		query["IdOcrPictureUrl"] = request.IdOcrPictureUrl
	}

	if !dara.IsNil(request.IdSpoof) {
		query["IdSpoof"] = request.IdSpoof
	}

	if !dara.IsNil(request.IdThreshold) {
		query["IdThreshold"] = request.IdThreshold
	}

	if !dara.IsNil(request.MerchantBizId) {
		query["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.MerchantUserId) {
		query["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.FacePictureBase64) {
		body["FacePictureBase64"] = request.FacePictureBase64
	}

	if !dara.IsNil(request.FacePictureFile) {
		body["FacePictureFile"] = request.FacePictureFile
	}

	if !dara.IsNil(request.IdOcrPictureBase64) {
		body["IdOcrPictureBase64"] = request.IdOcrPictureBase64
	}

	if !dara.IsNil(request.IdOcrPictureFile) {
		body["IdOcrPictureFile"] = request.IdOcrPictureFile
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EkycVerifyV2"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EkycVerifyV2Response{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Provides a server-side API for the eKYC solution.
//
// @param request - EkycVerifyV2Request
//
// @return EkycVerifyV2Response
func (client *Client) EkycVerifyV2(request *EkycVerifyV2Request) (_result *EkycVerifyV2Response, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EkycVerifyV2Response{}
	_body, _err := client.EkycVerifyV2WithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

func (client *Client) EkycVerifyV2Advance(request *EkycVerifyV2AdvanceRequest, runtime *dara.RuntimeOptions) (_result *EkycVerifyV2Response, _err error) {
	// Step 0: init client
	if dara.IsNil(client.Credential) {
		_err = &openapi.ClientError{
			Code:    dara.String("InvalidCredentials"),
			Message: dara.String("Please set up the credentials correctly. If you are setting them through environment variables, please ensure that ALIBABA_CLOUD_ACCESS_KEY_ID and ALIBABA_CLOUD_ACCESS_KEY_SECRET are set correctly. See https://help.aliyun.com/zh/sdk/developer-reference/configure-the-alibaba-cloud-accesskey-environment-variable-on-linux-macos-and-windows-systems for more details."),
		}
		return _result, _err
	}

	credentialModel, _err := client.Credential.GetCredential()
	if _err != nil {
		return _result, _err
	}

	accessKeyId := dara.StringValue(credentialModel.AccessKeyId)
	accessKeySecret := dara.StringValue(credentialModel.AccessKeySecret)
	securityToken := dara.StringValue(credentialModel.SecurityToken)
	credentialType := dara.StringValue(credentialModel.Type)
	openPlatformEndpoint := dara.StringValue(client.OpenPlatformEndpoint)
	if dara.IsNil(dara.String(openPlatformEndpoint)) || openPlatformEndpoint == "" {
		openPlatformEndpoint = "openplatform.aliyuncs.com"
	}

	if dara.IsNil(dara.String(credentialType)) {
		credentialType = "access_key"
	}

	authConfig := &openapiutil.Config{
		AccessKeyId:     dara.String(accessKeyId),
		AccessKeySecret: dara.String(accessKeySecret),
		SecurityToken:   dara.String(securityToken),
		Type:            dara.String(credentialType),
		Endpoint:        dara.String(openPlatformEndpoint),
		Protocol:        client.Protocol,
		RegionId:        client.RegionId,
	}
	authClient, _err := openapi.NewClient(authConfig)
	if _err != nil {
		return _result, _err
	}

	authRequest := map[string]*string{
		"Product":  dara.String("Cloudauth-intl"),
		"RegionId": client.RegionId,
	}
	authReq := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(authRequest),
	}
	authParams := &openapiutil.Params{
		Action:      dara.String("AuthorizeFileUpload"),
		Version:     dara.String("2019-12-19"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	authResponse := map[string]interface{}{}
	fileObj := &dara.FileField{}
	ossHeader := map[string]interface{}{}
	tmpBody := map[string]interface{}{}
	useAccelerate := false
	authResponseBody := make(map[string]*string)
	ekycVerifyV2Req := &EkycVerifyV2Request{}
	openapiutil.Convert(request, ekycVerifyV2Req)
	if !dara.IsNil(request.FacePictureFileObject) {
		authResponse, _err = authClient.CallApi(authParams, authReq, runtime)
		if _err != nil {
			return _result, _err
		}

		tmpBody = dara.ToMap(authResponse["body"])
		useAccelerate = dara.ForceBoolean(tmpBody["UseAccelerate"])
		authResponseBody = openapiutil.StringifyMapValue(tmpBody)
		fileObj = &dara.FileField{
			Filename:    authResponseBody["ObjectKey"],
			Content:     request.FacePictureFileObject,
			ContentType: dara.String(""),
		}
		ossHeader = map[string]interface{}{
			"host":                  dara.StringValue(authResponseBody["Endpoint"]),
			"OSSAccessKeyId":        dara.StringValue(authResponseBody["AccessKeyId"]),
			"policy":                dara.StringValue(authResponseBody["EncodedPolicy"]),
			"Signature":             dara.StringValue(authResponseBody["Signature"]),
			"key":                   dara.StringValue(authResponseBody["ObjectKey"]),
			"file":                  fileObj,
			"success_action_status": "201",
		}
		_, _err = client._uploadOSSObject(authResponseBody["Bucket"], ossHeader, dara.Bool(useAccelerate), runtime)
		if _err != nil {
			return _result, _err
		}
		ekycVerifyV2Req.FacePictureFile = dara.String("http://" + dara.StringValue(authResponseBody["Bucket"]) + "." + dara.StringValue(authResponseBody["Endpoint"]) + "/" + dara.StringValue(authResponseBody["ObjectKey"]))
	}

	if !dara.IsNil(request.IdOcrPictureFileObject) {
		authResponse, _err = authClient.CallApi(authParams, authReq, runtime)
		if _err != nil {
			return _result, _err
		}

		tmpBody = dara.ToMap(authResponse["body"])
		useAccelerate = dara.ForceBoolean(tmpBody["UseAccelerate"])
		authResponseBody = openapiutil.StringifyMapValue(tmpBody)
		fileObj = &dara.FileField{
			Filename:    authResponseBody["ObjectKey"],
			Content:     request.IdOcrPictureFileObject,
			ContentType: dara.String(""),
		}
		ossHeader = map[string]interface{}{
			"host":                  dara.StringValue(authResponseBody["Endpoint"]),
			"OSSAccessKeyId":        dara.StringValue(authResponseBody["AccessKeyId"]),
			"policy":                dara.StringValue(authResponseBody["EncodedPolicy"]),
			"Signature":             dara.StringValue(authResponseBody["Signature"]),
			"key":                   dara.StringValue(authResponseBody["ObjectKey"]),
			"file":                  fileObj,
			"success_action_status": "201",
		}
		_, _err = client._uploadOSSObject(authResponseBody["Bucket"], ossHeader, dara.Bool(useAccelerate), runtime)
		if _err != nil {
			return _result, _err
		}
		ekycVerifyV2Req.IdOcrPictureFile = dara.String("http://" + dara.StringValue(authResponseBody["Bucket"]) + "." + dara.StringValue(authResponseBody["Endpoint"]) + "/" + dara.StringValue(authResponseBody["ObjectKey"]))
	}

	ekycVerifyV2Resp, _err := client.EkycVerifyV2WithOptions(ekycVerifyV2Req, runtime)
	if _err != nil {
		return _result, _err
	}

	_result = ekycVerifyV2Resp
	return _result, _err
}

// Summary:
//
// Checks face attributes.
//
// Description:
//
// Accepts a face image and returns the attribute fields of the primary face. The primary face is the one closest to the camera, with the largest facial area, and clearly visible.
//
// @param request - FaceAttributeCheckRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return FaceAttributeCheckResponse
func (client *Client) FaceAttributeCheckWithOptions(request *FaceAttributeCheckRequest, runtime *dara.RuntimeOptions) (_result *FaceAttributeCheckResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.MerchantUserId) {
		body["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.SourceFacePicture) {
		body["SourceFacePicture"] = request.SourceFacePicture
	}

	if !dara.IsNil(request.SourceFacePictureFile) {
		body["SourceFacePictureFile"] = request.SourceFacePictureFile
	}

	if !dara.IsNil(request.SourceFacePictureUrl) {
		body["SourceFacePictureUrl"] = request.SourceFacePictureUrl
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("FaceAttributeCheck"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &FaceAttributeCheckResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Checks face attributes.
//
// Description:
//
// Accepts a face image and returns the attribute fields of the primary face. The primary face is the one closest to the camera, with the largest facial area, and clearly visible.
//
// @param request - FaceAttributeCheckRequest
//
// @return FaceAttributeCheckResponse
func (client *Client) FaceAttributeCheck(request *FaceAttributeCheckRequest) (_result *FaceAttributeCheckResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &FaceAttributeCheckResponse{}
	_body, _err := client.FaceAttributeCheckWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

func (client *Client) FaceAttributeCheckAdvance(request *FaceAttributeCheckAdvanceRequest, runtime *dara.RuntimeOptions) (_result *FaceAttributeCheckResponse, _err error) {
	// Step 0: init client
	if dara.IsNil(client.Credential) {
		_err = &openapi.ClientError{
			Code:    dara.String("InvalidCredentials"),
			Message: dara.String("Please set up the credentials correctly. If you are setting them through environment variables, please ensure that ALIBABA_CLOUD_ACCESS_KEY_ID and ALIBABA_CLOUD_ACCESS_KEY_SECRET are set correctly. See https://help.aliyun.com/zh/sdk/developer-reference/configure-the-alibaba-cloud-accesskey-environment-variable-on-linux-macos-and-windows-systems for more details."),
		}
		return _result, _err
	}

	credentialModel, _err := client.Credential.GetCredential()
	if _err != nil {
		return _result, _err
	}

	accessKeyId := dara.StringValue(credentialModel.AccessKeyId)
	accessKeySecret := dara.StringValue(credentialModel.AccessKeySecret)
	securityToken := dara.StringValue(credentialModel.SecurityToken)
	credentialType := dara.StringValue(credentialModel.Type)
	openPlatformEndpoint := dara.StringValue(client.OpenPlatformEndpoint)
	if dara.IsNil(dara.String(openPlatformEndpoint)) || openPlatformEndpoint == "" {
		openPlatformEndpoint = "openplatform.aliyuncs.com"
	}

	if dara.IsNil(dara.String(credentialType)) {
		credentialType = "access_key"
	}

	authConfig := &openapiutil.Config{
		AccessKeyId:     dara.String(accessKeyId),
		AccessKeySecret: dara.String(accessKeySecret),
		SecurityToken:   dara.String(securityToken),
		Type:            dara.String(credentialType),
		Endpoint:        dara.String(openPlatformEndpoint),
		Protocol:        client.Protocol,
		RegionId:        client.RegionId,
	}
	authClient, _err := openapi.NewClient(authConfig)
	if _err != nil {
		return _result, _err
	}

	authRequest := map[string]*string{
		"Product":  dara.String("Cloudauth-intl"),
		"RegionId": client.RegionId,
	}
	authReq := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(authRequest),
	}
	authParams := &openapiutil.Params{
		Action:      dara.String("AuthorizeFileUpload"),
		Version:     dara.String("2019-12-19"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	authResponse := map[string]interface{}{}
	fileObj := &dara.FileField{}
	ossHeader := map[string]interface{}{}
	tmpBody := map[string]interface{}{}
	useAccelerate := false
	authResponseBody := make(map[string]*string)
	faceAttributeCheckReq := &FaceAttributeCheckRequest{}
	openapiutil.Convert(request, faceAttributeCheckReq)
	if !dara.IsNil(request.SourceFacePictureFileObject) {
		authResponse, _err = authClient.CallApi(authParams, authReq, runtime)
		if _err != nil {
			return _result, _err
		}

		tmpBody = dara.ToMap(authResponse["body"])
		useAccelerate = dara.ForceBoolean(tmpBody["UseAccelerate"])
		authResponseBody = openapiutil.StringifyMapValue(tmpBody)
		fileObj = &dara.FileField{
			Filename:    authResponseBody["ObjectKey"],
			Content:     request.SourceFacePictureFileObject,
			ContentType: dara.String(""),
		}
		ossHeader = map[string]interface{}{
			"host":                  dara.StringValue(authResponseBody["Endpoint"]),
			"OSSAccessKeyId":        dara.StringValue(authResponseBody["AccessKeyId"]),
			"policy":                dara.StringValue(authResponseBody["EncodedPolicy"]),
			"Signature":             dara.StringValue(authResponseBody["Signature"]),
			"key":                   dara.StringValue(authResponseBody["ObjectKey"]),
			"file":                  fileObj,
			"success_action_status": "201",
		}
		_, _err = client._uploadOSSObject(authResponseBody["Bucket"], ossHeader, dara.Bool(useAccelerate), runtime)
		if _err != nil {
			return _result, _err
		}
		faceAttributeCheckReq.SourceFacePictureFile = dara.String("http://" + dara.StringValue(authResponseBody["Bucket"]) + "." + dara.StringValue(authResponseBody["Endpoint"]) + "/" + dara.StringValue(authResponseBody["ObjectKey"]))
	}

	faceAttributeCheckResp, _err := client.FaceAttributeCheckWithOptions(faceAttributeCheckReq, runtime)
	if _err != nil {
		return _result, _err
	}

	_result = faceAttributeCheckResp
	return _result, _err
}

// Summary:
//
// Compares and verifies two input face images by using face recognition technology, and returns the face comparison result and similarity score.
//
// @param request - FaceCompareRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return FaceCompareResponse
func (client *Client) FaceCompareWithOptions(request *FaceCompareRequest, runtime *dara.RuntimeOptions) (_result *FaceCompareResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FacePictureQualityCheck) {
		query["FacePictureQualityCheck"] = request.FacePictureQualityCheck
	}

	if !dara.IsNil(request.FaceQualityCheck) {
		query["FaceQualityCheck"] = request.FaceQualityCheck
	}

	if !dara.IsNil(request.MerchantBizId) {
		query["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.SourceFacePictureUrl) {
		query["SourceFacePictureUrl"] = request.SourceFacePictureUrl
	}

	if !dara.IsNil(request.TargetFacePictureUrl) {
		query["TargetFacePictureUrl"] = request.TargetFacePictureUrl
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.SourceFacePicture) {
		body["SourceFacePicture"] = request.SourceFacePicture
	}

	if !dara.IsNil(request.TargetFacePicture) {
		body["TargetFacePicture"] = request.TargetFacePicture
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("FaceCompare"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &FaceCompareResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Compares and verifies two input face images by using face recognition technology, and returns the face comparison result and similarity score.
//
// @param request - FaceCompareRequest
//
// @return FaceCompareResponse
func (client *Client) FaceCompare(request *FaceCompareRequest) (_result *FaceCompareResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &FaceCompareResponse{}
	_body, _err := client.FaceCompareWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Compares and verifies two input face images by using face recognition technology, and returns the face comparison result and similarity score.
//
// @param request - FaceCompareV2Request
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return FaceCompareV2Response
func (client *Client) FaceCompareV2WithOptions(request *FaceCompareV2Request, runtime *dara.RuntimeOptions) (_result *FaceCompareV2Response, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FacePictureQualityCheck) {
		query["FacePictureQualityCheck"] = request.FacePictureQualityCheck
	}

	if !dara.IsNil(request.FaceQualityCheck) {
		query["FaceQualityCheck"] = request.FaceQualityCheck
	}

	if !dara.IsNil(request.MerchantBizId) {
		query["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.SceneId) {
		query["SceneId"] = request.SceneId
	}

	if !dara.IsNil(request.SourceFacePictureUrl) {
		query["SourceFacePictureUrl"] = request.SourceFacePictureUrl
	}

	if !dara.IsNil(request.TargetFacePictureUrl) {
		query["TargetFacePictureUrl"] = request.TargetFacePictureUrl
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.SourceFacePicture) {
		body["SourceFacePicture"] = request.SourceFacePicture
	}

	if !dara.IsNil(request.SourceFacePictureFile) {
		body["SourceFacePictureFile"] = request.SourceFacePictureFile
	}

	if !dara.IsNil(request.TargetFacePicture) {
		body["TargetFacePicture"] = request.TargetFacePicture
	}

	if !dara.IsNil(request.TargetFacePictureFile) {
		body["TargetFacePictureFile"] = request.TargetFacePictureFile
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("FaceCompareV2"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &FaceCompareV2Response{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Compares and verifies two input face images by using face recognition technology, and returns the face comparison result and similarity score.
//
// @param request - FaceCompareV2Request
//
// @return FaceCompareV2Response
func (client *Client) FaceCompareV2(request *FaceCompareV2Request) (_result *FaceCompareV2Response, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &FaceCompareV2Response{}
	_body, _err := client.FaceCompareV2WithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

func (client *Client) FaceCompareV2Advance(request *FaceCompareV2AdvanceRequest, runtime *dara.RuntimeOptions) (_result *FaceCompareV2Response, _err error) {
	// Step 0: init client
	if dara.IsNil(client.Credential) {
		_err = &openapi.ClientError{
			Code:    dara.String("InvalidCredentials"),
			Message: dara.String("Please set up the credentials correctly. If you are setting them through environment variables, please ensure that ALIBABA_CLOUD_ACCESS_KEY_ID and ALIBABA_CLOUD_ACCESS_KEY_SECRET are set correctly. See https://help.aliyun.com/zh/sdk/developer-reference/configure-the-alibaba-cloud-accesskey-environment-variable-on-linux-macos-and-windows-systems for more details."),
		}
		return _result, _err
	}

	credentialModel, _err := client.Credential.GetCredential()
	if _err != nil {
		return _result, _err
	}

	accessKeyId := dara.StringValue(credentialModel.AccessKeyId)
	accessKeySecret := dara.StringValue(credentialModel.AccessKeySecret)
	securityToken := dara.StringValue(credentialModel.SecurityToken)
	credentialType := dara.StringValue(credentialModel.Type)
	openPlatformEndpoint := dara.StringValue(client.OpenPlatformEndpoint)
	if dara.IsNil(dara.String(openPlatformEndpoint)) || openPlatformEndpoint == "" {
		openPlatformEndpoint = "openplatform.aliyuncs.com"
	}

	if dara.IsNil(dara.String(credentialType)) {
		credentialType = "access_key"
	}

	authConfig := &openapiutil.Config{
		AccessKeyId:     dara.String(accessKeyId),
		AccessKeySecret: dara.String(accessKeySecret),
		SecurityToken:   dara.String(securityToken),
		Type:            dara.String(credentialType),
		Endpoint:        dara.String(openPlatformEndpoint),
		Protocol:        client.Protocol,
		RegionId:        client.RegionId,
	}
	authClient, _err := openapi.NewClient(authConfig)
	if _err != nil {
		return _result, _err
	}

	authRequest := map[string]*string{
		"Product":  dara.String("Cloudauth-intl"),
		"RegionId": client.RegionId,
	}
	authReq := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(authRequest),
	}
	authParams := &openapiutil.Params{
		Action:      dara.String("AuthorizeFileUpload"),
		Version:     dara.String("2019-12-19"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	authResponse := map[string]interface{}{}
	fileObj := &dara.FileField{}
	ossHeader := map[string]interface{}{}
	tmpBody := map[string]interface{}{}
	useAccelerate := false
	authResponseBody := make(map[string]*string)
	faceCompareV2Req := &FaceCompareV2Request{}
	openapiutil.Convert(request, faceCompareV2Req)
	if !dara.IsNil(request.SourceFacePictureFileObject) {
		authResponse, _err = authClient.CallApi(authParams, authReq, runtime)
		if _err != nil {
			return _result, _err
		}

		tmpBody = dara.ToMap(authResponse["body"])
		useAccelerate = dara.ForceBoolean(tmpBody["UseAccelerate"])
		authResponseBody = openapiutil.StringifyMapValue(tmpBody)
		fileObj = &dara.FileField{
			Filename:    authResponseBody["ObjectKey"],
			Content:     request.SourceFacePictureFileObject,
			ContentType: dara.String(""),
		}
		ossHeader = map[string]interface{}{
			"host":                  dara.StringValue(authResponseBody["Endpoint"]),
			"OSSAccessKeyId":        dara.StringValue(authResponseBody["AccessKeyId"]),
			"policy":                dara.StringValue(authResponseBody["EncodedPolicy"]),
			"Signature":             dara.StringValue(authResponseBody["Signature"]),
			"key":                   dara.StringValue(authResponseBody["ObjectKey"]),
			"file":                  fileObj,
			"success_action_status": "201",
		}
		_, _err = client._uploadOSSObject(authResponseBody["Bucket"], ossHeader, dara.Bool(useAccelerate), runtime)
		if _err != nil {
			return _result, _err
		}
		faceCompareV2Req.SourceFacePictureFile = dara.String("http://" + dara.StringValue(authResponseBody["Bucket"]) + "." + dara.StringValue(authResponseBody["Endpoint"]) + "/" + dara.StringValue(authResponseBody["ObjectKey"]))
	}

	if !dara.IsNil(request.TargetFacePictureFileObject) {
		authResponse, _err = authClient.CallApi(authParams, authReq, runtime)
		if _err != nil {
			return _result, _err
		}

		tmpBody = dara.ToMap(authResponse["body"])
		useAccelerate = dara.ForceBoolean(tmpBody["UseAccelerate"])
		authResponseBody = openapiutil.StringifyMapValue(tmpBody)
		fileObj = &dara.FileField{
			Filename:    authResponseBody["ObjectKey"],
			Content:     request.TargetFacePictureFileObject,
			ContentType: dara.String(""),
		}
		ossHeader = map[string]interface{}{
			"host":                  dara.StringValue(authResponseBody["Endpoint"]),
			"OSSAccessKeyId":        dara.StringValue(authResponseBody["AccessKeyId"]),
			"policy":                dara.StringValue(authResponseBody["EncodedPolicy"]),
			"Signature":             dara.StringValue(authResponseBody["Signature"]),
			"key":                   dara.StringValue(authResponseBody["ObjectKey"]),
			"file":                  fileObj,
			"success_action_status": "201",
		}
		_, _err = client._uploadOSSObject(authResponseBody["Bucket"], ossHeader, dara.Bool(useAccelerate), runtime)
		if _err != nil {
			return _result, _err
		}
		faceCompareV2Req.TargetFacePictureFile = dara.String("http://" + dara.StringValue(authResponseBody["Bucket"]) + "." + dara.StringValue(authResponseBody["Endpoint"]) + "/" + dara.StringValue(authResponseBody["ObjectKey"]))
	}

	faceCompareV2Resp, _err := client.FaceCompareV2WithOptions(faceCompareV2Req, runtime)
	if _err != nil {
		return _result, _err
	}

	_result = faceCompareV2Resp
	return _result, _err
}

// Summary:
//
// Performs a cross-comparison of faces.
//
// @param request - FaceCrossCompareIntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return FaceCrossCompareIntlResponse
func (client *Client) FaceCrossCompareIntlWithOptions(request *FaceCrossCompareIntlRequest, runtime *dara.RuntimeOptions) (_result *FaceCrossCompareIntlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CompareModel) {
		query["CompareModel"] = request.CompareModel
	}

	if !dara.IsNil(request.FaceVerifyThreshold) {
		query["FaceVerifyThreshold"] = request.FaceVerifyThreshold
	}

	if !dara.IsNil(request.MerchantBizId) {
		query["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.SceneCode) {
		query["SceneCode"] = request.SceneCode
	}

	if !dara.IsNil(request.SourceAFacePictureUrl) {
		query["SourceAFacePictureUrl"] = request.SourceAFacePictureUrl
	}

	if !dara.IsNil(request.SourceBFacePictureUrl) {
		query["SourceBFacePictureUrl"] = request.SourceBFacePictureUrl
	}

	if !dara.IsNil(request.SourceCFacePictureUrl) {
		query["SourceCFacePictureUrl"] = request.SourceCFacePictureUrl
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.SourceAFacePicture) {
		body["SourceAFacePicture"] = request.SourceAFacePicture
	}

	if !dara.IsNil(request.SourceBFacePicture) {
		body["SourceBFacePicture"] = request.SourceBFacePicture
	}

	if !dara.IsNil(request.SourceCFacePicture) {
		body["SourceCFacePicture"] = request.SourceCFacePicture
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("FaceCrossCompareIntl"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &FaceCrossCompareIntlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a cross-comparison of faces.
//
// @param request - FaceCrossCompareIntlRequest
//
// @return FaceCrossCompareIntlResponse
func (client *Client) FaceCrossCompareIntl(request *FaceCrossCompareIntlRequest) (_result *FaceCrossCompareIntlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &FaceCrossCompareIntlResponse{}
	_body, _err := client.FaceCrossCompareIntlWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Detects duplicate faces in scenarios where SDK integration is unavailable. This operation uses the API to pass face images and provides the following capabilities: verifying whether the user is a real person, comparing the face with a retained face for identity verification, searching a face library to check for existence, and automatically registering the face to a specified face library after successful verification.
//
// @param request - FaceDuplicationCheckIntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return FaceDuplicationCheckIntlResponse
func (client *Client) FaceDuplicationCheckIntlWithOptions(request *FaceDuplicationCheckIntlRequest, runtime *dara.RuntimeOptions) (_result *FaceDuplicationCheckIntlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AutoRegistration) {
		body["AutoRegistration"] = request.AutoRegistration
	}

	if !dara.IsNil(request.FaceAttributeCheck) {
		body["FaceAttributeCheck"] = request.FaceAttributeCheck
	}

	if !dara.IsNil(request.FaceGroupCodes) {
		body["FaceGroupCodes"] = request.FaceGroupCodes
	}

	if !dara.IsNil(request.FaceQualityCheck) {
		body["FaceQualityCheck"] = request.FaceQualityCheck
	}

	if !dara.IsNil(request.FaceRegisterGroupCode) {
		body["FaceRegisterGroupCode"] = request.FaceRegisterGroupCode
	}

	if !dara.IsNil(request.FaceVerifyThreshold) {
		body["FaceVerifyThreshold"] = request.FaceVerifyThreshold
	}

	if !dara.IsNil(request.Liveness) {
		body["Liveness"] = request.Liveness
	}

	if !dara.IsNil(request.MerchantBizId) {
		body["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.MerchantUserId) {
		body["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.ReturnFaces) {
		body["ReturnFaces"] = request.ReturnFaces
	}

	if !dara.IsNil(request.SaveFacePicture) {
		body["SaveFacePicture"] = request.SaveFacePicture
	}

	if !dara.IsNil(request.SceneCode) {
		body["SceneCode"] = request.SceneCode
	}

	if !dara.IsNil(request.SceneId) {
		body["SceneId"] = request.SceneId
	}

	if !dara.IsNil(request.SourceFacePicture) {
		body["SourceFacePicture"] = request.SourceFacePicture
	}

	if !dara.IsNil(request.SourceFacePictureUrl) {
		body["SourceFacePictureUrl"] = request.SourceFacePictureUrl
	}

	if !dara.IsNil(request.TargetFacePicture) {
		body["TargetFacePicture"] = request.TargetFacePicture
	}

	if !dara.IsNil(request.TargetFacePictureUrl) {
		body["TargetFacePictureUrl"] = request.TargetFacePictureUrl
	}

	if !dara.IsNil(request.UpdateFaceIfUserExists) {
		body["UpdateFaceIfUserExists"] = request.UpdateFaceIfUserExists
	}

	if !dara.IsNil(request.VerifyModel) {
		body["VerifyModel"] = request.VerifyModel
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("FaceDuplicationCheckIntl"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &FaceDuplicationCheckIntlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Detects duplicate faces in scenarios where SDK integration is unavailable. This operation uses the API to pass face images and provides the following capabilities: verifying whether the user is a real person, comparing the face with a retained face for identity verification, searching a face library to check for existence, and automatically registering the face to a specified face library after successful verification.
//
// @param request - FaceDuplicationCheckIntlRequest
//
// @return FaceDuplicationCheckIntlResponse
func (client *Client) FaceDuplicationCheckIntl(request *FaceDuplicationCheckIntlRequest) (_result *FaceDuplicationCheckIntlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &FaceDuplicationCheckIntlResponse{}
	_body, _err := client.FaceDuplicationCheckIntlWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Calls the server-side API of Face Guard International.
//
// @param request - FaceGuardRiskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return FaceGuardRiskResponse
func (client *Client) FaceGuardRiskWithOptions(request *FaceGuardRiskRequest, runtime *dara.RuntimeOptions) (_result *FaceGuardRiskResponse, _err error) {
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

	if !dara.IsNil(request.DeviceToken) {
		query["DeviceToken"] = request.DeviceToken
	}

	if !dara.IsNil(request.MerchantBizId) {
		query["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.Type) {
		query["Type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("FaceGuardRisk"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &FaceGuardRiskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Calls the server-side API of Face Guard International.
//
// @param request - FaceGuardRiskRequest
//
// @return FaceGuardRiskResponse
func (client *Client) FaceGuardRisk(request *FaceGuardRiskRequest) (_result *FaceGuardRiskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &FaceGuardRiskResponse{}
	_body, _err := client.FaceGuardRiskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs server-side passive liveness detection.
//
// @param request - FaceLivenessRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return FaceLivenessResponse
func (client *Client) FaceLivenessWithOptions(request *FaceLivenessRequest, runtime *dara.RuntimeOptions) (_result *FaceLivenessResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Crop) {
		query["Crop"] = request.Crop
	}

	if !dara.IsNil(request.FaceAttributeCheck) {
		query["FaceAttributeCheck"] = request.FaceAttributeCheck
	}

	if !dara.IsNil(request.FacePictureUrl) {
		query["FacePictureUrl"] = request.FacePictureUrl
	}

	if !dara.IsNil(request.FaceQuality) {
		query["FaceQuality"] = request.FaceQuality
	}

	if !dara.IsNil(request.FaceQualityCheck) {
		query["FaceQualityCheck"] = request.FaceQualityCheck
	}

	if !dara.IsNil(request.MerchantBizId) {
		query["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.MerchantUserId) {
		query["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.Occlusion) {
		query["Occlusion"] = request.Occlusion
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.FacePictureBase64) {
		body["FacePictureBase64"] = request.FacePictureBase64
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("FaceLiveness"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &FaceLivenessResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs server-side passive liveness detection.
//
// @param request - FaceLivenessRequest
//
// @return FaceLivenessResponse
func (client *Client) FaceLiveness(request *FaceLivenessRequest) (_result *FaceLivenessResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &FaceLivenessResponse{}
	_body, _err := client.FaceLivenessWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs liveness detection on a pre-captured face image passed through an API operation, and uses the Qwen-VL large model to detect forgery risks and determine whether the face belongs to a real person.
//
// Description:
//
// Calls the FaceLivenessV2 operation to perform liveness detection on a face image.
//
// @param request - FaceLivenessV2Request
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return FaceLivenessV2Response
func (client *Client) FaceLivenessV2WithOptions(request *FaceLivenessV2Request, runtime *dara.RuntimeOptions) (_result *FaceLivenessV2Response, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FaceAttributeCheck) {
		query["FaceAttributeCheck"] = request.FaceAttributeCheck
	}

	if !dara.IsNil(request.FacePictureFile) {
		query["FacePictureFile"] = request.FacePictureFile
	}

	if !dara.IsNil(request.FacePictureUrl) {
		query["FacePictureUrl"] = request.FacePictureUrl
	}

	if !dara.IsNil(request.FaceQualityCheck) {
		query["FaceQualityCheck"] = request.FaceQualityCheck
	}

	if !dara.IsNil(request.MerchantBizId) {
		query["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.MerchantUserId) {
		query["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.SceneId) {
		query["SceneId"] = request.SceneId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.FacePictureBase64) {
		body["FacePictureBase64"] = request.FacePictureBase64
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("FaceLivenessV2"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &FaceLivenessV2Response{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs liveness detection on a pre-captured face image passed through an API operation, and uses the Qwen-VL large model to detect forgery risks and determine whether the face belongs to a real person.
//
// Description:
//
// Calls the FaceLivenessV2 operation to perform liveness detection on a face image.
//
// @param request - FaceLivenessV2Request
//
// @return FaceLivenessV2Response
func (client *Client) FaceLivenessV2(request *FaceLivenessV2Request) (_result *FaceLivenessV2Response, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &FaceLivenessV2Response{}
	_body, _err := client.FaceLivenessV2WithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

func (client *Client) FaceLivenessV2Advance(request *FaceLivenessV2AdvanceRequest, runtime *dara.RuntimeOptions) (_result *FaceLivenessV2Response, _err error) {
	// Step 0: init client
	if dara.IsNil(client.Credential) {
		_err = &openapi.ClientError{
			Code:    dara.String("InvalidCredentials"),
			Message: dara.String("Please set up the credentials correctly. If you are setting them through environment variables, please ensure that ALIBABA_CLOUD_ACCESS_KEY_ID and ALIBABA_CLOUD_ACCESS_KEY_SECRET are set correctly. See https://help.aliyun.com/zh/sdk/developer-reference/configure-the-alibaba-cloud-accesskey-environment-variable-on-linux-macos-and-windows-systems for more details."),
		}
		return _result, _err
	}

	credentialModel, _err := client.Credential.GetCredential()
	if _err != nil {
		return _result, _err
	}

	accessKeyId := dara.StringValue(credentialModel.AccessKeyId)
	accessKeySecret := dara.StringValue(credentialModel.AccessKeySecret)
	securityToken := dara.StringValue(credentialModel.SecurityToken)
	credentialType := dara.StringValue(credentialModel.Type)
	openPlatformEndpoint := dara.StringValue(client.OpenPlatformEndpoint)
	if dara.IsNil(dara.String(openPlatformEndpoint)) || openPlatformEndpoint == "" {
		openPlatformEndpoint = "openplatform.aliyuncs.com"
	}

	if dara.IsNil(dara.String(credentialType)) {
		credentialType = "access_key"
	}

	authConfig := &openapiutil.Config{
		AccessKeyId:     dara.String(accessKeyId),
		AccessKeySecret: dara.String(accessKeySecret),
		SecurityToken:   dara.String(securityToken),
		Type:            dara.String(credentialType),
		Endpoint:        dara.String(openPlatformEndpoint),
		Protocol:        client.Protocol,
		RegionId:        client.RegionId,
	}
	authClient, _err := openapi.NewClient(authConfig)
	if _err != nil {
		return _result, _err
	}

	authRequest := map[string]*string{
		"Product":  dara.String("Cloudauth-intl"),
		"RegionId": client.RegionId,
	}
	authReq := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(authRequest),
	}
	authParams := &openapiutil.Params{
		Action:      dara.String("AuthorizeFileUpload"),
		Version:     dara.String("2019-12-19"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	authResponse := map[string]interface{}{}
	fileObj := &dara.FileField{}
	ossHeader := map[string]interface{}{}
	tmpBody := map[string]interface{}{}
	useAccelerate := false
	authResponseBody := make(map[string]*string)
	faceLivenessV2Req := &FaceLivenessV2Request{}
	openapiutil.Convert(request, faceLivenessV2Req)
	if !dara.IsNil(request.FacePictureFileObject) {
		authResponse, _err = authClient.CallApi(authParams, authReq, runtime)
		if _err != nil {
			return _result, _err
		}

		tmpBody = dara.ToMap(authResponse["body"])
		useAccelerate = dara.ForceBoolean(tmpBody["UseAccelerate"])
		authResponseBody = openapiutil.StringifyMapValue(tmpBody)
		fileObj = &dara.FileField{
			Filename:    authResponseBody["ObjectKey"],
			Content:     request.FacePictureFileObject,
			ContentType: dara.String(""),
		}
		ossHeader = map[string]interface{}{
			"host":                  dara.StringValue(authResponseBody["Endpoint"]),
			"OSSAccessKeyId":        dara.StringValue(authResponseBody["AccessKeyId"]),
			"policy":                dara.StringValue(authResponseBody["EncodedPolicy"]),
			"Signature":             dara.StringValue(authResponseBody["Signature"]),
			"key":                   dara.StringValue(authResponseBody["ObjectKey"]),
			"file":                  fileObj,
			"success_action_status": "201",
		}
		_, _err = client._uploadOSSObject(authResponseBody["Bucket"], ossHeader, dara.Bool(useAccelerate), runtime)
		if _err != nil {
			return _result, _err
		}
		faceLivenessV2Req.FacePictureFile = dara.String("http://" + dara.StringValue(authResponseBody["Bucket"]) + "." + dara.StringValue(authResponseBody["Endpoint"]) + "/" + dara.StringValue(authResponseBody["ObjectKey"]))
	}

	faceLivenessV2Resp, _err := client.FaceLivenessV2WithOptions(faceLivenessV2Req, runtime)
	if _err != nil {
		return _result, _err
	}

	_result = faceLivenessV2Resp
	return _result, _err
}

// Summary:
//
// Checks the quality of a face image.
//
// Description:
//
// Submits a face image and returns a quality score and a pass or fail result.
//
// @param request - FaceQualityCheckRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return FaceQualityCheckResponse
func (client *Client) FaceQualityCheckWithOptions(request *FaceQualityCheckRequest, runtime *dara.RuntimeOptions) (_result *FaceQualityCheckResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.MerchantUserId) {
		body["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.SourceFacePicture) {
		body["SourceFacePicture"] = request.SourceFacePicture
	}

	if !dara.IsNil(request.SourceFacePictureFile) {
		body["SourceFacePictureFile"] = request.SourceFacePictureFile
	}

	if !dara.IsNil(request.SourceFacePictureUrl) {
		body["SourceFacePictureUrl"] = request.SourceFacePictureUrl
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("FaceQualityCheck"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &FaceQualityCheckResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Checks the quality of a face image.
//
// Description:
//
// Submits a face image and returns a quality score and a pass or fail result.
//
// @param request - FaceQualityCheckRequest
//
// @return FaceQualityCheckResponse
func (client *Client) FaceQualityCheck(request *FaceQualityCheckRequest) (_result *FaceQualityCheckResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &FaceQualityCheckResponse{}
	_body, _err := client.FaceQualityCheckWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

func (client *Client) FaceQualityCheckAdvance(request *FaceQualityCheckAdvanceRequest, runtime *dara.RuntimeOptions) (_result *FaceQualityCheckResponse, _err error) {
	// Step 0: init client
	if dara.IsNil(client.Credential) {
		_err = &openapi.ClientError{
			Code:    dara.String("InvalidCredentials"),
			Message: dara.String("Please set up the credentials correctly. If you are setting them through environment variables, please ensure that ALIBABA_CLOUD_ACCESS_KEY_ID and ALIBABA_CLOUD_ACCESS_KEY_SECRET are set correctly. See https://help.aliyun.com/zh/sdk/developer-reference/configure-the-alibaba-cloud-accesskey-environment-variable-on-linux-macos-and-windows-systems for more details."),
		}
		return _result, _err
	}

	credentialModel, _err := client.Credential.GetCredential()
	if _err != nil {
		return _result, _err
	}

	accessKeyId := dara.StringValue(credentialModel.AccessKeyId)
	accessKeySecret := dara.StringValue(credentialModel.AccessKeySecret)
	securityToken := dara.StringValue(credentialModel.SecurityToken)
	credentialType := dara.StringValue(credentialModel.Type)
	openPlatformEndpoint := dara.StringValue(client.OpenPlatformEndpoint)
	if dara.IsNil(dara.String(openPlatformEndpoint)) || openPlatformEndpoint == "" {
		openPlatformEndpoint = "openplatform.aliyuncs.com"
	}

	if dara.IsNil(dara.String(credentialType)) {
		credentialType = "access_key"
	}

	authConfig := &openapiutil.Config{
		AccessKeyId:     dara.String(accessKeyId),
		AccessKeySecret: dara.String(accessKeySecret),
		SecurityToken:   dara.String(securityToken),
		Type:            dara.String(credentialType),
		Endpoint:        dara.String(openPlatformEndpoint),
		Protocol:        client.Protocol,
		RegionId:        client.RegionId,
	}
	authClient, _err := openapi.NewClient(authConfig)
	if _err != nil {
		return _result, _err
	}

	authRequest := map[string]*string{
		"Product":  dara.String("Cloudauth-intl"),
		"RegionId": client.RegionId,
	}
	authReq := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(authRequest),
	}
	authParams := &openapiutil.Params{
		Action:      dara.String("AuthorizeFileUpload"),
		Version:     dara.String("2019-12-19"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	authResponse := map[string]interface{}{}
	fileObj := &dara.FileField{}
	ossHeader := map[string]interface{}{}
	tmpBody := map[string]interface{}{}
	useAccelerate := false
	authResponseBody := make(map[string]*string)
	faceQualityCheckReq := &FaceQualityCheckRequest{}
	openapiutil.Convert(request, faceQualityCheckReq)
	if !dara.IsNil(request.SourceFacePictureFileObject) {
		authResponse, _err = authClient.CallApi(authParams, authReq, runtime)
		if _err != nil {
			return _result, _err
		}

		tmpBody = dara.ToMap(authResponse["body"])
		useAccelerate = dara.ForceBoolean(tmpBody["UseAccelerate"])
		authResponseBody = openapiutil.StringifyMapValue(tmpBody)
		fileObj = &dara.FileField{
			Filename:    authResponseBody["ObjectKey"],
			Content:     request.SourceFacePictureFileObject,
			ContentType: dara.String(""),
		}
		ossHeader = map[string]interface{}{
			"host":                  dara.StringValue(authResponseBody["Endpoint"]),
			"OSSAccessKeyId":        dara.StringValue(authResponseBody["AccessKeyId"]),
			"policy":                dara.StringValue(authResponseBody["EncodedPolicy"]),
			"Signature":             dara.StringValue(authResponseBody["Signature"]),
			"key":                   dara.StringValue(authResponseBody["ObjectKey"]),
			"file":                  fileObj,
			"success_action_status": "201",
		}
		_, _err = client._uploadOSSObject(authResponseBody["Bucket"], ossHeader, dara.Bool(useAccelerate), runtime)
		if _err != nil {
			return _result, _err
		}
		faceQualityCheckReq.SourceFacePictureFile = dara.String("http://" + dara.StringValue(authResponseBody["Bucket"]) + "." + dara.StringValue(authResponseBody["Endpoint"]) + "/" + dara.StringValue(authResponseBody["ObjectKey"]))
	}

	faceQualityCheckResp, _err := client.FaceQualityCheckWithOptions(faceQualityCheckReq, runtime)
	if _err != nil {
		return _result, _err
	}

	_result = faceQualityCheckResp
	return _result, _err
}

// Summary:
//
// Searches for a face.
//
// Description:
//
// Submits a face image to perform a 1:N search in a specified face library and checks whether the person already exists.
//
// @param request - FaceSearchRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return FaceSearchResponse
func (client *Client) FaceSearchWithOptions(request *FaceSearchRequest, runtime *dara.RuntimeOptions) (_result *FaceSearchResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.FaceGroupCodes) {
		body["FaceGroupCodes"] = request.FaceGroupCodes
	}

	if !dara.IsNil(request.FaceQualityCheck) {
		body["FaceQualityCheck"] = request.FaceQualityCheck
	}

	if !dara.IsNil(request.MerchantUserId) {
		body["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.ReturnFaces) {
		body["ReturnFaces"] = request.ReturnFaces
	}

	if !dara.IsNil(request.SourceFacePicture) {
		body["SourceFacePicture"] = request.SourceFacePicture
	}

	if !dara.IsNil(request.SourceFacePictureFile) {
		body["SourceFacePictureFile"] = request.SourceFacePictureFile
	}

	if !dara.IsNil(request.SourceFacePictureUrl) {
		body["SourceFacePictureUrl"] = request.SourceFacePictureUrl
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("FaceSearch"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &FaceSearchResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Searches for a face.
//
// Description:
//
// Submits a face image to perform a 1:N search in a specified face library and checks whether the person already exists.
//
// @param request - FaceSearchRequest
//
// @return FaceSearchResponse
func (client *Client) FaceSearch(request *FaceSearchRequest) (_result *FaceSearchResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &FaceSearchResponse{}
	_body, _err := client.FaceSearchWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

func (client *Client) FaceSearchAdvance(request *FaceSearchAdvanceRequest, runtime *dara.RuntimeOptions) (_result *FaceSearchResponse, _err error) {
	// Step 0: init client
	if dara.IsNil(client.Credential) {
		_err = &openapi.ClientError{
			Code:    dara.String("InvalidCredentials"),
			Message: dara.String("Please set up the credentials correctly. If you are setting them through environment variables, please ensure that ALIBABA_CLOUD_ACCESS_KEY_ID and ALIBABA_CLOUD_ACCESS_KEY_SECRET are set correctly. See https://help.aliyun.com/zh/sdk/developer-reference/configure-the-alibaba-cloud-accesskey-environment-variable-on-linux-macos-and-windows-systems for more details."),
		}
		return _result, _err
	}

	credentialModel, _err := client.Credential.GetCredential()
	if _err != nil {
		return _result, _err
	}

	accessKeyId := dara.StringValue(credentialModel.AccessKeyId)
	accessKeySecret := dara.StringValue(credentialModel.AccessKeySecret)
	securityToken := dara.StringValue(credentialModel.SecurityToken)
	credentialType := dara.StringValue(credentialModel.Type)
	openPlatformEndpoint := dara.StringValue(client.OpenPlatformEndpoint)
	if dara.IsNil(dara.String(openPlatformEndpoint)) || openPlatformEndpoint == "" {
		openPlatformEndpoint = "openplatform.aliyuncs.com"
	}

	if dara.IsNil(dara.String(credentialType)) {
		credentialType = "access_key"
	}

	authConfig := &openapiutil.Config{
		AccessKeyId:     dara.String(accessKeyId),
		AccessKeySecret: dara.String(accessKeySecret),
		SecurityToken:   dara.String(securityToken),
		Type:            dara.String(credentialType),
		Endpoint:        dara.String(openPlatformEndpoint),
		Protocol:        client.Protocol,
		RegionId:        client.RegionId,
	}
	authClient, _err := openapi.NewClient(authConfig)
	if _err != nil {
		return _result, _err
	}

	authRequest := map[string]*string{
		"Product":  dara.String("Cloudauth-intl"),
		"RegionId": client.RegionId,
	}
	authReq := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(authRequest),
	}
	authParams := &openapiutil.Params{
		Action:      dara.String("AuthorizeFileUpload"),
		Version:     dara.String("2019-12-19"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	authResponse := map[string]interface{}{}
	fileObj := &dara.FileField{}
	ossHeader := map[string]interface{}{}
	tmpBody := map[string]interface{}{}
	useAccelerate := false
	authResponseBody := make(map[string]*string)
	faceSearchReq := &FaceSearchRequest{}
	openapiutil.Convert(request, faceSearchReq)
	if !dara.IsNil(request.SourceFacePictureFileObject) {
		authResponse, _err = authClient.CallApi(authParams, authReq, runtime)
		if _err != nil {
			return _result, _err
		}

		tmpBody = dara.ToMap(authResponse["body"])
		useAccelerate = dara.ForceBoolean(tmpBody["UseAccelerate"])
		authResponseBody = openapiutil.StringifyMapValue(tmpBody)
		fileObj = &dara.FileField{
			Filename:    authResponseBody["ObjectKey"],
			Content:     request.SourceFacePictureFileObject,
			ContentType: dara.String(""),
		}
		ossHeader = map[string]interface{}{
			"host":                  dara.StringValue(authResponseBody["Endpoint"]),
			"OSSAccessKeyId":        dara.StringValue(authResponseBody["AccessKeyId"]),
			"policy":                dara.StringValue(authResponseBody["EncodedPolicy"]),
			"Signature":             dara.StringValue(authResponseBody["Signature"]),
			"key":                   dara.StringValue(authResponseBody["ObjectKey"]),
			"file":                  fileObj,
			"success_action_status": "201",
		}
		_, _err = client._uploadOSSObject(authResponseBody["Bucket"], ossHeader, dara.Bool(useAccelerate), runtime)
		if _err != nil {
			return _result, _err
		}
		faceSearchReq.SourceFacePictureFile = dara.String("http://" + dara.StringValue(authResponseBody["Bucket"]) + "." + dara.StringValue(authResponseBody["Endpoint"]) + "/" + dara.StringValue(authResponseBody["ObjectKey"]))
	}

	faceSearchResp, _err := client.FaceSearchWithOptions(faceSearchReq, runtime)
	if _err != nil {
		return _result, _err
	}

	_result = faceSearchResp
	return _result, _err
}

// Summary:
//
// Detects real faces by using pre-obtained face images passed through the API operation. The algorithm primarily identifies basic render liveness attacks such as screen recaptures and printed photos, and supports face comparison to authenticate whether two images belong to the same person.
//
// Description:
//
// Calls the FaceVerifyIntl API operation to perform liveness detection on face images.
//
// @param request - FaceVerifyIntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return FaceVerifyIntlResponse
func (client *Client) FaceVerifyIntlWithOptions(request *FaceVerifyIntlRequest, runtime *dara.RuntimeOptions) (_result *FaceVerifyIntlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AutoRegistration) {
		query["AutoRegistration"] = request.AutoRegistration
	}

	if !dara.IsNil(request.FaceAttributeCheck) {
		query["FaceAttributeCheck"] = request.FaceAttributeCheck
	}

	if !dara.IsNil(request.FaceGroupCodes) {
		query["FaceGroupCodes"] = request.FaceGroupCodes
	}

	if !dara.IsNil(request.FaceQualityCheck) {
		query["FaceQualityCheck"] = request.FaceQualityCheck
	}

	if !dara.IsNil(request.FaceRegisterGroupCode) {
		query["FaceRegisterGroupCode"] = request.FaceRegisterGroupCode
	}

	if !dara.IsNil(request.MerchantBizId) {
		query["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.MerchantUserId) {
		query["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.ReturnFaces) {
		query["ReturnFaces"] = request.ReturnFaces
	}

	if !dara.IsNil(request.SceneId) {
		query["SceneId"] = request.SceneId
	}

	if !dara.IsNil(request.SourceFacePictureFile) {
		query["SourceFacePictureFile"] = request.SourceFacePictureFile
	}

	if !dara.IsNil(request.SourceFacePictureUrl) {
		query["SourceFacePictureUrl"] = request.SourceFacePictureUrl
	}

	if !dara.IsNil(request.TargetFacePictureFile) {
		query["TargetFacePictureFile"] = request.TargetFacePictureFile
	}

	if !dara.IsNil(request.TargetFacePictureUrl) {
		query["TargetFacePictureUrl"] = request.TargetFacePictureUrl
	}

	if !dara.IsNil(request.UpdateFaceIfUserExists) {
		query["UpdateFaceIfUserExists"] = request.UpdateFaceIfUserExists
	}

	if !dara.IsNil(request.VerifyModel) {
		query["VerifyModel"] = request.VerifyModel
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.SourceFacePicture) {
		body["SourceFacePicture"] = request.SourceFacePicture
	}

	if !dara.IsNil(request.TargetFacePicture) {
		body["TargetFacePicture"] = request.TargetFacePicture
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("FaceVerifyIntl"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &FaceVerifyIntlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Detects real faces by using pre-obtained face images passed through the API operation. The algorithm primarily identifies basic render liveness attacks such as screen recaptures and printed photos, and supports face comparison to authenticate whether two images belong to the same person.
//
// Description:
//
// Calls the FaceVerifyIntl API operation to perform liveness detection on face images.
//
// @param request - FaceVerifyIntlRequest
//
// @return FaceVerifyIntlResponse
func (client *Client) FaceVerifyIntl(request *FaceVerifyIntlRequest) (_result *FaceVerifyIntlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &FaceVerifyIntlResponse{}
	_body, _err := client.FaceVerifyIntlWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

func (client *Client) FaceVerifyIntlAdvance(request *FaceVerifyIntlAdvanceRequest, runtime *dara.RuntimeOptions) (_result *FaceVerifyIntlResponse, _err error) {
	// Step 0: init client
	if dara.IsNil(client.Credential) {
		_err = &openapi.ClientError{
			Code:    dara.String("InvalidCredentials"),
			Message: dara.String("Please set up the credentials correctly. If you are setting them through environment variables, please ensure that ALIBABA_CLOUD_ACCESS_KEY_ID and ALIBABA_CLOUD_ACCESS_KEY_SECRET are set correctly. See https://help.aliyun.com/zh/sdk/developer-reference/configure-the-alibaba-cloud-accesskey-environment-variable-on-linux-macos-and-windows-systems for more details."),
		}
		return _result, _err
	}

	credentialModel, _err := client.Credential.GetCredential()
	if _err != nil {
		return _result, _err
	}

	accessKeyId := dara.StringValue(credentialModel.AccessKeyId)
	accessKeySecret := dara.StringValue(credentialModel.AccessKeySecret)
	securityToken := dara.StringValue(credentialModel.SecurityToken)
	credentialType := dara.StringValue(credentialModel.Type)
	openPlatformEndpoint := dara.StringValue(client.OpenPlatformEndpoint)
	if dara.IsNil(dara.String(openPlatformEndpoint)) || openPlatformEndpoint == "" {
		openPlatformEndpoint = "openplatform.aliyuncs.com"
	}

	if dara.IsNil(dara.String(credentialType)) {
		credentialType = "access_key"
	}

	authConfig := &openapiutil.Config{
		AccessKeyId:     dara.String(accessKeyId),
		AccessKeySecret: dara.String(accessKeySecret),
		SecurityToken:   dara.String(securityToken),
		Type:            dara.String(credentialType),
		Endpoint:        dara.String(openPlatformEndpoint),
		Protocol:        client.Protocol,
		RegionId:        client.RegionId,
	}
	authClient, _err := openapi.NewClient(authConfig)
	if _err != nil {
		return _result, _err
	}

	authRequest := map[string]*string{
		"Product":  dara.String("Cloudauth-intl"),
		"RegionId": client.RegionId,
	}
	authReq := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(authRequest),
	}
	authParams := &openapiutil.Params{
		Action:      dara.String("AuthorizeFileUpload"),
		Version:     dara.String("2019-12-19"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	authResponse := map[string]interface{}{}
	fileObj := &dara.FileField{}
	ossHeader := map[string]interface{}{}
	tmpBody := map[string]interface{}{}
	useAccelerate := false
	authResponseBody := make(map[string]*string)
	faceVerifyIntlReq := &FaceVerifyIntlRequest{}
	openapiutil.Convert(request, faceVerifyIntlReq)
	if !dara.IsNil(request.SourceFacePictureFileObject) {
		authResponse, _err = authClient.CallApi(authParams, authReq, runtime)
		if _err != nil {
			return _result, _err
		}

		tmpBody = dara.ToMap(authResponse["body"])
		useAccelerate = dara.ForceBoolean(tmpBody["UseAccelerate"])
		authResponseBody = openapiutil.StringifyMapValue(tmpBody)
		fileObj = &dara.FileField{
			Filename:    authResponseBody["ObjectKey"],
			Content:     request.SourceFacePictureFileObject,
			ContentType: dara.String(""),
		}
		ossHeader = map[string]interface{}{
			"host":                  dara.StringValue(authResponseBody["Endpoint"]),
			"OSSAccessKeyId":        dara.StringValue(authResponseBody["AccessKeyId"]),
			"policy":                dara.StringValue(authResponseBody["EncodedPolicy"]),
			"Signature":             dara.StringValue(authResponseBody["Signature"]),
			"key":                   dara.StringValue(authResponseBody["ObjectKey"]),
			"file":                  fileObj,
			"success_action_status": "201",
		}
		_, _err = client._uploadOSSObject(authResponseBody["Bucket"], ossHeader, dara.Bool(useAccelerate), runtime)
		if _err != nil {
			return _result, _err
		}
		faceVerifyIntlReq.SourceFacePictureFile = dara.String("http://" + dara.StringValue(authResponseBody["Bucket"]) + "." + dara.StringValue(authResponseBody["Endpoint"]) + "/" + dara.StringValue(authResponseBody["ObjectKey"]))
	}

	if !dara.IsNil(request.TargetFacePictureFileObject) {
		authResponse, _err = authClient.CallApi(authParams, authReq, runtime)
		if _err != nil {
			return _result, _err
		}

		tmpBody = dara.ToMap(authResponse["body"])
		useAccelerate = dara.ForceBoolean(tmpBody["UseAccelerate"])
		authResponseBody = openapiutil.StringifyMapValue(tmpBody)
		fileObj = &dara.FileField{
			Filename:    authResponseBody["ObjectKey"],
			Content:     request.TargetFacePictureFileObject,
			ContentType: dara.String(""),
		}
		ossHeader = map[string]interface{}{
			"host":                  dara.StringValue(authResponseBody["Endpoint"]),
			"OSSAccessKeyId":        dara.StringValue(authResponseBody["AccessKeyId"]),
			"policy":                dara.StringValue(authResponseBody["EncodedPolicy"]),
			"Signature":             dara.StringValue(authResponseBody["Signature"]),
			"key":                   dara.StringValue(authResponseBody["ObjectKey"]),
			"file":                  fileObj,
			"success_action_status": "201",
		}
		_, _err = client._uploadOSSObject(authResponseBody["Bucket"], ossHeader, dara.Bool(useAccelerate), runtime)
		if _err != nil {
			return _result, _err
		}
		faceVerifyIntlReq.TargetFacePictureFile = dara.String("http://" + dara.StringValue(authResponseBody["Bucket"]) + "." + dara.StringValue(authResponseBody["Endpoint"]) + "/" + dara.StringValue(authResponseBody["ObjectKey"]))
	}

	faceVerifyIntlResp, _err := client.FaceVerifyIntlWithOptions(faceVerifyIntlReq, runtime)
	if _err != nil {
		return _result, _err
	}

	_result = faceVerifyIntlResp
	return _result, _err
}

// Deprecated: OpenAPI FraudResultCallBack is deprecated
//
// Summary:
//
// Calls the eKYC global anti-spoofing callback operation.
//
// @param request - FraudResultCallBackRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return FraudResultCallBackResponse
func (client *Client) FraudResultCallBackWithOptions(request *FraudResultCallBackRequest, runtime *dara.RuntimeOptions) (_result *FraudResultCallBackResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CertifyId) {
		query["CertifyId"] = request.CertifyId
	}

	if !dara.IsNil(request.ExtParams) {
		query["ExtParams"] = request.ExtParams
	}

	if !dara.IsNil(request.ResultCode) {
		query["ResultCode"] = request.ResultCode
	}

	if !dara.IsNil(request.VerifyDeployEnv) {
		query["VerifyDeployEnv"] = request.VerifyDeployEnv
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("FraudResultCallBack"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &FraudResultCallBackResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Deprecated: OpenAPI FraudResultCallBack is deprecated
//
// Summary:
//
// Calls the eKYC global anti-spoofing callback operation.
//
// @param request - FraudResultCallBackRequest
//
// @return FraudResultCallBackResponse
// Deprecated
func (client *Client) FraudResultCallBack(request *FraudResultCallBackRequest) (_result *FraudResultCallBackResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &FraudResultCallBackResponse{}
	_body, _err := client.FraudResultCallBackWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Verifies the validity period of the two identity elements.
//
// @param request - Id2MetaPeriodVerifyIntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return Id2MetaPeriodVerifyIntlResponse
func (client *Client) Id2MetaPeriodVerifyIntlWithOptions(request *Id2MetaPeriodVerifyIntlRequest, runtime *dara.RuntimeOptions) (_result *Id2MetaPeriodVerifyIntlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DocName) {
		body["DocName"] = request.DocName
	}

	if !dara.IsNil(request.DocNo) {
		body["DocNo"] = request.DocNo
	}

	if !dara.IsNil(request.DocType) {
		body["DocType"] = request.DocType
	}

	if !dara.IsNil(request.MerchantBizId) {
		body["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.MerchantUserId) {
		body["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.ProductCode) {
		body["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.SceneCode) {
		body["SceneCode"] = request.SceneCode
	}

	if !dara.IsNil(request.ValidityEndDate) {
		body["ValidityEndDate"] = request.ValidityEndDate
	}

	if !dara.IsNil(request.ValidityStartDate) {
		body["ValidityStartDate"] = request.ValidityStartDate
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("Id2MetaPeriodVerifyIntl"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &Id2MetaPeriodVerifyIntlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Verifies the validity period of the two identity elements.
//
// @param request - Id2MetaPeriodVerifyIntlRequest
//
// @return Id2MetaPeriodVerifyIntlResponse
func (client *Client) Id2MetaPeriodVerifyIntl(request *Id2MetaPeriodVerifyIntlRequest) (_result *Id2MetaPeriodVerifyIntlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &Id2MetaPeriodVerifyIntlResponse{}
	_body, _err := client.Id2MetaPeriodVerifyIntlWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Verifies the authenticity and consistency of a name and an ID card number through an authoritative data source.
//
// @param request - Id2MetaVerifyIntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return Id2MetaVerifyIntlResponse
func (client *Client) Id2MetaVerifyIntlWithOptions(request *Id2MetaVerifyIntlRequest, runtime *dara.RuntimeOptions) (_result *Id2MetaVerifyIntlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.IdentifyNum) {
		query["IdentifyNum"] = request.IdentifyNum
	}

	if !dara.IsNil(request.ParamType) {
		query["ParamType"] = request.ParamType
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.UserName) {
		query["UserName"] = request.UserName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("Id2MetaVerifyIntl"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &Id2MetaVerifyIntlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Verifies the authenticity and consistency of a name and an ID card number through an authoritative data source.
//
// @param request - Id2MetaVerifyIntlRequest
//
// @return Id2MetaVerifyIntlResponse
func (client *Client) Id2MetaVerifyIntl(request *Id2MetaVerifyIntlRequest) (_result *Id2MetaVerifyIntlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &Id2MetaVerifyIntlResponse{}
	_body, _err := client.Id2MetaVerifyIntlWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Verifies the identity of Indonesian users by directly calling the authoritative source API in independent business scenarios.
//
// @param request - IdnAuthorityVerifyIntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return IdnAuthorityVerifyIntlResponse
func (client *Client) IdnAuthorityVerifyIntlWithOptions(request *IdnAuthorityVerifyIntlRequest, runtime *dara.RuntimeOptions) (_result *IdnAuthorityVerifyIntlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BirthDate) {
		query["BirthDate"] = request.BirthDate
	}

	if !dara.IsNil(request.Email) {
		query["Email"] = request.Email
	}

	if !dara.IsNil(request.FullName) {
		query["FullName"] = request.FullName
	}

	if !dara.IsNil(request.IdNumber) {
		query["IdNumber"] = request.IdNumber
	}

	if !dara.IsNil(request.MerchantBizId) {
		query["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.MerchantUserId) {
		query["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.Mobile) {
		query["Mobile"] = request.Mobile
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.SceneCode) {
		query["SceneCode"] = request.SceneCode
	}

	if !dara.IsNil(request.SourceFacePictureFile) {
		query["SourceFacePictureFile"] = request.SourceFacePictureFile
	}

	if !dara.IsNil(request.SourceFacePictureUrl) {
		query["SourceFacePictureUrl"] = request.SourceFacePictureUrl
	}

	if !dara.IsNil(request.Timestamp) {
		query["Timestamp"] = request.Timestamp
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.SourceFacePicture) {
		body["SourceFacePicture"] = request.SourceFacePicture
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("IdnAuthorityVerifyIntl"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &IdnAuthorityVerifyIntlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Verifies the identity of Indonesian users by directly calling the authoritative source API in independent business scenarios.
//
// @param request - IdnAuthorityVerifyIntlRequest
//
// @return IdnAuthorityVerifyIntlResponse
func (client *Client) IdnAuthorityVerifyIntl(request *IdnAuthorityVerifyIntlRequest) (_result *IdnAuthorityVerifyIntlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &IdnAuthorityVerifyIntlResponse{}
	_body, _err := client.IdnAuthorityVerifyIntlWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

func (client *Client) IdnAuthorityVerifyIntlAdvance(request *IdnAuthorityVerifyIntlAdvanceRequest, runtime *dara.RuntimeOptions) (_result *IdnAuthorityVerifyIntlResponse, _err error) {
	// Step 0: init client
	if dara.IsNil(client.Credential) {
		_err = &openapi.ClientError{
			Code:    dara.String("InvalidCredentials"),
			Message: dara.String("Please set up the credentials correctly. If you are setting them through environment variables, please ensure that ALIBABA_CLOUD_ACCESS_KEY_ID and ALIBABA_CLOUD_ACCESS_KEY_SECRET are set correctly. See https://help.aliyun.com/zh/sdk/developer-reference/configure-the-alibaba-cloud-accesskey-environment-variable-on-linux-macos-and-windows-systems for more details."),
		}
		return _result, _err
	}

	credentialModel, _err := client.Credential.GetCredential()
	if _err != nil {
		return _result, _err
	}

	accessKeyId := dara.StringValue(credentialModel.AccessKeyId)
	accessKeySecret := dara.StringValue(credentialModel.AccessKeySecret)
	securityToken := dara.StringValue(credentialModel.SecurityToken)
	credentialType := dara.StringValue(credentialModel.Type)
	openPlatformEndpoint := dara.StringValue(client.OpenPlatformEndpoint)
	if dara.IsNil(dara.String(openPlatformEndpoint)) || openPlatformEndpoint == "" {
		openPlatformEndpoint = "openplatform.aliyuncs.com"
	}

	if dara.IsNil(dara.String(credentialType)) {
		credentialType = "access_key"
	}

	authConfig := &openapiutil.Config{
		AccessKeyId:     dara.String(accessKeyId),
		AccessKeySecret: dara.String(accessKeySecret),
		SecurityToken:   dara.String(securityToken),
		Type:            dara.String(credentialType),
		Endpoint:        dara.String(openPlatformEndpoint),
		Protocol:        client.Protocol,
		RegionId:        client.RegionId,
	}
	authClient, _err := openapi.NewClient(authConfig)
	if _err != nil {
		return _result, _err
	}

	authRequest := map[string]*string{
		"Product":  dara.String("Cloudauth-intl"),
		"RegionId": client.RegionId,
	}
	authReq := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(authRequest),
	}
	authParams := &openapiutil.Params{
		Action:      dara.String("AuthorizeFileUpload"),
		Version:     dara.String("2019-12-19"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	authResponse := map[string]interface{}{}
	fileObj := &dara.FileField{}
	ossHeader := map[string]interface{}{}
	tmpBody := map[string]interface{}{}
	useAccelerate := false
	authResponseBody := make(map[string]*string)
	idnAuthorityVerifyIntlReq := &IdnAuthorityVerifyIntlRequest{}
	openapiutil.Convert(request, idnAuthorityVerifyIntlReq)
	if !dara.IsNil(request.SourceFacePictureFileObject) {
		authResponse, _err = authClient.CallApi(authParams, authReq, runtime)
		if _err != nil {
			return _result, _err
		}

		tmpBody = dara.ToMap(authResponse["body"])
		useAccelerate = dara.ForceBoolean(tmpBody["UseAccelerate"])
		authResponseBody = openapiutil.StringifyMapValue(tmpBody)
		fileObj = &dara.FileField{
			Filename:    authResponseBody["ObjectKey"],
			Content:     request.SourceFacePictureFileObject,
			ContentType: dara.String(""),
		}
		ossHeader = map[string]interface{}{
			"host":                  dara.StringValue(authResponseBody["Endpoint"]),
			"OSSAccessKeyId":        dara.StringValue(authResponseBody["AccessKeyId"]),
			"policy":                dara.StringValue(authResponseBody["EncodedPolicy"]),
			"Signature":             dara.StringValue(authResponseBody["Signature"]),
			"key":                   dara.StringValue(authResponseBody["ObjectKey"]),
			"file":                  fileObj,
			"success_action_status": "201",
		}
		_, _err = client._uploadOSSObject(authResponseBody["Bucket"], ossHeader, dara.Bool(useAccelerate), runtime)
		if _err != nil {
			return _result, _err
		}
		idnAuthorityVerifyIntlReq.SourceFacePictureFile = dara.String("http://" + dara.StringValue(authResponseBody["Bucket"]) + "." + dara.StringValue(authResponseBody["Endpoint"]) + "/" + dara.StringValue(authResponseBody["ObjectKey"]))
	}

	idnAuthorityVerifyIntlResp, _err := client.IdnAuthorityVerifyIntlWithOptions(idnAuthorityVerifyIntlReq, runtime)
	if _err != nil {
		return _result, _err
	}

	_result = idnAuthorityVerifyIntlResp
	return _result, _err
}

// Summary:
//
// Initializes the authentication process.
//
// @param tmpReq - InitializeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return InitializeResponse
func (client *Client) InitializeWithOptions(tmpReq *InitializeRequest, runtime *dara.RuntimeOptions) (_result *InitializeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &InitializeShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.DocPageConfig) {
		request.DocPageConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.DocPageConfig, dara.String("DocPageConfig"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppQualityCheck) {
		query["AppQualityCheck"] = request.AppQualityCheck
	}

	if !dara.IsNil(request.Authorize) {
		query["Authorize"] = request.Authorize
	}

	if !dara.IsNil(request.AutoDocPageConfig) {
		query["AutoDocPageConfig"] = request.AutoDocPageConfig
	}

	if !dara.IsNil(request.AutoRegistration) {
		query["AutoRegistration"] = request.AutoRegistration
	}

	if !dara.IsNil(request.CallbackToken) {
		query["CallbackToken"] = request.CallbackToken
	}

	if !dara.IsNil(request.CallbackUrl) {
		query["CallbackUrl"] = request.CallbackUrl
	}

	if !dara.IsNil(request.ChameleonFrameEnable) {
		query["ChameleonFrameEnable"] = request.ChameleonFrameEnable
	}

	if !dara.IsNil(request.Crop) {
		query["Crop"] = request.Crop
	}

	if !dara.IsNil(request.DateOfBirth) {
		query["DateOfBirth"] = request.DateOfBirth
	}

	if !dara.IsNil(request.DateOfExpiry) {
		query["DateOfExpiry"] = request.DateOfExpiry
	}

	if !dara.IsNil(request.DocName) {
		query["DocName"] = request.DocName
	}

	if !dara.IsNil(request.DocNo) {
		query["DocNo"] = request.DocNo
	}

	if !dara.IsNil(request.DocPageConfigShrink) {
		query["DocPageConfig"] = request.DocPageConfigShrink
	}

	if !dara.IsNil(request.DocScanMode) {
		query["DocScanMode"] = request.DocScanMode
	}

	if !dara.IsNil(request.DocType) {
		query["DocType"] = request.DocType
	}

	if !dara.IsNil(request.DocVideo) {
		query["DocVideo"] = request.DocVideo
	}

	if !dara.IsNil(request.DocumentNumber) {
		query["DocumentNumber"] = request.DocumentNumber
	}

	if !dara.IsNil(request.EditOcrResult) {
		query["EditOcrResult"] = request.EditOcrResult
	}

	if !dara.IsNil(request.Email) {
		query["Email"] = request.Email
	}

	if !dara.IsNil(request.ExperienceCode) {
		query["ExperienceCode"] = request.ExperienceCode
	}

	if !dara.IsNil(request.FaceAttributeCheck) {
		query["FaceAttributeCheck"] = request.FaceAttributeCheck
	}

	if !dara.IsNil(request.FaceGroupCodes) {
		query["FaceGroupCodes"] = request.FaceGroupCodes
	}

	if !dara.IsNil(request.FacePictureUrl) {
		query["FacePictureUrl"] = request.FacePictureUrl
	}

	if !dara.IsNil(request.FaceRegisterGroupCode) {
		query["FaceRegisterGroupCode"] = request.FaceRegisterGroupCode
	}

	if !dara.IsNil(request.FaceVerifyThreshold) {
		query["FaceVerifyThreshold"] = request.FaceVerifyThreshold
	}

	if !dara.IsNil(request.IdFaceQuality) {
		query["IdFaceQuality"] = request.IdFaceQuality
	}

	if !dara.IsNil(request.IdSpoof) {
		query["IdSpoof"] = request.IdSpoof
	}

	if !dara.IsNil(request.IdThreshold) {
		query["IdThreshold"] = request.IdThreshold
	}

	if !dara.IsNil(request.IsForceFaceCentered) {
		query["IsForceFaceCentered"] = request.IsForceFaceCentered
	}

	if !dara.IsNil(request.LanguageConfig) {
		query["LanguageConfig"] = request.LanguageConfig
	}

	if !dara.IsNil(request.MRTDInput) {
		query["MRTDInput"] = request.MRTDInput
	}

	if !dara.IsNil(request.MerchantBizId) {
		query["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.MerchantUserId) {
		query["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.MetaInfo) {
		query["MetaInfo"] = request.MetaInfo
	}

	if !dara.IsNil(request.Mobile) {
		query["Mobile"] = request.Mobile
	}

	if !dara.IsNil(request.Model) {
		query["Model"] = request.Model
	}

	if !dara.IsNil(request.NeedMultiFaceCheck) {
		query["NeedMultiFaceCheck"] = request.NeedMultiFaceCheck
	}

	if !dara.IsNil(request.Ocr) {
		query["Ocr"] = request.Ocr
	}

	if !dara.IsNil(request.OcrValueStandard) {
		query["OcrValueStandard"] = request.OcrValueStandard
	}

	if !dara.IsNil(request.Pages) {
		query["Pages"] = request.Pages
	}

	if !dara.IsNil(request.ProcedurePriority) {
		query["ProcedurePriority"] = request.ProcedurePriority
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.ProductFlow) {
		query["ProductFlow"] = request.ProductFlow
	}

	if !dara.IsNil(request.ReturnFaces) {
		query["ReturnFaces"] = request.ReturnFaces
	}

	if !dara.IsNil(request.ReturnUrl) {
		query["ReturnUrl"] = request.ReturnUrl
	}

	if !dara.IsNil(request.SaveFacePicture) {
		query["SaveFacePicture"] = request.SaveFacePicture
	}

	if !dara.IsNil(request.SceneCode) {
		query["SceneCode"] = request.SceneCode
	}

	if !dara.IsNil(request.SecurityLevel) {
		query["SecurityLevel"] = request.SecurityLevel
	}

	if !dara.IsNil(request.ShowAlbumIcon) {
		query["ShowAlbumIcon"] = request.ShowAlbumIcon
	}

	if !dara.IsNil(request.ShowGuidePage) {
		query["ShowGuidePage"] = request.ShowGuidePage
	}

	if !dara.IsNil(request.ShowOcrResult) {
		query["ShowOcrResult"] = request.ShowOcrResult
	}

	if !dara.IsNil(request.StyleConfig) {
		query["StyleConfig"] = request.StyleConfig
	}

	if !dara.IsNil(request.TargetFacePicture) {
		query["TargetFacePicture"] = request.TargetFacePicture
	}

	if !dara.IsNil(request.TargetFacePictureUrl) {
		query["TargetFacePictureUrl"] = request.TargetFacePictureUrl
	}

	if !dara.IsNil(request.TemplateConfig) {
		query["TemplateConfig"] = request.TemplateConfig
	}

	if !dara.IsNil(request.TemplateRanCount) {
		query["TemplateRanCount"] = request.TemplateRanCount
	}

	if !dara.IsNil(request.TemplateType) {
		query["TemplateType"] = request.TemplateType
	}

	if !dara.IsNil(request.UpdateFaceIfUserExists) {
		query["UpdateFaceIfUserExists"] = request.UpdateFaceIfUserExists
	}

	if !dara.IsNil(request.UseNFC) {
		query["UseNFC"] = request.UseNFC
	}

	if !dara.IsNil(request.VerifyModel) {
		query["VerifyModel"] = request.VerifyModel
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.FacePictureBase64) {
		body["FacePictureBase64"] = request.FacePictureBase64
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("Initialize"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &InitializeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Initializes the authentication process.
//
// @param request - InitializeRequest
//
// @return InitializeResponse
func (client *Client) Initialize(request *InitializeRequest) (_result *InitializeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &InitializeResponse{}
	_body, _err := client.InitializeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an authentication session for SDK integration. This operation must be used in conjunction with a client SDK and cannot complete identity verification if called independently. Supported product solutions include eKYC_PRO, eKYC, eKYC_NDI, FACE_IDU, FACE_VERIFY, FACE_LIVENESS_PRO, and ID_OCR_PRO. Before the client initiates authentication, your server calls this operation to create an authentication session and returns a TransactionId. You must deliver this TransactionId to the client to invoke the SDK and complete the authentication. This operation only creates the session and does not perform verification.
//
// @param tmpReq - InitializeV2Request
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return InitializeV2Response
func (client *Client) InitializeV2WithOptions(tmpReq *InitializeV2Request, runtime *dara.RuntimeOptions) (_result *InitializeV2Response, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &InitializeV2ShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.DocPageConfig) {
		request.DocPageConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.DocPageConfig, dara.String("DocPageConfig"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppQualityCheck) {
		query["AppQualityCheck"] = request.AppQualityCheck
	}

	if !dara.IsNil(request.Authorize) {
		query["Authorize"] = request.Authorize
	}

	if !dara.IsNil(request.AutoDocPageConfig) {
		query["AutoDocPageConfig"] = request.AutoDocPageConfig
	}

	if !dara.IsNil(request.AutoRegistration) {
		query["AutoRegistration"] = request.AutoRegistration
	}

	if !dara.IsNil(request.CallbackToken) {
		query["CallbackToken"] = request.CallbackToken
	}

	if !dara.IsNil(request.CallbackUrl) {
		query["CallbackUrl"] = request.CallbackUrl
	}

	if !dara.IsNil(request.ChameleonFrameEnable) {
		query["ChameleonFrameEnable"] = request.ChameleonFrameEnable
	}

	if !dara.IsNil(request.Crop) {
		query["Crop"] = request.Crop
	}

	if !dara.IsNil(request.DateOfBirth) {
		query["DateOfBirth"] = request.DateOfBirth
	}

	if !dara.IsNil(request.DateOfExpiry) {
		query["DateOfExpiry"] = request.DateOfExpiry
	}

	if !dara.IsNil(request.DocName) {
		query["DocName"] = request.DocName
	}

	if !dara.IsNil(request.DocNo) {
		query["DocNo"] = request.DocNo
	}

	if !dara.IsNil(request.DocPageConfigShrink) {
		query["DocPageConfig"] = request.DocPageConfigShrink
	}

	if !dara.IsNil(request.DocScanMode) {
		query["DocScanMode"] = request.DocScanMode
	}

	if !dara.IsNil(request.DocType) {
		query["DocType"] = request.DocType
	}

	if !dara.IsNil(request.DocVideo) {
		query["DocVideo"] = request.DocVideo
	}

	if !dara.IsNil(request.DocumentNumber) {
		query["DocumentNumber"] = request.DocumentNumber
	}

	if !dara.IsNil(request.EditOcrResult) {
		query["EditOcrResult"] = request.EditOcrResult
	}

	if !dara.IsNil(request.Email) {
		query["Email"] = request.Email
	}

	if !dara.IsNil(request.ExperienceCode) {
		query["ExperienceCode"] = request.ExperienceCode
	}

	if !dara.IsNil(request.FaceAttributeCheck) {
		query["FaceAttributeCheck"] = request.FaceAttributeCheck
	}

	if !dara.IsNil(request.FaceGroupCodes) {
		query["FaceGroupCodes"] = request.FaceGroupCodes
	}

	if !dara.IsNil(request.FacePictureFile) {
		query["FacePictureFile"] = request.FacePictureFile
	}

	if !dara.IsNil(request.FacePictureUrl) {
		query["FacePictureUrl"] = request.FacePictureUrl
	}

	if !dara.IsNil(request.FaceRegisterGroupCode) {
		query["FaceRegisterGroupCode"] = request.FaceRegisterGroupCode
	}

	if !dara.IsNil(request.FaceVerifyThreshold) {
		query["FaceVerifyThreshold"] = request.FaceVerifyThreshold
	}

	if !dara.IsNil(request.IdFaceQuality) {
		query["IdFaceQuality"] = request.IdFaceQuality
	}

	if !dara.IsNil(request.IdSpoof) {
		query["IdSpoof"] = request.IdSpoof
	}

	if !dara.IsNil(request.IdThreshold) {
		query["IdThreshold"] = request.IdThreshold
	}

	if !dara.IsNil(request.IsForceFaceCentered) {
		query["IsForceFaceCentered"] = request.IsForceFaceCentered
	}

	if !dara.IsNil(request.LanguageConfig) {
		query["LanguageConfig"] = request.LanguageConfig
	}

	if !dara.IsNil(request.MRTDInput) {
		query["MRTDInput"] = request.MRTDInput
	}

	if !dara.IsNil(request.MerchantBizId) {
		query["MerchantBizId"] = request.MerchantBizId
	}

	if !dara.IsNil(request.MerchantUserId) {
		query["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.MetaInfo) {
		query["MetaInfo"] = request.MetaInfo
	}

	if !dara.IsNil(request.Mobile) {
		query["Mobile"] = request.Mobile
	}

	if !dara.IsNil(request.Model) {
		query["Model"] = request.Model
	}

	if !dara.IsNil(request.NeedMultiFaceCheck) {
		query["NeedMultiFaceCheck"] = request.NeedMultiFaceCheck
	}

	if !dara.IsNil(request.Ocr) {
		query["Ocr"] = request.Ocr
	}

	if !dara.IsNil(request.OcrValueStandard) {
		query["OcrValueStandard"] = request.OcrValueStandard
	}

	if !dara.IsNil(request.Pages) {
		query["Pages"] = request.Pages
	}

	if !dara.IsNil(request.ProcedurePriority) {
		query["ProcedurePriority"] = request.ProcedurePriority
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.ProductFlow) {
		query["ProductFlow"] = request.ProductFlow
	}

	if !dara.IsNil(request.ReturnFaces) {
		query["ReturnFaces"] = request.ReturnFaces
	}

	if !dara.IsNil(request.ReturnUrl) {
		query["ReturnUrl"] = request.ReturnUrl
	}

	if !dara.IsNil(request.SaveFacePicture) {
		query["SaveFacePicture"] = request.SaveFacePicture
	}

	if !dara.IsNil(request.SceneCode) {
		query["SceneCode"] = request.SceneCode
	}

	if !dara.IsNil(request.SceneId) {
		query["SceneId"] = request.SceneId
	}

	if !dara.IsNil(request.SecurityLevel) {
		query["SecurityLevel"] = request.SecurityLevel
	}

	if !dara.IsNil(request.ShowAlbumIcon) {
		query["ShowAlbumIcon"] = request.ShowAlbumIcon
	}

	if !dara.IsNil(request.ShowGuidePage) {
		query["ShowGuidePage"] = request.ShowGuidePage
	}

	if !dara.IsNil(request.ShowOcrResult) {
		query["ShowOcrResult"] = request.ShowOcrResult
	}

	if !dara.IsNil(request.StyleConfig) {
		query["StyleConfig"] = request.StyleConfig
	}

	if !dara.IsNil(request.TargetFacePictureFile) {
		query["TargetFacePictureFile"] = request.TargetFacePictureFile
	}

	if !dara.IsNil(request.TargetFacePictureUrl) {
		query["TargetFacePictureUrl"] = request.TargetFacePictureUrl
	}

	if !dara.IsNil(request.TemplateConfig) {
		query["TemplateConfig"] = request.TemplateConfig
	}

	if !dara.IsNil(request.TemplateRanCount) {
		query["TemplateRanCount"] = request.TemplateRanCount
	}

	if !dara.IsNil(request.TemplateType) {
		query["TemplateType"] = request.TemplateType
	}

	if !dara.IsNil(request.UpdateFaceIfUserExists) {
		query["UpdateFaceIfUserExists"] = request.UpdateFaceIfUserExists
	}

	if !dara.IsNil(request.UseNFC) {
		query["UseNFC"] = request.UseNFC
	}

	if !dara.IsNil(request.VerifyModel) {
		query["VerifyModel"] = request.VerifyModel
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.FacePictureBase64) {
		body["FacePictureBase64"] = request.FacePictureBase64
	}

	if !dara.IsNil(request.TargetFacePicture) {
		body["TargetFacePicture"] = request.TargetFacePicture
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("InitializeV2"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &InitializeV2Response{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an authentication session for SDK integration. This operation must be used in conjunction with a client SDK and cannot complete identity verification if called independently. Supported product solutions include eKYC_PRO, eKYC, eKYC_NDI, FACE_IDU, FACE_VERIFY, FACE_LIVENESS_PRO, and ID_OCR_PRO. Before the client initiates authentication, your server calls this operation to create an authentication session and returns a TransactionId. You must deliver this TransactionId to the client to invoke the SDK and complete the authentication. This operation only creates the session and does not perform verification.
//
// @param request - InitializeV2Request
//
// @return InitializeV2Response
func (client *Client) InitializeV2(request *InitializeV2Request) (_result *InitializeV2Response, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &InitializeV2Response{}
	_body, _err := client.InitializeV2WithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

func (client *Client) InitializeV2Advance(request *InitializeV2AdvanceRequest, runtime *dara.RuntimeOptions) (_result *InitializeV2Response, _err error) {
	// Step 0: init client
	if dara.IsNil(client.Credential) {
		_err = &openapi.ClientError{
			Code:    dara.String("InvalidCredentials"),
			Message: dara.String("Please set up the credentials correctly. If you are setting them through environment variables, please ensure that ALIBABA_CLOUD_ACCESS_KEY_ID and ALIBABA_CLOUD_ACCESS_KEY_SECRET are set correctly. See https://help.aliyun.com/zh/sdk/developer-reference/configure-the-alibaba-cloud-accesskey-environment-variable-on-linux-macos-and-windows-systems for more details."),
		}
		return _result, _err
	}

	credentialModel, _err := client.Credential.GetCredential()
	if _err != nil {
		return _result, _err
	}

	accessKeyId := dara.StringValue(credentialModel.AccessKeyId)
	accessKeySecret := dara.StringValue(credentialModel.AccessKeySecret)
	securityToken := dara.StringValue(credentialModel.SecurityToken)
	credentialType := dara.StringValue(credentialModel.Type)
	openPlatformEndpoint := dara.StringValue(client.OpenPlatformEndpoint)
	if dara.IsNil(dara.String(openPlatformEndpoint)) || openPlatformEndpoint == "" {
		openPlatformEndpoint = "openplatform.aliyuncs.com"
	}

	if dara.IsNil(dara.String(credentialType)) {
		credentialType = "access_key"
	}

	authConfig := &openapiutil.Config{
		AccessKeyId:     dara.String(accessKeyId),
		AccessKeySecret: dara.String(accessKeySecret),
		SecurityToken:   dara.String(securityToken),
		Type:            dara.String(credentialType),
		Endpoint:        dara.String(openPlatformEndpoint),
		Protocol:        client.Protocol,
		RegionId:        client.RegionId,
	}
	authClient, _err := openapi.NewClient(authConfig)
	if _err != nil {
		return _result, _err
	}

	authRequest := map[string]*string{
		"Product":  dara.String("Cloudauth-intl"),
		"RegionId": client.RegionId,
	}
	authReq := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(authRequest),
	}
	authParams := &openapiutil.Params{
		Action:      dara.String("AuthorizeFileUpload"),
		Version:     dara.String("2019-12-19"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	authResponse := map[string]interface{}{}
	fileObj := &dara.FileField{}
	ossHeader := map[string]interface{}{}
	tmpBody := map[string]interface{}{}
	useAccelerate := false
	authResponseBody := make(map[string]*string)
	initializeV2Req := &InitializeV2Request{}
	openapiutil.Convert(request, initializeV2Req)
	if !dara.IsNil(request.FacePictureFileObject) {
		authResponse, _err = authClient.CallApi(authParams, authReq, runtime)
		if _err != nil {
			return _result, _err
		}

		tmpBody = dara.ToMap(authResponse["body"])
		useAccelerate = dara.ForceBoolean(tmpBody["UseAccelerate"])
		authResponseBody = openapiutil.StringifyMapValue(tmpBody)
		fileObj = &dara.FileField{
			Filename:    authResponseBody["ObjectKey"],
			Content:     request.FacePictureFileObject,
			ContentType: dara.String(""),
		}
		ossHeader = map[string]interface{}{
			"host":                  dara.StringValue(authResponseBody["Endpoint"]),
			"OSSAccessKeyId":        dara.StringValue(authResponseBody["AccessKeyId"]),
			"policy":                dara.StringValue(authResponseBody["EncodedPolicy"]),
			"Signature":             dara.StringValue(authResponseBody["Signature"]),
			"key":                   dara.StringValue(authResponseBody["ObjectKey"]),
			"file":                  fileObj,
			"success_action_status": "201",
		}
		_, _err = client._uploadOSSObject(authResponseBody["Bucket"], ossHeader, dara.Bool(useAccelerate), runtime)
		if _err != nil {
			return _result, _err
		}
		initializeV2Req.FacePictureFile = dara.String("http://" + dara.StringValue(authResponseBody["Bucket"]) + "." + dara.StringValue(authResponseBody["Endpoint"]) + "/" + dara.StringValue(authResponseBody["ObjectKey"]))
	}

	if !dara.IsNil(request.TargetFacePictureFileObject) {
		authResponse, _err = authClient.CallApi(authParams, authReq, runtime)
		if _err != nil {
			return _result, _err
		}

		tmpBody = dara.ToMap(authResponse["body"])
		useAccelerate = dara.ForceBoolean(tmpBody["UseAccelerate"])
		authResponseBody = openapiutil.StringifyMapValue(tmpBody)
		fileObj = &dara.FileField{
			Filename:    authResponseBody["ObjectKey"],
			Content:     request.TargetFacePictureFileObject,
			ContentType: dara.String(""),
		}
		ossHeader = map[string]interface{}{
			"host":                  dara.StringValue(authResponseBody["Endpoint"]),
			"OSSAccessKeyId":        dara.StringValue(authResponseBody["AccessKeyId"]),
			"policy":                dara.StringValue(authResponseBody["EncodedPolicy"]),
			"Signature":             dara.StringValue(authResponseBody["Signature"]),
			"key":                   dara.StringValue(authResponseBody["ObjectKey"]),
			"file":                  fileObj,
			"success_action_status": "201",
		}
		_, _err = client._uploadOSSObject(authResponseBody["Bucket"], ossHeader, dara.Bool(useAccelerate), runtime)
		if _err != nil {
			return _result, _err
		}
		initializeV2Req.TargetFacePictureFile = dara.String("http://" + dara.StringValue(authResponseBody["Bucket"]) + "." + dara.StringValue(authResponseBody["Endpoint"]) + "/" + dara.StringValue(authResponseBody["ObjectKey"]))
	}

	initializeV2Resp, _err := client.InitializeV2WithOptions(initializeV2Req, runtime)
	if _err != nil {
		return _result, _err
	}

	_result = initializeV2Resp
	return _result, _err
}

// Summary:
//
// Maintains client connections.
//
// Description:
//
// Maintains client connections.
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return KeepaliveIntlResponse
func (client *Client) KeepaliveIntlWithOptions(runtime *dara.RuntimeOptions) (_result *KeepaliveIntlResponse, _err error) {
	req := &openapiutil.OpenApiRequest{}
	params := &openapiutil.Params{
		Action:      dara.String("KeepaliveIntl"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &KeepaliveIntlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Maintains client connections.
//
// Description:
//
// Maintains client connections.
//
// @return KeepaliveIntlResponse
func (client *Client) KeepaliveIntl() (_result *KeepaliveIntlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &KeepaliveIntlResponse{}
	_body, _err := client.KeepaliveIntlWithOptions(runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Verifies the mobile phone number and name.
//
// Description:
//
// Verifies the authenticity and consistency of a mobile phone number and name against authoritative data sources. Before using this API operation, make sure that you fully understand the billing method and pricing of the mobile phone number and name verification service.
//
// @param request - Mobile2MetaVerifyIntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return Mobile2MetaVerifyIntlResponse
func (client *Client) Mobile2MetaVerifyIntlWithOptions(request *Mobile2MetaVerifyIntlRequest, runtime *dara.RuntimeOptions) (_result *Mobile2MetaVerifyIntlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Mobile) {
		body["Mobile"] = request.Mobile
	}

	if !dara.IsNil(request.ParamType) {
		body["ParamType"] = request.ParamType
	}

	if !dara.IsNil(request.ProductCode) {
		body["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.UserName) {
		body["UserName"] = request.UserName
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("Mobile2MetaVerifyIntl"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &Mobile2MetaVerifyIntlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Verifies the mobile phone number and name.
//
// Description:
//
// Verifies the authenticity and consistency of a mobile phone number and name against authoritative data sources. Before using this API operation, make sure that you fully understand the billing method and pricing of the mobile phone number and name verification service.
//
// @param request - Mobile2MetaVerifyIntlRequest
//
// @return Mobile2MetaVerifyIntlResponse
func (client *Client) Mobile2MetaVerifyIntl(request *Mobile2MetaVerifyIntlRequest) (_result *Mobile2MetaVerifyIntlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &Mobile2MetaVerifyIntlResponse{}
	_body, _err := client.Mobile2MetaVerifyIntlWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Verifies the authenticity and consistency of a mobile phone number, name, and ID card number through authoritative data sources, and returns the cause of inconsistency if they do not match.
//
// @param request - Mobile3MetaVerifyIntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return Mobile3MetaVerifyIntlResponse
func (client *Client) Mobile3MetaVerifyIntlWithOptions(request *Mobile3MetaVerifyIntlRequest, runtime *dara.RuntimeOptions) (_result *Mobile3MetaVerifyIntlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.IdentifyNum) {
		query["IdentifyNum"] = request.IdentifyNum
	}

	if !dara.IsNil(request.Mobile) {
		query["Mobile"] = request.Mobile
	}

	if !dara.IsNil(request.ParamType) {
		query["ParamType"] = request.ParamType
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.UserName) {
		query["UserName"] = request.UserName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("Mobile3MetaVerifyIntl"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &Mobile3MetaVerifyIntlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Verifies the authenticity and consistency of a mobile phone number, name, and ID card number through authoritative data sources, and returns the cause of inconsistency if they do not match.
//
// @param request - Mobile3MetaVerifyIntlRequest
//
// @return Mobile3MetaVerifyIntlResponse
func (client *Client) Mobile3MetaVerifyIntl(request *Mobile3MetaVerifyIntlRequest) (_result *Mobile3MetaVerifyIntlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &Mobile3MetaVerifyIntlResponse{}
	_body, _err := client.Mobile3MetaVerifyIntlWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates a face library.
//
// @param request - ModifyFaceGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyFaceGroupResponse
func (client *Client) ModifyFaceGroupWithOptions(request *ModifyFaceGroupRequest, runtime *dara.RuntimeOptions) (_result *ModifyFaceGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["Description"] = request.Description
	}

	if !dara.IsNil(request.Id) {
		body["Id"] = request.Id
	}

	if !dara.IsNil(request.Name) {
		body["Name"] = request.Name
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyFaceGroup"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyFaceGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a face library.
//
// @param request - ModifyFaceGroupRequest
//
// @return ModifyFaceGroupResponse
func (client *Client) ModifyFaceGroup(request *ModifyFaceGroupRequest) (_result *ModifyFaceGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyFaceGroupResponse{}
	_body, _err := client.ModifyFaceGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies a face record.
//
// @param request - ModifyFaceRecordRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyFaceRecordResponse
func (client *Client) ModifyFaceRecordWithOptions(request *ModifyFaceRecordRequest, runtime *dara.RuntimeOptions) (_result *ModifyFaceRecordResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.FaceGroupCode) {
		body["FaceGroupCode"] = request.FaceGroupCode
	}

	if !dara.IsNil(request.ImgOssInfos) {
		body["ImgOssInfos"] = request.ImgOssInfos
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyFaceRecord"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyFaceRecordResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies a face record.
//
// @param request - ModifyFaceRecordRequest
//
// @return ModifyFaceRecordResponse
func (client *Client) ModifyFaceRecord(request *ModifyFaceRecordRequest) (_result *ModifyFaceRecordResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyFaceRecordResponse{}
	_body, _err := client.ModifyFaceRecordWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries face libraries.
//
// @param request - QueryFaceGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryFaceGroupResponse
func (client *Client) QueryFaceGroupWithOptions(request *QueryFaceGroupRequest, runtime *dara.RuntimeOptions) (_result *QueryFaceGroupResponse, _err error) {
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

	if !dara.IsNil(request.GroupCode) {
		query["GroupCode"] = request.GroupCode
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryFaceGroup"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryFaceGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries face libraries.
//
// @param request - QueryFaceGroupRequest
//
// @return QueryFaceGroupResponse
func (client *Client) QueryFaceGroup(request *QueryFaceGroupRequest) (_result *QueryFaceGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryFaceGroupResponse{}
	_body, _err := client.QueryFaceGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries face records.
//
// @param request - QueryFaceRecordRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryFaceRecordResponse
func (client *Client) QueryFaceRecordWithOptions(request *QueryFaceRecordRequest, runtime *dara.RuntimeOptions) (_result *QueryFaceRecordResponse, _err error) {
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

	if !dara.IsNil(request.FaceGroupCode) {
		query["FaceGroupCode"] = request.FaceGroupCode
	}

	if !dara.IsNil(request.FaceId) {
		query["FaceId"] = request.FaceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.MerchantUserId) {
		query["MerchantUserId"] = request.MerchantUserId
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RegistrationType) {
		query["RegistrationType"] = request.RegistrationType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryFaceRecord"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryFaceRecordResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries face records.
//
// @param request - QueryFaceRecordRequest
//
// @return QueryFaceRecordResponse
func (client *Client) QueryFaceRecord(request *QueryFaceRecordRequest) (_result *QueryFaceRecordResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryFaceRecordResponse{}
	_body, _err := client.QueryFaceRecordWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a temporary token.
//
// @param request - TempAccessTokenIntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return TempAccessTokenIntlResponse
func (client *Client) TempAccessTokenIntlWithOptions(request *TempAccessTokenIntlRequest, runtime *dara.RuntimeOptions) (_result *TempAccessTokenIntlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Type) {
		body["Type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("TempAccessTokenIntl"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &TempAccessTokenIntlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a temporary token.
//
// @param request - TempAccessTokenIntlRequest
//
// @return TempAccessTokenIntlResponse
func (client *Client) TempAccessTokenIntl(request *TempAccessTokenIntlRequest) (_result *TempAccessTokenIntlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &TempAccessTokenIntlResponse{}
	_body, _err := client.TempAccessTokenIntlWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the temporary URL of a file.
//
// @param request - TempOssUrlIntlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return TempOssUrlIntlResponse
func (client *Client) TempOssUrlIntlWithOptions(request *TempOssUrlIntlRequest, runtime *dara.RuntimeOptions) (_result *TempOssUrlIntlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ObjectName) {
		body["ObjectName"] = request.ObjectName
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("TempOssUrlIntl"),
		Version:     dara.String("2022-08-09"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &TempOssUrlIntlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the temporary URL of a file.
//
// @param request - TempOssUrlIntlRequest
//
// @return TempOssUrlIntlResponse
func (client *Client) TempOssUrlIntl(request *TempOssUrlIntlRequest) (_result *TempOssUrlIntlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &TempOssUrlIntlResponse{}
	_body, _err := client.TempOssUrlIntlWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

func (client *Client) _uploadOSSObject(bucketName *string, form map[string]interface{}, useAccelerate *bool, runtime *dara.RuntimeOptions) (_result map[string]interface{}, _err error) {
	ossPrivateUrl := dara.StringValue(client.GetOSSPrivateUrl(runtime))
	if !dara.IsNil(dara.String(ossPrivateUrl)) && ossPrivateUrl != "" {
		_result = make(map[string]interface{})
		_body, _err := client.PostOSSObjectWithURL(dara.String(ossPrivateUrl), bucketName, form, runtime)
		if _err != nil {
			return _result, _err
		}
		_result = _body
		return _result, _err
	}

	form["host"] = openapiutil.GetEndpoint(dara.String(dara.ToString(form["host"])), useAccelerate, client.EndpointType)
	_result = make(map[string]interface{})
	_body, _err := client._postOSSObject(bucketName, form, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

func _postOSSObject_opResponse(response_ *dara.Response) (_result map[string]interface{}, _err error) {
	var respMap map[string]interface{}
	bodyStr, _err := dara.ReadAsString(response_.Body)
	if _err != nil {
		return _result, _err
	}

	if (dara.IntValue(response_.StatusCode) >= 400) && (dara.IntValue(response_.StatusCode) < 600) {
		respMap = dara.ParseXml(bodyStr, nil)
		err := dara.ToMap(respMap["Error"])
		_err = &openapi.ClientError{
			Code:    dara.String(dara.ToString(err["Code"])),
			Message: dara.String(dara.ToString(err["Message"])),
			Data: map[string]interface{}{
				"httpCode":  dara.IntValue(response_.StatusCode),
				"requestId": dara.ToString(err["RequestId"]),
				"hostId":    dara.ToString(err["HostId"]),
			},
		}
		return _result, _err
	}

	respMap = dara.ParseXml(bodyStr, nil)
	_result = make(map[string]interface{})
	_err = dara.Convert(dara.ToMap(respMap), &_result)

	return _result, _err
}
