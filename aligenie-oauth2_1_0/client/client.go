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
	client.ProductId = dara.String("AliGenie")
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
	client.Endpoint, _err = client.GetEndpoint(dara.String("aligenie"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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
// # Create a playlist
//
// @param tmpReq - CreatePlayingListRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreatePlayingListResponse
func (client *Client) CreatePlayingListWithOptions(tmpReq *CreatePlayingListRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreatePlayingListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreatePlayingListShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.DeviceInfo) {
		request.DeviceInfoShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.DeviceInfo, dara.String("DeviceInfo"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.OpenCreatePlayingListRequest) {
		request.OpenCreatePlayingListRequestShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.OpenCreatePlayingListRequest, dara.String("OpenCreatePlayingListRequest"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.DeviceInfoShrink) {
		query["DeviceInfo"] = request.DeviceInfoShrink
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.OpenCreatePlayingListRequestShrink) {
		body["OpenCreatePlayingListRequest"] = request.OpenCreatePlayingListRequestShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreatePlayingList"),
		Version:     dara.String("oauth2_1.0"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v1.0/oauth2/content/playing/create"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreatePlayingListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// # Create a playlist
//
// @param request - CreatePlayingListRequest
//
// @return CreatePlayingListResponse
func (client *Client) CreatePlayingList(request *CreatePlayingListRequest) (_result *CreatePlayingListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreatePlayingListResponse{}
	_body, _err := client.CreatePlayingListWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// # Execute scenario
//
// @param request - ExecuteSceneRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ExecuteSceneResponse
func (client *Client) ExecuteSceneWithOptions(request *ExecuteSceneRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ExecuteSceneResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.SceneId) {
		body["SceneId"] = request.SceneId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ExecuteScene"),
		Version:     dara.String("oauth2_1.0"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v1.0/oauth2/iot/scene/execute"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ExecuteSceneResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// # Execute scenario
//
// @param request - ExecuteSceneRequest
//
// @return ExecuteSceneResponse
func (client *Client) ExecuteScene(request *ExecuteSceneRequest) (_result *ExecuteSceneResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ExecuteSceneResponse{}
	_body, _err := client.ExecuteSceneWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Execute a scenario configured by the User in the Whole House App that includes third-party devices.
//
// @param request - ExecuteSmartHomeSceneRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ExecuteSmartHomeSceneResponse
func (client *Client) ExecuteSmartHomeSceneWithOptions(request *ExecuteSmartHomeSceneRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ExecuteSmartHomeSceneResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.FamilyId) {
		body["FamilyId"] = request.FamilyId
	}

	if !dara.IsNil(request.SceneId) {
		body["SceneId"] = request.SceneId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ExecuteSmartHomeScene"),
		Version:     dara.String("oauth2_1.0"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v1.0/oauth2/iot/smart_home/scene/execute"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ExecuteSmartHomeSceneResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Execute a scenario configured by the User in the Whole House App that includes third-party devices.
//
// @param request - ExecuteSmartHomeSceneRequest
//
// @return ExecuteSmartHomeSceneResponse
func (client *Client) ExecuteSmartHomeScene(request *ExecuteSmartHomeSceneRequest) (_result *ExecuteSmartHomeSceneResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ExecuteSmartHomeSceneResponse{}
	_body, _err := client.ExecuteSmartHomeSceneWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// # Retrieve the scenario list
//
// @param request - GetSceneListRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSceneListResponse
func (client *Client) GetSceneListWithOptions(request *GetSceneListRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetSceneListResponse, _err error) {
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
		Action:      dara.String("GetSceneList"),
		Version:     dara.String("oauth2_1.0"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v1.0/oauth2/iot/scene/list"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSceneListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// # Retrieve the scenario list
//
// @param request - GetSceneListRequest
//
// @return GetSceneListResponse
func (client *Client) GetSceneList(request *GetSceneListRequest) (_result *GetSceneListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetSceneListResponse{}
	_body, _err := client.GetSceneListWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Obtain the User-configured scenario control List in the Whole House App that includes third-party devices.
//
// @param request - GetSmartHomeSceneListRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSmartHomeSceneListResponse
func (client *Client) GetSmartHomeSceneListWithOptions(request *GetSmartHomeSceneListRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetSmartHomeSceneListResponse, _err error) {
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
		Action:      dara.String("GetSmartHomeSceneList"),
		Version:     dara.String("oauth2_1.0"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v1.0/oauth2/iot/smart_home/scene/list"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSmartHomeSceneListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Obtain the User-configured scenario control List in the Whole House App that includes third-party devices.
//
// @param request - GetSmartHomeSceneListRequest
//
// @return GetSmartHomeSceneListResponse
func (client *Client) GetSmartHomeSceneList(request *GetSmartHomeSceneListRequest) (_result *GetSmartHomeSceneListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetSmartHomeSceneListResponse{}
	_body, _err := client.GetSmartHomeSceneListWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// # Obtain basic user information
//
// @param request - GetUserBasicInfoRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetUserBasicInfoResponse
func (client *Client) GetUserBasicInfoWithOptions(request *GetUserBasicInfoRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetUserBasicInfoResponse, _err error) {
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
		Action:      dara.String("GetUserBasicInfo"),
		Version:     dara.String("oauth2_1.0"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v1.0/oauth2/users/basic"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetUserBasicInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// # Obtain basic user information
//
// @param request - GetUserBasicInfoRequest
//
// @return GetUserBasicInfoResponse
func (client *Client) GetUserBasicInfo(request *GetUserBasicInfoRequest) (_result *GetUserBasicInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetUserBasicInfoResponse{}
	_body, _err := client.GetUserBasicInfoWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// # Retrieve the phone number attached to a Tmall Genie user
//
// @param request - GetUserPhoneRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetUserPhoneResponse
func (client *Client) GetUserPhoneWithOptions(request *GetUserPhoneRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetUserPhoneResponse, _err error) {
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
		Action:      dara.String("GetUserPhone"),
		Version:     dara.String("oauth2_1.0"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v1.0/oauth2/user/profile/phone"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetUserPhoneResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// # Retrieve the phone number attached to a Tmall Genie user
//
// @param request - GetUserPhoneRequest
//
// @return GetUserPhoneResponse
func (client *Client) GetUserPhone(request *GetUserPhoneRequest) (_result *GetUserPhoneResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetUserPhoneResponse{}
	_body, _err := client.GetUserPhoneWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// # OAuth 2.0 token revocation endpoint
//
// @param request - OAuth2RevocationEndpointRequest
//
// @param headers - OAuth2RevocationEndpointHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return OAuth2RevocationEndpointResponse
func (client *Client) OAuth2RevocationEndpointWithOptions(request *OAuth2RevocationEndpointRequest, headers *OAuth2RevocationEndpointHeaders, runtime *dara.RuntimeOptions) (_result *OAuth2RevocationEndpointResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Token) {
		body["Token"] = request.Token
	}

	if !dara.IsNil(request.TokenTypeHint) {
		body["TokenTypeHint"] = request.TokenTypeHint
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.XAcsAligenieAccessToken) {
		realHeaders["x-acs-aligenie-access-token"] = dara.String(dara.ToString(dara.StringValue(headers.XAcsAligenieAccessToken)))
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("OAuth2RevocationEndpoint"),
		Version:     dara.String("oauth2_1.0"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v1.0/oauth2/revoke"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &OAuth2RevocationEndpointResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// # OAuth 2.0 token revocation endpoint
//
// @param request - OAuth2RevocationEndpointRequest
//
// @return OAuth2RevocationEndpointResponse
func (client *Client) OAuth2RevocationEndpoint(request *OAuth2RevocationEndpointRequest) (_result *OAuth2RevocationEndpointResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &OAuth2RevocationEndpointHeaders{}
	_result = &OAuth2RevocationEndpointResponse{}
	_body, _err := client.OAuth2RevocationEndpointWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// The OAuth2 token endpoint currently supports the following two operations:
//
// 1. Obtain an access_token by using an authorization code.
//
// 2. Refresh an access_token by using a refresh token.
//
// @param request - OAuth2TokenEndpointRequest
//
// @param headers - OAuth2TokenEndpointHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return OAuth2TokenEndpointResponse
func (client *Client) OAuth2TokenEndpointWithOptions(request *OAuth2TokenEndpointRequest, headers *OAuth2TokenEndpointHeaders, runtime *dara.RuntimeOptions) (_result *OAuth2TokenEndpointResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Code) {
		body["Code"] = request.Code
	}

	if !dara.IsNil(request.GrantType) {
		body["GrantType"] = request.GrantType
	}

	if !dara.IsNil(request.RedirectUri) {
		body["RedirectUri"] = request.RedirectUri
	}

	if !dara.IsNil(request.RefreshToken) {
		body["RefreshToken"] = request.RefreshToken
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.XAcsAligenieAccessToken) {
		realHeaders["x-acs-aligenie-access-token"] = dara.String(dara.ToString(dara.StringValue(headers.XAcsAligenieAccessToken)))
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("OAuth2TokenEndpoint"),
		Version:     dara.String("oauth2_1.0"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v1.0/oauth2/token"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &OAuth2TokenEndpointResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// The OAuth2 token endpoint currently supports the following two operations:
//
// 1. Obtain an access_token by using an authorization code.
//
// 2. Refresh an access_token by using a refresh token.
//
// @param request - OAuth2TokenEndpointRequest
//
// @return OAuth2TokenEndpointResponse
func (client *Client) OAuth2TokenEndpoint(request *OAuth2TokenEndpointRequest) (_result *OAuth2TokenEndpointResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &OAuth2TokenEndpointHeaders{}
	_result = &OAuth2TokenEndpointResponse{}
	_body, _err := client.OAuth2TokenEndpointWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// # Push device notifications
//
// @param tmpReq - PushDeviceNotificationRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return PushDeviceNotificationResponse
func (client *Client) PushDeviceNotificationWithOptions(tmpReq *PushDeviceNotificationRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *PushDeviceNotificationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &PushDeviceNotificationShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.TenantInfo) {
		request.TenantInfoShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TenantInfo, dara.String("TenantInfo"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Body) {
		request.BodyShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Body, dara.String("body"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.TenantInfoShrink) {
		body["TenantInfo"] = request.TenantInfoShrink
	}

	if !dara.IsNil(request.BodyShrink) {
		body["body"] = request.BodyShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("PushDeviceNotification"),
		Version:     dara.String("oauth2_1.0"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v1.0/oauth2/device/notification/push"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &PushDeviceNotificationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// # Push device notifications
//
// @param request - PushDeviceNotificationRequest
//
// @return PushDeviceNotificationResponse
func (client *Client) PushDeviceNotification(request *PushDeviceNotificationRequest) (_result *PushDeviceNotificationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &PushDeviceNotificationResponse{}
	_body, _err := client.PushDeviceNotificationWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Provides third-party clients with a query for the list of devices that the user has authorized (the third party must have previously requested authorization for the PK list).
//
// @param request - QueryDeviceListRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryDeviceListResponse
func (client *Client) QueryDeviceListWithOptions(request *QueryDeviceListRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *QueryDeviceListResponse, _err error) {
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
		Action:      dara.String("QueryDeviceList"),
		Version:     dara.String("oauth2_1.0"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v1.0/oauth2/device/list"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryDeviceListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Provides third-party clients with a query for the list of devices that the user has authorized (the third party must have previously requested authorization for the PK list).
//
// @param request - QueryDeviceListRequest
//
// @return QueryDeviceListResponse
func (client *Client) QueryDeviceList(request *QueryDeviceListRequest) (_result *QueryDeviceListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryDeviceListResponse{}
	_body, _err := client.QueryDeviceListWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}
