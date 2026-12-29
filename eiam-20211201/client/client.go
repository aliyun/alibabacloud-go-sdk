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
	client.ProductId = dara.String("Eiam")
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
	client.Endpoint, _err = client.GetEndpoint(dara.String("eiam"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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
// Activates privileged access hosting for a cloud account.
//
// @param request - ActivateCloudAccountPrivilegeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ActivateCloudAccountPrivilegeResponse
func (client *Client) ActivateCloudAccountPrivilegeWithOptions(request *ActivateCloudAccountPrivilegeRequest, runtime *dara.RuntimeOptions) (_result *ActivateCloudAccountPrivilegeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.CloudAccountId) {
		query["CloudAccountId"] = request.CloudAccountId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ActivateCloudAccountPrivilege"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ActivateCloudAccountPrivilegeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Activates privileged access hosting for a cloud account.
//
// @param request - ActivateCloudAccountPrivilegeRequest
//
// @return ActivateCloudAccountPrivilegeResponse
func (client *Client) ActivateCloudAccountPrivilege(request *ActivateCloudAccountPrivilegeRequest) (_result *ActivateCloudAccountPrivilegeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ActivateCloudAccountPrivilegeResponse{}
	_body, _err := client.ActivateCloudAccountPrivilegeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Adds an application account for a specified employee in the current application.
//
// @param request - AddApplicationAccountToUserRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddApplicationAccountToUserResponse
func (client *Client) AddApplicationAccountToUserWithOptions(request *AddApplicationAccountToUserRequest, runtime *dara.RuntimeOptions) (_result *AddApplicationAccountToUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.ApplicationUsername) {
		query["ApplicationUsername"] = request.ApplicationUsername
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.UserId) {
		query["UserId"] = request.UserId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddApplicationAccountToUser"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddApplicationAccountToUserResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds an application account for a specified employee in the current application.
//
// @param request - AddApplicationAccountToUserRequest
//
// @return AddApplicationAccountToUserResponse
func (client *Client) AddApplicationAccountToUser(request *AddApplicationAccountToUserRequest) (_result *AddApplicationAccountToUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddApplicationAccountToUserResponse{}
	_body, _err := client.AddApplicationAccountToUserWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Adds an application to an authorization rule.
//
// @param request - AddApplicationToAuthorizationRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddApplicationToAuthorizationRuleResponse
func (client *Client) AddApplicationToAuthorizationRuleWithOptions(request *AddApplicationToAuthorizationRuleRequest, runtime *dara.RuntimeOptions) (_result *AddApplicationToAuthorizationRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.AuthorizationRuleId) {
		query["AuthorizationRuleId"] = request.AuthorizationRuleId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ValidityPeriod) {
		query["ValidityPeriod"] = request.ValidityPeriod
	}

	if !dara.IsNil(request.ValidityType) {
		query["ValidityType"] = request.ValidityType
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddApplicationToAuthorizationRule"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddApplicationToAuthorizationRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds an application to an authorization rule.
//
// @param request - AddApplicationToAuthorizationRuleRequest
//
// @return AddApplicationToAuthorizationRuleResponse
func (client *Client) AddApplicationToAuthorizationRule(request *AddApplicationToAuthorizationRuleRequest) (_result *AddApplicationToAuthorizationRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddApplicationToAuthorizationRuleResponse{}
	_body, _err := client.AddApplicationToAuthorizationRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Adds custom privacy policies to a brand.
//
// @param request - AddCustomPrivacyPoliciesToBrandRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddCustomPrivacyPoliciesToBrandResponse
func (client *Client) AddCustomPrivacyPoliciesToBrandWithOptions(request *AddCustomPrivacyPoliciesToBrandRequest, runtime *dara.RuntimeOptions) (_result *AddCustomPrivacyPoliciesToBrandResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BrandId) {
		query["BrandId"] = request.BrandId
	}

	if !dara.IsNil(request.CustomPrivacyPolicyIds) {
		query["CustomPrivacyPolicyIds"] = request.CustomPrivacyPolicyIds
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddCustomPrivacyPoliciesToBrand"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddCustomPrivacyPoliciesToBrandResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds custom privacy policies to a brand.
//
// @param request - AddCustomPrivacyPoliciesToBrandRequest
//
// @return AddCustomPrivacyPoliciesToBrandResponse
func (client *Client) AddCustomPrivacyPoliciesToBrand(request *AddCustomPrivacyPoliciesToBrandRequest) (_result *AddCustomPrivacyPoliciesToBrandResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddCustomPrivacyPoliciesToBrandResponse{}
	_body, _err := client.AddCustomPrivacyPoliciesToBrandWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Adds a group to an authorization rule.
//
// @param request - AddGroupToAuthorizationRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddGroupToAuthorizationRuleResponse
func (client *Client) AddGroupToAuthorizationRuleWithOptions(request *AddGroupToAuthorizationRuleRequest, runtime *dara.RuntimeOptions) (_result *AddGroupToAuthorizationRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AuthorizationRuleId) {
		query["AuthorizationRuleId"] = request.AuthorizationRuleId
	}

	if !dara.IsNil(request.GroupId) {
		query["GroupId"] = request.GroupId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ValidityPeriod) {
		query["ValidityPeriod"] = request.ValidityPeriod
	}

	if !dara.IsNil(request.ValidityType) {
		query["ValidityType"] = request.ValidityType
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddGroupToAuthorizationRule"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddGroupToAuthorizationRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds a group to an authorization rule.
//
// @param request - AddGroupToAuthorizationRuleRequest
//
// @return AddGroupToAuthorizationRuleResponse
func (client *Client) AddGroupToAuthorizationRule(request *AddGroupToAuthorizationRuleRequest) (_result *AddGroupToAuthorizationRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddGroupToAuthorizationRuleResponse{}
	_body, _err := client.AddGroupToAuthorizationRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Adds an account to an authorization rule.
//
// @param request - AddUserToAuthorizationRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddUserToAuthorizationRuleResponse
func (client *Client) AddUserToAuthorizationRuleWithOptions(request *AddUserToAuthorizationRuleRequest, runtime *dara.RuntimeOptions) (_result *AddUserToAuthorizationRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AuthorizationRuleId) {
		query["AuthorizationRuleId"] = request.AuthorizationRuleId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.UserId) {
		query["UserId"] = request.UserId
	}

	if !dara.IsNil(request.ValidityPeriod) {
		query["ValidityPeriod"] = request.ValidityPeriod
	}

	if !dara.IsNil(request.ValidityType) {
		query["ValidityType"] = request.ValidityType
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddUserToAuthorizationRule"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddUserToAuthorizationRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds an account to an authorization rule.
//
// @param request - AddUserToAuthorizationRuleRequest
//
// @return AddUserToAuthorizationRuleResponse
func (client *Client) AddUserToAuthorizationRule(request *AddUserToAuthorizationRuleRequest) (_result *AddUserToAuthorizationRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddUserToAuthorizationRuleResponse{}
	_body, _err := client.AddUserToAuthorizationRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Adds a specified EIAM account to multiple EIAM organizations. If the account already belongs to an organization, the operation returns a success response.
//
// @param request - AddUserToOrganizationalUnitsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddUserToOrganizationalUnitsResponse
func (client *Client) AddUserToOrganizationalUnitsWithOptions(request *AddUserToOrganizationalUnitsRequest, runtime *dara.RuntimeOptions) (_result *AddUserToOrganizationalUnitsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.OrganizationalUnitIds) {
		query["OrganizationalUnitIds"] = request.OrganizationalUnitIds
	}

	if !dara.IsNil(request.UserId) {
		query["UserId"] = request.UserId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddUserToOrganizationalUnits"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddUserToOrganizationalUnitsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds a specified EIAM account to multiple EIAM organizations. If the account already belongs to an organization, the operation returns a success response.
//
// @param request - AddUserToOrganizationalUnitsRequest
//
// @return AddUserToOrganizationalUnitsResponse
func (client *Client) AddUserToOrganizationalUnits(request *AddUserToOrganizationalUnitsRequest) (_result *AddUserToOrganizationalUnitsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddUserToOrganizationalUnitsResponse{}
	_body, _err := client.AddUserToOrganizationalUnitsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Adds multiple EIAM accounts to a specified EIAM account group.
//
// @param request - AddUsersToGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddUsersToGroupResponse
func (client *Client) AddUsersToGroupWithOptions(request *AddUsersToGroupRequest, runtime *dara.RuntimeOptions) (_result *AddUsersToGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GroupId) {
		query["GroupId"] = request.GroupId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.UserIds) {
		query["UserIds"] = request.UserIds
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddUsersToGroup"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddUsersToGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds multiple EIAM accounts to a specified EIAM account group.
//
// @param request - AddUsersToGroupRequest
//
// @return AddUsersToGroupResponse
func (client *Client) AddUsersToGroup(request *AddUsersToGroupRequest) (_result *AddUsersToGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddUsersToGroupResponse{}
	_body, _err := client.AddUsersToGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Grants multiple EIAM groups access to an application in batches.
//
// @param request - AuthorizeApplicationToGroupsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AuthorizeApplicationToGroupsResponse
func (client *Client) AuthorizeApplicationToGroupsWithOptions(request *AuthorizeApplicationToGroupsRequest, runtime *dara.RuntimeOptions) (_result *AuthorizeApplicationToGroupsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.ApplicationRoleId) {
		query["ApplicationRoleId"] = request.ApplicationRoleId
	}

	if !dara.IsNil(request.GroupIds) {
		query["GroupIds"] = request.GroupIds
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AuthorizeApplicationToGroups"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AuthorizeApplicationToGroupsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Grants multiple EIAM groups access to an application in batches.
//
// @param request - AuthorizeApplicationToGroupsRequest
//
// @return AuthorizeApplicationToGroupsResponse
func (client *Client) AuthorizeApplicationToGroups(request *AuthorizeApplicationToGroupsRequest) (_result *AuthorizeApplicationToGroupsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AuthorizeApplicationToGroupsResponse{}
	_body, _err := client.AuthorizeApplicationToGroupsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Grants multiple EIAM organizations access to an application.
//
// @param request - AuthorizeApplicationToOrganizationalUnitsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AuthorizeApplicationToOrganizationalUnitsResponse
func (client *Client) AuthorizeApplicationToOrganizationalUnitsWithOptions(request *AuthorizeApplicationToOrganizationalUnitsRequest, runtime *dara.RuntimeOptions) (_result *AuthorizeApplicationToOrganizationalUnitsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.ApplicationRoleId) {
		query["ApplicationRoleId"] = request.ApplicationRoleId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.OrganizationalUnitIds) {
		query["OrganizationalUnitIds"] = request.OrganizationalUnitIds
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AuthorizeApplicationToOrganizationalUnits"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AuthorizeApplicationToOrganizationalUnitsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Grants multiple EIAM organizations access to an application.
//
// @param request - AuthorizeApplicationToOrganizationalUnitsRequest
//
// @return AuthorizeApplicationToOrganizationalUnitsResponse
func (client *Client) AuthorizeApplicationToOrganizationalUnits(request *AuthorizeApplicationToOrganizationalUnitsRequest) (_result *AuthorizeApplicationToOrganizationalUnitsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AuthorizeApplicationToOrganizationalUnitsResponse{}
	_body, _err := client.AuthorizeApplicationToOrganizationalUnitsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Grants multiple EIAM accounts access to an application.
//
// @param request - AuthorizeApplicationToUsersRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AuthorizeApplicationToUsersResponse
func (client *Client) AuthorizeApplicationToUsersWithOptions(request *AuthorizeApplicationToUsersRequest, runtime *dara.RuntimeOptions) (_result *AuthorizeApplicationToUsersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.ApplicationRoleId) {
		query["ApplicationRoleId"] = request.ApplicationRoleId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.UserIds) {
		query["UserIds"] = request.UserIds
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AuthorizeApplicationToUsers"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AuthorizeApplicationToUsersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Grants multiple EIAM accounts access to an application.
//
// @param request - AuthorizeApplicationToUsersRequest
//
// @return AuthorizeApplicationToUsersResponse
func (client *Client) AuthorizeApplicationToUsers(request *AuthorizeApplicationToUsersRequest) (_result *AuthorizeApplicationToUsersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AuthorizeApplicationToUsersResponse{}
	_body, _err := client.AuthorizeApplicationToUsersWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Grants the scope permissions under a specified resource server to a client application.
//
// @param request - AuthorizeResourceServerScopesToClientRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AuthorizeResourceServerScopesToClientResponse
func (client *Client) AuthorizeResourceServerScopesToClientWithOptions(request *AuthorizeResourceServerScopesToClientRequest, runtime *dara.RuntimeOptions) (_result *AuthorizeResourceServerScopesToClientResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientApplicationId) {
		query["ClientApplicationId"] = request.ClientApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ResourceServerApplicationId) {
		query["ResourceServerApplicationId"] = request.ResourceServerApplicationId
	}

	if !dara.IsNil(request.ResourceServerScopeIds) {
		query["ResourceServerScopeIds"] = request.ResourceServerScopeIds
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AuthorizeResourceServerScopesToClient"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AuthorizeResourceServerScopesToClientResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Grants the scope permissions under a specified resource server to a client application.
//
// @param request - AuthorizeResourceServerScopesToClientRequest
//
// @return AuthorizeResourceServerScopesToClientResponse
func (client *Client) AuthorizeResourceServerScopesToClient(request *AuthorizeResourceServerScopesToClientRequest) (_result *AuthorizeResourceServerScopesToClientResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AuthorizeResourceServerScopesToClientResponse{}
	_body, _err := client.AuthorizeResourceServerScopesToClientWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Grants the scope permissions under a specified resource server to a group.
//
// @param request - AuthorizeResourceServerScopesToGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AuthorizeResourceServerScopesToGroupResponse
func (client *Client) AuthorizeResourceServerScopesToGroupWithOptions(request *AuthorizeResourceServerScopesToGroupRequest, runtime *dara.RuntimeOptions) (_result *AuthorizeResourceServerScopesToGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.GroupId) {
		query["GroupId"] = request.GroupId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ResourceServerScopeIds) {
		query["ResourceServerScopeIds"] = request.ResourceServerScopeIds
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AuthorizeResourceServerScopesToGroup"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AuthorizeResourceServerScopesToGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Grants the scope permissions under a specified resource server to a group.
//
// @param request - AuthorizeResourceServerScopesToGroupRequest
//
// @return AuthorizeResourceServerScopesToGroupResponse
func (client *Client) AuthorizeResourceServerScopesToGroup(request *AuthorizeResourceServerScopesToGroupRequest) (_result *AuthorizeResourceServerScopesToGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AuthorizeResourceServerScopesToGroupResponse{}
	_body, _err := client.AuthorizeResourceServerScopesToGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Grants scope permissions of a specified resource server to an organization.
//
// @param request - AuthorizeResourceServerScopesToOrganizationalUnitRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AuthorizeResourceServerScopesToOrganizationalUnitResponse
func (client *Client) AuthorizeResourceServerScopesToOrganizationalUnitWithOptions(request *AuthorizeResourceServerScopesToOrganizationalUnitRequest, runtime *dara.RuntimeOptions) (_result *AuthorizeResourceServerScopesToOrganizationalUnitResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.OrganizationalUnitId) {
		query["OrganizationalUnitId"] = request.OrganizationalUnitId
	}

	if !dara.IsNil(request.ResourceServerScopeIds) {
		query["ResourceServerScopeIds"] = request.ResourceServerScopeIds
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AuthorizeResourceServerScopesToOrganizationalUnit"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AuthorizeResourceServerScopesToOrganizationalUnitResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Grants scope permissions of a specified resource server to an organization.
//
// @param request - AuthorizeResourceServerScopesToOrganizationalUnitRequest
//
// @return AuthorizeResourceServerScopesToOrganizationalUnitResponse
func (client *Client) AuthorizeResourceServerScopesToOrganizationalUnit(request *AuthorizeResourceServerScopesToOrganizationalUnitRequest) (_result *AuthorizeResourceServerScopesToOrganizationalUnitResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AuthorizeResourceServerScopesToOrganizationalUnitResponse{}
	_body, _err := client.AuthorizeResourceServerScopesToOrganizationalUnitWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Grants scope permissions under a specified resource server to an account.
//
// @param request - AuthorizeResourceServerScopesToUserRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AuthorizeResourceServerScopesToUserResponse
func (client *Client) AuthorizeResourceServerScopesToUserWithOptions(request *AuthorizeResourceServerScopesToUserRequest, runtime *dara.RuntimeOptions) (_result *AuthorizeResourceServerScopesToUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ResourceServerScopeIds) {
		query["ResourceServerScopeIds"] = request.ResourceServerScopeIds
	}

	if !dara.IsNil(request.UserId) {
		query["UserId"] = request.UserId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AuthorizeResourceServerScopesToUser"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AuthorizeResourceServerScopesToUserResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Grants scope permissions under a specified resource server to an account.
//
// @param request - AuthorizeResourceServerScopesToUserRequest
//
// @return AuthorizeResourceServerScopesToUserResponse
func (client *Client) AuthorizeResourceServerScopesToUser(request *AuthorizeResourceServerScopesToUserRequest) (_result *AuthorizeResourceServerScopesToUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AuthorizeResourceServerScopesToUserResponse{}
	_body, _err := client.AuthorizeResourceServerScopesToUserWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Authorizes a specified ResourceServer for a client application.
//
// @param request - AuthorizeResourceServerToClientRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AuthorizeResourceServerToClientResponse
func (client *Client) AuthorizeResourceServerToClientWithOptions(request *AuthorizeResourceServerToClientRequest, runtime *dara.RuntimeOptions) (_result *AuthorizeResourceServerToClientResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientApplicationId) {
		query["ClientApplicationId"] = request.ClientApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ResourceServerApplicationId) {
		query["ResourceServerApplicationId"] = request.ResourceServerApplicationId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AuthorizeResourceServerToClient"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AuthorizeResourceServerToClientResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Authorizes a specified ResourceServer for a client application.
//
// @param request - AuthorizeResourceServerToClientRequest
//
// @return AuthorizeResourceServerToClientResponse
func (client *Client) AuthorizeResourceServerToClient(request *AuthorizeResourceServerToClientRequest) (_result *AuthorizeResourceServerToClientResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AuthorizeResourceServerToClientResponse{}
	_body, _err := client.AuthorizeResourceServerToClientWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Binds a third-party logon account.
//
// @param request - BindUserAuthnSourceMappingRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BindUserAuthnSourceMappingResponse
func (client *Client) BindUserAuthnSourceMappingWithOptions(request *BindUserAuthnSourceMappingRequest, runtime *dara.RuntimeOptions) (_result *BindUserAuthnSourceMappingResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.IdentityProviderId) {
		query["IdentityProviderId"] = request.IdentityProviderId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.UserExternalId) {
		query["UserExternalId"] = request.UserExternalId
	}

	if !dara.IsNil(request.UserId) {
		query["UserId"] = request.UserId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("BindUserAuthnSourceMapping"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &BindUserAuthnSourceMappingResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Binds a third-party logon account.
//
// @param request - BindUserAuthnSourceMappingRequest
//
// @return BindUserAuthnSourceMappingResponse
func (client *Client) BindUserAuthnSourceMapping(request *BindUserAuthnSourceMappingRequest) (_result *BindUserAuthnSourceMappingResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &BindUserAuthnSourceMappingResponse{}
	_body, _err := client.BindUserAuthnSourceMappingWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Checks whether the primary organizational unit for application synchronization is within the application synchronization scope.
//
// @param request - CheckApplicationProvisioningUserPrimaryOrganizationalUnitRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CheckApplicationProvisioningUserPrimaryOrganizationalUnitResponse
func (client *Client) CheckApplicationProvisioningUserPrimaryOrganizationalUnitWithOptions(request *CheckApplicationProvisioningUserPrimaryOrganizationalUnitRequest, runtime *dara.RuntimeOptions) (_result *CheckApplicationProvisioningUserPrimaryOrganizationalUnitResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.UserPrimaryOrganizationalUnitId) {
		query["UserPrimaryOrganizationalUnitId"] = request.UserPrimaryOrganizationalUnitId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CheckApplicationProvisioningUserPrimaryOrganizationalUnit"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CheckApplicationProvisioningUserPrimaryOrganizationalUnitResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Checks whether the primary organizational unit for application synchronization is within the application synchronization scope.
//
// @param request - CheckApplicationProvisioningUserPrimaryOrganizationalUnitRequest
//
// @return CheckApplicationProvisioningUserPrimaryOrganizationalUnitResponse
func (client *Client) CheckApplicationProvisioningUserPrimaryOrganizationalUnit(request *CheckApplicationProvisioningUserPrimaryOrganizationalUnitRequest) (_result *CheckApplicationProvisioningUserPrimaryOrganizationalUnitResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CheckApplicationProvisioningUserPrimaryOrganizationalUnitResponse{}
	_body, _err := client.CheckApplicationProvisioningUserPrimaryOrganizationalUnitWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Checks whether an instance can be deleted.
//
// @param request - CheckInstanceForDeleteRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CheckInstanceForDeleteResponse
func (client *Client) CheckInstanceForDeleteWithOptions(request *CheckInstanceForDeleteRequest, runtime *dara.RuntimeOptions) (_result *CheckInstanceForDeleteResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CheckInstanceForDelete"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CheckInstanceForDeleteResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Checks whether an instance can be deleted.
//
// @param request - CheckInstanceForDeleteRequest
//
// @return CheckInstanceForDeleteResponse
func (client *Client) CheckInstanceForDelete(request *CheckInstanceForDeleteRequest) (_result *CheckInstanceForDeleteResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CheckInstanceForDeleteResponse{}
	_body, _err := client.CheckInstanceForDeleteWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Checks whether an instance has a specific module feature.
//
// @param request - CheckInstanceModuleStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CheckInstanceModuleStatusResponse
func (client *Client) CheckInstanceModuleStatusWithOptions(request *CheckInstanceModuleStatusRequest, runtime *dara.RuntimeOptions) (_result *CheckInstanceModuleStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FeatureKey) {
		query["FeatureKey"] = request.FeatureKey
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ModuleKey) {
		query["ModuleKey"] = request.ModuleKey
	}

	if !dara.IsNil(request.ResourceLabelKey) {
		query["ResourceLabelKey"] = request.ResourceLabelKey
	}

	if !dara.IsNil(request.ResourceLabelValue) {
		query["ResourceLabelValue"] = request.ResourceLabelValue
	}

	if !dara.IsNil(request.SubFeatureKey) {
		query["SubFeatureKey"] = request.SubFeatureKey
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CheckInstanceModuleStatus"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CheckInstanceModuleStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Checks whether an instance has a specific module feature.
//
// @param request - CheckInstanceModuleStatusRequest
//
// @return CheckInstanceModuleStatusResponse
func (client *Client) CheckInstanceModuleStatus(request *CheckInstanceModuleStatusRequest) (_result *CheckInstanceModuleStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CheckInstanceModuleStatusResponse{}
	_body, _err := client.CheckInstanceModuleStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an application resource in a specified EIAM instance.
//
// Description:
//
// EIAM currently supports two standard application single sign-on (SSO) protocols: SAML 2.0 and OIDC. This parameter cannot be changed after it is specified. Create an application based on the SSO Protocol Type used in your actual business scenario.
//
// @param request - CreateApplicationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateApplicationResponse
func (client *Client) CreateApplicationWithOptions(request *CreateApplicationRequest, runtime *dara.RuntimeOptions) (_result *CreateApplicationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationIdentityType) {
		query["ApplicationIdentityType"] = request.ApplicationIdentityType
	}

	if !dara.IsNil(request.ApplicationName) {
		query["ApplicationName"] = request.ApplicationName
	}

	if !dara.IsNil(request.ApplicationOwner) {
		query["ApplicationOwner"] = request.ApplicationOwner
	}

	if !dara.IsNil(request.ApplicationSceneType) {
		query["ApplicationSceneType"] = request.ApplicationSceneType
	}

	if !dara.IsNil(request.ApplicationSourceType) {
		query["ApplicationSourceType"] = request.ApplicationSourceType
	}

	if !dara.IsNil(request.ApplicationTemplateId) {
		query["ApplicationTemplateId"] = request.ApplicationTemplateId
	}

	if !dara.IsNil(request.CustomFields) {
		query["CustomFields"] = request.CustomFields
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.LogoUrl) {
		query["LogoUrl"] = request.LogoUrl
	}

	if !dara.IsNil(request.SsoType) {
		query["SsoType"] = request.SsoType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateApplication"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateApplicationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an application resource in a specified EIAM instance.
//
// Description:
//
// EIAM currently supports two standard application single sign-on (SSO) protocols: SAML 2.0 and OIDC. This parameter cannot be changed after it is specified. Create an application based on the SSO Protocol Type used in your actual business scenario.
//
// @param request - CreateApplicationRequest
//
// @return CreateApplicationResponse
func (client *Client) CreateApplication(request *CreateApplicationRequest) (_result *CreateApplicationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateApplicationResponse{}
	_body, _err := client.CreateApplicationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a client secret for an EIAM application. You can create a maximum of two client secrets for a single EIAM application.
//
// @param request - CreateApplicationClientSecretRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateApplicationClientSecretResponse
func (client *Client) CreateApplicationClientSecretWithOptions(request *CreateApplicationClientSecretRequest, runtime *dara.RuntimeOptions) (_result *CreateApplicationClientSecretResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.ExpirationTime) {
		query["ExpirationTime"] = request.ExpirationTime
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateApplicationClientSecret"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateApplicationClientSecretResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a client secret for an EIAM application. You can create a maximum of two client secrets for a single EIAM application.
//
// @param request - CreateApplicationClientSecretRequest
//
// @return CreateApplicationClientSecretResponse
func (client *Client) CreateApplicationClientSecret(request *CreateApplicationClientSecretRequest) (_result *CreateApplicationClientSecretResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateApplicationClientSecretResponse{}
	_body, _err := client.CreateApplicationClientSecretWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an application federated credential.
//
// @param request - CreateApplicationFederatedCredentialRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateApplicationFederatedCredentialResponse
func (client *Client) CreateApplicationFederatedCredentialWithOptions(request *CreateApplicationFederatedCredentialRequest, runtime *dara.RuntimeOptions) (_result *CreateApplicationFederatedCredentialResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationFederatedCredentialName) {
		query["ApplicationFederatedCredentialName"] = request.ApplicationFederatedCredentialName
	}

	if !dara.IsNil(request.ApplicationFederatedCredentialType) {
		query["ApplicationFederatedCredentialType"] = request.ApplicationFederatedCredentialType
	}

	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.AttributeMappings) {
		query["AttributeMappings"] = request.AttributeMappings
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.FederatedCredentialProviderId) {
		query["FederatedCredentialProviderId"] = request.FederatedCredentialProviderId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.OidcVerificationConfig) {
		query["OidcVerificationConfig"] = request.OidcVerificationConfig
	}

	if !dara.IsNil(request.Pkcs7VerificationConfig) {
		query["Pkcs7VerificationConfig"] = request.Pkcs7VerificationConfig
	}

	if !dara.IsNil(request.VerificationCondition) {
		query["VerificationCondition"] = request.VerificationCondition
	}

	if !dara.IsNil(request.VerificationMode) {
		query["VerificationMode"] = request.VerificationMode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateApplicationFederatedCredential"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateApplicationFederatedCredentialResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an application federated credential.
//
// @param request - CreateApplicationFederatedCredentialRequest
//
// @return CreateApplicationFederatedCredentialResponse
func (client *Client) CreateApplicationFederatedCredential(request *CreateApplicationFederatedCredentialRequest) (_result *CreateApplicationFederatedCredentialResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateApplicationFederatedCredentialResponse{}
	_body, _err := client.CreateApplicationFederatedCredentialWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an application role.
//
// @param request - CreateApplicationRoleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateApplicationRoleResponse
func (client *Client) CreateApplicationRoleWithOptions(request *CreateApplicationRoleRequest, runtime *dara.RuntimeOptions) (_result *CreateApplicationRoleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.ApplicationRoleName) {
		query["ApplicationRoleName"] = request.ApplicationRoleName
	}

	if !dara.IsNil(request.ApplicationRoleValue) {
		query["ApplicationRoleValue"] = request.ApplicationRoleValue
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateApplicationRole"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateApplicationRoleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an application role.
//
// @param request - CreateApplicationRoleRequest
//
// @return CreateApplicationRoleResponse
func (client *Client) CreateApplicationRole(request *CreateApplicationRoleRequest) (_result *CreateApplicationRoleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateApplicationRoleResponse{}
	_body, _err := client.CreateApplicationRoleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an application token.
//
// @param request - CreateApplicationTokenRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateApplicationTokenResponse
func (client *Client) CreateApplicationTokenWithOptions(request *CreateApplicationTokenRequest, runtime *dara.RuntimeOptions) (_result *CreateApplicationTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.ApplicationTokenType) {
		query["ApplicationTokenType"] = request.ApplicationTokenType
	}

	if !dara.IsNil(request.ExpirationTime) {
		query["ExpirationTime"] = request.ExpirationTime
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateApplicationToken"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateApplicationTokenResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an application token.
//
// @param request - CreateApplicationTokenRequest
//
// @return CreateApplicationTokenResponse
func (client *Client) CreateApplicationToken(request *CreateApplicationTokenRequest) (_result *CreateApplicationTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateApplicationTokenResponse{}
	_body, _err := client.CreateApplicationTokenWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an authorization resource.
//
// @param request - CreateAuthorizationResourceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateAuthorizationResourceResponse
func (client *Client) CreateAuthorizationResourceWithOptions(request *CreateAuthorizationResourceRequest, runtime *dara.RuntimeOptions) (_result *CreateAuthorizationResourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AuthorizationResourceEntityId) {
		query["AuthorizationResourceEntityId"] = request.AuthorizationResourceEntityId
	}

	if !dara.IsNil(request.AuthorizationResourceEntityType) {
		query["AuthorizationResourceEntityType"] = request.AuthorizationResourceEntityType
	}

	if !dara.IsNil(request.AuthorizationRuleId) {
		query["AuthorizationRuleId"] = request.AuthorizationRuleId
	}

	if !dara.IsNil(request.Condition) {
		query["Condition"] = request.Condition
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateAuthorizationResource"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateAuthorizationResourceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an authorization resource.
//
// @param request - CreateAuthorizationResourceRequest
//
// @return CreateAuthorizationResourceResponse
func (client *Client) CreateAuthorizationResource(request *CreateAuthorizationResourceRequest) (_result *CreateAuthorizationResourceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateAuthorizationResourceResponse{}
	_body, _err := client.CreateAuthorizationResourceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an authorization rule.
//
// @param request - CreateAuthorizationRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateAuthorizationRuleResponse
func (client *Client) CreateAuthorizationRuleWithOptions(request *CreateAuthorizationRuleRequest, runtime *dara.RuntimeOptions) (_result *CreateAuthorizationRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AuthorizationResourceScope) {
		query["AuthorizationResourceScope"] = request.AuthorizationResourceScope
	}

	if !dara.IsNil(request.AuthorizationRuleName) {
		query["AuthorizationRuleName"] = request.AuthorizationRuleName
	}

	if !dara.IsNil(request.AuthorizationRuleScenarioLabel) {
		query["AuthorizationRuleScenarioLabel"] = request.AuthorizationRuleScenarioLabel
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ProjectId) {
		query["ProjectId"] = request.ProjectId
	}

	if !dara.IsNil(request.SubjectType) {
		query["SubjectType"] = request.SubjectType
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateAuthorizationRule"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateAuthorizationRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an authorization rule.
//
// @param request - CreateAuthorizationRuleRequest
//
// @return CreateAuthorizationRuleResponse
func (client *Client) CreateAuthorizationRule(request *CreateAuthorizationRuleRequest) (_result *CreateAuthorizationRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateAuthorizationRuleResponse{}
	_body, _err := client.CreateAuthorizationRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a brand.
//
// @param request - CreateBrandRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateBrandResponse
func (client *Client) CreateBrandWithOptions(request *CreateBrandRequest, runtime *dara.RuntimeOptions) (_result *CreateBrandResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BrandName) {
		query["BrandName"] = request.BrandName
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateBrand"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateBrandResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a brand.
//
// @param request - CreateBrandRequest
//
// @return CreateBrandResponse
func (client *Client) CreateBrand(request *CreateBrandRequest) (_result *CreateBrandResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateBrandResponse{}
	_body, _err := client.CreateBrandWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a ClientPublicKey for an application. When a machine-to-machine (M2M) client uses the PRIVATE_KEY_JWT method to request the token endpoint, this public key is used by the M2M authorization server to verify the assertion carried in the request.
//
// @param request - CreateClientPublicKeyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateClientPublicKeyResponse
func (client *Client) CreateClientPublicKeyWithOptions(request *CreateClientPublicKeyRequest, runtime *dara.RuntimeOptions) (_result *CreateClientPublicKeyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AlgorithmType) {
		query["AlgorithmType"] = request.AlgorithmType
	}

	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.PublicKey) {
		query["PublicKey"] = request.PublicKey
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateClientPublicKey"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateClientPublicKeyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a ClientPublicKey for an application. When a machine-to-machine (M2M) client uses the PRIVATE_KEY_JWT method to request the token endpoint, this public key is used by the M2M authorization server to verify the assertion carried in the request.
//
// @param request - CreateClientPublicKeyRequest
//
// @return CreateClientPublicKeyResponse
func (client *Client) CreateClientPublicKey(request *CreateClientPublicKeyRequest) (_result *CreateClientPublicKeyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateClientPublicKeyResponse{}
	_body, _err := client.CreateClientPublicKeyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a cloud account resource under a specified EIAM instance.
//
// Description:
//
// <props="china">**Before calling this operation, make sure that you fully understand the billing methods and [pricing](https://www.aliyun.com/price/product#/ecs/detail) of IDaaS EIAM.**
//
// <props="intl">**Before calling this operation, make sure that you fully understand the billing methods of IDaaS EIAM.**
//
// @param request - CreateCloudAccountRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateCloudAccountResponse
func (client *Client) CreateCloudAccountWithOptions(request *CreateCloudAccountRequest, runtime *dara.RuntimeOptions) (_result *CreateCloudAccountResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.CloudAccountExternalId) {
		query["CloudAccountExternalId"] = request.CloudAccountExternalId
	}

	if !dara.IsNil(request.CloudAccountName) {
		query["CloudAccountName"] = request.CloudAccountName
	}

	if !dara.IsNil(request.CloudAccountProviderName) {
		query["CloudAccountProviderName"] = request.CloudAccountProviderName
	}

	if !dara.IsNil(request.CloudAccountSite) {
		query["CloudAccountSite"] = request.CloudAccountSite
	}

	if !dara.IsNil(request.CloudAccountVendorType) {
		query["CloudAccountVendorType"] = request.CloudAccountVendorType
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateCloudAccount"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateCloudAccountResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a cloud account resource under a specified EIAM instance.
//
// Description:
//
// <props="china">**Before calling this operation, make sure that you fully understand the billing methods and [pricing](https://www.aliyun.com/price/product#/ecs/detail) of IDaaS EIAM.**
//
// <props="intl">**Before calling this operation, make sure that you fully understand the billing methods of IDaaS EIAM.**
//
// @param request - CreateCloudAccountRequest
//
// @return CreateCloudAccountResponse
func (client *Client) CreateCloudAccount(request *CreateCloudAccountRequest) (_result *CreateCloudAccountResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateCloudAccountResponse{}
	_body, _err := client.CreateCloudAccountWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a cloud role resource under a specified cloud account resource.
//
// @param request - CreateCloudAccountRoleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateCloudAccountRoleResponse
func (client *Client) CreateCloudAccountRoleWithOptions(request *CreateCloudAccountRoleRequest, runtime *dara.RuntimeOptions) (_result *CreateCloudAccountRoleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.CloudAccountId) {
		query["CloudAccountId"] = request.CloudAccountId
	}

	if !dara.IsNil(request.CloudAccountRoleName) {
		query["CloudAccountRoleName"] = request.CloudAccountRoleName
	}

	if !dara.IsNil(request.CloudAccountRoleType) {
		query["CloudAccountRoleType"] = request.CloudAccountRoleType
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateCloudAccountRole"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateCloudAccountRoleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a cloud role resource under a specified cloud account resource.
//
// @param request - CreateCloudAccountRoleRequest
//
// @return CreateCloudAccountRoleResponse
func (client *Client) CreateCloudAccountRole(request *CreateCloudAccountRoleRequest) (_result *CreateCloudAccountRoleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateCloudAccountRoleResponse{}
	_body, _err := client.CreateCloudAccountRoleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a permission template.
//
// @param request - CreateCloudPermissionTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateCloudPermissionTemplateResponse
func (client *Client) CreateCloudPermissionTemplateWithOptions(request *CreateCloudPermissionTemplateRequest, runtime *dara.RuntimeOptions) (_result *CreateCloudPermissionTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AllowRequest) {
		query["AllowRequest"] = request.AllowRequest
	}

	if !dara.IsNil(request.ApplicableScope) {
		query["ApplicableScope"] = request.ApplicableScope
	}

	if !dara.IsNil(request.ApprovalExemptStatus) {
		query["ApprovalExemptStatus"] = request.ApprovalExemptStatus
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.CloudAccountId) {
		query["CloudAccountId"] = request.CloudAccountId
	}

	if !dara.IsNil(request.CloudAccountResources) {
		query["CloudAccountResources"] = request.CloudAccountResources
	}

	if !dara.IsNil(request.CloudPermissionTemplateName) {
		query["CloudPermissionTemplateName"] = request.CloudPermissionTemplateName
	}

	if !dara.IsNil(request.CloudPermissionTemplateUsageType) {
		query["CloudPermissionTemplateUsageType"] = request.CloudPermissionTemplateUsageType
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.PermissionEntityType) {
		query["PermissionEntityType"] = request.PermissionEntityType
	}

	if !dara.IsNil(request.RoleMaxSessionDurationSeconds) {
		query["RoleMaxSessionDurationSeconds"] = request.RoleMaxSessionDurationSeconds
	}

	if !dara.IsNil(request.StsTokenDefaultDurationSeconds) {
		query["StsTokenDefaultDurationSeconds"] = request.StsTokenDefaultDurationSeconds
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateCloudPermissionTemplate"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateCloudPermissionTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a permission template.
//
// @param request - CreateCloudPermissionTemplateRequest
//
// @return CreateCloudPermissionTemplateResponse
func (client *Client) CreateCloudPermissionTemplate(request *CreateCloudPermissionTemplateRequest) (_result *CreateCloudPermissionTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateCloudPermissionTemplateResponse{}
	_body, _err := client.CreateCloudPermissionTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a conditional access policy.
//
// Description:
//
// Creates a conditional access policy.
//
// @param request - CreateConditionalAccessPolicyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateConditionalAccessPolicyResponse
func (client *Client) CreateConditionalAccessPolicyWithOptions(request *CreateConditionalAccessPolicyRequest, runtime *dara.RuntimeOptions) (_result *CreateConditionalAccessPolicyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.ConditionalAccessPolicyName) {
		query["ConditionalAccessPolicyName"] = request.ConditionalAccessPolicyName
	}

	if !dara.IsNil(request.ConditionalAccessPolicyType) {
		query["ConditionalAccessPolicyType"] = request.ConditionalAccessPolicyType
	}

	if !dara.IsNil(request.ConditionsConfig) {
		query["ConditionsConfig"] = request.ConditionsConfig
	}

	if !dara.IsNil(request.DecisionConfig) {
		query["DecisionConfig"] = request.DecisionConfig
	}

	if !dara.IsNil(request.DecisionType) {
		query["DecisionType"] = request.DecisionType
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.EvaluateAt) {
		query["EvaluateAt"] = request.EvaluateAt
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Priority) {
		query["Priority"] = request.Priority
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateConditionalAccessPolicy"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateConditionalAccessPolicyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a conditional access policy.
//
// Description:
//
// Creates a conditional access policy.
//
// @param request - CreateConditionalAccessPolicyRequest
//
// @return CreateConditionalAccessPolicyResponse
func (client *Client) CreateConditionalAccessPolicy(request *CreateConditionalAccessPolicyRequest) (_result *CreateConditionalAccessPolicyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateConditionalAccessPolicyResponse{}
	_body, _err := client.CreateConditionalAccessPolicyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a credential resource in a specified EIAM instance.
//
// @param request - CreateCredentialRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateCredentialResponse
func (client *Client) CreateCredentialWithOptions(request *CreateCredentialRequest, runtime *dara.RuntimeOptions) (_result *CreateCredentialResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.CredentialContent) {
		query["CredentialContent"] = request.CredentialContent
	}

	if !dara.IsNil(request.CredentialExternalId) {
		query["CredentialExternalId"] = request.CredentialExternalId
	}

	if !dara.IsNil(request.CredentialIdentifier) {
		query["CredentialIdentifier"] = request.CredentialIdentifier
	}

	if !dara.IsNil(request.CredentialName) {
		query["CredentialName"] = request.CredentialName
	}

	if !dara.IsNil(request.CredentialScenarioLabel) {
		query["CredentialScenarioLabel"] = request.CredentialScenarioLabel
	}

	if !dara.IsNil(request.CredentialSharingScope) {
		query["CredentialSharingScope"] = request.CredentialSharingScope
	}

	if !dara.IsNil(request.CredentialSubjectId) {
		query["CredentialSubjectId"] = request.CredentialSubjectId
	}

	if !dara.IsNil(request.CredentialSubjectType) {
		query["CredentialSubjectType"] = request.CredentialSubjectType
	}

	if !dara.IsNil(request.CredentialType) {
		query["CredentialType"] = request.CredentialType
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.ExclusiveUserId) {
		query["ExclusiveUserId"] = request.ExclusiveUserId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateCredential"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateCredentialResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a credential resource in a specified EIAM instance.
//
// @param request - CreateCredentialRequest
//
// @return CreateCredentialResponse
func (client *Client) CreateCredential(request *CreateCredentialRequest) (_result *CreateCredentialResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateCredentialResponse{}
	_body, _err := client.CreateCredentialWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a 
//
// @param request - CreateCredentialProviderRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateCredentialProviderResponse
func (client *Client) CreateCredentialProviderWithOptions(request *CreateCredentialProviderRequest, runtime *dara.RuntimeOptions) (_result *CreateCredentialProviderResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.CredentialProviderConfig) {
		query["CredentialProviderConfig"] = request.CredentialProviderConfig
	}

	if !dara.IsNil(request.CredentialProviderIdentifier) {
		query["CredentialProviderIdentifier"] = request.CredentialProviderIdentifier
	}

	if !dara.IsNil(request.CredentialProviderName) {
		query["CredentialProviderName"] = request.CredentialProviderName
	}

	if !dara.IsNil(request.CredentialProviderType) {
		query["CredentialProviderType"] = request.CredentialProviderType
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateCredentialProvider"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateCredentialProviderResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a credential provider.
//
// @param request - CreateCredentialProviderRequest
//
// @return CreateCredentialProviderResponse
func (client *Client) CreateCredentialProvider(request *CreateCredentialProviderRequest) (_result *CreateCredentialProviderResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateCredentialProviderResponse{}
	_body, _err := client.CreateCredentialProviderWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an extended field.
//
// @param request - CreateCustomFieldRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateCustomFieldResponse
func (client *Client) CreateCustomFieldWithOptions(request *CreateCustomFieldRequest, runtime *dara.RuntimeOptions) (_result *CreateCustomFieldResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DefaultValue) {
		query["DefaultValue"] = request.DefaultValue
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.Encrypted) {
		query["Encrypted"] = request.Encrypted
	}

	if !dara.IsNil(request.EntityType) {
		query["EntityType"] = request.EntityType
	}

	if !dara.IsNil(request.FieldDataConfig) {
		query["FieldDataConfig"] = request.FieldDataConfig
	}

	if !dara.IsNil(request.FieldDataType) {
		query["FieldDataType"] = request.FieldDataType
	}

	if !dara.IsNil(request.FieldDisplayName) {
		query["FieldDisplayName"] = request.FieldDisplayName
	}

	if !dara.IsNil(request.FieldDisplayType) {
		query["FieldDisplayType"] = request.FieldDisplayType
	}

	if !dara.IsNil(request.FieldName) {
		query["FieldName"] = request.FieldName
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Required) {
		query["Required"] = request.Required
	}

	if !dara.IsNil(request.Unique) {
		query["Unique"] = request.Unique
	}

	if !dara.IsNil(request.UserPermission) {
		query["UserPermission"] = request.UserPermission
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateCustomField"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateCustomFieldResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an extended field.
//
// @param request - CreateCustomFieldRequest
//
// @return CreateCustomFieldResponse
func (client *Client) CreateCustomField(request *CreateCustomFieldRequest) (_result *CreateCustomFieldResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateCustomFieldResponse{}
	_body, _err := client.CreateCustomFieldWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a custom privacy policy.
//
// @param request - CreateCustomPrivacyPolicyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateCustomPrivacyPolicyResponse
func (client *Client) CreateCustomPrivacyPolicyWithOptions(request *CreateCustomPrivacyPolicyRequest, runtime *dara.RuntimeOptions) (_result *CreateCustomPrivacyPolicyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.CustomPrivacyPolicyContents) {
		query["CustomPrivacyPolicyContents"] = request.CustomPrivacyPolicyContents
	}

	if !dara.IsNil(request.CustomPrivacyPolicyName) {
		query["CustomPrivacyPolicyName"] = request.CustomPrivacyPolicyName
	}

	if !dara.IsNil(request.DefaultLanguageCode) {
		query["DefaultLanguageCode"] = request.DefaultLanguageCode
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	if !dara.IsNil(request.UserConsentType) {
		query["UserConsentType"] = request.UserConsentType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateCustomPrivacyPolicy"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateCustomPrivacyPolicyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a custom privacy policy.
//
// @param request - CreateCustomPrivacyPolicyRequest
//
// @return CreateCustomPrivacyPolicyResponse
func (client *Client) CreateCustomPrivacyPolicy(request *CreateCustomPrivacyPolicyRequest) (_result *CreateCustomPrivacyPolicyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateCustomPrivacyPolicyResponse{}
	_body, _err := client.CreateCustomPrivacyPolicyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a custom domain name for an EIAM (Entity and Identity Access Management) instance.
//
// @param request - CreateDomainRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDomainResponse
func (client *Client) CreateDomainWithOptions(request *CreateDomainRequest, runtime *dara.RuntimeOptions) (_result *CreateDomainResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
	}

	if !dara.IsNil(request.Filing) {
		query["Filing"] = request.Filing
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDomain"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDomainResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a custom domain name for an EIAM (Entity and Identity Access Management) instance.
//
// @param request - CreateDomainRequest
//
// @return CreateDomainResponse
func (client *Client) CreateDomain(request *CreateDomainRequest) (_result *CreateDomainResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateDomainResponse{}
	_body, _err := client.CreateDomainWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a proxy token for a domain name of an Employee Identity and Access Management (EIAM) instance.
//
// @param request - CreateDomainProxyTokenRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDomainProxyTokenResponse
func (client *Client) CreateDomainProxyTokenWithOptions(request *CreateDomainProxyTokenRequest, runtime *dara.RuntimeOptions) (_result *CreateDomainProxyTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DomainId) {
		query["DomainId"] = request.DomainId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDomainProxyToken"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDomainProxyTokenResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a proxy token for a domain name of an Employee Identity and Access Management (EIAM) instance.
//
// @param request - CreateDomainProxyTokenRequest
//
// @return CreateDomainProxyTokenResponse
func (client *Client) CreateDomainProxyToken(request *CreateDomainProxyTokenRequest) (_result *CreateDomainProxyTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateDomainProxyTokenResponse{}
	_body, _err := client.CreateDomainProxyTokenWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a federated trust source.
//
// @param request - CreateFederatedCredentialProviderRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateFederatedCredentialProviderResponse
func (client *Client) CreateFederatedCredentialProviderWithOptions(request *CreateFederatedCredentialProviderRequest, runtime *dara.RuntimeOptions) (_result *CreateFederatedCredentialProviderResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CloudIdPProviderConfig) {
		query["CloudIdPProviderConfig"] = request.CloudIdPProviderConfig
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.FederatedCredentialProviderName) {
		query["FederatedCredentialProviderName"] = request.FederatedCredentialProviderName
	}

	if !dara.IsNil(request.FederatedCredentialProviderType) {
		query["FederatedCredentialProviderType"] = request.FederatedCredentialProviderType
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NetworkAccessEndpointId) {
		query["NetworkAccessEndpointId"] = request.NetworkAccessEndpointId
	}

	if !dara.IsNil(request.OidcProviderConfig) {
		query["OidcProviderConfig"] = request.OidcProviderConfig
	}

	if !dara.IsNil(request.Pkcs7ProviderConfig) {
		query["Pkcs7ProviderConfig"] = request.Pkcs7ProviderConfig
	}

	if !dara.IsNil(request.PrivateCaProviderConfig) {
		query["PrivateCaProviderConfig"] = request.PrivateCaProviderConfig
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateFederatedCredentialProvider"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateFederatedCredentialProviderResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a federated trust source.
//
// @param request - CreateFederatedCredentialProviderRequest
//
// @return CreateFederatedCredentialProviderResponse
func (client *Client) CreateFederatedCredentialProvider(request *CreateFederatedCredentialProviderRequest) (_result *CreateFederatedCredentialProviderResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateFederatedCredentialProviderResponse{}
	_body, _err := client.CreateFederatedCredentialProviderWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Create an EIAM account group.
//
// @param request - CreateGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateGroupResponse
func (client *Client) CreateGroupWithOptions(request *CreateGroupRequest, runtime *dara.RuntimeOptions) (_result *CreateGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.GroupExternalId) {
		query["GroupExternalId"] = request.GroupExternalId
	}

	if !dara.IsNil(request.GroupName) {
		query["GroupName"] = request.GroupName
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateGroup"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Create an EIAM account group.
//
// @param request - CreateGroupRequest
//
// @return CreateGroupResponse
func (client *Client) CreateGroup(request *CreateGroupRequest) (_result *CreateGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateGroupResponse{}
	_body, _err := client.CreateGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an identity provider.
//
// @param request - CreateIdentityProviderRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateIdentityProviderResponse
func (client *Client) CreateIdentityProviderWithOptions(request *CreateIdentityProviderRequest, runtime *dara.RuntimeOptions) (_result *CreateIdentityProviderResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AuthnConfig) {
		query["AuthnConfig"] = request.AuthnConfig
	}

	if !dara.IsNil(request.AutoCreateUserConfig) {
		query["AutoCreateUserConfig"] = request.AutoCreateUserConfig
	}

	if !dara.IsNil(request.AutoUpdateUserConfig) {
		query["AutoUpdateUserConfig"] = request.AutoUpdateUserConfig
	}

	if !dara.IsNil(request.BindingConfig) {
		query["BindingConfig"] = request.BindingConfig
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.DingtalkAppConfig) {
		query["DingtalkAppConfig"] = request.DingtalkAppConfig
	}

	if !dara.IsNil(request.IdentityProviderName) {
		query["IdentityProviderName"] = request.IdentityProviderName
	}

	if !dara.IsNil(request.IdentityProviderType) {
		query["IdentityProviderType"] = request.IdentityProviderType
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.LarkConfig) {
		query["LarkConfig"] = request.LarkConfig
	}

	if !dara.IsNil(request.LdapConfig) {
		query["LdapConfig"] = request.LdapConfig
	}

	if !dara.IsNil(request.LogoUrl) {
		query["LogoUrl"] = request.LogoUrl
	}

	if !dara.IsNil(request.NetworkAccessEndpointId) {
		query["NetworkAccessEndpointId"] = request.NetworkAccessEndpointId
	}

	if !dara.IsNil(request.OidcConfig) {
		query["OidcConfig"] = request.OidcConfig
	}

	if !dara.IsNil(request.SamlConfig) {
		query["SamlConfig"] = request.SamlConfig
	}

	if !dara.IsNil(request.UdPullConfig) {
		query["UdPullConfig"] = request.UdPullConfig
	}

	if !dara.IsNil(request.UdPushConfig) {
		query["UdPushConfig"] = request.UdPushConfig
	}

	if !dara.IsNil(request.WeComConfig) {
		query["WeComConfig"] = request.WeComConfig
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateIdentityProvider"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateIdentityProviderResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an identity provider.
//
// @param request - CreateIdentityProviderRequest
//
// @return CreateIdentityProviderResponse
func (client *Client) CreateIdentityProvider(request *CreateIdentityProviderRequest) (_result *CreateIdentityProviderResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateIdentityProviderResponse{}
	_body, _err := client.CreateIdentityProviderWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an IdP status check job.
//
// @param request - CreateIdentityProviderStatusCheckJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateIdentityProviderStatusCheckJobResponse
func (client *Client) CreateIdentityProviderStatusCheckJobWithOptions(request *CreateIdentityProviderStatusCheckJobRequest, runtime *dara.RuntimeOptions) (_result *CreateIdentityProviderStatusCheckJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.IdentityProviderId) {
		query["IdentityProviderId"] = request.IdentityProviderId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateIdentityProviderStatusCheckJob"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateIdentityProviderStatusCheckJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an IdP status check job.
//
// @param request - CreateIdentityProviderStatusCheckJobRequest
//
// @return CreateIdentityProviderStatusCheckJobResponse
func (client *Client) CreateIdentityProviderStatusCheckJob(request *CreateIdentityProviderStatusCheckJobRequest) (_result *CreateIdentityProviderStatusCheckJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateIdentityProviderStatusCheckJobResponse{}
	_body, _err := client.CreateIdentityProviderStatusCheckJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an instance. All EIAM product capabilities are provided based on instances.
//
// @param request - CreateInstanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateInstanceResponse
func (client *Client) CreateInstanceWithOptions(request *CreateInstanceRequest, runtime *dara.RuntimeOptions) (_result *CreateInstanceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateInstance"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateInstanceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an instance. All EIAM product capabilities are provided based on instances.
//
// @param request - CreateInstanceRequest
//
// @return CreateInstanceResponse
func (client *Client) CreateInstance(request *CreateInstanceRequest) (_result *CreateInstanceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateInstanceResponse{}
	_body, _err := client.CreateInstanceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a trial license for an instance.
//
// @param request - CreateInstanceTrialLicenseRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateInstanceTrialLicenseResponse
func (client *Client) CreateInstanceTrialLicenseWithOptions(request *CreateInstanceTrialLicenseRequest, runtime *dara.RuntimeOptions) (_result *CreateInstanceTrialLicenseResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateInstanceTrialLicense"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateInstanceTrialLicenseResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a trial license for an instance.
//
// @param request - CreateInstanceTrialLicenseRequest
//
// @return CreateInstanceTrialLicenseResponse
func (client *Client) CreateInstanceTrialLicense(request *CreateInstanceTrialLicenseRequest) (_result *CreateInstanceTrialLicenseResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateInstanceTrialLicenseResponse{}
	_body, _err := client.CreateInstanceTrialLicenseWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a dedicated network endpoint.
//
// @param request - CreateNetworkAccessEndpointRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateNetworkAccessEndpointResponse
func (client *Client) CreateNetworkAccessEndpointWithOptions(request *CreateNetworkAccessEndpointRequest, runtime *dara.RuntimeOptions) (_result *CreateNetworkAccessEndpointResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NetworkAccessEndpointName) {
		query["NetworkAccessEndpointName"] = request.NetworkAccessEndpointName
	}

	if !dara.IsNil(request.VSwitchIds) {
		query["VSwitchIds"] = request.VSwitchIds
	}

	if !dara.IsNil(request.VpcId) {
		query["VpcId"] = request.VpcId
	}

	if !dara.IsNil(request.VpcRegionId) {
		query["VpcRegionId"] = request.VpcRegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateNetworkAccessEndpoint"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateNetworkAccessEndpointResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a dedicated network endpoint.
//
// @param request - CreateNetworkAccessEndpointRequest
//
// @return CreateNetworkAccessEndpointResponse
func (client *Client) CreateNetworkAccessEndpoint(request *CreateNetworkAccessEndpointRequest) (_result *CreateNetworkAccessEndpointResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateNetworkAccessEndpointResponse{}
	_body, _err := client.CreateNetworkAccessEndpointWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a network zone object.
//
// @param request - CreateNetworkZoneRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateNetworkZoneResponse
func (client *Client) CreateNetworkZoneWithOptions(request *CreateNetworkZoneRequest, runtime *dara.RuntimeOptions) (_result *CreateNetworkZoneResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Ipv4Cidrs) {
		query["Ipv4Cidrs"] = request.Ipv4Cidrs
	}

	if !dara.IsNil(request.Ipv6Cidrs) {
		query["Ipv6Cidrs"] = request.Ipv6Cidrs
	}

	if !dara.IsNil(request.NetworkZoneName) {
		query["NetworkZoneName"] = request.NetworkZoneName
	}

	if !dara.IsNil(request.NetworkZoneType) {
		query["NetworkZoneType"] = request.NetworkZoneType
	}

	if !dara.IsNil(request.VpcId) {
		query["VpcId"] = request.VpcId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateNetworkZone"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateNetworkZoneResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a network zone object.
//
// @param request - CreateNetworkZoneRequest
//
// @return CreateNetworkZoneResponse
func (client *Client) CreateNetworkZone(request *CreateNetworkZoneRequest) (_result *CreateNetworkZoneResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateNetworkZoneResponse{}
	_body, _err := client.CreateNetworkZoneWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an EIAM organization under a specified organization.
//
// @param request - CreateOrganizationalUnitRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateOrganizationalUnitResponse
func (client *Client) CreateOrganizationalUnitWithOptions(request *CreateOrganizationalUnitRequest, runtime *dara.RuntimeOptions) (_result *CreateOrganizationalUnitResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.OrganizationalUnitExternalId) {
		query["OrganizationalUnitExternalId"] = request.OrganizationalUnitExternalId
	}

	if !dara.IsNil(request.OrganizationalUnitName) {
		query["OrganizationalUnitName"] = request.OrganizationalUnitName
	}

	if !dara.IsNil(request.ParentId) {
		query["ParentId"] = request.ParentId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateOrganizationalUnit"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateOrganizationalUnitResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an EIAM organization under a specified organization.
//
// @param request - CreateOrganizationalUnitRequest
//
// @return CreateOrganizationalUnitResponse
func (client *Client) CreateOrganizationalUnit(request *CreateOrganizationalUnitRequest) (_result *CreateOrganizationalUnitResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateOrganizationalUnitResponse{}
	_body, _err := client.CreateOrganizationalUnitWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a scope permission under the specified resource server.
//
// @param request - CreateResourceServerScopeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateResourceServerScopeResponse
func (client *Client) CreateResourceServerScopeWithOptions(request *CreateResourceServerScopeRequest, runtime *dara.RuntimeOptions) (_result *CreateResourceServerScopeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.AuthorizationType) {
		query["AuthorizationType"] = request.AuthorizationType
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ResourceServerScopeName) {
		query["ResourceServerScopeName"] = request.ResourceServerScopeName
	}

	if !dara.IsNil(request.ResourceServerScopeType) {
		query["ResourceServerScopeType"] = request.ResourceServerScopeType
	}

	if !dara.IsNil(request.ResourceServerScopeValue) {
		query["ResourceServerScopeValue"] = request.ResourceServerScopeValue
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateResourceServerScope"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateResourceServerScopeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a scope permission under the specified resource server.
//
// @param request - CreateResourceServerScopeRequest
//
// @return CreateResourceServerScopeResponse
func (client *Client) CreateResourceServerScope(request *CreateResourceServerScopeRequest) (_result *CreateResourceServerScopeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateResourceServerScopeResponse{}
	_body, _err := client.CreateResourceServerScopeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a trusted origin.
//
// @param request - CreateTrustedOriginRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateTrustedOriginResponse
func (client *Client) CreateTrustedOriginWithOptions(request *CreateTrustedOriginRequest, runtime *dara.RuntimeOptions) (_result *CreateTrustedOriginResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Origin) {
		query["Origin"] = request.Origin
	}

	if !dara.IsNil(request.TrustOriginName) {
		query["TrustOriginName"] = request.TrustOriginName
	}

	if !dara.IsNil(request.TrustedOriginScene) {
		query["TrustedOriginScene"] = request.TrustedOriginScene
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateTrustedOrigin"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateTrustedOriginResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a trusted origin.
//
// @param request - CreateTrustedOriginRequest
//
// @return CreateTrustedOriginResponse
func (client *Client) CreateTrustedOrigin(request *CreateTrustedOriginRequest) (_result *CreateTrustedOriginResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateTrustedOriginResponse{}
	_body, _err := client.CreateTrustedOriginWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an EIAM account under a specified EIAM instance.
//
// @param request - CreateUserRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateUserResponse
func (client *Client) CreateUserWithOptions(request *CreateUserRequest, runtime *dara.RuntimeOptions) (_result *CreateUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.CustomFields) {
		query["CustomFields"] = request.CustomFields
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.DisplayName) {
		query["DisplayName"] = request.DisplayName
	}

	if !dara.IsNil(request.Email) {
		query["Email"] = request.Email
	}

	if !dara.IsNil(request.EmailVerified) {
		query["EmailVerified"] = request.EmailVerified
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.OrganizationalUnitIds) {
		query["OrganizationalUnitIds"] = request.OrganizationalUnitIds
	}

	if !dara.IsNil(request.Password) {
		query["Password"] = request.Password
	}

	if !dara.IsNil(request.PasswordInitializationConfig) {
		query["PasswordInitializationConfig"] = request.PasswordInitializationConfig
	}

	if !dara.IsNil(request.PhoneNumber) {
		query["PhoneNumber"] = request.PhoneNumber
	}

	if !dara.IsNil(request.PhoneNumberVerified) {
		query["PhoneNumberVerified"] = request.PhoneNumberVerified
	}

	if !dara.IsNil(request.PhoneRegion) {
		query["PhoneRegion"] = request.PhoneRegion
	}

	if !dara.IsNil(request.PrimaryOrganizationalUnitId) {
		query["PrimaryOrganizationalUnitId"] = request.PrimaryOrganizationalUnitId
	}

	if !dara.IsNil(request.UserExternalId) {
		query["UserExternalId"] = request.UserExternalId
	}

	if !dara.IsNil(request.Username) {
		query["Username"] = request.Username
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateUser"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateUserResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an EIAM account under a specified EIAM instance.
//
// @param request - CreateUserRequest
//
// @return CreateUserResponse
func (client *Client) CreateUser(request *CreateUserRequest) (_result *CreateUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateUserResponse{}
	_body, _err := client.CreateUserWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Removes privileged access hosting for a cloud account.
//
// @param request - DeactivateCloudAccountPrivilegeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeactivateCloudAccountPrivilegeResponse
func (client *Client) DeactivateCloudAccountPrivilegeWithOptions(request *DeactivateCloudAccountPrivilegeRequest, runtime *dara.RuntimeOptions) (_result *DeactivateCloudAccountPrivilegeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.CloudAccountId) {
		query["CloudAccountId"] = request.CloudAccountId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeactivateCloudAccountPrivilege"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeactivateCloudAccountPrivilegeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Removes privileged access hosting for a cloud account.
//
// @param request - DeactivateCloudAccountPrivilegeRequest
//
// @return DeactivateCloudAccountPrivilegeResponse
func (client *Client) DeactivateCloudAccountPrivilege(request *DeactivateCloudAccountPrivilegeRequest) (_result *DeactivateCloudAccountPrivilegeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeactivateCloudAccountPrivilegeResponse{}
	_body, _err := client.DeactivateCloudAccountPrivilegeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an EIAM application resource.
//
// Description:
//
// Before deleting a specified EIAM application, make sure the application is no longer in use. After the application is deleted, all configuration data is permanently deleted and cannot be recovered.
//
// @param request - DeleteApplicationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteApplicationResponse
func (client *Client) DeleteApplicationWithOptions(request *DeleteApplicationRequest, runtime *dara.RuntimeOptions) (_result *DeleteApplicationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteApplication"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteApplicationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an EIAM application resource.
//
// Description:
//
// Before deleting a specified EIAM application, make sure the application is no longer in use. After the application is deleted, all configuration data is permanently deleted and cannot be recovered.
//
// @param request - DeleteApplicationRequest
//
// @return DeleteApplicationResponse
func (client *Client) DeleteApplication(request *DeleteApplicationRequest) (_result *DeleteApplicationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteApplicationResponse{}
	_body, _err := client.DeleteApplicationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a client secret for an EIAM application.
//
// @param request - DeleteApplicationClientSecretRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteApplicationClientSecretResponse
func (client *Client) DeleteApplicationClientSecretWithOptions(request *DeleteApplicationClientSecretRequest, runtime *dara.RuntimeOptions) (_result *DeleteApplicationClientSecretResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.SecretId) {
		query["SecretId"] = request.SecretId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteApplicationClientSecret"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteApplicationClientSecretResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a client secret for an EIAM application.
//
// @param request - DeleteApplicationClientSecretRequest
//
// @return DeleteApplicationClientSecretResponse
func (client *Client) DeleteApplicationClientSecret(request *DeleteApplicationClientSecretRequest) (_result *DeleteApplicationClientSecretResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteApplicationClientSecretResponse{}
	_body, _err := client.DeleteApplicationClientSecretWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a federated identity credential for an application.
//
// @param request - DeleteApplicationFederatedCredentialRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteApplicationFederatedCredentialResponse
func (client *Client) DeleteApplicationFederatedCredentialWithOptions(request *DeleteApplicationFederatedCredentialRequest, runtime *dara.RuntimeOptions) (_result *DeleteApplicationFederatedCredentialResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationFederatedCredentialId) {
		query["ApplicationFederatedCredentialId"] = request.ApplicationFederatedCredentialId
	}

	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteApplicationFederatedCredential"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteApplicationFederatedCredentialResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a federated identity credential for an application.
//
// @param request - DeleteApplicationFederatedCredentialRequest
//
// @return DeleteApplicationFederatedCredentialResponse
func (client *Client) DeleteApplicationFederatedCredential(request *DeleteApplicationFederatedCredentialRequest) (_result *DeleteApplicationFederatedCredentialResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteApplicationFederatedCredentialResponse{}
	_body, _err := client.DeleteApplicationFederatedCredentialWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an application role.
//
// @param request - DeleteApplicationRoleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteApplicationRoleResponse
func (client *Client) DeleteApplicationRoleWithOptions(request *DeleteApplicationRoleRequest, runtime *dara.RuntimeOptions) (_result *DeleteApplicationRoleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.ApplicationRoleId) {
		query["ApplicationRoleId"] = request.ApplicationRoleId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteApplicationRole"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteApplicationRoleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an application role.
//
// @param request - DeleteApplicationRoleRequest
//
// @return DeleteApplicationRoleResponse
func (client *Client) DeleteApplicationRole(request *DeleteApplicationRoleRequest) (_result *DeleteApplicationRoleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteApplicationRoleResponse{}
	_body, _err := client.DeleteApplicationRoleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an application token.
//
// @param request - DeleteApplicationTokenRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteApplicationTokenResponse
func (client *Client) DeleteApplicationTokenWithOptions(request *DeleteApplicationTokenRequest, runtime *dara.RuntimeOptions) (_result *DeleteApplicationTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.ApplicationTokenId) {
		query["ApplicationTokenId"] = request.ApplicationTokenId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteApplicationToken"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteApplicationTokenResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an application token.
//
// @param request - DeleteApplicationTokenRequest
//
// @return DeleteApplicationTokenResponse
func (client *Client) DeleteApplicationToken(request *DeleteApplicationTokenRequest) (_result *DeleteApplicationTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteApplicationTokenResponse{}
	_body, _err := client.DeleteApplicationTokenWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an authorization resource.
//
// @param request - DeleteAuthorizationResourceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteAuthorizationResourceResponse
func (client *Client) DeleteAuthorizationResourceWithOptions(request *DeleteAuthorizationResourceRequest, runtime *dara.RuntimeOptions) (_result *DeleteAuthorizationResourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AuthorizationResourceId) {
		query["AuthorizationResourceId"] = request.AuthorizationResourceId
	}

	if !dara.IsNil(request.AuthorizationRuleId) {
		query["AuthorizationRuleId"] = request.AuthorizationRuleId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteAuthorizationResource"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteAuthorizationResourceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an authorization resource.
//
// @param request - DeleteAuthorizationResourceRequest
//
// @return DeleteAuthorizationResourceResponse
func (client *Client) DeleteAuthorizationResource(request *DeleteAuthorizationResourceRequest) (_result *DeleteAuthorizationResourceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteAuthorizationResourceResponse{}
	_body, _err := client.DeleteAuthorizationResourceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an authorization rule. An authorization rule can be deleted only when it is disabled.
//
// @param request - DeleteAuthorizationRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteAuthorizationRuleResponse
func (client *Client) DeleteAuthorizationRuleWithOptions(request *DeleteAuthorizationRuleRequest, runtime *dara.RuntimeOptions) (_result *DeleteAuthorizationRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AuthorizationRuleId) {
		query["AuthorizationRuleId"] = request.AuthorizationRuleId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteAuthorizationRule"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteAuthorizationRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an authorization rule. An authorization rule can be deleted only when it is disabled.
//
// @param request - DeleteAuthorizationRuleRequest
//
// @return DeleteAuthorizationRuleResponse
func (client *Client) DeleteAuthorizationRule(request *DeleteAuthorizationRuleRequest) (_result *DeleteAuthorizationRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteAuthorizationRuleResponse{}
	_body, _err := client.DeleteAuthorizationRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a brand.
//
// @param request - DeleteBrandRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteBrandResponse
func (client *Client) DeleteBrandWithOptions(request *DeleteBrandRequest, runtime *dara.RuntimeOptions) (_result *DeleteBrandResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BrandId) {
		query["BrandId"] = request.BrandId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteBrand"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteBrandResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a brand.
//
// @param request - DeleteBrandRequest
//
// @return DeleteBrandResponse
func (client *Client) DeleteBrand(request *DeleteBrandRequest) (_result *DeleteBrandResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteBrandResponse{}
	_body, _err := client.DeleteBrandWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a specified application ClientPublicKey.
//
// @param request - DeleteClientPublicKeyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteClientPublicKeyResponse
func (client *Client) DeleteClientPublicKeyWithOptions(request *DeleteClientPublicKeyRequest, runtime *dara.RuntimeOptions) (_result *DeleteClientPublicKeyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.ClientPublicKeyId) {
		query["ClientPublicKeyId"] = request.ClientPublicKeyId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteClientPublicKey"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteClientPublicKeyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a specified application ClientPublicKey.
//
// @param request - DeleteClientPublicKeyRequest
//
// @return DeleteClientPublicKeyResponse
func (client *Client) DeleteClientPublicKey(request *DeleteClientPublicKeyRequest) (_result *DeleteClientPublicKeyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteClientPublicKeyResponse{}
	_body, _err := client.DeleteClientPublicKeyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a cloud account resource.
//
// @param request - DeleteCloudAccountRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteCloudAccountResponse
func (client *Client) DeleteCloudAccountWithOptions(request *DeleteCloudAccountRequest, runtime *dara.RuntimeOptions) (_result *DeleteCloudAccountResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CloudAccountId) {
		query["CloudAccountId"] = request.CloudAccountId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteCloudAccount"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteCloudAccountResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a cloud account resource.
//
// @param request - DeleteCloudAccountRequest
//
// @return DeleteCloudAccountResponse
func (client *Client) DeleteCloudAccount(request *DeleteCloudAccountRequest) (_result *DeleteCloudAccountResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteCloudAccountResponse{}
	_body, _err := client.DeleteCloudAccountWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a cloud role resource under a specified cloud account resource.
//
// Description:
//
// Before deleting a specified cloud role, ensure that the cloud role is disabled. After the cloud role is deleted, all data related to the cloud role is deleted and cannot be recovered.
//
// @param request - DeleteCloudAccountRoleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteCloudAccountRoleResponse
func (client *Client) DeleteCloudAccountRoleWithOptions(request *DeleteCloudAccountRoleRequest, runtime *dara.RuntimeOptions) (_result *DeleteCloudAccountRoleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CloudAccountId) {
		query["CloudAccountId"] = request.CloudAccountId
	}

	if !dara.IsNil(request.CloudAccountRoleId) {
		query["CloudAccountRoleId"] = request.CloudAccountRoleId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteCloudAccountRole"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteCloudAccountRoleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a cloud role resource under a specified cloud account resource.
//
// Description:
//
// Before deleting a specified cloud role, ensure that the cloud role is disabled. After the cloud role is deleted, all data related to the cloud role is deleted and cannot be recovered.
//
// @param request - DeleteCloudAccountRoleRequest
//
// @return DeleteCloudAccountRoleResponse
func (client *Client) DeleteCloudAccountRole(request *DeleteCloudAccountRoleRequest) (_result *DeleteCloudAccountRoleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteCloudAccountRoleResponse{}
	_body, _err := client.DeleteCloudAccountRoleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a permission template.
//
// @param request - DeleteCloudPermissionTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteCloudPermissionTemplateResponse
func (client *Client) DeleteCloudPermissionTemplateWithOptions(request *DeleteCloudPermissionTemplateRequest, runtime *dara.RuntimeOptions) (_result *DeleteCloudPermissionTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CloudAccountId) {
		query["CloudAccountId"] = request.CloudAccountId
	}

	if !dara.IsNil(request.CloudPermissionTemplateId) {
		query["CloudPermissionTemplateId"] = request.CloudPermissionTemplateId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteCloudPermissionTemplate"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteCloudPermissionTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a permission template.
//
// @param request - DeleteCloudPermissionTemplateRequest
//
// @return DeleteCloudPermissionTemplateResponse
func (client *Client) DeleteCloudPermissionTemplate(request *DeleteCloudPermissionTemplateRequest) (_result *DeleteCloudPermissionTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteCloudPermissionTemplateResponse{}
	_body, _err := client.DeleteCloudPermissionTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a conditional access policy.
//
// Description:
//
// Before deleting a specified conditional access policy, ensure that the policy is no longer in use. After the policy is deleted, all configuration data is deleted and cannot be recovered.
//
// @param request - DeleteConditionalAccessPolicyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteConditionalAccessPolicyResponse
func (client *Client) DeleteConditionalAccessPolicyWithOptions(request *DeleteConditionalAccessPolicyRequest, runtime *dara.RuntimeOptions) (_result *DeleteConditionalAccessPolicyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConditionalAccessPolicyId) {
		query["ConditionalAccessPolicyId"] = request.ConditionalAccessPolicyId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteConditionalAccessPolicy"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteConditionalAccessPolicyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a conditional access policy.
//
// Description:
//
// Before deleting a specified conditional access policy, ensure that the policy is no longer in use. After the policy is deleted, all configuration data is deleted and cannot be recovered.
//
// @param request - DeleteConditionalAccessPolicyRequest
//
// @return DeleteConditionalAccessPolicyResponse
func (client *Client) DeleteConditionalAccessPolicy(request *DeleteConditionalAccessPolicyRequest) (_result *DeleteConditionalAccessPolicyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteConditionalAccessPolicyResponse{}
	_body, _err := client.DeleteConditionalAccessPolicyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a credential resource.
//
// @param request - DeleteCredentialRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteCredentialResponse
func (client *Client) DeleteCredentialWithOptions(request *DeleteCredentialRequest, runtime *dara.RuntimeOptions) (_result *DeleteCredentialResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CredentialId) {
		query["CredentialId"] = request.CredentialId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteCredential"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteCredentialResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a credential resource.
//
// @param request - DeleteCredentialRequest
//
// @return DeleteCredentialResponse
func (client *Client) DeleteCredential(request *DeleteCredentialRequest) (_result *DeleteCredentialResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteCredentialResponse{}
	_body, _err := client.DeleteCredentialWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a credential provider.
//
// @param request - DeleteCredentialProviderRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteCredentialProviderResponse
func (client *Client) DeleteCredentialProviderWithOptions(request *DeleteCredentialProviderRequest, runtime *dara.RuntimeOptions) (_result *DeleteCredentialProviderResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CredentialProviderId) {
		query["CredentialProviderId"] = request.CredentialProviderId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteCredentialProvider"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteCredentialProviderResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a credential provider.
//
// @param request - DeleteCredentialProviderRequest
//
// @return DeleteCredentialProviderResponse
func (client *Client) DeleteCredentialProvider(request *DeleteCredentialProviderRequest) (_result *DeleteCredentialProviderResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteCredentialProviderResponse{}
	_body, _err := client.DeleteCredentialProviderWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an extension field.
//
// @param request - DeleteCustomFieldRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteCustomFieldResponse
func (client *Client) DeleteCustomFieldWithOptions(request *DeleteCustomFieldRequest, runtime *dara.RuntimeOptions) (_result *DeleteCustomFieldResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FieldId) {
		query["FieldId"] = request.FieldId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteCustomField"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteCustomFieldResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an extension field.
//
// @param request - DeleteCustomFieldRequest
//
// @return DeleteCustomFieldResponse
func (client *Client) DeleteCustomField(request *DeleteCustomFieldRequest) (_result *DeleteCustomFieldResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteCustomFieldResponse{}
	_body, _err := client.DeleteCustomFieldWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes custom terms.
//
// @param request - DeleteCustomPrivacyPolicyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteCustomPrivacyPolicyResponse
func (client *Client) DeleteCustomPrivacyPolicyWithOptions(request *DeleteCustomPrivacyPolicyRequest, runtime *dara.RuntimeOptions) (_result *DeleteCustomPrivacyPolicyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CustomPrivacyPolicyId) {
		query["CustomPrivacyPolicyId"] = request.CustomPrivacyPolicyId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteCustomPrivacyPolicy"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteCustomPrivacyPolicyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes custom terms.
//
// @param request - DeleteCustomPrivacyPolicyRequest
//
// @return DeleteCustomPrivacyPolicyResponse
func (client *Client) DeleteCustomPrivacyPolicy(request *DeleteCustomPrivacyPolicyRequest) (_result *DeleteCustomPrivacyPolicyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteCustomPrivacyPolicyResponse{}
	_body, _err := client.DeleteCustomPrivacyPolicyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a custom domain name of a specified EIAM instance. Deletion of the initial domain name and default domain name of the instance is rejected.
//
// @param request - DeleteDomainRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteDomainResponse
func (client *Client) DeleteDomainWithOptions(request *DeleteDomainRequest, runtime *dara.RuntimeOptions) (_result *DeleteDomainResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DomainId) {
		query["DomainId"] = request.DomainId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDomain"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteDomainResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a custom domain name of a specified EIAM instance. Deletion of the initial domain name and default domain name of the instance is rejected.
//
// @param request - DeleteDomainRequest
//
// @return DeleteDomainResponse
func (client *Client) DeleteDomain(request *DeleteDomainRequest) (_result *DeleteDomainResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteDomainResponse{}
	_body, _err := client.DeleteDomainWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes the proxy token for a specified domain name of an EIAM instance. Only disabled proxy tokens can be deleted.
//
// @param request - DeleteDomainProxyTokenRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteDomainProxyTokenResponse
func (client *Client) DeleteDomainProxyTokenWithOptions(request *DeleteDomainProxyTokenRequest, runtime *dara.RuntimeOptions) (_result *DeleteDomainProxyTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DomainId) {
		query["DomainId"] = request.DomainId
	}

	if !dara.IsNil(request.DomainProxyTokenId) {
		query["DomainProxyTokenId"] = request.DomainProxyTokenId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDomainProxyToken"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteDomainProxyTokenResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes the proxy token for a specified domain name of an EIAM instance. Only disabled proxy tokens can be deleted.
//
// @param request - DeleteDomainProxyTokenRequest
//
// @return DeleteDomainProxyTokenResponse
func (client *Client) DeleteDomainProxyToken(request *DeleteDomainProxyTokenRequest) (_result *DeleteDomainProxyTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteDomainProxyTokenResponse{}
	_body, _err := client.DeleteDomainProxyTokenWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a federated trust source.
//
// @param request - DeleteFederatedCredentialProviderRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteFederatedCredentialProviderResponse
func (client *Client) DeleteFederatedCredentialProviderWithOptions(request *DeleteFederatedCredentialProviderRequest, runtime *dara.RuntimeOptions) (_result *DeleteFederatedCredentialProviderResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FederatedCredentialProviderId) {
		query["FederatedCredentialProviderId"] = request.FederatedCredentialProviderId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteFederatedCredentialProvider"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteFederatedCredentialProviderResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a federated trust source.
//
// @param request - DeleteFederatedCredentialProviderRequest
//
// @return DeleteFederatedCredentialProviderResponse
func (client *Client) DeleteFederatedCredentialProvider(request *DeleteFederatedCredentialProviderRequest) (_result *DeleteFederatedCredentialProviderResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteFederatedCredentialProviderResponse{}
	_body, _err := client.DeleteFederatedCredentialProviderWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Delete an EIAM account group.
//
// @param request - DeleteGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteGroupResponse
func (client *Client) DeleteGroupWithOptions(request *DeleteGroupRequest, runtime *dara.RuntimeOptions) (_result *DeleteGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GroupId) {
		query["GroupId"] = request.GroupId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteGroup"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Delete an EIAM account group.
//
// @param request - DeleteGroupRequest
//
// @return DeleteGroupResponse
func (client *Client) DeleteGroup(request *DeleteGroupRequest) (_result *DeleteGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteGroupResponse{}
	_body, _err := client.DeleteGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an identity provider.
//
// @param request - DeleteIdentityProviderRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteIdentityProviderResponse
func (client *Client) DeleteIdentityProviderWithOptions(request *DeleteIdentityProviderRequest, runtime *dara.RuntimeOptions) (_result *DeleteIdentityProviderResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.IdentityProviderId) {
		query["IdentityProviderId"] = request.IdentityProviderId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteIdentityProvider"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteIdentityProviderResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an identity provider.
//
// @param request - DeleteIdentityProviderRequest
//
// @return DeleteIdentityProviderResponse
func (client *Client) DeleteIdentityProvider(request *DeleteIdentityProviderRequest) (_result *DeleteIdentityProviderResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteIdentityProviderResponse{}
	_body, _err := client.DeleteIdentityProviderWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an EIAM instance that is no longer in use.
//
// Description:
//
// Ensure that the instance is no longer in use. After an EIAM instance is deleted, all related data is deleted.
//
// @param request - DeleteInstanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteInstanceResponse
func (client *Client) DeleteInstanceWithOptions(request *DeleteInstanceRequest, runtime *dara.RuntimeOptions) (_result *DeleteInstanceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteInstance"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteInstanceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an EIAM instance that is no longer in use.
//
// Description:
//
// Ensure that the instance is no longer in use. After an EIAM instance is deleted, all related data is deleted.
//
// @param request - DeleteInstanceRequest
//
// @return DeleteInstanceResponse
func (client *Client) DeleteInstance(request *DeleteInstanceRequest) (_result *DeleteInstanceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteInstanceResponse{}
	_body, _err := client.DeleteInstanceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a dedicated network access endpoint.
//
// @param request - DeleteNetworkAccessEndpointRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteNetworkAccessEndpointResponse
func (client *Client) DeleteNetworkAccessEndpointWithOptions(request *DeleteNetworkAccessEndpointRequest, runtime *dara.RuntimeOptions) (_result *DeleteNetworkAccessEndpointResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NetworkAccessEndpointId) {
		query["NetworkAccessEndpointId"] = request.NetworkAccessEndpointId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteNetworkAccessEndpoint"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteNetworkAccessEndpointResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a dedicated network access endpoint.
//
// @param request - DeleteNetworkAccessEndpointRequest
//
// @return DeleteNetworkAccessEndpointResponse
func (client *Client) DeleteNetworkAccessEndpoint(request *DeleteNetworkAccessEndpointRequest) (_result *DeleteNetworkAccessEndpointResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteNetworkAccessEndpointResponse{}
	_body, _err := client.DeleteNetworkAccessEndpointWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a network zone object.
//
// @param request - DeleteNetworkZoneRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteNetworkZoneResponse
func (client *Client) DeleteNetworkZoneWithOptions(request *DeleteNetworkZoneRequest, runtime *dara.RuntimeOptions) (_result *DeleteNetworkZoneResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NetworkZoneId) {
		query["NetworkZoneId"] = request.NetworkZoneId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteNetworkZone"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteNetworkZoneResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a network zone object.
//
// @param request - DeleteNetworkZoneRequest
//
// @return DeleteNetworkZoneResponse
func (client *Client) DeleteNetworkZone(request *DeleteNetworkZoneRequest) (_result *DeleteNetworkZoneResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteNetworkZoneResponse{}
	_body, _err := client.DeleteNetworkZoneWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a specified EIAM organization. The deletion fails if the organization contains EIAM accounts or sub-organizations.
//
// @param request - DeleteOrganizationalUnitRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteOrganizationalUnitResponse
func (client *Client) DeleteOrganizationalUnitWithOptions(request *DeleteOrganizationalUnitRequest, runtime *dara.RuntimeOptions) (_result *DeleteOrganizationalUnitResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.OrganizationalUnitId) {
		query["OrganizationalUnitId"] = request.OrganizationalUnitId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteOrganizationalUnit"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteOrganizationalUnitResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a specified EIAM organization. The deletion fails if the organization contains EIAM accounts or sub-organizations.
//
// @param request - DeleteOrganizationalUnitRequest
//
// @return DeleteOrganizationalUnitResponse
func (client *Client) DeleteOrganizationalUnit(request *DeleteOrganizationalUnitRequest) (_result *DeleteOrganizationalUnitResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteOrganizationalUnitResponse{}
	_body, _err := client.DeleteOrganizationalUnitWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes all data of a specified organization and can force delete all accounts and sub-organizations under the organization.
//
// @param request - DeleteOrganizationalUnitChildrenRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteOrganizationalUnitChildrenResponse
func (client *Client) DeleteOrganizationalUnitChildrenWithOptions(request *DeleteOrganizationalUnitChildrenRequest, runtime *dara.RuntimeOptions) (_result *DeleteOrganizationalUnitChildrenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.OrganizationalUnitId) {
		query["OrganizationalUnitId"] = request.OrganizationalUnitId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteOrganizationalUnitChildren"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteOrganizationalUnitChildrenResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes all data of a specified organization and can force delete all accounts and sub-organizations under the organization.
//
// @param request - DeleteOrganizationalUnitChildrenRequest
//
// @return DeleteOrganizationalUnitChildrenResponse
func (client *Client) DeleteOrganizationalUnitChildren(request *DeleteOrganizationalUnitChildrenRequest) (_result *DeleteOrganizationalUnitChildrenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteOrganizationalUnitChildrenResponse{}
	_body, _err := client.DeleteOrganizationalUnitChildrenWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes the scope permissions of a specified resource server.
//
// @param request - DeleteResourceServerScopeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteResourceServerScopeResponse
func (client *Client) DeleteResourceServerScopeWithOptions(request *DeleteResourceServerScopeRequest, runtime *dara.RuntimeOptions) (_result *DeleteResourceServerScopeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ResourceServerScopeId) {
		query["ResourceServerScopeId"] = request.ResourceServerScopeId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteResourceServerScope"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteResourceServerScopeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes the scope permissions of a specified resource server.
//
// @param request - DeleteResourceServerScopeRequest
//
// @return DeleteResourceServerScopeResponse
func (client *Client) DeleteResourceServerScope(request *DeleteResourceServerScopeRequest) (_result *DeleteResourceServerScopeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteResourceServerScopeResponse{}
	_body, _err := client.DeleteResourceServerScopeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a trusted origin from a specified EIAM instance.
//
// Description:
//
// Deletes a trusted origin from a specified EIAM instance.
//
// @param request - DeleteTrustedOriginRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteTrustedOriginResponse
func (client *Client) DeleteTrustedOriginWithOptions(request *DeleteTrustedOriginRequest, runtime *dara.RuntimeOptions) (_result *DeleteTrustedOriginResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.TrustedOriginId) {
		query["TrustedOriginId"] = request.TrustedOriginId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteTrustedOrigin"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteTrustedOriginResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a trusted origin from a specified EIAM instance.
//
// Description:
//
// Deletes a trusted origin from a specified EIAM instance.
//
// @param request - DeleteTrustedOriginRequest
//
// @return DeleteTrustedOriginResponse
func (client *Client) DeleteTrustedOrigin(request *DeleteTrustedOriginRequest) (_result *DeleteTrustedOriginResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteTrustedOriginResponse{}
	_body, _err := client.DeleteTrustedOriginWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a specified EIAM account and clears all information related to the account.
//
// @param request - DeleteUserRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteUserResponse
func (client *Client) DeleteUserWithOptions(request *DeleteUserRequest, runtime *dara.RuntimeOptions) (_result *DeleteUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.UserId) {
		query["UserId"] = request.UserId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteUser"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteUserResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a specified EIAM account and clears all information related to the account.
//
// @param request - DeleteUserRequest
//
// @return DeleteUserResponse
func (client *Client) DeleteUser(request *DeleteUserRequest) (_result *DeleteUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteUserResponse{}
	_body, _err := client.DeleteUserWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes multiple accounts.
//
// @param request - DeleteUsersRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteUsersResponse
func (client *Client) DeleteUsersWithOptions(request *DeleteUsersRequest, runtime *dara.RuntimeOptions) (_result *DeleteUsersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.UserIds) {
		query["UserIds"] = request.UserIds
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteUsers"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteUsersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes multiple accounts.
//
// @param request - DeleteUsersRequest
//
// @return DeleteUsersResponse
func (client *Client) DeleteUsers(request *DeleteUsersRequest) (_result *DeleteUsersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteUsersResponse{}
	_body, _err := client.DeleteUsersWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a specified WebAuthn authenticator name.
//
// @param request - DeleteWebAuthnAuthenticatorRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteWebAuthnAuthenticatorResponse
func (client *Client) DeleteWebAuthnAuthenticatorWithOptions(request *DeleteWebAuthnAuthenticatorRequest, runtime *dara.RuntimeOptions) (_result *DeleteWebAuthnAuthenticatorResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AuthenticatorId) {
		query["AuthenticatorId"] = request.AuthenticatorId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.UserId) {
		query["UserId"] = request.UserId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteWebAuthnAuthenticator"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteWebAuthnAuthenticatorResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a specified WebAuthn authenticator name.
//
// @param request - DeleteWebAuthnAuthenticatorRequest
//
// @return DeleteWebAuthnAuthenticatorResponse
func (client *Client) DeleteWebAuthnAuthenticator(request *DeleteWebAuthnAuthenticatorRequest) (_result *DeleteWebAuthnAuthenticatorResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteWebAuthnAuthenticatorResponse{}
	_body, _err := client.DeleteWebAuthnAuthenticatorWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables an application by changing its status from enabled to disabled, making all capabilities of the application unavailable.
//
// Description:
//
// When you change an application from the enabled state to the disabled state, all features of the application become unavailable (such as SSO and account synchronization). Confirm that you are aware of the risks that this operation may cause.
//
// @param request - DisableApplicationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableApplicationResponse
func (client *Client) DisableApplicationWithOptions(request *DisableApplicationRequest, runtime *dara.RuntimeOptions) (_result *DisableApplicationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableApplication"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableApplicationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables an application by changing its status from enabled to disabled, making all capabilities of the application unavailable.
//
// Description:
//
// When you change an application from the enabled state to the disabled state, all features of the application become unavailable (such as SSO and account synchronization). Confirm that you are aware of the risks that this operation may cause.
//
// @param request - DisableApplicationRequest
//
// @return DisableApplicationResponse
func (client *Client) DisableApplication(request *DisableApplicationRequest) (_result *DisableApplicationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableApplicationResponse{}
	_body, _err := client.DisableApplicationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables the Developer API call feature for an EIAM application.
//
// @param request - DisableApplicationApiInvokeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableApplicationApiInvokeResponse
func (client *Client) DisableApplicationApiInvokeWithOptions(request *DisableApplicationApiInvokeRequest, runtime *dara.RuntimeOptions) (_result *DisableApplicationApiInvokeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableApplicationApiInvoke"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableApplicationApiInvokeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables the Developer API call feature for an EIAM application.
//
// @param request - DisableApplicationApiInvokeRequest
//
// @return DisableApplicationApiInvokeResponse
func (client *Client) DisableApplicationApiInvoke(request *DisableApplicationApiInvokeRequest) (_result *DisableApplicationApiInvokeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableApplicationApiInvokeResponse{}
	_body, _err := client.DisableApplicationApiInvokeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables a client key of an Employee Identity and Access Management (EIAM) application.
//
// @param request - DisableApplicationClientSecretRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableApplicationClientSecretResponse
func (client *Client) DisableApplicationClientSecretWithOptions(request *DisableApplicationClientSecretRequest, runtime *dara.RuntimeOptions) (_result *DisableApplicationClientSecretResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.SecretId) {
		query["SecretId"] = request.SecretId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableApplicationClientSecret"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableApplicationClientSecretResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables a client key of an Employee Identity and Access Management (EIAM) application.
//
// @param request - DisableApplicationClientSecretRequest
//
// @return DisableApplicationClientSecretResponse
func (client *Client) DisableApplicationClientSecret(request *DisableApplicationClientSecretRequest) (_result *DisableApplicationClientSecretResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableApplicationClientSecretResponse{}
	_body, _err := client.DisableApplicationClientSecretWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables a federated identity credential for an application.
//
// @param request - DisableApplicationFederatedCredentialRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableApplicationFederatedCredentialResponse
func (client *Client) DisableApplicationFederatedCredentialWithOptions(request *DisableApplicationFederatedCredentialRequest, runtime *dara.RuntimeOptions) (_result *DisableApplicationFederatedCredentialResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationFederatedCredentialId) {
		query["ApplicationFederatedCredentialId"] = request.ApplicationFederatedCredentialId
	}

	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableApplicationFederatedCredential"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableApplicationFederatedCredentialResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables a federated identity credential for an application.
//
// @param request - DisableApplicationFederatedCredentialRequest
//
// @return DisableApplicationFederatedCredentialResponse
func (client *Client) DisableApplicationFederatedCredential(request *DisableApplicationFederatedCredentialRequest) (_result *DisableApplicationFederatedCredentialResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableApplicationFederatedCredentialResponse{}
	_body, _err := client.DisableApplicationFederatedCredentialWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables the machine-to-machine (M2M) client capability for an application. When this feature is enabled, the application can act as a caller (that is, an OAuth client) to initiate access to resources.
//
// @param request - DisableApplicationM2MClientRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableApplicationM2MClientResponse
func (client *Client) DisableApplicationM2MClientWithOptions(request *DisableApplicationM2MClientRequest, runtime *dara.RuntimeOptions) (_result *DisableApplicationM2MClientResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableApplicationM2MClient"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableApplicationM2MClientResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables the machine-to-machine (M2M) client capability for an application. When this feature is enabled, the application can act as a caller (that is, an OAuth client) to initiate access to resources.
//
// @param request - DisableApplicationM2MClientRequest
//
// @return DisableApplicationM2MClientResponse
func (client *Client) DisableApplicationM2MClient(request *DisableApplicationM2MClientRequest) (_result *DisableApplicationM2MClientResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableApplicationM2MClientResponse{}
	_body, _err := client.DisableApplicationM2MClientWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables the account synchronization feature for an application in Identity as a Service (IDaaS) Employee Identity and Access Management (EIAM).
//
// @param request - DisableApplicationProvisioningRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableApplicationProvisioningResponse
func (client *Client) DisableApplicationProvisioningWithOptions(request *DisableApplicationProvisioningRequest, runtime *dara.RuntimeOptions) (_result *DisableApplicationProvisioningResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableApplicationProvisioning"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableApplicationProvisioningResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables the account synchronization feature for an application in Identity as a Service (IDaaS) Employee Identity and Access Management (EIAM).
//
// @param request - DisableApplicationProvisioningRequest
//
// @return DisableApplicationProvisioningResponse
func (client *Client) DisableApplicationProvisioning(request *DisableApplicationProvisioningRequest) (_result *DisableApplicationProvisioningResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableApplicationProvisioningResponse{}
	_body, _err := client.DisableApplicationProvisioningWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables the ResourceServer capability for a specified application.
//
// @param request - DisableApplicationResourceServerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableApplicationResourceServerResponse
func (client *Client) DisableApplicationResourceServerWithOptions(request *DisableApplicationResourceServerRequest, runtime *dara.RuntimeOptions) (_result *DisableApplicationResourceServerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableApplicationResourceServer"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableApplicationResourceServerResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables the ResourceServer capability for a specified application.
//
// @param request - DisableApplicationResourceServerRequest
//
// @return DisableApplicationResourceServerResponse
func (client *Client) DisableApplicationResourceServer(request *DisableApplicationResourceServerRequest) (_result *DisableApplicationResourceServerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableApplicationResourceServerResponse{}
	_body, _err := client.DisableApplicationResourceServerWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables the single sign-on (SSO) feature for an EIAM application. After this feature is disabled, employees cannot use SSO to log on to the application.
//
// @param request - DisableApplicationSsoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableApplicationSsoResponse
func (client *Client) DisableApplicationSsoWithOptions(request *DisableApplicationSsoRequest, runtime *dara.RuntimeOptions) (_result *DisableApplicationSsoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableApplicationSso"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableApplicationSsoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables the single sign-on (SSO) feature for an EIAM application. After this feature is disabled, employees cannot use SSO to log on to the application.
//
// @param request - DisableApplicationSsoRequest
//
// @return DisableApplicationSsoResponse
func (client *Client) DisableApplicationSso(request *DisableApplicationSsoRequest) (_result *DisableApplicationSsoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableApplicationSsoResponse{}
	_body, _err := client.DisableApplicationSsoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables an application token.
//
// Description:
//
// When an application is disabled, all its features such as SSO and account synchronization become unavailable. Make sure that you are aware of the potential risks of this operation.
//
// @param request - DisableApplicationTokenRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableApplicationTokenResponse
func (client *Client) DisableApplicationTokenWithOptions(request *DisableApplicationTokenRequest, runtime *dara.RuntimeOptions) (_result *DisableApplicationTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.ApplicationTokenId) {
		query["ApplicationTokenId"] = request.ApplicationTokenId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableApplicationToken"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableApplicationTokenResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables an application token.
//
// Description:
//
// When an application is disabled, all its features such as SSO and account synchronization become unavailable. Make sure that you are aware of the potential risks of this operation.
//
// @param request - DisableApplicationTokenRequest
//
// @return DisableApplicationTokenResponse
func (client *Client) DisableApplicationToken(request *DisableApplicationTokenRequest) (_result *DisableApplicationTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableApplicationTokenResponse{}
	_body, _err := client.DisableApplicationTokenWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables an authorization rule.
//
// @param request - DisableAuthorizationRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableAuthorizationRuleResponse
func (client *Client) DisableAuthorizationRuleWithOptions(request *DisableAuthorizationRuleRequest, runtime *dara.RuntimeOptions) (_result *DisableAuthorizationRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AuthorizationRuleId) {
		query["AuthorizationRuleId"] = request.AuthorizationRuleId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableAuthorizationRule"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableAuthorizationRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables an authorization rule.
//
// @param request - DisableAuthorizationRuleRequest
//
// @return DisableAuthorizationRuleResponse
func (client *Client) DisableAuthorizationRule(request *DisableAuthorizationRuleRequest) (_result *DisableAuthorizationRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableAuthorizationRuleResponse{}
	_body, _err := client.DisableAuthorizationRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables a brand.
//
// @param request - DisableBrandRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableBrandResponse
func (client *Client) DisableBrandWithOptions(request *DisableBrandRequest, runtime *dara.RuntimeOptions) (_result *DisableBrandResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BrandId) {
		query["BrandId"] = request.BrandId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableBrand"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableBrandResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables a brand.
//
// @param request - DisableBrandRequest
//
// @return DisableBrandResponse
func (client *Client) DisableBrand(request *DisableBrandRequest) (_result *DisableBrandResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableBrandResponse{}
	_body, _err := client.DisableBrandWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables the specified application ClientPublicKey.
//
// @param request - DisableClientPublicKeyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableClientPublicKeyResponse
func (client *Client) DisableClientPublicKeyWithOptions(request *DisableClientPublicKeyRequest, runtime *dara.RuntimeOptions) (_result *DisableClientPublicKeyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.ClientPublicKeyId) {
		query["ClientPublicKeyId"] = request.ClientPublicKeyId
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableClientPublicKey"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableClientPublicKeyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables the specified application ClientPublicKey.
//
// @param request - DisableClientPublicKeyRequest
//
// @return DisableClientPublicKeyResponse
func (client *Client) DisableClientPublicKey(request *DisableClientPublicKeyRequest) (_result *DisableClientPublicKeyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableClientPublicKeyResponse{}
	_body, _err := client.DisableClientPublicKeyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables the privileges of a cloud account.
//
// @param request - DisableCloudAccountPrivilegeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableCloudAccountPrivilegeResponse
func (client *Client) DisableCloudAccountPrivilegeWithOptions(request *DisableCloudAccountPrivilegeRequest, runtime *dara.RuntimeOptions) (_result *DisableCloudAccountPrivilegeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.CloudAccountId) {
		query["CloudAccountId"] = request.CloudAccountId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableCloudAccountPrivilege"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableCloudAccountPrivilegeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables the privileges of a cloud account.
//
// @param request - DisableCloudAccountPrivilegeRequest
//
// @return DisableCloudAccountPrivilegeResponse
func (client *Client) DisableCloudAccountPrivilege(request *DisableCloudAccountPrivilegeRequest) (_result *DisableCloudAccountPrivilegeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableCloudAccountPrivilegeResponse{}
	_body, _err := client.DisableCloudAccountPrivilegeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables a cloud role under a specified cloud account.
//
// @param request - DisableCloudAccountRoleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableCloudAccountRoleResponse
func (client *Client) DisableCloudAccountRoleWithOptions(request *DisableCloudAccountRoleRequest, runtime *dara.RuntimeOptions) (_result *DisableCloudAccountRoleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.CloudAccountId) {
		query["CloudAccountId"] = request.CloudAccountId
	}

	if !dara.IsNil(request.CloudAccountRoleId) {
		query["CloudAccountRoleId"] = request.CloudAccountRoleId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableCloudAccountRole"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableCloudAccountRoleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables a cloud role under a specified cloud account.
//
// @param request - DisableCloudAccountRoleRequest
//
// @return DisableCloudAccountRoleResponse
func (client *Client) DisableCloudAccountRole(request *DisableCloudAccountRoleRequest) (_result *DisableCloudAccountRoleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableCloudAccountRoleResponse{}
	_body, _err := client.DisableCloudAccountRoleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables a permission template.
//
// @param request - DisableCloudPermissionTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableCloudPermissionTemplateResponse
func (client *Client) DisableCloudPermissionTemplateWithOptions(request *DisableCloudPermissionTemplateRequest, runtime *dara.RuntimeOptions) (_result *DisableCloudPermissionTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CloudAccountId) {
		query["CloudAccountId"] = request.CloudAccountId
	}

	if !dara.IsNil(request.CloudPermissionTemplateId) {
		query["CloudPermissionTemplateId"] = request.CloudPermissionTemplateId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableCloudPermissionTemplate"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableCloudPermissionTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables a permission template.
//
// @param request - DisableCloudPermissionTemplateRequest
//
// @return DisableCloudPermissionTemplateResponse
func (client *Client) DisableCloudPermissionTemplate(request *DisableCloudPermissionTemplateRequest) (_result *DisableCloudPermissionTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableCloudPermissionTemplateResponse{}
	_body, _err := client.DisableCloudPermissionTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables a conditional access policy.
//
// Description:
//
// When you change a conditional access policy from the enabled state to the disabled state, the policy no longer intercepts requests. Confirm that you are aware of the security risks that this operation may cause.
//
// @param request - DisableConditionalAccessPolicyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableConditionalAccessPolicyResponse
func (client *Client) DisableConditionalAccessPolicyWithOptions(request *DisableConditionalAccessPolicyRequest, runtime *dara.RuntimeOptions) (_result *DisableConditionalAccessPolicyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConditionalAccessPolicyId) {
		query["ConditionalAccessPolicyId"] = request.ConditionalAccessPolicyId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableConditionalAccessPolicy"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableConditionalAccessPolicyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables a conditional access policy.
//
// Description:
//
// When you change a conditional access policy from the enabled state to the disabled state, the policy no longer intercepts requests. Confirm that you are aware of the security risks that this operation may cause.
//
// @param request - DisableConditionalAccessPolicyRequest
//
// @return DisableConditionalAccessPolicyResponse
func (client *Client) DisableConditionalAccessPolicy(request *DisableConditionalAccessPolicyRequest) (_result *DisableConditionalAccessPolicyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableConditionalAccessPolicyResponse{}
	_body, _err := client.DisableConditionalAccessPolicyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables a credential resource.
//
// @param request - DisableCredentialRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableCredentialResponse
func (client *Client) DisableCredentialWithOptions(request *DisableCredentialRequest, runtime *dara.RuntimeOptions) (_result *DisableCredentialResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.CredentialId) {
		query["CredentialId"] = request.CredentialId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableCredential"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableCredentialResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables a credential resource.
//
// @param request - DisableCredentialRequest
//
// @return DisableCredentialResponse
func (client *Client) DisableCredential(request *DisableCredentialRequest) (_result *DisableCredentialResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableCredentialResponse{}
	_body, _err := client.DisableCredentialWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables a credential provider.
//
// @param request - DisableCredentialProviderRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableCredentialProviderResponse
func (client *Client) DisableCredentialProviderWithOptions(request *DisableCredentialProviderRequest, runtime *dara.RuntimeOptions) (_result *DisableCredentialProviderResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CredentialProviderId) {
		query["CredentialProviderId"] = request.CredentialProviderId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableCredentialProvider"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableCredentialProviderResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables a credential provider.
//
// @param request - DisableCredentialProviderRequest
//
// @return DisableCredentialProviderResponse
func (client *Client) DisableCredentialProvider(request *DisableCredentialProviderRequest) (_result *DisableCredentialProviderResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableCredentialProviderResponse{}
	_body, _err := client.DisableCredentialProviderWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables a field.
//
// @param request - DisableCustomFieldRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableCustomFieldResponse
func (client *Client) DisableCustomFieldWithOptions(request *DisableCustomFieldRequest, runtime *dara.RuntimeOptions) (_result *DisableCustomFieldResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FieldId) {
		query["FieldId"] = request.FieldId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableCustomField"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableCustomFieldResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables a field.
//
// @param request - DisableCustomFieldRequest
//
// @return DisableCustomFieldResponse
func (client *Client) DisableCustomField(request *DisableCustomFieldRequest) (_result *DisableCustomFieldResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableCustomFieldResponse{}
	_body, _err := client.DisableCustomFieldWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables custom terms.
//
// @param request - DisableCustomPrivacyPolicyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableCustomPrivacyPolicyResponse
func (client *Client) DisableCustomPrivacyPolicyWithOptions(request *DisableCustomPrivacyPolicyRequest, runtime *dara.RuntimeOptions) (_result *DisableCustomPrivacyPolicyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CustomPrivacyPolicyId) {
		query["CustomPrivacyPolicyId"] = request.CustomPrivacyPolicyId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableCustomPrivacyPolicy"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableCustomPrivacyPolicyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables custom terms.
//
// @param request - DisableCustomPrivacyPolicyRequest
//
// @return DisableCustomPrivacyPolicyResponse
func (client *Client) DisableCustomPrivacyPolicy(request *DisableCustomPrivacyPolicyRequest) (_result *DisableCustomPrivacyPolicyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableCustomPrivacyPolicyResponse{}
	_body, _err := client.DisableCustomPrivacyPolicyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables a specified domain proxy token for an EIAM instance. After the token is disabled, domain usage is affected.
//
// @param request - DisableDomainProxyTokenRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableDomainProxyTokenResponse
func (client *Client) DisableDomainProxyTokenWithOptions(request *DisableDomainProxyTokenRequest, runtime *dara.RuntimeOptions) (_result *DisableDomainProxyTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DomainId) {
		query["DomainId"] = request.DomainId
	}

	if !dara.IsNil(request.DomainProxyTokenId) {
		query["DomainProxyTokenId"] = request.DomainProxyTokenId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableDomainProxyToken"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableDomainProxyTokenResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables a specified domain proxy token for an EIAM instance. After the token is disabled, domain usage is affected.
//
// @param request - DisableDomainProxyTokenRequest
//
// @return DisableDomainProxyTokenResponse
func (client *Client) DisableDomainProxyToken(request *DisableDomainProxyTokenRequest) (_result *DisableDomainProxyTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableDomainProxyTokenResponse{}
	_body, _err := client.DisableDomainProxyTokenWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables a federated credential provider.
//
// @param request - DisableFederatedCredentialProviderRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableFederatedCredentialProviderResponse
func (client *Client) DisableFederatedCredentialProviderWithOptions(request *DisableFederatedCredentialProviderRequest, runtime *dara.RuntimeOptions) (_result *DisableFederatedCredentialProviderResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FederatedCredentialProviderId) {
		query["FederatedCredentialProviderId"] = request.FederatedCredentialProviderId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableFederatedCredentialProvider"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableFederatedCredentialProviderResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables a federated credential provider.
//
// @param request - DisableFederatedCredentialProviderRequest
//
// @return DisableFederatedCredentialProviderResponse
func (client *Client) DisableFederatedCredentialProvider(request *DisableFederatedCredentialProviderRequest) (_result *DisableFederatedCredentialProviderResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableFederatedCredentialProviderResponse{}
	_body, _err := client.DisableFederatedCredentialProviderWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables advanced configuration.
//
// @param request - DisableIdentityProviderAdvancedAbilityRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableIdentityProviderAdvancedAbilityResponse
func (client *Client) DisableIdentityProviderAdvancedAbilityWithOptions(request *DisableIdentityProviderAdvancedAbilityRequest, runtime *dara.RuntimeOptions) (_result *DisableIdentityProviderAdvancedAbilityResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.IdentityProviderId) {
		query["IdentityProviderId"] = request.IdentityProviderId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableIdentityProviderAdvancedAbility"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableIdentityProviderAdvancedAbilityResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables advanced configuration.
//
// @param request - DisableIdentityProviderAdvancedAbilityRequest
//
// @return DisableIdentityProviderAdvancedAbilityResponse
func (client *Client) DisableIdentityProviderAdvancedAbility(request *DisableIdentityProviderAdvancedAbilityRequest) (_result *DisableIdentityProviderAdvancedAbilityResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableIdentityProviderAdvancedAbilityResponse{}
	_body, _err := client.DisableIdentityProviderAdvancedAbilityWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables authentication.
//
// Description:
//
// When you change an application from the enabled state to the disabled state, all features of the application, such as SSO and account synchronization, become unavailable. Make sure that you are aware of the potential risks of this operation.
//
// @param request - DisableIdentityProviderAuthnRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableIdentityProviderAuthnResponse
func (client *Client) DisableIdentityProviderAuthnWithOptions(request *DisableIdentityProviderAuthnRequest, runtime *dara.RuntimeOptions) (_result *DisableIdentityProviderAuthnResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.IdentityProviderId) {
		query["IdentityProviderId"] = request.IdentityProviderId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableIdentityProviderAuthn"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableIdentityProviderAuthnResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables authentication.
//
// Description:
//
// When you change an application from the enabled state to the disabled state, all features of the application, such as SSO and account synchronization, become unavailable. Make sure that you are aware of the potential risks of this operation.
//
// @param request - DisableIdentityProviderAuthnRequest
//
// @return DisableIdentityProviderAuthnResponse
func (client *Client) DisableIdentityProviderAuthn(request *DisableIdentityProviderAuthnRequest) (_result *DisableIdentityProviderAuthnResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableIdentityProviderAuthnResponse{}
	_body, _err := client.DisableIdentityProviderAuthnWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables the inbound synchronization feature of an identity provider.
//
// @param request - DisableIdentityProviderUdPullRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableIdentityProviderUdPullResponse
func (client *Client) DisableIdentityProviderUdPullWithOptions(request *DisableIdentityProviderUdPullRequest, runtime *dara.RuntimeOptions) (_result *DisableIdentityProviderUdPullResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.IdentityProviderId) {
		query["IdentityProviderId"] = request.IdentityProviderId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableIdentityProviderUdPull"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableIdentityProviderUdPullResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables the inbound synchronization feature of an identity provider.
//
// @param request - DisableIdentityProviderUdPullRequest
//
// @return DisableIdentityProviderUdPullResponse
func (client *Client) DisableIdentityProviderUdPull(request *DisableIdentityProviderUdPullRequest) (_result *DisableIdentityProviderUdPullResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableIdentityProviderUdPullResponse{}
	_body, _err := client.DisableIdentityProviderUdPullWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables automatic redirect from the initialization domain to the default domain for an EIAM instance. After disabling, accessing the portal via the initialization domain will no longer redirect to the default domain.
//
// @param request - DisableInitDomainAutoRedirectRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableInitDomainAutoRedirectResponse
func (client *Client) DisableInitDomainAutoRedirectWithOptions(request *DisableInitDomainAutoRedirectRequest, runtime *dara.RuntimeOptions) (_result *DisableInitDomainAutoRedirectResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableInitDomainAutoRedirect"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableInitDomainAutoRedirectResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables automatic redirect from the initialization domain to the default domain for an EIAM instance. After disabling, accessing the portal via the initialization domain will no longer redirect to the default domain.
//
// @param request - DisableInitDomainAutoRedirectRequest
//
// @return DisableInitDomainAutoRedirectResponse
func (client *Client) DisableInitDomainAutoRedirect(request *DisableInitDomainAutoRedirectRequest) (_result *DisableInitDomainAutoRedirectResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableInitDomainAutoRedirectResponse{}
	_body, _err := client.DisableInitDomainAutoRedirectWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables an internal authentication source.
//
// @param request - DisableInternalAuthenticationSourceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableInternalAuthenticationSourceResponse
func (client *Client) DisableInternalAuthenticationSourceWithOptions(request *DisableInternalAuthenticationSourceRequest, runtime *dara.RuntimeOptions) (_result *DisableInternalAuthenticationSourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AuthenticationSourceId) {
		query["AuthenticationSourceId"] = request.AuthenticationSourceId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableInternalAuthenticationSource"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableInternalAuthenticationSourceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables an internal authentication source.
//
// @param request - DisableInternalAuthenticationSourceRequest
//
// @return DisableInternalAuthenticationSourceResponse
func (client *Client) DisableInternalAuthenticationSource(request *DisableInternalAuthenticationSourceRequest) (_result *DisableInternalAuthenticationSourceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableInternalAuthenticationSourceResponse{}
	_body, _err := client.DisableInternalAuthenticationSourceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables the custom subject capability of a specified resource server.
//
// @param request - DisableResourceServerCustomSubjectRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableResourceServerCustomSubjectResponse
func (client *Client) DisableResourceServerCustomSubjectWithOptions(request *DisableResourceServerCustomSubjectRequest, runtime *dara.RuntimeOptions) (_result *DisableResourceServerCustomSubjectResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableResourceServerCustomSubject"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableResourceServerCustomSubjectResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables the custom subject capability of a specified resource server.
//
// @param request - DisableResourceServerCustomSubjectRequest
//
// @return DisableResourceServerCustomSubjectResponse
func (client *Client) DisableResourceServerCustomSubject(request *DisableResourceServerCustomSubjectRequest) (_result *DisableResourceServerCustomSubjectResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableResourceServerCustomSubjectResponse{}
	_body, _err := client.DisableResourceServerCustomSubjectWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables a trusted origin in a specified EIAM instance.
//
// Description:
//
// Disables a trusted origin in a specified EIAM instance.
//
// @param request - DisableTrustedOriginRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableTrustedOriginResponse
func (client *Client) DisableTrustedOriginWithOptions(request *DisableTrustedOriginRequest, runtime *dara.RuntimeOptions) (_result *DisableTrustedOriginResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.TrustedOriginId) {
		query["TrustedOriginId"] = request.TrustedOriginId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableTrustedOrigin"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableTrustedOriginResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables a trusted origin in a specified EIAM instance.
//
// Description:
//
// Disables a trusted origin in a specified EIAM instance.
//
// @param request - DisableTrustedOriginRequest
//
// @return DisableTrustedOriginResponse
func (client *Client) DisableTrustedOrigin(request *DisableTrustedOriginRequest) (_result *DisableTrustedOriginResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableTrustedOriginResponse{}
	_body, _err := client.DisableTrustedOriginWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Sets the status of an account to disabled. If the account is already disabled, the operation returns a success response.
//
// @param request - DisableUserRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableUserResponse
func (client *Client) DisableUserWithOptions(request *DisableUserRequest, runtime *dara.RuntimeOptions) (_result *DisableUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.UserId) {
		query["UserId"] = request.UserId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableUser"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableUserResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sets the status of an account to disabled. If the account is already disabled, the operation returns a success response.
//
// @param request - DisableUserRequest
//
// @return DisableUserResponse
func (client *Client) DisableUser(request *DisableUserRequest) (_result *DisableUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableUserResponse{}
	_body, _err := client.DisableUserWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables a disabled Employee Identity and Access Management (EIAM) application.
//
// @param request - EnableApplicationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableApplicationResponse
func (client *Client) EnableApplicationWithOptions(request *EnableApplicationRequest, runtime *dara.RuntimeOptions) (_result *EnableApplicationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableApplication"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableApplicationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables a disabled Employee Identity and Access Management (EIAM) application.
//
// @param request - EnableApplicationRequest
//
// @return EnableApplicationResponse
func (client *Client) EnableApplication(request *EnableApplicationRequest) (_result *EnableApplicationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EnableApplicationResponse{}
	_body, _err := client.EnableApplicationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables the Developer API invocation feature for an EIAM application.
//
// @param request - EnableApplicationApiInvokeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableApplicationApiInvokeResponse
func (client *Client) EnableApplicationApiInvokeWithOptions(request *EnableApplicationApiInvokeRequest, runtime *dara.RuntimeOptions) (_result *EnableApplicationApiInvokeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableApplicationApiInvoke"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableApplicationApiInvokeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables the Developer API invocation feature for an EIAM application.
//
// @param request - EnableApplicationApiInvokeRequest
//
// @return EnableApplicationApiInvokeResponse
func (client *Client) EnableApplicationApiInvoke(request *EnableApplicationApiInvokeRequest) (_result *EnableApplicationApiInvokeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EnableApplicationApiInvokeResponse{}
	_body, _err := client.EnableApplicationApiInvokeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables a client secret for an EIAM application.
//
// @param request - EnableApplicationClientSecretRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableApplicationClientSecretResponse
func (client *Client) EnableApplicationClientSecretWithOptions(request *EnableApplicationClientSecretRequest, runtime *dara.RuntimeOptions) (_result *EnableApplicationClientSecretResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.SecretId) {
		query["SecretId"] = request.SecretId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableApplicationClientSecret"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableApplicationClientSecretResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables a client secret for an EIAM application.
//
// @param request - EnableApplicationClientSecretRequest
//
// @return EnableApplicationClientSecretResponse
func (client *Client) EnableApplicationClientSecret(request *EnableApplicationClientSecretRequest) (_result *EnableApplicationClientSecretResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EnableApplicationClientSecretResponse{}
	_body, _err := client.EnableApplicationClientSecretWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables an application federated credential.
//
// @param request - EnableApplicationFederatedCredentialRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableApplicationFederatedCredentialResponse
func (client *Client) EnableApplicationFederatedCredentialWithOptions(request *EnableApplicationFederatedCredentialRequest, runtime *dara.RuntimeOptions) (_result *EnableApplicationFederatedCredentialResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationFederatedCredentialId) {
		query["ApplicationFederatedCredentialId"] = request.ApplicationFederatedCredentialId
	}

	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableApplicationFederatedCredential"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableApplicationFederatedCredentialResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables an application federated credential.
//
// @param request - EnableApplicationFederatedCredentialRequest
//
// @return EnableApplicationFederatedCredentialResponse
func (client *Client) EnableApplicationFederatedCredential(request *EnableApplicationFederatedCredentialRequest) (_result *EnableApplicationFederatedCredentialResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EnableApplicationFederatedCredentialResponse{}
	_body, _err := client.EnableApplicationFederatedCredentialWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables the machine-to-machine (M2M) client capability for an application. After this feature is enabled, the application can act as a caller (an OAuth client) to access resources.
//
// @param request - EnableApplicationM2MClientRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableApplicationM2MClientResponse
func (client *Client) EnableApplicationM2MClientWithOptions(request *EnableApplicationM2MClientRequest, runtime *dara.RuntimeOptions) (_result *EnableApplicationM2MClientResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableApplicationM2MClient"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableApplicationM2MClientResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables the machine-to-machine (M2M) client capability for an application. After this feature is enabled, the application can act as a caller (an OAuth client) to access resources.
//
// @param request - EnableApplicationM2MClientRequest
//
// @return EnableApplicationM2MClientResponse
func (client *Client) EnableApplicationM2MClient(request *EnableApplicationM2MClientRequest) (_result *EnableApplicationM2MClientResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EnableApplicationM2MClientResponse{}
	_body, _err := client.EnableApplicationM2MClientWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables the account synchronization feature for an application in Identity as a Service (IDaaS) Employee Identity and Access Management (EIAM).
//
// @param request - EnableApplicationProvisioningRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableApplicationProvisioningResponse
func (client *Client) EnableApplicationProvisioningWithOptions(request *EnableApplicationProvisioningRequest, runtime *dara.RuntimeOptions) (_result *EnableApplicationProvisioningResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableApplicationProvisioning"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableApplicationProvisioningResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables the account synchronization feature for an application in Identity as a Service (IDaaS) Employee Identity and Access Management (EIAM).
//
// @param request - EnableApplicationProvisioningRequest
//
// @return EnableApplicationProvisioningResponse
func (client *Client) EnableApplicationProvisioning(request *EnableApplicationProvisioningRequest) (_result *EnableApplicationProvisioningResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EnableApplicationProvisioningResponse{}
	_body, _err := client.EnableApplicationProvisioningWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables the ResourceServer capability for a specified application.
//
// @param request - EnableApplicationResourceServerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableApplicationResourceServerResponse
func (client *Client) EnableApplicationResourceServerWithOptions(request *EnableApplicationResourceServerRequest, runtime *dara.RuntimeOptions) (_result *EnableApplicationResourceServerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableApplicationResourceServer"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableApplicationResourceServerResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables the ResourceServer capability for a specified application.
//
// @param request - EnableApplicationResourceServerRequest
//
// @return EnableApplicationResourceServerResponse
func (client *Client) EnableApplicationResourceServer(request *EnableApplicationResourceServerRequest) (_result *EnableApplicationResourceServerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EnableApplicationResourceServerResponse{}
	_body, _err := client.EnableApplicationResourceServerWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables the SSO feature for an EIAM application.
//
// @param request - EnableApplicationSsoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableApplicationSsoResponse
func (client *Client) EnableApplicationSsoWithOptions(request *EnableApplicationSsoRequest, runtime *dara.RuntimeOptions) (_result *EnableApplicationSsoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableApplicationSso"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableApplicationSsoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables the SSO feature for an EIAM application.
//
// @param request - EnableApplicationSsoRequest
//
// @return EnableApplicationSsoResponse
func (client *Client) EnableApplicationSso(request *EnableApplicationSsoRequest) (_result *EnableApplicationSsoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EnableApplicationSsoResponse{}
	_body, _err := client.EnableApplicationSsoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables an application token.
//
// @param request - EnableApplicationTokenRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableApplicationTokenResponse
func (client *Client) EnableApplicationTokenWithOptions(request *EnableApplicationTokenRequest, runtime *dara.RuntimeOptions) (_result *EnableApplicationTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.ApplicationTokenId) {
		query["ApplicationTokenId"] = request.ApplicationTokenId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableApplicationToken"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableApplicationTokenResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables an application token.
//
// @param request - EnableApplicationTokenRequest
//
// @return EnableApplicationTokenResponse
func (client *Client) EnableApplicationToken(request *EnableApplicationTokenRequest) (_result *EnableApplicationTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EnableApplicationTokenResponse{}
	_body, _err := client.EnableApplicationTokenWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables an authorization rule.
//
// @param request - EnableAuthorizationRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableAuthorizationRuleResponse
func (client *Client) EnableAuthorizationRuleWithOptions(request *EnableAuthorizationRuleRequest, runtime *dara.RuntimeOptions) (_result *EnableAuthorizationRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AuthorizationRuleId) {
		query["AuthorizationRuleId"] = request.AuthorizationRuleId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableAuthorizationRule"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableAuthorizationRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables an authorization rule.
//
// @param request - EnableAuthorizationRuleRequest
//
// @return EnableAuthorizationRuleResponse
func (client *Client) EnableAuthorizationRule(request *EnableAuthorizationRuleRequest) (_result *EnableAuthorizationRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EnableAuthorizationRuleResponse{}
	_body, _err := client.EnableAuthorizationRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables a brand.
//
// @param request - EnableBrandRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableBrandResponse
func (client *Client) EnableBrandWithOptions(request *EnableBrandRequest, runtime *dara.RuntimeOptions) (_result *EnableBrandResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BrandId) {
		query["BrandId"] = request.BrandId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableBrand"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableBrandResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables a brand.
//
// @param request - EnableBrandRequest
//
// @return EnableBrandResponse
func (client *Client) EnableBrand(request *EnableBrandRequest) (_result *EnableBrandResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EnableBrandResponse{}
	_body, _err := client.EnableBrandWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables the specified application ClientPublicKey.
//
// @param request - EnableClientPublicKeyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableClientPublicKeyResponse
func (client *Client) EnableClientPublicKeyWithOptions(request *EnableClientPublicKeyRequest, runtime *dara.RuntimeOptions) (_result *EnableClientPublicKeyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.ClientPublicKeyId) {
		query["ClientPublicKeyId"] = request.ClientPublicKeyId
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableClientPublicKey"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableClientPublicKeyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables the specified application ClientPublicKey.
//
// @param request - EnableClientPublicKeyRequest
//
// @return EnableClientPublicKeyResponse
func (client *Client) EnableClientPublicKey(request *EnableClientPublicKeyRequest) (_result *EnableClientPublicKeyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EnableClientPublicKeyResponse{}
	_body, _err := client.EnableClientPublicKeyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables privileges for a cloud account.
//
// @param request - EnableCloudAccountPrivilegeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableCloudAccountPrivilegeResponse
func (client *Client) EnableCloudAccountPrivilegeWithOptions(request *EnableCloudAccountPrivilegeRequest, runtime *dara.RuntimeOptions) (_result *EnableCloudAccountPrivilegeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.CloudAccountId) {
		query["CloudAccountId"] = request.CloudAccountId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableCloudAccountPrivilege"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableCloudAccountPrivilegeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables privileges for a cloud account.
//
// @param request - EnableCloudAccountPrivilegeRequest
//
// @return EnableCloudAccountPrivilegeResponse
func (client *Client) EnableCloudAccountPrivilege(request *EnableCloudAccountPrivilegeRequest) (_result *EnableCloudAccountPrivilegeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EnableCloudAccountPrivilegeResponse{}
	_body, _err := client.EnableCloudAccountPrivilegeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables a cloud role for a specified cloud account.
//
// @param request - EnableCloudAccountRoleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableCloudAccountRoleResponse
func (client *Client) EnableCloudAccountRoleWithOptions(request *EnableCloudAccountRoleRequest, runtime *dara.RuntimeOptions) (_result *EnableCloudAccountRoleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.CloudAccountId) {
		query["CloudAccountId"] = request.CloudAccountId
	}

	if !dara.IsNil(request.CloudAccountRoleId) {
		query["CloudAccountRoleId"] = request.CloudAccountRoleId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableCloudAccountRole"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableCloudAccountRoleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables a cloud role for a specified cloud account.
//
// @param request - EnableCloudAccountRoleRequest
//
// @return EnableCloudAccountRoleResponse
func (client *Client) EnableCloudAccountRole(request *EnableCloudAccountRoleRequest) (_result *EnableCloudAccountRoleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EnableCloudAccountRoleResponse{}
	_body, _err := client.EnableCloudAccountRoleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables a permission template.
//
// @param request - EnableCloudPermissionTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableCloudPermissionTemplateResponse
func (client *Client) EnableCloudPermissionTemplateWithOptions(request *EnableCloudPermissionTemplateRequest, runtime *dara.RuntimeOptions) (_result *EnableCloudPermissionTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CloudAccountId) {
		query["CloudAccountId"] = request.CloudAccountId
	}

	if !dara.IsNil(request.CloudPermissionTemplateId) {
		query["CloudPermissionTemplateId"] = request.CloudPermissionTemplateId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableCloudPermissionTemplate"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableCloudPermissionTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables a permission template.
//
// @param request - EnableCloudPermissionTemplateRequest
//
// @return EnableCloudPermissionTemplateResponse
func (client *Client) EnableCloudPermissionTemplate(request *EnableCloudPermissionTemplateRequest) (_result *EnableCloudPermissionTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EnableCloudPermissionTemplateResponse{}
	_body, _err := client.EnableCloudPermissionTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables a conditional access policy.
//
// Description:
//
// When a conditional access policy is changed from the enabled state to the disabled state, it no longer intercepts requests. Make sure that you are aware of the potential risks of this operation.
//
// @param request - EnableConditionalAccessPolicyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableConditionalAccessPolicyResponse
func (client *Client) EnableConditionalAccessPolicyWithOptions(request *EnableConditionalAccessPolicyRequest, runtime *dara.RuntimeOptions) (_result *EnableConditionalAccessPolicyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConditionalAccessPolicyId) {
		query["ConditionalAccessPolicyId"] = request.ConditionalAccessPolicyId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableConditionalAccessPolicy"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableConditionalAccessPolicyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables a conditional access policy.
//
// Description:
//
// When a conditional access policy is changed from the enabled state to the disabled state, it no longer intercepts requests. Make sure that you are aware of the potential risks of this operation.
//
// @param request - EnableConditionalAccessPolicyRequest
//
// @return EnableConditionalAccessPolicyResponse
func (client *Client) EnableConditionalAccessPolicy(request *EnableConditionalAccessPolicyRequest) (_result *EnableConditionalAccessPolicyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EnableConditionalAccessPolicyResponse{}
	_body, _err := client.EnableConditionalAccessPolicyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables a credential resource.
//
// @param request - EnableCredentialRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableCredentialResponse
func (client *Client) EnableCredentialWithOptions(request *EnableCredentialRequest, runtime *dara.RuntimeOptions) (_result *EnableCredentialResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.CredentialId) {
		query["CredentialId"] = request.CredentialId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableCredential"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableCredentialResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables a credential resource.
//
// @param request - EnableCredentialRequest
//
// @return EnableCredentialResponse
func (client *Client) EnableCredential(request *EnableCredentialRequest) (_result *EnableCredentialResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EnableCredentialResponse{}
	_body, _err := client.EnableCredentialWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables a credential provider.
//
// @param request - EnableCredentialProviderRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableCredentialProviderResponse
func (client *Client) EnableCredentialProviderWithOptions(request *EnableCredentialProviderRequest, runtime *dara.RuntimeOptions) (_result *EnableCredentialProviderResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CredentialProviderId) {
		query["CredentialProviderId"] = request.CredentialProviderId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableCredentialProvider"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableCredentialProviderResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables a credential provider.
//
// @param request - EnableCredentialProviderRequest
//
// @return EnableCredentialProviderResponse
func (client *Client) EnableCredentialProvider(request *EnableCredentialProviderRequest) (_result *EnableCredentialProviderResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EnableCredentialProviderResponse{}
	_body, _err := client.EnableCredentialProviderWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables a field.
//
// Description:
//
// <props="china">**Before calling this operation, make sure that you fully understand the billing methods and [pricing](https://www.aliyun.com/price/product#/ecs/detail) of IDaaS EIAM.**
//
// <props="intl">**Before calling this operation, make sure that you fully understand the billing methods of IDaaS EIAM.**
//
// @param request - EnableCustomFieldRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableCustomFieldResponse
func (client *Client) EnableCustomFieldWithOptions(request *EnableCustomFieldRequest, runtime *dara.RuntimeOptions) (_result *EnableCustomFieldResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FieldId) {
		query["FieldId"] = request.FieldId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableCustomField"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableCustomFieldResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables a field.
//
// Description:
//
// <props="china">**Before calling this operation, make sure that you fully understand the billing methods and [pricing](https://www.aliyun.com/price/product#/ecs/detail) of IDaaS EIAM.**
//
// <props="intl">**Before calling this operation, make sure that you fully understand the billing methods of IDaaS EIAM.**
//
// @param request - EnableCustomFieldRequest
//
// @return EnableCustomFieldResponse
func (client *Client) EnableCustomField(request *EnableCustomFieldRequest) (_result *EnableCustomFieldResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EnableCustomFieldResponse{}
	_body, _err := client.EnableCustomFieldWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables custom terms.
//
// @param request - EnableCustomPrivacyPolicyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableCustomPrivacyPolicyResponse
func (client *Client) EnableCustomPrivacyPolicyWithOptions(request *EnableCustomPrivacyPolicyRequest, runtime *dara.RuntimeOptions) (_result *EnableCustomPrivacyPolicyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CustomPrivacyPolicyId) {
		query["CustomPrivacyPolicyId"] = request.CustomPrivacyPolicyId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableCustomPrivacyPolicy"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableCustomPrivacyPolicyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables custom terms.
//
// @param request - EnableCustomPrivacyPolicyRequest
//
// @return EnableCustomPrivacyPolicyResponse
func (client *Client) EnableCustomPrivacyPolicy(request *EnableCustomPrivacyPolicyRequest) (_result *EnableCustomPrivacyPolicyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EnableCustomPrivacyPolicyResponse{}
	_body, _err := client.EnableCustomPrivacyPolicyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables the domain proxy token of a specified EIAM instance to verify domain security.
//
// @param request - EnableDomainProxyTokenRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableDomainProxyTokenResponse
func (client *Client) EnableDomainProxyTokenWithOptions(request *EnableDomainProxyTokenRequest, runtime *dara.RuntimeOptions) (_result *EnableDomainProxyTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DomainId) {
		query["DomainId"] = request.DomainId
	}

	if !dara.IsNil(request.DomainProxyTokenId) {
		query["DomainProxyTokenId"] = request.DomainProxyTokenId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableDomainProxyToken"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableDomainProxyTokenResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables the domain proxy token of a specified EIAM instance to verify domain security.
//
// @param request - EnableDomainProxyTokenRequest
//
// @return EnableDomainProxyTokenResponse
func (client *Client) EnableDomainProxyToken(request *EnableDomainProxyTokenRequest) (_result *EnableDomainProxyTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EnableDomainProxyTokenResponse{}
	_body, _err := client.EnableDomainProxyTokenWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables a federated trust source.
//
// @param request - EnableFederatedCredentialProviderRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableFederatedCredentialProviderResponse
func (client *Client) EnableFederatedCredentialProviderWithOptions(request *EnableFederatedCredentialProviderRequest, runtime *dara.RuntimeOptions) (_result *EnableFederatedCredentialProviderResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FederatedCredentialProviderId) {
		query["FederatedCredentialProviderId"] = request.FederatedCredentialProviderId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableFederatedCredentialProvider"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableFederatedCredentialProviderResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables a federated trust source.
//
// @param request - EnableFederatedCredentialProviderRequest
//
// @return EnableFederatedCredentialProviderResponse
func (client *Client) EnableFederatedCredentialProvider(request *EnableFederatedCredentialProviderRequest) (_result *EnableFederatedCredentialProviderResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EnableFederatedCredentialProviderResponse{}
	_body, _err := client.EnableFederatedCredentialProviderWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables advanced configuration.
//
// @param request - EnableIdentityProviderAdvancedAbilityRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableIdentityProviderAdvancedAbilityResponse
func (client *Client) EnableIdentityProviderAdvancedAbilityWithOptions(request *EnableIdentityProviderAdvancedAbilityRequest, runtime *dara.RuntimeOptions) (_result *EnableIdentityProviderAdvancedAbilityResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.IdentityProviderId) {
		query["IdentityProviderId"] = request.IdentityProviderId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableIdentityProviderAdvancedAbility"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableIdentityProviderAdvancedAbilityResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables advanced configuration.
//
// @param request - EnableIdentityProviderAdvancedAbilityRequest
//
// @return EnableIdentityProviderAdvancedAbilityResponse
func (client *Client) EnableIdentityProviderAdvancedAbility(request *EnableIdentityProviderAdvancedAbilityRequest) (_result *EnableIdentityProviderAdvancedAbilityResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EnableIdentityProviderAdvancedAbilityResponse{}
	_body, _err := client.EnableIdentityProviderAdvancedAbilityWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables authentication.
//
// Description:
//
// When a conditional access policy is changed from the enabled state to the disabled state, the policy no longer blocks requests. Confirm that you are aware of the potential risks of this operation.
//
// @param request - EnableIdentityProviderAuthnRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableIdentityProviderAuthnResponse
func (client *Client) EnableIdentityProviderAuthnWithOptions(request *EnableIdentityProviderAuthnRequest, runtime *dara.RuntimeOptions) (_result *EnableIdentityProviderAuthnResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.IdentityProviderId) {
		query["IdentityProviderId"] = request.IdentityProviderId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableIdentityProviderAuthn"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableIdentityProviderAuthnResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables authentication.
//
// Description:
//
// When a conditional access policy is changed from the enabled state to the disabled state, the policy no longer blocks requests. Confirm that you are aware of the potential risks of this operation.
//
// @param request - EnableIdentityProviderAuthnRequest
//
// @return EnableIdentityProviderAuthnResponse
func (client *Client) EnableIdentityProviderAuthn(request *EnableIdentityProviderAuthnRequest) (_result *EnableIdentityProviderAuthnResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EnableIdentityProviderAuthnResponse{}
	_body, _err := client.EnableIdentityProviderAuthnWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables the inbound synchronization feature for an identity provider.
//
// @param request - EnableIdentityProviderUdPullRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableIdentityProviderUdPullResponse
func (client *Client) EnableIdentityProviderUdPullWithOptions(request *EnableIdentityProviderUdPullRequest, runtime *dara.RuntimeOptions) (_result *EnableIdentityProviderUdPullResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.IdentityProviderId) {
		query["IdentityProviderId"] = request.IdentityProviderId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableIdentityProviderUdPull"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableIdentityProviderUdPullResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables the inbound synchronization feature for an identity provider.
//
// @param request - EnableIdentityProviderUdPullRequest
//
// @return EnableIdentityProviderUdPullResponse
func (client *Client) EnableIdentityProviderUdPull(request *EnableIdentityProviderUdPullRequest) (_result *EnableIdentityProviderUdPullResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EnableIdentityProviderUdPullResponse{}
	_body, _err := client.EnableIdentityProviderUdPullWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables automatic redirection from the initialization domain to the default domain for an EIAM instance. After this feature is enabled, accessing the portal through the initialization domain will redirect to the default domain address.
//
// @param request - EnableInitDomainAutoRedirectRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableInitDomainAutoRedirectResponse
func (client *Client) EnableInitDomainAutoRedirectWithOptions(request *EnableInitDomainAutoRedirectRequest, runtime *dara.RuntimeOptions) (_result *EnableInitDomainAutoRedirectResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableInitDomainAutoRedirect"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableInitDomainAutoRedirectResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables automatic redirection from the initialization domain to the default domain for an EIAM instance. After this feature is enabled, accessing the portal through the initialization domain will redirect to the default domain address.
//
// @param request - EnableInitDomainAutoRedirectRequest
//
// @return EnableInitDomainAutoRedirectResponse
func (client *Client) EnableInitDomainAutoRedirect(request *EnableInitDomainAutoRedirectRequest) (_result *EnableInitDomainAutoRedirectResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EnableInitDomainAutoRedirectResponse{}
	_body, _err := client.EnableInitDomainAutoRedirectWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables an internal authentication source.
//
// @param request - EnableInternalAuthenticationSourceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableInternalAuthenticationSourceResponse
func (client *Client) EnableInternalAuthenticationSourceWithOptions(request *EnableInternalAuthenticationSourceRequest, runtime *dara.RuntimeOptions) (_result *EnableInternalAuthenticationSourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AuthenticationSourceId) {
		query["AuthenticationSourceId"] = request.AuthenticationSourceId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableInternalAuthenticationSource"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableInternalAuthenticationSourceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables an internal authentication source.
//
// @param request - EnableInternalAuthenticationSourceRequest
//
// @return EnableInternalAuthenticationSourceResponse
func (client *Client) EnableInternalAuthenticationSource(request *EnableInternalAuthenticationSourceRequest) (_result *EnableInternalAuthenticationSourceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EnableInternalAuthenticationSourceResponse{}
	_body, _err := client.EnableInternalAuthenticationSourceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables the custom subject capability for a specified resource server. After the custom subject is enabled, the issued access token changes from <clientId> to <clientId>:<client.activeSubjectUrn>, where client.activeSubjectUrn is configured in the attribute mapping of the federated credential for the application.
//
// @param request - EnableResourceServerCustomSubjectRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableResourceServerCustomSubjectResponse
func (client *Client) EnableResourceServerCustomSubjectWithOptions(request *EnableResourceServerCustomSubjectRequest, runtime *dara.RuntimeOptions) (_result *EnableResourceServerCustomSubjectResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableResourceServerCustomSubject"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableResourceServerCustomSubjectResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables the custom subject capability for a specified resource server. After the custom subject is enabled, the issued access token changes from <clientId> to <clientId>:<client.activeSubjectUrn>, where client.activeSubjectUrn is configured in the attribute mapping of the federated credential for the application.
//
// @param request - EnableResourceServerCustomSubjectRequest
//
// @return EnableResourceServerCustomSubjectResponse
func (client *Client) EnableResourceServerCustomSubject(request *EnableResourceServerCustomSubjectRequest) (_result *EnableResourceServerCustomSubjectResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EnableResourceServerCustomSubjectResponse{}
	_body, _err := client.EnableResourceServerCustomSubjectWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables a trusted origin in a specified EIAM instance.
//
// Description:
//
// Enables a trusted origin in a specified EIAM instance.
//
// @param request - EnableTrustedOriginRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableTrustedOriginResponse
func (client *Client) EnableTrustedOriginWithOptions(request *EnableTrustedOriginRequest, runtime *dara.RuntimeOptions) (_result *EnableTrustedOriginResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.TrustedOriginId) {
		query["TrustedOriginId"] = request.TrustedOriginId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableTrustedOrigin"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableTrustedOriginResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables a trusted origin in a specified EIAM instance.
//
// Description:
//
// Enables a trusted origin in a specified EIAM instance.
//
// @param request - EnableTrustedOriginRequest
//
// @return EnableTrustedOriginResponse
func (client *Client) EnableTrustedOrigin(request *EnableTrustedOriginRequest) (_result *EnableTrustedOriginResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EnableTrustedOriginResponse{}
	_body, _err := client.EnableTrustedOriginWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Sets an account to the enabled state.
//
// @param request - EnableUserRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableUserResponse
func (client *Client) EnableUserWithOptions(request *EnableUserRequest, runtime *dara.RuntimeOptions) (_result *EnableUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.UserId) {
		query["UserId"] = request.UserId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableUser"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableUserResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sets an account to the enabled state.
//
// @param request - EnableUserRequest
//
// @return EnableUserResponse
func (client *Client) EnableUser(request *EnableUserRequest) (_result *EnableUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EnableUserResponse{}
	_body, _err := client.EnableUserWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Parses IdP metadata.
//
// @param request - ExecIdentityProviderMetadataUrlResolutionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ExecIdentityProviderMetadataUrlResolutionResponse
func (client *Client) ExecIdentityProviderMetadataUrlResolutionWithOptions(request *ExecIdentityProviderMetadataUrlResolutionRequest, runtime *dara.RuntimeOptions) (_result *ExecIdentityProviderMetadataUrlResolutionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.IdentityProviderId) {
		query["IdentityProviderId"] = request.IdentityProviderId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NetworkAccessEndpointId) {
		query["NetworkAccessEndpointId"] = request.NetworkAccessEndpointId
	}

	if !dara.IsNil(request.OidcIssuer) {
		query["OidcIssuer"] = request.OidcIssuer
	}

	if !dara.IsNil(request.SamlMetadataUrl) {
		query["SamlMetadataUrl"] = request.SamlMetadataUrl
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ExecIdentityProviderMetadataUrlResolution"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ExecIdentityProviderMetadataUrlResolutionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Parses IdP metadata.
//
// @param request - ExecIdentityProviderMetadataUrlResolutionRequest
//
// @return ExecIdentityProviderMetadataUrlResolutionResponse
func (client *Client) ExecIdentityProviderMetadataUrlResolution(request *ExecIdentityProviderMetadataUrlResolutionRequest) (_result *ExecIdentityProviderMetadataUrlResolutionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ExecIdentityProviderMetadataUrlResolutionResponse{}
	_body, _err := client.ExecIdentityProviderMetadataUrlResolutionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a disaster recovery switchover.
//
// @param request - ExecuteInstanceFailoverRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ExecuteInstanceFailoverResponse
func (client *Client) ExecuteInstanceFailoverWithOptions(request *ExecuteInstanceFailoverRequest, runtime *dara.RuntimeOptions) (_result *ExecuteInstanceFailoverResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceFailoverStatus) {
		query["InstanceFailoverStatus"] = request.InstanceFailoverStatus
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ExecuteInstanceFailover"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ExecuteInstanceFailoverResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a disaster recovery switchover.
//
// @param request - ExecuteInstanceFailoverRequest
//
// @return ExecuteInstanceFailoverResponse
func (client *Client) ExecuteInstanceFailover(request *ExecuteInstanceFailoverRequest) (_result *ExecuteInstanceFailoverResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ExecuteInstanceFailoverResponse{}
	_body, _err := client.ExecuteInstanceFailoverWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Generates the download URL for the file import result.
//
// @param request - GenerateDownloadUrlForSynchronizationJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GenerateDownloadUrlForSynchronizationJobResponse
func (client *Client) GenerateDownloadUrlForSynchronizationJobWithOptions(request *GenerateDownloadUrlForSynchronizationJobRequest, runtime *dara.RuntimeOptions) (_result *GenerateDownloadUrlForSynchronizationJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.SynchronizationJobId) {
		query["SynchronizationJobId"] = request.SynchronizationJobId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GenerateDownloadUrlForSynchronizationJob"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GenerateDownloadUrlForSynchronizationJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Generates the download URL for the file import result.
//
// @param request - GenerateDownloadUrlForSynchronizationJobRequest
//
// @return GenerateDownloadUrlForSynchronizationJobResponse
func (client *Client) GenerateDownloadUrlForSynchronizationJob(request *GenerateDownloadUrlForSynchronizationJobRequest) (_result *GenerateDownloadUrlForSynchronizationJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GenerateDownloadUrlForSynchronizationJobResponse{}
	_body, _err := client.GenerateDownloadUrlForSynchronizationJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Generates a file import template.
//
// @param request - GenerateFileImportTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GenerateFileImportTemplateResponse
func (client *Client) GenerateFileImportTemplateWithOptions(request *GenerateFileImportTemplateRequest, runtime *dara.RuntimeOptions) (_result *GenerateFileImportTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FieldSelectionEnabled) {
		query["FieldSelectionEnabled"] = request.FieldSelectionEnabled
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.SelectedFieldNames) {
		query["SelectedFieldNames"] = request.SelectedFieldNames
	}

	if !dara.IsNil(request.TargetType) {
		query["TargetType"] = request.TargetType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GenerateFileImportTemplate"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GenerateFileImportTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Generates a file import template.
//
// @param request - GenerateFileImportTemplateRequest
//
// @return GenerateFileImportTemplateResponse
func (client *Client) GenerateFileImportTemplate(request *GenerateFileImportTemplateRequest) (_result *GenerateFileImportTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GenerateFileImportTemplateResponse{}
	_body, _err := client.GenerateFileImportTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Obtains an access token to access a resource server by using a specified application as the client identity.
//
// @param request - GenerateOauthTokenRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GenerateOauthTokenResponse
func (client *Client) GenerateOauthTokenWithOptions(request *GenerateOauthTokenRequest, runtime *dara.RuntimeOptions) (_result *GenerateOauthTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.Audience) {
		query["Audience"] = request.Audience
	}

	if !dara.IsNil(request.GrantType) {
		query["GrantType"] = request.GrantType
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RequestedTokenType) {
		query["RequestedTokenType"] = request.RequestedTokenType
	}

	if !dara.IsNil(request.ScopeValues) {
		query["ScopeValues"] = request.ScopeValues
	}

	if !dara.IsNil(request.SubjectToken) {
		query["SubjectToken"] = request.SubjectToken
	}

	if !dara.IsNil(request.SubjectTokenType) {
		query["SubjectTokenType"] = request.SubjectTokenType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GenerateOauthToken"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GenerateOauthTokenResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Obtains an access token to access a resource server by using a specified application as the client identity.
//
// @param request - GenerateOauthTokenRequest
//
// @return GenerateOauthTokenResponse
func (client *Client) GenerateOauthToken(request *GenerateOauthTokenRequest) (_result *GenerateOauthTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GenerateOauthTokenResponse{}
	_body, _err := client.GenerateOauthTokenWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves upload credentials.
//
// @param request - GenerateUploadAuthRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GenerateUploadAuthResponse
func (client *Client) GenerateUploadAuthWithOptions(request *GenerateUploadAuthRequest, runtime *dara.RuntimeOptions) (_result *GenerateUploadAuthResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Purpose) {
		query["Purpose"] = request.Purpose
	}

	if !dara.IsNil(request.Type) {
		query["Type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GenerateUploadAuth"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GenerateUploadAuthResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves upload credentials.
//
// @param request - GenerateUploadAuthRequest
//
// @return GenerateUploadAuthResponse
func (client *Client) GenerateUploadAuth(request *GenerateUploadAuthRequest) (_result *GenerateUploadAuthResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GenerateUploadAuthResponse{}
	_body, _err := client.GenerateUploadAuthWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Generates the WebAuthn authenticator registration URL.
//
// @param request - GenerateWebAuthnAuthenticatorRegistrationUrlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GenerateWebAuthnAuthenticatorRegistrationUrlResponse
func (client *Client) GenerateWebAuthnAuthenticatorRegistrationUrlWithOptions(request *GenerateWebAuthnAuthenticatorRegistrationUrlRequest, runtime *dara.RuntimeOptions) (_result *GenerateWebAuthnAuthenticatorRegistrationUrlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DomainId) {
		query["DomainId"] = request.DomainId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.UserId) {
		query["UserId"] = request.UserId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GenerateWebAuthnAuthenticatorRegistrationUrl"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GenerateWebAuthnAuthenticatorRegistrationUrlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Generates the WebAuthn authenticator registration URL.
//
// @param request - GenerateWebAuthnAuthenticatorRegistrationUrlRequest
//
// @return GenerateWebAuthnAuthenticatorRegistrationUrlResponse
func (client *Client) GenerateWebAuthnAuthenticatorRegistrationUrl(request *GenerateWebAuthnAuthenticatorRegistrationUrlRequest) (_result *GenerateWebAuthnAuthenticatorRegistrationUrlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GenerateWebAuthnAuthenticatorRegistrationUrlResponse{}
	_body, _err := client.GenerateWebAuthnAuthenticatorRegistrationUrlWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details of a specified EIAM application.
//
// Description:
//
// Before deleting a specified EIAM application, ensure that the application is no longer in use. After the application is deleted, all configuration data is deleted and cannot be recovered.
//
// @param request - GetApplicationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetApplicationResponse
func (client *Client) GetApplicationWithOptions(request *GetApplicationRequest, runtime *dara.RuntimeOptions) (_result *GetApplicationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetApplication"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetApplicationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of a specified EIAM application.
//
// Description:
//
// Before deleting a specified EIAM application, ensure that the application is no longer in use. After the application is deleted, all configuration data is deleted and cannot be recovered.
//
// @param request - GetApplicationRequest
//
// @return GetApplicationResponse
func (client *Client) GetApplication(request *GetApplicationRequest) (_result *GetApplicationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetApplicationResponse{}
	_body, _err := client.GetApplicationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the advanced configurations of an application.
//
// @param request - GetApplicationAdvancedConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetApplicationAdvancedConfigResponse
func (client *Client) GetApplicationAdvancedConfigWithOptions(request *GetApplicationAdvancedConfigRequest, runtime *dara.RuntimeOptions) (_result *GetApplicationAdvancedConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetApplicationAdvancedConfig"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetApplicationAdvancedConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the advanced configurations of an application.
//
// @param request - GetApplicationAdvancedConfigRequest
//
// @return GetApplicationAdvancedConfigResponse
func (client *Client) GetApplicationAdvancedConfig(request *GetApplicationAdvancedConfigRequest) (_result *GetApplicationAdvancedConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetApplicationAdvancedConfigResponse{}
	_body, _err := client.GetApplicationAdvancedConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves an application federated credential.
//
// @param request - GetApplicationFederatedCredentialRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetApplicationFederatedCredentialResponse
func (client *Client) GetApplicationFederatedCredentialWithOptions(request *GetApplicationFederatedCredentialRequest, runtime *dara.RuntimeOptions) (_result *GetApplicationFederatedCredentialResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationFederatedCredentialId) {
		query["ApplicationFederatedCredentialId"] = request.ApplicationFederatedCredentialId
	}

	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetApplicationFederatedCredential"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetApplicationFederatedCredentialResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves an application federated credential.
//
// @param request - GetApplicationFederatedCredentialRequest
//
// @return GetApplicationFederatedCredentialResponse
func (client *Client) GetApplicationFederatedCredential(request *GetApplicationFederatedCredentialRequest) (_result *GetApplicationFederatedCredentialResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetApplicationFederatedCredentialResponse{}
	_body, _err := client.GetApplicationFederatedCredentialWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the Developer API authorization scopes of an EIAM application.
//
// @param request - GetApplicationGrantScopeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetApplicationGrantScopeResponse
func (client *Client) GetApplicationGrantScopeWithOptions(request *GetApplicationGrantScopeRequest, runtime *dara.RuntimeOptions) (_result *GetApplicationGrantScopeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetApplicationGrantScope"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetApplicationGrantScopeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the Developer API authorization scopes of an EIAM application.
//
// @param request - GetApplicationGrantScopeRequest
//
// @return GetApplicationGrantScopeResponse
func (client *Client) GetApplicationGrantScope(request *GetApplicationGrantScopeRequest) (_result *GetApplicationGrantScopeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetApplicationGrantScopeResponse{}
	_body, _err := client.GetApplicationGrantScopeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the account synchronization configuration of an EIAM application.
//
// @param request - GetApplicationProvisioningConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetApplicationProvisioningConfigResponse
func (client *Client) GetApplicationProvisioningConfigWithOptions(request *GetApplicationProvisioningConfigRequest, runtime *dara.RuntimeOptions) (_result *GetApplicationProvisioningConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetApplicationProvisioningConfig"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetApplicationProvisioningConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the account synchronization configuration of an EIAM application.
//
// @param request - GetApplicationProvisioningConfigRequest
//
// @return GetApplicationProvisioningConfigResponse
func (client *Client) GetApplicationProvisioningConfig(request *GetApplicationProvisioningConfigRequest) (_result *GetApplicationProvisioningConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetApplicationProvisioningConfigResponse{}
	_body, _err := client.GetApplicationProvisioningConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the account synchronization scope of an EIAM application. This scope also defines the accounts that can be queried and managed by the Developer API.
//
// @param request - GetApplicationProvisioningScopeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetApplicationProvisioningScopeResponse
func (client *Client) GetApplicationProvisioningScopeWithOptions(request *GetApplicationProvisioningScopeRequest, runtime *dara.RuntimeOptions) (_result *GetApplicationProvisioningScopeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetApplicationProvisioningScope"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetApplicationProvisioningScopeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the account synchronization scope of an EIAM application. This scope also defines the accounts that can be queried and managed by the Developer API.
//
// @param request - GetApplicationProvisioningScopeRequest
//
// @return GetApplicationProvisioningScopeResponse
func (client *Client) GetApplicationProvisioningScope(request *GetApplicationProvisioningScopeRequest) (_result *GetApplicationProvisioningScopeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetApplicationProvisioningScopeResponse{}
	_body, _err := client.GetApplicationProvisioningScopeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the synchronization configuration of a specified application.
//
// @param request - GetApplicationProvisioningUserPrimaryOrganizationalUnitRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetApplicationProvisioningUserPrimaryOrganizationalUnitResponse
func (client *Client) GetApplicationProvisioningUserPrimaryOrganizationalUnitWithOptions(request *GetApplicationProvisioningUserPrimaryOrganizationalUnitRequest, runtime *dara.RuntimeOptions) (_result *GetApplicationProvisioningUserPrimaryOrganizationalUnitResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetApplicationProvisioningUserPrimaryOrganizationalUnit"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetApplicationProvisioningUserPrimaryOrganizationalUnitResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the synchronization configuration of a specified application.
//
// @param request - GetApplicationProvisioningUserPrimaryOrganizationalUnitRequest
//
// @return GetApplicationProvisioningUserPrimaryOrganizationalUnitResponse
func (client *Client) GetApplicationProvisioningUserPrimaryOrganizationalUnit(request *GetApplicationProvisioningUserPrimaryOrganizationalUnitRequest) (_result *GetApplicationProvisioningUserPrimaryOrganizationalUnitResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetApplicationProvisioningUserPrimaryOrganizationalUnitResponse{}
	_body, _err := client.GetApplicationProvisioningUserPrimaryOrganizationalUnitWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the application role information.
//
// @param request - GetApplicationRoleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetApplicationRoleResponse
func (client *Client) GetApplicationRoleWithOptions(request *GetApplicationRoleRequest, runtime *dara.RuntimeOptions) (_result *GetApplicationRoleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.ApplicationRoleId) {
		query["ApplicationRoleId"] = request.ApplicationRoleId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetApplicationRole"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetApplicationRoleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the application role information.
//
// @param request - GetApplicationRoleRequest
//
// @return GetApplicationRoleResponse
func (client *Client) GetApplicationRole(request *GetApplicationRoleRequest) (_result *GetApplicationRoleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetApplicationRoleResponse{}
	_body, _err := client.GetApplicationRoleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the single sign-on (SSO) configuration properties of an EIAM application.
//
// @param request - GetApplicationSsoConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetApplicationSsoConfigResponse
func (client *Client) GetApplicationSsoConfigWithOptions(request *GetApplicationSsoConfigRequest, runtime *dara.RuntimeOptions) (_result *GetApplicationSsoConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetApplicationSsoConfig"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetApplicationSsoConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the single sign-on (SSO) configuration properties of an EIAM application.
//
// @param request - GetApplicationSsoConfigRequest
//
// @return GetApplicationSsoConfigResponse
func (client *Client) GetApplicationSsoConfig(request *GetApplicationSsoConfigRequest) (_result *GetApplicationSsoConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetApplicationSsoConfigResponse{}
	_body, _err := client.GetApplicationSsoConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details of an application template.
//
// @param request - GetApplicationTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetApplicationTemplateResponse
func (client *Client) GetApplicationTemplateWithOptions(request *GetApplicationTemplateRequest, runtime *dara.RuntimeOptions) (_result *GetApplicationTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationTemplateId) {
		query["ApplicationTemplateId"] = request.ApplicationTemplateId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetApplicationTemplate"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetApplicationTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of an application template.
//
// @param request - GetApplicationTemplateRequest
//
// @return GetApplicationTemplateResponse
func (client *Client) GetApplicationTemplate(request *GetApplicationTemplateRequest) (_result *GetApplicationTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetApplicationTemplateResponse{}
	_body, _err := client.GetApplicationTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of an authorization resource.
//
// @param request - GetAuthorizationResourceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAuthorizationResourceResponse
func (client *Client) GetAuthorizationResourceWithOptions(request *GetAuthorizationResourceRequest, runtime *dara.RuntimeOptions) (_result *GetAuthorizationResourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AuthorizationResourceId) {
		query["AuthorizationResourceId"] = request.AuthorizationResourceId
	}

	if !dara.IsNil(request.AuthorizationRuleId) {
		query["AuthorizationRuleId"] = request.AuthorizationRuleId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAuthorizationResource"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAuthorizationResourceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of an authorization resource.
//
// @param request - GetAuthorizationResourceRequest
//
// @return GetAuthorizationResourceResponse
func (client *Client) GetAuthorizationResource(request *GetAuthorizationResourceRequest) (_result *GetAuthorizationResourceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetAuthorizationResourceResponse{}
	_body, _err := client.GetAuthorizationResourceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of an authorization rule.
//
// @param request - GetAuthorizationRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAuthorizationRuleResponse
func (client *Client) GetAuthorizationRuleWithOptions(request *GetAuthorizationRuleRequest, runtime *dara.RuntimeOptions) (_result *GetAuthorizationRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AuthorizationRuleId) {
		query["AuthorizationRuleId"] = request.AuthorizationRuleId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAuthorizationRule"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAuthorizationRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of an authorization rule.
//
// @param request - GetAuthorizationRuleRequest
//
// @return GetAuthorizationRuleResponse
func (client *Client) GetAuthorizationRule(request *GetAuthorizationRuleRequest) (_result *GetAuthorizationRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetAuthorizationRuleResponse{}
	_body, _err := client.GetAuthorizationRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries an authorization server.
//
// @param request - GetAuthorizationServerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAuthorizationServerResponse
func (client *Client) GetAuthorizationServerWithOptions(request *GetAuthorizationServerRequest, runtime *dara.RuntimeOptions) (_result *GetAuthorizationServerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AuthorizationServerId) {
		query["AuthorizationServerId"] = request.AuthorizationServerId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAuthorizationServer"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAuthorizationServerResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries an authorization server.
//
// @param request - GetAuthorizationServerRequest
//
// @return GetAuthorizationServerResponse
func (client *Client) GetAuthorizationServer(request *GetAuthorizationServerRequest) (_result *GetAuthorizationServerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetAuthorizationServerResponse{}
	_body, _err := client.GetAuthorizationServerWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details of a brand.
//
// @param request - GetBrandRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetBrandResponse
func (client *Client) GetBrandWithOptions(request *GetBrandRequest, runtime *dara.RuntimeOptions) (_result *GetBrandResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BrandId) {
		query["BrandId"] = request.BrandId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetBrand"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetBrandResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of a brand.
//
// @param request - GetBrandRequest
//
// @return GetBrandResponse
func (client *Client) GetBrand(request *GetBrandRequest) (_result *GetBrandResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetBrandResponse{}
	_body, _err := client.GetBrandWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the client public key of a specified application.
//
// @param request - GetClientPublicKeyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetClientPublicKeyResponse
func (client *Client) GetClientPublicKeyWithOptions(request *GetClientPublicKeyRequest, runtime *dara.RuntimeOptions) (_result *GetClientPublicKeyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.ClientPublicKeyId) {
		query["ClientPublicKeyId"] = request.ClientPublicKeyId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetClientPublicKey"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetClientPublicKeyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the client public key of a specified application.
//
// @param request - GetClientPublicKeyRequest
//
// @return GetClientPublicKeyResponse
func (client *Client) GetClientPublicKey(request *GetClientPublicKeyRequest) (_result *GetClientPublicKeyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetClientPublicKeyResponse{}
	_body, _err := client.GetClientPublicKeyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the resource information of a cloud account.
//
// @param request - GetCloudAccountRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetCloudAccountResponse
func (client *Client) GetCloudAccountWithOptions(request *GetCloudAccountRequest, runtime *dara.RuntimeOptions) (_result *GetCloudAccountResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CloudAccountId) {
		query["CloudAccountId"] = request.CloudAccountId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetCloudAccount"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetCloudAccountResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the resource information of a cloud account.
//
// @param request - GetCloudAccountRequest
//
// @return GetCloudAccountResponse
func (client *Client) GetCloudAccount(request *GetCloudAccountRequest) (_result *GetCloudAccountResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetCloudAccountResponse{}
	_body, _err := client.GetCloudAccountWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details of a specified cloud account resource.
//
// @param request - GetCloudAccountResourceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetCloudAccountResourceResponse
func (client *Client) GetCloudAccountResourceWithOptions(request *GetCloudAccountResourceRequest, runtime *dara.RuntimeOptions) (_result *GetCloudAccountResourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CloudAccountId) {
		query["CloudAccountId"] = request.CloudAccountId
	}

	if !dara.IsNil(request.CloudAccountResourceId) {
		query["CloudAccountResourceId"] = request.CloudAccountResourceId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetCloudAccountResource"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetCloudAccountResourceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of a specified cloud account resource.
//
// @param request - GetCloudAccountResourceRequest
//
// @return GetCloudAccountResourceResponse
func (client *Client) GetCloudAccountResource(request *GetCloudAccountResourceRequest) (_result *GetCloudAccountResourceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetCloudAccountResourceResponse{}
	_body, _err := client.GetCloudAccountResourceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the information about a cloud role resource.
//
// @param request - GetCloudAccountRoleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetCloudAccountRoleResponse
func (client *Client) GetCloudAccountRoleWithOptions(request *GetCloudAccountRoleRequest, runtime *dara.RuntimeOptions) (_result *GetCloudAccountRoleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CloudAccountId) {
		query["CloudAccountId"] = request.CloudAccountId
	}

	if !dara.IsNil(request.CloudAccountRoleId) {
		query["CloudAccountRoleId"] = request.CloudAccountRoleId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetCloudAccountRole"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetCloudAccountRoleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the information about a cloud role resource.
//
// @param request - GetCloudAccountRoleRequest
//
// @return GetCloudAccountRoleResponse
func (client *Client) GetCloudAccountRole(request *GetCloudAccountRoleRequest) (_result *GetCloudAccountRoleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetCloudAccountRoleResponse{}
	_body, _err := client.GetCloudAccountRoleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries permission templates.
//
// @param request - GetCloudPermissionTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetCloudPermissionTemplateResponse
func (client *Client) GetCloudPermissionTemplateWithOptions(request *GetCloudPermissionTemplateRequest, runtime *dara.RuntimeOptions) (_result *GetCloudPermissionTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CloudAccountId) {
		query["CloudAccountId"] = request.CloudAccountId
	}

	if !dara.IsNil(request.CloudPermissionTemplateId) {
		query["CloudPermissionTemplateId"] = request.CloudPermissionTemplateId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetCloudPermissionTemplate"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetCloudPermissionTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries permission templates.
//
// @param request - GetCloudPermissionTemplateRequest
//
// @return GetCloudPermissionTemplateResponse
func (client *Client) GetCloudPermissionTemplate(request *GetCloudPermissionTemplateRequest) (_result *GetCloudPermissionTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetCloudPermissionTemplateResponse{}
	_body, _err := client.GetCloudPermissionTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a conditional access policy.
//
// Description:
//
// Queries a conditional access policy.
//
// @param request - GetConditionalAccessPolicyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetConditionalAccessPolicyResponse
func (client *Client) GetConditionalAccessPolicyWithOptions(request *GetConditionalAccessPolicyRequest, runtime *dara.RuntimeOptions) (_result *GetConditionalAccessPolicyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConditionalAccessPolicyId) {
		query["ConditionalAccessPolicyId"] = request.ConditionalAccessPolicyId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetConditionalAccessPolicy"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetConditionalAccessPolicyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a conditional access policy.
//
// Description:
//
// Queries a conditional access policy.
//
// @param request - GetConditionalAccessPolicyRequest
//
// @return GetConditionalAccessPolicyResponse
func (client *Client) GetConditionalAccessPolicy(request *GetConditionalAccessPolicyRequest) (_result *GetConditionalAccessPolicyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetConditionalAccessPolicyResponse{}
	_body, _err := client.GetConditionalAccessPolicyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of a credential resource.
//
// @param request - GetCredentialRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetCredentialResponse
func (client *Client) GetCredentialWithOptions(request *GetCredentialRequest, runtime *dara.RuntimeOptions) (_result *GetCredentialResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CredentialId) {
		query["CredentialId"] = request.CredentialId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetCredential"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetCredentialResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a credential resource.
//
// @param request - GetCredentialRequest
//
// @return GetCredentialResponse
func (client *Client) GetCredential(request *GetCredentialRequest) (_result *GetCredentialResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetCredentialResponse{}
	_body, _err := client.GetCredentialWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of a credential provider.
//
// @param request - GetCredentialProviderRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetCredentialProviderResponse
func (client *Client) GetCredentialProviderWithOptions(request *GetCredentialProviderRequest, runtime *dara.RuntimeOptions) (_result *GetCredentialProviderResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CredentialProviderId) {
		query["CredentialProviderId"] = request.CredentialProviderId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetCredentialProvider"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetCredentialProviderResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a credential provider.
//
// @param request - GetCredentialProviderRequest
//
// @return GetCredentialProviderResponse
func (client *Client) GetCredentialProvider(request *GetCredentialProviderRequest) (_result *GetCredentialProviderResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetCredentialProviderResponse{}
	_body, _err := client.GetCredentialProviderWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the extended field information.
//
// @param request - GetCustomFieldRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetCustomFieldResponse
func (client *Client) GetCustomFieldWithOptions(request *GetCustomFieldRequest, runtime *dara.RuntimeOptions) (_result *GetCustomFieldResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FieldId) {
		query["FieldId"] = request.FieldId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetCustomField"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetCustomFieldResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the extended field information.
//
// @param request - GetCustomFieldRequest
//
// @return GetCustomFieldResponse
func (client *Client) GetCustomField(request *GetCustomFieldRequest) (_result *GetCustomFieldResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetCustomFieldResponse{}
	_body, _err := client.GetCustomFieldWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a custom privacy policy.
//
// @param request - GetCustomPrivacyPolicyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetCustomPrivacyPolicyResponse
func (client *Client) GetCustomPrivacyPolicyWithOptions(request *GetCustomPrivacyPolicyRequest, runtime *dara.RuntimeOptions) (_result *GetCustomPrivacyPolicyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CustomPrivacyPolicyId) {
		query["CustomPrivacyPolicyId"] = request.CustomPrivacyPolicyId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetCustomPrivacyPolicy"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetCustomPrivacyPolicyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a custom privacy policy.
//
// @param request - GetCustomPrivacyPolicyRequest
//
// @return GetCustomPrivacyPolicyResponse
func (client *Client) GetCustomPrivacyPolicy(request *GetCustomPrivacyPolicyRequest) (_result *GetCustomPrivacyPolicyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetCustomPrivacyPolicyResponse{}
	_body, _err := client.GetCustomPrivacyPolicyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves information about a domain name for an EIAM instance.
//
// @param request - GetDomainRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDomainResponse
func (client *Client) GetDomainWithOptions(request *GetDomainRequest, runtime *dara.RuntimeOptions) (_result *GetDomainResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DomainId) {
		query["DomainId"] = request.DomainId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDomain"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDomainResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves information about a domain name for an EIAM instance.
//
// @param request - GetDomainRequest
//
// @return GetDomainResponse
func (client *Client) GetDomain(request *GetDomainRequest) (_result *GetDomainResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetDomainResponse{}
	_body, _err := client.GetDomainWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the DNS challenge records of a specified EIAM domain name. The generated records are used to verify the ownership of the domain name.
//
// @param request - GetDomainDnsChallengeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDomainDnsChallengeResponse
func (client *Client) GetDomainDnsChallengeWithOptions(request *GetDomainDnsChallengeRequest, runtime *dara.RuntimeOptions) (_result *GetDomainDnsChallengeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDomainDnsChallenge"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDomainDnsChallengeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the DNS challenge records of a specified EIAM domain name. The generated records are used to verify the ownership of the domain name.
//
// @param request - GetDomainDnsChallengeRequest
//
// @return GetDomainDnsChallengeResponse
func (client *Client) GetDomainDnsChallenge(request *GetDomainDnsChallengeRequest) (_result *GetDomainDnsChallengeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetDomainDnsChallengeResponse{}
	_body, _err := client.GetDomainDnsChallengeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a federated trust source.
//
// @param request - GetFederatedCredentialProviderRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetFederatedCredentialProviderResponse
func (client *Client) GetFederatedCredentialProviderWithOptions(request *GetFederatedCredentialProviderRequest, runtime *dara.RuntimeOptions) (_result *GetFederatedCredentialProviderResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FederatedCredentialProviderId) {
		query["FederatedCredentialProviderId"] = request.FederatedCredentialProviderId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetFederatedCredentialProvider"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetFederatedCredentialProviderResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a federated trust source.
//
// @param request - GetFederatedCredentialProviderRequest
//
// @return GetFederatedCredentialProviderResponse
func (client *Client) GetFederatedCredentialProvider(request *GetFederatedCredentialProviderRequest) (_result *GetFederatedCredentialProviderResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetFederatedCredentialProviderResponse{}
	_body, _err := client.GetFederatedCredentialProviderWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the forgot password policy for a specified EIAM instance.
//
// @param request - GetForgetPasswordConfigurationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetForgetPasswordConfigurationResponse
func (client *Client) GetForgetPasswordConfigurationWithOptions(request *GetForgetPasswordConfigurationRequest, runtime *dara.RuntimeOptions) (_result *GetForgetPasswordConfigurationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetForgetPasswordConfiguration"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetForgetPasswordConfigurationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the forgot password policy for a specified EIAM instance.
//
// @param request - GetForgetPasswordConfigurationRequest
//
// @return GetForgetPasswordConfigurationResponse
func (client *Client) GetForgetPasswordConfiguration(request *GetForgetPasswordConfigurationRequest) (_result *GetForgetPasswordConfigurationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetForgetPasswordConfigurationResponse{}
	_body, _err := client.GetForgetPasswordConfigurationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the permission template for the global cloud account system role.
//
// @param request - GetGlobalCloudAccountSystemRolePolicyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetGlobalCloudAccountSystemRolePolicyResponse
func (client *Client) GetGlobalCloudAccountSystemRolePolicyWithOptions(request *GetGlobalCloudAccountSystemRolePolicyRequest, runtime *dara.RuntimeOptions) (_result *GetGlobalCloudAccountSystemRolePolicyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	req := &openapiutil.OpenApiRequest{}
	params := &openapiutil.Params{
		Action:      dara.String("GetGlobalCloudAccountSystemRolePolicy"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetGlobalCloudAccountSystemRolePolicyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the permission template for the global cloud account system role.
//
// @param request - GetGlobalCloudAccountSystemRolePolicyRequest
//
// @return GetGlobalCloudAccountSystemRolePolicyResponse
func (client *Client) GetGlobalCloudAccountSystemRolePolicy(request *GetGlobalCloudAccountSystemRolePolicyRequest) (_result *GetGlobalCloudAccountSystemRolePolicyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetGlobalCloudAccountSystemRolePolicyResponse{}
	_body, _err := client.GetGlobalCloudAccountSystemRolePolicyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of an EIAM account group.
//
// @param request - GetGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetGroupResponse
func (client *Client) GetGroupWithOptions(request *GetGroupRequest, runtime *dara.RuntimeOptions) (_result *GetGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GroupId) {
		query["GroupId"] = request.GroupId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetGroup"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of an EIAM account group.
//
// @param request - GetGroupRequest
//
// @return GetGroupResponse
func (client *Client) GetGroup(request *GetGroupRequest) (_result *GetGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetGroupResponse{}
	_body, _err := client.GetGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the identity provider.
//
// @param request - GetIdentityProviderRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetIdentityProviderResponse
func (client *Client) GetIdentityProviderWithOptions(request *GetIdentityProviderRequest, runtime *dara.RuntimeOptions) (_result *GetIdentityProviderResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.IdentityProviderId) {
		query["IdentityProviderId"] = request.IdentityProviderId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetIdentityProvider"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetIdentityProviderResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the identity provider.
//
// @param request - GetIdentityProviderRequest
//
// @return GetIdentityProviderResponse
func (client *Client) GetIdentityProvider(request *GetIdentityProviderRequest) (_result *GetIdentityProviderResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetIdentityProviderResponse{}
	_body, _err := client.GetIdentityProviderWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the advanced configuration information.
//
// @param request - GetIdentityProviderAdvancedConfigurationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetIdentityProviderAdvancedConfigurationResponse
func (client *Client) GetIdentityProviderAdvancedConfigurationWithOptions(request *GetIdentityProviderAdvancedConfigurationRequest, runtime *dara.RuntimeOptions) (_result *GetIdentityProviderAdvancedConfigurationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.IdentityProviderId) {
		query["IdentityProviderId"] = request.IdentityProviderId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetIdentityProviderAdvancedConfiguration"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetIdentityProviderAdvancedConfigurationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the advanced configuration information.
//
// @param request - GetIdentityProviderAdvancedConfigurationRequest
//
// @return GetIdentityProviderAdvancedConfigurationResponse
func (client *Client) GetIdentityProviderAdvancedConfiguration(request *GetIdentityProviderAdvancedConfigurationRequest) (_result *GetIdentityProviderAdvancedConfigurationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetIdentityProviderAdvancedConfigurationResponse{}
	_body, _err := client.GetIdentityProviderAdvancedConfigurationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves an IdP status check job.
//
// @param request - GetIdentityProviderStatusCheckJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetIdentityProviderStatusCheckJobResponse
func (client *Client) GetIdentityProviderStatusCheckJobWithOptions(request *GetIdentityProviderStatusCheckJobRequest, runtime *dara.RuntimeOptions) (_result *GetIdentityProviderStatusCheckJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.IdentityProviderId) {
		query["IdentityProviderId"] = request.IdentityProviderId
	}

	if !dara.IsNil(request.IdentityProviderStatusCheckJobId) {
		query["IdentityProviderStatusCheckJobId"] = request.IdentityProviderStatusCheckJobId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetIdentityProviderStatusCheckJob"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetIdentityProviderStatusCheckJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves an IdP status check job.
//
// @param request - GetIdentityProviderStatusCheckJobRequest
//
// @return GetIdentityProviderStatusCheckJobResponse
func (client *Client) GetIdentityProviderStatusCheckJob(request *GetIdentityProviderStatusCheckJobRequest) (_result *GetIdentityProviderStatusCheckJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetIdentityProviderStatusCheckJobResponse{}
	_body, _err := client.GetIdentityProviderStatusCheckJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the IdP inbound synchronization configuration.
//
// @param request - GetIdentityProviderUdPullConfigurationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetIdentityProviderUdPullConfigurationResponse
func (client *Client) GetIdentityProviderUdPullConfigurationWithOptions(request *GetIdentityProviderUdPullConfigurationRequest, runtime *dara.RuntimeOptions) (_result *GetIdentityProviderUdPullConfigurationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.IdentityProviderId) {
		query["IdentityProviderId"] = request.IdentityProviderId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetIdentityProviderUdPullConfiguration"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetIdentityProviderUdPullConfigurationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the IdP inbound synchronization configuration.
//
// @param request - GetIdentityProviderUdPullConfigurationRequest
//
// @return GetIdentityProviderUdPullConfigurationResponse
func (client *Client) GetIdentityProviderUdPullConfiguration(request *GetIdentityProviderUdPullConfigurationRequest) (_result *GetIdentityProviderUdPullConfigurationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetIdentityProviderUdPullConfigurationResponse{}
	_body, _err := client.GetIdentityProviderUdPullConfigurationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the outbound synchronization configuration of an IdP.
//
// @param request - GetIdentityProviderUdPushConfigurationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetIdentityProviderUdPushConfigurationResponse
func (client *Client) GetIdentityProviderUdPushConfigurationWithOptions(request *GetIdentityProviderUdPushConfigurationRequest, runtime *dara.RuntimeOptions) (_result *GetIdentityProviderUdPushConfigurationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.IdentityProviderId) {
		query["IdentityProviderId"] = request.IdentityProviderId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetIdentityProviderUdPushConfiguration"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetIdentityProviderUdPushConfigurationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the outbound synchronization configuration of an IdP.
//
// @param request - GetIdentityProviderUdPushConfigurationRequest
//
// @return GetIdentityProviderUdPushConfigurationResponse
func (client *Client) GetIdentityProviderUdPushConfiguration(request *GetIdentityProviderUdPushConfigurationRequest) (_result *GetIdentityProviderUdPushConfigurationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetIdentityProviderUdPushConfigurationResponse{}
	_body, _err := client.GetIdentityProviderUdPushConfigurationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of an EIAM instance.
//
// @param request - GetInstanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetInstanceResponse
func (client *Client) GetInstanceWithOptions(request *GetInstanceRequest, runtime *dara.RuntimeOptions) (_result *GetInstanceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetInstance"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetInstanceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of an EIAM instance.
//
// @param request - GetInstanceRequest
//
// @return GetInstanceResponse
func (client *Client) GetInstance(request *GetInstanceRequest) (_result *GetInstanceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetInstanceResponse{}
	_body, _err := client.GetInstanceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the instance control elements.
//
// @param request - GetInstanceControlConfigurationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetInstanceControlConfigurationResponse
func (client *Client) GetInstanceControlConfigurationWithOptions(request *GetInstanceControlConfigurationRequest, runtime *dara.RuntimeOptions) (_result *GetInstanceControlConfigurationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ElementName) {
		query["ElementName"] = request.ElementName
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetInstanceControlConfiguration"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetInstanceControlConfigurationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the instance control elements.
//
// @param request - GetInstanceControlConfigurationRequest
//
// @return GetInstanceControlConfigurationResponse
func (client *Client) GetInstanceControlConfiguration(request *GetInstanceControlConfigurationRequest) (_result *GetInstanceControlConfigurationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetInstanceControlConfigurationResponse{}
	_body, _err := client.GetInstanceControlConfigurationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the language and time zone information of an instance.
//
// @param request - GetInstanceGlobalizationConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetInstanceGlobalizationConfigResponse
func (client *Client) GetInstanceGlobalizationConfigWithOptions(request *GetInstanceGlobalizationConfigRequest, runtime *dara.RuntimeOptions) (_result *GetInstanceGlobalizationConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetInstanceGlobalizationConfig"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetInstanceGlobalizationConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the language and time zone information of an instance.
//
// @param request - GetInstanceGlobalizationConfigRequest
//
// @return GetInstanceGlobalizationConfigResponse
func (client *Client) GetInstanceGlobalizationConfig(request *GetInstanceGlobalizationConfigRequest) (_result *GetInstanceGlobalizationConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetInstanceGlobalizationConfigResponse{}
	_body, _err := client.GetInstanceGlobalizationConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the active license information of an instance.
//
// Description:
//
// Make sure that the instance is no longer in use. After an EIAM instance is deleted, all related data is deleted.
//
// @param request - GetInstanceLicenseRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetInstanceLicenseResponse
func (client *Client) GetInstanceLicenseWithOptions(request *GetInstanceLicenseRequest, runtime *dara.RuntimeOptions) (_result *GetInstanceLicenseResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetInstanceLicense"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetInstanceLicenseResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the active license information of an instance.
//
// Description:
//
// Make sure that the instance is no longer in use. After an EIAM instance is deleted, all related data is deleted.
//
// @param request - GetInstanceLicenseRequest
//
// @return GetInstanceLicenseResponse
func (client *Client) GetInstanceLicense(request *GetInstanceLicenseRequest) (_result *GetInstanceLicenseResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetInstanceLicenseResponse{}
	_body, _err := client.GetInstanceLicenseWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves information about all modules under a level-1 module.
//
// @param request - GetInstanceModuleInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetInstanceModuleInfoResponse
func (client *Client) GetInstanceModuleInfoWithOptions(request *GetInstanceModuleInfoRequest, runtime *dara.RuntimeOptions) (_result *GetInstanceModuleInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ModuleKey) {
		query["ModuleKey"] = request.ModuleKey
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetInstanceModuleInfo"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetInstanceModuleInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves information about all modules under a level-1 module.
//
// @param request - GetInstanceModuleInfoRequest
//
// @return GetInstanceModuleInfoResponse
func (client *Client) GetInstanceModuleInfo(request *GetInstanceModuleInfoRequest) (_result *GetInstanceModuleInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetInstanceModuleInfoResponse{}
	_body, _err := client.GetInstanceModuleInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a single type of quota for an instance.
//
// @param request - GetInstanceQuotaRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetInstanceQuotaResponse
func (client *Client) GetInstanceQuotaWithOptions(request *GetInstanceQuotaRequest, runtime *dara.RuntimeOptions) (_result *GetInstanceQuotaResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.QuotaKey) {
		query["QuotaKey"] = request.QuotaKey
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetInstanceQuota"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetInstanceQuotaResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a single type of quota for an instance.
//
// @param request - GetInstanceQuotaRequest
//
// @return GetInstanceQuotaResponse
func (client *Client) GetInstanceQuota(request *GetInstanceQuotaRequest) (_result *GetInstanceQuotaResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetInstanceQuotaResponse{}
	_body, _err := client.GetInstanceQuotaWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the trial status of an instance.
//
// @param request - GetInstanceTrialStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetInstanceTrialStatusResponse
func (client *Client) GetInstanceTrialStatusWithOptions(request *GetInstanceTrialStatusRequest, runtime *dara.RuntimeOptions) (_result *GetInstanceTrialStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetInstanceTrialStatus"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetInstanceTrialStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the trial status of an instance.
//
// @param request - GetInstanceTrialStatusRequest
//
// @return GetInstanceTrialStatusResponse
func (client *Client) GetInstanceTrialStatus(request *GetInstanceTrialStatusRequest) (_result *GetInstanceTrialStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetInstanceTrialStatusResponse{}
	_body, _err := client.GetInstanceTrialStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries resource synchronization tasks.
//
// @param request - GetInventorySynchronizationJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetInventorySynchronizationJobResponse
func (client *Client) GetInventorySynchronizationJobWithOptions(request *GetInventorySynchronizationJobRequest, runtime *dara.RuntimeOptions) (_result *GetInventorySynchronizationJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.InventorySynchronizationJobId) {
		query["InventorySynchronizationJobId"] = request.InventorySynchronizationJobId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetInventorySynchronizationJob"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetInventorySynchronizationJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries resource synchronization tasks.
//
// @param request - GetInventorySynchronizationJobRequest
//
// @return GetInventorySynchronizationJobResponse
func (client *Client) GetInventorySynchronizationJob(request *GetInventorySynchronizationJobRequest) (_result *GetInventorySynchronizationJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetInventorySynchronizationJobResponse{}
	_body, _err := client.GetInventorySynchronizationJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Sets the post-logon redirect application for a brand.
//
// @param request - GetLoginRedirectApplicationForBrandRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetLoginRedirectApplicationForBrandResponse
func (client *Client) GetLoginRedirectApplicationForBrandWithOptions(request *GetLoginRedirectApplicationForBrandRequest, runtime *dara.RuntimeOptions) (_result *GetLoginRedirectApplicationForBrandResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BrandId) {
		query["BrandId"] = request.BrandId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetLoginRedirectApplicationForBrand"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetLoginRedirectApplicationForBrandResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sets the post-logon redirect application for a brand.
//
// @param request - GetLoginRedirectApplicationForBrandRequest
//
// @return GetLoginRedirectApplicationForBrandResponse
func (client *Client) GetLoginRedirectApplicationForBrand(request *GetLoginRedirectApplicationForBrandRequest) (_result *GetLoginRedirectApplicationForBrandResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetLoginRedirectApplicationForBrandResponse{}
	_body, _err := client.GetLoginRedirectApplicationForBrandWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of a specified network access endpoint.
//
// @param request - GetNetworkAccessEndpointRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetNetworkAccessEndpointResponse
func (client *Client) GetNetworkAccessEndpointWithOptions(request *GetNetworkAccessEndpointRequest, runtime *dara.RuntimeOptions) (_result *GetNetworkAccessEndpointResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NetworkAccessEndpointId) {
		query["NetworkAccessEndpointId"] = request.NetworkAccessEndpointId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetNetworkAccessEndpoint"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetNetworkAccessEndpointResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a specified network access endpoint.
//
// @param request - GetNetworkAccessEndpointRequest
//
// @return GetNetworkAccessEndpointResponse
func (client *Client) GetNetworkAccessEndpoint(request *GetNetworkAccessEndpointRequest) (_result *GetNetworkAccessEndpointResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetNetworkAccessEndpointResponse{}
	_body, _err := client.GetNetworkAccessEndpointWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a network zone object.
//
// @param request - GetNetworkZoneRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetNetworkZoneResponse
func (client *Client) GetNetworkZoneWithOptions(request *GetNetworkZoneRequest, runtime *dara.RuntimeOptions) (_result *GetNetworkZoneResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NetworkZoneId) {
		query["NetworkZoneId"] = request.NetworkZoneId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetNetworkZone"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetNetworkZoneResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a network zone object.
//
// @param request - GetNetworkZoneRequest
//
// @return GetNetworkZoneResponse
func (client *Client) GetNetworkZone(request *GetNetworkZoneRequest) (_result *GetNetworkZoneResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetNetworkZoneResponse{}
	_body, _err := client.GetNetworkZoneWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the information of an EIAM organization.
//
// @param request - GetOrganizationalUnitRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetOrganizationalUnitResponse
func (client *Client) GetOrganizationalUnitWithOptions(request *GetOrganizationalUnitRequest, runtime *dara.RuntimeOptions) (_result *GetOrganizationalUnitResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.OrganizationalUnitId) {
		query["OrganizationalUnitId"] = request.OrganizationalUnitId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetOrganizationalUnit"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetOrganizationalUnitResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the information of an EIAM organization.
//
// @param request - GetOrganizationalUnitRequest
//
// @return GetOrganizationalUnitResponse
func (client *Client) GetOrganizationalUnit(request *GetOrganizationalUnitRequest) (_result *GetOrganizationalUnitResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetOrganizationalUnitResponse{}
	_body, _err := client.GetOrganizationalUnitWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the password complexity policy for a specified EIAM instance.
//
// @param request - GetPasswordComplexityConfigurationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetPasswordComplexityConfigurationResponse
func (client *Client) GetPasswordComplexityConfigurationWithOptions(request *GetPasswordComplexityConfigurationRequest, runtime *dara.RuntimeOptions) (_result *GetPasswordComplexityConfigurationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetPasswordComplexityConfiguration"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetPasswordComplexityConfigurationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the password complexity policy for a specified EIAM instance.
//
// @param request - GetPasswordComplexityConfigurationRequest
//
// @return GetPasswordComplexityConfigurationResponse
func (client *Client) GetPasswordComplexityConfiguration(request *GetPasswordComplexityConfigurationRequest) (_result *GetPasswordComplexityConfigurationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetPasswordComplexityConfigurationResponse{}
	_body, _err := client.GetPasswordComplexityConfigurationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the password expiration policy for a specified EIAM instance.
//
// @param request - GetPasswordExpirationConfigurationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetPasswordExpirationConfigurationResponse
func (client *Client) GetPasswordExpirationConfigurationWithOptions(request *GetPasswordExpirationConfigurationRequest, runtime *dara.RuntimeOptions) (_result *GetPasswordExpirationConfigurationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetPasswordExpirationConfiguration"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetPasswordExpirationConfigurationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the password expiration policy for a specified EIAM instance.
//
// @param request - GetPasswordExpirationConfigurationRequest
//
// @return GetPasswordExpirationConfigurationResponse
func (client *Client) GetPasswordExpirationConfiguration(request *GetPasswordExpirationConfigurationRequest) (_result *GetPasswordExpirationConfigurationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetPasswordExpirationConfigurationResponse{}
	_body, _err := client.GetPasswordExpirationConfigurationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the password history policy of a specified EIAM instance.
//
// @param request - GetPasswordHistoryConfigurationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetPasswordHistoryConfigurationResponse
func (client *Client) GetPasswordHistoryConfigurationWithOptions(request *GetPasswordHistoryConfigurationRequest, runtime *dara.RuntimeOptions) (_result *GetPasswordHistoryConfigurationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetPasswordHistoryConfiguration"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetPasswordHistoryConfigurationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the password history policy of a specified EIAM instance.
//
// @param request - GetPasswordHistoryConfigurationRequest
//
// @return GetPasswordHistoryConfigurationResponse
func (client *Client) GetPasswordHistoryConfiguration(request *GetPasswordHistoryConfigurationRequest) (_result *GetPasswordHistoryConfigurationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetPasswordHistoryConfigurationResponse{}
	_body, _err := client.GetPasswordHistoryConfigurationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the EIAM password initialization policy.
//
// @param request - GetPasswordInitializationConfigurationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetPasswordInitializationConfigurationResponse
func (client *Client) GetPasswordInitializationConfigurationWithOptions(request *GetPasswordInitializationConfigurationRequest, runtime *dara.RuntimeOptions) (_result *GetPasswordInitializationConfigurationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetPasswordInitializationConfiguration"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetPasswordInitializationConfigurationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the EIAM password initialization policy.
//
// @param request - GetPasswordInitializationConfigurationRequest
//
// @return GetPasswordInitializationConfigurationResponse
func (client *Client) GetPasswordInitializationConfiguration(request *GetPasswordInitializationConfigurationRequest) (_result *GetPasswordInitializationConfigurationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetPasswordInitializationConfigurationResponse{}
	_body, _err := client.GetPasswordInitializationConfigurationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the scope permissions of a specified resource server.
//
// @param request - GetResourceServerScopeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetResourceServerScopeResponse
func (client *Client) GetResourceServerScopeWithOptions(request *GetResourceServerScopeRequest, runtime *dara.RuntimeOptions) (_result *GetResourceServerScopeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ResourceServerScopeId) {
		query["ResourceServerScopeId"] = request.ResourceServerScopeId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetResourceServerScope"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetResourceServerScopeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the scope permissions of a specified resource server.
//
// @param request - GetResourceServerScopeRequest
//
// @return GetResourceServerScopeResponse
func (client *Client) GetResourceServerScope(request *GetResourceServerScopeRequest) (_result *GetResourceServerScopeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetResourceServerScopeResponse{}
	_body, _err := client.GetResourceServerScopeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the root organization information of EIAM.
//
// @param request - GetRootOrganizationalUnitRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetRootOrganizationalUnitResponse
func (client *Client) GetRootOrganizationalUnitWithOptions(request *GetRootOrganizationalUnitRequest, runtime *dara.RuntimeOptions) (_result *GetRootOrganizationalUnitResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetRootOrganizationalUnit"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetRootOrganizationalUnitResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the root organization information of EIAM.
//
// @param request - GetRootOrganizationalUnitRequest
//
// @return GetRootOrganizationalUnitResponse
func (client *Client) GetRootOrganizationalUnit(request *GetRootOrganizationalUnitRequest) (_result *GetRootOrganizationalUnitResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetRootOrganizationalUnitResponse{}
	_body, _err := client.GetRootOrganizationalUnitWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the service quota.
//
// @param request - GetServiceQuotaRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetServiceQuotaResponse
func (client *Client) GetServiceQuotaWithOptions(request *GetServiceQuotaRequest, runtime *dara.RuntimeOptions) (_result *GetServiceQuotaResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.QuotaType) {
		query["QuotaType"] = request.QuotaType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetServiceQuota"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetServiceQuotaResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the service quota.
//
// @param request - GetServiceQuotaRequest
//
// @return GetServiceQuotaResponse
func (client *Client) GetServiceQuota(request *GetServiceQuotaRequest) (_result *GetServiceQuotaResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetServiceQuotaResponse{}
	_body, _err := client.GetServiceQuotaWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Obtains the information about a single synchronization job.
//
// @param request - GetSynchronizationJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSynchronizationJobResponse
func (client *Client) GetSynchronizationJobWithOptions(request *GetSynchronizationJobRequest, runtime *dara.RuntimeOptions) (_result *GetSynchronizationJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.SynchronizationJobId) {
		query["SynchronizationJobId"] = request.SynchronizationJobId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSynchronizationJob"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSynchronizationJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Obtains the information about a single synchronization job.
//
// @param request - GetSynchronizationJobRequest
//
// @return GetSynchronizationJobResponse
func (client *Client) GetSynchronizationJob(request *GetSynchronizationJobRequest) (_result *GetSynchronizationJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetSynchronizationJobResponse{}
	_body, _err := client.GetSynchronizationJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the trusted origins in a specified EIAM instance.
//
// Description:
//
// Queries the trusted origins in a specified EIAM instance.
//
// @param request - GetTrustedOriginRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetTrustedOriginResponse
func (client *Client) GetTrustedOriginWithOptions(request *GetTrustedOriginRequest, runtime *dara.RuntimeOptions) (_result *GetTrustedOriginResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.TrustedOriginId) {
		query["TrustedOriginId"] = request.TrustedOriginId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetTrustedOrigin"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetTrustedOriginResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the trusted origins in a specified EIAM instance.
//
// Description:
//
// Queries the trusted origins in a specified EIAM instance.
//
// @param request - GetTrustedOriginRequest
//
// @return GetTrustedOriginResponse
func (client *Client) GetTrustedOrigin(request *GetTrustedOriginRequest) (_result *GetTrustedOriginResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetTrustedOriginResponse{}
	_body, _err := client.GetTrustedOriginWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of an EIAM account.
//
// @param request - GetUserRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetUserResponse
func (client *Client) GetUserWithOptions(request *GetUserRequest, runtime *dara.RuntimeOptions) (_result *GetUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.UserId) {
		query["UserId"] = request.UserId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetUser"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetUserResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of an EIAM account.
//
// @param request - GetUserRequest
//
// @return GetUserResponse
func (client *Client) GetUser(request *GetUserRequest) (_result *GetUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetUserResponse{}
	_body, _err := client.GetUserWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists invocation events.
//
// @param request - ListActionTrackEventTypesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListActionTrackEventTypesResponse
func (client *Client) ListActionTrackEventTypesWithOptions(request *ListActionTrackEventTypesRequest, runtime *dara.RuntimeOptions) (_result *ListActionTrackEventTypesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.PreviousToken) {
		query["PreviousToken"] = request.PreviousToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListActionTrackEventTypes"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListActionTrackEventTypesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists invocation events.
//
// @param request - ListActionTrackEventTypesRequest
//
// @return ListActionTrackEventTypesResponse
func (client *Client) ListActionTrackEventTypes(request *ListActionTrackEventTypesRequest) (_result *ListActionTrackEventTypesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListActionTrackEventTypesResponse{}
	_body, _err := client.ListActionTrackEventTypesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of application accounts for an application by using paging.
//
// @param request - ListApplicationAccountsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListApplicationAccountsResponse
func (client *Client) ListApplicationAccountsWithOptions(request *ListApplicationAccountsRequest, runtime *dara.RuntimeOptions) (_result *ListApplicationAccountsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListApplicationAccounts"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListApplicationAccountsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of application accounts for an application by using paging.
//
// @param request - ListApplicationAccountsRequest
//
// @return ListApplicationAccountsResponse
func (client *Client) ListApplicationAccounts(request *ListApplicationAccountsRequest) (_result *ListApplicationAccountsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListApplicationAccountsResponse{}
	_body, _err := client.ListApplicationAccountsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries all accounts of a specified user under the current application.
//
// Description:
//
// This operation queries only the direct permissions of the organization, which are the applications directly assigned to the organization. When you call this operation, you can use the **ApplicationIds*	- parameter to filter applications.
//
// @param request - ListApplicationAccountsForUserRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListApplicationAccountsForUserResponse
func (client *Client) ListApplicationAccountsForUserWithOptions(request *ListApplicationAccountsForUserRequest, runtime *dara.RuntimeOptions) (_result *ListApplicationAccountsForUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.UserId) {
		query["UserId"] = request.UserId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListApplicationAccountsForUser"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListApplicationAccountsForUserResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries all accounts of a specified user under the current application.
//
// Description:
//
// This operation queries only the direct permissions of the organization, which are the applications directly assigned to the organization. When you call this operation, you can use the **ApplicationIds*	- parameter to filter applications.
//
// @param request - ListApplicationAccountsForUserRequest
//
// @return ListApplicationAccountsForUserResponse
func (client *Client) ListApplicationAccountsForUser(request *ListApplicationAccountsForUserRequest) (_result *ListApplicationAccountsForUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListApplicationAccountsForUserResponse{}
	_body, _err := client.ListApplicationAccountsForUserWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries all client secrets for an EIAM application. The key data in the response is masked. To obtain an unmasked key, call the ObtainApplicationClientSecret operation.
//
// @param request - ListApplicationClientSecretsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListApplicationClientSecretsResponse
func (client *Client) ListApplicationClientSecretsWithOptions(request *ListApplicationClientSecretsRequest, runtime *dara.RuntimeOptions) (_result *ListApplicationClientSecretsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListApplicationClientSecrets"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListApplicationClientSecretsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries all client secrets for an EIAM application. The key data in the response is masked. To obtain an unmasked key, call the ObtainApplicationClientSecret operation.
//
// @param request - ListApplicationClientSecretsRequest
//
// @return ListApplicationClientSecretsResponse
func (client *Client) ListApplicationClientSecrets(request *ListApplicationClientSecretsRequest) (_result *ListApplicationClientSecretsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListApplicationClientSecretsResponse{}
	_body, _err := client.ListApplicationClientSecretsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of application federated credentials.
//
// @param request - ListApplicationFederatedCredentialsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListApplicationFederatedCredentialsResponse
func (client *Client) ListApplicationFederatedCredentialsWithOptions(request *ListApplicationFederatedCredentialsRequest, runtime *dara.RuntimeOptions) (_result *ListApplicationFederatedCredentialsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationFederatedCredentialType) {
		query["ApplicationFederatedCredentialType"] = request.ApplicationFederatedCredentialType
	}

	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.PreviousToken) {
		query["PreviousToken"] = request.PreviousToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListApplicationFederatedCredentials"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListApplicationFederatedCredentialsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of application federated credentials.
//
// @param request - ListApplicationFederatedCredentialsRequest
//
// @return ListApplicationFederatedCredentialsResponse
func (client *Client) ListApplicationFederatedCredentials(request *ListApplicationFederatedCredentialsRequest) (_result *ListApplicationFederatedCredentialsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListApplicationFederatedCredentialsResponse{}
	_body, _err := client.ListApplicationFederatedCredentialsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a list of application federated credentials based on the federated trust source ID.
//
// @param request - ListApplicationFederatedCredentialsForProviderRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListApplicationFederatedCredentialsForProviderResponse
func (client *Client) ListApplicationFederatedCredentialsForProviderWithOptions(request *ListApplicationFederatedCredentialsForProviderRequest, runtime *dara.RuntimeOptions) (_result *ListApplicationFederatedCredentialsForProviderResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FederatedCredentialProviderId) {
		query["FederatedCredentialProviderId"] = request.FederatedCredentialProviderId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.PreviousToken) {
		query["PreviousToken"] = request.PreviousToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListApplicationFederatedCredentialsForProvider"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListApplicationFederatedCredentialsForProviderResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of application federated credentials based on the federated trust source ID.
//
// @param request - ListApplicationFederatedCredentialsForProviderRequest
//
// @return ListApplicationFederatedCredentialsForProviderResponse
func (client *Client) ListApplicationFederatedCredentialsForProvider(request *ListApplicationFederatedCredentialsForProviderRequest) (_result *ListApplicationFederatedCredentialsForProviderResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListApplicationFederatedCredentialsForProviderResponse{}
	_body, _err := client.ListApplicationFederatedCredentialsForProviderWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a list of application roles by using a cursor.
//
// @param request - ListApplicationRolesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListApplicationRolesResponse
func (client *Client) ListApplicationRolesWithOptions(request *ListApplicationRolesRequest, runtime *dara.RuntimeOptions) (_result *ListApplicationRolesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.Filter) {
		query["Filter"] = request.Filter
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListApplicationRoles"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListApplicationRolesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of application roles by using a cursor.
//
// @param request - ListApplicationRolesRequest
//
// @return ListApplicationRolesResponse
func (client *Client) ListApplicationRoles(request *ListApplicationRolesRequest) (_result *ListApplicationRolesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListApplicationRolesResponse{}
	_body, _err := client.ListApplicationRolesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the account synchronization types supported by an application.
//
// @param request - ListApplicationSupportedProvisionProtocolTypesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListApplicationSupportedProvisionProtocolTypesResponse
func (client *Client) ListApplicationSupportedProvisionProtocolTypesWithOptions(request *ListApplicationSupportedProvisionProtocolTypesRequest, runtime *dara.RuntimeOptions) (_result *ListApplicationSupportedProvisionProtocolTypesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListApplicationSupportedProvisionProtocolTypes"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListApplicationSupportedProvisionProtocolTypesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the account synchronization types supported by an application.
//
// @param request - ListApplicationSupportedProvisionProtocolTypesRequest
//
// @return ListApplicationSupportedProvisionProtocolTypesResponse
func (client *Client) ListApplicationSupportedProvisionProtocolTypes(request *ListApplicationSupportedProvisionProtocolTypesRequest) (_result *ListApplicationSupportedProvisionProtocolTypesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListApplicationSupportedProvisionProtocolTypesResponse{}
	_body, _err := client.ListApplicationSupportedProvisionProtocolTypesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a list of application tokens.
//
// @param request - ListApplicationTokensRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListApplicationTokensResponse
func (client *Client) ListApplicationTokensWithOptions(request *ListApplicationTokensRequest, runtime *dara.RuntimeOptions) (_result *ListApplicationTokensResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.ApplicationTokenType) {
		query["ApplicationTokenType"] = request.ApplicationTokenType
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListApplicationTokens"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListApplicationTokensResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of application tokens.
//
// @param request - ListApplicationTokensRequest
//
// @return ListApplicationTokensResponse
func (client *Client) ListApplicationTokens(request *ListApplicationTokensRequest) (_result *ListApplicationTokensResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListApplicationTokensResponse{}
	_body, _err := client.ListApplicationTokensWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the information of one or more EIAM applications by paging.
//
// @param request - ListApplicationsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListApplicationsResponse
func (client *Client) ListApplicationsWithOptions(request *ListApplicationsRequest, runtime *dara.RuntimeOptions) (_result *ListApplicationsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationCreationType) {
		query["ApplicationCreationType"] = request.ApplicationCreationType
	}

	if !dara.IsNil(request.ApplicationIdentityType) {
		query["ApplicationIdentityType"] = request.ApplicationIdentityType
	}

	if !dara.IsNil(request.ApplicationIds) {
		query["ApplicationIds"] = request.ApplicationIds
	}

	if !dara.IsNil(request.ApplicationName) {
		query["ApplicationName"] = request.ApplicationName
	}

	if !dara.IsNil(request.ApplicationTemplateId) {
		query["ApplicationTemplateId"] = request.ApplicationTemplateId
	}

	if !dara.IsNil(request.AuthorizationType) {
		query["AuthorizationType"] = request.AuthorizationType
	}

	if !dara.IsNil(request.CustomFields) {
		query["CustomFields"] = request.CustomFields
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.M2MClientStatus) {
		query["M2MClientStatus"] = request.M2MClientStatus
	}

	if !dara.IsNil(request.ManagedServiceCode) {
		query["ManagedServiceCode"] = request.ManagedServiceCode
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ResourceServerStatus) {
		query["ResourceServerStatus"] = request.ResourceServerStatus
	}

	if !dara.IsNil(request.ServiceManaged) {
		query["ServiceManaged"] = request.ServiceManaged
	}

	if !dara.IsNil(request.SsoType) {
		query["SsoType"] = request.SsoType
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListApplications"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListApplicationsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the information of one or more EIAM applications by paging.
//
// @param request - ListApplicationsRequest
//
// @return ListApplicationsResponse
func (client *Client) ListApplications(request *ListApplicationsRequest) (_result *ListApplicationsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListApplicationsResponse{}
	_body, _err := client.ListApplicationsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists the applications associated with an authorization rule.
//
// @param request - ListApplicationsForAuthorizationRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListApplicationsForAuthorizationRuleResponse
func (client *Client) ListApplicationsForAuthorizationRuleWithOptions(request *ListApplicationsForAuthorizationRuleRequest, runtime *dara.RuntimeOptions) (_result *ListApplicationsForAuthorizationRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AuthorizationRuleId) {
		query["AuthorizationRuleId"] = request.AuthorizationRuleId
	}

	if !dara.IsNil(request.Filter) {
		query["Filter"] = request.Filter
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListApplicationsForAuthorizationRule"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListApplicationsForAuthorizationRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists the applications associated with an authorization rule.
//
// @param request - ListApplicationsForAuthorizationRuleRequest
//
// @return ListApplicationsForAuthorizationRuleResponse
func (client *Client) ListApplicationsForAuthorizationRule(request *ListApplicationsForAuthorizationRuleRequest) (_result *ListApplicationsForAuthorizationRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListApplicationsForAuthorizationRuleResponse{}
	_body, _err := client.ListApplicationsForAuthorizationRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of applications that an EIAM group can access.
//
// @param request - ListApplicationsForGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListApplicationsForGroupResponse
func (client *Client) ListApplicationsForGroupWithOptions(request *ListApplicationsForGroupRequest, runtime *dara.RuntimeOptions) (_result *ListApplicationsForGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationIds) {
		query["ApplicationIds"] = request.ApplicationIds
	}

	if !dara.IsNil(request.GroupId) {
		query["GroupId"] = request.GroupId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListApplicationsForGroup"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListApplicationsForGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of applications that an EIAM group can access.
//
// @param request - ListApplicationsForGroupRequest
//
// @return ListApplicationsForGroupResponse
func (client *Client) ListApplicationsForGroup(request *ListApplicationsForGroupRequest) (_result *ListApplicationsForGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListApplicationsForGroupResponse{}
	_body, _err := client.ListApplicationsForGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the applications associated with a network access endpoint.
//
// @param request - ListApplicationsForNetworkAccessEndpointRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListApplicationsForNetworkAccessEndpointResponse
func (client *Client) ListApplicationsForNetworkAccessEndpointWithOptions(request *ListApplicationsForNetworkAccessEndpointRequest, runtime *dara.RuntimeOptions) (_result *ListApplicationsForNetworkAccessEndpointResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NetworkAccessEndpointId) {
		query["NetworkAccessEndpointId"] = request.NetworkAccessEndpointId
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListApplicationsForNetworkAccessEndpoint"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListApplicationsForNetworkAccessEndpointResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the applications associated with a network access endpoint.
//
// @param request - ListApplicationsForNetworkAccessEndpointRequest
//
// @return ListApplicationsForNetworkAccessEndpointResponse
func (client *Client) ListApplicationsForNetworkAccessEndpoint(request *ListApplicationsForNetworkAccessEndpointRequest) (_result *ListApplicationsForNetworkAccessEndpointResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListApplicationsForNetworkAccessEndpointResponse{}
	_body, _err := client.ListApplicationsForNetworkAccessEndpointWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the applications associated with a network zone.
//
// @param request - ListApplicationsForNetworkZoneRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListApplicationsForNetworkZoneResponse
func (client *Client) ListApplicationsForNetworkZoneWithOptions(request *ListApplicationsForNetworkZoneRequest, runtime *dara.RuntimeOptions) (_result *ListApplicationsForNetworkZoneResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NetworkZoneId) {
		query["NetworkZoneId"] = request.NetworkZoneId
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.PreviousToken) {
		query["PreviousToken"] = request.PreviousToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListApplicationsForNetworkZone"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListApplicationsForNetworkZoneResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the applications associated with a network zone.
//
// @param request - ListApplicationsForNetworkZoneRequest
//
// @return ListApplicationsForNetworkZoneResponse
func (client *Client) ListApplicationsForNetworkZone(request *ListApplicationsForNetworkZoneRequest) (_result *ListApplicationsForNetworkZoneResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListApplicationsForNetworkZoneResponse{}
	_body, _err := client.ListApplicationsForNetworkZoneWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Invokes the ListApplicationsForOrganizationalUnit operation to query a list of applications accessible to an EIAM organizational unit by using paging. The returned result includes application IDs. To obtain detailed application information, invoke the GetApplication operation.
//
// Description:
//
// This operation queries only the direct permissions of the organizational unit, which are the applications directly assigned to the organizational unit. When you call this operation, you can filter applications by using the **ApplicationIds*	- parameter.
//
// @param request - ListApplicationsForOrganizationalUnitRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListApplicationsForOrganizationalUnitResponse
func (client *Client) ListApplicationsForOrganizationalUnitWithOptions(request *ListApplicationsForOrganizationalUnitRequest, runtime *dara.RuntimeOptions) (_result *ListApplicationsForOrganizationalUnitResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationIds) {
		query["ApplicationIds"] = request.ApplicationIds
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.OrganizationalUnitId) {
		query["OrganizationalUnitId"] = request.OrganizationalUnitId
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListApplicationsForOrganizationalUnit"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListApplicationsForOrganizationalUnitResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Invokes the ListApplicationsForOrganizationalUnit operation to query a list of applications accessible to an EIAM organizational unit by using paging. The returned result includes application IDs. To obtain detailed application information, invoke the GetApplication operation.
//
// Description:
//
// This operation queries only the direct permissions of the organizational unit, which are the applications directly assigned to the organizational unit. When you call this operation, you can filter applications by using the **ApplicationIds*	- parameter.
//
// @param request - ListApplicationsForOrganizationalUnitRequest
//
// @return ListApplicationsForOrganizationalUnitResponse
func (client *Client) ListApplicationsForOrganizationalUnit(request *ListApplicationsForOrganizationalUnitRequest) (_result *ListApplicationsForOrganizationalUnitResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListApplicationsForOrganizationalUnitResponse{}
	_body, _err := client.ListApplicationsForOrganizationalUnitWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Calls the ListApplicationsForUser operation to perform a paging query on the list of applications accessible to an EIAM account. The response includes application IDs. To obtain detailed application information, call the GetApplication operation.
//
// @param request - ListApplicationsForUserRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListApplicationsForUserResponse
func (client *Client) ListApplicationsForUserWithOptions(request *ListApplicationsForUserRequest, runtime *dara.RuntimeOptions) (_result *ListApplicationsForUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationIds) {
		query["ApplicationIds"] = request.ApplicationIds
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.QueryMode) {
		query["QueryMode"] = request.QueryMode
	}

	if !dara.IsNil(request.UserId) {
		query["UserId"] = request.UserId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListApplicationsForUser"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListApplicationsForUserResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Calls the ListApplicationsForUser operation to perform a paging query on the list of applications accessible to an EIAM account. The response includes application IDs. To obtain detailed application information, call the GetApplication operation.
//
// @param request - ListApplicationsForUserRequest
//
// @return ListApplicationsForUserResponse
func (client *Client) ListApplicationsForUser(request *ListApplicationsForUserRequest) (_result *ListApplicationsForUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListApplicationsForUserResponse{}
	_body, _err := client.ListApplicationsForUserWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists the authorization resources.
//
// Description:
//
// This operation queries only the direct permissions of an organization, which are applications directly assigned to the organization. When you call this operation, you can use the **ApplicationIds*	- parameter to filter applications.
//
// @param request - ListAuthorizationResourcesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAuthorizationResourcesResponse
func (client *Client) ListAuthorizationResourcesWithOptions(request *ListAuthorizationResourcesRequest, runtime *dara.RuntimeOptions) (_result *ListAuthorizationResourcesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AuthorizationRuleId) {
		query["AuthorizationRuleId"] = request.AuthorizationRuleId
	}

	if !dara.IsNil(request.Filter) {
		query["Filter"] = request.Filter
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAuthorizationResources"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAuthorizationResourcesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists the authorization resources.
//
// Description:
//
// This operation queries only the direct permissions of an organization, which are applications directly assigned to the organization. When you call this operation, you can use the **ApplicationIds*	- parameter to filter applications.
//
// @param request - ListAuthorizationResourcesRequest
//
// @return ListAuthorizationResourcesResponse
func (client *Client) ListAuthorizationResources(request *ListAuthorizationResourcesRequest) (_result *ListAuthorizationResourcesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListAuthorizationResourcesResponse{}
	_body, _err := client.ListAuthorizationResourcesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists authorization rules.
//
// @param request - ListAuthorizationRulesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAuthorizationRulesResponse
func (client *Client) ListAuthorizationRulesWithOptions(request *ListAuthorizationRulesRequest, runtime *dara.RuntimeOptions) (_result *ListAuthorizationRulesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Filter) {
		query["Filter"] = request.Filter
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAuthorizationRules"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAuthorizationRulesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists authorization rules.
//
// @param request - ListAuthorizationRulesRequest
//
// @return ListAuthorizationRulesResponse
func (client *Client) ListAuthorizationRules(request *ListAuthorizationRulesRequest) (_result *ListAuthorizationRulesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListAuthorizationRulesResponse{}
	_body, _err := client.ListAuthorizationRulesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists the authorization rules associated with an application.
//
// @param request - ListAuthorizationRulesForApplicationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAuthorizationRulesForApplicationResponse
func (client *Client) ListAuthorizationRulesForApplicationWithOptions(request *ListAuthorizationRulesForApplicationRequest, runtime *dara.RuntimeOptions) (_result *ListAuthorizationRulesForApplicationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAuthorizationRulesForApplication"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAuthorizationRulesForApplicationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists the authorization rules associated with an application.
//
// @param request - ListAuthorizationRulesForApplicationRequest
//
// @return ListAuthorizationRulesForApplicationResponse
func (client *Client) ListAuthorizationRulesForApplication(request *ListAuthorizationRulesForApplicationRequest) (_result *ListAuthorizationRulesForApplicationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListAuthorizationRulesForApplicationResponse{}
	_body, _err := client.ListAuthorizationRulesForApplicationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists the authorization rules associated with a group.
//
// @param request - ListAuthorizationRulesForGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAuthorizationRulesForGroupResponse
func (client *Client) ListAuthorizationRulesForGroupWithOptions(request *ListAuthorizationRulesForGroupRequest, runtime *dara.RuntimeOptions) (_result *ListAuthorizationRulesForGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GroupId) {
		query["GroupId"] = request.GroupId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAuthorizationRulesForGroup"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAuthorizationRulesForGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists the authorization rules associated with a group.
//
// @param request - ListAuthorizationRulesForGroupRequest
//
// @return ListAuthorizationRulesForGroupResponse
func (client *Client) ListAuthorizationRulesForGroup(request *ListAuthorizationRulesForGroupRequest) (_result *ListAuthorizationRulesForGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListAuthorizationRulesForGroupResponse{}
	_body, _err := client.ListAuthorizationRulesForGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists the authorization rules associated with an account.
//
// @param request - ListAuthorizationRulesForUserRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAuthorizationRulesForUserResponse
func (client *Client) ListAuthorizationRulesForUserWithOptions(request *ListAuthorizationRulesForUserRequest, runtime *dara.RuntimeOptions) (_result *ListAuthorizationRulesForUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.UserId) {
		query["UserId"] = request.UserId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAuthorizationRulesForUser"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAuthorizationRulesForUserResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists the authorization rules associated with an account.
//
// @param request - ListAuthorizationRulesForUserRequest
//
// @return ListAuthorizationRulesForUserResponse
func (client *Client) ListAuthorizationRulesForUser(request *ListAuthorizationRulesForUserRequest) (_result *ListAuthorizationRulesForUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListAuthorizationRulesForUserResponse{}
	_body, _err := client.ListAuthorizationRulesForUserWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a list of all authorization servers for an instance.
//
// @param request - ListAuthorizationServersRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAuthorizationServersResponse
func (client *Client) ListAuthorizationServersWithOptions(request *ListAuthorizationServersRequest, runtime *dara.RuntimeOptions) (_result *ListAuthorizationServersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAuthorizationServers"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAuthorizationServersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of all authorization servers for an instance.
//
// @param request - ListAuthorizationServersRequest
//
// @return ListAuthorizationServersResponse
func (client *Client) ListAuthorizationServers(request *ListAuthorizationServersRequest) (_result *ListAuthorizationServersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListAuthorizationServersResponse{}
	_body, _err := client.ListAuthorizationServersWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a list of brands.
//
// @param request - ListBrandsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListBrandsResponse
func (client *Client) ListBrandsWithOptions(request *ListBrandsRequest, runtime *dara.RuntimeOptions) (_result *ListBrandsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.PreviousToken) {
		query["PreviousToken"] = request.PreviousToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListBrands"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListBrandsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of brands.
//
// @param request - ListBrandsRequest
//
// @return ListBrandsResponse
func (client *Client) ListBrands(request *ListBrandsRequest) (_result *ListBrandsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListBrandsResponse{}
	_body, _err := client.ListBrandsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the ClientPublicKeys of a specified application by using a cursor.
//
// @param request - ListClientPublicKeysRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListClientPublicKeysResponse
func (client *Client) ListClientPublicKeysWithOptions(request *ListClientPublicKeysRequest, runtime *dara.RuntimeOptions) (_result *ListClientPublicKeysResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListClientPublicKeys"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListClientPublicKeysResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the ClientPublicKeys of a specified application by using a cursor.
//
// @param request - ListClientPublicKeysRequest
//
// @return ListClientPublicKeysResponse
func (client *Client) ListClientPublicKeys(request *ListClientPublicKeysRequest) (_result *ListClientPublicKeysResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListClientPublicKeysResponse{}
	_body, _err := client.ListClientPublicKeysWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the cloud account resource list with paging.
//
// @param request - ListCloudAccountResourcesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListCloudAccountResourcesResponse
func (client *Client) ListCloudAccountResourcesWithOptions(request *ListCloudAccountResourcesRequest, runtime *dara.RuntimeOptions) (_result *ListCloudAccountResourcesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CloudAccountId) {
		query["CloudAccountId"] = request.CloudAccountId
	}

	if !dara.IsNil(request.CloudAccountResourceEntityType) {
		query["CloudAccountResourceEntityType"] = request.CloudAccountResourceEntityType
	}

	if !dara.IsNil(request.CloudAccountResourceIds) {
		query["CloudAccountResourceIds"] = request.CloudAccountResourceIds
	}

	if !dara.IsNil(request.CloudAccountResourceNameContains) {
		query["CloudAccountResourceNameContains"] = request.CloudAccountResourceNameContains
	}

	if !dara.IsNil(request.CloudAccountResourceNamePrefix) {
		query["CloudAccountResourceNamePrefix"] = request.CloudAccountResourceNamePrefix
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListCloudAccountResources"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListCloudAccountResourcesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the cloud account resource list with paging.
//
// @param request - ListCloudAccountResourcesRequest
//
// @return ListCloudAccountResourcesResponse
func (client *Client) ListCloudAccountResources(request *ListCloudAccountResourcesRequest) (_result *ListCloudAccountResourcesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListCloudAccountResourcesResponse{}
	_body, _err := client.ListCloudAccountResourcesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of cloud account resources associated with a specified cloud permission template by using a paging query.
//
// @param request - ListCloudAccountResourcesForCloudPermissionTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListCloudAccountResourcesForCloudPermissionTemplateResponse
func (client *Client) ListCloudAccountResourcesForCloudPermissionTemplateWithOptions(request *ListCloudAccountResourcesForCloudPermissionTemplateRequest, runtime *dara.RuntimeOptions) (_result *ListCloudAccountResourcesForCloudPermissionTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CloudAccountId) {
		query["CloudAccountId"] = request.CloudAccountId
	}

	if !dara.IsNil(request.CloudAccountResourceEntityType) {
		query["CloudAccountResourceEntityType"] = request.CloudAccountResourceEntityType
	}

	if !dara.IsNil(request.CloudPermissionTemplateId) {
		query["CloudPermissionTemplateId"] = request.CloudPermissionTemplateId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListCloudAccountResourcesForCloudPermissionTemplate"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListCloudAccountResourcesForCloudPermissionTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of cloud account resources associated with a specified cloud permission template by using a paging query.
//
// @param request - ListCloudAccountResourcesForCloudPermissionTemplateRequest
//
// @return ListCloudAccountResourcesForCloudPermissionTemplateResponse
func (client *Client) ListCloudAccountResourcesForCloudPermissionTemplate(request *ListCloudAccountResourcesForCloudPermissionTemplateRequest) (_result *ListCloudAccountResourcesForCloudPermissionTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListCloudAccountResourcesForCloudPermissionTemplateResponse{}
	_body, _err := client.ListCloudAccountResourcesForCloudPermissionTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the information of one or more cloud account roles by using paging.
//
// @param request - ListCloudAccountRolesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListCloudAccountRolesResponse
func (client *Client) ListCloudAccountRolesWithOptions(request *ListCloudAccountRolesRequest, runtime *dara.RuntimeOptions) (_result *ListCloudAccountRolesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CloudAccountId) {
		query["CloudAccountId"] = request.CloudAccountId
	}

	if !dara.IsNil(request.CloudAccountRoleHealth) {
		query["CloudAccountRoleHealth"] = request.CloudAccountRoleHealth
	}

	if !dara.IsNil(request.CloudAccountRoleNameStartsWith) {
		query["CloudAccountRoleNameStartsWith"] = request.CloudAccountRoleNameStartsWith
	}

	if !dara.IsNil(request.Filter) {
		query["Filter"] = request.Filter
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListCloudAccountRoles"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListCloudAccountRolesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the information of one or more cloud account roles by using paging.
//
// @param request - ListCloudAccountRolesRequest
//
// @return ListCloudAccountRolesResponse
func (client *Client) ListCloudAccountRoles(request *ListCloudAccountRolesRequest) (_result *ListCloudAccountRolesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListCloudAccountRolesResponse{}
	_body, _err := client.ListCloudAccountRolesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the information of one or more cloud accounts by using paging.
//
// @param request - ListCloudAccountsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListCloudAccountsResponse
func (client *Client) ListCloudAccountsWithOptions(request *ListCloudAccountsRequest, runtime *dara.RuntimeOptions) (_result *ListCloudAccountsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CloudAccountHealth) {
		query["CloudAccountHealth"] = request.CloudAccountHealth
	}

	if !dara.IsNil(request.CloudAccountNameStartsWith) {
		query["CloudAccountNameStartsWith"] = request.CloudAccountNameStartsWith
	}

	if !dara.IsNil(request.Filter) {
		query["Filter"] = request.Filter
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.PrivilegeStatus) {
		query["PrivilegeStatus"] = request.PrivilegeStatus
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListCloudAccounts"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListCloudAccountsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the information of one or more cloud accounts by using paging.
//
// @param request - ListCloudAccountsRequest
//
// @return ListCloudAccountsResponse
func (client *Client) ListCloudAccounts(request *ListCloudAccountsRequest) (_result *ListCloudAccountsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListCloudAccountsResponse{}
	_body, _err := client.ListCloudAccountsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the information of one or more permission templates by paging.
//
// @param request - ListCloudPermissionTemplatesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListCloudPermissionTemplatesResponse
func (client *Client) ListCloudPermissionTemplatesWithOptions(request *ListCloudPermissionTemplatesRequest, runtime *dara.RuntimeOptions) (_result *ListCloudPermissionTemplatesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApprovalExemptStatus) {
		query["ApprovalExemptStatus"] = request.ApprovalExemptStatus
	}

	if !dara.IsNil(request.CloudAccountId) {
		query["CloudAccountId"] = request.CloudAccountId
	}

	if !dara.IsNil(request.CloudPermissionTemplateNamePrefix) {
		query["CloudPermissionTemplateNamePrefix"] = request.CloudPermissionTemplateNamePrefix
	}

	if !dara.IsNil(request.CloudPermissionTemplateSharingMode) {
		query["CloudPermissionTemplateSharingMode"] = request.CloudPermissionTemplateSharingMode
	}

	if !dara.IsNil(request.CloudPermissionTemplateUsageType) {
		query["CloudPermissionTemplateUsageType"] = request.CloudPermissionTemplateUsageType
	}

	if !dara.IsNil(request.CreatorType) {
		query["CreatorType"] = request.CreatorType
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListCloudPermissionTemplates"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListCloudPermissionTemplatesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the information of one or more permission templates by paging.
//
// @param request - ListCloudPermissionTemplatesRequest
//
// @return ListCloudPermissionTemplatesResponse
func (client *Client) ListCloudPermissionTemplates(request *ListCloudPermissionTemplatesRequest) (_result *ListCloudPermissionTemplatesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListCloudPermissionTemplatesResponse{}
	_body, _err := client.ListCloudPermissionTemplatesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists conditional access policies.
//
// Description:
//
// Queries conditional access policies by page.
//
// @param request - ListConditionalAccessPoliciesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListConditionalAccessPoliciesResponse
func (client *Client) ListConditionalAccessPoliciesWithOptions(request *ListConditionalAccessPoliciesRequest, runtime *dara.RuntimeOptions) (_result *ListConditionalAccessPoliciesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.PreviousToken) {
		query["PreviousToken"] = request.PreviousToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListConditionalAccessPolicies"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListConditionalAccessPoliciesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists conditional access policies.
//
// Description:
//
// Queries conditional access policies by page.
//
// @param request - ListConditionalAccessPoliciesRequest
//
// @return ListConditionalAccessPoliciesResponse
func (client *Client) ListConditionalAccessPolicies(request *ListConditionalAccessPoliciesRequest) (_result *ListConditionalAccessPoliciesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListConditionalAccessPoliciesResponse{}
	_body, _err := client.ListConditionalAccessPoliciesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the conditional access policies associated with an application.
//
// @param request - ListConditionalAccessPoliciesForApplicationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListConditionalAccessPoliciesForApplicationResponse
func (client *Client) ListConditionalAccessPoliciesForApplicationWithOptions(request *ListConditionalAccessPoliciesForApplicationRequest, runtime *dara.RuntimeOptions) (_result *ListConditionalAccessPoliciesForApplicationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListConditionalAccessPoliciesForApplication"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListConditionalAccessPoliciesForApplicationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the conditional access policies associated with an application.
//
// @param request - ListConditionalAccessPoliciesForApplicationRequest
//
// @return ListConditionalAccessPoliciesForApplicationResponse
func (client *Client) ListConditionalAccessPoliciesForApplication(request *ListConditionalAccessPoliciesForApplicationRequest) (_result *ListConditionalAccessPoliciesForApplicationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListConditionalAccessPoliciesForApplicationResponse{}
	_body, _err := client.ListConditionalAccessPoliciesForApplicationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the list of conditional access policies associated with a network zone.
//
// Description:
//
// Retrieves the list of conditional access policies associated with a network zone.
//
// @param request - ListConditionalAccessPoliciesForNetworkZoneRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListConditionalAccessPoliciesForNetworkZoneResponse
func (client *Client) ListConditionalAccessPoliciesForNetworkZoneWithOptions(request *ListConditionalAccessPoliciesForNetworkZoneRequest, runtime *dara.RuntimeOptions) (_result *ListConditionalAccessPoliciesForNetworkZoneResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NetworkZoneId) {
		query["NetworkZoneId"] = request.NetworkZoneId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListConditionalAccessPoliciesForNetworkZone"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListConditionalAccessPoliciesForNetworkZoneResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the list of conditional access policies associated with a network zone.
//
// Description:
//
// Retrieves the list of conditional access policies associated with a network zone.
//
// @param request - ListConditionalAccessPoliciesForNetworkZoneRequest
//
// @return ListConditionalAccessPoliciesForNetworkZoneResponse
func (client *Client) ListConditionalAccessPoliciesForNetworkZone(request *ListConditionalAccessPoliciesForNetworkZoneRequest) (_result *ListConditionalAccessPoliciesForNetworkZoneResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListConditionalAccessPoliciesForNetworkZoneResponse{}
	_body, _err := client.ListConditionalAccessPoliciesForNetworkZoneWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the conditional access policies associated with a user.
//
// @param request - ListConditionalAccessPoliciesForUserRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListConditionalAccessPoliciesForUserResponse
func (client *Client) ListConditionalAccessPoliciesForUserWithOptions(request *ListConditionalAccessPoliciesForUserRequest, runtime *dara.RuntimeOptions) (_result *ListConditionalAccessPoliciesForUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.UserId) {
		query["UserId"] = request.UserId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListConditionalAccessPoliciesForUser"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListConditionalAccessPoliciesForUserResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the conditional access policies associated with a user.
//
// @param request - ListConditionalAccessPoliciesForUserRequest
//
// @return ListConditionalAccessPoliciesForUserResponse
func (client *Client) ListConditionalAccessPoliciesForUser(request *ListConditionalAccessPoliciesForUserRequest) (_result *ListConditionalAccessPoliciesForUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListConditionalAccessPoliciesForUserResponse{}
	_body, _err := client.ListConditionalAccessPoliciesForUserWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists credential providers.
//
// @param request - ListCredentialProvidersRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListCredentialProvidersResponse
func (client *Client) ListCredentialProvidersWithOptions(request *ListCredentialProvidersRequest, runtime *dara.RuntimeOptions) (_result *ListCredentialProvidersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CredentialProviderIds) {
		query["CredentialProviderIds"] = request.CredentialProviderIds
	}

	if !dara.IsNil(request.CredentialProviderTypes) {
		query["CredentialProviderTypes"] = request.CredentialProviderTypes
	}

	if !dara.IsNil(request.Filter) {
		query["Filter"] = request.Filter
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.Statuses) {
		query["Statuses"] = request.Statuses
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListCredentialProviders"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListCredentialProvidersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists credential providers.
//
// @param request - ListCredentialProvidersRequest
//
// @return ListCredentialProvidersResponse
func (client *Client) ListCredentialProviders(request *ListCredentialProvidersRequest) (_result *ListCredentialProvidersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListCredentialProvidersResponse{}
	_body, _err := client.ListCredentialProvidersWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the information of one or more credentials by using paging.
//
// @param request - ListCredentialsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListCredentialsResponse
func (client *Client) ListCredentialsWithOptions(request *ListCredentialsRequest, runtime *dara.RuntimeOptions) (_result *ListCredentialsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CredentialExternalIds) {
		query["CredentialExternalIds"] = request.CredentialExternalIds
	}

	if !dara.IsNil(request.CredentialIds) {
		query["CredentialIds"] = request.CredentialIds
	}

	if !dara.IsNil(request.CredentialSharingScopes) {
		query["CredentialSharingScopes"] = request.CredentialSharingScopes
	}

	if !dara.IsNil(request.CredentialTypes) {
		query["CredentialTypes"] = request.CredentialTypes
	}

	if !dara.IsNil(request.Filter) {
		query["Filter"] = request.Filter
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.Statuses) {
		query["Statuses"] = request.Statuses
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListCredentials"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListCredentialsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the information of one or more credentials by using paging.
//
// @param request - ListCredentialsRequest
//
// @return ListCredentialsResponse
func (client *Client) ListCredentials(request *ListCredentialsRequest) (_result *ListCredentialsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListCredentialsResponse{}
	_body, _err := client.ListCredentialsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries custom privacy policies.
//
// @param request - ListCustomPrivacyPoliciesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListCustomPrivacyPoliciesResponse
func (client *Client) ListCustomPrivacyPoliciesWithOptions(request *ListCustomPrivacyPoliciesRequest, runtime *dara.RuntimeOptions) (_result *ListCustomPrivacyPoliciesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CustomPrivacyPolicyNameStartsWith) {
		query["CustomPrivacyPolicyNameStartsWith"] = request.CustomPrivacyPolicyNameStartsWith
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.PreviousToken) {
		query["PreviousToken"] = request.PreviousToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListCustomPrivacyPolicies"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListCustomPrivacyPoliciesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries custom privacy policies.
//
// @param request - ListCustomPrivacyPoliciesRequest
//
// @return ListCustomPrivacyPoliciesResponse
func (client *Client) ListCustomPrivacyPolicies(request *ListCustomPrivacyPoliciesRequest) (_result *ListCustomPrivacyPoliciesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListCustomPrivacyPoliciesResponse{}
	_body, _err := client.ListCustomPrivacyPoliciesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the resources associated with a brand.
//
// @param request - ListCustomPrivacyPoliciesForBrandRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListCustomPrivacyPoliciesForBrandResponse
func (client *Client) ListCustomPrivacyPoliciesForBrandWithOptions(request *ListCustomPrivacyPoliciesForBrandRequest, runtime *dara.RuntimeOptions) (_result *ListCustomPrivacyPoliciesForBrandResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BrandId) {
		query["BrandId"] = request.BrandId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.PreviousToken) {
		query["PreviousToken"] = request.PreviousToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListCustomPrivacyPoliciesForBrand"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListCustomPrivacyPoliciesForBrandResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the resources associated with a brand.
//
// @param request - ListCustomPrivacyPoliciesForBrandRequest
//
// @return ListCustomPrivacyPoliciesForBrandResponse
func (client *Client) ListCustomPrivacyPoliciesForBrand(request *ListCustomPrivacyPoliciesForBrandRequest) (_result *ListCustomPrivacyPoliciesForBrandResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListCustomPrivacyPoliciesForBrandResponse{}
	_body, _err := client.ListCustomPrivacyPoliciesForBrandWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists the proxy tokens for the domain name of an EIAM instance.
//
// @param request - ListDomainProxyTokensRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDomainProxyTokensResponse
func (client *Client) ListDomainProxyTokensWithOptions(request *ListDomainProxyTokensRequest, runtime *dara.RuntimeOptions) (_result *ListDomainProxyTokensResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DomainId) {
		query["DomainId"] = request.DomainId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDomainProxyTokens"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDomainProxyTokensResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists the proxy tokens for the domain name of an EIAM instance.
//
// @param request - ListDomainProxyTokensRequest
//
// @return ListDomainProxyTokensResponse
func (client *Client) ListDomainProxyTokens(request *ListDomainProxyTokensRequest) (_result *ListDomainProxyTokensResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListDomainProxyTokensResponse{}
	_body, _err := client.ListDomainProxyTokensWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the domain names of an EIAM instance, including the default domain name and custom domain names.
//
// @param request - ListDomainsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDomainsResponse
func (client *Client) ListDomainsWithOptions(request *ListDomainsRequest, runtime *dara.RuntimeOptions) (_result *ListDomainsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BrandId) {
		query["BrandId"] = request.BrandId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDomains"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDomainsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the domain names of an EIAM instance, including the default domain name and custom domain names.
//
// @param request - ListDomainsRequest
//
// @return ListDomainsResponse
func (client *Client) ListDomains(request *ListDomainsRequest) (_result *ListDomainsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListDomainsResponse{}
	_body, _err := client.ListDomainsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of EIAM 2.0 and EIAM 1.0 instances.
//
// @param request - ListEiamInstancesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListEiamInstancesResponse
func (client *Client) ListEiamInstancesWithOptions(request *ListEiamInstancesRequest, runtime *dara.RuntimeOptions) (_result *ListEiamInstancesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceIds) {
		query["InstanceIds"] = request.InstanceIds
	}

	if !dara.IsNil(request.InstanceRegionId) {
		query["InstanceRegionId"] = request.InstanceRegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListEiamInstances"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListEiamInstancesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of EIAM 2.0 and EIAM 1.0 instances.
//
// @param request - ListEiamInstancesRequest
//
// @return ListEiamInstancesResponse
func (client *Client) ListEiamInstances(request *ListEiamInstancesRequest) (_result *ListEiamInstancesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListEiamInstancesResponse{}
	_body, _err := client.ListEiamInstancesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists the regions available for EIAM 1.0 and EIAM 2.0.
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListEiamRegionsResponse
func (client *Client) ListEiamRegionsWithOptions(runtime *dara.RuntimeOptions) (_result *ListEiamRegionsResponse, _err error) {
	req := &openapiutil.OpenApiRequest{}
	params := &openapiutil.Params{
		Action:      dara.String("ListEiamRegions"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListEiamRegionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists the regions available for EIAM 1.0 and EIAM 2.0.
//
// @return ListEiamRegionsResponse
func (client *Client) ListEiamRegions() (_result *ListEiamRegionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListEiamRegionsResponse{}
	_body, _err := client.ListEiamRegionsWithOptions(runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the event list.
//
// @param request - ListEventTypesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListEventTypesResponse
func (client *Client) ListEventTypesWithOptions(request *ListEventTypesRequest, runtime *dara.RuntimeOptions) (_result *ListEventTypesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListEventTypes"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListEventTypesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the event list.
//
// @param request - ListEventTypesRequest
//
// @return ListEventTypesResponse
func (client *Client) ListEventTypes(request *ListEventTypesRequest) (_result *ListEventTypesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListEventTypesResponse{}
	_body, _err := client.ListEventTypesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries federated trust sources.
//
// @param request - ListFederatedCredentialProvidersRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListFederatedCredentialProvidersResponse
func (client *Client) ListFederatedCredentialProvidersWithOptions(request *ListFederatedCredentialProvidersRequest, runtime *dara.RuntimeOptions) (_result *ListFederatedCredentialProvidersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FederatedCredentialProviderName) {
		query["FederatedCredentialProviderName"] = request.FederatedCredentialProviderName
	}

	if !dara.IsNil(request.FederatedCredentialProviderType) {
		query["FederatedCredentialProviderType"] = request.FederatedCredentialProviderType
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.PreviousToken) {
		query["PreviousToken"] = request.PreviousToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListFederatedCredentialProviders"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListFederatedCredentialProvidersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries federated trust sources.
//
// @param request - ListFederatedCredentialProvidersRequest
//
// @return ListFederatedCredentialProvidersResponse
func (client *Client) ListFederatedCredentialProviders(request *ListFederatedCredentialProvidersRequest) (_result *ListFederatedCredentialProvidersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListFederatedCredentialProvidersResponse{}
	_body, _err := client.ListFederatedCredentialProvidersWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// List EIAM account groups.
//
// @param request - ListGroupsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListGroupsResponse
func (client *Client) ListGroupsWithOptions(request *ListGroupsRequest, runtime *dara.RuntimeOptions) (_result *ListGroupsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GroupExternalId) {
		query["GroupExternalId"] = request.GroupExternalId
	}

	if !dara.IsNil(request.GroupIds) {
		query["GroupIds"] = request.GroupIds
	}

	if !dara.IsNil(request.GroupName) {
		query["GroupName"] = request.GroupName
	}

	if !dara.IsNil(request.GroupNameStartsWith) {
		query["GroupNameStartsWith"] = request.GroupNameStartsWith
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListGroups"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListGroupsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// List EIAM account groups.
//
// @param request - ListGroupsRequest
//
// @return ListGroupsResponse
func (client *Client) ListGroups(request *ListGroupsRequest) (_result *ListGroupsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListGroupsResponse{}
	_body, _err := client.ListGroupsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a paging query on the list of groups that are authorized to access an application. The response includes group IDs. To obtain detailed group information, call the GetGroup operation.
//
// @param request - ListGroupsForApplicationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListGroupsForApplicationResponse
func (client *Client) ListGroupsForApplicationWithOptions(request *ListGroupsForApplicationRequest, runtime *dara.RuntimeOptions) (_result *ListGroupsForApplicationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.ApplicationRoleId) {
		query["ApplicationRoleId"] = request.ApplicationRoleId
	}

	if !dara.IsNil(request.GroupIds) {
		query["GroupIds"] = request.GroupIds
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListGroupsForApplication"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListGroupsForApplicationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paging query on the list of groups that are authorized to access an application. The response includes group IDs. To obtain detailed group information, call the GetGroup operation.
//
// @param request - ListGroupsForApplicationRequest
//
// @return ListGroupsForApplicationResponse
func (client *Client) ListGroupsForApplication(request *ListGroupsForApplicationRequest) (_result *ListGroupsForApplicationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListGroupsForApplicationResponse{}
	_body, _err := client.ListGroupsForApplicationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists the groups associated with an authorization rule.
//
// @param request - ListGroupsForAuthorizationRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListGroupsForAuthorizationRuleResponse
func (client *Client) ListGroupsForAuthorizationRuleWithOptions(request *ListGroupsForAuthorizationRuleRequest, runtime *dara.RuntimeOptions) (_result *ListGroupsForAuthorizationRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AuthorizationRuleId) {
		query["AuthorizationRuleId"] = request.AuthorizationRuleId
	}

	if !dara.IsNil(request.Filter) {
		query["Filter"] = request.Filter
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListGroupsForAuthorizationRule"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListGroupsForAuthorizationRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists the groups associated with an authorization rule.
//
// @param request - ListGroupsForAuthorizationRuleRequest
//
// @return ListGroupsForAuthorizationRuleResponse
func (client *Client) ListGroupsForAuthorizationRule(request *ListGroupsForAuthorizationRuleRequest) (_result *ListGroupsForAuthorizationRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListGroupsForAuthorizationRuleResponse{}
	_body, _err := client.ListGroupsForAuthorizationRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the scopes authorized to groups for the current resource server by using a cursor.
//
// @param request - ListGroupsForResourceServerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListGroupsForResourceServerResponse
func (client *Client) ListGroupsForResourceServerWithOptions(request *ListGroupsForResourceServerRequest, runtime *dara.RuntimeOptions) (_result *ListGroupsForResourceServerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.Filter) {
		query["Filter"] = request.Filter
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.ResourceServerScopeId) {
		query["ResourceServerScopeId"] = request.ResourceServerScopeId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListGroupsForResourceServer"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListGroupsForResourceServerResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the scopes authorized to groups for the current resource server by using a cursor.
//
// @param request - ListGroupsForResourceServerRequest
//
// @return ListGroupsForResourceServerResponse
func (client *Client) ListGroupsForResourceServer(request *ListGroupsForResourceServerRequest) (_result *ListGroupsForResourceServerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListGroupsForResourceServerResponse{}
	_body, _err := client.ListGroupsForResourceServerWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the groups to which a specified EIAM account belongs.
//
// @param request - ListGroupsForUserRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListGroupsForUserResponse
func (client *Client) ListGroupsForUserWithOptions(request *ListGroupsForUserRequest, runtime *dara.RuntimeOptions) (_result *ListGroupsForUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.UserId) {
		query["UserId"] = request.UserId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListGroupsForUser"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListGroupsForUserResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the groups to which a specified EIAM account belongs.
//
// @param request - ListGroupsForUserRequest
//
// @return ListGroupsForUserResponse
func (client *Client) ListGroupsForUser(request *ListGroupsForUserRequest) (_result *ListGroupsForUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListGroupsForUserResponse{}
	_body, _err := client.ListGroupsForUserWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a list of identity providers.
//
// @param request - ListIdentityProvidersRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListIdentityProvidersResponse
func (client *Client) ListIdentityProvidersWithOptions(request *ListIdentityProvidersRequest, runtime *dara.RuntimeOptions) (_result *ListIdentityProvidersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Direction) {
		query["Direction"] = request.Direction
	}

	if !dara.IsNil(request.IdentityProviderType) {
		query["IdentityProviderType"] = request.IdentityProviderType
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListIdentityProviders"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListIdentityProvidersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of identity providers.
//
// @param request - ListIdentityProvidersRequest
//
// @return ListIdentityProvidersResponse
func (client *Client) ListIdentityProviders(request *ListIdentityProvidersRequest) (_result *ListIdentityProvidersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListIdentityProvidersResponse{}
	_body, _err := client.ListIdentityProvidersWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the identity provider (IdP) information for a network access endpoint.
//
// @param request - ListIdentityProvidersForNetworkAccessEndpointRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListIdentityProvidersForNetworkAccessEndpointResponse
func (client *Client) ListIdentityProvidersForNetworkAccessEndpointWithOptions(request *ListIdentityProvidersForNetworkAccessEndpointRequest, runtime *dara.RuntimeOptions) (_result *ListIdentityProvidersForNetworkAccessEndpointResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NetworkAccessEndpointId) {
		query["NetworkAccessEndpointId"] = request.NetworkAccessEndpointId
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListIdentityProvidersForNetworkAccessEndpoint"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListIdentityProvidersForNetworkAccessEndpointResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the identity provider (IdP) information for a network access endpoint.
//
// @param request - ListIdentityProvidersForNetworkAccessEndpointRequest
//
// @return ListIdentityProvidersForNetworkAccessEndpointResponse
func (client *Client) ListIdentityProvidersForNetworkAccessEndpoint(request *ListIdentityProvidersForNetworkAccessEndpointRequest) (_result *ListIdentityProvidersForNetworkAccessEndpointResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListIdentityProvidersForNetworkAccessEndpointResponse{}
	_body, _err := client.ListIdentityProvidersForNetworkAccessEndpointWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries information about one or more EIAM instances.
//
// @param request - ListInstancesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListInstancesResponse
func (client *Client) ListInstancesWithOptions(request *ListInstancesRequest, runtime *dara.RuntimeOptions) (_result *ListInstancesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CrossRegionReplication) {
		query["CrossRegionReplication"] = request.CrossRegionReplication
	}

	if !dara.IsNil(request.Edition) {
		query["Edition"] = request.Edition
	}

	if !dara.IsNil(request.InstanceIds) {
		query["InstanceIds"] = request.InstanceIds
	}

	if !dara.IsNil(request.ManagedServiceCode) {
		query["ManagedServiceCode"] = request.ManagedServiceCode
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ServiceManaged) {
		query["ServiceManaged"] = request.ServiceManaged
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListInstances"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListInstancesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries information about one or more EIAM instances.
//
// @param request - ListInstancesRequest
//
// @return ListInstancesResponse
func (client *Client) ListInstances(request *ListInstancesRequest) (_result *ListInstancesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListInstancesResponse{}
	_body, _err := client.ListInstancesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries resource synchronization tasks.
//
// Description:
//
// You can use one of the following two methods to view the returned data:
//
// - Method 1: When querying the first page during paging in a paged query, you only need to apply the Settings for MaxResults to limit the number of returned entries. The NextToken value in the response is used as the token to query the next page. When querying subsequent pages, set the NextToken parameter to the NextToken value obtained from the previous response, and apply the Settings for MaxResults to limit the number of returned entries. If there are no more pages, NextToken is not returned. The maximum value of MaxResults is 100.
//
// - Method 2: Use the PageSize Settings to specify the number of entries returned per page during paging, and use the PageNumber Settings to specify the page number.
//
// You can use only one of the two methods. Method 1 is recommended when a large number of entries are returned. If the Settings for MaxResults or NextToken are applied, the PageSize and PageNumber request parameters become invalid.
//
// @param request - ListInventorySynchronizationJobsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListInventorySynchronizationJobsResponse
func (client *Client) ListInventorySynchronizationJobsWithOptions(request *ListInventorySynchronizationJobsRequest, runtime *dara.RuntimeOptions) (_result *ListInventorySynchronizationJobsResponse, _err error) {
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

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.InventorySourceIds) {
		query["InventorySourceIds"] = request.InventorySourceIds
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListInventorySynchronizationJobs"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListInventorySynchronizationJobsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries resource synchronization tasks.
//
// Description:
//
// You can use one of the following two methods to view the returned data:
//
// - Method 1: When querying the first page during paging in a paged query, you only need to apply the Settings for MaxResults to limit the number of returned entries. The NextToken value in the response is used as the token to query the next page. When querying subsequent pages, set the NextToken parameter to the NextToken value obtained from the previous response, and apply the Settings for MaxResults to limit the number of returned entries. If there are no more pages, NextToken is not returned. The maximum value of MaxResults is 100.
//
// - Method 2: Use the PageSize Settings to specify the number of entries returned per page during paging, and use the PageNumber Settings to specify the page number.
//
// You can use only one of the two methods. Method 1 is recommended when a large number of entries are returned. If the Settings for MaxResults or NextToken are applied, the PageSize and PageNumber request parameters become invalid.
//
// @param request - ListInventorySynchronizationJobsRequest
//
// @return ListInventorySynchronizationJobsResponse
func (client *Client) ListInventorySynchronizationJobs(request *ListInventorySynchronizationJobsRequest) (_result *ListInventorySynchronizationJobsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListInventorySynchronizationJobsResponse{}
	_body, _err := client.ListInventorySynchronizationJobsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of regions where IDaaS EIAM supports creating network endpoints.
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListNetworkAccessEndpointAvailableRegionsResponse
func (client *Client) ListNetworkAccessEndpointAvailableRegionsWithOptions(runtime *dara.RuntimeOptions) (_result *ListNetworkAccessEndpointAvailableRegionsResponse, _err error) {
	req := &openapiutil.OpenApiRequest{}
	params := &openapiutil.Params{
		Action:      dara.String("ListNetworkAccessEndpointAvailableRegions"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListNetworkAccessEndpointAvailableRegionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of regions where IDaaS EIAM supports creating network endpoints.
//
// @return ListNetworkAccessEndpointAvailableRegionsResponse
func (client *Client) ListNetworkAccessEndpointAvailableRegions() (_result *ListNetworkAccessEndpointAvailableRegionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListNetworkAccessEndpointAvailableRegionsResponse{}
	_body, _err := client.ListNetworkAccessEndpointAvailableRegionsWithOptions(runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of zones that support the creation of network endpoints in a specified region for IDaaS EIAM.
//
// @param request - ListNetworkAccessEndpointAvailableZonesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListNetworkAccessEndpointAvailableZonesResponse
func (client *Client) ListNetworkAccessEndpointAvailableZonesWithOptions(request *ListNetworkAccessEndpointAvailableZonesRequest, runtime *dara.RuntimeOptions) (_result *ListNetworkAccessEndpointAvailableZonesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.NaeRegionId) {
		query["NaeRegionId"] = request.NaeRegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListNetworkAccessEndpointAvailableZones"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListNetworkAccessEndpointAvailableZonesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of zones that support the creation of network endpoints in a specified region for IDaaS EIAM.
//
// @param request - ListNetworkAccessEndpointAvailableZonesRequest
//
// @return ListNetworkAccessEndpointAvailableZonesResponse
func (client *Client) ListNetworkAccessEndpointAvailableZones(request *ListNetworkAccessEndpointAvailableZonesRequest) (_result *ListNetworkAccessEndpointAvailableZonesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListNetworkAccessEndpointAvailableZonesResponse{}
	_body, _err := client.ListNetworkAccessEndpointAvailableZonesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the network access endpoints of an IDaaS EIAM instance.
//
// @param request - ListNetworkAccessEndpointsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListNetworkAccessEndpointsResponse
func (client *Client) ListNetworkAccessEndpointsWithOptions(request *ListNetworkAccessEndpointsRequest, runtime *dara.RuntimeOptions) (_result *ListNetworkAccessEndpointsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NetworkAccessEndpointStatus) {
		query["NetworkAccessEndpointStatus"] = request.NetworkAccessEndpointStatus
	}

	if !dara.IsNil(request.NetworkAccessEndpointType) {
		query["NetworkAccessEndpointType"] = request.NetworkAccessEndpointType
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.VpcId) {
		query["VpcId"] = request.VpcId
	}

	if !dara.IsNil(request.VpcRegionId) {
		query["VpcRegionId"] = request.VpcRegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListNetworkAccessEndpoints"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListNetworkAccessEndpointsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the network access endpoints of an IDaaS EIAM instance.
//
// @param request - ListNetworkAccessEndpointsRequest
//
// @return ListNetworkAccessEndpointsResponse
func (client *Client) ListNetworkAccessEndpoints(request *ListNetworkAccessEndpointsRequest) (_result *ListNetworkAccessEndpointsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListNetworkAccessEndpointsResponse{}
	_body, _err := client.ListNetworkAccessEndpointsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of access paths under a specified network access endpoint.
//
// @param request - ListNetworkAccessPathsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListNetworkAccessPathsResponse
func (client *Client) ListNetworkAccessPathsWithOptions(request *ListNetworkAccessPathsRequest, runtime *dara.RuntimeOptions) (_result *ListNetworkAccessPathsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NetworkAccessEndpointId) {
		query["NetworkAccessEndpointId"] = request.NetworkAccessEndpointId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListNetworkAccessPaths"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListNetworkAccessPathsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of access paths under a specified network access endpoint.
//
// @param request - ListNetworkAccessPathsRequest
//
// @return ListNetworkAccessPathsResponse
func (client *Client) ListNetworkAccessPaths(request *ListNetworkAccessPathsRequest) (_result *ListNetworkAccessPathsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListNetworkAccessPathsResponse{}
	_body, _err := client.ListNetworkAccessPathsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries network zone objects.
//
// @param request - ListNetworkZonesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListNetworkZonesResponse
func (client *Client) ListNetworkZonesWithOptions(request *ListNetworkZonesRequest, runtime *dara.RuntimeOptions) (_result *ListNetworkZonesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NetworkZoneIds) {
		query["NetworkZoneIds"] = request.NetworkZoneIds
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.PreviousToken) {
		query["PreviousToken"] = request.PreviousToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListNetworkZones"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListNetworkZonesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries network zone objects.
//
// @param request - ListNetworkZonesRequest
//
// @return ListNetworkZonesResponse
func (client *Client) ListNetworkZones(request *ListNetworkZonesRequest) (_result *ListNetworkZonesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListNetworkZonesResponse{}
	_body, _err := client.ListNetworkZonesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists all ancestor organizations of a specified EIAM organization. The returned organization list is sorted in hierarchical order from the top level to the bottom level.
//
// @param request - ListOrganizationalUnitParentsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListOrganizationalUnitParentsResponse
func (client *Client) ListOrganizationalUnitParentsWithOptions(request *ListOrganizationalUnitParentsRequest, runtime *dara.RuntimeOptions) (_result *ListOrganizationalUnitParentsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.OrganizationalUnitId) {
		query["OrganizationalUnitId"] = request.OrganizationalUnitId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListOrganizationalUnitParents"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListOrganizationalUnitParentsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists all ancestor organizations of a specified EIAM organization. The returned organization list is sorted in hierarchical order from the top level to the bottom level.
//
// @param request - ListOrganizationalUnitParentsRequest
//
// @return ListOrganizationalUnitParentsResponse
func (client *Client) ListOrganizationalUnitParents(request *ListOrganizationalUnitParentsRequest) (_result *ListOrganizationalUnitParentsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListOrganizationalUnitParentsResponse{}
	_body, _err := client.ListOrganizationalUnitParentsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries EIAM organizational units by using paging.
//
// @param request - ListOrganizationalUnitsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListOrganizationalUnitsResponse
func (client *Client) ListOrganizationalUnitsWithOptions(request *ListOrganizationalUnitsRequest, runtime *dara.RuntimeOptions) (_result *ListOrganizationalUnitsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.OrganizationalUnitIds) {
		query["OrganizationalUnitIds"] = request.OrganizationalUnitIds
	}

	if !dara.IsNil(request.OrganizationalUnitName) {
		query["OrganizationalUnitName"] = request.OrganizationalUnitName
	}

	if !dara.IsNil(request.OrganizationalUnitNameStartsWith) {
		query["OrganizationalUnitNameStartsWith"] = request.OrganizationalUnitNameStartsWith
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ParentId) {
		query["ParentId"] = request.ParentId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListOrganizationalUnits"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListOrganizationalUnitsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries EIAM organizational units by using paging.
//
// @param request - ListOrganizationalUnitsRequest
//
// @return ListOrganizationalUnitsResponse
func (client *Client) ListOrganizationalUnits(request *ListOrganizationalUnitsRequest) (_result *ListOrganizationalUnitsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListOrganizationalUnitsResponse{}
	_body, _err := client.ListOrganizationalUnitsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Calls the ListOrganizationalUnitsForApplication operation to query the list of organizational units that an application is authorized to access by using paging. The response includes organizational unit IDs. To obtain detailed information about an organizational unit, call the GetOrganizationalUnit operation.
//
// @param request - ListOrganizationalUnitsForApplicationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListOrganizationalUnitsForApplicationResponse
func (client *Client) ListOrganizationalUnitsForApplicationWithOptions(request *ListOrganizationalUnitsForApplicationRequest, runtime *dara.RuntimeOptions) (_result *ListOrganizationalUnitsForApplicationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.ApplicationRoleId) {
		query["ApplicationRoleId"] = request.ApplicationRoleId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.OrganizationalUnitIds) {
		query["OrganizationalUnitIds"] = request.OrganizationalUnitIds
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListOrganizationalUnitsForApplication"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListOrganizationalUnitsForApplicationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Calls the ListOrganizationalUnitsForApplication operation to query the list of organizational units that an application is authorized to access by using paging. The response includes organizational unit IDs. To obtain detailed information about an organizational unit, call the GetOrganizationalUnit operation.
//
// @param request - ListOrganizationalUnitsForApplicationRequest
//
// @return ListOrganizationalUnitsForApplicationResponse
func (client *Client) ListOrganizationalUnitsForApplication(request *ListOrganizationalUnitsForApplicationRequest) (_result *ListOrganizationalUnitsForApplicationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListOrganizationalUnitsForApplicationResponse{}
	_body, _err := client.ListOrganizationalUnitsForApplicationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of scopes authorized by the current resource server to organizations by using a cursor.
//
// @param request - ListOrganizationalUnitsForResourceServerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListOrganizationalUnitsForResourceServerResponse
func (client *Client) ListOrganizationalUnitsForResourceServerWithOptions(request *ListOrganizationalUnitsForResourceServerRequest, runtime *dara.RuntimeOptions) (_result *ListOrganizationalUnitsForResourceServerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.Filter) {
		query["Filter"] = request.Filter
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.ResourceServerScopeId) {
		query["ResourceServerScopeId"] = request.ResourceServerScopeId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListOrganizationalUnitsForResourceServer"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListOrganizationalUnitsForResourceServerResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of scopes authorized by the current resource server to organizations by using a cursor.
//
// @param request - ListOrganizationalUnitsForResourceServerRequest
//
// @return ListOrganizationalUnitsForResourceServerResponse
func (client *Client) ListOrganizationalUnitsForResourceServer(request *ListOrganizationalUnitsForResourceServerRequest) (_result *ListOrganizationalUnitsForResourceServerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListOrganizationalUnitsForResourceServerResponse{}
	_body, _err := client.ListOrganizationalUnitsForResourceServerWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a list of supported Alibaba Cloud regions.
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListRegionsResponse
func (client *Client) ListRegionsWithOptions(runtime *dara.RuntimeOptions) (_result *ListRegionsResponse, _err error) {
	req := &openapiutil.OpenApiRequest{}
	params := &openapiutil.Params{
		Action:      dara.String("ListRegions"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListRegionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of supported Alibaba Cloud regions.
//
// @return ListRegionsResponse
func (client *Client) ListRegions() (_result *ListRegionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListRegionsResponse{}
	_body, _err := client.ListRegionsWithOptions(runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the scope permissions of a specified resource server by using a cursor.
//
// @param request - ListResourceServerScopesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListResourceServerScopesResponse
func (client *Client) ListResourceServerScopesWithOptions(request *ListResourceServerScopesRequest, runtime *dara.RuntimeOptions) (_result *ListResourceServerScopesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.AuthorizationType) {
		query["AuthorizationType"] = request.AuthorizationType
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.PreviousToken) {
		query["PreviousToken"] = request.PreviousToken
	}

	if !dara.IsNil(request.ResourceServerScopeIds) {
		query["ResourceServerScopeIds"] = request.ResourceServerScopeIds
	}

	if !dara.IsNil(request.ResourceServerScopeName) {
		query["ResourceServerScopeName"] = request.ResourceServerScopeName
	}

	if !dara.IsNil(request.ResourceServerScopeType) {
		query["ResourceServerScopeType"] = request.ResourceServerScopeType
	}

	if !dara.IsNil(request.ResourceServerScopeValue) {
		query["ResourceServerScopeValue"] = request.ResourceServerScopeValue
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListResourceServerScopes"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListResourceServerScopesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the scope permissions of a specified resource server by using a cursor.
//
// @param request - ListResourceServerScopesRequest
//
// @return ListResourceServerScopesResponse
func (client *Client) ListResourceServerScopes(request *ListResourceServerScopesRequest) (_result *ListResourceServerScopesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListResourceServerScopesResponse{}
	_body, _err := client.ListResourceServerScopesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of ResourceServer and Scope permissions granted to the current account by using a cursor.
//
// @param request - ListResourceServersForUserRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListResourceServersForUserResponse
func (client *Client) ListResourceServersForUserWithOptions(request *ListResourceServersForUserRequest, runtime *dara.RuntimeOptions) (_result *ListResourceServersForUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Filter) {
		query["Filter"] = request.Filter
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.UserId) {
		query["UserId"] = request.UserId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListResourceServersForUser"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListResourceServersForUserResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of ResourceServer and Scope permissions granted to the current account by using a cursor.
//
// @param request - ListResourceServersForUserRequest
//
// @return ListResourceServersForUserResponse
func (client *Client) ListResourceServersForUser(request *ListResourceServersForUserRequest) (_result *ListResourceServersForUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListResourceServersForUserResponse{}
	_body, _err := client.ListResourceServersForUserWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists the details of synchronization tasks.
//
// Description:
//
// You can use one of the following methods to view the returned data:
//
// - Method 1: When using paging in a paged query for the first page, you only need to configure the Settings for MaxResults to limit the number of returned entries. The NextToken in the response is used as the token for querying the next page. When querying subsequent pages, set the NextToken parameter to the NextToken value obtained from the previous response as the query token, and configure the Settings for MaxResults to limit the number of returned entries. If there is no next page, NextToken is not returned. The maximum value of MaxResults is 100.
//
// - Method 2: Specify the Settings for PageSize to determine the number of entries returned per page during paging, and specify the Settings for PageNumber to determine the page number.
//
// You can use only one of the two methods. When a large number of entries are returned, Method 1 is recommended. If the Settings for MaxResults or NextToken are configured, the PageSize and PageNumber request parameters become invalid.
//
// @param request - ListSynchronizationJobsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListSynchronizationJobsResponse
func (client *Client) ListSynchronizationJobsWithOptions(request *ListSynchronizationJobsRequest, runtime *dara.RuntimeOptions) (_result *ListSynchronizationJobsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Direction) {
		query["Direction"] = request.Direction
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.Filters) {
		query["Filters"] = request.Filters
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	if !dara.IsNil(request.TargetIds) {
		query["TargetIds"] = request.TargetIds
	}

	if !dara.IsNil(request.TargetType) {
		query["TargetType"] = request.TargetType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListSynchronizationJobs"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListSynchronizationJobsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists the details of synchronization tasks.
//
// Description:
//
// You can use one of the following methods to view the returned data:
//
// - Method 1: When using paging in a paged query for the first page, you only need to configure the Settings for MaxResults to limit the number of returned entries. The NextToken in the response is used as the token for querying the next page. When querying subsequent pages, set the NextToken parameter to the NextToken value obtained from the previous response as the query token, and configure the Settings for MaxResults to limit the number of returned entries. If there is no next page, NextToken is not returned. The maximum value of MaxResults is 100.
//
// - Method 2: Specify the Settings for PageSize to determine the number of entries returned per page during paging, and specify the Settings for PageNumber to determine the page number.
//
// You can use only one of the two methods. When a large number of entries are returned, Method 1 is recommended. If the Settings for MaxResults or NextToken are configured, the PageSize and PageNumber request parameters become invalid.
//
// @param request - ListSynchronizationJobsRequest
//
// @return ListSynchronizationJobsResponse
func (client *Client) ListSynchronizationJobs(request *ListSynchronizationJobsRequest) (_result *ListSynchronizationJobsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListSynchronizationJobsResponse{}
	_body, _err := client.ListSynchronizationJobsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the trusted origins in a specified EIAM instance.
//
// Description:
//
// Queries the trusted origins in a specified EIAM instance.
//
// @param request - ListTrustedOriginsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListTrustedOriginsResponse
func (client *Client) ListTrustedOriginsWithOptions(request *ListTrustedOriginsRequest, runtime *dara.RuntimeOptions) (_result *ListTrustedOriginsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.Origin) {
		query["Origin"] = request.Origin
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	if !dara.IsNil(request.TrustOriginName) {
		query["TrustOriginName"] = request.TrustOriginName
	}

	if !dara.IsNil(request.TrustedOriginScene) {
		query["TrustedOriginScene"] = request.TrustedOriginScene
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListTrustedOrigins"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListTrustedOriginsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the trusted origins in a specified EIAM instance.
//
// Description:
//
// Queries the trusted origins in a specified EIAM instance.
//
// @param request - ListTrustedOriginsRequest
//
// @return ListTrustedOriginsResponse
func (client *Client) ListTrustedOrigins(request *ListTrustedOriginsRequest) (_result *ListTrustedOriginsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListTrustedOriginsResponse{}
	_body, _err := client.ListTrustedOriginsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the bindings of third-party logon accounts.
//
// Description:
//
// This operation queries only the direct permissions of an organization, namely the applications directly assigned to the organization. When you call this operation, you can filter applications by using the **ApplicationIds*	- parameter.
//
// @param request - ListUserAuthnSourceMappingsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListUserAuthnSourceMappingsResponse
func (client *Client) ListUserAuthnSourceMappingsWithOptions(request *ListUserAuthnSourceMappingsRequest, runtime *dara.RuntimeOptions) (_result *ListUserAuthnSourceMappingsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.IdentityProviderId) {
		query["IdentityProviderId"] = request.IdentityProviderId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.PreviousToken) {
		query["PreviousToken"] = request.PreviousToken
	}

	if !dara.IsNil(request.UserExternalId) {
		query["UserExternalId"] = request.UserExternalId
	}

	if !dara.IsNil(request.UserId) {
		query["UserId"] = request.UserId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListUserAuthnSourceMappings"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListUserAuthnSourceMappingsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the bindings of third-party logon accounts.
//
// Description:
//
// This operation queries only the direct permissions of an organization, namely the applications directly assigned to the organization. When you call this operation, you can filter applications by using the **ApplicationIds*	- parameter.
//
// @param request - ListUserAuthnSourceMappingsRequest
//
// @return ListUserAuthnSourceMappingsResponse
func (client *Client) ListUserAuthnSourceMappings(request *ListUserAuthnSourceMappingsRequest) (_result *ListUserAuthnSourceMappingsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListUserAuthnSourceMappingsResponse{}
	_body, _err := client.ListUserAuthnSourceMappingsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries EIAM account information by using paging.
//
// Description:
//
// This operation queries only the direct permissions of the organization, which are the applications directly assigned to the organization. When you call this operation, you can use the **ApplicationIds*	- parameter to filter applications.
//
// @param request - ListUsersRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListUsersResponse
func (client *Client) ListUsersWithOptions(request *ListUsersRequest, runtime *dara.RuntimeOptions) (_result *ListUsersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DisplayNameStartsWith) {
		query["DisplayNameStartsWith"] = request.DisplayNameStartsWith
	}

	if !dara.IsNil(request.Email) {
		query["Email"] = request.Email
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.OrganizationalUnitId) {
		query["OrganizationalUnitId"] = request.OrganizationalUnitId
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.PhoneNumber) {
		query["PhoneNumber"] = request.PhoneNumber
	}

	if !dara.IsNil(request.PhoneRegion) {
		query["PhoneRegion"] = request.PhoneRegion
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	if !dara.IsNil(request.UserExternalId) {
		query["UserExternalId"] = request.UserExternalId
	}

	if !dara.IsNil(request.UserIds) {
		query["UserIds"] = request.UserIds
	}

	if !dara.IsNil(request.UserSourceId) {
		query["UserSourceId"] = request.UserSourceId
	}

	if !dara.IsNil(request.UserSourceType) {
		query["UserSourceType"] = request.UserSourceType
	}

	if !dara.IsNil(request.UsernameStartsWith) {
		query["UsernameStartsWith"] = request.UsernameStartsWith
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListUsers"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListUsersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries EIAM account information by using paging.
//
// Description:
//
// This operation queries only the direct permissions of the organization, which are the applications directly assigned to the organization. When you call this operation, you can use the **ApplicationIds*	- parameter to filter applications.
//
// @param request - ListUsersRequest
//
// @return ListUsersResponse
func (client *Client) ListUsers(request *ListUsersRequest) (_result *ListUsersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListUsersResponse{}
	_body, _err := client.ListUsersWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Invokes the ListUsersForApplication operation to perform a paging query on the list of accounts authorized to access an application. The response includes account IDs. To obtain detailed account information, invoke the GetUser operation.
//
// @param request - ListUsersForApplicationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListUsersForApplicationResponse
func (client *Client) ListUsersForApplicationWithOptions(request *ListUsersForApplicationRequest, runtime *dara.RuntimeOptions) (_result *ListUsersForApplicationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.ApplicationRoleId) {
		query["ApplicationRoleId"] = request.ApplicationRoleId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.UserIds) {
		query["UserIds"] = request.UserIds
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListUsersForApplication"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListUsersForApplicationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Invokes the ListUsersForApplication operation to perform a paging query on the list of accounts authorized to access an application. The response includes account IDs. To obtain detailed account information, invoke the GetUser operation.
//
// @param request - ListUsersForApplicationRequest
//
// @return ListUsersForApplicationResponse
func (client *Client) ListUsersForApplication(request *ListUsersForApplicationRequest) (_result *ListUsersForApplicationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListUsersForApplicationResponse{}
	_body, _err := client.ListUsersForApplicationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists the accounts associated with an authorization rule.
//
// @param request - ListUsersForAuthorizationRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListUsersForAuthorizationRuleResponse
func (client *Client) ListUsersForAuthorizationRuleWithOptions(request *ListUsersForAuthorizationRuleRequest, runtime *dara.RuntimeOptions) (_result *ListUsersForAuthorizationRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AuthorizationRuleId) {
		query["AuthorizationRuleId"] = request.AuthorizationRuleId
	}

	if !dara.IsNil(request.Filter) {
		query["Filter"] = request.Filter
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListUsersForAuthorizationRule"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListUsersForAuthorizationRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists the accounts associated with an authorization rule.
//
// @param request - ListUsersForAuthorizationRuleRequest
//
// @return ListUsersForAuthorizationRuleResponse
func (client *Client) ListUsersForAuthorizationRule(request *ListUsersForAuthorizationRuleRequest) (_result *ListUsersForAuthorizationRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListUsersForAuthorizationRuleResponse{}
	_body, _err := client.ListUsersForAuthorizationRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the accounts in a specified EIAM account group.
//
// @param request - ListUsersForGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListUsersForGroupResponse
func (client *Client) ListUsersForGroupWithOptions(request *ListUsersForGroupRequest, runtime *dara.RuntimeOptions) (_result *ListUsersForGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GroupId) {
		query["GroupId"] = request.GroupId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.UserIds) {
		query["UserIds"] = request.UserIds
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListUsersForGroup"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListUsersForGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the accounts in a specified EIAM account group.
//
// @param request - ListUsersForGroupRequest
//
// @return ListUsersForGroupResponse
func (client *Client) ListUsersForGroup(request *ListUsersForGroupRequest) (_result *ListUsersForGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListUsersForGroupResponse{}
	_body, _err := client.ListUsersForGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the scopes authorized by the current resource server to accounts by using a cursor.
//
// @param request - ListUsersForResourceServerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListUsersForResourceServerResponse
func (client *Client) ListUsersForResourceServerWithOptions(request *ListUsersForResourceServerRequest, runtime *dara.RuntimeOptions) (_result *ListUsersForResourceServerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.Filter) {
		query["Filter"] = request.Filter
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.ResourceServerScopeId) {
		query["ResourceServerScopeId"] = request.ResourceServerScopeId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListUsersForResourceServer"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListUsersForResourceServerResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the scopes authorized by the current resource server to accounts by using a cursor.
//
// @param request - ListUsersForResourceServerRequest
//
// @return ListUsersForResourceServerResponse
func (client *Client) ListUsersForResourceServer(request *ListUsersForResourceServerRequest) (_result *ListUsersForResourceServerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListUsersForResourceServerResponse{}
	_body, _err := client.ListUsersForResourceServerWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the client secret of an EIAM application. The returned secret is not masked. To retrieve masked secrets, call the ListApplicationClientSecrets operation.
//
// @param request - ObtainApplicationClientSecretRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ObtainApplicationClientSecretResponse
func (client *Client) ObtainApplicationClientSecretWithOptions(request *ObtainApplicationClientSecretRequest, runtime *dara.RuntimeOptions) (_result *ObtainApplicationClientSecretResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.SecretId) {
		query["SecretId"] = request.SecretId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ObtainApplicationClientSecret"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ObtainApplicationClientSecretResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the client secret of an EIAM application. The returned secret is not masked. To retrieve masked secrets, call the ListApplicationClientSecrets operation.
//
// @param request - ObtainApplicationClientSecretRequest
//
// @return ObtainApplicationClientSecretResponse
func (client *Client) ObtainApplicationClientSecret(request *ObtainApplicationClientSecretRequest) (_result *ObtainApplicationClientSecretResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ObtainApplicationClientSecretResponse{}
	_body, _err := client.ObtainApplicationClientSecretWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the specified application token.
//
// Description:
//
// When an application is changed from the enabled state to the disabled state, all features of the application, such as SSO and account synchronization, become unavailable. Make sure that you are aware of the potential risks of this operation.
//
// @param request - ObtainApplicationTokenRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ObtainApplicationTokenResponse
func (client *Client) ObtainApplicationTokenWithOptions(request *ObtainApplicationTokenRequest, runtime *dara.RuntimeOptions) (_result *ObtainApplicationTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.ApplicationTokenId) {
		query["ApplicationTokenId"] = request.ApplicationTokenId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ObtainApplicationToken"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ObtainApplicationTokenResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the specified application token.
//
// Description:
//
// When an application is changed from the enabled state to the disabled state, all features of the application, such as SSO and account synchronization, become unavailable. Make sure that you are aware of the potential risks of this operation.
//
// @param request - ObtainApplicationTokenRequest
//
// @return ObtainApplicationTokenResponse
func (client *Client) ObtainApplicationToken(request *ObtainApplicationTokenRequest) (_result *ObtainApplicationTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ObtainApplicationTokenResponse{}
	_body, _err := client.ObtainApplicationTokenWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a credential resource that contains sensitive information.
//
// @param request - ObtainCredentialRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ObtainCredentialResponse
func (client *Client) ObtainCredentialWithOptions(request *ObtainCredentialRequest, runtime *dara.RuntimeOptions) (_result *ObtainCredentialResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CredentialId) {
		query["CredentialId"] = request.CredentialId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ObtainCredential"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ObtainCredentialResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a credential resource that contains sensitive information.
//
// @param request - ObtainCredentialRequest
//
// @return ObtainCredentialResponse
func (client *Client) ObtainCredential(request *ObtainCredentialRequest) (_result *ObtainCredentialResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ObtainCredentialResponse{}
	_body, _err := client.ObtainCredentialWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the proxy token of an EIAM instance domain name.
//
// @param request - ObtainDomainProxyTokenRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ObtainDomainProxyTokenResponse
func (client *Client) ObtainDomainProxyTokenWithOptions(request *ObtainDomainProxyTokenRequest, runtime *dara.RuntimeOptions) (_result *ObtainDomainProxyTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DomainId) {
		query["DomainId"] = request.DomainId
	}

	if !dara.IsNil(request.DomainProxyTokenId) {
		query["DomainProxyTokenId"] = request.DomainProxyTokenId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ObtainDomainProxyToken"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ObtainDomainProxyTokenResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the proxy token of an EIAM instance domain name.
//
// @param request - ObtainDomainProxyTokenRequest
//
// @return ObtainDomainProxyTokenResponse
func (client *Client) ObtainDomainProxyToken(request *ObtainDomainProxyTokenRequest) (_result *ObtainDomainProxyTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ObtainDomainProxyTokenResponse{}
	_body, _err := client.ObtainDomainProxyTokenWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes the application account of a specified employee under the current application.
//
// Description:
//
// This operation retrieves only the direct permissions of the organization, which are the applications directly assigned to the organization. When you call this operation, you can filter applications by using the **ApplicationIds*	- parameter.
//
// @param request - RemoveApplicationAccountFromUserRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RemoveApplicationAccountFromUserResponse
func (client *Client) RemoveApplicationAccountFromUserWithOptions(request *RemoveApplicationAccountFromUserRequest, runtime *dara.RuntimeOptions) (_result *RemoveApplicationAccountFromUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationAccountId) {
		query["ApplicationAccountId"] = request.ApplicationAccountId
	}

	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.UserId) {
		query["UserId"] = request.UserId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RemoveApplicationAccountFromUser"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RemoveApplicationAccountFromUserResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes the application account of a specified employee under the current application.
//
// Description:
//
// This operation retrieves only the direct permissions of the organization, which are the applications directly assigned to the organization. When you call this operation, you can filter applications by using the **ApplicationIds*	- parameter.
//
// @param request - RemoveApplicationAccountFromUserRequest
//
// @return RemoveApplicationAccountFromUserResponse
func (client *Client) RemoveApplicationAccountFromUser(request *RemoveApplicationAccountFromUserRequest) (_result *RemoveApplicationAccountFromUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RemoveApplicationAccountFromUserResponse{}
	_body, _err := client.RemoveApplicationAccountFromUserWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Removes an application from an authorization rule.
//
// @param request - RemoveApplicationFromAuthorizationRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RemoveApplicationFromAuthorizationRuleResponse
func (client *Client) RemoveApplicationFromAuthorizationRuleWithOptions(request *RemoveApplicationFromAuthorizationRuleRequest, runtime *dara.RuntimeOptions) (_result *RemoveApplicationFromAuthorizationRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.AuthorizationRuleId) {
		query["AuthorizationRuleId"] = request.AuthorizationRuleId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RemoveApplicationFromAuthorizationRule"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RemoveApplicationFromAuthorizationRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Removes an application from an authorization rule.
//
// @param request - RemoveApplicationFromAuthorizationRuleRequest
//
// @return RemoveApplicationFromAuthorizationRuleResponse
func (client *Client) RemoveApplicationFromAuthorizationRule(request *RemoveApplicationFromAuthorizationRuleRequest) (_result *RemoveApplicationFromAuthorizationRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RemoveApplicationFromAuthorizationRuleResponse{}
	_body, _err := client.RemoveApplicationFromAuthorizationRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Removes custom privacy policies associated with a brand.
//
// @param request - RemoveCustomPrivacyPoliciesFromBrandRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RemoveCustomPrivacyPoliciesFromBrandResponse
func (client *Client) RemoveCustomPrivacyPoliciesFromBrandWithOptions(request *RemoveCustomPrivacyPoliciesFromBrandRequest, runtime *dara.RuntimeOptions) (_result *RemoveCustomPrivacyPoliciesFromBrandResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BrandId) {
		query["BrandId"] = request.BrandId
	}

	if !dara.IsNil(request.CustomPrivacyPolicyIds) {
		query["CustomPrivacyPolicyIds"] = request.CustomPrivacyPolicyIds
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RemoveCustomPrivacyPoliciesFromBrand"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RemoveCustomPrivacyPoliciesFromBrandResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Removes custom privacy policies associated with a brand.
//
// @param request - RemoveCustomPrivacyPoliciesFromBrandRequest
//
// @return RemoveCustomPrivacyPoliciesFromBrandResponse
func (client *Client) RemoveCustomPrivacyPoliciesFromBrand(request *RemoveCustomPrivacyPoliciesFromBrandRequest) (_result *RemoveCustomPrivacyPoliciesFromBrandResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RemoveCustomPrivacyPoliciesFromBrandResponse{}
	_body, _err := client.RemoveCustomPrivacyPoliciesFromBrandWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Removes a group from an authorization rule.
//
// @param request - RemoveGroupFromAuthorizationRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RemoveGroupFromAuthorizationRuleResponse
func (client *Client) RemoveGroupFromAuthorizationRuleWithOptions(request *RemoveGroupFromAuthorizationRuleRequest, runtime *dara.RuntimeOptions) (_result *RemoveGroupFromAuthorizationRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AuthorizationRuleId) {
		query["AuthorizationRuleId"] = request.AuthorizationRuleId
	}

	if !dara.IsNil(request.GroupId) {
		query["GroupId"] = request.GroupId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RemoveGroupFromAuthorizationRule"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RemoveGroupFromAuthorizationRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Removes a group from an authorization rule.
//
// @param request - RemoveGroupFromAuthorizationRuleRequest
//
// @return RemoveGroupFromAuthorizationRuleResponse
func (client *Client) RemoveGroupFromAuthorizationRule(request *RemoveGroupFromAuthorizationRuleRequest) (_result *RemoveGroupFromAuthorizationRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RemoveGroupFromAuthorizationRuleResponse{}
	_body, _err := client.RemoveGroupFromAuthorizationRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Removes an account from an authorization rule.
//
// @param request - RemoveUserFromAuthorizationRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RemoveUserFromAuthorizationRuleResponse
func (client *Client) RemoveUserFromAuthorizationRuleWithOptions(request *RemoveUserFromAuthorizationRuleRequest, runtime *dara.RuntimeOptions) (_result *RemoveUserFromAuthorizationRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AuthorizationRuleId) {
		query["AuthorizationRuleId"] = request.AuthorizationRuleId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.UserId) {
		query["UserId"] = request.UserId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RemoveUserFromAuthorizationRule"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RemoveUserFromAuthorizationRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Removes an account from an authorization rule.
//
// @param request - RemoveUserFromAuthorizationRuleRequest
//
// @return RemoveUserFromAuthorizationRuleResponse
func (client *Client) RemoveUserFromAuthorizationRule(request *RemoveUserFromAuthorizationRuleRequest) (_result *RemoveUserFromAuthorizationRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RemoveUserFromAuthorizationRuleResponse{}
	_body, _err := client.RemoveUserFromAuthorizationRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Removes an Employee Identity and Access Management (EIAM) account from multiple EIAM organizations of Identity as a Service (IDaaS). You cannot remove an account from a primary organization.
//
// @param request - RemoveUserFromOrganizationalUnitsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RemoveUserFromOrganizationalUnitsResponse
func (client *Client) RemoveUserFromOrganizationalUnitsWithOptions(request *RemoveUserFromOrganizationalUnitsRequest, runtime *dara.RuntimeOptions) (_result *RemoveUserFromOrganizationalUnitsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.OrganizationalUnitIds) {
		query["OrganizationalUnitIds"] = request.OrganizationalUnitIds
	}

	if !dara.IsNil(request.UserId) {
		query["UserId"] = request.UserId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RemoveUserFromOrganizationalUnits"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RemoveUserFromOrganizationalUnitsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Removes an Employee Identity and Access Management (EIAM) account from multiple EIAM organizations of Identity as a Service (IDaaS). You cannot remove an account from a primary organization.
//
// @param request - RemoveUserFromOrganizationalUnitsRequest
//
// @return RemoveUserFromOrganizationalUnitsResponse
func (client *Client) RemoveUserFromOrganizationalUnits(request *RemoveUserFromOrganizationalUnitsRequest) (_result *RemoveUserFromOrganizationalUnitsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RemoveUserFromOrganizationalUnitsResponse{}
	_body, _err := client.RemoveUserFromOrganizationalUnitsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Removes multiple EIAM accounts from a specified EIAM account group.
//
// @param request - RemoveUsersFromGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RemoveUsersFromGroupResponse
func (client *Client) RemoveUsersFromGroupWithOptions(request *RemoveUsersFromGroupRequest, runtime *dara.RuntimeOptions) (_result *RemoveUsersFromGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GroupId) {
		query["GroupId"] = request.GroupId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.UserIds) {
		query["UserIds"] = request.UserIds
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RemoveUsersFromGroup"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RemoveUsersFromGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Removes multiple EIAM accounts from a specified EIAM account group.
//
// @param request - RemoveUsersFromGroupRequest
//
// @return RemoveUsersFromGroupResponse
func (client *Client) RemoveUsersFromGroup(request *RemoveUsersFromGroupRequest) (_result *RemoveUsersFromGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RemoveUsersFromGroupResponse{}
	_body, _err := client.RemoveUsersFromGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Renews the Free Edition.
//
// @param request - RenewFreeLicenseEndTimeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RenewFreeLicenseEndTimeResponse
func (client *Client) RenewFreeLicenseEndTimeWithOptions(request *RenewFreeLicenseEndTimeRequest, runtime *dara.RuntimeOptions) (_result *RenewFreeLicenseEndTimeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RenewFreeLicenseEndTime"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RenewFreeLicenseEndTimeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Renews the Free Edition.
//
// @param request - RenewFreeLicenseEndTimeRequest
//
// @return RenewFreeLicenseEndTimeResponse
func (client *Client) RenewFreeLicenseEndTime(request *RenewFreeLicenseEndTimeRequest) (_result *RenewFreeLicenseEndTimeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RenewFreeLicenseEndTimeResponse{}
	_body, _err := client.RenewFreeLicenseEndTimeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Revokes access to an application for multiple EIAM groups in batches.
//
// @param request - RevokeApplicationFromGroupsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RevokeApplicationFromGroupsResponse
func (client *Client) RevokeApplicationFromGroupsWithOptions(request *RevokeApplicationFromGroupsRequest, runtime *dara.RuntimeOptions) (_result *RevokeApplicationFromGroupsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.ApplicationRoleId) {
		query["ApplicationRoleId"] = request.ApplicationRoleId
	}

	if !dara.IsNil(request.GroupIds) {
		query["GroupIds"] = request.GroupIds
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RevokeApplicationFromGroups"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RevokeApplicationFromGroupsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Revokes access to an application for multiple EIAM groups in batches.
//
// @param request - RevokeApplicationFromGroupsRequest
//
// @return RevokeApplicationFromGroupsResponse
func (client *Client) RevokeApplicationFromGroups(request *RevokeApplicationFromGroupsRequest) (_result *RevokeApplicationFromGroupsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RevokeApplicationFromGroupsResponse{}
	_body, _err := client.RevokeApplicationFromGroupsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Revokes access to an application for multiple EIAM organizational units in batches.
//
// @param request - RevokeApplicationFromOrganizationalUnitsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RevokeApplicationFromOrganizationalUnitsResponse
func (client *Client) RevokeApplicationFromOrganizationalUnitsWithOptions(request *RevokeApplicationFromOrganizationalUnitsRequest, runtime *dara.RuntimeOptions) (_result *RevokeApplicationFromOrganizationalUnitsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.ApplicationRoleId) {
		query["ApplicationRoleId"] = request.ApplicationRoleId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.OrganizationalUnitIds) {
		query["OrganizationalUnitIds"] = request.OrganizationalUnitIds
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RevokeApplicationFromOrganizationalUnits"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RevokeApplicationFromOrganizationalUnitsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Revokes access to an application for multiple EIAM organizational units in batches.
//
// @param request - RevokeApplicationFromOrganizationalUnitsRequest
//
// @return RevokeApplicationFromOrganizationalUnitsResponse
func (client *Client) RevokeApplicationFromOrganizationalUnits(request *RevokeApplicationFromOrganizationalUnitsRequest) (_result *RevokeApplicationFromOrganizationalUnitsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RevokeApplicationFromOrganizationalUnitsResponse{}
	_body, _err := client.RevokeApplicationFromOrganizationalUnitsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Revokes the access permissions of multiple EIAM accounts to an application.
//
// @param request - RevokeApplicationFromUsersRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RevokeApplicationFromUsersResponse
func (client *Client) RevokeApplicationFromUsersWithOptions(request *RevokeApplicationFromUsersRequest, runtime *dara.RuntimeOptions) (_result *RevokeApplicationFromUsersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.ApplicationRoleId) {
		query["ApplicationRoleId"] = request.ApplicationRoleId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.UserIds) {
		query["UserIds"] = request.UserIds
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RevokeApplicationFromUsers"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RevokeApplicationFromUsersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Revokes the access permissions of multiple EIAM accounts to an application.
//
// @param request - RevokeApplicationFromUsersRequest
//
// @return RevokeApplicationFromUsersResponse
func (client *Client) RevokeApplicationFromUsers(request *RevokeApplicationFromUsersRequest) (_result *RevokeApplicationFromUsersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RevokeApplicationFromUsersResponse{}
	_body, _err := client.RevokeApplicationFromUsersWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Revokes the authorization granted by a specified resource server to a client application.
//
// @param request - RevokeResourceServerFromClientRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RevokeResourceServerFromClientResponse
func (client *Client) RevokeResourceServerFromClientWithOptions(request *RevokeResourceServerFromClientRequest, runtime *dara.RuntimeOptions) (_result *RevokeResourceServerFromClientResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientApplicationId) {
		query["ClientApplicationId"] = request.ClientApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ResourceServerApplicationId) {
		query["ResourceServerApplicationId"] = request.ResourceServerApplicationId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RevokeResourceServerFromClient"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RevokeResourceServerFromClientResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Revokes the authorization granted by a specified resource server to a client application.
//
// @param request - RevokeResourceServerFromClientRequest
//
// @return RevokeResourceServerFromClientResponse
func (client *Client) RevokeResourceServerFromClient(request *RevokeResourceServerFromClientRequest) (_result *RevokeResourceServerFromClientResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RevokeResourceServerFromClientResponse{}
	_body, _err := client.RevokeResourceServerFromClientWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Revokes the authorization granted to a client application for scope permissions under a specified resource server.
//
// @param request - RevokeResourceServerScopesFromClientRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RevokeResourceServerScopesFromClientResponse
func (client *Client) RevokeResourceServerScopesFromClientWithOptions(request *RevokeResourceServerScopesFromClientRequest, runtime *dara.RuntimeOptions) (_result *RevokeResourceServerScopesFromClientResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientApplicationId) {
		query["ClientApplicationId"] = request.ClientApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ResourceServerApplicationId) {
		query["ResourceServerApplicationId"] = request.ResourceServerApplicationId
	}

	if !dara.IsNil(request.ResourceServerScopeIds) {
		query["ResourceServerScopeIds"] = request.ResourceServerScopeIds
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RevokeResourceServerScopesFromClient"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RevokeResourceServerScopesFromClientResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Revokes the authorization granted to a client application for scope permissions under a specified resource server.
//
// @param request - RevokeResourceServerScopesFromClientRequest
//
// @return RevokeResourceServerScopesFromClientResponse
func (client *Client) RevokeResourceServerScopesFromClient(request *RevokeResourceServerScopesFromClientRequest) (_result *RevokeResourceServerScopesFromClientResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RevokeResourceServerScopesFromClientResponse{}
	_body, _err := client.RevokeResourceServerScopesFromClientWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Revokes the authorization of scope permissions under a specified resource server for a group.
//
// @param request - RevokeResourceServerScopesFromGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RevokeResourceServerScopesFromGroupResponse
func (client *Client) RevokeResourceServerScopesFromGroupWithOptions(request *RevokeResourceServerScopesFromGroupRequest, runtime *dara.RuntimeOptions) (_result *RevokeResourceServerScopesFromGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.GroupId) {
		query["GroupId"] = request.GroupId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ResourceServerScopeIds) {
		query["ResourceServerScopeIds"] = request.ResourceServerScopeIds
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RevokeResourceServerScopesFromGroup"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RevokeResourceServerScopesFromGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Revokes the authorization of scope permissions under a specified resource server for a group.
//
// @param request - RevokeResourceServerScopesFromGroupRequest
//
// @return RevokeResourceServerScopesFromGroupResponse
func (client *Client) RevokeResourceServerScopesFromGroup(request *RevokeResourceServerScopesFromGroupRequest) (_result *RevokeResourceServerScopesFromGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RevokeResourceServerScopesFromGroupResponse{}
	_body, _err := client.RevokeResourceServerScopesFromGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Revokes the authorization of scope permissions under a specified resource server for an organization.
//
// @param request - RevokeResourceServerScopesFromOrganizationalUnitRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RevokeResourceServerScopesFromOrganizationalUnitResponse
func (client *Client) RevokeResourceServerScopesFromOrganizationalUnitWithOptions(request *RevokeResourceServerScopesFromOrganizationalUnitRequest, runtime *dara.RuntimeOptions) (_result *RevokeResourceServerScopesFromOrganizationalUnitResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.OrganizationalUnitId) {
		query["OrganizationalUnitId"] = request.OrganizationalUnitId
	}

	if !dara.IsNil(request.ResourceServerScopeIds) {
		query["ResourceServerScopeIds"] = request.ResourceServerScopeIds
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RevokeResourceServerScopesFromOrganizationalUnit"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RevokeResourceServerScopesFromOrganizationalUnitResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Revokes the authorization of scope permissions under a specified resource server for an organization.
//
// @param request - RevokeResourceServerScopesFromOrganizationalUnitRequest
//
// @return RevokeResourceServerScopesFromOrganizationalUnitResponse
func (client *Client) RevokeResourceServerScopesFromOrganizationalUnit(request *RevokeResourceServerScopesFromOrganizationalUnitRequest) (_result *RevokeResourceServerScopesFromOrganizationalUnitResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RevokeResourceServerScopesFromOrganizationalUnitResponse{}
	_body, _err := client.RevokeResourceServerScopesFromOrganizationalUnitWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Revokes the authorization of scope permissions under a specified resource server for an account.
//
// @param request - RevokeResourceServerScopesFromUserRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RevokeResourceServerScopesFromUserResponse
func (client *Client) RevokeResourceServerScopesFromUserWithOptions(request *RevokeResourceServerScopesFromUserRequest, runtime *dara.RuntimeOptions) (_result *RevokeResourceServerScopesFromUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ResourceServerScopeIds) {
		query["ResourceServerScopeIds"] = request.ResourceServerScopeIds
	}

	if !dara.IsNil(request.UserId) {
		query["UserId"] = request.UserId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RevokeResourceServerScopesFromUser"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RevokeResourceServerScopesFromUserResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Revokes the authorization of scope permissions under a specified resource server for an account.
//
// @param request - RevokeResourceServerScopesFromUserRequest
//
// @return RevokeResourceServerScopesFromUserResponse
func (client *Client) RevokeResourceServerScopesFromUser(request *RevokeResourceServerScopesFromUserRequest) (_result *RevokeResourceServerScopesFromUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RevokeResourceServerScopesFromUserResponse{}
	_body, _err := client.RevokeResourceServerScopesFromUserWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Runs a resource synchronization task.
//
// @param request - RunInventorySynchronizationJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RunInventorySynchronizationJobResponse
func (client *Client) RunInventorySynchronizationJobWithOptions(request *RunInventorySynchronizationJobRequest, runtime *dara.RuntimeOptions) (_result *RunInventorySynchronizationJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.InventorySourceId) {
		query["InventorySourceId"] = request.InventorySourceId
	}

	if !dara.IsNil(request.InventoryTypes) {
		query["InventoryTypes"] = request.InventoryTypes
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RunInventorySynchronizationJob"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RunInventorySynchronizationJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Runs a resource synchronization task.
//
// @param request - RunInventorySynchronizationJobRequest
//
// @return RunInventorySynchronizationJobResponse
func (client *Client) RunInventorySynchronizationJob(request *RunInventorySynchronizationJobRequest) (_result *RunInventorySynchronizationJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RunInventorySynchronizationJobResponse{}
	_body, _err := client.RunInventorySynchronizationJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Runs a synchronization task. This creates a new synchronization task and immediately executes it.
//
// @param request - RunSynchronizationJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RunSynchronizationJobResponse
func (client *Client) RunSynchronizationJobWithOptions(request *RunSynchronizationJobRequest, runtime *dara.RuntimeOptions) (_result *RunSynchronizationJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.FieldSelectionEnabled) {
		query["FieldSelectionEnabled"] = request.FieldSelectionEnabled
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.PasswordInitialization) {
		query["PasswordInitialization"] = request.PasswordInitialization
	}

	if !dara.IsNil(request.SelectedFieldNames) {
		query["SelectedFieldNames"] = request.SelectedFieldNames
	}

	if !dara.IsNil(request.SynchronizationScopeConfig) {
		query["SynchronizationScopeConfig"] = request.SynchronizationScopeConfig
	}

	if !dara.IsNil(request.TargetId) {
		query["TargetId"] = request.TargetId
	}

	if !dara.IsNil(request.TargetType) {
		query["TargetType"] = request.TargetType
	}

	if !dara.IsNil(request.UserIdentityTypes) {
		query["UserIdentityTypes"] = request.UserIdentityTypes
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RunSynchronizationJob"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RunSynchronizationJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Runs a synchronization task. This creates a new synchronization task and immediately executes it.
//
// @param request - RunSynchronizationJobRequest
//
// @return RunSynchronizationJobResponse
func (client *Client) RunSynchronizationJob(request *RunSynchronizationJobRequest) (_result *RunSynchronizationJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RunSynchronizationJobResponse{}
	_body, _err := client.RunSynchronizationJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Configures the permissions of the Developer API feature of an Employee Identity and Access Management (EIAM) application.
//
// @param request - SetApplicationGrantScopeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetApplicationGrantScopeResponse
func (client *Client) SetApplicationGrantScopeWithOptions(request *SetApplicationGrantScopeRequest, runtime *dara.RuntimeOptions) (_result *SetApplicationGrantScopeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.GrantScopes) {
		query["GrantScopes"] = request.GrantScopes
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetApplicationGrantScope"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetApplicationGrantScopeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Configures the permissions of the Developer API feature of an Employee Identity and Access Management (EIAM) application.
//
// @param request - SetApplicationGrantScopeRequest
//
// @return SetApplicationGrantScopeResponse
func (client *Client) SetApplicationGrantScope(request *SetApplicationGrantScopeRequest) (_result *SetApplicationGrantScopeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SetApplicationGrantScopeResponse{}
	_body, _err := client.SetApplicationGrantScopeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Sets the account synchronization configuration for an EIAM application.
//
// @param request - SetApplicationProvisioningConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetApplicationProvisioningConfigResponse
func (client *Client) SetApplicationProvisioningConfigWithOptions(request *SetApplicationProvisioningConfigRequest, runtime *dara.RuntimeOptions) (_result *SetApplicationProvisioningConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.CallbackProvisioningConfig) {
		query["CallbackProvisioningConfig"] = request.CallbackProvisioningConfig
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NetworkAccessEndpointId) {
		query["NetworkAccessEndpointId"] = request.NetworkAccessEndpointId
	}

	if !dara.IsNil(request.ProvisionPassword) {
		query["ProvisionPassword"] = request.ProvisionPassword
	}

	if !dara.IsNil(request.ProvisionProtocolType) {
		query["ProvisionProtocolType"] = request.ProvisionProtocolType
	}

	if !dara.IsNil(request.ScimProvisioningConfig) {
		query["ScimProvisioningConfig"] = request.ScimProvisioningConfig
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetApplicationProvisioningConfig"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetApplicationProvisioningConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sets the account synchronization configuration for an EIAM application.
//
// @param request - SetApplicationProvisioningConfigRequest
//
// @return SetApplicationProvisioningConfigResponse
func (client *Client) SetApplicationProvisioningConfig(request *SetApplicationProvisioningConfigRequest) (_result *SetApplicationProvisioningConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SetApplicationProvisioningConfigResponse{}
	_body, _err := client.SetApplicationProvisioningConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Sets the account synchronization scope of applications in Identity as a Service (IDaaS) Employee IAM (EIAM). This scope is the same as the scope within which developers can call the DeveloperAPI to query and manage accounts.
//
// @param request - SetApplicationProvisioningScopeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetApplicationProvisioningScopeResponse
func (client *Client) SetApplicationProvisioningScopeWithOptions(request *SetApplicationProvisioningScopeRequest, runtime *dara.RuntimeOptions) (_result *SetApplicationProvisioningScopeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.GroupIds) {
		query["GroupIds"] = request.GroupIds
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.OrganizationalUnitIds) {
		query["OrganizationalUnitIds"] = request.OrganizationalUnitIds
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetApplicationProvisioningScope"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetApplicationProvisioningScopeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sets the account synchronization scope of applications in Identity as a Service (IDaaS) Employee IAM (EIAM). This scope is the same as the scope within which developers can call the DeveloperAPI to query and manage accounts.
//
// @param request - SetApplicationProvisioningScopeRequest
//
// @return SetApplicationProvisioningScopeResponse
func (client *Client) SetApplicationProvisioningScope(request *SetApplicationProvisioningScopeRequest) (_result *SetApplicationProvisioningScopeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SetApplicationProvisioningScopeResponse{}
	_body, _err := client.SetApplicationProvisioningScopeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Configures the primary organizational unit for application user synchronization.
//
// @param request - SetApplicationProvisioningUserPrimaryOrganizationalUnitRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetApplicationProvisioningUserPrimaryOrganizationalUnitResponse
func (client *Client) SetApplicationProvisioningUserPrimaryOrganizationalUnitWithOptions(request *SetApplicationProvisioningUserPrimaryOrganizationalUnitRequest, runtime *dara.RuntimeOptions) (_result *SetApplicationProvisioningUserPrimaryOrganizationalUnitResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.UserPrimaryOrganizationalUnitId) {
		query["UserPrimaryOrganizationalUnitId"] = request.UserPrimaryOrganizationalUnitId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetApplicationProvisioningUserPrimaryOrganizationalUnit"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetApplicationProvisioningUserPrimaryOrganizationalUnitResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Configures the primary organizational unit for application user synchronization.
//
// @param request - SetApplicationProvisioningUserPrimaryOrganizationalUnitRequest
//
// @return SetApplicationProvisioningUserPrimaryOrganizationalUnitResponse
func (client *Client) SetApplicationProvisioningUserPrimaryOrganizationalUnit(request *SetApplicationProvisioningUserPrimaryOrganizationalUnitRequest) (_result *SetApplicationProvisioningUserPrimaryOrganizationalUnitResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SetApplicationProvisioningUserPrimaryOrganizationalUnitResponse{}
	_body, _err := client.SetApplicationProvisioningUserPrimaryOrganizationalUnitWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Sets the unique identifier of the resource server. This field specifies the value of the aud (audience) claim in the payload of a JSON Web Token (JWT), which indicates the intended recipient or service of the JWT.
//
// @param request - SetApplicationResourceServerIdentifierRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetApplicationResourceServerIdentifierResponse
func (client *Client) SetApplicationResourceServerIdentifierWithOptions(request *SetApplicationResourceServerIdentifierRequest, runtime *dara.RuntimeOptions) (_result *SetApplicationResourceServerIdentifierResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ResourceServerIdentifier) {
		query["ResourceServerIdentifier"] = request.ResourceServerIdentifier
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetApplicationResourceServerIdentifier"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetApplicationResourceServerIdentifierResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sets the unique identifier of the resource server. This field specifies the value of the aud (audience) claim in the payload of a JSON Web Token (JWT), which indicates the intended recipient or service of the JWT.
//
// @param request - SetApplicationResourceServerIdentifierRequest
//
// @return SetApplicationResourceServerIdentifierResponse
func (client *Client) SetApplicationResourceServerIdentifier(request *SetApplicationResourceServerIdentifierRequest) (_result *SetApplicationResourceServerIdentifierResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SetApplicationResourceServerIdentifierResponse{}
	_body, _err := client.SetApplicationResourceServerIdentifierWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Configures the single sign-on (SSO) configuration properties for an EIAM application.
//
// Description:
//
// In EIAM, application management supports adding applications with various single sign-on (SSO) logon protocols (SAML 2.0 and OIDC). However, an application can support only one SSO protocol, which cannot be changed after it is specified during creation. Specify the corresponding SSO configuration property parameters based on the SSO protocol type supported by the current application.
//
// @param request - SetApplicationSsoConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetApplicationSsoConfigResponse
func (client *Client) SetApplicationSsoConfigWithOptions(request *SetApplicationSsoConfigRequest, runtime *dara.RuntimeOptions) (_result *SetApplicationSsoConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.InitLoginType) {
		query["InitLoginType"] = request.InitLoginType
	}

	if !dara.IsNil(request.InitLoginUrl) {
		query["InitLoginUrl"] = request.InitLoginUrl
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.OidcSsoConfig) {
		query["OidcSsoConfig"] = request.OidcSsoConfig
	}

	if !dara.IsNil(request.SamlSsoConfig) {
		query["SamlSsoConfig"] = request.SamlSsoConfig
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetApplicationSsoConfig"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetApplicationSsoConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Configures the single sign-on (SSO) configuration properties for an EIAM application.
//
// Description:
//
// In EIAM, application management supports adding applications with various single sign-on (SSO) logon protocols (SAML 2.0 and OIDC). However, an application can support only one SSO protocol, which cannot be changed after it is specified during creation. Specify the corresponding SSO configuration property parameters based on the SSO protocol type supported by the current application.
//
// @param request - SetApplicationSsoConfigRequest
//
// @return SetApplicationSsoConfigResponse
func (client *Client) SetApplicationSsoConfig(request *SetApplicationSsoConfigRequest) (_result *SetApplicationSsoConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SetApplicationSsoConfigResponse{}
	_body, _err := client.SetApplicationSsoConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Sets the specified domain name of an EIAM instance as the default domain name.
//
// @param request - SetDefaultDomainRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetDefaultDomainResponse
func (client *Client) SetDefaultDomainWithOptions(request *SetDefaultDomainRequest, runtime *dara.RuntimeOptions) (_result *SetDefaultDomainResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DomainId) {
		query["DomainId"] = request.DomainId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetDefaultDomain"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetDefaultDomainResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sets the specified domain name of an EIAM instance as the default domain name.
//
// @param request - SetDefaultDomainRequest
//
// @return SetDefaultDomainResponse
func (client *Client) SetDefaultDomain(request *SetDefaultDomainRequest) (_result *SetDefaultDomainResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SetDefaultDomainResponse{}
	_body, _err := client.SetDefaultDomainWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Configures the forgot password policy for EIAM.
//
// @param request - SetForgetPasswordConfigurationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetForgetPasswordConfigurationResponse
func (client *Client) SetForgetPasswordConfigurationWithOptions(request *SetForgetPasswordConfigurationRequest, runtime *dara.RuntimeOptions) (_result *SetForgetPasswordConfigurationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AuthenticationChannels) {
		query["AuthenticationChannels"] = request.AuthenticationChannels
	}

	if !dara.IsNil(request.ForgetPasswordStatus) {
		query["ForgetPasswordStatus"] = request.ForgetPasswordStatus
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetForgetPasswordConfiguration"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetForgetPasswordConfigurationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Configures the forgot password policy for EIAM.
//
// @param request - SetForgetPasswordConfigurationRequest
//
// @return SetForgetPasswordConfigurationResponse
func (client *Client) SetForgetPasswordConfiguration(request *SetForgetPasswordConfigurationRequest) (_result *SetForgetPasswordConfigurationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SetForgetPasswordConfigurationResponse{}
	_body, _err := client.SetForgetPasswordConfigurationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies authentication information.
//
// @param request - SetIdentityProviderAuthnConfigurationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetIdentityProviderAuthnConfigurationResponse
func (client *Client) SetIdentityProviderAuthnConfigurationWithOptions(request *SetIdentityProviderAuthnConfigurationRequest, runtime *dara.RuntimeOptions) (_result *SetIdentityProviderAuthnConfigurationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AutoCreateUserConfig) {
		query["AutoCreateUserConfig"] = request.AutoCreateUserConfig
	}

	if !dara.IsNil(request.AutoUpdateUserConfig) {
		query["AutoUpdateUserConfig"] = request.AutoUpdateUserConfig
	}

	if !dara.IsNil(request.BindingConfig) {
		query["BindingConfig"] = request.BindingConfig
	}

	if !dara.IsNil(request.IdentityProviderId) {
		query["IdentityProviderId"] = request.IdentityProviderId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.LdapAuthnConfig) {
		query["LdapAuthnConfig"] = request.LdapAuthnConfig
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetIdentityProviderAuthnConfiguration"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetIdentityProviderAuthnConfigurationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies authentication information.
//
// @param request - SetIdentityProviderAuthnConfigurationRequest
//
// @return SetIdentityProviderAuthnConfigurationResponse
func (client *Client) SetIdentityProviderAuthnConfiguration(request *SetIdentityProviderAuthnConfigurationRequest) (_result *SetIdentityProviderAuthnConfigurationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SetIdentityProviderAuthnConfigurationResponse{}
	_body, _err := client.SetIdentityProviderAuthnConfigurationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the inbound synchronization configuration of an Identity Provider (IdP).
//
// @param request - SetIdentityProviderUdPullConfigurationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetIdentityProviderUdPullConfigurationResponse
func (client *Client) SetIdentityProviderUdPullConfigurationWithOptions(request *SetIdentityProviderUdPullConfigurationRequest, runtime *dara.RuntimeOptions) (_result *SetIdentityProviderUdPullConfigurationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GroupSyncStatus) {
		query["GroupSyncStatus"] = request.GroupSyncStatus
	}

	if !dara.IsNil(request.IdentityProviderId) {
		query["IdentityProviderId"] = request.IdentityProviderId
	}

	if !dara.IsNil(request.IncrementalCallbackStatus) {
		query["IncrementalCallbackStatus"] = request.IncrementalCallbackStatus
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.LdapUdPullConfig) {
		query["LdapUdPullConfig"] = request.LdapUdPullConfig
	}

	if !dara.IsNil(request.PeriodicSyncConfig) {
		query["PeriodicSyncConfig"] = request.PeriodicSyncConfig
	}

	if !dara.IsNil(request.PeriodicSyncStatus) {
		query["PeriodicSyncStatus"] = request.PeriodicSyncStatus
	}

	if !dara.IsNil(request.PullProtectedRule) {
		query["PullProtectedRule"] = request.PullProtectedRule
	}

	if !dara.IsNil(request.UdSyncScopeConfig) {
		query["UdSyncScopeConfig"] = request.UdSyncScopeConfig
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetIdentityProviderUdPullConfiguration"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetIdentityProviderUdPullConfigurationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the inbound synchronization configuration of an Identity Provider (IdP).
//
// @param request - SetIdentityProviderUdPullConfigurationRequest
//
// @return SetIdentityProviderUdPullConfigurationResponse
func (client *Client) SetIdentityProviderUdPullConfiguration(request *SetIdentityProviderUdPullConfigurationRequest) (_result *SetIdentityProviderUdPullConfigurationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SetIdentityProviderUdPullConfigurationResponse{}
	_body, _err := client.SetIdentityProviderUdPullConfigurationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the outbound synchronization configuration of an IdP.
//
// @param request - SetIdentityProviderUdPushConfigurationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetIdentityProviderUdPushConfigurationResponse
func (client *Client) SetIdentityProviderUdPushConfigurationWithOptions(request *SetIdentityProviderUdPushConfigurationRequest, runtime *dara.RuntimeOptions) (_result *SetIdentityProviderUdPushConfigurationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.IdentityProviderId) {
		query["IdentityProviderId"] = request.IdentityProviderId
	}

	if !dara.IsNil(request.IncrementalCallbackStatus) {
		query["IncrementalCallbackStatus"] = request.IncrementalCallbackStatus
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.LdapUdPushConfig) {
		query["LdapUdPushConfig"] = request.LdapUdPushConfig
	}

	if !dara.IsNil(request.PeriodicSyncConfig) {
		query["PeriodicSyncConfig"] = request.PeriodicSyncConfig
	}

	if !dara.IsNil(request.PeriodicSyncStatus) {
		query["PeriodicSyncStatus"] = request.PeriodicSyncStatus
	}

	if !dara.IsNil(request.UdSyncScopeConfigs) {
		query["UdSyncScopeConfigs"] = request.UdSyncScopeConfigs
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetIdentityProviderUdPushConfiguration"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetIdentityProviderUdPushConfigurationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the outbound synchronization configuration of an IdP.
//
// @param request - SetIdentityProviderUdPushConfigurationRequest
//
// @return SetIdentityProviderUdPushConfigurationResponse
func (client *Client) SetIdentityProviderUdPushConfiguration(request *SetIdentityProviderUdPushConfigurationRequest) (_result *SetIdentityProviderUdPushConfigurationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SetIdentityProviderUdPushConfigurationResponse{}
	_body, _err := client.SetIdentityProviderUdPushConfigurationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Configures the control elements of an instance.
//
// @param request - SetInstanceControlConfigurationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetInstanceControlConfigurationResponse
func (client *Client) SetInstanceControlConfigurationWithOptions(request *SetInstanceControlConfigurationRequest, runtime *dara.RuntimeOptions) (_result *SetInstanceControlConfigurationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ControlElements) {
		query["ControlElements"] = request.ControlElements
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetInstanceControlConfiguration"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetInstanceControlConfigurationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Configures the control elements of an instance.
//
// @param request - SetInstanceControlConfigurationRequest
//
// @return SetInstanceControlConfigurationResponse
func (client *Client) SetInstanceControlConfiguration(request *SetInstanceControlConfigurationRequest) (_result *SetInstanceControlConfigurationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SetInstanceControlConfigurationResponse{}
	_body, _err := client.SetInstanceControlConfigurationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Sets the language and time zone of an instance.
//
// @param request - SetInstanceGlobalizationConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetInstanceGlobalizationConfigResponse
func (client *Client) SetInstanceGlobalizationConfigWithOptions(request *SetInstanceGlobalizationConfigRequest, runtime *dara.RuntimeOptions) (_result *SetInstanceGlobalizationConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Language) {
		query["Language"] = request.Language
	}

	if !dara.IsNil(request.TimeZone) {
		query["TimeZone"] = request.TimeZone
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetInstanceGlobalizationConfig"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetInstanceGlobalizationConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sets the language and time zone of an instance.
//
// @param request - SetInstanceGlobalizationConfigRequest
//
// @return SetInstanceGlobalizationConfigResponse
func (client *Client) SetInstanceGlobalizationConfig(request *SetInstanceGlobalizationConfigRequest) (_result *SetInstanceGlobalizationConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SetInstanceGlobalizationConfigResponse{}
	_body, _err := client.SetInstanceGlobalizationConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Sets the post-logon redirect application for a brand.
//
// @param request - SetLoginRedirectApplicationForBrandRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetLoginRedirectApplicationForBrandResponse
func (client *Client) SetLoginRedirectApplicationForBrandWithOptions(request *SetLoginRedirectApplicationForBrandRequest, runtime *dara.RuntimeOptions) (_result *SetLoginRedirectApplicationForBrandResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.BrandId) {
		query["BrandId"] = request.BrandId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetLoginRedirectApplicationForBrand"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetLoginRedirectApplicationForBrandResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sets the post-logon redirect application for a brand.
//
// @param request - SetLoginRedirectApplicationForBrandRequest
//
// @return SetLoginRedirectApplicationForBrandResponse
func (client *Client) SetLoginRedirectApplicationForBrand(request *SetLoginRedirectApplicationForBrandRequest) (_result *SetLoginRedirectApplicationForBrandResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SetLoginRedirectApplicationForBrandResponse{}
	_body, _err := client.SetLoginRedirectApplicationForBrandWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Sets the password complexity policy for a specified EIAM instance.
//
// @param request - SetPasswordComplexityConfigurationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetPasswordComplexityConfigurationResponse
func (client *Client) SetPasswordComplexityConfigurationWithOptions(request *SetPasswordComplexityConfigurationRequest, runtime *dara.RuntimeOptions) (_result *SetPasswordComplexityConfigurationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DisabledWeakPasswordLogin) {
		query["DisabledWeakPasswordLogin"] = request.DisabledWeakPasswordLogin
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.PasswordComplexityRules) {
		query["PasswordComplexityRules"] = request.PasswordComplexityRules
	}

	if !dara.IsNil(request.PasswordMinLength) {
		query["PasswordMinLength"] = request.PasswordMinLength
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetPasswordComplexityConfiguration"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetPasswordComplexityConfigurationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sets the password complexity policy for a specified EIAM instance.
//
// @param request - SetPasswordComplexityConfigurationRequest
//
// @return SetPasswordComplexityConfigurationResponse
func (client *Client) SetPasswordComplexityConfiguration(request *SetPasswordComplexityConfigurationRequest) (_result *SetPasswordComplexityConfigurationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SetPasswordComplexityConfigurationResponse{}
	_body, _err := client.SetPasswordComplexityConfigurationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Sets the password expiration policy for a specified EIAM instance.
//
// @param request - SetPasswordExpirationConfigurationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetPasswordExpirationConfigurationResponse
func (client *Client) SetPasswordExpirationConfigurationWithOptions(request *SetPasswordExpirationConfigurationRequest, runtime *dara.RuntimeOptions) (_result *SetPasswordExpirationConfigurationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EffectiveAuthenticationSourceIds) {
		query["EffectiveAuthenticationSourceIds"] = request.EffectiveAuthenticationSourceIds
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.PasswordExpirationAction) {
		query["PasswordExpirationAction"] = request.PasswordExpirationAction
	}

	if !dara.IsNil(request.PasswordExpirationNotificationChannels) {
		query["PasswordExpirationNotificationChannels"] = request.PasswordExpirationNotificationChannels
	}

	if !dara.IsNil(request.PasswordExpirationNotificationDuration) {
		query["PasswordExpirationNotificationDuration"] = request.PasswordExpirationNotificationDuration
	}

	if !dara.IsNil(request.PasswordExpirationNotificationStatus) {
		query["PasswordExpirationNotificationStatus"] = request.PasswordExpirationNotificationStatus
	}

	if !dara.IsNil(request.PasswordExpirationStatus) {
		query["PasswordExpirationStatus"] = request.PasswordExpirationStatus
	}

	if !dara.IsNil(request.PasswordForcedUpdateDuration) {
		query["PasswordForcedUpdateDuration"] = request.PasswordForcedUpdateDuration
	}

	if !dara.IsNil(request.PasswordValidMaxDay) {
		query["PasswordValidMaxDay"] = request.PasswordValidMaxDay
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetPasswordExpirationConfiguration"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetPasswordExpirationConfigurationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sets the password expiration policy for a specified EIAM instance.
//
// @param request - SetPasswordExpirationConfigurationRequest
//
// @return SetPasswordExpirationConfigurationResponse
func (client *Client) SetPasswordExpirationConfiguration(request *SetPasswordExpirationConfigurationRequest) (_result *SetPasswordExpirationConfigurationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SetPasswordExpirationConfigurationResponse{}
	_body, _err := client.SetPasswordExpirationConfigurationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Sets the password history policy for a specified EIAM instance.
//
// @param request - SetPasswordHistoryConfigurationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetPasswordHistoryConfigurationResponse
func (client *Client) SetPasswordHistoryConfigurationWithOptions(request *SetPasswordHistoryConfigurationRequest, runtime *dara.RuntimeOptions) (_result *SetPasswordHistoryConfigurationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.PasswordHistoryMaxRetention) {
		query["PasswordHistoryMaxRetention"] = request.PasswordHistoryMaxRetention
	}

	if !dara.IsNil(request.PasswordHistoryStatus) {
		query["PasswordHistoryStatus"] = request.PasswordHistoryStatus
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetPasswordHistoryConfiguration"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetPasswordHistoryConfigurationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sets the password history policy for a specified EIAM instance.
//
// @param request - SetPasswordHistoryConfigurationRequest
//
// @return SetPasswordHistoryConfigurationResponse
func (client *Client) SetPasswordHistoryConfiguration(request *SetPasswordHistoryConfigurationRequest) (_result *SetPasswordHistoryConfigurationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SetPasswordHistoryConfigurationResponse{}
	_body, _err := client.SetPasswordHistoryConfigurationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Sets the password initialization policy for a specified EIAM instance.
//
// @param request - SetPasswordInitializationConfigurationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetPasswordInitializationConfigurationResponse
func (client *Client) SetPasswordInitializationConfigurationWithOptions(request *SetPasswordInitializationConfigurationRequest, runtime *dara.RuntimeOptions) (_result *SetPasswordInitializationConfigurationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.PasswordForcedUpdateStatus) {
		query["PasswordForcedUpdateStatus"] = request.PasswordForcedUpdateStatus
	}

	if !dara.IsNil(request.PasswordInitializationNotificationChannels) {
		query["PasswordInitializationNotificationChannels"] = request.PasswordInitializationNotificationChannels
	}

	if !dara.IsNil(request.PasswordInitializationStatus) {
		query["PasswordInitializationStatus"] = request.PasswordInitializationStatus
	}

	if !dara.IsNil(request.PasswordInitializationType) {
		query["PasswordInitializationType"] = request.PasswordInitializationType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetPasswordInitializationConfiguration"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetPasswordInitializationConfigurationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sets the password initialization policy for a specified EIAM instance.
//
// @param request - SetPasswordInitializationConfigurationRequest
//
// @return SetPasswordInitializationConfigurationResponse
func (client *Client) SetPasswordInitializationConfiguration(request *SetPasswordInitializationConfigurationRequest) (_result *SetPasswordInitializationConfigurationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SetPasswordInitializationConfigurationResponse{}
	_body, _err := client.SetPasswordInitializationConfigurationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Sets the specified application ClientPublicKey as preferred.
//
// @param request - SetPrimaryClientPublicKeyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetPrimaryClientPublicKeyResponse
func (client *Client) SetPrimaryClientPublicKeyWithOptions(request *SetPrimaryClientPublicKeyRequest, runtime *dara.RuntimeOptions) (_result *SetPrimaryClientPublicKeyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.ClientPublicKeyId) {
		query["ClientPublicKeyId"] = request.ClientPublicKeyId
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetPrimaryClientPublicKey"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetPrimaryClientPublicKeyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sets the specified application ClientPublicKey as preferred.
//
// @param request - SetPrimaryClientPublicKeyRequest
//
// @return SetPrimaryClientPublicKeyResponse
func (client *Client) SetPrimaryClientPublicKey(request *SetPrimaryClientPublicKeyRequest) (_result *SetPrimaryClientPublicKeyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SetPrimaryClientPublicKeyResponse{}
	_body, _err := client.SetPrimaryClientPublicKeyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the primary organizational unit to which an Identity as a Service (IDaaS) Employee Identity and Access Management (EIAM) account belongs. This account will be removed from the previous primary organizational unit and added to the new primary organization.
//
// @param request - SetUserPrimaryOrganizationalUnitRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetUserPrimaryOrganizationalUnitResponse
func (client *Client) SetUserPrimaryOrganizationalUnitWithOptions(request *SetUserPrimaryOrganizationalUnitRequest, runtime *dara.RuntimeOptions) (_result *SetUserPrimaryOrganizationalUnitResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.OrganizationalUnitId) {
		query["OrganizationalUnitId"] = request.OrganizationalUnitId
	}

	if !dara.IsNil(request.UserId) {
		query["UserId"] = request.UserId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetUserPrimaryOrganizationalUnit"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetUserPrimaryOrganizationalUnitResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the primary organizational unit to which an Identity as a Service (IDaaS) Employee Identity and Access Management (EIAM) account belongs. This account will be removed from the previous primary organizational unit and added to the new primary organization.
//
// @param request - SetUserPrimaryOrganizationalUnitRequest
//
// @return SetUserPrimaryOrganizationalUnitResponse
func (client *Client) SetUserPrimaryOrganizationalUnit(request *SetUserPrimaryOrganizationalUnitRequest) (_result *SetUserPrimaryOrganizationalUnitResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SetUserPrimaryOrganizationalUnitResponse{}
	_body, _err := client.SetUserPrimaryOrganizationalUnitWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Configures WebAuthn settings.
//
// @param request - SetWebAuthnConfigurationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetWebAuthnConfigurationResponse
func (client *Client) SetWebAuthnConfigurationWithOptions(request *SetWebAuthnConfigurationRequest, runtime *dara.RuntimeOptions) (_result *SetWebAuthnConfigurationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Aaguids) {
		query["Aaguids"] = request.Aaguids
	}

	if !dara.IsNil(request.EnableAaguidVerification) {
		query["EnableAaguidVerification"] = request.EnableAaguidVerification
	}

	if !dara.IsNil(request.EnableMetadataServiceVerification) {
		query["EnableMetadataServiceVerification"] = request.EnableMetadataServiceVerification
	}

	if !dara.IsNil(request.EnableUserSelfRegistration) {
		query["EnableUserSelfRegistration"] = request.EnableUserSelfRegistration
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetWebAuthnConfiguration"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetWebAuthnConfigurationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Configures WebAuthn settings.
//
// @param request - SetWebAuthnConfigurationRequest
//
// @return SetWebAuthnConfigurationResponse
func (client *Client) SetWebAuthnConfiguration(request *SetWebAuthnConfigurationRequest) (_result *SetWebAuthnConfigurationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SetWebAuthnConfigurationResponse{}
	_body, _err := client.SetWebAuthnConfigurationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Unbinds the TOTP of a specified user.
//
// @param request - UnbindTotpAuthenticatorRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UnbindTotpAuthenticatorResponse
func (client *Client) UnbindTotpAuthenticatorWithOptions(request *UnbindTotpAuthenticatorRequest, runtime *dara.RuntimeOptions) (_result *UnbindTotpAuthenticatorResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.TotpAuthenticatorId) {
		query["TotpAuthenticatorId"] = request.TotpAuthenticatorId
	}

	if !dara.IsNil(request.UserId) {
		query["UserId"] = request.UserId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UnbindTotpAuthenticator"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UnbindTotpAuthenticatorResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Unbinds the TOTP of a specified user.
//
// @param request - UnbindTotpAuthenticatorRequest
//
// @return UnbindTotpAuthenticatorResponse
func (client *Client) UnbindTotpAuthenticator(request *UnbindTotpAuthenticatorRequest) (_result *UnbindTotpAuthenticatorResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UnbindTotpAuthenticatorResponse{}
	_body, _err := client.UnbindTotpAuthenticatorWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disassociates a third-party logon account.
//
// @param request - UnbindUserAuthnSourceMappingRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UnbindUserAuthnSourceMappingResponse
func (client *Client) UnbindUserAuthnSourceMappingWithOptions(request *UnbindUserAuthnSourceMappingRequest, runtime *dara.RuntimeOptions) (_result *UnbindUserAuthnSourceMappingResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.IdentityProviderId) {
		query["IdentityProviderId"] = request.IdentityProviderId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.UserExternalId) {
		query["UserExternalId"] = request.UserExternalId
	}

	if !dara.IsNil(request.UserId) {
		query["UserId"] = request.UserId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UnbindUserAuthnSourceMapping"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UnbindUserAuthnSourceMappingResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disassociates a third-party logon account.
//
// @param request - UnbindUserAuthnSourceMappingRequest
//
// @return UnbindUserAuthnSourceMappingResponse
func (client *Client) UnbindUserAuthnSourceMapping(request *UnbindUserAuthnSourceMappingRequest) (_result *UnbindUserAuthnSourceMappingResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UnbindUserAuthnSourceMappingResponse{}
	_body, _err := client.UnbindUserAuthnSourceMappingWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Unlocks a locked EIAM account.
//
// @param request - UnlockUserRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UnlockUserResponse
func (client *Client) UnlockUserWithOptions(request *UnlockUserRequest, runtime *dara.RuntimeOptions) (_result *UnlockUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.UserId) {
		query["UserId"] = request.UserId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UnlockUser"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UnlockUserResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Unlocks a locked EIAM account.
//
// @param request - UnlockUserRequest
//
// @return UnlockUserResponse
func (client *Client) UnlockUser(request *UnlockUserRequest) (_result *UnlockUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UnlockUserResponse{}
	_body, _err := client.UnlockUserWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the advanced configurations of an application.
//
// @param request - UpdateApplicationAdvancedConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateApplicationAdvancedConfigResponse
func (client *Client) UpdateApplicationAdvancedConfigWithOptions(request *UpdateApplicationAdvancedConfigRequest, runtime *dara.RuntimeOptions) (_result *UpdateApplicationAdvancedConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ScimServerAdvancedConfig) {
		query["ScimServerAdvancedConfig"] = request.ScimServerAdvancedConfig
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateApplicationAdvancedConfig"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateApplicationAdvancedConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the advanced configurations of an application.
//
// @param request - UpdateApplicationAdvancedConfigRequest
//
// @return UpdateApplicationAdvancedConfigResponse
func (client *Client) UpdateApplicationAdvancedConfig(request *UpdateApplicationAdvancedConfigRequest) (_result *UpdateApplicationAdvancedConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateApplicationAdvancedConfigResponse{}
	_body, _err := client.UpdateApplicationAdvancedConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the access authorization type of a specified EIAM application.
//
// @param request - UpdateApplicationAuthorizationTypeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateApplicationAuthorizationTypeResponse
func (client *Client) UpdateApplicationAuthorizationTypeWithOptions(request *UpdateApplicationAuthorizationTypeRequest, runtime *dara.RuntimeOptions) (_result *UpdateApplicationAuthorizationTypeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.AuthorizationType) {
		query["AuthorizationType"] = request.AuthorizationType
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateApplicationAuthorizationType"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateApplicationAuthorizationTypeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the access authorization type of a specified EIAM application.
//
// @param request - UpdateApplicationAuthorizationTypeRequest
//
// @return UpdateApplicationAuthorizationTypeResponse
func (client *Client) UpdateApplicationAuthorizationType(request *UpdateApplicationAuthorizationTypeRequest) (_result *UpdateApplicationAuthorizationTypeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateApplicationAuthorizationTypeResponse{}
	_body, _err := client.UpdateApplicationAuthorizationTypeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the expiration time of a specified client secret for an application.
//
// @param request - UpdateApplicationClientSecretExpirationTimeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateApplicationClientSecretExpirationTimeResponse
func (client *Client) UpdateApplicationClientSecretExpirationTimeWithOptions(request *UpdateApplicationClientSecretExpirationTimeRequest, runtime *dara.RuntimeOptions) (_result *UpdateApplicationClientSecretExpirationTimeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.ExpirationTime) {
		query["ExpirationTime"] = request.ExpirationTime
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.SecretId) {
		query["SecretId"] = request.SecretId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateApplicationClientSecretExpirationTime"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateApplicationClientSecretExpirationTimeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the expiration time of a specified client secret for an application.
//
// @param request - UpdateApplicationClientSecretExpirationTimeRequest
//
// @return UpdateApplicationClientSecretExpirationTimeResponse
func (client *Client) UpdateApplicationClientSecretExpirationTime(request *UpdateApplicationClientSecretExpirationTimeRequest) (_result *UpdateApplicationClientSecretExpirationTimeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateApplicationClientSecretExpirationTimeResponse{}
	_body, _err := client.UpdateApplicationClientSecretExpirationTimeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the description of an EIAM application.
//
// @param request - UpdateApplicationDescriptionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateApplicationDescriptionResponse
func (client *Client) UpdateApplicationDescriptionWithOptions(request *UpdateApplicationDescriptionRequest, runtime *dara.RuntimeOptions) (_result *UpdateApplicationDescriptionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateApplicationDescription"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateApplicationDescriptionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the description of an EIAM application.
//
// @param request - UpdateApplicationDescriptionRequest
//
// @return UpdateApplicationDescriptionResponse
func (client *Client) UpdateApplicationDescription(request *UpdateApplicationDescriptionRequest) (_result *UpdateApplicationDescriptionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateApplicationDescriptionResponse{}
	_body, _err := client.UpdateApplicationDescriptionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates an application federated credential.
//
// @param request - UpdateApplicationFederatedCredentialRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateApplicationFederatedCredentialResponse
func (client *Client) UpdateApplicationFederatedCredentialWithOptions(request *UpdateApplicationFederatedCredentialRequest, runtime *dara.RuntimeOptions) (_result *UpdateApplicationFederatedCredentialResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationFederatedCredentialId) {
		query["ApplicationFederatedCredentialId"] = request.ApplicationFederatedCredentialId
	}

	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.AttributeMappings) {
		query["AttributeMappings"] = request.AttributeMappings
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.OidcVerificationConfig) {
		query["OidcVerificationConfig"] = request.OidcVerificationConfig
	}

	if !dara.IsNil(request.Pkcs7VerificationConfig) {
		query["Pkcs7VerificationConfig"] = request.Pkcs7VerificationConfig
	}

	if !dara.IsNil(request.VerificationCondition) {
		query["VerificationCondition"] = request.VerificationCondition
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateApplicationFederatedCredential"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateApplicationFederatedCredentialResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates an application federated credential.
//
// @param request - UpdateApplicationFederatedCredentialRequest
//
// @return UpdateApplicationFederatedCredentialResponse
func (client *Client) UpdateApplicationFederatedCredential(request *UpdateApplicationFederatedCredentialRequest) (_result *UpdateApplicationFederatedCredentialResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateApplicationFederatedCredentialResponse{}
	_body, _err := client.UpdateApplicationFederatedCredentialWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the description of an application federated credential.
//
// @param request - UpdateApplicationFederatedCredentialDescriptionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateApplicationFederatedCredentialDescriptionResponse
func (client *Client) UpdateApplicationFederatedCredentialDescriptionWithOptions(request *UpdateApplicationFederatedCredentialDescriptionRequest, runtime *dara.RuntimeOptions) (_result *UpdateApplicationFederatedCredentialDescriptionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationFederatedCredentialId) {
		query["ApplicationFederatedCredentialId"] = request.ApplicationFederatedCredentialId
	}

	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateApplicationFederatedCredentialDescription"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateApplicationFederatedCredentialDescriptionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the description of an application federated credential.
//
// @param request - UpdateApplicationFederatedCredentialDescriptionRequest
//
// @return UpdateApplicationFederatedCredentialDescriptionResponse
func (client *Client) UpdateApplicationFederatedCredentialDescription(request *UpdateApplicationFederatedCredentialDescriptionRequest) (_result *UpdateApplicationFederatedCredentialDescriptionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateApplicationFederatedCredentialDescriptionResponse{}
	_body, _err := client.UpdateApplicationFederatedCredentialDescriptionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the basic information of an application.
//
// @param request - UpdateApplicationInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateApplicationInfoResponse
func (client *Client) UpdateApplicationInfoWithOptions(request *UpdateApplicationInfoRequest, runtime *dara.RuntimeOptions) (_result *UpdateApplicationInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.ApplicationName) {
		query["ApplicationName"] = request.ApplicationName
	}

	if !dara.IsNil(request.ApplicationOwner) {
		query["ApplicationOwner"] = request.ApplicationOwner
	}

	if !dara.IsNil(request.ApplicationVisibility) {
		query["ApplicationVisibility"] = request.ApplicationVisibility
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.CustomFields) {
		query["CustomFields"] = request.CustomFields
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.LogoUrl) {
		query["LogoUrl"] = request.LogoUrl
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateApplicationInfo"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateApplicationInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the basic information of an application.
//
// @param request - UpdateApplicationInfoRequest
//
// @return UpdateApplicationInfoResponse
func (client *Client) UpdateApplicationInfo(request *UpdateApplicationInfoRequest) (_result *UpdateApplicationInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateApplicationInfoResponse{}
	_body, _err := client.UpdateApplicationInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies an application role.
//
// @param request - UpdateApplicationRoleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateApplicationRoleResponse
func (client *Client) UpdateApplicationRoleWithOptions(request *UpdateApplicationRoleRequest, runtime *dara.RuntimeOptions) (_result *UpdateApplicationRoleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.ApplicationRoleId) {
		query["ApplicationRoleId"] = request.ApplicationRoleId
	}

	if !dara.IsNil(request.ApplicationRoleName) {
		query["ApplicationRoleName"] = request.ApplicationRoleName
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateApplicationRole"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateApplicationRoleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies an application role.
//
// @param request - UpdateApplicationRoleRequest
//
// @return UpdateApplicationRoleResponse
func (client *Client) UpdateApplicationRole(request *UpdateApplicationRoleRequest) (_result *UpdateApplicationRoleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateApplicationRoleResponse{}
	_body, _err := client.UpdateApplicationRoleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the description of an application role.
//
// @param request - UpdateApplicationRoleDescriptionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateApplicationRoleDescriptionResponse
func (client *Client) UpdateApplicationRoleDescriptionWithOptions(request *UpdateApplicationRoleDescriptionRequest, runtime *dara.RuntimeOptions) (_result *UpdateApplicationRoleDescriptionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.ApplicationRoleId) {
		query["ApplicationRoleId"] = request.ApplicationRoleId
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateApplicationRoleDescription"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateApplicationRoleDescriptionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the description of an application role.
//
// @param request - UpdateApplicationRoleDescriptionRequest
//
// @return UpdateApplicationRoleDescriptionResponse
func (client *Client) UpdateApplicationRoleDescription(request *UpdateApplicationRoleDescriptionRequest) (_result *UpdateApplicationRoleDescriptionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateApplicationRoleDescriptionResponse{}
	_body, _err := client.UpdateApplicationRoleDescriptionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the single sign-on (SSO) parameters of a template application.
//
// Description:
//
// Updates the single sign-on (SSO) parameters of an application template created in the marketplace.
//
// @param request - UpdateApplicationSsoFormParamsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateApplicationSsoFormParamsResponse
func (client *Client) UpdateApplicationSsoFormParamsWithOptions(request *UpdateApplicationSsoFormParamsRequest, runtime *dara.RuntimeOptions) (_result *UpdateApplicationSsoFormParamsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.ApplicationTemplateParams) {
		query["ApplicationTemplateParams"] = request.ApplicationTemplateParams
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateApplicationSsoFormParams"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateApplicationSsoFormParamsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the single sign-on (SSO) parameters of a template application.
//
// Description:
//
// Updates the single sign-on (SSO) parameters of an application template created in the marketplace.
//
// @param request - UpdateApplicationSsoFormParamsRequest
//
// @return UpdateApplicationSsoFormParamsResponse
func (client *Client) UpdateApplicationSsoFormParams(request *UpdateApplicationSsoFormParamsRequest) (_result *UpdateApplicationSsoFormParamsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateApplicationSsoFormParamsResponse{}
	_body, _err := client.UpdateApplicationSsoFormParamsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the expiration time of an application token.
//
// @param request - UpdateApplicationTokenExpirationTimeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateApplicationTokenExpirationTimeResponse
func (client *Client) UpdateApplicationTokenExpirationTimeWithOptions(request *UpdateApplicationTokenExpirationTimeRequest, runtime *dara.RuntimeOptions) (_result *UpdateApplicationTokenExpirationTimeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.ApplicationTokenId) {
		query["ApplicationTokenId"] = request.ApplicationTokenId
	}

	if !dara.IsNil(request.ExpirationTime) {
		query["ExpirationTime"] = request.ExpirationTime
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateApplicationTokenExpirationTime"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateApplicationTokenExpirationTimeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the expiration time of an application token.
//
// @param request - UpdateApplicationTokenExpirationTimeRequest
//
// @return UpdateApplicationTokenExpirationTimeResponse
func (client *Client) UpdateApplicationTokenExpirationTime(request *UpdateApplicationTokenExpirationTimeRequest) (_result *UpdateApplicationTokenExpirationTimeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateApplicationTokenExpirationTimeResponse{}
	_body, _err := client.UpdateApplicationTokenExpirationTimeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the basic information of an authorization rule.
//
// @param request - UpdateAuthorizationRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateAuthorizationRuleResponse
func (client *Client) UpdateAuthorizationRuleWithOptions(request *UpdateAuthorizationRuleRequest, runtime *dara.RuntimeOptions) (_result *UpdateAuthorizationRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AuthorizationResourceScope) {
		query["AuthorizationResourceScope"] = request.AuthorizationResourceScope
	}

	if !dara.IsNil(request.AuthorizationRuleId) {
		query["AuthorizationRuleId"] = request.AuthorizationRuleId
	}

	if !dara.IsNil(request.AuthorizationRuleName) {
		query["AuthorizationRuleName"] = request.AuthorizationRuleName
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateAuthorizationRule"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateAuthorizationRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the basic information of an authorization rule.
//
// @param request - UpdateAuthorizationRuleRequest
//
// @return UpdateAuthorizationRuleResponse
func (client *Client) UpdateAuthorizationRule(request *UpdateAuthorizationRuleRequest) (_result *UpdateAuthorizationRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateAuthorizationRuleResponse{}
	_body, _err := client.UpdateAuthorizationRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the relationship attributes between an authorization rule and an application.
//
// @param request - UpdateAuthorizationRuleApplicationAttachmentRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateAuthorizationRuleApplicationAttachmentResponse
func (client *Client) UpdateAuthorizationRuleApplicationAttachmentWithOptions(request *UpdateAuthorizationRuleApplicationAttachmentRequest, runtime *dara.RuntimeOptions) (_result *UpdateAuthorizationRuleApplicationAttachmentResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.AuthorizationRuleId) {
		query["AuthorizationRuleId"] = request.AuthorizationRuleId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ValidityPeriod) {
		query["ValidityPeriod"] = request.ValidityPeriod
	}

	if !dara.IsNil(request.ValidityType) {
		query["ValidityType"] = request.ValidityType
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateAuthorizationRuleApplicationAttachment"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateAuthorizationRuleApplicationAttachmentResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the relationship attributes between an authorization rule and an application.
//
// @param request - UpdateAuthorizationRuleApplicationAttachmentRequest
//
// @return UpdateAuthorizationRuleApplicationAttachmentResponse
func (client *Client) UpdateAuthorizationRuleApplicationAttachment(request *UpdateAuthorizationRuleApplicationAttachmentRequest) (_result *UpdateAuthorizationRuleApplicationAttachmentResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateAuthorizationRuleApplicationAttachmentResponse{}
	_body, _err := client.UpdateAuthorizationRuleApplicationAttachmentWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the description of an authorization rule.
//
// @param request - UpdateAuthorizationRuleDescriptionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateAuthorizationRuleDescriptionResponse
func (client *Client) UpdateAuthorizationRuleDescriptionWithOptions(request *UpdateAuthorizationRuleDescriptionRequest, runtime *dara.RuntimeOptions) (_result *UpdateAuthorizationRuleDescriptionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AuthorizationRuleId) {
		query["AuthorizationRuleId"] = request.AuthorizationRuleId
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateAuthorizationRuleDescription"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateAuthorizationRuleDescriptionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the description of an authorization rule.
//
// @param request - UpdateAuthorizationRuleDescriptionRequest
//
// @return UpdateAuthorizationRuleDescriptionResponse
func (client *Client) UpdateAuthorizationRuleDescription(request *UpdateAuthorizationRuleDescriptionRequest) (_result *UpdateAuthorizationRuleDescriptionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateAuthorizationRuleDescriptionResponse{}
	_body, _err := client.UpdateAuthorizationRuleDescriptionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the relationship properties between an authorization rule and a group.
//
// @param request - UpdateAuthorizationRuleGroupAttachmentRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateAuthorizationRuleGroupAttachmentResponse
func (client *Client) UpdateAuthorizationRuleGroupAttachmentWithOptions(request *UpdateAuthorizationRuleGroupAttachmentRequest, runtime *dara.RuntimeOptions) (_result *UpdateAuthorizationRuleGroupAttachmentResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AuthorizationRuleId) {
		query["AuthorizationRuleId"] = request.AuthorizationRuleId
	}

	if !dara.IsNil(request.GroupId) {
		query["GroupId"] = request.GroupId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ValidityPeriod) {
		query["ValidityPeriod"] = request.ValidityPeriod
	}

	if !dara.IsNil(request.ValidityType) {
		query["ValidityType"] = request.ValidityType
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateAuthorizationRuleGroupAttachment"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateAuthorizationRuleGroupAttachmentResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the relationship properties between an authorization rule and a group.
//
// @param request - UpdateAuthorizationRuleGroupAttachmentRequest
//
// @return UpdateAuthorizationRuleGroupAttachmentResponse
func (client *Client) UpdateAuthorizationRuleGroupAttachment(request *UpdateAuthorizationRuleGroupAttachmentRequest) (_result *UpdateAuthorizationRuleGroupAttachmentResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateAuthorizationRuleGroupAttachmentResponse{}
	_body, _err := client.UpdateAuthorizationRuleGroupAttachmentWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the relationship attributes between an authorization rule and an account.
//
// @param request - UpdateAuthorizationRuleUserAttachmentRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateAuthorizationRuleUserAttachmentResponse
func (client *Client) UpdateAuthorizationRuleUserAttachmentWithOptions(request *UpdateAuthorizationRuleUserAttachmentRequest, runtime *dara.RuntimeOptions) (_result *UpdateAuthorizationRuleUserAttachmentResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AuthorizationRuleId) {
		query["AuthorizationRuleId"] = request.AuthorizationRuleId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.UserId) {
		query["UserId"] = request.UserId
	}

	if !dara.IsNil(request.ValidityPeriod) {
		query["ValidityPeriod"] = request.ValidityPeriod
	}

	if !dara.IsNil(request.ValidityType) {
		query["ValidityType"] = request.ValidityType
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateAuthorizationRuleUserAttachment"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateAuthorizationRuleUserAttachmentResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the relationship attributes between an authorization rule and an account.
//
// @param request - UpdateAuthorizationRuleUserAttachmentRequest
//
// @return UpdateAuthorizationRuleUserAttachmentResponse
func (client *Client) UpdateAuthorizationRuleUserAttachment(request *UpdateAuthorizationRuleUserAttachmentRequest) (_result *UpdateAuthorizationRuleUserAttachmentResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateAuthorizationRuleUserAttachmentResponse{}
	_body, _err := client.UpdateAuthorizationRuleUserAttachmentWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the authorization server configuration.
//
// @param request - UpdateAuthorizationServerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateAuthorizationServerResponse
func (client *Client) UpdateAuthorizationServerWithOptions(request *UpdateAuthorizationServerRequest, runtime *dara.RuntimeOptions) (_result *UpdateAuthorizationServerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AuthorizationServerId) {
		query["AuthorizationServerId"] = request.AuthorizationServerId
	}

	if !dara.IsNil(request.AuthorizationServerName) {
		query["AuthorizationServerName"] = request.AuthorizationServerName
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.IssuerDomain) {
		query["IssuerDomain"] = request.IssuerDomain
	}

	if !dara.IsNil(request.IssuerMode) {
		query["IssuerMode"] = request.IssuerMode
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateAuthorizationServer"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateAuthorizationServerResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the authorization server configuration.
//
// @param request - UpdateAuthorizationServerRequest
//
// @return UpdateAuthorizationServerResponse
func (client *Client) UpdateAuthorizationServer(request *UpdateAuthorizationServerRequest) (_result *UpdateAuthorizationServerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateAuthorizationServerResponse{}
	_body, _err := client.UpdateAuthorizationServerWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// # Update the description of an authorization server
//
// @param request - UpdateAuthorizationServerDescriptionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateAuthorizationServerDescriptionResponse
func (client *Client) UpdateAuthorizationServerDescriptionWithOptions(request *UpdateAuthorizationServerDescriptionRequest, runtime *dara.RuntimeOptions) (_result *UpdateAuthorizationServerDescriptionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AuthorizationServerId) {
		query["AuthorizationServerId"] = request.AuthorizationServerId
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateAuthorizationServerDescription"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateAuthorizationServerDescriptionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// # Update the description of an authorization server
//
// @param request - UpdateAuthorizationServerDescriptionRequest
//
// @return UpdateAuthorizationServerDescriptionResponse
func (client *Client) UpdateAuthorizationServerDescription(request *UpdateAuthorizationServerDescriptionRequest) (_result *UpdateAuthorizationServerDescriptionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateAuthorizationServerDescriptionResponse{}
	_body, _err := client.UpdateAuthorizationServerDescriptionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates a brand.
//
// @param request - UpdateBrandRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateBrandResponse
func (client *Client) UpdateBrandWithOptions(request *UpdateBrandRequest, runtime *dara.RuntimeOptions) (_result *UpdateBrandResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BrandId) {
		query["BrandId"] = request.BrandId
	}

	if !dara.IsNil(request.BrandName) {
		query["BrandName"] = request.BrandName
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateBrand"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateBrandResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a brand.
//
// @param request - UpdateBrandRequest
//
// @return UpdateBrandResponse
func (client *Client) UpdateBrand(request *UpdateBrandRequest) (_result *UpdateBrandResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateBrandResponse{}
	_body, _err := client.UpdateBrandWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the basic information of a cloud account.
//
// @param request - UpdateCloudAccountRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateCloudAccountResponse
func (client *Client) UpdateCloudAccountWithOptions(request *UpdateCloudAccountRequest, runtime *dara.RuntimeOptions) (_result *UpdateCloudAccountResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.CloudAccountId) {
		query["CloudAccountId"] = request.CloudAccountId
	}

	if !dara.IsNil(request.CloudAccountName) {
		query["CloudAccountName"] = request.CloudAccountName
	}

	if !dara.IsNil(request.CloudAccountOwner) {
		query["CloudAccountOwner"] = request.CloudAccountOwner
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateCloudAccount"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateCloudAccountResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the basic information of a cloud account.
//
// @param request - UpdateCloudAccountRequest
//
// @return UpdateCloudAccountResponse
func (client *Client) UpdateCloudAccount(request *UpdateCloudAccountRequest) (_result *UpdateCloudAccountResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateCloudAccountResponse{}
	_body, _err := client.UpdateCloudAccountWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the description of a cloud account.
//
// @param request - UpdateCloudAccountDescriptionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateCloudAccountDescriptionResponse
func (client *Client) UpdateCloudAccountDescriptionWithOptions(request *UpdateCloudAccountDescriptionRequest, runtime *dara.RuntimeOptions) (_result *UpdateCloudAccountDescriptionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.CloudAccountId) {
		query["CloudAccountId"] = request.CloudAccountId
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateCloudAccountDescription"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateCloudAccountDescriptionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the description of a cloud account.
//
// @param request - UpdateCloudAccountDescriptionRequest
//
// @return UpdateCloudAccountDescriptionResponse
func (client *Client) UpdateCloudAccountDescription(request *UpdateCloudAccountDescriptionRequest) (_result *UpdateCloudAccountDescriptionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateCloudAccountDescriptionResponse{}
	_body, _err := client.UpdateCloudAccountDescriptionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the description of a cloud role.
//
// @param request - UpdateCloudAccountRoleDescriptionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateCloudAccountRoleDescriptionResponse
func (client *Client) UpdateCloudAccountRoleDescriptionWithOptions(request *UpdateCloudAccountRoleDescriptionRequest, runtime *dara.RuntimeOptions) (_result *UpdateCloudAccountRoleDescriptionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.CloudAccountId) {
		query["CloudAccountId"] = request.CloudAccountId
	}

	if !dara.IsNil(request.CloudAccountRoleId) {
		query["CloudAccountRoleId"] = request.CloudAccountRoleId
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateCloudAccountRoleDescription"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateCloudAccountRoleDescriptionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the description of a cloud role.
//
// @param request - UpdateCloudAccountRoleDescriptionRequest
//
// @return UpdateCloudAccountRoleDescriptionResponse
func (client *Client) UpdateCloudAccountRoleDescription(request *UpdateCloudAccountRoleDescriptionRequest) (_result *UpdateCloudAccountRoleDescriptionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateCloudAccountRoleDescriptionResponse{}
	_body, _err := client.UpdateCloudAccountRoleDescriptionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates a permission template.
//
// Description:
//
// Retrieves the list of application templates.
//
// @param request - UpdateCloudPermissionTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateCloudPermissionTemplateResponse
func (client *Client) UpdateCloudPermissionTemplateWithOptions(request *UpdateCloudPermissionTemplateRequest, runtime *dara.RuntimeOptions) (_result *UpdateCloudPermissionTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AllowRequest) {
		query["AllowRequest"] = request.AllowRequest
	}

	if !dara.IsNil(request.ApplicableScope) {
		query["ApplicableScope"] = request.ApplicableScope
	}

	if !dara.IsNil(request.ApprovalExemptStatus) {
		query["ApprovalExemptStatus"] = request.ApprovalExemptStatus
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.CloudAccountId) {
		query["CloudAccountId"] = request.CloudAccountId
	}

	if !dara.IsNil(request.CloudAccountResources) {
		query["CloudAccountResources"] = request.CloudAccountResources
	}

	if !dara.IsNil(request.CloudPermissionTemplateId) {
		query["CloudPermissionTemplateId"] = request.CloudPermissionTemplateId
	}

	if !dara.IsNil(request.CloudPermissionTemplateName) {
		query["CloudPermissionTemplateName"] = request.CloudPermissionTemplateName
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RoleMaxSessionDurationSeconds) {
		query["RoleMaxSessionDurationSeconds"] = request.RoleMaxSessionDurationSeconds
	}

	if !dara.IsNil(request.StsTokenDefaultDurationSeconds) {
		query["StsTokenDefaultDurationSeconds"] = request.StsTokenDefaultDurationSeconds
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateCloudPermissionTemplate"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateCloudPermissionTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a permission template.
//
// Description:
//
// Retrieves the list of application templates.
//
// @param request - UpdateCloudPermissionTemplateRequest
//
// @return UpdateCloudPermissionTemplateResponse
func (client *Client) UpdateCloudPermissionTemplate(request *UpdateCloudPermissionTemplateRequest) (_result *UpdateCloudPermissionTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateCloudPermissionTemplateResponse{}
	_body, _err := client.UpdateCloudPermissionTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates a conditional access policy.
//
// Description:
//
// Updates a conditional access policy.
//
// @param request - UpdateConditionalAccessPolicyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateConditionalAccessPolicyResponse
func (client *Client) UpdateConditionalAccessPolicyWithOptions(request *UpdateConditionalAccessPolicyRequest, runtime *dara.RuntimeOptions) (_result *UpdateConditionalAccessPolicyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.ConditionalAccessPolicyId) {
		query["ConditionalAccessPolicyId"] = request.ConditionalAccessPolicyId
	}

	if !dara.IsNil(request.ConditionalAccessPolicyName) {
		query["ConditionalAccessPolicyName"] = request.ConditionalAccessPolicyName
	}

	if !dara.IsNil(request.ConditionsConfig) {
		query["ConditionsConfig"] = request.ConditionsConfig
	}

	if !dara.IsNil(request.DecisionConfig) {
		query["DecisionConfig"] = request.DecisionConfig
	}

	if !dara.IsNil(request.DecisionType) {
		query["DecisionType"] = request.DecisionType
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Priority) {
		query["Priority"] = request.Priority
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateConditionalAccessPolicy"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateConditionalAccessPolicyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a conditional access policy.
//
// Description:
//
// Updates a conditional access policy.
//
// @param request - UpdateConditionalAccessPolicyRequest
//
// @return UpdateConditionalAccessPolicyResponse
func (client *Client) UpdateConditionalAccessPolicy(request *UpdateConditionalAccessPolicyRequest) (_result *UpdateConditionalAccessPolicyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateConditionalAccessPolicyResponse{}
	_body, _err := client.UpdateConditionalAccessPolicyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the description of a conditional access policy.
//
// Description:
//
// Updates the description of a conditional access policy.
//
// @param request - UpdateConditionalAccessPolicyDescriptionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateConditionalAccessPolicyDescriptionResponse
func (client *Client) UpdateConditionalAccessPolicyDescriptionWithOptions(request *UpdateConditionalAccessPolicyDescriptionRequest, runtime *dara.RuntimeOptions) (_result *UpdateConditionalAccessPolicyDescriptionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.ConditionalAccessPolicyId) {
		query["ConditionalAccessPolicyId"] = request.ConditionalAccessPolicyId
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateConditionalAccessPolicyDescription"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateConditionalAccessPolicyDescriptionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the description of a conditional access policy.
//
// Description:
//
// Updates the description of a conditional access policy.
//
// @param request - UpdateConditionalAccessPolicyDescriptionRequest
//
// @return UpdateConditionalAccessPolicyDescriptionResponse
func (client *Client) UpdateConditionalAccessPolicyDescription(request *UpdateConditionalAccessPolicyDescriptionRequest) (_result *UpdateConditionalAccessPolicyDescriptionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateConditionalAccessPolicyDescriptionResponse{}
	_body, _err := client.UpdateConditionalAccessPolicyDescriptionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the basic information of a credential.
//
// @param request - UpdateCredentialRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateCredentialResponse
func (client *Client) UpdateCredentialWithOptions(request *UpdateCredentialRequest, runtime *dara.RuntimeOptions) (_result *UpdateCredentialResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.CredentialContent) {
		query["CredentialContent"] = request.CredentialContent
	}

	if !dara.IsNil(request.CredentialId) {
		query["CredentialId"] = request.CredentialId
	}

	if !dara.IsNil(request.CredentialName) {
		query["CredentialName"] = request.CredentialName
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateCredential"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateCredentialResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the basic information of a credential.
//
// @param request - UpdateCredentialRequest
//
// @return UpdateCredentialResponse
func (client *Client) UpdateCredential(request *UpdateCredentialRequest) (_result *UpdateCredentialResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateCredentialResponse{}
	_body, _err := client.UpdateCredentialWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the description of a credential.
//
// @param request - UpdateCredentialDescriptionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateCredentialDescriptionResponse
func (client *Client) UpdateCredentialDescriptionWithOptions(request *UpdateCredentialDescriptionRequest, runtime *dara.RuntimeOptions) (_result *UpdateCredentialDescriptionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.CredentialId) {
		query["CredentialId"] = request.CredentialId
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateCredentialDescription"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateCredentialDescriptionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the description of a credential.
//
// @param request - UpdateCredentialDescriptionRequest
//
// @return UpdateCredentialDescriptionResponse
func (client *Client) UpdateCredentialDescription(request *UpdateCredentialDescriptionRequest) (_result *UpdateCredentialDescriptionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateCredentialDescriptionResponse{}
	_body, _err := client.UpdateCredentialDescriptionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates a credential provider.
//
// @param request - UpdateCredentialProviderRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateCredentialProviderResponse
func (client *Client) UpdateCredentialProviderWithOptions(request *UpdateCredentialProviderRequest, runtime *dara.RuntimeOptions) (_result *UpdateCredentialProviderResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.CredentialProviderConfig) {
		query["CredentialProviderConfig"] = request.CredentialProviderConfig
	}

	if !dara.IsNil(request.CredentialProviderId) {
		query["CredentialProviderId"] = request.CredentialProviderId
	}

	if !dara.IsNil(request.CredentialProviderName) {
		query["CredentialProviderName"] = request.CredentialProviderName
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateCredentialProvider"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateCredentialProviderResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a credential provider.
//
// @param request - UpdateCredentialProviderRequest
//
// @return UpdateCredentialProviderResponse
func (client *Client) UpdateCredentialProvider(request *UpdateCredentialProviderRequest) (_result *UpdateCredentialProviderResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateCredentialProviderResponse{}
	_body, _err := client.UpdateCredentialProviderWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the description of a credential provider.
//
// @param request - UpdateCredentialProviderDescriptionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateCredentialProviderDescriptionResponse
func (client *Client) UpdateCredentialProviderDescriptionWithOptions(request *UpdateCredentialProviderDescriptionRequest, runtime *dara.RuntimeOptions) (_result *UpdateCredentialProviderDescriptionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CredentialProviderId) {
		query["CredentialProviderId"] = request.CredentialProviderId
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateCredentialProviderDescription"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateCredentialProviderDescriptionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the description of a credential provider.
//
// @param request - UpdateCredentialProviderDescriptionRequest
//
// @return UpdateCredentialProviderDescriptionResponse
func (client *Client) UpdateCredentialProviderDescription(request *UpdateCredentialProviderDescriptionRequest) (_result *UpdateCredentialProviderDescriptionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateCredentialProviderDescriptionResponse{}
	_body, _err := client.UpdateCredentialProviderDescriptionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates custom terms.
//
// @param request - UpdateCustomPrivacyPolicyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateCustomPrivacyPolicyResponse
func (client *Client) UpdateCustomPrivacyPolicyWithOptions(request *UpdateCustomPrivacyPolicyRequest, runtime *dara.RuntimeOptions) (_result *UpdateCustomPrivacyPolicyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CustomPrivacyPolicyContents) {
		query["CustomPrivacyPolicyContents"] = request.CustomPrivacyPolicyContents
	}

	if !dara.IsNil(request.CustomPrivacyPolicyId) {
		query["CustomPrivacyPolicyId"] = request.CustomPrivacyPolicyId
	}

	if !dara.IsNil(request.CustomPrivacyPolicyName) {
		query["CustomPrivacyPolicyName"] = request.CustomPrivacyPolicyName
	}

	if !dara.IsNil(request.DefaultLanguageCode) {
		query["DefaultLanguageCode"] = request.DefaultLanguageCode
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.UserConsentType) {
		query["UserConsentType"] = request.UserConsentType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateCustomPrivacyPolicy"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateCustomPrivacyPolicyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates custom terms.
//
// @param request - UpdateCustomPrivacyPolicyRequest
//
// @return UpdateCustomPrivacyPolicyResponse
func (client *Client) UpdateCustomPrivacyPolicy(request *UpdateCustomPrivacyPolicyRequest) (_result *UpdateCustomPrivacyPolicyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateCustomPrivacyPolicyResponse{}
	_body, _err := client.UpdateCustomPrivacyPolicyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the brand associated with a domain name.
//
// @param request - UpdateDomainBrandRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateDomainBrandResponse
func (client *Client) UpdateDomainBrandWithOptions(request *UpdateDomainBrandRequest, runtime *dara.RuntimeOptions) (_result *UpdateDomainBrandResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BrandId) {
		query["BrandId"] = request.BrandId
	}

	if !dara.IsNil(request.DomainId) {
		query["DomainId"] = request.DomainId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateDomainBrand"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateDomainBrandResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the brand associated with a domain name.
//
// @param request - UpdateDomainBrandRequest
//
// @return UpdateDomainBrandResponse
func (client *Client) UpdateDomainBrand(request *UpdateDomainBrandRequest) (_result *UpdateDomainBrandResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateDomainBrandResponse{}
	_body, _err := client.UpdateDomainBrandWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the ICP filing number of a domain name.
//
// @param request - UpdateDomainIcpNumberRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateDomainIcpNumberResponse
func (client *Client) UpdateDomainIcpNumberWithOptions(request *UpdateDomainIcpNumberRequest, runtime *dara.RuntimeOptions) (_result *UpdateDomainIcpNumberResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DomainId) {
		query["DomainId"] = request.DomainId
	}

	if !dara.IsNil(request.IcpNumber) {
		query["IcpNumber"] = request.IcpNumber
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateDomainIcpNumber"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateDomainIcpNumberResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the ICP filing number of a domain name.
//
// @param request - UpdateDomainIcpNumberRequest
//
// @return UpdateDomainIcpNumberResponse
func (client *Client) UpdateDomainIcpNumber(request *UpdateDomainIcpNumberRequest) (_result *UpdateDomainIcpNumberResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateDomainIcpNumberResponse{}
	_body, _err := client.UpdateDomainIcpNumberWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates a federated trust source.
//
// @param request - UpdateFederatedCredentialProviderRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateFederatedCredentialProviderResponse
func (client *Client) UpdateFederatedCredentialProviderWithOptions(request *UpdateFederatedCredentialProviderRequest, runtime *dara.RuntimeOptions) (_result *UpdateFederatedCredentialProviderResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FederatedCredentialProviderId) {
		query["FederatedCredentialProviderId"] = request.FederatedCredentialProviderId
	}

	if !dara.IsNil(request.FederatedCredentialProviderName) {
		query["FederatedCredentialProviderName"] = request.FederatedCredentialProviderName
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NetworkAccessEndpointId) {
		query["NetworkAccessEndpointId"] = request.NetworkAccessEndpointId
	}

	if !dara.IsNil(request.OidcProviderConfig) {
		query["OidcProviderConfig"] = request.OidcProviderConfig
	}

	if !dara.IsNil(request.Pkcs7ProviderConfig) {
		query["Pkcs7ProviderConfig"] = request.Pkcs7ProviderConfig
	}

	if !dara.IsNil(request.PrivateCaProviderConfig) {
		query["PrivateCaProviderConfig"] = request.PrivateCaProviderConfig
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateFederatedCredentialProvider"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateFederatedCredentialProviderResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a federated trust source.
//
// @param request - UpdateFederatedCredentialProviderRequest
//
// @return UpdateFederatedCredentialProviderResponse
func (client *Client) UpdateFederatedCredentialProvider(request *UpdateFederatedCredentialProviderRequest) (_result *UpdateFederatedCredentialProviderResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateFederatedCredentialProviderResponse{}
	_body, _err := client.UpdateFederatedCredentialProviderWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the description of a federated trust source.
//
// @param request - UpdateFederatedCredentialProviderDescriptionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateFederatedCredentialProviderDescriptionResponse
func (client *Client) UpdateFederatedCredentialProviderDescriptionWithOptions(request *UpdateFederatedCredentialProviderDescriptionRequest, runtime *dara.RuntimeOptions) (_result *UpdateFederatedCredentialProviderDescriptionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.FederatedCredentialProviderId) {
		query["FederatedCredentialProviderId"] = request.FederatedCredentialProviderId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateFederatedCredentialProviderDescription"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateFederatedCredentialProviderDescriptionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the description of a federated trust source.
//
// @param request - UpdateFederatedCredentialProviderDescriptionRequest
//
// @return UpdateFederatedCredentialProviderDescriptionResponse
func (client *Client) UpdateFederatedCredentialProviderDescription(request *UpdateFederatedCredentialProviderDescriptionRequest) (_result *UpdateFederatedCredentialProviderDescriptionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateFederatedCredentialProviderDescriptionResponse{}
	_body, _err := client.UpdateFederatedCredentialProviderDescriptionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the information about an account group in Identity as a Service (IDaaS) Employee Identity and Access Management (EIAM). If the information is empty, the information is not updated by default.
//
// @param request - UpdateGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateGroupResponse
func (client *Client) UpdateGroupWithOptions(request *UpdateGroupRequest, runtime *dara.RuntimeOptions) (_result *UpdateGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GroupExternalId) {
		query["GroupExternalId"] = request.GroupExternalId
	}

	if !dara.IsNil(request.GroupId) {
		query["GroupId"] = request.GroupId
	}

	if !dara.IsNil(request.GroupName) {
		query["GroupName"] = request.GroupName
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateGroup"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the information about an account group in Identity as a Service (IDaaS) Employee Identity and Access Management (EIAM). If the information is empty, the information is not updated by default.
//
// @param request - UpdateGroupRequest
//
// @return UpdateGroupResponse
func (client *Client) UpdateGroup(request *UpdateGroupRequest) (_result *UpdateGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateGroupResponse{}
	_body, _err := client.UpdateGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the description of an Identity as a Service (IDaaS) Employee Identity and Access Management (EIAM) account group.
//
// @param request - UpdateGroupDescriptionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateGroupDescriptionResponse
func (client *Client) UpdateGroupDescriptionWithOptions(request *UpdateGroupDescriptionRequest, runtime *dara.RuntimeOptions) (_result *UpdateGroupDescriptionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.GroupId) {
		query["GroupId"] = request.GroupId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateGroupDescription"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateGroupDescriptionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the description of an Identity as a Service (IDaaS) Employee Identity and Access Management (EIAM) account group.
//
// @param request - UpdateGroupDescriptionRequest
//
// @return UpdateGroupDescriptionResponse
func (client *Client) UpdateGroupDescription(request *UpdateGroupDescriptionRequest) (_result *UpdateGroupDescriptionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateGroupDescriptionResponse{}
	_body, _err := client.UpdateGroupDescriptionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the basic configuration information of an identity provider.
//
// @param request - UpdateIdentityProviderRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateIdentityProviderResponse
func (client *Client) UpdateIdentityProviderWithOptions(request *UpdateIdentityProviderRequest, runtime *dara.RuntimeOptions) (_result *UpdateIdentityProviderResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.DingtalkAppConfig) {
		query["DingtalkAppConfig"] = request.DingtalkAppConfig
	}

	if !dara.IsNil(request.IdentityProviderId) {
		query["IdentityProviderId"] = request.IdentityProviderId
	}

	if !dara.IsNil(request.IdentityProviderName) {
		query["IdentityProviderName"] = request.IdentityProviderName
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.LarkConfig) {
		query["LarkConfig"] = request.LarkConfig
	}

	if !dara.IsNil(request.LdapConfig) {
		query["LdapConfig"] = request.LdapConfig
	}

	if !dara.IsNil(request.LogoUrl) {
		query["LogoUrl"] = request.LogoUrl
	}

	if !dara.IsNil(request.NetworkAccessEndpointId) {
		query["NetworkAccessEndpointId"] = request.NetworkAccessEndpointId
	}

	if !dara.IsNil(request.OidcConfig) {
		query["OidcConfig"] = request.OidcConfig
	}

	if !dara.IsNil(request.SamlConfig) {
		query["SamlConfig"] = request.SamlConfig
	}

	if !dara.IsNil(request.WeComConfig) {
		query["WeComConfig"] = request.WeComConfig
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateIdentityProvider"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateIdentityProviderResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the basic configuration information of an identity provider.
//
// @param request - UpdateIdentityProviderRequest
//
// @return UpdateIdentityProviderResponse
func (client *Client) UpdateIdentityProvider(request *UpdateIdentityProviderRequest) (_result *UpdateIdentityProviderResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateIdentityProviderResponse{}
	_body, _err := client.UpdateIdentityProviderWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the description of a specified EIAM instance.
//
// @param request - UpdateInstanceDescriptionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateInstanceDescriptionResponse
func (client *Client) UpdateInstanceDescriptionWithOptions(request *UpdateInstanceDescriptionRequest, runtime *dara.RuntimeOptions) (_result *UpdateInstanceDescriptionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateInstanceDescription"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateInstanceDescriptionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the description of a specified EIAM instance.
//
// @param request - UpdateInstanceDescriptionRequest
//
// @return UpdateInstanceDescriptionResponse
func (client *Client) UpdateInstanceDescription(request *UpdateInstanceDescriptionRequest) (_result *UpdateInstanceDescriptionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateInstanceDescriptionResponse{}
	_body, _err := client.UpdateInstanceDescriptionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the name of a dedicated network access endpoint.
//
// @param request - UpdateNetworkAccessEndpointNameRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateNetworkAccessEndpointNameResponse
func (client *Client) UpdateNetworkAccessEndpointNameWithOptions(request *UpdateNetworkAccessEndpointNameRequest, runtime *dara.RuntimeOptions) (_result *UpdateNetworkAccessEndpointNameResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NetworkAccessEndpointId) {
		query["NetworkAccessEndpointId"] = request.NetworkAccessEndpointId
	}

	if !dara.IsNil(request.NetworkAccessEndpointName) {
		query["NetworkAccessEndpointName"] = request.NetworkAccessEndpointName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateNetworkAccessEndpointName"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateNetworkAccessEndpointNameResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the name of a dedicated network access endpoint.
//
// @param request - UpdateNetworkAccessEndpointNameRequest
//
// @return UpdateNetworkAccessEndpointNameResponse
func (client *Client) UpdateNetworkAccessEndpointName(request *UpdateNetworkAccessEndpointNameRequest) (_result *UpdateNetworkAccessEndpointNameResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateNetworkAccessEndpointNameResponse{}
	_body, _err := client.UpdateNetworkAccessEndpointNameWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates a network zone object.
//
// @param request - UpdateNetworkZoneRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateNetworkZoneResponse
func (client *Client) UpdateNetworkZoneWithOptions(request *UpdateNetworkZoneRequest, runtime *dara.RuntimeOptions) (_result *UpdateNetworkZoneResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Ipv4Cidrs) {
		query["Ipv4Cidrs"] = request.Ipv4Cidrs
	}

	if !dara.IsNil(request.Ipv6Cidrs) {
		query["Ipv6Cidrs"] = request.Ipv6Cidrs
	}

	if !dara.IsNil(request.NetworkZoneId) {
		query["NetworkZoneId"] = request.NetworkZoneId
	}

	if !dara.IsNil(request.NetworkZoneName) {
		query["NetworkZoneName"] = request.NetworkZoneName
	}

	if !dara.IsNil(request.VpcId) {
		query["VpcId"] = request.VpcId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateNetworkZone"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateNetworkZoneResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a network zone object.
//
// @param request - UpdateNetworkZoneRequest
//
// @return UpdateNetworkZoneResponse
func (client *Client) UpdateNetworkZone(request *UpdateNetworkZoneRequest) (_result *UpdateNetworkZoneResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateNetworkZoneResponse{}
	_body, _err := client.UpdateNetworkZoneWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the description of a network zone object.
//
// @param request - UpdateNetworkZoneDescriptionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateNetworkZoneDescriptionResponse
func (client *Client) UpdateNetworkZoneDescriptionWithOptions(request *UpdateNetworkZoneDescriptionRequest, runtime *dara.RuntimeOptions) (_result *UpdateNetworkZoneDescriptionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NetworkZoneId) {
		query["NetworkZoneId"] = request.NetworkZoneId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateNetworkZoneDescription"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateNetworkZoneDescriptionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the description of a network zone object.
//
// @param request - UpdateNetworkZoneDescriptionRequest
//
// @return UpdateNetworkZoneDescriptionResponse
func (client *Client) UpdateNetworkZoneDescription(request *UpdateNetworkZoneDescriptionRequest) (_result *UpdateNetworkZoneDescriptionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateNetworkZoneDescriptionResponse{}
	_body, _err := client.UpdateNetworkZoneDescriptionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the basic information about an Employee Identity and Access Management (EIAM) organization. The basic information about the organization is not updated by default if no parameter is specified.
//
// @param request - UpdateOrganizationalUnitRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateOrganizationalUnitResponse
func (client *Client) UpdateOrganizationalUnitWithOptions(request *UpdateOrganizationalUnitRequest, runtime *dara.RuntimeOptions) (_result *UpdateOrganizationalUnitResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.OrganizationalUnitId) {
		query["OrganizationalUnitId"] = request.OrganizationalUnitId
	}

	if !dara.IsNil(request.OrganizationalUnitName) {
		query["OrganizationalUnitName"] = request.OrganizationalUnitName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateOrganizationalUnit"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateOrganizationalUnitResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the basic information about an Employee Identity and Access Management (EIAM) organization. The basic information about the organization is not updated by default if no parameter is specified.
//
// @param request - UpdateOrganizationalUnitRequest
//
// @return UpdateOrganizationalUnitResponse
func (client *Client) UpdateOrganizationalUnit(request *UpdateOrganizationalUnitRequest) (_result *UpdateOrganizationalUnitResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateOrganizationalUnitResponse{}
	_body, _err := client.UpdateOrganizationalUnitWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the description of an Employee Identity and Access Management (EIAM) organization.
//
// @param request - UpdateOrganizationalUnitDescriptionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateOrganizationalUnitDescriptionResponse
func (client *Client) UpdateOrganizationalUnitDescriptionWithOptions(request *UpdateOrganizationalUnitDescriptionRequest, runtime *dara.RuntimeOptions) (_result *UpdateOrganizationalUnitDescriptionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.OrganizationalUnitId) {
		query["OrganizationalUnitId"] = request.OrganizationalUnitId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateOrganizationalUnitDescription"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateOrganizationalUnitDescriptionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the description of an Employee Identity and Access Management (EIAM) organization.
//
// @param request - UpdateOrganizationalUnitDescriptionRequest
//
// @return UpdateOrganizationalUnitDescriptionResponse
func (client *Client) UpdateOrganizationalUnitDescription(request *UpdateOrganizationalUnitDescriptionRequest) (_result *UpdateOrganizationalUnitDescriptionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateOrganizationalUnitDescriptionResponse{}
	_body, _err := client.UpdateOrganizationalUnitDescriptionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the parent organization ID of an organization in Identity as a Service (IDaaS) Employee Identity and Access Management (EIAM). In this case, the organization is moved from a parent node to a new node.
//
// @param request - UpdateOrganizationalUnitParentIdRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateOrganizationalUnitParentIdResponse
func (client *Client) UpdateOrganizationalUnitParentIdWithOptions(request *UpdateOrganizationalUnitParentIdRequest, runtime *dara.RuntimeOptions) (_result *UpdateOrganizationalUnitParentIdResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.OrganizationalUnitId) {
		query["OrganizationalUnitId"] = request.OrganizationalUnitId
	}

	if !dara.IsNil(request.ParentId) {
		query["ParentId"] = request.ParentId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateOrganizationalUnitParentId"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateOrganizationalUnitParentIdResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the parent organization ID of an organization in Identity as a Service (IDaaS) Employee Identity and Access Management (EIAM). In this case, the organization is moved from a parent node to a new node.
//
// @param request - UpdateOrganizationalUnitParentIdRequest
//
// @return UpdateOrganizationalUnitParentIdResponse
func (client *Client) UpdateOrganizationalUnitParentId(request *UpdateOrganizationalUnitParentIdRequest) (_result *UpdateOrganizationalUnitParentIdResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateOrganizationalUnitParentIdResponse{}
	_body, _err := client.UpdateOrganizationalUnitParentIdWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the scope permissions of a specified resource server.
//
// @param request - UpdateResourceServerScopeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateResourceServerScopeResponse
func (client *Client) UpdateResourceServerScopeWithOptions(request *UpdateResourceServerScopeRequest, runtime *dara.RuntimeOptions) (_result *UpdateResourceServerScopeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ResourceServerScopeId) {
		query["ResourceServerScopeId"] = request.ResourceServerScopeId
	}

	if !dara.IsNil(request.ResourceServerScopeName) {
		query["ResourceServerScopeName"] = request.ResourceServerScopeName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateResourceServerScope"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateResourceServerScopeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the scope permissions of a specified resource server.
//
// @param request - UpdateResourceServerScopeRequest
//
// @return UpdateResourceServerScopeResponse
func (client *Client) UpdateResourceServerScope(request *UpdateResourceServerScopeRequest) (_result *UpdateResourceServerScopeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateResourceServerScopeResponse{}
	_body, _err := client.UpdateResourceServerScopeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates a trusted origin in a specified EIAM instance.
//
// Description:
//
// Updates a trusted origin in a specified EIAM instance.
//
// @param request - UpdateTrustedOriginRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateTrustedOriginResponse
func (client *Client) UpdateTrustedOriginWithOptions(request *UpdateTrustedOriginRequest, runtime *dara.RuntimeOptions) (_result *UpdateTrustedOriginResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.TrustOriginName) {
		query["TrustOriginName"] = request.TrustOriginName
	}

	if !dara.IsNil(request.TrustedOriginId) {
		query["TrustedOriginId"] = request.TrustedOriginId
	}

	if !dara.IsNil(request.TrustedOriginScene) {
		query["TrustedOriginScene"] = request.TrustedOriginScene
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateTrustedOrigin"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateTrustedOriginResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a trusted origin in a specified EIAM instance.
//
// Description:
//
// Updates a trusted origin in a specified EIAM instance.
//
// @param request - UpdateTrustedOriginRequest
//
// @return UpdateTrustedOriginResponse
func (client *Client) UpdateTrustedOrigin(request *UpdateTrustedOriginRequest) (_result *UpdateTrustedOriginResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateTrustedOriginResponse{}
	_body, _err := client.UpdateTrustedOriginWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the basic information of an EIAM account.
//
// @param request - UpdateUserRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateUserResponse
func (client *Client) UpdateUserWithOptions(request *UpdateUserRequest, runtime *dara.RuntimeOptions) (_result *UpdateUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CustomFields) {
		query["CustomFields"] = request.CustomFields
	}

	if !dara.IsNil(request.DisplayName) {
		query["DisplayName"] = request.DisplayName
	}

	if !dara.IsNil(request.Email) {
		query["Email"] = request.Email
	}

	if !dara.IsNil(request.EmailVerified) {
		query["EmailVerified"] = request.EmailVerified
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.PhoneNumber) {
		query["PhoneNumber"] = request.PhoneNumber
	}

	if !dara.IsNil(request.PhoneNumberVerified) {
		query["PhoneNumberVerified"] = request.PhoneNumberVerified
	}

	if !dara.IsNil(request.PhoneRegion) {
		query["PhoneRegion"] = request.PhoneRegion
	}

	if !dara.IsNil(request.UserId) {
		query["UserId"] = request.UserId
	}

	if !dara.IsNil(request.Username) {
		query["Username"] = request.Username
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateUser"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateUserResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the basic information of an EIAM account.
//
// @param request - UpdateUserRequest
//
// @return UpdateUserResponse
func (client *Client) UpdateUser(request *UpdateUserRequest) (_result *UpdateUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateUserResponse{}
	_body, _err := client.UpdateUserWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates a user\\"s description.
//
// @param request - UpdateUserDescriptionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateUserDescriptionResponse
func (client *Client) UpdateUserDescriptionWithOptions(request *UpdateUserDescriptionRequest, runtime *dara.RuntimeOptions) (_result *UpdateUserDescriptionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.UserId) {
		query["UserId"] = request.UserId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateUserDescription"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateUserDescriptionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a user\\"s description.
//
// @param request - UpdateUserDescriptionRequest
//
// @return UpdateUserDescriptionResponse
func (client *Client) UpdateUserDescription(request *UpdateUserDescriptionRequest) (_result *UpdateUserDescriptionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateUserDescriptionResponse{}
	_body, _err := client.UpdateUserDescriptionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the password of a specified EIAM account. The password must comply with the password policy configured in the console.
//
// @param request - UpdateUserPasswordRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateUserPasswordResponse
func (client *Client) UpdateUserPasswordWithOptions(request *UpdateUserPasswordRequest, runtime *dara.RuntimeOptions) (_result *UpdateUserPasswordResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Password) {
		query["Password"] = request.Password
	}

	if !dara.IsNil(request.PasswordForcedUpdateStatus) {
		query["PasswordForcedUpdateStatus"] = request.PasswordForcedUpdateStatus
	}

	if !dara.IsNil(request.UserId) {
		query["UserId"] = request.UserId
	}

	if !dara.IsNil(request.UserNotificationChannels) {
		query["UserNotificationChannels"] = request.UserNotificationChannels
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateUserPassword"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateUserPasswordResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the password of a specified EIAM account. The password must comply with the password policy configured in the console.
//
// @param request - UpdateUserPasswordRequest
//
// @return UpdateUserPasswordResponse
func (client *Client) UpdateUserPassword(request *UpdateUserPasswordRequest) (_result *UpdateUserPasswordResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateUserPasswordResponse{}
	_body, _err := client.UpdateUserPasswordWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}
