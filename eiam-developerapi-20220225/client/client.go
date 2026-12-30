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
	client.ProductId = dara.String("Eiam-developerapi")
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
	client.Endpoint, _err = client.GetEndpoint(dara.String("eiam-developerapi"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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
// Adds an EIAM account to multiple EIAM organizations as subordinate organizations. If the account already belongs to the specified organizations, no update is performed.
//
// @param request - AddUserToOrganizationalUnitsRequest
//
// @param headers - AddUserToOrganizationalUnitsHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddUserToOrganizationalUnitsResponse
func (client *Client) AddUserToOrganizationalUnitsWithOptions(instanceId *string, applicationId *string, userId *string, request *AddUserToOrganizationalUnitsRequest, headers *AddUserToOrganizationalUnitsHeaders, runtime *dara.RuntimeOptions) (_result *AddUserToOrganizationalUnitsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.OrganizationalUnitIds) {
		body["organizationalUnitIds"] = request.OrganizationalUnitIds
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddUserToOrganizationalUnits"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/" + dara.PercentEncode(dara.StringValue(applicationId)) + "/users/" + dara.PercentEncode(dara.StringValue(userId)) + "/actions/addUserToOrganizationalUnits"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("none"),
	}
	_result = &AddUserToOrganizationalUnitsResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds an EIAM account to multiple EIAM organizations as subordinate organizations. If the account already belongs to the specified organizations, no update is performed.
//
// @param request - AddUserToOrganizationalUnitsRequest
//
// @return AddUserToOrganizationalUnitsResponse
func (client *Client) AddUserToOrganizationalUnits(instanceId *string, applicationId *string, userId *string, request *AddUserToOrganizationalUnitsRequest) (_result *AddUserToOrganizationalUnitsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &AddUserToOrganizationalUnitsHeaders{}
	_result = &AddUserToOrganizationalUnitsResponse{}
	_body, _err := client.AddUserToOrganizationalUnitsWithOptions(instanceId, applicationId, userId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Adds multiple EIAM accounts to an EIAM group. If an account already belongs to the group, no update is performed.
//
// @param request - AddUsersToGroupRequest
//
// @param headers - AddUsersToGroupHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddUsersToGroupResponse
func (client *Client) AddUsersToGroupWithOptions(instanceId *string, applicationId *string, groupId *string, request *AddUsersToGroupRequest, headers *AddUsersToGroupHeaders, runtime *dara.RuntimeOptions) (_result *AddUsersToGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.UserIds) {
		body["userIds"] = request.UserIds
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddUsersToGroup"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/" + dara.PercentEncode(dara.StringValue(applicationId)) + "/groups/" + dara.PercentEncode(dara.StringValue(groupId)) + "/actions/addUsersToGroup"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("none"),
	}
	_result = &AddUsersToGroupResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds multiple EIAM accounts to an EIAM group. If an account already belongs to the group, no update is performed.
//
// @param request - AddUsersToGroupRequest
//
// @return AddUsersToGroupResponse
func (client *Client) AddUsersToGroup(instanceId *string, applicationId *string, groupId *string, request *AddUsersToGroupRequest) (_result *AddUsersToGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &AddUsersToGroupHeaders{}
	_result = &AddUsersToGroupResponse{}
	_body, _err := client.AddUsersToGroupWithOptions(instanceId, applicationId, groupId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a group.
//
// @param request - CreateGroupRequest
//
// @param headers - CreateGroupHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateGroupResponse
func (client *Client) CreateGroupWithOptions(instanceId *string, applicationId *string, request *CreateGroupRequest, headers *CreateGroupHeaders, runtime *dara.RuntimeOptions) (_result *CreateGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.GroupExternalId) {
		body["groupExternalId"] = request.GroupExternalId
	}

	if !dara.IsNil(request.GroupName) {
		body["groupName"] = request.GroupName
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateGroup"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/" + dara.PercentEncode(dara.StringValue(applicationId)) + "/groups"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateGroupResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a group.
//
// @param request - CreateGroupRequest
//
// @return CreateGroupResponse
func (client *Client) CreateGroup(instanceId *string, applicationId *string, request *CreateGroupRequest) (_result *CreateGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &CreateGroupHeaders{}
	_result = &CreateGroupResponse{}
	_body, _err := client.CreateGroupWithOptions(instanceId, applicationId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an organizational unit under a specified organization.
//
// @param request - CreateOrganizationalUnitRequest
//
// @param headers - CreateOrganizationalUnitHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateOrganizationalUnitResponse
func (client *Client) CreateOrganizationalUnitWithOptions(instanceId *string, applicationId *string, request *CreateOrganizationalUnitRequest, headers *CreateOrganizationalUnitHeaders, runtime *dara.RuntimeOptions) (_result *CreateOrganizationalUnitResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.OrganizationalUnitExternalId) {
		body["organizationalUnitExternalId"] = request.OrganizationalUnitExternalId
	}

	if !dara.IsNil(request.OrganizationalUnitName) {
		body["organizationalUnitName"] = request.OrganizationalUnitName
	}

	if !dara.IsNil(request.ParentId) {
		body["parentId"] = request.ParentId
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateOrganizationalUnit"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/" + dara.PercentEncode(dara.StringValue(applicationId)) + "/organizationalUnits"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateOrganizationalUnitResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an organizational unit under a specified organization.
//
// @param request - CreateOrganizationalUnitRequest
//
// @return CreateOrganizationalUnitResponse
func (client *Client) CreateOrganizationalUnit(instanceId *string, applicationId *string, request *CreateOrganizationalUnitRequest) (_result *CreateOrganizationalUnitResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &CreateOrganizationalUnitHeaders{}
	_result = &CreateOrganizationalUnitResponse{}
	_body, _err := client.CreateOrganizationalUnitWithOptions(instanceId, applicationId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an EIAM account in a specified organization.
//
// @param request - CreateUserRequest
//
// @param headers - CreateUserHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateUserResponse
func (client *Client) CreateUserWithOptions(instanceId *string, applicationId *string, request *CreateUserRequest, headers *CreateUserHeaders, runtime *dara.RuntimeOptions) (_result *CreateUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.CustomFields) {
		body["customFields"] = request.CustomFields
	}

	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DisplayName) {
		body["displayName"] = request.DisplayName
	}

	if !dara.IsNil(request.Email) {
		body["email"] = request.Email
	}

	if !dara.IsNil(request.EmailVerified) {
		body["emailVerified"] = request.EmailVerified
	}

	if !dara.IsNil(request.Password) {
		body["password"] = request.Password
	}

	if !dara.IsNil(request.PasswordInitializationConfig) {
		body["passwordInitializationConfig"] = request.PasswordInitializationConfig
	}

	if !dara.IsNil(request.PhoneNumber) {
		body["phoneNumber"] = request.PhoneNumber
	}

	if !dara.IsNil(request.PhoneNumberVerified) {
		body["phoneNumberVerified"] = request.PhoneNumberVerified
	}

	if !dara.IsNil(request.PhoneRegion) {
		body["phoneRegion"] = request.PhoneRegion
	}

	if !dara.IsNil(request.PrimaryOrganizationalUnitId) {
		body["primaryOrganizationalUnitId"] = request.PrimaryOrganizationalUnitId
	}

	if !dara.IsNil(request.UserExternalId) {
		body["userExternalId"] = request.UserExternalId
	}

	if !dara.IsNil(request.Username) {
		body["username"] = request.Username
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateUser"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/" + dara.PercentEncode(dara.StringValue(applicationId)) + "/users"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateUserResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an EIAM account in a specified organization.
//
// @param request - CreateUserRequest
//
// @return CreateUserResponse
func (client *Client) CreateUser(instanceId *string, applicationId *string, request *CreateUserRequest) (_result *CreateUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &CreateUserHeaders{}
	_result = &CreateUserResponse{}
	_body, _err := client.CreateUserWithOptions(instanceId, applicationId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an account-specific credential.
//
// Description:
//
// This API uses an access token issued by IDaaS for authentication and authorization.
//
// Ensure that the access token has the permission to manage static credentials for the built-in Privileged Access Management (PAM) application in IDaaS.
//
// > The corresponding scope is `urn:cloud:idaas:pam|credential:manage`.
//
// @param request - CreateUserExclusiveCredentialRequest
//
// @param headers - CreateUserExclusiveCredentialHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateUserExclusiveCredentialResponse
func (client *Client) CreateUserExclusiveCredentialWithOptions(instanceId *string, request *CreateUserExclusiveCredentialRequest, headers *CreateUserExclusiveCredentialHeaders, runtime *dara.RuntimeOptions) (_result *CreateUserExclusiveCredentialResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.CredentialContent) {
		body["credentialContent"] = request.CredentialContent
	}

	if !dara.IsNil(request.CredentialExternalId) {
		body["credentialExternalId"] = request.CredentialExternalId
	}

	if !dara.IsNil(request.CredentialIdentifier) {
		body["credentialIdentifier"] = request.CredentialIdentifier
	}

	if !dara.IsNil(request.CredentialName) {
		body["credentialName"] = request.CredentialName
	}

	if !dara.IsNil(request.CredentialScenarioLabel) {
		body["credentialScenarioLabel"] = request.CredentialScenarioLabel
	}

	if !dara.IsNil(request.CredentialType) {
		body["credentialType"] = request.CredentialType
	}

	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.ReturnCiphertext) {
		body["returnCiphertext"] = request.ReturnCiphertext
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateUserExclusiveCredential"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/credentials/_/actions/createUserExclusive"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateUserExclusiveCredentialResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an account-specific credential.
//
// Description:
//
// This API uses an access token issued by IDaaS for authentication and authorization.
//
// Ensure that the access token has the permission to manage static credentials for the built-in Privileged Access Management (PAM) application in IDaaS.
//
// > The corresponding scope is `urn:cloud:idaas:pam|credential:manage`.
//
// @param request - CreateUserExclusiveCredentialRequest
//
// @return CreateUserExclusiveCredentialResponse
func (client *Client) CreateUserExclusiveCredential(instanceId *string, request *CreateUserExclusiveCredentialRequest) (_result *CreateUserExclusiveCredentialResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &CreateUserExclusiveCredentialHeaders{}
	_result = &CreateUserExclusiveCredentialResponse{}
	_body, _err := client.CreateUserExclusiveCredentialWithOptions(instanceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a specified group.
//
// @param request - DeleteGroupRequest
//
// @param headers - DeleteGroupHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteGroupResponse
func (client *Client) DeleteGroupWithOptions(instanceId *string, applicationId *string, groupId *string, request *DeleteGroupRequest, headers *DeleteGroupHeaders, runtime *dara.RuntimeOptions) (_result *DeleteGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteGroup"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/" + dara.PercentEncode(dara.StringValue(applicationId)) + "/groups/" + dara.PercentEncode(dara.StringValue(groupId))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("none"),
	}
	_result = &DeleteGroupResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a specified group.
//
// @param request - DeleteGroupRequest
//
// @return DeleteGroupResponse
func (client *Client) DeleteGroup(instanceId *string, applicationId *string, groupId *string, request *DeleteGroupRequest) (_result *DeleteGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &DeleteGroupHeaders{}
	_result = &DeleteGroupResponse{}
	_body, _err := client.DeleteGroupWithOptions(instanceId, applicationId, groupId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a specified organizational unit.
//
// @param request - DeleteOrganizationalUnitRequest
//
// @param headers - DeleteOrganizationalUnitHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteOrganizationalUnitResponse
func (client *Client) DeleteOrganizationalUnitWithOptions(instanceId *string, applicationId *string, organizationalUnitId *string, request *DeleteOrganizationalUnitRequest, headers *DeleteOrganizationalUnitHeaders, runtime *dara.RuntimeOptions) (_result *DeleteOrganizationalUnitResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteOrganizationalUnit"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/" + dara.PercentEncode(dara.StringValue(applicationId)) + "/organizationalUnits/" + dara.PercentEncode(dara.StringValue(organizationalUnitId))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("none"),
	}
	_result = &DeleteOrganizationalUnitResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a specified organizational unit.
//
// @param request - DeleteOrganizationalUnitRequest
//
// @return DeleteOrganizationalUnitResponse
func (client *Client) DeleteOrganizationalUnit(instanceId *string, applicationId *string, organizationalUnitId *string, request *DeleteOrganizationalUnitRequest) (_result *DeleteOrganizationalUnitResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &DeleteOrganizationalUnitHeaders{}
	_result = &DeleteOrganizationalUnitResponse{}
	_body, _err := client.DeleteOrganizationalUnitWithOptions(instanceId, applicationId, organizationalUnitId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an EIAM account.
//
// @param request - DeleteUserRequest
//
// @param headers - DeleteUserHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteUserResponse
func (client *Client) DeleteUserWithOptions(instanceId *string, applicationId *string, userId *string, request *DeleteUserRequest, headers *DeleteUserHeaders, runtime *dara.RuntimeOptions) (_result *DeleteUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteUser"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/" + dara.PercentEncode(dara.StringValue(applicationId)) + "/users/" + dara.PercentEncode(dara.StringValue(userId))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("none"),
	}
	_result = &DeleteUserResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an EIAM account.
//
// @param request - DeleteUserRequest
//
// @return DeleteUserResponse
func (client *Client) DeleteUser(instanceId *string, applicationId *string, userId *string, request *DeleteUserRequest) (_result *DeleteUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &DeleteUserHeaders{}
	_result = &DeleteUserResponse{}
	_body, _err := client.DeleteUserWithOptions(instanceId, applicationId, userId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables an Employee Identity and Access Management (EIAM) account.
//
// @param request - DisableUserRequest
//
// @param headers - DisableUserHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableUserResponse
func (client *Client) DisableUserWithOptions(instanceId *string, applicationId *string, userId *string, request *DisableUserRequest, headers *DisableUserHeaders, runtime *dara.RuntimeOptions) (_result *DisableUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableUser"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/" + dara.PercentEncode(dara.StringValue(applicationId)) + "/users/" + dara.PercentEncode(dara.StringValue(userId)) + "/actions/disable"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("none"),
	}
	_result = &DisableUserResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables an Employee Identity and Access Management (EIAM) account.
//
// @param request - DisableUserRequest
//
// @return DisableUserResponse
func (client *Client) DisableUser(instanceId *string, applicationId *string, userId *string, request *DisableUserRequest) (_result *DisableUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &DisableUserHeaders{}
	_result = &DisableUserResponse{}
	_body, _err := client.DisableUserWithOptions(instanceId, applicationId, userId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables a specified EIAM account.
//
// @param request - EnableUserRequest
//
// @param headers - EnableUserHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableUserResponse
func (client *Client) EnableUserWithOptions(instanceId *string, applicationId *string, userId *string, request *EnableUserRequest, headers *EnableUserHeaders, runtime *dara.RuntimeOptions) (_result *EnableUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableUser"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/" + dara.PercentEncode(dara.StringValue(applicationId)) + "/users/" + dara.PercentEncode(dara.StringValue(userId)) + "/actions/enable"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("none"),
	}
	_result = &EnableUserResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables a specified EIAM account.
//
// @param request - EnableUserRequest
//
// @return EnableUserResponse
func (client *Client) EnableUser(instanceId *string, applicationId *string, userId *string, request *EnableUserRequest) (_result *EnableUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &EnableUserHeaders{}
	_result = &EnableUserResponse{}
	_body, _err := client.EnableUserWithOptions(instanceId, applicationId, userId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a valid OAuth authentication token.
//
// Description:
//
// This API performs authentication and authorization based on an access token issued by IDaaS.
//
// Make sure that the access token you pass has the functional authorization to access the built-in Privileged Access Management (PAM) application in IDaaS and obtain authentication tokens.
//
// > The corresponding scope is `urn:cloud:idaas:pam|authentication_token:obtain`.
//
// @param request - FetchOAuthAuthenticationTokenRequest
//
// @param headers - FetchOAuthAuthenticationTokenHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return FetchOAuthAuthenticationTokenResponse
func (client *Client) FetchOAuthAuthenticationTokenWithOptions(instanceId *string, request *FetchOAuthAuthenticationTokenRequest, headers *FetchOAuthAuthenticationTokenHeaders, runtime *dara.RuntimeOptions) (_result *FetchOAuthAuthenticationTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.CredentialProviderIdentifier) {
		body["credentialProviderIdentifier"] = request.CredentialProviderIdentifier
	}

	if !dara.IsNil(request.CustomParameters) {
		body["customParameters"] = request.CustomParameters
	}

	if !dara.IsNil(request.ForceAuthentication) {
		body["forceAuthentication"] = request.ForceAuthentication
	}

	if !dara.IsNil(request.Scope) {
		body["scope"] = request.Scope
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("FetchOAuthAuthenticationToken"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/authenticationTokens/_/actions/fetchOAuthAccessToken"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &FetchOAuthAuthenticationTokenResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a valid OAuth authentication token.
//
// Description:
//
// This API performs authentication and authorization based on an access token issued by IDaaS.
//
// Make sure that the access token you pass has the functional authorization to access the built-in Privileged Access Management (PAM) application in IDaaS and obtain authentication tokens.
//
// > The corresponding scope is `urn:cloud:idaas:pam|authentication_token:obtain`.
//
// @param request - FetchOAuthAuthenticationTokenRequest
//
// @return FetchOAuthAuthenticationTokenResponse
func (client *Client) FetchOAuthAuthenticationToken(instanceId *string, request *FetchOAuthAuthenticationTokenRequest) (_result *FetchOAuthAuthenticationTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &FetchOAuthAuthenticationTokenHeaders{}
	_result = &FetchOAuthAuthenticationTokenResponse{}
	_body, _err := client.FetchOAuthAuthenticationTokenWithOptions(instanceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Generates a device flow code.
//
// @param request - GenerateDeviceCodeRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GenerateDeviceCodeResponse
func (client *Client) GenerateDeviceCodeWithOptions(instanceId *string, applicationId *string, request *GenerateDeviceCodeRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GenerateDeviceCodeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Scope) {
		query["scope"] = request.Scope
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GenerateDeviceCode"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/" + dara.PercentEncode(dara.StringValue(applicationId)) + "/oauth2/device/code"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GenerateDeviceCodeResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Generates a device flow code.
//
// @param request - GenerateDeviceCodeRequest
//
// @return GenerateDeviceCodeResponse
func (client *Client) GenerateDeviceCode(instanceId *string, applicationId *string, request *GenerateDeviceCodeRequest) (_result *GenerateDeviceCodeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GenerateDeviceCodeResponse{}
	_body, _err := client.GenerateDeviceCodeWithOptions(instanceId, applicationId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Generates a JWT authentication token.
//
// Description:
//
// This API performs authentication and authorization based on an access token issued by IDaaS.
//
// Make sure that the passed access token has the functional authorization to access the built-in Privileged Access Management (PAM) application of IDaaS and obtain authentication tokens.
//
// > The corresponding scope is `urn:cloud:idaas:pam|authentication_token:obtain`.
//
// @param request - GenerateJwtAuthenticationTokenRequest
//
// @param headers - GenerateJwtAuthenticationTokenHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GenerateJwtAuthenticationTokenResponse
func (client *Client) GenerateJwtAuthenticationTokenWithOptions(instanceId *string, request *GenerateJwtAuthenticationTokenRequest, headers *GenerateJwtAuthenticationTokenHeaders, runtime *dara.RuntimeOptions) (_result *GenerateJwtAuthenticationTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Audiences) {
		body["audiences"] = request.Audiences
	}

	if !dara.IsNil(request.CredentialProviderIdentifier) {
		body["credentialProviderIdentifier"] = request.CredentialProviderIdentifier
	}

	if !dara.IsNil(request.CustomClaims) {
		body["customClaims"] = request.CustomClaims
	}

	if !dara.IsNil(request.Expiration) {
		body["expiration"] = request.Expiration
	}

	if !dara.IsNil(request.IncludeDerivedShortToken) {
		body["includeDerivedShortToken"] = request.IncludeDerivedShortToken
	}

	if !dara.IsNil(request.Issuer) {
		body["issuer"] = request.Issuer
	}

	if !dara.IsNil(request.Subject) {
		body["subject"] = request.Subject
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GenerateJwtAuthenticationToken"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/authenticationTokens/_/actions/generateJwt"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GenerateJwtAuthenticationTokenResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Generates a JWT authentication token.
//
// Description:
//
// This API performs authentication and authorization based on an access token issued by IDaaS.
//
// Make sure that the passed access token has the functional authorization to access the built-in Privileged Access Management (PAM) application of IDaaS and obtain authentication tokens.
//
// > The corresponding scope is `urn:cloud:idaas:pam|authentication_token:obtain`.
//
// @param request - GenerateJwtAuthenticationTokenRequest
//
// @return GenerateJwtAuthenticationTokenResponse
func (client *Client) GenerateJwtAuthenticationToken(instanceId *string, request *GenerateJwtAuthenticationTokenRequest) (_result *GenerateJwtAuthenticationTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GenerateJwtAuthenticationTokenHeaders{}
	_result = &GenerateJwtAuthenticationTokenResponse{}
	_body, _err := client.GenerateJwtAuthenticationTokenWithOptions(instanceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Generates an access token for an application in a specified IDaaS EIAM instance by using 
//
// Description:
//
// Supported grant types: authorization code, device flow, refresh token, client credentials, and password.
//
// ### 1. Authorization code grant (Authorization Code)
//
// Applicable scenario: Standard OAuth 2.0 authorization code flow, suitable for web applications with frontend interaction.
//
// Call example:
//
//	```
//
// POST /v2/{instanceId}/{applicationId}/oauth2/token
//
// Content-Type: application/x-www-form-urlencoded
//
// grant_type=authorization_code
//
// &code={authorization_code}
//
// &redirect_uri={redirect_uri}
//
// &client_id={client_id}
//
// &client_secret={client_secret}
//
//	```
//
// Parameter description:
//
// ● code: The authorization code obtained from the authorization endpoint.
//
// ● redirect_uri: Must be the same as the redirect_uri used when obtaining the code.
//
// ### 1.1 Authorization code grant for public clients
//
// Applicable scenario: Suitable for applications that cannot securely store secrets, such as SPAs and native applications. In this flow, client_secret is not required, but the PKCE mechanism must be used. Call example:
//
//	```
//
// POST /v2/{instanceId}/{applicationId}/oauth2/token
//
// Content-Type: application/x-www-form-urlencoded
//
// grant_type=authorization_code
//
// &code={authorization_code}
//
// &redirect_uri={redirect_uri}
//
// &client_id={client_id}
//
// &code_verifier={code_verifier}
//
//	```
//
// Parameter description:
//
// ● code_verifier: The verification key in the PKCE mechanism. It is generated by the client when initiating the authorization request and is used to derive the code_challenge. When exchanging the token, this value must be submitted as is and must match the value used to generate the code_challenge.
//
// Java example for generating code_verifier and code_challenge:
//
// ``` java
//
// String codeVerifier = Base64.getUrlEncoder().withoutPadding().encodeToString(new SecureRandom().generateSeed(43));
//
// String codeChallenge = Base64.getUrlEncoder().withoutPadding().encodeToString(java.security.MessageDigest.getInstance("SHA-256").digest(codeVerifier.getBytes()));
//
// ```
//
// ### 2. Device flow
//
// Applicable scenario: Suitable for input-constrained devices such as TVs and IoT devices. Call example:
//
// ```
//
// POST /v2/{instanceId}/{applicationId}/oauth2/token
//
// Content-Type: application/x-www-form-urlencoded
//
// grant_type=urn:ietf:params:oauth:grant-type:device_code
//
// &device_code={device_code}
//
// &client_id={client_id}
//
// &client_secret={client_secret}
//
// ```
//
// Obtaining the device code: You must first call `/oauth2/device/code` to obtain the device_code and user_code.
//
// ### 2.1 Device flow for public clients
//
// Applicable scenario: Suitable for public clients where interactive logon is inconvenient. Call example:
//
// ```
//
// POST /v2/{instanceId}/{applicationId}/oauth2/token
//
// Content-Type: application/x-www-form-urlencoded
//
// grant_type=urn:ietf:params:oauth:grant-type:device_code
//
// &device_code={device_code}
//
// &client_id={client_id}
//
// ```
//
// ### 3. Refresh token
//
// Applicable scenario: Use a refresh_token to obtain a new access_token. Call example:
//
// ```
//
// POST /v2/{instanceId}/{applicationId}/oauth2/token
//
// Content-Type: application/x-www-form-urlencoded
//
// grant_type=refresh_token
//
// &refresh_token={refresh_token}
//
// &client_id={client_id}
//
// &client_secret={client_secret}
//
// ```
//
// ### 4. Client credentials grant
//
// Applicable scenario: Server-to-server authentication without user involvement. Call example:
//
// ```
//
// POST /v2/{instanceId}/{applicationId}/oauth2/token
//
// Content-Type: application/x-www-form-urlencoded
//
// grant_type=client_credentials
//
// &client_id={client_id}
//
// &client_secret={client_secret}
//
// &scope={scope}
//
// ```
//
// ### 5. Password grant
//
// Applicable scenario: Traditional username and password authentication (use with caution). Call example:
//
// ```
//
// POST /v2/{instanceId}/{applicationId}/oauth2/token
//
// Content-Type: application/x-www-form-urlencoded
//
// grant_type=password
//
// &username={username}
//
// &password={password}
//
// &client_id={client_id}
//
// &scope={scope}
//
// ```
//
// @param request - GenerateTokenRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GenerateTokenResponse
func (client *Client) GenerateTokenWithOptions(instanceId *string, applicationId *string, request *GenerateTokenRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GenerateTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientId) {
		query["client_id"] = request.ClientId
	}

	if !dara.IsNil(request.ClientSecret) {
		query["client_secret"] = request.ClientSecret
	}

	if !dara.IsNil(request.Code) {
		query["code"] = request.Code
	}

	if !dara.IsNil(request.CodeVerifier) {
		query["code_verifier"] = request.CodeVerifier
	}

	if !dara.IsNil(request.DeviceCode) {
		query["device_code"] = request.DeviceCode
	}

	if !dara.IsNil(request.ExclusiveTag) {
		query["exclusive_tag"] = request.ExclusiveTag
	}

	if !dara.IsNil(request.GrantType) {
		query["grant_type"] = request.GrantType
	}

	if !dara.IsNil(request.Password) {
		query["password"] = request.Password
	}

	if !dara.IsNil(request.RedirectUri) {
		query["redirect_uri"] = request.RedirectUri
	}

	if !dara.IsNil(request.RefreshToken) {
		query["refresh_token"] = request.RefreshToken
	}

	if !dara.IsNil(request.Scope) {
		query["scope"] = request.Scope
	}

	if !dara.IsNil(request.Username) {
		query["username"] = request.Username
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GenerateToken"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/" + dara.PercentEncode(dara.StringValue(applicationId)) + "/oauth2/token"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GenerateTokenResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Generates an access token for an application in a specified IDaaS EIAM instance by using credential information.
//
// Description:
//
// Supported grant types: authorization code, device flow, refresh token, client credentials, and password.
//
// ### 1. Authorization code grant (Authorization Code)
//
// Applicable scenario: Standard OAuth 2.0 authorization code flow, suitable for web applications with frontend interaction.
//
// Call example:
//
//	```
//
// POST /v2/{instanceId}/{applicationId}/oauth2/token
//
// Content-Type: application/x-www-form-urlencoded
//
// grant_type=authorization_code
//
// &code={authorization_code}
//
// &redirect_uri={redirect_uri}
//
// &client_id={client_id}
//
// &client_secret={client_secret}
//
//	```
//
// Parameter description:
//
// ● code: The authorization code obtained from the authorization endpoint.
//
// ● redirect_uri: Must be the same as the redirect_uri used when obtaining the code.
//
// ### 1.1 Authorization code grant for public clients
//
// Applicable scenario: Suitable for applications that cannot securely store secrets, such as SPAs and native applications. In this flow, client_secret is not required, but the PKCE mechanism must be used. Call example:
//
//	```
//
// POST /v2/{instanceId}/{applicationId}/oauth2/token
//
// Content-Type: application/x-www-form-urlencoded
//
// grant_type=authorization_code
//
// &code={authorization_code}
//
// &redirect_uri={redirect_uri}
//
// &client_id={client_id}
//
// &code_verifier={code_verifier}
//
//	```
//
// Parameter description:
//
// ● code_verifier: The verification key in the PKCE mechanism. It is generated by the client when initiating the authorization request and is used to derive the code_challenge. When exchanging the token, this value must be submitted as is and must match the value used to generate the code_challenge.
//
// Java example for generating code_verifier and code_challenge:
//
// ``` java
//
// String codeVerifier = Base64.getUrlEncoder().withoutPadding().encodeToString(new SecureRandom().generateSeed(43));
//
// String codeChallenge = Base64.getUrlEncoder().withoutPadding().encodeToString(java.security.MessageDigest.getInstance("SHA-256").digest(codeVerifier.getBytes()));
//
// ```
//
// ### 2. Device flow
//
// Applicable scenario: Suitable for input-constrained devices such as TVs and IoT devices. Call example:
//
// ```
//
// POST /v2/{instanceId}/{applicationId}/oauth2/token
//
// Content-Type: application/x-www-form-urlencoded
//
// grant_type=urn:ietf:params:oauth:grant-type:device_code
//
// &device_code={device_code}
//
// &client_id={client_id}
//
// &client_secret={client_secret}
//
// ```
//
// Obtaining the device code: You must first call `/oauth2/device/code` to obtain the device_code and user_code.
//
// ### 2.1 Device flow for public clients
//
// Applicable scenario: Suitable for public clients where interactive logon is inconvenient. Call example:
//
// ```
//
// POST /v2/{instanceId}/{applicationId}/oauth2/token
//
// Content-Type: application/x-www-form-urlencoded
//
// grant_type=urn:ietf:params:oauth:grant-type:device_code
//
// &device_code={device_code}
//
// &client_id={client_id}
//
// ```
//
// ### 3. Refresh token
//
// Applicable scenario: Use a refresh_token to obtain a new access_token. Call example:
//
// ```
//
// POST /v2/{instanceId}/{applicationId}/oauth2/token
//
// Content-Type: application/x-www-form-urlencoded
//
// grant_type=refresh_token
//
// &refresh_token={refresh_token}
//
// &client_id={client_id}
//
// &client_secret={client_secret}
//
// ```
//
// ### 4. Client credentials grant
//
// Applicable scenario: Server-to-server authentication without user involvement. Call example:
//
// ```
//
// POST /v2/{instanceId}/{applicationId}/oauth2/token
//
// Content-Type: application/x-www-form-urlencoded
//
// grant_type=client_credentials
//
// &client_id={client_id}
//
// &client_secret={client_secret}
//
// &scope={scope}
//
// ```
//
// ### 5. Password grant
//
// Applicable scenario: Traditional username and password authentication (use with caution). Call example:
//
// ```
//
// POST /v2/{instanceId}/{applicationId}/oauth2/token
//
// Content-Type: application/x-www-form-urlencoded
//
// grant_type=password
//
// &username={username}
//
// &password={password}
//
// &client_id={client_id}
//
// &scope={scope}
//
// ```
//
// @param request - GenerateTokenRequest
//
// @return GenerateTokenResponse
func (client *Client) GenerateToken(instanceId *string, applicationId *string, request *GenerateTokenRequest) (_result *GenerateTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GenerateTokenResponse{}
	_body, _err := client.GenerateTokenWithOptions(instanceId, applicationId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Generates an application authentication token from the instance-level authorization server token endpoint.
//
// @param request - GenerateTokenByAuthorizationServerRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GenerateTokenByAuthorizationServerResponse
func (client *Client) GenerateTokenByAuthorizationServerWithOptions(instanceId *string, authorizationServerId *string, request *GenerateTokenByAuthorizationServerRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GenerateTokenByAuthorizationServerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationFederatedCredentialName) {
		query["application_federated_credential_name"] = request.ApplicationFederatedCredentialName
	}

	if !dara.IsNil(request.ClientAssertion) {
		query["client_assertion"] = request.ClientAssertion
	}

	if !dara.IsNil(request.ClientAssertionType) {
		query["client_assertion_type"] = request.ClientAssertionType
	}

	if !dara.IsNil(request.ClientId) {
		query["client_id"] = request.ClientId
	}

	if !dara.IsNil(request.ClientSecret) {
		query["client_secret"] = request.ClientSecret
	}

	if !dara.IsNil(request.ClientX509) {
		query["client_x509"] = request.ClientX509
	}

	if !dara.IsNil(request.ClientX509Chain) {
		query["client_x509_chain"] = request.ClientX509Chain
	}

	if !dara.IsNil(request.Code) {
		query["code"] = request.Code
	}

	if !dara.IsNil(request.CodeVerifier) {
		query["code_verifier"] = request.CodeVerifier
	}

	if !dara.IsNil(request.DeviceCode) {
		query["device_code"] = request.DeviceCode
	}

	if !dara.IsNil(request.GrantType) {
		query["grant_type"] = request.GrantType
	}

	if !dara.IsNil(request.Password) {
		query["password"] = request.Password
	}

	if !dara.IsNil(request.RedirectUri) {
		query["redirect_uri"] = request.RedirectUri
	}

	if !dara.IsNil(request.RefreshToken) {
		query["refresh_token"] = request.RefreshToken
	}

	if !dara.IsNil(request.Scope) {
		query["scope"] = request.Scope
	}

	if !dara.IsNil(request.Username) {
		query["username"] = request.Username
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GenerateTokenByAuthorizationServer"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/authorizationServer/" + dara.PercentEncode(dara.StringValue(authorizationServerId)) + "/oauth2/token"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GenerateTokenByAuthorizationServerResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Generates an application authentication token from the instance-level authorization server token endpoint.
//
// @param request - GenerateTokenByAuthorizationServerRequest
//
// @return GenerateTokenByAuthorizationServerResponse
func (client *Client) GenerateTokenByAuthorizationServer(instanceId *string, authorizationServerId *string, request *GenerateTokenByAuthorizationServerRequest) (_result *GenerateTokenByAuthorizationServerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GenerateTokenByAuthorizationServerResponse{}
	_body, _err := client.GenerateTokenByAuthorizationServerWithOptions(instanceId, authorizationServerId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// The GetApplicationProvisioningScope operation retrieves the synchronization scope of an application in a specific instance.
//
// Description:
//
// > - You can set the synchronization scope in Application Management in the IDaaS console. After you create an application, you have permission to call this API by default.
//
// @param request - GetApplicationProvisioningScopeRequest
//
// @param headers - GetApplicationProvisioningScopeHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetApplicationProvisioningScopeResponse
func (client *Client) GetApplicationProvisioningScopeWithOptions(instanceId *string, applicationId *string, request *GetApplicationProvisioningScopeRequest, headers *GetApplicationProvisioningScopeHeaders, runtime *dara.RuntimeOptions) (_result *GetApplicationProvisioningScopeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetApplicationProvisioningScope"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/" + dara.PercentEncode(dara.StringValue(applicationId)) + "/provisioningScope"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetApplicationProvisioningScopeResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// The GetApplicationProvisioningScope operation retrieves the synchronization scope of an application in a specific instance.
//
// Description:
//
// > - You can set the synchronization scope in Application Management in the IDaaS console. After you create an application, you have permission to call this API by default.
//
// @param request - GetApplicationProvisioningScopeRequest
//
// @return GetApplicationProvisioningScopeResponse
func (client *Client) GetApplicationProvisioningScope(instanceId *string, applicationId *string, request *GetApplicationProvisioningScopeRequest) (_result *GetApplicationProvisioningScopeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetApplicationProvisioningScopeHeaders{}
	_result = &GetApplicationProvisioningScopeResponse{}
	_body, _err := client.GetApplicationProvisioningScopeWithOptions(instanceId, applicationId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of a specified group.
//
// @param request - GetGroupRequest
//
// @param headers - GetGroupHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetGroupResponse
func (client *Client) GetGroupWithOptions(instanceId *string, applicationId *string, groupId *string, request *GetGroupRequest, headers *GetGroupHeaders, runtime *dara.RuntimeOptions) (_result *GetGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetGroup"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/" + dara.PercentEncode(dara.StringValue(applicationId)) + "/groups/" + dara.PercentEncode(dara.StringValue(groupId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetGroupResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a specified group.
//
// @param request - GetGroupRequest
//
// @return GetGroupResponse
func (client *Client) GetGroup(instanceId *string, applicationId *string, groupId *string, request *GetGroupRequest) (_result *GetGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetGroupHeaders{}
	_result = &GetGroupResponse{}
	_body, _err := client.GetGroupWithOptions(instanceId, applicationId, groupId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the current status and authorization result of an OAuth authorization session.
//
// @param request - GetOAuthAuthorizationSessionRequest
//
// @param headers - GetOAuthAuthorizationSessionHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetOAuthAuthorizationSessionResponse
func (client *Client) GetOAuthAuthorizationSessionWithOptions(instanceId *string, request *GetOAuthAuthorizationSessionRequest, headers *GetOAuthAuthorizationSessionHeaders, runtime *dara.RuntimeOptions) (_result *GetOAuthAuthorizationSessionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.SessionUri) {
		body["sessionUri"] = request.SessionUri
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetOAuthAuthorizationSession"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/oauthAuthorizationSessions/_/actions/get"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetOAuthAuthorizationSessionResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the current status and authorization result of an OAuth authorization session.
//
// @param request - GetOAuthAuthorizationSessionRequest
//
// @return GetOAuthAuthorizationSessionResponse
func (client *Client) GetOAuthAuthorizationSession(instanceId *string, request *GetOAuthAuthorizationSessionRequest) (_result *GetOAuthAuthorizationSessionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetOAuthAuthorizationSessionHeaders{}
	_result = &GetOAuthAuthorizationSessionResponse{}
	_body, _err := client.GetOAuthAuthorizationSessionWithOptions(instanceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of a specified organizational unit.
//
// @param request - GetOrganizationalUnitRequest
//
// @param headers - GetOrganizationalUnitHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetOrganizationalUnitResponse
func (client *Client) GetOrganizationalUnitWithOptions(instanceId *string, applicationId *string, organizationalUnitId *string, request *GetOrganizationalUnitRequest, headers *GetOrganizationalUnitHeaders, runtime *dara.RuntimeOptions) (_result *GetOrganizationalUnitResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetOrganizationalUnit"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/" + dara.PercentEncode(dara.StringValue(applicationId)) + "/organizationalUnits/" + dara.PercentEncode(dara.StringValue(organizationalUnitId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetOrganizationalUnitResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a specified organizational unit.
//
// @param request - GetOrganizationalUnitRequest
//
// @return GetOrganizationalUnitResponse
func (client *Client) GetOrganizationalUnit(instanceId *string, applicationId *string, organizationalUnitId *string, request *GetOrganizationalUnitRequest) (_result *GetOrganizationalUnitResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetOrganizationalUnitHeaders{}
	_result = &GetOrganizationalUnitResponse{}
	_body, _err := client.GetOrganizationalUnitWithOptions(instanceId, applicationId, organizationalUnitId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// # Obtains the ID of an organizational unit based on the external ID
//
// @param request - GetOrganizationalUnitIdByExternalIdRequest
//
// @param headers - GetOrganizationalUnitIdByExternalIdHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetOrganizationalUnitIdByExternalIdResponse
func (client *Client) GetOrganizationalUnitIdByExternalIdWithOptions(instanceId *string, applicationId *string, request *GetOrganizationalUnitIdByExternalIdRequest, headers *GetOrganizationalUnitIdByExternalIdHeaders, runtime *dara.RuntimeOptions) (_result *GetOrganizationalUnitIdByExternalIdResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.OrganizationalUnitExternalId) {
		body["organizationalUnitExternalId"] = request.OrganizationalUnitExternalId
	}

	if !dara.IsNil(request.OrganizationalUnitSourceId) {
		body["organizationalUnitSourceId"] = request.OrganizationalUnitSourceId
	}

	if !dara.IsNil(request.OrganizationalUnitSourceType) {
		body["organizationalUnitSourceType"] = request.OrganizationalUnitSourceType
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetOrganizationalUnitIdByExternalId"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/" + dara.PercentEncode(dara.StringValue(applicationId)) + "/organizationalUnits/_/actions/getOrganizationalUnitIdByExternalId"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetOrganizationalUnitIdByExternalIdResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// # Obtains the ID of an organizational unit based on the external ID
//
// @param request - GetOrganizationalUnitIdByExternalIdRequest
//
// @return GetOrganizationalUnitIdByExternalIdResponse
func (client *Client) GetOrganizationalUnitIdByExternalId(instanceId *string, applicationId *string, request *GetOrganizationalUnitIdByExternalIdRequest) (_result *GetOrganizationalUnitIdByExternalIdResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetOrganizationalUnitIdByExternalIdHeaders{}
	_result = &GetOrganizationalUnitIdByExternalIdResponse{}
	_body, _err := client.GetOrganizationalUnitIdByExternalIdWithOptions(instanceId, applicationId, request, headers, runtime)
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
// @param headers - GetUserHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetUserResponse
func (client *Client) GetUserWithOptions(instanceId *string, applicationId *string, userId *string, request *GetUserRequest, headers *GetUserHeaders, runtime *dara.RuntimeOptions) (_result *GetUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetUser"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/" + dara.PercentEncode(dara.StringValue(applicationId)) + "/users/" + dara.PercentEncode(dara.StringValue(userId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetUserResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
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
func (client *Client) GetUser(instanceId *string, applicationId *string, userId *string, request *GetUserRequest) (_result *GetUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetUserHeaders{}
	_result = &GetUserResponse{}
	_body, _err := client.GetUserWithOptions(instanceId, applicationId, userId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the EIAM account ID by email address.
//
// @param request - GetUserIdByEmailRequest
//
// @param headers - GetUserIdByEmailHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetUserIdByEmailResponse
func (client *Client) GetUserIdByEmailWithOptions(instanceId *string, applicationId *string, request *GetUserIdByEmailRequest, headers *GetUserIdByEmailHeaders, runtime *dara.RuntimeOptions) (_result *GetUserIdByEmailResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Email) {
		body["email"] = request.Email
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetUserIdByEmail"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/" + dara.PercentEncode(dara.StringValue(applicationId)) + "/users/_/actions/getUserIdByEmail"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetUserIdByEmailResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the EIAM account ID by email address.
//
// @param request - GetUserIdByEmailRequest
//
// @return GetUserIdByEmailResponse
func (client *Client) GetUserIdByEmail(instanceId *string, applicationId *string, request *GetUserIdByEmailRequest) (_result *GetUserIdByEmailResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetUserIdByEmailHeaders{}
	_result = &GetUserIdByEmailResponse{}
	_body, _err := client.GetUserIdByEmailWithOptions(instanceId, applicationId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the ID of an Employee Identity and Access Management (EIAM) account based on the mobile number.
//
// @param request - GetUserIdByPhoneNumberRequest
//
// @param headers - GetUserIdByPhoneNumberHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetUserIdByPhoneNumberResponse
func (client *Client) GetUserIdByPhoneNumberWithOptions(instanceId *string, applicationId *string, request *GetUserIdByPhoneNumberRequest, headers *GetUserIdByPhoneNumberHeaders, runtime *dara.RuntimeOptions) (_result *GetUserIdByPhoneNumberResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.PhoneNumber) {
		body["phoneNumber"] = request.PhoneNumber
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetUserIdByPhoneNumber"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/" + dara.PercentEncode(dara.StringValue(applicationId)) + "/users/_/actions/getUserIdByPhoneNumber"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetUserIdByPhoneNumberResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the ID of an Employee Identity and Access Management (EIAM) account based on the mobile number.
//
// @param request - GetUserIdByPhoneNumberRequest
//
// @return GetUserIdByPhoneNumberResponse
func (client *Client) GetUserIdByPhoneNumber(instanceId *string, applicationId *string, request *GetUserIdByPhoneNumberRequest) (_result *GetUserIdByPhoneNumberResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetUserIdByPhoneNumberHeaders{}
	_result = &GetUserIdByPhoneNumberResponse{}
	_body, _err := client.GetUserIdByPhoneNumberWithOptions(instanceId, applicationId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the ID of an Employee Identity and Access Management (EIAM) account based on the external ID.
//
// @param request - GetUserIdByUserExternalIdRequest
//
// @param headers - GetUserIdByUserExternalIdHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetUserIdByUserExternalIdResponse
func (client *Client) GetUserIdByUserExternalIdWithOptions(instanceId *string, applicationId *string, request *GetUserIdByUserExternalIdRequest, headers *GetUserIdByUserExternalIdHeaders, runtime *dara.RuntimeOptions) (_result *GetUserIdByUserExternalIdResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.UserExternalId) {
		body["userExternalId"] = request.UserExternalId
	}

	if !dara.IsNil(request.UserSourceId) {
		body["userSourceId"] = request.UserSourceId
	}

	if !dara.IsNil(request.UserSourceType) {
		body["userSourceType"] = request.UserSourceType
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetUserIdByUserExternalId"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/" + dara.PercentEncode(dara.StringValue(applicationId)) + "/users/_/actions/getUserIdByExternalId"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetUserIdByUserExternalIdResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the ID of an Employee Identity and Access Management (EIAM) account based on the external ID.
//
// @param request - GetUserIdByUserExternalIdRequest
//
// @return GetUserIdByUserExternalIdResponse
func (client *Client) GetUserIdByUserExternalId(instanceId *string, applicationId *string, request *GetUserIdByUserExternalIdRequest) (_result *GetUserIdByUserExternalIdResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetUserIdByUserExternalIdHeaders{}
	_result = &GetUserIdByUserExternalIdResponse{}
	_body, _err := client.GetUserIdByUserExternalIdWithOptions(instanceId, applicationId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the ID of an Employee Identity and Access Management (EIAM) account based on the username.
//
// @param request - GetUserIdByUsernameRequest
//
// @param headers - GetUserIdByUsernameHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetUserIdByUsernameResponse
func (client *Client) GetUserIdByUsernameWithOptions(instanceId *string, applicationId *string, request *GetUserIdByUsernameRequest, headers *GetUserIdByUsernameHeaders, runtime *dara.RuntimeOptions) (_result *GetUserIdByUsernameResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Username) {
		body["username"] = request.Username
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetUserIdByUsername"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/" + dara.PercentEncode(dara.StringValue(applicationId)) + "/users/_/actions/getUserIdByUsername"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetUserIdByUsernameResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the ID of an Employee Identity and Access Management (EIAM) account based on the username.
//
// @param request - GetUserIdByUsernameRequest
//
// @return GetUserIdByUsernameResponse
func (client *Client) GetUserIdByUsername(instanceId *string, applicationId *string, request *GetUserIdByUsernameRequest) (_result *GetUserIdByUsernameResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetUserIdByUsernameHeaders{}
	_result = &GetUserIdByUsernameResponse{}
	_body, _err := client.GetUserIdByUsernameWithOptions(instanceId, applicationId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the information about a user by using the user token.
//
// @param request - GetUserInfoRequest
//
// @param headers - GetUserInfoHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetUserInfoResponse
func (client *Client) GetUserInfoWithOptions(instanceId *string, applicationId *string, request *GetUserInfoRequest, headers *GetUserInfoHeaders, runtime *dara.RuntimeOptions) (_result *GetUserInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetUserInfo"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/" + dara.PercentEncode(dara.StringValue(applicationId)) + "/oauth2/userinfo"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetUserInfoResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the information about a user by using the user token.
//
// @param request - GetUserInfoRequest
//
// @return GetUserInfoResponse
func (client *Client) GetUserInfo(instanceId *string, applicationId *string, request *GetUserInfoRequest) (_result *GetUserInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &GetUserInfoHeaders{}
	_result = &GetUserInfoResponse{}
	_body, _err := client.GetUserInfoWithOptions(instanceId, applicationId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a paged query for cloud roles with authorization for the current user or application. You can use paging to simultaneously query roles with authorization through permission templates. This operation returns only role information and does not issue temporary access credentials.
//
// Description:
//
// ## Prerequisites
//
// Use an access token issued by IDaaS. The token must have the "Obtain cloud role access credentials" permission in Privileged Access Management (PAM), which corresponds to the OAuth scope `urn:cloud:idaas:pam|cloud_account_role:obtain_access_credential`. The query target is determined by the token, so you do not need to pass a user ID or application ID.
//
// ## Query scope
//
// - To query only directly authorized cloud roles, omit `includePermissionTemplateRoles` or set it to `false`.
//
// - To also query cloud roles authorized through permission templates, pass `includePermissionTemplateRoles=true` on each page. Only templates that are enabled, have a usage type matching the current principal, and are associated with roles are merged. User principals correspond to human-user templates, and application principals correspond to machine-user templates. If a role has multiple authorization paths, it is deduplicated by role ID before pagination.
//
// ## Pagination and credential exchange
//
// Do not pass `nextToken` in the first request. To continue the query, keep the instance, calling principal, and query mode unchanged, and pass the `nextToken` returned from the previous page as is. When switching the query mode, restart the query from the first page.
//
// The list may contain disabled roles. When temporary credentials are required, select an enabled target role from `entities` and pass its `cloudAccountRoleExternalId` to `ObtainCloudAccountRoleAccessCredential`. Access permissions are re-verified during credential exchange.
//
// @param request - ListAssumableCloudAccountRolesRequest
//
// @param headers - ListAssumableCloudAccountRolesHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAssumableCloudAccountRolesResponse
func (client *Client) ListAssumableCloudAccountRolesWithOptions(instanceId *string, request *ListAssumableCloudAccountRolesRequest, headers *ListAssumableCloudAccountRolesHeaders, runtime *dara.RuntimeOptions) (_result *ListAssumableCloudAccountRolesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.IncludePermissionTemplateRoles) {
		query["includePermissionTemplateRoles"] = request.IncludePermissionTemplateRoles
	}

	if !dara.IsNil(request.MaxResults) {
		query["maxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["nextToken"] = request.NextToken
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAssumableCloudAccountRoles"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/cloudAccountRoles/_/actions/listAssumableCloudAccountRoles"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAssumableCloudAccountRolesResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paged query for cloud roles with authorization for the current user or application. You can use paging to simultaneously query roles with authorization through permission templates. This operation returns only role information and does not issue temporary access credentials.
//
// Description:
//
// ## Prerequisites
//
// Use an access token issued by IDaaS. The token must have the "Obtain cloud role access credentials" permission in Privileged Access Management (PAM), which corresponds to the OAuth scope `urn:cloud:idaas:pam|cloud_account_role:obtain_access_credential`. The query target is determined by the token, so you do not need to pass a user ID or application ID.
//
// ## Query scope
//
// - To query only directly authorized cloud roles, omit `includePermissionTemplateRoles` or set it to `false`.
//
// - To also query cloud roles authorized through permission templates, pass `includePermissionTemplateRoles=true` on each page. Only templates that are enabled, have a usage type matching the current principal, and are associated with roles are merged. User principals correspond to human-user templates, and application principals correspond to machine-user templates. If a role has multiple authorization paths, it is deduplicated by role ID before pagination.
//
// ## Pagination and credential exchange
//
// Do not pass `nextToken` in the first request. To continue the query, keep the instance, calling principal, and query mode unchanged, and pass the `nextToken` returned from the previous page as is. When switching the query mode, restart the query from the first page.
//
// The list may contain disabled roles. When temporary credentials are required, select an enabled target role from `entities` and pass its `cloudAccountRoleExternalId` to `ObtainCloudAccountRoleAccessCredential`. Access permissions are re-verified during credential exchange.
//
// @param request - ListAssumableCloudAccountRolesRequest
//
// @return ListAssumableCloudAccountRolesResponse
func (client *Client) ListAssumableCloudAccountRoles(instanceId *string, request *ListAssumableCloudAccountRolesRequest) (_result *ListAssumableCloudAccountRolesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &ListAssumableCloudAccountRolesHeaders{}
	_result = &ListAssumableCloudAccountRolesResponse{}
	_body, _err := client.ListAssumableCloudAccountRolesWithOptions(instanceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists authentication tokens.
//
// Description:
//
// This API authenticates and authorizes requests based on an access token issued by IDaaS.
//
// Ensure that the provided access token is authorized to query authentication tokens in the built-in Privileged Access Management (PAM) application of IDaaS.
//
// > The corresponding scope is `urn:cloud:idaas:pam|authentication_token:read`.
//
// @param request - ListAuthenticationTokensRequest
//
// @param headers - ListAuthenticationTokensHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAuthenticationTokensResponse
func (client *Client) ListAuthenticationTokensWithOptions(instanceId *string, request *ListAuthenticationTokensRequest, headers *ListAuthenticationTokensHeaders, runtime *dara.RuntimeOptions) (_result *ListAuthenticationTokensResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConsumerId) {
		query["consumerId"] = request.ConsumerId
	}

	if !dara.IsNil(request.CredentialProviderIdentifier) {
		query["credentialProviderIdentifier"] = request.CredentialProviderIdentifier
	}

	if !dara.IsNil(request.Expired) {
		query["expired"] = request.Expired
	}

	if !dara.IsNil(request.MaxResults) {
		query["maxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["nextToken"] = request.NextToken
	}

	if !dara.IsNil(request.Revoked) {
		query["revoked"] = request.Revoked
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAuthenticationTokens"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/authenticationTokens"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAuthenticationTokensResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists authentication tokens.
//
// Description:
//
// This API authenticates and authorizes requests based on an access token issued by IDaaS.
//
// Ensure that the provided access token is authorized to query authentication tokens in the built-in Privileged Access Management (PAM) application of IDaaS.
//
// > The corresponding scope is `urn:cloud:idaas:pam|authentication_token:read`.
//
// @param request - ListAuthenticationTokensRequest
//
// @return ListAuthenticationTokensResponse
func (client *Client) ListAuthenticationTokens(instanceId *string, request *ListAuthenticationTokensRequest) (_result *ListAuthenticationTokensResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &ListAuthenticationTokensHeaders{}
	_result = &ListAuthenticationTokensResponse{}
	_body, _err := client.ListAuthenticationTokensWithOptions(instanceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves information about Employee Identity and Access Management (EIAM) groups by page.
//
// @param request - ListGroupsRequest
//
// @param headers - ListGroupsHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListGroupsResponse
func (client *Client) ListGroupsWithOptions(instanceId *string, applicationId *string, request *ListGroupsRequest, headers *ListGroupsHeaders, runtime *dara.RuntimeOptions) (_result *ListGroupsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GroupNameStartWith) {
		query["groupNameStartWith"] = request.GroupNameStartWith
	}

	if !dara.IsNil(request.MaxResults) {
		query["maxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["nextToken"] = request.NextToken
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListGroups"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/" + dara.PercentEncode(dara.StringValue(applicationId)) + "/groups"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListGroupsResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves information about Employee Identity and Access Management (EIAM) groups by page.
//
// @param request - ListGroupsRequest
//
// @return ListGroupsResponse
func (client *Client) ListGroups(instanceId *string, applicationId *string, request *ListGroupsRequest) (_result *ListGroupsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &ListGroupsHeaders{}
	_result = &ListGroupsResponse{}
	_body, _err := client.ListGroupsWithOptions(instanceId, applicationId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists the groups that an EIAM user is a member of.
//
// @param request - ListGroupsForUserRequest
//
// @param headers - ListGroupsForUserHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListGroupsForUserResponse
func (client *Client) ListGroupsForUserWithOptions(instanceId *string, applicationId *string, userId *string, request *ListGroupsForUserRequest, headers *ListGroupsForUserHeaders, runtime *dara.RuntimeOptions) (_result *ListGroupsForUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.MaxResults) {
		query["maxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["nextToken"] = request.NextToken
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListGroupsForUser"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/" + dara.PercentEncode(dara.StringValue(applicationId)) + "/users/" + dara.PercentEncode(dara.StringValue(userId)) + "/actions/listGroupsForUser"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListGroupsForUserResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists the groups that an EIAM user is a member of.
//
// @param request - ListGroupsForUserRequest
//
// @return ListGroupsForUserResponse
func (client *Client) ListGroupsForUser(instanceId *string, applicationId *string, userId *string, request *ListGroupsForUserRequest) (_result *ListGroupsForUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &ListGroupsForUserHeaders{}
	_result = &ListGroupsForUserResponse{}
	_body, _err := client.ListGroupsForUserWithOptions(instanceId, applicationId, userId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the information about all the parent organizational units of an organizational unit.
//
// @param request - ListOrganizationalUnitParentIdsRequest
//
// @param headers - ListOrganizationalUnitParentIdsHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListOrganizationalUnitParentIdsResponse
func (client *Client) ListOrganizationalUnitParentIdsWithOptions(instanceId *string, applicationId *string, organizationalUnitId *string, request *ListOrganizationalUnitParentIdsRequest, headers *ListOrganizationalUnitParentIdsHeaders, runtime *dara.RuntimeOptions) (_result *ListOrganizationalUnitParentIdsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListOrganizationalUnitParentIds"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/" + dara.PercentEncode(dara.StringValue(applicationId)) + "/organizationalUnits/" + dara.PercentEncode(dara.StringValue(organizationalUnitId)) + "/parentIds"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListOrganizationalUnitParentIdsResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the information about all the parent organizational units of an organizational unit.
//
// @param request - ListOrganizationalUnitParentIdsRequest
//
// @return ListOrganizationalUnitParentIdsResponse
func (client *Client) ListOrganizationalUnitParentIds(instanceId *string, applicationId *string, organizationalUnitId *string, request *ListOrganizationalUnitParentIdsRequest) (_result *ListOrganizationalUnitParentIdsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &ListOrganizationalUnitParentIdsHeaders{}
	_result = &ListOrganizationalUnitParentIdsResponse{}
	_body, _err := client.ListOrganizationalUnitParentIdsWithOptions(instanceId, applicationId, organizationalUnitId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a paged query to retrieve organization information from EIAM.
//
// Description:
//
// To retrieve the direct child organizations of the root organization, set the request parameter as follows:
//
// ```
//
// {
//
//	"parentOrganizationalUnitId": "ou_root"
//
// }
//
// ```
//
// @param request - ListOrganizationalUnitsRequest
//
// @param headers - ListOrganizationalUnitsHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListOrganizationalUnitsResponse
func (client *Client) ListOrganizationalUnitsWithOptions(instanceId *string, applicationId *string, request *ListOrganizationalUnitsRequest, headers *ListOrganizationalUnitsHeaders, runtime *dara.RuntimeOptions) (_result *ListOrganizationalUnitsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.PageNumber) {
		query["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ParentId) {
		query["parentId"] = request.ParentId
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListOrganizationalUnits"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/" + dara.PercentEncode(dara.StringValue(applicationId)) + "/organizationalUnits"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListOrganizationalUnitsResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paged query to retrieve organization information from EIAM.
//
// Description:
//
// To retrieve the direct child organizations of the root organization, set the request parameter as follows:
//
// ```
//
// {
//
//	"parentOrganizationalUnitId": "ou_root"
//
// }
//
// ```
//
// @param request - ListOrganizationalUnitsRequest
//
// @return ListOrganizationalUnitsResponse
func (client *Client) ListOrganizationalUnits(instanceId *string, applicationId *string, request *ListOrganizationalUnitsRequest) (_result *ListOrganizationalUnitsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &ListOrganizationalUnitsHeaders{}
	_result = &ListOrganizationalUnitsResponse{}
	_body, _err := client.ListOrganizationalUnitsWithOptions(instanceId, applicationId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a paged query for EIAM account information.
//
// @param request - ListUsersRequest
//
// @param headers - ListUsersHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListUsersResponse
func (client *Client) ListUsersWithOptions(instanceId *string, applicationId *string, request *ListUsersRequest, headers *ListUsersHeaders, runtime *dara.RuntimeOptions) (_result *ListUsersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OrganizationalUnitId) {
		query["organizationalUnitId"] = request.OrganizationalUnitId
	}

	if !dara.IsNil(request.PageNumber) {
		query["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListUsers"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/" + dara.PercentEncode(dara.StringValue(applicationId)) + "/users"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListUsersResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paged query for EIAM account information.
//
// @param request - ListUsersRequest
//
// @return ListUsersResponse
func (client *Client) ListUsers(instanceId *string, applicationId *string, request *ListUsersRequest) (_result *ListUsersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &ListUsersHeaders{}
	_result = &ListUsersResponse{}
	_body, _err := client.ListUsersWithOptions(instanceId, applicationId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries accounts in an Employee Identity and Access Management (EIAM) group.
//
// @param request - ListUsersForGroupRequest
//
// @param headers - ListUsersForGroupHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListUsersForGroupResponse
func (client *Client) ListUsersForGroupWithOptions(instanceId *string, applicationId *string, groupId *string, request *ListUsersForGroupRequest, headers *ListUsersForGroupHeaders, runtime *dara.RuntimeOptions) (_result *ListUsersForGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.MaxResults) {
		query["maxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["nextToken"] = request.NextToken
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListUsersForGroup"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/" + dara.PercentEncode(dara.StringValue(applicationId)) + "/groups/" + dara.PercentEncode(dara.StringValue(groupId)) + "/actions/listUsersForGroup"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListUsersForGroupResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries accounts in an Employee Identity and Access Management (EIAM) group.
//
// @param request - ListUsersForGroupRequest
//
// @return ListUsersForGroupResponse
func (client *Client) ListUsersForGroup(instanceId *string, applicationId *string, groupId *string, request *ListUsersForGroupRequest) (_result *ListUsersForGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &ListUsersForGroupHeaders{}
	_result = &ListUsersForGroupResponse{}
	_body, _err := client.ListUsersForGroupWithOptions(instanceId, applicationId, groupId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the temporary access credentials for a cloud account role.
//
// Description:
//
// This API authenticates and authorizes requests based on an access token issued by IDaaS.
//
// Make sure that the access token you pass has the functional authorization to access the built-in Privileged Access Management (PAM) application of IDaaS and obtain cloud account role access credentials.
//
// > The corresponding scope is `urn:cloud:idaas:pam|cloud_account_role:obtain_access_credential`.
//
// @param request - ObtainCloudAccountRoleAccessCredentialRequest
//
// @param headers - ObtainCloudAccountRoleAccessCredentialHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ObtainCloudAccountRoleAccessCredentialResponse
func (client *Client) ObtainCloudAccountRoleAccessCredentialWithOptions(instanceId *string, request *ObtainCloudAccountRoleAccessCredentialRequest, headers *ObtainCloudAccountRoleAccessCredentialHeaders, runtime *dara.RuntimeOptions) (_result *ObtainCloudAccountRoleAccessCredentialResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CloudAccountRoleExternalId) {
		query["cloudAccountRoleExternalId"] = request.CloudAccountRoleExternalId
	}

	if !dara.IsNil(request.DurationSeconds) {
		query["durationSeconds"] = request.DurationSeconds
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ObtainCloudAccountRoleAccessCredential"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/cloudAccountRoles/_/actions/obtainAccessCredential"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ObtainCloudAccountRoleAccessCredentialResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the temporary access credentials for a cloud account role.
//
// Description:
//
// This API authenticates and authorizes requests based on an access token issued by IDaaS.
//
// Make sure that the access token you pass has the functional authorization to access the built-in Privileged Access Management (PAM) application of IDaaS and obtain cloud account role access credentials.
//
// > The corresponding scope is `urn:cloud:idaas:pam|cloud_account_role:obtain_access_credential`.
//
// @param request - ObtainCloudAccountRoleAccessCredentialRequest
//
// @return ObtainCloudAccountRoleAccessCredentialResponse
func (client *Client) ObtainCloudAccountRoleAccessCredential(instanceId *string, request *ObtainCloudAccountRoleAccessCredentialRequest) (_result *ObtainCloudAccountRoleAccessCredentialResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &ObtainCloudAccountRoleAccessCredentialHeaders{}
	_result = &ObtainCloudAccountRoleAccessCredentialResponse{}
	_body, _err := client.ObtainCloudAccountRoleAccessCredentialWithOptions(instanceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries credential information and retrieves the credential plaintext.
//
// Description:
//
// This API performs authentication and authorization based on an access token issued by IDaaS.
//
// Ensure that the access token passed in has the functional authorization to obtain static credentials for the built-in Privileged Access Management (PAM) application in IDaaS.
//
// > The corresponding scope is `urn:cloud:idaas:pam|credential:obtain`.
//
// @param request - ObtainCredentialRequest
//
// @param headers - ObtainCredentialHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ObtainCredentialResponse
func (client *Client) ObtainCredentialWithOptions(instanceId *string, request *ObtainCredentialRequest, headers *ObtainCredentialHeaders, runtime *dara.RuntimeOptions) (_result *ObtainCredentialResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CredentialIdentifier) {
		query["credentialIdentifier"] = request.CredentialIdentifier
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ObtainCredential"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/credentials/_/actions/obtain"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ObtainCredentialResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries credential information and retrieves the credential plaintext.
//
// Description:
//
// This API performs authentication and authorization based on an access token issued by IDaaS.
//
// Ensure that the access token passed in has the functional authorization to obtain static credentials for the built-in Privileged Access Management (PAM) application in IDaaS.
//
// > The corresponding scope is `urn:cloud:idaas:pam|credential:obtain`.
//
// @param request - ObtainCredentialRequest
//
// @return ObtainCredentialResponse
func (client *Client) ObtainCredential(instanceId *string, request *ObtainCredentialRequest) (_result *ObtainCredentialResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &ObtainCredentialHeaders{}
	_result = &ObtainCredentialResponse{}
	_body, _err := client.ObtainCredentialWithOptions(instanceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the plaintext of a JWT authentication token.
//
// Description:
//
// This API performs authentication and authorization based on an access token issued by IDaaS.
//
// Ensure that the provided access token is authorized to access the "Obtain Authentication Token" feature of the built-in Privileged Access Management (PAM) application in IDaaS.
//
// > The corresponding scope is `urn:cloud:idaas:pam|authentication_token:obtain`.
//
// @param request - ObtainJwtAuthenticationTokenRequest
//
// @param headers - ObtainJwtAuthenticationTokenHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ObtainJwtAuthenticationTokenResponse
func (client *Client) ObtainJwtAuthenticationTokenWithOptions(instanceId *string, request *ObtainJwtAuthenticationTokenRequest, headers *ObtainJwtAuthenticationTokenHeaders, runtime *dara.RuntimeOptions) (_result *ObtainJwtAuthenticationTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.AuthenticationTokenId) {
		body["authenticationTokenId"] = request.AuthenticationTokenId
	}

	if !dara.IsNil(request.ConsumerId) {
		body["consumerId"] = request.ConsumerId
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ObtainJwtAuthenticationToken"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/authenticationTokens/_/actions/obtainJwt"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ObtainJwtAuthenticationTokenResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the plaintext of a JWT authentication token.
//
// Description:
//
// This API performs authentication and authorization based on an access token issued by IDaaS.
//
// Ensure that the provided access token is authorized to access the "Obtain Authentication Token" feature of the built-in Privileged Access Management (PAM) application in IDaaS.
//
// > The corresponding scope is `urn:cloud:idaas:pam|authentication_token:obtain`.
//
// @param request - ObtainJwtAuthenticationTokenRequest
//
// @return ObtainJwtAuthenticationTokenResponse
func (client *Client) ObtainJwtAuthenticationToken(instanceId *string, request *ObtainJwtAuthenticationTokenRequest) (_result *ObtainJwtAuthenticationTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &ObtainJwtAuthenticationTokenHeaders{}
	_result = &ObtainJwtAuthenticationTokenResponse{}
	_body, _err := client.ObtainJwtAuthenticationTokenWithOptions(instanceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a JWT authentication token based on a derived short token.
//
// @param request - ObtainJwtAuthenticationTokenByDerivedShortTokenRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ObtainJwtAuthenticationTokenByDerivedShortTokenResponse
func (client *Client) ObtainJwtAuthenticationTokenByDerivedShortTokenWithOptions(instanceId *string, request *ObtainJwtAuthenticationTokenByDerivedShortTokenRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ObtainJwtAuthenticationTokenByDerivedShortTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DerivedShortToken) {
		body["derivedShortToken"] = request.DerivedShortToken
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ObtainJwtAuthenticationTokenByDerivedShortToken"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/authenticationTokens/_/actions/obtainJwtByDerivedShortToken"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ObtainJwtAuthenticationTokenByDerivedShortTokenResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a JWT authentication token based on a derived short token.
//
// @param request - ObtainJwtAuthenticationTokenByDerivedShortTokenRequest
//
// @return ObtainJwtAuthenticationTokenByDerivedShortTokenResponse
func (client *Client) ObtainJwtAuthenticationTokenByDerivedShortToken(instanceId *string, request *ObtainJwtAuthenticationTokenByDerivedShortTokenRequest) (_result *ObtainJwtAuthenticationTokenByDerivedShortTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ObtainJwtAuthenticationTokenByDerivedShortTokenResponse{}
	_body, _err := client.ObtainJwtAuthenticationTokenByDerivedShortTokenWithOptions(instanceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies information about an Employee Identity and Access Management (EIAM) group.
//
// @param request - PatchGroupRequest
//
// @param headers - PatchGroupHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return PatchGroupResponse
func (client *Client) PatchGroupWithOptions(instanceId *string, applicationId *string, groupId *string, request *PatchGroupRequest, headers *PatchGroupHeaders, runtime *dara.RuntimeOptions) (_result *PatchGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.GroupName) {
		body["groupName"] = request.GroupName
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("PatchGroup"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/" + dara.PercentEncode(dara.StringValue(applicationId)) + "/groups/" + dara.PercentEncode(dara.StringValue(groupId))),
		Method:      dara.String("PATCH"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("none"),
	}
	_result = &PatchGroupResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies information about an Employee Identity and Access Management (EIAM) group.
//
// @param request - PatchGroupRequest
//
// @return PatchGroupResponse
func (client *Client) PatchGroup(instanceId *string, applicationId *string, groupId *string, request *PatchGroupRequest) (_result *PatchGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &PatchGroupHeaders{}
	_result = &PatchGroupResponse{}
	_body, _err := client.PatchGroupWithOptions(instanceId, applicationId, groupId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies an EIAM organizational unit.
//
// Description:
//
// The operation conforms to the HTTP PATCH request method. The value of a parameter is modified only if the parameter is specified in the request.
//
// @param request - PatchOrganizationalUnitRequest
//
// @param headers - PatchOrganizationalUnitHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return PatchOrganizationalUnitResponse
func (client *Client) PatchOrganizationalUnitWithOptions(instanceId *string, applicationId *string, organizationalUnitId *string, request *PatchOrganizationalUnitRequest, headers *PatchOrganizationalUnitHeaders, runtime *dara.RuntimeOptions) (_result *PatchOrganizationalUnitResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.OrganizationalUnitName) {
		body["organizationalUnitName"] = request.OrganizationalUnitName
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("PatchOrganizationalUnit"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/" + dara.PercentEncode(dara.StringValue(applicationId)) + "/organizationalUnits/" + dara.PercentEncode(dara.StringValue(organizationalUnitId))),
		Method:      dara.String("PATCH"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("none"),
	}
	_result = &PatchOrganizationalUnitResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies an EIAM organizational unit.
//
// Description:
//
// The operation conforms to the HTTP PATCH request method. The value of a parameter is modified only if the parameter is specified in the request.
//
// @param request - PatchOrganizationalUnitRequest
//
// @return PatchOrganizationalUnitResponse
func (client *Client) PatchOrganizationalUnit(instanceId *string, applicationId *string, organizationalUnitId *string, request *PatchOrganizationalUnitRequest) (_result *PatchOrganizationalUnitResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &PatchOrganizationalUnitHeaders{}
	_result = &PatchOrganizationalUnitResponse{}
	_body, _err := client.PatchOrganizationalUnitWithOptions(instanceId, applicationId, organizationalUnitId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Moves an organizational unit.
//
// @param request - PatchOrganizationalUnitParentIdRequest
//
// @param headers - PatchOrganizationalUnitParentIdHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return PatchOrganizationalUnitParentIdResponse
func (client *Client) PatchOrganizationalUnitParentIdWithOptions(instanceId *string, applicationId *string, organizationalUnitId *string, request *PatchOrganizationalUnitParentIdRequest, headers *PatchOrganizationalUnitParentIdHeaders, runtime *dara.RuntimeOptions) (_result *PatchOrganizationalUnitParentIdResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ParentId) {
		body["parentId"] = request.ParentId
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("PatchOrganizationalUnitParentId"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/" + dara.PercentEncode(dara.StringValue(applicationId)) + "/organizationalUnits/" + dara.PercentEncode(dara.StringValue(organizationalUnitId)) + "/parentId"),
		Method:      dara.String("PATCH"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("none"),
	}
	_result = &PatchOrganizationalUnitParentIdResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Moves an organizational unit.
//
// @param request - PatchOrganizationalUnitParentIdRequest
//
// @return PatchOrganizationalUnitParentIdResponse
func (client *Client) PatchOrganizationalUnitParentId(instanceId *string, applicationId *string, organizationalUnitId *string, request *PatchOrganizationalUnitParentIdRequest) (_result *PatchOrganizationalUnitParentIdResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &PatchOrganizationalUnitParentIdHeaders{}
	_result = &PatchOrganizationalUnitParentIdResponse{}
	_body, _err := client.PatchOrganizationalUnitParentIdWithOptions(instanceId, applicationId, organizationalUnitId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies an Employee Identity and Access Management (EIAM) account.
//
// Description:
//
// The operation conforms to the HTTP PATCH request method. The value of a parameter is modified only if the parameter is specified in the request.
//
// @param request - PatchUserRequest
//
// @param headers - PatchUserHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return PatchUserResponse
func (client *Client) PatchUserWithOptions(instanceId *string, applicationId *string, userId *string, request *PatchUserRequest, headers *PatchUserHeaders, runtime *dara.RuntimeOptions) (_result *PatchUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.CustomFields) {
		body["customFields"] = request.CustomFields
	}

	if !dara.IsNil(request.DisplayName) {
		body["displayName"] = request.DisplayName
	}

	if !dara.IsNil(request.Email) {
		body["email"] = request.Email
	}

	if !dara.IsNil(request.EmailVerified) {
		body["emailVerified"] = request.EmailVerified
	}

	if !dara.IsNil(request.PhoneNumber) {
		body["phoneNumber"] = request.PhoneNumber
	}

	if !dara.IsNil(request.PhoneNumberVerified) {
		body["phoneNumberVerified"] = request.PhoneNumberVerified
	}

	if !dara.IsNil(request.PhoneRegion) {
		body["phoneRegion"] = request.PhoneRegion
	}

	if !dara.IsNil(request.Username) {
		body["username"] = request.Username
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("PatchUser"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/" + dara.PercentEncode(dara.StringValue(applicationId)) + "/users/" + dara.PercentEncode(dara.StringValue(userId))),
		Method:      dara.String("PATCH"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("none"),
	}
	_result = &PatchUserResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies an Employee Identity and Access Management (EIAM) account.
//
// Description:
//
// The operation conforms to the HTTP PATCH request method. The value of a parameter is modified only if the parameter is specified in the request.
//
// @param request - PatchUserRequest
//
// @return PatchUserResponse
func (client *Client) PatchUser(instanceId *string, applicationId *string, userId *string, request *PatchUserRequest) (_result *PatchUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &PatchUserHeaders{}
	_result = &PatchUserResponse{}
	_body, _err := client.PatchUserWithOptions(instanceId, applicationId, userId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Recovers an authentication token.
//
// Description:
//
// This API authenticates and authorizes requests based on an access token issued by IDaaS.
//
// Make sure that the access token you pass is authorized with the Manage Authentication Tokens permission for the built-in Privileged Access Management (PAM) application in IDaaS.
//
// > The corresponding scope is `urn:cloud:idaas:pam|authentication_token:manage`.
//
//	Notice: Currently, only JWT authentication tokens support this operation.
//
// @param request - ReinstateAuthenticationTokenRequest
//
// @param headers - ReinstateAuthenticationTokenHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ReinstateAuthenticationTokenResponse
func (client *Client) ReinstateAuthenticationTokenWithOptions(instanceId *string, request *ReinstateAuthenticationTokenRequest, headers *ReinstateAuthenticationTokenHeaders, runtime *dara.RuntimeOptions) (_result *ReinstateAuthenticationTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Token) {
		body["token"] = request.Token
	}

	if !dara.IsNil(request.TokenTypeHint) {
		body["token_type_hint"] = request.TokenTypeHint
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ReinstateAuthenticationToken"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/authenticationTokens/_/actions/reinstate"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("none"),
	}
	_result = &ReinstateAuthenticationTokenResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Recovers an authentication token.
//
// Description:
//
// This API authenticates and authorizes requests based on an access token issued by IDaaS.
//
// Make sure that the access token you pass is authorized with the Manage Authentication Tokens permission for the built-in Privileged Access Management (PAM) application in IDaaS.
//
// > The corresponding scope is `urn:cloud:idaas:pam|authentication_token:manage`.
//
//	Notice: Currently, only JWT authentication tokens support this operation.
//
// @param request - ReinstateAuthenticationTokenRequest
//
// @return ReinstateAuthenticationTokenResponse
func (client *Client) ReinstateAuthenticationToken(instanceId *string, request *ReinstateAuthenticationTokenRequest) (_result *ReinstateAuthenticationTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &ReinstateAuthenticationTokenHeaders{}
	_result = &ReinstateAuthenticationTokenResponse{}
	_body, _err := client.ReinstateAuthenticationTokenWithOptions(instanceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Recovers an authentication token based on the consumer.
//
// Description:
//
// This API authenticates and authorizes requests based on an access token issued by IDaaS.
//
// Ensure that the provided access token is authorized to manage authentication tokens in the built-in Privileged Access Management (PAM) application of IDaaS.
//
// > The corresponding scope is `urn:cloud:idaas:pam|authentication_token:manage`.
//
//	Notice: Currently, only JWT authentication tokens support this operation.
//
// @param request - ReinstateAuthenticationTokenByConsumerRequest
//
// @param headers - ReinstateAuthenticationTokenByConsumerHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ReinstateAuthenticationTokenByConsumerResponse
func (client *Client) ReinstateAuthenticationTokenByConsumerWithOptions(instanceId *string, request *ReinstateAuthenticationTokenByConsumerRequest, headers *ReinstateAuthenticationTokenByConsumerHeaders, runtime *dara.RuntimeOptions) (_result *ReinstateAuthenticationTokenByConsumerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ConsumerId) {
		body["consumerId"] = request.ConsumerId
	}

	if !dara.IsNil(request.CredentialProviderIdentifier) {
		body["credentialProviderIdentifier"] = request.CredentialProviderIdentifier
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ReinstateAuthenticationTokenByConsumer"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/authenticationTokens/_/actions/reinstateByConsumer"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("none"),
	}
	_result = &ReinstateAuthenticationTokenByConsumerResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Recovers an authentication token based on the consumer.
//
// Description:
//
// This API authenticates and authorizes requests based on an access token issued by IDaaS.
//
// Ensure that the provided access token is authorized to manage authentication tokens in the built-in Privileged Access Management (PAM) application of IDaaS.
//
// > The corresponding scope is `urn:cloud:idaas:pam|authentication_token:manage`.
//
//	Notice: Currently, only JWT authentication tokens support this operation.
//
// @param request - ReinstateAuthenticationTokenByConsumerRequest
//
// @return ReinstateAuthenticationTokenByConsumerResponse
func (client *Client) ReinstateAuthenticationTokenByConsumer(instanceId *string, request *ReinstateAuthenticationTokenByConsumerRequest) (_result *ReinstateAuthenticationTokenByConsumerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &ReinstateAuthenticationTokenByConsumerHeaders{}
	_result = &ReinstateAuthenticationTokenByConsumerResponse{}
	_body, _err := client.ReinstateAuthenticationTokenByConsumerWithOptions(instanceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Removes an EIAM account from one or more EIAM organizational units. The operation succeeds even if the account is not in the specified organizational units.
//
// @param request - RemoveUserFromOrganizationalUnitsRequest
//
// @param headers - RemoveUserFromOrganizationalUnitsHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RemoveUserFromOrganizationalUnitsResponse
func (client *Client) RemoveUserFromOrganizationalUnitsWithOptions(instanceId *string, applicationId *string, userId *string, request *RemoveUserFromOrganizationalUnitsRequest, headers *RemoveUserFromOrganizationalUnitsHeaders, runtime *dara.RuntimeOptions) (_result *RemoveUserFromOrganizationalUnitsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.OrganizationalUnitIds) {
		body["organizationalUnitIds"] = request.OrganizationalUnitIds
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RemoveUserFromOrganizationalUnits"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/" + dara.PercentEncode(dara.StringValue(applicationId)) + "/users/" + dara.PercentEncode(dara.StringValue(userId)) + "/actions/removeUserFromOrganizationalUnits"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("none"),
	}
	_result = &RemoveUserFromOrganizationalUnitsResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Removes an EIAM account from one or more EIAM organizational units. The operation succeeds even if the account is not in the specified organizational units.
//
// @param request - RemoveUserFromOrganizationalUnitsRequest
//
// @return RemoveUserFromOrganizationalUnitsResponse
func (client *Client) RemoveUserFromOrganizationalUnits(instanceId *string, applicationId *string, userId *string, request *RemoveUserFromOrganizationalUnitsRequest) (_result *RemoveUserFromOrganizationalUnitsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &RemoveUserFromOrganizationalUnitsHeaders{}
	_result = &RemoveUserFromOrganizationalUnitsResponse{}
	_body, _err := client.RemoveUserFromOrganizationalUnitsWithOptions(instanceId, applicationId, userId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Removes multiple Employee Identity and Access Management (EIAM) accounts from an EIAM group. If an account does not belong to the group, the removal succeeds by default.
//
// @param request - RemoveUsersFromGroupRequest
//
// @param headers - RemoveUsersFromGroupHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RemoveUsersFromGroupResponse
func (client *Client) RemoveUsersFromGroupWithOptions(instanceId *string, applicationId *string, groupId *string, request *RemoveUsersFromGroupRequest, headers *RemoveUsersFromGroupHeaders, runtime *dara.RuntimeOptions) (_result *RemoveUsersFromGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.UserIds) {
		body["userIds"] = request.UserIds
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RemoveUsersFromGroup"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/" + dara.PercentEncode(dara.StringValue(applicationId)) + "/groups/" + dara.PercentEncode(dara.StringValue(groupId)) + "/actions/removeUsersFromGroup"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("none"),
	}
	_result = &RemoveUsersFromGroupResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Removes multiple Employee Identity and Access Management (EIAM) accounts from an EIAM group. If an account does not belong to the group, the removal succeeds by default.
//
// @param request - RemoveUsersFromGroupRequest
//
// @return RemoveUsersFromGroupResponse
func (client *Client) RemoveUsersFromGroup(instanceId *string, applicationId *string, groupId *string, request *RemoveUsersFromGroupRequest) (_result *RemoveUsersFromGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &RemoveUsersFromGroupHeaders{}
	_result = &RemoveUsersFromGroupResponse{}
	_body, _err := client.RemoveUsersFromGroupWithOptions(instanceId, applicationId, groupId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Revokes an authentication token.
//
// Description:
//
// This API uses an access token issued by IDaaS for authentication and authorization.
//
// Ensure that the provided access token is authorized to manage authentication tokens for the built-in Privileged Access Management (PAM) application in IDaaS.
//
// > The corresponding scope is `urn:cloud:idaas:pam|authentication_token:manage`.
//
//	Notice: Currently, only JWT-based authentication tokens support this operation.
//
// @param request - RevokeAuthenticationTokenRequest
//
// @param headers - RevokeAuthenticationTokenHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RevokeAuthenticationTokenResponse
func (client *Client) RevokeAuthenticationTokenWithOptions(instanceId *string, request *RevokeAuthenticationTokenRequest, headers *RevokeAuthenticationTokenHeaders, runtime *dara.RuntimeOptions) (_result *RevokeAuthenticationTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Token) {
		body["token"] = request.Token
	}

	if !dara.IsNil(request.TokenTypeHint) {
		body["token_type_hint"] = request.TokenTypeHint
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RevokeAuthenticationToken"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/authenticationTokens/_/actions/revoke"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("none"),
	}
	_result = &RevokeAuthenticationTokenResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Revokes an authentication token.
//
// Description:
//
// This API uses an access token issued by IDaaS for authentication and authorization.
//
// Ensure that the provided access token is authorized to manage authentication tokens for the built-in Privileged Access Management (PAM) application in IDaaS.
//
// > The corresponding scope is `urn:cloud:idaas:pam|authentication_token:manage`.
//
//	Notice: Currently, only JWT-based authentication tokens support this operation.
//
// @param request - RevokeAuthenticationTokenRequest
//
// @return RevokeAuthenticationTokenResponse
func (client *Client) RevokeAuthenticationToken(instanceId *string, request *RevokeAuthenticationTokenRequest) (_result *RevokeAuthenticationTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &RevokeAuthenticationTokenHeaders{}
	_result = &RevokeAuthenticationTokenResponse{}
	_body, _err := client.RevokeAuthenticationTokenWithOptions(instanceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Revokes an authentication token based on the consumer.
//
// Description:
//
// This API performs identity authentication and authorization based on the access token issued by IDaaS.
//
// Ensure that the access token you pass has the required permissions to access the "Manage Authentication Tokens" feature of the built-in Privileged Access Management (PAM) application in IDaaS.
//
// > The corresponding scope is `urn:cloud:idaas:pam|authentication_token:manage`.
//
//	Notice: Currently, only JWT authentication tokens support this operation.
//
// @param request - RevokeAuthenticationTokenByConsumerRequest
//
// @param headers - RevokeAuthenticationTokenByConsumerHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RevokeAuthenticationTokenByConsumerResponse
func (client *Client) RevokeAuthenticationTokenByConsumerWithOptions(instanceId *string, request *RevokeAuthenticationTokenByConsumerRequest, headers *RevokeAuthenticationTokenByConsumerHeaders, runtime *dara.RuntimeOptions) (_result *RevokeAuthenticationTokenByConsumerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ConsumerId) {
		body["consumerId"] = request.ConsumerId
	}

	if !dara.IsNil(request.CredentialProviderIdentifier) {
		body["credentialProviderIdentifier"] = request.CredentialProviderIdentifier
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RevokeAuthenticationTokenByConsumer"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/authenticationTokens/_/actions/revokeByConsumer"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("none"),
	}
	_result = &RevokeAuthenticationTokenByConsumerResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Revokes an authentication token based on the consumer.
//
// Description:
//
// This API performs identity authentication and authorization based on the access token issued by IDaaS.
//
// Ensure that the access token you pass has the required permissions to access the "Manage Authentication Tokens" feature of the built-in Privileged Access Management (PAM) application in IDaaS.
//
// > The corresponding scope is `urn:cloud:idaas:pam|authentication_token:manage`.
//
//	Notice: Currently, only JWT authentication tokens support this operation.
//
// @param request - RevokeAuthenticationTokenByConsumerRequest
//
// @return RevokeAuthenticationTokenByConsumerResponse
func (client *Client) RevokeAuthenticationTokenByConsumer(instanceId *string, request *RevokeAuthenticationTokenByConsumerRequest) (_result *RevokeAuthenticationTokenByConsumerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &RevokeAuthenticationTokenByConsumerHeaders{}
	_result = &RevokeAuthenticationTokenByConsumerResponse{}
	_body, _err := client.RevokeAuthenticationTokenByConsumerWithOptions(instanceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Revokes a specified access token or refresh token.
//
// @param request - RevokeTokenRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RevokeTokenResponse
func (client *Client) RevokeTokenWithOptions(instanceId *string, applicationId *string, request *RevokeTokenRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *RevokeTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientId) {
		query["client_id"] = request.ClientId
	}

	if !dara.IsNil(request.ClientSecret) {
		query["client_secret"] = request.ClientSecret
	}

	if !dara.IsNil(request.Token) {
		query["token"] = request.Token
	}

	if !dara.IsNil(request.TokenTypeHint) {
		query["token_type_hint"] = request.TokenTypeHint
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RevokeToken"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/" + dara.PercentEncode(dara.StringValue(applicationId)) + "/oauth2/revoke"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &RevokeTokenResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Revokes a specified access token or refresh token.
//
// @param request - RevokeTokenRequest
//
// @return RevokeTokenResponse
func (client *Client) RevokeToken(instanceId *string, applicationId *string, request *RevokeTokenRequest) (_result *RevokeTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &RevokeTokenResponse{}
	_body, _err := client.RevokeTokenWithOptions(instanceId, applicationId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Sets the primary organization for an EIAM account. This operation removes the account from the old primary organization and adds it to the new one.
//
// @param request - SetUserPrimaryOrganizationalUnitRequest
//
// @param headers - SetUserPrimaryOrganizationalUnitHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetUserPrimaryOrganizationalUnitResponse
func (client *Client) SetUserPrimaryOrganizationalUnitWithOptions(instanceId *string, applicationId *string, userId *string, request *SetUserPrimaryOrganizationalUnitRequest, headers *SetUserPrimaryOrganizationalUnitHeaders, runtime *dara.RuntimeOptions) (_result *SetUserPrimaryOrganizationalUnitResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.OrganizationalUnitId) {
		body["organizationalUnitId"] = request.OrganizationalUnitId
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetUserPrimaryOrganizationalUnit"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/" + dara.PercentEncode(dara.StringValue(applicationId)) + "/users/" + dara.PercentEncode(dara.StringValue(userId)) + "/actions/setUserPrimaryOrganizationalUnit"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("none"),
	}
	_result = &SetUserPrimaryOrganizationalUnitResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sets the primary organization for an EIAM account. This operation removes the account from the old primary organization and adds it to the new one.
//
// @param request - SetUserPrimaryOrganizationalUnitRequest
//
// @return SetUserPrimaryOrganizationalUnitResponse
func (client *Client) SetUserPrimaryOrganizationalUnit(instanceId *string, applicationId *string, userId *string, request *SetUserPrimaryOrganizationalUnitRequest) (_result *SetUserPrimaryOrganizationalUnitResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &SetUserPrimaryOrganizationalUnitHeaders{}
	_result = &SetUserPrimaryOrganizationalUnitResponse{}
	_body, _err := client.SetUserPrimaryOrganizationalUnitWithOptions(instanceId, applicationId, userId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the password information of a specified EIAM account.
//
// @param request - UpdateUserPasswordRequest
//
// @param headers - UpdateUserPasswordHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateUserPasswordResponse
func (client *Client) UpdateUserPasswordWithOptions(instanceId *string, applicationId *string, userId *string, request *UpdateUserPasswordRequest, headers *UpdateUserPasswordHeaders, runtime *dara.RuntimeOptions) (_result *UpdateUserPasswordResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Password) {
		body["password"] = request.Password
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.Authorization) {
		realHeaders["Authorization"] = dara.String(dara.ToString(dara.StringValue(headers.Authorization)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateUserPassword"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/" + dara.PercentEncode(dara.StringValue(applicationId)) + "/users/" + dara.PercentEncode(dara.StringValue(userId)) + "/actions/updateUserPassword"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("none"),
	}
	_result = &UpdateUserPasswordResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the password information of a specified EIAM account.
//
// @param request - UpdateUserPasswordRequest
//
// @return UpdateUserPasswordResponse
func (client *Client) UpdateUserPassword(instanceId *string, applicationId *string, userId *string, request *UpdateUserPasswordRequest) (_result *UpdateUserPasswordResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &UpdateUserPasswordHeaders{}
	_result = &UpdateUserPasswordResponse{}
	_body, _err := client.UpdateUserPasswordWithOptions(instanceId, applicationId, userId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Validates an authentication token.
//
// Description:
//
//	Notice: Currently, only JWT authentication tokens support this operation.</notice>
//
// @param request - ValidateAuthenticationTokenRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ValidateAuthenticationTokenResponse
func (client *Client) ValidateAuthenticationTokenWithOptions(instanceId *string, request *ValidateAuthenticationTokenRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ValidateAuthenticationTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Token) {
		body["token"] = request.Token
	}

	if !dara.IsNil(request.TokenTypeHint) {
		body["token_type_hint"] = request.TokenTypeHint
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ValidateAuthenticationToken"),
		Version:     dara.String("2022-02-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/v2/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/authenticationTokens/_/actions/validate"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("Anonymous"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ValidateAuthenticationTokenResponse{}
	_body, _err := client.DoROARequest(params.Action, params.Version, params.Protocol, params.Method, params.AuthType, params.Pathname, params.BodyType, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Validates an authentication token.
//
// Description:
//
//	Notice: Currently, only JWT authentication tokens support this operation.</notice>
//
// @param request - ValidateAuthenticationTokenRequest
//
// @return ValidateAuthenticationTokenResponse
func (client *Client) ValidateAuthenticationToken(instanceId *string, request *ValidateAuthenticationTokenRequest) (_result *ValidateAuthenticationTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ValidateAuthenticationTokenResponse{}
	_body, _err := client.ValidateAuthenticationTokenWithOptions(instanceId, request, headers, runtime)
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
