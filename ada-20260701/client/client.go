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
// Saves the business identity mappings for employees in batches.
//
// Description:
//
// - Saves or clears the business system user ID mappings for members under a specified data source permission integration in batches (used to bind execution RAM roles in MaxCompute or DLF scenarios), and automatically synchronizes the mappings incrementally to the managed identity mapping table of the target database.
//
// - The request must provide either `IntegrationId` or `ConnectorId`. If `UserSourceId` is omitted, the mappings are written to the default business identity system of the current database by default.
//
// - `Bindings` supports 1 to 500 records per request. Each record must provide exactly one of `EmployeeId`, `Email`, or `PrincipalId` (none or multiple are not allowed). Different entries in the same batch can use different identification methods.
//
// - When using `EmployeeId` or `Email` for identification, `PrincipalType` can be omitted (defaults to `User`). When using `RamRole`, it can only be used with `PrincipalId` for identification.
//
// - The server performs identification and uniqueness checks on the entire batch of records before writing. If any entry fails identification or is ambiguous, the entire batch is rejected, and no partial writes occur.
//
// - Omitting `CustomerUserId` or passing an empty string for a record clears the binding relationship of the member in the target business identity system.
//
// ## Request example
//
// ```json
//
// {
//
//	"IntegrationId": "dpint_01j8example001",
//
//	"UserSourceId": "dpus_01j8example001",
//
//	"Bindings": [
//
//	  {
//
//	    "EmployeeId": "084102",
//
//	    "CustomerUserId": "emp_001"
//
//	  },
//
//	  {
//
//	    "Email": "lisi@example.com",
//
//	    "CustomerUserId": "emp_002"
//
//	  },
//
//	  {
//
//	    "PrincipalType": "User",
//
//	    "PrincipalId": "ada-1000000000000003",
//
//	    "CustomerUserId": ""
//
//	  }
//
//	]
//
// }
//
// ```
//
// ## Normal response example
//
// ```json
//
// {
//
//	"Success": true,
//
//	"UpdatedCount": 2,
//
//	"ClearedCount": 1,
//
//	"UnchangedCount": 0,
//
//	"SyncResult": {
//
//	  "Synced": true,
//
//	  "EngineUser": "",
//
//	  "Error": ""
//
//	},
//
//	"RequestId": "0A1B2C3D-4E5F-6789-ABCD-EF0123456789"
//
// }
//
// ```
//
// @param tmpReq - BatchSaveDataPermissionCustomerIdentitiesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BatchSaveDataPermissionCustomerIdentitiesResponse
func (client *Client) BatchSaveDataPermissionCustomerIdentitiesWithOptions(tmpReq *BatchSaveDataPermissionCustomerIdentitiesRequest, runtime *dara.RuntimeOptions) (_result *BatchSaveDataPermissionCustomerIdentitiesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &BatchSaveDataPermissionCustomerIdentitiesShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Bindings) {
		request.BindingsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Bindings, dara.String("Bindings"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.BindingsShrink) {
		body["Bindings"] = request.BindingsShrink
	}

	if !dara.IsNil(request.ConnectorId) {
		body["ConnectorId"] = request.ConnectorId
	}

	if !dara.IsNil(request.IntegrationId) {
		body["IntegrationId"] = request.IntegrationId
	}

	if !dara.IsNil(request.UserSourceId) {
		body["UserSourceId"] = request.UserSourceId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("BatchSaveDataPermissionCustomerIdentities"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &BatchSaveDataPermissionCustomerIdentitiesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Saves the business identity mappings for employees in batches.
//
// Description:
//
// - Saves or clears the business system user ID mappings for members under a specified data source permission integration in batches (used to bind execution RAM roles in MaxCompute or DLF scenarios), and automatically synchronizes the mappings incrementally to the managed identity mapping table of the target database.
//
// - The request must provide either `IntegrationId` or `ConnectorId`. If `UserSourceId` is omitted, the mappings are written to the default business identity system of the current database by default.
//
// - `Bindings` supports 1 to 500 records per request. Each record must provide exactly one of `EmployeeId`, `Email`, or `PrincipalId` (none or multiple are not allowed). Different entries in the same batch can use different identification methods.
//
// - When using `EmployeeId` or `Email` for identification, `PrincipalType` can be omitted (defaults to `User`). When using `RamRole`, it can only be used with `PrincipalId` for identification.
//
// - The server performs identification and uniqueness checks on the entire batch of records before writing. If any entry fails identification or is ambiguous, the entire batch is rejected, and no partial writes occur.
//
// - Omitting `CustomerUserId` or passing an empty string for a record clears the binding relationship of the member in the target business identity system.
//
// ## Request example
//
// ```json
//
// {
//
//	"IntegrationId": "dpint_01j8example001",
//
//	"UserSourceId": "dpus_01j8example001",
//
//	"Bindings": [
//
//	  {
//
//	    "EmployeeId": "084102",
//
//	    "CustomerUserId": "emp_001"
//
//	  },
//
//	  {
//
//	    "Email": "lisi@example.com",
//
//	    "CustomerUserId": "emp_002"
//
//	  },
//
//	  {
//
//	    "PrincipalType": "User",
//
//	    "PrincipalId": "ada-1000000000000003",
//
//	    "CustomerUserId": ""
//
//	  }
//
//	]
//
// }
//
// ```
//
// ## Normal response example
//
// ```json
//
// {
//
//	"Success": true,
//
//	"UpdatedCount": 2,
//
//	"ClearedCount": 1,
//
//	"UnchangedCount": 0,
//
//	"SyncResult": {
//
//	  "Synced": true,
//
//	  "EngineUser": "",
//
//	  "Error": ""
//
//	},
//
//	"RequestId": "0A1B2C3D-4E5F-6789-ABCD-EF0123456789"
//
// }
//
// ```
//
// @param request - BatchSaveDataPermissionCustomerIdentitiesRequest
//
// @return BatchSaveDataPermissionCustomerIdentitiesResponse
func (client *Client) BatchSaveDataPermissionCustomerIdentities(request *BatchSaveDataPermissionCustomerIdentitiesRequest) (_result *BatchSaveDataPermissionCustomerIdentitiesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &BatchSaveDataPermissionCustomerIdentitiesResponse{}
	_body, _err := client.BatchSaveDataPermissionCustomerIdentitiesWithOptions(request, runtime)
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
//   - Users who invoke this operation with `OWNER` or `EDIT` permissions can cancel the query execute for this dashboard.
//
//   - Users who invoke this operation with only `READ` permissions can only cancel the query execute that they initiated in the current published version (`PublishedVersion`). Querying or canceling the execute records of other users or non-published versions returns `404 Execution.NotFound`.
//
//   - Returns `403 Forbidden.Dashboard` if the user has no access permissions to the dashboard.
//
// - Cancellation results:
//
//   - Returns `Status: "CANCELLED"` if the job is still in the queue and has been directly marked as canceled locally.
//
//   - Returns `Status: "CANCELLING"` if the cancellation request is accepted but the stop is not yet confirmed. This includes cases where a cancellation instruction has been sent to the upstream data source, the job has entered the result writing phase, or the queue status is undergoing concurrent transitions. You can use `GetDashboardExecution` to check the final status.
//
//   - Returns `Status: "ALREADY_FINISHED"` if the job reached a desired state (succeeded or failed) before cancellation.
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
//   - Users who invoke this operation with `OWNER` or `EDIT` permissions can cancel the query execute for this dashboard.
//
//   - Users who invoke this operation with only `READ` permissions can only cancel the query execute that they initiated in the current published version (`PublishedVersion`). Querying or canceling the execute records of other users or non-published versions returns `404 Execution.NotFound`.
//
//   - Returns `403 Forbidden.Dashboard` if the user has no access permissions to the dashboard.
//
// - Cancellation results:
//
//   - Returns `Status: "CANCELLED"` if the job is still in the queue and has been directly marked as canceled locally.
//
//   - Returns `Status: "CANCELLING"` if the cancellation request is accepted but the stop is not yet confirmed. This includes cases where a cancellation instruction has been sent to the upstream data source, the job has entered the result writing phase, or the queue status is undergoing concurrent transitions. You can use `GetDashboardExecution` to check the final status.
//
//   - Returns `Status: "ALREADY_FINISHED"` if the job reached a desired state (succeeded or failed) before cancellation.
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
// Cancels an operator task.
//
// Description:
//
// - Cancels fully managed embodied operator tasks that have not reached the desired state for the current tenant.
//
// - Strictly enforces tenant isolation. Returns `404 ResourceNotFound` if the task does not exist or does not belong to the current Alibaba Cloud account.
//
// - Tasks in the desired state (`succeeded`, `failed`, or `cancelled`) cannot be canceled. The API returns `409 EmbodiedOperator.OperationConflict`.
//
// - When a cancellation is initiated for an active task, the API returns `CancelRequested: true`. The `State` typically changes to `cancelling`, which only indicates that the cancellation request is accepted and does not mean that the remote execution has stopped immediately. Poll `GetEmbodiedOperatorTask` to confirm the desired state.
//
// - Repeated cancellation calls for a task already in the `cancelling` state are idempotent and return the current state.
//
// @param request - CancelEmbodiedOperatorTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CancelEmbodiedOperatorTaskResponse
func (client *Client) CancelEmbodiedOperatorTaskWithOptions(request *CancelEmbodiedOperatorTaskRequest, runtime *dara.RuntimeOptions) (_result *CancelEmbodiedOperatorTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.TaskId) {
		body["TaskId"] = request.TaskId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CancelEmbodiedOperatorTask"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CancelEmbodiedOperatorTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Cancels an operator task.
//
// Description:
//
// - Cancels fully managed embodied operator tasks that have not reached the desired state for the current tenant.
//
// - Strictly enforces tenant isolation. Returns `404 ResourceNotFound` if the task does not exist or does not belong to the current Alibaba Cloud account.
//
// - Tasks in the desired state (`succeeded`, `failed`, or `cancelled`) cannot be canceled. The API returns `409 EmbodiedOperator.OperationConflict`.
//
// - When a cancellation is initiated for an active task, the API returns `CancelRequested: true`. The `State` typically changes to `cancelling`, which only indicates that the cancellation request is accepted and does not mean that the remote execution has stopped immediately. Poll `GetEmbodiedOperatorTask` to confirm the desired state.
//
// - Repeated cancellation calls for a task already in the `cancelling` state are idempotent and return the current state.
//
// @param request - CancelEmbodiedOperatorTaskRequest
//
// @return CancelEmbodiedOperatorTaskResponse
func (client *Client) CancelEmbodiedOperatorTask(request *CancelEmbodiedOperatorTaskRequest) (_result *CancelEmbodiedOperatorTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CancelEmbodiedOperatorTaskResponse{}
	_body, _err := client.CancelEmbodiedOperatorTaskWithOptions(request, runtime)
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
// - You must specify either Source or SourceUploadId, but not both. To use the upload method, first call CreateDashboardSourceUpload to obtain a ticket and upload the envelope JSON (`{"source": {...}, "filterValues"?: {...}}`), and then pass SourceUploadId.
//
// - If the uploaded envelope already contains filterValues, do not pass FilterValues again in the request. If FilterValues is omitted, the server automatically populates it with the default filter values from the descriptor object.
//
// - Title and Description are persisted in the dashboard body and overwrite the fields with the same names in Source.descriptor.metadata. CommitMessage similarly overwrites descriptor.commitMessage. To modify metadata later, call UpdateDashboard.
//
// - Name must be unique within the current tenant. If Name is not provided, the server uses the generated DashboardId by default.
//
// - Repeated calls using the same SourceUploadId are idempotent and return the same dashboard and initial version.
//
// - Creation does not automatically publish the dashboard or execute queries. To publish the dashboard, first execute and automatically pin the required query results (ExecuteDashboardQueries(AutoPin=true) → poll GetDashboardExecution until Status=SUCCEEDED and AutoPinStatus=PINNED), and then call PublishDashboardVersion.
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
// - You must specify either Source or SourceUploadId, but not both. To use the upload method, first call CreateDashboardSourceUpload to obtain a ticket and upload the envelope JSON (`{"source": {...}, "filterValues"?: {...}}`), and then pass SourceUploadId.
//
// - If the uploaded envelope already contains filterValues, do not pass FilterValues again in the request. If FilterValues is omitted, the server automatically populates it with the default filter values from the descriptor object.
//
// - Title and Description are persisted in the dashboard body and overwrite the fields with the same names in Source.descriptor.metadata. CommitMessage similarly overwrites descriptor.commitMessage. To modify metadata later, call UpdateDashboard.
//
// - Name must be unique within the current tenant. If Name is not provided, the server uses the generated DashboardId by default.
//
// - Repeated calls using the same SourceUploadId are idempotent and return the same dashboard and initial version.
//
// - Creation does not automatically publish the dashboard or execute queries. To publish the dashboard, first execute and automatically pin the required query results (ExecuteDashboardQueries(AutoPin=true) → poll GetDashboardExecution until Status=SUCCEEDED and AutoPinStatus=PINNED), and then call PublishDashboardVersion.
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
// Creates a temporary upload ticket for dashboard authoring source.
//
// Description:
//
// - If the dashboard authoring source is large or needs to be uploaded through Object Storage Service (OSS) as an intermediary, call this operation first to obtain an upload ticket (valid for 15 minutes). Then, use an HTTP POST request with multipart/form-data to upload the envelope JSON file according to the returned FormFields and UploadUrl. Finally, pass the UploadId to the SourceUploadId parameter of CreateDashboard or UpdateDashboard.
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

	if !dara.IsNil(request.Purpose) {
		body["Purpose"] = request.Purpose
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
// Creates a temporary upload ticket for dashboard authoring source.
//
// Description:
//
// - If the dashboard authoring source is large or needs to be uploaded through Object Storage Service (OSS) as an intermediary, call this operation first to obtain an upload ticket (valid for 15 minutes). Then, use an HTTP POST request with multipart/form-data to upload the envelope JSON file according to the returned FormFields and UploadUrl. Finally, pass the UploadId to the SourceUploadId parameter of CreateDashboard or UpdateDashboard.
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
// - Only the dashboard owner (`OWNER`) can delete the dashboard. Callers with `EDIT` or `READ` permissions, or those without permissions, receive a `403 Forbidden.Dashboard` error.
//
// - After deletion, the dashboard and its versions can no longer be accessed or recovered through the API. The original URL name can be reused for new dashboards.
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
// - Only the dashboard owner (`OWNER`) can delete the dashboard. Callers with `EDIT` or `READ` permissions, or those without permissions, receive a `403 Forbidden.Dashboard` error.
//
// - After deletion, the dashboard and its versions can no longer be accessed or recovered through the API. The original URL name can be reused for new dashboards.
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
// Deletes authorization data for a permission granularity.
//
// Description:
//
// - Deletes authorization data from the managed authorization table of a specified permission granularity. You can clear all authorization rows for specific users by specifying CustomerUserIds, or delete rows individually by specifying the exact composite key (CustomerUserId, Dimensions) in Rows.
//
// - You must provide at least one of CustomerUserIds and Rows, and you can provide both. A single request supports up to 1,000 user IDs and 1,000 exact deletion rows.
//
// - The delete operation is idempotent. If the records to be deleted do not exist, the operation returns a success response and the records are not counted in DeletedCount.
//
// - If the optional parameter IntegrationId is provided, the server additionally verifies the ownership relationship between GranularityId and the permission integration.
//
// ## Additional request parameter descriptions.
//
// ### Rows[].Dimensions
//
// | Name | Type | Description | Example |
//
// | --- | --- | --- | --- |
//
// | `<Dimension code>` | any | Required. The key must correspond one-to-one with Slots[].Key in the permission granularity definition, and the value must match the target authorization row. | `"East China"` |
//
// ## Sample request
//
// ```json
//
// {
//
//	"IntegrationId": "dpint_01j8example001",
//
//	"GranularityId": "dpgran_01j8example001",
//
//	"CustomerUserIds": [
//
//	  "emp_002"
//
//	],
//
//	"Rows": [
//
//	  {
//
//	    "CustomerUserId": "emp_001",
//
//	    "Dimensions": {
//
//	      "region_code": "East China",
//
//	      "brand_id": 1001
//
//	    }
//
//	  }
//
//	]
//
// }
//
// ```
//
// ## Sample success response
//
// ```json
//
// {
//
//	"Success": true,
//
//	"GranularityId": "dpgran_01j8example001",
//
//	"DeletedCount": 2,
//
//	"TotalCount": 23,
//
//	"RequestId": "0A1B2C3D-4E5F-6789-ABCD-EF0123456789"
//
// }
//
// ```
//
// @param tmpReq - DeleteDataPermissionGranularityRowsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteDataPermissionGranularityRowsResponse
func (client *Client) DeleteDataPermissionGranularityRowsWithOptions(tmpReq *DeleteDataPermissionGranularityRowsRequest, runtime *dara.RuntimeOptions) (_result *DeleteDataPermissionGranularityRowsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DeleteDataPermissionGranularityRowsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CustomerUserIds) {
		request.CustomerUserIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CustomerUserIds, dara.String("CustomerUserIds"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Rows) {
		request.RowsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Rows, dara.String("Rows"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CustomerUserIdsShrink) {
		body["CustomerUserIds"] = request.CustomerUserIdsShrink
	}

	if !dara.IsNil(request.GranularityId) {
		body["GranularityId"] = request.GranularityId
	}

	if !dara.IsNil(request.IntegrationId) {
		body["IntegrationId"] = request.IntegrationId
	}

	if !dara.IsNil(request.RowsShrink) {
		body["Rows"] = request.RowsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDataPermissionGranularityRows"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteDataPermissionGranularityRowsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes authorization data for a permission granularity.
//
// Description:
//
// - Deletes authorization data from the managed authorization table of a specified permission granularity. You can clear all authorization rows for specific users by specifying CustomerUserIds, or delete rows individually by specifying the exact composite key (CustomerUserId, Dimensions) in Rows.
//
// - You must provide at least one of CustomerUserIds and Rows, and you can provide both. A single request supports up to 1,000 user IDs and 1,000 exact deletion rows.
//
// - The delete operation is idempotent. If the records to be deleted do not exist, the operation returns a success response and the records are not counted in DeletedCount.
//
// - If the optional parameter IntegrationId is provided, the server additionally verifies the ownership relationship between GranularityId and the permission integration.
//
// ## Additional request parameter descriptions.
//
// ### Rows[].Dimensions
//
// | Name | Type | Description | Example |
//
// | --- | --- | --- | --- |
//
// | `<Dimension code>` | any | Required. The key must correspond one-to-one with Slots[].Key in the permission granularity definition, and the value must match the target authorization row. | `"East China"` |
//
// ## Sample request
//
// ```json
//
// {
//
//	"IntegrationId": "dpint_01j8example001",
//
//	"GranularityId": "dpgran_01j8example001",
//
//	"CustomerUserIds": [
//
//	  "emp_002"
//
//	],
//
//	"Rows": [
//
//	  {
//
//	    "CustomerUserId": "emp_001",
//
//	    "Dimensions": {
//
//	      "region_code": "East China",
//
//	      "brand_id": 1001
//
//	    }
//
//	  }
//
//	]
//
// }
//
// ```
//
// ## Sample success response
//
// ```json
//
// {
//
//	"Success": true,
//
//	"GranularityId": "dpgran_01j8example001",
//
//	"DeletedCount": 2,
//
//	"TotalCount": 23,
//
//	"RequestId": "0A1B2C3D-4E5F-6789-ABCD-EF0123456789"
//
// }
//
// ```
//
// @param request - DeleteDataPermissionGranularityRowsRequest
//
// @return DeleteDataPermissionGranularityRowsResponse
func (client *Client) DeleteDataPermissionGranularityRows(request *DeleteDataPermissionGranularityRowsRequest) (_result *DeleteDataPermissionGranularityRowsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteDataPermissionGranularityRowsResponse{}
	_body, _err := client.DeleteDataPermissionGranularityRowsWithOptions(request, runtime)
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
//   - Users with the OWNER or EDIT role can execute queries on any saved version and set AutoPin=true.
//
//   - Users with the READ role can only trigger query execution on the PublishedVersion for real-time queries or filter switching. They are strictly prohibited from setting AutoPin=true and cannot reuse author results. This role is subject to per-user concurrency and per-minute rate limits. Exceeding these limits returns a 429 Throttling.Dashboard error.
//
// - Write operations and AutoPin semantics (RAM authorization is required for write operations):
//
//   - AutoPin=true indicates that after all queries in the current batch succeed, the results are automatically and atomically pinned to the target version without incrementing the Revision. It also confirms the current FilterValues as the default filter values for the version. If the target version is published, the data visible to readers is updated immediately. AutoPin=true is only allowed for the current latest version or the published version. Calls to other historical versions return a 409 Conflict.VersionNotPinnable error.
//
//   - If AutoPin=true and FilterValues change, QueryIds must cover all queries affected by the changed filters. Otherwise, a 400 InvalidParameter error is returned during the submission phase.
//
//   - ReuseSucceededResults=true only reuses valid, pinned results from the current version with identical inputs. It does not reuse unpinned executions. If a previous AutoPin=true operation failed to complete pinning due to a lost background callback, resubmission may re-execute the queries.
//
//   - When AutoPin=true and all queries in the batch hit REUSED, the server synchronously completes pinning with a new batch and returns the original ExecutionId. Because the original execution belongs to the old batch, subsequent polling of GetDashboardExecution may show AutoPinStatus: "SUPERSEDED". In this case, call GetDashboard with IncludeContent=true to verify the version binding results.
//
// - If QueryIds is omitted, all queries declared in the target version are executed. If QueryIds is provided, only the specified queries are executed. You can specify 1 to 50 unique query IDs.
//
// - This operation asynchronously returns an execution receipt containing the ExecutionId. Poll GetDashboardExecution, which is strictly read-only and includes AutoPinStatus, until the status changes to SUCCEEDED. Then, call GetDashboardExecutionResult to read the data.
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
//   - Users with the OWNER or EDIT role can execute queries on any saved version and set AutoPin=true.
//
//   - Users with the READ role can only trigger query execution on the PublishedVersion for real-time queries or filter switching. They are strictly prohibited from setting AutoPin=true and cannot reuse author results. This role is subject to per-user concurrency and per-minute rate limits. Exceeding these limits returns a 429 Throttling.Dashboard error.
//
// - Write operations and AutoPin semantics (RAM authorization is required for write operations):
//
//   - AutoPin=true indicates that after all queries in the current batch succeed, the results are automatically and atomically pinned to the target version without incrementing the Revision. It also confirms the current FilterValues as the default filter values for the version. If the target version is published, the data visible to readers is updated immediately. AutoPin=true is only allowed for the current latest version or the published version. Calls to other historical versions return a 409 Conflict.VersionNotPinnable error.
//
//   - If AutoPin=true and FilterValues change, QueryIds must cover all queries affected by the changed filters. Otherwise, a 400 InvalidParameter error is returned during the submission phase.
//
//   - ReuseSucceededResults=true only reuses valid, pinned results from the current version with identical inputs. It does not reuse unpinned executions. If a previous AutoPin=true operation failed to complete pinning due to a lost background callback, resubmission may re-execute the queries.
//
//   - When AutoPin=true and all queries in the batch hit REUSED, the server synchronously completes pinning with a new batch and returns the original ExecutionId. Because the original execution belongs to the old batch, subsequent polling of GetDashboardExecution may show AutoPinStatus: "SUPERSEDED". In this case, call GetDashboard with IncludeContent=true to verify the version binding results.
//
// - If QueryIds is omitted, all queries declared in the target version are executed. If QueryIds is provided, only the specified queries are executed. You can specify 1 to 50 unique query IDs.
//
// - This operation asynchronously returns an execution receipt containing the ExecutionId. Poll GetDashboardExecution, which is strictly read-only and includes AutoPinStatus, until the status changes to SUCCEEDED. Then, call GetDashboardExecutionResult to read the data.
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
// Queries the agents visible to the current identity by name.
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
// Queries the agents visible to the current identity by name.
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
// - You can query by `DashboardId` or `Name` (mutually exclusive; do not specify both). If `IncludeContent` is not specified or is set to `false`, only the lightweight `Dashboard` metadata is returned.
//
// - When `IncludeContent` is set to `true`, the response parameters are filtered based on the permissions of the caller:
//
//   - All authorized roles (`READ`, `EDIT`, and `OWNER`) return the server-compiled secure runtime content `Content`, host configurations (`ViewMode`, `RefreshPolicy`, `RefreshIntervalSeconds`, `TimeZone`, `Filters`, `InsightSlots`, `HasUnpublishedChanges`, `PublishedVersion`, and `DataUpdateTime`), and the binding and pinned result references for each query.
//
//   - Only the `EDIT` and `OWNER` roles return edit-mode fields (`Source`, `FilterValues`, `CommitMessage`, `ChangeOrigin`, `RestoredFromVersion`, `GmtCreate`, and `ConnectorId`, `Sql`, `Dialect`, and `ExecutionConfig` for each query). These fields are strictly excluded for the `READ` role, and `HasUnpublishedChanges` is always `false`.
//
// - Callers with only `READ` permissions can only read `PublishedVersion`. A `403 Forbidden.Dashboard` error is returned for unpublished versions, unauthorized access, non-existent `Name` values, or when a non-published `DashboardVersion` is specified.
//
// - Data reading loop: When `ViewMode` is `SNAPSHOT`, the system preferentially calls `GetDashboardExecutionResult` by using `Queries[].PinnedExecutionId` to read pinned data in pages. When `ViewMode` is `LIVE`, the reader switches filters, or the pinned results have expired, the system calls `ExecuteDashboardQueries` for asynchronous execution, polls `GetDashboardExecution` until the status is `SUCCEEDED`, and then calls `GetDashboardExecutionResult` to read the data.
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
// - You can query by `DashboardId` or `Name` (mutually exclusive; do not specify both). If `IncludeContent` is not specified or is set to `false`, only the lightweight `Dashboard` metadata is returned.
//
// - When `IncludeContent` is set to `true`, the response parameters are filtered based on the permissions of the caller:
//
//   - All authorized roles (`READ`, `EDIT`, and `OWNER`) return the server-compiled secure runtime content `Content`, host configurations (`ViewMode`, `RefreshPolicy`, `RefreshIntervalSeconds`, `TimeZone`, `Filters`, `InsightSlots`, `HasUnpublishedChanges`, `PublishedVersion`, and `DataUpdateTime`), and the binding and pinned result references for each query.
//
//   - Only the `EDIT` and `OWNER` roles return edit-mode fields (`Source`, `FilterValues`, `CommitMessage`, `ChangeOrigin`, `RestoredFromVersion`, `GmtCreate`, and `ConnectorId`, `Sql`, `Dialect`, and `ExecutionConfig` for each query). These fields are strictly excluded for the `READ` role, and `HasUnpublishedChanges` is always `false`.
//
// - Callers with only `READ` permissions can only read `PublishedVersion`. A `403 Forbidden.Dashboard` error is returned for unpublished versions, unauthorized access, non-existent `Name` values, or when a non-published `DashboardVersion` is specified.
//
// - Data reading loop: When `ViewMode` is `SNAPSHOT`, the system preferentially calls `GetDashboardExecutionResult` by using `Queries[].PinnedExecutionId` to read pinned data in pages. When `ViewMode` is `LIVE`, the reader switches filters, or the pinned results have expired, the system calls `ExecuteDashboardQueries` for asynchronous execution, polls `GetDashboardExecution` until the status is `SUCCEEDED`, and then calls `GetDashboardExecutionResult` to read the data.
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
// - This is a strictly read-only API operation and does not trigger any write or retroactive pinning operations.
//
// - Users with the `OWNER` or `EDIT` role can query the execution records of queries in the dashboard. Users with the `READ` role can only query the execution records that they initiated in the current `PublishedVersion`.
//
// - `Status` state machine description:
//
//   - Non-terminal states: `QUEUED` (queued) and `RUNNING` (executing or writing results). The caller can continue to poll.
//
//   - Terminal states: `SUCCEEDED` (execution succeeded, and you can call `GetDashboardExecutionResult` to read the results), `FAILED` (execution failed, see `Error` for details), `CANCELLED` (canceled), and `EXPIRED` (the execution deadline `DeadlineAt` is exceeded, and you must call `ExecuteDashboardQueries` again).
//
// - If the execution is initiated by `ExecuteDashboardQueries(AutoPin=true)`, the `AutoPinStatus` parameter is additionally returned. Valid values: `PENDING` (waiting for the entire batch to complete pinning), `PINNED` (the current batch is pinned), `SUPERSEDED` (overwritten by a newer batch), and `FAILED` (a failure or timeout occurred in the batch, or the pinning validation failed).
//
// - The `Error` object is returned only when the execution reaches a non-success terminal state or fails. You can use `Error.Retryable` to determine whether a retry is recommended.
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
// - This is a strictly read-only API operation and does not trigger any write or retroactive pinning operations.
//
// - Users with the `OWNER` or `EDIT` role can query the execution records of queries in the dashboard. Users with the `READ` role can only query the execution records that they initiated in the current `PublishedVersion`.
//
// - `Status` state machine description:
//
//   - Non-terminal states: `QUEUED` (queued) and `RUNNING` (executing or writing results). The caller can continue to poll.
//
//   - Terminal states: `SUCCEEDED` (execution succeeded, and you can call `GetDashboardExecutionResult` to read the results), `FAILED` (execution failed, see `Error` for details), `CANCELLED` (canceled), and `EXPIRED` (the execution deadline `DeadlineAt` is exceeded, and you must call `ExecuteDashboardQueries` again).
//
// - If the execution is initiated by `ExecuteDashboardQueries(AutoPin=true)`, the `AutoPinStatus` parameter is additionally returned. Valid values: `PENDING` (waiting for the entire batch to complete pinning), `PINNED` (the current batch is pinned), `SUPERSEDED` (overwritten by a newer batch), and `FAILED` (a failure or timeout occurred in the batch, or the pinning validation failed).
//
// - The `Error` object is returned only when the execution reaches a non-success terminal state or fails. You can use `Error.Retryable` to determine whether a retry is recommended.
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
// Retrieves the paginated tabular result data of a dashboard query execution.
//
// Description:
//
// - Permission rules:
//
//   - Callers with only `READ` permissions can read the execution results pinned to the current published version (`PinnedExecutionId`), as well as the real-time or filter-switching query results they initiated in the current published version. Querying other execution IDs returns `404 Execution.NotFound`.
//
//   - Callers with `OWNER` or `EDIT` permissions can read published results and successful trial run results that are not yet pinned.
//
// - Only execution results with the `SUCCEEDED` status are readable. If the execution is not finished, `409 Execution.NotFinished` is returned. If the result has expired, `409 Execution.ResultExpired` is returned.
//
// - `Rows` is a JSON string of a two-dimensional array. The elements in each row correspond one-to-one with the column order in `Columns`. Cell types can be string, number, Boolean, or `null`. `DECIMAL` values are uniformly output as strings, and `DATETIME` values are uniformly output in ISO 8601 UTC format.
//
// - Use `NextToken` (an opaque pagination token returned by the server) and `MaxResults` (1 to 500 rows per page, default 100) for pagination. Do not pass `NextToken` when querying the first page. `NextToken` is empty or not returned when there are no more rows.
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
// Retrieves the paginated tabular result data of a dashboard query execution.
//
// Description:
//
// - Permission rules:
//
//   - Callers with only `READ` permissions can read the execution results pinned to the current published version (`PinnedExecutionId`), as well as the real-time or filter-switching query results they initiated in the current published version. Querying other execution IDs returns `404 Execution.NotFound`.
//
//   - Callers with `OWNER` or `EDIT` permissions can read published results and successful trial run results that are not yet pinned.
//
// - Only execution results with the `SUCCEEDED` status are readable. If the execution is not finished, `409 Execution.NotFinished` is returned. If the result has expired, `409 Execution.ResultExpired` is returned.
//
// - `Rows` is a JSON string of a two-dimensional array. The elements in each row correspond one-to-one with the column order in `Columns`. Cell types can be string, number, Boolean, or `null`. `DECIMAL` values are uniformly output as strings, and `DATETIME` values are uniformly output in ISO 8601 UTC format.
//
// - Use `NextToken` (an opaque pagination token returned by the server) and `MaxResults` (1 to 500 rows per page, default 100) for pagination. Do not pass `NextToken` when querying the first page. `NextToken` is empty or not returned when there are no more rows.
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
// Queries the details of an operator task.
//
// Description:
//
// - Queries the details of a fully managed embodied operator node under the current tenant by TaskId, including the execute status, normalized freeze input, effective business parameters, progress counts, error message, and the customer-accessible result folder.
//
// - Enforces strict tenant isolation: returns 404 ResourceNotFound if the node does not exist or does not belong to the current primary account.
//
// - When OutputUri is explicitly specified for a single-video quality inspection node, the report is written to this folder with the file name <TaskId>.json. When querying node details, OutputUri returns the folder where the report is located. If no folder is specified or batch input is used, refer to the actual result folder returned. This field is not returned for nodes that use platform-managed storage.
//
// - Signed query parameters and platform-managed paths in Input are desensitized or omitted. If VersionId is omitted when committing in DATASET_VERSION pattern, the actual freeze version identity during the acceptance phase is echoed here.
//
// - Progress is returned only for embodied_precheck_mc after the logical detailed list is freeze and verified. It is omitted for other operators or when the checklist is not ready.
//
// - ResultStatus and ResultErrorCode independently reflect the artifact archiving status and do not override the node execute status State and the node failed code ErrorCode. If Name is not specified during creation, TaskId is returned.
//
// @param request - GetEmbodiedOperatorTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetEmbodiedOperatorTaskResponse
func (client *Client) GetEmbodiedOperatorTaskWithOptions(request *GetEmbodiedOperatorTaskRequest, runtime *dara.RuntimeOptions) (_result *GetEmbodiedOperatorTaskResponse, _err error) {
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
		Action:      dara.String("GetEmbodiedOperatorTask"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetEmbodiedOperatorTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of an operator task.
//
// Description:
//
// - Queries the details of a fully managed embodied operator node under the current tenant by TaskId, including the execute status, normalized freeze input, effective business parameters, progress counts, error message, and the customer-accessible result folder.
//
// - Enforces strict tenant isolation: returns 404 ResourceNotFound if the node does not exist or does not belong to the current primary account.
//
// - When OutputUri is explicitly specified for a single-video quality inspection node, the report is written to this folder with the file name <TaskId>.json. When querying node details, OutputUri returns the folder where the report is located. If no folder is specified or batch input is used, refer to the actual result folder returned. This field is not returned for nodes that use platform-managed storage.
//
// - Signed query parameters and platform-managed paths in Input are desensitized or omitted. If VersionId is omitted when committing in DATASET_VERSION pattern, the actual freeze version identity during the acceptance phase is echoed here.
//
// - Progress is returned only for embodied_precheck_mc after the logical detailed list is freeze and verified. It is omitted for other operators or when the checklist is not ready.
//
// - ResultStatus and ResultErrorCode independently reflect the artifact archiving status and do not override the node execute status State and the node failed code ErrorCode. If Name is not specified during creation, TaskId is returned.
//
// @param request - GetEmbodiedOperatorTaskRequest
//
// @return GetEmbodiedOperatorTaskResponse
func (client *Client) GetEmbodiedOperatorTask(request *GetEmbodiedOperatorTaskRequest) (_result *GetEmbodiedOperatorTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetEmbodiedOperatorTaskResponse{}
	_body, _err := client.GetEmbodiedOperatorTaskWithOptions(request, runtime)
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
// Performs a paging query for session summaries, which the caller can invoke to select or resume existing sessions.
//
// Description:
//
// You can filter sessions by agent name. Omit `Params.NextToken` for the first page. To continue querying, keep the filter conditions and page size unchanged, and pass the `JsonRpcResponse.Result.NextToken` returned from the previous page as is to `Params.NextToken`. Pagination ends when it is not returned or is empty.
//
// The list returns session summaries such as session ID, title, and time, but does not provide the final state of turn execution. After selecting a session, you can use `GetAgentSession` to query details or `LoadAgentSession` to load history.
//
// `Params` in the request, and `JsonRpcResponse` and `Result` in the response are explicit objects. The pagination field `MaxResults` is of the `integer<int32>` type, and `NextToken` is of the `string` type. `SessionList` retains the `any` type. For session summary fields, see the supplementary description.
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
// Performs a paging query for session summaries, which the caller can invoke to select or resume existing sessions.
//
// Description:
//
// You can filter sessions by agent name. Omit `Params.NextToken` for the first page. To continue querying, keep the filter conditions and page size unchanged, and pass the `JsonRpcResponse.Result.NextToken` returned from the previous page as is to `Params.NextToken`. Pagination ends when it is not returned or is empty.
//
// The list returns session summaries such as session ID, title, and time, but does not provide the final state of turn execution. After selecting a session, you can use `GetAgentSession` to query details or `LoadAgentSession` to load history.
//
// `Params` in the request, and `JsonRpcResponse` and `Result` in the response are explicit objects. The pagination field `MaxResults` is of the `integer<int32>` type, and `NextToken` is of the `string` type. `SessionList` retains the `any` type. For session summary fields, see the supplementary description.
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
// Performs a paged query for agents visible to the current identity by using paging.
//
// Description:
//
// - By default, returns official agents provided by the platform and tenant agents visible to the current identity.
//
// - If `Scope=SYSTEM`, only official agents are queried. If `Scope=CUSTOM`, only custom agents are queried.
//
// - Supports both cursor-based pagination and page number-based pagination. When using cursor-based pagination, pass the `NextToken` value exactly as returned in the next request, and keep the calling identity, filter conditions, and `MaxResults` unchanged.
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

	if !dara.IsNil(request.Tag) {
		query["Tag"] = request.Tag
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
// Performs a paged query for agents visible to the current identity by using paging.
//
// Description:
//
// - By default, returns official agents provided by the platform and tenant agents visible to the current identity.
//
// - If `Scope=SYSTEM`, only official agents are queried. If `Scope=CUSTOM`, only custom agents are queried.
//
// - Supports both cursor-based pagination and page number-based pagination. When using cursor-based pagination, pass the `NextToken` value exactly as returned in the next request, and keep the calling identity, filter conditions, and `MaxResults` unchanged.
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
// - Cursor-based pagination is used. If the response returns a non-empty `NextToken`, use it as the `NextToken` for the next request to retrieve more results. If no more results are available, `NextToken` is empty or not returned.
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
// - Cursor-based pagination is used. If the response returns a non-empty `NextToken`, use it as the `NextToken` for the next request to retrieve more results. If no more results are available, `NextToken` is empty or not returned.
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
// Queries the list of dashboards accessible to the current caller by using paging.
//
// Description:
//
// - Returns only dashboards that the current caller has permissions to access: dashboards with `OWNER` or `EDIT` permissions are visible, while dashboards with only `READ` permission are visible only if at least one version has been published.
//
// - Supports exact match by `Name`, substring match by `Keyword` on the display title (or URL name if no title is set), and sorting by update time or creation time.
//
// - Uses cursor-based pagination: when the response returns a non-empty `NextToken`, pass it as the `NextToken` in the next request to fetch the next page. When there are no more results, `NextToken` is empty or not returned.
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
// Queries the list of dashboards accessible to the current caller by using paging.
//
// Description:
//
// - Returns only dashboards that the current caller has permissions to access: dashboards with `OWNER` or `EDIT` permissions are visible, while dashboards with only `READ` permission are visible only if at least one version has been published.
//
// - Supports exact match by `Name`, substring match by `Keyword` on the display title (or URL name if no title is set), and sorting by update time or creation time.
//
// - Uses cursor-based pagination: when the response returns a non-empty `NextToken`, pass it as the `NextToken` in the next request to fetch the next page. When there are no more results, `NextToken` is empty or not returned.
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
// Queries the employee business identity mapping list.
//
// Description:
//
// - Performs a paged query to retrieve the mapping records and statistical summary of members (including platform users and RAM roles) and business system user IDs under a specified data source permission integration.
//
// - You must specify either IntegrationId or ConnectorId in the request. If UserSourceId is omitted, the default business identity system of the current database is queried.
//
// - Supports combined filtering by organization group (GroupId), attach status (MappingStatus), and keyword (Keyword). The results also expose the associated employee ID (EmployeeId) and corporate mailbox (Email) of the members through synchronization to facilitate automated reconciliation.
//
// - When paging, pass the NextToken returned from the previous page and keep the other filter conditions unchanged. An empty character string for the returned NextToken indicates the last page.
//
// ## Request example
//
// ```json
//
// {
//
//	"IntegrationId": "dpint_01j8example001",
//
//	"UserSourceId": "dpus_01j8example001",
//
//	"MappingStatus": "mapped",
//
//	"MaxResults": 20
//
// }
//
// ```
//
// ## Successful response example
//
// ```json
//
// {
//
//	"Items": [
//
//	  {
//
//	    "PrincipalType": "User",
//
//	    "PrincipalId": "ada-1000000000000001",
//
//	    "DisplayName": "Zhang San",
//
//	    "EmployeeId": "084102",
//
//	    "Email": "zhangsan@example.com",
//
//	    "DepartmentNames": [
//
//	      "East China Sales Department",
//
//	      "Retail Operations Group"
//
//	    ],
//
//	    "EngineUser": "ada_u_01j8example001",
//
//	    "UserSourceId": "dpus_01j8example001",
//
//	    "CustomerUserId": "emp_001",
//
//	    "UserSourceBindings": [
//
//	      {
//
//	        "UserSourceId": "dpus_01j8example001",
//
//	        "UserSourceName": "Retail ERP Account System",
//
//	        "CustomerUserId": "emp_001",
//
//	        "Revision": 3
//
//	      }
//
//	    ],
//
//	    "AuthorizedTableCount": 5,
//
//	    "Revision": 3
//
//	  }
//
//	],
//
//	"Summary": {
//
//	  "TotalCount": 120,
//
//	  "MappedCount": 98,
//
//	  "UnmappedCount": 22
//
//	},
//
//	"MaxResults": 20,
//
//	"NextToken": "",
//
//	"RequestId": "0A1B2C3D-4E5F-6789-ABCD-EF0123456789"
//
// }
//
// ```
//
// @param request - ListDataPermissionCustomerIdentitiesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDataPermissionCustomerIdentitiesResponse
func (client *Client) ListDataPermissionCustomerIdentitiesWithOptions(request *ListDataPermissionCustomerIdentitiesRequest, runtime *dara.RuntimeOptions) (_result *ListDataPermissionCustomerIdentitiesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConnectorId) {
		query["ConnectorId"] = request.ConnectorId
	}

	if !dara.IsNil(request.GroupId) {
		query["GroupId"] = request.GroupId
	}

	if !dara.IsNil(request.IntegrationId) {
		query["IntegrationId"] = request.IntegrationId
	}

	if !dara.IsNil(request.Keyword) {
		query["Keyword"] = request.Keyword
	}

	if !dara.IsNil(request.MappingStatus) {
		query["MappingStatus"] = request.MappingStatus
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.UserSourceId) {
		query["UserSourceId"] = request.UserSourceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDataPermissionCustomerIdentities"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDataPermissionCustomerIdentitiesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the employee business identity mapping list.
//
// Description:
//
// - Performs a paged query to retrieve the mapping records and statistical summary of members (including platform users and RAM roles) and business system user IDs under a specified data source permission integration.
//
// - You must specify either IntegrationId or ConnectorId in the request. If UserSourceId is omitted, the default business identity system of the current database is queried.
//
// - Supports combined filtering by organization group (GroupId), attach status (MappingStatus), and keyword (Keyword). The results also expose the associated employee ID (EmployeeId) and corporate mailbox (Email) of the members through synchronization to facilitate automated reconciliation.
//
// - When paging, pass the NextToken returned from the previous page and keep the other filter conditions unchanged. An empty character string for the returned NextToken indicates the last page.
//
// ## Request example
//
// ```json
//
// {
//
//	"IntegrationId": "dpint_01j8example001",
//
//	"UserSourceId": "dpus_01j8example001",
//
//	"MappingStatus": "mapped",
//
//	"MaxResults": 20
//
// }
//
// ```
//
// ## Successful response example
//
// ```json
//
// {
//
//	"Items": [
//
//	  {
//
//	    "PrincipalType": "User",
//
//	    "PrincipalId": "ada-1000000000000001",
//
//	    "DisplayName": "Zhang San",
//
//	    "EmployeeId": "084102",
//
//	    "Email": "zhangsan@example.com",
//
//	    "DepartmentNames": [
//
//	      "East China Sales Department",
//
//	      "Retail Operations Group"
//
//	    ],
//
//	    "EngineUser": "ada_u_01j8example001",
//
//	    "UserSourceId": "dpus_01j8example001",
//
//	    "CustomerUserId": "emp_001",
//
//	    "UserSourceBindings": [
//
//	      {
//
//	        "UserSourceId": "dpus_01j8example001",
//
//	        "UserSourceName": "Retail ERP Account System",
//
//	        "CustomerUserId": "emp_001",
//
//	        "Revision": 3
//
//	      }
//
//	    ],
//
//	    "AuthorizedTableCount": 5,
//
//	    "Revision": 3
//
//	  }
//
//	],
//
//	"Summary": {
//
//	  "TotalCount": 120,
//
//	  "MappedCount": 98,
//
//	  "UnmappedCount": 22
//
//	},
//
//	"MaxResults": 20,
//
//	"NextToken": "",
//
//	"RequestId": "0A1B2C3D-4E5F-6789-ABCD-EF0123456789"
//
// }
//
// ```
//
// @param request - ListDataPermissionCustomerIdentitiesRequest
//
// @return ListDataPermissionCustomerIdentitiesResponse
func (client *Client) ListDataPermissionCustomerIdentities(request *ListDataPermissionCustomerIdentitiesRequest) (_result *ListDataPermissionCustomerIdentitiesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListDataPermissionCustomerIdentitiesResponse{}
	_body, _err := client.ListDataPermissionCustomerIdentitiesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the authorization data list for a permission granularity.
//
// Description:
//
// - Performs a paged query to retrieve the authorization data details for a specified permission granularity in the managed authorization table of the destination database, and returns the permission dimension definitions (`Slots`), managed table name (`ManagedTableName`), and total row count (`TotalCount`) for the granularity.
//
// - Supports exact filtering by `CustomerUserId` or fuzzy search by `Keyword` across business system user IDs, dimension values, and remarks.
//
// - When paginating, pass the `NextToken` returned from the previous page and keep the filter conditions unchanged. An empty string for `NextToken` indicates that the last page is reached.
//
// ## Additional response parameter descriptions
//
// ### `Rows[].Dimensions`
//
// | Name | Type | Description | Example |
//
// | --- | --- | --- | --- |
//
// | `<Dimension code>` | any | The key corresponds one-to-one with `Slots[].Key` of the current granularity. The value is text (`DataType=text`, which can be `*` when `AllowWildcard=true` is enabled) or a 64-bit integer (`DataType=bigint`). | `"East China"` |
//
// ## Request example
//
// ```json
//
// {
//
//	"GranularityId": "dpgran_01j8example001",
//
//	"CustomerUserId": "emp_001",
//
//	"MaxResults": 20
//
// }
//
// ```
//
// ## Sample success response
//
// ```json
//
// {
//
//	"GranularityId": "dpgran_01j8example001",
//
//	"ManagedTableName": "ada_security.perm_dpgran_01j8example001",
//
//	"Slots": [
//
//	  {
//
//	    "Key": "region_code",
//
//	    "Label": "Sales region",
//
//	    "DataType": "text",
//
//	    "AllowWildcard": true
//
//	  },
//
//	  {
//
//	    "Key": "brand_id",
//
//	    "Label": "Brand ID",
//
//	    "DataType": "bigint",
//
//	    "AllowWildcard": false
//
//	  }
//
//	],
//
//	"Rows": [
//
//	  {
//
//	    "CustomerUserId": "emp_001",
//
//	    "MatchedPrincipals": [
//
//	      {
//
//	        "PrincipalType": "User",
//
//	        "PrincipalId": "ada-1000000000000001",
//
//	        "DisplayName": "Zhang San"
//
//	      }
//
//	    ],
//
//	    "Dimensions": {
//
//	      "region_code": "East China",
//
//	      "brand_id": 1001
//
//	    },
//
//	    "Remark": "Store authorization for the East China region",
//
//	    "LastRequestId": "0A1B2C3D-4E5F-6789-ABCD-EF0123456789",
//
//	    "UpdatedAtMs": 1788332400000
//
//	  }
//
//	],
//
//	"TotalCount": 1,
//
//	"MaxResults": 20,
//
//	"NextToken": "",
//
//	"RequestId": "0A1B2C3D-4E5F-6789-ABCD-EF0123456789"
//
// }
//
// ```
//
// @param request - ListDataPermissionGranularityRowsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDataPermissionGranularityRowsResponse
func (client *Client) ListDataPermissionGranularityRowsWithOptions(request *ListDataPermissionGranularityRowsRequest, runtime *dara.RuntimeOptions) (_result *ListDataPermissionGranularityRowsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CustomerUserId) {
		query["CustomerUserId"] = request.CustomerUserId
	}

	if !dara.IsNil(request.GranularityId) {
		query["GranularityId"] = request.GranularityId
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

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDataPermissionGranularityRows"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDataPermissionGranularityRowsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the authorization data list for a permission granularity.
//
// Description:
//
// - Performs a paged query to retrieve the authorization data details for a specified permission granularity in the managed authorization table of the destination database, and returns the permission dimension definitions (`Slots`), managed table name (`ManagedTableName`), and total row count (`TotalCount`) for the granularity.
//
// - Supports exact filtering by `CustomerUserId` or fuzzy search by `Keyword` across business system user IDs, dimension values, and remarks.
//
// - When paginating, pass the `NextToken` returned from the previous page and keep the filter conditions unchanged. An empty string for `NextToken` indicates that the last page is reached.
//
// ## Additional response parameter descriptions
//
// ### `Rows[].Dimensions`
//
// | Name | Type | Description | Example |
//
// | --- | --- | --- | --- |
//
// | `<Dimension code>` | any | The key corresponds one-to-one with `Slots[].Key` of the current granularity. The value is text (`DataType=text`, which can be `*` when `AllowWildcard=true` is enabled) or a 64-bit integer (`DataType=bigint`). | `"East China"` |
//
// ## Request example
//
// ```json
//
// {
//
//	"GranularityId": "dpgran_01j8example001",
//
//	"CustomerUserId": "emp_001",
//
//	"MaxResults": 20
//
// }
//
// ```
//
// ## Sample success response
//
// ```json
//
// {
//
//	"GranularityId": "dpgran_01j8example001",
//
//	"ManagedTableName": "ada_security.perm_dpgran_01j8example001",
//
//	"Slots": [
//
//	  {
//
//	    "Key": "region_code",
//
//	    "Label": "Sales region",
//
//	    "DataType": "text",
//
//	    "AllowWildcard": true
//
//	  },
//
//	  {
//
//	    "Key": "brand_id",
//
//	    "Label": "Brand ID",
//
//	    "DataType": "bigint",
//
//	    "AllowWildcard": false
//
//	  }
//
//	],
//
//	"Rows": [
//
//	  {
//
//	    "CustomerUserId": "emp_001",
//
//	    "MatchedPrincipals": [
//
//	      {
//
//	        "PrincipalType": "User",
//
//	        "PrincipalId": "ada-1000000000000001",
//
//	        "DisplayName": "Zhang San"
//
//	      }
//
//	    ],
//
//	    "Dimensions": {
//
//	      "region_code": "East China",
//
//	      "brand_id": 1001
//
//	    },
//
//	    "Remark": "Store authorization for the East China region",
//
//	    "LastRequestId": "0A1B2C3D-4E5F-6789-ABCD-EF0123456789",
//
//	    "UpdatedAtMs": 1788332400000
//
//	  }
//
//	],
//
//	"TotalCount": 1,
//
//	"MaxResults": 20,
//
//	"NextToken": "",
//
//	"RequestId": "0A1B2C3D-4E5F-6789-ABCD-EF0123456789"
//
// }
//
// ```
//
// @param request - ListDataPermissionGranularityRowsRequest
//
// @return ListDataPermissionGranularityRowsResponse
func (client *Client) ListDataPermissionGranularityRows(request *ListDataPermissionGranularityRowsRequest) (_result *ListDataPermissionGranularityRowsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListDataPermissionGranularityRowsResponse{}
	_body, _err := client.ListDataPermissionGranularityRowsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of operator tasks.
//
// Description:
//
// - Performs a paged query for the summary of embodied operator nodes under the current tenant. The results are sorted in descending order by acceptance time.
//
// - Supports combined filtering by `OperatorId`, `Keyword`, and `Statuses`. All filters are applied before paging. Omit the corresponding parameters if filtering is not required.
//
// - The `NextToken` is attached to the current invoke operation and the set of filter conditions. You can adjust `MaxResults` when fetching the next page, but changing any filter condition invalidates the original token and returns a `400 InvalidNextToken` error.
//
// - The default value of `MaxResults` is `20`. If you pass `0`, the default value is used. If you pass a value greater than `100`, it is processed as `100`.
//
// - If undeclared or duplicate query parameters are passed, a `400 InvalidParameter` error is returned.
//
// @param request - ListEmbodiedOperatorTasksRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListEmbodiedOperatorTasksResponse
func (client *Client) ListEmbodiedOperatorTasksWithOptions(request *ListEmbodiedOperatorTasksRequest, runtime *dara.RuntimeOptions) (_result *ListEmbodiedOperatorTasksResponse, _err error) {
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

	if !dara.IsNil(request.OperatorId) {
		query["OperatorId"] = request.OperatorId
	}

	if !dara.IsNil(request.Statuses) {
		query["Statuses"] = request.Statuses
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListEmbodiedOperatorTasks"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListEmbodiedOperatorTasksResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of operator tasks.
//
// Description:
//
// - Performs a paged query for the summary of embodied operator nodes under the current tenant. The results are sorted in descending order by acceptance time.
//
// - Supports combined filtering by `OperatorId`, `Keyword`, and `Statuses`. All filters are applied before paging. Omit the corresponding parameters if filtering is not required.
//
// - The `NextToken` is attached to the current invoke operation and the set of filter conditions. You can adjust `MaxResults` when fetching the next page, but changing any filter condition invalidates the original token and returns a `400 InvalidNextToken` error.
//
// - The default value of `MaxResults` is `20`. If you pass `0`, the default value is used. If you pass a value greater than `100`, it is processed as `100`.
//
// - If undeclared or duplicate query parameters are passed, a `400 InvalidParameter` error is returned.
//
// @param request - ListEmbodiedOperatorTasksRequest
//
// @return ListEmbodiedOperatorTasksResponse
func (client *Client) ListEmbodiedOperatorTasks(request *ListEmbodiedOperatorTasksRequest) (_result *ListEmbodiedOperatorTasksResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListEmbodiedOperatorTasksResponse{}
	_body, _err := client.ListEmbodiedOperatorTasksWithOptions(request, runtime)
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
// - When resuming from a disconnection, pass back the actually received cursor, event epoch, and turn ID. History and increments may be returned simultaneously. Existing pages should be rebuilt or deduplicated based on the confirmed cursor. Do not directly append all returned data.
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
// - When resuming from a disconnection, pass back the actually received cursor, event epoch, and turn ID. History and increments may be returned simultaneously. Existing pages should be rebuilt or deduplicated based on the confirmed cursor. Do not directly append all returned data.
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
// - When resuming from a disconnection, pass back the actually received cursor, event epoch, and turn ID. History and increments may be returned simultaneously. Existing pages should be rebuilt or deduplicated based on the confirmed cursor. Do not directly append all returned data.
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
// - If an execution or pending interaction is already in progress, the default call path rejects new prompts. After receiving an approval or Q&A notification, submit the selection or answer through ReplyAgentSession before you continue reading the original stream.
//
// - A connection interruption does not cancel the execution. If the result is unknown, call LoadAgentSession to resume reading. Submitting a prompt repeatedly may generate new messages. Duplicate Id values are not deduplicated.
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
// - If an execution or pending interaction is already in progress, the default call path rejects new prompts. After receiving an approval or Q&A notification, submit the selection or answer through ReplyAgentSession before you continue reading the original stream.
//
// - A connection interruption does not cancel the execution. If the result is unknown, call LoadAgentSession to resume reading. Submitting a prompt repeatedly may generate new messages. Duplicate Id values are not deduplicated.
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
// - If an execution or pending interaction is already in progress, the default call path rejects new prompts. After receiving an approval or Q&A notification, submit the selection or answer through ReplyAgentSession before you continue reading the original stream.
//
// - A connection interruption does not cancel the execution. If the result is unknown, call LoadAgentSession to resume reading. Submitting a prompt repeatedly may generate new messages. Duplicate Id values are not deduplicated.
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
// Publishes a specified version of a dashboard as a publicly visible version.
//
// Description:
//
// - Requires OWNER or EDIT permissions. Returns 403 Forbidden.Dashboard if you lack the required permissions.
//
// - When the target version is in snapshot pattern (viewMode: "snapshot"), all queries in the version must have been executed by using ExecuteDashboardQueries (Settings: AutoPin=true) and their valid results must be automatically pinned. The results must also meet the output contract and budget limits. Returns 409 Dashboard.ResultsNotPinned if any query lacks pinned valid results, and returns 400 InvalidParameter if the pinned results do not meet the output contract or budget limits. In real-time mode (viewMode: "live"), query results do not need to be pinned in advance.
//
// - Blank HTML dashboards (with no valid display content and no query definitions) cannot be published. The invoke returns 409 Conflict.
//
// - Uses ExpectedRevision for optimistic concurrent control. Returns 409 Conflict.ResourceVersion if the dashboard has been modified by another request.
//
// - After a successful publish, invokers with only READ permissions can read the published version and its compiled runtime content by using GetDashboard (Settings: IncludeContent=true).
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
// Publishes a specified version of a dashboard as a publicly visible version.
//
// Description:
//
// - Requires OWNER or EDIT permissions. Returns 403 Forbidden.Dashboard if you lack the required permissions.
//
// - When the target version is in snapshot pattern (viewMode: "snapshot"), all queries in the version must have been executed by using ExecuteDashboardQueries (Settings: AutoPin=true) and their valid results must be automatically pinned. The results must also meet the output contract and budget limits. Returns 409 Dashboard.ResultsNotPinned if any query lacks pinned valid results, and returns 400 InvalidParameter if the pinned results do not meet the output contract or budget limits. In real-time mode (viewMode: "live"), query results do not need to be pinned in advance.
//
// - Blank HTML dashboards (with no valid display content and no query definitions) cannot be published. The invoke returns 409 Conflict.
//
// - Uses ExpectedRevision for optimistic concurrent control. Returns 409 Conflict.ResourceVersion if the dashboard has been modified by another request.
//
// - After a successful publish, invokers with only READ permissions can read the published version and its compiled runtime content by using GetDashboard (Settings: IncludeContent=true).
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
// Overwrites the authorization data for a user at a specified permission granularity.
//
// Description:
//
// - Overwrites all authorization data for a specified business system user ID (`CustomerUserId`) at the permission granularity with the target full set. This is applicable to scenarios such as employee transfers, permission changes, or permission revocation upon resignation.
//
// - `Rows` supports 0 to 2,000 rows per request. Passing an empty array `[]` clears all authorization data for the user at this permission granularity.
//
// - The `Dimensions` of each row must contain all dimension codes defined for the permission granularity, and the value types and wildcard configurations must meet the granularity definition. If any row fails validation, the entire overwrite operation is rejected, and the original authorization data remains unchanged.
//
// - If the optional parameter `IntegrationId` is provided, the server additionally verifies the ownership relationship between `GranularityId` and the permission integration.
//
// ## Additional request parameter descriptions.
//
// ### `Rows[].Dimensions`
//
// | Name | Type | Description | Example |
//
// | --- | --- | --- | --- |
//
// | `<Dimension code>` | any | Required. The key must correspond one-to-one with `Slots[].Key` in the permission granularity definition. For `text` dimensions, pass a non-empty string (pass `*` when wildcards are enabled). For `bigint` dimensions, pass a 64-bit integer. | `"East China"` |
//
// ## Sample request
//
// ```json
//
// {
//
//	"IntegrationId": "dpint_01j8example001",
//
//	"GranularityId": "dpgran_01j8example001",
//
//	"CustomerUserId": "emp_001",
//
//	"Rows": [
//
//	  {
//
//	    "Dimensions": {
//
//	      "region_code": "East China",
//
//	      "brand_id": 1001
//
//	    },
//
//	    "Remark": "All brands in East China region"
//
//	  },
//
//	  {
//
//	    "Dimensions": {
//
//	      "region_code": "South China",
//
//	      "brand_id": 1002
//
//	    },
//
//	    "Remark": "South China region collaboration"
//
//	  }
//
//	]
//
// }
//
// ```
//
// ## Sample success response
//
// ```json
//
// {
//
//	"Success": true,
//
//	"GranularityId": "dpgran_01j8example001",
//
//	"CustomerUserId": "emp_001",
//
//	"PreviousRowCount": 1,
//
//	"CurrentRowCount": 2,
//
//	"AddedCount": 1,
//
//	"RemovedCount": 0,
//
//	"RequestId": "0A1B2C3D-4E5F-6789-ABCD-EF0123456789"
//
// }
//
// ```
//
// @param tmpReq - ReplaceDataPermissionUserGranularityRowsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ReplaceDataPermissionUserGranularityRowsResponse
func (client *Client) ReplaceDataPermissionUserGranularityRowsWithOptions(tmpReq *ReplaceDataPermissionUserGranularityRowsRequest, runtime *dara.RuntimeOptions) (_result *ReplaceDataPermissionUserGranularityRowsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ReplaceDataPermissionUserGranularityRowsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Rows) {
		request.RowsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Rows, dara.String("Rows"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CustomerUserId) {
		body["CustomerUserId"] = request.CustomerUserId
	}

	if !dara.IsNil(request.GranularityId) {
		body["GranularityId"] = request.GranularityId
	}

	if !dara.IsNil(request.IntegrationId) {
		body["IntegrationId"] = request.IntegrationId
	}

	if !dara.IsNil(request.RowsShrink) {
		body["Rows"] = request.RowsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ReplaceDataPermissionUserGranularityRows"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ReplaceDataPermissionUserGranularityRowsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Overwrites the authorization data for a user at a specified permission granularity.
//
// Description:
//
// - Overwrites all authorization data for a specified business system user ID (`CustomerUserId`) at the permission granularity with the target full set. This is applicable to scenarios such as employee transfers, permission changes, or permission revocation upon resignation.
//
// - `Rows` supports 0 to 2,000 rows per request. Passing an empty array `[]` clears all authorization data for the user at this permission granularity.
//
// - The `Dimensions` of each row must contain all dimension codes defined for the permission granularity, and the value types and wildcard configurations must meet the granularity definition. If any row fails validation, the entire overwrite operation is rejected, and the original authorization data remains unchanged.
//
// - If the optional parameter `IntegrationId` is provided, the server additionally verifies the ownership relationship between `GranularityId` and the permission integration.
//
// ## Additional request parameter descriptions.
//
// ### `Rows[].Dimensions`
//
// | Name | Type | Description | Example |
//
// | --- | --- | --- | --- |
//
// | `<Dimension code>` | any | Required. The key must correspond one-to-one with `Slots[].Key` in the permission granularity definition. For `text` dimensions, pass a non-empty string (pass `*` when wildcards are enabled). For `bigint` dimensions, pass a 64-bit integer. | `"East China"` |
//
// ## Sample request
//
// ```json
//
// {
//
//	"IntegrationId": "dpint_01j8example001",
//
//	"GranularityId": "dpgran_01j8example001",
//
//	"CustomerUserId": "emp_001",
//
//	"Rows": [
//
//	  {
//
//	    "Dimensions": {
//
//	      "region_code": "East China",
//
//	      "brand_id": 1001
//
//	    },
//
//	    "Remark": "All brands in East China region"
//
//	  },
//
//	  {
//
//	    "Dimensions": {
//
//	      "region_code": "South China",
//
//	      "brand_id": 1002
//
//	    },
//
//	    "Remark": "South China region collaboration"
//
//	  }
//
//	]
//
// }
//
// ```
//
// ## Sample success response
//
// ```json
//
// {
//
//	"Success": true,
//
//	"GranularityId": "dpgran_01j8example001",
//
//	"CustomerUserId": "emp_001",
//
//	"PreviousRowCount": 1,
//
//	"CurrentRowCount": 2,
//
//	"AddedCount": 1,
//
//	"RemovedCount": 0,
//
//	"RequestId": "0A1B2C3D-4E5F-6789-ABCD-EF0123456789"
//
// }
//
// ```
//
// @param request - ReplaceDataPermissionUserGranularityRowsRequest
//
// @return ReplaceDataPermissionUserGranularityRowsResponse
func (client *Client) ReplaceDataPermissionUserGranularityRows(request *ReplaceDataPermissionUserGranularityRowsRequest) (_result *ReplaceDataPermissionUserGranularityRowsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ReplaceDataPermissionUserGranularityRowsResponse{}
	_body, _err := client.ReplaceDataPermissionUserGranularityRowsWithOptions(request, runtime)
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
// - The restoration does not overwrite or delete historical versions. Instead, it creates a new incremented version based on the author source, filter values, and valid query bindings of the target historical version. The `ChangeOrigin` of the new version is recorded as `MANUAL`, and the `RestoredFromVersion` is recorded as the source version number.
//
// - You must have `OWNER` or `EDIT` permissions. If you do not have the required permissions, a `403 Forbidden.Dashboard` error is returned.
//
// - Optimistic concurrency control is implemented by using `ExpectedRevision`. If the dashboard has been modified by another request, a `409 Conflict.ResourceVersion` error is returned.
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
// - The restoration does not overwrite or delete historical versions. Instead, it creates a new incremented version based on the author source, filter values, and valid query bindings of the target historical version. The `ChangeOrigin` of the new version is recorded as `MANUAL`, and the `RestoredFromVersion` is recorded as the source version number.
//
// - You must have `OWNER` or `EDIT` permissions. If you do not have the required permissions, a `403 Forbidden.Dashboard` error is returned.
//
// - Optimistic concurrency control is implemented by using `ExpectedRevision`. If the dashboard has been modified by another request, a `409 Conflict.ResourceVersion` error is returned.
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
// Submits an operator task.
//
// Description:
//
// - Submits a fully managed embodied operator task. Currently, `embodied_precheck_mc` (post-collection video quality check, default version `v1.0.0`) is publicly available.
//
// - A successful acceptance only indicates that the task has been created and a `TaskId` and an initial `State` (typically `accepted`) are returned. It does not mean that the remote execution is complete. Use `GetEmbodiedOperatorTask` to query the execution status, progress, and actual result directory.
//
// - `ClientToken` provides idempotency protection at the main account and caller dimension. Replaying a request with the same business parameters returns the original task. Reusing the same token with different business parameters returns `409 EmbodiedOperator.IdempotencyConflict`.
//
// - The task creation operation verifies the operator access permissions for the main account. If the account is not in the whitelist, `403 EmbodiedOperator.AccessDenied` is returned. The system also verifies the commercial activation and readiness status of the MaxCompute operator in the current region. If the operator is not activated, suspended, or not ready, `409 McOperatorProductNotOpened`, `McOperatorProductInactive`, or `EmbodiedOperator.McProductNotReady` is returned, respectively.
//
// - `TargetSourceId` is only allowed for native OSS HTTPS signed videos (`OSS_VIDEO` without `SourceId`) or read-only public datasets (`DATASET_VERSION`) of `embodied_precheck_mc`. It is used to write outputs to a writable OSS data source owned by the customer. Passing this parameter for other input patterns returns `400 InvalidParameter`. For the preceding two input types, if only the customer `OutputUri` is specified without `TargetSourceId`, `403 Forbidden` is returned. After `TargetSourceId` is specified, the platform also stages the input video to the target customer OSS. Evaluate the storage usage and write permissions accordingly.
//
// - For a single-video quality check task (`OSS_VIDEO`), if `OutputUri` is explicitly specified, the report is written to this directory with the file name `<TaskId>.json`. If no directory is specified or batch input (`OSS_PATH` or `DATASET_VERSION`) is used, refer to the actual result directory returned by `GetEmbodiedOperatorTask`. `OutputUri` must be within the scope of an authorized writable data source and must not overlap with the input path or a registered dataset directory.
//
// - In `DATASET_VERSION` mode, if `VersionId` is omitted or an empty string is passed, the system automatically parses and freezes the latest published version during the acceptance phase. Subsequent retries with the same `ClientToken` will not drift due to the release of a new version.
//
// @param tmpReq - SubmitEmbodiedOperatorTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitEmbodiedOperatorTaskResponse
func (client *Client) SubmitEmbodiedOperatorTaskWithOptions(tmpReq *SubmitEmbodiedOperatorTaskRequest, runtime *dara.RuntimeOptions) (_result *SubmitEmbodiedOperatorTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &SubmitEmbodiedOperatorTaskShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Input) {
		request.InputShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Input, dara.String("Input"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Parameters) {
		request.ParametersShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Parameters, dara.String("Parameters"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.InputShrink) {
		body["Input"] = request.InputShrink
	}

	if !dara.IsNil(request.Name) {
		body["Name"] = request.Name
	}

	if !dara.IsNil(request.OperatorId) {
		body["OperatorId"] = request.OperatorId
	}

	if !dara.IsNil(request.OperatorVersion) {
		body["OperatorVersion"] = request.OperatorVersion
	}

	if !dara.IsNil(request.OutputUri) {
		body["OutputUri"] = request.OutputUri
	}

	if !dara.IsNil(request.ParametersShrink) {
		body["Parameters"] = request.ParametersShrink
	}

	if !dara.IsNil(request.TargetSourceId) {
		body["TargetSourceId"] = request.TargetSourceId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitEmbodiedOperatorTask"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitEmbodiedOperatorTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits an operator task.
//
// Description:
//
// - Submits a fully managed embodied operator task. Currently, `embodied_precheck_mc` (post-collection video quality check, default version `v1.0.0`) is publicly available.
//
// - A successful acceptance only indicates that the task has been created and a `TaskId` and an initial `State` (typically `accepted`) are returned. It does not mean that the remote execution is complete. Use `GetEmbodiedOperatorTask` to query the execution status, progress, and actual result directory.
//
// - `ClientToken` provides idempotency protection at the main account and caller dimension. Replaying a request with the same business parameters returns the original task. Reusing the same token with different business parameters returns `409 EmbodiedOperator.IdempotencyConflict`.
//
// - The task creation operation verifies the operator access permissions for the main account. If the account is not in the whitelist, `403 EmbodiedOperator.AccessDenied` is returned. The system also verifies the commercial activation and readiness status of the MaxCompute operator in the current region. If the operator is not activated, suspended, or not ready, `409 McOperatorProductNotOpened`, `McOperatorProductInactive`, or `EmbodiedOperator.McProductNotReady` is returned, respectively.
//
// - `TargetSourceId` is only allowed for native OSS HTTPS signed videos (`OSS_VIDEO` without `SourceId`) or read-only public datasets (`DATASET_VERSION`) of `embodied_precheck_mc`. It is used to write outputs to a writable OSS data source owned by the customer. Passing this parameter for other input patterns returns `400 InvalidParameter`. For the preceding two input types, if only the customer `OutputUri` is specified without `TargetSourceId`, `403 Forbidden` is returned. After `TargetSourceId` is specified, the platform also stages the input video to the target customer OSS. Evaluate the storage usage and write permissions accordingly.
//
// - For a single-video quality check task (`OSS_VIDEO`), if `OutputUri` is explicitly specified, the report is written to this directory with the file name `<TaskId>.json`. If no directory is specified or batch input (`OSS_PATH` or `DATASET_VERSION`) is used, refer to the actual result directory returned by `GetEmbodiedOperatorTask`. `OutputUri` must be within the scope of an authorized writable data source and must not overlap with the input path or a registered dataset directory.
//
// - In `DATASET_VERSION` mode, if `VersionId` is omitted or an empty string is passed, the system automatically parses and freezes the latest published version during the acceptance phase. Subsequent retries with the same `ClientToken` will not drift due to the release of a new version.
//
// @param request - SubmitEmbodiedOperatorTaskRequest
//
// @return SubmitEmbodiedOperatorTaskResponse
func (client *Client) SubmitEmbodiedOperatorTask(request *SubmitEmbodiedOperatorTaskRequest) (_result *SubmitEmbodiedOperatorTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitEmbodiedOperatorTaskResponse{}
	_body, _err := client.SubmitEmbodiedOperatorTaskWithOptions(request, runtime)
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
// - Supports two types of updates (both protected by the `ExpectedRevision` optimistic concurrency lock):
//
//   - **Metadata-only update**: Pass only `Name`, `Title`, or `Description` (at least one is required). This does not create a new version or change the currently published version number. `FilterValues` or `CommitMessage` cannot be passed alone.
//
//   - **Content version update**: Pass `Source`, `SourceUploadId`, or `Patch` (choose one; can be combined with `Name`, `Title`, `Description`, `FilterValues`, or `CommitMessage`). The server performs static compilation and security validation, creates a new version, and returns the `Version` and the latest `Revision`. The `Patch` size is limited to 64 KiB and only allows partial merging of `meta`, `filters`, and `queries` (direct modification of HTML is not supported).
//
// - Requires `OWNER` or `EDIT` permissions for the dashboard. Returns `403 Forbidden.Dashboard` if you do not have the required permissions.
//
// - Returns `409 Conflict.ResourceVersion` on optimistic concurrency conflicts. The caller should call `GetDashboard` to obtain the latest `Revision` and then retry.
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

	if !dara.IsNil(request.ThumbnailUploadId) {
		body["ThumbnailUploadId"] = request.ThumbnailUploadId
	}

	if !dara.IsNil(request.ThumbnailVersion) {
		body["ThumbnailVersion"] = request.ThumbnailVersion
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
// - Supports two types of updates (both protected by the `ExpectedRevision` optimistic concurrency lock):
//
//   - **Metadata-only update**: Pass only `Name`, `Title`, or `Description` (at least one is required). This does not create a new version or change the currently published version number. `FilterValues` or `CommitMessage` cannot be passed alone.
//
//   - **Content version update**: Pass `Source`, `SourceUploadId`, or `Patch` (choose one; can be combined with `Name`, `Title`, `Description`, `FilterValues`, or `CommitMessage`). The server performs static compilation and security validation, creates a new version, and returns the `Version` and the latest `Revision`. The `Patch` size is limited to 64 KiB and only allows partial merging of `meta`, `filters`, and `queries` (direct modification of HTML is not supported).
//
// - Requires `OWNER` or `EDIT` permissions for the dashboard. Returns `403 Forbidden.Dashboard` if you do not have the required permissions.
//
// - Returns `409 Conflict.ResourceVersion` on optimistic concurrency conflicts. The caller should call `GetDashboard` to obtain the latest `Revision` and then retry.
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

// Summary:
//
// Incrementally writes authorization data for a permission granularity.
//
// Description:
//
// - Incrementally inserts or updates authorization data rows in the managed authorization table for a specified permission granularity. The write operation is idempotent based on the composite key of `CustomerUserId` and all permission dimension values.
//
// - The `Rows` parameter supports 1 to 1,000 rows per request. The `Dimensions` field in each row must contain all dimension codes defined for the permission granularity, and the value types must match the dimension definitions. Pass a string for `text` dimensions and a 64-bit integer for `bigint` dimensions. You can pass `*` only for `text` dimensions where `AllowWildcard` is set to `true`.
//
// - If the optional `IntegrationId` parameter is provided, the server additionally verifies the ownership relationship between the `GranularityId` and the permission integration.
//
// - If any row has a missing dimension, a type mismatch, or a `*` value for a dimension where wildcards are not enabled, the entire batch request returns a parameter error and no data is written to the database.
//
// ## Additional request parameter descriptions.
//
// ### `Rows[].Dimensions`
//
// | Name | Type | Description | Example |
//
// | --- | --- | --- | --- |
//
// | `<Dimension code>` | any | Required. The key must correspond one-to-one with `Slots[].Key` in the permission granularity definition. Pass a non-empty string for `text` dimensions (you can pass `*` if wildcards are enabled) and a 64-bit integer for `bigint` dimensions. | `"East China"` |
//
// ## Request example
//
// ```json
//
// {
//
//	"IntegrationId": "dpint_01j8example001",
//
//	"GranularityId": "dpgran_01j8example001",
//
//	"Rows": [
//
//	  {
//
//	    "CustomerUserId": "emp_001",
//
//	    "Dimensions": {
//
//	      "region_code": "East China",
//
//	      "brand_id": 1001
//
//	    },
//
//	    "Remark": "Store authorization for the East China region"
//
//	  },
//
//	  {
//
//	    "CustomerUserId": "emp_002",
//
//	    "Dimensions": {
//
//	      "region_code": "*",
//
//	      "brand_id": 1002
//
//	    },
//
//	    "Remark": "Brand manager for all regions"
//
//	  }
//
//	]
//
// }
//
// ```
//
// ## Success response example
//
// ```json
//
// {
//
//	"Success": true,
//
//	"GranularityId": "dpgran_01j8example001",
//
//	"UpsertedCount": 2,
//
//	"TotalCount": 25,
//
//	"RequestId": "0A1B2C3D-4E5F-6789-ABCD-EF0123456789"
//
// }
//
// ```
//
// @param tmpReq - UpsertDataPermissionGranularityRowsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpsertDataPermissionGranularityRowsResponse
func (client *Client) UpsertDataPermissionGranularityRowsWithOptions(tmpReq *UpsertDataPermissionGranularityRowsRequest, runtime *dara.RuntimeOptions) (_result *UpsertDataPermissionGranularityRowsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpsertDataPermissionGranularityRowsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Rows) {
		request.RowsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Rows, dara.String("Rows"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.GranularityId) {
		body["GranularityId"] = request.GranularityId
	}

	if !dara.IsNil(request.IntegrationId) {
		body["IntegrationId"] = request.IntegrationId
	}

	if !dara.IsNil(request.RowsShrink) {
		body["Rows"] = request.RowsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpsertDataPermissionGranularityRows"),
		Version:     dara.String("2026-07-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpsertDataPermissionGranularityRowsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Incrementally writes authorization data for a permission granularity.
//
// Description:
//
// - Incrementally inserts or updates authorization data rows in the managed authorization table for a specified permission granularity. The write operation is idempotent based on the composite key of `CustomerUserId` and all permission dimension values.
//
// - The `Rows` parameter supports 1 to 1,000 rows per request. The `Dimensions` field in each row must contain all dimension codes defined for the permission granularity, and the value types must match the dimension definitions. Pass a string for `text` dimensions and a 64-bit integer for `bigint` dimensions. You can pass `*` only for `text` dimensions where `AllowWildcard` is set to `true`.
//
// - If the optional `IntegrationId` parameter is provided, the server additionally verifies the ownership relationship between the `GranularityId` and the permission integration.
//
// - If any row has a missing dimension, a type mismatch, or a `*` value for a dimension where wildcards are not enabled, the entire batch request returns a parameter error and no data is written to the database.
//
// ## Additional request parameter descriptions.
//
// ### `Rows[].Dimensions`
//
// | Name | Type | Description | Example |
//
// | --- | --- | --- | --- |
//
// | `<Dimension code>` | any | Required. The key must correspond one-to-one with `Slots[].Key` in the permission granularity definition. Pass a non-empty string for `text` dimensions (you can pass `*` if wildcards are enabled) and a 64-bit integer for `bigint` dimensions. | `"East China"` |
//
// ## Request example
//
// ```json
//
// {
//
//	"IntegrationId": "dpint_01j8example001",
//
//	"GranularityId": "dpgran_01j8example001",
//
//	"Rows": [
//
//	  {
//
//	    "CustomerUserId": "emp_001",
//
//	    "Dimensions": {
//
//	      "region_code": "East China",
//
//	      "brand_id": 1001
//
//	    },
//
//	    "Remark": "Store authorization for the East China region"
//
//	  },
//
//	  {
//
//	    "CustomerUserId": "emp_002",
//
//	    "Dimensions": {
//
//	      "region_code": "*",
//
//	      "brand_id": 1002
//
//	    },
//
//	    "Remark": "Brand manager for all regions"
//
//	  }
//
//	]
//
// }
//
// ```
//
// ## Success response example
//
// ```json
//
// {
//
//	"Success": true,
//
//	"GranularityId": "dpgran_01j8example001",
//
//	"UpsertedCount": 2,
//
//	"TotalCount": 25,
//
//	"RequestId": "0A1B2C3D-4E5F-6789-ABCD-EF0123456789"
//
// }
//
// ```
//
// @param request - UpsertDataPermissionGranularityRowsRequest
//
// @return UpsertDataPermissionGranularityRowsResponse
func (client *Client) UpsertDataPermissionGranularityRows(request *UpsertDataPermissionGranularityRowsRequest) (_result *UpsertDataPermissionGranularityRowsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpsertDataPermissionGranularityRowsResponse{}
	_body, _err := client.UpsertDataPermissionGranularityRowsWithOptions(request, runtime)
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
