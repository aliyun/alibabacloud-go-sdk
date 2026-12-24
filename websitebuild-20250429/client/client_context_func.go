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
// Registers a mobile phone number logon method for a specified application instance and returns the logon method ID, masked phone number, and registration time.
//
// Description:
//
// Applies to cloud-native instances that support mobile phone number logon. Only the instance owner or a valid channel partner associated with the instance can call this operation. Currently, only PHONE_OTP is supported. Calling this operation only registers the phone number. The verification code is sent during the actual logon. If the same phone number is already registered, the original record is returned. Use the same ClientToken when you retry the same request.
//
// @param tmpReq - AddAppLoginMethodRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddAppLoginMethodResponse
func (client *Client) AddAppLoginMethodWithContext(ctx context.Context, tmpReq *AddAppLoginMethodRequest, runtime *dara.RuntimeOptions) (_result *AddAppLoginMethodResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &AddAppLoginMethodShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Config) {
		request.ConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Config, dara.String("Config"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.BizId) {
		query["BizId"] = request.BizId
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.ConfigShrink) {
		query["Config"] = request.ConfigShrink
	}

	if !dara.IsNil(request.Type) {
		query["Type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddAppLoginMethod"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddAppLoginMethodResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Aggregates site content.
//
// @param tmpReq - AggregateAppDatabaseRecordsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AggregateAppDatabaseRecordsResponse
func (client *Client) AggregateAppDatabaseRecordsWithContext(ctx context.Context, tmpReq *AggregateAppDatabaseRecordsRequest, runtime *dara.RuntimeOptions) (_result *AggregateAppDatabaseRecordsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &AggregateAppDatabaseRecordsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Filters) {
		request.FiltersShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Filters, dara.String("Filters"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.GroupBy) {
		request.GroupByShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.GroupBy, dara.String("GroupBy"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Metrics) {
		request.MetricsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Metrics, dara.String("Metrics"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.BizId) {
		query["BizId"] = request.BizId
	}

	if !dara.IsNil(request.DistinctField) {
		query["DistinctField"] = request.DistinctField
	}

	if !dara.IsNil(request.IncludeDeleted) {
		query["IncludeDeleted"] = request.IncludeDeleted
	}

	if !dara.IsNil(request.Limit) {
		query["Limit"] = request.Limit
	}

	if !dara.IsNil(request.Mode) {
		query["Mode"] = request.Mode
	}

	if !dara.IsNil(request.Table) {
		query["Table"] = request.Table
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.FiltersShrink) {
		body["Filters"] = request.FiltersShrink
	}

	if !dara.IsNil(request.GroupByShrink) {
		body["GroupBy"] = request.GroupByShrink
	}

	if !dara.IsNil(request.MetricsShrink) {
		body["Metrics"] = request.MetricsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AggregateAppDatabaseRecords"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AggregateAppDatabaseRecordsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs resource allocation of a Supabase instance.
//
// Description:
//
// Queries the information about the Supabase instance associated with a resource.
//
// @param request - AllocateSupabaseForAdminRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AllocateSupabaseForAdminResponse
func (client *Client) AllocateSupabaseForAdminWithContext(ctx context.Context, request *AllocateSupabaseForAdminRequest, runtime *dara.RuntimeOptions) (_result *AllocateSupabaseForAdminResponse, _err error) {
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

	if !dara.IsNil(request.Env) {
		query["Env"] = request.Env
	}

	if !dara.IsNil(request.OrderColumn) {
		query["OrderColumn"] = request.OrderColumn
	}

	if !dara.IsNil(request.OrderType) {
		query["OrderType"] = request.OrderType
	}

	if !dara.IsNil(request.PageNum) {
		query["PageNum"] = request.PageNum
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
		Action:      dara.String("AllocateSupabaseForAdmin"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AllocateSupabaseForAdminResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Grants a role to a user.
//
// Description:
//
// Queries the application instance information.
//
// @param request - AssignRbacUserRoleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AssignRbacUserRoleResponse
func (client *Client) AssignRbacUserRoleWithContext(ctx context.Context, request *AssignRbacUserRoleRequest, runtime *dara.RuntimeOptions) (_result *AssignRbacUserRoleResponse, _err error) {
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

	if !dara.IsNil(request.UserRoleData) {
		query["UserRoleData"] = request.UserRoleData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AssignRbacUserRole"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AssignRbacUserRoleResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Grants proxy-based O&M permissions for an application instance.
//
// @param request - AuthorizeAppProxyOpsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AuthorizeAppProxyOpsResponse
func (client *Client) AuthorizeAppProxyOpsWithContext(ctx context.Context, request *AuthorizeAppProxyOpsRequest, runtime *dara.RuntimeOptions) (_result *AuthorizeAppProxyOpsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ConversationId) {
		body["ConversationId"] = request.ConversationId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AuthorizeAppProxyOps"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AuthorizeAppProxyOpsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Checks resource usage in batches.
//
// Description:
//
// Manages the Supabase instance information associated with the resources.
//
// @param request - BatchCheckResourceMeasureRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BatchCheckResourceMeasureResponse
func (client *Client) BatchCheckResourceMeasureWithContext(ctx context.Context, request *BatchCheckResourceMeasureRequest, runtime *dara.RuntimeOptions) (_result *BatchCheckResourceMeasureResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BelongId) {
		query["BelongId"] = request.BelongId
	}

	if !dara.IsNil(request.BelongIdType) {
		query["BelongIdType"] = request.BelongIdType
	}

	if !dara.IsNil(request.BizType) {
		query["BizType"] = request.BizType
	}

	if !dara.IsNil(request.EspBizId) {
		query["EspBizId"] = request.EspBizId
	}

	if !dara.IsNil(request.OrderComponentParams) {
		query["OrderComponentParams"] = request.OrderComponentParams
	}

	if !dara.IsNil(request.ResourceCheckItems) {
		query["ResourceCheckItems"] = request.ResourceCheckItems
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("BatchCheckResourceMeasure"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &BatchCheckResourceMeasureResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates site content in batches.
//
// @param tmpReq - BatchUpdateAppDatabaseRecordsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BatchUpdateAppDatabaseRecordsResponse
func (client *Client) BatchUpdateAppDatabaseRecordsWithContext(ctx context.Context, tmpReq *BatchUpdateAppDatabaseRecordsRequest, runtime *dara.RuntimeOptions) (_result *BatchUpdateAppDatabaseRecordsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &BatchUpdateAppDatabaseRecordsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ExpectedRevisions) {
		request.ExpectedRevisionsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ExpectedRevisions, dara.String("ExpectedRevisions"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Filters) {
		request.FiltersShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Filters, dara.String("Filters"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Ids) {
		request.IdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Ids, dara.String("Ids"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Patch) {
		request.PatchShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Patch, dara.String("Patch"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.BizId) {
		query["BizId"] = request.BizId
	}

	if !dara.IsNil(request.Limit) {
		query["Limit"] = request.Limit
	}

	if !dara.IsNil(request.Table) {
		query["Table"] = request.Table
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ExpectedRevisionsShrink) {
		body["ExpectedRevisions"] = request.ExpectedRevisionsShrink
	}

	if !dara.IsNil(request.FiltersShrink) {
		body["Filters"] = request.FiltersShrink
	}

	if !dara.IsNil(request.IdsShrink) {
		body["Ids"] = request.IdsShrink
	}

	if !dara.IsNil(request.PatchShrink) {
		body["Patch"] = request.PatchShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("BatchUpdateAppDatabaseRecords"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &BatchUpdateAppDatabaseRecordsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Writes site content in batches.
//
// @param tmpReq - BatchUpsertAppDatabaseRecordsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BatchUpsertAppDatabaseRecordsResponse
func (client *Client) BatchUpsertAppDatabaseRecordsWithContext(ctx context.Context, tmpReq *BatchUpsertAppDatabaseRecordsRequest, runtime *dara.RuntimeOptions) (_result *BatchUpsertAppDatabaseRecordsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &BatchUpsertAppDatabaseRecordsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Records) {
		request.RecordsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Records, dara.String("Records"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.BizId) {
		query["BizId"] = request.BizId
	}

	if !dara.IsNil(request.ConflictKey) {
		query["ConflictKey"] = request.ConflictKey
	}

	if !dara.IsNil(request.Limit) {
		query["Limit"] = request.Limit
	}

	if !dara.IsNil(request.OnExisting) {
		query["OnExisting"] = request.OnExisting
	}

	if !dara.IsNil(request.Table) {
		query["Table"] = request.Table
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.RecordsShrink) {
		body["Records"] = request.RecordsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("BatchUpsertAppDatabaseRecords"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &BatchUpsertAppDatabaseRecordsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Binds a domain name to an application and automatically completes DNS resolution verification.
//
// @param request - BindAppDomainRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BindAppDomainResponse
func (client *Client) BindAppDomainWithContext(ctx context.Context, request *BindAppDomainRequest, runtime *dara.RuntimeOptions) (_result *BindAppDomainResponse, _err error) {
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

	if !dara.IsNil(request.DeployType) {
		query["DeployType"] = request.DeployType
	}

	if !dara.IsNil(request.DomainName) {
		query["DomainName"] = request.DomainName
	}

	if !dara.IsNil(request.DomainType) {
		query["DomainType"] = request.DomainType
	}

	if !dara.IsNil(request.Extend) {
		query["Extend"] = request.Extend
	}

	if !dara.IsNil(request.OperateType) {
		query["OperateType"] = request.OperateType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("BindAppDomain"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &BindAppDomainResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Verifies a verification code.
//
// Description:
//
// Retrieves the configuration information of the code generation plugin.
//
// @param request - CheckAppVerifyCodeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CheckAppVerifyCodeResponse
func (client *Client) CheckAppVerifyCodeWithContext(ctx context.Context, request *CheckAppVerifyCodeRequest, runtime *dara.RuntimeOptions) (_result *CheckAppVerifyCodeResponse, _err error) {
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

	if !dara.IsNil(request.Code) {
		query["Code"] = request.Code
	}

	if !dara.IsNil(request.Target) {
		query["Target"] = request.Target
	}

	if !dara.IsNil(request.Type) {
		query["Type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CheckAppVerifyCode"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CheckAppVerifyCodeResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Checks resource usage.
//
// Description:
//
// Queries the Supabase instance information corresponding to the resource.
//
// @param request - CheckResourceMeasureRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CheckResourceMeasureResponse
func (client *Client) CheckResourceMeasureWithContext(ctx context.Context, request *CheckResourceMeasureRequest, runtime *dara.RuntimeOptions) (_result *CheckResourceMeasureResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BelongId) {
		query["BelongId"] = request.BelongId
	}

	if !dara.IsNil(request.BelongIdType) {
		query["BelongIdType"] = request.BelongIdType
	}

	if !dara.IsNil(request.BizType) {
		query["BizType"] = request.BizType
	}

	if !dara.IsNil(request.DesiredTotal) {
		query["DesiredTotal"] = request.DesiredTotal
	}

	if !dara.IsNil(request.EspBizId) {
		query["EspBizId"] = request.EspBizId
	}

	if !dara.IsNil(request.OrderComponentParams) {
		query["OrderComponentParams"] = request.OrderComponentParams
	}

	if !dara.IsNil(request.ResourceCode) {
		query["ResourceCode"] = request.ResourceCode
	}

	if !dara.IsNil(request.ResourceValue) {
		query["ResourceValue"] = request.ResourceValue
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CheckResourceMeasure"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CheckResourceMeasureResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Validates user resource metering.
//
// Description:
//
// Queries the Supabase instance information corresponding to the resource.
//
// @param request - CheckUserResourceMeasureRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CheckUserResourceMeasureResponse
func (client *Client) CheckUserResourceMeasureWithContext(ctx context.Context, request *CheckUserResourceMeasureRequest, runtime *dara.RuntimeOptions) (_result *CheckUserResourceMeasureResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BelongId) {
		query["BelongId"] = request.BelongId
	}

	if !dara.IsNil(request.BelongIdType) {
		query["BelongIdType"] = request.BelongIdType
	}

	if !dara.IsNil(request.BizType) {
		query["BizType"] = request.BizType
	}

	if !dara.IsNil(request.DesiredTotal) {
		query["DesiredTotal"] = request.DesiredTotal
	}

	if !dara.IsNil(request.EspBizId) {
		query["EspBizId"] = request.EspBizId
	}

	if !dara.IsNil(request.OrderComponentParams) {
		query["OrderComponentParams"] = request.OrderComponentParams
	}

	if !dara.IsNil(request.ResourceCode) {
		query["ResourceCode"] = request.ResourceCode
	}

	if !dara.IsNil(request.ResourceValue) {
		query["ResourceValue"] = request.ResourceValue
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CheckUserResourceMeasure"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CheckUserResourceMeasureResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Converts a trial instance to a paid instance.
//
// Description:
//
// Queries application instance information.
//
// @param request - ConfirmAppInstanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ConfirmAppInstanceResponse
func (client *Client) ConfirmAppInstanceWithContext(ctx context.Context, request *ConfirmAppInstanceRequest, runtime *dara.RuntimeOptions) (_result *ConfirmAppInstanceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationType) {
		query["ApplicationType"] = request.ApplicationType
	}

	if !dara.IsNil(request.AutoRenew) {
		query["AutoRenew"] = request.AutoRenew
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.DeployArea) {
		query["DeployArea"] = request.DeployArea
	}

	if !dara.IsNil(request.Duration) {
		query["Duration"] = request.Duration
	}

	if !dara.IsNil(request.Extend) {
		query["Extend"] = request.Extend
	}

	if !dara.IsNil(request.PaymentType) {
		query["PaymentType"] = request.PaymentType
	}

	if !dara.IsNil(request.PricingCycle) {
		query["PricingCycle"] = request.PricingCycle
	}

	if !dara.IsNil(request.Quantity) {
		query["Quantity"] = request.Quantity
	}

	if !dara.IsNil(request.SiteVersion) {
		query["SiteVersion"] = request.SiteVersion
	}

	if !dara.IsNil(request.TrialBizId) {
		query["TrialBizId"] = request.TrialBizId
	}

	if !dara.IsNil(request.Version) {
		query["Version"] = request.Version
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ConfirmAppInstance"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ConfirmAppInstanceResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Copies the plug-in configuration.
//
// Description:
//
// Retrieves the code generation plug-in configuration information.
//
// @param request - CopyAppPluginConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CopyAppPluginConfigResponse
func (client *Client) CopyAppPluginConfigWithContext(ctx context.Context, request *CopyAppPluginConfigRequest, runtime *dara.RuntimeOptions) (_result *CopyAppPluginConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.SourceBizId) {
		query["SourceBizId"] = request.SourceBizId
	}

	if !dara.IsNil(request.TargetBizId) {
		query["TargetBizId"] = request.TargetBizId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CopyAppPluginConfig"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CopyAppPluginConfigResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Asynchronously initiates a conversation with an AI agent.
//
// Description:
//
// The Wanxiaozhi 2.0 AI conversation.
//
// @param request - CreateAIStaffChatRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateAIStaffChatResponse
func (client *Client) CreateAIStaffChatWithContext(ctx context.Context, request *CreateAIStaffChatRequest, runtime *dara.RuntimeOptions) (_result *CreateAIStaffChatResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.BizId) {
		body["BizId"] = request.BizId
	}

	if !dara.IsNil(request.ChatId) {
		body["ChatId"] = request.ChatId
	}

	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.ConversationId) {
		body["ConversationId"] = request.ConversationId
	}

	if !dara.IsNil(request.Messages) {
		body["Messages"] = request.Messages
	}

	bodyFlat := map[string]interface{}{}
	if !dara.IsNil(request.MetaData) {
		bodyFlat["MetaData"] = request.MetaData
	}

	body = dara.ToMap(body,
		openapiutil.Query(bodyFlat))
	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateAIStaffChat"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateAIStaffChatResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an AI agent session.
//
// Description:
//
// Creates an AI session in Wanxiaozhi 2.0.
//
// @param request - CreateAIStaffConversationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateAIStaffConversationResponse
func (client *Client) CreateAIStaffConversationWithContext(ctx context.Context, request *CreateAIStaffConversationRequest, runtime *dara.RuntimeOptions) (_result *CreateAIStaffConversationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.KnowledgeBaseId) {
		body["KnowledgeBaseId"] = request.KnowledgeBaseId
	}

	if !dara.IsNil(request.Text) {
		body["Text"] = request.Text
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateAIStaffConversation"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateAIStaffConversationResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an application assistant agent.
//
// Description:
//
// Retrieves the configuration information of the code generation plugin.
//
// @param request - CreateAppAssistantAgentRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateAppAssistantAgentResponse
func (client *Client) CreateAppAssistantAgentWithContext(ctx context.Context, request *CreateAppAssistantAgentRequest, runtime *dara.RuntimeOptions) (_result *CreateAppAssistantAgentResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AgentName) {
		query["AgentName"] = request.AgentName
	}

	if !dara.IsNil(request.BizId) {
		query["BizId"] = request.BizId
	}

	if !dara.IsNil(request.PlatformType) {
		query["PlatformType"] = request.PlatformType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateAppAssistantAgent"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateAppAssistantAgentResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Generates the single sign-on URL for the application assistant agent.
//
// Description:
//
// Retrieves the configuration information of the code generation plug-in.
//
// @param request - CreateAppAssistantAgentSsoLoginRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateAppAssistantAgentSsoLoginResponse
func (client *Client) CreateAppAssistantAgentSsoLoginWithContext(ctx context.Context, request *CreateAppAssistantAgentSsoLoginRequest, runtime *dara.RuntimeOptions) (_result *CreateAppAssistantAgentSsoLoginResponse, _err error) {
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

	if !dara.IsNil(request.PlatformType) {
		query["PlatformType"] = request.PlatformType
	}

	if !dara.IsNil(request.TargetUrl) {
		query["TargetUrl"] = request.TargetUrl
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateAppAssistantAgentSsoLogin"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateAppAssistantAgentSsoLoginResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Initiates an AI conversation with WanXiaoZhi.
//
// @param request - CreateAppChatRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateAppChatResponse
func (client *Client) CreateAppChatWithSSECtx(ctx context.Context, request *CreateAppChatRequest, runtime *dara.RuntimeOptions, _yield chan *CreateAppChatResponse, _yieldErr chan error) {
	defer close(_yield)
	client.createAppChatWithSSECtx_opYieldFunc(_yield, _yieldErr, ctx, request, runtime)
	return
}

// Summary:
//
// Initiates an AI conversation with WanXiaoZhi.
//
// @param request - CreateAppChatRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateAppChatResponse
func (client *Client) CreateAppChatWithContext(ctx context.Context, request *CreateAppChatRequest, runtime *dara.RuntimeOptions) (_result *CreateAppChatResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.BotId) {
		body["BotId"] = request.BotId
	}

	if !dara.IsNil(request.ChatId) {
		body["ChatId"] = request.ChatId
	}

	if !dara.IsNil(request.ConversationId) {
		body["ConversationId"] = request.ConversationId
	}

	if !dara.IsNil(request.Messages) {
		body["Messages"] = request.Messages
	}

	if !dara.IsNil(request.MetaData) {
		body["MetaData"] = request.MetaData
	}

	if !dara.IsNil(request.SiteId) {
		body["SiteId"] = request.SiteId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateAppChat"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("string"),
	}
	_result = &CreateAppChatResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a site content record.
//
// @param tmpReq - CreateAppDatabaseRecordRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateAppDatabaseRecordResponse
func (client *Client) CreateAppDatabaseRecordWithContext(ctx context.Context, tmpReq *CreateAppDatabaseRecordRequest, runtime *dara.RuntimeOptions) (_result *CreateAppDatabaseRecordResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateAppDatabaseRecordShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Record) {
		request.RecordShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Record, dara.String("Record"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.BizId) {
		query["BizId"] = request.BizId
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.Table) {
		query["Table"] = request.Table
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.RecordShrink) {
		body["Record"] = request.RecordShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateAppDatabaseRecord"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateAppDatabaseRecordResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a website builder application instance.
//
// @param tmpReq - CreateAppInstanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateAppInstanceResponse
func (client *Client) CreateAppInstanceWithContext(ctx context.Context, tmpReq *CreateAppInstanceRequest, runtime *dara.RuntimeOptions) (_result *CreateAppInstanceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateAppInstanceShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Tags) {
		request.TagsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Tags, dara.String("Tags"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationType) {
		query["ApplicationType"] = request.ApplicationType
	}

	if !dara.IsNil(request.AutoRenew) {
		query["AutoRenew"] = request.AutoRenew
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.CreateAction) {
		query["CreateAction"] = request.CreateAction
	}

	if !dara.IsNil(request.DeployArea) {
		query["DeployArea"] = request.DeployArea
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.Duration) {
		query["Duration"] = request.Duration
	}

	if !dara.IsNil(request.Extend) {
		query["Extend"] = request.Extend
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.PaymentType) {
		query["PaymentType"] = request.PaymentType
	}

	if !dara.IsNil(request.PricingCycle) {
		query["PricingCycle"] = request.PricingCycle
	}

	if !dara.IsNil(request.Quantity) {
		query["Quantity"] = request.Quantity
	}

	if !dara.IsNil(request.SiteVersion) {
		query["SiteVersion"] = request.SiteVersion
	}

	if !dara.IsNil(request.Version) {
		query["Version"] = request.Version
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ResourceGroupId) {
		body["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.TagsShrink) {
		body["Tags"] = request.TagsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateAppInstance"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateAppInstanceResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a logon-free ticket.
//
// @param request - CreateAppInstanceTicketRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateAppInstanceTicketResponse
func (client *Client) CreateAppInstanceTicketWithContext(ctx context.Context, request *CreateAppInstanceTicketRequest, runtime *dara.RuntimeOptions) (_result *CreateAppInstanceTicketResponse, _err error) {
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

	if !dara.IsNil(request.ClientId) {
		query["ClientId"] = request.ClientId
	}

	if !dara.IsNil(request.Role) {
		query["Role"] = request.Role
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateAppInstanceTicket"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateAppInstanceTicketResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an LLM gateway API key for an application instance.
//
// Description:
//
// Retrieves the code generation plugin configuration information.
//
// @param request - CreateAppLlmApiKeyForPartnerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateAppLlmApiKeyForPartnerResponse
func (client *Client) CreateAppLlmApiKeyForPartnerWithContext(ctx context.Context, request *CreateAppLlmApiKeyForPartnerRequest, runtime *dara.RuntimeOptions) (_result *CreateAppLlmApiKeyForPartnerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.BizId) {
		body["BizId"] = request.BizId
	}

	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.Description) {
		body["Description"] = request.Description
	}

	if !dara.IsNil(request.IpWhiteList) {
		body["IpWhiteList"] = request.IpWhiteList
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateAppLlmApiKeyForPartner"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateAppLlmApiKeyForPartnerResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a message notification scenario.
//
// Description:
//
// Retrieves the configuration information of the code generation plug-in.
//
// @param request - CreateAppNotificationSceneRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateAppNotificationSceneResponse
func (client *Client) CreateAppNotificationSceneWithContext(ctx context.Context, request *CreateAppNotificationSceneRequest, runtime *dara.RuntimeOptions) (_result *CreateAppNotificationSceneResponse, _err error) {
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

	if !dara.IsNil(request.ButlerChannelTypesJson) {
		query["ButlerChannelTypesJson"] = request.ButlerChannelTypesJson
	}

	if !dara.IsNil(request.ButlerFieldsJson) {
		query["ButlerFieldsJson"] = request.ButlerFieldsJson
	}

	if !dara.IsNil(request.ChannelsJson) {
		query["ChannelsJson"] = request.ChannelsJson
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.EmailFieldsJson) {
		query["EmailFieldsJson"] = request.EmailFieldsJson
	}

	if !dara.IsNil(request.EmailLimitJson) {
		query["EmailLimitJson"] = request.EmailLimitJson
	}

	if !dara.IsNil(request.EmailRecipientIdsJson) {
		query["EmailRecipientIdsJson"] = request.EmailRecipientIdsJson
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.PhoneRecipientIdsJson) {
		query["PhoneRecipientIdsJson"] = request.PhoneRecipientIdsJson
	}

	if !dara.IsNil(request.SmsFieldsJson) {
		query["SmsFieldsJson"] = request.SmsFieldsJson
	}

	if !dara.IsNil(request.SmsLimitJson) {
		query["SmsLimitJson"] = request.SmsLimitJson
	}

	if !dara.IsNil(request.TableName) {
		query["TableName"] = request.TableName
	}

	if !dara.IsNil(request.TriggerEventsJson) {
		query["TriggerEventsJson"] = request.TriggerEventsJson
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateAppNotificationScene"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateAppNotificationSceneResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an application plug-in.
//
// Description:
//
// Retrieves the configuration information of the code generation plug-in.
//
// @param request - CreateAppPluginRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateAppPluginResponse
func (client *Client) CreateAppPluginWithContext(ctx context.Context, request *CreateAppPluginRequest, runtime *dara.RuntimeOptions) (_result *CreateAppPluginResponse, _err error) {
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

	if !dara.IsNil(request.DownloadUrl) {
		query["DownloadUrl"] = request.DownloadUrl
	}

	if !dara.IsNil(request.Extend) {
		query["Extend"] = request.Extend
	}

	if !dara.IsNil(request.Icon) {
		query["Icon"] = request.Icon
	}

	if !dara.IsNil(request.OssKey) {
		query["OssKey"] = request.OssKey
	}

	if !dara.IsNil(request.PluginId) {
		query["PluginId"] = request.PluginId
	}

	if !dara.IsNil(request.PluginName) {
		query["PluginName"] = request.PluginName
	}

	if !dara.IsNil(request.PluginVersion) {
		query["PluginVersion"] = request.PluginVersion
	}

	if !dara.IsNil(request.Tags) {
		query["Tags"] = request.Tags
	}

	if !dara.IsNil(request.Visibility) {
		query["Visibility"] = request.Visibility
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateAppPlugin"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateAppPluginResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables the Wanxiaozhi inspiration value service.
//
// Description:
//
// Retrieves the configuration information of the code generation plugin.
//
// @param request - CreateAppTokenServiceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateAppTokenServiceResponse
func (client *Client) CreateAppTokenServiceWithContext(ctx context.Context, request *CreateAppTokenServiceRequest, runtime *dara.RuntimeOptions) (_result *CreateAppTokenServiceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CreateAction) {
		query["CreateAction"] = request.CreateAction
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateAppTokenService"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateAppTokenServiceResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Requests a short-term password-free login link to the workbench for the designer currently assigned to the original design service order on behalf of the partner.
//
// @param request - CreateDesignLoginTicketForPartnerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDesignLoginTicketForPartnerResponse
func (client *Client) CreateDesignLoginTicketForPartnerWithContext(ctx context.Context, request *CreateDesignLoginTicketForPartnerRequest, runtime *dara.RuntimeOptions) (_result *CreateDesignLoginTicketForPartnerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DeliveryFlowId) {
		query["DeliveryFlowId"] = request.DeliveryFlowId
	}

	if !dara.IsNil(request.DesignerId) {
		query["DesignerId"] = request.DesignerId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ServiceBizId) {
		query["ServiceBizId"] = request.ServiceBizId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDesignLoginTicketForPartner"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDesignLoginTicketForPartnerResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Generates channel drafts for distribution.
//
// Description:
//
// Generates channel drafts for distribution.
//
// @param tmpReq - CreateDistributionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDistributionResponse
func (client *Client) CreateDistributionWithContext(ctx context.Context, tmpReq *CreateDistributionRequest, runtime *dara.RuntimeOptions) (_result *CreateDistributionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateDistributionShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Channels) {
		request.ChannelsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Channels, dara.String("Channels"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.ArticleId) {
		query["ArticleId"] = request.ArticleId
	}

	if !dara.IsNil(request.ChannelsShrink) {
		query["Channels"] = request.ChannelsShrink
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.ExpectedWebsiteDraftVersion) {
		query["ExpectedWebsiteDraftVersion"] = request.ExpectedWebsiteDraftVersion
	}

	if !dara.IsNil(request.TakeOverWebsite) {
		query["TakeOverWebsite"] = request.TakeOverWebsite
	}

	if !dara.IsNil(request.WebsiteId) {
		query["WebsiteId"] = request.WebsiteId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDistribution"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDistributionResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a resource plan.
//
// @param request - CreateInspirationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateInspirationResponse
func (client *Client) CreateInspirationWithContext(ctx context.Context, request *CreateInspirationRequest, runtime *dara.RuntimeOptions) (_result *CreateInspirationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Amountspec) {
		query["Amountspec"] = request.Amountspec
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.Duration) {
		query["Duration"] = request.Duration
	}

	if !dara.IsNil(request.Extend) {
		query["Extend"] = request.Extend
	}

	if !dara.IsNil(request.PaymentType) {
		query["PaymentType"] = request.PaymentType
	}

	if !dara.IsNil(request.PricingCycle) {
		query["PricingCycle"] = request.PricingCycle
	}

	if !dara.IsNil(request.Quantity) {
		query["Quantity"] = request.Quantity
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateInspiration"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateInspirationResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits a logo generation task.
//
// @param request - CreateLogoTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateLogoTaskResponse
func (client *Client) CreateLogoTaskWithContext(ctx context.Context, request *CreateLogoTaskRequest, runtime *dara.RuntimeOptions) (_result *CreateLogoTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.LogoVersion) {
		query["LogoVersion"] = request.LogoVersion
	}

	if !dara.IsNil(request.NegativePrompt) {
		query["NegativePrompt"] = request.NegativePrompt
	}

	if !dara.IsNil(request.Parameters) {
		query["Parameters"] = request.Parameters
	}

	if !dara.IsNil(request.Prompt) {
		query["Prompt"] = request.Prompt
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateLogoTask"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateLogoTaskResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a subfolder under a parent folder.
//
// @param request - CreateMaterialDirectoryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateMaterialDirectoryResponse
func (client *Client) CreateMaterialDirectoryWithContext(ctx context.Context, request *CreateMaterialDirectoryRequest, runtime *dara.RuntimeOptions) (_result *CreateMaterialDirectoryResponse, _err error) {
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

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.ParentDirectoryId) {
		query["ParentDirectoryId"] = request.ParentDirectoryId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateMaterialDirectory"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateMaterialDirectoryResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an organizational unit.
//
// Description:
//
// The Wanxiaozhi 2.0 AI conversation.
//
// @param request - CreateRbacOrgUnitRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateRbacOrgUnitResponse
func (client *Client) CreateRbacOrgUnitWithContext(ctx context.Context, request *CreateRbacOrgUnitRequest, runtime *dara.RuntimeOptions) (_result *CreateRbacOrgUnitResponse, _err error) {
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

	if !dara.IsNil(request.OrgUnitData) {
		query["OrgUnitData"] = request.OrgUnitData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateRbacOrgUnit"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateRbacOrgUnitResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates RBAC permissions.
//
// Description:
//
// Creates an AI session in Wanxiaozhi 2.0.
//
// @param request - CreateRbacPermissionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateRbacPermissionResponse
func (client *Client) CreateRbacPermissionWithContext(ctx context.Context, request *CreateRbacPermissionRequest, runtime *dara.RuntimeOptions) (_result *CreateRbacPermissionResponse, _err error) {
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

	if !dara.IsNil(request.PermissionData) {
		query["PermissionData"] = request.PermissionData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateRbacPermission"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateRbacPermissionResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an RBAC role.
//
// Description:
//
// Wanxiaozhi 2.0 AI conversation.
//
// @param request - CreateRbacRoleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateRbacRoleResponse
func (client *Client) CreateRbacRoleWithContext(ctx context.Context, request *CreateRbacRoleRequest, runtime *dara.RuntimeOptions) (_result *CreateRbacRoleResponse, _err error) {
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

	if !dara.IsNil(request.RoleData) {
		query["RoleData"] = request.RoleData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateRbacRole"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateRbacRoleResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Soft deletes site content records.
//
// @param request - DeleteAppDatabaseRecordRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteAppDatabaseRecordResponse
func (client *Client) DeleteAppDatabaseRecordWithContext(ctx context.Context, request *DeleteAppDatabaseRecordRequest, runtime *dara.RuntimeOptions) (_result *DeleteAppDatabaseRecordResponse, _err error) {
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

	if !dara.IsNil(request.CheckReferences) {
		query["CheckReferences"] = request.CheckReferences
	}

	if !dara.IsNil(request.ExpectedRevision) {
		query["ExpectedRevision"] = request.ExpectedRevision
	}

	if !dara.IsNil(request.Id) {
		query["Id"] = request.Id
	}

	if !dara.IsNil(request.Table) {
		query["Table"] = request.Table
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteAppDatabaseRecord"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteAppDatabaseRecordResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes the SSL certificate bound to a website.
//
// @param request - DeleteAppDomainCertificateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteAppDomainCertificateResponse
func (client *Client) DeleteAppDomainCertificateWithContext(ctx context.Context, request *DeleteAppDomainCertificateRequest, runtime *dara.RuntimeOptions) (_result *DeleteAppDomainCertificateResponse, _err error) {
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

	if !dara.IsNil(request.DomainName) {
		query["DomainName"] = request.DomainName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteAppDomainCertificate"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteAppDomainCertificateResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes the HTTP 301 status code record attached to a website.
//
// @param request - DeleteAppDomainRedirectRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteAppDomainRedirectResponse
func (client *Client) DeleteAppDomainRedirectWithContext(ctx context.Context, request *DeleteAppDomainRedirectRequest, runtime *dara.RuntimeOptions) (_result *DeleteAppDomainRedirectResponse, _err error) {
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

	if !dara.IsNil(request.DomainName) {
		query["DomainName"] = request.DomainName
	}

	if !dara.IsNil(request.RecordId) {
		query["RecordId"] = request.RecordId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteAppDomainRedirect"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteAppDomainRedirectResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a file.
//
// Description:
//
// Queries application instance information.
//
// @param request - DeleteAppFileRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteAppFileResponse
func (client *Client) DeleteAppFileWithContext(ctx context.Context, request *DeleteAppFileRequest, runtime *dara.RuntimeOptions) (_result *DeleteAppFileResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ConversationId) {
		body["ConversationId"] = request.ConversationId
	}

	if !dara.IsNil(request.FilePath) {
		body["FilePath"] = request.FilePath
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteAppFile"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteAppFileResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a file.
//
// Description:
//
// Queries application instance information.
//
// @param request - DeleteAppInstanceFileRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteAppInstanceFileResponse
func (client *Client) DeleteAppInstanceFileWithContext(ctx context.Context, request *DeleteAppInstanceFileRequest, runtime *dara.RuntimeOptions) (_result *DeleteAppInstanceFileResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConversationId) {
		query["ConversationId"] = request.ConversationId
	}

	if !dara.IsNil(request.FilePath) {
		query["FilePath"] = request.FilePath
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteAppInstanceFile"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteAppInstanceFileResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a message notification scenario.
//
// Description:
//
// Queries application instance information.
//
// @param request - DeleteAppNotificationSceneRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteAppNotificationSceneResponse
func (client *Client) DeleteAppNotificationSceneWithContext(ctx context.Context, request *DeleteAppNotificationSceneRequest, runtime *dara.RuntimeOptions) (_result *DeleteAppNotificationSceneResponse, _err error) {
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

	if !dara.IsNil(request.SceneId) {
		query["SceneId"] = request.SceneId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteAppNotificationScene"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteAppNotificationSceneResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an application plugin.
//
// @param request - DeleteAppPluginRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteAppPluginResponse
func (client *Client) DeleteAppPluginWithContext(ctx context.Context, request *DeleteAppPluginRequest, runtime *dara.RuntimeOptions) (_result *DeleteAppPluginResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.PluginId) {
		query["PluginId"] = request.PluginId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteAppPlugin"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteAppPluginResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a scenario recipient.
//
// Description:
//
// Queries application instance information.
//
// @param request - DeleteAppSceneRecipientRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteAppSceneRecipientResponse
func (client *Client) DeleteAppSceneRecipientWithContext(ctx context.Context, request *DeleteAppSceneRecipientRequest, runtime *dara.RuntimeOptions) (_result *DeleteAppSceneRecipientResponse, _err error) {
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

	if !dara.IsNil(request.RecipientId) {
		query["RecipientId"] = request.RecipientId
	}

	if !dara.IsNil(request.SceneId) {
		query["SceneId"] = request.SceneId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteAppSceneRecipient"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteAppSceneRecipientResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a Supabase key.
//
// Description:
//
// The Supabase instance information corresponding to the operated resource.
//
// @param request - DeleteAppSupabaseSecretsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteAppSupabaseSecretsResponse
func (client *Client) DeleteAppSupabaseSecretsWithContext(ctx context.Context, request *DeleteAppSupabaseSecretsRequest, runtime *dara.RuntimeOptions) (_result *DeleteAppSupabaseSecretsResponse, _err error) {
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

	if !dara.IsNil(request.KeysJson) {
		query["KeysJson"] = request.KeysJson
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteAppSupabaseSecrets"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteAppSupabaseSecretsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an asset folder.
//
// @param request - DeleteMaterialDirectoryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteMaterialDirectoryResponse
func (client *Client) DeleteMaterialDirectoryWithContext(ctx context.Context, request *DeleteMaterialDirectoryRequest, runtime *dara.RuntimeOptions) (_result *DeleteMaterialDirectoryResponse, _err error) {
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

	if !dara.IsNil(request.DirectoryId) {
		query["DirectoryId"] = request.DirectoryId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteMaterialDirectory"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteMaterialDirectoryResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a material generation task.
//
// @param tmpReq - DeleteMaterialTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteMaterialTaskResponse
func (client *Client) DeleteMaterialTaskWithContext(ctx context.Context, tmpReq *DeleteMaterialTaskRequest, runtime *dara.RuntimeOptions) (_result *DeleteMaterialTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DeleteMaterialTaskShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.TaskIds) {
		request.TaskIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TaskIds, dara.String("TaskIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.TaskIdsShrink) {
		query["TaskIds"] = request.TaskIdsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteMaterialTask"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteMaterialTaskResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an organizational unit.
//
// Description:
//
// Queries application instance information.
//
// @param request - DeleteRbacOrgUnitRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteRbacOrgUnitResponse
func (client *Client) DeleteRbacOrgUnitWithContext(ctx context.Context, request *DeleteRbacOrgUnitRequest, runtime *dara.RuntimeOptions) (_result *DeleteRbacOrgUnitResponse, _err error) {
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

	if !dara.IsNil(request.OrgUnitId) {
		query["OrgUnitId"] = request.OrgUnitId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteRbacOrgUnit"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteRbacOrgUnitResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes RBAC permissions.
//
// Description:
//
// Creates an AI session for Wanxiaozhi 2.0.
//
// @param request - DeleteRbacPermissionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteRbacPermissionResponse
func (client *Client) DeleteRbacPermissionWithContext(ctx context.Context, request *DeleteRbacPermissionRequest, runtime *dara.RuntimeOptions) (_result *DeleteRbacPermissionResponse, _err error) {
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

	if !dara.IsNil(request.PermissionId) {
		query["PermissionId"] = request.PermissionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteRbacPermission"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteRbacPermissionResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an RBAC role.
//
// Description:
//
// Queries the information of an application instance.
//
// @param request - DeleteRbacRoleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteRbacRoleResponse
func (client *Client) DeleteRbacRoleWithContext(ctx context.Context, request *DeleteRbacRoleRequest, runtime *dara.RuntimeOptions) (_result *DeleteRbacRoleResponse, _err error) {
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

	if !dara.IsNil(request.RoleId) {
		query["RoleId"] = request.RoleId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteRbacRole"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteRbacRoleResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the DNS resolution records of a website. Supports CNAME and verification resolution queries.
//
// @param request - DescribeAppDomainDnsRecordRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAppDomainDnsRecordResponse
func (client *Client) DescribeAppDomainDnsRecordWithContext(ctx context.Context, request *DescribeAppDomainDnsRecordRequest, runtime *dara.RuntimeOptions) (_result *DescribeAppDomainDnsRecordResponse, _err error) {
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

	if !dara.IsNil(request.DomainName) {
		query["DomainName"] = request.DomainName
	}

	if !dara.IsNil(request.Purpose) {
		query["Purpose"] = request.Purpose
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeAppDomainDnsRecord"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAppDomainDnsRecordResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Calls a general API operation.
//
// @param request - DispatchConsoleAPIForPartnerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DispatchConsoleAPIForPartnerResponse
func (client *Client) DispatchConsoleAPIForPartnerWithContext(ctx context.Context, request *DispatchConsoleAPIForPartnerRequest, runtime *dara.RuntimeOptions) (_result *DispatchConsoleAPIForPartnerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.LiveToken) {
		query["LiveToken"] = request.LiveToken
	}

	if !dara.IsNil(request.Operation) {
		query["Operation"] = request.Operation
	}

	if !dara.IsNil(request.Params) {
		query["Params"] = request.Params
	}

	if !dara.IsNil(request.Product) {
		query["Product"] = request.Product
	}

	if !dara.IsNil(request.SiteHost) {
		query["SiteHost"] = request.SiteHost
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DispatchConsoleAPIForPartner"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DispatchConsoleAPIForPartnerResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the plug-in configuration.
//
// @param request - EditPluginConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EditPluginConfigResponse
func (client *Client) EditPluginConfigWithContext(ctx context.Context, request *EditPluginConfigRequest, runtime *dara.RuntimeOptions) (_result *EditPluginConfigResponse, _err error) {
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

	if !dara.IsNil(request.PluginConfig) {
		query["PluginConfig"] = request.PluginConfig
	}

	if !dara.IsNil(request.PluginDesc) {
		query["PluginDesc"] = request.PluginDesc
	}

	if !dara.IsNil(request.PluginId) {
		query["PluginId"] = request.PluginId
	}

	if !dara.IsNil(request.PluginName) {
		query["PluginName"] = request.PluginName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EditPluginConfig"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EditPluginConfigResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Exports asset files.
//
// @param tmpReq - ExportMaterialFileRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ExportMaterialFileResponse
func (client *Client) ExportMaterialFileWithContext(ctx context.Context, tmpReq *ExportMaterialFileRequest, runtime *dara.RuntimeOptions) (_result *ExportMaterialFileResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ExportMaterialFileShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.FileIds) {
		request.FileIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.FileIds, dara.String("FileIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.BizId) {
		query["BizId"] = request.BizId
	}

	if !dara.IsNil(request.FileIdsShrink) {
		query["FileIds"] = request.FileIdsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ExportMaterialFile"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ExportMaterialFileResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Exports the RBAC configuration.
//
// Description:
//
// Queries the Supabase instance configuration for a resource.
//
// @param request - ExportRbacConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ExportRbacConfigResponse
func (client *Client) ExportRbacConfigWithContext(ctx context.Context, request *ExportRbacConfigRequest, runtime *dara.RuntimeOptions) (_result *ExportRbacConfigResponse, _err error) {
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

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ExportRbacConfig"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ExportRbacConfigResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Builds a PC sharing preview for an authorized design service site and queries the result based on the original preview publish order.
//
// @param request - GenerateAppInstanceShareUrlForPartnerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GenerateAppInstanceShareUrlForPartnerResponse
func (client *Client) GenerateAppInstanceShareUrlForPartnerWithContext(ctx context.Context, request *GenerateAppInstanceShareUrlForPartnerRequest, runtime *dara.RuntimeOptions) (_result *GenerateAppInstanceShareUrlForPartnerResponse, _err error) {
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

	if !dara.IsNil(request.PublishOrderId) {
		query["PublishOrderId"] = request.PublishOrderId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GenerateAppInstanceShareUrlForPartner"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GenerateAppInstanceShareUrlForPartnerResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the site preview URL for WanXiaoZhi 2.0.
//
// Description:
//
// Retrieves the site preview URL for WanXiaoZhi 2.0.
//
// @param request - GetAIStaffPreviewUrlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAIStaffPreviewUrlResponse
func (client *Client) GetAIStaffPreviewUrlWithContext(ctx context.Context, request *GetAIStaffPreviewUrlRequest, runtime *dara.RuntimeOptions) (_result *GetAIStaffPreviewUrlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ConversationId) {
		body["ConversationId"] = request.ConversationId
	}

	if !dara.IsNil(request.Restart) {
		body["Restart"] = request.Restart
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAIStaffPreviewUrl"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAIStaffPreviewUrlResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves encrypted zero-trust temporary credentials by role for authorized partners. Each call returns a temporary AccessKey ID, an AccessKey secret, and a security token.
//
// Description:
//
// Sign the request with an identity that is added to the partner whitelist and granted the websitebuild:GetAklessTmpIdentityForPartner permission. Pass a role code in the query parameters and make a separate call for each role.
//
// After a successful call, read the three ciphertext strings from Data.Credentials and decrypt them by using the mutually agreed key. After decryption, configure the AccessKey ID, AccessKey secret, and security token from the same response into the SDK of the target cloud service. The validity period of the temporary credentials is managed by Akless.
//
// @param request - GetAklessTmpIdentityForPartnerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAklessTmpIdentityForPartnerResponse
func (client *Client) GetAklessTmpIdentityForPartnerWithContext(ctx context.Context, request *GetAklessTmpIdentityForPartnerRequest, runtime *dara.RuntimeOptions) (_result *GetAklessTmpIdentityForPartnerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppCode) {
		query["AppCode"] = request.AppCode
	}

	if !dara.IsNil(request.RoleCode) {
		query["RoleCode"] = request.RoleCode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAklessTmpIdentityForPartner"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAklessTmpIdentityForPartnerResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of a code workspace.
//
// Description:
//
// Queries information about an application instance.
//
// @param request - GetAppCodeWorkspaceDetailRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAppCodeWorkspaceDetailResponse
func (client *Client) GetAppCodeWorkspaceDetailWithContext(ctx context.Context, request *GetAppCodeWorkspaceDetailRequest, runtime *dara.RuntimeOptions) (_result *GetAppCodeWorkspaceDetailResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.SiteId) {
		query["SiteId"] = request.SiteId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAppCodeWorkspaceDetail"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAppCodeWorkspaceDetailResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of a conversation.
//
// Description:
//
// Creates an AI conversation in Wanxiaozhi 2.0.
//
// @param request - GetAppConversationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAppConversationResponse
func (client *Client) GetAppConversationWithContext(ctx context.Context, request *GetAppConversationRequest, runtime *dara.RuntimeOptions) (_result *GetAppConversationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BotId) {
		query["BotId"] = request.BotId
	}

	if !dara.IsNil(request.ConversationId) {
		query["ConversationId"] = request.ConversationId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAppConversation"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAppConversationResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the session lock status.
//
// Description:
//
// Creates an AI session in Wanxiaozhi 2.0.
//
// @param request - GetAppConversationLockStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAppConversationLockStatusResponse
func (client *Client) GetAppConversationLockStatusWithContext(ctx context.Context, request *GetAppConversationLockStatusRequest, runtime *dara.RuntimeOptions) (_result *GetAppConversationLockStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ConversationId) {
		body["ConversationId"] = request.ConversationId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAppConversationLockStatus"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAppConversationLockStatusResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of a site content record.
//
// @param tmpReq - GetAppDatabaseRecordRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAppDatabaseRecordResponse
func (client *Client) GetAppDatabaseRecordWithContext(ctx context.Context, tmpReq *GetAppDatabaseRecordRequest, runtime *dara.RuntimeOptions) (_result *GetAppDatabaseRecordResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetAppDatabaseRecordShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Include) {
		request.IncludeShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Include, dara.String("Include"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.LookupKey) {
		request.LookupKeyShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.LookupKey, dara.String("LookupKey"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.BizId) {
		query["BizId"] = request.BizId
	}

	if !dara.IsNil(request.Id) {
		query["Id"] = request.Id
	}

	if !dara.IsNil(request.IncludeDeleted) {
		query["IncludeDeleted"] = request.IncludeDeleted
	}

	if !dara.IsNil(request.IncludeDeletedChildren) {
		query["IncludeDeletedChildren"] = request.IncludeDeletedChildren
	}

	if !dara.IsNil(request.Table) {
		query["Table"] = request.Table
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.IncludeShrink) {
		body["Include"] = request.IncludeShrink
	}

	if !dara.IsNil(request.LookupKeyShrink) {
		body["LookupKey"] = request.LookupKeyShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAppDatabaseRecord"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAppDatabaseRecordResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the table schema of a database.
//
// Description:
//
// Queries application instance information.
//
// @param request - GetAppDatabaseTableSchemasRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAppDatabaseTableSchemasResponse
func (client *Client) GetAppDatabaseTableSchemasWithContext(ctx context.Context, request *GetAppDatabaseTableSchemasRequest, runtime *dara.RuntimeOptions) (_result *GetAppDatabaseTableSchemasResponse, _err error) {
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

	if !dara.IsNil(request.TableName) {
		query["TableName"] = request.TableName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAppDatabaseTableSchemas"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAppDatabaseTableSchemasResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the file content and modification time.
//
// Description:
//
// Retrieves the configuration information of the code generation plug-in.
//
// @param request - GetAppFileContentRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAppFileContentResponse
func (client *Client) GetAppFileContentWithContext(ctx context.Context, request *GetAppFileContentRequest, runtime *dara.RuntimeOptions) (_result *GetAppFileContentResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConversationId) {
		query["ConversationId"] = request.ConversationId
	}

	if !dara.IsNil(request.FilePath) {
		query["FilePath"] = request.FilePath
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAppFileContent"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAppFileContentResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a website builder application instance.
//
// Description:
//
// Queries the details of a website builder application instance.
//
// @param request - GetAppInstanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAppInstanceResponse
func (client *Client) GetAppInstanceWithContext(ctx context.Context, request *GetAppInstanceRequest, runtime *dara.RuntimeOptions) (_result *GetAppInstanceResponse, _err error) {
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

	if !dara.IsNil(request.IncludeInstanceLoginUrl) {
		query["IncludeInstanceLoginUrl"] = request.IncludeInstanceLoginUrl
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAppInstance"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAppInstanceResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the entitlement information of an application instance.
//
// Description:
//
// Queries the entitlement information of an application instance.
//
// @param request - GetAppInstanceEntitlementRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAppInstanceEntitlementResponse
func (client *Client) GetAppInstanceEntitlementWithContext(ctx context.Context, request *GetAppInstanceEntitlementRequest, runtime *dara.RuntimeOptions) (_result *GetAppInstanceEntitlementResponse, _err error) {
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

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAppInstanceEntitlement"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAppInstanceEntitlementResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries application instance information.
//
// Description:
//
// Queries application instance information.
//
// @param request - GetAppInstanceForAdminRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAppInstanceForAdminResponse
func (client *Client) GetAppInstanceForAdminWithContext(ctx context.Context, request *GetAppInstanceForAdminRequest, runtime *dara.RuntimeOptions) (_result *GetAppInstanceForAdminResponse, _err error) {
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

	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAppInstanceForAdmin"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAppInstanceForAdminResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of an instance.
//
// Description:
//
// Retrieves the configuration information of the code generation plugin.
//
// @param request - GetAppInstanceForPartnerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAppInstanceForPartnerResponse
func (client *Client) GetAppInstanceForPartnerWithContext(ctx context.Context, request *GetAppInstanceForPartnerRequest, runtime *dara.RuntimeOptions) (_result *GetAppInstanceForPartnerResponse, _err error) {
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

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAppInstanceForPartner"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAppInstanceForPartnerResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the temporary short link for an application.
//
// Description:
//
// Retrieves the configuration information of the code generation plugin.
//
// @param request - GetAppInstanceTempShortUrlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAppInstanceTempShortUrlResponse
func (client *Client) GetAppInstanceTempShortUrlWithContext(ctx context.Context, request *GetAppInstanceTempShortUrlRequest, runtime *dara.RuntimeOptions) (_result *GetAppInstanceTempShortUrlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.BizId) {
		body["BizId"] = request.BizId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAppInstanceTempShortUrl"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAppInstanceTempShortUrlResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of an application plug-in.
//
// Description:
//
// Retrieves the configuration information of the code generation plug-in.
//
// @param request - GetAppPluginRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAppPluginResponse
func (client *Client) GetAppPluginWithContext(ctx context.Context, request *GetAppPluginRequest, runtime *dara.RuntimeOptions) (_result *GetAppPluginResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.PluginId) {
		query["PluginId"] = request.PluginId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAppPlugin"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAppPluginResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the plug-in configuration information.
//
// Description:
//
// Retrieves the configuration information of the code generation plug-in.
//
// @param request - GetAppPluginConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAppPluginConfigResponse
func (client *Client) GetAppPluginConfigWithContext(ctx context.Context, request *GetAppPluginConfigRequest, runtime *dara.RuntimeOptions) (_result *GetAppPluginConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.BizId) {
		body["BizId"] = request.BizId
	}

	if !dara.IsNil(request.PluginId) {
		body["PluginId"] = request.PluginId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAppPluginConfig"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAppPluginConfigResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the plugin configuration of a Wanxiaozhi site for internal services and returns the encrypted configuration string.
//
// Description:
//
// ## Request description
//
// - This API operation is used in internal platform service design to read the plugin configuration of a specific site by using a service identity.
//
// - Authentication relies entirely on gateway RAM control and is available only to trusted internal service accounts.
//
// - If the specified plugin is not installed on the site or the request parameters are empty, the API operation returns a success status but the Module field is empty. The invoker must handle this as an unconfigured state.
//
// - The returned PluginConfig field contains an AES-encrypted JSON character string. The invoker must perform decryption before use.
//
// - To invoke in user mode, continue to use the GetAppPluginConfig API operation instead of this API operation.
//
// - The BizId and PluginId parameters are required in the contract. Passing empty character strings is not blocked by the gateway but causes the backend to return an empty Module field. This is a fault-tolerance behavior, and invokers must not rely on it.
//
// - This API operation supports HTTPS and RPC-style POST requests. Parameters are passed by using form data.
//
// @param request - GetAppPluginConfigForAdminRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAppPluginConfigForAdminResponse
func (client *Client) GetAppPluginConfigForAdminWithContext(ctx context.Context, request *GetAppPluginConfigForAdminRequest, runtime *dara.RuntimeOptions) (_result *GetAppPluginConfigForAdminResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.BizId) {
		body["BizId"] = request.BizId
	}

	if !dara.IsNil(request.PluginId) {
		body["PluginId"] = request.PluginId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAppPluginConfigForAdmin"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAppPluginConfigForAdminResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the publishing status.
//
// Description:
//
// Retrieves the configuration information of the code generation plugin.
//
// @param request - GetAppPublishStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAppPublishStatusResponse
func (client *Client) GetAppPublishStatusWithContext(ctx context.Context, request *GetAppPublishStatusRequest, runtime *dara.RuntimeOptions) (_result *GetAppPublishStatusResponse, _err error) {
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

	if !dara.IsNil(request.DeployOrderId) {
		query["DeployOrderId"] = request.DeployOrderId
	}

	if !dara.IsNil(request.PublishOrderId) {
		query["PublishOrderId"] = request.PublishOrderId
	}

	if !dara.IsNil(request.WebsiteDomain) {
		query["WebsiteDomain"] = request.WebsiteDomain
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAppPublishStatus"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAppPublishStatusResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries recommended products.
//
// Description:
//
// Retrieves the configuration information of the code generation plug-in.
//
// @param request - GetAppRecommendedCommoditiesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAppRecommendedCommoditiesResponse
func (client *Client) GetAppRecommendedCommoditiesWithContext(ctx context.Context, request *GetAppRecommendedCommoditiesRequest, runtime *dara.RuntimeOptions) (_result *GetAppRecommendedCommoditiesResponse, _err error) {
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

	if !dara.IsNil(request.Extend) {
		query["Extend"] = request.Extend
	}

	if !dara.IsNil(request.ResourceConditions) {
		query["ResourceConditions"] = request.ResourceConditions
	}

	if !dara.IsNil(request.Scene) {
		query["Scene"] = request.Scene
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAppRecommendedCommodities"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAppRecommendedCommoditiesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries requirements.
//
// Description:
//
// Retrieves the configuration information of the code generation plug-in.
//
// @param request - GetAppRequirementRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAppRequirementResponse
func (client *Client) GetAppRequirementWithContext(ctx context.Context, request *GetAppRequirementRequest, runtime *dara.RuntimeOptions) (_result *GetAppRequirementResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConversationId) {
		query["ConversationId"] = request.ConversationId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAppRequirement"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAppRequirementResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the sandbox preview URL.
//
// Description:
//
// Wanxiaozhi 2.0 - Retrieves the site preview URL.
//
// @param request - GetAppSandboxPreviewUrlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAppSandboxPreviewUrlResponse
func (client *Client) GetAppSandboxPreviewUrlWithContext(ctx context.Context, request *GetAppSandboxPreviewUrlRequest, runtime *dara.RuntimeOptions) (_result *GetAppSandboxPreviewUrlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ConversationId) {
		body["ConversationId"] = request.ConversationId
	}

	if !dara.IsNil(request.Restart) {
		body["Restart"] = request.Restart
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAppSandboxPreviewUrl"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAppSandboxPreviewUrlResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the SEO index status.
//
// Description:
//
// Retrieves the configuration information of the code generation plugin.
//
// @param request - GetAppSeoStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAppSeoStatusResponse
func (client *Client) GetAppSeoStatusWithContext(ctx context.Context, request *GetAppSeoStatusRequest, runtime *dara.RuntimeOptions) (_result *GetAppSeoStatusResponse, _err error) {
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

	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
	}

	if !dara.IsNil(request.SeType) {
		query["SeType"] = request.SeType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAppSeoStatus"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAppSeoStatusResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// SEO index chart.
//
// Description:
//
// Retrieves the configuration information of the code generation plugin.
//
// @param request - GetAppSeoTrendsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAppSeoTrendsResponse
func (client *Client) GetAppSeoTrendsWithContext(ctx context.Context, request *GetAppSeoTrendsRequest, runtime *dara.RuntimeOptions) (_result *GetAppSeoTrendsResponse, _err error) {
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

	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
	}

	if !dara.IsNil(request.SeType) {
		query["SeType"] = request.SeType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAppSeoTrends"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAppSeoTrendsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the status, associated website, and bound delivery flow of an original Wanxiaozhi design service order by order ID.
//
// @param request - GetAppServiceForPartnerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAppServiceForPartnerResponse
func (client *Client) GetAppServiceForPartnerWithContext(ctx context.Context, request *GetAppServiceForPartnerRequest, runtime *dara.RuntimeOptions) (_result *GetAppServiceForPartnerResponse, _err error) {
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

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAppServiceForPartner"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAppServiceForPartnerResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the sitemap.
//
// Description:
//
// Retrieves the configuration information of the code generation plugin.
//
// @param request - GetAppSitemapRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAppSitemapResponse
func (client *Client) GetAppSitemapWithContext(ctx context.Context, request *GetAppSitemapRequest, runtime *dara.RuntimeOptions) (_result *GetAppSitemapResponse, _err error) {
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

	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
	}

	if !dara.IsNil(request.SeType) {
		query["SeType"] = request.SeType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAppSitemap"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAppSitemapResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the Supabase authentication settings.
//
// Description:
//
// Queries the Supabase instance authentication configuration information for a specified resource.
//
// @param request - GetAppSupabaseAuthConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAppSupabaseAuthConfigResponse
func (client *Client) GetAppSupabaseAuthConfigWithContext(ctx context.Context, request *GetAppSupabaseAuthConfigRequest, runtime *dara.RuntimeOptions) (_result *GetAppSupabaseAuthConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AuthType) {
		query["AuthType"] = request.AuthType
	}

	if !dara.IsNil(request.BizId) {
		query["BizId"] = request.BizId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAppSupabaseAuthConfig"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAppSupabaseAuthConfigResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the information about a Supabase instance.
//
// Description:
//
// Queries the information about an application instance.
//
// @param request - GetAppSupabaseInstanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAppSupabaseInstanceResponse
func (client *Client) GetAppSupabaseInstanceWithContext(ctx context.Context, request *GetAppSupabaseInstanceRequest, runtime *dara.RuntimeOptions) (_result *GetAppSupabaseInstanceResponse, _err error) {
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

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAppSupabaseInstance"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAppSupabaseInstanceResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries Supabase keys.
//
// Description:
//
// Queries the Supabase instance information corresponding to the specified resource.
//
// @param request - GetAppSupabaseSecretsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAppSupabaseSecretsResponse
func (client *Client) GetAppSupabaseSecretsWithContext(ctx context.Context, request *GetAppSupabaseSecretsRequest, runtime *dara.RuntimeOptions) (_result *GetAppSupabaseSecretsResponse, _err error) {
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

	if !dara.IsNil(request.Keyword) {
		query["Keyword"] = request.Keyword
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAppSupabaseSecrets"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAppSupabaseSecretsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a template.
//
// Description:
//
// Retrieves the configuration information of a code generation plug-in.
//
// @param request - GetAppTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAppTemplateResponse
func (client *Client) GetAppTemplateWithContext(ctx context.Context, request *GetAppTemplateRequest, runtime *dara.RuntimeOptions) (_result *GetAppTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAppTemplate"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAppTemplateResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the intelligent translation configuration of an application.
//
// Description:
//
// Queries the AutoTranslate configuration of a website. Returns the translation switch, source language, list of target languages, frontend switcher display mode, translation billing pre-check information, and the catalog of 105 supported languages from the backend single source of truth. The caller must be the account that owns the application instance corresponding to the BizId.
//
// @param request - GetAppTranslateConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAppTranslateConfigResponse
func (client *Client) GetAppTranslateConfigWithContext(ctx context.Context, request *GetAppTranslateConfigRequest, runtime *dara.RuntimeOptions) (_result *GetAppTranslateConfigResponse, _err error) {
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

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAppTranslateConfig"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAppTranslateConfigResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of website requirement analysis.
//
// @param request - GetAppWebsiteRequirementAnalysisForPartnerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAppWebsiteRequirementAnalysisForPartnerResponse
func (client *Client) GetAppWebsiteRequirementAnalysisForPartnerWithContext(ctx context.Context, request *GetAppWebsiteRequirementAnalysisForPartnerRequest, runtime *dara.RuntimeOptions) (_result *GetAppWebsiteRequirementAnalysisForPartnerResponse, _err error) {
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
		Action:      dara.String("GetAppWebsiteRequirementAnalysisForPartner"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAppWebsiteRequirementAnalysisForPartnerResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the directory structure of a workspace.
//
// Description:
//
// Queries application instance information.
//
// @param request - GetAppWorkspaceDirectoryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAppWorkspaceDirectoryResponse
func (client *Client) GetAppWorkspaceDirectoryWithContext(ctx context.Context, request *GetAppWorkspaceDirectoryRequest, runtime *dara.RuntimeOptions) (_result *GetAppWorkspaceDirectoryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ConversationId) {
		body["ConversationId"] = request.ConversationId
	}

	if !dara.IsNil(request.Deep) {
		body["Deep"] = request.Deep
	}

	if !dara.IsNil(request.FilePath) {
		body["FilePath"] = request.FilePath
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAppWorkspaceDirectory"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAppWorkspaceDirectoryResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a logo creation task.
//
// @param request - GetCreateLogoTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetCreateLogoTaskResponse
func (client *Client) GetCreateLogoTaskWithContext(ctx context.Context, request *GetCreateLogoTaskRequest, runtime *dara.RuntimeOptions) (_result *GetCreateLogoTaskResponse, _err error) {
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
		Action:      dara.String("GetCreateLogoTask"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetCreateLogoTaskResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Provides a domain name query API for service providers.
//
// @param request - GetDomainInfoForPartnerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDomainInfoForPartnerResponse
func (client *Client) GetDomainInfoForPartnerWithContext(ctx context.Context, request *GetDomainInfoForPartnerRequest, runtime *dara.RuntimeOptions) (_result *GetDomainInfoForPartnerResponse, _err error) {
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

	if !dara.IsNil(request.DomainName) {
		query["DomainName"] = request.DomainName
	}

	if !dara.IsNil(request.UserId) {
		query["UserId"] = request.UserId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDomainInfoForPartner"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDomainInfoForPartnerResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the ICP filing information for a domain name.
//
// @param request - GetIcpFilingInfoForPartnerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetIcpFilingInfoForPartnerResponse
func (client *Client) GetIcpFilingInfoForPartnerWithContext(ctx context.Context, request *GetIcpFilingInfoForPartnerRequest, runtime *dara.RuntimeOptions) (_result *GetIcpFilingInfoForPartnerResponse, _err error) {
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

	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetIcpFilingInfoForPartner"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetIcpFilingInfoForPartnerResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the partner batch image generation tasks of the current Alibaba Cloud account by task ID, returns the task status, statistics, and successful images, and triggers the backend to continue synchronizing unfinished tasks.
//
// Description:
//
// This operation queries partner image generation tasks. It returns the execution status, statistics, and successful images of the tasks created by the current Alibaba Cloud account based on the task ID. The query also triggers the backend to synchronize unfinished tasks.
//
// @param request - GetImageGenerationTaskForPartnerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetImageGenerationTaskForPartnerResponse
func (client *Client) GetImageGenerationTaskForPartnerWithContext(ctx context.Context, request *GetImageGenerationTaskForPartnerRequest, runtime *dara.RuntimeOptions) (_result *GetImageGenerationTaskForPartnerResponse, _err error) {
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
		Action:      dara.String("GetImageGenerationTaskForPartner"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetImageGenerationTaskForPartnerResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the LLM Proxy configuration.
//
// Description:
//
// Queries the configuration information of the Supabase instance associated with the resource.
//
// @param request - GetLlmProxyConfigForAdminRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetLlmProxyConfigForAdminResponse
func (client *Client) GetLlmProxyConfigForAdminWithContext(ctx context.Context, request *GetLlmProxyConfigForAdminRequest, runtime *dara.RuntimeOptions) (_result *GetLlmProxyConfigForAdminResponse, _err error) {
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

	if !dara.IsNil(request.Capability) {
		query["Capability"] = request.Capability
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetLlmProxyConfigForAdmin"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetLlmProxyConfigForAdminResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the authorization URL for a mini program.
//
// @param request - GetMiniAppAuthUrlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetMiniAppAuthUrlResponse
func (client *Client) GetMiniAppAuthUrlWithContext(ctx context.Context, request *GetMiniAppAuthUrlRequest, runtime *dara.RuntimeOptions) (_result *GetMiniAppAuthUrlResponse, _err error) {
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

	if !dara.IsNil(request.Channel) {
		query["Channel"] = request.Channel
	}

	if !dara.IsNil(request.RedirectUri) {
		query["RedirectUri"] = request.RedirectUri
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetMiniAppAuthUrl"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetMiniAppAuthUrlResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the mini programs bound to a site.
//
// Description:
//
// Retrieves the configuration information of the code generation plug-in.
//
// @param tmpReq - GetMiniAppBindingRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetMiniAppBindingResponse
func (client *Client) GetMiniAppBindingWithContext(ctx context.Context, tmpReq *GetMiniAppBindingRequest, runtime *dara.RuntimeOptions) (_result *GetMiniAppBindingResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetMiniAppBindingShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.SettingKeys) {
		request.SettingKeysShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.SettingKeys, dara.String("SettingKeys"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.BizId) {
		query["BizId"] = request.BizId
	}

	if !dara.IsNil(request.Channel) {
		query["Channel"] = request.Channel
	}

	if !dara.IsNil(request.SettingKeysShrink) {
		query["SettingKeys"] = request.SettingKeysShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetMiniAppBinding"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetMiniAppBindingResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the mini programs attached to an application instance by using a conditional query.
//
// @param request - GetMiniAppBindingForAdminRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetMiniAppBindingForAdminResponse
func (client *Client) GetMiniAppBindingForAdminWithContext(ctx context.Context, request *GetMiniAppBindingForAdminRequest, runtime *dara.RuntimeOptions) (_result *GetMiniAppBindingForAdminResponse, _err error) {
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

	if !dara.IsNil(request.Channel) {
		query["Channel"] = request.Channel
	}

	if !dara.IsNil(request.PlatformAppid) {
		query["PlatformAppid"] = request.PlatformAppid
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetMiniAppBindingForAdmin"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetMiniAppBindingForAdminResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Generates a file upload policy.
//
// Description:
//
// Retrieves the configuration information of the code generation plugin.
//
// @param request - GetOssUploadPolicyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetOssUploadPolicyResponse
func (client *Client) GetOssUploadPolicyWithContext(ctx context.Context, request *GetOssUploadPolicyRequest, runtime *dara.RuntimeOptions) (_result *GetOssUploadPolicyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Scenario) {
		body["Scenario"] = request.Scenario
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetOssUploadPolicy"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetOssUploadPolicyResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a temporary download URL.
//
// Description:
//
// Retrieves the configuration information of the code generation plug-in.
//
// @param request - GetTempDownloadUrlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetTempDownloadUrlResponse
func (client *Client) GetTempDownloadUrlWithContext(ctx context.Context, request *GetTempDownloadUrlRequest, runtime *dara.RuntimeOptions) (_result *GetTempDownloadUrlResponse, _err error) {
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

	body := map[string]interface{}{}
	if !dara.IsNil(request.OssKey) {
		body["OssKey"] = request.OssKey
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetTempDownloadUrl"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetTempDownloadUrlResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Exchanges a temporary AccessKey for an access token.
//
// @param request - GetUserAccessTokenForPartnerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetUserAccessTokenForPartnerResponse
func (client *Client) GetUserAccessTokenForPartnerWithContext(ctx context.Context, request *GetUserAccessTokenForPartnerRequest, runtime *dara.RuntimeOptions) (_result *GetUserAccessTokenForPartnerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.SiteHost) {
		query["SiteHost"] = request.SiteHost
	}

	if !dara.IsNil(request.Ticket) {
		query["Ticket"] = request.Ticket
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetUserAccessTokenForPartner"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetUserAccessTokenForPartnerResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves temporary credentials for a user\\"s service-linked role (SLR) authorization as a partner.
//
// @param request - GetUserTmpIdentityForPartnerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetUserTmpIdentityForPartnerResponse
func (client *Client) GetUserTmpIdentityForPartnerWithContext(ctx context.Context, request *GetUserTmpIdentityForPartnerRequest, runtime *dara.RuntimeOptions) (_result *GetUserTmpIdentityForPartnerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AuthPurpose) {
		query["AuthPurpose"] = request.AuthPurpose
	}

	if !dara.IsNil(request.BizId) {
		query["BizId"] = request.BizId
	}

	if !dara.IsNil(request.Extend) {
		query["Extend"] = request.Extend
	}

	if !dara.IsNil(request.ServiceLinkedRole) {
		query["ServiceLinkedRole"] = request.ServiceLinkedRole
	}

	if !dara.IsNil(request.UserId) {
		query["UserId"] = request.UserId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetUserTmpIdentityForPartner"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetUserTmpIdentityForPartnerResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Grants promotional benefits to partners.
//
// Description:
//
// Retrieves the configuration information for the code generation plugin.
//
// @param request - GrantPromotionOfferForPartnerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GrantPromotionOfferForPartnerResponse
func (client *Client) GrantPromotionOfferForPartnerWithContext(ctx context.Context, request *GrantPromotionOfferForPartnerRequest, runtime *dara.RuntimeOptions) (_result *GrantPromotionOfferForPartnerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ActivityCode) {
		query["ActivityCode"] = request.ActivityCode
	}

	if !dara.IsNil(request.ActivityId) {
		query["ActivityId"] = request.ActivityId
	}

	if !dara.IsNil(request.BelongId) {
		query["BelongId"] = request.BelongId
	}

	if !dara.IsNil(request.Channel) {
		query["Channel"] = request.Channel
	}

	if !dara.IsNil(request.EmployeeCode) {
		query["EmployeeCode"] = request.EmployeeCode
	}

	if !dara.IsNil(request.Remark) {
		query["Remark"] = request.Remark
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GrantPromotionOfferForPartner"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GrantPromotionOfferForPartnerResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Installs an application plug-in for the current user account.
//
// Description:
//
// Retrieves the configuration information of the code generation plug-in.
//
// @param request - InstallAppPluginRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return InstallAppPluginResponse
func (client *Client) InstallAppPluginWithContext(ctx context.Context, request *InstallAppPluginRequest, runtime *dara.RuntimeOptions) (_result *InstallAppPluginResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.PluginId) {
		query["PluginId"] = request.PluginId
	}

	if !dara.IsNil(request.PluginVersion) {
		query["PluginVersion"] = request.PluginVersion
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("InstallAppPlugin"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &InstallAppPluginResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Introspects the logon-free access token.
//
// @param request - IntrospectAppInstanceTicketForPreviewRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return IntrospectAppInstanceTicketForPreviewResponse
func (client *Client) IntrospectAppInstanceTicketForPreviewWithContext(ctx context.Context, request *IntrospectAppInstanceTicketForPreviewRequest, runtime *dara.RuntimeOptions) (_result *IntrospectAppInstanceTicketForPreviewResponse, _err error) {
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

	if !dara.IsNil(request.Token) {
		query["Token"] = request.Token
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("IntrospectAppInstanceTicketForPreview"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &IntrospectAppInstanceTicketForPreviewResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves incremental Server-Sent Events (SSE) for AI agent conversations.
//
// Description:
//
// Wanxiaozhi 2.0 - Retrieves the streaming output results of AI conversations.
//
// @param request - ListAIStaffChatEventsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAIStaffChatEventsResponse
func (client *Client) ListAIStaffChatEventsWithContext(ctx context.Context, request *ListAIStaffChatEventsRequest, runtime *dara.RuntimeOptions) (_result *ListAIStaffChatEventsResponse, _err error) {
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

	body := map[string]interface{}{}
	if !dara.IsNil(request.ChatId) {
		body["ChatId"] = request.ChatId
	}

	if !dara.IsNil(request.ConversationId) {
		body["ConversationId"] = request.ConversationId
	}

	if !dara.IsNil(request.LastEventId) {
		body["LastEventId"] = request.LastEventId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAIStaffChatEvents"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAIStaffChatEventsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paging query on the list of conversation messages for an AI employee.
//
// Description:
//
// Queries the AI conversation history for Wanxiaozhi 2.0.
//
// @param request - ListAIStaffChatMessagesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAIStaffChatMessagesResponse
func (client *Client) ListAIStaffChatMessagesWithContext(ctx context.Context, request *ListAIStaffChatMessagesRequest, runtime *dara.RuntimeOptions) (_result *ListAIStaffChatMessagesResponse, _err error) {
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

	body := map[string]interface{}{}
	if !dara.IsNil(request.ConversationId) {
		body["ConversationId"] = request.ConversationId
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.StartCreateTime) {
		body["StartCreateTime"] = request.StartCreateTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAIStaffChatMessages"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAIStaffChatMessagesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of application assistant agents.
//
// Description:
//
// Queries application instance information.
//
// @param request - ListAppAssistantAgentsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAppAssistantAgentsResponse
func (client *Client) ListAppAssistantAgentsWithContext(ctx context.Context, request *ListAppAssistantAgentsRequest, runtime *dara.RuntimeOptions) (_result *ListAppAssistantAgentsResponse, _err error) {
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

	if !dara.IsNil(request.PlatformType) {
		query["PlatformType"] = request.PlatformType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAppAssistantAgents"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAppAssistantAgentsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the messages in a specified chat.
//
// Description:
//
// The API operation for querying AI conversation history in Wanxiaozhi 2.0.
//
// @param request - ListAppChatMessagesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAppChatMessagesResponse
func (client *Client) ListAppChatMessagesWithContext(ctx context.Context, request *ListAppChatMessagesRequest, runtime *dara.RuntimeOptions) (_result *ListAppChatMessagesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ChatId) {
		query["ChatId"] = request.ChatId
	}

	if !dara.IsNil(request.ConversationId) {
		query["ConversationId"] = request.ConversationId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.SectionId) {
		query["SectionId"] = request.SectionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAppChatMessages"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAppChatMessagesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of website builder products.
//
// Description:
//
// Retrieves the configuration information of the code generation plug-in.
//
// @param request - ListAppCommoditySpecificationsV2ForPartnerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAppCommoditySpecificationsV2ForPartnerResponse
func (client *Client) ListAppCommoditySpecificationsV2ForPartnerWithContext(ctx context.Context, request *ListAppCommoditySpecificationsV2ForPartnerRequest, runtime *dara.RuntimeOptions) (_result *ListAppCommoditySpecificationsV2ForPartnerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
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
		Action:      dara.String("ListAppCommoditySpecificationsV2ForPartner"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAppCommoditySpecificationsV2ForPartnerResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the conversation message list by using paging. This is a paged query.
//
// Description:
//
// The API operation for querying AI session history in Wanxiaozhi 2.0.
//
// @param request - ListAppConversationMessagesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAppConversationMessagesResponse
func (client *Client) ListAppConversationMessagesWithContext(ctx context.Context, request *ListAppConversationMessagesRequest, runtime *dara.RuntimeOptions) (_result *ListAppConversationMessagesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConversationId) {
		query["ConversationId"] = request.ConversationId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SiteId) {
		query["SiteId"] = request.SiteId
	}

	if !dara.IsNil(request.StartCreateTime) {
		query["StartCreateTime"] = request.StartCreateTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAppConversationMessages"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAppConversationMessagesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of conversations.
//
// Description:
//
// Creates an AI conversation in Wanxiaozhi 2.0.
//
// @param request - ListAppConversationsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAppConversationsResponse
func (client *Client) ListAppConversationsWithContext(ctx context.Context, request *ListAppConversationsRequest, runtime *dara.RuntimeOptions) (_result *ListAppConversationsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BotId) {
		query["BotId"] = request.BotId
	}

	if !dara.IsNil(request.EndModifyTime) {
		query["EndModifyTime"] = request.EndModifyTime
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.PageNum) {
		query["PageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SiteId) {
		query["SiteId"] = request.SiteId
	}

	if !dara.IsNil(request.StartModifyTime) {
		query["StartModifyTime"] = request.StartModifyTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAppConversations"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAppConversationsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of HTTP 301 status codes for a website.
//
// @param request - ListAppDomainRedirectRecordsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAppDomainRedirectRecordsResponse
func (client *Client) ListAppDomainRedirectRecordsWithContext(ctx context.Context, request *ListAppDomainRedirectRecordsRequest, runtime *dara.RuntimeOptions) (_result *ListAppDomainRedirectRecordsResponse, _err error) {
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
		Action:      dara.String("ListAppDomainRedirectRecords"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAppDomainRedirectRecordsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the domain names bound to a website.
//
// @param request - ListAppInstanceDomainsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAppInstanceDomainsResponse
func (client *Client) ListAppInstanceDomainsWithContext(ctx context.Context, request *ListAppInstanceDomainsRequest, runtime *dara.RuntimeOptions) (_result *ListAppInstanceDomainsResponse, _err error) {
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

	if !dara.IsNil(request.DomainKeyword) {
		query["DomainKeyword"] = request.DomainKeyword
	}

	if !dara.IsNil(request.DomainType) {
		query["DomainType"] = request.DomainType
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.OrderColumn) {
		query["OrderColumn"] = request.OrderColumn
	}

	if !dara.IsNil(request.OrderType) {
		query["OrderType"] = request.OrderType
	}

	if !dara.IsNil(request.PageNum) {
		query["PageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.StatusQueryMode) {
		query["StatusQueryMode"] = request.StatusQueryMode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAppInstanceDomains"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAppInstanceDomainsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of application instances.
//
// @param tmpReq - ListAppInstancesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAppInstancesResponse
func (client *Client) ListAppInstancesWithContext(ctx context.Context, tmpReq *ListAppInstancesRequest, runtime *dara.RuntimeOptions) (_result *ListAppInstancesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListAppInstancesShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.BizIds) {
		request.BizIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.BizIds, dara.String("BizIds"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.StatusList) {
		request.StatusListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.StatusList, dara.String("StatusList"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationType) {
		query["ApplicationType"] = request.ApplicationType
	}

	if !dara.IsNil(request.BizId) {
		query["BizId"] = request.BizId
	}

	if !dara.IsNil(request.BizIdsShrink) {
		query["BizIds"] = request.BizIdsShrink
	}

	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
	}

	if !dara.IsNil(request.EndTimeBegin) {
		query["EndTimeBegin"] = request.EndTimeBegin
	}

	if !dara.IsNil(request.EndTimeEnd) {
		query["EndTimeEnd"] = request.EndTimeEnd
	}

	if !dara.IsNil(request.Extend) {
		query["Extend"] = request.Extend
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.OrderColumn) {
		query["OrderColumn"] = request.OrderColumn
	}

	if !dara.IsNil(request.OrderType) {
		query["OrderType"] = request.OrderType
	}

	if !dara.IsNil(request.PageNum) {
		query["PageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Query) {
		query["Query"] = request.Query
	}

	if !dara.IsNil(request.QueryMode) {
		query["QueryMode"] = request.QueryMode
	}

	if !dara.IsNil(request.StatusListShrink) {
		query["StatusList"] = request.StatusListShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAppInstances"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAppInstancesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the currently valid logon methods and supported registration types for a specified instance. Phone numbers are returned in a masked format.
//
// Description:
//
// Applicable to cloud-native instances that support mobile phone logon. Only the instance owner or a valid channel partner associated with the instance can call this operation. If the result is empty, LoginMethods returns an empty array. This operation returns all valid records for the instance at once. Omit the reserved pagination parameters when calling this operation.
//
// @param request - ListAppLoginMethodsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAppLoginMethodsResponse
func (client *Client) ListAppLoginMethodsWithContext(ctx context.Context, request *ListAppLoginMethodsRequest, runtime *dara.RuntimeOptions) (_result *ListAppLoginMethodsResponse, _err error) {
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
		Action:      dara.String("ListAppLoginMethods"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAppLoginMethodsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of coding plugin configurations.
//
// Description:
//
// Retrieves the configuration information of the code generation plugin.
//
// @param request - ListAppPluginConfigsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAppPluginConfigsResponse
func (client *Client) ListAppPluginConfigsWithContext(ctx context.Context, request *ListAppPluginConfigsRequest, runtime *dara.RuntimeOptions) (_result *ListAppPluginConfigsResponse, _err error) {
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
		Action:      dara.String("ListAppPluginConfigs"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAppPluginConfigsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of application plugin files.
//
// Description:
//
// Retrieves the configuration information of the code generation plugin.
//
// @param request - ListAppPluginFilesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAppPluginFilesResponse
func (client *Client) ListAppPluginFilesWithContext(ctx context.Context, request *ListAppPluginFilesRequest, runtime *dara.RuntimeOptions) (_result *ListAppPluginFilesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.PluginId) {
		query["PluginId"] = request.PluginId
	}

	if !dara.IsNil(request.PluginVersion) {
		query["PluginVersion"] = request.PluginVersion
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAppPluginFiles"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAppPluginFilesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of application plug-in versions.
//
// Description:
//
// Retrieves the configuration information of the code generation plug-in.
//
// @param request - ListAppPluginVersionsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAppPluginVersionsResponse
func (client *Client) ListAppPluginVersionsWithContext(ctx context.Context, request *ListAppPluginVersionsRequest, runtime *dara.RuntimeOptions) (_result *ListAppPluginVersionsResponse, _err error) {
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

	if !dara.IsNil(request.PluginId) {
		query["PluginId"] = request.PluginId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAppPluginVersions"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAppPluginVersionsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists application plugins.
//
// Description:
//
// Retrieves the configuration information of code generation plugins.
//
// @param request - ListAppPluginsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAppPluginsResponse
func (client *Client) ListAppPluginsWithContext(ctx context.Context, request *ListAppPluginsRequest, runtime *dara.RuntimeOptions) (_result *ListAppPluginsResponse, _err error) {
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

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.Phase) {
		query["Phase"] = request.Phase
	}

	if !dara.IsNil(request.Platform) {
		query["Platform"] = request.Platform
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAppPlugins"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAppPluginsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the publish history.
//
// Description:
//
// Queries the application instance information.
//
// @param request - ListAppPublishHistoryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAppPublishHistoryResponse
func (client *Client) ListAppPublishHistoryWithContext(ctx context.Context, request *ListAppPublishHistoryRequest, runtime *dara.RuntimeOptions) (_result *ListAppPublishHistoryResponse, _err error) {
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

	if !dara.IsNil(request.DeployChannel) {
		query["DeployChannel"] = request.DeployChannel
	}

	if !dara.IsNil(request.Keyword) {
		query["Keyword"] = request.Keyword
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.PageNum) {
		query["PageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.PublishEnv) {
		query["PublishEnv"] = request.PublishEnv
	}

	if !dara.IsNil(request.Sort) {
		query["Sort"] = request.Sort
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	if !dara.IsNil(request.Subchannel) {
		query["Subchannel"] = request.Subchannel
	}

	if !dara.IsNil(request.WebsiteDomain) {
		query["WebsiteDomain"] = request.WebsiteDomain
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAppPublishHistory"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAppPublishHistoryResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of dictionaries.
//
// Description:
//
// Queries application instance information.
//
// @param request - ListAppTemplateDictsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAppTemplateDictsResponse
func (client *Client) ListAppTemplateDictsWithContext(ctx context.Context, request *ListAppTemplateDictsRequest, runtime *dara.RuntimeOptions) (_result *ListAppTemplateDictsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DictType) {
		query["DictType"] = request.DictType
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
		Action:      dara.String("ListAppTemplateDicts"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAppTemplateDictsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of templates.
//
// Description:
//
// Retrieves the configuration information of the code generation plug-in.
//
// @param request - ListAppTemplatesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAppTemplatesResponse
func (client *Client) ListAppTemplatesWithContext(ctx context.Context, request *ListAppTemplatesRequest, runtime *dara.RuntimeOptions) (_result *ListAppTemplatesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppType) {
		query["AppType"] = request.AppType
	}

	if !dara.IsNil(request.ColorScheme) {
		query["ColorScheme"] = request.ColorScheme
	}

	if !dara.IsNil(request.Industry) {
		query["Industry"] = request.Industry
	}

	if !dara.IsNil(request.Keyword) {
		query["Keyword"] = request.Keyword
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.OrderColumn) {
		query["OrderColumn"] = request.OrderColumn
	}

	if !dara.IsNil(request.OrderType) {
		query["OrderType"] = request.OrderType
	}

	if !dara.IsNil(request.PageNum) {
		query["PageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ProductVersion) {
		query["ProductVersion"] = request.ProductVersion
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAppTemplates"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAppTemplatesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the Alipay ISV plugin configuration.
//
// Description:
//
// Retrieves the configuration information of the code generation plugin.
//
// @param request - ListIsvPaymentPluginConfigsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListIsvPaymentPluginConfigsResponse
func (client *Client) ListIsvPaymentPluginConfigsWithContext(ctx context.Context, request *ListIsvPaymentPluginConfigsRequest, runtime *dara.RuntimeOptions) (_result *ListIsvPaymentPluginConfigsResponse, _err error) {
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
		Action:      dara.String("ListIsvPaymentPluginConfigs"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListIsvPaymentPluginConfigsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of application plug-ins in the marketplace.
//
// Description:
//
// Retrieves the configuration information of code generation plug-ins.
//
// @param request - ListMarketplaceAppPluginsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListMarketplaceAppPluginsResponse
func (client *Client) ListMarketplaceAppPluginsWithContext(ctx context.Context, request *ListMarketplaceAppPluginsRequest, runtime *dara.RuntimeOptions) (_result *ListMarketplaceAppPluginsResponse, _err error) {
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

	if !dara.IsNil(request.Keyword) {
		query["Keyword"] = request.Keyword
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Platform) {
		query["Platform"] = request.Platform
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListMarketplaceAppPlugins"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListMarketplaceAppPluginsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of application plugins.
//
// Description:
//
// Retrieves the configuration information of code generation plugins.
//
// @param request - ListMyAppPluginsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListMyAppPluginsResponse
func (client *Client) ListMyAppPluginsWithContext(ctx context.Context, request *ListMyAppPluginsRequest, runtime *dara.RuntimeOptions) (_result *ListMyAppPluginsResponse, _err error) {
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

	if !dara.IsNil(request.Keyword) {
		query["Keyword"] = request.Keyword
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListMyAppPlugins"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListMyAppPluginsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of application plug-ins that you have installed.
//
// Description:
//
// Retrieves the configuration information of code generation plug-ins.
//
// @param request - ListMyInstalledAppPluginsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListMyInstalledAppPluginsResponse
func (client *Client) ListMyInstalledAppPluginsWithContext(ctx context.Context, request *ListMyInstalledAppPluginsRequest, runtime *dara.RuntimeOptions) (_result *ListMyInstalledAppPluginsResponse, _err error) {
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

	if !dara.IsNil(request.Keyword) {
		query["Keyword"] = request.Keyword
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
		Action:      dara.String("ListMyInstalledAppPlugins"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListMyInstalledAppPluginsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of partner promotional activities.
//
// Description:
//
// Retrieves the configuration information of the code generation plug-in.
//
// @param request - ListPromotionActivitiesForPartnerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListPromotionActivitiesForPartnerResponse
func (client *Client) ListPromotionActivitiesForPartnerWithContext(ctx context.Context, request *ListPromotionActivitiesForPartnerRequest, runtime *dara.RuntimeOptions) (_result *ListPromotionActivitiesForPartnerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Channel) {
		query["Channel"] = request.Channel
	}

	if !dara.IsNil(request.EmployeeCode) {
		query["EmployeeCode"] = request.EmployeeCode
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
		Action:      dara.String("ListPromotionActivitiesForPartner"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListPromotionActivitiesForPartnerResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the benefit issuance records of a partner.
//
// Description:
//
// Retrieves the configuration information of the code generation plug-in.
//
// @param request - ListPromotionOfferRecordsForPartnerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListPromotionOfferRecordsForPartnerResponse
func (client *Client) ListPromotionOfferRecordsForPartnerWithContext(ctx context.Context, request *ListPromotionOfferRecordsForPartnerRequest, runtime *dara.RuntimeOptions) (_result *ListPromotionOfferRecordsForPartnerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ActivityCode) {
		query["ActivityCode"] = request.ActivityCode
	}

	if !dara.IsNil(request.BelongId) {
		query["BelongId"] = request.BelongId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.OrderColumn) {
		query["OrderColumn"] = request.OrderColumn
	}

	if !dara.IsNil(request.OrderType) {
		query["OrderType"] = request.OrderType
	}

	if !dara.IsNil(request.PageNum) {
		query["PageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListPromotionOfferRecordsForPartner"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListPromotionOfferRecordsForPartnerResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the RBAC organization tree.
//
// Description:
//
// Retrieves the configuration information of the code generation plug-in.
//
// @param request - ListRbacOrgTreeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListRbacOrgTreeResponse
func (client *Client) ListRbacOrgTreeWithContext(ctx context.Context, request *ListRbacOrgTreeRequest, runtime *dara.RuntimeOptions) (_result *ListRbacOrgTreeResponse, _err error) {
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

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.OrderColumn) {
		query["OrderColumn"] = request.OrderColumn
	}

	if !dara.IsNil(request.OrderType) {
		query["OrderType"] = request.OrderType
	}

	if !dara.IsNil(request.PageNum) {
		query["PageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListRbacOrgTree"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListRbacOrgTreeResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the RBAC permission list.
//
// Description:
//
// The API operation for creating an AI conversation in Wanxiaozhi 2.0.
//
// @param request - ListRbacPermissionsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListRbacPermissionsResponse
func (client *Client) ListRbacPermissionsWithContext(ctx context.Context, request *ListRbacPermissionsRequest, runtime *dara.RuntimeOptions) (_result *ListRbacPermissionsResponse, _err error) {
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

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.OrderColumn) {
		query["OrderColumn"] = request.OrderColumn
	}

	if !dara.IsNil(request.OrderType) {
		query["OrderType"] = request.OrderType
	}

	if !dara.IsNil(request.PageNum) {
		query["PageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListRbacPermissions"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListRbacPermissionsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the RBAC role hierarchy.
//
// Description:
//
// Queries application instance information.
//
// @param request - ListRbacRoleHierarchyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListRbacRoleHierarchyResponse
func (client *Client) ListRbacRoleHierarchyWithContext(ctx context.Context, request *ListRbacRoleHierarchyRequest, runtime *dara.RuntimeOptions) (_result *ListRbacRoleHierarchyResponse, _err error) {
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

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.OrderColumn) {
		query["OrderColumn"] = request.OrderColumn
	}

	if !dara.IsNil(request.OrderType) {
		query["OrderType"] = request.OrderType
	}

	if !dara.IsNil(request.PageNum) {
		query["PageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListRbacRoleHierarchy"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListRbacRoleHierarchyResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of RBAC roles.
//
// Description:
//
// Queries application instance information.
//
// @param request - ListRbacRolesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListRbacRolesResponse
func (client *Client) ListRbacRolesWithContext(ctx context.Context, request *ListRbacRolesRequest, runtime *dara.RuntimeOptions) (_result *ListRbacRolesResponse, _err error) {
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

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.OrderColumn) {
		query["OrderColumn"] = request.OrderColumn
	}

	if !dara.IsNil(request.OrderType) {
		query["OrderType"] = request.OrderType
	}

	if !dara.IsNil(request.PageNum) {
		query["PageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListRbacRoles"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListRbacRolesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the specifications of a website building application instance.
//
// Description:
//
// Modifies the specifications of a website building application instance.
//
// @param request - ModifyAppInstanceSpecRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyAppInstanceSpecResponse
func (client *Client) ModifyAppInstanceSpecWithContext(ctx context.Context, request *ModifyAppInstanceSpecRequest, runtime *dara.RuntimeOptions) (_result *ModifyAppInstanceSpecResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationType) {
		query["ApplicationType"] = request.ApplicationType
	}

	if !dara.IsNil(request.BizId) {
		query["BizId"] = request.BizId
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.DeployArea) {
		query["DeployArea"] = request.DeployArea
	}

	if !dara.IsNil(request.Extend) {
		query["Extend"] = request.Extend
	}

	if !dara.IsNil(request.PaymentType) {
		query["PaymentType"] = request.PaymentType
	}

	if !dara.IsNil(request.SiteVersion) {
		query["SiteVersion"] = request.SiteVersion
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyAppInstanceSpec"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyAppInstanceSpecResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates an asset folder.
//
// @param request - ModifyMaterialDirectoryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyMaterialDirectoryResponse
func (client *Client) ModifyMaterialDirectoryWithContext(ctx context.Context, request *ModifyMaterialDirectoryRequest, runtime *dara.RuntimeOptions) (_result *ModifyMaterialDirectoryResponse, _err error) {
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

	if !dara.IsNil(request.DirectoryId) {
		query["DirectoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyMaterialDirectory"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyMaterialDirectoryResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies a material file.
//
// @param request - ModifyMaterialFileRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyMaterialFileResponse
func (client *Client) ModifyMaterialFileWithContext(ctx context.Context, request *ModifyMaterialFileRequest, runtime *dara.RuntimeOptions) (_result *ModifyMaterialFileResponse, _err error) {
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

	if !dara.IsNil(request.FileId) {
		query["FileId"] = request.FileId
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyMaterialFile"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyMaterialFileResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the status of a material file.
//
// @param tmpReq - ModifyMaterialFileStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyMaterialFileStatusResponse
func (client *Client) ModifyMaterialFileStatusWithContext(ctx context.Context, tmpReq *ModifyMaterialFileStatusRequest, runtime *dara.RuntimeOptions) (_result *ModifyMaterialFileStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ModifyMaterialFileStatusShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.FileIds) {
		request.FileIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.FileIds, dara.String("FileIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.BizId) {
		query["BizId"] = request.BizId
	}

	if !dara.IsNil(request.FileIdsShrink) {
		query["FileIds"] = request.FileIdsShrink
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyMaterialFileStatus"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyMaterialFileStatusResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Moves an asset folder.
//
// @param request - MoveMaterialDirectoryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return MoveMaterialDirectoryResponse
func (client *Client) MoveMaterialDirectoryWithContext(ctx context.Context, request *MoveMaterialDirectoryRequest, runtime *dara.RuntimeOptions) (_result *MoveMaterialDirectoryResponse, _err error) {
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

	if !dara.IsNil(request.DirectoryId) {
		query["DirectoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.ParentDirectoryId) {
		query["ParentDirectoryId"] = request.ParentDirectoryId
	}

	if !dara.IsNil(request.SortNum) {
		query["SortNum"] = request.SortNum
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("MoveMaterialDirectory"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &MoveMaterialDirectoryResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Moves asset files.
//
// @param tmpReq - MoveMaterialFileRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return MoveMaterialFileResponse
func (client *Client) MoveMaterialFileWithContext(ctx context.Context, tmpReq *MoveMaterialFileRequest, runtime *dara.RuntimeOptions) (_result *MoveMaterialFileResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &MoveMaterialFileShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.FileIds) {
		request.FileIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.FileIds, dara.String("FileIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.BizId) {
		query["BizId"] = request.BizId
	}

	if !dara.IsNil(request.DirectoryId) {
		query["DirectoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.FileIdsShrink) {
		query["FileIds"] = request.FileIdsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("MoveMaterialFile"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &MoveMaterialFileResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Triggers a data change notification for administrators.
//
// Description:
//
// Queries application instance information.
//
// @param request - NotifyAppNotificationForAdminRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return NotifyAppNotificationForAdminResponse
func (client *Client) NotifyAppNotificationForAdminWithContext(ctx context.Context, request *NotifyAppNotificationForAdminRequest, runtime *dara.RuntimeOptions) (_result *NotifyAppNotificationForAdminResponse, _err error) {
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

	if !dara.IsNil(request.Env) {
		query["Env"] = request.Env
	}

	if !dara.IsNil(request.Payload) {
		query["Payload"] = request.Payload
	}

	if !dara.IsNil(request.SceneId) {
		query["SceneId"] = request.SceneId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("NotifyAppNotificationForAdmin"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &NotifyAppNotificationForAdminResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Takes a website offline by switching the CDN back-to-origin requests for all domain names under the site to an offline page.
//
// @param request - OfflineAppInstanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return OfflineAppInstanceResponse
func (client *Client) OfflineAppInstanceWithContext(ctx context.Context, request *OfflineAppInstanceRequest, runtime *dara.RuntimeOptions) (_result *OfflineAppInstanceResponse, _err error) {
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

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("OfflineAppInstance"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &OfflineAppInstanceResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Restores a website to online status and restores the CDN back-to-origin path rewrite rules for all domain names under the site to the normal path rewrite rules.
//
// @param request - OnlineAppInstanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return OnlineAppInstanceResponse
func (client *Client) OnlineAppInstanceWithContext(ctx context.Context, request *OnlineAppInstanceRequest, runtime *dara.RuntimeOptions) (_result *OnlineAppInstanceResponse, _err error) {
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

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("OnlineAppInstance"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &OnlineAppInstanceResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Operates a partner application.
//
// @param request - OperateAppInstanceForPartnerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return OperateAppInstanceForPartnerResponse
func (client *Client) OperateAppInstanceForPartnerWithContext(ctx context.Context, request *OperateAppInstanceForPartnerRequest, runtime *dara.RuntimeOptions) (_result *OperateAppInstanceForPartnerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Extend) {
		query["Extend"] = request.Extend
	}

	if !dara.IsNil(request.OperateEvent) {
		query["OperateEvent"] = request.OperateEvent
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("OperateAppInstanceForPartner"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &OperateAppInstanceForPartnerResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Operates application services on behalf of a partner.
//
// @param request - OperateAppServiceForPartnerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return OperateAppServiceForPartnerResponse
func (client *Client) OperateAppServiceForPartnerWithContext(ctx context.Context, request *OperateAppServiceForPartnerRequest, runtime *dara.RuntimeOptions) (_result *OperateAppServiceForPartnerResponse, _err error) {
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

	if !dara.IsNil(request.Extend) {
		query["Extend"] = request.Extend
	}

	if !dara.IsNil(request.OperateEvent) {
		query["OperateEvent"] = request.OperateEvent
	}

	if !dara.IsNil(request.ServiceType) {
		query["ServiceType"] = request.ServiceType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("OperateAppServiceForPartner"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &OperateAppServiceForPartnerResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Switches the like statistics for a template.
//
// Description:
//
// Retrieves the configuration information of the code generation plug-in.
//
// @param request - OperateAppTemplateLikeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return OperateAppTemplateLikeResponse
func (client *Client) OperateAppTemplateLikeWithContext(ctx context.Context, request *OperateAppTemplateLikeRequest, runtime *dara.RuntimeOptions) (_result *OperateAppTemplateLikeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Liked) {
		query["Liked"] = request.Liked
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("OperateAppTemplateLike"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &OperateAppTemplateLikeResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the Supabase instance information for the operated resource.
//
// Description:
//
// The Supabase instance information for the operated resource.
//
// @param request - OperateSupabaseForAdminRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return OperateSupabaseForAdminResponse
func (client *Client) OperateSupabaseForAdminWithContext(ctx context.Context, request *OperateSupabaseForAdminRequest, runtime *dara.RuntimeOptions) (_result *OperateSupabaseForAdminResponse, _err error) {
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

	if !dara.IsNil(request.Env) {
		query["Env"] = request.Env
	}

	if !dara.IsNil(request.ExecuteSql) {
		query["ExecuteSql"] = request.ExecuteSql
	}

	if !dara.IsNil(request.OperateType) {
		query["OperateType"] = request.OperateType
	}

	if !dara.IsNil(request.OrderByClause) {
		query["OrderByClause"] = request.OrderByClause
	}

	if !dara.IsNil(request.OrderColumn) {
		query["OrderColumn"] = request.OrderColumn
	}

	if !dara.IsNil(request.OrderType) {
		query["OrderType"] = request.OrderType
	}

	if !dara.IsNil(request.PageNum) {
		query["PageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.TableName) {
		query["TableName"] = request.TableName
	}

	if !dara.IsNil(request.UserId) {
		query["UserId"] = request.UserId
	}

	if !dara.IsNil(request.WhereClause) {
		query["WhereClause"] = request.WhereClause
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("OperateSupabaseForAdmin"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &OperateSupabaseForAdminResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Publishes an application instance.
//
// Description:
//
// Queries application instance information.
//
// @param request - PublishAppInstanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return PublishAppInstanceResponse
func (client *Client) PublishAppInstanceWithContext(ctx context.Context, request *PublishAppInstanceRequest, runtime *dara.RuntimeOptions) (_result *PublishAppInstanceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ArtifactDigest) {
		query["ArtifactDigest"] = request.ArtifactDigest
	}

	if !dara.IsNil(request.BizId) {
		query["BizId"] = request.BizId
	}

	if !dara.IsNil(request.CandidateId) {
		query["CandidateId"] = request.CandidateId
	}

	if !dara.IsNil(request.DeployChannel) {
		query["DeployChannel"] = request.DeployChannel
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.Ext) {
		query["Ext"] = request.Ext
	}

	if !dara.IsNil(request.IdempotencyKey) {
		query["IdempotencyKey"] = request.IdempotencyKey
	}

	if !dara.IsNil(request.LogicalNumber) {
		query["LogicalNumber"] = request.LogicalNumber
	}

	if !dara.IsNil(request.PlatformAppid) {
		query["PlatformAppid"] = request.PlatformAppid
	}

	if !dara.IsNil(request.PluginDeclarationHash) {
		query["PluginDeclarationHash"] = request.PluginDeclarationHash
	}

	if !dara.IsNil(request.PrivacyDraftId) {
		query["PrivacyDraftId"] = request.PrivacyDraftId
	}

	if !dara.IsNil(request.PrivacyRevision) {
		query["PrivacyRevision"] = request.PrivacyRevision
	}

	if !dara.IsNil(request.PublishNumber) {
		query["PublishNumber"] = request.PublishNumber
	}

	if !dara.IsNil(request.PublishOrderId) {
		query["PublishOrderId"] = request.PublishOrderId
	}

	if !dara.IsNil(request.UploadSequence) {
		query["UploadSequence"] = request.UploadSequence
	}

	if !dara.IsNil(request.WeappAction) {
		query["WeappAction"] = request.WeappAction
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("PublishAppInstance"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &PublishAppInstanceResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Pushes resource metering data.
//
// Description:
//
// Queries the Supabase instance information associated with the resource.
//
// @param request - PushResourceMeasureRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return PushResourceMeasureResponse
func (client *Client) PushResourceMeasureWithContext(ctx context.Context, request *PushResourceMeasureRequest, runtime *dara.RuntimeOptions) (_result *PushResourceMeasureResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Amount) {
		query["Amount"] = request.Amount
	}

	if !dara.IsNil(request.BelongId) {
		query["BelongId"] = request.BelongId
	}

	if !dara.IsNil(request.BelongIdType) {
		query["BelongIdType"] = request.BelongIdType
	}

	if !dara.IsNil(request.BizId) {
		query["BizId"] = request.BizId
	}

	if !dara.IsNil(request.MeasureData) {
		query["MeasureData"] = request.MeasureData
	}

	if !dara.IsNil(request.MetaData) {
		query["MetaData"] = request.MetaData
	}

	if !dara.IsNil(request.ResourceCode) {
		query["ResourceCode"] = request.ResourceCode
	}

	if !dara.IsNil(request.UsageKey) {
		query["UsageKey"] = request.UsageKey
	}

	if !dara.IsNil(request.UseTime) {
		query["UseTime"] = request.UseTime
	}

	if !dara.IsNil(request.UseType) {
		query["UseType"] = request.UseType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("PushResourceMeasure"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &PushResourceMeasureResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries site content records.
//
// @param tmpReq - QueryAppDatabaseRecordsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryAppDatabaseRecordsResponse
func (client *Client) QueryAppDatabaseRecordsWithContext(ctx context.Context, tmpReq *QueryAppDatabaseRecordsRequest, runtime *dara.RuntimeOptions) (_result *QueryAppDatabaseRecordsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &QueryAppDatabaseRecordsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Cursor) {
		request.CursorShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Cursor, dara.String("Cursor"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Filters) {
		request.FiltersShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Filters, dara.String("Filters"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Include) {
		request.IncludeShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Include, dara.String("Include"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.OrderBy) {
		request.OrderByShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.OrderBy, dara.String("OrderBy"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Select) {
		request.SelectShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Select, dara.String("Select"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.BizId) {
		query["BizId"] = request.BizId
	}

	if !dara.IsNil(request.IncludeDeleted) {
		query["IncludeDeleted"] = request.IncludeDeleted
	}

	if !dara.IsNil(request.IncludeDeletedChildren) {
		query["IncludeDeletedChildren"] = request.IncludeDeletedChildren
	}

	if !dara.IsNil(request.NeedTotal) {
		query["NeedTotal"] = request.NeedTotal
	}

	if !dara.IsNil(request.Page) {
		query["Page"] = request.Page
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.PaginationMode) {
		query["PaginationMode"] = request.PaginationMode
	}

	if !dara.IsNil(request.Table) {
		query["Table"] = request.Table
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CursorShrink) {
		body["Cursor"] = request.CursorShrink
	}

	if !dara.IsNil(request.FiltersShrink) {
		body["Filters"] = request.FiltersShrink
	}

	if !dara.IsNil(request.IncludeShrink) {
		body["Include"] = request.IncludeShrink
	}

	if !dara.IsNil(request.OrderByShrink) {
		body["OrderBy"] = request.OrderByShrink
	}

	if !dara.IsNil(request.SelectShrink) {
		body["Select"] = request.SelectShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryAppDatabaseRecords"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryAppDatabaseRecordsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the acquisition details of inspiration points, including the list of quota accounts and their expiration status.
//
// Description:
//
// Queries the Supabase instance information corresponding to the resource.
//
// @param request - QueryInspirationAccountDetailsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryInspirationAccountDetailsResponse
func (client *Client) QueryInspirationAccountDetailsWithContext(ctx context.Context, request *QueryInspirationAccountDetailsRequest, runtime *dara.RuntimeOptions) (_result *QueryInspirationAccountDetailsResponse, _err error) {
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

	if !dara.IsNil(request.OrderColumn) {
		query["OrderColumn"] = request.OrderColumn
	}

	if !dara.IsNil(request.OrderType) {
		query["OrderType"] = request.OrderType
	}

	if !dara.IsNil(request.PageNum) {
		query["PageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SourceType) {
		query["SourceType"] = request.SourceType
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryInspirationAccountDetails"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryInspirationAccountDetailsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the inspiration value for service providers.
//
// @param request - QueryInspirationBalanceForPartnerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryInspirationBalanceForPartnerResponse
func (client *Client) QueryInspirationBalanceForPartnerWithContext(ctx context.Context, request *QueryInspirationBalanceForPartnerRequest, runtime *dara.RuntimeOptions) (_result *QueryInspirationBalanceForPartnerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BelongId) {
		query["BelongId"] = request.BelongId
	}

	if !dara.IsNil(request.BelongIdType) {
		query["BelongIdType"] = request.BelongIdType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryInspirationBalanceForPartner"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryInspirationBalanceForPartnerResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the consumption details of inspiration credits.
//
// Description:
//
// Retrieves the configuration information of the code generation plug-in.
//
// @param request - QueryInspirationConsumeRecordsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryInspirationConsumeRecordsResponse
func (client *Client) QueryInspirationConsumeRecordsWithContext(ctx context.Context, request *QueryInspirationConsumeRecordsRequest, runtime *dara.RuntimeOptions) (_result *QueryInspirationConsumeRecordsResponse, _err error) {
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

	if !dara.IsNil(request.OrderColumn) {
		query["OrderColumn"] = request.OrderColumn
	}

	if !dara.IsNil(request.OrderType) {
		query["OrderType"] = request.OrderType
	}

	if !dara.IsNil(request.PageNum) {
		query["PageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SceneName) {
		query["SceneName"] = request.SceneName
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryInspirationConsumeRecords"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryInspirationConsumeRecordsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the asset folder tree.
//
// @param request - QueryMaterialDirectoryTreeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryMaterialDirectoryTreeResponse
func (client *Client) QueryMaterialDirectoryTreeWithContext(ctx context.Context, request *QueryMaterialDirectoryTreeRequest, runtime *dara.RuntimeOptions) (_result *QueryMaterialDirectoryTreeResponse, _err error) {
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

	if !dara.IsNil(request.HiddenPublic) {
		query["HiddenPublic"] = request.HiddenPublic
	}

	if !dara.IsNil(request.Root) {
		query["Root"] = request.Root
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryMaterialDirectoryTree"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryMaterialDirectoryTreeResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of an asset file.
//
// @param request - QueryMaterialFileDetailRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryMaterialFileDetailResponse
func (client *Client) QueryMaterialFileDetailWithContext(ctx context.Context, request *QueryMaterialFileDetailRequest, runtime *dara.RuntimeOptions) (_result *QueryMaterialFileDetailResponse, _err error) {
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

	if !dara.IsNil(request.FileId) {
		query["FileId"] = request.FileId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryMaterialFileDetail"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryMaterialFileDetailResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of asset files.
//
// @param tmpReq - QueryMaterialFileListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryMaterialFileListResponse
func (client *Client) QueryMaterialFileListWithContext(ctx context.Context, tmpReq *QueryMaterialFileListRequest, runtime *dara.RuntimeOptions) (_result *QueryMaterialFileListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &QueryMaterialFileListShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.StatusList) {
		request.StatusListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.StatusList, dara.String("StatusList"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.SuffixList) {
		request.SuffixListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.SuffixList, dara.String("SuffixList"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.TypeList) {
		request.TypeListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TypeList, dara.String("TypeList"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.BizId) {
		query["BizId"] = request.BizId
	}

	if !dara.IsNil(request.DirectoryId) {
		query["DirectoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.MaxFileSize) {
		query["MaxFileSize"] = request.MaxFileSize
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.MinFileSize) {
		query["MinFileSize"] = request.MinFileSize
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.OrderColumn) {
		query["OrderColumn"] = request.OrderColumn
	}

	if !dara.IsNil(request.OrderType) {
		query["OrderType"] = request.OrderType
	}

	if !dara.IsNil(request.PageNum) {
		query["PageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.StatusListShrink) {
		query["StatusList"] = request.StatusListShrink
	}

	if !dara.IsNil(request.SuffixListShrink) {
		query["SuffixList"] = request.SuffixListShrink
	}

	if !dara.IsNil(request.TypeListShrink) {
		query["TypeList"] = request.TypeListShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryMaterialFileList"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryMaterialFileListResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the file overview.
//
// @param tmpReq - QueryMaterialFileSummaryInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryMaterialFileSummaryInfoResponse
func (client *Client) QueryMaterialFileSummaryInfoWithContext(ctx context.Context, tmpReq *QueryMaterialFileSummaryInfoRequest, runtime *dara.RuntimeOptions) (_result *QueryMaterialFileSummaryInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &QueryMaterialFileSummaryInfoShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.StatusList) {
		request.StatusListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.StatusList, dara.String("StatusList"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.TypeList) {
		request.TypeListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TypeList, dara.String("TypeList"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.BizId) {
		query["BizId"] = request.BizId
	}

	if !dara.IsNil(request.DirectoryId) {
		query["DirectoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.OrderColumn) {
		query["OrderColumn"] = request.OrderColumn
	}

	if !dara.IsNil(request.OrderType) {
		query["OrderType"] = request.OrderType
	}

	if !dara.IsNil(request.PageNum) {
		query["PageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.StatusListShrink) {
		query["StatusList"] = request.StatusListShrink
	}

	if !dara.IsNil(request.TypeListShrink) {
		query["TypeList"] = request.TypeListShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryMaterialFileSummaryInfo"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryMaterialFileSummaryInfoResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a material generation task.
//
// @param request - QueryMaterialTaskDetailRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryMaterialTaskDetailResponse
func (client *Client) QueryMaterialTaskDetailWithContext(ctx context.Context, request *QueryMaterialTaskDetailRequest, runtime *dara.RuntimeOptions) (_result *QueryMaterialTaskDetailResponse, _err error) {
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
		Action:      dara.String("QueryMaterialTaskDetail"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryMaterialTaskDetailResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of material generation tasks.
//
// Description:
//
// Queries the list of material generation tasks.
//
// @param tmpReq - QueryMaterialTaskListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryMaterialTaskListResponse
func (client *Client) QueryMaterialTaskListWithContext(ctx context.Context, tmpReq *QueryMaterialTaskListRequest, runtime *dara.RuntimeOptions) (_result *QueryMaterialTaskListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &QueryMaterialTaskListShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.StatusList) {
		request.StatusListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.StatusList, dara.String("StatusList"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.TaskTypeList) {
		request.TaskTypeListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TaskTypeList, dara.String("TaskTypeList"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.BizGroupId) {
		query["BizGroupId"] = request.BizGroupId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.OrderColumn) {
		query["OrderColumn"] = request.OrderColumn
	}

	if !dara.IsNil(request.OrderType) {
		query["OrderType"] = request.OrderType
	}

	if !dara.IsNil(request.PageNum) {
		query["PageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.StatusListShrink) {
		query["StatusList"] = request.StatusListShrink
	}

	if !dara.IsNil(request.TaskTypeListShrink) {
		query["TaskTypeList"] = request.TaskTypeListShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryMaterialTaskList"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryMaterialTaskListResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a single RBAC role.
//
// Description:
//
// Queries the information about an application instance.
//
// @param request - QueryRbacRoleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryRbacRoleResponse
func (client *Client) QueryRbacRoleWithContext(ctx context.Context, request *QueryRbacRoleRequest, runtime *dara.RuntimeOptions) (_result *QueryRbacRoleResponse, _err error) {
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

	if !dara.IsNil(request.RoleId) {
		query["RoleId"] = request.RoleId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryRbacRole"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryRbacRoleResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of role permissions.
//
// Description:
//
// Creates an AI session in Wanxiaozhi 2.0.
//
// @param request - QueryRbacRolePermissionsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryRbacRolePermissionsResponse
func (client *Client) QueryRbacRolePermissionsWithContext(ctx context.Context, request *QueryRbacRolePermissionsRequest, runtime *dara.RuntimeOptions) (_result *QueryRbacRolePermissionsResponse, _err error) {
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

	if !dara.IsNil(request.OrderColumn) {
		query["OrderColumn"] = request.OrderColumn
	}

	if !dara.IsNil(request.OrderType) {
		query["OrderType"] = request.OrderType
	}

	if !dara.IsNil(request.PageNum) {
		query["PageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RoleId) {
		query["RoleId"] = request.RoleId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryRbacRolePermissions"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryRbacRolePermissionsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries user role bindings.
//
// Description:
//
// Queries application instance information.
//
// @param request - QueryRbacUserRolesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryRbacUserRolesResponse
func (client *Client) QueryRbacUserRolesWithContext(ctx context.Context, request *QueryRbacUserRolesRequest, runtime *dara.RuntimeOptions) (_result *QueryRbacUserRolesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationUserId) {
		query["ApplicationUserId"] = request.ApplicationUserId
	}

	if !dara.IsNil(request.BizId) {
		query["BizId"] = request.BizId
	}

	if !dara.IsNil(request.OrderColumn) {
		query["OrderColumn"] = request.OrderColumn
	}

	if !dara.IsNil(request.OrderType) {
		query["OrderType"] = request.OrderType
	}

	if !dara.IsNil(request.PageNum) {
		query["PageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryRbacUserRoles"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryRbacUserRolesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the authentication configuration of the Supabase instance associated with the resource.
//
// Description:
//
// Queries the authentication configuration of the Supabase instance associated with the resource.
//
// @param request - QuerySupabaseAuthConfigsForAdminRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QuerySupabaseAuthConfigsForAdminResponse
func (client *Client) QuerySupabaseAuthConfigsForAdminWithContext(ctx context.Context, request *QuerySupabaseAuthConfigsForAdminRequest, runtime *dara.RuntimeOptions) (_result *QuerySupabaseAuthConfigsForAdminResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AuthType) {
		query["AuthType"] = request.AuthType
	}

	if !dara.IsNil(request.BizId) {
		query["BizId"] = request.BizId
	}

	if !dara.IsNil(request.Env) {
		query["Env"] = request.Env
	}

	if !dara.IsNil(request.OrderColumn) {
		query["OrderColumn"] = request.OrderColumn
	}

	if !dara.IsNil(request.OrderType) {
		query["OrderType"] = request.OrderType
	}

	if !dara.IsNil(request.PageNum) {
		query["PageNum"] = request.PageNum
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
		Action:      dara.String("QuerySupabaseAuthConfigsForAdmin"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QuerySupabaseAuthConfigsForAdminResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the configuration information of the Supabase instance associated with a resource.
//
// Description:
//
// Queries the configuration information of the Supabase instance associated with a resource.
//
// @param request - QuerySupabaseConfigsForAdminRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QuerySupabaseConfigsForAdminResponse
func (client *Client) QuerySupabaseConfigsForAdminWithContext(ctx context.Context, request *QuerySupabaseConfigsForAdminRequest, runtime *dara.RuntimeOptions) (_result *QuerySupabaseConfigsForAdminResponse, _err error) {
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

	if !dara.IsNil(request.Env) {
		query["Env"] = request.Env
	}

	if !dara.IsNil(request.OrderColumn) {
		query["OrderColumn"] = request.OrderColumn
	}

	if !dara.IsNil(request.OrderType) {
		query["OrderType"] = request.OrderType
	}

	if !dara.IsNil(request.PageNum) {
		query["PageNum"] = request.PageNum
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
		Action:      dara.String("QuerySupabaseConfigsForAdmin"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QuerySupabaseConfigsForAdminResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the Supabase instance information associated with a resource.
//
// Description:
//
// Queries the Supabase instance information associated with a resource.
//
// @param request - QuerySupabaseInstanceInfoForAdminRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QuerySupabaseInstanceInfoForAdminResponse
func (client *Client) QuerySupabaseInstanceInfoForAdminWithContext(ctx context.Context, request *QuerySupabaseInstanceInfoForAdminRequest, runtime *dara.RuntimeOptions) (_result *QuerySupabaseInstanceInfoForAdminResponse, _err error) {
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

	if !dara.IsNil(request.Env) {
		query["Env"] = request.Env
	}

	if !dara.IsNil(request.OrderColumn) {
		query["OrderColumn"] = request.OrderColumn
	}

	if !dara.IsNil(request.OrderType) {
		query["OrderType"] = request.OrderType
	}

	if !dara.IsNil(request.PageNum) {
		query["PageNum"] = request.PageNum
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
		Action:      dara.String("QuerySupabaseInstanceInfoForAdmin"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QuerySupabaseInstanceInfoForAdminResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Reconnects to an AI conversation.
//
// Description:
//
// Retrieves the configuration information of the code generation plug-in.
//
// @param request - ReconnectAppChatRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ReconnectAppChatResponse
func (client *Client) ReconnectAppChatWithSSECtx(ctx context.Context, request *ReconnectAppChatRequest, runtime *dara.RuntimeOptions, _yield chan *ReconnectAppChatResponse, _yieldErr chan error) {
	defer close(_yield)
	client.reconnectAppChatWithSSECtx_opYieldFunc(_yield, _yieldErr, ctx, request, runtime)
	return
}

// Summary:
//
// Reconnects to an AI conversation.
//
// Description:
//
// Retrieves the configuration information of the code generation plug-in.
//
// @param request - ReconnectAppChatRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ReconnectAppChatResponse
func (client *Client) ReconnectAppChatWithContext(ctx context.Context, request *ReconnectAppChatRequest, runtime *dara.RuntimeOptions) (_result *ReconnectAppChatResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ChatId) {
		body["ChatId"] = request.ChatId
	}

	if !dara.IsNil(request.ConversationId) {
		body["ConversationId"] = request.ConversationId
	}

	if !dara.IsNil(request.LastEventId) {
		body["LastEventId"] = request.LastEventId
	}

	if !dara.IsNil(request.LatestMessageCreateTime) {
		body["LatestMessageCreateTime"] = request.LatestMessageCreateTime
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ReconnectAppChat"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("string"),
	}
	_result = &ReconnectAppChatResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Refreshes the logon-free ticket for a website builder instance.
//
// @param request - RefreshAppInstanceTicketRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RefreshAppInstanceTicketResponse
func (client *Client) RefreshAppInstanceTicketWithContext(ctx context.Context, request *RefreshAppInstanceTicketRequest, runtime *dara.RuntimeOptions) (_result *RefreshAppInstanceTicketResponse, _err error) {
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

	if !dara.IsNil(request.Token) {
		query["Token"] = request.Token
	}

	if !dara.IsNil(request.Uuid) {
		query["Uuid"] = request.Uuid
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RefreshAppInstanceTicket"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RefreshAppInstanceTicketResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Issues a refund for a channel partner\\"s website building service.
//
// @param request - RefundAppInstanceForPartnerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RefundAppInstanceForPartnerResponse
func (client *Client) RefundAppInstanceForPartnerWithContext(ctx context.Context, request *RefundAppInstanceForPartnerRequest, runtime *dara.RuntimeOptions) (_result *RefundAppInstanceForPartnerResponse, _err error) {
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

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.RefundReason) {
		query["RefundReason"] = request.RefundReason
	}

	if !dara.IsNil(request.UserId) {
		query["UserId"] = request.UserId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RefundAppInstanceForPartner"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RefundAppInstanceForPartnerResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Removes a logon method from a specified instance by logon method ID and returns whether the removal was successful.
//
// Description:
//
// Applies to cloud-native instances that support mobile phone number logon. Only the instance owner or a valid channel partner associated with the instance can call this operation. You can obtain the LoginMethodId from AddAppLoginMethod or ListAppLoginMethods. If the record no longer exists, Removed is false. When you retry the same request, use the same ClientToken to return the original processing result.
//
// @param request - RemoveAppLoginMethodRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RemoveAppLoginMethodResponse
func (client *Client) RemoveAppLoginMethodWithContext(ctx context.Context, request *RemoveAppLoginMethodRequest, runtime *dara.RuntimeOptions) (_result *RemoveAppLoginMethodResponse, _err error) {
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

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.LoginMethodId) {
		query["LoginMethodId"] = request.LoginMethodId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RemoveAppLoginMethod"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RemoveAppLoginMethodResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Removes the RBAC role hierarchy.
//
// Description:
//
// Queries the application instance information.
//
// @param request - RemoveRbacRoleHierarchyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RemoveRbacRoleHierarchyResponse
func (client *Client) RemoveRbacRoleHierarchyWithContext(ctx context.Context, request *RemoveRbacRoleHierarchyRequest, runtime *dara.RuntimeOptions) (_result *RemoveRbacRoleHierarchyResponse, _err error) {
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

	if !dara.IsNil(request.ChildRoleId) {
		query["ChildRoleId"] = request.ChildRoleId
	}

	if !dara.IsNil(request.ParentRoleId) {
		query["ParentRoleId"] = request.ParentRoleId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RemoveRbacRoleHierarchy"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RemoveRbacRoleHierarchyResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Renews a website builder application instance.
//
// @param request - RenewAppInstanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RenewAppInstanceResponse
func (client *Client) RenewAppInstanceWithContext(ctx context.Context, request *RenewAppInstanceRequest, runtime *dara.RuntimeOptions) (_result *RenewAppInstanceResponse, _err error) {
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

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.Duration) {
		query["Duration"] = request.Duration
	}

	if !dara.IsNil(request.Extend) {
		query["Extend"] = request.Extend
	}

	if !dara.IsNil(request.PaymentType) {
		query["PaymentType"] = request.PaymentType
	}

	if !dara.IsNil(request.PricingCycle) {
		query["PricingCycle"] = request.PricingCycle
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RenewAppInstance"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RenewAppInstanceResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Renews or refreshes a sandbox environment.
//
// Description:
//
// Retrieves the configuration information of the code generation plug-in.
//
// @param request - RenewAppSandboxRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RenewAppSandboxResponse
func (client *Client) RenewAppSandboxWithContext(ctx context.Context, request *RenewAppSandboxRequest, runtime *dara.RuntimeOptions) (_result *RenewAppSandboxResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConversationId) {
		query["ConversationId"] = request.ConversationId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RenewAppSandbox"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RenewAppSandboxResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Reports the publishing result.
//
// Description:
//
// Reports the publishing result.
//
// @param request - ReportChannelPublishResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ReportChannelPublishResultResponse
func (client *Client) ReportChannelPublishResultWithContext(ctx context.Context, request *ReportChannelPublishResultRequest, runtime *dara.RuntimeOptions) (_result *ReportChannelPublishResultResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ChannelAccountName) {
		query["ChannelAccountName"] = request.ChannelAccountName
	}

	if !dara.IsNil(request.DraftId) {
		query["DraftId"] = request.DraftId
	}

	if !dara.IsNil(request.ExternalId) {
		query["ExternalId"] = request.ExternalId
	}

	if !dara.IsNil(request.ExternalUrl) {
		query["ExternalUrl"] = request.ExternalUrl
	}

	if !dara.IsNil(request.FailReason) {
		query["FailReason"] = request.FailReason
	}

	if !dara.IsNil(request.Success) {
		query["Success"] = request.Success
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ReportChannelPublishResult"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ReportChannelPublishResultResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits the generation target based on the application and task identifiers. Returns a registration, conflict, or rejection result.
//
// Description:
//
// Only authorized partner services can call this operation. ProviderAppId must be bound to the BizId in the current environment. If the same application and task report the same instance and target again, RECEIVED is returned. If the target or instance conflicts, CONFLICT is returned. EventId is used to track the submission event.
//
// @param request - ReportGenerationTargetRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ReportGenerationTargetResponse
func (client *Client) ReportGenerationTargetWithContext(ctx context.Context, request *ReportGenerationTargetRequest, runtime *dara.RuntimeOptions) (_result *ReportGenerationTargetResponse, _err error) {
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

	if !dara.IsNil(request.EventId) {
		query["EventId"] = request.EventId
	}

	if !dara.IsNil(request.GenerationTarget) {
		query["GenerationTarget"] = request.GenerationTarget
	}

	if !dara.IsNil(request.ProviderAppId) {
		query["ProviderAppId"] = request.ProviderAppId
	}

	if !dara.IsNil(request.ProviderTaskId) {
		query["ProviderTaskId"] = request.ProviderTaskId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ReportGenerationTarget"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ReportGenerationTargetResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retries publishing.
//
// Description:
//
// Retries publishing.
//
// @param request - RetryChannelPublishRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RetryChannelPublishResponse
func (client *Client) RetryChannelPublishWithContext(ctx context.Context, request *RetryChannelPublishRequest, runtime *dara.RuntimeOptions) (_result *RetryChannelPublishResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DraftId) {
		query["DraftId"] = request.DraftId
	}

	if !dara.IsNil(request.ExpectedWebsiteDraftVersion) {
		query["ExpectedWebsiteDraftVersion"] = request.ExpectedWebsiteDraftVersion
	}

	if !dara.IsNil(request.WebsiteId) {
		query["WebsiteId"] = request.WebsiteId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RetryChannelPublish"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RetryChannelPublishResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Revokes a user role.
//
// Description:
//
// Wanxiaozhi 2.0 AI conversation.
//
// @param request - RevokeRbacUserRoleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RevokeRbacUserRoleResponse
func (client *Client) RevokeRbacUserRoleWithContext(ctx context.Context, request *RevokeRbacUserRoleRequest, runtime *dara.RuntimeOptions) (_result *RevokeRbacUserRoleResponse, _err error) {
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

	if !dara.IsNil(request.UserRoleData) {
		query["UserRoleData"] = request.UserRoleData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RevokeRbacUserRole"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RevokeRbacUserRoleResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Rewrites the title using AI.
//
// Description:
//
// Rewrites the channel title.
//
// @param request - RewriteChannelTitleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RewriteChannelTitleResponse
func (client *Client) RewriteChannelTitleWithContext(ctx context.Context, request *RewriteChannelTitleRequest, runtime *dara.RuntimeOptions) (_result *RewriteChannelTitleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DraftId) {
		query["DraftId"] = request.DraftId
	}

	if !dara.IsNil(request.ExpectedWebsiteDraftVersion) {
		query["ExpectedWebsiteDraftVersion"] = request.ExpectedWebsiteDraftVersion
	}

	if !dara.IsNil(request.UserRequirement) {
		query["UserRequirement"] = request.UserRequirement
	}

	if !dara.IsNil(request.WebsiteId) {
		query["WebsiteId"] = request.WebsiteId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RewriteChannelTitle"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RewriteChannelTitleResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Rolls back a code snapshot.
//
// Description:
//
// Retrieves the configuration information of the code generation plugin.
//
// @param request - RollbackAppCodeSnapshotRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RollbackAppCodeSnapshotResponse
func (client *Client) RollbackAppCodeSnapshotWithContext(ctx context.Context, request *RollbackAppCodeSnapshotRequest, runtime *dara.RuntimeOptions) (_result *RollbackAppCodeSnapshotResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.SiteId) {
		query["SiteId"] = request.SiteId
	}

	if !dara.IsNil(request.TargetLogicalNumber) {
		query["TargetLogicalNumber"] = request.TargetLogicalNumber
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RollbackAppCodeSnapshot"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RollbackAppCodeSnapshotResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Rolls back the deployment of an application instance.
//
// Description:
//
// Queries application instance information.
//
// @param request - RollbackAppInstancePublishRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RollbackAppInstancePublishResponse
func (client *Client) RollbackAppInstancePublishWithContext(ctx context.Context, request *RollbackAppInstancePublishRequest, runtime *dara.RuntimeOptions) (_result *RollbackAppInstancePublishResponse, _err error) {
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

	if !dara.IsNil(request.DeployChannel) {
		query["DeployChannel"] = request.DeployChannel
	}

	if !dara.IsNil(request.PublishNumber) {
		query["PublishNumber"] = request.PublishNumber
	}

	if !dara.IsNil(request.QuickRollback) {
		query["QuickRollback"] = request.QuickRollback
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RollbackAppInstancePublish"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RollbackAppInstancePublishResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Rolls back the version of an application plug-in.
//
// Description:
//
// Retrieves the configuration information of the code generation plug-in.
//
// @param request - RollbackAppPluginVersionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RollbackAppPluginVersionResponse
func (client *Client) RollbackAppPluginVersionWithContext(ctx context.Context, request *RollbackAppPluginVersionRequest, runtime *dara.RuntimeOptions) (_result *RollbackAppPluginVersionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.PluginId) {
		query["PluginId"] = request.PluginId
	}

	if !dara.IsNil(request.PluginVersion) {
		query["PluginVersion"] = request.PluginVersion
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RollbackAppPluginVersion"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RollbackAppPluginVersionResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Atomically saves products, category associations, and SKUs for a site.
//
// @param tmpReq - SaveAppProductAtomicRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SaveAppProductAtomicResponse
func (client *Client) SaveAppProductAtomicWithContext(ctx context.Context, tmpReq *SaveAppProductAtomicRequest, runtime *dara.RuntimeOptions) (_result *SaveAppProductAtomicResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &SaveAppProductAtomicShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CategoryIds) {
		request.CategoryIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CategoryIds, dara.String("CategoryIds"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Product) {
		request.ProductShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Product, dara.String("Product"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Skus) {
		request.SkusShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Skus, dara.String("Skus"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.BizId) {
		query["BizId"] = request.BizId
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.ExpectedRevision) {
		query["ExpectedRevision"] = request.ExpectedRevision
	}

	if !dara.IsNil(request.ExternalSyncKey) {
		query["ExternalSyncKey"] = request.ExternalSyncKey
	}

	if !dara.IsNil(request.ProductId) {
		query["ProductId"] = request.ProductId
	}

	if !dara.IsNil(request.SyncMode) {
		query["SyncMode"] = request.SyncMode
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CategoryIdsShrink) {
		body["CategoryIds"] = request.CategoryIdsShrink
	}

	if !dara.IsNil(request.ProductShrink) {
		body["Product"] = request.ProductShrink
	}

	if !dara.IsNil(request.SkusShrink) {
		body["Skus"] = request.SkusShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SaveAppProductAtomic"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SaveAppProductAtomicResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Saves a requirement.
//
// Description:
//
// Retrieves the configuration information of the code generation plug-in.
//
// @param request - SaveAppRequirementRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SaveAppRequirementResponse
func (client *Client) SaveAppRequirementWithContext(ctx context.Context, request *SaveAppRequirementRequest, runtime *dara.RuntimeOptions) (_result *SaveAppRequirementResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConversationId) {
		query["ConversationId"] = request.ConversationId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Prd) {
		body["Prd"] = request.Prd
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SaveAppRequirement"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SaveAppRequirementResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Saves Supabase secrets.
//
// Description:
//
// The Supabase instance information corresponding to the operated resource.
//
// @param request - SaveAppSupabaseSecretsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SaveAppSupabaseSecretsResponse
func (client *Client) SaveAppSupabaseSecretsWithContext(ctx context.Context, request *SaveAppSupabaseSecretsRequest, runtime *dara.RuntimeOptions) (_result *SaveAppSupabaseSecretsResponse, _err error) {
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

	if !dara.IsNil(request.SecretsJson) {
		query["SecretsJson"] = request.SecretsJson
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SaveAppSupabaseSecrets"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SaveAppSupabaseSecretsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Saves a channel draft.
//
// Description:
//
// Saves a channel draft.
//
// @param tmpReq - SaveChannelDraftRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SaveChannelDraftResponse
func (client *Client) SaveChannelDraftWithContext(ctx context.Context, tmpReq *SaveChannelDraftRequest, runtime *dara.RuntimeOptions) (_result *SaveChannelDraftResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &SaveChannelDraftShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CoverImages) {
		request.CoverImagesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CoverImages, dara.String("CoverImages"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AdaptedContent) {
		query["AdaptedContent"] = request.AdaptedContent
	}

	if !dara.IsNil(request.AdaptedTitle) {
		query["AdaptedTitle"] = request.AdaptedTitle
	}

	if !dara.IsNil(request.ChannelAccountName) {
		query["ChannelAccountName"] = request.ChannelAccountName
	}

	if !dara.IsNil(request.ClearCoverImages) {
		query["ClearCoverImages"] = request.ClearCoverImages
	}

	if !dara.IsNil(request.CoverImagesShrink) {
		query["CoverImages"] = request.CoverImagesShrink
	}

	if !dara.IsNil(request.DraftId) {
		query["DraftId"] = request.DraftId
	}

	if !dara.IsNil(request.ExpectedWebsiteDraftVersion) {
		query["ExpectedWebsiteDraftVersion"] = request.ExpectedWebsiteDraftVersion
	}

	if !dara.IsNil(request.WebsiteId) {
		query["WebsiteId"] = request.WebsiteId
	}

	if !dara.IsNil(request.WebsiteNavName) {
		query["WebsiteNavName"] = request.WebsiteNavName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SaveChannelDraft"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SaveChannelDraftResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Searches for images.
//
// @param tmpReq - SearchImageRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SearchImageResponse
func (client *Client) SearchImageWithContext(ctx context.Context, tmpReq *SearchImageRequest, runtime *dara.RuntimeOptions) (_result *SearchImageResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &SearchImageShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Tags) {
		request.TagsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Tags, dara.String("Tags"), dara.String("simple"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.ColorHex) {
		query["ColorHex"] = request.ColorHex
	}

	if !dara.IsNil(request.HasPerson) {
		query["HasPerson"] = request.HasPerson
	}

	if !dara.IsNil(request.ImageCategory) {
		query["ImageCategory"] = request.ImageCategory
	}

	if !dara.IsNil(request.ImageRatio) {
		query["ImageRatio"] = request.ImageRatio
	}

	if !dara.IsNil(request.MaxHeight) {
		query["MaxHeight"] = request.MaxHeight
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.MaxWidth) {
		query["MaxWidth"] = request.MaxWidth
	}

	if !dara.IsNil(request.MinHeight) {
		query["MinHeight"] = request.MinHeight
	}

	if !dara.IsNil(request.MinWidth) {
		query["MinWidth"] = request.MinWidth
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.OssKey) {
		query["OssKey"] = request.OssKey
	}

	if !dara.IsNil(request.Size) {
		query["Size"] = request.Size
	}

	if !dara.IsNil(request.Start) {
		query["Start"] = request.Start
	}

	if !dara.IsNil(request.TagsShrink) {
		query["Tags"] = request.TagsShrink
	}

	if !dara.IsNil(request.Text) {
		query["Text"] = request.Text
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SearchImage"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SearchImageResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Configures the SSL certificate for a website.
//
// @param request - SetAppDomainCertificateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetAppDomainCertificateResponse
func (client *Client) SetAppDomainCertificateWithContext(ctx context.Context, request *SetAppDomainCertificateRequest, runtime *dara.RuntimeOptions) (_result *SetAppDomainCertificateResponse, _err error) {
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

	if !dara.IsNil(request.CertificateName) {
		query["CertificateName"] = request.CertificateName
	}

	if !dara.IsNil(request.CertificateType) {
		query["CertificateType"] = request.CertificateType
	}

	if !dara.IsNil(request.DomainName) {
		query["DomainName"] = request.DomainName
	}

	if !dara.IsNil(request.PrivateKey) {
		query["PrivateKey"] = request.PrivateKey
	}

	if !dara.IsNil(request.PublicKey) {
		query["PublicKey"] = request.PublicKey
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetAppDomainCertificate"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetAppDomainCertificateResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sets the RBAC role hierarchy.
//
// Description:
//
// Retrieves the configuration information of the code generation plug-in.
//
// @param request - SetRbacRoleHierarchyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetRbacRoleHierarchyResponse
func (client *Client) SetRbacRoleHierarchyWithContext(ctx context.Context, request *SetRbacRoleHierarchyRequest, runtime *dara.RuntimeOptions) (_result *SetRbacRoleHierarchyResponse, _err error) {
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

	if !dara.IsNil(request.ChildRoleId) {
		query["ChildRoleId"] = request.ChildRoleId
	}

	if !dara.IsNil(request.ParentRoleId) {
		query["ParentRoleId"] = request.ParentRoleId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetRbacRoleHierarchy"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetRbacRoleHierarchyResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Initiates the logon process of a specified instance for a partner. Returns a flow in flow mode, or an SMS verification code challenge in compatibility mode.
//
// Description:
//
// Only authorized partner services can call this API. BizId and AppId must be bound in the current environment. If ContractVersion=2 is passed, a flow is returned, and you can subsequently call VerifyAppInstanceLoginForPartner to send and verify codes step by step. If ContractVersion is omitted, compatibility mode is used. In this mode, submit a phone number when initiating the request, and a challenge is returned upon success. Reuse the ClientToken for retries of the same request.
//
// @param tmpReq - StartAppInstanceLoginForPartnerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StartAppInstanceLoginForPartnerResponse
func (client *Client) StartAppInstanceLoginForPartnerWithContext(ctx context.Context, tmpReq *StartAppInstanceLoginForPartnerRequest, runtime *dara.RuntimeOptions) (_result *StartAppInstanceLoginForPartnerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &StartAppInstanceLoginForPartnerShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Identifier) {
		request.IdentifierShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Identifier, dara.String("Identifier"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppId) {
		query["AppId"] = request.AppId
	}

	if !dara.IsNil(request.BizId) {
		query["BizId"] = request.BizId
	}

	if !dara.IsNil(request.BrowserBinding) {
		query["BrowserBinding"] = request.BrowserBinding
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.ContractVersion) {
		query["ContractVersion"] = request.ContractVersion
	}

	if !dara.IsNil(request.IdentifierShrink) {
		query["Identifier"] = request.IdentifierShrink
	}

	if !dara.IsNil(request.LoginAttemptId) {
		query["LoginAttemptId"] = request.LoginAttemptId
	}

	if !dara.IsNil(request.Type) {
		query["Type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("StartAppInstanceLoginForPartner"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &StartAppInstanceLoginForPartnerResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits an SEO index.
//
// Description:
//
// Retrieves the configuration information of the code generation plugin.
//
// @param request - SubmitAppSeoIndexRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitAppSeoIndexResponse
func (client *Client) SubmitAppSeoIndexWithContext(ctx context.Context, request *SubmitAppSeoIndexRequest, runtime *dara.RuntimeOptions) (_result *SubmitAppSeoIndexResponse, _err error) {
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

	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
	}

	if !dara.IsNil(request.SeType) {
		query["SeType"] = request.SeType
	}

	if !dara.IsNil(request.SubmitLater) {
		query["SubmitLater"] = request.SubmitLater
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitAppSeoIndex"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitAppSeoIndexResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits image generation items for asynchronous processing and returns a task ID upon successful acceptance. You can query the execution status and generated images by calling the query API.
//
// Description:
//
// This API operation generates images based on the submitted items for partners and returns a task ID upon acceptance. The generation process is executed asynchronously. You can query the task status and generated images by calling the query API.
//
// @param request - SubmitImageGenerationTaskForPartnerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitImageGenerationTaskForPartnerResponse
func (client *Client) SubmitImageGenerationTaskForPartnerWithContext(ctx context.Context, request *SubmitImageGenerationTaskForPartnerRequest, runtime *dara.RuntimeOptions) (_result *SubmitImageGenerationTaskForPartnerResponse, _err error) {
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

	if !dara.IsNil(request.Items) {
		query["Items"] = request.Items
	}

	if !dara.IsNil(request.Measure) {
		query["Measure"] = request.Measure
	}

	if !dara.IsNil(request.SiteId) {
		query["SiteId"] = request.SiteId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitImageGenerationTaskForPartner"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitImageGenerationTaskForPartnerResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits a material generation task.
//
// Description:
//
// Submits a material generation task.
//
// @param request - SubmitMaterialTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitMaterialTaskResponse
func (client *Client) SubmitMaterialTaskWithContext(ctx context.Context, request *SubmitMaterialTaskRequest, runtime *dara.RuntimeOptions) (_result *SubmitMaterialTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BizGroupId) {
		query["BizGroupId"] = request.BizGroupId
	}

	if !dara.IsNil(request.TaskParam) {
		query["TaskParam"] = request.TaskParam
	}

	if !dara.IsNil(request.TaskType) {
		query["TaskType"] = request.TaskType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitMaterialTask"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitMaterialTaskResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Switches to a specified conversation.
//
// Description:
//
// Creates an AI conversation through the Wanxiaozhi 2.0 interface.
//
// @param request - SwitchAppConversationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SwitchAppConversationResponse
func (client *Client) SwitchAppConversationWithContext(ctx context.Context, request *SwitchAppConversationRequest, runtime *dara.RuntimeOptions) (_result *SwitchAppConversationResponse, _err error) {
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

	if !dara.IsNil(request.BotId) {
		query["BotId"] = request.BotId
	}

	if !dara.IsNil(request.TaskType) {
		query["TaskType"] = request.TaskType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SwitchAppConversation"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SwitchAppConversationResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Synchronizes partner application instances.
//
// @param tmpReq - SyncAppInstanceForPartnerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SyncAppInstanceForPartnerResponse
func (client *Client) SyncAppInstanceForPartnerWithContext(ctx context.Context, tmpReq *SyncAppInstanceForPartnerRequest, runtime *dara.RuntimeOptions) (_result *SyncAppInstanceForPartnerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &SyncAppInstanceForPartnerShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.AppInstance) {
		request.AppInstanceShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.AppInstance, dara.String("AppInstance"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppInstanceShrink) {
		query["AppInstance"] = request.AppInstanceShrink
	}

	if !dara.IsNil(request.EventType) {
		query["EventType"] = request.EventType
	}

	if !dara.IsNil(request.Operator) {
		query["Operator"] = request.Operator
	}

	if !dara.IsNil(request.SourceBizId) {
		query["SourceBizId"] = request.SourceBizId
	}

	if !dara.IsNil(request.SourceType) {
		query["SourceType"] = request.SourceType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SyncAppInstanceForPartner"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SyncAppInstanceForPartnerResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Translates a channel draft.
//
// Description:
//
// Translates a channel draft.
//
// @param request - TranslateChannelDraftRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return TranslateChannelDraftResponse
func (client *Client) TranslateChannelDraftWithContext(ctx context.Context, request *TranslateChannelDraftRequest, runtime *dara.RuntimeOptions) (_result *TranslateChannelDraftResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DraftId) {
		query["DraftId"] = request.DraftId
	}

	if !dara.IsNil(request.ExpectedWebsiteDraftVersion) {
		query["ExpectedWebsiteDraftVersion"] = request.ExpectedWebsiteDraftVersion
	}

	if !dara.IsNil(request.WebsiteId) {
		query["WebsiteId"] = request.WebsiteId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("TranslateChannelDraft"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &TranslateChannelDraftResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Unbinds a domain name from a website and deletes the related DNS records.
//
// @param request - UnbindAppDomainRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UnbindAppDomainResponse
func (client *Client) UnbindAppDomainWithContext(ctx context.Context, request *UnbindAppDomainRequest, runtime *dara.RuntimeOptions) (_result *UnbindAppDomainResponse, _err error) {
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

	if !dara.IsNil(request.DomainName) {
		query["DomainName"] = request.DomainName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UnbindAppDomain"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UnbindAppDomainResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Uninstalls an application plug-in from the current user account.
//
// Description:
//
// Retrieves the configuration information of the code generation plug-in.
//
// @param request - UninstallAppPluginRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UninstallAppPluginResponse
func (client *Client) UninstallAppPluginWithContext(ctx context.Context, request *UninstallAppPluginRequest, runtime *dara.RuntimeOptions) (_result *UninstallAppPluginResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.PluginId) {
		query["PluginId"] = request.PluginId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UninstallAppPlugin"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UninstallAppPluginResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the message content.
//
// Description:
//
// The API operation for querying the AI conversation history in Wanxiaozhi 2.0.
//
// @param request - UpdateAppChatMessageRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateAppChatMessageResponse
func (client *Client) UpdateAppChatMessageWithContext(ctx context.Context, request *UpdateAppChatMessageRequest, runtime *dara.RuntimeOptions) (_result *UpdateAppChatMessageResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AddedMetaData) {
		query["AddedMetaData"] = request.AddedMetaData
	}

	if !dara.IsNil(request.Content) {
		query["Content"] = request.Content
	}

	if !dara.IsNil(request.ConversationId) {
		query["ConversationId"] = request.ConversationId
	}

	if !dara.IsNil(request.MessageId) {
		query["MessageId"] = request.MessageId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateAppChatMessage"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateAppChatMessageResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Edits JSX code.
//
// Description:
//
// Retrieves the configuration information of the code generation plugin.
//
// @param request - UpdateAppCodeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateAppCodeResponse
func (client *Client) UpdateAppCodeWithContext(ctx context.Context, request *UpdateAppCodeRequest, runtime *dara.RuntimeOptions) (_result *UpdateAppCodeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Content) {
		query["Content"] = request.Content
	}

	if !dara.IsNil(request.ConversationId) {
		query["ConversationId"] = request.ConversationId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateAppCode"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateAppCodeResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates site content.
//
// @param tmpReq - UpdateAppDatabaseRecordRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateAppDatabaseRecordResponse
func (client *Client) UpdateAppDatabaseRecordWithContext(ctx context.Context, tmpReq *UpdateAppDatabaseRecordRequest, runtime *dara.RuntimeOptions) (_result *UpdateAppDatabaseRecordResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpdateAppDatabaseRecordShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Patch) {
		request.PatchShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Patch, dara.String("Patch"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.BizId) {
		query["BizId"] = request.BizId
	}

	if !dara.IsNil(request.ExpectedRevision) {
		query["ExpectedRevision"] = request.ExpectedRevision
	}

	if !dara.IsNil(request.Id) {
		query["Id"] = request.Id
	}

	if !dara.IsNil(request.Table) {
		query["Table"] = request.Table
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.PatchShrink) {
		body["Patch"] = request.PatchShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateAppDatabaseRecord"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateAppDatabaseRecordResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a file.
//
// Description:
//
// Retrieves the configuration information of the code generation plugin.
//
// @param request - UpdateAppFileRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateAppFileResponse
func (client *Client) UpdateAppFileWithContext(ctx context.Context, request *UpdateAppFileRequest, runtime *dara.RuntimeOptions) (_result *UpdateAppFileResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Content) {
		query["Content"] = request.Content
	}

	if !dara.IsNil(request.ConversationId) {
		query["ConversationId"] = request.ConversationId
	}

	if !dara.IsNil(request.FilePath) {
		query["FilePath"] = request.FilePath
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateAppFile"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateAppFileResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Changes the specifications of a website builder instance.
//
// Description:
//
// Queries the application instance information.
//
// @param tmpReq - UpdateAppInstanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateAppInstanceResponse
func (client *Client) UpdateAppInstanceWithContext(ctx context.Context, tmpReq *UpdateAppInstanceRequest, runtime *dara.RuntimeOptions) (_result *UpdateAppInstanceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpdateAppInstanceShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Tags) {
		request.TagsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Tags, dara.String("Tags"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationType) {
		query["ApplicationType"] = request.ApplicationType
	}

	if !dara.IsNil(request.BizId) {
		query["BizId"] = request.BizId
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.DeployArea) {
		query["DeployArea"] = request.DeployArea
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.Extend) {
		query["Extend"] = request.Extend
	}

	if !dara.IsNil(request.IconUrl) {
		query["IconUrl"] = request.IconUrl
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.PaymentType) {
		query["PaymentType"] = request.PaymentType
	}

	if !dara.IsNil(request.SiteVersion) {
		query["SiteVersion"] = request.SiteVersion
	}

	if !dara.IsNil(request.ThumbnailUrl) {
		query["ThumbnailUrl"] = request.ThumbnailUrl
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ResourceGroupId) {
		body["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.TagsShrink) {
		body["Tags"] = request.TagsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateAppInstance"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateAppInstanceResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates an application plug-in.
//
// Description:
//
// Retrieves the configuration information of the code generation plug-in.
//
// @param request - UpdateAppPluginRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateAppPluginResponse
func (client *Client) UpdateAppPluginWithContext(ctx context.Context, request *UpdateAppPluginRequest, runtime *dara.RuntimeOptions) (_result *UpdateAppPluginResponse, _err error) {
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

	if !dara.IsNil(request.ConfigItems) {
		query["ConfigItems"] = request.ConfigItems
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.Extend) {
		query["Extend"] = request.Extend
	}

	if !dara.IsNil(request.Hooks) {
		query["Hooks"] = request.Hooks
	}

	if !dara.IsNil(request.Icon) {
		query["Icon"] = request.Icon
	}

	if !dara.IsNil(request.PluginId) {
		query["PluginId"] = request.PluginId
	}

	if !dara.IsNil(request.PluginName) {
		query["PluginName"] = request.PluginName
	}

	if !dara.IsNil(request.PluginVersion) {
		query["PluginVersion"] = request.PluginVersion
	}

	if !dara.IsNil(request.SkillHeader) {
		query["SkillHeader"] = request.SkillHeader
	}

	if !dara.IsNil(request.Tags) {
		query["Tags"] = request.Tags
	}

	if !dara.IsNil(request.Visibility) {
		query["Visibility"] = request.Visibility
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateAppPlugin"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateAppPluginResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the SEO index status.
//
// Description:
//
// Wanxiaozhi 2.0 AI conversation.
//
// @param request - UpdateAppSeoStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateAppSeoStatusResponse
func (client *Client) UpdateAppSeoStatusWithContext(ctx context.Context, request *UpdateAppSeoStatusRequest, runtime *dara.RuntimeOptions) (_result *UpdateAppSeoStatusResponse, _err error) {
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

	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
	}

	if !dara.IsNil(request.SeAuthInfo) {
		query["SeAuthInfo"] = request.SeAuthInfo
	}

	if !dara.IsNil(request.SeIndexStatus) {
		query["SeIndexStatus"] = request.SeIndexStatus
	}

	if !dara.IsNil(request.SeType) {
		query["SeType"] = request.SeType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateAppSeoStatus"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateAppSeoStatusResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the Supabase authentication configuration.
//
// Description:
//
// Queries the Supabase instance authentication configuration information corresponding to a resource.
//
// @param request - UpdateAppSupabaseAuthConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateAppSupabaseAuthConfigResponse
func (client *Client) UpdateAppSupabaseAuthConfigWithContext(ctx context.Context, request *UpdateAppSupabaseAuthConfigRequest, runtime *dara.RuntimeOptions) (_result *UpdateAppSupabaseAuthConfigResponse, _err error) {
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

	if !dara.IsNil(request.ConfigsJson) {
		query["ConfigsJson"] = request.ConfigsJson
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateAppSupabaseAuthConfig"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateAppSupabaseAuthConfigResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a Supabase key.
//
// Description:
//
// The Supabase instance information corresponding to the operated resource.
//
// @param request - UpdateAppSupabaseSecretRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateAppSupabaseSecretResponse
func (client *Client) UpdateAppSupabaseSecretWithContext(ctx context.Context, request *UpdateAppSupabaseSecretRequest, runtime *dara.RuntimeOptions) (_result *UpdateAppSupabaseSecretResponse, _err error) {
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

	if !dara.IsNil(request.SecretKey) {
		query["SecretKey"] = request.SecretKey
	}

	if !dara.IsNil(request.SecretName) {
		query["SecretName"] = request.SecretName
	}

	if !dara.IsNil(request.SecretType) {
		query["SecretType"] = request.SecretType
	}

	if !dara.IsNil(request.SecretValue) {
		query["SecretValue"] = request.SecretValue
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateAppSupabaseSecret"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateAppSupabaseSecretResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the intelligent translation configuration for an application.
//
// Description:
//
// Updates the AutoTranslate configuration for a website. This includes the switch, source language, target language list, display mode, target selector, and crawler skip switch. When translation is enabled, sourceLanguage and targetLanguages are required. After saving, the platform automatically refreshes the website translation configuration. When disabled, only the switch is turned off and the existing configuration is retained. The caller must be the account that owns the application instance corresponding to the BizId.
//
// @param tmpReq - UpdateAppTranslateConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateAppTranslateConfigResponse
func (client *Client) UpdateAppTranslateConfigWithContext(ctx context.Context, tmpReq *UpdateAppTranslateConfigRequest, runtime *dara.RuntimeOptions) (_result *UpdateAppTranslateConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpdateAppTranslateConfigShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.TargetLanguages) {
		request.TargetLanguagesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TargetLanguages, dara.String("TargetLanguages"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.BizId) {
		query["BizId"] = request.BizId
	}

	if !dara.IsNil(request.DisplayMode) {
		query["DisplayMode"] = request.DisplayMode
	}

	if !dara.IsNil(request.Enabled) {
		query["Enabled"] = request.Enabled
	}

	if !dara.IsNil(request.SkipBotTranslate) {
		query["SkipBotTranslate"] = request.SkipBotTranslate
	}

	if !dara.IsNil(request.SourceLanguage) {
		query["SourceLanguage"] = request.SourceLanguage
	}

	if !dara.IsNil(request.TargetLanguagesShrink) {
		query["TargetLanguages"] = request.TargetLanguagesShrink
	}

	if !dara.IsNil(request.TargetSelector) {
		query["TargetSelector"] = request.TargetSelector
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateAppTranslateConfig"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateAppTranslateConfigResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the binding information of a mini program.
//
// @param request - UpdateMiniAppBindingRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateMiniAppBindingResponse
func (client *Client) UpdateMiniAppBindingWithContext(ctx context.Context, request *UpdateMiniAppBindingRequest, runtime *dara.RuntimeOptions) (_result *UpdateMiniAppBindingResponse, _err error) {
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

	if !dara.IsNil(request.Channel) {
		query["Channel"] = request.Channel
	}

	if !dara.IsNil(request.SettingKey) {
		query["SettingKey"] = request.SettingKey
	}

	if !dara.IsNil(request.SettingValue) {
		query["SettingValue"] = request.SettingValue
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateMiniAppBinding"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateMiniAppBindingResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates an organizational unit.
//
// Description:
//
// Retrieves the configuration information of the code generation plugin.
//
// @param request - UpdateRbacOrgUnitRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateRbacOrgUnitResponse
func (client *Client) UpdateRbacOrgUnitWithContext(ctx context.Context, request *UpdateRbacOrgUnitRequest, runtime *dara.RuntimeOptions) (_result *UpdateRbacOrgUnitResponse, _err error) {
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

	if !dara.IsNil(request.OrgUnitData) {
		query["OrgUnitData"] = request.OrgUnitData
	}

	if !dara.IsNil(request.OrgUnitId) {
		query["OrgUnitId"] = request.OrgUnitId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateRbacOrgUnit"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateRbacOrgUnitResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates an RBAC role.
//
// Description:
//
// Retrieves the configuration information of the code generation plug-in.
//
// @param request - UpdateRbacRoleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateRbacRoleResponse
func (client *Client) UpdateRbacRoleWithContext(ctx context.Context, request *UpdateRbacRoleRequest, runtime *dara.RuntimeOptions) (_result *UpdateRbacRoleResponse, _err error) {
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

	if !dara.IsNil(request.RoleData) {
		query["RoleData"] = request.RoleData
	}

	if !dara.IsNil(request.RoleId) {
		query["RoleId"] = request.RoleId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateRbacRole"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateRbacRoleResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Uploads an application plug-in version.
//
// Description:
//
// Retrieves the configuration information of the code generation plug-in.
//
// @param request - UploadAppPluginVersionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UploadAppPluginVersionResponse
func (client *Client) UploadAppPluginVersionWithContext(ctx context.Context, request *UploadAppPluginVersionRequest, runtime *dara.RuntimeOptions) (_result *UploadAppPluginVersionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Changelog) {
		query["Changelog"] = request.Changelog
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.DownloadUrl) {
		query["DownloadUrl"] = request.DownloadUrl
	}

	if !dara.IsNil(request.Extend) {
		query["Extend"] = request.Extend
	}

	if !dara.IsNil(request.OssKey) {
		query["OssKey"] = request.OssKey
	}

	if !dara.IsNil(request.PluginId) {
		query["PluginId"] = request.PluginId
	}

	if !dara.IsNil(request.PluginVersion) {
		query["PluginVersion"] = request.PluginVersion
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UploadAppPluginVersion"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UploadAppPluginVersionResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Uploads a file to the root directory of a site.
//
// Description:
//
// Retrieves the configuration information of the code generation plug-in.
//
// @param request - UploadAppSiteValidationFileRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UploadAppSiteValidationFileResponse
func (client *Client) UploadAppSiteValidationFileWithContext(ctx context.Context, request *UploadAppSiteValidationFileRequest, runtime *dara.RuntimeOptions) (_result *UploadAppSiteValidationFileResponse, _err error) {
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

	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
	}

	if !dara.IsNil(request.File) {
		query["File"] = request.File
	}

	if !dara.IsNil(request.FileContent) {
		query["FileContent"] = request.FileContent
	}

	if !dara.IsNil(request.FileType) {
		query["FileType"] = request.FileType
	}

	if !dara.IsNil(request.SiteHost) {
		query["SiteHost"] = request.SiteHost
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UploadAppSiteValidationFile"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UploadAppSiteValidationFileResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Uploads an asset file.
//
// Description:
//
// The Supabase instance information corresponding to the resource.
//
// @param request - UploadMaterialFileRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UploadMaterialFileResponse
func (client *Client) UploadMaterialFileWithContext(ctx context.Context, request *UploadMaterialFileRequest, runtime *dara.RuntimeOptions) (_result *UploadMaterialFileResponse, _err error) {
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

	if !dara.IsNil(request.DirectoryId) {
		query["DirectoryId"] = request.DirectoryId
	}

	if !dara.IsNil(request.FileUrl) {
		query["FileUrl"] = request.FileUrl
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.OssKey) {
		query["OssKey"] = request.OssKey
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UploadMaterialFile"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UploadMaterialFileResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Uploads a material file as an administrator (AI-generated).
//
// Description:
//
// The Supabase instance information corresponding to the operation resource.
//
// @param request - UploadMaterialFileForAdminRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UploadMaterialFileForAdminResponse
func (client *Client) UploadMaterialFileForAdminWithContext(ctx context.Context, request *UploadMaterialFileForAdminRequest, runtime *dara.RuntimeOptions) (_result *UploadMaterialFileForAdminResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BelongId) {
		query["BelongId"] = request.BelongId
	}

	if !dara.IsNil(request.BizId) {
		query["BizId"] = request.BizId
	}

	if !dara.IsNil(request.FileUrl) {
		query["FileUrl"] = request.FileUrl
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UploadMaterialFileForAdmin"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UploadMaterialFileForAdminResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sends, resends, or verifies an SMS verification code based on the logon flow. Issues a workbench session for the current site upon successful verification.
//
// Description:
//
// Only authorized partner services can call this operation. BizId and AppId must be bound in the current environment. In flow mode, submit Step and ExpectedGeneration according to Flow.Next, and retain the BrowserBinding used at initiation. In compatibility mode, use ChallengeId and Proof to complete verification. Retain the ClientToken for retries of the same operation. Keep the returned SessionRef secure.
//
// @param tmpReq - VerifyAppInstanceLoginForPartnerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return VerifyAppInstanceLoginForPartnerResponse
func (client *Client) VerifyAppInstanceLoginForPartnerWithContext(ctx context.Context, tmpReq *VerifyAppInstanceLoginForPartnerRequest, runtime *dara.RuntimeOptions) (_result *VerifyAppInstanceLoginForPartnerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &VerifyAppInstanceLoginForPartnerShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Input) {
		request.InputShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Input, dara.String("Input"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Proof) {
		request.ProofShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Proof, dara.String("Proof"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AppId) {
		query["AppId"] = request.AppId
	}

	if !dara.IsNil(request.BizId) {
		query["BizId"] = request.BizId
	}

	if !dara.IsNil(request.BrowserBinding) {
		query["BrowserBinding"] = request.BrowserBinding
	}

	if !dara.IsNil(request.ChallengeId) {
		query["ChallengeId"] = request.ChallengeId
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.ContractVersion) {
		query["ContractVersion"] = request.ContractVersion
	}

	if !dara.IsNil(request.ExpectedGeneration) {
		query["ExpectedGeneration"] = request.ExpectedGeneration
	}

	if !dara.IsNil(request.FlowId) {
		query["FlowId"] = request.FlowId
	}

	if !dara.IsNil(request.InputShrink) {
		query["Input"] = request.InputShrink
	}

	if !dara.IsNil(request.LoginAttemptId) {
		query["LoginAttemptId"] = request.LoginAttemptId
	}

	if !dara.IsNil(request.Method) {
		query["Method"] = request.Method
	}

	if !dara.IsNil(request.ProofShrink) {
		query["Proof"] = request.ProofShrink
	}

	if !dara.IsNil(request.Remember) {
		query["Remember"] = request.Remember
	}

	if !dara.IsNil(request.Step) {
		query["Step"] = request.Step
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("VerifyAppInstanceLoginForPartner"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &VerifyAppInstanceLoginForPartnerResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

func (client *Client) createAppChatWithSSECtx_opYieldFunc(_yield chan *CreateAppChatResponse, _yieldErr chan error, ctx context.Context, request *CreateAppChatRequest, runtime *dara.RuntimeOptions) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err := request.Validate()
		if _err != nil {
			_yieldErr <- _err
			return
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.BotId) {
		body["BotId"] = request.BotId
	}

	if !dara.IsNil(request.ChatId) {
		body["ChatId"] = request.ChatId
	}

	if !dara.IsNil(request.ConversationId) {
		body["ConversationId"] = request.ConversationId
	}

	if !dara.IsNil(request.Messages) {
		body["Messages"] = request.Messages
	}

	if !dara.IsNil(request.MetaData) {
		body["MetaData"] = request.MetaData
	}

	if !dara.IsNil(request.SiteId) {
		body["SiteId"] = request.SiteId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateAppChat"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("string"),
	}
	sseResp := make(chan *openapi.SSEResponse, 1)
	go client.CallSSEApiWithCtx(ctx, params, req, runtime, sseResp, _yieldErr)
	for resp := range sseResp {
		if !dara.IsNil(resp.Event) && !dara.IsNil(resp.Event.Data) {
			data := dara.StringValue(resp.Event.Data)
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

func (client *Client) reconnectAppChatWithSSECtx_opYieldFunc(_yield chan *ReconnectAppChatResponse, _yieldErr chan error, ctx context.Context, request *ReconnectAppChatRequest, runtime *dara.RuntimeOptions) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err := request.Validate()
		if _err != nil {
			_yieldErr <- _err
			return
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ChatId) {
		body["ChatId"] = request.ChatId
	}

	if !dara.IsNil(request.ConversationId) {
		body["ConversationId"] = request.ConversationId
	}

	if !dara.IsNil(request.LastEventId) {
		body["LastEventId"] = request.LastEventId
	}

	if !dara.IsNil(request.LatestMessageCreateTime) {
		body["LatestMessageCreateTime"] = request.LatestMessageCreateTime
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ReconnectAppChat"),
		Version:     dara.String("2025-04-29"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("string"),
	}
	sseResp := make(chan *openapi.SSEResponse, 1)
	go client.CallSSEApiWithCtx(ctx, params, req, runtime, sseResp, _yieldErr)
	for resp := range sseResp {
		if !dara.IsNil(resp.Event) && !dara.IsNil(resp.Event.Data) {
			data := dara.StringValue(resp.Event.Data)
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
