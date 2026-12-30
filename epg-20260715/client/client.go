// This file is auto-generated, don't edit it. Thanks.
package client

import (
	gatewayclient "github.com/alibabacloud-go/alibabacloud-gateway-pop/client"
	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	openapiutil "github.com/alibabacloud-go/darabonba-openapi/v2/utils"
	"github.com/alibabacloud-go/tea/dara"
	_uaReflect "reflect"
	_uaDebug "runtime/debug"
	_uaStrings "strings"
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
	_endpointSource := dara.StringValue(client.Endpoint)
	client.ProductId = dara.String("EPG")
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
	client.Endpoint, _err = client.GetEndpoint(dara.String("epg"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
	if _err != nil {
		return _err
	}

	if client.AttributeMap != nil && client.AttributeMap.Key != nil {
		client.AttributeMap.Key["productVersion"] = dara.String(_darabonbaProductVersion)
		if dara.StringValue(client.Endpoint) == "" {
			client.AttributeMap.Key["endpointSource"] = dara.String("u")
		} else if dara.StringValue(client.Endpoint) != _endpointSource {
			client.AttributeMap.Key["endpointSource"] = dara.String("l")
		} else {
			client.AttributeMap.Key["endpointSource"] = dara.String("p")
		}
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
// Adds IP addresses to an egress proxy IP address pool.
//
// Description:
//
// When you call this operation to add IP addresses to an egress proxy IP address pool, note the following:
//
// - You can add IP addresses only when the egress proxy IP address pool is in the **Available*	- state.
//
// - The type of the IP addresses to be added must match the address type (AddressType) of the IP address pool:
//
//   - If the IP address pool uses private addresses (Intranet), you can add private IPv4 addresses in a vSwitch by specifying PrivateIpv4Address, or automatically allocate private IPv4 addresses by specifying IpCount.
//
//   - If the IP address pool uses public addresses (Internet), you can add elastic IP addresses (EIPs) by specifying EipAllocationId.
//
// - The IP addresses to be added must not duplicate existing IP addresses in the IP address pool, and must be unique within the same request.
//
// - The **AddIpAddressesToEgressProxyIpPool*	- operation is asynchronous. After the operation is called, the IP addresses are not immediately added, and the system continues to process the addition task in the background. You can call **GetEgressProxyIpPoolAttribute*	- to query the status of the egress proxy IP address pool:
//
//   - If the egress proxy IP address pool is in the **Configuring*	- state, the configuration change is in progress.
//
//   - If the egress proxy IP address pool is in the **Available*	- state, the IP addresses are added.
//
// @param request - AddIpAddressesToEgressProxyIpPoolRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddIpAddressesToEgressProxyIpPoolResponse
func (client *Client) AddIpAddressesToEgressProxyIpPoolWithOptions(request *AddIpAddressesToEgressProxyIpPoolRequest, runtime *dara.RuntimeOptions) (_result *AddIpAddressesToEgressProxyIpPoolResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.DryRun) {
		body["DryRun"] = request.DryRun
	}

	if !dara.IsNil(request.EgressProxyIpPoolId) {
		body["EgressProxyIpPoolId"] = request.EgressProxyIpPoolId
	}

	bodyFlat := map[string]interface{}{}
	if !dara.IsNil(request.ZoneMappings) {
		bodyFlat["ZoneMappings"] = request.ZoneMappings
	}

	body = dara.ToMap(body,
		openapiutil.Query(bodyFlat))
	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddIpAddressesToEgressProxyIpPool"),
		Version:     dara.String("2026-07-15"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddIpAddressesToEgressProxyIpPoolResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds IP addresses to an egress proxy IP address pool.
//
// Description:
//
// When you call this operation to add IP addresses to an egress proxy IP address pool, note the following:
//
// - You can add IP addresses only when the egress proxy IP address pool is in the **Available*	- state.
//
// - The type of the IP addresses to be added must match the address type (AddressType) of the IP address pool:
//
//   - If the IP address pool uses private addresses (Intranet), you can add private IPv4 addresses in a vSwitch by specifying PrivateIpv4Address, or automatically allocate private IPv4 addresses by specifying IpCount.
//
//   - If the IP address pool uses public addresses (Internet), you can add elastic IP addresses (EIPs) by specifying EipAllocationId.
//
// - The IP addresses to be added must not duplicate existing IP addresses in the IP address pool, and must be unique within the same request.
//
// - The **AddIpAddressesToEgressProxyIpPool*	- operation is asynchronous. After the operation is called, the IP addresses are not immediately added, and the system continues to process the addition task in the background. You can call **GetEgressProxyIpPoolAttribute*	- to query the status of the egress proxy IP address pool:
//
//   - If the egress proxy IP address pool is in the **Configuring*	- state, the configuration change is in progress.
//
//   - If the egress proxy IP address pool is in the **Available*	- state, the IP addresses are added.
//
// @param request - AddIpAddressesToEgressProxyIpPoolRequest
//
// @return AddIpAddressesToEgressProxyIpPoolResponse
func (client *Client) AddIpAddressesToEgressProxyIpPool(request *AddIpAddressesToEgressProxyIpPoolRequest) (_result *AddIpAddressesToEgressProxyIpPoolResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddIpAddressesToEgressProxyIpPoolResponse{}
	_body, _err := client.AddIpAddressesToEgressProxyIpPoolWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Attaches egress rule groups to an egress configuration.
//
// Description:
//
// When you call this operation to attach egress rule groups to an egress proxy configuration, note the following items:
//
// - This operation attaches one or more egress rule groups to a specified egress configuration and specifies the priority of each egress rule group in the egress configuration.
//
// - The **AttachEgressProxyRuleGroupsToConfiguration*	- operation is asynchronous. After the request is sent, the system returns a response, but the egress rule groups are not yet attached. The attachment task is still running in the background. You can call GetEgressProxyConfigurationAttribute to query the status of the egress configuration:
//
//   - If the egress configuration is in the **Configuring*	- state, the configuration is being updated.
//
//   - If the egress configuration is in the **Available*	- state, the attachment is successful.
//
// @param request - AttachEgressProxyRuleGroupsToConfigurationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AttachEgressProxyRuleGroupsToConfigurationResponse
func (client *Client) AttachEgressProxyRuleGroupsToConfigurationWithOptions(request *AttachEgressProxyRuleGroupsToConfigurationRequest, runtime *dara.RuntimeOptions) (_result *AttachEgressProxyRuleGroupsToConfigurationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.DryRun) {
		body["DryRun"] = request.DryRun
	}

	if !dara.IsNil(request.EgressProxyConfigurationId) {
		body["EgressProxyConfigurationId"] = request.EgressProxyConfigurationId
	}

	bodyFlat := map[string]interface{}{}
	if !dara.IsNil(request.EgressProxyRuleGroups) {
		bodyFlat["EgressProxyRuleGroups"] = request.EgressProxyRuleGroups
	}

	body = dara.ToMap(body,
		openapiutil.Query(bodyFlat))
	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AttachEgressProxyRuleGroupsToConfiguration"),
		Version:     dara.String("2026-07-15"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AttachEgressProxyRuleGroupsToConfigurationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Attaches egress rule groups to an egress configuration.
//
// Description:
//
// When you call this operation to attach egress rule groups to an egress proxy configuration, note the following items:
//
// - This operation attaches one or more egress rule groups to a specified egress configuration and specifies the priority of each egress rule group in the egress configuration.
//
// - The **AttachEgressProxyRuleGroupsToConfiguration*	- operation is asynchronous. After the request is sent, the system returns a response, but the egress rule groups are not yet attached. The attachment task is still running in the background. You can call GetEgressProxyConfigurationAttribute to query the status of the egress configuration:
//
//   - If the egress configuration is in the **Configuring*	- state, the configuration is being updated.
//
//   - If the egress configuration is in the **Available*	- state, the attachment is successful.
//
// @param request - AttachEgressProxyRuleGroupsToConfigurationRequest
//
// @return AttachEgressProxyRuleGroupsToConfigurationResponse
func (client *Client) AttachEgressProxyRuleGroupsToConfiguration(request *AttachEgressProxyRuleGroupsToConfigurationRequest) (_result *AttachEgressProxyRuleGroupsToConfigurationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AttachEgressProxyRuleGroupsToConfigurationResponse{}
	_body, _err := client.AttachEgressProxyRuleGroupsToConfigurationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an egress proxy configuration.
//
// Description:
//
// Take note of the following when you call this operation to create an egress proxy configuration:
//
// - The **CreateEgressProxyConfiguration*	- operation is asynchronous. The system returns the ID of the egress proxy configuration, but the configuration is not yet created. The creation task is still running in the background. You can call GetEgressProxyConfigurationAttribute to query the status of the egress proxy configuration:
//
//   - If the egress proxy configuration is in the **Provisioning*	- state, the configuration is being created.
//
//   - If the egress proxy configuration is in the **Available*	- state, the configuration is created.
//
// @param request - CreateEgressProxyConfigurationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateEgressProxyConfigurationResponse
func (client *Client) CreateEgressProxyConfigurationWithOptions(request *CreateEgressProxyConfigurationRequest, runtime *dara.RuntimeOptions) (_result *CreateEgressProxyConfigurationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	bodyFlat := map[string]interface{}{}
	if !dara.IsNil(request.DefaultRulePhaseActions) {
		bodyFlat["DefaultRulePhaseActions"] = request.DefaultRulePhaseActions
	}

	if !dara.IsNil(request.Description) {
		body["Description"] = request.Description
	}

	if !dara.IsNil(request.DryRun) {
		body["DryRun"] = request.DryRun
	}

	if !dara.IsNil(request.EgressProxyConfigurationName) {
		body["EgressProxyConfigurationName"] = request.EgressProxyConfigurationName
	}

	if !dara.IsNil(request.ResourceGroupId) {
		body["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.Tag) {
		bodyFlat["Tag"] = request.Tag
	}

	body = dara.ToMap(body,
		openapiutil.Query(bodyFlat))
	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateEgressProxyConfiguration"),
		Version:     dara.String("2026-07-15"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateEgressProxyConfigurationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an egress proxy configuration.
//
// Description:
//
// Take note of the following when you call this operation to create an egress proxy configuration:
//
// - The **CreateEgressProxyConfiguration*	- operation is asynchronous. The system returns the ID of the egress proxy configuration, but the configuration is not yet created. The creation task is still running in the background. You can call GetEgressProxyConfigurationAttribute to query the status of the egress proxy configuration:
//
//   - If the egress proxy configuration is in the **Provisioning*	- state, the configuration is being created.
//
//   - If the egress proxy configuration is in the **Available*	- state, the configuration is created.
//
// @param request - CreateEgressProxyConfigurationRequest
//
// @return CreateEgressProxyConfigurationResponse
func (client *Client) CreateEgressProxyConfiguration(request *CreateEgressProxyConfigurationRequest) (_result *CreateEgressProxyConfigurationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateEgressProxyConfigurationResponse{}
	_body, _err := client.CreateEgressProxyConfigurationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an egress proxy gateway instance.
//
// Description:
//
// The **CreateEgressProxyGateway*	- operation is asynchronous. After you call this operation, the system returns an instance ID, but the egress proxy gateway instance is not yet created and the creation task is still running in the background. You can call GetEgressProxyGatewayAttribute to query the creation status of the egress proxy gateway instance:
//
// - When the egress proxy gateway instance is in the **Provisioning*	- state, the instance is being created.
//
// - When the egress proxy gateway instance is in the **Active*	- state, the instance is created.
//
// @param request - CreateEgressProxyGatewayRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateEgressProxyGatewayResponse
func (client *Client) CreateEgressProxyGatewayWithOptions(request *CreateEgressProxyGatewayRequest, runtime *dara.RuntimeOptions) (_result *CreateEgressProxyGatewayResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.Description) {
		body["Description"] = request.Description
	}

	if !dara.IsNil(request.DryRun) {
		body["DryRun"] = request.DryRun
	}

	if !dara.IsNil(request.EgressProxyConfigurationId) {
		body["EgressProxyConfigurationId"] = request.EgressProxyConfigurationId
	}

	if !dara.IsNil(request.EgressProxyGatewayName) {
		body["EgressProxyGatewayName"] = request.EgressProxyGatewayName
	}

	bodyFlat := map[string]interface{}{}
	if !dara.IsNil(request.ListenerProperties) {
		bodyFlat["ListenerProperties"] = request.ListenerProperties
	}

	if !dara.IsNil(request.ResourceGroupId) {
		body["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.Tag) {
		bodyFlat["Tag"] = request.Tag
	}

	if !dara.IsNil(request.TlsInterceptProperties) {
		bodyFlat["TlsInterceptProperties"] = request.TlsInterceptProperties
	}

	if !dara.IsNil(request.VpcId) {
		body["VpcId"] = request.VpcId
	}

	if !dara.IsNil(request.ZoneMappings) {
		bodyFlat["ZoneMappings"] = request.ZoneMappings
	}

	body = dara.ToMap(body,
		openapiutil.Query(bodyFlat))
	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateEgressProxyGateway"),
		Version:     dara.String("2026-07-15"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateEgressProxyGatewayResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an egress proxy gateway instance.
//
// Description:
//
// The **CreateEgressProxyGateway*	- operation is asynchronous. After you call this operation, the system returns an instance ID, but the egress proxy gateway instance is not yet created and the creation task is still running in the background. You can call GetEgressProxyGatewayAttribute to query the creation status of the egress proxy gateway instance:
//
// - When the egress proxy gateway instance is in the **Provisioning*	- state, the instance is being created.
//
// - When the egress proxy gateway instance is in the **Active*	- state, the instance is created.
//
// @param request - CreateEgressProxyGatewayRequest
//
// @return CreateEgressProxyGatewayResponse
func (client *Client) CreateEgressProxyGateway(request *CreateEgressProxyGatewayRequest) (_result *CreateEgressProxyGatewayResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateEgressProxyGatewayResponse{}
	_body, _err := client.CreateEgressProxyGatewayWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an egress proxy IP pool under a specified egress proxy gateway.
//
// Description:
//
// When you call this operation to create an egress proxy IP pool under a specified egress proxy gateway, take note of the following items:
//
// - The address type (AddressType) of the egress proxy IP pool cannot be modified after creation. If the value is set to private network address (Intranet), only private network IPv4 addresses in a vSwitch are supported. If the value is set to public IP address (Internet), only elastic IP addresses (EIPs) are supported.
//
// - If the scheduling algorithm (Scheduler) is set to ConsistentHash, you must specify a hash factor (HashFactor). If the hash factor is set to HttpHeader, you must also specify the corresponding HTTP request header name.
//
// - The **CreateEgressProxyIpPool*	- operation is asynchronous. After you call this operation, the system returns an egress proxy IP pool ID, but the IP pool is not yet created and the creation task is still running in the background. You can call **GetEgressProxyIpPoolAttribute*	- to query the creation status of the egress proxy IP pool:
//
//   - If the egress proxy IP pool is in the **Provisioning*	- state, the IP pool is being created.
//
//   - If the egress proxy IP pool is in the **Available*	- state, the IP pool is created.
//
// @param request - CreateEgressProxyIpPoolRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateEgressProxyIpPoolResponse
func (client *Client) CreateEgressProxyIpPoolWithOptions(request *CreateEgressProxyIpPoolRequest, runtime *dara.RuntimeOptions) (_result *CreateEgressProxyIpPoolResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.AddressType) {
		body["AddressType"] = request.AddressType
	}

	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.Description) {
		body["Description"] = request.Description
	}

	if !dara.IsNil(request.DryRun) {
		body["DryRun"] = request.DryRun
	}

	if !dara.IsNil(request.EgressProxyGatewayId) {
		body["EgressProxyGatewayId"] = request.EgressProxyGatewayId
	}

	if !dara.IsNil(request.EgressProxyIpPoolName) {
		body["EgressProxyIpPoolName"] = request.EgressProxyIpPoolName
	}

	if !dara.IsNil(request.HashFactor) {
		body["HashFactor"] = request.HashFactor
	}

	if !dara.IsNil(request.HashHeaderName) {
		body["HashHeaderName"] = request.HashHeaderName
	}

	if !dara.IsNil(request.Scheduler) {
		body["Scheduler"] = request.Scheduler
	}

	bodyFlat := map[string]interface{}{}
	if !dara.IsNil(request.Tag) {
		bodyFlat["Tag"] = request.Tag
	}

	if !dara.IsNil(request.ZoneMappings) {
		bodyFlat["ZoneMappings"] = request.ZoneMappings
	}

	body = dara.ToMap(body,
		openapiutil.Query(bodyFlat))
	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateEgressProxyIpPool"),
		Version:     dara.String("2026-07-15"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateEgressProxyIpPoolResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an egress proxy IP pool under a specified egress proxy gateway.
//
// Description:
//
// When you call this operation to create an egress proxy IP pool under a specified egress proxy gateway, take note of the following items:
//
// - The address type (AddressType) of the egress proxy IP pool cannot be modified after creation. If the value is set to private network address (Intranet), only private network IPv4 addresses in a vSwitch are supported. If the value is set to public IP address (Internet), only elastic IP addresses (EIPs) are supported.
//
// - If the scheduling algorithm (Scheduler) is set to ConsistentHash, you must specify a hash factor (HashFactor). If the hash factor is set to HttpHeader, you must also specify the corresponding HTTP request header name.
//
// - The **CreateEgressProxyIpPool*	- operation is asynchronous. After you call this operation, the system returns an egress proxy IP pool ID, but the IP pool is not yet created and the creation task is still running in the background. You can call **GetEgressProxyIpPoolAttribute*	- to query the creation status of the egress proxy IP pool:
//
//   - If the egress proxy IP pool is in the **Provisioning*	- state, the IP pool is being created.
//
//   - If the egress proxy IP pool is in the **Available*	- state, the IP pool is created.
//
// @param request - CreateEgressProxyIpPoolRequest
//
// @return CreateEgressProxyIpPoolResponse
func (client *Client) CreateEgressProxyIpPool(request *CreateEgressProxyIpPoolRequest) (_result *CreateEgressProxyIpPoolResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateEgressProxyIpPoolResponse{}
	_body, _err := client.CreateEgressProxyIpPoolWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an egress rule group.
//
// Description:
//
// When you call this operation to create an egress rule group, take note of the following items:
//
// - You can create egress rules in batches by effective phase (PreDns, PreRequest, and PostResponse) while creating the rule group.
//
// - Within the same effective phase of a rule group, the priority of rules cannot be duplicated. The priority value ranges from 1 to 1000. A smaller value indicates a higher priority.
//
// - This operation is asynchronous. The system returns the ID of the created egress rule group, but the rule group is not yet created. The creation task is still running in the background. You can call GetEgressProxyRuleGroupAttribute to query the status of the egress rule group:
//
//   - If the egress rule group is in the **Provisioning*	- state, the rule group is being created.
//
//   - If the egress rule group is in the **Available*	- state, the rule group is created.
//
// @param request - CreateEgressProxyRuleGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateEgressProxyRuleGroupResponse
func (client *Client) CreateEgressProxyRuleGroupWithOptions(request *CreateEgressProxyRuleGroupRequest, runtime *dara.RuntimeOptions) (_result *CreateEgressProxyRuleGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.Description) {
		body["Description"] = request.Description
	}

	if !dara.IsNil(request.DryRun) {
		body["DryRun"] = request.DryRun
	}

	if !dara.IsNil(request.EgressProxyIpPoolId) {
		body["EgressProxyIpPoolId"] = request.EgressProxyIpPoolId
	}

	if !dara.IsNil(request.EgressProxyRuleGroupName) {
		body["EgressProxyRuleGroupName"] = request.EgressProxyRuleGroupName
	}

	bodyFlat := map[string]interface{}{}
	if !dara.IsNil(request.EgressProxyRules) {
		bodyFlat["EgressProxyRules"] = request.EgressProxyRules
	}

	if !dara.IsNil(request.ForwardPolicy) {
		bodyFlat["ForwardPolicy"] = request.ForwardPolicy
	}

	if !dara.IsNil(request.ResourceGroupId) {
		body["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.Tag) {
		bodyFlat["Tag"] = request.Tag
	}

	body = dara.ToMap(body,
		openapiutil.Query(bodyFlat))
	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateEgressProxyRuleGroup"),
		Version:     dara.String("2026-07-15"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateEgressProxyRuleGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an egress rule group.
//
// Description:
//
// When you call this operation to create an egress rule group, take note of the following items:
//
// - You can create egress rules in batches by effective phase (PreDns, PreRequest, and PostResponse) while creating the rule group.
//
// - Within the same effective phase of a rule group, the priority of rules cannot be duplicated. The priority value ranges from 1 to 1000. A smaller value indicates a higher priority.
//
// - This operation is asynchronous. The system returns the ID of the created egress rule group, but the rule group is not yet created. The creation task is still running in the background. You can call GetEgressProxyRuleGroupAttribute to query the status of the egress rule group:
//
//   - If the egress rule group is in the **Provisioning*	- state, the rule group is being created.
//
//   - If the egress rule group is in the **Available*	- state, the rule group is created.
//
// @param request - CreateEgressProxyRuleGroupRequest
//
// @return CreateEgressProxyRuleGroupResponse
func (client *Client) CreateEgressProxyRuleGroup(request *CreateEgressProxyRuleGroupRequest) (_result *CreateEgressProxyRuleGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateEgressProxyRuleGroupResponse{}
	_body, _err := client.CreateEgressProxyRuleGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates multiple egress proxy rules.
//
// Description:
//
// When you call this operation to create multiple egress proxy rules in a specified egress rule group, note the following items:
//
// - Egress rules are created in groups based on the effective phase (PreDns, PreRequest, and PostResponse).
//
// - Within the same effective phase of the same egress rule group, rule priorities cannot be duplicated.
//
// - Valid values for the priority range from 1 to 1000. A smaller value indicates a higher priority.
//
// - This operation is asynchronous. The system returns the IDs of the created egress rules, but the rules are not yet created. The creation task is still running in the background. You can call GetEgressProxyRuleGroupAttribute to query the status of the egress rule group:
//
//   - If the egress rule group is in the **Provisioning*	- state, the rules are being created.
//
//   - If the egress rule group is in the **Available*	- state, the rules are created.
//
// @param request - CreateEgressProxyRulesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateEgressProxyRulesResponse
func (client *Client) CreateEgressProxyRulesWithOptions(request *CreateEgressProxyRulesRequest, runtime *dara.RuntimeOptions) (_result *CreateEgressProxyRulesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.DryRun) {
		body["DryRun"] = request.DryRun
	}

	if !dara.IsNil(request.EgressProxyRuleGroupId) {
		body["EgressProxyRuleGroupId"] = request.EgressProxyRuleGroupId
	}

	bodyFlat := map[string]interface{}{}
	if !dara.IsNil(request.EgressProxyRules) {
		bodyFlat["EgressProxyRules"] = request.EgressProxyRules
	}

	body = dara.ToMap(body,
		openapiutil.Query(bodyFlat))
	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateEgressProxyRules"),
		Version:     dara.String("2026-07-15"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateEgressProxyRulesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates multiple egress proxy rules.
//
// Description:
//
// When you call this operation to create multiple egress proxy rules in a specified egress rule group, note the following items:
//
// - Egress rules are created in groups based on the effective phase (PreDns, PreRequest, and PostResponse).
//
// - Within the same effective phase of the same egress rule group, rule priorities cannot be duplicated.
//
// - Valid values for the priority range from 1 to 1000. A smaller value indicates a higher priority.
//
// - This operation is asynchronous. The system returns the IDs of the created egress rules, but the rules are not yet created. The creation task is still running in the background. You can call GetEgressProxyRuleGroupAttribute to query the status of the egress rule group:
//
//   - If the egress rule group is in the **Provisioning*	- state, the rules are being created.
//
//   - If the egress rule group is in the **Available*	- state, the rules are created.
//
// @param request - CreateEgressProxyRulesRequest
//
// @return CreateEgressProxyRulesResponse
func (client *Client) CreateEgressProxyRules(request *CreateEgressProxyRulesRequest) (_result *CreateEgressProxyRulesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateEgressProxyRulesResponse{}
	_body, _err := client.CreateEgressProxyRulesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an egress configuration.
//
// @param request - DeleteEgressProxyConfigurationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteEgressProxyConfigurationResponse
func (client *Client) DeleteEgressProxyConfigurationWithOptions(request *DeleteEgressProxyConfigurationRequest, runtime *dara.RuntimeOptions) (_result *DeleteEgressProxyConfigurationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.DryRun) {
		body["DryRun"] = request.DryRun
	}

	if !dara.IsNil(request.EgressProxyConfigurationId) {
		body["EgressProxyConfigurationId"] = request.EgressProxyConfigurationId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteEgressProxyConfiguration"),
		Version:     dara.String("2026-07-15"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteEgressProxyConfigurationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an egress configuration.
//
// @param request - DeleteEgressProxyConfigurationRequest
//
// @return DeleteEgressProxyConfigurationResponse
func (client *Client) DeleteEgressProxyConfiguration(request *DeleteEgressProxyConfigurationRequest) (_result *DeleteEgressProxyConfigurationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteEgressProxyConfigurationResponse{}
	_body, _err := client.DeleteEgressProxyConfigurationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an egress proxy gateway instance.
//
// Description:
//
// ## Request description
//
// - `EgressProxyGatewayId` is a required parameter used to specify the instance ID of the egress proxy gateway to delete.
//
// - `ClientToken` is an optional parameter used to ensure the idempotence of the request.
//
// @param request - DeleteEgressProxyGatewayRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteEgressProxyGatewayResponse
func (client *Client) DeleteEgressProxyGatewayWithOptions(request *DeleteEgressProxyGatewayRequest, runtime *dara.RuntimeOptions) (_result *DeleteEgressProxyGatewayResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.DryRun) {
		body["DryRun"] = request.DryRun
	}

	if !dara.IsNil(request.EgressProxyGatewayId) {
		body["EgressProxyGatewayId"] = request.EgressProxyGatewayId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteEgressProxyGateway"),
		Version:     dara.String("2026-07-15"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteEgressProxyGatewayResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an egress proxy gateway instance.
//
// Description:
//
// ## Request description
//
// - `EgressProxyGatewayId` is a required parameter used to specify the instance ID of the egress proxy gateway to delete.
//
// - `ClientToken` is an optional parameter used to ensure the idempotence of the request.
//
// @param request - DeleteEgressProxyGatewayRequest
//
// @return DeleteEgressProxyGatewayResponse
func (client *Client) DeleteEgressProxyGateway(request *DeleteEgressProxyGatewayRequest) (_result *DeleteEgressProxyGatewayResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteEgressProxyGatewayResponse{}
	_body, _err := client.DeleteEgressProxyGatewayWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an egress proxy IP address pool.
//
// Description:
//
// ## Request description
//
// - **EgressProxyIpPoolId*	- is a required parameter. You must specify the ID of the egress proxy IP address pool to delete.
//
// - **ClientToken*	- is an optional parameter used to ensure the idempotence of the request.
//
// - **DryRun*	- is an optional parameter. Default value: `false`. If you set this parameter to `true`, the system only prechecks the request without actually performing the delete operation.
//
// @param request - DeleteEgressProxyIpPoolRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteEgressProxyIpPoolResponse
func (client *Client) DeleteEgressProxyIpPoolWithOptions(request *DeleteEgressProxyIpPoolRequest, runtime *dara.RuntimeOptions) (_result *DeleteEgressProxyIpPoolResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.DryRun) {
		body["DryRun"] = request.DryRun
	}

	if !dara.IsNil(request.EgressProxyIpPoolId) {
		body["EgressProxyIpPoolId"] = request.EgressProxyIpPoolId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteEgressProxyIpPool"),
		Version:     dara.String("2026-07-15"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteEgressProxyIpPoolResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an egress proxy IP address pool.
//
// Description:
//
// ## Request description
//
// - **EgressProxyIpPoolId*	- is a required parameter. You must specify the ID of the egress proxy IP address pool to delete.
//
// - **ClientToken*	- is an optional parameter used to ensure the idempotence of the request.
//
// - **DryRun*	- is an optional parameter. Default value: `false`. If you set this parameter to `true`, the system only prechecks the request without actually performing the delete operation.
//
// @param request - DeleteEgressProxyIpPoolRequest
//
// @return DeleteEgressProxyIpPoolResponse
func (client *Client) DeleteEgressProxyIpPool(request *DeleteEgressProxyIpPoolRequest) (_result *DeleteEgressProxyIpPoolResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteEgressProxyIpPoolResponse{}
	_body, _err := client.DeleteEgressProxyIpPoolWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an egress rule group.
//
// @param request - DeleteEgressProxyRuleGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteEgressProxyRuleGroupResponse
func (client *Client) DeleteEgressProxyRuleGroupWithOptions(request *DeleteEgressProxyRuleGroupRequest, runtime *dara.RuntimeOptions) (_result *DeleteEgressProxyRuleGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.DryRun) {
		body["DryRun"] = request.DryRun
	}

	if !dara.IsNil(request.EgressProxyRuleGroupId) {
		body["EgressProxyRuleGroupId"] = request.EgressProxyRuleGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteEgressProxyRuleGroup"),
		Version:     dara.String("2026-07-15"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteEgressProxyRuleGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an egress rule group.
//
// @param request - DeleteEgressProxyRuleGroupRequest
//
// @return DeleteEgressProxyRuleGroupResponse
func (client *Client) DeleteEgressProxyRuleGroup(request *DeleteEgressProxyRuleGroupRequest) (_result *DeleteEgressProxyRuleGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteEgressProxyRuleGroupResponse{}
	_body, _err := client.DeleteEgressProxyRuleGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes egress proxy rules in batches.
//
// @param request - DeleteEgressProxyRulesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteEgressProxyRulesResponse
func (client *Client) DeleteEgressProxyRulesWithOptions(request *DeleteEgressProxyRulesRequest, runtime *dara.RuntimeOptions) (_result *DeleteEgressProxyRulesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.DryRun) {
		body["DryRun"] = request.DryRun
	}

	if !dara.IsNil(request.EgressProxyRuleGroupId) {
		body["EgressProxyRuleGroupId"] = request.EgressProxyRuleGroupId
	}

	bodyFlat := map[string]interface{}{}
	if !dara.IsNil(request.EgressProxyRuleIds) {
		bodyFlat["EgressProxyRuleIds"] = request.EgressProxyRuleIds
	}

	body = dara.ToMap(body,
		openapiutil.Query(bodyFlat))
	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteEgressProxyRules"),
		Version:     dara.String("2026-07-15"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteEgressProxyRulesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes egress proxy rules in batches.
//
// @param request - DeleteEgressProxyRulesRequest
//
// @return DeleteEgressProxyRulesResponse
func (client *Client) DeleteEgressProxyRules(request *DeleteEgressProxyRulesRequest) (_result *DeleteEgressProxyRulesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteEgressProxyRulesResponse{}
	_body, _err := client.DeleteEgressProxyRulesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the available regions.
//
// @param request - DescribeRegionsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeRegionsResponse
func (client *Client) DescribeRegionsWithOptions(request *DescribeRegionsRequest, runtime *dara.RuntimeOptions) (_result *DescribeRegionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.AcceptLanguage) {
		body["AcceptLanguage"] = request.AcceptLanguage
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeRegions"),
		Version:     dara.String("2026-07-15"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeRegionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the available regions.
//
// @param request - DescribeRegionsRequest
//
// @return DescribeRegionsResponse
func (client *Client) DescribeRegions(request *DescribeRegionsRequest) (_result *DescribeRegionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeRegionsResponse{}
	_body, _err := client.DescribeRegionsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries zones.
//
// @param request - DescribeZonesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeZonesResponse
func (client *Client) DescribeZonesWithOptions(request *DescribeZonesRequest, runtime *dara.RuntimeOptions) (_result *DescribeZonesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.AcceptLanguage) {
		body["AcceptLanguage"] = request.AcceptLanguage
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeZones"),
		Version:     dara.String("2026-07-15"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeZonesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries zones.
//
// @param request - DescribeZonesRequest
//
// @return DescribeZonesResponse
func (client *Client) DescribeZones(request *DescribeZonesRequest) (_result *DescribeZonesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeZonesResponse{}
	_body, _err := client.DescribeZonesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disassociates egress proxy rule groups from an egress proxy configuration.
//
// Description:
//
// When you call this operation to disassociate egress proxy rule groups from an egress proxy configuration, take note of the following items:
//
// - This operation disassociates one or more egress proxy rule groups from a specified egress proxy configuration. After the disassociation, these egress proxy rule groups no longer take effect in the egress proxy configuration.
//
// - The **DetachEgressProxyRuleGroupsFromConfiguration*	- operation is asynchronous. After you send a request, the system returns a response, but the egress proxy rule groups are not immediately disassociated. The disassociation task is still running in the background. You can call the GetEgressProxyConfigurationAttribute operation to query the status of the egress proxy configuration:
//
//   - If the egress proxy configuration is in the **Configuring*	- state, the configuration is being updated.
//
//   - If the egress proxy configuration is in the **Available*	- state, the disassociation is successful.
//
// @param request - DetachEgressProxyRuleGroupsFromConfigurationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DetachEgressProxyRuleGroupsFromConfigurationResponse
func (client *Client) DetachEgressProxyRuleGroupsFromConfigurationWithOptions(request *DetachEgressProxyRuleGroupsFromConfigurationRequest, runtime *dara.RuntimeOptions) (_result *DetachEgressProxyRuleGroupsFromConfigurationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.DryRun) {
		body["DryRun"] = request.DryRun
	}

	if !dara.IsNil(request.EgressProxyConfigurationId) {
		body["EgressProxyConfigurationId"] = request.EgressProxyConfigurationId
	}

	bodyFlat := map[string]interface{}{}
	if !dara.IsNil(request.EgressProxyRuleGroupIds) {
		bodyFlat["EgressProxyRuleGroupIds"] = request.EgressProxyRuleGroupIds
	}

	body = dara.ToMap(body,
		openapiutil.Query(bodyFlat))
	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DetachEgressProxyRuleGroupsFromConfiguration"),
		Version:     dara.String("2026-07-15"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DetachEgressProxyRuleGroupsFromConfigurationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disassociates egress proxy rule groups from an egress proxy configuration.
//
// Description:
//
// When you call this operation to disassociate egress proxy rule groups from an egress proxy configuration, take note of the following items:
//
// - This operation disassociates one or more egress proxy rule groups from a specified egress proxy configuration. After the disassociation, these egress proxy rule groups no longer take effect in the egress proxy configuration.
//
// - The **DetachEgressProxyRuleGroupsFromConfiguration*	- operation is asynchronous. After you send a request, the system returns a response, but the egress proxy rule groups are not immediately disassociated. The disassociation task is still running in the background. You can call the GetEgressProxyConfigurationAttribute operation to query the status of the egress proxy configuration:
//
//   - If the egress proxy configuration is in the **Configuring*	- state, the configuration is being updated.
//
//   - If the egress proxy configuration is in the **Available*	- state, the disassociation is successful.
//
// @param request - DetachEgressProxyRuleGroupsFromConfigurationRequest
//
// @return DetachEgressProxyRuleGroupsFromConfigurationResponse
func (client *Client) DetachEgressProxyRuleGroupsFromConfiguration(request *DetachEgressProxyRuleGroupsFromConfigurationRequest) (_result *DetachEgressProxyRuleGroupsFromConfigurationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DetachEgressProxyRuleGroupsFromConfigurationResponse{}
	_body, _err := client.DetachEgressProxyRuleGroupsFromConfigurationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of an egress proxy configuration.
//
// Description:
//
// *GetEgressProxyConfigurationAttribute*	- is a synchronous API operation. After you call this operation, it returns the details of the specified egress proxy configuration in real time.
//
// You can determine the current status of the egress proxy configuration based on the returned **Status*	- parameter. For example, **Provisioning*	- indicates that the configuration is being created, and **Available*	- indicates that the configuration is created and available.
//
// @param request - GetEgressProxyConfigurationAttributeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetEgressProxyConfigurationAttributeResponse
func (client *Client) GetEgressProxyConfigurationAttributeWithOptions(request *GetEgressProxyConfigurationAttributeRequest, runtime *dara.RuntimeOptions) (_result *GetEgressProxyConfigurationAttributeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.EgressProxyConfigurationId) {
		body["EgressProxyConfigurationId"] = request.EgressProxyConfigurationId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetEgressProxyConfigurationAttribute"),
		Version:     dara.String("2026-07-15"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetEgressProxyConfigurationAttributeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of an egress proxy configuration.
//
// Description:
//
// *GetEgressProxyConfigurationAttribute*	- is a synchronous API operation. After you call this operation, it returns the details of the specified egress proxy configuration in real time.
//
// You can determine the current status of the egress proxy configuration based on the returned **Status*	- parameter. For example, **Provisioning*	- indicates that the configuration is being created, and **Available*	- indicates that the configuration is created and available.
//
// @param request - GetEgressProxyConfigurationAttributeRequest
//
// @return GetEgressProxyConfigurationAttributeResponse
func (client *Client) GetEgressProxyConfigurationAttribute(request *GetEgressProxyConfigurationAttributeRequest) (_result *GetEgressProxyConfigurationAttributeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetEgressProxyConfigurationAttributeResponse{}
	_body, _err := client.GetEgressProxyConfigurationAttributeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of an egress proxy gateway instance.
//
// Description:
//
// *GetEgressProxyGatewayAttribute*	- is a synchronous operation that returns the current attributes of the egress proxy gateway in real time.
//
// You can determine the current status of the egress proxy gateway based on the returned **Status*	- value. For example, **Provisioning*	- indicates that the gateway is being created, **Active*	- indicates that the gateway is running, **Configuring*	- indicates that the gateway configuration is being changed, and **Inactive*	- indicates that the gateway is stopped.
//
// @param request - GetEgressProxyGatewayAttributeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetEgressProxyGatewayAttributeResponse
func (client *Client) GetEgressProxyGatewayAttributeWithOptions(request *GetEgressProxyGatewayAttributeRequest, runtime *dara.RuntimeOptions) (_result *GetEgressProxyGatewayAttributeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.EgressProxyGatewayId) {
		body["EgressProxyGatewayId"] = request.EgressProxyGatewayId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetEgressProxyGatewayAttribute"),
		Version:     dara.String("2026-07-15"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetEgressProxyGatewayAttributeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of an egress proxy gateway instance.
//
// Description:
//
// *GetEgressProxyGatewayAttribute*	- is a synchronous operation that returns the current attributes of the egress proxy gateway in real time.
//
// You can determine the current status of the egress proxy gateway based on the returned **Status*	- value. For example, **Provisioning*	- indicates that the gateway is being created, **Active*	- indicates that the gateway is running, **Configuring*	- indicates that the gateway configuration is being changed, and **Inactive*	- indicates that the gateway is stopped.
//
// @param request - GetEgressProxyGatewayAttributeRequest
//
// @return GetEgressProxyGatewayAttributeResponse
func (client *Client) GetEgressProxyGatewayAttribute(request *GetEgressProxyGatewayAttributeRequest) (_result *GetEgressProxyGatewayAttributeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetEgressProxyGatewayAttributeResponse{}
	_body, _err := client.GetEgressProxyGatewayAttributeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of an egress proxy IP pool.
//
// Description:
//
// *GetEgressProxyIpPoolAttribute*	- is a synchronous API operation that returns the current attribute information of the egress proxy IP pool in real time after it is called.
//
// You can determine the current status of the egress proxy IP pool based on the returned **Status*	- parameter. For example, **Provisioning*	- indicates that the pool is being created, **Available*	- indicates that the pool is available, and **Configuring*	- indicates that the pool is being reconfigured.
//
// @param request - GetEgressProxyIpPoolAttributeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetEgressProxyIpPoolAttributeResponse
func (client *Client) GetEgressProxyIpPoolAttributeWithOptions(request *GetEgressProxyIpPoolAttributeRequest, runtime *dara.RuntimeOptions) (_result *GetEgressProxyIpPoolAttributeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.EgressProxyIpPoolId) {
		body["EgressProxyIpPoolId"] = request.EgressProxyIpPoolId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetEgressProxyIpPoolAttribute"),
		Version:     dara.String("2026-07-15"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetEgressProxyIpPoolAttributeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of an egress proxy IP pool.
//
// Description:
//
// *GetEgressProxyIpPoolAttribute*	- is a synchronous API operation that returns the current attribute information of the egress proxy IP pool in real time after it is called.
//
// You can determine the current status of the egress proxy IP pool based on the returned **Status*	- parameter. For example, **Provisioning*	- indicates that the pool is being created, **Available*	- indicates that the pool is available, and **Configuring*	- indicates that the pool is being reconfigured.
//
// @param request - GetEgressProxyIpPoolAttributeRequest
//
// @return GetEgressProxyIpPoolAttributeResponse
func (client *Client) GetEgressProxyIpPoolAttribute(request *GetEgressProxyIpPoolAttributeRequest) (_result *GetEgressProxyIpPoolAttributeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetEgressProxyIpPoolAttributeResponse{}
	_body, _err := client.GetEgressProxyIpPoolAttributeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of an egress proxy rule group.
//
// Description:
//
// *GetEgressProxyRuleGroupAttribute*	- is a synchronous operation that returns the current attributes of an egress proxy rule group in real time.
//
// The list of egress rules is grouped by effective stage. Rules within the same stage are sorted in ascending order of priority.
//
// @param request - GetEgressProxyRuleGroupAttributeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetEgressProxyRuleGroupAttributeResponse
func (client *Client) GetEgressProxyRuleGroupAttributeWithOptions(request *GetEgressProxyRuleGroupAttributeRequest, runtime *dara.RuntimeOptions) (_result *GetEgressProxyRuleGroupAttributeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.EgressProxyRuleGroupId) {
		body["EgressProxyRuleGroupId"] = request.EgressProxyRuleGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetEgressProxyRuleGroupAttribute"),
		Version:     dara.String("2026-07-15"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetEgressProxyRuleGroupAttributeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of an egress proxy rule group.
//
// Description:
//
// *GetEgressProxyRuleGroupAttribute*	- is a synchronous operation that returns the current attributes of an egress proxy rule group in real time.
//
// The list of egress rules is grouped by effective stage. Rules within the same stage are sorted in ascending order of priority.
//
// @param request - GetEgressProxyRuleGroupAttributeRequest
//
// @return GetEgressProxyRuleGroupAttributeResponse
func (client *Client) GetEgressProxyRuleGroupAttribute(request *GetEgressProxyRuleGroupAttributeRequest) (_result *GetEgressProxyRuleGroupAttributeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetEgressProxyRuleGroupAttributeResponse{}
	_body, _err := client.GetEgressProxyRuleGroupAttributeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries egress proxy configurations.
//
// Description:
//
// *ListEgressProxyConfigurations*	- is a synchronous operation that returns a list of egress proxy configurations that meet the specified conditions in real time. The results are paginated by using **MaxResults*	- and **NextToken**:
//
// - If **NextToken*	- is empty, all data has been returned.
//
// - If **NextToken*	- has a value, you can use it as the **NextToken*	- parameter in the next call to continue the query.
//
// @param request - ListEgressProxyConfigurationsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListEgressProxyConfigurationsResponse
func (client *Client) ListEgressProxyConfigurationsWithOptions(request *ListEgressProxyConfigurationsRequest, runtime *dara.RuntimeOptions) (_result *ListEgressProxyConfigurationsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	bodyFlat := map[string]interface{}{}
	if !dara.IsNil(request.EgressProxyConfigurationIds) {
		bodyFlat["EgressProxyConfigurationIds"] = request.EgressProxyConfigurationIds
	}

	if !dara.IsNil(request.EgressProxyConfigurationNames) {
		bodyFlat["EgressProxyConfigurationNames"] = request.EgressProxyConfigurationNames
	}

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.ResourceGroupId) {
		body["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.Skip) {
		body["Skip"] = request.Skip
	}

	if !dara.IsNil(request.Status) {
		body["Status"] = request.Status
	}

	if !dara.IsNil(request.Tag) {
		bodyFlat["Tag"] = request.Tag
	}

	body = dara.ToMap(body,
		openapiutil.Query(bodyFlat))
	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListEgressProxyConfigurations"),
		Version:     dara.String("2026-07-15"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListEgressProxyConfigurationsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries egress proxy configurations.
//
// Description:
//
// *ListEgressProxyConfigurations*	- is a synchronous operation that returns a list of egress proxy configurations that meet the specified conditions in real time. The results are paginated by using **MaxResults*	- and **NextToken**:
//
// - If **NextToken*	- is empty, all data has been returned.
//
// - If **NextToken*	- has a value, you can use it as the **NextToken*	- parameter in the next call to continue the query.
//
// @param request - ListEgressProxyConfigurationsRequest
//
// @return ListEgressProxyConfigurationsResponse
func (client *Client) ListEgressProxyConfigurations(request *ListEgressProxyConfigurationsRequest) (_result *ListEgressProxyConfigurationsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListEgressProxyConfigurationsResponse{}
	_body, _err := client.ListEgressProxyConfigurationsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries egress proxy gateway instances.
//
// Description:
//
// You can invoke this API operation to perform a paged query on egress proxy gateway instances in a specified region and return the basic information of each instance.
//
// You can perform a filtered query based on conditional parameters such as the egress proxy gateway instance ID, name, VPC, status, associated egress proxy configuration, resource group, or label.
//
// **ListEgressProxyGateways*	- is a synchronization operation. After you invoke the operation, it returns a list of egress proxy gateway instances that meet the specified conditions in real-time. The results support paging through **MaxResults*	- and **NextToken**:
//
// - If **NextToken*	- is empty, all data is returned.
//
// - If **NextToken*	- has a value, you can use it as the **NextToken*	- parameter the next time you invoke the operation to continue the paged query.
//
// @param request - ListEgressProxyGatewaysRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListEgressProxyGatewaysResponse
func (client *Client) ListEgressProxyGatewaysWithOptions(request *ListEgressProxyGatewaysRequest, runtime *dara.RuntimeOptions) (_result *ListEgressProxyGatewaysResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	bodyFlat := map[string]interface{}{}
	if !dara.IsNil(request.EgressProxyConfigurationIds) {
		bodyFlat["EgressProxyConfigurationIds"] = request.EgressProxyConfigurationIds
	}

	if !dara.IsNil(request.EgressProxyGatewayIds) {
		bodyFlat["EgressProxyGatewayIds"] = request.EgressProxyGatewayIds
	}

	if !dara.IsNil(request.EgressProxyGatewayNames) {
		bodyFlat["EgressProxyGatewayNames"] = request.EgressProxyGatewayNames
	}

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.ResourceGroupId) {
		body["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.Skip) {
		body["Skip"] = request.Skip
	}

	if !dara.IsNil(request.Status) {
		body["Status"] = request.Status
	}

	if !dara.IsNil(request.Tag) {
		bodyFlat["Tag"] = request.Tag
	}

	if !dara.IsNil(request.VpcIds) {
		bodyFlat["VpcIds"] = request.VpcIds
	}

	body = dara.ToMap(body,
		openapiutil.Query(bodyFlat))
	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListEgressProxyGateways"),
		Version:     dara.String("2026-07-15"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListEgressProxyGatewaysResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries egress proxy gateway instances.
//
// Description:
//
// You can invoke this API operation to perform a paged query on egress proxy gateway instances in a specified region and return the basic information of each instance.
//
// You can perform a filtered query based on conditional parameters such as the egress proxy gateway instance ID, name, VPC, status, associated egress proxy configuration, resource group, or label.
//
// **ListEgressProxyGateways*	- is a synchronization operation. After you invoke the operation, it returns a list of egress proxy gateway instances that meet the specified conditions in real-time. The results support paging through **MaxResults*	- and **NextToken**:
//
// - If **NextToken*	- is empty, all data is returned.
//
// - If **NextToken*	- has a value, you can use it as the **NextToken*	- parameter the next time you invoke the operation to continue the paged query.
//
// @param request - ListEgressProxyGatewaysRequest
//
// @return ListEgressProxyGatewaysResponse
func (client *Client) ListEgressProxyGateways(request *ListEgressProxyGatewaysRequest) (_result *ListEgressProxyGatewaysResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListEgressProxyGatewaysResponse{}
	_body, _err := client.ListEgressProxyGatewaysWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries egress proxy IP pools.
//
// Description:
//
// Invokes this API operation to perform a paged query of egress proxy IP pools.
//
// You can filter the query results by egress proxy gateway ID, egress proxy IP pool ID, egress proxy IP pool name, status, or tag.
//
// **ListEgressProxyIpPools*	- is a synchronous API operation that returns a list of egress proxy IP pools that meet the specified conditions in real time after you invoke it. The response is paginated by using **MaxResults*	- and **NextToken**:
//
// - If **NextToken*	- is empty, all data has been returned.
//
// - If **NextToken*	- has a value, you can use it as the **NextToken*	- parameter in the next invocation to continue the paged query.
//
// @param request - ListEgressProxyIpPoolsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListEgressProxyIpPoolsResponse
func (client *Client) ListEgressProxyIpPoolsWithOptions(request *ListEgressProxyIpPoolsRequest, runtime *dara.RuntimeOptions) (_result *ListEgressProxyIpPoolsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	bodyFlat := map[string]interface{}{}
	if !dara.IsNil(request.EgressProxyGatewayIds) {
		bodyFlat["EgressProxyGatewayIds"] = request.EgressProxyGatewayIds
	}

	if !dara.IsNil(request.EgressProxyIpPoolIds) {
		bodyFlat["EgressProxyIpPoolIds"] = request.EgressProxyIpPoolIds
	}

	if !dara.IsNil(request.EgressProxyIpPoolNames) {
		bodyFlat["EgressProxyIpPoolNames"] = request.EgressProxyIpPoolNames
	}

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.Skip) {
		body["Skip"] = request.Skip
	}

	if !dara.IsNil(request.Status) {
		body["Status"] = request.Status
	}

	if !dara.IsNil(request.Tag) {
		bodyFlat["Tag"] = request.Tag
	}

	body = dara.ToMap(body,
		openapiutil.Query(bodyFlat))
	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListEgressProxyIpPools"),
		Version:     dara.String("2026-07-15"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListEgressProxyIpPoolsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries egress proxy IP pools.
//
// Description:
//
// Invokes this API operation to perform a paged query of egress proxy IP pools.
//
// You can filter the query results by egress proxy gateway ID, egress proxy IP pool ID, egress proxy IP pool name, status, or tag.
//
// **ListEgressProxyIpPools*	- is a synchronous API operation that returns a list of egress proxy IP pools that meet the specified conditions in real time after you invoke it. The response is paginated by using **MaxResults*	- and **NextToken**:
//
// - If **NextToken*	- is empty, all data has been returned.
//
// - If **NextToken*	- has a value, you can use it as the **NextToken*	- parameter in the next invocation to continue the paged query.
//
// @param request - ListEgressProxyIpPoolsRequest
//
// @return ListEgressProxyIpPoolsResponse
func (client *Client) ListEgressProxyIpPools(request *ListEgressProxyIpPoolsRequest) (_result *ListEgressProxyIpPoolsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListEgressProxyIpPoolsResponse{}
	_body, _err := client.ListEgressProxyIpPoolsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries egress proxy rule groups.
//
// Description:
//
// Calls this API operation to query egress proxy rule groups in a specified region by page.
//
// You can filter the query results by egress proxy rule group ID, name, status, resource group, or tag.
//
// **ListEgressProxyRuleGroups*	- is a synchronous API operation that returns the list of egress proxy rule groups that meet the conditions in real time. The returned results are paginated by using **MaxResults*	- and **NextToken**:
//
// - If **NextToken*	- is empty, all data has been returned.
//
// - If **NextToken*	- has a value, you can use it as the **NextToken*	- for the next call to continue the query.
//
// @param request - ListEgressProxyRuleGroupsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListEgressProxyRuleGroupsResponse
func (client *Client) ListEgressProxyRuleGroupsWithOptions(request *ListEgressProxyRuleGroupsRequest, runtime *dara.RuntimeOptions) (_result *ListEgressProxyRuleGroupsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	bodyFlat := map[string]interface{}{}
	if !dara.IsNil(request.EgressProxyRuleGroupIds) {
		bodyFlat["EgressProxyRuleGroupIds"] = request.EgressProxyRuleGroupIds
	}

	if !dara.IsNil(request.EgressProxyRuleGroupNames) {
		bodyFlat["EgressProxyRuleGroupNames"] = request.EgressProxyRuleGroupNames
	}

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.ResourceGroupId) {
		body["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.Skip) {
		body["Skip"] = request.Skip
	}

	if !dara.IsNil(request.Status) {
		body["Status"] = request.Status
	}

	if !dara.IsNil(request.Tag) {
		bodyFlat["Tag"] = request.Tag
	}

	body = dara.ToMap(body,
		openapiutil.Query(bodyFlat))
	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListEgressProxyRuleGroups"),
		Version:     dara.String("2026-07-15"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListEgressProxyRuleGroupsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries egress proxy rule groups.
//
// Description:
//
// Calls this API operation to query egress proxy rule groups in a specified region by page.
//
// You can filter the query results by egress proxy rule group ID, name, status, resource group, or tag.
//
// **ListEgressProxyRuleGroups*	- is a synchronous API operation that returns the list of egress proxy rule groups that meet the conditions in real time. The returned results are paginated by using **MaxResults*	- and **NextToken**:
//
// - If **NextToken*	- is empty, all data has been returned.
//
// - If **NextToken*	- has a value, you can use it as the **NextToken*	- for the next call to continue the query.
//
// @param request - ListEgressProxyRuleGroupsRequest
//
// @return ListEgressProxyRuleGroupsResponse
func (client *Client) ListEgressProxyRuleGroups(request *ListEgressProxyRuleGroupsRequest) (_result *ListEgressProxyRuleGroupsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListEgressProxyRuleGroupsResponse{}
	_body, _err := client.ListEgressProxyRuleGroupsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the tags associated with the specified resources.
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
	body := map[string]interface{}{}
	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	bodyFlat := map[string]interface{}{}
	if !dara.IsNil(request.ResourceId) {
		bodyFlat["ResourceId"] = request.ResourceId
	}

	if !dara.IsNil(request.ResourceType) {
		body["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.Tag) {
		bodyFlat["Tag"] = request.Tag
	}

	body = dara.ToMap(body,
		openapiutil.Query(bodyFlat))
	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListTagResources"),
		Version:     dara.String("2026-07-15"),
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
// Queries the tags associated with the specified resources.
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
// Modifies the resource group of a resource.
//
// Description:
//
// Moves a resource to another resource group. After the resource is moved, it belongs to the new resource group. For valid values of ResourceType, see the parameter description.
//
// @param request - MoveResourceGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return MoveResourceGroupResponse
func (client *Client) MoveResourceGroupWithOptions(request *MoveResourceGroupRequest, runtime *dara.RuntimeOptions) (_result *MoveResourceGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.DryRun) {
		body["DryRun"] = request.DryRun
	}

	if !dara.IsNil(request.NewResourceGroupId) {
		body["NewResourceGroupId"] = request.NewResourceGroupId
	}

	if !dara.IsNil(request.ResourceId) {
		body["ResourceId"] = request.ResourceId
	}

	if !dara.IsNil(request.ResourceType) {
		body["ResourceType"] = request.ResourceType
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("MoveResourceGroup"),
		Version:     dara.String("2026-07-15"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &MoveResourceGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the resource group of a resource.
//
// Description:
//
// Moves a resource to another resource group. After the resource is moved, it belongs to the new resource group. For valid values of ResourceType, see the parameter description.
//
// @param request - MoveResourceGroupRequest
//
// @return MoveResourceGroupResponse
func (client *Client) MoveResourceGroup(request *MoveResourceGroupRequest) (_result *MoveResourceGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &MoveResourceGroupResponse{}
	_body, _err := client.MoveResourceGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Removes IP addresses from an egress proxy IP address pool.
//
// Description:
//
// When you call this operation to remove IP addresses from an egress proxy IP address pool, take note of the following items:
//
// - You can remove IP addresses only when the egress proxy IP address pool is in the **Available*	- state.
//
// - The type of the addresses to be removed must match the address type (AddressType) of the IPAM pool:
//
//   - If the IPAM pool uses private endpoints (Intranet), specify the private network IPv4 addresses to be removed by using PrivateIpv4Address.
//
//   - If the IPAM pool uses public IP addresses (Internet), specify the elastic IP addresses (EIPs) to be removed by using EipAllocationId.
//
// - The addresses to be removed must already exist in the IP address pool. You cannot specify the same address multiple times in a single request.
//
// - At least one IP address must be retained in each zone. You cannot remove all addresses in a zone.
//
// - The **RemoveIpAddressesFromEgressProxyIpPool*	- operation is asynchronous. After the operation is called, the addresses are not immediately removed, and the removal task is still running in the background. You can call **GetEgressProxyIpPoolAttribute*	- to query the status of the egress proxy IP address pool:
//
//   - If the egress proxy IP address pool is in the **Configuring*	- state, the configuration is being changed.
//
//   - If the egress proxy IP address pool is in the **Available*	- state, the addresses are removed.
//
// @param request - RemoveIpAddressesFromEgressProxyIpPoolRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RemoveIpAddressesFromEgressProxyIpPoolResponse
func (client *Client) RemoveIpAddressesFromEgressProxyIpPoolWithOptions(request *RemoveIpAddressesFromEgressProxyIpPoolRequest, runtime *dara.RuntimeOptions) (_result *RemoveIpAddressesFromEgressProxyIpPoolResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.DryRun) {
		body["DryRun"] = request.DryRun
	}

	if !dara.IsNil(request.EgressProxyIpPoolId) {
		body["EgressProxyIpPoolId"] = request.EgressProxyIpPoolId
	}

	bodyFlat := map[string]interface{}{}
	if !dara.IsNil(request.ZoneMappings) {
		bodyFlat["ZoneMappings"] = request.ZoneMappings
	}

	body = dara.ToMap(body,
		openapiutil.Query(bodyFlat))
	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RemoveIpAddressesFromEgressProxyIpPool"),
		Version:     dara.String("2026-07-15"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RemoveIpAddressesFromEgressProxyIpPoolResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Removes IP addresses from an egress proxy IP address pool.
//
// Description:
//
// When you call this operation to remove IP addresses from an egress proxy IP address pool, take note of the following items:
//
// - You can remove IP addresses only when the egress proxy IP address pool is in the **Available*	- state.
//
// - The type of the addresses to be removed must match the address type (AddressType) of the IPAM pool:
//
//   - If the IPAM pool uses private endpoints (Intranet), specify the private network IPv4 addresses to be removed by using PrivateIpv4Address.
//
//   - If the IPAM pool uses public IP addresses (Internet), specify the elastic IP addresses (EIPs) to be removed by using EipAllocationId.
//
// - The addresses to be removed must already exist in the IP address pool. You cannot specify the same address multiple times in a single request.
//
// - At least one IP address must be retained in each zone. You cannot remove all addresses in a zone.
//
// - The **RemoveIpAddressesFromEgressProxyIpPool*	- operation is asynchronous. After the operation is called, the addresses are not immediately removed, and the removal task is still running in the background. You can call **GetEgressProxyIpPoolAttribute*	- to query the status of the egress proxy IP address pool:
//
//   - If the egress proxy IP address pool is in the **Configuring*	- state, the configuration is being changed.
//
//   - If the egress proxy IP address pool is in the **Available*	- state, the addresses are removed.
//
// @param request - RemoveIpAddressesFromEgressProxyIpPoolRequest
//
// @return RemoveIpAddressesFromEgressProxyIpPoolResponse
func (client *Client) RemoveIpAddressesFromEgressProxyIpPool(request *RemoveIpAddressesFromEgressProxyIpPoolRequest) (_result *RemoveIpAddressesFromEgressProxyIpPoolResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RemoveIpAddressesFromEgressProxyIpPoolResponse{}
	_body, _err := client.RemoveIpAddressesFromEgressProxyIpPoolWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates and attaches tags to the specified resources.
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
	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.DryRun) {
		body["DryRun"] = request.DryRun
	}

	bodyFlat := map[string]interface{}{}
	if !dara.IsNil(request.ResourceId) {
		bodyFlat["ResourceId"] = request.ResourceId
	}

	if !dara.IsNil(request.ResourceType) {
		body["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.Tag) {
		bodyFlat["Tag"] = request.Tag
	}

	body = dara.ToMap(body,
		openapiutil.Query(bodyFlat))
	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("TagResources"),
		Version:     dara.String("2026-07-15"),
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
// Creates and attaches tags to the specified resources.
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
// Removes tags from the specified resources.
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
	body := map[string]interface{}{}
	if !dara.IsNil(request.All) {
		body["All"] = request.All
	}

	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.DryRun) {
		body["DryRun"] = request.DryRun
	}

	bodyFlat := map[string]interface{}{}
	if !dara.IsNil(request.ResourceId) {
		bodyFlat["ResourceId"] = request.ResourceId
	}

	if !dara.IsNil(request.ResourceType) {
		body["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.TagKey) {
		bodyFlat["TagKey"] = request.TagKey
	}

	body = dara.ToMap(body,
		openapiutil.Query(bodyFlat))
	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UntagResources"),
		Version:     dara.String("2026-07-15"),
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
// Removes tags from the specified resources.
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
// Updates the attributes of an egress proxy configuration.
//
// Description:
//
// When you call this operation to update an egress proxy configuration, note the following items:
//
// - The **UpdateEgressProxyConfigurationAttribute*	- operation is asynchronous. After the system returns a response, the configuration attributes are not yet updated, and the update task is still running in the background. You can call GetEgressProxyConfigurationAttribute to query the status of the egress proxy configuration:
//
//   - If the egress proxy configuration is in the **Configuring*	- state, the configuration is being updated.
//
//   - If the egress proxy configuration is in the **Available*	- state, the configuration is updated.
//
// @param request - UpdateEgressProxyConfigurationAttributeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateEgressProxyConfigurationAttributeResponse
func (client *Client) UpdateEgressProxyConfigurationAttributeWithOptions(request *UpdateEgressProxyConfigurationAttributeRequest, runtime *dara.RuntimeOptions) (_result *UpdateEgressProxyConfigurationAttributeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	bodyFlat := map[string]interface{}{}
	if !dara.IsNil(request.DefaultRulePhaseActions) {
		bodyFlat["DefaultRulePhaseActions"] = request.DefaultRulePhaseActions
	}

	if !dara.IsNil(request.Description) {
		body["Description"] = request.Description
	}

	if !dara.IsNil(request.DryRun) {
		body["DryRun"] = request.DryRun
	}

	if !dara.IsNil(request.EgressProxyConfigurationId) {
		body["EgressProxyConfigurationId"] = request.EgressProxyConfigurationId
	}

	if !dara.IsNil(request.EgressProxyConfigurationName) {
		body["EgressProxyConfigurationName"] = request.EgressProxyConfigurationName
	}

	if !dara.IsNil(request.EgressProxyRuleGroups) {
		bodyFlat["EgressProxyRuleGroups"] = request.EgressProxyRuleGroups
	}

	body = dara.ToMap(body,
		openapiutil.Query(bodyFlat))
	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateEgressProxyConfigurationAttribute"),
		Version:     dara.String("2026-07-15"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateEgressProxyConfigurationAttributeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the attributes of an egress proxy configuration.
//
// Description:
//
// When you call this operation to update an egress proxy configuration, note the following items:
//
// - The **UpdateEgressProxyConfigurationAttribute*	- operation is asynchronous. After the system returns a response, the configuration attributes are not yet updated, and the update task is still running in the background. You can call GetEgressProxyConfigurationAttribute to query the status of the egress proxy configuration:
//
//   - If the egress proxy configuration is in the **Configuring*	- state, the configuration is being updated.
//
//   - If the egress proxy configuration is in the **Available*	- state, the configuration is updated.
//
// @param request - UpdateEgressProxyConfigurationAttributeRequest
//
// @return UpdateEgressProxyConfigurationAttributeResponse
func (client *Client) UpdateEgressProxyConfigurationAttribute(request *UpdateEgressProxyConfigurationAttributeRequest) (_result *UpdateEgressProxyConfigurationAttributeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateEgressProxyConfigurationAttributeResponse{}
	_body, _err := client.UpdateEgressProxyConfigurationAttributeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the attributes of an egress proxy gateway instance.
//
// Description:
//
// The **UpdateEgressProxyGatewayAttribute*	- operation is asynchronous. After you call this operation, the system returns a request ID, but the attributes of the egress proxy gateway instance are not immediately modified. The modification task is still running in the background. You can call **GetEgressProxyGatewayAttribute*	- to query the status of the egress proxy gateway instance:
//
// - If the egress proxy gateway instance is in the **Configuring*	- state, the attributes are being modified.
//
// - If the egress proxy gateway instance is in the **Active*	- state, the attributes are modified.
//
// @param request - UpdateEgressProxyGatewayAttributeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateEgressProxyGatewayAttributeResponse
func (client *Client) UpdateEgressProxyGatewayAttributeWithOptions(request *UpdateEgressProxyGatewayAttributeRequest, runtime *dara.RuntimeOptions) (_result *UpdateEgressProxyGatewayAttributeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	bodyFlat := map[string]interface{}{}
	if !dara.IsNil(request.AddListenerProperties) {
		bodyFlat["AddListenerProperties"] = request.AddListenerProperties
	}

	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.DefaultEgressProxyIpPoolId) {
		body["DefaultEgressProxyIpPoolId"] = request.DefaultEgressProxyIpPoolId
	}

	if !dara.IsNil(request.Description) {
		body["Description"] = request.Description
	}

	if !dara.IsNil(request.DryRun) {
		body["DryRun"] = request.DryRun
	}

	if !dara.IsNil(request.EgressProxyGatewayId) {
		body["EgressProxyGatewayId"] = request.EgressProxyGatewayId
	}

	if !dara.IsNil(request.EgressProxyGatewayName) {
		body["EgressProxyGatewayName"] = request.EgressProxyGatewayName
	}

	if !dara.IsNil(request.RemoveListenerProperties) {
		bodyFlat["RemoveListenerProperties"] = request.RemoveListenerProperties
	}

	if !dara.IsNil(request.TlsInterceptProperties) {
		bodyFlat["TlsInterceptProperties"] = request.TlsInterceptProperties
	}

	body = dara.ToMap(body,
		openapiutil.Query(bodyFlat))
	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateEgressProxyGatewayAttribute"),
		Version:     dara.String("2026-07-15"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateEgressProxyGatewayAttributeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the attributes of an egress proxy gateway instance.
//
// Description:
//
// The **UpdateEgressProxyGatewayAttribute*	- operation is asynchronous. After you call this operation, the system returns a request ID, but the attributes of the egress proxy gateway instance are not immediately modified. The modification task is still running in the background. You can call **GetEgressProxyGatewayAttribute*	- to query the status of the egress proxy gateway instance:
//
// - If the egress proxy gateway instance is in the **Configuring*	- state, the attributes are being modified.
//
// - If the egress proxy gateway instance is in the **Active*	- state, the attributes are modified.
//
// @param request - UpdateEgressProxyGatewayAttributeRequest
//
// @return UpdateEgressProxyGatewayAttributeResponse
func (client *Client) UpdateEgressProxyGatewayAttribute(request *UpdateEgressProxyGatewayAttributeRequest) (_result *UpdateEgressProxyGatewayAttributeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateEgressProxyGatewayAttributeResponse{}
	_body, _err := client.UpdateEgressProxyGatewayAttributeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the attributes of an egress proxy IP address pool.
//
// Description:
//
// The **UpdateEgressProxyIpPoolAttribute*	- operation is asynchronous. After the operation is called, the attributes of the egress proxy IP address pool are not immediately updated, and the backend update task is still in progress. You can call **GetEgressProxyIpPoolAttribute*	- to query the status of the egress proxy IP address pool:
//
// - If the egress proxy IP address pool is in the **Configuring*	- state, the attributes are being updated.
//
// - If the egress proxy IP address pool is in the **Available*	- state, the attributes are updated.
//
// @param request - UpdateEgressProxyIpPoolAttributeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateEgressProxyIpPoolAttributeResponse
func (client *Client) UpdateEgressProxyIpPoolAttributeWithOptions(request *UpdateEgressProxyIpPoolAttributeRequest, runtime *dara.RuntimeOptions) (_result *UpdateEgressProxyIpPoolAttributeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.Description) {
		body["Description"] = request.Description
	}

	if !dara.IsNil(request.DryRun) {
		body["DryRun"] = request.DryRun
	}

	if !dara.IsNil(request.EgressProxyIpPoolId) {
		body["EgressProxyIpPoolId"] = request.EgressProxyIpPoolId
	}

	if !dara.IsNil(request.EgressProxyIpPoolName) {
		body["EgressProxyIpPoolName"] = request.EgressProxyIpPoolName
	}

	if !dara.IsNil(request.HashFactor) {
		body["HashFactor"] = request.HashFactor
	}

	if !dara.IsNil(request.HashHeaderName) {
		body["HashHeaderName"] = request.HashHeaderName
	}

	if !dara.IsNil(request.Scheduler) {
		body["Scheduler"] = request.Scheduler
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateEgressProxyIpPoolAttribute"),
		Version:     dara.String("2026-07-15"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateEgressProxyIpPoolAttributeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the attributes of an egress proxy IP address pool.
//
// Description:
//
// The **UpdateEgressProxyIpPoolAttribute*	- operation is asynchronous. After the operation is called, the attributes of the egress proxy IP address pool are not immediately updated, and the backend update task is still in progress. You can call **GetEgressProxyIpPoolAttribute*	- to query the status of the egress proxy IP address pool:
//
// - If the egress proxy IP address pool is in the **Configuring*	- state, the attributes are being updated.
//
// - If the egress proxy IP address pool is in the **Available*	- state, the attributes are updated.
//
// @param request - UpdateEgressProxyIpPoolAttributeRequest
//
// @return UpdateEgressProxyIpPoolAttributeResponse
func (client *Client) UpdateEgressProxyIpPoolAttribute(request *UpdateEgressProxyIpPoolAttributeRequest) (_result *UpdateEgressProxyIpPoolAttributeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateEgressProxyIpPoolAttributeResponse{}
	_body, _err := client.UpdateEgressProxyIpPoolAttributeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the attributes of an egress rule group.
//
// Description:
//
// When you call this operation to update the attributes of an egress rule group, take note of the following items:
//
// - The **UpdateEgressProxyRuleGroupAttribute*	- operation is asynchronous. After you send the request, the system returns a request ID, but the attributes of the egress rule group are not immediately updated. The update task is still running in the background. You can call GetEgressProxyRuleGroupAttribute to query the status of the egress rule group:
//
//   - If the egress rule group is in the **Configuring*	- state, the rule group is being updated.
//
//   - If the egress rule group is in the **Available*	- state, the rule group is updated.
//
// @param request - UpdateEgressProxyRuleGroupAttributeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateEgressProxyRuleGroupAttributeResponse
func (client *Client) UpdateEgressProxyRuleGroupAttributeWithOptions(request *UpdateEgressProxyRuleGroupAttributeRequest, runtime *dara.RuntimeOptions) (_result *UpdateEgressProxyRuleGroupAttributeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.Description) {
		body["Description"] = request.Description
	}

	if !dara.IsNil(request.DryRun) {
		body["DryRun"] = request.DryRun
	}

	if !dara.IsNil(request.EgressProxyIpPoolId) {
		body["EgressProxyIpPoolId"] = request.EgressProxyIpPoolId
	}

	if !dara.IsNil(request.EgressProxyRuleGroupId) {
		body["EgressProxyRuleGroupId"] = request.EgressProxyRuleGroupId
	}

	if !dara.IsNil(request.EgressProxyRuleGroupName) {
		body["EgressProxyRuleGroupName"] = request.EgressProxyRuleGroupName
	}

	bodyFlat := map[string]interface{}{}
	if !dara.IsNil(request.ForwardPolicy) {
		bodyFlat["ForwardPolicy"] = request.ForwardPolicy
	}

	body = dara.ToMap(body,
		openapiutil.Query(bodyFlat))
	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateEgressProxyRuleGroupAttribute"),
		Version:     dara.String("2026-07-15"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateEgressProxyRuleGroupAttributeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the attributes of an egress rule group.
//
// Description:
//
// When you call this operation to update the attributes of an egress rule group, take note of the following items:
//
// - The **UpdateEgressProxyRuleGroupAttribute*	- operation is asynchronous. After you send the request, the system returns a request ID, but the attributes of the egress rule group are not immediately updated. The update task is still running in the background. You can call GetEgressProxyRuleGroupAttribute to query the status of the egress rule group:
//
//   - If the egress rule group is in the **Configuring*	- state, the rule group is being updated.
//
//   - If the egress rule group is in the **Available*	- state, the rule group is updated.
//
// @param request - UpdateEgressProxyRuleGroupAttributeRequest
//
// @return UpdateEgressProxyRuleGroupAttributeResponse
func (client *Client) UpdateEgressProxyRuleGroupAttribute(request *UpdateEgressProxyRuleGroupAttributeRequest) (_result *UpdateEgressProxyRuleGroupAttributeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateEgressProxyRuleGroupAttributeResponse{}
	_body, _err := client.UpdateEgressProxyRuleGroupAttributeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the attributes of egress proxy rules in batches.
//
// Description:
//
// When you call this operation to batch update the attributes of existing egress rules in a specified egress rule group, note the following items:
//
// - When you modify matching conditions, use AddConditions to add conditions and RemoveConditions to remove conditions.
//
// - When you modify the priority (Priority), the priorities of rules in the same effective stage of the same egress rule group must be unique. Valid values: 1 to 1000. A smaller value indicates a higher priority.
//
// - This operation is asynchronous. After the system returns a request ID, the modification task continues to run in the background. You can call GetEgressProxyRuleGroupAttribute to query the status of the egress rule group:
//
//   - If the egress rule group is in the **Configuring*	- state, the rules are being modified.
//
//   - If the egress rule group is in the **Available*	- state, the rules are successfully modified.
//
// @param request - UpdateEgressProxyRulesAttributeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateEgressProxyRulesAttributeResponse
func (client *Client) UpdateEgressProxyRulesAttributeWithOptions(request *UpdateEgressProxyRulesAttributeRequest, runtime *dara.RuntimeOptions) (_result *UpdateEgressProxyRulesAttributeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.DryRun) {
		body["DryRun"] = request.DryRun
	}

	if !dara.IsNil(request.EgressProxyRuleGroupId) {
		body["EgressProxyRuleGroupId"] = request.EgressProxyRuleGroupId
	}

	bodyFlat := map[string]interface{}{}
	if !dara.IsNil(request.EgressProxyRules) {
		bodyFlat["EgressProxyRules"] = request.EgressProxyRules
	}

	body = dara.ToMap(body,
		openapiutil.Query(bodyFlat))
	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateEgressProxyRulesAttribute"),
		Version:     dara.String("2026-07-15"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateEgressProxyRulesAttributeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the attributes of egress proxy rules in batches.
//
// Description:
//
// When you call this operation to batch update the attributes of existing egress rules in a specified egress rule group, note the following items:
//
// - When you modify matching conditions, use AddConditions to add conditions and RemoveConditions to remove conditions.
//
// - When you modify the priority (Priority), the priorities of rules in the same effective stage of the same egress rule group must be unique. Valid values: 1 to 1000. A smaller value indicates a higher priority.
//
// - This operation is asynchronous. After the system returns a request ID, the modification task continues to run in the background. You can call GetEgressProxyRuleGroupAttribute to query the status of the egress rule group:
//
//   - If the egress rule group is in the **Configuring*	- state, the rules are being modified.
//
//   - If the egress rule group is in the **Available*	- state, the rules are successfully modified.
//
// @param request - UpdateEgressProxyRulesAttributeRequest
//
// @return UpdateEgressProxyRulesAttributeResponse
func (client *Client) UpdateEgressProxyRulesAttribute(request *UpdateEgressProxyRulesAttributeRequest) (_result *UpdateEgressProxyRulesAttributeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateEgressProxyRulesAttributeResponse{}
	_body, _err := client.UpdateEgressProxyRulesAttributeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

var _darabonbaProductVersion = func() string {
	info, ok := _uaDebug.ReadBuildInfo()
	if !ok {
		return "u"
	}
	pkg := _uaReflect.TypeOf((*Client)(nil)).Elem().PkgPath()
	for _, dep := range info.Deps {
		if dep.Path != pkg && dep.Path+"/client" != pkg {
			continue
		}
		if dep.Replace != nil {
			dep = dep.Replace
		}
		if _uaStrings.HasPrefix(dep.Version, "v") {
			return dep.Version
		}
	}
	return "u"
}()
