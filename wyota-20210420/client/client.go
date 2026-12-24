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
	client.ProductId = dara.String("wyota")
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
	client.Endpoint, _err = client.GetEndpoint(dara.String("wyota"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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
// 添加终端
//
// @param request - AddTerminalRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddTerminalResponse
func (client *Client) AddTerminalWithOptions(request *AddTerminalRequest, runtime *dara.RuntimeOptions) (_result *AddTerminalResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Alias) {
		body["Alias"] = request.Alias
	}

	if !dara.IsNil(request.ClientType) {
		body["ClientType"] = request.ClientType
	}

	if !dara.IsNil(request.MainBizType) {
		body["MainBizType"] = request.MainBizType
	}

	if !dara.IsNil(request.SerialNumber) {
		body["SerialNumber"] = request.SerialNumber
	}

	if !dara.IsNil(request.TerminalGroupId) {
		body["TerminalGroupId"] = request.TerminalGroupId
	}

	if !dara.IsNil(request.Uuid) {
		body["Uuid"] = request.Uuid
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddTerminal"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddTerminalResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 添加终端
//
// @param request - AddTerminalRequest
//
// @return AddTerminalResponse
func (client *Client) AddTerminal(request *AddTerminalRequest) (_result *AddTerminalResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddTerminalResponse{}
	_body, _err := client.AddTerminalWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 添加终端
//
// @param request - AddTerminalsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddTerminalsResponse
func (client *Client) AddTerminalsWithOptions(request *AddTerminalsRequest, runtime *dara.RuntimeOptions) (_result *AddTerminalsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	bodyFlat := map[string]interface{}{}
	if !dara.IsNil(request.AddTerminalParams) {
		bodyFlat["AddTerminalParams"] = request.AddTerminalParams
	}

	if !dara.IsNil(request.MainBizType) {
		body["MainBizType"] = request.MainBizType
	}

	body = dara.ToMap(body,
		openapiutil.Query(bodyFlat))
	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddTerminals"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddTerminalsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 添加终端
//
// @param request - AddTerminalsRequest
//
// @return AddTerminalsResponse
func (client *Client) AddTerminals(request *AddTerminalsRequest) (_result *AddTerminalsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddTerminalsResponse{}
	_body, _err := client.AddTerminalsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Upgrades a terminal group automatically and specifies whether to wake up terminals by using the Wuying gateway.
//
// @param request - AutoUpgradeInOneGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AutoUpgradeInOneGroupResponse
func (client *Client) AutoUpgradeInOneGroupWithOptions(request *AutoUpgradeInOneGroupRequest, runtime *dara.RuntimeOptions) (_result *AutoUpgradeInOneGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.MainBizType) {
		body["MainBizType"] = request.MainBizType
	}

	if !dara.IsNil(request.TerminalGroupId) {
		body["TerminalGroupId"] = request.TerminalGroupId
	}

	if !dara.IsNil(request.WakeUpByAgw) {
		body["WakeUpByAgw"] = request.WakeUpByAgw
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AutoUpgradeInOneGroup"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AutoUpgradeInOneGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Upgrades a terminal group automatically and specifies whether to wake up terminals by using the Wuying gateway.
//
// @param request - AutoUpgradeInOneGroupRequest
//
// @return AutoUpgradeInOneGroupResponse
func (client *Client) AutoUpgradeInOneGroup(request *AutoUpgradeInOneGroupRequest) (_result *AutoUpgradeInOneGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AutoUpgradeInOneGroupResponse{}
	_body, _err := client.AutoUpgradeInOneGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Adds the specified resource groups to a virtual circuit in batches.
//
// @param request - BatchAddRgToSdnRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BatchAddRgToSdnResponse
func (client *Client) BatchAddRgToSdnWithOptions(request *BatchAddRgToSdnRequest, runtime *dara.RuntimeOptions) (_result *BatchAddRgToSdnResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.OfficeSiteId) {
		body["OfficeSiteId"] = request.OfficeSiteId
	}

	if !dara.IsNil(request.OfficeSiteRegion) {
		body["OfficeSiteRegion"] = request.OfficeSiteRegion
	}

	if !dara.IsNil(request.ResourceGroupIdJsonList) {
		body["ResourceGroupIdJsonList"] = request.ResourceGroupIdJsonList
	}

	if !dara.IsNil(request.ResourceGroupNameJsonList) {
		body["ResourceGroupNameJsonList"] = request.ResourceGroupNameJsonList
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("BatchAddRgToSdn"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &BatchAddRgToSdnResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds the specified resource groups to a virtual circuit in batches.
//
// @param request - BatchAddRgToSdnRequest
//
// @return BatchAddRgToSdnResponse
func (client *Client) BatchAddRgToSdn(request *BatchAddRgToSdnRequest) (_result *BatchAddRgToSdnResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &BatchAddRgToSdnResponse{}
	_body, _err := client.BatchAddRgToSdnWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Unbinds restricted logon devices in batches.
//
// @param request - BatchUnbindDevicesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BatchUnbindDevicesResponse
func (client *Client) BatchUnbindDevicesWithOptions(request *BatchUnbindDevicesRequest, runtime *dara.RuntimeOptions) (_result *BatchUnbindDevicesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	bodyFlat := map[string]interface{}{}
	if !dara.IsNil(request.BatchUnbindDevicesParams) {
		bodyFlat["BatchUnbindDevicesParams"] = request.BatchUnbindDevicesParams
	}

	body = dara.ToMap(body,
		openapiutil.Query(bodyFlat))
	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("BatchUnbindDevices"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &BatchUnbindDevicesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Unbinds restricted logon devices in batches.
//
// @param request - BatchUnbindDevicesRequest
//
// @return BatchUnbindDevicesResponse
func (client *Client) BatchUnbindDevices(request *BatchUnbindDevicesRequest) (_result *BatchUnbindDevicesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &BatchUnbindDevicesResponse{}
	_body, _err := client.BatchUnbindDevicesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Binds a user for passwordless logon.
//
// @param request - BindAccountLessLoginUserRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BindAccountLessLoginUserResponse
func (client *Client) BindAccountLessLoginUserWithOptions(request *BindAccountLessLoginUserRequest, runtime *dara.RuntimeOptions) (_result *BindAccountLessLoginUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.EndUserId) {
		body["EndUserId"] = request.EndUserId
	}

	if !dara.IsNil(request.SerialNumber) {
		body["SerialNumber"] = request.SerialNumber
	}

	if !dara.IsNil(request.Uuid) {
		body["Uuid"] = request.Uuid
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("BindAccountLessLoginUser"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &BindAccountLessLoginUserResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Binds a user for passwordless logon.
//
// @param request - BindAccountLessLoginUserRequest
//
// @return BindAccountLessLoginUserResponse
func (client *Client) BindAccountLessLoginUser(request *BindAccountLessLoginUserRequest) (_result *BindAccountLessLoginUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &BindAccountLessLoginUserResponse{}
	_body, _err := client.BindAccountLessLoginUserWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 绑定免账号登录用户
//
// @param request - BindPasswordFreeLoginUserRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BindPasswordFreeLoginUserResponse
func (client *Client) BindPasswordFreeLoginUserWithOptions(request *BindPasswordFreeLoginUserRequest, runtime *dara.RuntimeOptions) (_result *BindPasswordFreeLoginUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.EndUserId) {
		body["EndUserId"] = request.EndUserId
	}

	if !dara.IsNil(request.MainBizType) {
		body["MainBizType"] = request.MainBizType
	}

	if !dara.IsNil(request.SerialNumber) {
		body["SerialNumber"] = request.SerialNumber
	}

	if !dara.IsNil(request.Uuid) {
		body["Uuid"] = request.Uuid
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("BindPasswordFreeLoginUser"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &BindPasswordFreeLoginUserResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 绑定免账号登录用户
//
// @param request - BindPasswordFreeLoginUserRequest
//
// @return BindPasswordFreeLoginUserResponse
func (client *Client) BindPasswordFreeLoginUser(request *BindPasswordFreeLoginUserRequest) (_result *BindPasswordFreeLoginUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &BindPasswordFreeLoginUserResponse{}
	_body, _err := client.BindPasswordFreeLoginUserWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Checks the binding status of a CNAME domain name.
//
// @param request - CheckCustomDomainCnameBindRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CheckCustomDomainCnameBindResponse
func (client *Client) CheckCustomDomainCnameBindWithOptions(request *CheckCustomDomainCnameBindRequest, runtime *dara.RuntimeOptions) (_result *CheckCustomDomainCnameBindResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.CustomDomain) {
		body["CustomDomain"] = request.CustomDomain
	}

	if !dara.IsNil(request.MainBizType) {
		body["MainBizType"] = request.MainBizType
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CheckCustomDomainCnameBind"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CheckCustomDomainCnameBindResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Checks the binding status of a CNAME domain name.
//
// @param request - CheckCustomDomainCnameBindRequest
//
// @return CheckCustomDomainCnameBindResponse
func (client *Client) CheckCustomDomainCnameBind(request *CheckCustomDomainCnameBindRequest) (_result *CheckCustomDomainCnameBindResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CheckCustomDomainCnameBindResponse{}
	_body, _err := client.CheckCustomDomainCnameBindWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Checks the effective scope of SDN for a specified workspace.
//
// @param request - CheckSdnInEffectRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CheckSdnInEffectResponse
func (client *Client) CheckSdnInEffectWithOptions(request *CheckSdnInEffectRequest, runtime *dara.RuntimeOptions) (_result *CheckSdnInEffectResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.OfficeSiteId) {
		body["OfficeSiteId"] = request.OfficeSiteId
	}

	if !dara.IsNil(request.OfficeSiteRegion) {
		body["OfficeSiteRegion"] = request.OfficeSiteRegion
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CheckSdnInEffect"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CheckSdnInEffectResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Checks the effective scope of SDN for a specified workspace.
//
// @param request - CheckSdnInEffectRequest
//
// @return CheckSdnInEffectResponse
func (client *Client) CheckSdnInEffect(request *CheckSdnInEffectRequest) (_result *CheckSdnInEffectResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CheckSdnInEffectResponse{}
	_body, _err := client.CheckSdnInEffectWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the custom domain name enablement status for the current tenant.
//
// @param request - CheckTenantCustomDomainRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CheckTenantCustomDomainResponse
func (client *Client) CheckTenantCustomDomainWithOptions(request *CheckTenantCustomDomainRequest, runtime *dara.RuntimeOptions) (_result *CheckTenantCustomDomainResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	req := &openapiutil.OpenApiRequest{}
	params := &openapiutil.Params{
		Action:      dara.String("CheckTenantCustomDomain"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CheckTenantCustomDomainResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the custom domain name enablement status for the current tenant.
//
// @param request - CheckTenantCustomDomainRequest
//
// @return CheckTenantCustomDomainResponse
func (client *Client) CheckTenantCustomDomain(request *CheckTenantCustomDomainRequest) (_result *CheckTenantCustomDomainResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CheckTenantCustomDomainResponse{}
	_body, _err := client.CheckTenantCustomDomainWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Closes a feedback record by issue ID and specifies the reason for closing.
//
// @param request - CloseFeedbackIssueRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CloseFeedbackIssueResponse
func (client *Client) CloseFeedbackIssueWithOptions(request *CloseFeedbackIssueRequest, runtime *dara.RuntimeOptions) (_result *CloseFeedbackIssueResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.CloseReason) {
		body["CloseReason"] = request.CloseReason
	}

	if !dara.IsNil(request.IssueId) {
		body["IssueId"] = request.IssueId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CloseFeedbackIssue"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CloseFeedbackIssueResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Closes a feedback record by issue ID and specifies the reason for closing.
//
// @param request - CloseFeedbackIssueRequest
//
// @return CloseFeedbackIssueResponse
func (client *Client) CloseFeedbackIssue(request *CloseFeedbackIssueRequest) (_result *CloseFeedbackIssueResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CloseFeedbackIssueResponse{}
	_body, _err := client.CloseFeedbackIssueWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates dedicated terminal management invitation codes for one or more users under the current Alibaba Cloud account, generates an eight-digit code for each user, and uniformly specifies the terminal group and validity period.
//
// Description:
//
// ## Usage notes
//
// - Call this operation over HTTPS POST. Sign the request by using an AccessKey pair or STS credentials, and grant the ecd:CreateUserInvitationCode permission. You can only create management codes for users and terminal groups that belong to the Alibaba Cloud account of the caller identity.
//
// - You must specify either EndUserIds or the single-user compatible parameter EndUserId. Batch requests support 1 to 100 users. An independent eight-digit management code is generated for each user. Empty items or duplicate users are not supported.
//
// - Users in a single request share the same TerminalGroupId and ValidityMinutes. Repeated calls can create multiple different management codes for the same user.
//
// - Both the users and the group must already exist and belong to the current account. The group must not be deleted. After parameter and user validation passes, the entire batch is written. The system does not create codes user by user or return partial results.
//
// - A management code is a terminal redemption credential. Provide it to the corresponding user only through trusted channels and avoid logging the complete code in public logs.
//
// - The Data field in the response is always an array, even if only one code is created. Creating a code does not mean that the terminal has completed management. A UUID and binding time are generated only after the device uses the code to complete management.
//
// - Status indicates only the usage status: ACTIVE means unused, and USED means used. To check whether a code has expired, refer to the Expired field returned by the server. The EXPIRED status is not used.
//
// - This operation does not have a ClientToken parameter for business idempotence. Resending a creation request may generate a new management code. If you encounter uncertain results such as timeouts, check whether the code has been created before retrying unconditionally.
//
// @param request - CreateUserInvitationCodeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateUserInvitationCodeResponse
func (client *Client) CreateUserInvitationCodeWithOptions(request *CreateUserInvitationCodeRequest, runtime *dara.RuntimeOptions) (_result *CreateUserInvitationCodeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.AdDomain) {
		body["AdDomain"] = request.AdDomain
	}

	if !dara.IsNil(request.EndUserId) {
		body["EndUserId"] = request.EndUserId
	}

	if !dara.IsNil(request.EndUserIds) {
		body["EndUserIds"] = request.EndUserIds
	}

	if !dara.IsNil(request.TerminalGroupId) {
		body["TerminalGroupId"] = request.TerminalGroupId
	}

	if !dara.IsNil(request.UserType) {
		body["UserType"] = request.UserType
	}

	if !dara.IsNil(request.ValidityMinutes) {
		body["ValidityMinutes"] = request.ValidityMinutes
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateUserInvitationCode"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateUserInvitationCodeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates dedicated terminal management invitation codes for one or more users under the current Alibaba Cloud account, generates an eight-digit code for each user, and uniformly specifies the terminal group and validity period.
//
// Description:
//
// ## Usage notes
//
// - Call this operation over HTTPS POST. Sign the request by using an AccessKey pair or STS credentials, and grant the ecd:CreateUserInvitationCode permission. You can only create management codes for users and terminal groups that belong to the Alibaba Cloud account of the caller identity.
//
// - You must specify either EndUserIds or the single-user compatible parameter EndUserId. Batch requests support 1 to 100 users. An independent eight-digit management code is generated for each user. Empty items or duplicate users are not supported.
//
// - Users in a single request share the same TerminalGroupId and ValidityMinutes. Repeated calls can create multiple different management codes for the same user.
//
// - Both the users and the group must already exist and belong to the current account. The group must not be deleted. After parameter and user validation passes, the entire batch is written. The system does not create codes user by user or return partial results.
//
// - A management code is a terminal redemption credential. Provide it to the corresponding user only through trusted channels and avoid logging the complete code in public logs.
//
// - The Data field in the response is always an array, even if only one code is created. Creating a code does not mean that the terminal has completed management. A UUID and binding time are generated only after the device uses the code to complete management.
//
// - Status indicates only the usage status: ACTIVE means unused, and USED means used. To check whether a code has expired, refer to the Expired field returned by the server. The EXPIRED status is not used.
//
// - This operation does not have a ClientToken parameter for business idempotence. Resending a creation request may generate a new management code. If you encounter uncertain results such as timeouts, check whether the code has been created before retrying unconditionally.
//
// @param request - CreateUserInvitationCodeRequest
//
// @return CreateUserInvitationCodeResponse
func (client *Client) CreateUserInvitationCode(request *CreateUserInvitationCodeRequest) (_result *CreateUserInvitationCodeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateUserInvitationCodeResponse{}
	_body, _err := client.CreateUserInvitationCodeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Removes endpoint devices from management based on their UUIDs.
//
// @param request - DeleteClientsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteClientsResponse
func (client *Client) DeleteClientsWithOptions(request *DeleteClientsRequest, runtime *dara.RuntimeOptions) (_result *DeleteClientsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CallerAliUid) {
		query["CallerAliUid"] = request.CallerAliUid
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.InManage) {
		body["InManage"] = request.InManage
	}

	bodyFlat := map[string]interface{}{}
	if !dara.IsNil(request.Uuids) {
		bodyFlat["Uuids"] = request.Uuids
	}

	body = dara.ToMap(body,
		openapiutil.Query(bodyFlat))
	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteClients"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteClientsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Removes endpoint devices from management based on their UUIDs.
//
// @param request - DeleteClientsRequest
//
// @return DeleteClientsResponse
func (client *Client) DeleteClients(request *DeleteClientsRequest) (_result *DeleteClientsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteClientsResponse{}
	_body, _err := client.DeleteClientsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a user agent server.
//
// @param request - DeleteCustomProxyServerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteCustomProxyServerResponse
func (client *Client) DeleteCustomProxyServerWithOptions(request *DeleteCustomProxyServerRequest, runtime *dara.RuntimeOptions) (_result *DeleteCustomProxyServerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.OfficeSiteId) {
		body["OfficeSiteId"] = request.OfficeSiteId
	}

	if !dara.IsNil(request.OfficeSiteRegion) {
		body["OfficeSiteRegion"] = request.OfficeSiteRegion
	}

	if !dara.IsNil(request.ProxyId) {
		body["ProxyId"] = request.ProxyId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteCustomProxyServer"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteCustomProxyServerResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a user agent server.
//
// @param request - DeleteCustomProxyServerRequest
//
// @return DeleteCustomProxyServerResponse
func (client *Client) DeleteCustomProxyServer(request *DeleteCustomProxyServerRequest) (_result *DeleteCustomProxyServerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteCustomProxyServerResponse{}
	_body, _err := client.DeleteCustomProxyServerWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a custom resource.
//
// @param request - DeleteCustomResourceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteCustomResourceResponse
func (client *Client) DeleteCustomResourceWithOptions(request *DeleteCustomResourceRequest, runtime *dara.RuntimeOptions) (_result *DeleteCustomResourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.CustomResourceId) {
		body["CustomResourceId"] = request.CustomResourceId
	}

	if !dara.IsNil(request.MainBizType) {
		body["MainBizType"] = request.MainBizType
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteCustomResource"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteCustomResourceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a custom resource.
//
// @param request - DeleteCustomResourceRequest
//
// @return DeleteCustomResourceResponse
func (client *Client) DeleteCustomResource(request *DeleteCustomResourceRequest) (_result *DeleteCustomResourceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteCustomResourceResponse{}
	_body, _err := client.DeleteCustomResourceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a specified environment survey report by report ID.
//
// @param request - DeleteEnvTestReportRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteEnvTestReportResponse
func (client *Client) DeleteEnvTestReportWithOptions(request *DeleteEnvTestReportRequest, runtime *dara.RuntimeOptions) (_result *DeleteEnvTestReportResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.MainBizType) {
		body["MainBizType"] = request.MainBizType
	}

	if !dara.IsNil(request.TestId) {
		body["TestId"] = request.TestId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteEnvTestReport"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteEnvTestReportResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a specified environment survey report by report ID.
//
// @param request - DeleteEnvTestReportRequest
//
// @return DeleteEnvTestReportResponse
func (client *Client) DeleteEnvTestReport(request *DeleteEnvTestReportRequest) (_result *DeleteEnvTestReportResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteEnvTestReportResponse{}
	_body, _err := client.DeleteEnvTestReportWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a specified desktop client management invitation code.
//
// @param request - DeleteInvitationCodeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteInvitationCodeResponse
func (client *Client) DeleteInvitationCodeWithOptions(request *DeleteInvitationCodeRequest, runtime *dara.RuntimeOptions) (_result *DeleteInvitationCodeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.InvitationCode) {
		body["InvitationCode"] = request.InvitationCode
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteInvitationCode"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteInvitationCodeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a specified desktop client management invitation code.
//
// @param request - DeleteInvitationCodeRequest
//
// @return DeleteInvitationCodeResponse
func (client *Client) DeleteInvitationCode(request *DeleteInvitationCodeRequest) (_result *DeleteInvitationCodeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteInvitationCodeResponse{}
	_body, _err := client.DeleteInvitationCodeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a specified terminal group by terminal group ID.
//
// @param request - DeleteTerminalGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteTerminalGroupResponse
func (client *Client) DeleteTerminalGroupWithOptions(request *DeleteTerminalGroupRequest, runtime *dara.RuntimeOptions) (_result *DeleteTerminalGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.MainBizType) {
		body["MainBizType"] = request.MainBizType
	}

	if !dara.IsNil(request.TerminalGroupId) {
		body["TerminalGroupId"] = request.TerminalGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteTerminalGroup"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteTerminalGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a specified terminal group by terminal group ID.
//
// @param request - DeleteTerminalGroupRequest
//
// @return DeleteTerminalGroupResponse
func (client *Client) DeleteTerminalGroup(request *DeleteTerminalGroupRequest) (_result *DeleteTerminalGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteTerminalGroupResponse{}
	_body, _err := client.DeleteTerminalGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an endpoint policy.
//
// @param request - DeleteTerminalPolicyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteTerminalPolicyResponse
func (client *Client) DeleteTerminalPolicyWithOptions(request *DeleteTerminalPolicyRequest, runtime *dara.RuntimeOptions) (_result *DeleteTerminalPolicyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.TerminalPolicyId) {
		body["TerminalPolicyId"] = request.TerminalPolicyId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteTerminalPolicy"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteTerminalPolicyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an endpoint policy.
//
// @param request - DeleteTerminalPolicyRequest
//
// @return DeleteTerminalPolicyResponse
func (client *Client) DeleteTerminalPolicy(request *DeleteTerminalPolicyRequest) (_result *DeleteTerminalPolicyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteTerminalPolicyResponse{}
	_body, _err := client.DeleteTerminalPolicyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the information of all managed clients.
//
// @param request - DescribeClientsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeClientsResponse
func (client *Client) DescribeClientsWithOptions(request *DescribeClientsRequest, runtime *dara.RuntimeOptions) (_result *DescribeClientsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CallerAliUid) {
		query["CallerAliUid"] = request.CallerAliUid
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientType) {
		body["ClientType"] = request.ClientType
	}

	if !dara.IsNil(request.CustomResourceId) {
		body["CustomResourceId"] = request.CustomResourceId
	}

	if !dara.IsNil(request.CustomResourceStatus) {
		body["CustomResourceStatus"] = request.CustomResourceStatus
	}

	if !dara.IsNil(request.InManage) {
		body["InManage"] = request.InManage
	}

	if !dara.IsNil(request.IncludeSubGroups) {
		body["IncludeSubGroups"] = request.IncludeSubGroups
	}

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.Model) {
		body["Model"] = request.Model
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.OnlineStatus) {
		body["OnlineStatus"] = request.OnlineStatus
	}

	if !dara.IsNil(request.Platform) {
		body["Platform"] = request.Platform
	}

	if !dara.IsNil(request.SearchKeyword) {
		body["SearchKeyword"] = request.SearchKeyword
	}

	if !dara.IsNil(request.TerminalGroupId) {
		body["TerminalGroupId"] = request.TerminalGroupId
	}

	bodyFlat := map[string]interface{}{}
	if !dara.IsNil(request.Uuids) {
		bodyFlat["Uuids"] = request.Uuids
	}

	if !dara.IsNil(request.WithBindUser) {
		body["WithBindUser"] = request.WithBindUser
	}

	body = dara.ToMap(body,
		openapiutil.Query(bodyFlat))
	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeClients"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeClientsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the information of all managed clients.
//
// @param request - DescribeClientsRequest
//
// @return DescribeClientsResponse
func (client *Client) DescribeClients(request *DescribeClientsRequest) (_result *DescribeClientsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeClientsResponse{}
	_body, _err := client.DescribeClientsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Downloads the template for batch importing restricted logon devices.
//
// @param request - DownloadBindDevicesTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DownloadBindDevicesTemplateResponse
func (client *Client) DownloadBindDevicesTemplateWithOptions(request *DownloadBindDevicesTemplateRequest, runtime *dara.RuntimeOptions) (_result *DownloadBindDevicesTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.MainBizType) {
		body["MainBizType"] = request.MainBizType
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DownloadBindDevicesTemplate"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DownloadBindDevicesTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Downloads the template for batch importing restricted logon devices.
//
// @param request - DownloadBindDevicesTemplateRequest
//
// @return DownloadBindDevicesTemplateResponse
func (client *Client) DownloadBindDevicesTemplate(request *DownloadBindDevicesTemplateRequest) (_result *DownloadBindDevicesTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DownloadBindDevicesTemplateResponse{}
	_body, _err := client.DownloadBindDevicesTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves custom resource statistics information.
//
// @param request - GetCustomResourceStatsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetCustomResourceStatsResponse
func (client *Client) GetCustomResourceStatsWithOptions(request *GetCustomResourceStatsRequest, runtime *dara.RuntimeOptions) (_result *GetCustomResourceStatsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.MainBizType) {
		body["MainBizType"] = request.MainBizType
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetCustomResourceStats"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetCustomResourceStatsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves custom resource statistics information.
//
// @param request - GetCustomResourceStatsRequest
//
// @return GetCustomResourceStatsResponse
func (client *Client) GetCustomResourceStats(request *GetCustomResourceStatsRequest) (_result *GetCustomResourceStatsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetCustomResourceStatsResponse{}
	_body, _err := client.GetCustomResourceStatsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the administrators associated with a Linggou Exclusive Edition workspace.
//
// @param request - GetOfficeSiteBindAdminRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetOfficeSiteBindAdminResponse
func (client *Client) GetOfficeSiteBindAdminWithOptions(request *GetOfficeSiteBindAdminRequest, runtime *dara.RuntimeOptions) (_result *GetOfficeSiteBindAdminResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.OfficeSiteId) {
		body["OfficeSiteId"] = request.OfficeSiteId
	}

	if !dara.IsNil(request.OfficeSiteRegion) {
		body["OfficeSiteRegion"] = request.OfficeSiteRegion
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetOfficeSiteBindAdmin"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetOfficeSiteBindAdminResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the administrators associated with a Linggou Exclusive Edition workspace.
//
// @param request - GetOfficeSiteBindAdminRequest
//
// @return GetOfficeSiteBindAdminResponse
func (client *Client) GetOfficeSiteBindAdmin(request *GetOfficeSiteBindAdminRequest) (_result *GetOfficeSiteBindAdminResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetOfficeSiteBindAdminResponse{}
	_body, _err := client.GetOfficeSiteBindAdminWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries or creates a gateway binding token.
//
// @param request - GetOrCreateAgwBindTokenRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetOrCreateAgwBindTokenResponse
func (client *Client) GetOrCreateAgwBindTokenWithOptions(request *GetOrCreateAgwBindTokenRequest, runtime *dara.RuntimeOptions) (_result *GetOrCreateAgwBindTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.MainBizType) {
		body["MainBizType"] = request.MainBizType
	}

	if !dara.IsNil(request.TerminalGroupId) {
		body["TerminalGroupId"] = request.TerminalGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetOrCreateAgwBindToken"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetOrCreateAgwBindTokenResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries or creates a gateway binding token.
//
// @param request - GetOrCreateAgwBindTokenRequest
//
// @return GetOrCreateAgwBindTokenResponse
func (client *Client) GetOrCreateAgwBindToken(request *GetOrCreateAgwBindTokenRequest) (_result *GetOrCreateAgwBindTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetOrCreateAgwBindTokenResponse{}
	_body, _err := client.GetOrCreateAgwBindTokenWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the invitation code for desktop client management. In query mode, if only TerminalGroupId is specified, the current invitation code and its expiration status are returned. In creation mode, if TerminalGroupId and an expiration duration (ExpireDays or ExpireMinutes) are specified, a new code is generated and overwrites the existing invitation code.
//
// @param request - GetOrCreateInvitationCodeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetOrCreateInvitationCodeResponse
func (client *Client) GetOrCreateInvitationCodeWithOptions(request *GetOrCreateInvitationCodeRequest, runtime *dara.RuntimeOptions) (_result *GetOrCreateInvitationCodeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ExpireDays) {
		body["ExpireDays"] = request.ExpireDays
	}

	if !dara.IsNil(request.ExpireMinutes) {
		body["ExpireMinutes"] = request.ExpireMinutes
	}

	if !dara.IsNil(request.TerminalGroupId) {
		body["TerminalGroupId"] = request.TerminalGroupId
	}

	if !dara.IsNil(request.Type) {
		body["Type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetOrCreateInvitationCode"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetOrCreateInvitationCodeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the invitation code for desktop client management. In query mode, if only TerminalGroupId is specified, the current invitation code and its expiration status are returned. In creation mode, if TerminalGroupId and an expiration duration (ExpireDays or ExpireMinutes) are specified, a new code is generated and overwrites the existing invitation code.
//
// @param request - GetOrCreateInvitationCodeRequest
//
// @return GetOrCreateInvitationCodeResponse
func (client *Client) GetOrCreateInvitationCode(request *GetOrCreateInvitationCodeRequest) (_result *GetOrCreateInvitationCodeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetOrCreateInvitationCodeResponse{}
	_body, _err := client.GetOrCreateInvitationCodeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the number of privileges that are pending activation, nearing expiration, or failed to activate.
//
// @param request - GetRightsDashboardRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetRightsDashboardResponse
func (client *Client) GetRightsDashboardWithOptions(request *GetRightsDashboardRequest, runtime *dara.RuntimeOptions) (_result *GetRightsDashboardResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	req := &openapiutil.OpenApiRequest{}
	params := &openapiutil.Params{
		Action:      dara.String("GetRightsDashboard"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetRightsDashboardResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the number of privileges that are pending activation, nearing expiration, or failed to activate.
//
// @param request - GetRightsDashboardRequest
//
// @return GetRightsDashboardResponse
func (client *Client) GetRightsDashboard(request *GetRightsDashboardRequest) (_result *GetRightsDashboardResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetRightsDashboardResponse{}
	_body, _err := client.GetRightsDashboardWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the number of terminals.
//
// @param request - GetTerminalCountRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetTerminalCountResponse
func (client *Client) GetTerminalCountWithOptions(request *GetTerminalCountRequest, runtime *dara.RuntimeOptions) (_result *GetTerminalCountResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientType) {
		body["ClientType"] = request.ClientType
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetTerminalCount"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetTerminalCountResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the number of terminals.
//
// @param request - GetTerminalCountRequest
//
// @return GetTerminalCountResponse
func (client *Client) GetTerminalCount(request *GetTerminalCountRequest) (_result *GetTerminalCountResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetTerminalCountResponse{}
	_body, _err := client.GetTerminalCountWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the password-free logon information of users.
//
// @param request - ListBindAccountLessLoginUserRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListBindAccountLessLoginUserResponse
func (client *Client) ListBindAccountLessLoginUserWithOptions(request *ListBindAccountLessLoginUserRequest, runtime *dara.RuntimeOptions) (_result *ListBindAccountLessLoginUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientType) {
		body["ClientType"] = request.ClientType
	}

	bodyFlat := map[string]interface{}{}
	if !dara.IsNil(request.EndUserIds) {
		bodyFlat["EndUserIds"] = request.EndUserIds
	}

	if !dara.IsNil(request.MainBizType) {
		body["MainBizType"] = request.MainBizType
	}

	body = dara.ToMap(body,
		openapiutil.Query(bodyFlat))
	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListBindAccountLessLoginUser"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListBindAccountLessLoginUserResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the password-free logon information of users.
//
// @param request - ListBindAccountLessLoginUserRequest
//
// @return ListBindAccountLessLoginUserResponse
func (client *Client) ListBindAccountLessLoginUser(request *ListBindAccountLessLoginUserRequest) (_result *ListBindAccountLessLoginUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListBindAccountLessLoginUserResponse{}
	_body, _err := client.ListBindAccountLessLoginUserWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the location of the public IP address of a terminal based on the terminal type.
//
// @param request - ListIpGeolocationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListIpGeolocationResponse
func (client *Client) ListIpGeolocationWithOptions(request *ListIpGeolocationRequest, runtime *dara.RuntimeOptions) (_result *ListIpGeolocationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientType) {
		body["ClientType"] = request.ClientType
	}

	if !dara.IsNil(request.MainBizType) {
		body["MainBizType"] = request.MainBizType
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListIpGeolocation"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListIpGeolocationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the location of the public IP address of a terminal based on the terminal type.
//
// @param request - ListIpGeolocationRequest
//
// @return ListIpGeolocationResponse
func (client *Client) ListIpGeolocation(request *ListIpGeolocationRequest) (_result *ListIpGeolocationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListIpGeolocationResponse{}
	_body, _err := client.ListIpGeolocationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询终端列表
//
// @param request - ListTerminalRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListTerminalResponse
func (client *Client) ListTerminalWithOptions(request *ListTerminalRequest, runtime *dara.RuntimeOptions) (_result *ListTerminalResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Alias) {
		body["Alias"] = request.Alias
	}

	if !dara.IsNil(request.BuildId) {
		body["BuildId"] = request.BuildId
	}

	if !dara.IsNil(request.ClientType) {
		body["ClientType"] = request.ClientType
	}

	if !dara.IsNil(request.InManage) {
		body["InManage"] = request.InManage
	}

	if !dara.IsNil(request.Ipv4) {
		body["Ipv4"] = request.Ipv4
	}

	if !dara.IsNil(request.LocationInfo) {
		body["LocationInfo"] = request.LocationInfo
	}

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.Model) {
		body["Model"] = request.Model
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.SearchKeyword) {
		body["SearchKeyword"] = request.SearchKeyword
	}

	if !dara.IsNil(request.SerialNumber) {
		body["SerialNumber"] = request.SerialNumber
	}

	if !dara.IsNil(request.TerminalGroupId) {
		body["TerminalGroupId"] = request.TerminalGroupId
	}

	if !dara.IsNil(request.Uuid) {
		body["Uuid"] = request.Uuid
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListTerminal"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListTerminalResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询终端列表
//
// @param request - ListTerminalRequest
//
// @return ListTerminalResponse
func (client *Client) ListTerminal(request *ListTerminalRequest) (_result *ListTerminalResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListTerminalResponse{}
	_body, _err := client.ListTerminalWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list and count of restricted logon clients for users.
//
// @param request - ListUserBindInfosRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListUserBindInfosResponse
func (client *Client) ListUserBindInfosWithOptions(request *ListUserBindInfosRequest, runtime *dara.RuntimeOptions) (_result *ListUserBindInfosResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.AdDomain) {
		body["AdDomain"] = request.AdDomain
	}

	if !dara.IsNil(request.ClientType) {
		body["ClientType"] = request.ClientType
	}

	if !dara.IsNil(request.DirectoryId) {
		body["DirectoryId"] = request.DirectoryId
	}

	bodyFlat := map[string]interface{}{}
	if !dara.IsNil(request.EndUserIds) {
		bodyFlat["EndUserIds"] = request.EndUserIds
	}

	if !dara.IsNil(request.MainBizType) {
		body["MainBizType"] = request.MainBizType
	}

	if !dara.IsNil(request.UserType) {
		body["UserType"] = request.UserType
	}

	body = dara.ToMap(body,
		openapiutil.Query(bodyFlat))
	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListUserBindInfos"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListUserBindInfosResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list and count of restricted logon clients for users.
//
// @param request - ListUserBindInfosRequest
//
// @return ListUserBindInfosResponse
func (client *Client) ListUserBindInfos(request *ListUserBindInfosRequest) (_result *ListUserBindInfosResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListUserBindInfosResponse{}
	_body, _err := client.ListUserBindInfosWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a paging query for user-specific terminal management invitation codes under the current Alibaba Cloud account to check the usage status, validity period, and bound terminals of a specified invitation code.
//
// Description:
//
// To verify a management application, pass the InvitationCode returned during creation. A single user can have multiple invitation codes. A Status of USED indicates that the code has been bound, and BindTime is the completion time. When Status is ACTIVE and Uuid has a value, the device has occupied the code, and the binding is still pending confirmation. Only when an exact match record simultaneously meets the conditions of Status being ACTIVE, Expired being true, and Uuid being empty, it indicates that the code has expired and is not occupied by any device. If no record is found or an error occurs during the call, the binding result of the code cannot be determined.
//
// @param request - ListUserInvitationCodesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListUserInvitationCodesResponse
func (client *Client) ListUserInvitationCodesWithOptions(request *ListUserInvitationCodesRequest, runtime *dara.RuntimeOptions) (_result *ListUserInvitationCodesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.AdDomain) {
		body["AdDomain"] = request.AdDomain
	}

	if !dara.IsNil(request.EndUserId) {
		body["EndUserId"] = request.EndUserId
	}

	if !dara.IsNil(request.InvitationCode) {
		body["InvitationCode"] = request.InvitationCode
	}

	if !dara.IsNil(request.PageNumber) {
		body["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SearchKeyword) {
		body["SearchKeyword"] = request.SearchKeyword
	}

	if !dara.IsNil(request.Status) {
		body["Status"] = request.Status
	}

	if !dara.IsNil(request.TerminalGroupId) {
		body["TerminalGroupId"] = request.TerminalGroupId
	}

	if !dara.IsNil(request.UserName) {
		body["UserName"] = request.UserName
	}

	if !dara.IsNil(request.UserType) {
		body["UserType"] = request.UserType
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListUserInvitationCodes"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListUserInvitationCodesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paging query for user-specific terminal management invitation codes under the current Alibaba Cloud account to check the usage status, validity period, and bound terminals of a specified invitation code.
//
// Description:
//
// To verify a management application, pass the InvitationCode returned during creation. A single user can have multiple invitation codes. A Status of USED indicates that the code has been bound, and BindTime is the completion time. When Status is ACTIVE and Uuid has a value, the device has occupied the code, and the binding is still pending confirmation. Only when an exact match record simultaneously meets the conditions of Status being ACTIVE, Expired being true, and Uuid being empty, it indicates that the code has expired and is not occupied by any device. If no record is found or an error occurs during the call, the binding result of the code cannot be determined.
//
// @param request - ListUserInvitationCodesRequest
//
// @return ListUserInvitationCodesResponse
func (client *Client) ListUserInvitationCodes(request *ListUserInvitationCodesRequest) (_result *ListUserInvitationCodesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListUserInvitationCodesResponse{}
	_body, _err := client.ListUserInvitationCodesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the distribution of endpoint versions.
//
// @param request - ListVersionDistributionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListVersionDistributionResponse
func (client *Client) ListVersionDistributionWithOptions(request *ListVersionDistributionRequest, runtime *dara.RuntimeOptions) (_result *ListVersionDistributionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientType) {
		body["ClientType"] = request.ClientType
	}

	if !dara.IsNil(request.InManage) {
		body["InManage"] = request.InManage
	}

	if !dara.IsNil(request.MainBizType) {
		body["MainBizType"] = request.MainBizType
	}

	if !dara.IsNil(request.Model) {
		body["Model"] = request.Model
	}

	if !dara.IsNil(request.VersionType) {
		body["VersionType"] = request.VersionType
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListVersionDistribution"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListVersionDistributionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the distribution of endpoint versions.
//
// @param request - ListVersionDistributionRequest
//
// @return ListVersionDistributionResponse
func (client *Client) ListVersionDistribution(request *ListVersionDistributionRequest) (_result *ListVersionDistributionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListVersionDistributionResponse{}
	_body, _err := client.ListVersionDistributionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the egress mode of a single P2P desktop.
//
// @param request - ModifyP2pDesktopEgressModeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyP2pDesktopEgressModeResponse
func (client *Client) ModifyP2pDesktopEgressModeWithOptions(request *ModifyP2pDesktopEgressModeRequest, runtime *dara.RuntimeOptions) (_result *ModifyP2pDesktopEgressModeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DesktopId) {
		body["DesktopId"] = request.DesktopId
	}

	if !dara.IsNil(request.EgressMode) {
		body["EgressMode"] = request.EgressMode
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyP2pDesktopEgressMode"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyP2pDesktopEgressModeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the egress mode of a single P2P desktop.
//
// @param request - ModifyP2pDesktopEgressModeRequest
//
// @return ModifyP2pDesktopEgressModeResponse
func (client *Client) ModifyP2pDesktopEgressMode(request *ModifyP2pDesktopEgressModeRequest) (_result *ModifyP2pDesktopEgressModeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyP2pDesktopEgressModeResponse{}
	_body, _err := client.ModifyP2pDesktopEgressModeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the name of a virtual private line in a specified workspace.
//
// @param request - ModifySdnNameRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifySdnNameResponse
func (client *Client) ModifySdnNameWithOptions(request *ModifySdnNameRequest, runtime *dara.RuntimeOptions) (_result *ModifySdnNameResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Name) {
		body["Name"] = request.Name
	}

	if !dara.IsNil(request.OfficeSiteId) {
		body["OfficeSiteId"] = request.OfficeSiteId
	}

	if !dara.IsNil(request.OfficeSiteRegion) {
		body["OfficeSiteRegion"] = request.OfficeSiteRegion
	}

	if !dara.IsNil(request.SdnId) {
		body["SdnId"] = request.SdnId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifySdnName"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifySdnNameResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the name of a virtual private line in a specified workspace.
//
// @param request - ModifySdnNameRequest
//
// @return ModifySdnNameResponse
func (client *Client) ModifySdnName(request *ModifySdnNameRequest) (_result *ModifySdnNameResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifySdnNameResponse{}
	_body, _err := client.ModifySdnNameWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 向终端发送运维命令
//
// @param request - SendOpsMessageToTerminalsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SendOpsMessageToTerminalsResponse
func (client *Client) SendOpsMessageToTerminalsWithOptions(request *SendOpsMessageToTerminalsRequest, runtime *dara.RuntimeOptions) (_result *SendOpsMessageToTerminalsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Delay) {
		query["Delay"] = request.Delay
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Msg) {
		body["Msg"] = request.Msg
	}

	if !dara.IsNil(request.OpDomain) {
		body["OpDomain"] = request.OpDomain
	}

	if !dara.IsNil(request.OpsAction) {
		body["OpsAction"] = request.OpsAction
	}

	bodyFlat := map[string]interface{}{}
	if !dara.IsNil(request.Uuids) {
		bodyFlat["Uuids"] = request.Uuids
	}

	if !dara.IsNil(request.WaitForAck) {
		body["WaitForAck"] = request.WaitForAck
	}

	body = dara.ToMap(body,
		openapiutil.Query(bodyFlat))
	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SendOpsMessageToTerminals"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SendOpsMessageToTerminalsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 向终端发送运维命令
//
// @param request - SendOpsMessageToTerminalsRequest
//
// @return SendOpsMessageToTerminalsResponse
func (client *Client) SendOpsMessageToTerminals(request *SendOpsMessageToTerminalsRequest) (_result *SendOpsMessageToTerminalsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SendOpsMessageToTerminalsResponse{}
	_body, _err := client.SendOpsMessageToTerminalsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Sets the location remark.
//
// @param request - SetLocationInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetLocationInfoResponse
func (client *Client) SetLocationInfoWithOptions(request *SetLocationInfoRequest, runtime *dara.RuntimeOptions) (_result *SetLocationInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.LocationInfo) {
		body["LocationInfo"] = request.LocationInfo
	}

	if !dara.IsNil(request.SerialNumber) {
		body["SerialNumber"] = request.SerialNumber
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetLocationInfo"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetLocationInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sets the location remark.
//
// @param request - SetLocationInfoRequest
//
// @return SetLocationInfoResponse
func (client *Client) SetLocationInfo(request *SetLocationInfoRequest) (_result *SetLocationInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SetLocationInfoResponse{}
	_body, _err := client.SetLocationInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Sets the office network ID for passwordless logon for a terminal group.
//
// @param request - SetLoginConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetLoginConfigResponse
func (client *Client) SetLoginConfigWithOptions(request *SetLoginConfigRequest, runtime *dara.RuntimeOptions) (_result *SetLoginConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.HideOrgIdPage) {
		body["HideOrgIdPage"] = request.HideOrgIdPage
	}

	if !dara.IsNil(request.MainBizType) {
		body["MainBizType"] = request.MainBizType
	}

	if !dara.IsNil(request.OfficeSiteId) {
		body["OfficeSiteId"] = request.OfficeSiteId
	}

	if !dara.IsNil(request.TerminalGroupId) {
		body["TerminalGroupId"] = request.TerminalGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetLoginConfig"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetLoginConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sets the office network ID for passwordless logon for a terminal group.
//
// @param request - SetLoginConfigRequest
//
// @return SetLoginConfigResponse
func (client *Client) SetLoginConfig(request *SetLoginConfigRequest) (_result *SetLoginConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SetLoginConfigResponse{}
	_body, _err := client.SetLoginConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Dissociates an account-free logon user.
//
// @param request - UnbindAccountLessLoginUserRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UnbindAccountLessLoginUserResponse
func (client *Client) UnbindAccountLessLoginUserWithOptions(request *UnbindAccountLessLoginUserRequest, runtime *dara.RuntimeOptions) (_result *UnbindAccountLessLoginUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.SerialNumber) {
		body["SerialNumber"] = request.SerialNumber
	}

	if !dara.IsNil(request.Uuid) {
		body["Uuid"] = request.Uuid
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UnbindAccountLessLoginUser"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UnbindAccountLessLoginUserResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Dissociates an account-free logon user.
//
// @param request - UnbindAccountLessLoginUserRequest
//
// @return UnbindAccountLessLoginUserResponse
func (client *Client) UnbindAccountLessLoginUser(request *UnbindAccountLessLoginUserRequest) (_result *UnbindAccountLessLoginUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UnbindAccountLessLoginUserResponse{}
	_body, _err := client.UnbindAccountLessLoginUserWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Dissociates the specified custom access domain name.
//
// @param request - UnbindCustomDomainRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UnbindCustomDomainResponse
func (client *Client) UnbindCustomDomainWithOptions(request *UnbindCustomDomainRequest, runtime *dara.RuntimeOptions) (_result *UnbindCustomDomainResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.CustomDomain) {
		body["CustomDomain"] = request.CustomDomain
	}

	if !dara.IsNil(request.MainBizType) {
		body["MainBizType"] = request.MainBizType
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UnbindCustomDomain"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UnbindCustomDomainResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Dissociates the specified custom access domain name.
//
// @param request - UnbindCustomDomainRequest
//
// @return UnbindCustomDomainResponse
func (client *Client) UnbindCustomDomain(request *UnbindCustomDomainRequest) (_result *UnbindCustomDomainResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UnbindCustomDomainResponse{}
	_body, _err := client.UnbindCustomDomainWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 解绑免密登录用户
//
// @param request - UnbindPasswordFreeLoginUserRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UnbindPasswordFreeLoginUserResponse
func (client *Client) UnbindPasswordFreeLoginUserWithOptions(request *UnbindPasswordFreeLoginUserRequest, runtime *dara.RuntimeOptions) (_result *UnbindPasswordFreeLoginUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.MainBizType) {
		body["MainBizType"] = request.MainBizType
	}

	if !dara.IsNil(request.SerialNumber) {
		body["SerialNumber"] = request.SerialNumber
	}

	if !dara.IsNil(request.Uuid) {
		body["Uuid"] = request.Uuid
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UnbindPasswordFreeLoginUser"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UnbindPasswordFreeLoginUserResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 解绑免密登录用户
//
// @param request - UnbindPasswordFreeLoginUserRequest
//
// @return UnbindPasswordFreeLoginUserResponse
func (client *Client) UnbindPasswordFreeLoginUser(request *UnbindPasswordFreeLoginUserRequest) (_result *UnbindPasswordFreeLoginUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UnbindPasswordFreeLoginUserResponse{}
	_body, _err := client.UnbindPasswordFreeLoginUserWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disassociates a specified on-premises device.
//
// @param request - UnbindSdnDeviceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UnbindSdnDeviceResponse
func (client *Client) UnbindSdnDeviceWithOptions(request *UnbindSdnDeviceRequest, runtime *dara.RuntimeOptions) (_result *UnbindSdnDeviceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Uuid) {
		body["Uuid"] = request.Uuid
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UnbindSdnDevice"),
		Version:     dara.String("2021-04-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UnbindSdnDeviceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disassociates a specified on-premises device.
//
// @param request - UnbindSdnDeviceRequest
//
// @return UnbindSdnDeviceResponse
func (client *Client) UnbindSdnDevice(request *UnbindSdnDeviceRequest) (_result *UnbindSdnDeviceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UnbindSdnDeviceResponse{}
	_body, _err := client.UnbindSdnDeviceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}
