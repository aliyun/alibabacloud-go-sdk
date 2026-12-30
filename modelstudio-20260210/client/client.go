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
	client.ProductId = dara.String("ModelStudio")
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
	client.Endpoint, _err = client.GetEndpoint(dara.String("modelstudio"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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
// Creates an account and directly adds a member.
//
// @param request - AddOrganizationMemberRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddOrganizationMemberResponse
func (client *Client) AddOrganizationMemberWithOptions(request *AddOrganizationMemberRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *AddOrganizationMemberResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AccountName) {
		query["AccountName"] = request.AccountName
	}

	if !dara.IsNil(request.OrgRoleCode) {
		query["OrgRoleCode"] = request.OrgRoleCode
	}

	if !dara.IsNil(request.SpecType) {
		query["SpecType"] = request.SpecType
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddOrganizationMember"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/tokenplan/organization/member-additions"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &AddOrganizationMemberResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an account and directly adds a member.
//
// @param request - AddOrganizationMemberRequest
//
// @return AddOrganizationMemberResponse
func (client *Client) AddOrganizationMember(request *AddOrganizationMemberRequest) (_result *AddOrganizationMemberResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &AddOrganizationMemberResponse{}
	_body, _err := client.AddOrganizationMemberWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Assigns seats to member accounts in batches.
//
// @param request - BatchAssignSeatsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BatchAssignSeatsResponse
func (client *Client) BatchAssignSeatsWithOptions(request *BatchAssignSeatsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *BatchAssignSeatsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AccountIds) {
		query["AccountIds"] = request.AccountIds
	}

	if !dara.IsNil(request.Locale) {
		query["Locale"] = request.Locale
	}

	if !dara.IsNil(request.SeatType) {
		query["SeatType"] = request.SeatType
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("BatchAssignSeats"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/tokenplan/subscription/seat-assignments"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &BatchAssignSeatsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Assigns seats to member accounts in batches.
//
// @param request - BatchAssignSeatsRequest
//
// @return BatchAssignSeatsResponse
func (client *Client) BatchAssignSeats(request *BatchAssignSeatsRequest) (_result *BatchAssignSeatsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &BatchAssignSeatsResponse{}
	_body, _err := client.BatchAssignSeatsWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Revokes member-level seats in bulk.
//
// @param tmpReq - BatchRevokeSeatsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BatchRevokeSeatsResponse
func (client *Client) BatchRevokeSeatsWithOptions(tmpReq *BatchRevokeSeatsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *BatchRevokeSeatsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &BatchRevokeSeatsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Items) {
		request.ItemsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Items, dara.String("Items"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.ItemsShrink) {
		query["Items"] = request.ItemsShrink
	}

	if !dara.IsNil(request.Locale) {
		query["Locale"] = request.Locale
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("BatchRevokeSeats"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/tokenplan/subscription/seat-revocations"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &BatchRevokeSeatsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Revokes member-level seats in bulk.
//
// @param request - BatchRevokeSeatsRequest
//
// @return BatchRevokeSeatsResponse
func (client *Client) BatchRevokeSeats(request *BatchRevokeSeatsRequest) (_result *BatchRevokeSeatsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &BatchRevokeSeatsResponse{}
	_body, _err := client.BatchRevokeSeatsWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an API key as an authentication credential before you use large models or applications in Alibaba Cloud Model Studio.
//
// @param request - CreateApiKeyRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateApiKeyResponse
func (client *Client) CreateApiKeyWithOptions(request *CreateApiKeyRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateApiKeyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		query["description"] = request.Description
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["workspaceId"] = request.WorkspaceId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Auth) {
		body["auth"] = request.Auth
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateApiKey"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/modelstudio/apikeys"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateApiKeyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an API key as an authentication credential before you use large models or applications in Alibaba Cloud Model Studio.
//
// @param request - CreateApiKeyRequest
//
// @return CreateApiKeyResponse
func (client *Client) CreateApiKey(request *CreateApiKeyRequest) (_result *CreateApiKeyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateApiKeyResponse{}
	_body, _err := client.CreateApiKeyWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an invitation link for a TokenPlan member.
//
// Description:
//
// A user can have only one valid invitation link.
//
// If the user already has a valid invitation link, this operation returns the existing link.
//
// To create a new link, call the RevokeTokenPlanInviteLink operation to invalidate the current link.
//
// This operation returns only the generated token. The invitation link is concatenated in the following format: `https://{host}/accept-invite?token=[token]&orgId=[orgId]`.
//
//   - For the China site, the host is tokenplan-enterprise.bailian.aliyunportal.com.
//
//   - For the international site, the host is tokenplan-enterprise.modelstudio.aliyunportal.com.
//
// @param request - CreateTokenPlanInviteLinkRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateTokenPlanInviteLinkResponse
func (client *Client) CreateTokenPlanInviteLinkWithOptions(request *CreateTokenPlanInviteLinkRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateTokenPlanInviteLinkResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ExpireType) {
		query["ExpireType"] = request.ExpireType
	}

	if !dara.IsNil(request.SsoSource) {
		query["SsoSource"] = request.SsoSource
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateTokenPlanInviteLink"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/tokenplan/invite/link/create"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateTokenPlanInviteLinkResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an invitation link for a TokenPlan member.
//
// Description:
//
// A user can have only one valid invitation link.
//
// If the user already has a valid invitation link, this operation returns the existing link.
//
// To create a new link, call the RevokeTokenPlanInviteLink operation to invalidate the current link.
//
// This operation returns only the generated token. The invitation link is concatenated in the following format: `https://{host}/accept-invite?token=[token]&orgId=[orgId]`.
//
//   - For the China site, the host is tokenplan-enterprise.bailian.aliyunportal.com.
//
//   - For the international site, the host is tokenplan-enterprise.modelstudio.aliyunportal.com.
//
// @param request - CreateTokenPlanInviteLinkRequest
//
// @return CreateTokenPlanInviteLinkResponse
func (client *Client) CreateTokenPlanInviteLink(request *CreateTokenPlanInviteLinkRequest) (_result *CreateTokenPlanInviteLinkResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateTokenPlanInviteLinkResponse{}
	_body, _err := client.CreateTokenPlanInviteLinkWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a UAC API key.
//
// @param request - CreateTokenPlanKeyRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateTokenPlanKeyResponse
func (client *Client) CreateTokenPlanKeyWithOptions(request *CreateTokenPlanKeyRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateTokenPlanKeyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AccountId) {
		query["AccountId"] = request.AccountId
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateTokenPlanKey"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/tokenplan/api-keys"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateTokenPlanKeyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a UAC API key.
//
// @param request - CreateTokenPlanKeyRequest
//
// @return CreateTokenPlanKeyResponse
func (client *Client) CreateTokenPlanKey(request *CreateTokenPlanKeyRequest) (_result *CreateTokenPlanKeyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateTokenPlanKeyResponse{}
	_body, _err := client.CreateTokenPlanKeyWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a workspace.
//
// @param request - CreateWorkspaceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateWorkspaceResponse
func (client *Client) CreateWorkspaceWithOptions(request *CreateWorkspaceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateWorkspaceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ServiceSite) {
		query["serviceSite"] = request.ServiceSite
	}

	if !dara.IsNil(request.WorkspaceName) {
		query["workspaceName"] = request.WorkspaceName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateWorkspace"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/modelstudio/workspaces"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateWorkspaceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a workspace.
//
// @param request - CreateWorkspaceRequest
//
// @return CreateWorkspaceResponse
func (client *Client) CreateWorkspace(request *CreateWorkspaceRequest) (_result *CreateWorkspaceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateWorkspaceResponse{}
	_body, _err := client.CreateWorkspaceWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an authentication API key.
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteApiKeyResponse
func (client *Client) DeleteApiKeyWithOptions(apiKeyId *string, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DeleteApiKeyResponse, _err error) {
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteApiKey"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/modelstudio/apikeys/" + dara.PercentEncode(dara.StringValue(apiKeyId))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteApiKeyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an authentication API key.
//
// @return DeleteApiKeyResponse
func (client *Client) DeleteApiKey(apiKeyId *string) (_result *DeleteApiKeyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DeleteApiKeyResponse{}
	_body, _err := client.DeleteApiKeyWithOptions(apiKeyId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a workspace.
//
// Description:
//
// You can delete a workspace only if it meets the following conditional requirements:
//
// 1. The workspace is not the default workspace.
//
// 2. The workspace is not used to purchase other services, such as AMB.
//
// 3. The workspace is not granted to Resource Access Management (RAM) users or RAM roles in permission management.
//
// 4. No resources exist in the workspace, such as API keys, model deployments, or knowledge bases.
//
// @param request - DeleteWorkspaceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteWorkspaceResponse
func (client *Client) DeleteWorkspaceWithOptions(workspaceId *string, request *DeleteWorkspaceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DeleteWorkspaceResponse, _err error) {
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
		Action:      dara.String("DeleteWorkspace"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/modelstudio/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteWorkspaceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a workspace.
//
// Description:
//
// You can delete a workspace only if it meets the following conditional requirements:
//
// 1. The workspace is not the default workspace.
//
// 2. The workspace is not used to purchase other services, such as AMB.
//
// 3. The workspace is not granted to Resource Access Management (RAM) users or RAM roles in permission management.
//
// 4. No resources exist in the workspace, such as API keys, model deployments, or knowledge bases.
//
// @param request - DeleteWorkspaceRequest
//
// @return DeleteWorkspaceResponse
func (client *Client) DeleteWorkspace(workspaceId *string, request *DeleteWorkspaceRequest) (_result *DeleteWorkspaceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DeleteWorkspaceResponse{}
	_body, _err := client.DeleteWorkspaceWithOptions(workspaceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables an API key.
//
// Description:
//
// You cannot disable an API key repeatedly.
//
// @param request - DisableApiKeyRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableApiKeyResponse
func (client *Client) DisableApiKeyWithOptions(apiKeyId *string, request *DisableApiKeyRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DisableApiKeyResponse, _err error) {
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
		Action:      dara.String("DisableApiKey"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/modelstudio/apikeys/" + dara.PercentEncode(dara.StringValue(apiKeyId)) + "/disable"),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableApiKeyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables an API key.
//
// Description:
//
// You cannot disable an API key repeatedly.
//
// @param request - DisableApiKeyRequest
//
// @return DisableApiKeyResponse
func (client *Client) DisableApiKey(apiKeyId *string, request *DisableApiKeyRequest) (_result *DisableApiKeyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DisableApiKeyResponse{}
	_body, _err := client.DisableApiKeyWithOptions(apiKeyId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a shutdown of log delivery of audit logs or inference logs for all models in a specified workspace.
//
// Description:
//
// This operation performs a shutdown of log delivery of audit logs or inference logs for all models in a specified workspace.
//
// ### Before you begin
//
// The identity used to invoke the operation must have access permissions to the target workspace. Before the shutdown of audit logs, you must first perform a shutdown of inference logs for the same workspace.
//
// ### Usage notes
//
// - Currently, only `resourceType=model` and `resourceId=all` are supported.
//
// - If both audit logs and inference logs are enabled, invoke this operation with `telemetryType=InferenceLog` first, and then invoke it with `telemetryType=AuditLog`.
//
// - Repeated invocations with the same configuration after shutdown do not update the configuration again. However, concurrent changes may still return a fault indicating that status changes are too frequent.
//
// - This operation performs a shutdown of the log delivery configuration. The retention of historical logs is managed by the data retention policy in Simple Log Service.
//
// - After a successful invocation, you can query the configuration by using `GetTelemetrySettings`. To re-enable the configuration, invoke `EnableTelemetry`.
//
// @param request - DisableTelemetryRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableTelemetryResponse
func (client *Client) DisableTelemetryWithOptions(request *DisableTelemetryRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DisableTelemetryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Locale) {
		query["locale"] = request.Locale
	}

	if !dara.IsNil(request.ResourceId) {
		query["resourceId"] = request.ResourceId
	}

	if !dara.IsNil(request.ResourceType) {
		query["resourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.TelemetryType) {
		query["telemetryType"] = request.TelemetryType
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["workspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableTelemetry"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/modelstudio/telemetry-settings/disable"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableTelemetryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a shutdown of log delivery of audit logs or inference logs for all models in a specified workspace.
//
// Description:
//
// This operation performs a shutdown of log delivery of audit logs or inference logs for all models in a specified workspace.
//
// ### Before you begin
//
// The identity used to invoke the operation must have access permissions to the target workspace. Before the shutdown of audit logs, you must first perform a shutdown of inference logs for the same workspace.
//
// ### Usage notes
//
// - Currently, only `resourceType=model` and `resourceId=all` are supported.
//
// - If both audit logs and inference logs are enabled, invoke this operation with `telemetryType=InferenceLog` first, and then invoke it with `telemetryType=AuditLog`.
//
// - Repeated invocations with the same configuration after shutdown do not update the configuration again. However, concurrent changes may still return a fault indicating that status changes are too frequent.
//
// - This operation performs a shutdown of the log delivery configuration. The retention of historical logs is managed by the data retention policy in Simple Log Service.
//
// - After a successful invocation, you can query the configuration by using `GetTelemetrySettings`. To re-enable the configuration, invoke `EnableTelemetry`.
//
// @param request - DisableTelemetryRequest
//
// @return DisableTelemetryResponse
func (client *Client) DisableTelemetry(request *DisableTelemetryRequest) (_result *DisableTelemetryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DisableTelemetryResponse{}
	_body, _err := client.DisableTelemetryWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables an API key.
//
// Description:
//
// You cannot enable an API key multiple times.
//
// @param request - EnableApiKeyRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableApiKeyResponse
func (client *Client) EnableApiKeyWithOptions(apiKeyId *string, request *EnableApiKeyRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *EnableApiKeyResponse, _err error) {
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
		Action:      dara.String("EnableApiKey"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/modelstudio/apikeys/" + dara.PercentEncode(dara.StringValue(apiKeyId)) + "/enable"),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableApiKeyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables an API key.
//
// Description:
//
// You cannot enable an API key multiple times.
//
// @param request - EnableApiKeyRequest
//
// @return EnableApiKeyResponse
func (client *Client) EnableApiKey(apiKeyId *string, request *EnableApiKeyRequest) (_result *EnableApiKeyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &EnableApiKeyResponse{}
	_body, _err := client.EnableApiKeyWithOptions(apiKeyId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables audit or inference log delivery for all models in a specified workspace.
//
// Description:
//
// *Make sure that you fully understand the [Billable methods and pricing](https://www.alibabacloud.com/help/en/sls/billing-overview/) of Simple Log Service before you invoke this operation.**
//
// This operation enables model log telemetry for a specified workspace and configures log delivery to a log storage instance after initialization.
//
// The following telemetry types are supported:
//
// - **Model audit logs**: Records information such as the request identity, model name, duration, invocation status, and usage of model invocations.
//
// - **Model inference logs**: Records the input and output information of model invocations.
//
// ### Before you begin
//
// 1. Simple Log Service is activated, and the service-linked role for Simple Log Service is authorized.
//
// 2. The caller has access permissions to the target workspace.
//
// 3. You have called `InitTelemetryStoreInstance` to initialize the storage instance for the corresponding log type, and confirmed that `instanceStatus` is `Ready` by calling `GetTelemetryStoreInstance`.
//
// 4. Before enabling inference logs, you must first enable audit logs for the same workspace.
//
// The mapping between the log types of this operation and the storage instance operations is as follows:
//
// | `telemetryType` of this operation | `serviceType` of the storage instance operation |
//
// |---|---|
//
// | `AuditLog` | `ModelAuditLog` |
//
// | `InferenceLog` | `ModelInferenceLog` |
//
// ### Usage notes
//
// - Currently, log delivery can only be enabled for all models in the target workspace. `resourceType` must be set to `model`, and `resourceId` must be set to `all`.
//
// - You must call this operation separately to enable audit logs and inference logs.
//
// - Repeated calls with the same configuration that is already enabled do not update the configuration again. Concurrent changes may still return an error indicating that the status changes too frequently.
//
// - After a successful call, you can query the telemetry settings by calling `GetTelemetrySettings` and disable log delivery by calling `DisableTelemetry`.
//
// @param request - EnableTelemetryRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableTelemetryResponse
func (client *Client) EnableTelemetryWithOptions(request *EnableTelemetryRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *EnableTelemetryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Locale) {
		query["locale"] = request.Locale
	}

	if !dara.IsNil(request.ResourceId) {
		query["resourceId"] = request.ResourceId
	}

	if !dara.IsNil(request.ResourceType) {
		query["resourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.TelemetryType) {
		query["telemetryType"] = request.TelemetryType
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["workspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableTelemetry"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/modelstudio/telemetry-settings/enable"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableTelemetryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables audit or inference log delivery for all models in a specified workspace.
//
// Description:
//
// *Make sure that you fully understand the [Billable methods and pricing](https://www.alibabacloud.com/help/en/sls/billing-overview/) of Simple Log Service before you invoke this operation.**
//
// This operation enables model log telemetry for a specified workspace and configures log delivery to a log storage instance after initialization.
//
// The following telemetry types are supported:
//
// - **Model audit logs**: Records information such as the request identity, model name, duration, invocation status, and usage of model invocations.
//
// - **Model inference logs**: Records the input and output information of model invocations.
//
// ### Before you begin
//
// 1. Simple Log Service is activated, and the service-linked role for Simple Log Service is authorized.
//
// 2. The caller has access permissions to the target workspace.
//
// 3. You have called `InitTelemetryStoreInstance` to initialize the storage instance for the corresponding log type, and confirmed that `instanceStatus` is `Ready` by calling `GetTelemetryStoreInstance`.
//
// 4. Before enabling inference logs, you must first enable audit logs for the same workspace.
//
// The mapping between the log types of this operation and the storage instance operations is as follows:
//
// | `telemetryType` of this operation | `serviceType` of the storage instance operation |
//
// |---|---|
//
// | `AuditLog` | `ModelAuditLog` |
//
// | `InferenceLog` | `ModelInferenceLog` |
//
// ### Usage notes
//
// - Currently, log delivery can only be enabled for all models in the target workspace. `resourceType` must be set to `model`, and `resourceId` must be set to `all`.
//
// - You must call this operation separately to enable audit logs and inference logs.
//
// - Repeated calls with the same configuration that is already enabled do not update the configuration again. Concurrent changes may still return an error indicating that the status changes too frequently.
//
// - After a successful call, you can query the telemetry settings by calling `GetTelemetrySettings` and disable log delivery by calling `DisableTelemetry`.
//
// @param request - EnableTelemetryRequest
//
// @return EnableTelemetryResponse
func (client *Client) EnableTelemetry(request *EnableTelemetryRequest) (_result *EnableTelemetryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &EnableTelemetryResponse{}
	_body, _err := client.EnableTelemetryWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the information about a specified API key.
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetApiKeyResponse
func (client *Client) GetApiKeyWithOptions(apiKeyId *string, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetApiKeyResponse, _err error) {
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetApiKey"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/modelstudio/apikeys/" + dara.PercentEncode(dara.StringValue(apiKeyId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetApiKeyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the information about a specified API key.
//
// @return GetApiKeyResponse
func (client *Client) GetApiKey(apiKeyId *string) (_result *GetApiKeyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetApiKeyResponse{}
	_body, _err := client.GetApiKeyWithOptions(apiKeyId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the billing overview.
//
// @param tmpReq - GetBillingOverviewRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetBillingOverviewResponse
func (client *Client) GetBillingOverviewWithOptions(tmpReq *GetBillingOverviewRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetBillingOverviewResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetBillingOverviewShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Filter) {
		request.FilterShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Filter, dara.String("filter"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.GroupBy) {
		request.GroupByShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.GroupBy, dara.String("groupBy"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.TimePeriod) {
		request.TimePeriodShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TimePeriod, dara.String("timePeriod"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.BillMonth) {
		query["billMonth"] = request.BillMonth
	}

	if !dara.IsNil(request.FilterShrink) {
		query["filter"] = request.FilterShrink
	}

	if !dara.IsNil(request.Granularity) {
		query["granularity"] = request.Granularity
	}

	if !dara.IsNil(request.GroupByShrink) {
		query["groupBy"] = request.GroupByShrink
	}

	if !dara.IsNil(request.Locale) {
		query["locale"] = request.Locale
	}

	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	if !dara.IsNil(request.TimePeriodShrink) {
		query["timePeriod"] = request.TimePeriodShrink
	}

	if !dara.IsNil(request.TopNum) {
		query["topNum"] = request.TopNum
	}

	if !dara.IsNil(request.ZeroFilter) {
		query["zeroFilter"] = request.ZeroFilter
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetBillingOverview"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/modelstudio/billing/overview"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetBillingOverviewResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the billing overview.
//
// @param request - GetBillingOverviewRequest
//
// @return GetBillingOverviewResponse
func (client *Client) GetBillingOverview(request *GetBillingOverviewRequest) (_result *GetBillingOverviewResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetBillingOverviewResponse{}
	_body, _err := client.GetBillingOverviewWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries billing trends.
//
// @param tmpReq - GetBillingTrendRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetBillingTrendResponse
func (client *Client) GetBillingTrendWithOptions(tmpReq *GetBillingTrendRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetBillingTrendResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetBillingTrendShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Filter) {
		request.FilterShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Filter, dara.String("filter"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.GroupBy) {
		request.GroupByShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.GroupBy, dara.String("groupBy"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.TimePeriod) {
		request.TimePeriodShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TimePeriod, dara.String("timePeriod"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.FilterShrink) {
		query["filter"] = request.FilterShrink
	}

	if !dara.IsNil(request.Granularity) {
		query["granularity"] = request.Granularity
	}

	if !dara.IsNil(request.GroupByShrink) {
		query["groupBy"] = request.GroupByShrink
	}

	if !dara.IsNil(request.IncludeHistoryPeriod) {
		query["includeHistoryPeriod"] = request.IncludeHistoryPeriod
	}

	if !dara.IsNil(request.Locale) {
		query["locale"] = request.Locale
	}

	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	if !dara.IsNil(request.TimePeriodShrink) {
		query["timePeriod"] = request.TimePeriodShrink
	}

	if !dara.IsNil(request.TopNum) {
		query["topNum"] = request.TopNum
	}

	if !dara.IsNil(request.ZeroFilter) {
		query["zeroFilter"] = request.ZeroFilter
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetBillingTrend"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/modelstudio/billing/trend"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetBillingTrendResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries billing trends.
//
// @param request - GetBillingTrendRequest
//
// @return GetBillingTrendResponse
func (client *Client) GetBillingTrend(request *GetBillingTrendRequest) (_result *GetBillingTrendResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetBillingTrendResponse{}
	_body, _err := client.GetBillingTrendWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details of a specified organization.
//
// Description:
//
// Retrieves the details of a specified organization by using the organization ID.
//
// @param request - GetOrganizationRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetOrganizationResponse
func (client *Client) GetOrganizationWithOptions(request *GetOrganizationRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetOrganizationResponse, _err error) {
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
		Action:      dara.String("GetOrganization"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/tokenplan/organization"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetOrganizationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of a specified organization.
//
// Description:
//
// Retrieves the details of a specified organization by using the organization ID.
//
// @param request - GetOrganizationRequest
//
// @return GetOrganizationResponse
func (client *Client) GetOrganization(request *GetOrganizationRequest) (_result *GetOrganizationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetOrganizationResponse{}
	_body, _err := client.GetOrganizationWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the statistics information of organization members, including the total number of members, the number of administrators, the number of regular members, the number of members with allocated seats, and the number of members without allocated seats.
//
// @param request - GetOrganizationMemberSeatStatsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetOrganizationMemberSeatStatsResponse
func (client *Client) GetOrganizationMemberSeatStatsWithOptions(request *GetOrganizationMemberSeatStatsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetOrganizationMemberSeatStatsResponse, _err error) {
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
		Action:      dara.String("GetOrganizationMemberSeatStats"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/tokenplan/organization/member-seat-stats"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetOrganizationMemberSeatStatsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the statistics information of organization members, including the total number of members, the number of administrators, the number of regular members, the number of members with allocated seats, and the number of members without allocated seats.
//
// @param request - GetOrganizationMemberSeatStatsRequest
//
// @return GetOrganizationMemberSeatStatsResponse
func (client *Client) GetOrganizationMemberSeatStats(request *GetOrganizationMemberSeatStatsRequest) (_result *GetOrganizationMemberSeatStatsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetOrganizationMemberSeatStatsResponse{}
	_body, _err := client.GetOrganizationMemberSeatStatsWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a paged query on seat details with paging.
//
// @param request - GetSubscriptionSeatDetailsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSubscriptionSeatDetailsResponse
func (client *Client) GetSubscriptionSeatDetailsWithOptions(request *GetSubscriptionSeatDetailsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetSubscriptionSeatDetailsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceCode) {
		query["InstanceCode"] = request.InstanceCode
	}

	if !dara.IsNil(request.PageNo) {
		query["PageNo"] = request.PageNo
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.QueryAssigned) {
		query["QueryAssigned"] = request.QueryAssigned
	}

	if !dara.IsNil(request.SeatId) {
		query["SeatId"] = request.SeatId
	}

	if !dara.IsNil(request.SeatType) {
		query["SeatType"] = request.SeatType
	}

	if !dara.IsNil(request.StatusList) {
		query["StatusList"] = request.StatusList
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSubscriptionSeatDetails"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/tokenplan/subscription/seat-detail"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSubscriptionSeatDetailsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paged query on seat details with paging.
//
// @param request - GetSubscriptionSeatDetailsRequest
//
// @return GetSubscriptionSeatDetailsResponse
func (client *Client) GetSubscriptionSeatDetails(request *GetSubscriptionSeatDetailsRequest) (_result *GetSubscriptionSeatDetailsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetSubscriptionSeatDetailsResponse{}
	_body, _err := client.GetSubscriptionSeatDetailsWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the member and seat count information for member management.
//
// @param request - GetSubscriptionStatsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSubscriptionStatsResponse
func (client *Client) GetSubscriptionStatsWithOptions(request *GetSubscriptionStatsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetSubscriptionStatsResponse, _err error) {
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
		Action:      dara.String("GetSubscriptionStats"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/tokenplan/subscription/stats"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSubscriptionStatsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the member and seat count information for member management.
//
// @param request - GetSubscriptionStatsRequest
//
// @return GetSubscriptionStatsResponse
func (client *Client) GetSubscriptionStats(request *GetSubscriptionStatsRequest) (_result *GetSubscriptionStatsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetSubscriptionStatsResponse{}
	_body, _err := client.GetSubscriptionStatsWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the observability settings for model audit logs or inference logs of the current account.
//
// Description:
//
// This operation queries the observability configurations for model audit logs or inference logs of the current account.
//
// ### Query scope
//
// - resourceType currently supports only `model`. resourceIds currently supports only `["all"]`.
//
// - If a sub-workspace ID is used, only the configurations of that workspace are returned.
//
// - If a main workspace ID is used, configurations of multiple workspaces under the account may be returned. Refer to the workspaceId in each record.
//
// - Use telemetryType=AuditLog to query audit logs and telemetryType=InferenceLog to query inference logs.
//
// ### Result description
//
// This operation returns the saved observability settings. It does not perform storage initialization or toggle operations, nor does it check the actual delivery status of Simple Log Service (SLS) or CloudMonitor (CMS) in real time. If no matching configuration is found, data: [] is returned. An empty array is not equivalent to returning a `disable` record.
//
// telemetryStatus=`enable` indicates that the configuration is enabled, and `disable` indicates that the configuration is disabled. To verify the storage readiness, call GetTelemetryStoreInstance.
//
// @param tmpReq - GetTelemetrySettingsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetTelemetrySettingsResponse
func (client *Client) GetTelemetrySettingsWithOptions(tmpReq *GetTelemetrySettingsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetTelemetrySettingsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetTelemetrySettingsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ResourceIds) {
		request.ResourceIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ResourceIds, dara.String("resourceIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.Locale) {
		query["locale"] = request.Locale
	}

	if !dara.IsNil(request.ResourceIdsShrink) {
		query["resourceIds"] = request.ResourceIdsShrink
	}

	if !dara.IsNil(request.ResourceType) {
		query["resourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.TelemetryType) {
		query["telemetryType"] = request.TelemetryType
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["workspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetTelemetrySettings"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/modelstudio/telemetry-settings"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetTelemetrySettingsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the observability settings for model audit logs or inference logs of the current account.
//
// Description:
//
// This operation queries the observability configurations for model audit logs or inference logs of the current account.
//
// ### Query scope
//
// - resourceType currently supports only `model`. resourceIds currently supports only `["all"]`.
//
// - If a sub-workspace ID is used, only the configurations of that workspace are returned.
//
// - If a main workspace ID is used, configurations of multiple workspaces under the account may be returned. Refer to the workspaceId in each record.
//
// - Use telemetryType=AuditLog to query audit logs and telemetryType=InferenceLog to query inference logs.
//
// ### Result description
//
// This operation returns the saved observability settings. It does not perform storage initialization or toggle operations, nor does it check the actual delivery status of Simple Log Service (SLS) or CloudMonitor (CMS) in real time. If no matching configuration is found, data: [] is returned. An empty array is not equivalent to returning a `disable` record.
//
// telemetryStatus=`enable` indicates that the configuration is enabled, and `disable` indicates that the configuration is disabled. To verify the storage readiness, call GetTelemetryStoreInstance.
//
// @param request - GetTelemetrySettingsRequest
//
// @return GetTelemetrySettingsResponse
func (client *Client) GetTelemetrySettings(request *GetTelemetrySettingsRequest) (_result *GetTelemetrySettingsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetTelemetrySettingsResponse{}
	_body, _err := client.GetTelemetrySettingsWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the service activation status and observability storage instance status for the log type associated with the current account.
//
// Description:
//
// Queries the activation status of Simple Log Service and the observability storage instance status for the log type associated with the current account. This operation does not create a new observability storage instance or enable log delivery for the workspace.
//
// ### Prerequisites and sharing scope
//
// - The caller has workspace access permissions and has completed the authorization of the service-linked role for Simple Log Service.
//
// - Model log storage instances are shared by account, current service region, and log type. The `workspaceId` is used for authentication and call context, and does not mean that each workspace has an independent storage instance.
//
// - `serviceType=ModelAuditLog` corresponds to model audit logs. `ModelInferenceLog` corresponds to model inference logs.
//
// ### Response status
//
// If Simple Log Service is not activated, the operation can still return `success=true` and `serviceOpenStatus=false`. In this case, the instance status and instance information may be empty. Activate Simple Log Service first.
//
// If Simple Log Service is activated, determine the instance status based on `instanceStatus`:
//
// | instanceStatus | Meaning | Recommended action |
//
// |---|---|---|
//
// | `NotExist` | No storage instance is found. | Call `InitTelemetryStoreInstance` to initialize the instance. |
//
// | `NotReady` | The instance is being initialized or is temporarily unavailable for queries. | Retry the query later. |
//
// | `Ready` | The storage instance is ready. | Call `EnableTelemetry` to enable log delivery. |
//
// `success=true` only indicates that the current query is successful. It does not mean that the instance is ready or that log delivery is enabled. To check the log delivery switch, call `GetTelemetrySettings`.
//
// @param request - GetTelemetryStoreInstanceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetTelemetryStoreInstanceResponse
func (client *Client) GetTelemetryStoreInstanceWithOptions(request *GetTelemetryStoreInstanceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetTelemetryStoreInstanceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Locale) {
		query["locale"] = request.Locale
	}

	if !dara.IsNil(request.ServiceType) {
		query["serviceType"] = request.ServiceType
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["workspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetTelemetryStoreInstance"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/modelstudio/telemetry-store-instances"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetTelemetryStoreInstanceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the service activation status and observability storage instance status for the log type associated with the current account.
//
// Description:
//
// Queries the activation status of Simple Log Service and the observability storage instance status for the log type associated with the current account. This operation does not create a new observability storage instance or enable log delivery for the workspace.
//
// ### Prerequisites and sharing scope
//
// - The caller has workspace access permissions and has completed the authorization of the service-linked role for Simple Log Service.
//
// - Model log storage instances are shared by account, current service region, and log type. The `workspaceId` is used for authentication and call context, and does not mean that each workspace has an independent storage instance.
//
// - `serviceType=ModelAuditLog` corresponds to model audit logs. `ModelInferenceLog` corresponds to model inference logs.
//
// ### Response status
//
// If Simple Log Service is not activated, the operation can still return `success=true` and `serviceOpenStatus=false`. In this case, the instance status and instance information may be empty. Activate Simple Log Service first.
//
// If Simple Log Service is activated, determine the instance status based on `instanceStatus`:
//
// | instanceStatus | Meaning | Recommended action |
//
// |---|---|---|
//
// | `NotExist` | No storage instance is found. | Call `InitTelemetryStoreInstance` to initialize the instance. |
//
// | `NotReady` | The instance is being initialized or is temporarily unavailable for queries. | Retry the query later. |
//
// | `Ready` | The storage instance is ready. | Call `EnableTelemetry` to enable log delivery. |
//
// `success=true` only indicates that the current query is successful. It does not mean that the instance is ready or that log delivery is enabled. To check the log delivery switch, call `GetTelemetrySettings`.
//
// @param request - GetTelemetryStoreInstanceRequest
//
// @return GetTelemetryStoreInstanceResponse
func (client *Client) GetTelemetryStoreInstance(request *GetTelemetryStoreInstanceRequest) (_result *GetTelemetryStoreInstanceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetTelemetryStoreInstanceResponse{}
	_body, _err := client.GetTelemetryStoreInstanceWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details and organization information of a TokenPlan account.
//
// Description:
//
// Retrieves the account information from the TokenPlan management platform when logged on.
//
// @param request - GetTokenPlanAccountDetailRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetTokenPlanAccountDetailResponse
func (client *Client) GetTokenPlanAccountDetailWithOptions(request *GetTokenPlanAccountDetailRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetTokenPlanAccountDetailResponse, _err error) {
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
		Action:      dara.String("GetTokenPlanAccountDetail"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/tokenplan/account"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetTokenPlanAccountDetailResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details and organization information of a TokenPlan account.
//
// Description:
//
// Retrieves the account information from the TokenPlan management platform when logged on.
//
// @param request - GetTokenPlanAccountDetailRequest
//
// @return GetTokenPlanAccountDetailResponse
func (client *Client) GetTokenPlanAccountDetail(request *GetTokenPlanAccountDetailRequest) (_result *GetTokenPlanAccountDetailResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetTokenPlanAccountDetailResponse{}
	_body, _err := client.GetTokenPlanAccountDetailWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the invitation link for a TokenPlan member.
//
// Description:
//
// This operation returns only the generated token and expiration time. The invitation link is concatenated in the following format: `https://{host}/accept-invite?token=[token]&orgId=[orgId]`.
//
//   - For the China site, the host is tokenplan-enterprise.bailian.aliyunportal.com.
//
//   - For the international site, the host is tokenplan-enterprise.modelstudio.aliyunportal.com.
//
// @param request - GetTokenPlanInviteLinkRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetTokenPlanInviteLinkResponse
func (client *Client) GetTokenPlanInviteLinkWithOptions(request *GetTokenPlanInviteLinkRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetTokenPlanInviteLinkResponse, _err error) {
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
		Action:      dara.String("GetTokenPlanInviteLink"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/tokenplan/invite/link/get"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetTokenPlanInviteLinkResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the invitation link for a TokenPlan member.
//
// Description:
//
// This operation returns only the generated token and expiration time. The invitation link is concatenated in the following format: `https://{host}/accept-invite?token=[token]&orgId=[orgId]`.
//
//   - For the China site, the host is tokenplan-enterprise.bailian.aliyunportal.com.
//
//   - For the international site, the host is tokenplan-enterprise.modelstudio.aliyunportal.com.
//
// @param request - GetTokenPlanInviteLinkRequest
//
// @return GetTokenPlanInviteLinkResponse
func (client *Client) GetTokenPlanInviteLink(request *GetTokenPlanInviteLinkRequest) (_result *GetTokenPlanInviteLinkResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetTokenPlanInviteLinkResponse{}
	_body, _err := client.GetTokenPlanInviteLinkWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the TokenPlan member invitation configuration.
//
// @param request - GetTokenPlanOrgInviteConfigRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetTokenPlanOrgInviteConfigResponse
func (client *Client) GetTokenPlanOrgInviteConfigWithOptions(request *GetTokenPlanOrgInviteConfigRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetTokenPlanOrgInviteConfigResponse, _err error) {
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
		Action:      dara.String("GetTokenPlanOrgInviteConfig"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/tokenplan/invite/config/get"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetTokenPlanOrgInviteConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the TokenPlan member invitation configuration.
//
// @param request - GetTokenPlanOrgInviteConfigRequest
//
// @return GetTokenPlanOrgInviteConfigResponse
func (client *Client) GetTokenPlanOrgInviteConfig(request *GetTokenPlanOrgInviteConfigRequest) (_result *GetTokenPlanOrgInviteConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetTokenPlanOrgInviteConfigResponse{}
	_body, _err := client.GetTokenPlanOrgInviteConfigWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Initializes the observability storage instance for the specified log type of the current account and returns the service activation status and instance status.
//
// Description:
//
// *Before you invoke this operation, make sure that you fully understand the [Billable methods and pricing](https://www.alibabacloud.com/help/en/sls/billing-overview/) of Simple Log Service (SLS).**
//
// Initializes the observability storage instance for the specified log type of the current account. If the instance is ready, the current instance status is returned. If initialization is required, the corresponding storage resources are created or prepared. After initialization, you must invoke `EnableTelemetry` to enable log delivery for the workspace.
//
// ### Prerequisites and sharing scope
//
// - The caller has workspace access permissions and has completed the authorization of the service-linked role for Simple Log Service.
//
// - Activate Simple Log Service first. This operation does not activate Simple Log Service on your behalf.
//
// - Model log storage instances are shared by account, current service region, and log type. The `workspaceId` is used for authentication and call context, and does not mean that each workspace has an independent storage instance.
//
// - `serviceType=ModelAuditLog` corresponds to model audit logs. `ModelInferenceLog` corresponds to model inference logs. The two log types must be initialized separately.
//
// ### Status and What to do next
//
// If Simple Log Service is not activated, the operation can return a Normal response with `success=true` and `serviceOpenStatus=false`. The instance status and instance information may be empty. Activate Simple Log Service first.
//
// | instanceStatus | Meaning | Recommended operation |
//
// |---|---|---|
//
// | `NotExist` | No storage instance is found. | Invoke `InitTelemetryStoreInstance` to initialize the instance. |
//
// | `NotReady` | The instance is in initialization or is temporarily unqueryable. | Query again later. |
//
// | `Ready` | The storage instance is ready. | Invoke `EnableTelemetry` to enable delivery. |
//
// Initialization may not be completed within a single invoke. If `NotReady` is returned, invoke `GetTelemetryStoreInstance` later to query the status, and then invoke `EnableTelemetry` after the status becomes `Ready`. If a ready instance already exists, repeated invokes return the existing instance status.
//
// `success=true` indicates that the current request is processed successfully. It does not indicate that the instance is ready or that log delivery for the workspace is enabled.
//
// @param request - InitTelemetryStoreInstanceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return InitTelemetryStoreInstanceResponse
func (client *Client) InitTelemetryStoreInstanceWithOptions(request *InitTelemetryStoreInstanceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *InitTelemetryStoreInstanceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Locale) {
		query["locale"] = request.Locale
	}

	if !dara.IsNil(request.ServiceType) {
		query["serviceType"] = request.ServiceType
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["workspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("InitTelemetryStoreInstance"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/modelstudio/telemetry-store-instances"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &InitTelemetryStoreInstanceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Initializes the observability storage instance for the specified log type of the current account and returns the service activation status and instance status.
//
// Description:
//
// *Before you invoke this operation, make sure that you fully understand the [Billable methods and pricing](https://www.alibabacloud.com/help/en/sls/billing-overview/) of Simple Log Service (SLS).**
//
// Initializes the observability storage instance for the specified log type of the current account. If the instance is ready, the current instance status is returned. If initialization is required, the corresponding storage resources are created or prepared. After initialization, you must invoke `EnableTelemetry` to enable log delivery for the workspace.
//
// ### Prerequisites and sharing scope
//
// - The caller has workspace access permissions and has completed the authorization of the service-linked role for Simple Log Service.
//
// - Activate Simple Log Service first. This operation does not activate Simple Log Service on your behalf.
//
// - Model log storage instances are shared by account, current service region, and log type. The `workspaceId` is used for authentication and call context, and does not mean that each workspace has an independent storage instance.
//
// - `serviceType=ModelAuditLog` corresponds to model audit logs. `ModelInferenceLog` corresponds to model inference logs. The two log types must be initialized separately.
//
// ### Status and What to do next
//
// If Simple Log Service is not activated, the operation can return a Normal response with `success=true` and `serviceOpenStatus=false`. The instance status and instance information may be empty. Activate Simple Log Service first.
//
// | instanceStatus | Meaning | Recommended operation |
//
// |---|---|---|
//
// | `NotExist` | No storage instance is found. | Invoke `InitTelemetryStoreInstance` to initialize the instance. |
//
// | `NotReady` | The instance is in initialization or is temporarily unqueryable. | Query again later. |
//
// | `Ready` | The storage instance is ready. | Invoke `EnableTelemetry` to enable delivery. |
//
// Initialization may not be completed within a single invoke. If `NotReady` is returned, invoke `GetTelemetryStoreInstance` later to query the status, and then invoke `EnableTelemetry` after the status becomes `Ready`. If a ready instance already exists, repeated invokes return the existing instance status.
//
// `success=true` indicates that the current request is processed successfully. It does not indicate that the instance is ready or that log delivery for the workspace is enabled.
//
// @param request - InitTelemetryStoreInstanceRequest
//
// @return InitTelemetryStoreInstanceResponse
func (client *Client) InitTelemetryStoreInstance(request *InitTelemetryStoreInstanceRequest) (_result *InitTelemetryStoreInstanceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &InitTelemetryStoreInstanceResponse{}
	_body, _err := client.InitTelemetryStoreInstanceWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a list of API Key authentication credentials.
//
// @param request - ListApiKeysRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListApiKeysResponse
func (client *Client) ListApiKeysWithOptions(request *ListApiKeysRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListApiKeysResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApiKeyId) {
		query["apiKeyId"] = request.ApiKeyId
	}

	if !dara.IsNil(request.Description) {
		query["description"] = request.Description
	}

	if !dara.IsNil(request.MaxResults) {
		query["maxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["nextToken"] = request.NextToken
	}

	if !dara.IsNil(request.Order) {
		query["order"] = request.Order
	}

	if !dara.IsNil(request.OrderBy) {
		query["orderBy"] = request.OrderBy
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["workspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListApiKeys"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/modelstudio/apikeys"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListApiKeysResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of API Key authentication credentials.
//
// @param request - ListApiKeysRequest
//
// @return ListApiKeysResponse
func (client *Client) ListApiKeys(request *ListApiKeysRequest) (_result *ListApiKeysResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListApiKeysResponse{}
	_body, _err := client.ListApiKeysWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the model throttling configurations for a workspace.
//
// @param request - ListModelLimitsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListModelLimitsResponse
func (client *Client) ListModelLimitsWithOptions(request *ListModelLimitsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListModelLimitsResponse, _err error) {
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

	if !dara.IsNil(request.Model) {
		query["model"] = request.Model
	}

	if !dara.IsNil(request.Name) {
		query["name"] = request.Name
	}

	if !dara.IsNil(request.NextToken) {
		query["nextToken"] = request.NextToken
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["workspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListModelLimits"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/modelstudio/models/limits"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListModelLimitsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the model throttling configurations for a workspace.
//
// @param request - ListModelLimitsRequest
//
// @return ListModelLimitsResponse
func (client *Client) ListModelLimits(request *ListModelLimitsRequest) (_result *ListModelLimitsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListModelLimitsResponse{}
	_body, _err := client.ListModelLimitsWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries model authorizations in a workspace.
//
// Description:
//
// ## Request description
//
// - Specify the workspace to query by using `workspaceId` (required and cannot be empty).
//
// - Uses token-based pagination: `nextToken` is a string offset and is not required for the first page. The default value of `maxResults` is 20. If the value exceeds the upper limit, the `InvalidParameter.maxResults` error is returned.
//
// - `authorizationScope` controls the query dimension: `AUTHORIZED` specifies models that are authorized for the specified action, and `AUTHORIZABLE` specifies all authorizable directories.
//
// - `modelAction` specifies the authorization action dimension. Currently, only `INFERENCE` is supported. If this parameter is left empty, the default value `INFERENCE` is used.
//
// - `filter` supports filtering by `name` (fuzzy match for model and name) or `model` (exact match for a single model).
//
// - Returns `TokenBasedPage`, which contains the authorization status (inference, fine-tuning, and deployment) and throttling information for each model.
//
// @param request - ListModelPermissionsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListModelPermissionsResponse
func (client *Client) ListModelPermissionsWithOptions(request *ListModelPermissionsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListModelPermissionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AuthorizationScope) {
		query["authorizationScope"] = request.AuthorizationScope
	}

	if !dara.IsNil(request.Filter) {
		query["filter"] = request.Filter
	}

	if !dara.IsNil(request.MaxResults) {
		query["maxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.ModelAction) {
		query["modelAction"] = request.ModelAction
	}

	if !dara.IsNil(request.NextToken) {
		query["nextToken"] = request.NextToken
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["workspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListModelPermissions"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/modelstudio/models/permissions"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListModelPermissionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries model authorizations in a workspace.
//
// Description:
//
// ## Request description
//
// - Specify the workspace to query by using `workspaceId` (required and cannot be empty).
//
// - Uses token-based pagination: `nextToken` is a string offset and is not required for the first page. The default value of `maxResults` is 20. If the value exceeds the upper limit, the `InvalidParameter.maxResults` error is returned.
//
// - `authorizationScope` controls the query dimension: `AUTHORIZED` specifies models that are authorized for the specified action, and `AUTHORIZABLE` specifies all authorizable directories.
//
// - `modelAction` specifies the authorization action dimension. Currently, only `INFERENCE` is supported. If this parameter is left empty, the default value `INFERENCE` is used.
//
// - `filter` supports filtering by `name` (fuzzy match for model and name) or `model` (exact match for a single model).
//
// - Returns `TokenBasedPage`, which contains the authorization status (inference, fine-tuning, and deployment) and throttling information for each model.
//
// @param request - ListModelPermissionsRequest
//
// @return ListModelPermissionsResponse
func (client *Client) ListModelPermissions(request *ListModelPermissionsRequest) (_result *ListModelPermissionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListModelPermissionsResponse{}
	_body, _err := client.ListModelPermissionsWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a list of models.
//
// @param tmpReq - ListModelsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListModelsResponse
func (client *Client) ListModelsWithOptions(tmpReq *ListModelsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListModelsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListModelsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Capabilities) {
		request.CapabilitiesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Capabilities, dara.String("capabilities"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Features) {
		request.FeaturesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Features, dara.String("features"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Providers) {
		request.ProvidersShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Providers, dara.String("providers"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CapabilitiesShrink) {
		query["capabilities"] = request.CapabilitiesShrink
	}

	if !dara.IsNil(request.ContextWindow) {
		query["contextWindow"] = request.ContextWindow
	}

	if !dara.IsNil(request.FeaturesShrink) {
		query["features"] = request.FeaturesShrink
	}

	if !dara.IsNil(request.Language) {
		query["language"] = request.Language
	}

	if !dara.IsNil(request.MaxResults) {
		query["maxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.Model) {
		query["model"] = request.Model
	}

	if !dara.IsNil(request.Name) {
		query["name"] = request.Name
	}

	if !dara.IsNil(request.NextToken) {
		query["nextToken"] = request.NextToken
	}

	if !dara.IsNil(request.ProvidersShrink) {
		query["providers"] = request.ProvidersShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListModels"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/modelstudio/models"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListModelsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of models.
//
// @param request - ListModelsRequest
//
// @return ListModelsResponse
func (client *Client) ListModels(request *ListModelsRequest) (_result *ListModelsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListModelsResponse{}
	_body, _err := client.ListModelsWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a list of organization members, including seat information. Supports filtering by name, status, and seat allocation status, and supports pagination.
//
// @param request - ListOrganizationMembersRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListOrganizationMembersResponse
func (client *Client) ListOrganizationMembersWithOptions(request *ListOrganizationMembersRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListOrganizationMembersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.HasSeat) {
		query["HasSeat"] = request.HasSeat
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.PageNum) {
		query["PageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListOrganizationMembers"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/tokenplan/organization/members"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListOrganizationMembersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of organization members, including seat information. Supports filtering by name, status, and seat allocation status, and supports pagination.
//
// @param request - ListOrganizationMembersRequest
//
// @return ListOrganizationMembersResponse
func (client *Client) ListOrganizationMembers(request *ListOrganizationMembersRequest) (_result *ListOrganizationMembersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListOrganizationMembersResponse{}
	_body, _err := client.ListOrganizationMembersWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of shared packages by paging.
//
// @param request - ListSubscriptionSharedPackagesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListSubscriptionSharedPackagesResponse
func (client *Client) ListSubscriptionSharedPackagesWithOptions(request *ListSubscriptionSharedPackagesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListSubscriptionSharedPackagesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.PageNo) {
		query["PageNo"] = request.PageNo
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.StatusList) {
		query["StatusList"] = request.StatusList
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListSubscriptionSharedPackages"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/tokenplan/subscription/shared-packages"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListSubscriptionSharedPackagesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of shared packages by paging.
//
// @param request - ListSubscriptionSharedPackagesRequest
//
// @return ListSubscriptionSharedPackagesResponse
func (client *Client) ListSubscriptionSharedPackages(request *ListSubscriptionSharedPackagesRequest) (_result *ListSubscriptionSharedPackagesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListSubscriptionSharedPackagesResponse{}
	_body, _err := client.ListSubscriptionSharedPackagesWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the list of workspaces.
//
// @param request - ListWorkspacesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListWorkspacesResponse
func (client *Client) ListWorkspacesWithOptions(request *ListWorkspacesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListWorkspacesResponse, _err error) {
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

	if !dara.IsNil(request.WorkspaceId) {
		query["workspaceId"] = request.WorkspaceId
	}

	if !dara.IsNil(request.WorkspaceName) {
		query["workspaceName"] = request.WorkspaceName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListWorkspaces"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/modelstudio/workspaces"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListWorkspacesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the list of workspaces.
//
// @param request - ListWorkspacesRequest
//
// @return ListWorkspacesResponse
func (client *Client) ListWorkspaces(request *ListWorkspacesRequest) (_result *ListWorkspacesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListWorkspacesResponse{}
	_body, _err := client.ListWorkspacesWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries budget details.
//
// @param tmpReq - QueryPayAsYouGoQuotaRuleRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryPayAsYouGoQuotaRuleResponse
func (client *Client) QueryPayAsYouGoQuotaRuleWithOptions(tmpReq *QueryPayAsYouGoQuotaRuleRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *QueryPayAsYouGoQuotaRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &QueryPayAsYouGoQuotaRuleShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.AccSubObjValues) {
		request.AccSubObjValuesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.AccSubObjValues, dara.String("accSubObjValues"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AccSubObjType) {
		query["accSubObjType"] = request.AccSubObjType
	}

	if !dara.IsNil(request.AccSubObjValuesShrink) {
		query["accSubObjValues"] = request.AccSubObjValuesShrink
	}

	if !dara.IsNil(request.BillTime) {
		query["billTime"] = request.BillTime
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryPayAsYouGoQuotaRule"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/modelstudio/budget/queryPayAsYouGoQuotaRule"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryPayAsYouGoQuotaRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries budget details.
//
// @param request - QueryPayAsYouGoQuotaRuleRequest
//
// @return QueryPayAsYouGoQuotaRuleResponse
func (client *Client) QueryPayAsYouGoQuotaRule(request *QueryPayAsYouGoQuotaRuleRequest) (_result *QueryPayAsYouGoQuotaRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryPayAsYouGoQuotaRuleResponse{}
	_body, _err := client.QueryPayAsYouGoQuotaRuleWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Removes organization members. Before removal, checks whether the member holds a seat. If the member holds a seat, the removal is rejected.
//
// @param request - RemoveOrganizationMemberRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RemoveOrganizationMemberResponse
func (client *Client) RemoveOrganizationMemberWithOptions(request *RemoveOrganizationMemberRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *RemoveOrganizationMemberResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AccountIds) {
		query["AccountIds"] = request.AccountIds
	}

	if !dara.IsNil(request.Locale) {
		query["Locale"] = request.Locale
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RemoveOrganizationMember"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/tokenplan/organization/member-removals"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &RemoveOrganizationMemberResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Removes organization members. Before removal, checks whether the member holds a seat. If the member holds a seat, the removal is rejected.
//
// @param request - RemoveOrganizationMemberRequest
//
// @return RemoveOrganizationMemberResponse
func (client *Client) RemoveOrganizationMember(request *RemoveOrganizationMemberRequest) (_result *RemoveOrganizationMemberResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &RemoveOrganizationMemberResponse{}
	_body, _err := client.RemoveOrganizationMemberWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Resets an API key.
//
// Description:
//
// Only the API key changes. The API key ID remains unchanged.
//
// @param request - ResetApiKeyRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ResetApiKeyResponse
func (client *Client) ResetApiKeyWithOptions(apiKeyId *string, request *ResetApiKeyRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ResetApiKeyResponse, _err error) {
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
		Action:      dara.String("ResetApiKey"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/modelstudio/apikeys/" + dara.PercentEncode(dara.StringValue(apiKeyId)) + "/reset"),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ResetApiKeyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Resets an API key.
//
// Description:
//
// Only the API key changes. The API key ID remains unchanged.
//
// @param request - ResetApiKeyRequest
//
// @return ResetApiKeyResponse
func (client *Client) ResetApiKey(apiKeyId *string, request *ResetApiKeyRequest) (_result *ResetApiKeyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ResetApiKeyResponse{}
	_body, _err := client.ResetApiKeyWithOptions(apiKeyId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Revokes the TokenPlan member invitation link.
//
// @param request - RevokeTokenPlanInviteLinkRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RevokeTokenPlanInviteLinkResponse
func (client *Client) RevokeTokenPlanInviteLinkWithOptions(request *RevokeTokenPlanInviteLinkRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *RevokeTokenPlanInviteLinkResponse, _err error) {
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
		Action:      dara.String("RevokeTokenPlanInviteLink"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/tokenplan/invite/link/revoke"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &RevokeTokenPlanInviteLinkResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Revokes the TokenPlan member invitation link.
//
// @param request - RevokeTokenPlanInviteLinkRequest
//
// @return RevokeTokenPlanInviteLinkResponse
func (client *Client) RevokeTokenPlanInviteLink(request *RevokeTokenPlanInviteLinkRequest) (_result *RevokeTokenPlanInviteLinkResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &RevokeTokenPlanInviteLinkResponse{}
	_body, _err := client.RevokeTokenPlanInviteLinkWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Resets the UAC API key.
//
// Description:
//
// Only the API key changes. The API key ID remains unchanged.
//
// @param request - RotateTokenPlanKeyRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RotateTokenPlanKeyResponse
func (client *Client) RotateTokenPlanKeyWithOptions(request *RotateTokenPlanKeyRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *RotateTokenPlanKeyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApiKeyId) {
		query["ApiKeyId"] = request.ApiKeyId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RotateTokenPlanKey"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/tokenplan/api-key-rotations"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &RotateTokenPlanKeyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Resets the UAC API key.
//
// Description:
//
// Only the API key changes. The API key ID remains unchanged.
//
// @param request - RotateTokenPlanKeyRequest
//
// @return RotateTokenPlanKeyResponse
func (client *Client) RotateTokenPlanKey(request *RotateTokenPlanKeyRequest) (_result *RotateTokenPlanKeyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &RotateTokenPlanKeyResponse{}
	_body, _err := client.RotateTokenPlanKeyWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a budget.
//
// @param tmpReq - SetPayAsYouGoQuotaRuleRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetPayAsYouGoQuotaRuleResponse
func (client *Client) SetPayAsYouGoQuotaRuleWithOptions(tmpReq *SetPayAsYouGoQuotaRuleRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *SetPayAsYouGoQuotaRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &SetPayAsYouGoQuotaRuleShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.AccSubObjValues) {
		request.AccSubObjValuesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.AccSubObjValues, dara.String("accSubObjValues"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AccSubObjType) {
		query["accSubObjType"] = request.AccSubObjType
	}

	if !dara.IsNil(request.AccSubObjValuesShrink) {
		query["accSubObjValues"] = request.AccSubObjValuesShrink
	}

	if !dara.IsNil(request.AlertStatus) {
		query["alertStatus"] = request.AlertStatus
	}

	if !dara.IsNil(request.AlertThresholdAmount) {
		query["alertThresholdAmount"] = request.AlertThresholdAmount
	}

	if !dara.IsNil(request.Status) {
		query["status"] = request.Status
	}

	if !dara.IsNil(request.ThresholdAmount) {
		query["thresholdAmount"] = request.ThresholdAmount
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetPayAsYouGoQuotaRule"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/modelstudio/budget/setPayAsYouGoQuotaRule"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &SetPayAsYouGoQuotaRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a budget.
//
// @param request - SetPayAsYouGoQuotaRuleRequest
//
// @return SetPayAsYouGoQuotaRuleResponse
func (client *Client) SetPayAsYouGoQuotaRule(request *SetPayAsYouGoQuotaRuleRequest) (_result *SetPayAsYouGoQuotaRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &SetPayAsYouGoQuotaRuleResponse{}
	_body, _err := client.SetPayAsYouGoQuotaRuleWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Configures the member invitation settings for a TokenPlan.
//
// @param request - SetTokenPlanOrgInviteConfigRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetTokenPlanOrgInviteConfigResponse
func (client *Client) SetTokenPlanOrgInviteConfigWithOptions(request *SetTokenPlanOrgInviteConfigRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *SetTokenPlanOrgInviteConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DefaultRoleId) {
		query["DefaultRoleId"] = request.DefaultRoleId
	}

	if !dara.IsNil(request.SeatAssignStrategy) {
		query["SeatAssignStrategy"] = request.SeatAssignStrategy
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetTokenPlanOrgInviteConfig"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/tokenplan/invite/config/set"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &SetTokenPlanOrgInviteConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Configures the member invitation settings for a TokenPlan.
//
// @param request - SetTokenPlanOrgInviteConfigRequest
//
// @return SetTokenPlanOrgInviteConfigResponse
func (client *Client) SetTokenPlanOrgInviteConfig(request *SetTokenPlanOrgInviteConfigRequest) (_result *SetTokenPlanOrgInviteConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &SetTokenPlanOrgInviteConfigResponse{}
	_body, _err := client.SetTokenPlanOrgInviteConfigWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the information of an API key.
//
// @param request - UpdateApiKeyRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateApiKeyResponse
func (client *Client) UpdateApiKeyWithOptions(apiKeyId *string, request *UpdateApiKeyRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateApiKeyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		query["description"] = request.Description
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Auth) {
		body["auth"] = request.Auth
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateApiKey"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/modelstudio/apikeys/" + dara.PercentEncode(dara.StringValue(apiKeyId))),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateApiKeyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the information of an API key.
//
// @param request - UpdateApiKeyRequest
//
// @return UpdateApiKeyResponse
func (client *Client) UpdateApiKey(apiKeyId *string, request *UpdateApiKeyRequest) (_result *UpdateApiKeyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateApiKeyResponse{}
	_body, _err := client.UpdateApiKeyWithOptions(apiKeyId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the model throttling settings for a workspace.
//
// @param tmpReq - UpdateModelLimitsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateModelLimitsResponse
func (client *Client) UpdateModelLimitsWithOptions(tmpReq *UpdateModelLimitsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateModelLimitsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpdateModelLimitsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.WorkspaceLimits) {
		request.WorkspaceLimitsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.WorkspaceLimits, dara.String("workspaceLimits"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.WorkspaceId) {
		body["workspaceId"] = request.WorkspaceId
	}

	if !dara.IsNil(request.WorkspaceLimitsShrink) {
		body["workspaceLimits"] = request.WorkspaceLimitsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateModelLimits"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/modelstudio/models/limits"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateModelLimitsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the model throttling settings for a workspace.
//
// @param request - UpdateModelLimitsRequest
//
// @return UpdateModelLimitsResponse
func (client *Client) UpdateModelLimits(request *UpdateModelLimitsRequest) (_result *UpdateModelLimitsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateModelLimitsResponse{}
	_body, _err := client.UpdateModelLimitsWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the model authorization for a workspace.
//
// @param request - UpdateModelPermissionsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateModelPermissionsResponse
func (client *Client) UpdateModelPermissionsWithOptions(request *UpdateModelPermissionsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateModelPermissionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.AccessAllEntities) {
		body["accessAllEntities"] = request.AccessAllEntities
	}

	if !dara.IsNil(request.Models) {
		body["models"] = request.Models
	}

	if !dara.IsNil(request.WorkspaceId) {
		body["workspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateModelPermissions"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/modelstudio/models/permissions"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateModelPermissionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the model authorization for a workspace.
//
// @param request - UpdateModelPermissionsRequest
//
// @return UpdateModelPermissionsResponse
func (client *Client) UpdateModelPermissions(request *UpdateModelPermissionsRequest) (_result *UpdateModelPermissionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateModelPermissionsResponse{}
	_body, _err := client.UpdateModelPermissionsWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the organization information.
//
// @param request - UpdateOrganizationRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateOrganizationResponse
func (client *Client) UpdateOrganizationWithOptions(request *UpdateOrganizationRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateOrganizationResponse, _err error) {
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

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateOrganization"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/tokenplan/organization"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateOrganizationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the organization information.
//
// @param request - UpdateOrganizationRequest
//
// @return UpdateOrganizationResponse
func (client *Client) UpdateOrganization(request *UpdateOrganizationRequest) (_result *UpdateOrganizationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateOrganizationResponse{}
	_body, _err := client.UpdateOrganizationWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the roles of organization members.
//
// @param request - UpdateOrganizationMemberRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateOrganizationMemberResponse
func (client *Client) UpdateOrganizationMemberWithOptions(request *UpdateOrganizationMemberRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateOrganizationMemberResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AccountIds) {
		query["AccountIds"] = request.AccountIds
	}

	if !dara.IsNil(request.NewRoleCode) {
		query["NewRoleCode"] = request.NewRoleCode
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateOrganizationMember"),
		Version:     dara.String("2026-02-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/tokenplan/organization/members/update"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateOrganizationMemberResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the roles of organization members.
//
// @param request - UpdateOrganizationMemberRequest
//
// @return UpdateOrganizationMemberResponse
func (client *Client) UpdateOrganizationMember(request *UpdateOrganizationMemberRequest) (_result *UpdateOrganizationMemberResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateOrganizationMemberResponse{}
	_body, _err := client.UpdateOrganizationMemberWithOptions(request, headers, runtime)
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
