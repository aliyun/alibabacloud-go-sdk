// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"context"
	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	openapiutil "github.com/alibabacloud-go/darabonba-openapi/v2/utils"
	"github.com/alibabacloud-go/tea/dara"
)

// Summary:
//
// Incrementally binds digital employees that the caller is authorized to use based on the current workspace list. Already bound employees are excluded from the affected count, and the current workspace version is returned upon success.
//
// Description:
//
// Incrementally binds digital employees that the caller is authorized to use to the workspace. Already bound items are not included in the affected count.
//
// @param tmpReq - AddCollaborationGroupAgentsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddCollaborationGroupAgentsResponse
func (client *Client) AddCollaborationGroupAgentsWithContext(ctx context.Context, tmpReq *AddCollaborationGroupAgentsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *AddCollaborationGroupAgentsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &AddCollaborationGroupAgentsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.AgentNames) {
		request.AgentNamesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.AgentNames, dara.String("agentNames"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AgentNamesShrink) {
		body["agentNames"] = request.AgentNamesShrink
	}

	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddCollaborationGroupAgents"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/addCollaborationGroupAgents"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddCollaborationGroupAgentsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds regular members to a collaboration workspace for valid platform users in the current tenant. Existing members retain their current roles. The response counts only the newly added members.
//
// Description:
//
// Adds real users in the current tenant as regular members in batches and returns the number of members that are actually added.
//
// @param tmpReq - AddCollaborationGroupMembersRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddCollaborationGroupMembersResponse
func (client *Client) AddCollaborationGroupMembersWithContext(ctx context.Context, tmpReq *AddCollaborationGroupMembersRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *AddCollaborationGroupMembersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &AddCollaborationGroupMembersShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.MemberUserIds) {
		request.MemberUserIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.MemberUserIds, dara.String("memberUserIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.MemberUserIdsShrink) {
		body["memberUserIds"] = request.MemberUserIdsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddCollaborationGroupMembers"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/addCollaborationGroupMembers"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddCollaborationGroupMembersResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds multiple tenant members to a specified user group at a time.
//
// Description:
//
// ## Request description
//
// - This operation supports the batch addition of members by providing a user group ID and one or more user IDs.
//
// - Duplicate items in the user ID list do not cause faults. The system automatically processes the list to ensure that each user is added only once.
//
// - The invoker must have the required permissions to execute this operation.
//
// - This API operation is suitable for scenarios where you need to quickly manage team structures or adjust access control policy.
//
// @param tmpReq - AddUserGroupMembersRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddUserGroupMembersResponse
func (client *Client) AddUserGroupMembersWithContext(ctx context.Context, tmpReq *AddUserGroupMembersRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *AddUserGroupMembersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &AddUserGroupMembersShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.UserIds) {
		request.UserIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.UserIds, dara.String("userIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.UserGroupId) {
		body["userGroupId"] = request.UserGroupId
	}

	if !dara.IsNil(request.UserIdsShrink) {
		body["userIds"] = request.UserIdsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddUserGroupMembers"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/addUserGroupMembers"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddUserGroupMembersResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Invalidates to-do items in bulk.
//
// Description:
//
// Invalidates to-do items in bulk by a list of IDs. No error is reported for completed or non-existent items to ensure idempotence.
//
// @param tmpReq - BatchCancelTodosRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BatchCancelTodosResponse
func (client *Client) BatchCancelTodosWithContext(ctx context.Context, tmpReq *BatchCancelTodosRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *BatchCancelTodosResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &BatchCancelTodosShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.TodoIds) {
		request.TodoIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TodoIds, dara.String("todoIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.TodoIdsShrink) {
		body["todoIds"] = request.TodoIdsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("BatchCancelTodos"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/batchCancelTodos"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &BatchCancelTodosResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Schedules, pauses, resumes, or deletes work items in batches for valid members. A failure of a single item does not roll back other items.
//
// Description:
//
// Schedules, pauses, resumes, or deletes work items in batches for valid members. A failure of a single item does not roll back other items.
//
// @param tmpReq - BatchOperateWorkItemsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BatchOperateWorkItemsResponse
func (client *Client) BatchOperateWorkItemsWithContext(ctx context.Context, tmpReq *BatchOperateWorkItemsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *BatchOperateWorkItemsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &BatchOperateWorkItemsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.WorkItemIds) {
		request.WorkItemIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.WorkItemIds, dara.String("workItemIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Action) {
		body["action"] = request.Action
	}

	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.IdempotencyKey) {
		body["idempotencyKey"] = request.IdempotencyKey
	}

	if !dara.IsNil(request.WorkItemIdsShrink) {
		body["workItemIds"] = request.WorkItemIdsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("BatchOperateWorkItems"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/batchOperateWorkItems"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &BatchOperateWorkItemsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Removes the favorites of a digital worker for exact object types in batches.
//
// Description:
//
// Idempotently removes favorites based on three independent dimensions: graphName, operatingObjectName, and objectType. A single request accepts an array of 1 to 200 items. Each item must be a non-empty string up to 128 characters in length. The server validates the input, preserves the original order, and removes duplicates. Requests are rejected if they contain non-string values, exceed the maximum length, or exceed the array limit. Deletion, item-level status updates, and the calculation of the remaining valid count are performed within the same transaction. To safely remove all favorites, you must also call ClearOperatingObjectFavorites to clear historical, missing, or permission-hidden records that are invisible in the list, and then read the data back to confirm that the total count is 0.
//
// @param tmpReq - BatchRemoveOperatingObjectFavoritesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BatchRemoveOperatingObjectFavoritesResponse
func (client *Client) BatchRemoveOperatingObjectFavoritesWithContext(ctx context.Context, tmpReq *BatchRemoveOperatingObjectFavoritesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *BatchRemoveOperatingObjectFavoritesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &BatchRemoveOperatingObjectFavoritesShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ObjectIds) {
		request.ObjectIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ObjectIds, dara.String("objectIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.GraphName) {
		body["graphName"] = request.GraphName
	}

	if !dara.IsNil(request.ObjectIdsShrink) {
		body["objectIds"] = request.ObjectIdsShrink
	}

	if !dara.IsNil(request.ObjectType) {
		body["objectType"] = request.ObjectType
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("BatchRemoveOperatingObjectFavorites"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/batchRemoveOperatingObjectFavorites"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &BatchRemoveOperatingObjectFavoritesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Cancels to-do items.
//
// Description:
//
// Cancels to-do items. If the to-do item specified by todoId does not exist, a 404 error is returned. For batch cancellations by workItemId, the system makes a best effort to cancel the items.
//
// @param request - CancelTodoRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CancelTodoResponse
func (client *Client) CancelTodoWithContext(ctx context.Context, request *CancelTodoRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CancelTodoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.TodoId) {
		body["todoId"] = request.TodoId
	}

	if !dara.IsNil(request.WorkItemId) {
		body["workItemId"] = request.WorkItemId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CancelTodo"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/cancelTodo"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CancelTodoResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Checks the resource permissions within an application.
//
// Description:
//
// Requires the APP/VIEW permission for checking your own resources, and the APP/MANAGE permission for checking resources on behalf of others.
//
// @param request - CheckAppResourcePermissionRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CheckAppResourcePermissionResponse
func (client *Client) CheckAppResourcePermissionWithContext(ctx context.Context, request *CheckAppResourcePermissionRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CheckAppResourcePermissionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Permission) {
		body["permission"] = request.Permission
	}

	if !dara.IsNil(request.ResourceKey) {
		body["resourceKey"] = request.ResourceKey
	}

	if !dara.IsNil(request.ResourceTenantId) {
		body["resourceTenantId"] = request.ResourceTenantId
	}

	if !dara.IsNil(request.ResourceType) {
		body["resourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.TargetUserId) {
		body["targetUserId"] = request.TargetUserId
	}

	if !dara.IsNil(request.TargetUserTenantId) {
		body["targetUserTenantId"] = request.TargetUserTenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CheckAppResourcePermission"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/checkAppResourcePermission"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CheckAppResourcePermissionResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Checks the resource permissions within an application in batches.
//
// Description:
//
// Reuses constant-time service queries after authenticating applications in batches.
//
// @param tmpReq - CheckAppResourcePermissionsBatchRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CheckAppResourcePermissionsBatchResponse
func (client *Client) CheckAppResourcePermissionsBatchWithContext(ctx context.Context, tmpReq *CheckAppResourcePermissionsBatchRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CheckAppResourcePermissionsBatchResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CheckAppResourcePermissionsBatchShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Checks) {
		request.ChecksShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Checks, dara.String("checks"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ChecksShrink) {
		body["checks"] = request.ChecksShrink
	}

	if !dara.IsNil(request.ResourceTenantId) {
		body["resourceTenantId"] = request.ResourceTenantId
	}

	if !dara.IsNil(request.TargetUserId) {
		body["targetUserId"] = request.TargetUserId
	}

	if !dara.IsNil(request.TargetUserTenantId) {
		body["targetUserTenantId"] = request.TargetUserTenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CheckAppResourcePermissionsBatch"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/checkAppResourcePermissionsBatch"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CheckAppResourcePermissionsBatchResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a service health check.
//
// @param request - CheckHealthRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CheckHealthResponse
func (client *Client) CheckHealthWithContext(ctx context.Context, request *CheckHealthRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CheckHealthResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CheckHealth"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/checkHealth"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CheckHealthResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Clears automatic memory.
//
// Description:
//
// Manages personal or specified writing collaboration workspace memory based on the authenticated user. The workspace mode inherits active member permissions.
//
// @param request - ClearAutoMemoryRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ClearAutoMemoryResponse
func (client *Client) ClearAutoMemoryWithContext(ctx context.Context, request *ClearAutoMemoryRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ClearAutoMemoryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.GroupId) {
		body["groupId"] = request.GroupId
	}

	if !dara.IsNil(request.OwnerType) {
		body["ownerType"] = request.OwnerType
	}

	if !dara.IsNil(request.Type) {
		body["type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ClearAutoMemory"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/clearAutoMemory"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ClearAutoMemoryResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Clears all followed objects of the specified object type for a digital employee.
//
// Description:
//
// Clears all persistent follow records of the current calling user based on three independent dimensions: graphName, operatingObjectName, and objectType. This includes historical, MISSING, and permission-hidden records that are invisible in lists. The operation does not return the IDs of invisible objects and verifies that the remaining physical records are zero within the same transaction.
//
// @param request - ClearOperatingObjectFavoritesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ClearOperatingObjectFavoritesResponse
func (client *Client) ClearOperatingObjectFavoritesWithContext(ctx context.Context, request *ClearOperatingObjectFavoritesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ClearOperatingObjectFavoritesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.GraphName) {
		body["graphName"] = request.GraphName
	}

	if !dara.IsNil(request.ObjectType) {
		body["objectType"] = request.ObjectType
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ClearOperatingObjectFavorites"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/clearOperatingObjectFavorites"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ClearOperatingObjectFavoritesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Closes workflow to-do items in batches.
//
// Description:
//
// Closes to-do items in batches by workflow. This operation targets all PENDING to-do items of the specified workflow run in the workspace and is idempotent.
//
// @param request - CloseWorkflowTodosRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CloseWorkflowTodosResponse
func (client *Client) CloseWorkflowTodosWithContext(ctx context.Context, request *CloseWorkflowTodosRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CloseWorkflowTodosResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.SourceWorkflowId) {
		body["sourceWorkflowId"] = request.SourceWorkflowId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CloseWorkflowTodos"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/closeWorkflowTodos"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CloseWorkflowTodosResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Converts a direct session to a work session.
//
// Description:
//
// Freezes the currently valid and completed direct model history of the source session for replication into a new work session, while retaining the source session. For hybrid sessions, the system performs a transform only on the direct history. Ordinary work history or old history with only display records is not included. The transform scope is not limited by directMaxHistoryRounds. The transform itself does not initiate a chat or run a skill. If you invoke the operation repeatedly for the same source session to query or continue the same transform, it produces at most one successful target. After success, the system always returns the original target, and subsequent messages in the source session do not trigger automatic synchronization. Only status=succeeded indicates that the target is ready for use. When the status is processing, continue to query using the same source sessionId. You cannot send messages to, fork, or share a target that is not yet ready. Returns SourceBusy if the source session is generating, NoConvertibleHistory if there is no valid model history, and ConvertedTargetUnavailable if a successful target has been deleted or its history cannot be recovered. The target is not rebuilt. Only ordinary sessions that are operable by the user and have work permissions are allowed. The system will deny restricted sources such as group_shared, task_follow_up, skill_follow_up, and skill_output_backfill. Backend view permissions do not grant transform rights.
//
// @param request - ConvertDirectConversationToWorkRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ConvertDirectConversationToWorkResponse
func (client *Client) ConvertDirectConversationToWorkWithContext(ctx context.Context, request *ConvertDirectConversationToWorkRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ConvertDirectConversationToWorkResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.SessionId) {
		body["sessionId"] = request.SessionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ConvertDirectConversationToWork"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/convertDirectConversationToWork"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ConvertDirectConversationToWorkResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the to-do badge counts.
//
// Description:
//
// Retrieves the to-do badge counts for the current user, including the number of pending and unread items.
//
// @param request - CountTodosRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CountTodosResponse
func (client *Client) CountTodosWithContext(ctx context.Context, request *CountTodosRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CountTodosResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CountTodos"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/countTodos"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CountTodosResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a digital employee in the current tenant and returns the employee ID. The caller must have development or management permissions for digital employees. By default, specified user authorization is used, and the creator is granted usage and management permissions.
//
// Description:
//
// Creates a digital employee based on business configurations and returns the digital employee ID. The creator is granted usage and management permissions, and can query the details by ID later.
//
// @param tmpReq - CreateAgentRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateAgentResponse
func (client *Client) CreateAgentWithContext(ctx context.Context, tmpReq *CreateAgentRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateAgentResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateAgentShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.BusinessAnalysis) {
		request.BusinessAnalysisShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.BusinessAnalysis, dara.String("businessAnalysis"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.BusinessLogics) {
		request.BusinessLogicsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.BusinessLogics, dara.String("businessLogics"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.ConnectionCodes) {
		request.ConnectionCodesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ConnectionCodes, dara.String("connectionCodes"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.LinkedDirectories) {
		request.LinkedDirectoriesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.LinkedDirectories, dara.String("linkedDirectories"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.RecommendedSkills) {
		request.RecommendedSkillsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.RecommendedSkills, dara.String("recommendedSkills"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.RelationObjectTypes) {
		request.RelationObjectTypesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.RelationObjectTypes, dara.String("relationObjectTypes"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Skills) {
		request.SkillsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Skills, dara.String("skills"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AvatarUrl) {
		body["avatarUrl"] = request.AvatarUrl
	}

	if !dara.IsNil(request.BusinessAnalysisShrink) {
		body["businessAnalysis"] = request.BusinessAnalysisShrink
	}

	if !dara.IsNil(request.BusinessLogicsShrink) {
		body["businessLogics"] = request.BusinessLogicsShrink
	}

	if !dara.IsNil(request.ConnectionCodesShrink) {
		body["connectionCodes"] = request.ConnectionCodesShrink
	}

	if !dara.IsNil(request.DepartmentId) {
		body["departmentId"] = request.DepartmentId
	}

	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DisplayName) {
		body["displayName"] = request.DisplayName
	}

	if !dara.IsNil(request.GraphName) {
		body["graphName"] = request.GraphName
	}

	if !dara.IsNil(request.JobDescription) {
		body["jobDescription"] = request.JobDescription
	}

	if !dara.IsNil(request.LinkedDirectoriesShrink) {
		body["linkedDirectories"] = request.LinkedDirectoriesShrink
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	if !dara.IsNil(request.PrimaryObjectType) {
		body["primaryObjectType"] = request.PrimaryObjectType
	}

	if !dara.IsNil(request.RecommendedSkillsShrink) {
		body["recommendedSkills"] = request.RecommendedSkillsShrink
	}

	if !dara.IsNil(request.RelationObjectTypesShrink) {
		body["relationObjectTypes"] = request.RelationObjectTypesShrink
	}

	if !dara.IsNil(request.SkillsShrink) {
		body["skills"] = request.SkillsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateAgent"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createAgent"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateAgentResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates Service notices.
//
// Description:
//
// ## Request description
//
// Creates a platform announcement. The calling identity must be mapped to a real platform user in the system O&M tenant and have the announcement management permission.
//
// - `priority`: the importance of the announcement. Valid values: URGENT, IMPORTANT, and GENERAL.
//
// - `targetTenantIds` / `targetRoleCodes`: used only when the corresponding target mode is SPECIFIED. Pass the values as a JSON array.
//
// - `effectiveStart` / `effectiveEnd`: the time in ISO 8601 format with a time zone.
//
// - `publishNow`: if set to true, the announcement is published immediately after creation. Otherwise, it is saved as a draft.
//
// @param tmpReq - CreateAnnouncementRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateAnnouncementResponse
func (client *Client) CreateAnnouncementWithContext(ctx context.Context, tmpReq *CreateAnnouncementRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateAnnouncementResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateAnnouncementShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.TargetRoleCodes) {
		request.TargetRoleCodesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TargetRoleCodes, dara.String("targetRoleCodes"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.TargetTenantIds) {
		request.TargetTenantIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TargetTenantIds, dara.String("targetTenantIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Content) {
		body["content"] = request.Content
	}

	if !dara.IsNil(request.DisplayPage) {
		body["displayPage"] = request.DisplayPage
	}

	if !dara.IsNil(request.DisplayType) {
		body["displayType"] = request.DisplayType
	}

	if !dara.IsNil(request.EffectiveEnd) {
		body["effectiveEnd"] = request.EffectiveEnd
	}

	if !dara.IsNil(request.EffectiveStart) {
		body["effectiveStart"] = request.EffectiveStart
	}

	if !dara.IsNil(request.Priority) {
		body["priority"] = request.Priority
	}

	if !dara.IsNil(request.PublishNow) {
		body["publishNow"] = request.PublishNow
	}

	if !dara.IsNil(request.TargetRoleCodesShrink) {
		body["targetRoleCodes"] = request.TargetRoleCodesShrink
	}

	if !dara.IsNil(request.TargetRoleMode) {
		body["targetRoleMode"] = request.TargetRoleMode
	}

	if !dara.IsNil(request.TargetTenantIdsShrink) {
		body["targetTenantIds"] = request.TargetTenantIdsShrink
	}

	if !dara.IsNil(request.TargetTenantMode) {
		body["targetTenantMode"] = request.TargetTenantMode
	}

	if !dara.IsNil(request.Title) {
		body["title"] = request.Title
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateAnnouncement"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createAnnouncement"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateAnnouncementResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a collaboration workspace and binds one to ten digital employees. You can also specify the workspace goal and additional human members. The creator automatically becomes the primary administrator, and the scope version is initialized to 0. Do not automatically retry if the creation result is unknown.
//
// Description:
//
// Binds initial digital employees and optional human members. The creator automatically becomes the primary administrator, and the initial scope version is 0.
//
// @param tmpReq - CreateCollaborationGroupRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateCollaborationGroupResponse
func (client *Client) CreateCollaborationGroupWithContext(ctx context.Context, tmpReq *CreateCollaborationGroupRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateCollaborationGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateCollaborationGroupShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.AgentNames) {
		request.AgentNamesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.AgentNames, dara.String("agentNames"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.MemberUserIds) {
		request.MemberUserIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.MemberUserIds, dara.String("memberUserIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AgentNamesShrink) {
		body["agentNames"] = request.AgentNamesShrink
	}

	if !dara.IsNil(request.Goal) {
		body["goal"] = request.Goal
	}

	if !dara.IsNil(request.MemberUserIdsShrink) {
		body["memberUserIds"] = request.MemberUserIdsShrink
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateCollaborationGroup"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createCollaborationGroup"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateCollaborationGroupResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a session.
//
// @param tmpReq - CreateConversationRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateConversationResponse
func (client *Client) CreateConversationWithContext(ctx context.Context, tmpReq *CreateConversationRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateConversationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateConversationShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.OperatingObjectName) {
		request.OperatingObjectNameShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.OperatingObjectName, dara.String("operatingObjectName"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Metadata) {
		body["metadata"] = request.Metadata
	}

	if !dara.IsNil(request.ObjectId) {
		body["objectId"] = request.ObjectId
	}

	if !dara.IsNil(request.OperatingObjectNameShrink) {
		body["operatingObjectName"] = request.OperatingObjectNameShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateConversation"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createConversation"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateConversationResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Registers a purely custom organization.
//
// Description:
//
// Registers a purely custom organization to subsequently push the department tree by using syncOrgStructure.
//
//	Registration logic:
//
//	1. Validates the corpId format (must start with a lowercase letter or digit, be 3 to 64 characters in length, and can contain hyphens).
//
//	2. Delegates the registration to OrgSyncAuthorizedService, which performs permission validation and checks for uniqueness within the tenant.
//
//	3. Returns the registration result.
//
//	Note: Purely custom organizations support only department tree synchronization and do not support member relationship synchronization.
//
// @param request - CreateCustomOrgRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateCustomOrgResponse
func (client *Client) CreateCustomOrgWithContext(ctx context.Context, request *CreateCustomOrgRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateCustomOrgResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CorpId) {
		body["corpId"] = request.CorpId
	}

	if !dara.IsNil(request.CorpName) {
		body["corpName"] = request.CorpName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateCustomOrg"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createCustomOrg"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateCustomOrgResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a free exploration work item and a group topic consistent with the page, and configures digital employees and the visibility scope.
//
// Description:
//
// Creates a free exploration work item and a group topic consistent with the page, and configures digital employees and the visibility scope. This operation does not send messages or execute automatically. It is not idempotent. If a timeout occurs, query queryWorkItemFeed first.
//
// @param tmpReq - CreateFreeExplorationWorkItemRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateFreeExplorationWorkItemResponse
func (client *Client) CreateFreeExplorationWorkItemWithContext(ctx context.Context, tmpReq *CreateFreeExplorationWorkItemRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateFreeExplorationWorkItemResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateFreeExplorationWorkItemShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.AgentNames) {
		request.AgentNamesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.AgentNames, dara.String("agentNames"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.MemberUserIds) {
		request.MemberUserIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.MemberUserIds, dara.String("memberUserIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AgentNamesShrink) {
		body["agentNames"] = request.AgentNamesShrink
	}

	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.MemberUserIdsShrink) {
		body["memberUserIds"] = request.MemberUserIdsShrink
	}

	if !dara.IsNil(request.Title) {
		body["title"] = request.Title
	}

	if !dara.IsNil(request.Visibility) {
		body["visibility"] = request.Visibility
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateFreeExplorationWorkItem"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createFreeExplorationWorkItem"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateFreeExplorationWorkItemResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a semantic graph and binds a data source.
//
// Description:
//
// Creates a semantic graph by using OpenAPI (synchronously creates a placeholder record with version 0.0.0) and binds a data source during creation.
//
//	Content editing is performed by using the personal draft API, and official publishing is performed in the product console.
//
//	Business orchestration:
//
//	1. Permission verification: verifies semantic management permissions for personal tokens, and allows deployment or system-level tokens.
//
//	2. Synchronously writes an active placeholder record to the database (schemaVersion is fixed to 0.0.0) and binds the data source. History is not written, and runtime reconstruction is not triggered.
//
//	3. The graph content is subsequently edited through personal drafts and officially published in the console.
//
//	Error codes:
//
//	- ERR.GraphSchema.GraphNameInvalid: The graph name is invalid.
//
//	- ERR.GraphSchema.GraphNameDuplicated: The graph name already exists.
//
//	- ERR.GraphSchema.DisplayNameInvalid: The display name is invalid or duplicated.
//
//	- ERR.GraphDataSource.*: The data source does not exist or cannot be bound because it is not of the RDB type.
//
// @param request - CreateGraphRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateGraphResponse
func (client *Client) CreateGraphWithContext(ctx context.Context, request *CreateGraphRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateGraphResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.BusinessProfile) {
		body["businessProfile"] = request.BusinessProfile
	}

	if !dara.IsNil(request.DataSourceId) {
		body["dataSourceId"] = request.DataSourceId
	}

	if !dara.IsNil(request.DisplayName) {
		body["displayName"] = request.DisplayName
	}

	if !dara.IsNil(request.GraphName) {
		body["graphName"] = request.GraphName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateGraph"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createGraph"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateGraphResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates DingTalk group chat knowledge for a group.
//
// Description:
//
// ## Request description
//
// - Connects a specified DingTalk group chat to the group knowledge base that the caller has joined.
//
// - The resource type is fixed to ALI_DING, the scope is fixed to GROUP, and the owning user is parsed from the gateway authentication identity.
//
// - groupId, chatId, and historyStartTime are required.
//
// - You can configure the subsequent synchronization frequency for updateFrequency by using preset or a five-part cron expression.
//
// - The server verifies the group membership of the caller, the directory permissions of the target group, and the uniqueness of the chatId within the scope.
//
// @param tmpReq - CreateGroupAliDingChatRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateGroupAliDingChatResponse
func (client *Client) CreateGroupAliDingChatWithContext(ctx context.Context, tmpReq *CreateGroupAliDingChatRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateGroupAliDingChatResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateGroupAliDingChatShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.UpdateFrequency) {
		request.UpdateFrequencyShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.UpdateFrequency, dara.String("updateFrequency"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ChatId) {
		body["chatId"] = request.ChatId
	}

	if !dara.IsNil(request.ChatName) {
		body["chatName"] = request.ChatName
	}

	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.GroupId) {
		body["groupId"] = request.GroupId
	}

	if !dara.IsNil(request.HistoryStartTime) {
		body["historyStartTime"] = request.HistoryStartTime
	}

	if !dara.IsNil(request.Notes) {
		body["notes"] = request.Notes
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	if !dara.IsNil(request.SourceTags) {
		body["sourceTags"] = request.SourceTags
	}

	if !dara.IsNil(request.UpdateFrequencyShrink) {
		body["updateFrequency"] = request.UpdateFrequencyShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateGroupAliDingChat"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createGroupAliDingChat"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateGroupAliDingChatResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Imports DingTalk online documents into a collaborative workspace.
//
// Description:
//
// Allows valid members to import documents into the physical directory of a workspace. Uses the fixed ALI_DING/Vacuum channel. You can query the document status after the asynchronous request is accepted.
//
// @param request - CreateGroupAliDingDocRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateGroupAliDingDocResponse
func (client *Client) CreateGroupAliDingDocWithContext(ctx context.Context, request *CreateGroupAliDingDocRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateGroupAliDingDocResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.FilePublicUrl) {
		body["filePublicUrl"] = request.FilePublicUrl
	}

	if !dara.IsNil(request.GroupId) {
		body["groupId"] = request.GroupId
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.SourceTags) {
		body["sourceTags"] = request.SourceTags
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateGroupAliDingDoc"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createGroupAliDingDoc"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateGroupAliDingDocResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates standard DingTalk group chat knowledge for a group.
//
// Description:
//
// ## Request description
//
// - Connects a specified standard DingTalk group chat to the group knowledge base that the caller has joined.
//
// - The resource type is fixed to DINGTALK, the scope is fixed to GROUP, and the owning user is parsed from the gateway authentication identity.
//
// - groupId, chatId, and historyStartTime are required.
//
// - You can configure the subsequent synchronization frequency for updateFrequency by using preset or a five-part cron expression.
//
// - The server verifies the group member identity of the caller and the target group directory permissions. The same group chat can be created as different sources.
//
// @param tmpReq - CreateGroupDingtalkChatRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateGroupDingtalkChatResponse
func (client *Client) CreateGroupDingtalkChatWithContext(ctx context.Context, tmpReq *CreateGroupDingtalkChatRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateGroupDingtalkChatResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateGroupDingtalkChatShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.UpdateFrequency) {
		request.UpdateFrequencyShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.UpdateFrequency, dara.String("updateFrequency"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ChatId) {
		body["chatId"] = request.ChatId
	}

	if !dara.IsNil(request.ChatName) {
		body["chatName"] = request.ChatName
	}

	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.GroupId) {
		body["groupId"] = request.GroupId
	}

	if !dara.IsNil(request.HistoryStartTime) {
		body["historyStartTime"] = request.HistoryStartTime
	}

	if !dara.IsNil(request.Notes) {
		body["notes"] = request.Notes
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	if !dara.IsNil(request.SourceTags) {
		body["sourceTags"] = request.SourceTags
	}

	if !dara.IsNil(request.UpdateFrequencyShrink) {
		body["updateFrequency"] = request.UpdateFrequencyShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateGroupDingtalkChat"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createGroupDingtalkChat"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateGroupDingtalkChatResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a material directory in a collaborative workspace.
//
// Description:
//
// Valid workspace members can create physical subdirectories. If the parent directory is omitted or set to root, the internal root is used and created lazily on the first attempt. The parent directory must belong to the current workspace.
//
// @param request - CreateGroupDirectoryRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateGroupDirectoryResponse
func (client *Client) CreateGroupDirectoryWithContext(ctx context.Context, request *CreateGroupDirectoryRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateGroupDirectoryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.GroupId) {
		body["groupId"] = request.GroupId
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.ParentDirectoryId) {
		body["parentDirectoryId"] = request.ParentDirectoryId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateGroupDirectory"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createGroupDirectory"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateGroupDirectoryResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Collects Lark group chats to a workspace.
//
// Description:
//
// A trusted platform user acts as a Lark connector user. After workspace authentication is passed, data is collected asynchronously. The frontend queries the actual status by retrieving the details.
//
// @param tmpReq - CreateGroupFeishuChatRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateGroupFeishuChatResponse
func (client *Client) CreateGroupFeishuChatWithContext(ctx context.Context, tmpReq *CreateGroupFeishuChatRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateGroupFeishuChatResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateGroupFeishuChatShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.UpdateFrequency) {
		request.UpdateFrequencyShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.UpdateFrequency, dara.String("updateFrequency"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ChatId) {
		body["chatId"] = request.ChatId
	}

	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.GroupId) {
		body["groupId"] = request.GroupId
	}

	if !dara.IsNil(request.HistoryStartTime) {
		body["historyStartTime"] = request.HistoryStartTime
	}

	if !dara.IsNil(request.Notes) {
		body["notes"] = request.Notes
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	if !dara.IsNil(request.SourceTags) {
		body["sourceTags"] = request.SourceTags
	}

	if !dara.IsNil(request.UpdateFrequencyShrink) {
		body["updateFrequency"] = request.UpdateFrequencyShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateGroupFeishuChat"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createGroupFeishuChat"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateGroupFeishuChatResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a group knowledge resource from a single Lark online document by using the current user\\"s Lark authorization.
//
// Description:
//
// ## Request description\\n\\nFixed to `ONLINE_DOC + FEISHU + GROUP`. `groupId` is required. If `directoryId` is omitted, the root directory of the group knowledge base is used. Group membership and directory write permissions are verified by the backend.
//
// @param tmpReq - CreateGroupFeishuDocRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateGroupFeishuDocResponse
func (client *Client) CreateGroupFeishuDocWithContext(ctx context.Context, tmpReq *CreateGroupFeishuDocRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateGroupFeishuDocResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateGroupFeishuDocShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ObjectBindings) {
		request.ObjectBindingsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ObjectBindings, dara.String("objectBindings"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.SyncConfig) {
		request.SyncConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.SyncConfig, dara.String("syncConfig"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.DocUrl) {
		body["docUrl"] = request.DocUrl
	}

	if !dara.IsNil(request.GroupId) {
		body["groupId"] = request.GroupId
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.Notes) {
		body["notes"] = request.Notes
	}

	if !dara.IsNil(request.ObjectBindingsShrink) {
		body["objectBindings"] = request.ObjectBindingsShrink
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	if !dara.IsNil(request.SourceTags) {
		body["sourceTags"] = request.SourceTags
	}

	if !dara.IsNil(request.SyncConfigShrink) {
		body["syncConfig"] = request.SyncConfigShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateGroupFeishuDoc"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createGroupFeishuDoc"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateGroupFeishuDocResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// # Upload a local file to a collaboration space
//
// Description:
//
// First use getSourceUploadSignature to complete a local file PUT, then submit the fileRecordId of the current tenant\\"s own SOURCE/OSS. The file path and name are read by the server and fixed as FILE/LOCAL/GROUP. Writable members can write to the physical directory of the space; when directoryId is omitted or set to root, the space root is used. Returns the creation result; subsequent parsing status requires a query.
//
// @param request - CreateGroupFileRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateGroupFileResponse
func (client *Client) CreateGroupFileWithContext(ctx context.Context, request *CreateGroupFileRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateGroupFileResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.FileRecordId) {
		body["fileRecordId"] = request.FileRecordId
	}

	if !dara.IsNil(request.GroupId) {
		body["groupId"] = request.GroupId
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.SourceTags) {
		body["sourceTags"] = request.SourceTags
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateGroupFile"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createGroupFile"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateGroupFileResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Collects public web pages into a collaboration workspace.
//
// Description:
//
// Allows valid members to collect web pages into the physical directory of a workspace. Uses a fixed PUBLIC_URL or GROUP and the getGroupSource operation to query the backend status.
//
// @param request - CreateGroupPublicUrlRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateGroupPublicUrlResponse
func (client *Client) CreateGroupPublicUrlWithContext(ctx context.Context, request *CreateGroupPublicUrlRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateGroupPublicUrlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.GroupId) {
		body["groupId"] = request.GroupId
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.Notes) {
		body["notes"] = request.Notes
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	if !dara.IsNil(request.OriginalUrl) {
		body["originalUrl"] = request.OriginalUrl
	}

	if !dara.IsNil(request.SourceTags) {
		body["sourceTags"] = request.SourceTags
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateGroupPublicUrl"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createGroupPublicUrl"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateGroupPublicUrlResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Uploads plain text to a collaboration workspace.
//
// Description:
//
// Allows valid workspace members to upload plain text to a physical directory. The type is fixed to TEXT or GROUP. If directoryId or root is omitted, the workspace root is resolved. The body and final name follow the provider processing rules. The response returns the actual status and real directory, which does not indicate that the resolution is complete.
//
// @param request - CreateGroupTextRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateGroupTextResponse
func (client *Client) CreateGroupTextWithContext(ctx context.Context, request *CreateGroupTextRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateGroupTextResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.GroupId) {
		body["groupId"] = request.GroupId
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.SourceTags) {
		body["sourceTags"] = request.SourceTags
	}

	if !dara.IsNil(request.TextContent) {
		body["textContent"] = request.TextContent
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateGroupText"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createGroupText"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateGroupTextResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Uploads an Ali Ding online document to the enterprise knowledge base. Management permissions are required.
//
// Description:
//
// ## Request description
//
// - This operation adds an Ali Ding online document to a specified enterprise knowledge base.
//
// - The caller must have the DEVELOPMENT_KB_MANAGE feature permission.
//
// - Set source_type to ONLINE_DOC, platform to ALI_DING, and scope to TENANT.
//
// - If directoryId is not provided, the document is bound to the root directory of the current digital employee by default. If provided, it must be a valid directory ID under the current tenant.
//
// - The filePublicUrl parameter is required and specifies the public access URL of the Ali Ding online document to be uploaded.
//
// - Optional parameters include operatingObjectName (digital employee name), description (resource description), knowledgeId (knowledge base ID), and sourceTags (resource tags).
//
// - A successful response returns information about the newly created resource, such as sourceId, name, status, directoryId, and creation time.
//
// @param request - CreateKnowledgeBaseAliDingDocRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateKnowledgeBaseAliDingDocResponse
func (client *Client) CreateKnowledgeBaseAliDingDocWithContext(ctx context.Context, request *CreateKnowledgeBaseAliDingDocRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateKnowledgeBaseAliDingDocResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.FilePublicUrl) {
		body["filePublicUrl"] = request.FilePublicUrl
	}

	if !dara.IsNil(request.KnowledgeId) {
		body["knowledgeId"] = request.KnowledgeId
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	if !dara.IsNil(request.SourceTags) {
		body["sourceTags"] = request.SourceTags
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateKnowledgeBaseAliDingDoc"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createKnowledgeBaseAlidingDoc"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateKnowledgeBaseAliDingDocResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a new category directory in the enterprise knowledge base.
//
// Description:
//
// ## Request description
//
// - This operation allows users with the DEVELOPMENT_KB_MANAGE permission to create a new category for the enterprise knowledge base.
//
// - You can specify a parent category ID during creation. If not specified, the new category is mounted directly under the root directory of the enterprise knowledge base.
//
// - The system automatically checks for issues such as name conflicts and directory depth limits.
//
// - The tenant_id and user_id are obtained only through the authenticated identity. Even if provided in the request body, they are ignored.
//
// - Ensure that the provided parentDirectoryId, if any, belongs to the current tenant.
//
// @param request - CreateKnowledgeBaseDirectoryRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateKnowledgeBaseDirectoryResponse
func (client *Client) CreateKnowledgeBaseDirectoryWithContext(ctx context.Context, request *CreateKnowledgeBaseDirectoryRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateKnowledgeBaseDirectoryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.ParentDirectoryId) {
		body["parentDirectoryId"] = request.ParentDirectoryId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateKnowledgeBaseDirectory"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createKnowledgeBaseDirectory"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateKnowledgeBaseDirectoryResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a single Lark online document in the enterprise knowledge base by using the current user\\"s Lark authorization.
//
// Description:
//
// ## Request description\\n\\nFixed to `ONLINE_DOC + FEISHU + TENANT`. `directoryId` is required. To invoke this operation, you must have the enterprise knowledge base feature permissions and the knowledge base management permissions for the target knowledge base.
//
// @param tmpReq - CreateKnowledgeBaseFeishuDocRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateKnowledgeBaseFeishuDocResponse
func (client *Client) CreateKnowledgeBaseFeishuDocWithContext(ctx context.Context, tmpReq *CreateKnowledgeBaseFeishuDocRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateKnowledgeBaseFeishuDocResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateKnowledgeBaseFeishuDocShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ObjectBindings) {
		request.ObjectBindingsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ObjectBindings, dara.String("objectBindings"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.SyncConfig) {
		request.SyncConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.SyncConfig, dara.String("syncConfig"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.DocUrl) {
		body["docUrl"] = request.DocUrl
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.Notes) {
		body["notes"] = request.Notes
	}

	if !dara.IsNil(request.ObjectBindingsShrink) {
		body["objectBindings"] = request.ObjectBindingsShrink
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	if !dara.IsNil(request.SourceTags) {
		body["sourceTags"] = request.SourceTags
	}

	if !dara.IsNil(request.SyncConfigShrink) {
		body["syncConfig"] = request.SyncConfigShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateKnowledgeBaseFeishuDoc"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createKnowledgeBaseFeishuDoc"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateKnowledgeBaseFeishuDocResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Uploads a specified file to the enterprise knowledge base. Management permissions are required.
//
// Description:
//
// ## Request description
//
// - This operation uploads a file to the enterprise knowledge base.
//
// - You must have the DEVELOPMENT_KB_MANAGE feature permission to call this API operation.
//
// - When uploading a file, you must provide the Object Storage Service (OSS) persistence URL of the file (filePath).
//
// - Optional parameters include the public access URL and the original file name to improve the completeness of the file information.
//
// - If directoryId is specified, the file is placed in the specified directory of the enterprise knowledge base. Otherwise, the file is bound to the default root directory of the current digital employee.
//
// - You can use sourceTags to add tags to resources for subsequent management and retrieval.
//
// - This operation triggers billing for unstructured data parsing (UNSTRUCTURED_PARSE). Make sure that your account balance is sufficient.
//
// @param request - CreateKnowledgeBaseFileRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateKnowledgeBaseFileResponse
func (client *Client) CreateKnowledgeBaseFileWithContext(ctx context.Context, request *CreateKnowledgeBaseFileRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateKnowledgeBaseFileResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.FileExt) {
		body["fileExt"] = request.FileExt
	}

	if !dara.IsNil(request.FileName) {
		body["fileName"] = request.FileName
	}

	if !dara.IsNil(request.FilePath) {
		body["filePath"] = request.FilePath
	}

	if !dara.IsNil(request.FilePublicUrl) {
		body["filePublicUrl"] = request.FilePublicUrl
	}

	if !dara.IsNil(request.FileRecordId) {
		body["fileRecordId"] = request.FileRecordId
	}

	if !dara.IsNil(request.KnowledgeId) {
		body["knowledgeId"] = request.KnowledgeId
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	if !dara.IsNil(request.SourceTags) {
		body["sourceTags"] = request.SourceTags
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateKnowledgeBaseFile"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createKnowledgeBaseFile"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateKnowledgeBaseFileResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Ingests a single public web page into the enterprise knowledge base of the current user.
//
// Description:
//
// ## Request description\\n\\nThe scope is fixed to `PUBLIC_URL + TENANT`, and the user is determined by the trusted OpenAPI identity. A successful creation only indicates that the request is accepted. You can invoke the getKnowledgeBaseSource operation to query the background ingestion status. The `directoryId` parameter is required, and the caller must have knowledge base management permissions for the target knowledge base.
//
// @param request - CreateKnowledgeBasePublicUrlRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateKnowledgeBasePublicUrlResponse
func (client *Client) CreateKnowledgeBasePublicUrlWithContext(ctx context.Context, request *CreateKnowledgeBasePublicUrlRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateKnowledgeBasePublicUrlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.Notes) {
		body["notes"] = request.Notes
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	if !dara.IsNil(request.OriginalUrl) {
		body["originalUrl"] = request.OriginalUrl
	}

	if !dara.IsNil(request.SourceTags) {
		body["sourceTags"] = request.SourceTags
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateKnowledgeBasePublicUrl"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createKnowledgeBasePublicUrl"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateKnowledgeBasePublicUrlResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds plain text content to a specified enterprise knowledge base.
//
// Description:
//
// ## Request description
//
// - This API operation is used to upload plain text information to an enterprise knowledge base. The invoker must have the corresponding management permissions.
//
// - The textContent field is required and represents the plain text content to be uploaded.
//
// - Optional parameters include the digital employee name (operatingObjectName) and resource description (description), which allow users to customize more details.
//
// - If directoryId is provided, the uploaded text is attached to the specified knowledge base folder. If not provided, it is attached to the root folder of the current digital employee by default.
//
// - You can use sourceTags to label resources, making it easier to manage and retrieve them later.
//
// - Before invoking this API operation, ensure that the identity verification method is correctly configured to authenticate via AK, BearerToken, or APP, and that you have the DEVELOPMENT_KB_MANAGE permission.
//
// @param request - CreateKnowledgeBaseTextRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateKnowledgeBaseTextResponse
func (client *Client) CreateKnowledgeBaseTextWithContext(ctx context.Context, request *CreateKnowledgeBaseTextRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateKnowledgeBaseTextResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.KnowledgeId) {
		body["knowledgeId"] = request.KnowledgeId
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	if !dara.IsNil(request.SourceTags) {
		body["sourceTags"] = request.SourceTags
	}

	if !dara.IsNil(request.TextContent) {
		body["textContent"] = request.TextContent
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateKnowledgeBaseText"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createKnowledgeBaseText"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateKnowledgeBaseTextResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an offline recording in an enterprise knowledge base.
//
// Description:
//
// Creates an uploaded recording as an offline meeting resource in an enterprise knowledge base. The sourceType is fixed to VOICE_MEETING, the scope is fixed to TENANT, and the meeting mode is fixed to OFFLINE. You must specify the target enterprise knowledge base directory directoryId and have administrative permissions for the knowledge base. Personal directories, collaborative workspace directories, and directories of other tenants cannot be used as targets. Call GetSourceUploadSignature with scope=knowledge and PUT the file first, and then pass the returned fileUrl. OSS object keys supported by existing recording services are also compatible. The API itself does not transmit audio binaries. This API reuses the internal offline recording storage, metering and billing, and background transcription pipelines. The resource status returned upon creation does not indicate that transcription is complete. During the creation phase, a transcription task is submitted and the media duration is synchronously detected. The gateway timeout is 300,000 milliseconds. This API does not provide an idempotency key. If a request times out or the connection is disconnected, query the target knowledge base first to confirm whether the resource has been created to avoid duplicate resources or duplicate billing caused by direct retries. The identity is obtained from the unified authentication chain. Specifying the tenant, user, scope, sourceType, or settings in the request body is not accepted.
//
// @param request - CreateKnowledgeBaseVoiceMeetingRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateKnowledgeBaseVoiceMeetingResponse
func (client *Client) CreateKnowledgeBaseVoiceMeetingWithContext(ctx context.Context, request *CreateKnowledgeBaseVoiceMeetingRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateKnowledgeBaseVoiceMeetingResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.FileUrl) {
		body["fileUrl"] = request.FileUrl
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	if !dara.IsNil(request.SourceTags) {
		body["sourceTags"] = request.SourceTags
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateKnowledgeBaseVoiceMeeting"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createKnowledgeBaseVoiceMeeting"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateKnowledgeBaseVoiceMeetingResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates personal knowledge from an Alibaba DingTalk group chat.
//
// Description:
//
// ## Request description
//
// - Connects a specified Alibaba DingTalk group chat to the personal knowledge base of the current user.
//
// - The resource type is fixed to ALI_DING, the scope is fixed to PERSONAL, and the owning user is parsed from the gateway authentication identity.
//
// - historyStartTime is required and supports the YYYY-MM-DD or YYYY-MM-DD HH:MM:SS format.
//
// - updateFrequency allows you to configure the subsequent synchronization frequency by using a preset or a five-part cron expression.
//
// - chatId must be unique within the target personal scope.
//
// @param tmpReq - CreatePersonalAliDingChatRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreatePersonalAliDingChatResponse
func (client *Client) CreatePersonalAliDingChatWithContext(ctx context.Context, tmpReq *CreatePersonalAliDingChatRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreatePersonalAliDingChatResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreatePersonalAliDingChatShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.UpdateFrequency) {
		request.UpdateFrequencyShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.UpdateFrequency, dara.String("updateFrequency"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ChatId) {
		body["chatId"] = request.ChatId
	}

	if !dara.IsNil(request.ChatName) {
		body["chatName"] = request.ChatName
	}

	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.HistoryStartTime) {
		body["historyStartTime"] = request.HistoryStartTime
	}

	if !dara.IsNil(request.Notes) {
		body["notes"] = request.Notes
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	if !dara.IsNil(request.SourceTags) {
		body["sourceTags"] = request.SourceTags
	}

	if !dara.IsNil(request.UpdateFrequencyShrink) {
		body["updateFrequency"] = request.UpdateFrequencyShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreatePersonalAliDingChat"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createPersonalAliDingChat"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreatePersonalAliDingChatResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Uploads DingTalk meeting files to the personal resource library of the current digital employee.
//
// Description:
//
// ## Request description
//
// - This API is used to upload DingTalk meeting materials, such as audio and video files and Shanji links, to the My Resources section of a specified digital employee.
//
// - The source_type is fixed to ALI_DING_MEETING, and the scope is fixed to PERSONAL.
//
// - You must provide a public audio and video OSS URL (ossUrl) and the original Shanji link (shanjiUrl).
//
// - Optionally, you can specify the target personal directory ID (directoryId). If not specified, it is automatically bound to the default root directory of the current digital employee.
//
// - You can add a resource description (description) and meeting notes (notes). The meeting notes can be used for auxiliary analysis.
//
// - This operation requires appropriate authentication. It supports one of the following three authentication methods: AK, BearerToken, and APP.
//
// @param request - CreatePersonalAliDingMeetingRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreatePersonalAliDingMeetingResponse
func (client *Client) CreatePersonalAliDingMeetingWithContext(ctx context.Context, request *CreatePersonalAliDingMeetingRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreatePersonalAliDingMeetingResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.Notes) {
		body["notes"] = request.Notes
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	if !dara.IsNil(request.ShanjiUrl) {
		body["shanjiUrl"] = request.ShanjiUrl
	}

	if !dara.IsNil(request.SourceTags) {
		body["sourceTags"] = request.SourceTags
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreatePersonalAliDingMeeting"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createPersonalAliDingMeeting"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreatePersonalAliDingMeetingResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Uploads a DingTalk online document to the personal resources of the current digital employee.
//
// Description:
//
// ## Request description
//
// - This API is used to add a DingTalk online document to My Resources of a specified digital employee.
//
// - Fixed parameters include `source_type=ONLINE_DOC`, `platform=ALI_DING`, and `scope=PERSONAL`.
//
// - If `directoryId` is not provided, the document is attached to the root folder of the current digital employee by default. If it is provided, make sure that the folder belongs to the current user and exists under the current digital employee.
//
// - When you invoke the API, metering is started and logs of Related operations are recorded.
//
// - For security purposes, `tenant_id` and `user_id` are obtained only from the authentication identity. The values of these fields provided by the caller are ignored.
//
// - If any validation fails or the system fails to execute the request, an exception is thrown through the service, which is transformed into a POP error code and returned to the caller.
//
// @param request - CreatePersonalAlidingDocRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreatePersonalAlidingDocResponse
func (client *Client) CreatePersonalAlidingDocWithContext(ctx context.Context, request *CreatePersonalAlidingDocRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreatePersonalAlidingDocResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.FilePublicUrl) {
		body["filePublicUrl"] = request.FilePublicUrl
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	if !dara.IsNil(request.SourceTags) {
		body["sourceTags"] = request.SourceTags
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreatePersonalAlidingDoc"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createPersonalAliDingDoc"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreatePersonalAlidingDocResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds the entire DingTalk knowledge base to the personal resources of the current digital employee.
//
// Description:
//
// ## Request description
//
// - This API creates a DingTalk knowledge base and mounts it to the personal resource directory of a specified digital employee.
//
// - The platform parameter is fixed to ALI_DING, and the directory_type parameter is fixed to PERSONAL.
//
// - If directoryId is provided, the system verifies whether the directory exists and belongs to the current tenant and the personal type.
//
// - During creation, the root directory of the knowledge base is initialized with the status set to RUNNING. Background tasks are dispatched based on the provided synchronization configuration to pull the remote directory tree and create child nodes.
//
// - For security purposes, tenant_id and user_id are obtained only from the authenticated identity. These fields in the request body are ignored.
//
// - The synchronization configuration is optional. If enabled, a cron expression must be provided. If not provided or disabled, scheduled synchronization is not performed by default.
//
// - The knowledge base name can be customized. If not provided, it is automatically populated after background synchronization.
//
// - Multi-value object binding is supported. Related information is serialized and stored in the knowledge base metadata.
//
// @param tmpReq - CreatePersonalAlidingKnowledgeBaseRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreatePersonalAlidingKnowledgeBaseResponse
func (client *Client) CreatePersonalAlidingKnowledgeBaseWithContext(ctx context.Context, tmpReq *CreatePersonalAlidingKnowledgeBaseRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreatePersonalAlidingKnowledgeBaseResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreatePersonalAlidingKnowledgeBaseShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ObjectBindings) {
		request.ObjectBindingsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ObjectBindings, dara.String("objectBindings"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.SyncConfig) {
		request.SyncConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.SyncConfig, dara.String("syncConfig"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.KbName) {
		body["kbName"] = request.KbName
	}

	if !dara.IsNil(request.KbUrl) {
		body["kbUrl"] = request.KbUrl
	}

	if !dara.IsNil(request.ObjectBindingsShrink) {
		body["objectBindings"] = request.ObjectBindingsShrink
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	if !dara.IsNil(request.SourceTags) {
		body["sourceTags"] = request.SourceTags
	}

	if !dara.IsNil(request.SyncConfigShrink) {
		body["syncConfig"] = request.SyncConfigShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreatePersonalAlidingKnowledgeBase"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createPersonalAliDingKnowledgeBase"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreatePersonalAlidingKnowledgeBaseResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates personal knowledge for a regular DingTalk group chat.
//
// Description:
//
// ## Request description
//
// - Integrates a specified regular DingTalk group chat into the personal knowledge base of the current user.
//
// - The resource type is fixed to DINGTALK, the scope is fixed to PERSONAL, and the owning user is parsed from the gateway authentication identity.
//
// - historyStartTime is required and supports the YYYY-MM-DD or YYYY-MM-DD HH:MM:SS format.
//
// - updateFrequency can be configured with a preset or a five-part cron expression for the subsequent synchronization frequency.
//
// - The same group chat can be created as different sources, and each source is isolated by sourceId.
//
// @param tmpReq - CreatePersonalDingtalkChatRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreatePersonalDingtalkChatResponse
func (client *Client) CreatePersonalDingtalkChatWithContext(ctx context.Context, tmpReq *CreatePersonalDingtalkChatRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreatePersonalDingtalkChatResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreatePersonalDingtalkChatShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.UpdateFrequency) {
		request.UpdateFrequencyShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.UpdateFrequency, dara.String("updateFrequency"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ChatId) {
		body["chatId"] = request.ChatId
	}

	if !dara.IsNil(request.ChatName) {
		body["chatName"] = request.ChatName
	}

	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.HistoryStartTime) {
		body["historyStartTime"] = request.HistoryStartTime
	}

	if !dara.IsNil(request.Notes) {
		body["notes"] = request.Notes
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	if !dara.IsNil(request.SourceTags) {
		body["sourceTags"] = request.SourceTags
	}

	if !dara.IsNil(request.UpdateFrequencyShrink) {
		body["updateFrequency"] = request.UpdateFrequencyShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreatePersonalDingtalkChat"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createPersonalDingtalkChat"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreatePersonalDingtalkChatResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Deprecated: OpenAPI CreatePersonalDingtalkMeeting is deprecated
//
// Summary:
//
// Uploads a DingTalk meeting to the personal resource library of the current digital employee.
//
// Description:
//
// ## Request description
//
// - This operation uploads a DingTalk meeting as a resource to the My Resources section of a specified digital employee.
//
// - The source_type parameter is fixed to DINGTALK_MEETING, and the scope parameter is fixed to PERSONAL.
//
// - If credentialId is not provided, the system default configurations are used.
//
// - If directoryId is not specified, the resource is automatically attached to the default root folder of the current digital employee. If specified, it must be an existing personal folder of the invoker under the digital employee.
//
// - The optional parameters description and notes are used to describe the resource and record meeting notes, respectively. The notes parameter is used for auxiliary analysis.
//
// @param request - CreatePersonalDingtalkMeetingRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreatePersonalDingtalkMeetingResponse
func (client *Client) CreatePersonalDingtalkMeetingWithContext(ctx context.Context, request *CreatePersonalDingtalkMeetingRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreatePersonalDingtalkMeetingResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CredentialId) {
		body["credentialId"] = request.CredentialId
	}

	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.Notes) {
		body["notes"] = request.Notes
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	if !dara.IsNil(request.RoomCode) {
		body["roomCode"] = request.RoomCode
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreatePersonalDingtalkMeeting"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createPersonalDingtalkMeeting"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreatePersonalDingtalkMeetingResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Uploads a meeting to the personal knowledge base of the current user by using a standard DingTalk Minutes URL.
//
// Description:
//
// ## Request description
//
// - This API creates a meeting resource by using a standard DingTalk Minutes link. The collection method is fixed to the DWS corresponding to personal OAuth.
//
// - `source_type` is fixed to `DINGTALK_MEETING`, and `scope` is fixed to `PERSONAL`.
//
// - You must provide a standard DingTalk Minutes link or taskUuid (`shanjiUrl`).
//
// - You can optionally specify the target personal folder ID (`directoryId`). If not specified, the default root folder of the current digital employee is used.
//
// - You can add a resource description (`description`) and meeting notes (`notes`).
//
// - This operation supports one of the following three authentication methods: AK, BearerToken, and APP.
//
// @param request - CreatePersonalDingtalkMinutesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreatePersonalDingtalkMinutesResponse
func (client *Client) CreatePersonalDingtalkMinutesWithContext(ctx context.Context, request *CreatePersonalDingtalkMinutesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreatePersonalDingtalkMinutesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.Notes) {
		body["notes"] = request.Notes
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	if !dara.IsNil(request.ShanjiUrl) {
		body["shanjiUrl"] = request.ShanjiUrl
	}

	if !dara.IsNil(request.SourceTags) {
		body["sourceTags"] = request.SourceTags
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreatePersonalDingtalkMinutes"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createPersonalDingtalkMinutes"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreatePersonalDingtalkMinutesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a personal directory (category) under My Resources.
//
// Description:
//
// ## Request description
//
// - This API creates a personal directory (category) under My Resources.
//
// - If parentDirectoryId is not provided, the system automatically uses or creates the default root directory of the current digital employee as the parent directory.
//
// - If parentDirectoryId is provided, it must be an existing personal directory of the current user under the current digital employee.
//
// - tenant_id and user_id are derived only from the authenticated identity. These fields are ignored if passed in the request body by the caller.
//
// @param request - CreatePersonalDirectoryRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreatePersonalDirectoryResponse
func (client *Client) CreatePersonalDirectoryWithContext(ctx context.Context, request *CreatePersonalDirectoryRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreatePersonalDirectoryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	if !dara.IsNil(request.ParentDirectoryId) {
		body["parentDirectoryId"] = request.ParentDirectoryId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreatePersonalDirectory"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createPersonalDirectory"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreatePersonalDirectoryResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a single Lark group chat as a personal knowledge resource by using the current user\\"s Lark authorization.
//
// Description:
//
// ## Request description
//
// This API uses the Lark application connection managed by the user corresponding to the current OpenAPI identity. It pulls the name and historical messages of the specified group chat through the built-in CLI of the project, and creates them in the user\\"s personal knowledge base.
//
// - chatId: The Lark group chat ID, which must start with oc_.
//
// - directoryId (optional): The ID of the destination personal directory. If omitted, the default personal root directory of the current user is used.
//
// - historyStartTime (optional): The start time of historical messages. The YYYY-MM-DD or YYYY-MM-DD HH:MM:SS format is supported.
//
// - updateFrequency (optional): The scheduled synchronization configuration at the source level. Preset frequencies or a five-part cron expression are supported.
//
// - description, operatingObjectName, notes, and sourceTags: Optional source metadata.
//
// Security constraints: The source type is fixed to FEISHU, and the knowledge scope is fixed to PERSONAL. The Lark connector user is determined by the POP trusted identity, and credentials or user IDs passed by the caller are not accepted.
//
// @param tmpReq - CreatePersonalFeishuChatRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreatePersonalFeishuChatResponse
func (client *Client) CreatePersonalFeishuChatWithContext(ctx context.Context, tmpReq *CreatePersonalFeishuChatRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreatePersonalFeishuChatResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreatePersonalFeishuChatShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.UpdateFrequency) {
		request.UpdateFrequencyShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.UpdateFrequency, dara.String("updateFrequency"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ChatId) {
		body["chatId"] = request.ChatId
	}

	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.HistoryStartTime) {
		body["historyStartTime"] = request.HistoryStartTime
	}

	if !dara.IsNil(request.Notes) {
		body["notes"] = request.Notes
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	if !dara.IsNil(request.SourceTags) {
		body["sourceTags"] = request.SourceTags
	}

	if !dara.IsNil(request.UpdateFrequencyShrink) {
		body["updateFrequency"] = request.UpdateFrequencyShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreatePersonalFeishuChat"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createPersonalFeishuChat"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreatePersonalFeishuChatResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a personal knowledge resource from a single Lark online document by using the current user\\"s Lark authorization.
//
// Description:
//
// ## Request description\\n\\nThe value is fixed to `ONLINE_DOC + FEISHU + PERSONAL`. The user of the Lark connector is determined by the trusted OpenAPI identity. If `directoryId` is omitted, the default personal root directory of the current user is used.
//
// @param tmpReq - CreatePersonalFeishuDocRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreatePersonalFeishuDocResponse
func (client *Client) CreatePersonalFeishuDocWithContext(ctx context.Context, tmpReq *CreatePersonalFeishuDocRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreatePersonalFeishuDocResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreatePersonalFeishuDocShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ObjectBindings) {
		request.ObjectBindingsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ObjectBindings, dara.String("objectBindings"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.SyncConfig) {
		request.SyncConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.SyncConfig, dara.String("syncConfig"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.DocUrl) {
		body["docUrl"] = request.DocUrl
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.Notes) {
		body["notes"] = request.Notes
	}

	if !dara.IsNil(request.ObjectBindingsShrink) {
		body["objectBindings"] = request.ObjectBindingsShrink
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	if !dara.IsNil(request.SourceTags) {
		body["sourceTags"] = request.SourceTags
	}

	if !dara.IsNil(request.SyncConfigShrink) {
		body["syncConfig"] = request.SyncConfigShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreatePersonalFeishuDoc"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createPersonalFeishuDoc"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreatePersonalFeishuDocResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Uploads a Lark Minutes meeting file to the personal resource library of the current digital worker.
//
// Description:
//
// ## Request description
//
// This API uploads meeting records from Lark Minutes to the My Resources section of a specified digital worker. By providing required parameters such as the unique identifier of the Lark Minutes record (`minuteToken`) and the credential ID (`credentialId`), you can migrate and save the meeting content. If the target directory is not specified, the resource is bound to the root directory of the current digital worker by default.
//
// - `operatingObjectName`: the name of the digital worker that performs the operation.
//
// - `name`: the display name of the uploaded resource in the system.
//
// - `minuteToken`: the unique identifier of the meeting from the Lark Minutes platform.
//
// - `credentialId`: the ID associated with specific authentication information, used to verify the validity of the request.
//
// - `directoryId` (optional): the ID of the target personal directory where the resource is to be stored. If this field is omitted, the resource is automatically placed in the default location.
//
// - `description` (optional): a short description or remark for the uploaded resource.
//
// Precautions:
//
// - Ensure the validity of the provided `minuteToken` and `credentialId`.
//
// - When `directoryId` is specified, make sure it belongs to one of the available personal directories for the caller in the current digital worker environment.
//
// @param request - CreatePersonalFeishuMinuteRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreatePersonalFeishuMinuteResponse
func (client *Client) CreatePersonalFeishuMinuteWithContext(ctx context.Context, request *CreatePersonalFeishuMinuteRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreatePersonalFeishuMinuteResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CredentialId) {
		body["credentialId"] = request.CredentialId
	}

	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.MinuteToken) {
		body["minuteToken"] = request.MinuteToken
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	if !dara.IsNil(request.SourceTags) {
		body["sourceTags"] = request.SourceTags
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreatePersonalFeishuMinute"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createPersonalFeishuMinute"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreatePersonalFeishuMinuteResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Uploads a file to the personal resource library of the current digital employee.
//
// Description:
//
// ## Request description
//
// - This API uploads a file to the "My Resources" section of a specified digital employee.
//
// - `source_type` is fixed to `FILE`, `scope` is fixed to `PERSONAL`, and `platform` is fixed to `LOCAL`.
//
// - An OSS persistence address (`filePath`) must be provided for the file. Other information such as the public access URL and original file name is optional.
//
// - If the destination directory ID (`directoryId`) is not specified, the file is automatically attached to the default root directory of the current digital employee. If it is specified, ensure that the directory belongs to the personal directory of the invoker.
//
// - Multiple authentication methods such as AK, BearerToken, and APP are supported to authenticate securely.
//
// - The operation type is write (`write`), and operation logs are recorded for subsequent auditing.
//
// @param request - CreatePersonalFileRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreatePersonalFileResponse
func (client *Client) CreatePersonalFileWithContext(ctx context.Context, request *CreatePersonalFileRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreatePersonalFileResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.FileExt) {
		body["fileExt"] = request.FileExt
	}

	if !dara.IsNil(request.FileName) {
		body["fileName"] = request.FileName
	}

	if !dara.IsNil(request.FilePath) {
		body["filePath"] = request.FilePath
	}

	if !dara.IsNil(request.FilePublicUrl) {
		body["filePublicUrl"] = request.FilePublicUrl
	}

	if !dara.IsNil(request.FileRecordId) {
		body["fileRecordId"] = request.FileRecordId
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	if !dara.IsNil(request.SourceTags) {
		body["sourceTags"] = request.SourceTags
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreatePersonalFile"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createPersonalFile"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreatePersonalFileResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Collects a single public web page into the personal knowledge base of the current user.
//
// Description:
//
// ## Request description\\n\\nThe type is fixed to PUBLIC_URL + PERSONAL, and the user is determined by the trusted OpenAPI identity. A creation request only indicates that the request is accepted. You can call the getSource operation to query the background collection status. If directoryId is omitted, the default personal root directory of the current user is used.
//
// @param request - CreatePersonalPublicUrlRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreatePersonalPublicUrlResponse
func (client *Client) CreatePersonalPublicUrlWithContext(ctx context.Context, request *CreatePersonalPublicUrlRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreatePersonalPublicUrlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.Notes) {
		body["notes"] = request.Notes
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	if !dara.IsNil(request.OriginalUrl) {
		body["originalUrl"] = request.OriginalUrl
	}

	if !dara.IsNil(request.SourceTags) {
		body["sourceTags"] = request.SourceTags
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreatePersonalPublicUrl"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createPersonalPublicUrl"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreatePersonalPublicUrlResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Uploads plain text content to the personal resource library of the current digital employee.
//
// Description:
//
// ## Request description
//
// - This API adds plain text content to the personal resources of a specified digital employee.
//
// - `source_type` is fixed to `TEXT`, and `scope` is fixed to `PERSONAL`.
//
// - If `directoryId` is not provided, the content is bound to the root directory of the current digital employee by default. If provided, it must be an existing personal directory of the caller under the digital employee.
//
// - `tenant_id` and `user_id` can only be obtained from the authentication identity information. Passing these parameters in the request body will be ignored.
//
// - Metering is started and a corresponding `billing_id` is generated during the call.
//
// - The text content is written to `unstructured_docs`, and an initial resource record is generated.
//
// - Any validation or execution failure throws a `RobjectException`, which is converted into a POP error code by the global middleware and returned to the caller.
//
// @param request - CreatePersonalTextRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreatePersonalTextResponse
func (client *Client) CreatePersonalTextWithContext(ctx context.Context, request *CreatePersonalTextRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreatePersonalTextResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	if !dara.IsNil(request.SourceTags) {
		body["sourceTags"] = request.SourceTags
	}

	if !dara.IsNil(request.TextContent) {
		body["textContent"] = request.TextContent
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreatePersonalText"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createPersonalText"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreatePersonalTextResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Uploads an offline meeting audio file to the personal resources of the current digital employee.
//
// Description:
//
// ## Request description
//
// - This API operation uploads an audio file of an offline meeting to My Resources of a specified digital employee.
//
// - The source_type parameter is fixed to VOICE_MEETING, the scope parameter is fixed to PERSONAL, and the voice_meeting_type parameter is fixed to OFFLINE.
//
// - If directoryId is not provided in the request body, the resource is automatically bound to the default root directory. If directoryId is provided, it must be an existing personal directory of the current user under the current digital employee.
//
// - Calling this API operation starts a background process to transcribe the audio file and returns the information about the newly created resource.
//
// - For security purposes, tenant_id and user_id are obtained only from the authenticated identity. Even if these fields are included in the request body, they are ignored.
//
// - Any validation or execution failure throws an RobjectException, which is converted into a POP error code by the global middleware.
//
// @param request - CreatePersonalVoiceMeetingRequest
//
// @param headers - CreatePersonalVoiceMeetingHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreatePersonalVoiceMeetingResponse
func (client *Client) CreatePersonalVoiceMeetingWithContext(ctx context.Context, request *CreatePersonalVoiceMeetingRequest, headers *CreatePersonalVoiceMeetingHeaders, runtime *dara.RuntimeOptions) (_result *CreatePersonalVoiceMeetingResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.FileUrl) {
		body["fileUrl"] = request.FileUrl
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	if !dara.IsNil(request.SourceTags) {
		body["sourceTags"] = request.SourceTags
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.RequestId) {
		realHeaders["requestId"] = dara.String(dara.ToString(dara.StringValue(headers.RequestId)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreatePersonalVoiceMeeting"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createPersonalVoiceMeeting"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreatePersonalVoiceMeetingResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a scheduled task.
//
// Description:
//
// ## Request description
//
// - This API operation is used to upload files to the enterprise knowledge base.
//
// - You must have the DEVELOPMENT_KB_MANAGE feature permission to call this API operation.
//
// - When uploading a file, you must provide the OSS persistence address of the file (filePath).
//
// - Optional parameters include the public access URL of the file and the original file name to enhance the completeness of the file information.
//
// - If directoryId is specified, the file is placed in the corresponding enterprise knowledge base directory. Otherwise, the file is bound to the default root directory of the current digital employee by default.
//
// - You can add tags to resources by using sourceTags for subsequent management and retrieval.
//
// - This operation triggers a billing statement (UNSTRUCTURED_PARSE). Make sure that your account balance is sufficient.
//
// @param tmpReq - CreateScheduledTaskRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateScheduledTaskResponse
func (client *Client) CreateScheduledTaskWithContext(ctx context.Context, tmpReq *CreateScheduledTaskRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateScheduledTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateScheduledTaskShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Description) {
		request.DescriptionShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Description, dara.String("description"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.DigitalEmployeeName) {
		request.DigitalEmployeeNameShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.DigitalEmployeeName, dara.String("digitalEmployeeName"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Segments) {
		request.SegmentsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Segments, dara.String("segments"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.TaskDetail) {
		request.TaskDetailShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TaskDetail, dara.String("taskDetail"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.TriggerConfig) {
		request.TriggerConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TriggerConfig, dara.String("triggerConfig"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.VisibleMemberUserIds) {
		request.VisibleMemberUserIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.VisibleMemberUserIds, dara.String("visibleMemberUserIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AutoPreference) {
		body["autoPreference"] = request.AutoPreference
	}

	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.DescriptionShrink) {
		body["description"] = request.DescriptionShrink
	}

	if !dara.IsNil(request.DigitalEmployeeNameShrink) {
		body["digitalEmployeeName"] = request.DigitalEmployeeNameShrink
	}

	if !dara.IsNil(request.IsOpen) {
		body["isOpen"] = request.IsOpen
	}

	if !dara.IsNil(request.Model) {
		body["model"] = request.Model
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.OutputMode) {
		body["outputMode"] = request.OutputMode
	}

	if !dara.IsNil(request.SegmentsShrink) {
		body["segments"] = request.SegmentsShrink
	}

	if !dara.IsNil(request.TaskDetailShrink) {
		body["taskDetail"] = request.TaskDetailShrink
	}

	if !dara.IsNil(request.TriggerConfigShrink) {
		body["triggerConfig"] = request.TriggerConfigShrink
	}

	if !dara.IsNil(request.Visibility) {
		body["visibility"] = request.Visibility
	}

	if !dara.IsNil(request.VisibleMemberUserIdsShrink) {
		body["visibleMemberUserIds"] = request.VisibleMemberUserIdsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateScheduledTask"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createScheduledTask"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateScheduledTaskResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits a follow-up question for session scan results. Follow-up questions are supported only for general analysis, thumbs-up and thumbs-down analysis, and credit consumption. After the request is accepted, use the execution ID and turn ID to query the response.
//
// Description:
//
// Follow-up questions are supported only for general analysis, thumbs-up and thumbs-down analysis, and credit consumption. After the request is accepted, use the execution ID and turn ID to query the response.
//
// @param tmpReq - CreateSessionScanMessageRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateSessionScanMessageResponse
func (client *Client) CreateSessionScanMessageWithContext(ctx context.Context, tmpReq *CreateSessionScanMessageRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateSessionScanMessageResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateSessionScanMessageShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ReferenceFileIds) {
		request.ReferenceFileIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ReferenceFileIds, dara.String("referenceFileIds"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Segments) {
		request.SegmentsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Segments, dara.String("segments"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.SkillCodes) {
		request.SkillCodesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.SkillCodes, dara.String("skillCodes"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ConfirmationTurnId) {
		body["confirmationTurnId"] = request.ConfirmationTurnId
	}

	if !dara.IsNil(request.Content) {
		body["content"] = request.Content
	}

	if !dara.IsNil(request.ReferenceFileIdsShrink) {
		body["referenceFileIds"] = request.ReferenceFileIdsShrink
	}

	if !dara.IsNil(request.RequestKey) {
		body["requestKey"] = request.RequestKey
	}

	if !dara.IsNil(request.SegmentsShrink) {
		body["segments"] = request.SegmentsShrink
	}

	if !dara.IsNil(request.SkillCodesShrink) {
		body["skillCodes"] = request.SkillCodesShrink
	}

	if !dara.IsNil(request.TargetSkillCode) {
		body["targetSkillCode"] = request.TargetSkillCode
	}

	if !dara.IsNil(request.TaskKey) {
		body["taskKey"] = request.TaskKey
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateSessionScanMessage"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createSessionScanMessage"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateSessionScanMessageResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Saves a manual or scheduled task. A manual task can be submitted for immediate first execution, while a scheduled task returns its enabled status and next run time.
//
// Description:
//
// Saves a manual or scheduled task. A manual task can be submitted for immediate first execution, while a scheduled task returns its enabled status and next run time.
//
// @param tmpReq - CreateSessionScanTaskRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateSessionScanTaskResponse
func (client *Client) CreateSessionScanTaskWithContext(ctx context.Context, tmpReq *CreateSessionScanTaskRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateSessionScanTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateSessionScanTaskShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Agents) {
		request.AgentsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Agents, dara.String("agents"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Analysis) {
		request.AnalysisShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Analysis, dara.String("analysis"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.FixedWindow) {
		request.FixedWindowShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.FixedWindow, dara.String("fixedWindow"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Schedule) {
		request.ScheduleShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Schedule, dara.String("schedule"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Scope) {
		request.ScopeShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Scope, dara.String("scope"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AgentsShrink) {
		body["agents"] = request.AgentsShrink
	}

	if !dara.IsNil(request.AllPositions) {
		body["allPositions"] = request.AllPositions
	}

	if !dara.IsNil(request.AnalysisShrink) {
		body["analysis"] = request.AnalysisShrink
	}

	if !dara.IsNil(request.AnalysisType) {
		body["analysisType"] = request.AnalysisType
	}

	if !dara.IsNil(request.ExecutionMode) {
		body["executionMode"] = request.ExecutionMode
	}

	if !dara.IsNil(request.FixedWindowShrink) {
		body["fixedWindow"] = request.FixedWindowShrink
	}

	if !dara.IsNil(request.GraphName) {
		body["graphName"] = request.GraphName
	}

	if !dara.IsNil(request.IncludeCollaboration) {
		body["includeCollaboration"] = request.IncludeCollaboration
	}

	if !dara.IsNil(request.MaxRetryCount) {
		body["maxRetryCount"] = request.MaxRetryCount
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.RequestKey) {
		body["requestKey"] = request.RequestKey
	}

	if !dara.IsNil(request.ScheduleShrink) {
		body["schedule"] = request.ScheduleShrink
	}

	if !dara.IsNil(request.ScopeShrink) {
		body["scope"] = request.ScopeShrink
	}

	if !dara.IsNil(request.StartImmediately) {
		body["startImmediately"] = request.StartImmediately
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateSessionScanTask"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createSessionScanTask"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateSessionScanTaskResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an enterprise knowledge base root directory or subdirectory in the current tenant, and configures digital employee associations and AI version summaries for standard enterprise root directories.
//
// Description:
//
// Creating an enterprise knowledge base root directory requires the knowledge base management feature permission. Creating a subdirectory requires the management permission of the associated knowledge base. The newly added digital employee association and version summary fields are supported only for standard enterprise knowledge base root directories and cannot be submitted together with a non-null parentId. The directory creation and these configurations are atomically saved in the same operation. After the directory is created, you can use the returned directoryId to call GetKnowledgeBaseConfiguration or the intelligent index configuration API. This API does not have an idempotency key. If a timeout occurs, verify the creation result first to avoid duplicate creations.
//
// @param tmpReq - CreateTenantDirectoryRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateTenantDirectoryResponse
func (client *Client) CreateTenantDirectoryWithContext(ctx context.Context, tmpReq *CreateTenantDirectoryRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateTenantDirectoryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateTenantDirectoryShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.OperatingObjectNames) {
		request.OperatingObjectNamesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.OperatingObjectNames, dara.String("operatingObjectNames"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ChangeRecordEnabled) {
		body["changeRecordEnabled"] = request.ChangeRecordEnabled
	}

	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.OoVisibilityMode) {
		body["ooVisibilityMode"] = request.OoVisibilityMode
	}

	if !dara.IsNil(request.OperatingObjectNamesShrink) {
		body["operatingObjectNames"] = request.OperatingObjectNamesShrink
	}

	if !dara.IsNil(request.ParentId) {
		body["parentId"] = request.ParentId
	}

	if !dara.IsNil(request.Path) {
		body["path"] = request.Path
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateTenantDirectory"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createTenantDirectory"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateTenantDirectoryResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a to-do item.
//
// Description:
//
// Creates a to-do item. The sourceType parameter only accepts OPEN_API. The existence of assignees is not verified. The caller must ensure the correct mapping.
//
// @param tmpReq - CreateTodoRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateTodoResponse
func (client *Client) CreateTodoWithContext(ctx context.Context, tmpReq *CreateTodoRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateTodoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateTodoShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.AssigneeUserIds) {
		request.AssigneeUserIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.AssigneeUserIds, dara.String("assigneeUserIds"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Questions) {
		request.QuestionsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Questions, dara.String("questions"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.SourceContext) {
		request.SourceContextShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.SourceContext, dara.String("sourceContext"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AssigneeUserIdsShrink) {
		body["assigneeUserIds"] = request.AssigneeUserIdsShrink
	}

	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.Priority) {
		body["priority"] = request.Priority
	}

	if !dara.IsNil(request.QuestionsShrink) {
		body["questions"] = request.QuestionsShrink
	}

	if !dara.IsNil(request.SourceContextShrink) {
		body["sourceContext"] = request.SourceContextShrink
	}

	if !dara.IsNil(request.SourceType) {
		body["sourceType"] = request.SourceType
	}

	if !dara.IsNil(request.Title) {
		body["title"] = request.Title
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateTodo"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createTodo"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateTodoResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a user and adds the user to a tenant.
//
// Description:
//
// Creates a user.
//
//	Business orchestration:
//
//	1. Parses roleCodes into role_ids (validates system role enumerations).
//
//	2. Checks whether the user already exists (used to return the isNewUser flag).
//
//	3. Calls UserManagementService.add_tenant_member to create the user or add the user to the tenant (the password must be passed as an RSA ciphertext by the caller).
//
//	4. Returns the creation result (including the isNewUser flag).
//
//	Error codes:
//
//	- ERR.User.DeactivatedInTenant: The user is deactivated in the tenant. Use updateUser to resume the user.
//
//	- ERR.User.AlreadyInTenant: The user is already an active member of the tenant.
//
//	- ERR.User.DisplayNameDuplicateInTenant: The display name is duplicated in the tenant.
//
// @param tmpReq - CreateUserRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateUserResponse
func (client *Client) CreateUserWithContext(ctx context.Context, tmpReq *CreateUserRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateUserShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.RoleCodes) {
		request.RoleCodesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.RoleCodes, dara.String("roleCodes"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DisplayName) {
		body["displayName"] = request.DisplayName
	}

	if !dara.IsNil(request.PasswordEncrypted) {
		body["passwordEncrypted"] = request.PasswordEncrypted
	}

	if !dara.IsNil(request.RoleCodesShrink) {
		body["roleCodes"] = request.RoleCodesShrink
	}

	if !dara.IsNil(request.SsoProvider) {
		body["ssoProvider"] = request.SsoProvider
	}

	if !dara.IsNil(request.WnAccountId) {
		body["wnAccountId"] = request.WnAccountId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateUser"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createUser"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateUserResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a new user group under the tenant to which the authenticated identity belongs.
//
// Description:
//
// ## Operation description
//
// You can use this operation to create a new user group in a specified tenant. The user group name must be unique under the same parent node. If the `parentId` parameter is not provided, the user group is created under the root node by default. Additionally, you can optionally add a description for the new user group.
//
// ### Precautions
//
// - As a common parameter, `tenantId` can be explicitly passed by using the `--tenant-id` option in winnexo-cli.
//
// - After the user group is created, the returned details of the new user group include but are not limited to the user group ID, name, and level.
//
// @param request - CreateUserGroupRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateUserGroupResponse
func (client *Client) CreateUserGroupWithContext(ctx context.Context, request *CreateUserGroupRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateUserGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.ParentId) {
		body["parentId"] = request.ParentId
	}

	if !dara.IsNil(request.UserGroupName) {
		body["userGroupName"] = request.UserGroupName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateUserGroup"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createUserGroup"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateUserGroupResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a WINNEXO user in the current tenant and assigns roles and user groups to the user.
//
// Description:
//
// ## Request description
//
// - This operation creates a WINNEXO user in the specified tenant and allows you to set system roles and user groups for the user at the same time.
//
// - The `accountId` parameter serves as the logon account for the user and must be unique.
//
// - The `displayName` parameter specifies the display name of the user, which must be unique within the tenant and cannot exceed 100 characters in length.
//
// - The optional `roleCodes` parameter allows you to specify a list of roles for the user. By default, the `APPLICATION_USER` role is assigned.
//
// - The `userGroupIds` parameter allows you to add up to 100 user group IDs to the new user. Make sure that these user groups belong to the same tenant.
//
// - The password must be encrypted by using the RSA-OAEP-SHA256 algorithm and submitted in Base64 format.
//
// - This API operation can be called over HTTPS and requires the request body to be in JSON format.
//
// - For security authentication, AccessKey (AK), bearer token, and application authentication methods are supported.
//
// @param tmpReq - CreateUserWithGroupsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateUserWithGroupsResponse
func (client *Client) CreateUserWithGroupsWithContext(ctx context.Context, tmpReq *CreateUserWithGroupsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateUserWithGroupsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateUserWithGroupsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.RoleCodes) {
		request.RoleCodesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.RoleCodes, dara.String("roleCodes"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.UserGroupIds) {
		request.UserGroupIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.UserGroupIds, dara.String("userGroupIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DisplayName) {
		body["displayName"] = request.DisplayName
	}

	if !dara.IsNil(request.PasswordEncrypted) {
		body["passwordEncrypted"] = request.PasswordEncrypted
	}

	if !dara.IsNil(request.RoleCodesShrink) {
		body["roleCodes"] = request.RoleCodesShrink
	}

	if !dara.IsNil(request.UserGroupIdsShrink) {
		body["userGroupIds"] = request.UserGroupIdsShrink
	}

	if !dara.IsNil(request.WnAccountId) {
		body["wnAccountId"] = request.WnAccountId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateUserWithGroups"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createUserWithGroups"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateUserWithGroupsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a Workflow work item and copies the template execution snapshot. Only the WORKFLOW type is accepted.
//
// Description:
//
// Creates a Workflow work item and copies the template execution snapshot. Only the WORKFLOW type is accepted.
//
// @param tmpReq - CreateWorkItemRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateWorkItemResponse
func (client *Client) CreateWorkItemWithContext(ctx context.Context, tmpReq *CreateWorkItemRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateWorkItemResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateWorkItemShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Attachments) {
		request.AttachmentsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Attachments, dara.String("attachments"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.CollaboratorUserIds) {
		request.CollaboratorUserIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CollaboratorUserIds, dara.String("collaboratorUserIds"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.WorkflowTemplateIds) {
		request.WorkflowTemplateIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.WorkflowTemplateIds, dara.String("workflowTemplateIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AcceptanceCriteria) {
		body["acceptanceCriteria"] = request.AcceptanceCriteria
	}

	if !dara.IsNil(request.AttachmentsShrink) {
		body["attachments"] = request.AttachmentsShrink
	}

	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.CollaboratorUserIdsShrink) {
		body["collaboratorUserIds"] = request.CollaboratorUserIdsShrink
	}

	if !dara.IsNil(request.ConversationId) {
		body["conversationId"] = request.ConversationId
	}

	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.ItemType) {
		body["itemType"] = request.ItemType
	}

	if !dara.IsNil(request.OwnerUserId) {
		body["ownerUserId"] = request.OwnerUserId
	}

	if !dara.IsNil(request.Priority) {
		body["priority"] = request.Priority
	}

	if !dara.IsNil(request.Title) {
		body["title"] = request.Title
	}

	if !dara.IsNil(request.WorkflowTemplateIdsShrink) {
		body["workflowTemplateIds"] = request.WorkflowTemplateIdsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateWorkItem"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createWorkItem"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateWorkItemResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a work item idempotently by business ID in a specified collaboration workspace, starts an actual run based on a workflow template, and returns the logical instance and the current execution view.
//
// Description:
//
// Combines creation and scheduling without bypassing work item permissions or run admission controls.
//
// @param tmpReq - CreateWorkflowInstanceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateWorkflowInstanceResponse
func (client *Client) CreateWorkflowInstanceWithContext(ctx context.Context, tmpReq *CreateWorkflowInstanceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateWorkflowInstanceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateWorkflowInstanceShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Variables) {
		request.VariablesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Variables, dara.String("variables"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AcceptanceCriteria) {
		body["acceptanceCriteria"] = request.AcceptanceCriteria
	}

	if !dara.IsNil(request.BusinessId) {
		body["businessId"] = request.BusinessId
	}

	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.Initiator) {
		body["initiator"] = request.Initiator
	}

	if !dara.IsNil(request.Priority) {
		body["priority"] = request.Priority
	}

	if !dara.IsNil(request.TemplateId) {
		body["templateId"] = request.TemplateId
	}

	if !dara.IsNil(request.Title) {
		body["title"] = request.Title
	}

	if !dara.IsNil(request.VariablesShrink) {
		body["variables"] = request.VariablesShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateWorkflowInstance"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createWorkflowInstance"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateWorkflowInstanceResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a new workflow template. Templates with the same name are not overwritten.
//
// Description:
//
// Creates a new workflow template. Templates with the same name are not overwritten.
//
// @param tmpReq - CreateWorkflowTemplateRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateWorkflowTemplateResponse
func (client *Client) CreateWorkflowTemplateWithContext(ctx context.Context, tmpReq *CreateWorkflowTemplateRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateWorkflowTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateWorkflowTemplateShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Definition) {
		request.DefinitionShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Definition, dara.String("definition"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Action) {
		body["action"] = request.Action
	}

	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.DefinitionShrink) {
		body["definition"] = request.DefinitionShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateWorkflowTemplate"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createWorkflowTemplate"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateWorkflowTemplateResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a draft of a workflow template.
//
// Description:
//
// Generates an editable draft version of a workflow template for storage management administrators. If the selected version is a draft, it is returned as-is, which is idempotent and does not create a new version. If the selected version is committed, a replication of its content is used for content generation to produce a draft with the version number incremented by one. The effective version remains unchanged. You can subsequently pass the returned version to UpdateWorkflowTemplate to save or commit it.
//
// @param request - CreateWorkflowTemplateDraftVersionRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateWorkflowTemplateDraftVersionResponse
func (client *Client) CreateWorkflowTemplateDraftVersionWithContext(ctx context.Context, request *CreateWorkflowTemplateDraftVersionRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateWorkflowTemplateDraftVersionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.TemplateId) {
		body["templateId"] = request.TemplateId
	}

	if !dara.IsNil(request.Version) {
		body["version"] = request.Version
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateWorkflowTemplateDraftVersion"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/createWorkflowTemplateDraftVersion"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateWorkflowTemplateDraftVersionResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Physically deletes a digital employee and their exclusive associations by digital employee ID. Returns a resource not found error if the deleted ID is requested again.
//
// Description:
//
// Deletes a digital employee and their exclusive associations by ID. This operation physically deletes the record. If a deleted ID is requested again, a resource not found error is returned. The caller must be a valid member of the current tenant. Otherwise, ERR.Robject.Auth.PermissionDenied is returned.
//
// @param request - DeleteAgentRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteAgentResponse
func (client *Client) DeleteAgentWithContext(ctx context.Context, request *DeleteAgentRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DeleteAgentResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AgentId) {
		body["agentId"] = request.AgentId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteAgent"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/deleteAgent"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteAgentResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes the CodeAgent sandbox resources associated with the specified session. If the env parameter is not provided, the default CodeAgent environment is used. This operation does not delete session records or chat messages on the WINNEXO platform.
//
// Description:
//
// Deletes the CodeAgent sandbox resources associated with the specified session. This operation only cleans up resources on the CodeAgent side and does not delete session records or chat messages on the WINNEXO platform.
//
// @param request - DeleteAgentSessionRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteAgentSessionResponse
func (client *Client) DeleteAgentSessionWithContext(ctx context.Context, request *DeleteAgentSessionRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DeleteAgentSessionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AppId) {
		body["appId"] = request.AppId
	}

	if !dara.IsNil(request.Env) {
		body["env"] = request.Env
	}

	if !dara.IsNil(request.SessionId) {
		body["sessionId"] = request.SessionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteAgentSession"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/deleteAgentSession"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteAgentSessionResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes multiple resource permissions within an application.
//
// Description:
//
// Invokes the original atomic deletion capability after passing MANAGE verification on a per-application basis.
//
// @param tmpReq - DeleteAppResourcePermissionsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteAppResourcePermissionsResponse
func (client *Client) DeleteAppResourcePermissionsWithContext(ctx context.Context, tmpReq *DeleteAppResourcePermissionsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DeleteAppResourcePermissionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DeleteAppResourcePermissionsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Items) {
		request.ItemsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Items, dara.String("items"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ItemsShrink) {
		body["items"] = request.ItemsShrink
	}

	if !dara.IsNil(request.ResourceTenantId) {
		body["resourceTenantId"] = request.ResourceTenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteAppResourcePermissions"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/deleteAppResourcePermissions"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteAppResourcePermissionsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a session.
//
// Description:
//
// ## Request description
//
// - This API is used to upload a file to the "My Resources" section of a specified digital employee.
//
// - `source_type` is fixed to `FILE`, `scope` is fixed to `PERSONAL`, and `platform` is fixed to `LOCAL`.
//
// - An OSS persistence address (`filePath`) must be provided for the file. Other information, such as the public access URL and original file name, is optional.
//
// - If the target folder ID (`directoryId`) is not specified, the file is automatically attached to the default root folder of the current digital employee. If it is specified, ensure that the folder belongs to the personal folder of the invoker.
//
// - Security authentication is supported. You can authenticate through multiple methods, such as AK, BearerToken, and APP.
//
// - The operation type is write (`write`), and operation logs are recorded for subsequent auditing.
//
// @param request - DeleteChatSessionRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteChatSessionResponse
func (client *Client) DeleteChatSessionWithContext(ctx context.Context, request *DeleteChatSessionRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DeleteChatSessionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.SessionId) {
		query["sessionId"] = request.SessionId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteChatSession"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/deleteChatSession"),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteChatSessionResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a specified source.
//
// Description:
//
// ## Request description
//
// - `tenantId` is obtained only from the authenticated identity. Any value passed by the caller is ignored.
//
// - `sourceId` is passed in the request body. The registered path is the flat `/openapi/deleteSource` and does not contain the `{sourceId}` path template. Do not append the resource ID as a path segment. The gateway routes requests based on exact matches of flat URIs and returns `InvalidAction.NotFound` if the path is modified.
//
// - Deletion is an irreversible operation. The parsing results and bindings associated with the resource also become invalid.
//
// @param request - DeleteSourceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteSourceResponse
func (client *Client) DeleteSourceWithContext(ctx context.Context, request *DeleteSourceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DeleteSourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.SourceId) {
		body["sourceId"] = request.SourceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteSource"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/deleteSource"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteSourceResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes the enterprise knowledge base and its subdirectories.
//
// Description:
//
// ## Request description
//
// - This operation allows you to delete a specific enterprise knowledge base directory.
//
// - You can set the `deleteMode` parameter to select different deletion strategies, including rejecting deletion (reject), recursive deletion (recursive), or moving the directory to the root directory (move_to_root).
//
// - If `deleteMode` is not provided, the default behavior is to reject deletion.
//
// - The enterprise directory boundary is verified before the deletion operation.
//
// @param request - DeleteTenantDirectoryRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteTenantDirectoryResponse
func (client *Client) DeleteTenantDirectoryWithContext(ctx context.Context, request *DeleteTenantDirectoryRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DeleteTenantDirectoryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DeleteMode) {
		body["deleteMode"] = request.DeleteMode
	}

	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteTenantDirectory"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/deleteTenantDirectory"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteTenantDirectoryResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a non-processing work item as a valid member and cascades the cleanup of to-do items, node topics, and runtimes.
//
// Description:
//
// Deletes a non-processing work item as a valid member and cascades the cleanup of to-do items, node topics, and runtimes.
//
// @param request - DeleteWorkItemRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteWorkItemResponse
func (client *Client) DeleteWorkItemWithContext(ctx context.Context, request *DeleteWorkItemRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DeleteWorkItemResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.WorkItemId) {
		body["workItemId"] = request.WorkItemId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteWorkItem"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/deleteWorkItem"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteWorkItemResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Physically deletes a workflow template and its steps for active members without performing work item dependency validation.
//
// Description:
//
// Physically deletes a workflow template and its steps for active members without performing work item dependency validation.
//
// @param request - DeleteWorkflowTemplateRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteWorkflowTemplateResponse
func (client *Client) DeleteWorkflowTemplateWithContext(ctx context.Context, request *DeleteWorkflowTemplateRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DeleteWorkflowTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.TemplateId) {
		body["templateId"] = request.TemplateId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteWorkflowTemplate"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/deleteWorkflowTemplate"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteWorkflowTemplateResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a specified version of a workflow template.
//
// Description:
//
// A workspace administrator deletes a specified version of a workflow template. Only inactive versions can be deleted. The system denies requests to delete the active version or the last version of the template with a 409 error. After deletion, a list of the remaining versions is returned.
//
// @param request - DeleteWorkflowTemplateVersionRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteWorkflowTemplateVersionResponse
func (client *Client) DeleteWorkflowTemplateVersionWithContext(ctx context.Context, request *DeleteWorkflowTemplateVersionRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DeleteWorkflowTemplateVersionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.TemplateId) {
		body["templateId"] = request.TemplateId
	}

	if !dara.IsNil(request.Version) {
		body["version"] = request.Version
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteWorkflowTemplateVersion"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/deleteWorkflowTemplateVersion"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteWorkflowTemplateVersionResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables session sharing.
//
// Description:
//
// Idempotently disables session sharing for sessions owned by the current caller. Previous sharing links are immediately invalidated.
//
// @param request - DisableConversationShareRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableConversationShareResponse
func (client *Client) DisableConversationShareWithContext(ctx context.Context, request *DisableConversationShareRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DisableConversationShareResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.SessionId) {
		body["sessionId"] = request.SessionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableConversationShare"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/disableConversationShare"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableConversationShareResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables sharing for an output item.
//
// Description:
//
// Idempotently disables sharing for an output item owned by the current caller. Existing share links become invalid immediately. You can locate the output item by outputItemId, or precisely by sessionId and outputItemName.
//
// @param request - DisableOutputItemShareRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableOutputItemShareResponse
func (client *Client) DisableOutputItemShareWithContext(ctx context.Context, request *DisableOutputItemShareRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DisableOutputItemShareResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.OutputItemId) {
		body["outputItemId"] = request.OutputItemId
	}

	if !dara.IsNil(request.OutputItemName) {
		body["outputItemName"] = request.OutputItemName
	}

	if !dara.IsNil(request.SessionId) {
		body["sessionId"] = request.SessionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableOutputItemShare"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/disableOutputItemShare"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableOutputItemShareResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables an API token.
//
// Description:
//
// Disables the INSTANCE token of a user.
//
//	Business logic:
//
//	1. Retrieves user_id from identity (caller_type=user is enforced).
//
//	2. Constructs an AuthContext and delegates permission verification to UserTokenAuthorizedService.
//
//	3. Calls disable_token (ACTIVE → INACTIVE).
//
//	4. Returns disabled=True.
//
//	Idempotence: If no ACTIVE token exists, deactivate_all affects 0 rows and does not return an error.
//
// @param request - DisableTokenRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableTokenResponse
func (client *Client) DisableTokenWithContext(ctx context.Context, request *DisableTokenRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DisableTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.WnUserId) {
		body["wnUserId"] = request.WnUserId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableToken"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/disableToken"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableTokenResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables session sharing and retrieves the share link.
//
// Description:
//
// Enables sharing for a session owned by the current calling user and returns the share link. The first time sharing is enabled, a snapshot of the currently shareable messages is taken. Subsequent enabling retains the original link.
//
// @param tmpReq - EnableConversationShareRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableConversationShareResponse
func (client *Client) EnableConversationShareWithContext(ctx context.Context, tmpReq *EnableConversationShareRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *EnableConversationShareResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &EnableConversationShareShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ShareUserGroupIds) {
		request.ShareUserGroupIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ShareUserGroupIds, dara.String("shareUserGroupIds"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.ShareUserIds) {
		request.ShareUserIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ShareUserIds, dara.String("shareUserIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.SessionId) {
		body["sessionId"] = request.SessionId
	}

	if !dara.IsNil(request.ShareAccessType) {
		body["shareAccessType"] = request.ShareAccessType
	}

	if !dara.IsNil(request.ShareUserGroupIdsShrink) {
		body["shareUserGroupIds"] = request.ShareUserGroupIdsShrink
	}

	if !dara.IsNil(request.ShareUserIdsShrink) {
		body["shareUserIds"] = request.ShareUserIdsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableConversationShare"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/enableConversationShare"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableConversationShareResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables sharing for output item details and retrieves the share link.
//
// Description:
//
// Enables sharing for output item details owned by the current calling user and returns a share link. You can locate the output item by outputItemId, or precisely locate it by using sessionId and outputItemName. If both methods are provided, outputItemId takes precedence.
//
// @param tmpReq - EnableOutputItemShareRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableOutputItemShareResponse
func (client *Client) EnableOutputItemShareWithContext(ctx context.Context, tmpReq *EnableOutputItemShareRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *EnableOutputItemShareResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &EnableOutputItemShareShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ShareUserGroupIds) {
		request.ShareUserGroupIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ShareUserGroupIds, dara.String("shareUserGroupIds"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.ShareUserIds) {
		request.ShareUserIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ShareUserIds, dara.String("shareUserIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.OutputItemId) {
		body["outputItemId"] = request.OutputItemId
	}

	if !dara.IsNil(request.OutputItemName) {
		body["outputItemName"] = request.OutputItemName
	}

	if !dara.IsNil(request.SessionId) {
		body["sessionId"] = request.SessionId
	}

	if !dara.IsNil(request.ShareAccessType) {
		body["shareAccessType"] = request.ShareAccessType
	}

	if !dara.IsNil(request.ShareUserGroupIdsShrink) {
		body["shareUserGroupIds"] = request.ShareUserGroupIdsShrink
	}

	if !dara.IsNil(request.ShareUserIdsShrink) {
		body["shareUserIds"] = request.ShareUserIdsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableOutputItemShare"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/enableOutputItemShare"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableOutputItemShareResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables an API token.
//
// Description:
//
// Enables the INSTANCE token for a user (idempotent).
//
//	Business logic:
//
//	1. Retrieves user_id from identity (caller_type=user is required).
//
//	2. Constructs an AuthContext and delegates permission verification to UserTokenAuthorizedService.
//
//	3. Calls enable_token:
//
//	   - If an ACTIVE token exists, returns idempotently (only the masked value is returned, and the plaintext is not issued again).
//
//	   - If an INACTIVE token exists, reactivates it (returns the plaintext).
//
//	   - If no token exists, creates one (returns the plaintext).
//
//	Security constraint: The token plaintext is returned only once when the token is first enabled. Subsequent idempotent calls do not return the plaintext.
//
// @param request - EnableTokenRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableTokenResponse
func (client *Client) EnableTokenWithContext(ctx context.Context, request *EnableTokenRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *EnableTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.WnUserId) {
		body["wnUserId"] = request.WnUserId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableToken"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/enableToken"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableTokenResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Executes a scheduled task immediately.
//
// @param request - ExecuteScheduledTaskRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ExecuteScheduledTaskResponse
func (client *Client) ExecuteScheduledTaskWithContext(ctx context.Context, request *ExecuteScheduledTaskRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ExecuteScheduledTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.TaskId) {
		body["taskId"] = request.TaskId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ExecuteScheduledTask"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/executeScheduledTask"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ExecuteScheduledTaskResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Exports a simplified template definition that can be re-imported by valid members.
//
// Description:
//
// Exports a simplified template definition that can be re-imported by valid members.
//
// @param request - ExportWorkflowTemplateRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ExportWorkflowTemplateResponse
func (client *Client) ExportWorkflowTemplateWithContext(ctx context.Context, request *ExportWorkflowTemplateRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ExportWorkflowTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.TemplateId) {
		body["templateId"] = request.TemplateId
	}

	if !dara.IsNil(request.Version) {
		body["version"] = request.Version
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ExportWorkflowTemplate"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/exportWorkflowTemplate"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ExportWorkflowTemplateResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Generates a non-persistent template draft by calling a large language model (LLM) as a valid member and consumes the LLM quota of the tenant.
//
// Description:
//
// Generates a non-persistent template draft by calling a large language model (LLM) as a valid member and consumes the LLM quota of the tenant.
//
// @param tmpReq - GenerateWorkflowTemplateDraftRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GenerateWorkflowTemplateDraftResponse
func (client *Client) GenerateWorkflowTemplateDraftWithContext(ctx context.Context, tmpReq *GenerateWorkflowTemplateDraftRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GenerateWorkflowTemplateDraftResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GenerateWorkflowTemplateDraftShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.PreviousDraft) {
		request.PreviousDraftShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.PreviousDraft, dara.String("previousDraft"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.PreviousDraftShrink) {
		body["previousDraft"] = request.PreviousDraftShrink
	}

	if !dara.IsNil(request.Requirement) {
		body["requirement"] = request.Requirement
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GenerateWorkflowTemplateDraft"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/generateWorkflowTemplateDraft"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GenerateWorkflowTemplateDraftResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the configuration of a digital worker by ID or technical name. The caller must have both view and management permissions for the worker. When querying by technical name, you can specify a graph to distinguish historical records with the same name.
//
// Description:
//
// Queries the configuration details of a digital worker by ID or technical name. When querying by technical name, you can specify a graph name to distinguish historical records with the same name.
//
// @param request - GetAgentRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAgentResponse
func (client *Client) GetAgentWithContext(ctx context.Context, request *GetAgentRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetAgentResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AgentId) {
		body["agentId"] = request.AgentId
	}

	if !dara.IsNil(request.GraphName) {
		body["graphName"] = request.GraphName
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAgent"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getAgent"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAgentResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the workflow agent operation logs.
//
// Description:
//
// Queries the operation logs of a workflow agent.
//
// @param request - GetAgentWorkLogRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAgentWorkLogResponse
func (client *Client) GetAgentWorkLogWithContext(ctx context.Context, request *GetAgentWorkLogRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetAgentWorkLogResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.NodeId) {
		body["nodeId"] = request.NodeId
	}

	if !dara.IsNil(request.Page) {
		body["page"] = request.Page
	}

	if !dara.IsNil(request.PageSize) {
		body["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.WorkItemId) {
		body["workItemId"] = request.WorkItemId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAgentWorkLog"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getAgentWorkLog"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAgentWorkLogResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves DingTalk meeting content for the Winnexo lightweight workspace.
//
// Description:
//
// ## Request description
//
// - For use only with the Winnexo lightweight workspace.
//
// - Retrieves the title, meeting summary, to-do items, and full transcription based on the DingTalk meeting minutes ID.
//
// - Does not download audio or video. The entire operation fails if any content fails to be read.
//
// @param request - GetAliDingMinutesContentRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAliDingMinutesContentResponse
func (client *Client) GetAliDingMinutesContentWithContext(ctx context.Context, request *GetAliDingMinutesContentRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetAliDingMinutesContentResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.MinutesId) {
		body["minutesId"] = request.MinutesId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAliDingMinutesContent"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getAliDingMinutesContent"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAliDingMinutesContentResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the session details.
//
// Description:
//
// ## Request description
//
// - This API uploads a file to the My Resources section of a specified digital employee.
//
// - The `source_type` parameter is fixed to `FILE`, the `scope` parameter is fixed to `PERSONAL`, and the `platform` parameter is fixed to `LOCAL`.
//
// - You must provide an OSS persistence URL (`filePath`) for the file. Other information, such as the public access URL and original file name, is optional.
//
// - If you do not specify a target folder ID (`directoryId`), the file is automatically attached to the default root folder of the current digital employee. If you specify a folder ID, make sure that the folder belongs to the personal folder of the invoker.
//
// - This API supports security authentication and uses multiple methods (such as AK, BearerToken, and APP) to authenticate requests.
//
// - The operation type is write (`write`), and operation logs are recorded for subsequent auditing.
//
// @param request - GetChatSessionRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetChatSessionResponse
func (client *Client) GetChatSessionWithContext(ctx context.Context, request *GetChatSessionRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetChatSessionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.Limit) {
		query["limit"] = request.Limit
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.SessionId) {
		query["sessionId"] = request.SessionId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetChatSession"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getChatSession"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetChatSessionResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the name, goal, digital worker list, versions, and visible business scope of a workspace accessible to the administrator. The scope is empty if it is not configured. If the scope readback is incomplete, you must reselect the complete configuration before saving.
//
// Description:
//
// Queries the basic information, digital worker list, and visible business scope of the workspace for version confirmation and rereading after conflicts.
//
// @param request - GetCollaborationGroupRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetCollaborationGroupResponse
func (client *Client) GetCollaborationGroupWithContext(ctx context.Context, request *GetCollaborationGroupRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetCollaborationGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetCollaborationGroup"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getCollaborationGroup"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetCollaborationGroupResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the configuration candidates for the business scope of a collaboration space.
//
// Description:
//
// Returns the graphs, core object types, direct associates, two-hop associates, analysis views, and property candidates required to configure the business scope. This operation is read-only and can only be queried by storage management administrators. The invoker must be a valid member of the current tenant. Otherwise, ERR.Robject.Auth.PermissionDenied is returned.
//
// @param tmpReq - GetCollaborationGroupBusinessScopeOptionsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetCollaborationGroupBusinessScopeOptionsResponse
func (client *Client) GetCollaborationGroupBusinessScopeOptionsWithContext(ctx context.Context, tmpReq *GetCollaborationGroupBusinessScopeOptionsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetCollaborationGroupBusinessScopeOptionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetCollaborationGroupBusinessScopeOptionsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.DirectRelations) {
		request.DirectRelationsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.DirectRelations, dara.String("directRelations"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.CoreObjectType) {
		body["coreObjectType"] = request.CoreObjectType
	}

	if !dara.IsNil(request.DirectRelationsShrink) {
		body["directRelations"] = request.DirectRelationsShrink
	}

	if !dara.IsNil(request.GraphName) {
		body["graphName"] = request.GraphName
	}

	if !dara.IsNil(request.IncludeAttributeOptions) {
		body["includeAttributeOptions"] = request.IncludeAttributeOptions
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetCollaborationGroupBusinessScopeOptions"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getCollaborationGroupBusinessScopeOptions"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetCollaborationGroupBusinessScopeOptionsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the body, preview URL, or short-term download URL of a file generated by a digital employee conversation.
//
// Description:
//
// Retrieves the body, preview URL, or short-term download URL of a file generated by a digital employee conversation. This operation supports USER_OUTPUT_ITEM file references in workflow nodes. The caller must pass permission verification for the tenant, space member, and file source. You do not need to register the file as a work item artifact. This operation does not accept artifactId.
//
// @param request - GetCollaborationGroupOutputItemPreviewRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetCollaborationGroupOutputItemPreviewResponse
func (client *Client) GetCollaborationGroupOutputItemPreviewWithContext(ctx context.Context, request *GetCollaborationGroupOutputItemPreviewRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetCollaborationGroupOutputItemPreviewResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.ItemId) {
		body["itemId"] = request.ItemId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetCollaborationGroupOutputItemPreview"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getCollaborationGroupOutputItemPreview"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetCollaborationGroupOutputItemPreviewResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the full schema by merging the active schema with the personal draft.
//
// Description:
//
// This OpenAPI operation retrieves the full Schema YAML by merging the active schema with the user\\"s personal draft (personal token only).
//
//	Workflow:
//
//	1. Identity verification in the draft domain (personal token only; deployment or system-level tokens are rejected) and semantic view permission check.
//
//	2. Returns the full active YAML if no personal draft exists (underlying short path); returns the merged full YAML if a draft exists for editor display and pre-publish preview.
//
//	Error codes:
//
//	- ERR.User.TokenUserOnly: Personal drafts support only user tokens.
//
//	- ERR.GraphSchema.*: The graph does not exist.
//
// @param request - GetGraphDraftAssembledRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetGraphDraftAssembledResponse
func (client *Client) GetGraphDraftAssembledWithContext(ctx context.Context, request *GetGraphDraftAssembledRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetGraphDraftAssembledResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.GraphName) {
		body["graphName"] = request.GraphName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetGraphDraftAssembled"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getGraphDraftAssembled"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetGraphDraftAssembledResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the active graph schema readable by the current user.
//
// Description:
//
// Reads the active schema_content and securely trims it based on the READ permissions for semantic resources of the token user.
//
// @param request - GetGraphSchemaRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetGraphSchemaResponse
func (client *Client) GetGraphSchemaWithContext(ctx context.Context, request *GetGraphSchemaRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetGraphSchemaResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.GraphName) {
		body["graphName"] = request.GraphName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetGraphSchema"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getGraphSchema"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetGraphSchemaResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the complete schema of a semantic graph from the management perspective.
//
// Description:
//
// Retrieves the complete active schema of a graph from the management perspective through OpenAPI. This operation does not perform resource-level permission trimming and requires semantic view permissions at the entry point.
//
//	The graphStatus and hasDraft fields reflect the personal draft and publish status from the perspective of the current caller.
//
//	Deployment or system-level tokens do not have personal identities, so hasDraft is always false.
//
//	Error codes:
//
//	- ERR.GraphSchema.GraphSchemaNotFound: The graph does not exist.
//
// @param request - GetGraphSchemaDetailRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetGraphSchemaDetailResponse
func (client *Client) GetGraphSchemaDetailWithContext(ctx context.Context, request *GetGraphSchemaDetailRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetGraphSchemaDetailResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.GraphName) {
		body["graphName"] = request.GraphName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetGraphSchemaDetail"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getGraphSchemaDetail"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetGraphSchemaDetailResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of materials in a collaboration space.
//
// Description:
//
// Queries visible materials in a specified space in read-only mode. Unauthorized and invalid references are rejected, and the space directory is not initialized.
//
// @param request - GetGroupSourceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetGroupSourceResponse
func (client *Client) GetGroupSourceWithContext(ctx context.Context, request *GetGroupSourceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetGroupSourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.GroupId) {
		body["groupId"] = request.GroupId
	}

	if !dara.IsNil(request.SourceId) {
		body["sourceId"] = request.SourceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetGroupSource"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getGroupSource"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetGroupSourceResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the expiration time of the latest standard package instance created for a tenant.
//
// Description:
//
// ## Request description
//
// - This API queries the expiration time of the latest standard package instance created for a specified tenant.
//
// - If no relevant standard package instance is found, the `found` field returns `False`.
//
// - You can specify the tenant ID to query by using the `tenantId` parameter. By default, the tenant ID of the caller is used.
//
// - The request method is POST, and the request must be sent over HTTPS.
//
// - Valid authentication information, such as an AccessKey pair, bearer token, or application credential, is required to complete the request.
//
// @param request - GetInstanceExpireTimeRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetInstanceExpireTimeResponse
func (client *Client) GetInstanceExpireTimeWithContext(ctx context.Context, request *GetInstanceExpireTimeRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetInstanceExpireTimeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetInstanceExpireTime"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getInstanceExpireTime"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetInstanceExpireTimeResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the digital employee association mode, explicit association list, and AI version summary switch for a standard enterprise knowledge base.
//
// Description:
//
// Requires the platform user identity of the current tenant and knowledge base management permissions for the target knowledge base. Read-only content permissions are insufficient to call this operation. Only the root folder of a standard enterprise self-managed knowledge base is supported. Personal spaces, group knowledge bases, any subdirectory, and special knowledge bases are not supported. This operation does not create configurations. If the Settings for ALL were not explicitly configured historically for the associate pattern, SPECIFIED is returned. The meaning of an empty list must be interpreted in conjunction with the pattern. The historical default value for the version summary is false. To modify these configurations, call UpdateTenantDirectory. To read LLM Wiki configurations, call GetKnowledgeBaseSmartIndexConfiguration.
//
// @param request - GetKnowledgeBaseConfigurationRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetKnowledgeBaseConfigurationResponse
func (client *Client) GetKnowledgeBaseConfigurationWithContext(ctx context.Context, request *GetKnowledgeBaseConfigurationRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetKnowledgeBaseConfigurationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetKnowledgeBaseConfiguration"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getKnowledgeBaseConfiguration"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetKnowledgeBaseConfigurationResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the LLM Wiki (OKF) switch, execution plan, configuration version, artifact references, and task status for a standard enterprise knowledge base.
//
// Description:
//
// Requires an active member identity in the current tenant. Target knowledge base management or users with visibility permissions to the knowledge base content can read it. Only the root folder of a standard enterprise knowledge base is supported. If not configured, it returns enabled=false, revision=0, and lifecycle=DISABLED, without creating a configuration, node, or bill. Read the revision before updating to use as the expectedRevision for UpdateKnowledgeBaseSmartIndexConfiguration. After updating, you can use this operation to query the asynchronous build and cleanup status.
//
// @param request - GetKnowledgeBaseSmartIndexConfigurationRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetKnowledgeBaseSmartIndexConfigurationResponse
func (client *Client) GetKnowledgeBaseSmartIndexConfigurationWithContext(ctx context.Context, request *GetKnowledgeBaseSmartIndexConfigurationRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetKnowledgeBaseSmartIndexConfigurationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetKnowledgeBaseSmartIndexConfiguration"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getKnowledgeBaseSmartIndexConfiguration"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetKnowledgeBaseSmartIndexConfigurationResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a specific knowledge entry in the enterprise knowledge base.
//
// Description:
//
// ## Request description
//
// - This API operation is used to retrieve the details of a specific knowledge entry in the enterprise knowledge base.
//
// - To call this operation, you must have the DEVELOPMENT_KB_VIEW feature permission.
//
// - The knowledge entry details include but are not limited to the knowledge type, name, and description.
//
// - You must provide the sourceId parameter in the request to identify the knowledge entry to query.
//
// - The tenantId parameter is optional. By default, the tenant ID of the caller is used.
//
// - Authentication is supported through AK, BearerToken, or APP.
//
// - Security constraint: tenant_id and user_id can only be derived from the authenticated identity.
//
// @param request - GetKnowledgeBaseSourceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetKnowledgeBaseSourceResponse
func (client *Client) GetKnowledgeBaseSourceWithContext(ctx context.Context, request *GetKnowledgeBaseSourceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetKnowledgeBaseSourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.SourceId) {
		body["sourceId"] = request.SourceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetKnowledgeBaseSource"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getKnowledgeBaseSource"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetKnowledgeBaseSourceResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the automatic memory collection switch.
//
// Description:
//
// Manages memory for personal or specified writing collaboration workspaces based on the authenticated user. The workspace mode inherits the permissions of active members.
//
// @param request - GetMemoryAutoExtractionSwitchRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetMemoryAutoExtractionSwitchResponse
func (client *Client) GetMemoryAutoExtractionSwitchWithContext(ctx context.Context, request *GetMemoryAutoExtractionSwitchRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetMemoryAutoExtractionSwitchResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.GroupId) {
		body["groupId"] = request.GroupId
	}

	if !dara.IsNil(request.OwnerType) {
		body["ownerType"] = request.OwnerType
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetMemoryAutoExtractionSwitch"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getMemoryAutoExtractionSwitch"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetMemoryAutoExtractionSwitchResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries memory details.
//
// Description:
//
// Manages personal memories or memories in a specified writing collaboration workspace based on the authenticated user. In workspace mode, the permissions of active members are applied.
//
// @param request - GetMemoryDetailRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetMemoryDetailResponse
func (client *Client) GetMemoryDetailWithContext(ctx context.Context, request *GetMemoryDetailRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetMemoryDetailResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.GroupId) {
		body["groupId"] = request.GroupId
	}

	if !dara.IsNil(request.OwnerType) {
		body["ownerType"] = request.OwnerType
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetMemoryDetail"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getMemoryDetail"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetMemoryDetailResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of an instance node.
//
// Description:
//
// Queries the complete details of an instance node.
//
// @param request - GetNodeDetailRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetNodeDetailResponse
func (client *Client) GetNodeDetailWithContext(ctx context.Context, request *GetNodeDetailRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetNodeDetailResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.InstanceId) {
		body["instanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NodeId) {
		body["nodeId"] = request.NodeId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetNodeDetail"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getNodeDetail"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetNodeDetailResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries personal scheduled task sessions.
//
// Description:
//
// ## Request description
//
// - This API operation is used to upload files to the enterprise knowledge base.
//
// - You must have the DEVELOPMENT_KB_MANAGE feature permission to call this API operation.
//
// - When uploading a file, you must provide the OSS persistence address of the file (filePath).
//
// - Optional parameters include the public access URL and original file name of the file to enhance the completeness of the file information.
//
// - If directoryId is specified, the file is placed in the corresponding enterprise knowledge base directory. Otherwise, the file is bound to the default root directory of the current digital employee by default.
//
// - You can use sourceTags to add tags to resources for subsequent management and retrieval.
//
// - This operation triggers a billing bill (UNSTRUCTURED_PARSE). Make sure that your account balance is sufficient.
//
// @param request - GetScheduledTaskConversationRecordsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetScheduledTaskConversationRecordsResponse
func (client *Client) GetScheduledTaskConversationRecordsWithContext(ctx context.Context, request *GetScheduledTaskConversationRecordsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetScheduledTaskConversationRecordsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.InitiatorUserId) {
		query["initiatorUserId"] = request.InitiatorUserId
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.Page) {
		query["page"] = request.Page
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Status) {
		query["status"] = request.Status
	}

	if !dara.IsNil(request.TaskId) {
		query["taskId"] = request.TaskId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetScheduledTaskConversationRecords"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getScheduledTaskConversationRecords"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetScheduledTaskConversationRecordsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the execution details of a scheduled task.
//
// Description:
//
// ## Request description
//
// - This API operation is used to upload files to the enterprise knowledge base.
//
// - You must have the DEVELOPMENT_KB_MANAGE feature permission to call this API operation.
//
// - When uploading a file, you must provide the OSS persistence address of the file (filePath).
//
// - Optional parameters include the public access URL of the file and the original file name to enhance the completeness of the file information.
//
// - If directoryId is specified, the file is placed in the corresponding enterprise knowledge base directory. Otherwise, the file is bound to the default root directory of the current digital employee by default.
//
// - You can add tags to resources by using sourceTags for subsequent management and retrieval.
//
// - This operation starts a billing bill (UNSTRUCTURED_PARSE). Make sure that your account balance is sufficient.
//
// @param request - GetScheduledTaskExecutionDetailRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetScheduledTaskExecutionDetailResponse
func (client *Client) GetScheduledTaskExecutionDetailWithContext(ctx context.Context, request *GetScheduledTaskExecutionDetailRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetScheduledTaskExecutionDetailResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.ExecutionId) {
		query["executionId"] = request.ExecutionId
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetScheduledTaskExecutionDetail"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getScheduledTaskExecutionDetail"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetScheduledTaskExecutionDetailResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the execution records of scheduled tasks.
//
// Description:
//
// ## Request description
//
// - This API operation uploads files to the enterprise knowledge base.
//
// - You must have the `DEVELOPMENT_KB_MANAGE` feature permission to call this API operation.
//
// - You must provide the OSS persistence address (`filePath`) of the file when uploading a file.
//
// - Optional parameters include the public access URL and original file name to improve the completeness of file information.
//
// - If you specify `directoryId`, the file is placed in the specified enterprise knowledge base directory. Otherwise, the file is bound to the default root directory of the current digital employee.
//
// - You can use `sourceTags` to add tags to resources for subsequent management and retrieval.
//
// - This operation generates a bill (UNSTRUCTURED_PARSE). Make sure that your account balance is sufficient.
//
// @param request - GetScheduledTaskExecutionRecordsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetScheduledTaskExecutionRecordsResponse
func (client *Client) GetScheduledTaskExecutionRecordsWithContext(ctx context.Context, request *GetScheduledTaskExecutionRecordsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetScheduledTaskExecutionRecordsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.CollaborationGroupId) {
		query["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.InitiatorUserId) {
		query["initiatorUserId"] = request.InitiatorUserId
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.Page) {
		query["page"] = request.Page
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Status) {
		query["status"] = request.Status
	}

	if !dara.IsNil(request.TaskId) {
		query["taskId"] = request.TaskId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetScheduledTaskExecutionRecords"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getScheduledTaskExecutionRecords"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetScheduledTaskExecutionRecordsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the push configuration options for scheduled tasks.
//
// Description:
//
// Queries the channels and methods available to the current user for scheduled task push notifications.
//
// @param request - GetScheduledTaskPushOptionsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetScheduledTaskPushOptionsResponse
func (client *Client) GetScheduledTaskPushOptionsWithContext(ctx context.Context, request *GetScheduledTaskPushOptionsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetScheduledTaskPushOptionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.DigitalEmployeeName) {
		body["digitalEmployeeName"] = request.DigitalEmployeeName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetScheduledTaskPushOptions"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getScheduledTaskPushOptions"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetScheduledTaskPushOptionsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Deprecated: OpenAPI GetScheduledTaskUnderstandDetail is deprecated
//
// Summary:
//
// Retrieves the understanding details of a scheduled task.
//
// Description:
//
// ## Request description
//
// - This operation uploads files to the enterprise knowledge base.
//
// - You must have the DEVELOPMENT_KB_MANAGE feature permission to call this API.
//
// - When uploading a file, you must provide the OSS persistence address of the file (filePath).
//
// - Optional parameters include the public access URL and original file name of the file to enhance the completeness of the file information.
//
// - If directoryId is specified, the file is placed in the corresponding enterprise knowledge base directory. Otherwise, the file is bound to the default root directory of the current digital employee.
//
// - You can use sourceTags to add tags to resources for subsequent management and retrieval.
//
// - This operation triggers a bill (UNSTRUCTURED_PARSE). Make sure that your account balance is sufficient.
//
// @param tmpReq - GetScheduledTaskUnderstandDetailRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetScheduledTaskUnderstandDetailResponse
func (client *Client) GetScheduledTaskUnderstandDetailWithContext(ctx context.Context, tmpReq *GetScheduledTaskUnderstandDetailRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetScheduledTaskUnderstandDetailResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetScheduledTaskUnderstandDetailShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.DigitalEmployeeName) {
		request.DigitalEmployeeNameShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.DigitalEmployeeName, dara.String("digitalEmployeeName"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Segments) {
		request.SegmentsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Segments, dara.String("segments"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.CollaborationGroupId) {
		query["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.DigitalEmployeeNameShrink) {
		query["digitalEmployeeName"] = request.DigitalEmployeeNameShrink
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.SegmentsShrink) {
		query["segments"] = request.SegmentsShrink
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	if !dara.IsNil(request.UserInput) {
		query["userInput"] = request.UserInput
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetScheduledTaskUnderstandDetail"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getScheduledTaskUnderstandDetail"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetScheduledTaskUnderstandDetailResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the status, progress, and whether follow-up questions are allowed for a specified execution.
//
// Description:
//
// Queries the status, progress, and whether follow-up questions are allowed for a specified execution.
//
// @param request - GetSessionScanExecutionRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSessionScanExecutionResponse
func (client *Client) GetSessionScanExecutionWithContext(ctx context.Context, request *GetSessionScanExecutionRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetSessionScanExecutionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TaskKey) {
		query["taskKey"] = request.TaskKey
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSessionScanExecution"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getSessionScanExecution"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSessionScanExecutionResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves semantic optimization suggestions accessible to the user in a paginated format. For custom analysis, returns the initial report by default or the response for a specified turn.
//
// Description:
//
// Retrieves semantic optimization suggestions accessible to the user in a paginated format. For custom analysis, returns the initial report by default or the response for a specified turn.
//
// @param request - GetSessionScanResultRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSessionScanResultResponse
func (client *Client) GetSessionScanResultWithContext(ctx context.Context, request *GetSessionScanResultRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetSessionScanResultResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.GenerationId) {
		query["generationId"] = request.GenerationId
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.PageNumber) {
		query["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.TaskKey) {
		query["taskKey"] = request.TaskKey
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSessionScanResult"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getSessionScanResult"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSessionScanResultResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the current version, full configuration, and available operations of a task for confirmation before editing or running.
//
// Description:
//
// Retrieves the current version, full configuration, and available operations of a task for confirmation before editing or running.
//
// @param request - GetSessionScanTaskRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSessionScanTaskResponse
func (client *Client) GetSessionScanTaskWithContext(ctx context.Context, request *GetSessionScanTaskRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetSessionScanTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.DefinitionId) {
		query["definitionId"] = request.DefinitionId
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSessionScanTask"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getSessionScanTask"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSessionScanTaskResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of a skill.
//
// Description:
//
// ## Request description
//
// Queries skill details by SkillCode or SkillName, including metadata, input parameter schema, and SKILL.md summary.
//
// - **TenantId**: Optional common parameter. Passed through to the backend header by the gateway. If not provided, the default tenant of the current caller is used.
//
// - **SkillCode**: Mutually exclusive with SkillName. If both are provided, SkillCode takes precedence.
//
// - **SkillName**: Mutually exclusive with SkillCode. Returns `ERR.SkillHub.SkillNameAmbiguous` if the name is not unique within the tenant.
//
// - **ViewMode**: Optional. `draft` (draft/edit view) or `published` (published view, default).
//
// - **IncludeSkillFiles**: Optional. Specifies whether to return the complete skill file tree (SKILL.md / scripts / templates). Default value: `false`.
//
// @param request - GetSkillRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSkillResponse
func (client *Client) GetSkillWithContext(ctx context.Context, request *GetSkillRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetSkillResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.IncludeSkillFiles) {
		body["includeSkillFiles"] = request.IncludeSkillFiles
	}

	if !dara.IsNil(request.SkillCode) {
		body["skillCode"] = request.SkillCode
	}

	if !dara.IsNil(request.SkillName) {
		body["skillName"] = request.SkillName
	}

	if !dara.IsNil(request.ViewMode) {
		body["viewMode"] = request.ViewMode
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSkill"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getSkill"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSkillResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the execution result of a skill.
//
// Description:
//
// ## Request description
//
// Queries the current status and result of an asynchronous task by using RunId.
//
// - **State machine**: Running (PENDING/RUNNING) → Succeeded / Failed / Cancelled
//
// - **TenantId**: Optional common parameter passed through by the gateway. The backend verifies that RunId belongs to the current tenant. Otherwise, ERR.SkillHub.RunNotFound is returned to prevent existence leakage.
//
// - **IncludeLogs**: Optional. Specifies whether to return execution logs. Default value: false.
//
// If the execution succeeds, Result.Content[] is an array of MCP-style content blocks (Text / File / Image).
//
// @param request - GetSkillRunRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSkillRunResponse
func (client *Client) GetSkillRunWithContext(ctx context.Context, request *GetSkillRunRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetSkillRunResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.IncludeLogs) {
		body["includeLogs"] = request.IncludeLogs
	}

	if !dara.IsNil(request.RunId) {
		body["runId"] = request.RunId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSkillRun"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getSkillRun"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSkillRunResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a specified knowledge resource and supports returning large detail fields on demand.
//
// Description:
//
// ## Request description
//
// - The tenant_id parameter is derived only from the authenticated identity. If passed in the request body, it is ignored.
//
// - The response does not expose audit fields such as creator or modifier. The unstructured_docs[].content field is not returned by default to avoid large response payloads.
//
// - Set the includeDetails parameter to true to retrieve additional details, including settings, notes, structuredTables, and unstructuredDocs.
//
// @param request - GetSourceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSourceResponse
func (client *Client) GetSourceWithContext(ctx context.Context, request *GetSourceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetSourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.IncludeDetails) {
		body["includeDetails"] = request.IncludeDetails
	}

	if !dara.IsNil(request.SourceId) {
		body["sourceId"] = request.SourceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSource"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getSource"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSourceResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Generates a signed URL for uploading files directly to OSS.
//
// Description:
//
// ## Request description
//
// This API generates a signed URL for uploading files directly to Alibaba Cloud Object Storage Service (OSS) based on provided information such as the file name. Users can upload files directly to the specified OSS location without routing through an intermediate server, which improves efficiency and security.
//
// - **Security constraints**: The tenant_id and user_id are derived solely from the authenticated identity. Even if provided in the request body, they are ignored.
//
// - **Default value**: If the expires parameter is not specified, the default expiration time is 3600 seconds (1 hour).
//
// - **Content-Type**: If contentType is not provided, the system attempts to automatically infer the file type.
//
// - **Scope**: The scope parameter defines whether the data source belongs to a personal or enterprise knowledge base. By default, this parameter may not need to be set.
//
// @param request - GetSourceUploadSignatureRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSourceUploadSignatureResponse
func (client *Client) GetSourceUploadSignatureWithContext(ctx context.Context, request *GetSourceUploadSignatureRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetSourceUploadSignatureResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ContentType) {
		body["contentType"] = request.ContentType
	}

	if !dara.IsNil(request.Expires) {
		body["expires"] = request.Expires
	}

	if !dara.IsNil(request.Filename) {
		body["filename"] = request.Filename
	}

	if !dara.IsNil(request.GroupId) {
		body["groupId"] = request.GroupId
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	if !dara.IsNil(request.Scope) {
		body["scope"] = request.Scope
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSourceUploadSignature"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getSourceUploadSignature"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSourceUploadSignatureResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries to-do items.
//
// Description:
//
// Queries to-do items without triggering the read status side effect. Specify one of the following parameters: todoId, workItemId, or messageId. The priority order is todoId > workItemId > messageId.
//
// @param request - GetTodoRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetTodoResponse
func (client *Client) GetTodoWithContext(ctx context.Context, request *GetTodoRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetTodoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.MessageId) {
		body["messageId"] = request.MessageId
	}

	if !dara.IsNil(request.TodoId) {
		body["todoId"] = request.TodoId
	}

	if !dara.IsNil(request.WorkItemId) {
		body["workItemId"] = request.WorkItemId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetTodo"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getTodo"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetTodoResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a to-do item.
//
// Description:
//
// Queries the details of a to-do item. If the current caller is a pending assignee, the readAt field is automatically populated to mark the item as read.
//
// @param request - GetTodoDetailRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetTodoDetailResponse
func (client *Client) GetTodoDetailWithContext(ctx context.Context, request *GetTodoDetailRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetTodoDetailResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.TodoId) {
		body["todoId"] = request.TodoId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetTodoDetail"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getTodoDetail"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetTodoDetailResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves an API token and ensures that it is active.
//
// Description:
//
// Retrieves the INSTANCE token for a user and ensures that it is in an active state (idempotent).
//
//	Business logic:
//
//	1. Obtains user_id from identity (caller_type=user is enforced).
//
//	2. Constructs an AuthContext and delegates permission verification to UserTokenAuthorizedService.
//
//	3. Calls ensure_active_token:
//
//	   - If an ACTIVE token exists, returns the token in plaintext as-is (no reset, no key rotation).
//
//	   - If an INACTIVE token exists, automatically re-enables it and returns the plaintext.
//
//	   - If no token exists (or only expired RESET records exist), creates a new token and returns the plaintext.
//
//	Difference from EnableToken: When an ACTIVE token already exists, EnableToken returns only the masked value. This operation guarantees that a usable plaintext credential is returned without destroying the existing token.
//
// @param request - GetTokenEnsureEnableRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetTokenEnsureEnableResponse
func (client *Client) GetTokenEnsureEnableWithContext(ctx context.Context, request *GetTokenEnsureEnableRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetTokenEnsureEnableResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.WnUserId) {
		body["wnUserId"] = request.WnUserId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetTokenEnsureEnable"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getTokenEnsureEnable"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetTokenEnsureEnableResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the token status of a user.
//
// Description:
//
// Queries the INSTANCE token status of a user.
//
//	Business logic:
//
//	1. Retrieves user_id from identity (caller_type=user is required).
//
//	2. Constructs an AuthContext and delegates permission verification to UserTokenAuthorizedService.
//
//	3. Queries the ACTIVE INSTANCE token.
//
//	4. If the token exists, returns enabled=True with the masked value and creation time.
//
//	5. If the token does not exist, returns enabled=False.
//
// @param request - GetTokenInfoRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetTokenInfoResponse
func (client *Client) GetTokenInfoWithContext(ctx context.Context, request *GetTokenInfoRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetTokenInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.WnUserId) {
		body["wnUserId"] = request.WnUserId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetTokenInfo"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getTokenInfo"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetTokenInfoResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a user.
//
// Description:
//
// Queries user details by using OpenAPI.
//
//	Business orchestration:
//
//	1. Locate the user by wnUserId or accountId.
//
//	2. Query the mapping information of the user in the current tenant, including the status, join time, and last logon time.
//
//	3. Query the list of roles assigned to the user in the current tenant.
//
//	4. Query the list of user groups to which the user belongs in the current tenant.
//
//	5. Assemble the response.
//
//	Error codes:
//
//	- ERR.User.NotFound: The user does not exist.
//
//	- ERR.User.NotInTenant: The user does not belong to the current tenant.
//
// @param request - GetUserRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetUserResponse
func (client *Client) GetUserWithContext(ctx context.Context, request *GetUserRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	if !dara.IsNil(request.WnAccountId) {
		query["wnAccountId"] = request.WnAccountId
	}

	if !dara.IsNil(request.WnUserId) {
		query["wnUserId"] = request.WnUserId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetUser"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getUser"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetUserResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the real-time credit consumption, limit, and remaining balance of the current logged-on user.
//
// Description:
//
// ## Request description
//
// - This API retrieves the credit usage details of the current logged-on user, including the credit limit, consumed credits, and remaining credits.
//
// - The data is sourced from the real-time Redis cache to ensure the immediacy of the information.
//
// - You can specify a tenant ID to query the credit usage of users under a specific tenant. By default, the default tenant of the caller is used.
//
// - You can optionally provide RequestId as a request identifier, but it is not required.
//
// @param request - GetUserCreditUsageRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetUserCreditUsageResponse
func (client *Client) GetUserCreditUsageWithContext(ctx context.Context, request *GetUserCreditUsageRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetUserCreditUsageResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetUserCreditUsage"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getUserCreditUsage"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetUserCreditUsageResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a specified user group, including its parent user group, child user groups, and members.
//
// Description:
//
// ## Request description
//
// - This operation retrieves the details of a specified user group, including the basic information of the user group, parent user group information, list of direct child user groups, and list of direct members.
//
// - `userGroupId` is a required parameter and must be provided in the request body.
//
// - `tenantId` is an optional parameter and can be passed as a query string.
//
// - The operation supports multiple authentication methods, including AK, BearerToken, and APP authentication.
//
// - The content type for both requests and responses is `application/json`.
//
// - Make sure you have the required permissions, such as `winnexo:GetUserGroup`, to successfully call this operation.
//
// @param request - GetUserGroupRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetUserGroupResponse
func (client *Client) GetUserGroupWithContext(ctx context.Context, request *GetUserGroupRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetUserGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.UserGroupId) {
		body["userGroupId"] = request.UserGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetUserGroup"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getUserGroup"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetUserGroupResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the complete information of an authenticated user, including basic information and the tenant list.
//
// Description:
//
// - This operation returns the detailed information of the current authenticated user.
//
// - If the tenant information is invalid, the corresponding error message is returned.
//
// - `tenantId` is an optional parameter. If it is not provided, the default tenant ID of the caller is used.
//
// - The returned data includes the user profile (such as the username and avatar URL), role preference settings, and details of all affiliated tenants.
//
// - Note that if the currently logged-on tenant is a system tenant (that is, `tenantId=10000`), it is explicitly identified in the response.
//
// @param request - GetUserInfoRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetUserInfoResponse
func (client *Client) GetUserInfoWithContext(ctx context.Context, request *GetUserInfoRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetUserInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetUserInfo"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getUserInfo"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetUserInfoResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of a work item visible to valid members in the current collaboration space.
//
// Description:
//
// Retrieves the details of a work item visible to valid members in the current collaboration space.
//
// @param request - GetWorkItemRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetWorkItemResponse
func (client *Client) GetWorkItemWithContext(ctx context.Context, request *GetWorkItemRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetWorkItemResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.WorkItemId) {
		body["workItemId"] = request.WorkItemId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetWorkItem"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getWorkItem"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetWorkItemResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Redirects to the short-term signed download URL of an artifact with an HTTP 302 status code after validating the caller\\"s work item permissions.
//
// Description:
//
// Redirects to the short-term signed download URL of an artifact with an HTTP 302 status code after validating the caller\\"s work item permissions.
//
// @param request - GetWorkItemArtifactAccessRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetWorkItemArtifactAccessResponse
func (client *Client) GetWorkItemArtifactAccessWithContext(ctx context.Context, request *GetWorkItemArtifactAccessRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetWorkItemArtifactAccessResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.ArtifactId) {
		query["artifactId"] = request.ArtifactId
	}

	if !dara.IsNil(request.CollaborationGroupId) {
		query["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	if !dara.IsNil(request.WorkItemId) {
		query["workItemId"] = request.WorkItemId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetWorkItemArtifactAccess"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getWorkItemArtifactAccess"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetWorkItemArtifactAccessResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Redirects to the short-term preview URL of the specified attachment with an HTTP 302 status code after validating the caller\\"s work item permissions.
//
// Description:
//
// Redirects to the short-term preview URL of the specified attachment with an HTTP 302 status code after validating the caller\\"s work item permissions.
//
// @param request - GetWorkItemAttachmentAccessRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetWorkItemAttachmentAccessResponse
func (client *Client) GetWorkItemAttachmentAccessWithContext(ctx context.Context, request *GetWorkItemAttachmentAccessRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetWorkItemAttachmentAccessResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.AttachmentId) {
		query["attachmentId"] = request.AttachmentId
	}

	if !dara.IsNil(request.CollaborationGroupId) {
		query["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	if !dara.IsNil(request.WorkItemId) {
		query["workItemId"] = request.WorkItemId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetWorkItemAttachmentAccess"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getWorkItemAttachmentAccess"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetWorkItemAttachmentAccessResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the complete audit event records of a work item.
//
// @param request - GetWorkItemAuditRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetWorkItemAuditResponse
func (client *Client) GetWorkItemAuditWithContext(ctx context.Context, request *GetWorkItemAuditRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetWorkItemAuditResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.WorkItemId) {
		body["workItemId"] = request.WorkItemId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetWorkItemAudit"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getWorkItemAudit"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetWorkItemAuditResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the run summaries of each node in a work item.
//
// Description:
//
// Queries the run summaries of each node in a work item.
//
// @param request - GetWorkItemRunSummariesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetWorkItemRunSummariesResponse
func (client *Client) GetWorkItemRunSummariesWithContext(ctx context.Context, request *GetWorkItemRunSummariesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetWorkItemRunSummariesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.NodeKey) {
		body["nodeKey"] = request.NodeKey
	}

	if !dara.IsNil(request.WorkItemId) {
		body["workItemId"] = request.WorkItemId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetWorkItemRunSummaries"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getWorkItemRunSummaries"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetWorkItemRunSummariesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the current running, review, and pause statuses of a work item, along with the actual active nodes and execution progress, by using the stable logical instance ID.
//
// Description:
//
// Reads the instance based on the current member and work item visibility.
//
// @param request - GetWorkflowInstanceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetWorkflowInstanceResponse
func (client *Client) GetWorkflowInstanceWithContext(ctx context.Context, request *GetWorkflowInstanceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetWorkflowInstanceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		body["instanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetWorkflowInstance"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getWorkflowInstance"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetWorkflowInstanceResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the current and effective configurations of a workflow node.
//
// @param request - GetWorkflowNodeConfigurationRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetWorkflowNodeConfigurationResponse
func (client *Client) GetWorkflowNodeConfigurationWithContext(ctx context.Context, request *GetWorkflowNodeConfigurationRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetWorkflowNodeConfigurationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.InstanceId) {
		body["instanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NodeId) {
		body["nodeId"] = request.NodeId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetWorkflowNodeConfiguration"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getWorkflowNodeConfiguration"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetWorkflowNodeConfigurationResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the current configuration of a workflow template in a collaboration space as a valid member.
//
// Description:
//
// Retrieves the current configuration of a workflow template in a collaboration space as a valid member.
//
// @param request - GetWorkflowTemplateRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetWorkflowTemplateResponse
func (client *Client) GetWorkflowTemplateWithContext(ctx context.Context, request *GetWorkflowTemplateRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetWorkflowTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.TemplateId) {
		body["templateId"] = request.TemplateId
	}

	if !dara.IsNil(request.Version) {
		body["version"] = request.Version
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetWorkflowTemplate"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/getWorkflowTemplate"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetWorkflowTemplateResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Grants authorization to an authorized user or user group to use a digital worker.
//
// Description:
//
// Grants authorization to an authorized user or user group to use a specified digital worker.
//
//	Business logic:
//
//	1. Constructs an AuthContext from the identity.
//
//	2. Validates mutual exclusivity in the request body: either userIds or userGroupIds must be specified.
//
//	3. Delegates execution to AgentAuthorizationAuthorizedService.grant_authorization.
//
//	4. Performs pre-checks: MANAGE permission and agent existence. The AuthorizedService layer executes this, performing authentication before proceeding to expose the existence.
//
//	5. Updates existing authorization records, including expire_date and permissions.
//
// @param tmpReq - GrantAgentUsersRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GrantAgentUsersResponse
func (client *Client) GrantAgentUsersWithContext(ctx context.Context, tmpReq *GrantAgentUsersRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GrantAgentUsersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GrantAgentUsersShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Permissions) {
		request.PermissionsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Permissions, dara.String("permissions"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.UserGroupIds) {
		request.UserGroupIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.UserGroupIds, dara.String("userGroupIds"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.UserIds) {
		request.UserIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.UserIds, dara.String("userIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ExpireDate) {
		body["expireDate"] = request.ExpireDate
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	if !dara.IsNil(request.PermissionsShrink) {
		body["permissions"] = request.PermissionsShrink
	}

	if !dara.IsNil(request.UserGroupIdsShrink) {
		body["userGroupIds"] = request.UserGroupIdsShrink
	}

	if !dara.IsNil(request.UserIdsShrink) {
		body["userIds"] = request.UserIdsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GrantAgentUsers"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/grantAgentUsers"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GrantAgentUsersResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Imports a portable template in JSON format and creates a new template, regardless of whether a template with the same name already exists.
//
// Description:
//
// Imports a portable template in JSON format and creates a new template, regardless of whether a template with the same name already exists.
//
// @param tmpReq - ImportWorkflowTemplateRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ImportWorkflowTemplateResponse
func (client *Client) ImportWorkflowTemplateWithContext(ctx context.Context, tmpReq *ImportWorkflowTemplateRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ImportWorkflowTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ImportWorkflowTemplateShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Template) {
		request.TemplateShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Template, dara.String("template"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.TemplateShrink) {
		body["template"] = request.TemplateShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ImportWorkflowTemplate"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/importWorkflowTemplate"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ImportWorkflowTemplateResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the currently effective service notices.
//
// Description:
//
// ## Request description
//
// Uses paging to query published platform announcements that are effective within the current database time window. The identity used to invoke the operation must be a real user with the announcement viewing permission in the system O&M tenant.
//
// @param request - ListActiveAnnouncementsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListActiveAnnouncementsResponse
func (client *Client) ListActiveAnnouncementsWithContext(ctx context.Context, request *ListActiveAnnouncementsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListActiveAnnouncementsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.PageNumber) {
		body["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		body["pageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListActiveAnnouncements"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listActiveAnnouncements"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListActiveAnnouncementsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the enterprise knowledge base list for a tenant or drills down to view its contents.
//
// Description:
//
// ## Request description
//
// - This operation supports two modes. If directoryId is empty or set to \\"root\\", it returns the top-level list of the knowledge base. If directoryId has a specific value, it performs a drill-down operation and returns the subdirectories and resources under the specified directory.
//
// - tenantId is a common parameter. If you do not specify this parameter, the tenant ID of the caller is used by default.
//
// - In drill-down mode (when directoryId is not empty), you can use the sourceTypes parameter to filter resources of specific types.
//
// - You can customize the sort field (sortField) and sort order (sortOrder). Invalid values are reset to the default settings.
//
// - The search feature applies only when retrieving the top-level list and supports only fuzzy matching for names or descriptions.
//
// - For security purposes, tenant_id is strictly obtained from the authentication identity and cannot be passed in the request body.
//
// @param tmpReq - ListAdminKnowledgeBasesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAdminKnowledgeBasesResponse
func (client *Client) ListAdminKnowledgeBasesWithContext(ctx context.Context, tmpReq *ListAdminKnowledgeBasesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListAdminKnowledgeBasesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListAdminKnowledgeBasesShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.SourceTypes) {
		request.SourceTypesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.SourceTypes, dara.String("sourceTypes"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.Keyword) {
		body["keyword"] = request.Keyword
	}

	if !dara.IsNil(request.Page) {
		body["page"] = request.Page
	}

	if !dara.IsNil(request.PageSize) {
		body["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SortField) {
		body["sortField"] = request.SortField
	}

	if !dara.IsNil(request.SortOrder) {
		body["sortOrder"] = request.SortOrder
	}

	if !dara.IsNil(request.SourceTypesShrink) {
		body["sourceTypes"] = request.SourceTypesShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAdminKnowledgeBases"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listAdminKnowledgeBases"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAdminKnowledgeBasesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of application connections for a digital worker.
//
// Description:
//
// Queries the enterprise public connections visible to the current user and the connections bound to a specified digital worker. Query separately for multiple workers. After selecting an available connection, send the connection code and the applicable environment identifier with the message.
//
// @param request - ListAgentConnectionsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAgentConnectionsResponse
func (client *Client) ListAgentConnectionsWithContext(ctx context.Context, request *ListAgentConnectionsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListAgentConnectionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Keyword) {
		body["keyword"] = request.Keyword
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	if !dara.IsNil(request.Page) {
		body["page"] = request.Page
	}

	if !dara.IsNil(request.PageSize) {
		body["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Status) {
		body["status"] = request.Status
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAgentConnections"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listAgentConnections"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAgentConnectionsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries all digital employees of a tenant.
//
// Description:
//
// Queries all digital employees of a tenant, including deactivated ones.
//
//	Business logic:
//
//	1. Constructs an AuthContext from the identity.
//
//	2. Delegates to AgentAuthorizationAuthorizedService.list_agents to perform permission verification (APPLICATION_AGENT_VIEW).
//
//	3. Returns the rich fields of all digital employees of the tenant (operatingObjectName, displayName, authMode, and isActive).
//
//	4. System-level tokens are automatically allowed through ctx.skip_permission.
//
//	Difference from listAuthorizedAgents: This operation returns all digital employees of the tenant (including deactivated ones and without authorization filtering), and carries rich fields such as displayName and isActive for display on the management end.
//
// @param request - ListAgentsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAgentsResponse
func (client *Client) ListAgentsWithContext(ctx context.Context, request *ListAgentsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListAgentsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAgents"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listAgents"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAgentsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves DingTalk group chat records for the Winnexo lightweight workspace.
//
// Description:
//
// ## Request description
//
// - For use only with the Winnexo lightweight workspace.
//
// - Uses the existing time, direction, and pageSize time watermark protocol to read messages in a specified group chat.
//
// - Does not add start and end time ranges. The response does not include DWS raw objects, attachment locators, or temporary download URLs.
//
// @param request - ListAliDingGroupMessagesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAliDingGroupMessagesResponse
func (client *Client) ListAliDingGroupMessagesWithContext(ctx context.Context, request *ListAliDingGroupMessagesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListAliDingGroupMessagesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ChatId) {
		body["chatId"] = request.ChatId
	}

	if !dara.IsNil(request.Direction) {
		body["direction"] = request.Direction
	}

	if !dara.IsNil(request.PageSize) {
		body["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Time) {
		body["time"] = request.Time
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAliDingGroupMessages"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listAliDingGroupMessages"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAliDingGroupMessagesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of DingTalk meeting minutes for the Winnexo lightweight workspace.
//
// Description:
//
// ## Request description
//
// - For use only with the Winnexo lightweight workspace.
//
// - Queries DingTalk meeting transcripts that the current platform user has permission to access, based on the startTime and endTime provided by the caller.
//
// - The time must include a time zone. The API does not use recentDays and does not determine the time range on behalf of the caller.
//
// @param request - ListAliDingMinutesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAliDingMinutesResponse
func (client *Client) ListAliDingMinutesWithContext(ctx context.Context, request *ListAliDingMinutesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListAliDingMinutesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Cursor) {
		body["cursor"] = request.Cursor
	}

	if !dara.IsNil(request.EndTime) {
		body["endTime"] = request.EndTime
	}

	if !dara.IsNil(request.PageSize) {
		body["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.StartTime) {
		body["startTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAliDingMinutes"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listAliDingMinutes"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAliDingMinutesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the resource authorization records within an application.
//
// Description:
//
// Paginates authorization records by secure application prefix after APP/MANAGE authorization.
//
// @param tmpReq - ListAppResourcePermissionRecordsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAppResourcePermissionRecordsResponse
func (client *Client) ListAppResourcePermissionRecordsWithContext(ctx context.Context, tmpReq *ListAppResourcePermissionRecordsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListAppResourcePermissionRecordsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListAppResourcePermissionRecordsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Permissions) {
		request.PermissionsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Permissions, dara.String("permissions"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.GranteeId) {
		body["granteeId"] = request.GranteeId
	}

	if !dara.IsNil(request.GranteeTenantId) {
		body["granteeTenantId"] = request.GranteeTenantId
	}

	if !dara.IsNil(request.GranteeType) {
		body["granteeType"] = request.GranteeType
	}

	if !dara.IsNil(request.Page) {
		body["page"] = request.Page
	}

	if !dara.IsNil(request.PageSize) {
		body["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.PermissionsShrink) {
		body["permissions"] = request.PermissionsShrink
	}

	if !dara.IsNil(request.ResourceKeyPrefix) {
		body["resourceKeyPrefix"] = request.ResourceKeyPrefix
	}

	if !dara.IsNil(request.ResourceTenantId) {
		body["resourceTenantId"] = request.ResourceTenantId
	}

	if !dara.IsNil(request.ResourceType) {
		body["resourceType"] = request.ResourceType
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAppResourcePermissionRecords"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listAppResourcePermissionRecords"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAppResourcePermissionRecordsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the effective resource permissions within a user application.
//
// Description:
//
// Enforces the application prefix. The VIEW permission is required for querying your own resources, and the MANAGE permission is required for querying resources on behalf of others.
//
// @param tmpReq - ListAppResourceUserPermissionsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAppResourceUserPermissionsResponse
func (client *Client) ListAppResourceUserPermissionsWithContext(ctx context.Context, tmpReq *ListAppResourceUserPermissionsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListAppResourceUserPermissionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListAppResourceUserPermissionsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Permissions) {
		request.PermissionsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Permissions, dara.String("permissions"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Page) {
		body["page"] = request.Page
	}

	if !dara.IsNil(request.PageSize) {
		body["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.PermissionsShrink) {
		body["permissions"] = request.PermissionsShrink
	}

	if !dara.IsNil(request.ResourceKeyPrefix) {
		body["resourceKeyPrefix"] = request.ResourceKeyPrefix
	}

	if !dara.IsNil(request.ResourceTenantId) {
		body["resourceTenantId"] = request.ResourceTenantId
	}

	if !dara.IsNil(request.ResourceType) {
		body["resourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.TargetUserId) {
		body["targetUserId"] = request.TargetUserId
	}

	if !dara.IsNil(request.TargetUserTenantId) {
		body["targetUserTenantId"] = request.TargetUserTenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAppResourceUserPermissions"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listAppResourceUserPermissions"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAppResourceUserPermissionsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of agent names for which the caller has the specified permissions.
//
// Description:
//
// Queries a list of agent names for which the current caller (or a specified target user) has the specified permissions (USE or MANAGE).
//
//	Business logic:
//
//	1. Constructs an AuthContext from the identity.
//
//	2. Delegates the query to AgentAuthorizationAuthorizedService.list_authorized_agents.
//
//	3. Returns all active agents in the tenant when skip_permission is set to True.
//
//	4. Filters results for regular users based on authorization records and auth_mode.
//
//	5. Requires the APPLICATION_AGENT_VIEW permission when targetUserId is passed to query on behalf of another user, and restricts the query to the current tenant.
//
//	   Throws a USER_NOT_IN_TENANT error if the target user is not a member of the current tenant, instead of silently returning an empty list.
//
// @param request - ListAuthorizedAgentsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAuthorizedAgentsResponse
func (client *Client) ListAuthorizedAgentsWithContext(ctx context.Context, request *ListAuthorizedAgentsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListAuthorizedAgentsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Permission) {
		body["permission"] = request.Permission
	}

	if !dara.IsNil(request.TargetUserId) {
		body["targetUserId"] = request.TargetUserId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAuthorizedAgents"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listAuthorizedAgents"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAuthorizedAgentsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of users and user groups authorized for a digital employee.
//
// Description:
//
// Queries the list of users and user groups authorized for a specific digital employee.
//
// Business logic:
//
// 1. Constructs an AuthContext from the identity.
//
// 2. Delegates the query execution to AgentAuthorizationAuthorizedService.list_authorized_users.
//
// 3. Performs permission verification at the AuthorizedService layer by using @require_permission(APPLICATION_AGENT_VIEW).
//
// 4. Displays only records with MANAGE permissions when auth_mode is set to ALL_USERS.
//
// @param request - ListAuthorizedUsersRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAuthorizedUsersResponse
func (client *Client) ListAuthorizedUsersWithContext(ctx context.Context, request *ListAuthorizedUsersRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListAuthorizedUsersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.GranteeType) {
		body["granteeType"] = request.GranteeType
	}

	if !dara.IsNil(request.Keyword) {
		body["keyword"] = request.Keyword
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	if !dara.IsNil(request.Permission) {
		body["permission"] = request.Permission
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAuthorizedUsers"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listAuthorizedUsers"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAuthorizedUsersResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries available business actions.
//
// Description:
//
// Queries published business actions visible to the current user. Supports joint matching with multiple digital employees, where matched items take priority. This query does not execute actions. After an action is selected, the action ID, published version, and name are sent along with the chat message.
//
// @param tmpReq - ListAvailableBusinessActionsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAvailableBusinessActionsResponse
func (client *Client) ListAvailableBusinessActionsWithContext(ctx context.Context, tmpReq *ListAvailableBusinessActionsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListAvailableBusinessActionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListAvailableBusinessActionsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.EmployeeRefs) {
		request.EmployeeRefsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.EmployeeRefs, dara.String("employeeRefs"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.EmployeeRefsShrink) {
		body["employeeRefs"] = request.EmployeeRefsShrink
	}

	if !dara.IsNil(request.Page) {
		body["page"] = request.Page
	}

	if !dara.IsNil(request.PageSize) {
		body["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Search) {
		body["search"] = request.Search
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAvailableBusinessActions"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listAvailableBusinessActions"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAvailableBusinessActionsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enumerates the available organization synchronization configurations.
//
// Description:
//
// Enumerates all available organization synchronization configurations under the current tenant.
//
//	Returns a list of configs in a unified format, covering four platform types:
//
//	- **wecom**: Retrieves active WeCom SSO configurations from SsoProviderRegistry.
//
//	- **saml**: Retrieves active SAML SSO configurations from SsoProviderRegistry, using idpEntityId as the corpId.
//
//	- **oauth2**: Retrieves active OAuth2 SSO configurations from SsoProviderRegistry, using clientId as the corpId.
//
//	- **custom**: Queries the database for purely custom organizations registered under the tenant.
//
//	The client distinguishes processing logic based on the returned platformType. The corpId is a required parameter for subsequent synchronization API operations.
//
// @param request - ListAvailableConfigsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAvailableConfigsResponse
func (client *Client) ListAvailableConfigsWithContext(ctx context.Context, request *ListAvailableConfigsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListAvailableConfigsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAvailableConfigs"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listAvailableConfigs"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAvailableConfigsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries and filters a list of bills by using OpenAPI with multiple filter conditions.
//
// Description:
//
// ## Operation description
//
// - This operation queries a list of bills based on specified conditions.
//
// - You can filter bills by tenant, user, operation type, status, time range, business source, and other conditions.
//
// - Returns paginated bill data. The default number of entries per page is 20.
//
// - You can specify whether to filter out bills with zero credit consumption. By default, these bills are filtered out.
//
// - You must provide necessary authentication information, such as an AccessKey pair, bearer token, or application authentication, when you make a request.
//
// @param request - ListBillingRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListBillingResponse
func (client *Client) ListBillingWithContext(ctx context.Context, request *ListBillingRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListBillingResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.BizId) {
		body["bizId"] = request.BizId
	}

	if !dara.IsNil(request.BizType) {
		body["bizType"] = request.BizType
	}

	if !dara.IsNil(request.EndTime) {
		body["endTime"] = request.EndTime
	}

	if !dara.IsNil(request.IgnoreZero) {
		body["ignoreZero"] = request.IgnoreZero
	}

	if !dara.IsNil(request.Operation) {
		body["operation"] = request.Operation
	}

	if !dara.IsNil(request.Page) {
		body["page"] = request.Page
	}

	if !dara.IsNil(request.PageSize) {
		body["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.StartTime) {
		body["startTime"] = request.StartTime
	}

	if !dara.IsNil(request.Status) {
		body["status"] = request.Status
	}

	if !dara.IsNil(request.WnUserId) {
		body["wnUserId"] = request.WnUserId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListBilling"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listBilling"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListBillingResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the text and multimedia content of group chats in message order.
//
// Description:
//
// Reads the connected DingTalk, AliDing, or WeCom group chat sources, paginated in ascending order by send time and message record ID. Each message includes the original text, as well as document content, image descriptions, or audio and video transcriptions arranged in the order they appear within the message. The caller must have read permissions for the source. Reading does not trigger attachment parsing. Pagination provides a real-time view, and historical backfilling may change pagination positions. Attachment content is provided by the Document Agent. For unparsed items, found=false and the local processing status are returned. Upstream failures return errors.
//
// @param request - ListChatMessageContentsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListChatMessageContentsResponse
func (client *Client) ListChatMessageContentsWithContext(ctx context.Context, request *ListChatMessageContentsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListChatMessageContentsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.MaxCharsPerAttachment) {
		body["maxCharsPerAttachment"] = request.MaxCharsPerAttachment
	}

	if !dara.IsNil(request.Page) {
		body["page"] = request.Page
	}

	if !dara.IsNil(request.PageSize) {
		body["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SourceId) {
		body["sourceId"] = request.SourceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListChatMessageContents"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listChatMessageContents"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListChatMessageContentsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists the chat sessions of the current user in descending order of creation time.
//
// Description:
//
// ## Request description
//
// - This API supports filtering and sorting by multiple parameters, including tenant ID, page size, pagination token, keyword search, digital employee name, and update time range.
//
// - By default, the results are sorted in descending order by the `UpdatedAt` field.
//
// - If an invalid `NextToken` is provided or the `PageSize` exceeds the allowed range (1-100), the API returns a 400 error.
//
// @param request - ListChatSessionsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListChatSessionsResponse
func (client *Client) ListChatSessionsWithContext(ctx context.Context, request *ListChatSessionsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListChatSessionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.DigitalEmployeeName) {
		query["digitalEmployeeName"] = request.DigitalEmployeeName
	}

	if !dara.IsNil(request.Keyword) {
		query["keyword"] = request.Keyword
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.Page) {
		query["page"] = request.Page
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListChatSessions"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listChatSessions"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListChatSessionsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the member list of a collaboration workspace by using paging.
//
// Description:
//
// Queries active members of a specified workspace by using paging and supports searching by member display name. The caller must be an active member of the workspace in the current tenant. The isActive field indicates the enabling status of the tenant account and does not represent the employment status.
//
// @param request - ListCollaborationGroupMembersRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListCollaborationGroupMembersResponse
func (client *Client) ListCollaborationGroupMembersWithContext(ctx context.Context, request *ListCollaborationGroupMembersRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListCollaborationGroupMembersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.Keyword) {
		body["keyword"] = request.Keyword
	}

	if !dara.IsNil(request.Page) {
		body["page"] = request.Page
	}

	if !dara.IsNil(request.PageSize) {
		body["pageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListCollaborationGroupMembers"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listCollaborationGroupMembers"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListCollaborationGroupMembersResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paging query for the list of collaboration spaces visible to the current user.
//
// Description:
//
// Performs a paging query for the collaboration spaces that the user who invokes the operation has validly joined in the current tenant. Supports searching by space name. Only ACTIVE spaces are returned. An identity used to invoke the operation that is associated with a platform user is required, and deployment credentials without a user identity are not supported.
//
// @param request - ListCollaborationGroupsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListCollaborationGroupsResponse
func (client *Client) ListCollaborationGroupsWithContext(ctx context.Context, request *ListCollaborationGroupsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListCollaborationGroupsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Keyword) {
		body["keyword"] = request.Keyword
	}

	if !dara.IsNil(request.Page) {
		body["page"] = request.Page
	}

	if !dara.IsNil(request.PageSize) {
		body["pageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListCollaborationGroups"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listCollaborationGroups"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListCollaborationGroupsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the personal draft changes in a semantic graph.
//
// Description:
//
// Queries the personal draft changes of the current user in a specified graph by using OpenAPI (personal token only).
//
//	Business orchestration:
//
//	1. Draft domain identity verification (personal token only; deployment or system-level tokens are rejected) and semantic view permission verification.
//
//	2. Returns the active drafts of the current user, including online change risks. In permission revocation scenarios, the underlying system automatically cleans up drafts without permissions (existing behavior).
//
//	Online risk aggregation (riskCode and riskMessage) is serialized as a JSON string.
//
//	Error codes:
//
//	- ERR.User.TokenUserOnly: Personal drafts support only user tokens.
//
//	- ERR.GraphSchema.*: The graph does not exist.
//
// @param request - ListGraphDraftResourcesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListGraphDraftResourcesResponse
func (client *Client) ListGraphDraftResourcesWithContext(ctx context.Context, request *ListGraphDraftResourcesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListGraphDraftResourcesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.GraphName) {
		body["graphName"] = request.GraphName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListGraphDraftResources"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listGraphDraftResources"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListGraphDraftResourcesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of graphs in the management view.
//
// Description:
//
// Lists graphs from the management perspective in OpenAPI, including those in draft or publishing status.
//
// Returns tenant-level active graphs. The graphStatus parameter has three states: PUBLISHED, DEVELOPING (the current user has an active draft), and
//
// PUBLISHING (the current user is publishing). Deployment or system-level tokens do not have personal identities, so hasDraft is always false.
//
// The keyword parameter matches graphName or displayName in a case-insensitive manner. If semanticTags is specified, graphs that match any of the specified tags are retained.
//
// @param tmpReq - ListGraphSchemasRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListGraphSchemasResponse
func (client *Client) ListGraphSchemasWithContext(ctx context.Context, tmpReq *ListGraphSchemasRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListGraphSchemasResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListGraphSchemasShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.SemanticTags) {
		request.SemanticTagsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.SemanticTags, dara.String("semanticTags"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Keyword) {
		body["keyword"] = request.Keyword
	}

	if !dara.IsNil(request.SemanticTagsShrink) {
		body["semanticTags"] = request.SemanticTagsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListGraphSchemas"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listGraphSchemas"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListGraphSchemasResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the graphs available for semantic queries for a tenant.
//
// Description:
//
// Lists the published graphs under an identity tenant.
//
//	The CLI mapping is ``winnexo graph list``. ``tenantId`` is a required common parameter and is not included in the request body.
//
//	The returned ``graphName`` can be directly used in ``querySemanticKnowledge``. This query is consistent with the existing frontend graph list and does not filter by digital employee permissions. Specific semantic queries still verify the agent USE permission.
//
//	Database exceptions are directly handled by the unified 5xx error handling and are not masked as a successful empty list.
//
// @param request - ListGraphsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListGraphsResponse
func (client *Client) ListGraphsWithContext(ctx context.Context, request *ListGraphsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListGraphsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListGraphs"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listGraphs"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListGraphsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists the directories in a collaboration workspace.
//
// Description:
//
// Allows valid members to list the root directory and all its descendant directories, including visible referenced directories marked as read-only. Results are not paginated and do not include resources. For the initial query, the internal root is initialized by using the existing service.
//
// @param request - ListGroupDirectoriesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListGroupDirectoriesResponse
func (client *Client) ListGroupDirectoriesWithContext(ctx context.Context, request *ListGroupDirectoriesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListGroupDirectoriesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.GroupId) {
		body["groupId"] = request.GroupId
	}

	if !dara.IsNil(request.SortField) {
		body["sortField"] = request.SortField
	}

	if !dara.IsNil(request.SortOrder) {
		body["sortOrder"] = request.SortOrder
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListGroupDirectories"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listGroupDirectories"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListGroupDirectoriesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Executes a paged query on the folder and resource contents of a collaboration workspace by using paging.
//
// Description:
//
// Corresponds to the list-resources operation of the workspace. Valid members query direct child directories and resources based on the directory visibility scope. The results are paginated uniformly, with directories listed first, and include read-only references. If the directory is omitted or set to /root, the existing root initialization is used. If sourceTypes has a value, only resources are returned. The sourceStatus parameter follows the existing behavior where physical directories are retained and direct reference directories are not returned.
//
// @param tmpReq - ListGroupDirectoryRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListGroupDirectoryResponse
func (client *Client) ListGroupDirectoryWithContext(ctx context.Context, tmpReq *ListGroupDirectoryRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListGroupDirectoryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListGroupDirectoryShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.SourceTypes) {
		request.SourceTypesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.SourceTypes, dara.String("sourceTypes"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.GroupId) {
		body["groupId"] = request.GroupId
	}

	if !dara.IsNil(request.Page) {
		body["page"] = request.Page
	}

	if !dara.IsNil(request.PageSize) {
		body["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SortField) {
		body["sortField"] = request.SortField
	}

	if !dara.IsNil(request.SortOrder) {
		body["sortOrder"] = request.SortOrder
	}

	if !dara.IsNil(request.SourceStatus) {
		body["sourceStatus"] = request.SourceStatus
	}

	if !dara.IsNil(request.SourceTypesShrink) {
		body["sourceTypes"] = request.SourceTypesShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListGroupDirectory"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listGroupDirectory"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListGroupDirectoryResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the Winnexo conversation history associated with an IM group.
//
// Description:
//
// Queries the in-site visible messages of an IM group bound to a Winnexo conversation by conversation ID. The caller must have member permissions for the corresponding workspace to read the complete history or paginate from the latest messages to older ones.
//
// @param request - ListImGroupConversationMessagesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListImGroupConversationMessagesResponse
func (client *Client) ListImGroupConversationMessagesWithContext(ctx context.Context, request *ListImGroupConversationMessagesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListImGroupConversationMessagesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.ConversationId) {
		query["conversationId"] = request.ConversationId
	}

	if !dara.IsNil(request.Cursor) {
		query["cursor"] = request.Cursor
	}

	if !dara.IsNil(request.Limit) {
		query["limit"] = request.Limit
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListImGroupConversationMessages"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listImGroupConversationMessages"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListImGroupConversationMessagesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the node list of an instance.
//
// Description:
//
// Queries the node list of an instance.
//
// @param request - ListInstanceNodesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListInstanceNodesResponse
func (client *Client) ListInstanceNodesWithContext(ctx context.Context, request *ListInstanceNodesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListInstanceNodesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.InstanceId) {
		body["instanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListInstanceNodes"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listInstanceNodes"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListInstanceNodesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the category directory tree of an enterprise knowledge base and supports sorting by specified fields.
//
// Description:
//
// ## Request description
//
// - This API retrieves the category list (subdirectory tree) of an enterprise knowledge base. You must have the knowledge base view permission.
//
// - If the directoryId parameter is not provided, all category trees under the root directory of the enterprise knowledge base are returned. If directoryId is provided, the subdirectory tree with this directory as the root is returned.
//
// - You can use the sortField and sortOrder parameters to sort the results. By default, the results are sorted in descending order of creation time.
//
// - Security constraints: The tenant_id and user_id parameters are obtained only from the authenticated identity, and the caller must have the DEVELOPMENT_KB_VIEW feature permission.
//
// @param request - ListKnowledgeBaseDirectoriesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListKnowledgeBaseDirectoriesResponse
func (client *Client) ListKnowledgeBaseDirectoriesWithContext(ctx context.Context, request *ListKnowledgeBaseDirectoriesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListKnowledgeBaseDirectoriesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.SortField) {
		body["sortField"] = request.SortField
	}

	if !dara.IsNil(request.SortOrder) {
		body["sortOrder"] = request.SortOrder
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListKnowledgeBaseDirectories"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listKnowledgeBaseDirectories"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListKnowledgeBaseDirectoriesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries enterprise knowledge base resources by bound object.
//
// Description:
//
// Queries bound sources precisely by the graphName, objectType, and objectId triplet. The target object must exist and be readable by the current user. The identity is derived from the unified authentication chain. Specifying a user, tenant, or scope in the request body is not accepted.
//
// Queries only TENANT resources visible to the current user within the current tenant. The knowledge base root, directory ancestors, and source content ACLs must all pass validation. Uses content visibility semantics. It does not require knowledge base management permissions and does not bypass content ACLs due to management permissions. For multi-directory bindings, only legally readable directories are displayed.
//
// Does not return group, orphaned, or internally hidden knowledge assets. Binding filtering, resource permissions, hidden filtering, and deduplication all occur before total count calculation and pagination. The totalCount does not include invisible resources. Multiple bindings of the same source are counted only once, regardless of the processing status.
//
// Returns sources, totalCount, page, and pageSize upon success. Returns an empty list and 0 if no matches are found. Returns an empty list and the actual authorized total count for out-of-bounds pages. Returns only basic resource fields. It does not return settings, signed URLs, or other object bindings. Pagination is based on real-time queries and does not provide cross-request snapshots.
//
// @param request - ListKnowledgeBaseSourcesByObjectRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListKnowledgeBaseSourcesByObjectResponse
func (client *Client) ListKnowledgeBaseSourcesByObjectWithContext(ctx context.Context, request *ListKnowledgeBaseSourcesByObjectRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListKnowledgeBaseSourcesByObjectResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.GraphName) {
		body["graphName"] = request.GraphName
	}

	if !dara.IsNil(request.ObjectId) {
		body["objectId"] = request.ObjectId
	}

	if !dara.IsNil(request.ObjectType) {
		body["objectType"] = request.ObjectType
	}

	if !dara.IsNil(request.Page) {
		body["page"] = request.Page
	}

	if !dara.IsNil(request.PageSize) {
		body["pageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListKnowledgeBaseSourcesByObject"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listKnowledgeBaseSourcesByObject"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListKnowledgeBaseSourcesByObjectResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paging query of the digital employees that the current caller is authorized to manage. The caller must have view permissions. This operation supports filtering by keyword, activation status, and graph, and calculates the total count based on the authorization scope and filter conditions.
//
// Description:
//
// Queries the digital employees that the current caller is authorized to manage. This operation supports filtering by keyword, activation status, and graph, and sorts the results by technical name and digital employee ID. Null values for optional fields are treated as omitted, and pagination uses default values. The caller must be a valid member of the current tenant. Otherwise, the ERR.Robject.Auth.PermissionDenied error is returned.
//
// @param request - ListManagedAgentsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListManagedAgentsResponse
func (client *Client) ListManagedAgentsWithContext(ctx context.Context, request *ListManagedAgentsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListManagedAgentsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.GraphName) {
		body["graphName"] = request.GraphName
	}

	if !dara.IsNil(request.IsActive) {
		body["isActive"] = request.IsActive
	}

	if !dara.IsNil(request.Keyword) {
		body["keyword"] = request.Keyword
	}

	if !dara.IsNil(request.Page) {
		body["page"] = request.Page
	}

	if !dara.IsNil(request.PageSize) {
		body["pageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListManagedAgents"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listManagedAgents"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListManagedAgentsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paging query for the exact object type subscriptions of a digital worker.
//
// Description:
//
// Queries subscriptions based on three independent dimensions: graphName, operatingObjectName, and objectType. Supports primary objects and explicit first-level associated objects. Uses opaque cursor pagination and is not limited by the 1,000-item display window of the subscription panel.
//
// @param request - ListOperatingObjectFavoritesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListOperatingObjectFavoritesResponse
func (client *Client) ListOperatingObjectFavoritesWithContext(ctx context.Context, request *ListOperatingObjectFavoritesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListOperatingObjectFavoritesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.GraphName) {
		body["graphName"] = request.GraphName
	}

	if !dara.IsNil(request.NextToken) {
		body["nextToken"] = request.NextToken
	}

	if !dara.IsNil(request.ObjectType) {
		body["objectType"] = request.ObjectType
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	if !dara.IsNil(request.PageSize) {
		body["pageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListOperatingObjectFavorites"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listOperatingObjectFavorites"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListOperatingObjectFavoritesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paged query of the visible outputs and the latest published file versions for the current user or a specified collaboration workspace. Supports filtering by session, label, and business ID. The paging and total count are calculated based on the primary output records.
//
// Description:
//
// If collaborationGroupId is not provided, queries the personal outputs of the current caller. If provided, queries the outputs of the specified collaboration workspace and verifies the real-time access permissions of the current workspace members and source resources. The caller identity and tenant permissions are determined by the authentication context.
//
// The sessionId parameter requires an exact match for a regular session, skill session, or node execution session. The tags parameter requires all specified labels to match simultaneously. The bizId parameter requires an exact match for the business ID of the file registration or associated workflow instance. The new conditions are combined with the existing operatingObjectName, itemType, keyword, and sharedOnly conditions using the AND operator, and are executed before counting and paging.
//
// Tags and business IDs are derived from file registrations or workflow instance associations. Unregistered tags or business IDs are not inferred from titles. Pagination defaults to page 1 with 20 items per page, up to a maximum of 100 items, sorted in descending order by update time. The response structure remains compatible with the original API operation.
//
// For versioned files, the latest published version is returned by default without expanding historical versions. This API operation does not currently support querying specific versions. Pagination and the total count are still based on the primary output records, deduplicated by outputId, and are not counted by the number of files or historical versions.
//
// For versioned files, fileInfo.path is a time-sensitive download link attached to the published version and content revisions selected during the query. Downloads do not perform an automatic switchover to other versions published later. Invoke this API operation again to obtain a new link after the current one expires. Historical files that have not yet formed a published version may not return download information.
//
// @param tmpReq - ListOutputFilesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListOutputFilesResponse
func (client *Client) ListOutputFilesWithContext(ctx context.Context, tmpReq *ListOutputFilesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListOutputFilesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListOutputFilesShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Tags) {
		request.TagsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Tags, dara.String("tags"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.BizId) {
		body["bizId"] = request.BizId
	}

	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.ItemType) {
		body["itemType"] = request.ItemType
	}

	if !dara.IsNil(request.Keyword) {
		body["keyword"] = request.Keyword
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	if !dara.IsNil(request.Page) {
		body["page"] = request.Page
	}

	if !dara.IsNil(request.PageSize) {
		body["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SessionId) {
		body["sessionId"] = request.SessionId
	}

	if !dara.IsNil(request.SharedOnly) {
		body["sharedOnly"] = request.SharedOnly
	}

	if !dara.IsNil(request.TagsShrink) {
		body["tags"] = request.TagsShrink
	}

	if !dara.IsNil(request.TaskExecutionId) {
		body["taskExecutionId"] = request.TaskExecutionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListOutputFiles"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listOutputFiles"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListOutputFilesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the subdirectories and resources in the resource directory of a specified digital employee.
//
// Description:
//
// ## Request description
//
// - This API drills down to query the subdirectories and resources in the My Resources directory.
//
// - When directoryId is set to \\"root\\", the service automatically parses and returns the content in the default root directory of the current digital employee. If a specific directory ID is provided, the service returns the subdirectories and resources in that directory.
//
// - Security constraint: tenant_id and user_id must be derived from the authenticated identity information. These fields provided in the request body are ignored.
//
// - You can use the sourceTypes parameter to filter resources of specific types. When this parameter is specified, only resources that match the specified types are returned, and subdirectories are excluded.
//
// - Results can be sorted in ascending or descending order by the name, gmt_create, or gmt_modified field.
//
// - Pagination allows you to specify the number of items per page (up to 100) and the current page number.
//
// @param tmpReq - ListPersonalDirectoryContentsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListPersonalDirectoryContentsResponse
func (client *Client) ListPersonalDirectoryContentsWithContext(ctx context.Context, tmpReq *ListPersonalDirectoryContentsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListPersonalDirectoryContentsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListPersonalDirectoryContentsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.SourceTypes) {
		request.SourceTypesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.SourceTypes, dara.String("sourceTypes"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	if !dara.IsNil(request.Page) {
		body["page"] = request.Page
	}

	if !dara.IsNil(request.PageSize) {
		body["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SortField) {
		body["sortField"] = request.SortField
	}

	if !dara.IsNil(request.SortOrder) {
		body["sortOrder"] = request.SortOrder
	}

	if !dara.IsNil(request.SourceTypesShrink) {
		body["sourceTypes"] = request.SourceTypesShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListPersonalDirectoryContents"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listPersonalDirectoryContents"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListPersonalDirectoryContentsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries personal resources by bound object.
//
// Description:
//
// Queries the bound sources based on the graphName, objectType, and objectId triplet. The target object must exist and be readable by the current user. The identity is derived from the unified authentication chain. The request body does not accept specified users, tenants, or scopes.
//
// Queries only PERSONAL resources created by the current user within the current tenant and located under their valid personal directory tree. The directory root does not depend on the name. All directory ancestors must belong to the same tenant, have the same owner, and be of the personal type.
//
// Does not return group, orphaned, or internally hidden knowledge assets. Binding filtering, resource permissions, hidden filtering, and deduplication occur before the total count calculation and pagination. The totalCount does not include invisible resources. Multiple bindings of the same source are counted only once, regardless of the processing status.
//
// Returns sources, totalCount, page, and pageSize upon success. Returns an empty list and 0 if no match is found. Returns an empty list and the actual authorized total count for out-of-bounds pages. Returns only basic resource fields. Does not return settings, signed URLs, or other object bindings. Pagination is a real-time query and does not provide cross-request snapshots.
//
// @param request - ListPersonalSourcesByObjectRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListPersonalSourcesByObjectResponse
func (client *Client) ListPersonalSourcesByObjectWithContext(ctx context.Context, request *ListPersonalSourcesByObjectRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListPersonalSourcesByObjectResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.GraphName) {
		body["graphName"] = request.GraphName
	}

	if !dara.IsNil(request.ObjectId) {
		body["objectId"] = request.ObjectId
	}

	if !dara.IsNil(request.ObjectType) {
		body["objectType"] = request.ObjectType
	}

	if !dara.IsNil(request.Page) {
		body["page"] = request.Page
	}

	if !dara.IsNil(request.PageSize) {
		body["pageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListPersonalSourcesByObject"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listPersonalSourcesByObject"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListPersonalSourcesByObjectResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of built-in system roles.
//
// Description:
//
// Queries the list of built-in system roles.
//
//	Business logic:
//
//	1. Constructs an AuthContext from the identity.
//
//	2. Delegates to UserManagementAuthorizedService.list_system_roles to perform permission verification (PLATFORM_USER_VIEW).
//
//	3. Renders role names and descriptions based on the Accept-Language header in the request.
//
//	4. Returns a fixed list of 7 built-in system roles.
//
//	The returned roleCode field can be directly used for the roleCodes parameter in createUser or updateUser.
//
// @param request - ListRolesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListRolesResponse
func (client *Client) ListRolesWithContext(ctx context.Context, request *ListRolesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListRolesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListRoles"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listRoles"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListRolesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of scheduled tasks.
//
// Description:
//
// ## Request description
//
// - This API operation is used to upload files to the enterprise knowledge base.
//
// - You must have the `DEVELOPMENT_KB_MANAGE` feature permission to call this API.
//
// - When uploading a file, you must provide the OSS persistence address of the file (`filePath`).
//
// - Optional parameters include the public access URL and original file name to enhance the completeness of file information.
//
// - If `directoryId` is specified, the file is placed in the corresponding enterprise knowledge base directory. Otherwise, it is bound to the default root directory of the current digital employee by default.
//
// - You can use `sourceTags` to add tags to resources for subsequent management and retrieval.
//
// - This operation triggers a billing statement (UNSTRUCTURED_PARSE). Make sure your account balance is sufficient.
//
// @param tmpReq - ListScheduledTasksRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListScheduledTasksResponse
func (client *Client) ListScheduledTasksWithContext(ctx context.Context, tmpReq *ListScheduledTasksRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListScheduledTasksResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListScheduledTasksShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Visibilities) {
		request.VisibilitiesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Visibilities, dara.String("visibilities"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.CollaborationGroupId) {
		query["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.CreatorOnly) {
		query["creatorOnly"] = request.CreatorOnly
	}

	if !dara.IsNil(request.Keyword) {
		query["keyword"] = request.Keyword
	}

	if !dara.IsNil(request.MaxResults) {
		query["maxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["nextToken"] = request.NextToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.Page) {
		query["page"] = request.Page
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	if !dara.IsNil(request.VisibilitiesShrink) {
		query["visibilities"] = request.VisibilitiesShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListScheduledTasks"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listScheduledTasks"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListScheduledTasksResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists execution records in descending order of creation time with pagination. You can filter records by task definition.
//
// Description:
//
// Lists execution records in descending order of creation time with pagination. You can filter records by task definition.
//
// @param request - ListSessionScanExecutionsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListSessionScanExecutionsResponse
func (client *Client) ListSessionScanExecutionsWithContext(ctx context.Context, request *ListSessionScanExecutionsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListSessionScanExecutionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.DefinitionId) {
		query["definitionId"] = request.DefinitionId
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.PageNumber) {
		query["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListSessionScanExecutions"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listSessionScanExecutions"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListSessionScanExecutionsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the conversation history and unaccepted failed turns of a specified custom analysis execution by cursor.
//
// Description:
//
// Retrieves the conversation history and unaccepted failed turns of a specified custom analysis execution by cursor.
//
// @param request - ListSessionScanMessagesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListSessionScanMessagesResponse
func (client *Client) ListSessionScanMessagesWithContext(ctx context.Context, request *ListSessionScanMessagesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListSessionScanMessagesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.BeforeFailedGenerationId) {
		query["beforeFailedGenerationId"] = request.BeforeFailedGenerationId
	}

	if !dara.IsNil(request.BeforeMessageId) {
		query["beforeMessageId"] = request.BeforeMessageId
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.TaskKey) {
		query["taskKey"] = request.TaskKey
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListSessionScanMessages"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listSessionScanMessages"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListSessionScanMessagesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists the tasks of the current tenant in descending order of update time with pagination and allows filtering by execution mode.
//
// Description:
//
// Lists the tasks of the current tenant in descending order of update time with pagination and allows filtering by execution mode.
//
// @param request - ListSessionScanTasksRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListSessionScanTasksResponse
func (client *Client) ListSessionScanTasksWithContext(ctx context.Context, request *ListSessionScanTasksRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListSessionScanTasksResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.ExecutionMode) {
		query["executionMode"] = request.ExecutionMode
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.PageNumber) {
		query["pageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListSessionScanTasks"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listSessionScanTasks"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListSessionScanTasksResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists the skills visible to the current tenant.
//
// Description:
//
// ## Request description
//
// This API retrieves a list of all skills visible to the current tenant. It supports filtering by digital worker binding relationship, skill source, tags, and keywords, and supports pagination.
//
// ### Request parameters
//
// - **TenantId**: Optional. Common parameter. Passed through to the backend header by the gateway. If not specified, the default tenant of the current caller is used.
//
// - **FilterType**: Optional. The skill filtering dimension. Valid values: `ALL` (all published skills), `BUILTIN` (published built-in skills), `CUSTOM` (published custom skills), and `DRAFT` (drafts, including published skills with unpublished changes). Default value: `ALL`.
//
// - **Tags**: Optional. Filters by tags. A match occurs if any tag in the array is hit.
//
// - **Keyword**: Optional. Performs fuzzy matching by skill name or description.
//
// - **Page**: Optional. The page number. Minimum value: 1. Default value: 1.
//
// - **PageSize**: Optional. The number of entries per page. Valid values: 1 to 100. Default value: 20.
//
// - **OperatingObjectName**: Optional. The name of the digital worker. If specified, filters by binding relationship. Must be used together with BindStatus.
//
// - **BindStatus**: Optional. The binding status. Valid values: `BOUND` (bound) and `UNBOUND` (unbound global skills).
//
// ### Response parameters
//
// The response includes the skill list `items`, the total count `total`, the current page `page`, and the number of entries per page `pageSize`.
//
// @param tmpReq - ListSkillsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListSkillsResponse
func (client *Client) ListSkillsWithContext(ctx context.Context, tmpReq *ListSkillsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListSkillsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListSkillsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Tags) {
		request.TagsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Tags, dara.String("tags"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.BindStatus) {
		body["bindStatus"] = request.BindStatus
	}

	if !dara.IsNil(request.FilterType) {
		body["filterType"] = request.FilterType
	}

	if !dara.IsNil(request.Keyword) {
		body["keyword"] = request.Keyword
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	if !dara.IsNil(request.Page) {
		body["page"] = request.Page
	}

	if !dara.IsNil(request.PageSize) {
		body["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.TagsShrink) {
		body["tags"] = request.TagsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListSkills"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listSkills"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListSkillsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves sources and usage statistics through paged query and paging.
//
// Description:
//
// Performs a paged query with paging to retrieve sources and usage statistics. Returns only the data for the current query purpose without other report sections. For enterprises, only knowledge base super administrators are allowed. For a single workspace, storage management administrators or the SUPER_ADMIN of the current tenant platform are allowed. For all workspaces, only the platform SUPER_ADMIN is allowed. This feature is not available for individual users, and group credentials cannot be used across workspaces. The time refers to the reporting and ingestion time, which is left-closed and right-open, with a maximum span of 366 days. Knowledge bases are filtered based on the current attach. The three API operations do not guarantee the same snapshot across requests.
//
// @param tmpReq - ListSourceUsageStatisticsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListSourceUsageStatisticsResponse
func (client *Client) ListSourceUsageStatisticsWithContext(ctx context.Context, tmpReq *ListSourceUsageStatisticsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListSourceUsageStatisticsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListSourceUsageStatisticsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.KnowledgeBaseIds) {
		request.KnowledgeBaseIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.KnowledgeBaseIds, dara.String("knowledgeBaseIds"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.SourceIds) {
		request.SourceIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.SourceIds, dara.String("sourceIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.EndTime) {
		body["endTime"] = request.EndTime
	}

	if !dara.IsNil(request.EventType) {
		body["eventType"] = request.EventType
	}

	if !dara.IsNil(request.KnowledgeBaseIdsShrink) {
		body["knowledgeBaseIds"] = request.KnowledgeBaseIdsShrink
	}

	if !dara.IsNil(request.Page) {
		body["page"] = request.Page
	}

	if !dara.IsNil(request.PageSize) {
		body["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ScopeType) {
		body["scopeType"] = request.ScopeType
	}

	if !dara.IsNil(request.SortBy) {
		body["sortBy"] = request.SortBy
	}

	if !dara.IsNil(request.SortOrder) {
		body["sortOrder"] = request.SortOrder
	}

	if !dara.IsNil(request.SourceIdsShrink) {
		body["sourceIds"] = request.SourceIdsShrink
	}

	if !dara.IsNil(request.SourceName) {
		body["sourceName"] = request.SourceName
	}

	if !dara.IsNil(request.StartTime) {
		body["startTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListSourceUsageStatistics"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listSourceUsageStatistics"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListSourceUsageStatisticsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of knowledge bases.
//
// Description:
//
// ## Request description
//
// - This API performs a paged query of folder contents and resources in an enterprise knowledge base with paging support.
//
// - It supports filtering and sorting by multiple parameters, such as directoryId, page, pageSize, sortField, and sortOrder.
//
// - The sourceTypes parameter allows you to filter by resource type. Separate multiple types with commas.
//
// - If directoryId is not provided or is set to root, the root folder list of the knowledge base is queried by default.
//
// - The default sorting field is name, and the default sorting order is ascending (asc).
//
// @param request - ListTenantDirectoryRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListTenantDirectoryResponse
func (client *Client) ListTenantDirectoryWithContext(ctx context.Context, request *ListTenantDirectoryRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListTenantDirectoryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.Page) {
		body["page"] = request.Page
	}

	if !dara.IsNil(request.PageSize) {
		body["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SortField) {
		body["sortField"] = request.SortField
	}

	if !dara.IsNil(request.SortOrder) {
		body["sortOrder"] = request.SortOrder
	}

	if !dara.IsNil(request.SourceTypes) {
		body["sourceTypes"] = request.SourceTypes
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListTenantDirectory"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listTenantDirectory"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListTenantDirectoryResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paging query for the to-do list.
//
// Description:
//
// Performs a paging query for the to-do list of the current user. Filters within a group use union, and filters across groups use intersection. If no filters are specified, all items are returned.
//
// @param tmpReq - ListTodosRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListTodosResponse
func (client *Client) ListTodosWithContext(ctx context.Context, tmpReq *ListTodosRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListTodosResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListTodosShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Priorities) {
		request.PrioritiesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Priorities, dara.String("priorities"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.ReadStatus) {
		request.ReadStatusShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ReadStatus, dara.String("readStatus"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.SourceTypes) {
		request.SourceTypesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.SourceTypes, dara.String("sourceTypes"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Statuses) {
		request.StatusesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Statuses, dara.String("statuses"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.Keyword) {
		body["keyword"] = request.Keyword
	}

	if !dara.IsNil(request.MaxResults) {
		body["maxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["nextToken"] = request.NextToken
	}

	if !dara.IsNil(request.Page) {
		body["page"] = request.Page
	}

	if !dara.IsNil(request.PageSize) {
		body["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.PrioritiesShrink) {
		body["priorities"] = request.PrioritiesShrink
	}

	if !dara.IsNil(request.ReadStatusShrink) {
		body["readStatus"] = request.ReadStatusShrink
	}

	if !dara.IsNil(request.SortBy) {
		body["sortBy"] = request.SortBy
	}

	if !dara.IsNil(request.SourceTypesShrink) {
		body["sourceTypes"] = request.SourceTypesShrink
	}

	if !dara.IsNil(request.StatusesShrink) {
		body["statuses"] = request.StatusesShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListTodos"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listTodos"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListTodosResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the multi-level user group tree of the current tenant.
//
// Description:
//
// ## Request description
//
// This operation queries the complete user group hierarchy for a specified tenant, including the basic information of each user group and the list of its direct child user groups. You can use the `tenantId` parameter to specify the ID of the tenant that you want to query. If you do not specify this parameter, the tenant ID of the caller is used by default.
//
// ### Considerations
//
// - This operation returns only the number of direct members and the number of direct child user groups. It does not include information about indirect members or child groups.
//
// - The external synchronization status field is empty when data is normal. It is populated only when data is out of sync between an external system, such as WeCom, and the internal system.
//
// @param request - ListUserGroupsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListUserGroupsResponse
func (client *Client) ListUserGroupsWithContext(ctx context.Context, request *ListUserGroupsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListUserGroupsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListUserGroups"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listUserGroups"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListUserGroupsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the knowledge base directory content visible to the current OpenAPI user.
//
// Description:
//
// ## Request description
//
// - This operation returns the subdirectories and READY resources of a specified directory based on the frontend criteria of the enterprise knowledge base.
//
// - The user identity and directory visibility scope are derived from the OpenAPI authentication context.
//
// - If sourceTypes is specified, only resources are returned. The keyword parameter only searches the current directory level.
//
// @param request - ListUserVisibleKnowledgeBaseContentsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListUserVisibleKnowledgeBaseContentsResponse
func (client *Client) ListUserVisibleKnowledgeBaseContentsWithContext(ctx context.Context, request *ListUserVisibleKnowledgeBaseContentsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListUserVisibleKnowledgeBaseContentsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.Keyword) {
		body["keyword"] = request.Keyword
	}

	if !dara.IsNil(request.Page) {
		body["page"] = request.Page
	}

	if !dara.IsNil(request.PageSize) {
		body["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SortField) {
		body["sortField"] = request.SortField
	}

	if !dara.IsNil(request.SortOrder) {
		body["sortOrder"] = request.SortOrder
	}

	if !dara.IsNil(request.SourceTypes) {
		body["sourceTypes"] = request.SourceTypes
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListUserVisibleKnowledgeBaseContents"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listUserVisibleKnowledgeBaseContents"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListUserVisibleKnowledgeBaseContentsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of enterprise knowledge bases visible to the current OpenAPI user.
//
// Description:
//
// ## Request description
//
// - This operation queries the visible enterprise knowledge bases for the platform user mapped by the OpenAPI authentication identity.
//
// - Both the tenant and user identities are determined by the authentication context. Callers cannot expand the visibility scope through business parameters.
//
// - `tenantId` is an optional common parameter. `keyword` can be used to filter by knowledge base name or description.
//
// @param request - ListUserVisibleKnowledgeBasesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListUserVisibleKnowledgeBasesResponse
func (client *Client) ListUserVisibleKnowledgeBasesWithContext(ctx context.Context, request *ListUserVisibleKnowledgeBasesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListUserVisibleKnowledgeBasesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Keyword) {
		body["keyword"] = request.Keyword
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListUserVisibleKnowledgeBases"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listUserVisibleKnowledgeBases"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListUserVisibleKnowledgeBasesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paging query for the list of tenant members.
//
// Description:
//
// Performs a paging query for the list of tenant members by using OpenAPI.
//
//	Business orchestration:
//
//	1. Parse filter conditions (roleCodes → role_ids).
//
//	2. Invoke UserTenantMappingRepository.query_paged_tenant_members to perform a paging query.
//
//	3. Convert role_id in the result to roleCode and assemble the response.
//
//	Error codes:
//
//	- Throws a fault when the roleCode parameter is invalid.
//
// @param tmpReq - ListUsersRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListUsersResponse
func (client *Client) ListUsersWithContext(ctx context.Context, tmpReq *ListUsersRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListUsersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListUsersShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.AccountIds) {
		request.AccountIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.AccountIds, dara.String("accountIds"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.RoleCodes) {
		request.RoleCodesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.RoleCodes, dara.String("roleCodes"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AccountIdsShrink) {
		body["accountIds"] = request.AccountIdsShrink
	}

	if !dara.IsNil(request.IsActive) {
		body["isActive"] = request.IsActive
	}

	if !dara.IsNil(request.Keyword) {
		body["keyword"] = request.Keyword
	}

	if !dara.IsNil(request.Page) {
		body["page"] = request.Page
	}

	if !dara.IsNil(request.PageSize) {
		body["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RoleCodesShrink) {
		body["roleCodes"] = request.RoleCodesShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListUsers"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listUsers"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListUsersResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the subdirectories and resources under a specified knowledge base directory visible to a digital employee.
//
// Description:
//
// ## Request description
//
// - This operation queries all subdirectories and resources under a specified knowledge base directory for a specific digital employee.
//
// - The user must have the USE permission on the target digital employee, and the digital employee must have access to the directory and its subdirectories specified in the request.
//
// - You must provide the digital employee name (operatingObjectName) and the ID of the directory to query (directoryId) in the request. Other parameters such as pagination information and sorting methods are optional.
//
// - The response includes a list of subdirectories and resources under the directory, and supports pagination by page number.
//
// - The sourceStatus field is fixed to filter resources in the READY state.
//
// - For security purposes, tenant_id and user_id are obtained only from the authenticated identity. Even if the caller passes them in the request body, they are ignored.
//
// @param tmpReq - ListVisibleKnowledgeBaseContentsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListVisibleKnowledgeBaseContentsResponse
func (client *Client) ListVisibleKnowledgeBaseContentsWithContext(ctx context.Context, tmpReq *ListVisibleKnowledgeBaseContentsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListVisibleKnowledgeBaseContentsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListVisibleKnowledgeBaseContentsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.SourceTypes) {
		request.SourceTypesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.SourceTypes, dara.String("sourceTypes"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	if !dara.IsNil(request.Page) {
		body["page"] = request.Page
	}

	if !dara.IsNil(request.PageSize) {
		body["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SortField) {
		body["sortField"] = request.SortField
	}

	if !dara.IsNil(request.SortOrder) {
		body["sortOrder"] = request.SortOrder
	}

	if !dara.IsNil(request.SourceTypesShrink) {
		body["sourceTypes"] = request.SourceTypesShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListVisibleKnowledgeBaseContents"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listVisibleKnowledgeBaseContents"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListVisibleKnowledgeBaseContentsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the top-level directories of the enterprise knowledge base accessible to a digital employee.
//
// Description:
//
// ## Request description
//
// - This API operation retrieves the list of top-level directories in the knowledge base that are visible to a specified digital employee (operation object) within the enterprise.
//
// @param request - ListVisibleKnowledgeBasesRequest
//
// @param headers - ListVisibleKnowledgeBasesHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListVisibleKnowledgeBasesResponse
func (client *Client) ListVisibleKnowledgeBasesWithContext(ctx context.Context, request *ListVisibleKnowledgeBasesRequest, headers *ListVisibleKnowledgeBasesHeaders, runtime *dara.RuntimeOptions) (_result *ListVisibleKnowledgeBasesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.RequestId) {
		realHeaders["requestId"] = dara.String(dara.ToString(dara.StringValue(headers.RequestId)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListVisibleKnowledgeBases"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listVisibleKnowledgeBases"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListVisibleKnowledgeBasesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists all historical artifacts of a work item that authorized members can access.
//
// Description:
//
// Lists all historical artifacts of a work item that authorized members can access.
//
// @param request - ListWorkItemArtifactsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListWorkItemArtifactsResponse
func (client *Client) ListWorkItemArtifactsWithContext(ctx context.Context, request *ListWorkItemArtifactsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListWorkItemArtifactsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.WorkItemId) {
		body["workItemId"] = request.WorkItemId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListWorkItemArtifacts"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listWorkItemArtifacts"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListWorkItemArtifactsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists work items visible to valid members in the current workspace with pagination. Supports both page/pageSize and nextToken/maxResults parameters, with token-based pagination taking precedence.
//
// Description:
//
// Lists work items visible to valid members in the current workspace with pagination. Supports both page/pageSize and nextToken/maxResults parameters, with token-based pagination taking precedence.
//
// @param tmpReq - ListWorkItemsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListWorkItemsResponse
func (client *Client) ListWorkItemsWithContext(ctx context.Context, tmpReq *ListWorkItemsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListWorkItemsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListWorkItemsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.BusinessStatuses) {
		request.BusinessStatusesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.BusinessStatuses, dara.String("businessStatuses"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.ItemTypes) {
		request.ItemTypesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ItemTypes, dara.String("itemTypes"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Priorities) {
		request.PrioritiesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Priorities, dara.String("priorities"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.BusinessStatusesShrink) {
		body["businessStatuses"] = request.BusinessStatusesShrink
	}

	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.ItemTypesShrink) {
		body["itemTypes"] = request.ItemTypesShrink
	}

	if !dara.IsNil(request.Keyword) {
		body["keyword"] = request.Keyword
	}

	if !dara.IsNil(request.MaxResults) {
		body["maxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["nextToken"] = request.NextToken
	}

	if !dara.IsNil(request.Page) {
		body["page"] = request.Page
	}

	if !dara.IsNil(request.PageSize) {
		body["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.PrioritiesShrink) {
		body["priorities"] = request.PrioritiesShrink
	}

	if !dara.IsNil(request.Scope) {
		body["scope"] = request.Scope
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListWorkItems"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listWorkItems"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListWorkItemsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paged query of workflow instances visible to the current invoker in a specified collaboration space, and supports paging, filtering by status, external requirement ID, initiator, keyword, and sorting conditions.
//
// Description:
//
// Reuses the detail projection to avoid mixing the work item list with the instance status.
//
// @param request - ListWorkflowInstancesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListWorkflowInstancesResponse
func (client *Client) ListWorkflowInstancesWithContext(ctx context.Context, request *ListWorkflowInstancesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListWorkflowInstancesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.BusinessId) {
		body["businessId"] = request.BusinessId
	}

	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.Initiator) {
		body["initiator"] = request.Initiator
	}

	if !dara.IsNil(request.Keyword) {
		body["keyword"] = request.Keyword
	}

	if !dara.IsNil(request.Page) {
		body["page"] = request.Page
	}

	if !dara.IsNil(request.PageSize) {
		body["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SortBy) {
		body["sortBy"] = request.SortBy
	}

	if !dara.IsNil(request.SortOrder) {
		body["sortOrder"] = request.SortOrder
	}

	if !dara.IsNil(request.Status) {
		body["status"] = request.Status
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListWorkflowInstances"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listWorkflowInstances"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListWorkflowInstancesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of workflow template versions.
//
// Description:
//
// Queries all versions of a workflow template for valid members. Returns draft and submitted versions in descending order of version number, and marks the unique effective version.
//
// @param request - ListWorkflowTemplateVersionsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListWorkflowTemplateVersionsResponse
func (client *Client) ListWorkflowTemplateVersionsWithContext(ctx context.Context, request *ListWorkflowTemplateVersionsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListWorkflowTemplateVersionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.TemplateId) {
		body["templateId"] = request.TemplateId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListWorkflowTemplateVersions"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listWorkflowTemplateVersions"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListWorkflowTemplateVersionsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists valid templates in the current collaboration space with pagination. Both page/pageSize and nextToken/maxResults are supported, and tokens take precedence.
//
// Description:
//
// Searches for valid templates in the current collaboration workspace with pagination for valid members. Both page/pageSize and nextToken/maxResults are supported, but the token takes precedence.
//
// @param request - ListWorkflowTemplatesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListWorkflowTemplatesResponse
func (client *Client) ListWorkflowTemplatesWithContext(ctx context.Context, request *ListWorkflowTemplatesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListWorkflowTemplatesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.Keyword) {
		body["keyword"] = request.Keyword
	}

	if !dara.IsNil(request.MaxResults) {
		body["maxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["nextToken"] = request.NextToken
	}

	if !dara.IsNil(request.Page) {
		body["page"] = request.Page
	}

	if !dara.IsNil(request.PageSize) {
		body["pageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListWorkflowTemplates"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/listWorkflowTemplates"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListWorkflowTemplatesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Marks to-do items as read.
//
// Description:
//
// Marks to-do items as read for the current user. The markAllRead parameter takes precedence over todoIds. If both are empty, no error is returned.
//
// @param tmpReq - MarkTodosReadRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return MarkTodosReadResponse
func (client *Client) MarkTodosReadWithContext(ctx context.Context, tmpReq *MarkTodosReadRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *MarkTodosReadResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &MarkTodosReadShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.TodoIds) {
		request.TodoIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TodoIds, dara.String("todoIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.MarkAllRead) {
		body["markAllRead"] = request.MarkAllRead
	}

	if !dara.IsNil(request.TodoIdsShrink) {
		body["todoIds"] = request.TodoIdsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("MarkTodosRead"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/markTodosRead"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &MarkTodosReadResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Moves a resource in a collaboration workspace.
//
// Description:
//
// Only active members who created the resource or storage management administrators can shift a resource within the physical folder tree of the same workspace. The source and target must be valid and distinct folder IDs, and the resource must reside in the source folder. Referenced resources are read-only. The sourceId is preserved and not re-parsed. A successful local attach does not guarantee downstream path synchronization. Duplicate requests may report that the resource is not in the source folder. Query the location first.
//
// @param request - MoveGroupResourceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return MoveGroupResourceResponse
func (client *Client) MoveGroupResourceWithContext(ctx context.Context, request *MoveGroupResourceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *MoveGroupResourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.GroupId) {
		body["groupId"] = request.GroupId
	}

	if !dara.IsNil(request.SourceDirectoryId) {
		body["sourceDirectoryId"] = request.SourceDirectoryId
	}

	if !dara.IsNil(request.SourceId) {
		body["sourceId"] = request.SourceId
	}

	if !dara.IsNil(request.TargetDirectoryId) {
		body["targetDirectoryId"] = request.TargetDirectoryId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("MoveGroupResource"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/moveGroupResource"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &MoveGroupResourceResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Moves a specified resource between directories in an enterprise knowledge base. Management permissions are required.
//
// Description:
//
// ## Request description
//
// - **Authentication process**:
//
//  1. Basic authentication is handled uniformly by the root router (`request.state.openapi_identity`).
//
//  2. This handler verifies the `DEVELOPMENT_KB_MANAGE` feature permission.
//
// - **Operation steps**:
//
//  1. Check that the source directory and target directory are not the same.
//
//  2. Confirm that the target directory exists.
//
//  3. Verify that the resource to be moved is actually located in the source directory.
//
//  4. Update the directory binding relationship of the resource.
//
//  5. Make a best-effort attempt to update `source.settings["knowledge_id"]` to the target knowledge base ID.
//
//  6. Make a best-effort attempt to notify DocumentAgent to synchronize `knowledge_id` and `update_time`.
//
// - **Security constraints**:
//
//   - `tenant_id` and `user_id` must come from the authenticated identity.
//
//   - The caller must have KB management permissions.
//
// @param request - MoveKnowledgeBaseResourceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return MoveKnowledgeBaseResourceResponse
func (client *Client) MoveKnowledgeBaseResourceWithContext(ctx context.Context, request *MoveKnowledgeBaseResourceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *MoveKnowledgeBaseResourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.KnowledgeId) {
		body["knowledgeId"] = request.KnowledgeId
	}

	if !dara.IsNil(request.SourceDirectoryId) {
		body["sourceDirectoryId"] = request.SourceDirectoryId
	}

	if !dara.IsNil(request.SourceId) {
		body["sourceId"] = request.SourceId
	}

	if !dara.IsNil(request.TargetDirectoryId) {
		body["targetDirectoryId"] = request.TargetDirectoryId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("MoveKnowledgeBaseResource"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/moveKnowledgeBaseResource"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &MoveKnowledgeBaseResourceResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Moves a specified resource between the personal directories of a user.
//
// Description:
//
// ## Request description
//
// - **The source directory and the destination directory cannot be the same**. Otherwise, the `ERR.Robject.UserDirectory.InvalidOperation` error is returned.
//
// - **The destination directory must exist**. Otherwise, the `ERR.Robject.UserDirectory.DirectoryNotFound` error is returned.
//
// - **The resource to be moved must exist in the source directory**. Otherwise, the `ERR.Robject.UserDirectory.ResourceNotInDirectory` error is returned.
//
// - After the resource is moved, the system attempts to notify DocumentAgent to update the new path (source_path) of the resource. This step is best-effort. Even if it fails, the overall success status of the operation is not affected, and only an error log is recorded.
//
// - For security purposes, the value of tenant_id can only be obtained from the authenticated identity information.
//
// @param request - MoveResourceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return MoveResourceResponse
func (client *Client) MoveResourceWithContext(ctx context.Context, request *MoveResourceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *MoveResourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.SourceDirectoryId) {
		body["sourceDirectoryId"] = request.SourceDirectoryId
	}

	if !dara.IsNil(request.SourceId) {
		body["sourceId"] = request.SourceId
	}

	if !dara.IsNil(request.TargetDirectoryId) {
		body["targetDirectoryId"] = request.TargetDirectoryId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("MoveResource"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/moveResource"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &MoveResourceResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Takes service notices offline.
//
// Description:
//
// ## Request description
//
// Takes a platform announcement offline idempotently based on the announcement ID. Returns `changed=true` when a PUBLISHED announcement is taken offline for the first time. Returns `changed=false` if the announcement is already offline or expired.
//
// The calling identity must belong to the system O&M tenant and have announcement management permissions.
//
// @param request - OfflineAnnouncementRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return OfflineAnnouncementResponse
func (client *Client) OfflineAnnouncementWithContext(ctx context.Context, request *OfflineAnnouncementRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *OfflineAnnouncementResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AnnouncementId) {
		body["announcementId"] = request.AnnouncementId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("OfflineAnnouncement"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/offlineAnnouncement"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &OfflineAnnouncementResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Pauses the entire workflow bound to a work item by an active member.
//
// Description:
//
// Pauses the entire workflow bound to a work item by an active member.
//
// @param request - PauseWorkItemRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return PauseWorkItemResponse
func (client *Client) PauseWorkItemWithContext(ctx context.Context, request *PauseWorkItemRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *PauseWorkItemResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.WorkItemId) {
		body["workItemId"] = request.WorkItemId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("PauseWorkItem"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/pauseWorkItem"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &PauseWorkItemResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Previews materials in a collaboration workspace.
//
// Description:
//
// Valid members can preview physical or referenced materials in a specified workspace. Read access is denied for cross-workspace, unreferenced, or invisible materials.
//
// @param request - PreviewGroupSourceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return PreviewGroupSourceResponse
func (client *Client) PreviewGroupSourceWithContext(ctx context.Context, request *PreviewGroupSourceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *PreviewGroupSourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.GroupId) {
		body["groupId"] = request.GroupId
	}

	if !dara.IsNil(request.SourceId) {
		body["sourceId"] = request.SourceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("PreviewGroupSource"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/previewGroupSource"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &PreviewGroupSourceResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Previews the content of a specified knowledge item in an enterprise knowledge base.
//
// Description:
//
// ## Request description
//
// - This operation previews the content of a specified knowledge item in an enterprise knowledge base.
//
// - You must have the `DEVELOPMENT_KB_VIEW` feature permission to call this API operation.
//
// - `sourceId` is a required parameter used to identify the knowledge item to preview.
//
// - The optional `tenantId` parameter allows you to specify a tenant ID. If not provided, the default tenant ID of the caller is used.
//
// - Multiple preview types are supported, including but not limited to images, audio, video, and text.
//
// @param request - PreviewKnowledgeBaseSourceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return PreviewKnowledgeBaseSourceResponse
func (client *Client) PreviewKnowledgeBaseSourceWithContext(ctx context.Context, request *PreviewKnowledgeBaseSourceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *PreviewKnowledgeBaseSourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.SourceId) {
		body["sourceId"] = request.SourceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("PreviewKnowledgeBaseSource"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/previewKnowledgeBaseSource"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &PreviewKnowledgeBaseSourceResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Previews output files or non-file outputs.
//
// Description:
//
// Previews the outputs that the current calling user has permission to access based on the output item ID. This operation supports managed versions, archived history, unversioned history, and non-file outputs such as emails and slide decks. If a short-term preview or download URL is returned, you must call this operation again after the URL expires.
//
// @param request - PreviewOutputFileRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return PreviewOutputFileResponse
func (client *Client) PreviewOutputFileWithContext(ctx context.Context, request *PreviewOutputFileRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *PreviewOutputFileResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.OutputItemId) {
		body["outputItemId"] = request.OutputItemId
	}

	if !dara.IsNil(request.VersionId) {
		body["versionId"] = request.VersionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("PreviewOutputFile"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/previewOutputFile"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &PreviewOutputFileResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Previews specified knowledge content in a user\\"s personal directory.
//
// Description:
//
// ## Request description
//
// - This operation allows users to preview only resources in their own personal directory.
//
// - The authentication process includes basic authentication and data source ownership verification to ensure that requesters can access only the knowledge in their personal directory.
//
// - You must provide the unique identifier of the knowledge, sourceId, in the request. The system queries and returns the corresponding preview information based on this ID and the tenant information of the user.
//
// - Multiple preview types are supported, such as images, audio, and video. The system returns the corresponding preview URL or direct content display based on the type.
//
// @param request - PreviewPersonalSourceRequest
//
// @param headers - PreviewPersonalSourceHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return PreviewPersonalSourceResponse
func (client *Client) PreviewPersonalSourceWithContext(ctx context.Context, request *PreviewPersonalSourceRequest, headers *PreviewPersonalSourceHeaders, runtime *dara.RuntimeOptions) (_result *PreviewPersonalSourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.SourceId) {
		body["sourceId"] = request.SourceId
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.RequestId) {
		realHeaders["requestId"] = dara.String(dara.ToString(dara.StringValue(headers.RequestId)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("PreviewPersonalSource"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/previewPersonalSource"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &PreviewPersonalSourceResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paged query on primary object data by operating object name, supporting paging, filtering, and search.
//
// Description:
//
// ## Request description
//
// - This API is used to perform a paged query for related primary object data with paging based on a given operating object name (such as customer_1).
//
// - Supports searching by keyword and allows you to configure the Settings for whether to return only objects marked as favorites.
//
// - You can use complex filter conditions to further filter the results, including but not limited to logical operators such as equal to, not equal to, greater than, and less than.
//
// - If the primary object type is not configured, an empty result set is returned.
//
// - The data included in the request undergoes authentication and filtering to ensure security and accuracy.
//
// @param request - QueryPrimaryObjectDataRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryPrimaryObjectDataResponse
func (client *Client) QueryPrimaryObjectDataWithContext(ctx context.Context, request *QueryPrimaryObjectDataRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *QueryPrimaryObjectDataResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Keyword) {
		body["keyword"] = request.Keyword
	}

	if !dara.IsNil(request.OnlyFavorites) {
		body["onlyFavorites"] = request.OnlyFavorites
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	if !dara.IsNil(request.Page) {
		body["page"] = request.Page
	}

	if !dara.IsNil(request.PageSize) {
		body["pageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryPrimaryObjectData"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/queryPrimaryObjectData"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryPrimaryObjectDataResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the semantic knowledge related to user queries.
//
// Description:
//
// Exposes only the schema_knowledge semantic recall capability of smart-query. The CLI maps to “winnexo semantic query“. The “tenantId“ is passed as a common parameter, and the “userId“ is read only from the token identity. Overriding it in the request body is prohibited. The service validates the ownership of “graphName + agentName“, the active graph, the agent enablement status, and the USE permissions of the current user. If an agent with the same name exists across graphs, the operation fails and closes, and then “outputs=[schema_knowledge]“ is fixed.
//
// @param request - QuerySemanticKnowledgeRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QuerySemanticKnowledgeResponse
func (client *Client) QuerySemanticKnowledgeWithContext(ctx context.Context, request *QuerySemanticKnowledgeRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *QuerySemanticKnowledgeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AgentName) {
		body["agentName"] = request.AgentName
	}

	if !dara.IsNil(request.GraphName) {
		body["graphName"] = request.GraphName
	}

	if !dara.IsNil(request.Query) {
		body["query"] = request.Query
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QuerySemanticKnowledge"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/querySemanticKnowledge"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QuerySemanticKnowledgeResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the overview of source retrieval and usage.
//
// Description:
//
// Queries the overview of source retrieve and usage. Returns only the data for the current query purpose without other report sections. For enterprises, only knowledge base super administrators are allowed. For a single workspace, storage management administrators or the SUPER_ADMIN of the current tenant platform are allowed. For all workspaces, only the platform SUPER_ADMIN is allowed. This feature is not available for individual users, and group credentials cannot be used across workspaces. The time range is based on the reporting and ingestion time, which is left-closed and right-open, with a maximum span of 366 days. Knowledge bases are filtered based on the current attach. The three APIs do not guarantee the same snapshot across requests.
//
// @param tmpReq - QuerySourceUsageSummaryRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QuerySourceUsageSummaryResponse
func (client *Client) QuerySourceUsageSummaryWithContext(ctx context.Context, tmpReq *QuerySourceUsageSummaryRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *QuerySourceUsageSummaryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &QuerySourceUsageSummaryShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.KnowledgeBaseIds) {
		request.KnowledgeBaseIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.KnowledgeBaseIds, dara.String("knowledgeBaseIds"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.SourceIds) {
		request.SourceIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.SourceIds, dara.String("sourceIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.EndTime) {
		body["endTime"] = request.EndTime
	}

	if !dara.IsNil(request.EventType) {
		body["eventType"] = request.EventType
	}

	if !dara.IsNil(request.KnowledgeBaseIdsShrink) {
		body["knowledgeBaseIds"] = request.KnowledgeBaseIdsShrink
	}

	if !dara.IsNil(request.ScopeType) {
		body["scopeType"] = request.ScopeType
	}

	if !dara.IsNil(request.SourceIdsShrink) {
		body["sourceIds"] = request.SourceIdsShrink
	}

	if !dara.IsNil(request.SourceName) {
		body["sourceName"] = request.SourceName
	}

	if !dara.IsNil(request.StartTime) {
		body["startTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QuerySourceUsageSummary"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/querySourceUsageSummary"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QuerySourceUsageSummaryResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the retrieval and usage trends of sources over time.
//
// Description:
//
// Queries the source retrieve and usage time trends. Returns only the data for the current query purpose without attaching other report sections. For enterprises, only knowledge base super administrators are allowed. For a single workspace, storage management administrators or the SUPER_ADMIN of the current tenant platform are allowed. For all workspaces, only the platform SUPER_ADMIN is allowed. This feature is not available for individual users, and group credentials cannot be used across workspaces. The time refers to the reported ingestion time, which is left-closed and right-open, with a maximum span of 366 days. Knowledge bases are filtered based on current bindings. The three APIs do not guarantee the same snapshot across requests.
//
// @param tmpReq - QuerySourceUsageTrendRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QuerySourceUsageTrendResponse
func (client *Client) QuerySourceUsageTrendWithContext(ctx context.Context, tmpReq *QuerySourceUsageTrendRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *QuerySourceUsageTrendResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &QuerySourceUsageTrendShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.KnowledgeBaseIds) {
		request.KnowledgeBaseIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.KnowledgeBaseIds, dara.String("knowledgeBaseIds"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.SourceIds) {
		request.SourceIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.SourceIds, dara.String("sourceIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.EndTime) {
		body["endTime"] = request.EndTime
	}

	if !dara.IsNil(request.EventType) {
		body["eventType"] = request.EventType
	}

	if !dara.IsNil(request.Granularity) {
		body["granularity"] = request.Granularity
	}

	if !dara.IsNil(request.KnowledgeBaseIdsShrink) {
		body["knowledgeBaseIds"] = request.KnowledgeBaseIdsShrink
	}

	if !dara.IsNil(request.ScopeType) {
		body["scopeType"] = request.ScopeType
	}

	if !dara.IsNil(request.SourceIdsShrink) {
		body["sourceIds"] = request.SourceIdsShrink
	}

	if !dara.IsNil(request.SourceName) {
		body["sourceName"] = request.SourceName
	}

	if !dara.IsNil(request.StartTime) {
		body["startTime"] = request.StartTime
	}

	if !dara.IsNil(request.TimeZone) {
		body["timeZone"] = request.TimeZone
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QuerySourceUsageTrend"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/querySourceUsageTrend"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QuerySourceUsageTrendResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the organization synchronization results.
//
// Description:
//
// Queries the execution status and results of an organization synchronization task based on the task ID.
//
//	Task status transitions: PENDING → RUNNING → COMPLETED / FAILED / TIMEOUT / CANCELED.
//
//	Recommended client polling interval: 3 to 5 seconds.
//
// @param request - QuerySyncResultRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QuerySyncResultResponse
func (client *Client) QuerySyncResultWithContext(ctx context.Context, request *QuerySyncResultRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *QuerySyncResultResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.TaskId) {
		body["taskId"] = request.TaskId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QuerySyncResult"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/querySyncResult"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QuerySyncResultResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the grouped view of the work item feed for valid members by using server-side cursor pagination.
//
// Description:
//
// Queries the grouped view of the work item feed for valid members by using server-side cursor pagination.
//
// @param tmpReq - QueryWorkItemFeedRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryWorkItemFeedResponse
func (client *Client) QueryWorkItemFeedWithContext(ctx context.Context, tmpReq *QueryWorkItemFeedRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *QueryWorkItemFeedResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &QueryWorkItemFeedShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.BusinessStatuses) {
		request.BusinessStatusesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.BusinessStatuses, dara.String("businessStatuses"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.ItemTypes) {
		request.ItemTypesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ItemTypes, dara.String("itemTypes"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Priorities) {
		request.PrioritiesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Priorities, dara.String("priorities"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.BusinessStatusesShrink) {
		body["businessStatuses"] = request.BusinessStatusesShrink
	}

	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.Cursor) {
		body["cursor"] = request.Cursor
	}

	if !dara.IsNil(request.ItemTypesShrink) {
		body["itemTypes"] = request.ItemTypesShrink
	}

	if !dara.IsNil(request.Keyword) {
		body["keyword"] = request.Keyword
	}

	if !dara.IsNil(request.PageSize) {
		body["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.PrioritiesShrink) {
		body["priorities"] = request.PrioritiesShrink
	}

	if !dara.IsNil(request.Scope) {
		body["scope"] = request.Scope
	}

	if !dara.IsNil(request.SourceTaskId) {
		body["sourceTaskId"] = request.SourceTaskId
	}

	if !dara.IsNil(request.View) {
		body["view"] = request.View
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryWorkItemFeed"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/queryWorkItemFeed"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryWorkItemFeedResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Generates next-step recommendations for a session.
//
// Description:
//
// ## Request description
//
// Invokes an LLM to generate 0 to 3 next-step recommendations, such as follow-up questions or recommended skills to execute, based on the most recent N messages in a session and the skills attached to the agent.
//
// - `sessionId`: The session ID. This parameter is required. You can only specify a session that the current authentication user has permissions to access.
//
// - `recentMessageCount`: The number of recent messages used to assemble the contextual information. Valid values: 1 to 30. Default value: 10, which is approximately 5 rounds of user and assistant conversations.
//
// - `customPrompt`: The custom recommendation instruction, which can be up to 10,000 characters in length. This instruction is injected into the default recommendation template before the output format constraints. The output is still subject to the JSON format and type constraints of the template.
//
// - `outputType`: The output type filter. Valid values: followUpOnly for follow-up recommendations only (default), skillOnly for skill recommendations only, and both for generating both types.
//
// Unlike internal endpoints, OpenAPI API calls are not restricted by the next-step recommendation toggle in user personal settings and always execute recommendation generation.
//
// @param request - RecommendNextActionsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RecommendNextActionsResponse
func (client *Client) RecommendNextActionsWithContext(ctx context.Context, request *RecommendNextActionsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *RecommendNextActionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CustomPrompt) {
		body["customPrompt"] = request.CustomPrompt
	}

	if !dara.IsNil(request.OutputType) {
		body["outputType"] = request.OutputType
	}

	if !dara.IsNil(request.RecentMessageCount) {
		body["recentMessageCount"] = request.RecentMessageCount
	}

	if !dara.IsNil(request.SessionId) {
		body["sessionId"] = request.SessionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RecommendNextActions"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/recommendNextActions"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RecommendNextActionsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Registers permissions for in-app resources in batches.
//
// Description:
//
// Checks the MANAGE permissions for all applications and then performs an atomic batch registration.
//
// @param tmpReq - RegisterAppResourcePermissionsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RegisterAppResourcePermissionsResponse
func (client *Client) RegisterAppResourcePermissionsWithContext(ctx context.Context, tmpReq *RegisterAppResourcePermissionsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *RegisterAppResourcePermissionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &RegisterAppResourcePermissionsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Items) {
		request.ItemsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Items, dara.String("items"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ItemsShrink) {
		body["items"] = request.ItemsShrink
	}

	if !dara.IsNil(request.ResourceTenantId) {
		body["resourceTenantId"] = request.ResourceTenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RegisterAppResourcePermissions"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/registerAppResourcePermissions"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RegisterAppResourcePermissionsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Incrementally dissociates digital employees from the current workspace. The workspace must retain at least one employee. If a business scope is configured, the workspace must also retain employees that match the scope graph.
//
// Description:
//
// Removes the bindings of digital employees in the workspace and retains the graph employees required by the configured business scope.
//
// @param tmpReq - RemoveCollaborationGroupAgentsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RemoveCollaborationGroupAgentsResponse
func (client *Client) RemoveCollaborationGroupAgentsWithContext(ctx context.Context, tmpReq *RemoveCollaborationGroupAgentsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *RemoveCollaborationGroupAgentsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &RemoveCollaborationGroupAgentsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.AgentNames) {
		request.AgentNamesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.AgentNames, dara.String("agentNames"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AgentNamesShrink) {
		body["agentNames"] = request.AgentNamesShrink
	}

	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RemoveCollaborationGroupAgents"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/removeCollaborationGroupAgents"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RemoveCollaborationGroupAgentsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Removes specified human members from a workspace and clears their associations within the workspace. Primary administrators and the caller are protected. If the list includes a protected member, the entire batch is rejected.
//
// Description:
//
// Removes human members in batches. Primary administrators and the caller are protected.
//
// @param tmpReq - RemoveCollaborationGroupMembersRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RemoveCollaborationGroupMembersResponse
func (client *Client) RemoveCollaborationGroupMembersWithContext(ctx context.Context, tmpReq *RemoveCollaborationGroupMembersRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *RemoveCollaborationGroupMembersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &RemoveCollaborationGroupMembersShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.MemberUserIds) {
		request.MemberUserIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.MemberUserIds, dara.String("memberUserIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.MemberUserIdsShrink) {
		body["memberUserIds"] = request.MemberUserIdsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RemoveCollaborationGroupMembers"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/removeCollaborationGroupMembers"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RemoveCollaborationGroupMembersResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Removes a user from a tenant.
//
// Description:
//
// Removes a user from a tenant through OpenAPI.
//
//	Business orchestration:
//
//	1. Obtain the tenant_id from the identity.
//
//	2. Call delete_user_from_tenant (which includes built-in protection for the last super administrator).
//
//	3. Return a success response.
//
//	This operation performs the following actions:
//
//	- Removes all role associations of the user within the tenant.
//
//	- Removes all user group associations of the user within the tenant.
//
//	- Revokes all digital employee usage authorizations of the user within the tenant.
//
//	- Deletes the user-tenant mapping.
//
// @param request - RemoveUserRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RemoveUserResponse
func (client *Client) RemoveUserWithContext(ctx context.Context, request *RemoveUserRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *RemoveUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	if !dara.IsNil(request.WnUserId) {
		query["wnUserId"] = request.WnUserId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RemoveUser"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/removeUser"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &RemoveUserResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Removes direct membership of multiple users from a specified user group.
//
// Description:
//
// ## Request description
//
// - This API operation removes the direct membership of one or more users from a specified user group by using the user group ID and user IDs.
//
// - The `userIds` parameter accepts an array of integers, which represents the list of platform user IDs to be removed.
//
// - If a user to be removed is not a direct member of the user group, the final result count is not affected.
//
// - After the API operation is called, the actual number of removed members and the number of members before the request are returned.
//
// - This operation requires the corresponding permissions and is recorded in ActionTrail.
//
// @param tmpReq - RemoveUserGroupMembersRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RemoveUserGroupMembersResponse
func (client *Client) RemoveUserGroupMembersWithContext(ctx context.Context, tmpReq *RemoveUserGroupMembersRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *RemoveUserGroupMembersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &RemoveUserGroupMembersShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.UserIds) {
		request.UserIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.UserIds, dara.String("userIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.UserGroupId) {
		body["userGroupId"] = request.UserGroupId
	}

	if !dara.IsNil(request.UserIdsShrink) {
		body["userIds"] = request.UserIdsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RemoveUserGroupMembers"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/removeUserGroupMembers"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RemoveUserGroupMembersResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the name of a specified data source in an enterprise knowledge base.
//
// Description:
//
// ## Request description
//
// - This operation allows users with the required permissions to modify the name of a specific data source in an enterprise knowledge base.
//
// - You must provide the ID of the data source to be modified (“sourceId“) and the new name (“newName“).
//
// - The modification operation only updates the name field of the data source and does not trigger other processing workflows.
//
// - After the system successfully executes the operation, it publishes a “SOURCE_CHANGED“ event for the frontend to refresh the display, and attempts to notify DocumentAgent for synchronization of the latest source_name information. However, a failed step does not affect the completion status of the main workflow.
//
// - If the provided “sourceId“ does not exist, the error code “ERR.Robject.Source.NotFound“ is returned.
//
// - To invoke this API, you must have the “DEVELOPMENT_KB_MANAGE“ feature permission.
//
// - The system supports identity verification. You can authenticate through AccessKey, Bearer token, or APP methods.
//
// @param request - RenameKnowledgeBaseSourceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RenameKnowledgeBaseSourceResponse
func (client *Client) RenameKnowledgeBaseSourceWithContext(ctx context.Context, request *RenameKnowledgeBaseSourceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *RenameKnowledgeBaseSourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.NewName) {
		body["newName"] = request.NewName
	}

	if !dara.IsNil(request.SourceId) {
		body["sourceId"] = request.SourceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RenameKnowledgeBaseSource"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/renameKnowledgeBaseSource"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RenameKnowledgeBaseSourceResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the name of a specified data source. This is a lightweight operation.
//
// Description:
//
// ## Request description
//
// - This API only updates the `name` field of the data source and does not trigger `process_source`.
//
// - Upon success, a `SOURCE_CHANGED` event is published for the frontend to refresh the display.
//
// - The system makes a best-effort attempt to notify DocumentAgent to synchronize the new `source_name`. Even if the synchronization fails, the main process is not blocked.
//
// - If the specified data source does not exist, an `ERR.Robject.Source.NotFound` error is thrown and uniformly converted to a POP error code by the global middleware.
//
// - Security constraint: `tenant_id` and `user_id` must be derived from the authenticated identity.
//
// @param request - RenameSourceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RenameSourceResponse
func (client *Client) RenameSourceWithContext(ctx context.Context, request *RenameSourceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *RenameSourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.NewName) {
		body["newName"] = request.NewName
	}

	if !dara.IsNil(request.SourceId) {
		body["sourceId"] = request.SourceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RenameSource"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/renameSource"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RenameSourceResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Reparses the materials in a collaboration workspace.
//
// Description:
//
// Valid members who are the creator or a storage management administrator can reparse physical materials. Referenced materials are read-only. This operation is asynchronous by default. The forceSync parameter only makes the request wait for completion and does not force a re-fetch. If the online document remains unchanged, the system may return the result directly.
//
// @param request - ReparseGroupSourceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ReparseGroupSourceResponse
func (client *Client) ReparseGroupSourceWithContext(ctx context.Context, request *ReparseGroupSourceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ReparseGroupSourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ForceSync) {
		body["forceSync"] = request.ForceSync
	}

	if !dara.IsNil(request.GroupId) {
		body["groupId"] = request.GroupId
	}

	if !dara.IsNil(request.SourceId) {
		body["sourceId"] = request.SourceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ReparseGroupSource"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/reparseGroupSource"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ReparseGroupSourceResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Reparses a resource.
//
// Description:
//
// ## Request description
//
// This operation reparses a specified data source and supports synchronous or asynchronous execution. You must provide the data source ID in the request and can optionally specify whether to synchronously wait for the reparsing to complete. By default, the request is processed asynchronously in a queue. You can also specify the tenant ID by using the `tenantId` parameter, which is optional.
//
// - **forceSync**: If you set this parameter to `true`, the operation synchronously waits for the reparsing to complete. Default value: `false`, which indicates that the request is processed asynchronously.
//
// - If the service returns `None`, it is converted into a `SourceNotFound` exception. Other exceptions are handled by the global exception chain of OpenAPI.
//
// @param request - ReparseSourceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ReparseSourceResponse
func (client *Client) ReparseSourceWithContext(ctx context.Context, request *ReparseSourceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ReparseSourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ForceSync) {
		body["forceSync"] = request.ForceSync
	}

	if !dara.IsNil(request.SourceId) {
		body["sourceId"] = request.SourceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ReparseSource"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/reparseSource"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ReparseSourceResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Replaces a material file in a collaboration workspace.
//
// Description:
//
// Valid members who are the creator or storage management administrators can replace physical group materials. References are read-only. Upload the new file first and then commit the upload result. This applies only to FILE types. The source ID is retained and parse is triggered. This operation is asynchronous by default. A no-op result may occur after the write operation, returning an execute error instead of a not-found error.
//
// @param request - ReplaceGroupSourceFileRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ReplaceGroupSourceFileResponse
func (client *Client) ReplaceGroupSourceFileWithContext(ctx context.Context, request *ReplaceGroupSourceFileRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ReplaceGroupSourceFileResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.FileName) {
		body["fileName"] = request.FileName
	}

	if !dara.IsNil(request.FilePath) {
		body["filePath"] = request.FilePath
	}

	if !dara.IsNil(request.FilePublicUrl) {
		body["filePublicUrl"] = request.FilePublicUrl
	}

	if !dara.IsNil(request.FileRecordId) {
		body["fileRecordId"] = request.FileRecordId
	}

	if !dara.IsNil(request.ForceSync) {
		body["forceSync"] = request.ForceSync
	}

	if !dara.IsNil(request.GroupId) {
		body["groupId"] = request.GroupId
	}

	if !dara.IsNil(request.SourceId) {
		body["sourceId"] = request.SourceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ReplaceGroupSourceFile"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/replaceGroupSourceFile"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ReplaceGroupSourceFileResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sets the administrator of a single enterprise knowledge base.
//
// Description:
//
// Replaces all mutable user and user group administrators of the knowledge base. Omitting the parameter or passing an empty array clears the corresponding mutable principals. The creator of a standard enterprise knowledge base is retained. Only the root folder of the knowledge base is supported. For help library configurations, only platform super administrators or knowledge base super administrators are allowed.
//
// @param tmpReq - ReplaceKnowledgeBaseAdminsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ReplaceKnowledgeBaseAdminsResponse
func (client *Client) ReplaceKnowledgeBaseAdminsWithContext(ctx context.Context, tmpReq *ReplaceKnowledgeBaseAdminsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ReplaceKnowledgeBaseAdminsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ReplaceKnowledgeBaseAdminsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.UserGroupIds) {
		request.UserGroupIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.UserGroupIds, dara.String("userGroupIds"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.UserIds) {
		request.UserIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.UserIds, dara.String("userIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.UserGroupIdsShrink) {
		body["userGroupIds"] = request.UserGroupIdsShrink
	}

	if !dara.IsNil(request.UserIdsShrink) {
		body["userIds"] = request.UserIdsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ReplaceKnowledgeBaseAdmins"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/replaceKnowledgeBaseAdmins"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ReplaceKnowledgeBaseAdminsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Replaces a specified FILE resource in an enterprise knowledge base and triggers re-parsing.
//
// Description:
//
// ## Request description
//
// This API allows you to update a specific FILE-type data source in a self-managed enterprise knowledge base and triggers the system to re-parse the data source by providing a new file path and a public access URL. It supports synchronous or asynchronous execution. In synchronous mode, the client waits until the parsing process is complete.
//
// - The **forceSync*	- parameter specifies whether to process the request synchronously. The default value is `false`, which means asynchronous processing.
//
// - If **fileName*	- is not provided or is empty, the newly uploaded file retains the original file name.
//
// - You must ensure that the provided **filePath*	- and **filePublicUrl*	- are valid and point to the same file entity.
//
// @param request - ReplaceKnowledgeBaseSourceFileRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ReplaceKnowledgeBaseSourceFileResponse
func (client *Client) ReplaceKnowledgeBaseSourceFileWithContext(ctx context.Context, request *ReplaceKnowledgeBaseSourceFileRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ReplaceKnowledgeBaseSourceFileResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.FileName) {
		body["fileName"] = request.FileName
	}

	if !dara.IsNil(request.FilePath) {
		body["filePath"] = request.FilePath
	}

	if !dara.IsNil(request.FilePublicUrl) {
		body["filePublicUrl"] = request.FilePublicUrl
	}

	if !dara.IsNil(request.FileRecordId) {
		body["fileRecordId"] = request.FileRecordId
	}

	if !dara.IsNil(request.ForceSync) {
		body["forceSync"] = request.ForceSync
	}

	if !dara.IsNil(request.SourceId) {
		body["sourceId"] = request.SourceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ReplaceKnowledgeBaseSourceFile"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/replaceKnowledgeBaseSourceFile"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ReplaceKnowledgeBaseSourceFileResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Replaces all object bindings for enterprise knowledge base resources.
//
// Description:
//
// Only TENANT resources can be modified: the current user must have administrative ACLs for all enterprise knowledge bases that are actually bound to the resource. Write permissions cannot be obtained by verifying only a single knowledge base.
//
// The identity is obtained from the unified authentication chain. Users, tenants, or scopes in the request body are not accepted. The resource must be within the current tenant. This operation does not support GROUP, mixed personal and enterprise directory bindings, broken-link directories, or internal assets of system or external knowledge bases.
//
// The objectBindings parameter performs a full replacement and supports up to 20 items. An empty array clears all bindings, and the clear operation also checks the write permissions of the resource. A non-empty list verifies the object type, object existence, and the current user\\"s object row read permissions grouped by graphName. Multiple graphs are supported, and normalized object bindings are returned.
//
// The local binding replacement is completed in the same transaction, and then DocumentAgent is synchronously notified to update semantics.object_bindings. The gateway timeout is 300,000 milliseconds. If the synchronization fails, an error is returned, and the local bindings may have already been committed. You can retry with the same binding list. This operation does not provide cross-service transactions.
//
// @param tmpReq - ReplaceKnowledgeBaseSourceObjectBindingsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ReplaceKnowledgeBaseSourceObjectBindingsResponse
func (client *Client) ReplaceKnowledgeBaseSourceObjectBindingsWithContext(ctx context.Context, tmpReq *ReplaceKnowledgeBaseSourceObjectBindingsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ReplaceKnowledgeBaseSourceObjectBindingsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ReplaceKnowledgeBaseSourceObjectBindingsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ObjectBindings) {
		request.ObjectBindingsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ObjectBindings, dara.String("objectBindings"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ObjectBindingsShrink) {
		body["objectBindings"] = request.ObjectBindingsShrink
	}

	if !dara.IsNil(request.SourceId) {
		body["sourceId"] = request.SourceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ReplaceKnowledgeBaseSourceObjectBindings"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/replaceKnowledgeBaseSourceObjectBindings"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ReplaceKnowledgeBaseSourceObjectBindingsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Overwrites or clears manual memory.
//
// Description:
//
// Manages personal or specified writing workspace memory based on the authenticated user. The workspace mode inherits the permissions of active members.
//
// @param request - ReplaceManualMemoryRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ReplaceManualMemoryResponse
func (client *Client) ReplaceManualMemoryWithContext(ctx context.Context, request *ReplaceManualMemoryRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ReplaceManualMemoryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Content) {
		body["content"] = request.Content
	}

	if !dara.IsNil(request.GroupId) {
		body["groupId"] = request.GroupId
	}

	if !dara.IsNil(request.OwnerType) {
		body["ownerType"] = request.OwnerType
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ReplaceManualMemory"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/replaceManualMemory"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ReplaceManualMemoryResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Deprecated: OpenAPI ReplaceObjectBindings is deprecated
//
// Summary:
//
// Replaces all object bindings for a specified data source.
//
// Description:
//
// ## Request description
//
// This API fully replaces the object bindings of a specific data source (deleting existing bindings first, and then inserting new ones). If an empty list is passed, all bindings are cleared.
//
// - **Security constraints**: `tenant_id` and `user_id` must be derived from the authenticated identity.
//
// - **Error handling**: If the specified data source does not exist, an `ERR.Robject.InvalidParameter` error is thrown and converted to a POP error code by the global middleware.
//
// - **Synchronous notification**: After a successful replacement, a best-effort synchronous notification is sent to DocumentAgent to update `semantics.object_bindings`. However, failures are only logged and do not block the main process.
//
// @param tmpReq - ReplaceObjectBindingsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ReplaceObjectBindingsResponse
func (client *Client) ReplaceObjectBindingsWithContext(ctx context.Context, tmpReq *ReplaceObjectBindingsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ReplaceObjectBindingsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ReplaceObjectBindingsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ObjectBindings) {
		request.ObjectBindingsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ObjectBindings, dara.String("objectBindings"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ObjectBindingsShrink) {
		body["objectBindings"] = request.ObjectBindingsShrink
	}

	if !dara.IsNil(request.SourceId) {
		body["sourceId"] = request.SourceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ReplaceObjectBindings"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/replaceObjectBindings"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ReplaceObjectBindingsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Replaces all object bindings for a personal resource.
//
// Description:
//
// Only PERSONAL resources can be modified. The current user must be both the creator of the resource and the owner of all actual bound directories, and the directory ownership must match the resource scope. Identity is obtained from the unified authentication chain. Users, tenants, or scopes in the request body are not accepted. The resource must be within the current tenant. This operation does not support GROUP, mixed personal and enterprise directory bindings, broken-link directories, or internal assets of system or external knowledge bases. The objectBindings parameter performs a full replacement and supports up to 20 items. An empty array clears all bindings, and the clear operation also checks the write permissions of the resource. A non-empty list validates the object type, object existence, and the current user\\"s object row read permissions grouped by graphName. Multiple graphs are supported, and normalized object bindings are returned. Local binding replacement is completed in the same transaction, followed by a synchronous notification to DocumentAgent to update semantics.object_bindings. The gateway timeout is 300,000 milliseconds. If the synchronization fails, an error is returned, and the local bindings may have already been committed. You can retry with the same binding list. This operation does not provide cross-service transactions.
//
// @param tmpReq - ReplacePersonalSourceObjectBindingsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ReplacePersonalSourceObjectBindingsResponse
func (client *Client) ReplacePersonalSourceObjectBindingsWithContext(ctx context.Context, tmpReq *ReplacePersonalSourceObjectBindingsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ReplacePersonalSourceObjectBindingsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ReplacePersonalSourceObjectBindingsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ObjectBindings) {
		request.ObjectBindingsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ObjectBindings, dara.String("objectBindings"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ObjectBindingsShrink) {
		body["objectBindings"] = request.ObjectBindingsShrink
	}

	if !dara.IsNil(request.SourceId) {
		body["sourceId"] = request.SourceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ReplacePersonalSourceObjectBindings"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/replacePersonalSourceObjectBindings"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ReplacePersonalSourceObjectBindingsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Replaces a personal file resource created by the user and triggers the system to reparse the file.
//
// Description:
//
// ## Request description
//
// - This API operation replaces a personal FILE resource created by the current platform user and triggers the system to reparse the file.
//
// - The `tenant_id`, operator, and creator constraints only read the authenticated identity. Requests are rejected when the platform user is missing to prevent bypassing ownership verification.
//
// - If the server returns `None`, it is converted to a `NotFound` exception. Other exceptions are handled by the OpenAPI global exception chain.
//
// - This API operation supports synchronous or asynchronous waiting for reparsing to complete. By default, it uses asynchronous queuing, which is controlled by setting the `forceSync` parameter.
//
// @param request - ReplaceSourceFileRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ReplaceSourceFileResponse
func (client *Client) ReplaceSourceFileWithContext(ctx context.Context, request *ReplaceSourceFileRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ReplaceSourceFileResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.FileName) {
		body["fileName"] = request.FileName
	}

	if !dara.IsNil(request.FilePath) {
		body["filePath"] = request.FilePath
	}

	if !dara.IsNil(request.FilePublicUrl) {
		body["filePublicUrl"] = request.FilePublicUrl
	}

	if !dara.IsNil(request.FileRecordId) {
		body["fileRecordId"] = request.FileRecordId
	}

	if !dara.IsNil(request.ForceSync) {
		body["forceSync"] = request.ForceSync
	}

	if !dara.IsNil(request.SourceId) {
		body["sourceId"] = request.SourceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ReplaceSourceFile"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/replaceSourceFile"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ReplaceSourceFileResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Reruns a workflow node.
//
// Description:
//
// Reruns a failed workflow node.
//
// @param request - RerunNodeAIRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RerunNodeAIResponse
func (client *Client) RerunNodeAIWithContext(ctx context.Context, request *RerunNodeAIRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *RerunNodeAIResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.InstanceId) {
		body["instanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NodeId) {
		body["nodeId"] = request.NodeId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RerunNodeAI"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/rerunNodeAI"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RerunNodeAIResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Reruns a workflow from a specified node of a work item.
//
// Description:
//
// Reruns a workflow from a specified node of a work item. This operation retains the existing business permissions and status checks. Acceptance of the command does not indicate that the asynchronous execution is complete.
//
// @param request - RerunWorkflowNodeRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RerunWorkflowNodeResponse
func (client *Client) RerunWorkflowNodeWithContext(ctx context.Context, request *RerunWorkflowNodeRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *RerunWorkflowNodeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.NodeKey) {
		body["nodeKey"] = request.NodeKey
	}

	if !dara.IsNil(request.PlanId) {
		body["planId"] = request.PlanId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RerunWorkflowNode"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/rerunWorkflowNode"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RerunWorkflowNodeResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Resets a user password.
//
// Description:
//
// Resets a user password through OpenAPI.
//
//	Service orchestration:
//
//	1. Call UserManagementService.reset_member_password and pass in password_encrypted (required).
//
//	   → The service internally performs RSA decryption, complexity validation, bcrypt hashing, and data writing.
//
//	2. Return the reset result.
//
//	Error codes:
//
//	- ERR.User.NotFound: The user does not exist.
//
//	- ERR.User.NotInTenant: The user does not belong to the current tenant.
//
//	- ERR.User.WinnexoPasswordRequired: The user has no password credentials (not of the WINNEXO type).
//
// @param request - ResetPasswordRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ResetPasswordResponse
func (client *Client) ResetPasswordWithContext(ctx context.Context, request *ResetPasswordRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ResetPasswordResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.PasswordEncrypted) {
		body["passwordEncrypted"] = request.PasswordEncrypted
	}

	if !dara.IsNil(request.WnUserId) {
		body["wnUserId"] = request.WnUserId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ResetPassword"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/resetPassword"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ResetPasswordResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Resets an API token.
//
// Description:
//
// Resets the token of a user.
//
//	Business logic:
//
//	1. Retrieves user_id from identity (caller_type=user is required).
//
//	2. Constructs an AuthContext and delegates permission verification to UserTokenAuthorizedService.
//
//	3. Calls reset_token:
//
//	   - Changes the old ACTIVE token to RESET (permanently invalidated).
//
//	   - Generates a new ACTIVE token.
//
//	4. Returns the new token in plaintext and the masked value.
//
//	Note: After the reset, the old token is permanently invalidated and cannot be recovered. The new token in plaintext is returned only in this response.
//
// @param request - ResetTokenRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ResetTokenResponse
func (client *Client) ResetTokenWithContext(ctx context.Context, request *ResetTokenRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ResetTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.WnUserId) {
		body["wnUserId"] = request.WnUserId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ResetToken"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/resetToken"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ResetTokenResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Resets the workflow node configuration to the default values.
//
// Description:
//
// Resets the workflow node configuration to the default values.
//
// @param request - ResetWorkflowNodeConfigurationRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ResetWorkflowNodeConfigurationResponse
func (client *Client) ResetWorkflowNodeConfigurationWithContext(ctx context.Context, request *ResetWorkflowNodeConfigurationRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ResetWorkflowNodeConfigurationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.ExpectedVersion) {
		body["expectedVersion"] = request.ExpectedVersion
	}

	if !dara.IsNil(request.InstanceId) {
		body["instanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NodeId) {
		body["nodeId"] = request.NodeId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ResetWorkflowNodeConfiguration"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/resetWorkflowNodeConfiguration"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ResetWorkflowNodeConfigurationResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the short-term signed download URL for a work item artifact in valid member resolution.
//
// Description:
//
// The short-term signed download URL for a work item artifact in valid member resolution.
//
// @param request - ResolveWorkItemArtifactAccessRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ResolveWorkItemArtifactAccessResponse
func (client *Client) ResolveWorkItemArtifactAccessWithContext(ctx context.Context, request *ResolveWorkItemArtifactAccessRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ResolveWorkItemArtifactAccessResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ArtifactId) {
		body["artifactId"] = request.ArtifactId
	}

	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.WorkItemId) {
		body["workItemId"] = request.WorkItemId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ResolveWorkItemArtifactAccess"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/resolveWorkItemArtifactAccess"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ResolveWorkItemArtifactAccessResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the short-term preview URL for an input attachment of a work item in valid member parsing.
//
// Description:
//
// Retrieves the short-term preview URL for an input attachment of a work item in valid member parsing.
//
// @param request - ResolveWorkItemAttachmentAccessRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ResolveWorkItemAttachmentAccessResponse
func (client *Client) ResolveWorkItemAttachmentAccessWithContext(ctx context.Context, request *ResolveWorkItemAttachmentAccessRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ResolveWorkItemAttachmentAccessResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AttachmentId) {
		body["attachmentId"] = request.AttachmentId
	}

	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.WorkItemId) {
		body["workItemId"] = request.WorkItemId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ResolveWorkItemAttachmentAccess"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/resolveWorkItemAttachmentAccess"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ResolveWorkItemAttachmentAccessResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Resumes a work item from the pause point of the current plan.
//
// Description:
//
// Resumes a work item from the pause point of the current plan.
//
// @param request - ResumeWorkItemRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ResumeWorkItemResponse
func (client *Client) ResumeWorkItemWithContext(ctx context.Context, request *ResumeWorkItemRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ResumeWorkItemResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.WorkItemId) {
		body["workItemId"] = request.WorkItemId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ResumeWorkItem"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/resumeWorkItem"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ResumeWorkItemResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retries all failed data sources in the specified directory and its subdirectories.
//
// Description:
//
// ## Operation description
//
// This API retrieves and retries data sources with a FAILED status in the specified user\\"s personal directory, including all its subdirectories. The request returns immediately, and the actual retry task is executed asynchronously in the background. Note that only resources created by and accessible to the current logged-in user can be retried.
//
// ### Security and permissions
//
// - This operation requires appropriate RAM permissions.
//
// - You can only operate on resources within the tenant to which the current user belongs.
//
// - Ensure that tenantId and userId are from verified identity information.
//
// ### Precautions
//
// - directoryId is a required parameter that specifies the target directory to check and retry failed data sources.
//
// - If tenantId is not provided, the caller\\"s tenant ID is used by default.
//
// - The API supports multiple authentication methods, including AK, BearerToken, and APP authentication.
//
// @param request - RetryDirectoryFailedSourcesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RetryDirectoryFailedSourcesResponse
func (client *Client) RetryDirectoryFailedSourcesWithContext(ctx context.Context, request *RetryDirectoryFailedSourcesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *RetryDirectoryFailedSourcesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RetryDirectoryFailedSources"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/retryDirectoryFailedSources"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RetryDirectoryFailedSourcesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retries all failed data sources in a specified directory.
//
// Description:
//
// ## Request description
//
// This API retrieves and retries all data sources in the FAILED state under a specified enterprise knowledge base directory, including its subdirectories. The request returns immediately, and the actual retry operation is executed asynchronously in the background.
//
// - **Authentication**: In addition to basic authentication, the `DEVELOPMENT_KB_MANAGE` permission is required.
//
// - **Security constraints**: Only callers with the corresponding tenant and user identity are allowed access, and KB management permissions are required. Administrators can initiate retries for failed resources of any user.
//
// - **Parameters**:
//
//   - `directoryId` (Required): The ID of the enterprise knowledge base directory to check and retry failed data sources.
//
//   - `tenantId` (Optional): The tenant ID. By default, the default tenant of the caller is used.
//
// - **Response**: Upon success, returns the number and details of data sources that have been enqueued for retry.
//
// @param request - RetryKnowledgeBaseFailedSourcesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RetryKnowledgeBaseFailedSourcesResponse
func (client *Client) RetryKnowledgeBaseFailedSourcesWithContext(ctx context.Context, request *RetryKnowledgeBaseFailedSourcesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *RetryKnowledgeBaseFailedSourcesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RetryKnowledgeBaseFailedSources"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/retryKnowledgeBaseFailedSources"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RetryKnowledgeBaseFailedSourcesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Revokes a single semantic resource draft.
//
// Description:
//
// Revokes a single semantic resource draft through OpenAPI (personal token only).
//
//	Workflow:
//
//	1. Verifies identity in the draft domain (personal tokens only; deployment or system-level tokens are rejected) and checks semantic management permissions.
//
//	2. If graphName is provided, verifies the consistency of draft ownership to prevent accidental deletion across graphs. If the draft no longer exists, returns reverted=false (idempotent semantics, no error is reported).
//
//	Error codes:
//
//	- ERR.User.TokenUserOnly: Personal drafts support only user tokens.
//
//	- ERR.Robject.Global.InvalidParameter: The draftChangeId does not belong to the specified graph.
//
// @param request - RevertGraphDraftResourceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RevertGraphDraftResourceResponse
func (client *Client) RevertGraphDraftResourceWithContext(ctx context.Context, request *RevertGraphDraftResourceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *RevertGraphDraftResourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DraftChangeId) {
		body["draftChangeId"] = request.DraftChangeId
	}

	if !dara.IsNil(request.GraphName) {
		body["graphName"] = request.GraphName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RevertGraphDraftResource"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/revertGraphDraftResource"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RevertGraphDraftResourceResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Revokes the permissions of users or user groups to use an agent.
//
// Description:
//
// Revokes the permissions of users or user groups to use a specified agent.
//
//	Business logic:
//
//	1. Construct an AuthContext from the identity.
//
//	2. Validate mutual exclusivity in the request body: either userIds or userGroupIds must be specified.
//
//	3. Delegate the execution to AgentAuthorizationAuthorizedService.revoke_authorization.
//
//	4. Perform pre-validation for the MANAGE permission and agent existence. This is executed by the AuthorizedService layer, which authenticates the request before exposing the existence of the agent.
//
//	5. After direct authorization is revoked for a user, the user may still be authorized through a user group.
//
// @param tmpReq - RevokeAgentUsersRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RevokeAgentUsersResponse
func (client *Client) RevokeAgentUsersWithContext(ctx context.Context, tmpReq *RevokeAgentUsersRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *RevokeAgentUsersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &RevokeAgentUsersShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.UserGroupIds) {
		request.UserGroupIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.UserGroupIds, dara.String("userGroupIds"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.UserIds) {
		request.UserIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.UserIds, dara.String("userIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	if !dara.IsNil(request.UserGroupIdsShrink) {
		body["userGroupIds"] = request.UserGroupIdsShrink
	}

	if !dara.IsNil(request.UserIdsShrink) {
		body["userIds"] = request.UserIdsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RevokeAgentUsers"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/revokeAgentUsers"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RevokeAgentUsersResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs an asynchronous commit for a scan with the current configuration and returns an execute ID to query the progress.
//
// Description:
//
// Performs an asynchronous commit for a scan with the current configuration. You can use the returned execute ID to query the progress.
//
// @param request - RunSessionScanTaskRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RunSessionScanTaskResponse
func (client *Client) RunSessionScanTaskWithContext(ctx context.Context, request *RunSessionScanTaskRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *RunSessionScanTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ConfirmScopeChange) {
		body["confirmScopeChange"] = request.ConfirmScopeChange
	}

	if !dara.IsNil(request.DefinitionId) {
		body["definitionId"] = request.DefinitionId
	}

	if !dara.IsNil(request.RequestKey) {
		body["requestKey"] = request.RequestKey
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RunSessionScanTask"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/runSessionScanTask"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RunSessionScanTaskResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Triggers the asynchronous execution of a skill and immediately returns the run ID.
//
// Description:
//
// ## Request description
//
// This operation supports only the asynchronous mode. After a request is submitted, the system immediately returns `RunId` and `Status=Running`. The client polls for the final result by using `GetSkillRun`.
//
// - **TenantId**: an optional common parameter. The gateway passes this parameter through to the backend header.
//
// - **SkillCode*	- or **SkillName**: specify one of the two parameters. **SkillCode*	- takes precedence. If **SkillName*	- is not unique, `ERR.SkillHub.SkillNameAmbiguous` is returned.
//
// - **Arguments**: required. The input parameter object of the skill. The structure is described by the inputConfig returned by `GetSkill`.
//
// - **ClientToken**: an optional idempotency key. In the current version, this parameter is only recorded in the task metadata and is not used for strict idempotent deduplication.
//
// Note: The synchronous mode (Async=false), Stream, and CallbackUrl are not supported in the first phase and will be available in subsequent versions.
//
// @param tmpReq - RunSkillRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RunSkillResponse
func (client *Client) RunSkillWithContext(ctx context.Context, tmpReq *RunSkillRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *RunSkillResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &RunSkillShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Arguments) {
		request.ArgumentsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Arguments, dara.String("arguments"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ArgumentsShrink) {
		body["arguments"] = request.ArgumentsShrink
	}

	if !dara.IsNil(request.ClientToken) {
		body["clientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.Model) {
		body["model"] = request.Model
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	if !dara.IsNil(request.SkillCode) {
		body["skillCode"] = request.SkillCode
	}

	if !dara.IsNil(request.SkillName) {
		body["skillName"] = request.SkillName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RunSkill"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/runSkill"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RunSkillResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Saves personal semantic drafts in batches.
//
// Description:
//
// Saves personal semantic drafts in batches. Only personal tokens are supported.
//
//	Business orchestration:
//
//	1. Identity verification in the draft domain (only personal tokens are supported; deployment or system-level tokens are rejected) and semantic management permission verification.
//
//	2. saveMode dispatch: FULL_YAML (default) performs differential saving of the full YAML for the entire graph. This includes discarding invalid drafts and verifying write permissions for the order collection. PARTIAL_YAML performs partial YAML saving within the scope specified by draftChangeIds.
//
//	3. The diff baseline is always read from the online active version by the backend. The base parameter in the request is not trusted.
//
//	Error codes:
//
//	- ERR.User.TokenUserOnly: Personal drafts support only user tokens.
//
//	- ERR.Robject.Global.InvalidParameter: The saveMode parameter is invalid, or draftChangeIds is not provided for PARTIAL_YAML.
//
//	- ERR.GraphSchema.*: The graph does not exist, YAML structure verification fails, or the self-managed physical table contract is invalid.
//
//	- ERR.Robject.Global.BusinessStateConflict: The involved resources are being published.
//
//	- ERR.Robject.Permission.*: Write permission verification for the order collection fails.
//
// @param tmpReq - SaveGraphDraftBatchDefineRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SaveGraphDraftBatchDefineResponse
func (client *Client) SaveGraphDraftBatchDefineWithContext(ctx context.Context, tmpReq *SaveGraphDraftBatchDefineRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *SaveGraphDraftBatchDefineResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &SaveGraphDraftBatchDefineShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.DraftChangeIds) {
		request.DraftChangeIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.DraftChangeIds, dara.String("draftChangeIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DraftChangeIdsShrink) {
		body["draftChangeIds"] = request.DraftChangeIdsShrink
	}

	if !dara.IsNil(request.GraphName) {
		body["graphName"] = request.GraphName
	}

	if !dara.IsNil(request.SaveMode) {
		body["saveMode"] = request.SaveMode
	}

	if !dara.IsNil(request.YamlEdit) {
		body["yamlEdit"] = request.YamlEdit
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SaveGraphDraftBatchDefine"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/saveGraphDraftBatchDefine"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SaveGraphDraftBatchDefineResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Saves a single semantic resource draft.
//
// Description:
//
// Saves a single semantic resource draft (personal token only).
//
//	Business orchestration:
//
//	1. Verifies the draft domain identity (only personal tokens are supported; deployment or system-level tokens are rejected) and semantic management permissions.
//
//	2. Delegates the save operation to the personal draft service (the source is fixed to YAML), which includes underlying resource-level write permission verification. If the content is identical to the online version, the database write is skipped, and the summary field returns null.
//
//	Error codes:
//
//	- ERR.User.TokenUserOnly: Personal drafts support only user tokens.
//
//	- ERR.Robject.Global.InvalidParameter: The resourceType or elementType combination is invalid.
//
//	- ERR.GraphSchema.*: The graph does not exist, or resource naming and ownership verification failed.
//
//	- ERR.Robject.Global.ResourceNotFound: The resource does not exist, or other underlying verification failed.
//
// @param request - SaveGraphDraftResourceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SaveGraphDraftResourceResponse
func (client *Client) SaveGraphDraftResourceWithContext(ctx context.Context, request *SaveGraphDraftResourceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *SaveGraphDraftResourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ElementType) {
		body["elementType"] = request.ElementType
	}

	if !dara.IsNil(request.GraphName) {
		body["graphName"] = request.GraphName
	}

	if !dara.IsNil(request.ResourceName) {
		body["resourceName"] = request.ResourceName
	}

	if !dara.IsNil(request.ResourceType) {
		body["resourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.YamlEdit) {
		body["yamlEdit"] = request.YamlEdit
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SaveGraphDraftResource"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/saveGraphDraftResource"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SaveGraphDraftResourceResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Saves group deliverables to collaboration group materials in batches.
//
// Description:
//
// ## Request description
//
// - Saves specified group deliverables to the material directory of the same collaboration group.
//
// - Supports two modes: link (maintains deliverable association) and copy (creates an independent snapshot).
//
// - The caller must be a platform user and a member of the target group. The caller can archive group deliverables visible to them, including those created by other members.
//
// - If directoryId is not provided, the default material directory of the target group is used.
//
// - A single batch can process up to 50 deliverables. All entries are validated together before saving. If any entry does not exist, is invisible, or cannot be operated on, the entire batch fails.
//
// - After passing the unified validation, entries are saved one by one. The response results maintain the same order as itemIds. The failure of a single entry does not affect other entries.
//
// @param tmpReq - SaveGroupOutputFileToGroupResourceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SaveGroupOutputFileToGroupResourceResponse
func (client *Client) SaveGroupOutputFileToGroupResourceWithContext(ctx context.Context, tmpReq *SaveGroupOutputFileToGroupResourceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *SaveGroupOutputFileToGroupResourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &SaveGroupOutputFileToGroupResourceShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ItemIds) {
		request.ItemIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ItemIds, dara.String("itemIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.GroupId) {
		body["groupId"] = request.GroupId
	}

	if !dara.IsNil(request.ItemIdsShrink) {
		body["itemIds"] = request.ItemIdsShrink
	}

	if !dara.IsNil(request.Mode) {
		body["mode"] = request.Mode
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SaveGroupOutputFileToGroupResource"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/saveGroupOutputFileToGroupResource"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SaveGroupOutputFileToGroupResourceResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Saves group deliverables in batches to the personal knowledge base of the current operator.
//
// Description:
//
// ## Request description
//
// - Saves the specified group deliverables to the personal knowledge base of the current operator.
//
// - Supports two modes: link (maintains deliverable association) and copy (creates an independent snapshot).
//
// - The caller must be a member of the target group associated with a platform user. Regular members can only archive deliverables they created. Group administrators can archive deliverables created by other members that are visible to them. Personal ownership is always determined by the gateway authentication identity.
//
// - If directoryId is not provided, the default personal directory of the current operator is used.
//
// - A single batch can process up to 50 deliverables. All entries are validated together before saving. If any entry does not exist, is invisible, or cannot be operated on, the entire batch fails.
//
// - After passing the unified validation, entries are saved one by one. The response results maintain the same order as itemIds. The failure of a single entry does not affect other entries.
//
// @param tmpReq - SaveGroupOutputFileToPersonalResourceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SaveGroupOutputFileToPersonalResourceResponse
func (client *Client) SaveGroupOutputFileToPersonalResourceWithContext(ctx context.Context, tmpReq *SaveGroupOutputFileToPersonalResourceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *SaveGroupOutputFileToPersonalResourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &SaveGroupOutputFileToPersonalResourceShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ItemIds) {
		request.ItemIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ItemIds, dara.String("itemIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.GroupId) {
		body["groupId"] = request.GroupId
	}

	if !dara.IsNil(request.ItemIdsShrink) {
		body["itemIds"] = request.ItemIdsShrink
	}

	if !dara.IsNil(request.Mode) {
		body["mode"] = request.Mode
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SaveGroupOutputFileToPersonalResource"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/saveGroupOutputFileToPersonalResource"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SaveGroupOutputFileToPersonalResourceResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Saves a batch of output details as personal resources, supporting link or copy modes.
//
// Description:
//
// ## Request description
//
// - This API saves a batch of output details as personal resources for a user.
//
// - Two save modes are supported: `link` and `copy`. If `link` is selected, edits to the output are synchronized to the resource. If `copy` is selected, a snapshot is created with no limit on the number of copies.
//
// - The `tenant_id` and `user_id` are derived exclusively from the authenticated identity.
//
// - If the `operating_object` values in the batch are inconsistent and `directoryId` is not provided, the entire batch request fails upfront.
//
// - The processing result of a single record does not affect the results of other records. Failure information for individual records is returned in the response.
//
// - A batch operation supports up to 50 records.
//
// - For upfront failures of the entire batch, the global exception middleware returns a POP-compatible error format.
//
// @param tmpReq - SaveOutputFileToResourceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SaveOutputFileToResourceResponse
func (client *Client) SaveOutputFileToResourceWithContext(ctx context.Context, tmpReq *SaveOutputFileToResourceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *SaveOutputFileToResourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &SaveOutputFileToResourceShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ItemIds) {
		request.ItemIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ItemIds, dara.String("itemIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.ItemIdsShrink) {
		body["itemIds"] = request.ItemIdsShrink
	}

	if !dara.IsNil(request.Mode) {
		body["mode"] = request.Mode
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SaveOutputFileToResource"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/saveOutputFileToResource"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SaveOutputFileToResourceResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Idempotently schedules work items for valid members and materializes a fixed plan.
//
// Description:
//
// Idempotently schedules work items for valid members and materializes a fixed plan.
//
// @param request - ScheduleWorkItemRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ScheduleWorkItemResponse
func (client *Client) ScheduleWorkItemWithContext(ctx context.Context, request *ScheduleWorkItemRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ScheduleWorkItemResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.IdempotencyKey) {
		body["idempotencyKey"] = request.IdempotencyKey
	}

	if !dara.IsNil(request.WorkItemId) {
		body["workItemId"] = request.WorkItemId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ScheduleWorkItem"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/scheduleWorkItem"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ScheduleWorkItemResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Searches DingTalk group chats in the Winnexo lightweight workspace.
//
// Description:
//
// ## Request description
//
// - Only for use in the Winnexo lightweight workspace.
//
// - Searches DingTalk group chats visible to the current platform user by keyword with pagination.
//
// - The response does not include DWS raw objects.
//
// @param request - SearchAliDingGroupChatsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SearchAliDingGroupChatsResponse
func (client *Client) SearchAliDingGroupChatsWithContext(ctx context.Context, request *SearchAliDingGroupChatsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *SearchAliDingGroupChatsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Cursor) {
		body["cursor"] = request.Cursor
	}

	if !dara.IsNil(request.ExcludeMuted) {
		body["excludeMuted"] = request.ExcludeMuted
	}

	if !dara.IsNil(request.Keyword) {
		body["keyword"] = request.Keyword
	}

	if !dara.IsNil(request.PageSize) {
		body["pageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SearchAliDingGroupChats"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/searchAliDingGroupChats"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SearchAliDingGroupChatsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Asynchronously sends a session message.
//
// Description:
//
// Asynchronously sends a session message.
//
// @param tmpReq - SendAsyncChatMessageRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SendAsyncChatMessageResponse
func (client *Client) SendAsyncChatMessageWithContext(ctx context.Context, tmpReq *SendAsyncChatMessageRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *SendAsyncChatMessageResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &SendAsyncChatMessageShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ContextItems) {
		request.ContextItemsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ContextItems, dara.String("contextItems"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.DigitalEmployeeName) {
		request.DigitalEmployeeNameShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.DigitalEmployeeName, dara.String("digitalEmployeeName"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Files) {
		request.FilesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Files, dara.String("files"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.McpCredentialParameters) {
		request.McpCredentialParametersShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.McpCredentialParameters, dara.String("mcpCredentialParameters"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Segments) {
		request.SegmentsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Segments, dara.String("segments"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.TaskExecution) {
		request.TaskExecutionShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TaskExecution, dara.String("taskExecution"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AutoPreference) {
		body["autoPreference"] = request.AutoPreference
	}

	if !dara.IsNil(request.Content) {
		body["content"] = request.Content
	}

	if !dara.IsNil(request.ContentType) {
		body["contentType"] = request.ContentType
	}

	if !dara.IsNil(request.ContextItemsShrink) {
		body["contextItems"] = request.ContextItemsShrink
	}

	if !dara.IsNil(request.DigitalEmployeeNameShrink) {
		body["digitalEmployeeName"] = request.DigitalEmployeeNameShrink
	}

	if !dara.IsNil(request.DirectChat) {
		body["directChat"] = request.DirectChat
	}

	if !dara.IsNil(request.DirectMaxHistoryRounds) {
		body["directMaxHistoryRounds"] = request.DirectMaxHistoryRounds
	}

	if !dara.IsNil(request.EnableWebSearch) {
		body["enableWebSearch"] = request.EnableWebSearch
	}

	if !dara.IsNil(request.FilesShrink) {
		body["files"] = request.FilesShrink
	}

	if !dara.IsNil(request.Locale) {
		body["locale"] = request.Locale
	}

	if !dara.IsNil(request.McpCredentialParametersShrink) {
		body["mcpCredentialParameters"] = request.McpCredentialParametersShrink
	}

	if !dara.IsNil(request.Model) {
		body["model"] = request.Model
	}

	if !dara.IsNil(request.ReuseLastSession) {
		body["reuseLastSession"] = request.ReuseLastSession
	}

	if !dara.IsNil(request.SegmentsShrink) {
		body["segments"] = request.SegmentsShrink
	}

	if !dara.IsNil(request.SessionId) {
		body["sessionId"] = request.SessionId
	}

	if !dara.IsNil(request.Stream) {
		body["stream"] = request.Stream
	}

	if !dara.IsNil(request.TaskExecutionShrink) {
		body["taskExecution"] = request.TaskExecutionShrink
	}

	if !dara.IsNil(request.ThinkingEnabled) {
		body["thinkingEnabled"] = request.ThinkingEnabled
	}

	if !dara.IsNil(request.ThinkingLevel) {
		body["thinkingLevel"] = request.ThinkingLevel
	}

	if !dara.IsNil(request.WorkMode) {
		body["workMode"] = request.WorkMode
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SendAsyncChatMessage"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/sendAsyncChatMessage"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SendAsyncChatMessageResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sends a message.
//
// Description:
//
// ## Request description
//
// - This API is used to upload a file to My Resources of a specified digital employee.
//
// - `source_type` is fixed to `FILE`, `scope` is fixed to `PERSONAL`, and `platform` is fixed to `LOCAL`.
//
// - The file must be provided with an OSS persistence address (`filePath`). Other information such as the public access URL and original file name is optional.
//
// - If the target folder ID (`directoryId`) is not specified, the file is automatically attached to the default root folder of the current digital employee. If specified, ensure that the folder belongs to the invoker\\"s personal folder.
//
// - Security authentication is supported through multiple authentication methods (AK, BearerToken, and APP) to authenticate requests.
//
// - The operation type is write (`write`), and operation logs are recorded for subsequent auditing.
//
// @param tmpReq - SendChatMessageRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SendChatMessageResponse
func (client *Client) SendChatMessageWithSSECtx(ctx context.Context, tmpReq *SendChatMessageRequest, headers map[string]*string, runtime *dara.RuntimeOptions, _yield chan *SendChatMessageResponse, _yieldErr chan error) {
	defer close(_yield)
	client.sendChatMessageWithSSECtx_opYieldFunc(_yield, _yieldErr, ctx, tmpReq, headers, runtime)
	return
}

// Summary:
//
// Sends a message.
//
// Description:
//
// ## Request description
//
// - This API is used to upload a file to My Resources of a specified digital employee.
//
// - `source_type` is fixed to `FILE`, `scope` is fixed to `PERSONAL`, and `platform` is fixed to `LOCAL`.
//
// - The file must be provided with an OSS persistence address (`filePath`). Other information such as the public access URL and original file name is optional.
//
// - If the target folder ID (`directoryId`) is not specified, the file is automatically attached to the default root folder of the current digital employee. If specified, ensure that the folder belongs to the invoker\\"s personal folder.
//
// - Security authentication is supported through multiple authentication methods (AK, BearerToken, and APP) to authenticate requests.
//
// - The operation type is write (`write`), and operation logs are recorded for subsequent auditing.
//
// @param tmpReq - SendChatMessageRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SendChatMessageResponse
func (client *Client) SendChatMessageWithContext(ctx context.Context, tmpReq *SendChatMessageRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *SendChatMessageResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &SendChatMessageShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ContextItems) {
		request.ContextItemsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ContextItems, dara.String("contextItems"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.DigitalEmployeeName) {
		request.DigitalEmployeeNameShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.DigitalEmployeeName, dara.String("digitalEmployeeName"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Files) {
		request.FilesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Files, dara.String("files"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.McpCredentialParameters) {
		request.McpCredentialParametersShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.McpCredentialParameters, dara.String("mcpCredentialParameters"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Segments) {
		request.SegmentsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Segments, dara.String("segments"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.TaskExecution) {
		request.TaskExecutionShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TaskExecution, dara.String("taskExecution"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AutoPreference) {
		body["autoPreference"] = request.AutoPreference
	}

	if !dara.IsNil(request.Content) {
		body["content"] = request.Content
	}

	if !dara.IsNil(request.ContentType) {
		body["contentType"] = request.ContentType
	}

	if !dara.IsNil(request.ContextItemsShrink) {
		body["contextItems"] = request.ContextItemsShrink
	}

	if !dara.IsNil(request.DigitalEmployeeNameShrink) {
		body["digitalEmployeeName"] = request.DigitalEmployeeNameShrink
	}

	if !dara.IsNil(request.DirectChat) {
		body["directChat"] = request.DirectChat
	}

	if !dara.IsNil(request.DirectMaxHistoryRounds) {
		body["directMaxHistoryRounds"] = request.DirectMaxHistoryRounds
	}

	if !dara.IsNil(request.EnableWebSearch) {
		body["enableWebSearch"] = request.EnableWebSearch
	}

	if !dara.IsNil(request.FilesShrink) {
		body["files"] = request.FilesShrink
	}

	if !dara.IsNil(request.Locale) {
		body["locale"] = request.Locale
	}

	if !dara.IsNil(request.McpCredentialParametersShrink) {
		body["mcpCredentialParameters"] = request.McpCredentialParametersShrink
	}

	if !dara.IsNil(request.Model) {
		body["model"] = request.Model
	}

	if !dara.IsNil(request.ReuseLastSession) {
		body["reuseLastSession"] = request.ReuseLastSession
	}

	if !dara.IsNil(request.SegmentsShrink) {
		body["segments"] = request.SegmentsShrink
	}

	if !dara.IsNil(request.SessionId) {
		body["sessionId"] = request.SessionId
	}

	if !dara.IsNil(request.Stream) {
		body["stream"] = request.Stream
	}

	if !dara.IsNil(request.TaskExecutionShrink) {
		body["taskExecution"] = request.TaskExecutionShrink
	}

	if !dara.IsNil(request.ThinkingEnabled) {
		body["thinkingEnabled"] = request.ThinkingEnabled
	}

	if !dara.IsNil(request.ThinkingLevel) {
		body["thinkingLevel"] = request.ThinkingLevel
	}

	if !dara.IsNil(request.WorkMode) {
		body["workMode"] = request.WorkMode
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SendChatMessage"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/sendChatMessage"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SendChatMessageResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sends a user message to a work item topic.
//
// Description:
//
// Sends a text message to an existing free exploration session within the current tenant and a specified collaboration space. Returns a message submission receipt immediately, and the AI reply is generated asynchronously in the background. The caller must be associated with a platform user and have the permission to send messages to topics. You must specify at least one of workItemId and conversationId. If both are specified, they must point to the same session. This operation does not create a new session and does not support workflow node topics or Master topics.
//
// @param request - SendWorkItemMessageRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SendWorkItemMessageResponse
func (client *Client) SendWorkItemMessageWithContext(ctx context.Context, request *SendWorkItemMessageRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *SendWorkItemMessageResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.Content) {
		body["content"] = request.Content
	}

	if !dara.IsNil(request.ConversationId) {
		body["conversationId"] = request.ConversationId
	}

	if !dara.IsNil(request.WorkItemId) {
		body["workItemId"] = request.WorkItemId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SendWorkItemMessage"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/sendWorkItemMessage"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SendWorkItemMessageResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Saves the specified objects or the dynamic full scope in bulk based on the scope version, and verifies the permissions of the creator and the configurator. Upon success, synchronizes row and column permission mappings, and overwrites omitted relation or analysis view lists with empty lists.
//
// Description:
//
// Saves the business scope in bulk based on the scope version, verifies the permissions of the creator and the configurator, and synchronizes row and column permission mappings.
//
// @param tmpReq - SetCollaborationGroupBusinessScopeRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetCollaborationGroupBusinessScopeResponse
func (client *Client) SetCollaborationGroupBusinessScopeWithContext(ctx context.Context, tmpReq *SetCollaborationGroupBusinessScopeRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *SetCollaborationGroupBusinessScopeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &SetCollaborationGroupBusinessScopeShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CoreAttributeNames) {
		request.CoreAttributeNamesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CoreAttributeNames, dara.String("coreAttributeNames"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.CoreObjectIds) {
		request.CoreObjectIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CoreObjectIds, dara.String("coreObjectIds"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.DirectAnalysisViews) {
		request.DirectAnalysisViewsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.DirectAnalysisViews, dara.String("directAnalysisViews"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.DirectRelations) {
		request.DirectRelationsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.DirectRelations, dara.String("directRelations"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.IndirectRelations) {
		request.IndirectRelationsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.IndirectRelations, dara.String("indirectRelations"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.CoreAttributeNamesShrink) {
		body["coreAttributeNames"] = request.CoreAttributeNamesShrink
	}

	if !dara.IsNil(request.CoreObjectIdsShrink) {
		body["coreObjectIds"] = request.CoreObjectIdsShrink
	}

	if !dara.IsNil(request.CoreObjectType) {
		body["coreObjectType"] = request.CoreObjectType
	}

	if !dara.IsNil(request.DirectAnalysisViewsShrink) {
		body["directAnalysisViews"] = request.DirectAnalysisViewsShrink
	}

	if !dara.IsNil(request.DirectRelationsShrink) {
		body["directRelations"] = request.DirectRelationsShrink
	}

	if !dara.IsNil(request.ExpectedScopeVersion) {
		body["expectedScopeVersion"] = request.ExpectedScopeVersion
	}

	if !dara.IsNil(request.GraphName) {
		body["graphName"] = request.GraphName
	}

	if !dara.IsNil(request.IndirectRelationsShrink) {
		body["indirectRelations"] = request.IndirectRelationsShrink
	}

	if !dara.IsNil(request.ScopeMode) {
		body["scopeMode"] = request.ScopeMode
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetCollaborationGroupBusinessScope"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/setCollaborationGroupBusinessScope"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetCollaborationGroupBusinessScopeResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sets the visibility scope of an enterprise knowledge base.
//
// Description:
//
// Configures the Settings for the read access scope of a knowledge base, folder, or resource. To invoke this operation, you must have knowledge base management permissions on the target knowledge base, because knowledge base management permissions do not automatically grant read access to the content.
//
// @param tmpReq - SetKnowledgeBaseVisibilityRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetKnowledgeBaseVisibilityResponse
func (client *Client) SetKnowledgeBaseVisibilityWithContext(ctx context.Context, tmpReq *SetKnowledgeBaseVisibilityRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *SetKnowledgeBaseVisibilityResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &SetKnowledgeBaseVisibilityShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.UserGroupIds) {
		request.UserGroupIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.UserGroupIds, dara.String("userGroupIds"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.UserIds) {
		request.UserIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.UserIds, dara.String("userIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CascadeMode) {
		body["cascadeMode"] = request.CascadeMode
	}

	if !dara.IsNil(request.TargetId) {
		body["targetId"] = request.TargetId
	}

	if !dara.IsNil(request.TargetType) {
		body["targetType"] = request.TargetType
	}

	if !dara.IsNil(request.UserGroupIdsShrink) {
		body["userGroupIds"] = request.UserGroupIdsShrink
	}

	if !dara.IsNil(request.UserIdsShrink) {
		body["userIds"] = request.UserIdsShrink
	}

	if !dara.IsNil(request.VisibilityMode) {
		body["visibilityMode"] = request.VisibilityMode
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetKnowledgeBaseVisibility"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/setKnowledgeBaseVisibility"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetKnowledgeBaseVisibilityResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Pins a work item for a valid member.
//
// Description:
//
// Pins a work item for a valid member.
//
// @param request - SetWorkItemPinnedRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetWorkItemPinnedResponse
func (client *Client) SetWorkItemPinnedWithContext(ctx context.Context, request *SetWorkItemPinnedRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *SetWorkItemPinnedResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.Pinned) {
		body["pinned"] = request.Pinned
	}

	if !dara.IsNil(request.WorkItemId) {
		body["workItemId"] = request.WorkItemId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetWorkItemPinned"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/setWorkItemPinned"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetWorkItemPinnedResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Configures the effective version Settings of a workflow template. Only commit versions are allowed, and each template can have only one effective version. Before taking effect, the version is revalidated by the storage management administrator against current workspace members, digital workers, and capabilities. Existing work items use their own execute snapshots and remain unaffected.
//
// Description:
//
// Configures the effective version Settings of a workflow template. Only commit versions are allowed, and each template can have only one effective version. Before taking effect, the version is revalidated by the storage management administrator against current workspace members, digital workers, and capabilities. Existing work items use their own execute snapshots and remain unaffected
//
// @param request - SetWorkflowTemplateEffectiveVersionRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetWorkflowTemplateEffectiveVersionResponse
func (client *Client) SetWorkflowTemplateEffectiveVersionWithContext(ctx context.Context, request *SetWorkflowTemplateEffectiveVersionRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *SetWorkflowTemplateEffectiveVersionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.TemplateId) {
		body["templateId"] = request.TemplateId
	}

	if !dara.IsNil(request.Version) {
		body["version"] = request.Version
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetWorkflowTemplateEffectiveVersion"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/setWorkflowTemplateEffectiveVersion"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetWorkflowTemplateEffectiveVersionResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Stops conversation generation.
//
// @param request - StopChatMessageRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StopChatMessageResponse
func (client *Client) StopChatMessageWithContext(ctx context.Context, request *StopChatMessageRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *StopChatMessageResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.SessionId) {
		query["sessionId"] = request.SessionId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("StopChatMessage"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/stopChatMessage"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &StopChatMessageResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Subscribes to the session message stream.
//
// Description:
//
// Subscribes to the session message stream.
//
// @param request - StreamChatMessageRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StreamChatMessageResponse
func (client *Client) StreamChatMessageWithSSECtx(ctx context.Context, messageId *string, request *StreamChatMessageRequest, headers map[string]*string, runtime *dara.RuntimeOptions, _yield chan *StreamChatMessageResponse, _yieldErr chan error) {
	defer close(_yield)
	client.streamChatMessageWithSSECtx_opYieldFunc(_yield, _yieldErr, ctx, messageId, request, headers, runtime)
	return
}

// Summary:
//
// Subscribes to the session message stream.
//
// Description:
//
// Subscribes to the session message stream.
//
// @param request - StreamChatMessageRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StreamChatMessageResponse
func (client *Client) StreamChatMessageWithContext(ctx context.Context, messageId *string, request *StreamChatMessageRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *StreamChatMessageResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.LastEventId) {
		query["lastEventId"] = request.LastEventId
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("StreamChatMessage"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/streamChatMessage/" + dara.PercentEncode(dara.StringValue(messageId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &StreamChatMessageResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits answers to a to-do task.
//
// Description:
//
// Submits answers to a to-do task. Repeated submissions by the same user are idempotent and return the first result. If another user completes the task first, a 409 AlreadyCompleted error is returned.
//
// @param tmpReq - SubmitTodoRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitTodoResponse
func (client *Client) SubmitTodoWithContext(ctx context.Context, tmpReq *SubmitTodoRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *SubmitTodoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &SubmitTodoShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Answers) {
		request.AnswersShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Answers, dara.String("answers"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AnswersShrink) {
		body["answers"] = request.AnswersShrink
	}

	if !dara.IsNil(request.TodoId) {
		body["todoId"] = request.TodoId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitTodo"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/submitTodo"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitTodoResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs an asynchronous commit of a message to a workflow streaming node.
//
// Description:
//
// Submits a text message to an existing writable session of a specified workflow node and returns a receipt after the message is queued. The caller must have permissions to view the node and send messages. You can query the node details to track the background execution process.
//
// @param request - SubmitWorkflowNodeMessageRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitWorkflowNodeMessageResponse
func (client *Client) SubmitWorkflowNodeMessageWithContext(ctx context.Context, request *SubmitWorkflowNodeMessageRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *SubmitWorkflowNodeMessageResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.Content) {
		body["content"] = request.Content
	}

	if !dara.IsNil(request.InstanceId) {
		body["instanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NodeId) {
		body["nodeId"] = request.NodeId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitWorkflowNodeMessage"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/submitWorkflowNodeMessage"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitWorkflowNodeMessageResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Pushes organization structure synchronization.
//
// Description:
//
// Receives the department tree and member relationships pushed by the client, and creates an asynchronous synchronization task.
//
//	Processing flow:
//
//	1. Validates platformType (only saml, oauth2, and custom are allowed).
//
//	2. Validates the data volume limit (departments + members <= 50000).
//
//	3. Validates the compatibility between syncMembers and platformType.
//
//	4. SAML/OAuth2 scenarios: parses or automatically derives ssoSettingsId.
//
//	5. Custom scenario: validates that corpId has been registered through createCustomOrg.
//
//	6. Delegates to OrgSyncAuthorizedService to create the task (includes permission validation).
//
//	7. Returns taskId for polling.
//
// @param tmpReq - SyncOrgStructureRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SyncOrgStructureResponse
func (client *Client) SyncOrgStructureWithContext(ctx context.Context, tmpReq *SyncOrgStructureRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *SyncOrgStructureResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &SyncOrgStructureShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Departments) {
		request.DepartmentsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Departments, dara.String("departments"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Members) {
		request.MembersShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Members, dara.String("members"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CorpId) {
		body["corpId"] = request.CorpId
	}

	if !dara.IsNil(request.DepartmentsShrink) {
		body["departments"] = request.DepartmentsShrink
	}

	if !dara.IsNil(request.MembersShrink) {
		body["members"] = request.MembersShrink
	}

	if !dara.IsNil(request.PlatformType) {
		body["platformType"] = request.PlatformType
	}

	if !dara.IsNil(request.SsoSettingsId) {
		body["ssoSettingsId"] = request.SsoSettingsId
	}

	if !dara.IsNil(request.SyncMembers) {
		body["syncMembers"] = request.SyncMembers
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SyncOrgStructure"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/syncOrgStructure"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SyncOrgStructureResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Terminates a workflow instance.
//
// Description:
//
// Terminates the current workflow instance.
//
// @param request - TerminateInstanceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return TerminateInstanceResponse
func (client *Client) TerminateInstanceWithContext(ctx context.Context, request *TerminateInstanceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *TerminateInstanceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.InstanceId) {
		body["instanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Reason) {
		body["reason"] = request.Reason
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("TerminateInstance"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/terminateInstance"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &TerminateInstanceResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Favorites or unfavorites a specified primary object.
//
// Description:
//
// ## Request description
//
// - **Precheck**:
//
//  1. When adding a favorite: The system checks whether the primary object is already favorited to prevent duplicates, and authenticates whether the primary object exists.
//
//  2. When removing a favorite: This is an idempotent operation. The system returns `success=true` regardless of whether the user has previously favorited the object.
//
// - **Security**: Supports AK, Bearer token, and APP authentication methods.
//
// - **Request frequency limit**: You can send up to 100 requests per second.
//
// - **Response logging**: The response log record feature is enabled.
//
// - **Tenant relevance**: This API is associated with a specific tenant. By default, the tenant ID used to invoke the API is that of the caller.
//
// - **Operation type**: Write operation.
//
// - **Backend service**: Requests are forwarded to an internal service for processing. The timeout period is 3 seconds.
//
// @param tmpReq - TogglePrimaryObjectFavoriteRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return TogglePrimaryObjectFavoriteResponse
func (client *Client) TogglePrimaryObjectFavoriteWithContext(ctx context.Context, tmpReq *TogglePrimaryObjectFavoriteRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *TogglePrimaryObjectFavoriteResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &TogglePrimaryObjectFavoriteShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ObjectIds) {
		request.ObjectIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ObjectIds, dara.String("objectIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Action) {
		body["action"] = request.Action
	}

	if !dara.IsNil(request.ObjectIdsShrink) {
		body["objectIds"] = request.ObjectIdsShrink
	}

	if !dara.IsNil(request.ObjectType) {
		body["objectType"] = request.ObjectType
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("TogglePrimaryObjectFavorite"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/togglePrimaryObjectFavorite"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &TogglePrimaryObjectFavoriteResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Transcribes speech to text.
//
// Description:
//
// ## Request description
//
// This API is used for automatic speech recognition (ASR) and adopts the **file transfer upload*	- mode (`fileTransfer`). Audio files are not transmitted through the request body of this API. Instead, they are first uploaded to Object Storage Service (OSS), and then the OSS URL is passed to the backend through the `FileUrl` request parameter. The backend retrieves the audio bytes from the URL and calls the ASR model to transcribe the audio into text.
//
// ### Call methods
//
// - **Recommended**: Use the `TranscribeChatVoiceAdvance` method generated by the SDK and pass the local audio file stream. The SDK automatically completes the transfer upload and populates the `FileUrl` parameter.
//
// - **Direct upload**: Upload the audio file to an OSS URL accessible by the server, and then directly call this API and pass the `FileUrl` parameter.
//
// ### Request parameters
//
// - **FileUrl**: Required. The OSS URL of the audio file. When you use the Advance method, the SDK automatically populates this parameter. You do not need to manually assign a value.
//
// - **FileName**: Required. The original file name, including the extension, such as `meeting.mp3`. The OSS URL generated by the transfer upload does not contain the original file name. The backend determines the audio format based on this parameter, so it must be explicitly passed.
//
// - **ContentType**: Optional. The MIME type of the audio, such as `audio/mpeg`. If this parameter is not passed, the format is determined based on the file name extension.
//
// - Supported audio formats: MP3, WAV, M4A, MP4, WebM, OGG, OGA, Opus, FLAC, and AMR. Maximum size: 25 MB.
//
// ### Response parameters
//
// Returns the recognized text content in the `text` field.
//
// ### Prerequisites
//
// The tenant must have configured a speech recognition model (model_audio_flash). If the model is not configured, the `ERR.Robject.Chat.VoiceAudioNotConfigured` error is returned.
//
// @param request - TranscribeChatVoiceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return TranscribeChatVoiceResponse
func (client *Client) TranscribeChatVoiceWithContext(ctx context.Context, request *TranscribeChatVoiceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *TranscribeChatVoiceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ContentType) {
		body["contentType"] = request.ContentType
	}

	if !dara.IsNil(request.FileContentBase64) {
		body["fileContentBase64"] = request.FileContentBase64
	}

	if !dara.IsNil(request.FileName) {
		body["fileName"] = request.FileName
	}

	if !dara.IsNil(request.FileUrl) {
		body["fileUrl"] = request.FileUrl
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("TranscribeChatVoice"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/transcribeChatVoice"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &TranscribeChatVoiceResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Transfers a to-do task.
//
// Description:
//
// Transfers a to-do task to specified users. The operator is excluded from the target users, and atomic validation is performed for the entire task.
//
// @param tmpReq - TransferTodoRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return TransferTodoResponse
func (client *Client) TransferTodoWithContext(ctx context.Context, tmpReq *TransferTodoRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *TransferTodoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &TransferTodoShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.TargetUserIds) {
		request.TargetUserIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TargetUserIds, dara.String("targetUserIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Comment) {
		body["comment"] = request.Comment
	}

	if !dara.IsNil(request.TargetUserIdsShrink) {
		body["targetUserIds"] = request.TargetUserIdsShrink
	}

	if !dara.IsNil(request.TodoId) {
		body["todoId"] = request.TodoId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("TransferTodo"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/transferTodo"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &TransferTodoResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the configuration of a digital employee that you have permission to manage by digital employee ID. You must provide at least one configuration field or explicitly clear the department affiliation. When adjusting the graph object configuration, you must submit the primary object type and three complete lists simultaneously.
//
// Description:
//
// Modifies the configuration by digital employee ID. Unprovided fields retain their original values. You can pass an empty array to remove bindings of a specified category.
//
// @param tmpReq - UpdateAgentRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateAgentResponse
func (client *Client) UpdateAgentWithContext(ctx context.Context, tmpReq *UpdateAgentRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateAgentResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpdateAgentShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.BusinessAnalysis) {
		request.BusinessAnalysisShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.BusinessAnalysis, dara.String("businessAnalysis"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.BusinessLogics) {
		request.BusinessLogicsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.BusinessLogics, dara.String("businessLogics"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.ConnectionCodes) {
		request.ConnectionCodesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ConnectionCodes, dara.String("connectionCodes"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.LinkedDirectories) {
		request.LinkedDirectoriesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.LinkedDirectories, dara.String("linkedDirectories"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.RecommendedSkills) {
		request.RecommendedSkillsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.RecommendedSkills, dara.String("recommendedSkills"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.RelationObjectTypes) {
		request.RelationObjectTypesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.RelationObjectTypes, dara.String("relationObjectTypes"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Skills) {
		request.SkillsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Skills, dara.String("skills"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AgentId) {
		body["agentId"] = request.AgentId
	}

	if !dara.IsNil(request.AvatarUrl) {
		body["avatarUrl"] = request.AvatarUrl
	}

	if !dara.IsNil(request.BusinessAnalysisShrink) {
		body["businessAnalysis"] = request.BusinessAnalysisShrink
	}

	if !dara.IsNil(request.BusinessLogicsShrink) {
		body["businessLogics"] = request.BusinessLogicsShrink
	}

	if !dara.IsNil(request.ClearDepartment) {
		body["clearDepartment"] = request.ClearDepartment
	}

	if !dara.IsNil(request.ConnectionCodesShrink) {
		body["connectionCodes"] = request.ConnectionCodesShrink
	}

	if !dara.IsNil(request.DepartmentId) {
		body["departmentId"] = request.DepartmentId
	}

	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DisplayName) {
		body["displayName"] = request.DisplayName
	}

	if !dara.IsNil(request.GraphName) {
		body["graphName"] = request.GraphName
	}

	if !dara.IsNil(request.JobDescription) {
		body["jobDescription"] = request.JobDescription
	}

	if !dara.IsNil(request.LinkedDirectoriesShrink) {
		body["linkedDirectories"] = request.LinkedDirectoriesShrink
	}

	if !dara.IsNil(request.PrimaryObjectType) {
		body["primaryObjectType"] = request.PrimaryObjectType
	}

	if !dara.IsNil(request.RecommendedSkillsShrink) {
		body["recommendedSkills"] = request.RecommendedSkillsShrink
	}

	if !dara.IsNil(request.RelationObjectTypesShrink) {
		body["relationObjectTypes"] = request.RelationObjectTypesShrink
	}

	if !dara.IsNil(request.SkillsShrink) {
		body["skills"] = request.SkillsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateAgent"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/updateAgent"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateAgentResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the authorization mode for digital employee usage permissions.
//
// Description:
//
// Switches the authorization mode for digital employee usage permissions.
//
//	Business logic:
//
//	1. Constructs an AuthContext from the identity.
//
//	2. Delegates the execution to AgentAuthorizationAuthorizedService.update_auth_mode.
//
//	3. Pre-checks: MANAGE permission and agent existence (executed by the AuthorizedService layer, authenticating before exposing existence).
//
//	4. SPECIFIED_USERS: Requires explicit authorization for usage.
//
//	5. ALL_USERS: All users can use it without authorization (management permissions are not affected).
//
// @param request - UpdateAgentAuthModeRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateAgentAuthModeResponse
func (client *Client) UpdateAgentAuthModeWithContext(ctx context.Context, request *UpdateAgentAuthModeRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateAgentAuthModeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AuthMode) {
		body["authMode"] = request.AuthMode
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateAgentAuthMode"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/updateAgentAuthMode"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateAgentAuthModeResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a session.
//
// Description:
//
// Updates a session.
//
// @param request - UpdateChatSessionRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateChatSessionResponse
func (client *Client) UpdateChatSessionWithContext(ctx context.Context, request *UpdateChatSessionRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateChatSessionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Model) {
		body["model"] = request.Model
	}

	if !dara.IsNil(request.SessionId) {
		body["sessionId"] = request.SessionId
	}

	if !dara.IsNil(request.Title) {
		body["title"] = request.Title
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateChatSession"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/updateChatSession"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateChatSessionResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the name, goal, or both of a collaboration workspace based on the workspace version. Omitted fields retain their original values. Pass an empty character string for the goal to clear it. If a version conflict occurs, query the storage management summary first.
//
// Description:
//
// Edits the name and goal based on the workspace version. Omitted fields retain their existing values. Pass an empty string for the goal to clear it.
//
// @param request - UpdateCollaborationGroupRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateCollaborationGroupResponse
func (client *Client) UpdateCollaborationGroupWithContext(ctx context.Context, request *UpdateCollaborationGroupRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateCollaborationGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.ExpectedVersion) {
		body["expectedVersion"] = request.ExpectedVersion
	}

	if !dara.IsNil(request.Goal) {
		body["goal"] = request.Goal
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateCollaborationGroup"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/updateCollaborationGroup"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateCollaborationGroupResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Replaces the entire list of attached digital employees based on the current workspace version. Omitting an attached digital employee detaches it from the workspace. You can query the storage management summary before committing.
//
// Description:
//
// Replaces the entire list of bound digital employees based on the workspace version. Bound digital employees omitted from the list are unbound.
//
// @param tmpReq - UpdateCollaborationGroupAgentsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateCollaborationGroupAgentsResponse
func (client *Client) UpdateCollaborationGroupAgentsWithContext(ctx context.Context, tmpReq *UpdateCollaborationGroupAgentsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateCollaborationGroupAgentsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpdateCollaborationGroupAgentsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.AgentNames) {
		request.AgentNamesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.AgentNames, dara.String("agentNames"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AgentNamesShrink) {
		body["agentNames"] = request.AgentNamesShrink
	}

	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.ExpectedVersion) {
		body["expectedVersion"] = request.ExpectedVersion
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateCollaborationGroupAgents"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/updateCollaborationGroupAgents"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateCollaborationGroupAgentsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the basic information of a user\\"s personal directory.
//
// Description:
//
// ## Request description
//
// This API operation updates the personal directory information of a specified user, including the name, description, and parent directory. When making a request, ensure that the directory corresponding to the provided directoryId exists and belongs to the current user. Additionally, if the name or path of the directory is changed, the system automatically and recursively updates the paths of all subdirectories to maintain consistency. Note that when adjusting the parent directory, you must ensure the validity of the new parent directory. Specifically, the new parent directory cannot be the directory itself or cause a circular reference.
//
// - **Security constraints**: The tenant_id and user_id must be derived from the authenticated identity.
//
// - **Permission requirements**: Performing this operation requires the corresponding Resource Access Management (RAM) permissions.
//
// - **Request parameters**:
//
//   - directoryId: Required. The unique identifier of the directory to be updated.
//
//   - name: Optional. The new name of the directory.
//
//   - description: Optional. The new description of the directory.
//
//   - parentId: Optional. The ID of the new parent directory.
//
//   - path: Optional. If specified, the paths of the current directory and all its subdirectories are updated in a cascading manner.
//
// @param request - UpdateDirectoryRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateDirectoryResponse
func (client *Client) UpdateDirectoryWithContext(ctx context.Context, request *UpdateDirectoryRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateDirectoryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.ParentId) {
		body["parentId"] = request.ParentId
	}

	if !dara.IsNil(request.Path) {
		body["path"] = request.Path
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateDirectory"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/updateDirectory"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateDirectoryResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the basic information of a semantic graph.
//
// Description:
//
// Quickly updates the metadata (displayName or businessProfile) of a graph through OpenAPI and synchronously updates the active record.
//
//	You must specify at least one of displayName and businessProfile. Otherwise, the ERR.GraphSchema.QuickUpdateNoFieldsToUpdate error is returned.
//
//	Error codes:
//
//	- ERR.GraphSchema.QuickUpdateNoFieldsToUpdate: No updatable fields are specified.
//
//	- ERR.GraphSchema.GraphNameInvalid: The graph name is invalid.
//
//	- ERR.GraphSchema.GraphSchemaNotFound: The graph does not exist.
//
//	- ERR.GraphSchema.DisplayNameInvalid: The display name is invalid or duplicate.
//
// @param request - UpdateGraphInfoRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateGraphInfoResponse
func (client *Client) UpdateGraphInfoWithContext(ctx context.Context, request *UpdateGraphInfoRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateGraphInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.BusinessProfile) {
		body["businessProfile"] = request.BusinessProfile
	}

	if !dara.IsNil(request.DisplayName) {
		body["displayName"] = request.DisplayName
	}

	if !dara.IsNil(request.GraphName) {
		body["graphName"] = request.GraphName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateGraphInfo"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/updateGraphInfo"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateGraphInfoResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies a material directory in a collaboration workspace.
//
// Description:
//
// Only the folder creator or a workspace administrator with storage management permissions who is an active member can modify the folder. Internal root folders and referenced folders cannot be modified. An empty character string clears the description, while null or an omitted value leaves it unchanged. At least one of the name or description parameters must be non-null.
//
// @param request - UpdateGroupDirectoryRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateGroupDirectoryResponse
func (client *Client) UpdateGroupDirectoryWithContext(ctx context.Context, request *UpdateGroupDirectoryRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateGroupDirectoryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.GroupId) {
		body["groupId"] = request.GroupId
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateGroupDirectory"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/updateGroupDirectory"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateGroupDirectoryResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the body of a collaboration workspace material.
//
// Description:
//
// Valid members who are the creator or workspace administrators with storage management permissions can edit physical materials. References are read-only. TEXT and local txt/md formats are generally supported. Leading and trailing whitespaces are removed from TEXT. Existing materials with skip_parse continue to follow the parsing exemption and local file name extension rules.
//
// @param request - UpdateGroupSourceContentRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateGroupSourceContentResponse
func (client *Client) UpdateGroupSourceContentWithContext(ctx context.Context, request *UpdateGroupSourceContentRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateGroupSourceContentResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Content) {
		body["content"] = request.Content
	}

	if !dara.IsNil(request.ForceSync) {
		body["forceSync"] = request.ForceSync
	}

	if !dara.IsNil(request.GroupId) {
		body["groupId"] = request.GroupId
	}

	if !dara.IsNil(request.SourceId) {
		body["sourceId"] = request.SourceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateGroupSourceContent"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/updateGroupSourceContent"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateGroupSourceContentResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the information of a specified enterprise knowledge base directory, including the name, description, and parent directory.
//
// Description:
//
// ## Request description
//
// - This operation is used to modify a directory in the enterprise knowledge base.
//
// - You must have the `DEVELOPMENT_KB_MANAGE` feature permission to call this API operation.
//
// - The `tenantId` parameter is optional. If it is not provided, the tenant ID of the caller is used by default.
//
// - The `directoryId` of the directory to be modified is required. The `name`, `description`, and `parentDirectoryId` parameters are optional. If they are not provided, these fields remain unchanged.
//
// - When a new `parentDirectoryId` is specified, the system checks whether the new parent directory belongs to the current tenant and does not cause circular reference issues.
//
// - For security, this API operation supports multiple authentication methods (AK, BearerToken, and APP) and enables RAM permission control and operation auditing.
//
// @param request - UpdateKnowledgeBaseDirectoryRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateKnowledgeBaseDirectoryResponse
func (client *Client) UpdateKnowledgeBaseDirectoryWithContext(ctx context.Context, request *UpdateKnowledgeBaseDirectoryRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateKnowledgeBaseDirectoryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.ParentDirectoryId) {
		body["parentDirectoryId"] = request.ParentDirectoryId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateKnowledgeBaseDirectory"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/updateKnowledgeBaseDirectory"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateKnowledgeBaseDirectoryResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Saves the LLM Wiki (OKF) switch and automatic execution schedule for a standard enterprise knowledge base, and returns the saved configuration and task status.
//
// Description:
//
// Requires an active member identity in the current tenant and knowledge base management permissions for the target knowledge base. Invoke GetKnowledgeBaseSmartIndexConfiguration first to obtain the revision, and use expectedRevision to prevent concurrent overwrites. This operation performs a full save. Omitting cronExpression changes the schedule to manual. To retain the original schedule, you must commit both cronExpression and timezone. Switching from disabled to enabled creates a new artifact directory, an asynchronous full build task, and a bill. If the quota pre-check fails, the system will deny the enabling request. Keeping it enabled only updates the schedule and does not proactively trigger new builds. You cannot toggle the switch when you execute the task. If artifacts exist when disabled, asynchronous cleanup is initiated, and you cannot re-enable it until cleanup is complete. A successful save does not indicate that the build or billing is complete. The revision increments by 1 after each successful save. In case of a timeout, read the actual result first and do not blindly replay requests with old versions.
//
// @param request - UpdateKnowledgeBaseSmartIndexConfigurationRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateKnowledgeBaseSmartIndexConfigurationResponse
func (client *Client) UpdateKnowledgeBaseSmartIndexConfigurationWithContext(ctx context.Context, request *UpdateKnowledgeBaseSmartIndexConfigurationRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateKnowledgeBaseSmartIndexConfigurationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CronExpression) {
		body["cronExpression"] = request.CronExpression
	}

	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.Enabled) {
		body["enabled"] = request.Enabled
	}

	if !dara.IsNil(request.ExpectedRevision) {
		body["expectedRevision"] = request.ExpectedRevision
	}

	if !dara.IsNil(request.Timezone) {
		body["timezone"] = request.Timezone
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateKnowledgeBaseSmartIndexConfiguration"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/updateKnowledgeBaseSmartIndexConfiguration"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateKnowledgeBaseSmartIndexConfigurationResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the content of a resource in a self-managed enterprise knowledge base and triggers re-parsing.
//
// Description:
//
// ## Request description
//
// This operation allows you to update the content of a specified data source in an enterprise knowledge base and choose whether to wait synchronously for the parsing to complete. By setting the `forceSync` parameter, you can control whether the parsing process is executed synchronously or asynchronously. The default value is asynchronous processing.
//
// - **Note**: When the `content` field is an empty string, the original content is cleared.
//
// - **Permission requirements**: To call this operation, you must have the corresponding RAM operation permission (`winnexo:UpdateKnowledgeBaseSourceContent`).
//
// @param request - UpdateKnowledgeBaseSourceContentRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateKnowledgeBaseSourceContentResponse
func (client *Client) UpdateKnowledgeBaseSourceContentWithContext(ctx context.Context, request *UpdateKnowledgeBaseSourceContentRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateKnowledgeBaseSourceContentResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Content) {
		body["content"] = request.Content
	}

	if !dara.IsNil(request.ForceSync) {
		body["forceSync"] = request.ForceSync
	}

	if !dara.IsNil(request.SourceId) {
		body["sourceId"] = request.SourceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateKnowledgeBaseSourceContent"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/updateKnowledgeBaseSourceContent"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateKnowledgeBaseSourceContentResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the resource tags of a specified data source in an enterprise knowledge base.
//
// Description:
//
// ## Request description
//
// - This API operation is used to update the labels of a specific data source in an enterprise knowledge base.
//
// - Knowledge base management permissions are required to invoke this API operation.
//
// - The sourceTags parameter accepts a list of JSON character strings, such as `["tagA", "tagB"]`. If `null` is passed, all existing labels are cleared.
//
// - The update operation only affects the sourceTags and gmt_modified fields and does not trigger the process_source flow.
//
// - If the specified data source does not exist, an ERR.Robject.Source.NotFound fault is thrown.
//
// - This API operation uses AK, BearerToken, or APP to authenticate identities.
//
// - When invoking this API operation, ensure that tenant_id and user_id are derived from valid authentication identity information.
//
// @param request - UpdateKnowledgeBaseSourceTagsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateKnowledgeBaseSourceTagsResponse
func (client *Client) UpdateKnowledgeBaseSourceTagsWithContext(ctx context.Context, request *UpdateKnowledgeBaseSourceTagsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateKnowledgeBaseSourceTagsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.SourceId) {
		body["sourceId"] = request.SourceId
	}

	if !dara.IsNil(request.SourceTags) {
		body["sourceTags"] = request.SourceTags
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateKnowledgeBaseSourceTags"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/updateKnowledgeBaseSourceTags"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateKnowledgeBaseSourceTagsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the automatic memory collection toggle.
//
// Description:
//
// Manages personal or specified writing collaborative workspace memory based on the authenticated user. The workspace mode inherits the permissions of active members.
//
// @param request - UpdateMemoryAutoExtractionSwitchRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateMemoryAutoExtractionSwitchResponse
func (client *Client) UpdateMemoryAutoExtractionSwitchWithContext(ctx context.Context, request *UpdateMemoryAutoExtractionSwitchRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateMemoryAutoExtractionSwitchResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ClearExisting) {
		body["clearExisting"] = request.ClearExisting
	}

	if !dara.IsNil(request.Enabled) {
		body["enabled"] = request.Enabled
	}

	if !dara.IsNil(request.GroupId) {
		body["groupId"] = request.GroupId
	}

	if !dara.IsNil(request.OwnerType) {
		body["ownerType"] = request.OwnerType
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateMemoryAutoExtractionSwitch"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/updateMemoryAutoExtractionSwitch"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateMemoryAutoExtractionSwitchResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a scheduled task.
//
// Description:
//
// Updates a scheduled task.
//
// @param tmpReq - UpdateScheduledTaskRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateScheduledTaskResponse
func (client *Client) UpdateScheduledTaskWithContext(ctx context.Context, tmpReq *UpdateScheduledTaskRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateScheduledTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpdateScheduledTaskShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Description) {
		request.DescriptionShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Description, dara.String("description"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.DigitalEmployeeName) {
		request.DigitalEmployeeNameShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.DigitalEmployeeName, dara.String("digitalEmployeeName"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Segments) {
		request.SegmentsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Segments, dara.String("segments"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.TaskDetail) {
		request.TaskDetailShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TaskDetail, dara.String("taskDetail"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.TriggerConfig) {
		request.TriggerConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TriggerConfig, dara.String("triggerConfig"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.VisibleMemberUserIds) {
		request.VisibleMemberUserIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.VisibleMemberUserIds, dara.String("visibleMemberUserIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AutoPreference) {
		body["autoPreference"] = request.AutoPreference
	}

	if !dara.IsNil(request.DescriptionShrink) {
		body["description"] = request.DescriptionShrink
	}

	if !dara.IsNil(request.DigitalEmployeeNameShrink) {
		body["digitalEmployeeName"] = request.DigitalEmployeeNameShrink
	}

	if !dara.IsNil(request.IsOpen) {
		body["isOpen"] = request.IsOpen
	}

	if !dara.IsNil(request.Model) {
		body["model"] = request.Model
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.OutputMode) {
		body["outputMode"] = request.OutputMode
	}

	if !dara.IsNil(request.SegmentsShrink) {
		body["segments"] = request.SegmentsShrink
	}

	if !dara.IsNil(request.TaskDetailShrink) {
		body["taskDetail"] = request.TaskDetailShrink
	}

	if !dara.IsNil(request.TaskId) {
		body["taskId"] = request.TaskId
	}

	if !dara.IsNil(request.TriggerConfigShrink) {
		body["triggerConfig"] = request.TriggerConfigShrink
	}

	if !dara.IsNil(request.Visibility) {
		body["visibility"] = request.Visibility
	}

	if !dara.IsNil(request.VisibleMemberUserIdsShrink) {
		body["visibleMemberUserIds"] = request.VisibleMemberUserIdsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateScheduledTask"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/updateScheduledTask"),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateScheduledTaskResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Replaces the configuration of a manual task by version without affecting historical execution records or triggering a run.
//
// Description:
//
// Replaces the configuration of a manual task by version without affecting historical execution records or triggering a run.
//
// @param tmpReq - UpdateSessionScanTaskRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateSessionScanTaskResponse
func (client *Client) UpdateSessionScanTaskWithContext(ctx context.Context, tmpReq *UpdateSessionScanTaskRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateSessionScanTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpdateSessionScanTaskShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Agents) {
		request.AgentsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Agents, dara.String("agents"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Analysis) {
		request.AnalysisShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Analysis, dara.String("analysis"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.FixedWindow) {
		request.FixedWindowShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.FixedWindow, dara.String("fixedWindow"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Scope) {
		request.ScopeShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Scope, dara.String("scope"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AgentsShrink) {
		body["agents"] = request.AgentsShrink
	}

	if !dara.IsNil(request.AllPositions) {
		body["allPositions"] = request.AllPositions
	}

	if !dara.IsNil(request.AnalysisShrink) {
		body["analysis"] = request.AnalysisShrink
	}

	if !dara.IsNil(request.AnalysisType) {
		body["analysisType"] = request.AnalysisType
	}

	if !dara.IsNil(request.ConfirmScopeChange) {
		body["confirmScopeChange"] = request.ConfirmScopeChange
	}

	if !dara.IsNil(request.DefinitionId) {
		body["definitionId"] = request.DefinitionId
	}

	if !dara.IsNil(request.ExecutionMode) {
		body["executionMode"] = request.ExecutionMode
	}

	if !dara.IsNil(request.FixedWindowShrink) {
		body["fixedWindow"] = request.FixedWindowShrink
	}

	if !dara.IsNil(request.GraphName) {
		body["graphName"] = request.GraphName
	}

	if !dara.IsNil(request.IncludeCollaboration) {
		body["includeCollaboration"] = request.IncludeCollaboration
	}

	if !dara.IsNil(request.MaxRetryCount) {
		body["maxRetryCount"] = request.MaxRetryCount
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.ScopeShrink) {
		body["scope"] = request.ScopeShrink
	}

	if !dara.IsNil(request.Version) {
		body["version"] = request.Version
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateSessionScanTask"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/updateSessionScanTask"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateSessionScanTaskResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the sharing status, scope, or output link.
//
// Description:
//
// Updates the sharing status and scope of a session or output item. Only output items support refreshing the sharing link. For session targets, use sessionId. For output targets, use outputItemId or a combination of sessionId and outputItemName.
//
// @param tmpReq - UpdateShareRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateShareResponse
func (client *Client) UpdateShareWithContext(ctx context.Context, tmpReq *UpdateShareRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateShareResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpdateShareShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ShareUserGroupIds) {
		request.ShareUserGroupIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ShareUserGroupIds, dara.String("shareUserGroupIds"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.ShareUserIds) {
		request.ShareUserIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ShareUserIds, dara.String("shareUserIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.OutputItemId) {
		body["outputItemId"] = request.OutputItemId
	}

	if !dara.IsNil(request.OutputItemName) {
		body["outputItemName"] = request.OutputItemName
	}

	if !dara.IsNil(request.RefreshShareLink) {
		body["refreshShareLink"] = request.RefreshShareLink
	}

	if !dara.IsNil(request.SessionId) {
		body["sessionId"] = request.SessionId
	}

	if !dara.IsNil(request.ShareAccessType) {
		body["shareAccessType"] = request.ShareAccessType
	}

	if !dara.IsNil(request.ShareEnabled) {
		body["shareEnabled"] = request.ShareEnabled
	}

	if !dara.IsNil(request.ShareUserGroupIdsShrink) {
		body["shareUserGroupIds"] = request.ShareUserGroupIdsShrink
	}

	if !dara.IsNil(request.ShareUserIdsShrink) {
		body["shareUserIds"] = request.ShareUserIdsShrink
	}

	if !dara.IsNil(request.TargetType) {
		body["targetType"] = request.TargetType
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateShare"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/updateShare"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateShareResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the content of an editable data source within a tenant and triggers re-parsing.
//
// Description:
//
// ## Request description
//
// - This API updates the content of a specified data source within a tenant and triggers synchronous or asynchronous re-parsing of the data source as needed.
//
// - `tenant_id` and `user_id` are used only for authentication and do not participate in actual business logic processing.
//
// - When the provided content is an empty string, the system performs the operation according to the existing service contract.
//
// - If the specified data source does not exist, a standard NotFound error is returned. Other exceptions are handled by the global exception chain.
//
// - You can set the `forceSync` parameter to specify whether to wait for the parsing process to complete. By default, the task is enqueued asynchronously.
//
// @param request - UpdateSourceContentRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateSourceContentResponse
func (client *Client) UpdateSourceContentWithContext(ctx context.Context, request *UpdateSourceContentRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateSourceContentResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Content) {
		body["content"] = request.Content
	}

	if !dara.IsNil(request.ForceSync) {
		body["forceSync"] = request.ForceSync
	}

	if !dara.IsNil(request.SourceId) {
		body["sourceId"] = request.SourceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateSourceContent"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/updateSourceContent"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateSourceContentResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the directory information of an enterprise knowledge base and modifies the digital employee association and AI version summary configurations for a standard enterprise root directory.
//
// Description:
//
// Requires management permissions on the target knowledge base. For a standard enterprise root directory, directory information, digital employee associations, and version summaries can be saved simultaneously. If validation or writing fails, the entire operation is rolled back. When modifying configurations, you cannot pass a non-null parentId to move the directory to a subdirectory. Omitted or null configuration fields retain their original values. false and empty arrays are treated as explicit configuration values. Smart indexes are saved separately by calling UpdateKnowledgeBaseSmartIndexConfiguration. The two calls do not form a cross-API transaction.
//
// @param tmpReq - UpdateTenantDirectoryRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateTenantDirectoryResponse
func (client *Client) UpdateTenantDirectoryWithContext(ctx context.Context, tmpReq *UpdateTenantDirectoryRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateTenantDirectoryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpdateTenantDirectoryShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.OperatingObjectNames) {
		request.OperatingObjectNamesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.OperatingObjectNames, dara.String("operatingObjectNames"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ChangeRecordEnabled) {
		body["changeRecordEnabled"] = request.ChangeRecordEnabled
	}

	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DirectoryId) {
		body["directoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.OoVisibilityMode) {
		body["ooVisibilityMode"] = request.OoVisibilityMode
	}

	if !dara.IsNil(request.OperatingObjectNamesShrink) {
		body["operatingObjectNames"] = request.OperatingObjectNamesShrink
	}

	if !dara.IsNil(request.ParentId) {
		body["parentId"] = request.ParentId
	}

	if !dara.IsNil(request.Path) {
		body["path"] = request.Path
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateTenantDirectory"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/updateTenantDirectory"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateTenantDirectoryResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies user information, including enabling or disabling the user.
//
// Description:
//
// Modifies user information.
//
//	Workflow:
//
//	1. Parse roleCodes into role_ids.
//
//	2. If isActive changes, switch the status first, including protection for the last super administrator.
//
//	3. Call update_tenant_member to modify other fields such as displayName, roleCodes, and userGroupIds.
//
//	4. Return HTTP 200 if all steps succeed.
//
//	Execution sequence:
//
//	- The isActive status change is written before other fields. The two steps are not in the same transaction.
//
//	- If validation fails, such as protection for the last super administrator, an exception is thrown and subsequent steps are not executed.
//
//	- If the isActive change is persisted to the database but a subsequent step throws an exception, the isActive change is not rolled back.
//
// @param tmpReq - UpdateUserRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateUserResponse
func (client *Client) UpdateUserWithContext(ctx context.Context, tmpReq *UpdateUserRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpdateUserShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.RoleCodes) {
		request.RoleCodesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.RoleCodes, dara.String("roleCodes"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.UserGroupIds) {
		request.UserGroupIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.UserGroupIds, dara.String("userGroupIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DisplayName) {
		body["displayName"] = request.DisplayName
	}

	if !dara.IsNil(request.IsActive) {
		body["isActive"] = request.IsActive
	}

	if !dara.IsNil(request.RoleCodesShrink) {
		body["roleCodes"] = request.RoleCodesShrink
	}

	if !dara.IsNil(request.UserGroupIdsShrink) {
		body["userGroupIds"] = request.UserGroupIdsShrink
	}

	if !dara.IsNil(request.WnUserId) {
		body["wnUserId"] = request.WnUserId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateUser"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/updateUser"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateUserResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the name, description, and parent relationship of a specified user group.
//
// Description:
//
// ## Request description
//
// This operation supports atomic updates to user group information, including but not limited to the user group name, description, and its position in the organizational structure (by setting a new parent user group ID or moving it to the root node). Note that when attempting to move a user group to the root node, you must not provide a non-null `parentId` value at the same time. Additionally, if you do not want to modify certain fields (such as `userGroupName` or `description`), you can omit these parameters.
//
// @param request - UpdateUserGroupRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateUserGroupResponse
func (client *Client) UpdateUserGroupWithContext(ctx context.Context, request *UpdateUserGroupRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateUserGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.MoveToRoot) {
		body["moveToRoot"] = request.MoveToRoot
	}

	if !dara.IsNil(request.ParentId) {
		body["parentId"] = request.ParentId
	}

	if !dara.IsNil(request.UserGroupId) {
		body["userGroupId"] = request.UserGroupId
	}

	if !dara.IsNil(request.UserGroupName) {
		body["userGroupName"] = request.UserGroupName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateUserGroup"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/updateUserGroup"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateUserGroupResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates specific fields of the current user information and returns the complete user information.
//
// Description:
//
// ## Request description
//
// - This API allows callers to update some or all optional fields of a specified user. Fields that are not provided retain their original values.
//
// - You can specify the tenant ID by using the tenantId parameter. If this parameter is omitted, the default tenant of the caller is used.
//
// - After a successful update, the response body contains the complete user information object.
//
// - This API requires authentication and supports three security schemes: AK, BearerToken, and APP.
//
// - The API consumes JSON format and is available only over HTTPS.
//
// - Note: The profileRoleInfo field is valid only when the user role is set to Others. It is used to describe the specific role information of the user.
//
// @param request - UpdateUserInfoRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateUserInfoResponse
func (client *Client) UpdateUserInfoWithContext(ctx context.Context, request *UpdateUserInfoRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateUserInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Avatar) {
		body["avatar"] = request.Avatar
	}

	if !dara.IsNil(request.LanguagePreference) {
		body["languagePreference"] = request.LanguagePreference
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.Offering) {
		body["offering"] = request.Offering
	}

	if !dara.IsNil(request.ProfileRoleInfo) {
		body["profileRoleInfo"] = request.ProfileRoleInfo
	}

	if !dara.IsNil(request.SelfIntroduction) {
		body["selfIntroduction"] = request.SelfIntroduction
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateUserInfo"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/updateUserInfo"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateUserInfoResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a work item using optimistic versioning. If workflowTemplateIds is not specified, the existing bindings are retained.
//
// Description:
//
// Updates a work item using optimistic versioning. If workflowTemplateIds is not specified, the existing bindings are retained.
//
// @param tmpReq - UpdateWorkItemRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateWorkItemResponse
func (client *Client) UpdateWorkItemWithContext(ctx context.Context, tmpReq *UpdateWorkItemRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateWorkItemResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpdateWorkItemShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Attachments) {
		request.AttachmentsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Attachments, dara.String("attachments"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.CollaboratorUserIds) {
		request.CollaboratorUserIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CollaboratorUserIds, dara.String("collaboratorUserIds"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.WorkflowTemplateIds) {
		request.WorkflowTemplateIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.WorkflowTemplateIds, dara.String("workflowTemplateIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AcceptanceCriteria) {
		body["acceptanceCriteria"] = request.AcceptanceCriteria
	}

	if !dara.IsNil(request.AttachmentsShrink) {
		body["attachments"] = request.AttachmentsShrink
	}

	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.CollaboratorUserIdsShrink) {
		body["collaboratorUserIds"] = request.CollaboratorUserIdsShrink
	}

	if !dara.IsNil(request.ConversationId) {
		body["conversationId"] = request.ConversationId
	}

	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.ExpectedVersion) {
		body["expectedVersion"] = request.ExpectedVersion
	}

	if !dara.IsNil(request.OwnerUserId) {
		body["ownerUserId"] = request.OwnerUserId
	}

	if !dara.IsNil(request.Priority) {
		body["priority"] = request.Priority
	}

	if !dara.IsNil(request.Title) {
		body["title"] = request.Title
	}

	if !dara.IsNil(request.WorkItemId) {
		body["workItemId"] = request.WorkItemId
	}

	if !dara.IsNil(request.WorkflowTemplateIdsShrink) {
		body["workflowTemplateIds"] = request.WorkflowTemplateIdsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateWorkItem"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/updateWorkItem"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateWorkItemResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the executor and model configurations of a workflow node.
//
// @param tmpReq - UpdateWorkflowNodeConfigurationRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateWorkflowNodeConfigurationResponse
func (client *Client) UpdateWorkflowNodeConfigurationWithContext(ctx context.Context, tmpReq *UpdateWorkflowNodeConfigurationRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateWorkflowNodeConfigurationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpdateWorkflowNodeConfigurationShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Executor) {
		request.ExecutorShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Executor, dara.String("executor"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.ResponsibleUserIds) {
		request.ResponsibleUserIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ResponsibleUserIds, dara.String("responsibleUserIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.ExecutorShrink) {
		body["executor"] = request.ExecutorShrink
	}

	if !dara.IsNil(request.ExpectedVersion) {
		body["expectedVersion"] = request.ExpectedVersion
	}

	if !dara.IsNil(request.InstanceId) {
		body["instanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Model) {
		body["model"] = request.Model
	}

	if !dara.IsNil(request.NodeId) {
		body["nodeId"] = request.NodeId
	}

	if !dara.IsNil(request.ResponsibleUserIdsShrink) {
		body["responsibleUserIds"] = request.ResponsibleUserIdsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateWorkflowNodeConfiguration"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/updateWorkflowNodeConfiguration"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateWorkflowNodeConfigurationResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a workflow template by overwriting it with valid members. The last save takes effect.
//
// Description:
//
// Updates a workflow template by overwriting it with valid members. The last save takes effect.
//
// @param tmpReq - UpdateWorkflowTemplateRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateWorkflowTemplateResponse
func (client *Client) UpdateWorkflowTemplateWithContext(ctx context.Context, tmpReq *UpdateWorkflowTemplateRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateWorkflowTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpdateWorkflowTemplateShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Definition) {
		request.DefinitionShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Definition, dara.String("definition"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Action) {
		body["action"] = request.Action
	}

	if !dara.IsNil(request.CollaborationGroupId) {
		body["collaborationGroupId"] = request.CollaborationGroupId
	}

	if !dara.IsNil(request.DefinitionShrink) {
		body["definition"] = request.DefinitionShrink
	}

	if !dara.IsNil(request.SourceVersion) {
		body["sourceVersion"] = request.SourceVersion
	}

	if !dara.IsNil(request.TemplateId) {
		body["templateId"] = request.TemplateId
	}

	if !dara.IsNil(request.Version) {
		body["version"] = request.Version
	}

	if !dara.IsNil(request.VersionDescription) {
		body["versionDescription"] = request.VersionDescription
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateWorkflowTemplate"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/updateWorkflowTemplate"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateWorkflowTemplateResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Deprecated: OpenAPI UploadChatFile is deprecated
//
// Summary:
//
// Uploads a local file for a session.
//
// Description:
//
// ## Request description
//
// This API uploads temporary files for a session and uses the **file transfer upload*	- mode (fileTransfer). The file binary is not transmitted through the request body of this API. Instead, the file is first uploaded to Object Storage Service (OSS), and then the OSS URL is passed to the backend through the FileUrl request parameter. The backend retrieves the bytes from this URL, writes them to its own OSS, and creates a temporary file record for the session.
//
// ### Call methods
//
// - **Recommended**: Use the UploadChatFileAdvance method generated by the SDK and pass in the local file stream. The SDK automatically completes the transfer upload and backfills the FileUrl parameter.
//
// - **Direct upload**: Upload the file to an OSS URL accessible by the server, and then directly call this API and pass in the FileUrl parameter.
//
// ### Request parameters
//
// - **FileUrl**: Required. The OSS URL of the file. If you use the Advance method, the SDK automatically backfills this parameter. You do not need to manually assign a value.
//
// - **FileName**: Required. The original file name, including the extension, such as report.pdf. The OSS URL generated by the transfer does not contain the original file name. The backend determines the file extension and display name based on this parameter. Therefore, you must explicitly pass this parameter.
//
// - **ContentType**: Optional. The MIME type of the file. If this parameter is not passed, the file is processed as application/octet-stream.
//
// - **OperatingObjectName**: Optional. The namespace identifier of the agent, which determines the storage path of the file.
//
// ### Response parameters
//
// Returns the OSS object path objectName, the storage URL fileUrl, the public access URL filePublicUrl (valid for 1 hour), the file record ID fileRecordId, and other information. The uploadSignatureUrl parameter is always empty in this mode.
//
// @param request - UploadChatFileRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UploadChatFileResponse
func (client *Client) UploadChatFileWithContext(ctx context.Context, request *UploadChatFileRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UploadChatFileResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ContentType) {
		body["contentType"] = request.ContentType
	}

	if !dara.IsNil(request.FileName) {
		body["fileName"] = request.FileName
	}

	if !dara.IsNil(request.FileUrl) {
		body["fileUrl"] = request.FileUrl
	}

	if !dara.IsNil(request.OperatingObjectName) {
		body["operatingObjectName"] = request.OperatingObjectName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UploadChatFile"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/uploadChatFile"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UploadChatFileResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Uploads a Base64-encoded session file.
//
// Description:
//
// Submits a local attachment by using standard Base64 encoding with a maximum decoding limit of 50 MiB on the application side, and returns the session file record ID.
//
// @param request - UploadChatFileByBase64Request
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UploadChatFileByBase64Response
func (client *Client) UploadChatFileByBase64WithContext(ctx context.Context, request *UploadChatFileByBase64Request, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UploadChatFileByBase64Response, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ContentType) {
		body["contentType"] = request.ContentType
	}

	if !dara.IsNil(request.FileContentBase64) {
		body["fileContentBase64"] = request.FileContentBase64
	}

	if !dara.IsNil(request.FileName) {
		body["fileName"] = request.FileName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UploadChatFileByBase64"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/uploadChatFileByBase64"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UploadChatFileByBase64Response{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

func (client *Client) sendChatMessageWithSSECtx_opYieldFunc(_yield chan *SendChatMessageResponse, _yieldErr chan error, ctx context.Context, tmpReq *SendChatMessageRequest, headers map[string]*string, runtime *dara.RuntimeOptions) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err := tmpReq.Validate()
		if _err != nil {
			_yieldErr <- _err
			return
		}
	}
	request := &SendChatMessageShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ContextItems) {
		request.ContextItemsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ContextItems, dara.String("contextItems"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.DigitalEmployeeName) {
		request.DigitalEmployeeNameShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.DigitalEmployeeName, dara.String("digitalEmployeeName"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Files) {
		request.FilesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Files, dara.String("files"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.McpCredentialParameters) {
		request.McpCredentialParametersShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.McpCredentialParameters, dara.String("mcpCredentialParameters"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Segments) {
		request.SegmentsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Segments, dara.String("segments"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.TaskExecution) {
		request.TaskExecutionShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TaskExecution, dara.String("taskExecution"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AutoPreference) {
		body["autoPreference"] = request.AutoPreference
	}

	if !dara.IsNil(request.Content) {
		body["content"] = request.Content
	}

	if !dara.IsNil(request.ContentType) {
		body["contentType"] = request.ContentType
	}

	if !dara.IsNil(request.ContextItemsShrink) {
		body["contextItems"] = request.ContextItemsShrink
	}

	if !dara.IsNil(request.DigitalEmployeeNameShrink) {
		body["digitalEmployeeName"] = request.DigitalEmployeeNameShrink
	}

	if !dara.IsNil(request.DirectChat) {
		body["directChat"] = request.DirectChat
	}

	if !dara.IsNil(request.DirectMaxHistoryRounds) {
		body["directMaxHistoryRounds"] = request.DirectMaxHistoryRounds
	}

	if !dara.IsNil(request.EnableWebSearch) {
		body["enableWebSearch"] = request.EnableWebSearch
	}

	if !dara.IsNil(request.FilesShrink) {
		body["files"] = request.FilesShrink
	}

	if !dara.IsNil(request.Locale) {
		body["locale"] = request.Locale
	}

	if !dara.IsNil(request.McpCredentialParametersShrink) {
		body["mcpCredentialParameters"] = request.McpCredentialParametersShrink
	}

	if !dara.IsNil(request.Model) {
		body["model"] = request.Model
	}

	if !dara.IsNil(request.ReuseLastSession) {
		body["reuseLastSession"] = request.ReuseLastSession
	}

	if !dara.IsNil(request.SegmentsShrink) {
		body["segments"] = request.SegmentsShrink
	}

	if !dara.IsNil(request.SessionId) {
		body["sessionId"] = request.SessionId
	}

	if !dara.IsNil(request.Stream) {
		body["stream"] = request.Stream
	}

	if !dara.IsNil(request.TaskExecutionShrink) {
		body["taskExecution"] = request.TaskExecutionShrink
	}

	if !dara.IsNil(request.ThinkingEnabled) {
		body["thinkingEnabled"] = request.ThinkingEnabled
	}

	if !dara.IsNil(request.ThinkingLevel) {
		body["thinkingLevel"] = request.ThinkingLevel
	}

	if !dara.IsNil(request.WorkMode) {
		body["workMode"] = request.WorkMode
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SendChatMessage"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/sendChatMessage"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	sseResp := make(chan *openapi.SSEResponse, 1)
	go client.CallSSEApiWithCtx(ctx, params, req, runtime, sseResp, _yieldErr)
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

func (client *Client) streamChatMessageWithSSECtx_opYieldFunc(_yield chan *StreamChatMessageResponse, _yieldErr chan error, ctx context.Context, messageId *string, request *StreamChatMessageRequest, headers map[string]*string, runtime *dara.RuntimeOptions) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err := request.Validate()
		if _err != nil {
			_yieldErr <- _err
			return
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppToken) {
		query["appToken"] = request.AppToken
	}

	if !dara.IsNil(request.LastEventId) {
		query["lastEventId"] = request.LastEventId
	}

	if !dara.IsNil(request.OpsUserCode) {
		query["opsUserCode"] = request.OpsUserCode
	}

	if !dara.IsNil(request.OpsUserId) {
		query["opsUserId"] = request.OpsUserId
	}

	if !dara.IsNil(request.TenantId) {
		query["tenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("StreamChatMessage"),
		Version:     dara.String("2026-05-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/streamChatMessage/" + dara.PercentEncode(dara.StringValue(messageId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	sseResp := make(chan *openapi.SSEResponse, 1)
	go client.CallSSEApiWithCtx(ctx, params, req, runtime, sseResp, _yieldErr)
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
