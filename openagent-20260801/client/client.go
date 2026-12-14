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
	client.ProductId = dara.String("OpenAgent")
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
	client.Endpoint, _err = client.GetEndpoint(dara.String("openagent"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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
// Cancels a run.
//
// Description:
//
// Cancels a specified run and returns the run status after the cancellation.
//
// @param request - CancelRunRequest
//
// @param headers - CancelRunHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CancelRunResponse
func (client *Client) CancelRunWithOptions(sessionId *string, runId *string, request *CancelRunRequest, headers *CancelRunHeaders, runtime *dara.RuntimeOptions) (_result *CancelRunResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Reason) {
		body["reason"] = request.Reason
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.XOpenAgentIdempotencyKey) {
		realHeaders["X-OpenAgent-Idempotency-Key"] = dara.String(dara.ToString(dara.StringValue(headers.XOpenAgentIdempotencyKey)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CancelRun"),
		Version:     dara.String("2026-08-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/v1/agent/sessions/" + dara.PercentEncode(dara.StringValue(sessionId)) + "/runs/" + dara.PercentEncode(dara.StringValue(runId)) + "/cancel"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CancelRunResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Cancels a run.
//
// Description:
//
// Cancels a specified run and returns the run status after the cancellation.
//
// @param request - CancelRunRequest
//
// @return CancelRunResponse
func (client *Client) CancelRun(sessionId *string, runId *string, request *CancelRunRequest) (_result *CancelRunResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &CancelRunHeaders{}
	_result = &CancelRunResponse{}
	_body, _err := client.CancelRunWithOptions(sessionId, runId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an attachment upload task for a session.
//
// Description:
//
// Creates an upload task for a single attachment in a specified session and returns the OSS direct form-based upload URL and signature parameters. To send a file to a session in a single request, you must sequentially perform OSS direct form-based upload, call FinishAttachmentsUploadTask, and then call SendMessage.
//
// ### Attachment upload limits
//
// The default configurations for session attachment uploads are as follows (the actual limits enforced by the server prevail):
//
// - **Supported image formats (lowercase file name extensions without a leading dot)**: `jpg`, `jpeg`, `png`, `bmp`, and `webp`.
//
// - **Supported document and compressed archive formats (lowercase file name extensions without a leading dot)**:
//
//   - Text documents: `md`, `markdown`, `pdf`, `doc`, `docx`, `dot`, `dotx`, `docm`, `dotm`, `rtf`, and `odt`.
//
//   - Spreadsheets: `xls`, `xlsx`, `xlsm`, `csv`, and `tsv`.
//
//   - Presentations: `ppt`, `pptx`, `potx`, `pptm`, `potm`, and `ppsm`.
//
//   - Compressed archives: `zip`, `tar`, `gz`, `tgz`, `bz2`, and `xz`.
//
// - **Maximum size of a single file**: `100 MB` (`104,857,600` bytes).
//
// - **Maximum number of attachments per session message**: A single message can contain up to **5 images*	- and **3 documents or compressed archive files**.
//
// ### Orchestration flow for session file upload and sending
//
// To send a local file to a session and trigger processing, follow these four steps in order (perform Steps 1 to 3 for each file to be sent; if you want to send multiple files in a single message, you can include them all in the `attachments` array in Step 4 after all uploads are confirmed):
//
// 1. **Create an upload task (`CreateAttachmentsUploadTask`)**: Pass the `sessionId`, the original file name `sourceName`, and the lowercase file extension without a leading dot `fileExtension` to obtain the `fileId`, `workspacePath`, `uploadUrl`, `formFields`, and `expiresAt`. If the file extension is not allowed, the API directly returns HTTP `400` (`InvalidParameter.FileExtensionNotAllowed`).
//
// 2. **Upload the file directly to OSS (`HTTP POST uploadUrl`)**: Before `expiresAt` expires, send a `multipart/form-data` form upload request to `uploadUrl`. You must submit all signature key-value pairs in `formFields` as form fields exactly as they are, and place them before the binary file field `file`. This request is sent directly to OSS and does not carry Alibaba Cloud OpenAPI signature headers. A successful upload returns HTTP `200` or `204`. If the maximum size of a single file is exceeded, OSS returns HTTP `400`.
//
// 3. **Confirm upload completion (`FinishAttachmentsUploadTask`)**: Pass the `sessionId`, `fileId`, and the `sourceName`, `fileExtension`, and `workspacePath` that are consistent with those in Step 1 to confirm that the file has been written to the session workspace. You cannot reference the attachment in a message before completing this step.
//
// 4. **Send a message with attachments (`SendMessage`)**: Pass the `fileId`, `sourceName`, `fileExtension`, `workspacePath`, and message text `content` in the `attachments` list, and consume the execution progress and results through the SSE event stream. If the number of attachments in a single message exceeds the limit, HTTP `429` `QuotaExceeded.AttachmentCount` is returned.
//
// ```python
//
// from pathlib import Path
//
// import requests
//
// def send_file_to_session(openapi_client, session_id: str, local_file_path: str, prompt: str) -> None:
//
//	path = Path(local_file_path)
//
//	source_name = path.name                        # Example: "report.md"
//
//	file_ext = path.suffix.lstrip(".").lower()     # Example: "md" (lowercase, without a leading dot)
//
//	# 1. Create a session attachment upload task (POST /openapi/v1/agent/sessions/{sessionId}/attachments/upload-tasks)
//
//	create_resp = openapi_client.create_attachments_upload_task(
//
//	    session_id=session_id,
//
//	    body={
//
//	        "sourceName": source_name,
//
//	        "fileExtension": file_ext,
//
//	    },
//
//	)
//
//	upload_task = create_resp["data"]
//
//	file_id = upload_task["fileId"]
//
//	workspace_path = upload_task["workspacePath"]
//
//	# 2. Upload the file directly to OSS via multipart/form-data before expiresAt (no OpenAPI signature headers required)
//
//	# Note: All fields in formFields must be submitted as-is and placed before the file field (the default data + files order in requests satisfies this)
//
//	with path.open("rb") as file_obj:
//
//	    oss_resp = requests.post(
//
//	        upload_task["uploadUrl"],
//
//	        data=upload_task["formFields"],
//
//	        files={"file": (source_name, file_obj, "application/octet-stream")},
//
//	        timeout=60,
//
//	    )
//
//	if oss_resp.status_code not in (200, 204):
//
//	    raise RuntimeError(f"OSS form upload failed: HTTP {oss_resp.status_code}, {oss_resp.text}")
//
//	# 3. Confirm attachment upload completion and write to the session workspace (PUT /openapi/v1/agent/sessions/{sessionId}/attachments/upload-tasks/{fileId}/finish)
//
//	openapi_client.finish_attachments_upload_task(
//
//	    session_id=session_id,
//
//	    file_id=file_id,
//
//	    body={
//
//	        "sourceName": source_name,
//
//	        "fileExtension": file_ext,
//
//	        "workspacePath": workspace_path,
//
//	    },
//
//	)
//
//	# 4. Send a message with attachments and consume the SSE event stream (POST /openapi/v1/agent/sessions/{sessionId}/messages)
//
//	sse_events = openapi_client.send_message(
//
//	    session_id=session_id,
//
//	    body={
//
//	        "type": "MESSAGE",
//
//	        "content": prompt,
//
//	        "attachments": [
//
//	            {
//
//	                "fileId": file_id,
//
//	                "sourceName": source_name,
//
//	                "fileExtension": file_ext,
//
//	                "workspacePath": workspace_path,
//
//	            }
//
//	        ],
//
//	    },
//
//	)
//
//	for event in sse_events:
//
//	    if event["type"] in ("TEXT_MESSAGE_CONTENT", "TEXT_MESSAGE_CHUNK"):
//
//	        print(event.get("delta", ""), end="", flush=True)
//
//	    elif event["type"] == "RUN_ERROR":
//
//	        raise RuntimeError(f"Run error: {event.get(\\"code\\")} - {event.get(\\"message\\")}")
//
//	    elif event["type"] == "RUN_FINISHED":
//
//	        # outcome.type being "success" indicates completion; if it is "interrupt", continue replying according to the interrupt protocol
//
//	        break
//
// ```
//
// @param request - CreateAttachmentsUploadTaskRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateAttachmentsUploadTaskResponse
func (client *Client) CreateAttachmentsUploadTaskWithOptions(sessionId *string, request *CreateAttachmentsUploadTaskRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateAttachmentsUploadTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.FileExtension) {
		body["fileExtension"] = request.FileExtension
	}

	if !dara.IsNil(request.SourceName) {
		body["sourceName"] = request.SourceName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateAttachmentsUploadTask"),
		Version:     dara.String("2026-08-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/v1/agent/sessions/" + dara.PercentEncode(dara.StringValue(sessionId)) + "/attachments/upload-tasks"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateAttachmentsUploadTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an attachment upload task for a session.
//
// Description:
//
// Creates an upload task for a single attachment in a specified session and returns the OSS direct form-based upload URL and signature parameters. To send a file to a session in a single request, you must sequentially perform OSS direct form-based upload, call FinishAttachmentsUploadTask, and then call SendMessage.
//
// ### Attachment upload limits
//
// The default configurations for session attachment uploads are as follows (the actual limits enforced by the server prevail):
//
// - **Supported image formats (lowercase file name extensions without a leading dot)**: `jpg`, `jpeg`, `png`, `bmp`, and `webp`.
//
// - **Supported document and compressed archive formats (lowercase file name extensions without a leading dot)**:
//
//   - Text documents: `md`, `markdown`, `pdf`, `doc`, `docx`, `dot`, `dotx`, `docm`, `dotm`, `rtf`, and `odt`.
//
//   - Spreadsheets: `xls`, `xlsx`, `xlsm`, `csv`, and `tsv`.
//
//   - Presentations: `ppt`, `pptx`, `potx`, `pptm`, `potm`, and `ppsm`.
//
//   - Compressed archives: `zip`, `tar`, `gz`, `tgz`, `bz2`, and `xz`.
//
// - **Maximum size of a single file**: `100 MB` (`104,857,600` bytes).
//
// - **Maximum number of attachments per session message**: A single message can contain up to **5 images*	- and **3 documents or compressed archive files**.
//
// ### Orchestration flow for session file upload and sending
//
// To send a local file to a session and trigger processing, follow these four steps in order (perform Steps 1 to 3 for each file to be sent; if you want to send multiple files in a single message, you can include them all in the `attachments` array in Step 4 after all uploads are confirmed):
//
// 1. **Create an upload task (`CreateAttachmentsUploadTask`)**: Pass the `sessionId`, the original file name `sourceName`, and the lowercase file extension without a leading dot `fileExtension` to obtain the `fileId`, `workspacePath`, `uploadUrl`, `formFields`, and `expiresAt`. If the file extension is not allowed, the API directly returns HTTP `400` (`InvalidParameter.FileExtensionNotAllowed`).
//
// 2. **Upload the file directly to OSS (`HTTP POST uploadUrl`)**: Before `expiresAt` expires, send a `multipart/form-data` form upload request to `uploadUrl`. You must submit all signature key-value pairs in `formFields` as form fields exactly as they are, and place them before the binary file field `file`. This request is sent directly to OSS and does not carry Alibaba Cloud OpenAPI signature headers. A successful upload returns HTTP `200` or `204`. If the maximum size of a single file is exceeded, OSS returns HTTP `400`.
//
// 3. **Confirm upload completion (`FinishAttachmentsUploadTask`)**: Pass the `sessionId`, `fileId`, and the `sourceName`, `fileExtension`, and `workspacePath` that are consistent with those in Step 1 to confirm that the file has been written to the session workspace. You cannot reference the attachment in a message before completing this step.
//
// 4. **Send a message with attachments (`SendMessage`)**: Pass the `fileId`, `sourceName`, `fileExtension`, `workspacePath`, and message text `content` in the `attachments` list, and consume the execution progress and results through the SSE event stream. If the number of attachments in a single message exceeds the limit, HTTP `429` `QuotaExceeded.AttachmentCount` is returned.
//
// ```python
//
// from pathlib import Path
//
// import requests
//
// def send_file_to_session(openapi_client, session_id: str, local_file_path: str, prompt: str) -> None:
//
//	path = Path(local_file_path)
//
//	source_name = path.name                        # Example: "report.md"
//
//	file_ext = path.suffix.lstrip(".").lower()     # Example: "md" (lowercase, without a leading dot)
//
//	# 1. Create a session attachment upload task (POST /openapi/v1/agent/sessions/{sessionId}/attachments/upload-tasks)
//
//	create_resp = openapi_client.create_attachments_upload_task(
//
//	    session_id=session_id,
//
//	    body={
//
//	        "sourceName": source_name,
//
//	        "fileExtension": file_ext,
//
//	    },
//
//	)
//
//	upload_task = create_resp["data"]
//
//	file_id = upload_task["fileId"]
//
//	workspace_path = upload_task["workspacePath"]
//
//	# 2. Upload the file directly to OSS via multipart/form-data before expiresAt (no OpenAPI signature headers required)
//
//	# Note: All fields in formFields must be submitted as-is and placed before the file field (the default data + files order in requests satisfies this)
//
//	with path.open("rb") as file_obj:
//
//	    oss_resp = requests.post(
//
//	        upload_task["uploadUrl"],
//
//	        data=upload_task["formFields"],
//
//	        files={"file": (source_name, file_obj, "application/octet-stream")},
//
//	        timeout=60,
//
//	    )
//
//	if oss_resp.status_code not in (200, 204):
//
//	    raise RuntimeError(f"OSS form upload failed: HTTP {oss_resp.status_code}, {oss_resp.text}")
//
//	# 3. Confirm attachment upload completion and write to the session workspace (PUT /openapi/v1/agent/sessions/{sessionId}/attachments/upload-tasks/{fileId}/finish)
//
//	openapi_client.finish_attachments_upload_task(
//
//	    session_id=session_id,
//
//	    file_id=file_id,
//
//	    body={
//
//	        "sourceName": source_name,
//
//	        "fileExtension": file_ext,
//
//	        "workspacePath": workspace_path,
//
//	    },
//
//	)
//
//	# 4. Send a message with attachments and consume the SSE event stream (POST /openapi/v1/agent/sessions/{sessionId}/messages)
//
//	sse_events = openapi_client.send_message(
//
//	    session_id=session_id,
//
//	    body={
//
//	        "type": "MESSAGE",
//
//	        "content": prompt,
//
//	        "attachments": [
//
//	            {
//
//	                "fileId": file_id,
//
//	                "sourceName": source_name,
//
//	                "fileExtension": file_ext,
//
//	                "workspacePath": workspace_path,
//
//	            }
//
//	        ],
//
//	    },
//
//	)
//
//	for event in sse_events:
//
//	    if event["type"] in ("TEXT_MESSAGE_CONTENT", "TEXT_MESSAGE_CHUNK"):
//
//	        print(event.get("delta", ""), end="", flush=True)
//
//	    elif event["type"] == "RUN_ERROR":
//
//	        raise RuntimeError(f"Run error: {event.get(\\"code\\")} - {event.get(\\"message\\")}")
//
//	    elif event["type"] == "RUN_FINISHED":
//
//	        # outcome.type being "success" indicates completion; if it is "interrupt", continue replying according to the interrupt protocol
//
//	        break
//
// ```
//
// @param request - CreateAttachmentsUploadTaskRequest
//
// @return CreateAttachmentsUploadTaskResponse
func (client *Client) CreateAttachmentsUploadTask(sessionId *string, request *CreateAttachmentsUploadTaskRequest) (_result *CreateAttachmentsUploadTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateAttachmentsUploadTaskResponse{}
	_body, _err := client.CreateAttachmentsUploadTaskWithOptions(sessionId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a session.
//
// Description:
//
// Creates a session and returns the session information. Use the returned sessionId for subsequent operations such as sending messages, querying records, and updating the session.
//
// @param request - CreateSessionRequest
//
// @param headers - CreateSessionHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateSessionResponse
func (client *Client) CreateSessionWithOptions(request *CreateSessionRequest, headers *CreateSessionHeaders, runtime *dara.RuntimeOptions) (_result *CreateSessionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Title) {
		body["title"] = request.Title
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.XOpenAgentIdempotencyKey) {
		realHeaders["X-OpenAgent-Idempotency-Key"] = dara.String(dara.ToString(dara.StringValue(headers.XOpenAgentIdempotencyKey)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateSession"),
		Version:     dara.String("2026-08-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/v1/agent/sessions"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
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
// Creates a session.
//
// Description:
//
// Creates a session and returns the session information. Use the returned sessionId for subsequent operations such as sending messages, querying records, and updating the session.
//
// @param request - CreateSessionRequest
//
// @return CreateSessionResponse
func (client *Client) CreateSession(request *CreateSessionRequest) (_result *CreateSessionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &CreateSessionHeaders{}
	_result = &CreateSessionResponse{}
	_body, _err := client.CreateSessionWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a session.
//
// Description:
//
// Deletes a specified session. Returns a 404 Session.NotFound error if the session does not exist or has been deleted.
//
// @param request - DeleteSessionRequest
//
// @param headers - DeleteSessionHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteSessionResponse
func (client *Client) DeleteSessionWithOptions(sessionId *string, request *DeleteSessionRequest, headers *DeleteSessionHeaders, runtime *dara.RuntimeOptions) (_result *DeleteSessionResponse, _err error) {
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

	if !dara.IsNil(headers.XOpenAgentIdempotencyKey) {
		realHeaders["X-OpenAgent-Idempotency-Key"] = dara.String(dara.ToString(dara.StringValue(headers.XOpenAgentIdempotencyKey)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteSession"),
		Version:     dara.String("2026-08-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/v1/agent/sessions/" + dara.PercentEncode(dara.StringValue(sessionId))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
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
// Deletes a session.
//
// Description:
//
// Deletes a specified session. Returns a 404 Session.NotFound error if the session does not exist or has been deleted.
//
// @param request - DeleteSessionRequest
//
// @return DeleteSessionResponse
func (client *Client) DeleteSession(sessionId *string, request *DeleteSessionRequest) (_result *DeleteSessionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &DeleteSessionHeaders{}
	_result = &DeleteSessionResponse{}
	_body, _err := client.DeleteSessionWithOptions(sessionId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Completes a session attachment upload task.
//
// Description:
//
// Confirms that a single attachment for a specified session has been uploaded to Object Storage Service (OSS) and written to the session workspace. To send a file to a session, you must complete CreateAttachmentsUploadTask, OSS form-based direct upload, and SendMessage in sequence.
//
// ### Attachment upload limits
//
// The default configurations for session attachment uploads are as follows. The actual limits are subject to the effective server-side configuration.
//
// - **Supported image formats (lowercase extensions without a leading dot)**: `jpg`, `jpeg`, `png`, `bmp`, and `webp`.
//
// - **Supported document and compressed archive formats (lowercase extensions without a leading dot)**:
//
//   - Text documents: `md`, `markdown`, `pdf`, `doc`, `docx`, `dot`, `dotx`, `docm`, `dotm`, `rtf`, and `odt`.
//
//   - Spreadsheet data: `xls`, `xlsx`, `xlsm`, `csv`, and `tsv`.
//
//   - Presentations: `ppt`, `pptx`, `potx`, `pptm`, `potm`, and `ppsm`.
//
//   - Compressed archives: `zip`, `tar`, `gz`, `tgz`, `bz2`, and `xz`.
//
// - **Maximum size of a single file**: `100 MB` (`104,857,600` bytes).
//
// - **Maximum number of attachments per session message**: A single message can contain up to **5 images*	- and **3 documents or compressed archive files**.
//
// ### Orchestration flow for session file upload and sending
//
// To send a local file to a session and trigger processing, follow these four steps in order. Perform Steps 1 to 3 for each file to be sent. If you want to send multiple files in a single message, you can include all confirmed files in the `attachments` array in Step 4.
//
// 1. **Create an upload task (`CreateAttachmentsUploadTask`)**: Pass the `sessionId`, the original file name `sourceName`, and the lowercase file extension without a leading dot `fileExtension` to obtain the `fileId`, `workspacePath`, `uploadUrl`, `formFields`, and `expiresAt`. If the file extension is not allowed, the API operation directly returns HTTP `400` (`InvalidParameter.FileExtensionNotAllowed`).
//
// 2. **Upload the file directly to OSS (`HTTP POST uploadUrl`)**: Before `expiresAt` expires, send a `multipart/form-data` form upload request to `uploadUrl`. You must submit all signature key-value pairs in `formFields` as form fields exactly as they are, and place them before the binary file field `file`. This request is sent directly to OSS and does not carry Alibaba Cloud OpenAPI signature headers. A successful upload returns HTTP `200` or `204`. If the maximum size of a single file is exceeded, OSS returns HTTP `400`.
//
// 3. **Confirm upload completion (`FinishAttachmentsUploadTask`)**: Pass the `sessionId`, `fileId`, and the `sourceName`, `fileExtension`, and `workspacePath` that are consistent with those in Step 1 to confirm that the file has been written to the session workspace. You cannot reference the attachment in a message before completing this step.
//
// 4. **Send a message with attachments (`SendMessage`)**: Pass the `fileId`, `sourceName`, `fileExtension`, `workspacePath`, and message text `content` in the `attachments` list, and consume the execution progress and results through the Server-Sent Events (SSE) event stream. If the number of attachments in a single message exceeds the limit, HTTP `429` `QuotaExceeded.AttachmentCount` is returned.
//
// ```python
//
// from pathlib import Path
//
// import requests
//
// def send_file_to_session(openapi_client, session_id: str, local_file_path: str, prompt: str) -> None:
//
//	path = Path(local_file_path)
//
//	source_name = path.name                        # Example: "report.md"
//
//	file_ext = path.suffix.lstrip(".").lower()     # Example: "md" (lowercase, without a leading dot)
//
//	# 1. Create a session attachment upload task (POST /openapi/v1/agent/sessions/{sessionId}/attachments/upload-tasks)
//
//	create_resp = openapi_client.create_attachments_upload_task(
//
//	    session_id=session_id,
//
//	    body={
//
//	        "sourceName": source_name,
//
//	        "fileExtension": file_ext,
//
//	    },
//
//	)
//
//	upload_task = create_resp["data"]
//
//	file_id = upload_task["fileId"]
//
//	workspace_path = upload_task["workspacePath"]
//
//	# 2. Upload the file directly to OSS via multipart/form-data before expiresAt (no OpenAPI signature headers required)
//
//	# Note: All fields in formFields must be submitted exactly as they are and placed before the file field (the default data + files order in requests meets this requirement)
//
//	with path.open("rb") as file_obj:
//
//	    oss_resp = requests.post(
//
//	        upload_task["uploadUrl"],
//
//	        data=upload_task["formFields"],
//
//	        files={"file": (source_name, file_obj, "application/octet-stream")},
//
//	        timeout=60,
//
//	    )
//
//	if oss_resp.status_code not in (200, 204):
//
//	    raise RuntimeError(f"OSS form upload failed: HTTP {oss_resp.status_code}, {oss_resp.text}")
//
//	# 3. Confirm that the attachment upload is complete and written to the session workspace (PUT /openapi/v1/agent/sessions/{sessionId}/attachments/upload-tasks/{fileId}/finish)
//
//	openapi_client.finish_attachments_upload_task(
//
//	    session_id=session_id,
//
//	    file_id=file_id,
//
//	    body={
//
//	        "sourceName": source_name,
//
//	        "fileExtension": file_ext,
//
//	        "workspacePath": workspace_path,
//
//	    },
//
//	)
//
//	# 4. Send a message with attachments and consume the SSE event stream (POST /openapi/v1/agent/sessions/{sessionId}/messages)
//
//	sse_events = openapi_client.send_message(
//
//	    session_id=session_id,
//
//	    body={
//
//	        "type": "MESSAGE",
//
//	        "content": prompt,
//
//	        "attachments": [
//
//	            {
//
//	                "fileId": file_id,
//
//	                "sourceName": source_name,
//
//	                "fileExtension": file_ext,
//
//	                "workspacePath": workspace_path,
//
//	            }
//
//	        ],
//
//	    },
//
//	)
//
//	for event in sse_events:
//
//	    if event["type"] in ("TEXT_MESSAGE_CONTENT", "TEXT_MESSAGE_CHUNK"):
//
//	        print(event.get("delta", ""), end="", flush=True)
//
//	    elif event["type"] == "RUN_ERROR":
//
//	        raise RuntimeError(f"Execution error: {event.get(\\"code\\")} - {event.get(\\"message\\")}")
//
//	    elif event["type"] == "RUN_FINISHED":
//
//	        # If outcome.type is "success", the execution is complete. If it is "interrupt", continue replying according to the interrupt protocol.
//
//	        break
//
// ```
//
// @param request - FinishAttachmentsUploadTaskRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return FinishAttachmentsUploadTaskResponse
func (client *Client) FinishAttachmentsUploadTaskWithOptions(sessionId *string, fileId *string, request *FinishAttachmentsUploadTaskRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *FinishAttachmentsUploadTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.FileExtension) {
		body["fileExtension"] = request.FileExtension
	}

	if !dara.IsNil(request.SourceName) {
		body["sourceName"] = request.SourceName
	}

	if !dara.IsNil(request.WorkspacePath) {
		body["workspacePath"] = request.WorkspacePath
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("FinishAttachmentsUploadTask"),
		Version:     dara.String("2026-08-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/v1/agent/sessions/" + dara.PercentEncode(dara.StringValue(sessionId)) + "/attachments/upload-tasks/" + dara.PercentEncode(dara.StringValue(fileId)) + "/finish"),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &FinishAttachmentsUploadTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Completes a session attachment upload task.
//
// Description:
//
// Confirms that a single attachment for a specified session has been uploaded to Object Storage Service (OSS) and written to the session workspace. To send a file to a session, you must complete CreateAttachmentsUploadTask, OSS form-based direct upload, and SendMessage in sequence.
//
// ### Attachment upload limits
//
// The default configurations for session attachment uploads are as follows. The actual limits are subject to the effective server-side configuration.
//
// - **Supported image formats (lowercase extensions without a leading dot)**: `jpg`, `jpeg`, `png`, `bmp`, and `webp`.
//
// - **Supported document and compressed archive formats (lowercase extensions without a leading dot)**:
//
//   - Text documents: `md`, `markdown`, `pdf`, `doc`, `docx`, `dot`, `dotx`, `docm`, `dotm`, `rtf`, and `odt`.
//
//   - Spreadsheet data: `xls`, `xlsx`, `xlsm`, `csv`, and `tsv`.
//
//   - Presentations: `ppt`, `pptx`, `potx`, `pptm`, `potm`, and `ppsm`.
//
//   - Compressed archives: `zip`, `tar`, `gz`, `tgz`, `bz2`, and `xz`.
//
// - **Maximum size of a single file**: `100 MB` (`104,857,600` bytes).
//
// - **Maximum number of attachments per session message**: A single message can contain up to **5 images*	- and **3 documents or compressed archive files**.
//
// ### Orchestration flow for session file upload and sending
//
// To send a local file to a session and trigger processing, follow these four steps in order. Perform Steps 1 to 3 for each file to be sent. If you want to send multiple files in a single message, you can include all confirmed files in the `attachments` array in Step 4.
//
// 1. **Create an upload task (`CreateAttachmentsUploadTask`)**: Pass the `sessionId`, the original file name `sourceName`, and the lowercase file extension without a leading dot `fileExtension` to obtain the `fileId`, `workspacePath`, `uploadUrl`, `formFields`, and `expiresAt`. If the file extension is not allowed, the API operation directly returns HTTP `400` (`InvalidParameter.FileExtensionNotAllowed`).
//
// 2. **Upload the file directly to OSS (`HTTP POST uploadUrl`)**: Before `expiresAt` expires, send a `multipart/form-data` form upload request to `uploadUrl`. You must submit all signature key-value pairs in `formFields` as form fields exactly as they are, and place them before the binary file field `file`. This request is sent directly to OSS and does not carry Alibaba Cloud OpenAPI signature headers. A successful upload returns HTTP `200` or `204`. If the maximum size of a single file is exceeded, OSS returns HTTP `400`.
//
// 3. **Confirm upload completion (`FinishAttachmentsUploadTask`)**: Pass the `sessionId`, `fileId`, and the `sourceName`, `fileExtension`, and `workspacePath` that are consistent with those in Step 1 to confirm that the file has been written to the session workspace. You cannot reference the attachment in a message before completing this step.
//
// 4. **Send a message with attachments (`SendMessage`)**: Pass the `fileId`, `sourceName`, `fileExtension`, `workspacePath`, and message text `content` in the `attachments` list, and consume the execution progress and results through the Server-Sent Events (SSE) event stream. If the number of attachments in a single message exceeds the limit, HTTP `429` `QuotaExceeded.AttachmentCount` is returned.
//
// ```python
//
// from pathlib import Path
//
// import requests
//
// def send_file_to_session(openapi_client, session_id: str, local_file_path: str, prompt: str) -> None:
//
//	path = Path(local_file_path)
//
//	source_name = path.name                        # Example: "report.md"
//
//	file_ext = path.suffix.lstrip(".").lower()     # Example: "md" (lowercase, without a leading dot)
//
//	# 1. Create a session attachment upload task (POST /openapi/v1/agent/sessions/{sessionId}/attachments/upload-tasks)
//
//	create_resp = openapi_client.create_attachments_upload_task(
//
//	    session_id=session_id,
//
//	    body={
//
//	        "sourceName": source_name,
//
//	        "fileExtension": file_ext,
//
//	    },
//
//	)
//
//	upload_task = create_resp["data"]
//
//	file_id = upload_task["fileId"]
//
//	workspace_path = upload_task["workspacePath"]
//
//	# 2. Upload the file directly to OSS via multipart/form-data before expiresAt (no OpenAPI signature headers required)
//
//	# Note: All fields in formFields must be submitted exactly as they are and placed before the file field (the default data + files order in requests meets this requirement)
//
//	with path.open("rb") as file_obj:
//
//	    oss_resp = requests.post(
//
//	        upload_task["uploadUrl"],
//
//	        data=upload_task["formFields"],
//
//	        files={"file": (source_name, file_obj, "application/octet-stream")},
//
//	        timeout=60,
//
//	    )
//
//	if oss_resp.status_code not in (200, 204):
//
//	    raise RuntimeError(f"OSS form upload failed: HTTP {oss_resp.status_code}, {oss_resp.text}")
//
//	# 3. Confirm that the attachment upload is complete and written to the session workspace (PUT /openapi/v1/agent/sessions/{sessionId}/attachments/upload-tasks/{fileId}/finish)
//
//	openapi_client.finish_attachments_upload_task(
//
//	    session_id=session_id,
//
//	    file_id=file_id,
//
//	    body={
//
//	        "sourceName": source_name,
//
//	        "fileExtension": file_ext,
//
//	        "workspacePath": workspace_path,
//
//	    },
//
//	)
//
//	# 4. Send a message with attachments and consume the SSE event stream (POST /openapi/v1/agent/sessions/{sessionId}/messages)
//
//	sse_events = openapi_client.send_message(
//
//	    session_id=session_id,
//
//	    body={
//
//	        "type": "MESSAGE",
//
//	        "content": prompt,
//
//	        "attachments": [
//
//	            {
//
//	                "fileId": file_id,
//
//	                "sourceName": source_name,
//
//	                "fileExtension": file_ext,
//
//	                "workspacePath": workspace_path,
//
//	            }
//
//	        ],
//
//	    },
//
//	)
//
//	for event in sse_events:
//
//	    if event["type"] in ("TEXT_MESSAGE_CONTENT", "TEXT_MESSAGE_CHUNK"):
//
//	        print(event.get("delta", ""), end="", flush=True)
//
//	    elif event["type"] == "RUN_ERROR":
//
//	        raise RuntimeError(f"Execution error: {event.get(\\"code\\")} - {event.get(\\"message\\")}")
//
//	    elif event["type"] == "RUN_FINISHED":
//
//	        # If outcome.type is "success", the execution is complete. If it is "interrupt", continue replying according to the interrupt protocol.
//
//	        break
//
// ```
//
// @param request - FinishAttachmentsUploadTaskRequest
//
// @return FinishAttachmentsUploadTaskResponse
func (client *Client) FinishAttachmentsUploadTask(sessionId *string, fileId *string, request *FinishAttachmentsUploadTaskRequest) (_result *FinishAttachmentsUploadTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &FinishAttachmentsUploadTaskResponse{}
	_body, _err := client.FinishAttachmentsUploadTaskWithOptions(sessionId, fileId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the download link for a scheduled job artifact.
//
// Description:
//
// Retrieves a temporary HTTPS download link for a specified scheduled job artifact. You can first query scheduled jobs and their artifact information by calling ListAuthorizedJobSchedules and ListJobScheduleArtifacts, and then call this operation to obtain the temporary download link. The link is valid until the time specified by expiresAt.
//
// @param request - GetJobWorkspaceFileUrlRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetJobWorkspaceFileUrlResponse
func (client *Client) GetJobWorkspaceFileUrlWithOptions(jobScheduleId *string, jobExecutionId *string, request *GetJobWorkspaceFileUrlRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetJobWorkspaceFileUrlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Path) {
		query["path"] = request.Path
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetJobWorkspaceFileUrl"),
		Version:     dara.String("2026-08-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/v1/job-schedules/" + dara.PercentEncode(dara.StringValue(jobScheduleId)) + "/executions/" + dara.PercentEncode(dara.StringValue(jobExecutionId)) + "/workspace/files/download-url"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetJobWorkspaceFileUrlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the download link for a scheduled job artifact.
//
// Description:
//
// Retrieves a temporary HTTPS download link for a specified scheduled job artifact. You can first query scheduled jobs and their artifact information by calling ListAuthorizedJobSchedules and ListJobScheduleArtifacts, and then call this operation to obtain the temporary download link. The link is valid until the time specified by expiresAt.
//
// @param request - GetJobWorkspaceFileUrlRequest
//
// @return GetJobWorkspaceFileUrlResponse
func (client *Client) GetJobWorkspaceFileUrl(jobScheduleId *string, jobExecutionId *string, request *GetJobWorkspaceFileUrlRequest) (_result *GetJobWorkspaceFileUrlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetJobWorkspaceFileUrlResponse{}
	_body, _err := client.GetJobWorkspaceFileUrlWithOptions(jobScheduleId, jobExecutionId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the read-only mode.
//
// Description:
//
// Queries the read-only mode switch for the current account. The switch is enabled by default if not configured.
//
// @param request - GetReadonlyModeRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetReadonlyModeResponse
func (client *Client) GetReadonlyModeWithOptions(request *GetReadonlyModeRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetReadonlyModeResponse, _err error) {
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
		Action:      dara.String("GetReadonlyMode"),
		Version:     dara.String("2026-08-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/v1/user/configs/readonly"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetReadonlyModeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the read-only mode.
//
// Description:
//
// Queries the read-only mode switch for the current account. The switch is enabled by default if not configured.
//
// @param request - GetReadonlyModeRequest
//
// @return GetReadonlyModeResponse
func (client *Client) GetReadonlyMode(request *GetReadonlyModeRequest) (_result *GetReadonlyModeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetReadonlyModeResponse{}
	_body, _err := client.GetReadonlyModeWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a run.
//
// Description:
//
// Queries the status and interrupt information of a specified run.
//
// @param request - GetRunRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetRunResponse
func (client *Client) GetRunWithOptions(sessionId *string, runId *string, request *GetRunRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetRunResponse, _err error) {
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
		Action:      dara.String("GetRun"),
		Version:     dara.String("2026-08-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/v1/agent/sessions/" + dara.PercentEncode(dara.StringValue(sessionId)) + "/runs/" + dara.PercentEncode(dara.StringValue(runId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetRunResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a run.
//
// Description:
//
// Queries the status and interrupt information of a specified run.
//
// @param request - GetRunRequest
//
// @return GetRunResponse
func (client *Client) GetRun(sessionId *string, runId *string, request *GetRunRequest) (_result *GetRunResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetRunResponse{}
	_body, _err := client.GetRunWithOptions(sessionId, runId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a session.
//
// Description:
//
// Queries the title, status, pinning information, and the ID and status of the most recent run of a specified session.
//
// @param request - GetSessionRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSessionResponse
func (client *Client) GetSessionWithOptions(sessionId *string, request *GetSessionRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetSessionResponse, _err error) {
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
		Action:      dara.String("GetSession"),
		Version:     dara.String("2026-08-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/v1/agent/sessions/" + dara.PercentEncode(dara.StringValue(sessionId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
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
// Queries a session.
//
// Description:
//
// Queries the title, status, pinning information, and the ID and status of the most recent run of a specified session.
//
// @param request - GetSessionRequest
//
// @return GetSessionResponse
func (client *Client) GetSession(sessionId *string, request *GetSessionRequest) (_result *GetSessionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetSessionResponse{}
	_body, _err := client.GetSessionWithOptions(sessionId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the download link for a session workspace file.
//
// Description:
//
// Retrieves a temporary HTTPS download link for a specified session workspace file. The path is obtained from the file paths returned by ListWorkspaceFiles, and the link is valid until the time specified by expiresAt.
//
// @param request - GetWorkspaceFileUrlRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetWorkspaceFileUrlResponse
func (client *Client) GetWorkspaceFileUrlWithOptions(sessionId *string, request *GetWorkspaceFileUrlRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetWorkspaceFileUrlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Path) {
		query["path"] = request.Path
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetWorkspaceFileUrl"),
		Version:     dara.String("2026-08-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/v1/agent/sessions/" + dara.PercentEncode(dara.StringValue(sessionId)) + "/workspace/files/download-url"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetWorkspaceFileUrlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the download link for a session workspace file.
//
// Description:
//
// Retrieves a temporary HTTPS download link for a specified session workspace file. The path is obtained from the file paths returned by ListWorkspaceFiles, and the link is valid until the time specified by expiresAt.
//
// @param request - GetWorkspaceFileUrlRequest
//
// @return GetWorkspaceFileUrlResponse
func (client *Client) GetWorkspaceFileUrl(sessionId *string, request *GetWorkspaceFileUrlRequest) (_result *GetWorkspaceFileUrlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetWorkspaceFileUrlResponse{}
	_body, _err := client.GetWorkspaceFileUrlWithOptions(sessionId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists session artifacts.
//
// Description:
//
// Performs a paging query on the list of artifact files generated in regular sessions associated with the current identity. Supports filtering by file type and file name substring. Results are sorted in descending order by file modification time. After obtaining the sessionId and path of a returned entry, you can call GetWorkspaceFileUrl to obtain a temporary download URL.
//
// @param request - ListArtifactsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListArtifactsResponse
func (client *Client) ListArtifactsWithOptions(request *ListArtifactsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListArtifactsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FileTypes) {
		query["fileTypes"] = request.FileTypes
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

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListArtifacts"),
		Version:     dara.String("2026-08-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/v1/artifacts"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListArtifactsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists session artifacts.
//
// Description:
//
// Performs a paging query on the list of artifact files generated in regular sessions associated with the current identity. Supports filtering by file type and file name substring. Results are sorted in descending order by file modification time. After obtaining the sessionId and path of a returned entry, you can call GetWorkspaceFileUrl to obtain a temporary download URL.
//
// @param request - ListArtifactsRequest
//
// @return ListArtifactsResponse
func (client *Client) ListArtifacts(request *ListArtifactsRequest) (_result *ListArtifactsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListArtifactsResponse{}
	_body, _err := client.ListArtifactsWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists the scheduled tasks with artifact permissions.
//
// Description:
//
// Performs a paging query of the scheduled nodes for which the current identity has the artifact viewing permission (openagent:ListJobScheduleArtifacts) and that contain at least one valid artifact record. The list includes both enabled and disabled nodes. After you obtain the jobScheduleId, you can invoke ListJobScheduleArtifacts to query the artifact files of the scheduled node.
//
// @param request - ListAuthorizedJobSchedulesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAuthorizedJobSchedulesResponse
func (client *Client) ListAuthorizedJobSchedulesWithOptions(request *ListAuthorizedJobSchedulesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListAuthorizedJobSchedulesResponse, _err error) {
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

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAuthorizedJobSchedules"),
		Version:     dara.String("2026-08-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/v1/authorized-job-schedules"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAuthorizedJobSchedulesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists the scheduled tasks with artifact permissions.
//
// Description:
//
// Performs a paging query of the scheduled nodes for which the current identity has the artifact viewing permission (openagent:ListJobScheduleArtifacts) and that contain at least one valid artifact record. The list includes both enabled and disabled nodes. After you obtain the jobScheduleId, you can invoke ListJobScheduleArtifacts to query the artifact files of the scheduled node.
//
// @param request - ListAuthorizedJobSchedulesRequest
//
// @return ListAuthorizedJobSchedulesResponse
func (client *Client) ListAuthorizedJobSchedules(request *ListAuthorizedJobSchedulesRequest) (_result *ListAuthorizedJobSchedulesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListAuthorizedJobSchedulesResponse{}
	_body, _err := client.ListAuthorizedJobSchedulesWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists the artifacts of a scheduled task.
//
// Description:
//
// Performs a paging query for the list of artifact files generated across all executions of the specified scheduled task. Supports filtering by file category and literal substring of the file name. The results are sorted in descending order by file modification time. You can call ListAuthorizedJobSchedules to obtain a jobScheduleId with artifact viewing permissions, and then pass it to this operation to query the artifact details under the task.
//
// @param request - ListJobScheduleArtifactsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListJobScheduleArtifactsResponse
func (client *Client) ListJobScheduleArtifactsWithOptions(jobScheduleId *string, request *ListJobScheduleArtifactsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListJobScheduleArtifactsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FileTypes) {
		query["fileTypes"] = request.FileTypes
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

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListJobScheduleArtifacts"),
		Version:     dara.String("2026-08-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/v1/job-schedules/" + dara.PercentEncode(dara.StringValue(jobScheduleId)) + "/artifacts"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListJobScheduleArtifactsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists the artifacts of a scheduled task.
//
// Description:
//
// Performs a paging query for the list of artifact files generated across all executions of the specified scheduled task. Supports filtering by file category and literal substring of the file name. The results are sorted in descending order by file modification time. You can call ListAuthorizedJobSchedules to obtain a jobScheduleId with artifact viewing permissions, and then pass it to this operation to query the artifact details under the task.
//
// @param request - ListJobScheduleArtifactsRequest
//
// @return ListJobScheduleArtifactsResponse
func (client *Client) ListJobScheduleArtifacts(jobScheduleId *string, request *ListJobScheduleArtifactsRequest) (_result *ListJobScheduleArtifactsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListJobScheduleArtifactsResponse{}
	_body, _err := client.ListJobScheduleArtifactsWithOptions(jobScheduleId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists messages.
//
// Description:
//
// Performs a paged query on the message timeline of a specified session. Use the returned nextToken for paging to retrieve the next page.
//
// @param request - ListMessagesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListMessagesResponse
func (client *Client) ListMessagesWithOptions(sessionId *string, request *ListMessagesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListMessagesResponse, _err error) {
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

	if !dara.IsNil(request.RunId) {
		query["runId"] = request.RunId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListMessages"),
		Version:     dara.String("2026-08-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/v1/agent/sessions/" + dara.PercentEncode(dara.StringValue(sessionId)) + "/messages"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListMessagesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists messages.
//
// Description:
//
// Performs a paged query on the message timeline of a specified session. Use the returned nextToken for paging to retrieve the next page.
//
// @param request - ListMessagesRequest
//
// @return ListMessagesResponse
func (client *Client) ListMessages(sessionId *string, request *ListMessagesRequest) (_result *ListMessagesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListMessagesResponse{}
	_body, _err := client.ListMessagesWithOptions(sessionId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists the sessions.
//
// Description:
//
// Performs a paged query for the list of sessions accessible to the identity used to invoke the API. Use the returned nextToken to retrieve the next page.
//
// @param request - ListSessionsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListSessionsResponse
func (client *Client) ListSessionsWithOptions(request *ListSessionsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListSessionsResponse, _err error) {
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

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListSessions"),
		Version:     dara.String("2026-08-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/v1/agent/sessions"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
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
// Lists the sessions.
//
// Description:
//
// Performs a paged query for the list of sessions accessible to the identity used to invoke the API. Use the returned nextToken to retrieve the next page.
//
// @param request - ListSessionsRequest
//
// @return ListSessionsResponse
func (client *Client) ListSessions(request *ListSessionsRequest) (_result *ListSessionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListSessionsResponse{}
	_body, _err := client.ListSessionsWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists files in a session workspace.
//
// Description:
//
// Lists files in a specified session workspace by using a paged query. Supports paging and filtering by path prefix or file type. After obtaining the file path, you can invoke GetWorkspaceFileUrl to obtain a temporary download URL.
//
// @param request - ListWorkspaceFilesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListWorkspaceFilesResponse
func (client *Client) ListWorkspaceFilesWithOptions(sessionId *string, request *ListWorkspaceFilesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListWorkspaceFilesResponse, _err error) {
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

	if !dara.IsNil(request.Prefix) {
		query["prefix"] = request.Prefix
	}

	if !dara.IsNil(request.Type) {
		query["type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListWorkspaceFiles"),
		Version:     dara.String("2026-08-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/v1/agent/sessions/" + dara.PercentEncode(dara.StringValue(sessionId)) + "/workspace/files"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListWorkspaceFilesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists files in a session workspace.
//
// Description:
//
// Lists files in a specified session workspace by using a paged query. Supports paging and filtering by path prefix or file type. After obtaining the file path, you can invoke GetWorkspaceFileUrl to obtain a temporary download URL.
//
// @param request - ListWorkspaceFilesRequest
//
// @return ListWorkspaceFilesResponse
func (client *Client) ListWorkspaceFiles(sessionId *string, request *ListWorkspaceFilesRequest) (_result *ListWorkspaceFilesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListWorkspaceFilesResponse{}
	_body, _err := client.ListWorkspaceFilesWithOptions(sessionId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Sends a message.
//
// Description:
//
// Sends a message to a specified session, submits interrupt handling results, or reconnects to a specified run. Returns the run progress and results through a Server-Sent Events (SSE) stream.
//
// @param request - SendMessageRequest
//
// @param headers - SendMessageHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SendMessageResponse
func (client *Client) SendMessageWithSSE(sessionId *string, request *SendMessageRequest, headers *SendMessageHeaders, runtime *dara.RuntimeOptions, _yield chan *SendMessageResponse, _yieldErr chan error) {
	defer close(_yield)
	client.sendMessageWithSSE_opYieldFunc(_yield, _yieldErr, sessionId, request, headers, runtime)
	return
}

// Summary:
//
// Sends a message.
//
// Description:
//
// Sends a message to a specified session, submits interrupt handling results, or reconnects to a specified run. Returns the run progress and results through a Server-Sent Events (SSE) stream.
//
// @param request - SendMessageRequest
//
// @param headers - SendMessageHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SendMessageResponse
func (client *Client) SendMessageWithOptions(sessionId *string, request *SendMessageRequest, headers *SendMessageHeaders, runtime *dara.RuntimeOptions) (_result *SendMessageResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Attachments) {
		body["attachments"] = request.Attachments
	}

	if !dara.IsNil(request.Commands) {
		body["commands"] = request.Commands
	}

	if !dara.IsNil(request.Content) {
		body["content"] = request.Content
	}

	if !dara.IsNil(request.ModelId) {
		body["modelId"] = request.ModelId
	}

	if !dara.IsNil(request.Resume) {
		body["resume"] = request.Resume
	}

	if !dara.IsNil(request.RunId) {
		body["runId"] = request.RunId
	}

	if !dara.IsNil(request.Type) {
		body["type"] = request.Type
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.XOpenAgentIdempotencyKey) {
		realHeaders["X-OpenAgent-Idempotency-Key"] = dara.String(dara.ToString(dara.StringValue(headers.XOpenAgentIdempotencyKey)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SendMessage"),
		Version:     dara.String("2026-08-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/v1/agent/sessions/" + dara.PercentEncode(dara.StringValue(sessionId)) + "/messages"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("string"),
	}
	_result = &SendMessageResponse{}
	_body, _err := client.CallApi(params, req, runtime)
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
// Sends a message to a specified session, submits interrupt handling results, or reconnects to a specified run. Returns the run progress and results through a Server-Sent Events (SSE) stream.
//
// @param request - SendMessageRequest
//
// @return SendMessageResponse
func (client *Client) SendMessage(sessionId *string, request *SendMessageRequest) (_result *SendMessageResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &SendMessageHeaders{}
	_result = &SendMessageResponse{}
	_body, _err := client.SendMessageWithOptions(sessionId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the read-only mode.
//
// Description:
//
// Enables or disables read-only mode for the current account.
//
// @param request - UpdateReadonlyModeRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateReadonlyModeResponse
func (client *Client) UpdateReadonlyModeWithOptions(request *UpdateReadonlyModeRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateReadonlyModeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Value) {
		body["value"] = request.Value
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateReadonlyMode"),
		Version:     dara.String("2026-08-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/v1/user/configs/readonly"),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateReadonlyModeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the read-only mode.
//
// Description:
//
// Enables or disables read-only mode for the current account.
//
// @param request - UpdateReadonlyModeRequest
//
// @return UpdateReadonlyModeResponse
func (client *Client) UpdateReadonlyMode(request *UpdateReadonlyModeRequest) (_result *UpdateReadonlyModeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateReadonlyModeResponse{}
	_body, _err := client.UpdateReadonlyModeWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates a session.
//
// Description:
//
// Updates the title or pinned status of a specified session. Specify at least one of the title and pinned fields. Fields that are not passed remain unchanged.
//
// @param request - UpdateSessionRequest
//
// @param headers - UpdateSessionHeaders
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateSessionResponse
func (client *Client) UpdateSessionWithOptions(sessionId *string, request *UpdateSessionRequest, headers *UpdateSessionHeaders, runtime *dara.RuntimeOptions) (_result *UpdateSessionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Pinned) {
		body["pinned"] = request.Pinned
	}

	if !dara.IsNil(request.Title) {
		body["title"] = request.Title
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.XOpenAgentIdempotencyKey) {
		realHeaders["X-OpenAgent-Idempotency-Key"] = dara.String(dara.ToString(dara.StringValue(headers.XOpenAgentIdempotencyKey)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateSession"),
		Version:     dara.String("2026-08-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/v1/agent/sessions/" + dara.PercentEncode(dara.StringValue(sessionId))),
		Method:      dara.String("PATCH"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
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
// Updates a session.
//
// Description:
//
// Updates the title or pinned status of a specified session. Specify at least one of the title and pinned fields. Fields that are not passed remain unchanged.
//
// @param request - UpdateSessionRequest
//
// @return UpdateSessionResponse
func (client *Client) UpdateSession(sessionId *string, request *UpdateSessionRequest) (_result *UpdateSessionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := &UpdateSessionHeaders{}
	_result = &UpdateSessionResponse{}
	_body, _err := client.UpdateSessionWithOptions(sessionId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

func (client *Client) sendMessageWithSSE_opYieldFunc(_yield chan *SendMessageResponse, _yieldErr chan error, sessionId *string, request *SendMessageRequest, headers *SendMessageHeaders, runtime *dara.RuntimeOptions) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err := request.Validate()
		if _err != nil {
			_yieldErr <- _err
			return
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Attachments) {
		body["attachments"] = request.Attachments
	}

	if !dara.IsNil(request.Commands) {
		body["commands"] = request.Commands
	}

	if !dara.IsNil(request.Content) {
		body["content"] = request.Content
	}

	if !dara.IsNil(request.ModelId) {
		body["modelId"] = request.ModelId
	}

	if !dara.IsNil(request.Resume) {
		body["resume"] = request.Resume
	}

	if !dara.IsNil(request.RunId) {
		body["runId"] = request.RunId
	}

	if !dara.IsNil(request.Type) {
		body["type"] = request.Type
	}

	realHeaders := make(map[string]*string)
	if !dara.IsNil(headers.CommonHeaders) {
		realHeaders = headers.CommonHeaders
	}

	if !dara.IsNil(headers.XOpenAgentIdempotencyKey) {
		realHeaders["X-OpenAgent-Idempotency-Key"] = dara.String(dara.ToString(dara.StringValue(headers.XOpenAgentIdempotencyKey)))
	}

	req := &openapiutil.OpenApiRequest{
		Headers: realHeaders,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SendMessage"),
		Version:     dara.String("2026-08-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/openapi/v1/agent/sessions/" + dara.PercentEncode(dara.StringValue(sessionId)) + "/messages"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("string"),
	}
	sseResp := make(chan *openapi.SSEResponse, 1)
	go client.CallSSEApi(params, req, runtime, sseResp, _yieldErr)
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
