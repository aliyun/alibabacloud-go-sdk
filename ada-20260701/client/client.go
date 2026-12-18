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
	client.ProductId = dara.String("Ada")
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
	client.Endpoint, _err = client.GetEndpoint(dara.String("ada"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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
// Stops a session execution or cancels a specified turn.
//
// Description:
//
// If `Params._meta.promptId` is provided, only that turn is canceled. If omitted, the current execution of the session is canceled. To avoid affecting other turns, use the actual `promptId` obtained from the response stream instead of the request `Id`. A cancellation receipt does not mean the turn has ended, nor does it revoke external operations that have already occurred. After calling this operation, continue reading the original response stream or resume reading through `LoadAgentSession` to confirm the desired state of the target turn. Disconnecting the stream connection cannot replace a cancellation request.
//
// @param tmpReq - CancelAgentSessionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CancelAgentSessionResponse
func (client *Client) CancelAgentSessionWithOptions(tmpReq *CancelAgentSessionRequest, runtime *dara.RuntimeOptions) (_result *CancelAgentSessionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CancelAgentSessionShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Params) {
		request.ParamsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Params, dara.String("Params"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Id) {
		body["Id"] = request.Id
	}

	if !dara.IsNil(request.Jsonrpc) {
		body["Jsonrpc"] = request.Jsonrpc
	}

	if !dara.IsNil(request.ParamsShrink) {
		body["Params"] = request.ParamsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CancelAgentSession"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CancelAgentSessionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Stops a session execution or cancels a specified turn.
//
// Description:
//
// If `Params._meta.promptId` is provided, only that turn is canceled. If omitted, the current execution of the session is canceled. To avoid affecting other turns, use the actual `promptId` obtained from the response stream instead of the request `Id`. A cancellation receipt does not mean the turn has ended, nor does it revoke external operations that have already occurred. After calling this operation, continue reading the original response stream or resume reading through `LoadAgentSession` to confirm the desired state of the target turn. Disconnecting the stream connection cannot replace a cancellation request.
//
// @param request - CancelAgentSessionRequest
//
// @return CancelAgentSessionResponse
func (client *Client) CancelAgentSession(request *CancelAgentSessionRequest) (_result *CancelAgentSessionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CancelAgentSessionResponse{}
	_body, _err := client.CancelAgentSessionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Cancels a running dashboard query job.
//
// Description:
//
// - Permission rules:
//
//   - Callers with `OWNER` or `EDIT` permissions can cancel queries that execute under this dashboard.
//
//   - Callers with only `READ` permissions can only cancel queries that they initiated to execute in the current published version (`PublishedVersion`). Querying or canceling execution records of other users or non-published versions returns `404 Execution.NotFound`.
//
//   - If the caller does not have access permissions for the dashboard, `403 Forbidden.Dashboard` is returned.
//
// - Cancellation results:
//
//   - A returned `Status: "CANCELLED"` indicates that the job is still in the queue and has been directly marked as canceled locally.
//
//   - A returned `Status: "CANCELLING"` indicates that the cancellation request has been accepted but the stop is not yet confirmed. This includes cases where the cancellation instruction has been sent to the upstream data source, the job has entered the result writing phase, or the queue status is undergoing concurrent transitions. You can invoke `GetDashboardExecution` to check the final status.
//
//   - A returned `Status: "ALREADY_FINISHED"` indicates that the job reached a desired state (succeeded or failed) before the cancellation.
//
// @param request - CancelDashboardExecutionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CancelDashboardExecutionResponse
func (client *Client) CancelDashboardExecutionWithOptions(request *CancelDashboardExecutionRequest, runtime *dara.RuntimeOptions) (_result *CancelDashboardExecutionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DashboardId) {
		body["DashboardId"] = request.DashboardId
	}

	if !dara.IsNil(request.ExecutionId) {
		body["ExecutionId"] = request.ExecutionId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CancelDashboardExecution"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CancelDashboardExecutionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Cancels a running dashboard query job.
//
// Description:
//
// - Permission rules:
//
//   - Callers with `OWNER` or `EDIT` permissions can cancel queries that execute under this dashboard.
//
//   - Callers with only `READ` permissions can only cancel queries that they initiated to execute in the current published version (`PublishedVersion`). Querying or canceling execution records of other users or non-published versions returns `404 Execution.NotFound`.
//
//   - If the caller does not have access permissions for the dashboard, `403 Forbidden.Dashboard` is returned.
//
// - Cancellation results:
//
//   - A returned `Status: "CANCELLED"` indicates that the job is still in the queue and has been directly marked as canceled locally.
//
//   - A returned `Status: "CANCELLING"` indicates that the cancellation request has been accepted but the stop is not yet confirmed. This includes cases where the cancellation instruction has been sent to the upstream data source, the job has entered the result writing phase, or the queue status is undergoing concurrent transitions. You can invoke `GetDashboardExecution` to check the final status.
//
//   - A returned `Status: "ALREADY_FINISHED"` indicates that the job reached a desired state (succeeded or failed) before the cancellation.
//
// @param request - CancelDashboardExecutionRequest
//
// @return CancelDashboardExecutionResponse
func (client *Client) CancelDashboardExecution(request *CancelDashboardExecutionRequest) (_result *CancelDashboardExecutionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CancelDashboardExecutionResponse{}
	_body, _err := client.CancelDashboardExecutionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an agent.
//
// Description:
//
// - `Name` is the unique identifier of the agent within the current tenant. It can only contain English letters, digits, underscores, and hyphens, and must be 1 to 128 characters in length. It cannot be modified after creation.
//
// - Each agent can be bound to only one knowledge base.
//
// @param request - CreateAgentRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateAgentResponse
func (client *Client) CreateAgentWithOptions(request *CreateAgentRequest, runtime *dara.RuntimeOptions) (_result *CreateAgentResponse, _err error) {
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

	if !dara.IsNil(request.DisplayName) {
		body["DisplayName"] = request.DisplayName
	}

	if !dara.IsNil(request.KnowledgeBases) {
		body["KnowledgeBases"] = request.KnowledgeBases
	}

	if !dara.IsNil(request.Name) {
		body["Name"] = request.Name
	}

	if !dara.IsNil(request.Skills) {
		body["Skills"] = request.Skills
	}

	if !dara.IsNil(request.SystemPrompt) {
		body["SystemPrompt"] = request.SystemPrompt
	}

	if !dara.IsNil(request.Tools) {
		body["Tools"] = request.Tools
	}

	if !dara.IsNil(request.Visibility) {
		body["Visibility"] = request.Visibility
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateAgent"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateAgentResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an agent.
//
// Description:
//
// - `Name` is the unique identifier of the agent within the current tenant. It can only contain English letters, digits, underscores, and hyphens, and must be 1 to 128 characters in length. It cannot be modified after creation.
//
// - Each agent can be bound to only one knowledge base.
//
// @param request - CreateAgentRequest
//
// @return CreateAgentResponse
func (client *Client) CreateAgent(request *CreateAgentRequest) (_result *CreateAgentResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateAgentResponse{}
	_body, _err := client.CreateAgentWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a text session for a specified agent and obtains the session ID required for subsequent calls.
//
// Description:
//
// Before calling this operation, obtain the name of an agent accessible to the current identity. After the session is created, save `JsonRpcResponse.result.sessionId` and use it as `Params.sessionId` for subsequent operations such as `PromptAgentSession` and `LoadAgentSession`.
//
// You can set the approval mode during creation. If omitted, the mode defaults to `default`. The availability of `yolo` depends on the target agent. An error is returned if it is not supported. This mode does not change the caller\\"s permissions or replace business Q&A. To retry the same creation request, reuse the same `clientToken` and the same business parameters.
//
// @param tmpReq - CreateAgentSessionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateAgentSessionResponse
func (client *Client) CreateAgentSessionWithOptions(tmpReq *CreateAgentSessionRequest, runtime *dara.RuntimeOptions) (_result *CreateAgentSessionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateAgentSessionShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Params) {
		request.ParamsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Params, dara.String("Params"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Id) {
		body["Id"] = request.Id
	}

	if !dara.IsNil(request.Jsonrpc) {
		body["Jsonrpc"] = request.Jsonrpc
	}

	if !dara.IsNil(request.ParamsShrink) {
		body["Params"] = request.ParamsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateAgentSession"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateAgentSessionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a text session for a specified agent and obtains the session ID required for subsequent calls.
//
// Description:
//
// Before calling this operation, obtain the name of an agent accessible to the current identity. After the session is created, save `JsonRpcResponse.result.sessionId` and use it as `Params.sessionId` for subsequent operations such as `PromptAgentSession` and `LoadAgentSession`.
//
// You can set the approval mode during creation. If omitted, the mode defaults to `default`. The availability of `yolo` depends on the target agent. An error is returned if it is not supported. This mode does not change the caller\\"s permissions or replace business Q&A. To retry the same creation request, reuse the same `clientToken` and the same business parameters.
//
// @param request - CreateAgentSessionRequest
//
// @return CreateAgentSessionResponse
func (client *Client) CreateAgentSession(request *CreateAgentSessionRequest) (_result *CreateAgentSessionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateAgentSessionResponse{}
	_body, _err := client.CreateAgentSessionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a dashboard and saves the initial version.
//
// Description:
//
// - You must specify either `Source` or `SourceUploadId`, but not both. To use the upload method, first call `CreateDashboardSourceUpload` to obtain a ticket and upload the envelope JSON (`{"source": {...}, "filterValues"?: {...}}`), and then pass the `SourceUploadId`.
//
// - If the uploaded envelope already contains `filterValues`, do not pass `FilterValues` again in the request. If `FilterValues` is omitted, the server automatically populates it with the default filter values from the descriptor object.
//
// - `Title` and `Description` are persisted in the dashboard body and overwrite the fields with the same names in `Source.descriptor.metadata`. `CommitMessage` similarly overwrites `descriptor.commitMessage`. To modify metadata later, call `UpdateDashboard`.
//
// - `Name` must be unique within the current tenant. If `Name` is not provided, the server uses the generated `DashboardId` by default.
//
// - Repeated calls using the same `SourceUploadId` are idempotent and return the same dashboard and initial version.
//
// - Creation does not automatically publish the dashboard or execute queries. To publish the dashboard, first execute and automatically pin the required query results by calling `ExecuteDashboardQueries(AutoPin=true)` and polling `GetDashboardExecution` until `Status=SUCCEEDED` and `AutoPinStatus=PINNED`, and then call `PublishDashboardVersion`.
//
// @param request - CreateDashboardRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDashboardResponse
func (client *Client) CreateDashboardWithOptions(request *CreateDashboardRequest, runtime *dara.RuntimeOptions) (_result *CreateDashboardResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.CommitMessage) {
		body["CommitMessage"] = request.CommitMessage
	}

	if !dara.IsNil(request.Description) {
		body["Description"] = request.Description
	}

	if !dara.IsNil(request.FilterValues) {
		body["FilterValues"] = request.FilterValues
	}

	if !dara.IsNil(request.Name) {
		body["Name"] = request.Name
	}

	if !dara.IsNil(request.Source) {
		body["Source"] = request.Source
	}

	if !dara.IsNil(request.SourceUploadId) {
		body["SourceUploadId"] = request.SourceUploadId
	}

	if !dara.IsNil(request.Title) {
		body["Title"] = request.Title
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDashboard"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDashboardResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a dashboard and saves the initial version.
//
// Description:
//
// - You must specify either `Source` or `SourceUploadId`, but not both. To use the upload method, first call `CreateDashboardSourceUpload` to obtain a ticket and upload the envelope JSON (`{"source": {...}, "filterValues"?: {...}}`), and then pass the `SourceUploadId`.
//
// - If the uploaded envelope already contains `filterValues`, do not pass `FilterValues` again in the request. If `FilterValues` is omitted, the server automatically populates it with the default filter values from the descriptor object.
//
// - `Title` and `Description` are persisted in the dashboard body and overwrite the fields with the same names in `Source.descriptor.metadata`. `CommitMessage` similarly overwrites `descriptor.commitMessage`. To modify metadata later, call `UpdateDashboard`.
//
// - `Name` must be unique within the current tenant. If `Name` is not provided, the server uses the generated `DashboardId` by default.
//
// - Repeated calls using the same `SourceUploadId` are idempotent and return the same dashboard and initial version.
//
// - Creation does not automatically publish the dashboard or execute queries. To publish the dashboard, first execute and automatically pin the required query results by calling `ExecuteDashboardQueries(AutoPin=true)` and polling `GetDashboardExecution` until `Status=SUCCEEDED` and `AutoPinStatus=PINNED`, and then call `PublishDashboardVersion`.
//
// @param request - CreateDashboardRequest
//
// @return CreateDashboardResponse
func (client *Client) CreateDashboard(request *CreateDashboardRequest) (_result *CreateDashboardResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateDashboardResponse{}
	_body, _err := client.CreateDashboardWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a temporary upload ticket for the dashboard authoring source.
//
// Description:
//
// - When the dashboard authoring source is large or needs to be uploaded through Object Storage Service (OSS) as an intermediary, call this operation first to obtain an upload ticket (valid for 15 minutes). Then, use an HTTP `POST` request with `multipart/form-data` to upload the envelope JSON file according to the returned FormFields and UploadUrl. Finally, pass the UploadId to the SourceUploadId parameter of CreateDashboard or UpdateDashboard.
//
// - The uploaded file content must be a UTF-8 encoded JSON object envelope: `{"source": {...}, "filterValues"?: {...}}`. The actual byte length must strictly match the SizeBytes value passed in the request (1 byte to 2 MiB).
//
// - UploadUrl, FormFields, and UploadId contain temporary authorization credentials and can only be used by the current caller within the validity period. Keep them secure, do not log them, and do not disclose them to third parties.
//
// @param request - CreateDashboardSourceUploadRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDashboardSourceUploadResponse
func (client *Client) CreateDashboardSourceUploadWithOptions(request *CreateDashboardSourceUploadRequest, runtime *dara.RuntimeOptions) (_result *CreateDashboardSourceUploadResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Endpoint) {
		body["Endpoint"] = request.Endpoint
	}

	if !dara.IsNil(request.SizeBytes) {
		body["SizeBytes"] = request.SizeBytes
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDashboardSourceUpload"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDashboardSourceUploadResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a temporary upload ticket for the dashboard authoring source.
//
// Description:
//
// - When the dashboard authoring source is large or needs to be uploaded through Object Storage Service (OSS) as an intermediary, call this operation first to obtain an upload ticket (valid for 15 minutes). Then, use an HTTP `POST` request with `multipart/form-data` to upload the envelope JSON file according to the returned FormFields and UploadUrl. Finally, pass the UploadId to the SourceUploadId parameter of CreateDashboard or UpdateDashboard.
//
// - The uploaded file content must be a UTF-8 encoded JSON object envelope: `{"source": {...}, "filterValues"?: {...}}`. The actual byte length must strictly match the SizeBytes value passed in the request (1 byte to 2 MiB).
//
// - UploadUrl, FormFields, and UploadId contain temporary authorization credentials and can only be used by the current caller within the validity period. Keep them secure, do not log them, and do not disclose them to third parties.
//
// @param request - CreateDashboardSourceUploadRequest
//
// @return CreateDashboardSourceUploadResponse
func (client *Client) CreateDashboardSourceUpload(request *CreateDashboardSourceUploadRequest) (_result *CreateDashboardSourceUploadResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateDashboardSourceUploadResponse{}
	_body, _err := client.CreateDashboardSourceUploadWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a skill.
//
// Description:
//
// - Creation rules:
//
//   - `Name` must be unique within the current tenant and cannot be the same as an official skill.
//
//   - `Description` and `Metadata` are required. `Metadata` must contain one and only one valid content source. Different sources cannot be mixed.
//
//   - After the skill is created, you can modify it by calling `UpdateSkill`.
//
// - Content sources:
//
//   - `skillMd`: Directly enter the Markdown body. No YAML front matter is required. Use `Name` and `Description` for the name and description respectively.
//
//   - `transitId`: Upload and confirm a ZIP file through Transit. The call sequence is as follows:
//
//     1. Call `CreateTransitUploadPolicy` and pass in `FileShowName` to obtain `TransitId`, `FilePath`, and `PolicyInfo`.
//
//     2. Use `PolicyInfo` and `FilePath` to upload the ZIP file to Object Storage Service (OSS).
//
//     3. Call `ConfirmTransitUpload` and pass in `TransitId`. Proceed with creation only if `Confirmed=true` is returned.
//
//     4. Call `CreateSkill` and pass the confirmed `TransitId` in `Metadata.transitId`.
//
//   - `bundleUrl`: Pass in a public HTTPS ZIP direct link. The platform downloads and saves it as an artifact. The original URL is not saved or echoed.
//
// @param request - CreateSkillRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateSkillResponse
func (client *Client) CreateSkillWithOptions(request *CreateSkillRequest, runtime *dara.RuntimeOptions) (_result *CreateSkillResponse, _err error) {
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

	if !dara.IsNil(request.DisplayName) {
		body["DisplayName"] = request.DisplayName
	}

	if !dara.IsNil(request.Metadata) {
		body["Metadata"] = request.Metadata
	}

	if !dara.IsNil(request.Name) {
		body["Name"] = request.Name
	}

	if !dara.IsNil(request.Visibility) {
		body["Visibility"] = request.Visibility
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateSkill"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateSkillResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a skill.
//
// Description:
//
// - Creation rules:
//
//   - `Name` must be unique within the current tenant and cannot be the same as an official skill.
//
//   - `Description` and `Metadata` are required. `Metadata` must contain one and only one valid content source. Different sources cannot be mixed.
//
//   - After the skill is created, you can modify it by calling `UpdateSkill`.
//
// - Content sources:
//
//   - `skillMd`: Directly enter the Markdown body. No YAML front matter is required. Use `Name` and `Description` for the name and description respectively.
//
//   - `transitId`: Upload and confirm a ZIP file through Transit. The call sequence is as follows:
//
//     1. Call `CreateTransitUploadPolicy` and pass in `FileShowName` to obtain `TransitId`, `FilePath`, and `PolicyInfo`.
//
//     2. Use `PolicyInfo` and `FilePath` to upload the ZIP file to Object Storage Service (OSS).
//
//     3. Call `ConfirmTransitUpload` and pass in `TransitId`. Proceed with creation only if `Confirmed=true` is returned.
//
//     4. Call `CreateSkill` and pass the confirmed `TransitId` in `Metadata.transitId`.
//
//   - `bundleUrl`: Pass in a public HTTPS ZIP direct link. The platform downloads and saves it as an artifact. The original URL is not saved or echoed.
//
// @param request - CreateSkillRequest
//
// @return CreateSkillResponse
func (client *Client) CreateSkill(request *CreateSkillRequest) (_result *CreateSkillResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateSkillResponse{}
	_body, _err := client.CreateSkillWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Generates credentials for direct file upload. Callers can use the returned upload policy to upload files directly to object storage.
//
// Description:
//
// - The Network parameter can be set to public or internal to generate a public network or same-region internal network upload address, respectively. The default value is public.
//
// - The maximum size of a single file is 50 MiB.
//
// - PolicyInfo contains short-term upload authorization information and is only used for the current file upload. Do not log, permanently store, or forward it to other users.
//
// - ExpireMs specifies the validity period of the upload policy and the transit record in milliseconds, not an absolute timestamp. The default and maximum values are both 604800000 (7 days), and the minimum value is 1000 (1 second). The validity period is rounded down to the nearest whole second. For example, 1500 milliseconds takes effect as 1 second.
//
// - You can call GetTransitMeta to read ExpireAt and obtain the expiration time of the transit record. Confirming the upload and querying the record do not extend its validity period.
//
// @param request - CreateTransitUploadPolicyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateTransitUploadPolicyResponse
func (client *Client) CreateTransitUploadPolicyWithOptions(request *CreateTransitUploadPolicyRequest, runtime *dara.RuntimeOptions) (_result *CreateTransitUploadPolicyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ExpireMs) {
		body["ExpireMs"] = request.ExpireMs
	}

	if !dara.IsNil(request.FileShowName) {
		body["FileShowName"] = request.FileShowName
	}

	if !dara.IsNil(request.Network) {
		body["Network"] = request.Network
	}

	if !dara.IsNil(request.PathPrefix) {
		body["PathPrefix"] = request.PathPrefix
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateTransitUploadPolicy"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateTransitUploadPolicyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Generates credentials for direct file upload. Callers can use the returned upload policy to upload files directly to object storage.
//
// Description:
//
// - The Network parameter can be set to public or internal to generate a public network or same-region internal network upload address, respectively. The default value is public.
//
// - The maximum size of a single file is 50 MiB.
//
// - PolicyInfo contains short-term upload authorization information and is only used for the current file upload. Do not log, permanently store, or forward it to other users.
//
// - ExpireMs specifies the validity period of the upload policy and the transit record in milliseconds, not an absolute timestamp. The default and maximum values are both 604800000 (7 days), and the minimum value is 1000 (1 second). The validity period is rounded down to the nearest whole second. For example, 1500 milliseconds takes effect as 1 second.
//
// - You can call GetTransitMeta to read ExpireAt and obtain the expiration time of the transit record. Confirming the upload and querying the record do not extend its validity period.
//
// @param request - CreateTransitUploadPolicyRequest
//
// @return CreateTransitUploadPolicyResponse
func (client *Client) CreateTransitUploadPolicy(request *CreateTransitUploadPolicyRequest) (_result *CreateTransitUploadPolicyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateTransitUploadPolicyResponse{}
	_body, _err := client.CreateTransitUploadPolicyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a specified agent.
//
// Description:
//
// - Creators can delete the agents they created.
//
// - After deletion, the agent can no longer be queried, updated, or run.
//
// @param request - DeleteAgentRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteAgentResponse
func (client *Client) DeleteAgentWithOptions(request *DeleteAgentRequest, runtime *dara.RuntimeOptions) (_result *DeleteAgentResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteAgent"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteAgentResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a specified agent.
//
// Description:
//
// - Creators can delete the agents they created.
//
// - After deletion, the agent can no longer be queried, updated, or run.
//
// @param request - DeleteAgentRequest
//
// @return DeleteAgentResponse
func (client *Client) DeleteAgent(request *DeleteAgentRequest) (_result *DeleteAgentResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteAgentResponse{}
	_body, _err := client.DeleteAgentWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an idle session that is no longer needed.
//
// Description:
//
// A session cannot be directly deleted while it is being executed or waiting for interaction. You must first call `CancelAgentSession` and continue reading the original response stream, or resume reading through `LoadAgentSession`. Delete the session only after confirming that the target turn has ended.
//
// A successful deletion indicates that the session deletion operation is complete, but it does not mean that external operations that have already occurred are rolled back. Deleting a session does not delete the associated agent or assistant.
//
// @param tmpReq - DeleteAgentSessionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteAgentSessionResponse
func (client *Client) DeleteAgentSessionWithOptions(tmpReq *DeleteAgentSessionRequest, runtime *dara.RuntimeOptions) (_result *DeleteAgentSessionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DeleteAgentSessionShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Params) {
		request.ParamsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Params, dara.String("Params"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Id) {
		body["Id"] = request.Id
	}

	if !dara.IsNil(request.Jsonrpc) {
		body["Jsonrpc"] = request.Jsonrpc
	}

	if !dara.IsNil(request.ParamsShrink) {
		body["Params"] = request.ParamsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteAgentSession"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteAgentSessionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an idle session that is no longer needed.
//
// Description:
//
// A session cannot be directly deleted while it is being executed or waiting for interaction. You must first call `CancelAgentSession` and continue reading the original response stream, or resume reading through `LoadAgentSession`. Delete the session only after confirming that the target turn has ended.
//
// A successful deletion indicates that the session deletion operation is complete, but it does not mean that external operations that have already occurred are rolled back. Deleting a session does not delete the associated agent or assistant.
//
// @param request - DeleteAgentSessionRequest
//
// @return DeleteAgentSessionResponse
func (client *Client) DeleteAgentSession(request *DeleteAgentSessionRequest) (_result *DeleteAgentSessionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteAgentSessionResponse{}
	_body, _err := client.DeleteAgentSessionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a specified dashboard.
//
// Description:
//
// - Only the dashboard owner (`OWNER`) can delete the dashboard. Callers with `EDIT` or `READ` permissions, or without permissions, receive a `403 Forbidden.Dashboard` error.
//
// - After deletion, the dashboard and its versions can no longer be accessed or recovered through the API. The original URL name can be reused by subsequently created dashboards.
//
// - Uses `ExpectedRevision` for optimistic concurrency control. If the dashboard has been modified by another request, a `409 Conflict.ResourceVersion` error is returned.
//
// @param request - DeleteDashboardRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteDashboardResponse
func (client *Client) DeleteDashboardWithOptions(request *DeleteDashboardRequest, runtime *dara.RuntimeOptions) (_result *DeleteDashboardResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DashboardId) {
		body["DashboardId"] = request.DashboardId
	}

	if !dara.IsNil(request.ExpectedRevision) {
		body["ExpectedRevision"] = request.ExpectedRevision
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDashboard"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteDashboardResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a specified dashboard.
//
// Description:
//
// - Only the dashboard owner (`OWNER`) can delete the dashboard. Callers with `EDIT` or `READ` permissions, or without permissions, receive a `403 Forbidden.Dashboard` error.
//
// - After deletion, the dashboard and its versions can no longer be accessed or recovered through the API. The original URL name can be reused by subsequently created dashboards.
//
// - Uses `ExpectedRevision` for optimistic concurrency control. If the dashboard has been modified by another request, a `409 Conflict.ResourceVersion` error is returned.
//
// @param request - DeleteDashboardRequest
//
// @return DeleteDashboardResponse
func (client *Client) DeleteDashboard(request *DeleteDashboardRequest) (_result *DeleteDashboardResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteDashboardResponse{}
	_body, _err := client.DeleteDashboardWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Soft-deletes a skill that the current caller has permission to modify.
//
// Description:
//
// - Deletion permissions:
//
//   - You can delete only custom skills that you have permission to modify.
//
//   - You must be the creator of the skill or the root account of the tenant that has permission to manage the tenant-level skill. Official skills cannot be deleted.
//
// - Deletion results:
//
//   - This operation performs a soft delete. After the skill is deleted, the `GetSkill` and `ListSkills` operations no longer return the skill, and you can create a new skill with the same name.
//
//   - Recovery is not supported. You cannot delete a skill multiple times or delete a non-existent skill.
//
// @param request - DeleteSkillRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteSkillResponse
func (client *Client) DeleteSkillWithOptions(request *DeleteSkillRequest, runtime *dara.RuntimeOptions) (_result *DeleteSkillResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteSkill"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteSkillResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Soft-deletes a skill that the current caller has permission to modify.
//
// Description:
//
// - Deletion permissions:
//
//   - You can delete only custom skills that you have permission to modify.
//
//   - You must be the creator of the skill or the root account of the tenant that has permission to manage the tenant-level skill. Official skills cannot be deleted.
//
// - Deletion results:
//
//   - This operation performs a soft delete. After the skill is deleted, the `GetSkill` and `ListSkills` operations no longer return the skill, and you can create a new skill with the same name.
//
//   - Recovery is not supported. You cannot delete a skill multiple times or delete a non-existent skill.
//
// @param request - DeleteSkillRequest
//
// @return DeleteSkillResponse
func (client *Client) DeleteSkill(request *DeleteSkillRequest) (_result *DeleteSkillResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteSkillResponse{}
	_body, _err := client.DeleteSkillWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Asynchronously triggers the execution of one or more queries for a specified version of a dashboard.
//
// Description:
//
// - Permissions:
//
//   - `OWNER` or `EDIT` can execute queries on any saved version and can set `AutoPin=true`.
//
//   - `READ` can only trigger query execution on the `PublishedVersion` (for real-time queries or filter switching by readers). Setting `AutoPin=true` and not reusing author results is strictly prohibited. This role is subject to single-user concurrency and per-minute rate limits. Exceeding the limit returns `429 Throttling.Dashboard`.
//
// - Write operations and `AutoPin` semantics (RAM authorization is required for write operations):
//
//   - `AutoPin=true` indicates that after all queries in the current batch succeed, the results are automatically and atomically pinned to the target version without incrementing the `Revision`, and the current `FilterValues` are confirmed as the default filter values for this version. If the target version is a published version, the data visible to readers is updated immediately. `AutoPin=true` is only allowed for the current latest version or a published version. Calls to other historical versions return `409 Conflict.VersionNotPinnable`.
//
//   - If `AutoPin=true` and `FilterValues` change, `QueryIds` must cover all queries affected by the changed filters. Otherwise, the submission phase returns `400 InvalidParameter`.
//
//   - `ReuseSucceededResults=true` only reuses valid results that have been pinned in the current version and have identical inputs. It does not reuse executions that have not yet been pinned. If the previous `AutoPin=true` failed to complete pinning due to a lost background callback, resubmission may re-execute the queries.
//
//   - When `AutoPin=true` and all queries in the batch hit `REUSED`, the server synchronously completes pinning with a new batch and returns the original `ExecutionId`. Because the original execution belongs to the old batch, subsequent polling of `GetDashboardExecution` may observe `AutoPinStatus: "SUPERSEDED"`. In this case, call `GetDashboard` with `IncludeContent=true` to verify the version binding results.
//
// - If `QueryIds` is omitted, all queries declared in the target version are executed. If `QueryIds` is provided, only the specified queries (1 to 50, no duplicates) are executed.
//
// - This operation asynchronously returns an execution receipt (`ExecutionId`). Poll `GetDashboardExecution` (strictly read-only, including `AutoPinStatus`) until the status changes to `SUCCEEDED`, and then call `GetDashboardExecutionResult` to read the data.
//
// @param tmpReq - ExecuteDashboardQueriesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ExecuteDashboardQueriesResponse
func (client *Client) ExecuteDashboardQueriesWithOptions(tmpReq *ExecuteDashboardQueriesRequest, runtime *dara.RuntimeOptions) (_result *ExecuteDashboardQueriesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ExecuteDashboardQueriesShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.QueryIds) {
		request.QueryIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.QueryIds, dara.String("QueryIds"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AutoPin) {
		body["AutoPin"] = request.AutoPin
	}

	if !dara.IsNil(request.DashboardId) {
		body["DashboardId"] = request.DashboardId
	}

	if !dara.IsNil(request.DashboardVersion) {
		body["DashboardVersion"] = request.DashboardVersion
	}

	if !dara.IsNil(request.FilterValues) {
		body["FilterValues"] = request.FilterValues
	}

	if !dara.IsNil(request.QueryIdsShrink) {
		body["QueryIds"] = request.QueryIdsShrink
	}

	if !dara.IsNil(request.ReuseSucceededResults) {
		body["ReuseSucceededResults"] = request.ReuseSucceededResults
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ExecuteDashboardQueries"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ExecuteDashboardQueriesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Asynchronously triggers the execution of one or more queries for a specified version of a dashboard.
//
// Description:
//
// - Permissions:
//
//   - `OWNER` or `EDIT` can execute queries on any saved version and can set `AutoPin=true`.
//
//   - `READ` can only trigger query execution on the `PublishedVersion` (for real-time queries or filter switching by readers). Setting `AutoPin=true` and not reusing author results is strictly prohibited. This role is subject to single-user concurrency and per-minute rate limits. Exceeding the limit returns `429 Throttling.Dashboard`.
//
// - Write operations and `AutoPin` semantics (RAM authorization is required for write operations):
//
//   - `AutoPin=true` indicates that after all queries in the current batch succeed, the results are automatically and atomically pinned to the target version without incrementing the `Revision`, and the current `FilterValues` are confirmed as the default filter values for this version. If the target version is a published version, the data visible to readers is updated immediately. `AutoPin=true` is only allowed for the current latest version or a published version. Calls to other historical versions return `409 Conflict.VersionNotPinnable`.
//
//   - If `AutoPin=true` and `FilterValues` change, `QueryIds` must cover all queries affected by the changed filters. Otherwise, the submission phase returns `400 InvalidParameter`.
//
//   - `ReuseSucceededResults=true` only reuses valid results that have been pinned in the current version and have identical inputs. It does not reuse executions that have not yet been pinned. If the previous `AutoPin=true` failed to complete pinning due to a lost background callback, resubmission may re-execute the queries.
//
//   - When `AutoPin=true` and all queries in the batch hit `REUSED`, the server synchronously completes pinning with a new batch and returns the original `ExecutionId`. Because the original execution belongs to the old batch, subsequent polling of `GetDashboardExecution` may observe `AutoPinStatus: "SUPERSEDED"`. In this case, call `GetDashboard` with `IncludeContent=true` to verify the version binding results.
//
// - If `QueryIds` is omitted, all queries declared in the target version are executed. If `QueryIds` is provided, only the specified queries (1 to 50, no duplicates) are executed.
//
// - This operation asynchronously returns an execution receipt (`ExecutionId`). Poll `GetDashboardExecution` (strictly read-only, including `AutoPinStatus`) until the status changes to `SUCCEEDED`, and then call `GetDashboardExecutionResult` to read the data.
//
// @param request - ExecuteDashboardQueriesRequest
//
// @return ExecuteDashboardQueriesResponse
func (client *Client) ExecuteDashboardQueries(request *ExecuteDashboardQueriesRequest) (_result *ExecuteDashboardQueriesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ExecuteDashboardQueriesResponse{}
	_body, _err := client.ExecuteDashboardQueriesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries agents visible to the current identity by name.
//
// Description:
//
// - You can retrieve agents created by yourself, agents visible within the current tenant, and official agents provided by the platform.
//
// @param request - GetAgentRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAgentResponse
func (client *Client) GetAgentWithOptions(request *GetAgentRequest, runtime *dara.RuntimeOptions) (_result *GetAgentResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAgent"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAgentResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries agents visible to the current identity by name.
//
// Description:
//
// - You can retrieve agents created by yourself, agents visible within the current tenant, and official agents provided by the platform.
//
// @param request - GetAgentRequest
//
// @return GetAgentResponse
func (client *Client) GetAgent(request *GetAgentRequest) (_result *GetAgentResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetAgentResponse{}
	_body, _err := client.GetAgentWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries session details such as the title, associated agent, and core timestamps based on the session ID.
//
// Description:
//
// For `Params.sessionId`, use the session ID returned by `CreateAgentSession` or `ListAgentSessions`. The business result is located in `JsonRpcResponse.result`, which is of type `any`. The fields within the object retain their actual casing.
//
// This operation provides a session summary and does not return the complete message history, pending interactions, or the final state of real-time turns. For history and disconnection recovery, use `LoadAgentSession`. For approvals and Q&A, read from the streaming notifications of `PromptAgentSession` or `LoadAgentSession`.
//
// @param tmpReq - GetAgentSessionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAgentSessionResponse
func (client *Client) GetAgentSessionWithOptions(tmpReq *GetAgentSessionRequest, runtime *dara.RuntimeOptions) (_result *GetAgentSessionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetAgentSessionShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Params) {
		request.ParamsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Params, dara.String("Params"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.Id) {
		query["Id"] = request.Id
	}

	if !dara.IsNil(request.Jsonrpc) {
		query["Jsonrpc"] = request.Jsonrpc
	}

	if !dara.IsNil(request.ParamsShrink) {
		query["Params"] = request.ParamsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAgentSession"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAgentSessionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries session details such as the title, associated agent, and core timestamps based on the session ID.
//
// Description:
//
// For `Params.sessionId`, use the session ID returned by `CreateAgentSession` or `ListAgentSessions`. The business result is located in `JsonRpcResponse.result`, which is of type `any`. The fields within the object retain their actual casing.
//
// This operation provides a session summary and does not return the complete message history, pending interactions, or the final state of real-time turns. For history and disconnection recovery, use `LoadAgentSession`. For approvals and Q&A, read from the streaming notifications of `PromptAgentSession` or `LoadAgentSession`.
//
// @param request - GetAgentSessionRequest
//
// @return GetAgentSessionResponse
func (client *Client) GetAgentSession(request *GetAgentSessionRequest) (_result *GetAgentSessionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetAgentSessionResponse{}
	_body, _err := client.GetAgentSessionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the model and thinking level configurations currently used by the session.
//
// Description:
//
// - Use the `sessionId` returned by CreateAgentSession to query the configurations. This operation does not send messages or replay session history.
//
// - Read the current model from `JsonRpcResponse.result.modelId`. To modify it, call SetAgentSessionModel.
//
// - The thinking level is an optional advanced configuration. The supported levels and current values are subject to the actual response of this operation, which may vary across different agents, models, and sessions.
//
// @param tmpReq - GetAgentSessionModelRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAgentSessionModelResponse
func (client *Client) GetAgentSessionModelWithOptions(tmpReq *GetAgentSessionModelRequest, runtime *dara.RuntimeOptions) (_result *GetAgentSessionModelResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetAgentSessionModelShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Params) {
		request.ParamsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Params, dara.String("Params"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.Id) {
		query["Id"] = request.Id
	}

	if !dara.IsNil(request.Jsonrpc) {
		query["Jsonrpc"] = request.Jsonrpc
	}

	if !dara.IsNil(request.ParamsShrink) {
		query["Params"] = request.ParamsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAgentSessionModel"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAgentSessionModelResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the model and thinking level configurations currently used by the session.
//
// Description:
//
// - Use the `sessionId` returned by CreateAgentSession to query the configurations. This operation does not send messages or replay session history.
//
// - Read the current model from `JsonRpcResponse.result.modelId`. To modify it, call SetAgentSessionModel.
//
// - The thinking level is an optional advanced configuration. The supported levels and current values are subject to the actual response of this operation, which may vary across different agents, models, and sessions.
//
// @param request - GetAgentSessionModelRequest
//
// @return GetAgentSessionModelResponse
func (client *Client) GetAgentSessionModel(request *GetAgentSessionModelRequest) (_result *GetAgentSessionModelResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetAgentSessionModelResponse{}
	_body, _err := client.GetAgentSessionModelWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the metadata or unified version content of a single dashboard.
//
// Description:
//
// - You can query by `DashboardId` or `Name`. Specify only one of these parameters. If `IncludeContent` is not specified or is set to `false`, only the lightweight `Dashboard` metadata is returned.
//
// - When `IncludeContent` is set to `true`, the response parameters are filtered based on the caller\\"s permissions:
//
//   - All authorized roles (`READ`, `EDIT`, and `OWNER`) return the server-compiled secure runtime `Content`, host configurations (`ViewMode`, `RefreshPolicy`, `RefreshIntervalSeconds`, `TimeZone`, `Filters`, `InsightSlots`, `HasUnpublishedChanges`, `PublishedVersion`, and `DataUpdateTime`), and the binding and pinned result references for each query.
//
//   - Only the `EDIT` and `OWNER` roles return edit-mode fields (`Source`, `FilterValues`, `CommitMessage`, `ChangeOrigin`, `RestoredFromVersion`, and `GmtCreate`, as well as `ConnectorId`, `Sql`, `Dialect`, and `ExecutionConfig` for each query). These fields are strictly excluded for the `READ` role, and `HasUnpublishedChanges` is always `false`.
//
// - Callers with only `READ` permissions can only read the `PublishedVersion`. A `403 Forbidden.Dashboard` error is uniformly returned for unpublished versions, unauthorized access, non-existent `Name` values, or when a non-published `DashboardVersion` is specified.
//
// - Data reading loop: When `ViewMode` is `SNAPSHOT`, the system preferentially calls `GetDashboardExecutionResult` by `Queries[].PinnedExecutionId` to read pinned data in pages. When `ViewMode` is `LIVE`, the reader switches filters, or the pinned results have expired, the system calls `ExecuteDashboardQueries` for asynchronous execution, polls `GetDashboardExecution` until the status is `SUCCEEDED`, and then calls `GetDashboardExecutionResult` to read the data.
//
// @param request - GetDashboardRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDashboardResponse
func (client *Client) GetDashboardWithOptions(request *GetDashboardRequest, runtime *dara.RuntimeOptions) (_result *GetDashboardResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DashboardId) {
		body["DashboardId"] = request.DashboardId
	}

	if !dara.IsNil(request.DashboardVersion) {
		body["DashboardVersion"] = request.DashboardVersion
	}

	if !dara.IsNil(request.IncludeContent) {
		body["IncludeContent"] = request.IncludeContent
	}

	if !dara.IsNil(request.Name) {
		body["Name"] = request.Name
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDashboard"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDashboardResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the metadata or unified version content of a single dashboard.
//
// Description:
//
// - You can query by `DashboardId` or `Name`. Specify only one of these parameters. If `IncludeContent` is not specified or is set to `false`, only the lightweight `Dashboard` metadata is returned.
//
// - When `IncludeContent` is set to `true`, the response parameters are filtered based on the caller\\"s permissions:
//
//   - All authorized roles (`READ`, `EDIT`, and `OWNER`) return the server-compiled secure runtime `Content`, host configurations (`ViewMode`, `RefreshPolicy`, `RefreshIntervalSeconds`, `TimeZone`, `Filters`, `InsightSlots`, `HasUnpublishedChanges`, `PublishedVersion`, and `DataUpdateTime`), and the binding and pinned result references for each query.
//
//   - Only the `EDIT` and `OWNER` roles return edit-mode fields (`Source`, `FilterValues`, `CommitMessage`, `ChangeOrigin`, `RestoredFromVersion`, and `GmtCreate`, as well as `ConnectorId`, `Sql`, `Dialect`, and `ExecutionConfig` for each query). These fields are strictly excluded for the `READ` role, and `HasUnpublishedChanges` is always `false`.
//
// - Callers with only `READ` permissions can only read the `PublishedVersion`. A `403 Forbidden.Dashboard` error is uniformly returned for unpublished versions, unauthorized access, non-existent `Name` values, or when a non-published `DashboardVersion` is specified.
//
// - Data reading loop: When `ViewMode` is `SNAPSHOT`, the system preferentially calls `GetDashboardExecutionResult` by `Queries[].PinnedExecutionId` to read pinned data in pages. When `ViewMode` is `LIVE`, the reader switches filters, or the pinned results have expired, the system calls `ExecuteDashboardQueries` for asynchronous execution, polls `GetDashboardExecution` until the status is `SUCCEEDED`, and then calls `GetDashboardExecutionResult` to read the data.
//
// @param request - GetDashboardRequest
//
// @return GetDashboardResponse
func (client *Client) GetDashboard(request *GetDashboardRequest) (_result *GetDashboardResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetDashboardResponse{}
	_body, _err := client.GetDashboardWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the latest status and diagnostic information of a single dashboard query execution.
//
// Description:
//
// - This is a strictly read-only API operation that does not trigger any write or retroactive pinning operations.
//
// - Users with `OWNER` or `EDIT` permissions can query the query executions under the dashboard. Users with `READ` permissions can only query the execution records initiated by themselves in the current `PublishedVersion`.
//
// - `Status` state machine:
//
//   - Non-terminal states: `QUEUED` (queued) and `RUNNING` (executing or writing results). The caller can continue polling.
//
//   - Terminal states: `SUCCEEDED` (execution succeeded, and you can call `GetDashboardExecutionResult` to read the results), `FAILED` (execution failed, see `Error` for details), `CANCELLED` (cancelled), and `EXPIRED` (the execution deadline `DeadlineAt` is exceeded, and you must call `ExecuteDashboardQueries` again).
//
// - When the execution is initiated by `ExecuteDashboardQueries(AutoPin=true)`, `AutoPinStatus` is additionally returned: `PENDING` (waiting for the entire batch to complete pinning), `PINNED` (the current batch is pinned), `SUPERSEDED` (overwritten by a newer batch), and `FAILED` (failures or timeouts exist in the batch, or pinning validation fails).
//
// - The `Error` object is returned only in non-success terminal states or when a failure occurs. You can use `Error.Retryable` to determine whether a retry is recommended.
//
// @param request - GetDashboardExecutionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDashboardExecutionResponse
func (client *Client) GetDashboardExecutionWithOptions(request *GetDashboardExecutionRequest, runtime *dara.RuntimeOptions) (_result *GetDashboardExecutionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DashboardId) {
		body["DashboardId"] = request.DashboardId
	}

	if !dara.IsNil(request.ExecutionId) {
		body["ExecutionId"] = request.ExecutionId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDashboardExecution"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDashboardExecutionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the latest status and diagnostic information of a single dashboard query execution.
//
// Description:
//
// - This is a strictly read-only API operation that does not trigger any write or retroactive pinning operations.
//
// - Users with `OWNER` or `EDIT` permissions can query the query executions under the dashboard. Users with `READ` permissions can only query the execution records initiated by themselves in the current `PublishedVersion`.
//
// - `Status` state machine:
//
//   - Non-terminal states: `QUEUED` (queued) and `RUNNING` (executing or writing results). The caller can continue polling.
//
//   - Terminal states: `SUCCEEDED` (execution succeeded, and you can call `GetDashboardExecutionResult` to read the results), `FAILED` (execution failed, see `Error` for details), `CANCELLED` (cancelled), and `EXPIRED` (the execution deadline `DeadlineAt` is exceeded, and you must call `ExecuteDashboardQueries` again).
//
// - When the execution is initiated by `ExecuteDashboardQueries(AutoPin=true)`, `AutoPinStatus` is additionally returned: `PENDING` (waiting for the entire batch to complete pinning), `PINNED` (the current batch is pinned), `SUPERSEDED` (overwritten by a newer batch), and `FAILED` (failures or timeouts exist in the batch, or pinning validation fails).
//
// - The `Error` object is returned only in non-success terminal states or when a failure occurs. You can use `Error.Retryable` to determine whether a retry is recommended.
//
// @param request - GetDashboardExecutionRequest
//
// @return GetDashboardExecutionResponse
func (client *Client) GetDashboardExecution(request *GetDashboardExecutionRequest) (_result *GetDashboardExecutionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetDashboardExecutionResponse{}
	_body, _err := client.GetDashboardExecutionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves paginated tabular result data for a dashboard query execution.
//
// Description:
//
// - Permission rules:
//
//   - Callers with only `READ` permissions can read the execution results pinned to the current published version (`PinnedExecutionId`), as well as the real-time or filter-switching query results they initiated in the current published version. Querying other execution IDs returns `404 Execution.NotFound`.
//
//   - Callers with `OWNER` or `EDIT` permissions can read published results and successful trial run results that are not yet pinned.
//
// - Only execution results with a status of `SUCCEEDED` are readable. If the execution is not finished, `409 Execution.NotFinished` is returned. If the result has expired, `409 Execution.ResultExpired` is returned.
//
// - `Rows` is a JSON string representing a two-dimensional array. The elements in each row correspond one-to-one with the column order in `Columns`. Cell types can be string, number, boolean, or `null`. `DECIMAL` values are uniformly output as strings, and `DATETIME` values are uniformly output in ISO 8601 UTC format.
//
// - Use `NextToken` (an opaque pagination token returned by the server) and `MaxResults` (1 to 500 rows per page, default 100) for pagination. Do not pass `NextToken` for the first page query. When there are no more rows, `NextToken` is empty or not returned.
//
// @param request - GetDashboardExecutionResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDashboardExecutionResultResponse
func (client *Client) GetDashboardExecutionResultWithOptions(request *GetDashboardExecutionResultRequest, runtime *dara.RuntimeOptions) (_result *GetDashboardExecutionResultResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DashboardId) {
		body["DashboardId"] = request.DashboardId
	}

	if !dara.IsNil(request.ExecutionId) {
		body["ExecutionId"] = request.ExecutionId
	}

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDashboardExecutionResult"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDashboardExecutionResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves paginated tabular result data for a dashboard query execution.
//
// Description:
//
// - Permission rules:
//
//   - Callers with only `READ` permissions can read the execution results pinned to the current published version (`PinnedExecutionId`), as well as the real-time or filter-switching query results they initiated in the current published version. Querying other execution IDs returns `404 Execution.NotFound`.
//
//   - Callers with `OWNER` or `EDIT` permissions can read published results and successful trial run results that are not yet pinned.
//
// - Only execution results with a status of `SUCCEEDED` are readable. If the execution is not finished, `409 Execution.NotFinished` is returned. If the result has expired, `409 Execution.ResultExpired` is returned.
//
// - `Rows` is a JSON string representing a two-dimensional array. The elements in each row correspond one-to-one with the column order in `Columns`. Cell types can be string, number, boolean, or `null`. `DECIMAL` values are uniformly output as strings, and `DATETIME` values are uniformly output in ISO 8601 UTC format.
//
// - Use `NextToken` (an opaque pagination token returned by the server) and `MaxResults` (1 to 500 rows per page, default 100) for pagination. Do not pass `NextToken` for the first page query. When there are no more rows, `NextToken` is empty or not returned.
//
// @param request - GetDashboardExecutionResultRequest
//
// @return GetDashboardExecutionResultResponse
func (client *Client) GetDashboardExecutionResult(request *GetDashboardExecutionResultRequest) (_result *GetDashboardExecutionResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetDashboardExecutionResultResponse{}
	_body, _err := client.GetDashboardExecutionResultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the skills visible to the current caller by name.
//
// Description:
//
// - Query target:
//
//   - Queries by `Name`. Querying by `SkillId` is not supported.
//
//   - Preferentially returns the skill with the same name that is visible to the caller in the current tenant. If no visible record is found, queries the official skill with the same name.
//
//   - Returns the current skill if `SkillVersion` is omitted. This parameter is omitted by default.
//
// - Download URL:
//
//   - `Network` supports `public` and `internal`. If omitted, no download URL is generated.
//
//   - If the skill has an accessible artifact, returns a temporary `DownloadUrl` and the corresponding `DownloadUrlNetwork`.
//
//   - If the artifact does not exist, is inaccessible, or the URL generation fails, the skill query can still succeed, but the download URL-related fields may not be returned.
//
//   - The original `bundleUrl` used during creation is not saved and is not returned by this operation.
//
// @param request - GetSkillRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSkillResponse
func (client *Client) GetSkillWithOptions(request *GetSkillRequest, runtime *dara.RuntimeOptions) (_result *GetSkillResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.Network) {
		query["Network"] = request.Network
	}

	if !dara.IsNil(request.SkillVersion) {
		query["SkillVersion"] = request.SkillVersion
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSkill"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSkillResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the skills visible to the current caller by name.
//
// Description:
//
// - Query target:
//
//   - Queries by `Name`. Querying by `SkillId` is not supported.
//
//   - Preferentially returns the skill with the same name that is visible to the caller in the current tenant. If no visible record is found, queries the official skill with the same name.
//
//   - Returns the current skill if `SkillVersion` is omitted. This parameter is omitted by default.
//
// - Download URL:
//
//   - `Network` supports `public` and `internal`. If omitted, no download URL is generated.
//
//   - If the skill has an accessible artifact, returns a temporary `DownloadUrl` and the corresponding `DownloadUrlNetwork`.
//
//   - If the artifact does not exist, is inaccessible, or the URL generation fails, the skill query can still succeed, but the download URL-related fields may not be returned.
//
//   - The original `bundleUrl` used during creation is not saved and is not returned by this operation.
//
// @param request - GetSkillRequest
//
// @return GetSkillResponse
func (client *Client) GetSkill(request *GetSkillRequest) (_result *GetSkillResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetSkillResponse{}
	_body, _err := client.GetSkillWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the metadata of a transit file, such as the upload status, file size, and expiration time, and retrieves a temporary download URL on demand.
//
// Description:
//
// - Specify at least one of TransitId and FilePath. If both are provided, TransitId takes precedence.
//
// - Use the TransitId returned by CreateTransitUploadPolicy. TransitId is a temporary capability identifier in the file upload process. Do not forward it to unrelated users.
//
// - FilePath is the opaque object path returned by CreateTransitUploadPolicy. Callers must use it as is. Do not parse, modify, or concatenate it.
//
// - When you query by FilePath, an error is returned if the record does not exist or is inaccessible to the current caller.
//
// - ExpireMs specifies the validity period of the download URL in milliseconds. The default value is 900000, which indicates 15 minutes. The validity period is rounded down to the nearest second. For example, 1500 milliseconds takes effect as 1 second.
//
// - ExpireAt is the expiration time of the transit record, not the expiration time of the download URL. Querying, generating a download URL, and confirming the upload do not extend the validity period of the record.
//
// @param request - GetTransitMetaRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetTransitMetaResponse
func (client *Client) GetTransitMetaWithOptions(request *GetTransitMetaRequest, runtime *dara.RuntimeOptions) (_result *GetTransitMetaResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ExpireMs) {
		query["ExpireMs"] = request.ExpireMs
	}

	if !dara.IsNil(request.FilePath) {
		query["FilePath"] = request.FilePath
	}

	if !dara.IsNil(request.Network) {
		query["Network"] = request.Network
	}

	if !dara.IsNil(request.TransitId) {
		query["TransitId"] = request.TransitId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetTransitMeta"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetTransitMetaResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the metadata of a transit file, such as the upload status, file size, and expiration time, and retrieves a temporary download URL on demand.
//
// Description:
//
// - Specify at least one of TransitId and FilePath. If both are provided, TransitId takes precedence.
//
// - Use the TransitId returned by CreateTransitUploadPolicy. TransitId is a temporary capability identifier in the file upload process. Do not forward it to unrelated users.
//
// - FilePath is the opaque object path returned by CreateTransitUploadPolicy. Callers must use it as is. Do not parse, modify, or concatenate it.
//
// - When you query by FilePath, an error is returned if the record does not exist or is inaccessible to the current caller.
//
// - ExpireMs specifies the validity period of the download URL in milliseconds. The default value is 900000, which indicates 15 minutes. The validity period is rounded down to the nearest second. For example, 1500 milliseconds takes effect as 1 second.
//
// - ExpireAt is the expiration time of the transit record, not the expiration time of the download URL. Querying, generating a download URL, and confirming the upload do not extend the validity period of the record.
//
// @param request - GetTransitMetaRequest
//
// @return GetTransitMetaResponse
func (client *Client) GetTransitMeta(request *GetTransitMetaRequest) (_result *GetTransitMetaResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetTransitMetaResponse{}
	_body, _err := client.GetTransitMetaWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the global workflow configuration.
//
// Description:
//
// Queries the global workflow configuration for a tenant and region. The content is sensitive information. In addition to the permissions required for this operation, the ada:DownloadFile permission is also required.
//
// @param request - GetWorkflowGlobalEnvRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetWorkflowGlobalEnvResponse
func (client *Client) GetWorkflowGlobalEnvWithOptions(request *GetWorkflowGlobalEnvRequest, runtime *dara.RuntimeOptions) (_result *GetWorkflowGlobalEnvResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	req := &openapiutil.OpenApiRequest{}
	params := &openapiutil.Params{
		Action:      dara.String("GetWorkflowGlobalEnv"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetWorkflowGlobalEnvResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the global workflow configuration.
//
// Description:
//
// Queries the global workflow configuration for a tenant and region. The content is sensitive information. In addition to the permissions required for this operation, the ada:DownloadFile permission is also required.
//
// @param request - GetWorkflowGlobalEnvRequest
//
// @return GetWorkflowGlobalEnvResponse
func (client *Client) GetWorkflowGlobalEnv(request *GetWorkflowGlobalEnvRequest) (_result *GetWorkflowGlobalEnvResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetWorkflowGlobalEnvResponse{}
	_body, _err := client.GetWorkflowGlobalEnvWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the session summary by paging for the caller to select or resume existing sessions.
//
// Description:
//
// You can filter sessions by agent name. Omit Params.NextToken on the first page. When querying subsequent pages, keep the filter conditions and page size unchanged, and pass the JsonRpcResponse.Result.NextToken returned from the previous page as is to Params.NextToken. Pagination ends when the token is not returned or is empty.
//
// The list returns session summaries such as session ID, title, and time, but does not provide the final state of turn execution. After selecting a session, you can use GetAgentSession to query details or LoadAgentSession to load history.
//
// Params in the request, and JsonRpcResponse and Result in the response are explicit objects. The pagination field MaxResults is of type integer<int32>, and NextToken is of type string. SessionList retains the any type. For session summary fields, see the supplementary description.
//
// @param tmpReq - ListAgentSessionsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAgentSessionsResponse
func (client *Client) ListAgentSessionsWithOptions(tmpReq *ListAgentSessionsRequest, runtime *dara.RuntimeOptions) (_result *ListAgentSessionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListAgentSessionsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Params) {
		request.ParamsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Params, dara.String("Params"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Id) {
		body["Id"] = request.Id
	}

	if !dara.IsNil(request.Jsonrpc) {
		body["Jsonrpc"] = request.Jsonrpc
	}

	if !dara.IsNil(request.ParamsShrink) {
		body["Params"] = request.ParamsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAgentSessions"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAgentSessionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the session summary by paging for the caller to select or resume existing sessions.
//
// Description:
//
// You can filter sessions by agent name. Omit Params.NextToken on the first page. When querying subsequent pages, keep the filter conditions and page size unchanged, and pass the JsonRpcResponse.Result.NextToken returned from the previous page as is to Params.NextToken. Pagination ends when the token is not returned or is empty.
//
// The list returns session summaries such as session ID, title, and time, but does not provide the final state of turn execution. After selecting a session, you can use GetAgentSession to query details or LoadAgentSession to load history.
//
// Params in the request, and JsonRpcResponse and Result in the response are explicit objects. The pagination field MaxResults is of type integer<int32>, and NextToken is of type string. SessionList retains the any type. For session summary fields, see the supplementary description.
//
// @param request - ListAgentSessionsRequest
//
// @return ListAgentSessionsResponse
func (client *Client) ListAgentSessions(request *ListAgentSessionsRequest) (_result *ListAgentSessionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListAgentSessionsResponse{}
	_body, _err := client.ListAgentSessionsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the agents visible to the current identity by using paging.
//
// Description:
//
// - By default, the API returns the official agents provided by the platform and the tenant agents visible to the current identity.
//
// - If Scope is set to SYSTEM, only official agents are queried. If Scope is set to CUSTOM, only custom agents are queried.
//
// - Supports both cursor-based pagination and page number-based pagination. When using cursor-based pagination, pass the NextToken value exactly as returned in the next request, and keep the calling identity, filter conditions, and MaxResults unchanged.
//
// @param request - ListAgentsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAgentsResponse
func (client *Client) ListAgentsWithOptions(request *ListAgentsRequest, runtime *dara.RuntimeOptions) (_result *ListAgentsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CreatorId) {
		query["CreatorId"] = request.CreatorId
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

	if !dara.IsNil(request.Q) {
		query["Q"] = request.Q
	}

	if !dara.IsNil(request.RequiredRuntime) {
		query["RequiredRuntime"] = request.RequiredRuntime
	}

	if !dara.IsNil(request.Scope) {
		query["Scope"] = request.Scope
	}

	if !dara.IsNil(request.Visibility) {
		query["Visibility"] = request.Visibility
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAgents"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAgentsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the agents visible to the current identity by using paging.
//
// Description:
//
// - By default, the API returns the official agents provided by the platform and the tenant agents visible to the current identity.
//
// - If Scope is set to SYSTEM, only official agents are queried. If Scope is set to CUSTOM, only custom agents are queried.
//
// - Supports both cursor-based pagination and page number-based pagination. When using cursor-based pagination, pass the NextToken value exactly as returned in the next request, and keep the calling identity, filter conditions, and MaxResults unchanged.
//
// @param request - ListAgentsRequest
//
// @return ListAgentsResponse
func (client *Client) ListAgents(request *ListAgentsRequest) (_result *ListAgentsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListAgentsResponse{}
	_body, _err := client.ListAgentsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of historical versions of a dashboard by using paging.
//
// Description:
//
// - Only callers with `OWNER` or `EDIT` permissions can query the version history. Callers with `READ` or no permissions will receive a `403 Forbidden.Dashboard` error.
//
// - Versions are returned in descending order of version number, with the latest version first.
//
// - Cursor-based pagination is used. If the response returns a non-empty `NextToken`, use it as the `NextToken` in the next request to retrieve more results. If no more results are available, `NextToken` is empty or not returned.
//
// @param request - ListDashboardVersionsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDashboardVersionsResponse
func (client *Client) ListDashboardVersionsWithOptions(request *ListDashboardVersionsRequest, runtime *dara.RuntimeOptions) (_result *ListDashboardVersionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DashboardId) {
		body["DashboardId"] = request.DashboardId
	}

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDashboardVersions"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDashboardVersionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of historical versions of a dashboard by using paging.
//
// Description:
//
// - Only callers with `OWNER` or `EDIT` permissions can query the version history. Callers with `READ` or no permissions will receive a `403 Forbidden.Dashboard` error.
//
// - Versions are returned in descending order of version number, with the latest version first.
//
// - Cursor-based pagination is used. If the response returns a non-empty `NextToken`, use it as the `NextToken` in the next request to retrieve more results. If no more results are available, `NextToken` is empty or not returned.
//
// @param request - ListDashboardVersionsRequest
//
// @return ListDashboardVersionsResponse
func (client *Client) ListDashboardVersions(request *ListDashboardVersionsRequest) (_result *ListDashboardVersionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListDashboardVersionsResponse{}
	_body, _err := client.ListDashboardVersionsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists the dashboards accessible to the current caller by using paging.
//
// Description:
//
// - Returns only the dashboards that the caller has permission to access. Dashboards with OWNER or EDIT permissions are visible. Dashboards with only READ permission are visible only if at least one version has been published.
//
// - Supports exact match by name, substring match by keyword on the display title (or the URL name if no title is set), and sorting by update time or creation time.
//
// - Uses cursor-based pagination. If the response returns a non-empty NextToken, pass it as the NextToken in the next request to retrieve the next page. If no more results are available, NextToken is empty or not returned.
//
// @param request - ListDashboardsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDashboardsResponse
func (client *Client) ListDashboardsWithOptions(request *ListDashboardsRequest, runtime *dara.RuntimeOptions) (_result *ListDashboardsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Keyword) {
		body["Keyword"] = request.Keyword
	}

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.Name) {
		body["Name"] = request.Name
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.SortBy) {
		body["SortBy"] = request.SortBy
	}

	if !dara.IsNil(request.SortOrder) {
		body["SortOrder"] = request.SortOrder
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDashboards"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDashboardsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists the dashboards accessible to the current caller by using paging.
//
// Description:
//
// - Returns only the dashboards that the caller has permission to access. Dashboards with OWNER or EDIT permissions are visible. Dashboards with only READ permission are visible only if at least one version has been published.
//
// - Supports exact match by name, substring match by keyword on the display title (or the URL name if no title is set), and sorting by update time or creation time.
//
// - Uses cursor-based pagination. If the response returns a non-empty NextToken, pass it as the NextToken in the next request to retrieve the next page. If no more results are available, NextToken is empty or not returned.
//
// @param request - ListDashboardsRequest
//
// @return ListDashboardsResponse
func (client *Client) ListDashboards(request *ListDashboardsRequest) (_result *ListDashboardsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListDashboardsResponse{}
	_body, _err := client.ListDashboardsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the text models visible to the current caller for selection when setting a session model.
//
// Description:
//
// - For text sessions, pass `ModelType=text` and use `MaxResults` and `NextToken` for paging. Obtain the model identifier from `Models[].Id` and pass it as `Params.modelId` to SetAgentSessionModel.
//
// - Visibility in the model catalog does not mean the target session supports the model. After setting the model, refer to the return value of SetAgentSessionModel or the query result of GetAgentSessionModel.
//
// - `ThinkingLevels` and `ThinkingLevel` are used for optional thinking level configurations and do not affect the integration flow for selecting a model only.
//
// @param request - ListModelsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListModelsResponse
func (client *Client) ListModelsWithOptions(request *ListModelsRequest, runtime *dara.RuntimeOptions) (_result *ListModelsResponse, _err error) {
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

	if !dara.IsNil(request.ModelType) {
		query["ModelType"] = request.ModelType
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

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListModels"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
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
// Queries the text models visible to the current caller for selection when setting a session model.
//
// Description:
//
// - For text sessions, pass `ModelType=text` and use `MaxResults` and `NextToken` for paging. Obtain the model identifier from `Models[].Id` and pass it as `Params.modelId` to SetAgentSessionModel.
//
// - Visibility in the model catalog does not mean the target session supports the model. After setting the model, refer to the return value of SetAgentSessionModel or the query result of GetAgentSessionModel.
//
// - `ThinkingLevels` and `ThinkingLevel` are used for optional thinking level configurations and do not affect the integration flow for selecting a model only.
//
// @param request - ListModelsRequest
//
// @return ListModelsResponse
func (client *Client) ListModels(request *ListModelsRequest) (_result *ListModelsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListModelsResponse{}
	_body, _err := client.ListModelsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a paging query for skills visible to the current invoker.
//
// Description:
//
// - Query and filter:
//
//   - `Scope=SYSTEM` queries only official skills, and `Scope=CUSTOM` queries only custom skills. If omitted, both are queried.
//
//   - Custom skills with `user` visibility are visible only to the creator, while skills with `tenant` visibility are visible to the current tenant.
//
//   - Supports filtering by `CreatorId`, `Q`, and `Visibility`. `Q` performs a fuzzy match on the skill name or description.
//
//   - Results are sorted by update time in descending order by default.
//
// - Pagination:
//
//   - Cursor-based pagination uses `MaxResults` and `NextToken`. Do not pass `NextToken` for the first query. For subsequent pages, use the token from the previous response. When using `NextToken` for subsequent pages, `CreatorId`, `Q`, `Visibility`, `Scope`, and `MaxResults` must remain the same as the previous page. If you modify the query conditions, you must restart the query from the first page.
//
//   - Page number-based pagination uses `PageNumber` and `PageSize`. If `MaxResults` is explicitly passed, cursor-based pagination takes precedence. If `NextToken` is passed, `PageNumber` is ignored.
//
// - Returned content:
//
//   - This operation returns only skill summaries and does not generate bundle download URLs. To obtain a download URL, call `GetSkill` and specify `Network`.
//
// @param request - ListSkillsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListSkillsResponse
func (client *Client) ListSkillsWithOptions(request *ListSkillsRequest, runtime *dara.RuntimeOptions) (_result *ListSkillsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CreatorId) {
		query["CreatorId"] = request.CreatorId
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

	if !dara.IsNil(request.Q) {
		query["Q"] = request.Q
	}

	if !dara.IsNil(request.Scope) {
		query["Scope"] = request.Scope
	}

	if !dara.IsNil(request.Visibility) {
		query["Visibility"] = request.Visibility
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListSkills"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListSkillsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paging query for skills visible to the current invoker.
//
// Description:
//
// - Query and filter:
//
//   - `Scope=SYSTEM` queries only official skills, and `Scope=CUSTOM` queries only custom skills. If omitted, both are queried.
//
//   - Custom skills with `user` visibility are visible only to the creator, while skills with `tenant` visibility are visible to the current tenant.
//
//   - Supports filtering by `CreatorId`, `Q`, and `Visibility`. `Q` performs a fuzzy match on the skill name or description.
//
//   - Results are sorted by update time in descending order by default.
//
// - Pagination:
//
//   - Cursor-based pagination uses `MaxResults` and `NextToken`. Do not pass `NextToken` for the first query. For subsequent pages, use the token from the previous response. When using `NextToken` for subsequent pages, `CreatorId`, `Q`, `Visibility`, `Scope`, and `MaxResults` must remain the same as the previous page. If you modify the query conditions, you must restart the query from the first page.
//
//   - Page number-based pagination uses `PageNumber` and `PageSize`. If `MaxResults` is explicitly passed, cursor-based pagination takes precedence. If `NextToken` is passed, `PageNumber` is ignored.
//
// - Returned content:
//
//   - This operation returns only skill summaries and does not generate bundle download URLs. To obtain a download URL, call `GetSkill` and specify `Network`.
//
// @param request - ListSkillsRequest
//
// @return ListSkillsResponse
func (client *Client) ListSkills(request *ListSkillsRequest) (_result *ListSkillsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListSkillsResponse{}
	_body, _err := client.ListSkillsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Loads session history, receives subsequent output, or resumes Server-Sent Events (SSE) from a saved read position.
//
// Description:
//
// - A standard load requires only the session ID. It returns the configuration, history, and output to be continuously received. The response is SSE, not a standard JSON message list.
//
// - When resuming from a stream interruption, pass back the actually received cursor, event epoch, and turn ID. History and incremental data may be returned simultaneously. Existing pages should be rebuilt or deduplicated based on the confirmed cursor. Do not directly append all returned data.
//
// - During the load process, you may receive pending approvals or questions again. Use the interaction notification that is still valid for this session to call ReplyAgentSession.
//
// - For an idle session, `stopReason=end_turn` may only indicate the end of the current load. It cannot be used to determine the success of a previously interrupted turn. You must associate it with the actual desired state of the target turn. If it cannot be determined, keep the result for verification.
//
// @param tmpReq - LoadAgentSessionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return LoadAgentSessionResponse
func (client *Client) LoadAgentSessionWithSSE(tmpReq *LoadAgentSessionRequest, runtime *dara.RuntimeOptions, _yield chan *LoadAgentSessionResponse, _yieldErr chan error) {
	defer close(_yield)
	client.loadAgentSessionWithSSE_opYieldFunc(_yield, _yieldErr, tmpReq, runtime)
	return
}

// Summary:
//
// Loads session history, receives subsequent output, or resumes Server-Sent Events (SSE) from a saved read position.
//
// Description:
//
// - A standard load requires only the session ID. It returns the configuration, history, and output to be continuously received. The response is SSE, not a standard JSON message list.
//
// - When resuming from a stream interruption, pass back the actually received cursor, event epoch, and turn ID. History and incremental data may be returned simultaneously. Existing pages should be rebuilt or deduplicated based on the confirmed cursor. Do not directly append all returned data.
//
// - During the load process, you may receive pending approvals or questions again. Use the interaction notification that is still valid for this session to call ReplyAgentSession.
//
// - For an idle session, `stopReason=end_turn` may only indicate the end of the current load. It cannot be used to determine the success of a previously interrupted turn. You must associate it with the actual desired state of the target turn. If it cannot be determined, keep the result for verification.
//
// @param tmpReq - LoadAgentSessionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return LoadAgentSessionResponse
func (client *Client) LoadAgentSessionWithOptions(tmpReq *LoadAgentSessionRequest, runtime *dara.RuntimeOptions) (_result *LoadAgentSessionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &LoadAgentSessionShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Params) {
		request.ParamsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Params, dara.String("Params"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Id) {
		body["Id"] = request.Id
	}

	if !dara.IsNil(request.Jsonrpc) {
		body["Jsonrpc"] = request.Jsonrpc
	}

	if !dara.IsNil(request.ParamsShrink) {
		body["Params"] = request.ParamsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("LoadAgentSession"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &LoadAgentSessionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Loads session history, receives subsequent output, or resumes Server-Sent Events (SSE) from a saved read position.
//
// Description:
//
// - A standard load requires only the session ID. It returns the configuration, history, and output to be continuously received. The response is SSE, not a standard JSON message list.
//
// - When resuming from a stream interruption, pass back the actually received cursor, event epoch, and turn ID. History and incremental data may be returned simultaneously. Existing pages should be rebuilt or deduplicated based on the confirmed cursor. Do not directly append all returned data.
//
// - During the load process, you may receive pending approvals or questions again. Use the interaction notification that is still valid for this session to call ReplyAgentSession.
//
// - For an idle session, `stopReason=end_turn` may only indicate the end of the current load. It cannot be used to determine the success of a previously interrupted turn. You must associate it with the actual desired state of the target turn. If it cannot be determined, keep the result for verification.
//
// @param request - LoadAgentSessionRequest
//
// @return LoadAgentSessionResponse
func (client *Client) LoadAgentSession(request *LoadAgentSessionRequest) (_result *LoadAgentSessionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &LoadAgentSessionResponse{}
	_body, _err := client.LoadAgentSessionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Sends text to an existing session and continuously receives agent output over Server-Sent Events (SSE).
//
// Description:
//
// - Pass the session ID returned by CreateAgentSession to Params.sessionId and place the user text in Params.prompt.
//
// - When an execution or pending interaction is already in progress, the default call path rejects new prompts. After receiving an approval or Q&A notification, submit your choice or answer through ReplyAgentSession before continuing to read the original stream.
//
// - A connection interruption does not cancel the execution. If the result is unknown, call LoadAgentSession to resume reading. Submitting duplicate prompts may generate new messages, and duplicate Id values are not deduplicated.
//
// @param tmpReq - PromptAgentSessionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return PromptAgentSessionResponse
func (client *Client) PromptAgentSessionWithSSE(tmpReq *PromptAgentSessionRequest, runtime *dara.RuntimeOptions, _yield chan *PromptAgentSessionResponse, _yieldErr chan error) {
	defer close(_yield)
	client.promptAgentSessionWithSSE_opYieldFunc(_yield, _yieldErr, tmpReq, runtime)
	return
}

// Summary:
//
// Sends text to an existing session and continuously receives agent output over Server-Sent Events (SSE).
//
// Description:
//
// - Pass the session ID returned by CreateAgentSession to Params.sessionId and place the user text in Params.prompt.
//
// - When an execution or pending interaction is already in progress, the default call path rejects new prompts. After receiving an approval or Q&A notification, submit your choice or answer through ReplyAgentSession before continuing to read the original stream.
//
// - A connection interruption does not cancel the execution. If the result is unknown, call LoadAgentSession to resume reading. Submitting duplicate prompts may generate new messages, and duplicate Id values are not deduplicated.
//
// @param tmpReq - PromptAgentSessionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return PromptAgentSessionResponse
func (client *Client) PromptAgentSessionWithOptions(tmpReq *PromptAgentSessionRequest, runtime *dara.RuntimeOptions) (_result *PromptAgentSessionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &PromptAgentSessionShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Params) {
		request.ParamsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Params, dara.String("Params"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Id) {
		body["Id"] = request.Id
	}

	if !dara.IsNil(request.Jsonrpc) {
		body["Jsonrpc"] = request.Jsonrpc
	}

	if !dara.IsNil(request.ParamsShrink) {
		body["Params"] = request.ParamsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("PromptAgentSession"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &PromptAgentSessionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sends text to an existing session and continuously receives agent output over Server-Sent Events (SSE).
//
// Description:
//
// - Pass the session ID returned by CreateAgentSession to Params.sessionId and place the user text in Params.prompt.
//
// - When an execution or pending interaction is already in progress, the default call path rejects new prompts. After receiving an approval or Q&A notification, submit your choice or answer through ReplyAgentSession before continuing to read the original stream.
//
// - A connection interruption does not cancel the execution. If the result is unknown, call LoadAgentSession to resume reading. Submitting duplicate prompts may generate new messages, and duplicate Id values are not deduplicated.
//
// @param request - PromptAgentSessionRequest
//
// @return PromptAgentSessionResponse
func (client *Client) PromptAgentSession(request *PromptAgentSessionRequest) (_result *PromptAgentSessionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &PromptAgentSessionResponse{}
	_body, _err := client.PromptAgentSessionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Publishes a specified version of a dashboard as an externally visible version.
//
// Description:
//
// - Requires `OWNER` or `EDIT` permissions. Returns `403 Forbidden.Dashboard` if you lack the required permissions.
//
// - When the target version is in snapshot pattern (`viewMode: "snapshot"`), all queries in the version must have been executed by using `ExecuteDashboardQueries` (Settings `AutoPin=true`) to automatically pin valid results. The results must meet the output contract and budget limits. Returns `409 Dashboard.ResultsNotPinned` if any query lacks pinned valid results. Returns `400 InvalidParameter` if the pinned results do not meet the output contract or budget limits. The real-time mode (`viewMode: "live"`) does not require pre-pinned query results.
//
// - Blank HTML dashboards that contain no valid display content and no query definitions cannot be published externally. The invoke returns `409 Conflict`.
//
// - Uses `ExpectedRevision` for optimistic concurrent control. Returns `409 Conflict.ResourceVersion` if the dashboard has been modified by another request.
//
// - After the version is published, callers with only `READ` permissions can retrieve the published version and its compiled runtime content by calling `GetDashboard` (Settings `IncludeContent=true`).
//
// @param request - PublishDashboardVersionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return PublishDashboardVersionResponse
func (client *Client) PublishDashboardVersionWithOptions(request *PublishDashboardVersionRequest, runtime *dara.RuntimeOptions) (_result *PublishDashboardVersionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DashboardId) {
		body["DashboardId"] = request.DashboardId
	}

	if !dara.IsNil(request.DashboardVersion) {
		body["DashboardVersion"] = request.DashboardVersion
	}

	if !dara.IsNil(request.ExpectedRevision) {
		body["ExpectedRevision"] = request.ExpectedRevision
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("PublishDashboardVersion"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &PublishDashboardVersionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Publishes a specified version of a dashboard as an externally visible version.
//
// Description:
//
// - Requires `OWNER` or `EDIT` permissions. Returns `403 Forbidden.Dashboard` if you lack the required permissions.
//
// - When the target version is in snapshot pattern (`viewMode: "snapshot"`), all queries in the version must have been executed by using `ExecuteDashboardQueries` (Settings `AutoPin=true`) to automatically pin valid results. The results must meet the output contract and budget limits. Returns `409 Dashboard.ResultsNotPinned` if any query lacks pinned valid results. Returns `400 InvalidParameter` if the pinned results do not meet the output contract or budget limits. The real-time mode (`viewMode: "live"`) does not require pre-pinned query results.
//
// - Blank HTML dashboards that contain no valid display content and no query definitions cannot be published externally. The invoke returns `409 Conflict`.
//
// - Uses `ExpectedRevision` for optimistic concurrent control. Returns `409 Conflict.ResourceVersion` if the dashboard has been modified by another request.
//
// - After the version is published, callers with only `READ` permissions can retrieve the published version and its compiled runtime content by calling `GetDashboard` (Settings `IncludeContent=true`).
//
// @param request - PublishDashboardVersionRequest
//
// @return PublishDashboardVersionResponse
func (client *Client) PublishDashboardVersion(request *PublishDashboardVersionRequest) (_result *PublishDashboardVersionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &PublishDashboardVersionResponse{}
	_body, _err := client.PublishDashboardVersionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits the approval choice or question answer for the current pending interaction.
//
// Description:
//
// - Read `data.sessionId`, `data.requestId`, and `data.options` from the `permission_request` notification of PromptAgentSession or LoadAgentSession. This operation uses the interaction ID, not the tool invocation ID or the server-side RequestId.
//
// - When selecting an action, use the `optionId` actually provided in the notification. For Q&A scenarios, you must also write the question key and answer text into `answers`. Do not pass this field for regular tool approvals.
//
// - `accepted=true` only indicates that the reply has been accepted. Subsequent output is still read through Prompt/Load. `false` indicates that the reply is not adopted this time. You should reload the current interaction and not automatically change to approve other requests.
//
// @param tmpReq - ReplyAgentSessionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ReplyAgentSessionResponse
func (client *Client) ReplyAgentSessionWithOptions(tmpReq *ReplyAgentSessionRequest, runtime *dara.RuntimeOptions) (_result *ReplyAgentSessionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ReplyAgentSessionShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Params) {
		request.ParamsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Params, dara.String("Params"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Id) {
		body["Id"] = request.Id
	}

	if !dara.IsNil(request.Jsonrpc) {
		body["Jsonrpc"] = request.Jsonrpc
	}

	if !dara.IsNil(request.ParamsShrink) {
		body["Params"] = request.ParamsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ReplyAgentSession"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ReplyAgentSessionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits the approval choice or question answer for the current pending interaction.
//
// Description:
//
// - Read `data.sessionId`, `data.requestId`, and `data.options` from the `permission_request` notification of PromptAgentSession or LoadAgentSession. This operation uses the interaction ID, not the tool invocation ID or the server-side RequestId.
//
// - When selecting an action, use the `optionId` actually provided in the notification. For Q&A scenarios, you must also write the question key and answer text into `answers`. Do not pass this field for regular tool approvals.
//
// - `accepted=true` only indicates that the reply has been accepted. Subsequent output is still read through Prompt/Load. `false` indicates that the reply is not adopted this time. You should reload the current interaction and not automatically change to approve other requests.
//
// @param request - ReplyAgentSessionRequest
//
// @return ReplyAgentSessionResponse
func (client *Client) ReplyAgentSession(request *ReplyAgentSessionRequest) (_result *ReplyAgentSessionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ReplyAgentSessionResponse{}
	_body, _err := client.ReplyAgentSessionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Restores a dashboard to a specified historical version and generates a new version.
//
// Description:
//
// - The restoration does not overwrite or delete historical versions. Instead, it creates a new incremented version based on the author source, filter values, and valid query bindings of the target historical version, and records the `ChangeOrigin` of the new version as `MANUAL` and the `RestoredFromVersion` as the source version number.
//
// - You must have `OWNER` or `EDIT` permissions. If you lack the required permissions, a `403 Forbidden.Dashboard` error is returned.
//
// - Uses `ExpectedRevision` for optimistic concurrency control. If the dashboard has been modified by another request, a `409 Conflict.ResourceVersion` error is returned.
//
// - The new version generated by the restoration is not automatically published. To make it take effect, call `PublishDashboardVersion`.
//
// @param request - RestoreDashboardVersionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RestoreDashboardVersionResponse
func (client *Client) RestoreDashboardVersionWithOptions(request *RestoreDashboardVersionRequest, runtime *dara.RuntimeOptions) (_result *RestoreDashboardVersionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DashboardId) {
		body["DashboardId"] = request.DashboardId
	}

	if !dara.IsNil(request.DashboardVersion) {
		body["DashboardVersion"] = request.DashboardVersion
	}

	if !dara.IsNil(request.ExpectedRevision) {
		body["ExpectedRevision"] = request.ExpectedRevision
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RestoreDashboardVersion"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RestoreDashboardVersionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Restores a dashboard to a specified historical version and generates a new version.
//
// Description:
//
// - The restoration does not overwrite or delete historical versions. Instead, it creates a new incremented version based on the author source, filter values, and valid query bindings of the target historical version, and records the `ChangeOrigin` of the new version as `MANUAL` and the `RestoredFromVersion` as the source version number.
//
// - You must have `OWNER` or `EDIT` permissions. If you lack the required permissions, a `403 Forbidden.Dashboard` error is returned.
//
// - Uses `ExpectedRevision` for optimistic concurrency control. If the dashboard has been modified by another request, a `409 Conflict.ResourceVersion` error is returned.
//
// - The new version generated by the restoration is not automatically published. To make it take effect, call `PublishDashboardVersion`.
//
// @param request - RestoreDashboardVersionRequest
//
// @return RestoreDashboardVersionResponse
func (client *Client) RestoreDashboardVersion(request *RestoreDashboardVersionRequest) (_result *RestoreDashboardVersionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RestoreDashboardVersionResponse{}
	_body, _err := client.RestoreDashboardVersionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Saves the global workflow configuration.
//
// Description:
//
// Saves or queries the global workflow configuration by tenant and region. The content is sensitive information.
//
// @param request - SaveWorkflowGlobalEnvRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SaveWorkflowGlobalEnvResponse
func (client *Client) SaveWorkflowGlobalEnvWithOptions(request *SaveWorkflowGlobalEnvRequest, runtime *dara.RuntimeOptions) (_result *SaveWorkflowGlobalEnvResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Content) {
		body["Content"] = request.Content
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SaveWorkflowGlobalEnv"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SaveWorkflowGlobalEnvResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Saves the global workflow configuration.
//
// Description:
//
// Saves or queries the global workflow configuration by tenant and region. The content is sensitive information.
//
// @param request - SaveWorkflowGlobalEnvRequest
//
// @return SaveWorkflowGlobalEnvResponse
func (client *Client) SaveWorkflowGlobalEnv(request *SaveWorkflowGlobalEnvRequest) (_result *SaveWorkflowGlobalEnvResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SaveWorkflowGlobalEnvResponse{}
	_body, _err := client.SaveWorkflowGlobalEnvWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Sets the model used by a session and optionally configures the thinking level.
//
// Description:
//
// - Pass the `sessionId` returned by CreateAgentSession and the `Models[].Id` returned by ListModels as `Params.sessionId` and `Params.modelId`, respectively. The visibility of a model in the model catalog does not mean that the target session supports the model. The final validation is performed by the target session.
//
// - `modelId` is required. When you only modify the model, you can omit `thinkingLevel`. For more information about how to configure the thinking level, see the supplementary description of request parameters.
//
// - This operation only modifies the target session and does not modify the global default model of the agent or account. The session may deny configuration modifications during execution, and switching during runtime is not guaranteed to be supported.
//
// - The model and thinking level settings are applied step by step. If the call fails, the model may have already been changed, and an overall rollback is not guaranteed. You should call GetAgentSessionModel to query the current configuration before deciding on subsequent operations. After a successful call, you can read the actual effective values from the returned result.
//
// @param tmpReq - SetAgentSessionModelRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetAgentSessionModelResponse
func (client *Client) SetAgentSessionModelWithOptions(tmpReq *SetAgentSessionModelRequest, runtime *dara.RuntimeOptions) (_result *SetAgentSessionModelResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &SetAgentSessionModelShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Params) {
		request.ParamsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Params, dara.String("Params"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Id) {
		body["Id"] = request.Id
	}

	if !dara.IsNil(request.Jsonrpc) {
		body["Jsonrpc"] = request.Jsonrpc
	}

	if !dara.IsNil(request.ParamsShrink) {
		body["Params"] = request.ParamsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetAgentSessionModel"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetAgentSessionModelResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sets the model used by a session and optionally configures the thinking level.
//
// Description:
//
// - Pass the `sessionId` returned by CreateAgentSession and the `Models[].Id` returned by ListModels as `Params.sessionId` and `Params.modelId`, respectively. The visibility of a model in the model catalog does not mean that the target session supports the model. The final validation is performed by the target session.
//
// - `modelId` is required. When you only modify the model, you can omit `thinkingLevel`. For more information about how to configure the thinking level, see the supplementary description of request parameters.
//
// - This operation only modifies the target session and does not modify the global default model of the agent or account. The session may deny configuration modifications during execution, and switching during runtime is not guaranteed to be supported.
//
// - The model and thinking level settings are applied step by step. If the call fails, the model may have already been changed, and an overall rollback is not guaranteed. You should call GetAgentSessionModel to query the current configuration before deciding on subsequent operations. After a successful call, you can read the actual effective values from the returned result.
//
// @param request - SetAgentSessionModelRequest
//
// @return SetAgentSessionModelResponse
func (client *Client) SetAgentSessionModel(request *SetAgentSessionModelRequest) (_result *SetAgentSessionModelResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SetAgentSessionModelResponse{}
	_body, _err := client.SetAgentSessionModelWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the configuration of an agent.
//
// Description:
//
// - `Name` is used only to locate the agent and cannot be modified after creation.
//
// - Each agent can be bound to only one knowledge base.
//
// - `Tools` is updated according to the rules below. If `Skills` or `KnowledgeBases` is not passed, the original value is retained. If a non-empty array is passed, it replaces the original value entirely. If an empty array is passed, the corresponding binding is removed. Other optional fields retain their original values if not passed.
//
// @param request - UpdateAgentRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateAgentResponse
func (client *Client) UpdateAgentWithOptions(request *UpdateAgentRequest, runtime *dara.RuntimeOptions) (_result *UpdateAgentResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["Description"] = request.Description
	}

	if !dara.IsNil(request.DisplayName) {
		body["DisplayName"] = request.DisplayName
	}

	if !dara.IsNil(request.ExpectedVersion) {
		body["ExpectedVersion"] = request.ExpectedVersion
	}

	if !dara.IsNil(request.KnowledgeBases) {
		body["KnowledgeBases"] = request.KnowledgeBases
	}

	if !dara.IsNil(request.Skills) {
		body["Skills"] = request.Skills
	}

	if !dara.IsNil(request.SystemPrompt) {
		body["SystemPrompt"] = request.SystemPrompt
	}

	if !dara.IsNil(request.Tools) {
		body["Tools"] = request.Tools
	}

	if !dara.IsNil(request.Visibility) {
		body["Visibility"] = request.Visibility
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateAgent"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateAgentResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the configuration of an agent.
//
// Description:
//
// - `Name` is used only to locate the agent and cannot be modified after creation.
//
// - Each agent can be bound to only one knowledge base.
//
// - `Tools` is updated according to the rules below. If `Skills` or `KnowledgeBases` is not passed, the original value is retained. If a non-empty array is passed, it replaces the original value entirely. If an empty array is passed, the corresponding binding is removed. Other optional fields retain their original values if not passed.
//
// @param request - UpdateAgentRequest
//
// @return UpdateAgentResponse
func (client *Client) UpdateAgent(request *UpdateAgentRequest) (_result *UpdateAgentResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateAgentResponse{}
	_body, _err := client.UpdateAgentWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates dashboard metadata or creates a new version based on source code or a partial patch.
//
// Description:
//
// - Supports two types of updates. Both types are protected by the `ExpectedRevision` optimistic concurrency lock:
//
//   - **Metadata-only update**: Pass only `Name`, `Title`, or `Description`. At least one parameter is required. This update does not create a new version or change the currently published version number. You cannot pass `FilterValues` or `CommitMessage` alone.
//
//   - **Content version update**: Pass `Source`, `SourceUploadId`, or `Patch`. Choose one of these parameters. You can also pass it with `Name`, `Title`, `Description`, `FilterValues`, or `CommitMessage`. After the server performs static compilation and security validation, a new version is created. The `Version` and the latest `Revision` are returned. The `Patch` parameter is limited to 64 KiB and only allows partial merging of `meta`, `filters`, and `queries`. Direct modification of HTML is not supported.
//
// - Requires `OWNER` or `EDIT` permissions for the dashboard. If you do not have the required permissions, a `403 Forbidden.Dashboard` error is returned.
//
// - An optimistic concurrency conflict returns a `409 Conflict.ResourceVersion` error. Call `GetDashboard` again to obtain the latest `Revision` and then retry.
//
// @param request - UpdateDashboardRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateDashboardResponse
func (client *Client) UpdateDashboardWithOptions(request *UpdateDashboardRequest, runtime *dara.RuntimeOptions) (_result *UpdateDashboardResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.CommitMessage) {
		body["CommitMessage"] = request.CommitMessage
	}

	if !dara.IsNil(request.DashboardId) {
		body["DashboardId"] = request.DashboardId
	}

	if !dara.IsNil(request.Description) {
		body["Description"] = request.Description
	}

	if !dara.IsNil(request.ExpectedRevision) {
		body["ExpectedRevision"] = request.ExpectedRevision
	}

	if !dara.IsNil(request.FilterValues) {
		body["FilterValues"] = request.FilterValues
	}

	if !dara.IsNil(request.Name) {
		body["Name"] = request.Name
	}

	if !dara.IsNil(request.Patch) {
		body["Patch"] = request.Patch
	}

	if !dara.IsNil(request.Source) {
		body["Source"] = request.Source
	}

	if !dara.IsNil(request.SourceUploadId) {
		body["SourceUploadId"] = request.SourceUploadId
	}

	if !dara.IsNil(request.Title) {
		body["Title"] = request.Title
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateDashboard"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateDashboardResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates dashboard metadata or creates a new version based on source code or a partial patch.
//
// Description:
//
// - Supports two types of updates. Both types are protected by the `ExpectedRevision` optimistic concurrency lock:
//
//   - **Metadata-only update**: Pass only `Name`, `Title`, or `Description`. At least one parameter is required. This update does not create a new version or change the currently published version number. You cannot pass `FilterValues` or `CommitMessage` alone.
//
//   - **Content version update**: Pass `Source`, `SourceUploadId`, or `Patch`. Choose one of these parameters. You can also pass it with `Name`, `Title`, `Description`, `FilterValues`, or `CommitMessage`. After the server performs static compilation and security validation, a new version is created. The `Version` and the latest `Revision` are returned. The `Patch` parameter is limited to 64 KiB and only allows partial merging of `meta`, `filters`, and `queries`. Direct modification of HTML is not supported.
//
// - Requires `OWNER` or `EDIT` permissions for the dashboard. If you do not have the required permissions, a `403 Forbidden.Dashboard` error is returned.
//
// - An optimistic concurrency conflict returns a `409 Conflict.ResourceVersion` error. Call `GetDashboard` again to obtain the latest `Revision` and then retry.
//
// @param request - UpdateDashboardRequest
//
// @return UpdateDashboardResponse
func (client *Client) UpdateDashboard(request *UpdateDashboardRequest) (_result *UpdateDashboardResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateDashboardResponse{}
	_body, _err := client.UpdateDashboardWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates a skill.
//
// Description:
//
// - Update rules:
//
//   - `Name` is used only to locate the skill and cannot be modified.
//
//   - The caller must be the creator of the skill or the root account of the tenant that has permissions to manage the tenant-level skill.
//
// - Replacement rules:
//
//   - If `Description` and `Visibility` are omitted, their original values are retained. Passing `null` is treated as omission and cannot be used to clear the original values.
//
//   - `Metadata` is replaced as a whole, not merged incrementally. If `Metadata` is omitted, the original content is retained. If it is passed, old fields not included in the new object are deleted.
//
//   - When modifying only `Description` or `Visibility`, do not pass `Metadata` or an empty object `{}`. An empty object replaces the original metadata with an empty object.
//
// - Content sources:
//
//   - When replacing the body or bundle, you must choose exactly one of `skillMd`, `transitId`, or `bundleUrl`.
//
//   - For the field formats of the three sources, the Transit upload confirmation process, and the `bundleUrl` restrictions, refer to CreateSkill. Pass the selected source in `UpdateSkill.Metadata`.
//
// @param request - UpdateSkillRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateSkillResponse
func (client *Client) UpdateSkillWithOptions(request *UpdateSkillRequest, runtime *dara.RuntimeOptions) (_result *UpdateSkillResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["Description"] = request.Description
	}

	if !dara.IsNil(request.DisplayName) {
		body["DisplayName"] = request.DisplayName
	}

	if !dara.IsNil(request.ExpectedVersion) {
		body["ExpectedVersion"] = request.ExpectedVersion
	}

	if !dara.IsNil(request.Metadata) {
		body["Metadata"] = request.Metadata
	}

	if !dara.IsNil(request.Visibility) {
		body["Visibility"] = request.Visibility
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateSkill"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateSkillResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a skill.
//
// Description:
//
// - Update rules:
//
//   - `Name` is used only to locate the skill and cannot be modified.
//
//   - The caller must be the creator of the skill or the root account of the tenant that has permissions to manage the tenant-level skill.
//
// - Replacement rules:
//
//   - If `Description` and `Visibility` are omitted, their original values are retained. Passing `null` is treated as omission and cannot be used to clear the original values.
//
//   - `Metadata` is replaced as a whole, not merged incrementally. If `Metadata` is omitted, the original content is retained. If it is passed, old fields not included in the new object are deleted.
//
//   - When modifying only `Description` or `Visibility`, do not pass `Metadata` or an empty object `{}`. An empty object replaces the original metadata with an empty object.
//
// - Content sources:
//
//   - When replacing the body or bundle, you must choose exactly one of `skillMd`, `transitId`, or `bundleUrl`.
//
//   - For the field formats of the three sources, the Transit upload confirmation process, and the `bundleUrl` restrictions, refer to CreateSkill. Pass the selected source in `UpdateSkill.Metadata`.
//
// @param request - UpdateSkillRequest
//
// @return UpdateSkillResponse
func (client *Client) UpdateSkill(request *UpdateSkillRequest) (_result *UpdateSkillResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateSkillResponse{}
	_body, _err := client.UpdateSkillWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

func (client *Client) loadAgentSessionWithSSE_opYieldFunc(_yield chan *LoadAgentSessionResponse, _yieldErr chan error, tmpReq *LoadAgentSessionRequest, runtime *dara.RuntimeOptions) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err := tmpReq.Validate()
		if _err != nil {
			_yieldErr <- _err
			return
		}
	}
	request := &LoadAgentSessionShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Params) {
		request.ParamsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Params, dara.String("Params"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Id) {
		body["Id"] = request.Id
	}

	if !dara.IsNil(request.Jsonrpc) {
		body["Jsonrpc"] = request.Jsonrpc
	}

	if !dara.IsNil(request.ParamsShrink) {
		body["Params"] = request.ParamsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("LoadAgentSession"),
		Version:     dara.String("2026-07-01"),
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

func (client *Client) promptAgentSessionWithSSE_opYieldFunc(_yield chan *PromptAgentSessionResponse, _yieldErr chan error, tmpReq *PromptAgentSessionRequest, runtime *dara.RuntimeOptions) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err := tmpReq.Validate()
		if _err != nil {
			_yieldErr <- _err
			return
		}
	}
	request := &PromptAgentSessionShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Params) {
		request.ParamsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Params, dara.String("Params"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Id) {
		body["Id"] = request.Id
	}

	if !dara.IsNil(request.Jsonrpc) {
		body["Jsonrpc"] = request.Jsonrpc
	}

	if !dara.IsNil(request.ParamsShrink) {
		body["Params"] = request.ParamsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("PromptAgentSession"),
		Version:     dara.String("2026-07-01"),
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
