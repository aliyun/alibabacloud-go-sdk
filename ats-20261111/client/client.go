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
	client.ProductId = dara.String("ATS")
	gatewayClient, _err := gatewayclient.NewClient()
	if _err != nil {
		return _err
	}

	client.Spi = gatewayClient
	client.EndpointRule = dara.String("")
	_err = client.CheckConfig(config)
	if _err != nil {
		return _err
	}
	client.Endpoint, _err = client.GetEndpoint(dara.String("ats"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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
// 按 WorkspaceId、SessionId、RunId 取消指定轮。
//
// Description:
//
// 按 WorkspaceId、SessionId、RunId 取消指定轮。返回本次观察到的 Data.Status。重复取消可沿用原标识。cancel_requested 表示已经受理，可用 GetSession(W,S,RunId) 读取 RequestedRun.Status 或接回流观察终态。例：取消当前 ActiveRunId 后查询其最终状态。后台测试另用测试任务操作。 凭证和 RAM 校验失败时检查签名和该 Action 的授权（Unauthenticated、Forbidden）。ResourceNotFound 时核对当前账号、空间和资源标识。 InvalidParameter 时核对必填项、类型和值域。
//
// @param request - CancelSessionRunRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CancelSessionRunResponse
func (client *Client) CancelSessionRunWithOptions(request *CancelSessionRunRequest, runtime *dara.RuntimeOptions) (_result *CancelSessionRunResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RunId) {
		query["RunId"] = request.RunId
	}

	if !dara.IsNil(request.SessionId) {
		query["SessionId"] = request.SessionId
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CancelSessionRun"),
		Version:     dara.String("2026-11-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CancelSessionRunResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 按 WorkspaceId、SessionId、RunId 取消指定轮。
//
// Description:
//
// 按 WorkspaceId、SessionId、RunId 取消指定轮。返回本次观察到的 Data.Status。重复取消可沿用原标识。cancel_requested 表示已经受理，可用 GetSession(W,S,RunId) 读取 RequestedRun.Status 或接回流观察终态。例：取消当前 ActiveRunId 后查询其最终状态。后台测试另用测试任务操作。 凭证和 RAM 校验失败时检查签名和该 Action 的授权（Unauthenticated、Forbidden）。ResourceNotFound 时核对当前账号、空间和资源标识。 InvalidParameter 时核对必填项、类型和值域。
//
// @param request - CancelSessionRunRequest
//
// @return CancelSessionRunResponse
func (client *Client) CancelSessionRun(request *CancelSessionRunRequest) (_result *CancelSessionRunResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CancelSessionRunResponse{}
	_body, _err := client.CancelSessionRunWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 确认已上传的文件并查询处理状态。
//
// Description:
//
// 确认已上传的文件并查询处理状态。使用 CreateUpload 返回的 UploadId 标识本次上传。上传记录不存在时返回 ResourceNotFound（HTTP 404）。上传凭证过期时返回 ResourceNotFound（HTTP 410），请重新申请上传凭证。
//
// @param request - CompleteUploadRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CompleteUploadResponse
func (client *Client) CompleteUploadWithOptions(request *CompleteUploadRequest, runtime *dara.RuntimeOptions) (_result *CompleteUploadResponse, _err error) {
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

	if !dara.IsNil(request.UploadId) {
		query["UploadId"] = request.UploadId
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CompleteUpload"),
		Version:     dara.String("2026-11-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CompleteUploadResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 确认已上传的文件并查询处理状态。
//
// Description:
//
// 确认已上传的文件并查询处理状态。使用 CreateUpload 返回的 UploadId 标识本次上传。上传记录不存在时返回 ResourceNotFound（HTTP 404）。上传凭证过期时返回 ResourceNotFound（HTTP 410），请重新申请上传凭证。
//
// @param request - CompleteUploadRequest
//
// @return CompleteUploadResponse
func (client *Client) CompleteUpload(request *CompleteUploadRequest) (_result *CompleteUploadResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CompleteUploadResponse{}
	_body, _err := client.CompleteUploadWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 创建知识文件。
//
// Description:
//
// 创建知识文件。
//
// @param request - CreateKnowledgeFileRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateKnowledgeFileResponse
func (client *Client) CreateKnowledgeFileWithOptions(request *CreateKnowledgeFileRequest, runtime *dara.RuntimeOptions) (_result *CreateKnowledgeFileResponse, _err error) {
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

	if !dara.IsNil(request.KnowledgeBaseId) {
		query["KnowledgeBaseId"] = request.KnowledgeBaseId
	}

	if !dara.IsNil(request.RelativePath) {
		query["RelativePath"] = request.RelativePath
	}

	if !dara.IsNil(request.UploadId) {
		query["UploadId"] = request.UploadId
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateKnowledgeFile"),
		Version:     dara.String("2026-11-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateKnowledgeFileResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 创建知识文件。
//
// Description:
//
// 创建知识文件。
//
// @param request - CreateKnowledgeFileRequest
//
// @return CreateKnowledgeFileResponse
func (client *Client) CreateKnowledgeFile(request *CreateKnowledgeFileRequest) (_result *CreateKnowledgeFileResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateKnowledgeFileResponse{}
	_body, _err := client.CreateKnowledgeFileWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 创建空会话并返回 Data.SessionId。
//
// Description:
//
// 创建空会话并返回 Data.SessionId。每次新建生成一个 ClientToken，响应丢失时沿用该 token 和原始标题重试。IdempotencyConflict 表示同一 token 的输入已改变，请核对原请求。示例：以 WorkspaceId 和 ClientToken="create-login-001" 创建，再调用 StartSessionRun。 凭证和 RAM 校验失败时检查签名和该 Action 的授权（Unauthenticated、Forbidden）。ResourceNotFound 时核对当前账号、空间和资源标识。 InvalidParameter 时核对必填项、类型和值域。
//
// @param request - CreateSessionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateSessionResponse
func (client *Client) CreateSessionWithOptions(request *CreateSessionRequest, runtime *dara.RuntimeOptions) (_result *CreateSessionResponse, _err error) {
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

	if !dara.IsNil(request.ModelTier) {
		query["ModelTier"] = request.ModelTier
	}

	if !dara.IsNil(request.ThinkingOption) {
		query["ThinkingOption"] = request.ThinkingOption
	}

	if !dara.IsNil(request.Title) {
		query["Title"] = request.Title
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateSession"),
		Version:     dara.String("2026-11-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateSessionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 创建空会话并返回 Data.SessionId。
//
// Description:
//
// 创建空会话并返回 Data.SessionId。每次新建生成一个 ClientToken，响应丢失时沿用该 token 和原始标题重试。IdempotencyConflict 表示同一 token 的输入已改变，请核对原请求。示例：以 WorkspaceId 和 ClientToken="create-login-001" 创建，再调用 StartSessionRun。 凭证和 RAM 校验失败时检查签名和该 Action 的授权（Unauthenticated、Forbidden）。ResourceNotFound 时核对当前账号、空间和资源标识。 InvalidParameter 时核对必填项、类型和值域。
//
// @param request - CreateSessionRequest
//
// @return CreateSessionResponse
func (client *Client) CreateSession(request *CreateSessionRequest) (_result *CreateSessionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateSessionResponse{}
	_body, _err := client.CreateSessionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 申请文件上传授权。
//
// Description:
//
// 申请文件上传授权。
//
// @param tmpReq - CreateUploadRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateUploadResponse
func (client *Client) CreateUploadWithOptions(tmpReq *CreateUploadRequest, runtime *dara.RuntimeOptions) (_result *CreateUploadResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateUploadShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.TargetRef) {
		request.TargetRefShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TargetRef, dara.String("TargetRef"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.FileName) {
		query["FileName"] = request.FileName
	}

	if !dara.IsNil(request.Purpose) {
		query["Purpose"] = request.Purpose
	}

	if !dara.IsNil(request.Sha256) {
		query["Sha256"] = request.Sha256
	}

	if !dara.IsNil(request.SizeBytes) {
		query["SizeBytes"] = request.SizeBytes
	}

	if !dara.IsNil(request.TargetRefShrink) {
		query["TargetRef"] = request.TargetRefShrink
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateUpload"),
		Version:     dara.String("2026-11-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateUploadResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 申请文件上传授权。
//
// Description:
//
// 申请文件上传授权。
//
// @param request - CreateUploadRequest
//
// @return CreateUploadResponse
func (client *Client) CreateUpload(request *CreateUploadRequest) (_result *CreateUploadResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateUploadResponse{}
	_body, _err := client.CreateUploadWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 创建工作空间
//
// Description:
//
// 创建归属已认证云主账号的 ATS 工作空间及默认知识库。同主体、地域和 ClientToken 重试返回相同结果；不同参数复用 token 返回冲突。
//
// @param tmpReq - CreateWorkspaceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateWorkspaceResponse
func (client *Client) CreateWorkspaceWithOptions(tmpReq *CreateWorkspaceRequest, runtime *dara.RuntimeOptions) (_result *CreateWorkspaceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateWorkspaceShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CustomerVSwitchIds) {
		request.CustomerVSwitchIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CustomerVSwitchIds, dara.String("CustomerVSwitchIds"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.ProbeTargets) {
		request.ProbeTargetsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ProbeTargets, dara.String("ProbeTargets"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.SecurityGroupHintIds) {
		request.SecurityGroupHintIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.SecurityGroupHintIds, dara.String("SecurityGroupHintIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.CustomerVSwitchIdsShrink) {
		query["CustomerVSwitchIds"] = request.CustomerVSwitchIdsShrink
	}

	if !dara.IsNil(request.CustomerVpcId) {
		query["CustomerVpcId"] = request.CustomerVpcId
	}

	if !dara.IsNil(request.CustomerVpcRegion) {
		query["CustomerVpcRegion"] = request.CustomerVpcRegion
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.ProbeTargetsShrink) {
		query["ProbeTargets"] = request.ProbeTargetsShrink
	}

	if !dara.IsNil(request.SecurityGroupHintIdsShrink) {
		query["SecurityGroupHintIds"] = request.SecurityGroupHintIdsShrink
	}

	if !dara.IsNil(request.TestSubnetMode) {
		query["TestSubnetMode"] = request.TestSubnetMode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateWorkspace"),
		Version:     dara.String("2026-11-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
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
// 创建工作空间
//
// Description:
//
// 创建归属已认证云主账号的 ATS 工作空间及默认知识库。同主体、地域和 ClientToken 重试返回相同结果；不同参数复用 token 返回冲突。
//
// @param request - CreateWorkspaceRequest
//
// @return CreateWorkspaceResponse
func (client *Client) CreateWorkspace(request *CreateWorkspaceRequest) (_result *CreateWorkspaceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateWorkspaceResponse{}
	_body, _err := client.CreateWorkspaceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 删除已归档且空闲的会话，返回 Data.SessionId。
//
// Description:
//
// 删除已归档且空闲的会话，返回 Data.SessionId。同一授权范围内可原样重试。示例：归档后把 UpdateSession 返回的 LifecycleETag 原样作为 ExpectedLifecycleETag。SessionNotArchived（409）时先归档。SessionBusy（409）时等待运行、任务或清理完成。SessionActivityUnknown（409）时检查关联任务。RevisionConflict（412）时刷新状态和 ETag。 凭证和 RAM 校验失败时检查签名和该 Action 的授权（Unauthenticated、Forbidden）。ResourceNotFound 时核对当前账号、空间和资源标识。 InvalidParameter 时核对必填项、类型和值域。
//
// @param request - DeleteSessionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteSessionResponse
func (client *Client) DeleteSessionWithOptions(request *DeleteSessionRequest, runtime *dara.RuntimeOptions) (_result *DeleteSessionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ExpectedLifecycleETag) {
		query["ExpectedLifecycleETag"] = request.ExpectedLifecycleETag
	}

	if !dara.IsNil(request.SessionId) {
		query["SessionId"] = request.SessionId
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteSession"),
		Version:     dara.String("2026-11-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteSessionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 删除已归档且空闲的会话，返回 Data.SessionId。
//
// Description:
//
// 删除已归档且空闲的会话，返回 Data.SessionId。同一授权范围内可原样重试。示例：归档后把 UpdateSession 返回的 LifecycleETag 原样作为 ExpectedLifecycleETag。SessionNotArchived（409）时先归档。SessionBusy（409）时等待运行、任务或清理完成。SessionActivityUnknown（409）时检查关联任务。RevisionConflict（412）时刷新状态和 ETag。 凭证和 RAM 校验失败时检查签名和该 Action 的授权（Unauthenticated、Forbidden）。ResourceNotFound 时核对当前账号、空间和资源标识。 InvalidParameter 时核对必填项、类型和值域。
//
// @param request - DeleteSessionRequest
//
// @return DeleteSessionResponse
func (client *Client) DeleteSession(request *DeleteSessionRequest) (_result *DeleteSessionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteSessionResponse{}
	_body, _err := client.DeleteSessionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询知识文件。
//
// Description:
//
// 查询知识文件。
//
// @param request - GetKnowledgeFileRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetKnowledgeFileResponse
func (client *Client) GetKnowledgeFileWithOptions(request *GetKnowledgeFileRequest, runtime *dara.RuntimeOptions) (_result *GetKnowledgeFileResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FileId) {
		query["FileId"] = request.FileId
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetKnowledgeFile"),
		Version:     dara.String("2026-11-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetKnowledgeFileResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询知识文件。
//
// Description:
//
// 查询知识文件。
//
// @param request - GetKnowledgeFileRequest
//
// @return GetKnowledgeFileResponse
func (client *Client) GetKnowledgeFile(request *GetKnowledgeFileRequest) (_result *GetKnowledgeFileResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetKnowledgeFileResponse{}
	_body, _err := client.GetKnowledgeFileWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询报告。
//
// Description:
//
// 查询报告。
//
// @param tmpReq - GetReportRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetReportResponse
func (client *Client) GetReportWithOptions(tmpReq *GetReportRequest, runtime *dara.RuntimeOptions) (_result *GetReportResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetReportShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.TaskRef) {
		request.TaskRefShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TaskRef, dara.String("TaskRef"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.ReportId) {
		query["ReportId"] = request.ReportId
	}

	if !dara.IsNil(request.Revision) {
		query["Revision"] = request.Revision
	}

	if !dara.IsNil(request.TaskRefShrink) {
		query["TaskRef"] = request.TaskRefShrink
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetReport"),
		Version:     dara.String("2026-11-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetReportResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询报告。
//
// Description:
//
// 查询报告。
//
// @param request - GetReportRequest
//
// @return GetReportResponse
func (client *Client) GetReport(request *GetReportRequest) (_result *GetReportResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetReportResponse{}
	_body, _err := client.GetReportWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 读取会话和最近消息。
//
// Description:
//
// 读取会话和最近消息。传 RunId 取得指定轮的状态及与快照一致的 RequestedRun.LastSequence。顶层 LastSequence 是会话水位。空会话返回 Messages=[]，无值的活动轮、最近轮、指定轮、待确认项及分页游标省略。示例：用 WorkspaceId、SessionId、RunId 和 MessageLimit=10 核对首包丢失的轮次。仅在确认本会话且原轮尚未找到时原样重提。PayloadTooLarge 时减小 MessageLimit，最小页仍超限时报告错误及 RequestId。 凭证和 RAM 校验失败时检查签名和该 Action 的授权（Unauthenticated、Forbidden）。ResourceNotFound 时核对当前账号、空间和资源标识。 InvalidParameter 时核对必填项、类型和值域。
//
// @param request - GetSessionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSessionResponse
func (client *Client) GetSessionWithOptions(request *GetSessionRequest, runtime *dara.RuntimeOptions) (_result *GetSessionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.MessageLimit) {
		query["MessageLimit"] = request.MessageLimit
	}

	if !dara.IsNil(request.RunId) {
		query["RunId"] = request.RunId
	}

	if !dara.IsNil(request.SessionId) {
		query["SessionId"] = request.SessionId
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSession"),
		Version:     dara.String("2026-11-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSessionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 读取会话和最近消息。
//
// Description:
//
// 读取会话和最近消息。传 RunId 取得指定轮的状态及与快照一致的 RequestedRun.LastSequence。顶层 LastSequence 是会话水位。空会话返回 Messages=[]，无值的活动轮、最近轮、指定轮、待确认项及分页游标省略。示例：用 WorkspaceId、SessionId、RunId 和 MessageLimit=10 核对首包丢失的轮次。仅在确认本会话且原轮尚未找到时原样重提。PayloadTooLarge 时减小 MessageLimit，最小页仍超限时报告错误及 RequestId。 凭证和 RAM 校验失败时检查签名和该 Action 的授权（Unauthenticated、Forbidden）。ResourceNotFound 时核对当前账号、空间和资源标识。 InvalidParameter 时核对必填项、类型和值域。
//
// @param request - GetSessionRequest
//
// @return GetSessionResponse
func (client *Client) GetSession(request *GetSessionRequest) (_result *GetSessionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetSessionResponse{}
	_body, _err := client.GetSessionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 只读回放指定轮并接回活跃事件流。
//
// Description:
//
// 只读回放指定轮并接回活跃事件流。已结束的轮回放至业务终态。示例：传 WorkspaceId、原 SessionId、原 RunId 和 AfterSequence="42"，只读大于 42 的帧。无已消费数据帧时省略 AfterSequence。 建流前的错误按 POP 业务错误返回。收到心跳仅保持连接。RUN_FINISHED 或 RUN_ERROR 才表示业务终态。此前 EOF 用最后处理的 Sequence 调 GetSessionRunEventStream。EventCursorExpired 或 CUSTOM/ats.snapshot_required 时用 GetSession 指定同一 RunId 替换快照。该轮仍活跃则传 RequestedRun.LastSequence 续读。快照仍返回 PayloadTooLarge 时减小 MessageLimit。最小页仍超限时向调用方报告并保留 RequestId。 凭证和 RAM 校验失败时检查签名和该 Action 的授权（Unauthenticated、Forbidden）。ResourceNotFound 时核对当前账号、空间和资源标识。 InvalidParameter 时核对必填项、类型和值域。
//
// @param request - GetSessionRunEventStreamRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSessionRunEventStreamResponse
func (client *Client) GetSessionRunEventStreamWithSSE(request *GetSessionRunEventStreamRequest, runtime *dara.RuntimeOptions, _yield chan *GetSessionRunEventStreamResponse, _yieldErr chan error) {
	defer close(_yield)
	client.getSessionRunEventStreamWithSSE_opYieldFunc(_yield, _yieldErr, request, runtime)
	return
}

// Summary:
//
// 只读回放指定轮并接回活跃事件流。
//
// Description:
//
// 只读回放指定轮并接回活跃事件流。已结束的轮回放至业务终态。示例：传 WorkspaceId、原 SessionId、原 RunId 和 AfterSequence="42"，只读大于 42 的帧。无已消费数据帧时省略 AfterSequence。 建流前的错误按 POP 业务错误返回。收到心跳仅保持连接。RUN_FINISHED 或 RUN_ERROR 才表示业务终态。此前 EOF 用最后处理的 Sequence 调 GetSessionRunEventStream。EventCursorExpired 或 CUSTOM/ats.snapshot_required 时用 GetSession 指定同一 RunId 替换快照。该轮仍活跃则传 RequestedRun.LastSequence 续读。快照仍返回 PayloadTooLarge 时减小 MessageLimit。最小页仍超限时向调用方报告并保留 RequestId。 凭证和 RAM 校验失败时检查签名和该 Action 的授权（Unauthenticated、Forbidden）。ResourceNotFound 时核对当前账号、空间和资源标识。 InvalidParameter 时核对必填项、类型和值域。
//
// @param request - GetSessionRunEventStreamRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSessionRunEventStreamResponse
func (client *Client) GetSessionRunEventStreamWithOptions(request *GetSessionRunEventStreamRequest, runtime *dara.RuntimeOptions) (_result *GetSessionRunEventStreamResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AfterSequence) {
		query["AfterSequence"] = request.AfterSequence
	}

	if !dara.IsNil(request.RunId) {
		query["RunId"] = request.RunId
	}

	if !dara.IsNil(request.SessionId) {
		query["SessionId"] = request.SessionId
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSessionRunEventStream"),
		Version:     dara.String("2026-11-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSessionRunEventStreamResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 只读回放指定轮并接回活跃事件流。
//
// Description:
//
// 只读回放指定轮并接回活跃事件流。已结束的轮回放至业务终态。示例：传 WorkspaceId、原 SessionId、原 RunId 和 AfterSequence="42"，只读大于 42 的帧。无已消费数据帧时省略 AfterSequence。 建流前的错误按 POP 业务错误返回。收到心跳仅保持连接。RUN_FINISHED 或 RUN_ERROR 才表示业务终态。此前 EOF 用最后处理的 Sequence 调 GetSessionRunEventStream。EventCursorExpired 或 CUSTOM/ats.snapshot_required 时用 GetSession 指定同一 RunId 替换快照。该轮仍活跃则传 RequestedRun.LastSequence 续读。快照仍返回 PayloadTooLarge 时减小 MessageLimit。最小页仍超限时向调用方报告并保留 RequestId。 凭证和 RAM 校验失败时检查签名和该 Action 的授权（Unauthenticated、Forbidden）。ResourceNotFound 时核对当前账号、空间和资源标识。 InvalidParameter 时核对必填项、类型和值域。
//
// @param request - GetSessionRunEventStreamRequest
//
// @return GetSessionRunEventStreamResponse
func (client *Client) GetSessionRunEventStream(request *GetSessionRunEventStreamRequest) (_result *GetSessionRunEventStreamResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetSessionRunEventStreamResponse{}
	_body, _err := client.GetSessionRunEventStreamWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询工作空间中当前测试对象或指定版本的智能体快照。
//
// Description:
//
// 查询工作空间中当前测试对象或指定版本的智能体快照。先通过 ListTestObjects 取得 TestObjectRef，再原样传入。当前对象返回测试范围和接入配置摘要，智能体快照返回关联的知识引用。
//
// @param tmpReq - GetTestObjectRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetTestObjectResponse
func (client *Client) GetTestObjectWithOptions(tmpReq *GetTestObjectRequest, runtime *dara.RuntimeOptions) (_result *GetTestObjectResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetTestObjectShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.TestObjectRef) {
		request.TestObjectRefShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TestObjectRef, dara.String("TestObjectRef"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.IncludeOverviewMetrics) {
		query["IncludeOverviewMetrics"] = request.IncludeOverviewMetrics
	}

	if !dara.IsNil(request.TestObjectRefShrink) {
		query["TestObjectRef"] = request.TestObjectRefShrink
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetTestObject"),
		Version:     dara.String("2026-11-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetTestObjectResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询工作空间中当前测试对象或指定版本的智能体快照。
//
// Description:
//
// 查询工作空间中当前测试对象或指定版本的智能体快照。先通过 ListTestObjects 取得 TestObjectRef，再原样传入。当前对象返回测试范围和接入配置摘要，智能体快照返回关联的知识引用。
//
// @param request - GetTestObjectRequest
//
// @return GetTestObjectResponse
func (client *Client) GetTestObject(request *GetTestObjectRequest) (_result *GetTestObjectResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetTestObjectResponse{}
	_body, _err := client.GetTestObjectWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 读取测试对象的固定版本用例
//
// Description:
//
// 读取对象管理用例的指定版本，ContentDigest 可用于核对。返回 Git 提交、正文与脚本相对引用。
//
// @param tmpReq - GetTestObjectCaseRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetTestObjectCaseResponse
func (client *Client) GetTestObjectCaseWithOptions(tmpReq *GetTestObjectCaseRequest, runtime *dara.RuntimeOptions) (_result *GetTestObjectCaseResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetTestObjectCaseShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.TestObjectRef) {
		request.TestObjectRefShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TestObjectRef, dara.String("TestObjectRef"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CaseId) {
		query["CaseId"] = request.CaseId
	}

	if !dara.IsNil(request.CaseVersion) {
		query["CaseVersion"] = request.CaseVersion
	}

	if !dara.IsNil(request.ContentDigest) {
		query["ContentDigest"] = request.ContentDigest
	}

	if !dara.IsNil(request.TestObjectRefShrink) {
		query["TestObjectRef"] = request.TestObjectRefShrink
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetTestObjectCase"),
		Version:     dara.String("2026-11-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetTestObjectCaseResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 读取测试对象的固定版本用例
//
// Description:
//
// 读取对象管理用例的指定版本，ContentDigest 可用于核对。返回 Git 提交、正文与脚本相对引用。
//
// @param request - GetTestObjectCaseRequest
//
// @return GetTestObjectCaseResponse
func (client *Client) GetTestObjectCase(request *GetTestObjectCaseRequest) (_result *GetTestObjectCaseResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetTestObjectCaseResponse{}
	_body, _err := client.GetTestObjectCaseWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询测试任务。
//
// Description:
//
// 查询测试任务。
//
// @param request - GetTestingTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetTestingTaskResponse
func (client *Client) GetTestingTaskWithOptions(request *GetTestingTaskRequest, runtime *dara.RuntimeOptions) (_result *GetTestingTaskResponse, _err error) {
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

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetTestingTask"),
		Version:     dara.String("2026-11-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetTestingTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询测试任务。
//
// Description:
//
// 查询测试任务。
//
// @param request - GetTestingTaskRequest
//
// @return GetTestingTaskResponse
func (client *Client) GetTestingTask(request *GetTestingTaskRequest) (_result *GetTestingTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetTestingTaskResponse{}
	_body, _err := client.GetTestingTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询工作空间。
//
// Description:
//
// 查询工作空间。
//
// @param request - GetWorkspaceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetWorkspaceResponse
func (client *Client) GetWorkspaceWithOptions(request *GetWorkspaceRequest, runtime *dara.RuntimeOptions) (_result *GetWorkspaceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RefreshRuntime) {
		query["RefreshRuntime"] = request.RefreshRuntime
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetWorkspace"),
		Version:     dara.String("2026-11-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetWorkspaceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询工作空间。
//
// Description:
//
// 查询工作空间。
//
// @param request - GetWorkspaceRequest
//
// @return GetWorkspaceResponse
func (client *Client) GetWorkspace(request *GetWorkspaceRequest) (_result *GetWorkspaceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetWorkspaceResponse{}
	_body, _err := client.GetWorkspaceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 分页查询功能点关联的设计用例
//
// Description:
//
// 按已存储的明确设计关联查询功能点对应的有效当前用例版本。仅在关联版本和目标匹配时返回。
//
// @param tmpReq - ListFeatureDesignCasesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListFeatureDesignCasesResponse
func (client *Client) ListFeatureDesignCasesWithOptions(tmpReq *ListFeatureDesignCasesRequest, runtime *dara.RuntimeOptions) (_result *ListFeatureDesignCasesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListFeatureDesignCasesShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.TestObjectRef) {
		request.TestObjectRefShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TestObjectRef, dara.String("TestObjectRef"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.FeatureId) {
		query["FeatureId"] = request.FeatureId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.TestObjectRefShrink) {
		query["TestObjectRef"] = request.TestObjectRefShrink
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListFeatureDesignCases"),
		Version:     dara.String("2026-11-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListFeatureDesignCasesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 分页查询功能点关联的设计用例
//
// Description:
//
// 按已存储的明确设计关联查询功能点对应的有效当前用例版本。仅在关联版本和目标匹配时返回。
//
// @param request - ListFeatureDesignCasesRequest
//
// @return ListFeatureDesignCasesResponse
func (client *Client) ListFeatureDesignCases(request *ListFeatureDesignCasesRequest) (_result *ListFeatureDesignCasesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListFeatureDesignCasesResponse{}
	_body, _err := client.ListFeatureDesignCasesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 分页查询功能点关联的测试引用
//
// Description:
//
// 按类型读取已确认的任务范围或执行报告中冻结的功能引用。仅限当前可见会话中的同对象、同目标类型记录。
//
// @param tmpReq - ListFeatureTestingReferencesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListFeatureTestingReferencesResponse
func (client *Client) ListFeatureTestingReferencesWithOptions(tmpReq *ListFeatureTestingReferencesRequest, runtime *dara.RuntimeOptions) (_result *ListFeatureTestingReferencesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListFeatureTestingReferencesShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.TestObjectRef) {
		request.TestObjectRefShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TestObjectRef, dara.String("TestObjectRef"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.FeatureId) {
		query["FeatureId"] = request.FeatureId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.ReferenceType) {
		query["ReferenceType"] = request.ReferenceType
	}

	if !dara.IsNil(request.TestObjectRefShrink) {
		query["TestObjectRef"] = request.TestObjectRefShrink
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListFeatureTestingReferences"),
		Version:     dara.String("2026-11-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListFeatureTestingReferencesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 分页查询功能点关联的测试引用
//
// Description:
//
// 按类型读取已确认的任务范围或执行报告中冻结的功能引用。仅限当前可见会话中的同对象、同目标类型记录。
//
// @param request - ListFeatureTestingReferencesRequest
//
// @return ListFeatureTestingReferencesResponse
func (client *Client) ListFeatureTestingReferences(request *ListFeatureTestingReferencesRequest) (_result *ListFeatureTestingReferencesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListFeatureTestingReferencesResponse{}
	_body, _err := client.ListFeatureTestingReferencesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询知识库列表。
//
// Description:
//
// 查询知识库列表。
//
// @param request - ListKnowledgeBasesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListKnowledgeBasesResponse
func (client *Client) ListKnowledgeBasesWithOptions(request *ListKnowledgeBasesRequest, runtime *dara.RuntimeOptions) (_result *ListKnowledgeBasesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Keyword) {
		query["Keyword"] = request.Keyword
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListKnowledgeBases"),
		Version:     dara.String("2026-11-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListKnowledgeBasesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询知识库列表。
//
// Description:
//
// 查询知识库列表。
//
// @param request - ListKnowledgeBasesRequest
//
// @return ListKnowledgeBasesResponse
func (client *Client) ListKnowledgeBases(request *ListKnowledgeBasesRequest) (_result *ListKnowledgeBasesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListKnowledgeBasesResponse{}
	_body, _err := client.ListKnowledgeBasesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询知识文件列表。
//
// Description:
//
// 查询知识文件列表。
//
// @param request - ListKnowledgeFilesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListKnowledgeFilesResponse
func (client *Client) ListKnowledgeFilesWithOptions(request *ListKnowledgeFilesRequest, runtime *dara.RuntimeOptions) (_result *ListKnowledgeFilesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DirectoryPath) {
		query["DirectoryPath"] = request.DirectoryPath
	}

	if !dara.IsNil(request.Keyword) {
		query["Keyword"] = request.Keyword
	}

	if !dara.IsNil(request.KnowledgeBaseId) {
		query["KnowledgeBaseId"] = request.KnowledgeBaseId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListKnowledgeFiles"),
		Version:     dara.String("2026-11-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListKnowledgeFilesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询知识文件列表。
//
// Description:
//
// 查询知识文件列表。
//
// @param request - ListKnowledgeFilesRequest
//
// @return ListKnowledgeFilesResponse
func (client *Client) ListKnowledgeFiles(request *ListKnowledgeFilesRequest) (_result *ListKnowledgeFilesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListKnowledgeFilesResponse{}
	_body, _err := client.ListKnowledgeFilesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 省略 NextToken 从最近一页开始。
//
// Description:
//
// 省略 NextToken 从最近一页开始。页内按时间顺序展示，下一页包含更早的消息。示例：传 WorkspaceId、SessionId、MaxResults=10，或从 GetSession.Data.NextToken 续页。InvalidParameter 时检查目标会话、游标及分页大小，失效后重新取首页。 凭证和 RAM 校验失败时检查签名和该 Action 的授权（Unauthenticated、Forbidden）。ResourceNotFound 时核对当前账号、空间和资源标识。 InvalidParameter 时核对必填项、类型和值域。
//
// @param request - ListSessionMessagesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListSessionMessagesResponse
func (client *Client) ListSessionMessagesWithOptions(request *ListSessionMessagesRequest, runtime *dara.RuntimeOptions) (_result *ListSessionMessagesResponse, _err error) {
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

	if !dara.IsNil(request.SessionId) {
		query["SessionId"] = request.SessionId
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListSessionMessages"),
		Version:     dara.String("2026-11-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListSessionMessagesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 省略 NextToken 从最近一页开始。
//
// Description:
//
// 省略 NextToken 从最近一页开始。页内按时间顺序展示，下一页包含更早的消息。示例：传 WorkspaceId、SessionId、MaxResults=10，或从 GetSession.Data.NextToken 续页。InvalidParameter 时检查目标会话、游标及分页大小，失效后重新取首页。 凭证和 RAM 校验失败时检查签名和该 Action 的授权（Unauthenticated、Forbidden）。ResourceNotFound 时核对当前账号、空间和资源标识。 InvalidParameter 时核对必填项、类型和值域。
//
// @param request - ListSessionMessagesRequest
//
// @return ListSessionMessagesResponse
func (client *Client) ListSessionMessages(request *ListSessionMessagesRequest) (_result *ListSessionMessagesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListSessionMessagesResponse{}
	_body, _err := client.ListSessionMessagesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 按归档状态或标题关键字分页列出会话。
//
// Description:
//
// 按归档状态或标题关键字分页列出会话。示例：用 WorkspaceId、Archived=true、MaxResults=10 获取归档首页。HasMore 为 true 时携带其 NextToken 和原筛选条件。游标无效或过期返回 InvalidParameter，请从相同筛选的首页重新开始。 凭证和 RAM 校验失败时检查签名和该 Action 的授权（Unauthenticated、Forbidden）。ResourceNotFound 时核对当前账号、空间和资源标识。 InvalidParameter 时核对必填项、类型和值域。
//
// @param request - ListSessionsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListSessionsResponse
func (client *Client) ListSessionsWithOptions(request *ListSessionsRequest, runtime *dara.RuntimeOptions) (_result *ListSessionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Archived) {
		query["Archived"] = request.Archived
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

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListSessions"),
		Version:     dara.String("2026-11-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListSessionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 按归档状态或标题关键字分页列出会话。
//
// Description:
//
// 按归档状态或标题关键字分页列出会话。示例：用 WorkspaceId、Archived=true、MaxResults=10 获取归档首页。HasMore 为 true 时携带其 NextToken 和原筛选条件。游标无效或过期返回 InvalidParameter，请从相同筛选的首页重新开始。 凭证和 RAM 校验失败时检查签名和该 Action 的授权（Unauthenticated、Forbidden）。ResourceNotFound 时核对当前账号、空间和资源标识。 InvalidParameter 时核对必填项、类型和值域。
//
// @param request - ListSessionsRequest
//
// @return ListSessionsResponse
func (client *Client) ListSessions(request *ListSessionsRequest) (_result *ListSessionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListSessionsResponse{}
	_body, _err := client.ListSessionsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 分页查询测试对象的用例集
//
// Description:
//
// 分页读取对象管理用例集及当前可见成员数。CaseSetId 可用于筛选 ListTestObjectCases。
//
// @param tmpReq - ListTestObjectCaseSetsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListTestObjectCaseSetsResponse
func (client *Client) ListTestObjectCaseSetsWithOptions(tmpReq *ListTestObjectCaseSetsRequest, runtime *dara.RuntimeOptions) (_result *ListTestObjectCaseSetsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListTestObjectCaseSetsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.TestObjectRef) {
		request.TestObjectRefShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TestObjectRef, dara.String("TestObjectRef"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.TestObjectRefShrink) {
		query["TestObjectRef"] = request.TestObjectRefShrink
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListTestObjectCaseSets"),
		Version:     dara.String("2026-11-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListTestObjectCaseSetsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 分页查询测试对象的用例集
//
// Description:
//
// 分页读取对象管理用例集及当前可见成员数。CaseSetId 可用于筛选 ListTestObjectCases。
//
// @param request - ListTestObjectCaseSetsRequest
//
// @return ListTestObjectCaseSetsResponse
func (client *Client) ListTestObjectCaseSets(request *ListTestObjectCaseSetsRequest) (_result *ListTestObjectCaseSetsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListTestObjectCaseSetsResponse{}
	_body, _err := client.ListTestObjectCaseSetsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 分页查询测试对象的用例
//
// Description:
//
// 分页读取对象或指定用例集中的当前固定版本引用；CaseId、CaseVersion、ContentDigest 可传给 GetTestObjectCase。
//
// @param tmpReq - ListTestObjectCasesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListTestObjectCasesResponse
func (client *Client) ListTestObjectCasesWithOptions(tmpReq *ListTestObjectCasesRequest, runtime *dara.RuntimeOptions) (_result *ListTestObjectCasesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListTestObjectCasesShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.TestObjectRef) {
		request.TestObjectRefShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TestObjectRef, dara.String("TestObjectRef"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CaseSetId) {
		query["CaseSetId"] = request.CaseSetId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.TestObjectRefShrink) {
		query["TestObjectRef"] = request.TestObjectRefShrink
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListTestObjectCases"),
		Version:     dara.String("2026-11-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListTestObjectCasesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 分页查询测试对象的用例
//
// Description:
//
// 分页读取对象或指定用例集中的当前固定版本引用；CaseId、CaseVersion、ContentDigest 可传给 GetTestObjectCase。
//
// @param request - ListTestObjectCasesRequest
//
// @return ListTestObjectCasesResponse
func (client *Client) ListTestObjectCases(request *ListTestObjectCasesRequest) (_result *ListTestObjectCasesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListTestObjectCasesResponse{}
	_body, _err := client.ListTestObjectCasesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 分页查询测试对象的功能目录
//
// Description:
//
// 按对象类型分页读取模块层级、功能修订与适用目标。FeatureMapStatus 返回地图可用性和新鲜度，missing 时仍可查询独立功能目录。
//
// @param tmpReq - ListTestObjectFeaturesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListTestObjectFeaturesResponse
func (client *Client) ListTestObjectFeaturesWithOptions(tmpReq *ListTestObjectFeaturesRequest, runtime *dara.RuntimeOptions) (_result *ListTestObjectFeaturesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListTestObjectFeaturesShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.TestObjectRef) {
		request.TestObjectRefShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TestObjectRef, dara.String("TestObjectRef"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.ModuleId) {
		query["ModuleId"] = request.ModuleId
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.TargetId) {
		query["TargetId"] = request.TargetId
	}

	if !dara.IsNil(request.TestObjectRefShrink) {
		query["TestObjectRef"] = request.TestObjectRefShrink
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListTestObjectFeatures"),
		Version:     dara.String("2026-11-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListTestObjectFeaturesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 分页查询测试对象的功能目录
//
// Description:
//
// 按对象类型分页读取模块层级、功能修订与适用目标。FeatureMapStatus 返回地图可用性和新鲜度，missing 时仍可查询独立功能目录。
//
// @param request - ListTestObjectFeaturesRequest
//
// @return ListTestObjectFeaturesResponse
func (client *Client) ListTestObjectFeatures(request *ListTestObjectFeaturesRequest) (_result *ListTestObjectFeaturesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListTestObjectFeaturesResponse{}
	_body, _err := client.ListTestObjectFeaturesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询工作空间中的测试对象及智能体快照。
//
// Description:
//
// 查询工作空间中的测试对象及智能体快照。可按引用类型、对象类型或关键词筛选，返回的 TestObjectRef 可直接传给 GetTestObject。
//
// @param request - ListTestObjectsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListTestObjectsResponse
func (client *Client) ListTestObjectsWithOptions(request *ListTestObjectsRequest, runtime *dara.RuntimeOptions) (_result *ListTestObjectsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Keyword) {
		query["Keyword"] = request.Keyword
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.ObjectType) {
		query["ObjectType"] = request.ObjectType
	}

	if !dara.IsNil(request.RefType) {
		query["RefType"] = request.RefType
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListTestObjects"),
		Version:     dara.String("2026-11-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListTestObjectsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询工作空间中的测试对象及智能体快照。
//
// Description:
//
// 查询工作空间中的测试对象及智能体快照。可按引用类型、对象类型或关键词筛选，返回的 TestObjectRef 可直接传给 GetTestObject。
//
// @param request - ListTestObjectsRequest
//
// @return ListTestObjectsResponse
func (client *Client) ListTestObjects(request *ListTestObjectsRequest) (_result *ListTestObjectsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListTestObjectsResponse{}
	_body, _err := client.ListTestObjectsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询当前阿里云主账号可用的 ATS 工作空间
//
// Description:
//
// 分页列出当前云账号有权访问的 ATS 工作空间，首次查询省略 NextToken。
//
// @param request - ListWorkspacesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListWorkspacesResponse
func (client *Client) ListWorkspacesWithOptions(request *ListWorkspacesRequest, runtime *dara.RuntimeOptions) (_result *ListWorkspacesResponse, _err error) {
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
		Action:      dara.String("ListWorkspaces"),
		Version:     dara.String("2026-11-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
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
// 查询当前阿里云主账号可用的 ATS 工作空间
//
// Description:
//
// 分页列出当前云账号有权访问的 ATS 工作空间，首次查询省略 NextToken。
//
// @param request - ListWorkspacesRequest
//
// @return ListWorkspacesResponse
func (client *Client) ListWorkspaces(request *ListWorkspacesRequest) (_result *ListWorkspacesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListWorkspacesResponse{}
	_body, _err := client.ListWorkspacesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 在已有 SessionId 中提交一轮并接收 SSE。
//
// Description:
//
// 在已有 SessionId 中提交一轮并接收 SSE。Message 和 Resume 恰选一项。每个新问题或中断回复先生成并保存新的 RunId。重试复用原 RunId 和完整输入。示例：传入 WorkspaceId、SessionId、RunId 和 Message={"Text":"生成登录测试用例"}。此权限涵盖已启用的资源准备、材料采用、用例生成和测试编排。IdempotencyConflict 时核对原请求。SessionBusy 时查询 ActiveRunId。SessionArchived 时按需取消归档。InterruptExpired 或 ScopeChanged 时重新读取 PendingInterrupt。 建流前的错误按 POP 业务错误返回。收到心跳仅保持连接。RUN_FINISHED 或 RUN_ERROR 才表示业务终态。此前 EOF 用最后处理的 Sequence 调 GetSessionRunEventStream。EventCursorExpired 或 CUSTOM/ats.snapshot_required 时用 GetSession 指定同一 RunId 替换快照。该轮仍活跃则传 RequestedRun.LastSequence 续读。快照仍返回 PayloadTooLarge 时减小 MessageLimit。最小页仍超限时向调用方报告并保留 RequestId。 凭证和 RAM 校验失败时检查签名和该 Action 的授权（Unauthenticated、Forbidden）。ResourceNotFound 时核对当前账号、空间和资源标识。 InvalidParameter 时核对必填项、类型和值域。
//
// @param tmpReq - StartSessionRunRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StartSessionRunResponse
func (client *Client) StartSessionRunWithSSE(tmpReq *StartSessionRunRequest, runtime *dara.RuntimeOptions, _yield chan *StartSessionRunResponse, _yieldErr chan error) {
	defer close(_yield)
	client.startSessionRunWithSSE_opYieldFunc(_yield, _yieldErr, tmpReq, runtime)
	return
}

// Summary:
//
// 在已有 SessionId 中提交一轮并接收 SSE。
//
// Description:
//
// 在已有 SessionId 中提交一轮并接收 SSE。Message 和 Resume 恰选一项。每个新问题或中断回复先生成并保存新的 RunId。重试复用原 RunId 和完整输入。示例：传入 WorkspaceId、SessionId、RunId 和 Message={"Text":"生成登录测试用例"}。此权限涵盖已启用的资源准备、材料采用、用例生成和测试编排。IdempotencyConflict 时核对原请求。SessionBusy 时查询 ActiveRunId。SessionArchived 时按需取消归档。InterruptExpired 或 ScopeChanged 时重新读取 PendingInterrupt。 建流前的错误按 POP 业务错误返回。收到心跳仅保持连接。RUN_FINISHED 或 RUN_ERROR 才表示业务终态。此前 EOF 用最后处理的 Sequence 调 GetSessionRunEventStream。EventCursorExpired 或 CUSTOM/ats.snapshot_required 时用 GetSession 指定同一 RunId 替换快照。该轮仍活跃则传 RequestedRun.LastSequence 续读。快照仍返回 PayloadTooLarge 时减小 MessageLimit。最小页仍超限时向调用方报告并保留 RequestId。 凭证和 RAM 校验失败时检查签名和该 Action 的授权（Unauthenticated、Forbidden）。ResourceNotFound 时核对当前账号、空间和资源标识。 InvalidParameter 时核对必填项、类型和值域。
//
// @param tmpReq - StartSessionRunRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StartSessionRunResponse
func (client *Client) StartSessionRunWithOptions(tmpReq *StartSessionRunRequest, runtime *dara.RuntimeOptions) (_result *StartSessionRunResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &StartSessionRunShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Message) {
		request.MessageShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Message, dara.String("Message"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Resources) {
		request.ResourcesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Resources, dara.String("Resources"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Resume) {
		request.ResumeShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Resume, dara.String("Resume"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.ResourcesShrink) {
		query["Resources"] = request.ResourcesShrink
	}

	if !dara.IsNil(request.ResumeShrink) {
		query["Resume"] = request.ResumeShrink
	}

	if !dara.IsNil(request.RunId) {
		query["RunId"] = request.RunId
	}

	if !dara.IsNil(request.SessionId) {
		query["SessionId"] = request.SessionId
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.MessageShrink) {
		body["Message"] = request.MessageShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("StartSessionRun"),
		Version:     dara.String("2026-11-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &StartSessionRunResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 在已有 SessionId 中提交一轮并接收 SSE。
//
// Description:
//
// 在已有 SessionId 中提交一轮并接收 SSE。Message 和 Resume 恰选一项。每个新问题或中断回复先生成并保存新的 RunId。重试复用原 RunId 和完整输入。示例：传入 WorkspaceId、SessionId、RunId 和 Message={"Text":"生成登录测试用例"}。此权限涵盖已启用的资源准备、材料采用、用例生成和测试编排。IdempotencyConflict 时核对原请求。SessionBusy 时查询 ActiveRunId。SessionArchived 时按需取消归档。InterruptExpired 或 ScopeChanged 时重新读取 PendingInterrupt。 建流前的错误按 POP 业务错误返回。收到心跳仅保持连接。RUN_FINISHED 或 RUN_ERROR 才表示业务终态。此前 EOF 用最后处理的 Sequence 调 GetSessionRunEventStream。EventCursorExpired 或 CUSTOM/ats.snapshot_required 时用 GetSession 指定同一 RunId 替换快照。该轮仍活跃则传 RequestedRun.LastSequence 续读。快照仍返回 PayloadTooLarge 时减小 MessageLimit。最小页仍超限时向调用方报告并保留 RequestId。 凭证和 RAM 校验失败时检查签名和该 Action 的授权（Unauthenticated、Forbidden）。ResourceNotFound 时核对当前账号、空间和资源标识。 InvalidParameter 时核对必填项、类型和值域。
//
// @param request - StartSessionRunRequest
//
// @return StartSessionRunResponse
func (client *Client) StartSessionRun(request *StartSessionRunRequest) (_result *StartSessionRunResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &StartSessionRunResponse{}
	_body, _err := client.StartSessionRunWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 向当前仍接受补充的 RunId 提交用户消息和可选知识引用，返回 JSON 回执。
//
// Description:
//
// 向当前仍接受补充的 RunId 提交用户消息和可选知识引用，返回 JSON 回执。每条补充由调用方分配 InputId，响应丢失时复用原 RunId、InputId 和全部输入原样重试。accepted 表示已受理。通过 GetSession、ListSessionMessages 或原轮 MESSAGES_SNAPSHOT 读取后续状态。IdempotencyConflict 时核对原始标识和内容。RunNotAcceptingInput 时刷新轮次并保留草稿。InputCapacityExceeded 时等待队列有空位再原样提交。CapabilityUnavailable 或 DependencyUnavailable 时查询当前能力。Forbidden 时核对此 Action 的 RAM 权限和工作空间授权。InvalidParameter 时核对字段、长度和知识引用。
//
// @param tmpReq - SubmitSessionRunInputRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitSessionRunInputResponse
func (client *Client) SubmitSessionRunInputWithOptions(tmpReq *SubmitSessionRunInputRequest, runtime *dara.RuntimeOptions) (_result *SubmitSessionRunInputResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &SubmitSessionRunInputShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.KnowledgeRefs) {
		request.KnowledgeRefsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.KnowledgeRefs, dara.String("KnowledgeRefs"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Message) {
		request.MessageShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Message, dara.String("Message"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.InputId) {
		query["InputId"] = request.InputId
	}

	if !dara.IsNil(request.KnowledgeRefsShrink) {
		query["KnowledgeRefs"] = request.KnowledgeRefsShrink
	}

	if !dara.IsNil(request.MessageShrink) {
		query["Message"] = request.MessageShrink
	}

	if !dara.IsNil(request.RunId) {
		query["RunId"] = request.RunId
	}

	if !dara.IsNil(request.SessionId) {
		query["SessionId"] = request.SessionId
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitSessionRunInput"),
		Version:     dara.String("2026-11-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitSessionRunInputResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 向当前仍接受补充的 RunId 提交用户消息和可选知识引用，返回 JSON 回执。
//
// Description:
//
// 向当前仍接受补充的 RunId 提交用户消息和可选知识引用，返回 JSON 回执。每条补充由调用方分配 InputId，响应丢失时复用原 RunId、InputId 和全部输入原样重试。accepted 表示已受理。通过 GetSession、ListSessionMessages 或原轮 MESSAGES_SNAPSHOT 读取后续状态。IdempotencyConflict 时核对原始标识和内容。RunNotAcceptingInput 时刷新轮次并保留草稿。InputCapacityExceeded 时等待队列有空位再原样提交。CapabilityUnavailable 或 DependencyUnavailable 时查询当前能力。Forbidden 时核对此 Action 的 RAM 权限和工作空间授权。InvalidParameter 时核对字段、长度和知识引用。
//
// @param request - SubmitSessionRunInputRequest
//
// @return SubmitSessionRunInputResponse
func (client *Client) SubmitSessionRunInput(request *SubmitSessionRunInputRequest) (_result *SubmitSessionRunInputResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitSessionRunInputResponse{}
	_body, _err := client.SubmitSessionRunInputWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 单次更新 Title 或 Archived，恰选一项。
//
// Description:
//
// 单次更新 Title 或 Archived，恰选一项。归档与取消归档须同时提供当前 ExpectedLifecycleETag。返回更新后的元数据。示例：以 GetSession 的 LifecycleETag 和 Archived=true 归档。重命名仅传 Title 和资源标识。InvalidParameter 时检查互斥和条件字段。RevisionConflict（412）时刷新并核对状态后再提交。SessionBusy（409）时等待会话及关联任务空闲。SessionActivityUnknown（409）时刷新关联任务状态后重试。 凭证和 RAM 校验失败时检查签名和该 Action 的授权（Unauthenticated、Forbidden）。ResourceNotFound 时核对当前账号、空间和资源标识。 InvalidParameter 时核对必填项、类型和值域。
//
// @param request - UpdateSessionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateSessionResponse
func (client *Client) UpdateSessionWithOptions(request *UpdateSessionRequest, runtime *dara.RuntimeOptions) (_result *UpdateSessionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Archived) {
		query["Archived"] = request.Archived
	}

	if !dara.IsNil(request.ExpectedLifecycleETag) {
		query["ExpectedLifecycleETag"] = request.ExpectedLifecycleETag
	}

	if !dara.IsNil(request.SessionId) {
		query["SessionId"] = request.SessionId
	}

	if !dara.IsNil(request.Title) {
		query["Title"] = request.Title
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateSession"),
		Version:     dara.String("2026-11-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateSessionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 单次更新 Title 或 Archived，恰选一项。
//
// Description:
//
// 单次更新 Title 或 Archived，恰选一项。归档与取消归档须同时提供当前 ExpectedLifecycleETag。返回更新后的元数据。示例：以 GetSession 的 LifecycleETag 和 Archived=true 归档。重命名仅传 Title 和资源标识。InvalidParameter 时检查互斥和条件字段。RevisionConflict（412）时刷新并核对状态后再提交。SessionBusy（409）时等待会话及关联任务空闲。SessionActivityUnknown（409）时刷新关联任务状态后重试。 凭证和 RAM 校验失败时检查签名和该 Action 的授权（Unauthenticated、Forbidden）。ResourceNotFound 时核对当前账号、空间和资源标识。 InvalidParameter 时核对必填项、类型和值域。
//
// @param request - UpdateSessionRequest
//
// @return UpdateSessionResponse
func (client *Client) UpdateSession(request *UpdateSessionRequest) (_result *UpdateSessionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateSessionResponse{}
	_body, _err := client.UpdateSessionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

func (client *Client) getSessionRunEventStreamWithSSE_opYieldFunc(_yield chan *GetSessionRunEventStreamResponse, _yieldErr chan error, request *GetSessionRunEventStreamRequest, runtime *dara.RuntimeOptions) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err := request.Validate()
		if _err != nil {
			_yieldErr <- _err
			return
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AfterSequence) {
		query["AfterSequence"] = request.AfterSequence
	}

	if !dara.IsNil(request.RunId) {
		query["RunId"] = request.RunId
	}

	if !dara.IsNil(request.SessionId) {
		query["SessionId"] = request.SessionId
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSessionRunEventStream"),
		Version:     dara.String("2026-11-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	sseResp := make(chan *openapi.SSEResponse, 1)
	go client.CallSSEApi(params, req, runtime, sseResp, _yieldErr)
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

func (client *Client) startSessionRunWithSSE_opYieldFunc(_yield chan *StartSessionRunResponse, _yieldErr chan error, tmpReq *StartSessionRunRequest, runtime *dara.RuntimeOptions) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err := tmpReq.Validate()
		if _err != nil {
			_yieldErr <- _err
			return
		}
	}
	request := &StartSessionRunShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Message) {
		request.MessageShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Message, dara.String("Message"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Resources) {
		request.ResourcesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Resources, dara.String("Resources"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Resume) {
		request.ResumeShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Resume, dara.String("Resume"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.ResourcesShrink) {
		query["Resources"] = request.ResourcesShrink
	}

	if !dara.IsNil(request.ResumeShrink) {
		query["Resume"] = request.ResumeShrink
	}

	if !dara.IsNil(request.RunId) {
		query["RunId"] = request.RunId
	}

	if !dara.IsNil(request.SessionId) {
		query["SessionId"] = request.SessionId
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.MessageShrink) {
		body["Message"] = request.MessageShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("StartSessionRun"),
		Version:     dara.String("2026-11-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	sseResp := make(chan *openapi.SSEResponse, 1)
	go client.CallSSEApi(params, req, runtime, sseResp, _yieldErr)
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
