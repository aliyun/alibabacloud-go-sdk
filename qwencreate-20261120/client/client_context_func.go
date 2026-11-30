// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"context"
	openapiutil "github.com/alibabacloud-go/darabonba-openapi/v2/utils"
	"github.com/alibabacloud-go/tea/dara"
)

// Summary:
//
// Activates the Qwen Creation API service.
//
// Description:
//
// Activates the pay-as-you-go Qwen Creation API service for the current Alibaba Cloud account or queries the activation status of the current request. Authorized RAM users activate the service for their parent Alibaba Cloud accounts. The service becomes available after ACTIVE is returned.
//
// @param request - ActivateQwenCreateApiRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ActivateQwenCreateApiResponse
func (client *Client) ActivateQwenCreateApiWithContext(ctx context.Context, request *ActivateQwenCreateApiRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ActivateQwenCreateApiResponse, _err error) {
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
		Action:      dara.String("ActivateQwenCreateApi"),
		Version:     dara.String("2026-11-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/qwensuitecre/v1/service/activate"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ActivateQwenCreateApiResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a video generation task.
//
// Description:
//
// Creates a video generation task by submitting a JSON body through a POST request. This operation supports calls from Alibaba Cloud accounts and RAM users. The task ownership is determined by the verified x-acs-account-id. Before creation, the system verifies the activated instances of the account. Use the returned taskId to query the progress and results. For accepted tasks that fail during preparation, refer to data.code and data.message for the cause of failure.
//
// @param request - CreateVideoTaskRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateVideoTaskResponse
func (client *Client) CreateVideoTaskWithContext(ctx context.Context, request *CreateVideoTaskRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateVideoTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Input) {
		body["input"] = request.Input
	}

	if !dara.IsNil(request.Model) {
		body["model"] = request.Model
	}

	if !dara.IsNil(request.Parameters) {
		body["parameters"] = request.Parameters
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateVideoTask"),
		Version:     dara.String("2026-11-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/qwensuitecre/v1/video/create"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateVideoTaskResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a viral video replication task.
//
// Description:
//
// Creates a viral video replication task by submitting a JSON payload in a POST request. This operation supports calls from Alibaba Cloud accounts and RAM users. The task ownership is determined by the verified x-acs-account-id. Before creation, the system verifies the activated instance of the Alibaba Cloud account. After the task is created, use the taskId to call GetGenerationTask. If task preparation fails, the response may still return HTTP 200 and a top-level OK status. Check data.taskStatus, data.code, and data.message for details. Each submission generates a unique task ID.
//
// @param request - CreateViralReplicaTaskRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateViralReplicaTaskResponse
func (client *Client) CreateViralReplicaTaskWithContext(ctx context.Context, request *CreateViralReplicaTaskRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateViralReplicaTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Input) {
		body["input"] = request.Input
	}

	if !dara.IsNil(request.Parameters) {
		body["parameters"] = request.Parameters
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateViralReplicaTask"),
		Version:     dara.String("2026-11-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/qwensuitecre/v1/replica/create"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateViralReplicaTaskResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a production task.
//
// Description:
//
// Queries video generation or viral video replica tasks under the current Alibaba Cloud account by using the taskId returned by the create operation. This operation supports both the Alibaba Cloud account and RAM users. It uses a GET request without a body, and the taskId is passed once as a query parameter. If the task is not found, HTTP 404 and TaskNotFound are returned.
//
// @param request - GetGenerationTaskRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetGenerationTaskResponse
func (client *Client) GetGenerationTaskWithContext(ctx context.Context, request *GetGenerationTaskRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetGenerationTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.TaskId) {
		query["taskId"] = request.TaskId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetGenerationTask"),
		Version:     dara.String("2026-11-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/qwensuitecre/v1/task/query"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetGenerationTaskResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}
