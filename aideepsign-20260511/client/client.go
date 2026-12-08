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
	client.ProductId = dara.String("AIDeepSign")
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
	client.Endpoint, _err = client.GetEndpoint(dara.String("aideepsign"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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
// Stops the batch C2PA trusted signing task for a specified OSS bucket.
//
// Description:
//
// ## Request description
//
// - This operation stops the batch trusted signing task for a bucket owned by the current authenticated account. TaskId is the parent bucket task ID returned by CreateC2paBucketSignTask.
//
// - If the returned Status is CANCELING, the task is being canceled. Repeated requests may return the completed CANCELED status.
//
// - You can call GetC2paSignResult to query the task status and final result.
//
// @param request - CancelC2paBucketSignTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CancelC2paBucketSignTaskResponse
func (client *Client) CancelC2paBucketSignTaskWithOptions(request *CancelC2paBucketSignTaskRequest, runtime *dara.RuntimeOptions) (_result *CancelC2paBucketSignTaskResponse, _err error) {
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
		Action:      dara.String("CancelC2paBucketSignTask"),
		Version:     dara.String("2026-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CancelC2paBucketSignTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Stops the batch C2PA trusted signing task for a specified OSS bucket.
//
// Description:
//
// ## Request description
//
// - This operation stops the batch trusted signing task for a bucket owned by the current authenticated account. TaskId is the parent bucket task ID returned by CreateC2paBucketSignTask.
//
// - If the returned Status is CANCELING, the task is being canceled. Repeated requests may return the completed CANCELED status.
//
// - You can call GetC2paSignResult to query the task status and final result.
//
// @param request - CancelC2paBucketSignTaskRequest
//
// @return CancelC2paBucketSignTaskResponse
func (client *Client) CancelC2paBucketSignTask(request *CancelC2paBucketSignTaskRequest) (_result *CancelC2paBucketSignTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CancelC2paBucketSignTaskResponse{}
	_body, _err := client.CancelC2paBucketSignTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a batch C2PA content credential signing task for files in a specified OSS bucket.
//
// Description:
//
// Creates a batch standard C2PA content credential signing task for an OSS bucket. The service recursively scans non-directory objects under SourcePrefix and supports JPEG/JPG, PNG, MP4, as well as FLAC, M4A, MP3, and WAV audio formats. A single task includes up to 20,000 non-directory objects by default, and the size of a single file cannot exceed 800 MiB.
//
// Before you call this operation, make sure that AliyunServiceRoleForAIDeepSign has been granted the OSS List and Get permissions on the source prefix, and the Get and Put permissions on the output prefix. SourceType, SoftwareAgent, and CustomAssertions are optional parameters. The values specified during creation are applied to each file in the batch.
//
// A successful creation only indicates that the task has been accepted. Save the returned TaskId to query the status and statistics by using GetC2paSignResult. You can use PauseC2paBucketSignTask, ResumeC2paBucketSignTask, and CancelC2paBucketSignTask to control the task.
//
// The signature files are written to ai-deepsign-signed/<TaskId>/<folder of the object relative to SourcePrefix>/<original file name>_signed.<extension> in the same bucket, preserving the relative subdirectory and source file extensions. The final JSON report is saved as ai-deepsign-signed/<TaskId>/c2pa_report.json.
//
// This operation is metered based on the number of successfully signed files. The same account can create multiple tasks for the same bucket and prefix, and each task uses an independent output directory. Duplicate creations may result in duplicate signing and metering.
//
// @param request - CreateC2paBucketSignTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateC2paBucketSignTaskResponse
func (client *Client) CreateC2paBucketSignTaskWithOptions(request *CreateC2paBucketSignTaskRequest, runtime *dara.RuntimeOptions) (_result *CreateC2paBucketSignTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BucketName) {
		query["BucketName"] = request.BucketName
	}

	if !dara.IsNil(request.BucketRegionId) {
		query["BucketRegionId"] = request.BucketRegionId
	}

	if !dara.IsNil(request.CustomAssertions) {
		query["CustomAssertions"] = request.CustomAssertions
	}

	if !dara.IsNil(request.SoftwareAgent) {
		query["SoftwareAgent"] = request.SoftwareAgent
	}

	if !dara.IsNil(request.SourcePrefix) {
		query["SourcePrefix"] = request.SourcePrefix
	}

	if !dara.IsNil(request.SourceType) {
		query["SourceType"] = request.SourceType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateC2paBucketSignTask"),
		Version:     dara.String("2026-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateC2paBucketSignTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a batch C2PA content credential signing task for files in a specified OSS bucket.
//
// Description:
//
// Creates a batch standard C2PA content credential signing task for an OSS bucket. The service recursively scans non-directory objects under SourcePrefix and supports JPEG/JPG, PNG, MP4, as well as FLAC, M4A, MP3, and WAV audio formats. A single task includes up to 20,000 non-directory objects by default, and the size of a single file cannot exceed 800 MiB.
//
// Before you call this operation, make sure that AliyunServiceRoleForAIDeepSign has been granted the OSS List and Get permissions on the source prefix, and the Get and Put permissions on the output prefix. SourceType, SoftwareAgent, and CustomAssertions are optional parameters. The values specified during creation are applied to each file in the batch.
//
// A successful creation only indicates that the task has been accepted. Save the returned TaskId to query the status and statistics by using GetC2paSignResult. You can use PauseC2paBucketSignTask, ResumeC2paBucketSignTask, and CancelC2paBucketSignTask to control the task.
//
// The signature files are written to ai-deepsign-signed/<TaskId>/<folder of the object relative to SourcePrefix>/<original file name>_signed.<extension> in the same bucket, preserving the relative subdirectory and source file extensions. The final JSON report is saved as ai-deepsign-signed/<TaskId>/c2pa_report.json.
//
// This operation is metered based on the number of successfully signed files. The same account can create multiple tasks for the same bucket and prefix, and each task uses an independent output directory. Duplicate creations may result in duplicate signing and metering.
//
// @param request - CreateC2paBucketSignTaskRequest
//
// @return CreateC2paBucketSignTaskResponse
func (client *Client) CreateC2paBucketSignTask(request *CreateC2paBucketSignTaskRequest) (_result *CreateC2paBucketSignTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateC2paBucketSignTaskResponse{}
	_body, _err := client.CreateC2paBucketSignTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a C2PA content credential signing task for a specified file and returns the task ID.
//
// Description:
//
// Adds standard C2PA content credentials to a single JPEG, JPG, PNG, MP4, FLAC, M4A, MP3, or WAV file. The operation receives an accessible absolute HTTP or HTTPS file URL, asynchronously retrieves and signs the file, and returns a `TaskId` for querying the result. The size of a single file cannot exceed 800 MiB.
//
// You can declare the content source, software name, and custom business data by using the optional `SourceType`, `SoftwareAgent`, and `CustomAssertions` parameters. This information is written into the content credentials of the signature file.
//
// A successful creation only indicates that the request is accepted. Save the returned `TaskId` and call `GetC2paSignResult` to query the final status and signing result.
//
// This operation is independent of the synchronous `SignUserImage` operation. It only supports creating tasks by using file URLs and does not accept file content, buckets, object keys, caller-specified task IDs, or idempotency keys. This operation is metered based on the number of successfully signed files. Repeated calls create different tasks. Do not create tasks repeatedly before confirming the task result to avoid duplicate signing and metering.
//
// @param request - CreateC2paSignTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateC2paSignTaskResponse
func (client *Client) CreateC2paSignTaskWithOptions(request *CreateC2paSignTaskRequest, runtime *dara.RuntimeOptions) (_result *CreateC2paSignTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AllowOverwrite) {
		query["AllowOverwrite"] = request.AllowOverwrite
	}

	if !dara.IsNil(request.BucketName) {
		query["BucketName"] = request.BucketName
	}

	if !dara.IsNil(request.BucketRegionId) {
		query["BucketRegionId"] = request.BucketRegionId
	}

	if !dara.IsNil(request.CawgCredentialId) {
		query["CawgCredentialId"] = request.CawgCredentialId
	}

	if !dara.IsNil(request.CustomAssertions) {
		query["CustomAssertions"] = request.CustomAssertions
	}

	if !dara.IsNil(request.FileUrl) {
		query["FileUrl"] = request.FileUrl
	}

	if !dara.IsNil(request.ObjectKey) {
		query["ObjectKey"] = request.ObjectKey
	}

	if !dara.IsNil(request.SoftwareAgent) {
		query["SoftwareAgent"] = request.SoftwareAgent
	}

	if !dara.IsNil(request.SourceType) {
		query["SourceType"] = request.SourceType
	}

	if !dara.IsNil(request.TargetBucketName) {
		query["TargetBucketName"] = request.TargetBucketName
	}

	if !dara.IsNil(request.TargetBucketRegion) {
		query["TargetBucketRegion"] = request.TargetBucketRegion
	}

	if !dara.IsNil(request.TargetObjectKey) {
		query["TargetObjectKey"] = request.TargetObjectKey
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateC2paSignTask"),
		Version:     dara.String("2026-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateC2paSignTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a C2PA content credential signing task for a specified file and returns the task ID.
//
// Description:
//
// Adds standard C2PA content credentials to a single JPEG, JPG, PNG, MP4, FLAC, M4A, MP3, or WAV file. The operation receives an accessible absolute HTTP or HTTPS file URL, asynchronously retrieves and signs the file, and returns a `TaskId` for querying the result. The size of a single file cannot exceed 800 MiB.
//
// You can declare the content source, software name, and custom business data by using the optional `SourceType`, `SoftwareAgent`, and `CustomAssertions` parameters. This information is written into the content credentials of the signature file.
//
// A successful creation only indicates that the request is accepted. Save the returned `TaskId` and call `GetC2paSignResult` to query the final status and signing result.
//
// This operation is independent of the synchronous `SignUserImage` operation. It only supports creating tasks by using file URLs and does not accept file content, buckets, object keys, caller-specified task IDs, or idempotency keys. This operation is metered based on the number of successfully signed files. Repeated calls create different tasks. Do not create tasks repeatedly before confirming the task result to avoid duplicate signing and metering.
//
// @param request - CreateC2paSignTaskRequest
//
// @return CreateC2paSignTaskResponse
func (client *Client) CreateC2paSignTask(request *CreateC2paSignTaskRequest) (_result *CreateC2paSignTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateC2paSignTaskResponse{}
	_body, _err := client.CreateC2paSignTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits an image for defect detection and returns a task ID for querying the result.
//
// Description:
//
// ## Request description
//
// - This operation submits an image to the server for defect detection, including but not limited to abnormal issues such as a blurred main subject, distortion, and reflection.
//
// - **ImageUrl is required*	- and must be a publicly accessible HTTP or HTTPS URL. Currently, images from outside the Chinese mainland are not supported. Only image URLs accessible over the public network in the Chinese mainland are supported. We recommend that you upload the image to an Alibaba Cloud OSS bucket in a region in the Chinese mainland, and then use the presigned URL of the image as the input parameter for this operation. References: [How to obtain the URL of a single file or the URLs of multiple files](https://www.alibabacloud.com/help/en/oss/user-guide/how-to-obtain-the-url-of-a-single-object-or-the-urls-of-multiple-objects).
//
// - After the task is successfully submitted, a task ID is immediately returned. Regardless of whether the task is completed immediately or still in progress, you must call the GetImageDefectDetectionTaskResult operation and use polling to obtain the final detection result.
//
// - If a parameter error or other issue occurs during the submission process, the corresponding error message is directly returned without creating a task record.
//
// - The image size must not exceed 10 MB. Detection fails for images that exceed this limit.
//
// @param request - CreateImageDefectDetectionTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateImageDefectDetectionTaskResponse
func (client *Client) CreateImageDefectDetectionTaskWithOptions(request *CreateImageDefectDetectionTaskRequest, runtime *dara.RuntimeOptions) (_result *CreateImageDefectDetectionTaskResponse, _err error) {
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

	if !dara.IsNil(request.ImageUrl) {
		query["ImageUrl"] = request.ImageUrl
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateImageDefectDetectionTask"),
		Version:     dara.String("2026-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateImageDefectDetectionTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits an image for defect detection and returns a task ID for querying the result.
//
// Description:
//
// ## Request description
//
// - This operation submits an image to the server for defect detection, including but not limited to abnormal issues such as a blurred main subject, distortion, and reflection.
//
// - **ImageUrl is required*	- and must be a publicly accessible HTTP or HTTPS URL. Currently, images from outside the Chinese mainland are not supported. Only image URLs accessible over the public network in the Chinese mainland are supported. We recommend that you upload the image to an Alibaba Cloud OSS bucket in a region in the Chinese mainland, and then use the presigned URL of the image as the input parameter for this operation. References: [How to obtain the URL of a single file or the URLs of multiple files](https://www.alibabacloud.com/help/en/oss/user-guide/how-to-obtain-the-url-of-a-single-object-or-the-urls-of-multiple-objects).
//
// - After the task is successfully submitted, a task ID is immediately returned. Regardless of whether the task is completed immediately or still in progress, you must call the GetImageDefectDetectionTaskResult operation and use polling to obtain the final detection result.
//
// - If a parameter error or other issue occurs during the submission process, the corresponding error message is directly returned without creating a task record.
//
// - The image size must not exceed 10 MB. Detection fails for images that exceed this limit.
//
// @param request - CreateImageDefectDetectionTaskRequest
//
// @return CreateImageDefectDetectionTaskResponse
func (client *Client) CreateImageDefectDetectionTask(request *CreateImageDefectDetectionTaskRequest) (_result *CreateImageDefectDetectionTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateImageDefectDetectionTaskResponse{}
	_body, _err := client.CreateImageDefectDetectionTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an asynchronous image tampering detection task and returns the task ID.
//
// Description:
//
// ## Request description
//
// - **ImageUrl*	- is required and must be a publicly accessible HTTP or HTTPS URL.
//
// - Images from outside the Chinese mainland are not supported. Only image URLs accessible over the public network in the Chinese mainland are supported. Upload the image to an Alibaba Cloud OSS bucket in a region in the Chinese mainland and use the pre-signed URL of the image as the input parameter for this operation. References: [How to obtain the URL of a single file or the URLs of multiple files](https://www.alibabacloud.com/help/en/oss/user-guide/how-to-obtain-the-url-of-a-single-object-or-the-urls-of-multiple-objects)
//
// - The **DetectType*	- parameter is deprecated. This parameter is still accepted (`tamper` or `aigc`) but does not affect the actual detection pattern. Tampering detection is executed regardless of the value, and `DetectMode=tamper` is returned. New invokers should not pass this parameter.
//
// - The **UseTamperSmallModel*	- parameter specifies whether to use a small model. If Settings is `true`, the small model is used and no large model report is generated. If Settings is `false` or left empty, the large model is used by default, and a comprehensive analysis report from the large model is returned.
//
// @param request - CreateImageDetectionTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateImageDetectionTaskResponse
func (client *Client) CreateImageDetectionTaskWithOptions(request *CreateImageDetectionTaskRequest, runtime *dara.RuntimeOptions) (_result *CreateImageDetectionTaskResponse, _err error) {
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

	if !dara.IsNil(request.DetectType) {
		query["DetectType"] = request.DetectType
	}

	if !dara.IsNil(request.ImageUrl) {
		query["ImageUrl"] = request.ImageUrl
	}

	if !dara.IsNil(request.UseTamperSmallModel) {
		query["UseTamperSmallModel"] = request.UseTamperSmallModel
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateImageDetectionTask"),
		Version:     dara.String("2026-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateImageDetectionTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an asynchronous image tampering detection task and returns the task ID.
//
// Description:
//
// ## Request description
//
// - **ImageUrl*	- is required and must be a publicly accessible HTTP or HTTPS URL.
//
// - Images from outside the Chinese mainland are not supported. Only image URLs accessible over the public network in the Chinese mainland are supported. Upload the image to an Alibaba Cloud OSS bucket in a region in the Chinese mainland and use the pre-signed URL of the image as the input parameter for this operation. References: [How to obtain the URL of a single file or the URLs of multiple files](https://www.alibabacloud.com/help/en/oss/user-guide/how-to-obtain-the-url-of-a-single-object-or-the-urls-of-multiple-objects)
//
// - The **DetectType*	- parameter is deprecated. This parameter is still accepted (`tamper` or `aigc`) but does not affect the actual detection pattern. Tampering detection is executed regardless of the value, and `DetectMode=tamper` is returned. New invokers should not pass this parameter.
//
// - The **UseTamperSmallModel*	- parameter specifies whether to use a small model. If Settings is `true`, the small model is used and no large model report is generated. If Settings is `false` or left empty, the large model is used by default, and a comprehensive analysis report from the large model is returned.
//
// @param request - CreateImageDetectionTaskRequest
//
// @return CreateImageDetectionTaskResponse
func (client *Client) CreateImageDetectionTask(request *CreateImageDetectionTaskRequest) (_result *CreateImageDetectionTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateImageDetectionTaskResponse{}
	_body, _err := client.CreateImageDetectionTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits a screenshot of an individual income tax record for forgery detection and returns a task ID.
//
// Description:
//
// ## Request instructions
//
// - **ImageUrl*	- is required and must be a publicly accessible HTTP or HTTPS URL. The server must be able to download the image from this URL.
//
// - Currently, images from outside the Chinese mainland are not supported. Only images accessible from the public network within the Chinese mainland are supported. We recommend that you first upload the image to an Alibaba Cloud OSS bucket in a region within the Chinese mainland, and then use the pre-signed URL of the image as the input parameter for this operation. References: [How to obtain the URL of a single file or the URLs of multiple files](https://www.alibabacloud.com/help/en/oss/user-guide/how-to-obtain-the-url-of-a-single-object-or-the-urls-of-multiple-objects)
//
// - The image size cannot exceed 10 MB. Detection will be failed for images that exceed this limit.
//
// @param request - CreateImageIncomeTaxDetectionTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateImageIncomeTaxDetectionTaskResponse
func (client *Client) CreateImageIncomeTaxDetectionTaskWithOptions(request *CreateImageIncomeTaxDetectionTaskRequest, runtime *dara.RuntimeOptions) (_result *CreateImageIncomeTaxDetectionTaskResponse, _err error) {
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

	if !dara.IsNil(request.ImageUrl) {
		query["ImageUrl"] = request.ImageUrl
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateImageIncomeTaxDetectionTask"),
		Version:     dara.String("2026-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateImageIncomeTaxDetectionTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits a screenshot of an individual income tax record for forgery detection and returns a task ID.
//
// Description:
//
// ## Request instructions
//
// - **ImageUrl*	- is required and must be a publicly accessible HTTP or HTTPS URL. The server must be able to download the image from this URL.
//
// - Currently, images from outside the Chinese mainland are not supported. Only images accessible from the public network within the Chinese mainland are supported. We recommend that you first upload the image to an Alibaba Cloud OSS bucket in a region within the Chinese mainland, and then use the pre-signed URL of the image as the input parameter for this operation. References: [How to obtain the URL of a single file or the URLs of multiple files](https://www.alibabacloud.com/help/en/oss/user-guide/how-to-obtain-the-url-of-a-single-object-or-the-urls-of-multiple-objects)
//
// - The image size cannot exceed 10 MB. Detection will be failed for images that exceed this limit.
//
// @param request - CreateImageIncomeTaxDetectionTaskRequest
//
// @return CreateImageIncomeTaxDetectionTaskResponse
func (client *Client) CreateImageIncomeTaxDetectionTask(request *CreateImageIncomeTaxDetectionTaskRequest) (_result *CreateImageIncomeTaxDetectionTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateImageIncomeTaxDetectionTaskResponse{}
	_body, _err := client.CreateImageIncomeTaxDetectionTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Generates an image based on the provided text description and returns the task ID.
//
// Description:
//
// ## Request description
//
// - This operation creates an AI image generation task. The system generates the corresponding image based on the positive prompt provided by the user.
//
// - You can configure parameters such as the negative prompt, model, and image size to optimize the generation results.
//
// - By default, the generated image is automatically embedded with a C2PA digital signature. You can choose whether to add a watermark in the lower-right corner.
//
// - You can set the `ClientToken` parameter to ensure the idempotence of the request and guarantee uniqueness across different requests.
//
// - After the task is created, use the `TaskId` to call the `GetImageTaskResult` operation to query the generation result.
//
// @param request - CreateImageTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateImageTaskResponse
func (client *Client) CreateImageTaskWithOptions(request *CreateImageTaskRequest, runtime *dara.RuntimeOptions) (_result *CreateImageTaskResponse, _err error) {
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

	if !dara.IsNil(request.Model) {
		query["Model"] = request.Model
	}

	if !dara.IsNil(request.N) {
		query["N"] = request.N
	}

	if !dara.IsNil(request.NegativePrompt) {
		query["NegativePrompt"] = request.NegativePrompt
	}

	if !dara.IsNil(request.Prompt) {
		query["Prompt"] = request.Prompt
	}

	if !dara.IsNil(request.PromptExtend) {
		query["PromptExtend"] = request.PromptExtend
	}

	if !dara.IsNil(request.Seed) {
		query["Seed"] = request.Seed
	}

	if !dara.IsNil(request.Size) {
		query["Size"] = request.Size
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateImageTask"),
		Version:     dara.String("2026-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateImageTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Generates an image based on the provided text description and returns the task ID.
//
// Description:
//
// ## Request description
//
// - This operation creates an AI image generation task. The system generates the corresponding image based on the positive prompt provided by the user.
//
// - You can configure parameters such as the negative prompt, model, and image size to optimize the generation results.
//
// - By default, the generated image is automatically embedded with a C2PA digital signature. You can choose whether to add a watermark in the lower-right corner.
//
// - You can set the `ClientToken` parameter to ensure the idempotence of the request and guarantee uniqueness across different requests.
//
// - After the task is created, use the `TaskId` to call the `GetImageTaskResult` operation to query the generation result.
//
// @param request - CreateImageTaskRequest
//
// @return CreateImageTaskResponse
func (client *Client) CreateImageTask(request *CreateImageTaskRequest) (_result *CreateImageTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateImageTaskResponse{}
	_body, _err := client.CreateImageTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an image sensitive information scan task and returns the task ID.
//
// Description:
//
// ## Operation description
//
// - **ImageUrl*	- is required and must be a publicly accessible HTTP/HTTPS URL.
//
// - External images are not supported. Only image URLs accessible from the Chinese mainland public network are supported. Upload images to an Alibaba Cloud OSS bucket in a Chinese mainland region first, and then use the pre-signed URL of the image as the input parameter of this operation. References: [How to obtain the URL of a single file or the URLs of multiple files](https://www.alibabacloud.com/help/en/oss/user-guide/how-to-obtain-the-url-of-a-single-object-or-the-urls-of-multiple-objects).
//
// - The size of the image uploaded by using ImageUrl cannot exceed 10 MB.
//
// - The optional parameter **ClientToken*	- ensures the idempotence of the request. The client generates this parameter value, which must be unique across different requests. ClientToken supports only ASCII characters and cannot exceed 64 characters.
//
// @param request - CreateSensitiveScanTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateSensitiveScanTaskResponse
func (client *Client) CreateSensitiveScanTaskWithOptions(request *CreateSensitiveScanTaskRequest, runtime *dara.RuntimeOptions) (_result *CreateSensitiveScanTaskResponse, _err error) {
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

	if !dara.IsNil(request.ImageUrl) {
		query["ImageUrl"] = request.ImageUrl
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateSensitiveScanTask"),
		Version:     dara.String("2026-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateSensitiveScanTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an image sensitive information scan task and returns the task ID.
//
// Description:
//
// ## Operation description
//
// - **ImageUrl*	- is required and must be a publicly accessible HTTP/HTTPS URL.
//
// - External images are not supported. Only image URLs accessible from the Chinese mainland public network are supported. Upload images to an Alibaba Cloud OSS bucket in a Chinese mainland region first, and then use the pre-signed URL of the image as the input parameter of this operation. References: [How to obtain the URL of a single file or the URLs of multiple files](https://www.alibabacloud.com/help/en/oss/user-guide/how-to-obtain-the-url-of-a-single-object-or-the-urls-of-multiple-objects).
//
// - The size of the image uploaded by using ImageUrl cannot exceed 10 MB.
//
// - The optional parameter **ClientToken*	- ensures the idempotence of the request. The client generates this parameter value, which must be unique across different requests. ClientToken supports only ASCII characters and cannot exceed 64 characters.
//
// @param request - CreateSensitiveScanTaskRequest
//
// @return CreateSensitiveScanTaskResponse
func (client *Client) CreateSensitiveScanTask(request *CreateSensitiveScanTaskRequest) (_result *CreateSensitiveScanTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateSensitiveScanTaskResponse{}
	_body, _err := client.CreateSensitiveScanTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a video generation task.
//
// Description:
//
// ## Request description
//
// - This operation creates an AI video generation task. The system generates a video based on the positive prompt provided by the user.
//
// - By default, the generated video is automatically embedded with a C2PA digital signature.
//
// - After the task is created, call the `GetVideoTaskResult` operation with the `TaskId` to query the generation result.
//
// @param request - CreateVideoTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateVideoTaskResponse
func (client *Client) CreateVideoTaskWithOptions(request *CreateVideoTaskRequest, runtime *dara.RuntimeOptions) (_result *CreateVideoTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Audio) {
		query["Audio"] = request.Audio
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.Duration) {
		query["Duration"] = request.Duration
	}

	if !dara.IsNil(request.Model) {
		query["Model"] = request.Model
	}

	if !dara.IsNil(request.Prompt) {
		query["Prompt"] = request.Prompt
	}

	if !dara.IsNil(request.PromptExtend) {
		query["PromptExtend"] = request.PromptExtend
	}

	if !dara.IsNil(request.Ratio) {
		query["Ratio"] = request.Ratio
	}

	if !dara.IsNil(request.Resolution) {
		query["Resolution"] = request.Resolution
	}

	if !dara.IsNil(request.Seed) {
		query["Seed"] = request.Seed
	}

	if !dara.IsNil(request.Watermark) {
		query["Watermark"] = request.Watermark
	}

	if !dara.IsNil(request.Media) {
		query["Media"] = request.Media
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateVideoTask"),
		Version:     dara.String("2026-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateVideoTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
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
// ## Request description
//
// - This operation creates an AI video generation task. The system generates a video based on the positive prompt provided by the user.
//
// - By default, the generated video is automatically embedded with a C2PA digital signature.
//
// - After the task is created, call the `GetVideoTaskResult` operation with the `TaskId` to query the generation result.
//
// @param request - CreateVideoTaskRequest
//
// @return CreateVideoTaskResponse
func (client *Client) CreateVideoTask(request *CreateVideoTaskRequest) (_result *CreateVideoTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateVideoTaskResponse{}
	_body, _err := client.CreateVideoTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits an invisible watermark embedding task to embed specified watermark content into an image, video, or audio file, and returns a task ID for asynchronous query of the embedded output.
//
// Description:
//
// ## Request description
//
// - **Site and file accessibility**: This service has two sites: Hangzhou and Singapore (ap-southeast-1). Files are downloaded by the node of the site that receives the request. Both sites can access public URLs, including cross-border retrieval of files from the other site\\"s region. However, cross-border link latency and source bucket ACLs are not guaranteed by this service. **Upload the file to an Alibaba Cloud OSS bucket in the same region as the called site (Hangzhou site -> regions in the Chinese mainland, Singapore site -> ap-southeast-1), and then use the presigned URL of the file as the input parameter for this operation.*	- References: [How to obtain the URL of a single object or the URLs of multiple objects](https://www.alibabacloud.com/help/en/oss/user-guide/how-to-obtain-the-url-of-a-single-object-or-the-urls-of-multiple-objects)
//
// - **FileType*	- must match the actual file type. The file type specified for extraction must also match the one specified for embedding.
//
// - The maximum supported file size is **150 MB**.
//
// - Image resolution limits: short side ≥ 128 px, long side ≤ 6000 px.
//
// - Video duration limit: ≤ 180s.
//
// - The task completion time is approximately equal to the file duration. For example, embedding a 10-second video takes about 10 seconds.
//
// - If the submission fails, no task record is created, and a synchronous error is returned directly.
//
// Supported file formats (input/output)
//
// | Category | Input | Output |
//
// | --- | --- | --- |
//
// | image | JPEG, JPG, PNG, BMP, WEBP | Same as the input format |
//
// | video | MP4, MOV, MKV, AVI, TS | Unified MP4 container (H.264, yuv420p), with the same resolution and frame rate as the input |
//
// | audio | WAV, MP3, M4A, AAC, FLAC, OGG, WMA, OPUS, AMR | Always WAV (PCM 16-bit), with the same sample rate and number of channels as the input |
//
// @param request - CreateWatermarkEmbedTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateWatermarkEmbedTaskResponse
func (client *Client) CreateWatermarkEmbedTaskWithOptions(request *CreateWatermarkEmbedTaskRequest, runtime *dara.RuntimeOptions) (_result *CreateWatermarkEmbedTaskResponse, _err error) {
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

	if !dara.IsNil(request.FileType) {
		query["FileType"] = request.FileType
	}

	if !dara.IsNil(request.FileUrl) {
		query["FileUrl"] = request.FileUrl
	}

	if !dara.IsNil(request.Level) {
		query["Level"] = request.Level
	}

	if !dara.IsNil(request.Reserved) {
		query["Reserved"] = request.Reserved
	}

	if !dara.IsNil(request.WatermarkContent) {
		query["WatermarkContent"] = request.WatermarkContent
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateWatermarkEmbedTask"),
		Version:     dara.String("2026-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateWatermarkEmbedTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits an invisible watermark embedding task to embed specified watermark content into an image, video, or audio file, and returns a task ID for asynchronous query of the embedded output.
//
// Description:
//
// ## Request description
//
// - **Site and file accessibility**: This service has two sites: Hangzhou and Singapore (ap-southeast-1). Files are downloaded by the node of the site that receives the request. Both sites can access public URLs, including cross-border retrieval of files from the other site\\"s region. However, cross-border link latency and source bucket ACLs are not guaranteed by this service. **Upload the file to an Alibaba Cloud OSS bucket in the same region as the called site (Hangzhou site -> regions in the Chinese mainland, Singapore site -> ap-southeast-1), and then use the presigned URL of the file as the input parameter for this operation.*	- References: [How to obtain the URL of a single object or the URLs of multiple objects](https://www.alibabacloud.com/help/en/oss/user-guide/how-to-obtain-the-url-of-a-single-object-or-the-urls-of-multiple-objects)
//
// - **FileType*	- must match the actual file type. The file type specified for extraction must also match the one specified for embedding.
//
// - The maximum supported file size is **150 MB**.
//
// - Image resolution limits: short side ≥ 128 px, long side ≤ 6000 px.
//
// - Video duration limit: ≤ 180s.
//
// - The task completion time is approximately equal to the file duration. For example, embedding a 10-second video takes about 10 seconds.
//
// - If the submission fails, no task record is created, and a synchronous error is returned directly.
//
// Supported file formats (input/output)
//
// | Category | Input | Output |
//
// | --- | --- | --- |
//
// | image | JPEG, JPG, PNG, BMP, WEBP | Same as the input format |
//
// | video | MP4, MOV, MKV, AVI, TS | Unified MP4 container (H.264, yuv420p), with the same resolution and frame rate as the input |
//
// | audio | WAV, MP3, M4A, AAC, FLAC, OGG, WMA, OPUS, AMR | Always WAV (PCM 16-bit), with the same sample rate and number of channels as the input |
//
// @param request - CreateWatermarkEmbedTaskRequest
//
// @return CreateWatermarkEmbedTaskResponse
func (client *Client) CreateWatermarkEmbedTask(request *CreateWatermarkEmbedTaskRequest) (_result *CreateWatermarkEmbedTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateWatermarkEmbedTaskResponse{}
	_body, _err := client.CreateWatermarkEmbedTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits an invisible watermark extraction task to extract invisible watermarks from image, video, or audio files, and returns a task ID for asynchronous query of the extraction results.
//
// Description:
//
// ## Request description
//
// - **Site and file accessibility**: This service is available at two sites: Hangzhou and Singapore (ap-southeast-1). Files are downloaded by the node of the site that processes the request. Both sites can access public URLs, including cross-border retrieval of files from the other site\\"s region. However, cross-border link latency and source bucket ACLs are not guaranteed by this service. **Upload the file to an Alibaba Cloud OSS bucket in the same region as the site you invoke (Hangzhou site -> regions in the Chinese mainland, Singapore site -> ap-southeast-1), and then use the presigned URL of the file as the input parameter for this operation.*	- References: [How to obtain the URL of a single object or the URLs of multiple objects](https://www.alibabacloud.com/help/en/oss/user-guide/how-to-obtain-the-url-of-a-single-object-or-the-urls-of-multiple-objects).
//
// - **FileType must match the embedding type**: Ensure that the file type (image, video, or audio) for extraction is the same as the file type used when the watermark was embedded.
//
// - **Region isolation**: Watermarks embedded in a specific region can only be extracted in the same region. Cross-region extraction results in GetWatermarkExtractTaskResult returning `Detected=false` (with a prompt in `Message`), and no irrelevant content from the local region is returned.
//
// - **File size limit**: The maximum file size is **150 MB**.
//
// - **Processing duration**: Approximately the same as the actual playback duration of the file. For example, a 10-second video is expected to take about 10 seconds to complete the watermark extraction process.
//
// Supported file formats (input)
//
// | Tier | Input | Output |
//
// | --- | --- | --- |
//
// | image | JPEG, JPG, PNG, BMP, and WEBP (same tier as the embedding side) | No media artifacts. Returns Detected and watermark content. |
//
// | video | FFmpeg-decodable containers such as MP4, MOV, MKV, AVI, and TS | Same as above |
//
// | audio | WAV, MP3, M4A, AAC, FLAC, OGG, WMA, Opus, and AMR, identified by content | Same as above |
//
// @param request - CreateWatermarkExtractTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateWatermarkExtractTaskResponse
func (client *Client) CreateWatermarkExtractTaskWithOptions(request *CreateWatermarkExtractTaskRequest, runtime *dara.RuntimeOptions) (_result *CreateWatermarkExtractTaskResponse, _err error) {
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

	if !dara.IsNil(request.FileType) {
		query["FileType"] = request.FileType
	}

	if !dara.IsNil(request.FileUrl) {
		query["FileUrl"] = request.FileUrl
	}

	if !dara.IsNil(request.Reserved) {
		query["Reserved"] = request.Reserved
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateWatermarkExtractTask"),
		Version:     dara.String("2026-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateWatermarkExtractTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits an invisible watermark extraction task to extract invisible watermarks from image, video, or audio files, and returns a task ID for asynchronous query of the extraction results.
//
// Description:
//
// ## Request description
//
// - **Site and file accessibility**: This service is available at two sites: Hangzhou and Singapore (ap-southeast-1). Files are downloaded by the node of the site that processes the request. Both sites can access public URLs, including cross-border retrieval of files from the other site\\"s region. However, cross-border link latency and source bucket ACLs are not guaranteed by this service. **Upload the file to an Alibaba Cloud OSS bucket in the same region as the site you invoke (Hangzhou site -> regions in the Chinese mainland, Singapore site -> ap-southeast-1), and then use the presigned URL of the file as the input parameter for this operation.*	- References: [How to obtain the URL of a single object or the URLs of multiple objects](https://www.alibabacloud.com/help/en/oss/user-guide/how-to-obtain-the-url-of-a-single-object-or-the-urls-of-multiple-objects).
//
// - **FileType must match the embedding type**: Ensure that the file type (image, video, or audio) for extraction is the same as the file type used when the watermark was embedded.
//
// - **Region isolation**: Watermarks embedded in a specific region can only be extracted in the same region. Cross-region extraction results in GetWatermarkExtractTaskResult returning `Detected=false` (with a prompt in `Message`), and no irrelevant content from the local region is returned.
//
// - **File size limit**: The maximum file size is **150 MB**.
//
// - **Processing duration**: Approximately the same as the actual playback duration of the file. For example, a 10-second video is expected to take about 10 seconds to complete the watermark extraction process.
//
// Supported file formats (input)
//
// | Tier | Input | Output |
//
// | --- | --- | --- |
//
// | image | JPEG, JPG, PNG, BMP, and WEBP (same tier as the embedding side) | No media artifacts. Returns Detected and watermark content. |
//
// | video | FFmpeg-decodable containers such as MP4, MOV, MKV, AVI, and TS | Same as above |
//
// | audio | WAV, MP3, M4A, AAC, FLAC, OGG, WMA, Opus, and AMR, identified by content | Same as above |
//
// @param request - CreateWatermarkExtractTaskRequest
//
// @return CreateWatermarkExtractTaskResponse
func (client *Client) CreateWatermarkExtractTask(request *CreateWatermarkExtractTaskRequest) (_result *CreateWatermarkExtractTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateWatermarkExtractTaskResponse{}
	_body, _err := client.CreateWatermarkExtractTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits a combined task for invisible watermark embedding and C2PA signing.
//
// Description:
//
// Completes invisible watermark embedding and official C2PA signing in a single call. It first embeds an invisible watermark into an image, video, or audio file, and then applies an official DigiCert C2PA signature to the result. You only need to upload and download the file once.
//
// @param request - CreateWatermarkSignTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateWatermarkSignTaskResponse
func (client *Client) CreateWatermarkSignTaskWithOptions(request *CreateWatermarkSignTaskRequest, runtime *dara.RuntimeOptions) (_result *CreateWatermarkSignTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AllowOverwrite) {
		query["AllowOverwrite"] = request.AllowOverwrite
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.CustomAssertions) {
		query["CustomAssertions"] = request.CustomAssertions
	}

	if !dara.IsNil(request.FileType) {
		query["FileType"] = request.FileType
	}

	if !dara.IsNil(request.FileUrl) {
		query["FileUrl"] = request.FileUrl
	}

	if !dara.IsNil(request.Level) {
		query["Level"] = request.Level
	}

	if !dara.IsNil(request.Reserved) {
		query["Reserved"] = request.Reserved
	}

	if !dara.IsNil(request.SoftwareAgent) {
		query["SoftwareAgent"] = request.SoftwareAgent
	}

	if !dara.IsNil(request.SourceType) {
		query["SourceType"] = request.SourceType
	}

	if !dara.IsNil(request.TargetBucketName) {
		query["TargetBucketName"] = request.TargetBucketName
	}

	if !dara.IsNil(request.TargetBucketRegion) {
		query["TargetBucketRegion"] = request.TargetBucketRegion
	}

	if !dara.IsNil(request.TargetObjectKey) {
		query["TargetObjectKey"] = request.TargetObjectKey
	}

	if !dara.IsNil(request.WatermarkContent) {
		query["WatermarkContent"] = request.WatermarkContent
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateWatermarkSignTask"),
		Version:     dara.String("2026-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateWatermarkSignTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits a combined task for invisible watermark embedding and C2PA signing.
//
// Description:
//
// Completes invisible watermark embedding and official C2PA signing in a single call. It first embeds an invisible watermark into an image, video, or audio file, and then applies an official DigiCert C2PA signature to the result. You only need to upload and download the file once.
//
// @param request - CreateWatermarkSignTaskRequest
//
// @return CreateWatermarkSignTaskResponse
func (client *Client) CreateWatermarkSignTask(request *CreateWatermarkSignTaskRequest) (_result *CreateWatermarkSignTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateWatermarkSignTaskResponse{}
	_body, _err := client.CreateWatermarkSignTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Deprecated: OpenAPI DetectAigcImage is deprecated, please use AIDeepSign::2026-05-11::CreateImageDetectionTask instead.
//
// Summary:
//
// Determines whether an image is AI-generated and returns the detection label and confidence score.
//
// Description:
//
// ## Request description
//
// - This operation detects whether a specified image is AI-generated content (AIGC). You can specify the image to be detected by using an image URL or an OSS ObjectKey.
//
// - You must specify at least one of ImageUrl and ObjectKey. If both are specified, ObjectKey takes precedence.
//
// - When ObjectKey is used, the system verifies whether the ObjectKey belongs to the current caller. Cross-tenant access is not allowed.
//
// - This operation is synchronous and suitable for real-time detection of a single image. If you need asynchronous detection or simultaneous credential detection, use the CreateImageDetectionTask operation.
//
// @param request - DetectAigcImageRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DetectAigcImageResponse
func (client *Client) DetectAigcImageWithOptions(request *DetectAigcImageRequest, runtime *dara.RuntimeOptions) (_result *DetectAigcImageResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ImageUrl) {
		query["ImageUrl"] = request.ImageUrl
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DetectAigcImage"),
		Version:     dara.String("2026-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DetectAigcImageResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Deprecated: OpenAPI DetectAigcImage is deprecated, please use AIDeepSign::2026-05-11::CreateImageDetectionTask instead.
//
// Summary:
//
// Determines whether an image is AI-generated and returns the detection label and confidence score.
//
// Description:
//
// ## Request description
//
// - This operation detects whether a specified image is AI-generated content (AIGC). You can specify the image to be detected by using an image URL or an OSS ObjectKey.
//
// - You must specify at least one of ImageUrl and ObjectKey. If both are specified, ObjectKey takes precedence.
//
// - When ObjectKey is used, the system verifies whether the ObjectKey belongs to the current caller. Cross-tenant access is not allowed.
//
// - This operation is synchronous and suitable for real-time detection of a single image. If you need asynchronous detection or simultaneous credential detection, use the CreateImageDetectionTask operation.
//
// @param request - DetectAigcImageRequest
//
// @return DetectAigcImageResponse
// Deprecated
func (client *Client) DetectAigcImage(request *DetectAigcImageRequest) (_result *DetectAigcImageResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DetectAigcImageResponse{}
	_body, _err := client.DetectAigcImageWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves basic information about a specified image, such as the file name, format, size, and resolution.
//
// Description:
//
// ## Description
//
// - This operation detects and returns basic information about an image, including but not limited to the file name, image format (such as JPEG/PNG), file size, and resolution.
//
// - `ImageUrl` is required and must be a publicly accessible HTTP/HTTPS URL. Currently, only image URLs accessible from the Chinese mainland public network are supported. Upload the image to an Alibaba Cloud OSS bucket in a Chinese mainland region first, and then use the presigned URL of the image as the input parameter for this operation. References: [How do I obtain the URL of one or more objects?](https://www.alibabacloud.com/help/en/oss/user-guide/how-to-obtain-the-url-of-a-single-object-or-the-urls-of-multiple-objects)
//
// @param request - DetectImageBasicInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DetectImageBasicInfoResponse
func (client *Client) DetectImageBasicInfoWithOptions(request *DetectImageBasicInfoRequest, runtime *dara.RuntimeOptions) (_result *DetectImageBasicInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ImageUrl) {
		query["ImageUrl"] = request.ImageUrl
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DetectImageBasicInfo"),
		Version:     dara.String("2026-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DetectImageBasicInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves basic information about a specified image, such as the file name, format, size, and resolution.
//
// Description:
//
// ## Description
//
// - This operation detects and returns basic information about an image, including but not limited to the file name, image format (such as JPEG/PNG), file size, and resolution.
//
// - `ImageUrl` is required and must be a publicly accessible HTTP/HTTPS URL. Currently, only image URLs accessible from the Chinese mainland public network are supported. Upload the image to an Alibaba Cloud OSS bucket in a Chinese mainland region first, and then use the presigned URL of the image as the input parameter for this operation. References: [How do I obtain the URL of one or more objects?](https://www.alibabacloud.com/help/en/oss/user-guide/how-to-obtain-the-url-of-a-single-object-or-the-urls-of-multiple-objects)
//
// @param request - DetectImageBasicInfoRequest
//
// @return DetectImageBasicInfoResponse
func (client *Client) DetectImageBasicInfo(request *DetectImageBasicInfoRequest) (_result *DetectImageBasicInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DetectImageBasicInfoResponse{}
	_body, _err := client.DetectImageBasicInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Embeds invisible watermarks synchronously into the content, prompt, and reasoning text channels of large language model outputs.
//
// Description:
//
// ## Request description
//
// - This operation supports synchronous invisible watermark embedding for text across three different channels (content, prompt, and reasoning). Each channel must be Base64-encoded UTF-8 text.
//
// - You must provide at least one non-empty text channel, and the total decoded byte size across all channels must not exceed 64 KiB.
//
// - If the decoded length of a single channel is less than 256 bytes, it may be returned as-is due to insufficient embedding positions and marked with Watermarked=false. This does not indicate a request failure.
//
// - Chinese and English are supported. Other languages will result in a TextWatermarkUnsupportedLanguage error.
//
// - The prompt channel participates only in the embedding process and is not returned in the response.
//
// - For longer text (≤256 KiB), use the EmbedStreamingTextWatermark operation.
//
// - The watermark content is generated by the server and cannot be customized.
//
// - All inputs and outputs must be passed in Base64 encoding, and the server validates the UTF-8 validity after decoding.
//
// @param request - EmbedMultiChannelTextWatermarkRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EmbedMultiChannelTextWatermarkResponse
func (client *Client) EmbedMultiChannelTextWatermarkWithOptions(request *EmbedMultiChannelTextWatermarkRequest, runtime *dara.RuntimeOptions) (_result *EmbedMultiChannelTextWatermarkResponse, _err error) {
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

	if !dara.IsNil(request.Prompt) {
		query["Prompt"] = request.Prompt
	}

	if !dara.IsNil(request.ReasoningContent) {
		query["ReasoningContent"] = request.ReasoningContent
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EmbedMultiChannelTextWatermark"),
		Version:     dara.String("2026-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EmbedMultiChannelTextWatermarkResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Embeds invisible watermarks synchronously into the content, prompt, and reasoning text channels of large language model outputs.
//
// Description:
//
// ## Request description
//
// - This operation supports synchronous invisible watermark embedding for text across three different channels (content, prompt, and reasoning). Each channel must be Base64-encoded UTF-8 text.
//
// - You must provide at least one non-empty text channel, and the total decoded byte size across all channels must not exceed 64 KiB.
//
// - If the decoded length of a single channel is less than 256 bytes, it may be returned as-is due to insufficient embedding positions and marked with Watermarked=false. This does not indicate a request failure.
//
// - Chinese and English are supported. Other languages will result in a TextWatermarkUnsupportedLanguage error.
//
// - The prompt channel participates only in the embedding process and is not returned in the response.
//
// - For longer text (≤256 KiB), use the EmbedStreamingTextWatermark operation.
//
// - The watermark content is generated by the server and cannot be customized.
//
// - All inputs and outputs must be passed in Base64 encoding, and the server validates the UTF-8 validity after decoding.
//
// @param request - EmbedMultiChannelTextWatermarkRequest
//
// @return EmbedMultiChannelTextWatermarkResponse
func (client *Client) EmbedMultiChannelTextWatermark(request *EmbedMultiChannelTextWatermarkRequest) (_result *EmbedMultiChannelTextWatermarkResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EmbedMultiChannelTextWatermarkResponse{}
	_body, _err := client.EmbedMultiChannelTextWatermarkWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Embeds invisible watermarks frame by frame into streaming output text.
//
// Description:
//
// ## Request description
//
// - This operation embeds invisible watermarks frame by frame into streaming output text, ensuring that the reading experience and semantic content remain unchanged.
//
// - The server is stateless: no task_id exists. The caller must store and pass back the historical output and cursors required for frame concatenation in each frame. Any request can be routed to any instance.
//
// - Each frame synchronously returns the cumulative watermarked full text up to the current point.
//
// - Supported languages are Chinese and English. Other languages are not supported.
//
// - All text input parameters must be Base64-encoded UTF-8 text. The server explicitly validates UTF-8 compliance after decoding.
//
// - Output parameters are Base64-encoded text and must be decoded before publishing.
//
// - The `Content` field in the response is the cumulative watermarked full text. Replace the published text entirely with this content. Do not append it, as appending causes exponential bloat.
//
// - The watermark payload is a fixed tracing identifier on the server side. Custom watermark content is not accepted.
//
// - Extraction: After streaming ends, pass the final cumulative watermarked output entirely to ExtractTextWatermark (up to 260 KiB, linked to the streaming limit). Streaming extraction is not required.
//
// @param request - EmbedStreamingTextWatermarkRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EmbedStreamingTextWatermarkResponse
func (client *Client) EmbedStreamingTextWatermarkWithOptions(request *EmbedStreamingTextWatermarkRequest, runtime *dara.RuntimeOptions) (_result *EmbedStreamingTextWatermarkResponse, _err error) {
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

	if !dara.IsNil(request.ContentCommittedBytes) {
		query["ContentCommittedBytes"] = request.ContentCommittedBytes
	}

	if !dara.IsNil(request.IsFinal) {
		query["IsFinal"] = request.IsFinal
	}

	if !dara.IsNil(request.Prompt) {
		query["Prompt"] = request.Prompt
	}

	if !dara.IsNil(request.ReasoningClosed) {
		query["ReasoningClosed"] = request.ReasoningClosed
	}

	if !dara.IsNil(request.ReasoningCommittedBytes) {
		query["ReasoningCommittedBytes"] = request.ReasoningCommittedBytes
	}

	if !dara.IsNil(request.ReasoningContent) {
		query["ReasoningContent"] = request.ReasoningContent
	}

	if !dara.IsNil(request.WatermarkedContent) {
		query["WatermarkedContent"] = request.WatermarkedContent
	}

	if !dara.IsNil(request.WatermarkedReasoningContent) {
		query["WatermarkedReasoningContent"] = request.WatermarkedReasoningContent
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EmbedStreamingTextWatermark"),
		Version:     dara.String("2026-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EmbedStreamingTextWatermarkResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Embeds invisible watermarks frame by frame into streaming output text.
//
// Description:
//
// ## Request description
//
// - This operation embeds invisible watermarks frame by frame into streaming output text, ensuring that the reading experience and semantic content remain unchanged.
//
// - The server is stateless: no task_id exists. The caller must store and pass back the historical output and cursors required for frame concatenation in each frame. Any request can be routed to any instance.
//
// - Each frame synchronously returns the cumulative watermarked full text up to the current point.
//
// - Supported languages are Chinese and English. Other languages are not supported.
//
// - All text input parameters must be Base64-encoded UTF-8 text. The server explicitly validates UTF-8 compliance after decoding.
//
// - Output parameters are Base64-encoded text and must be decoded before publishing.
//
// - The `Content` field in the response is the cumulative watermarked full text. Replace the published text entirely with this content. Do not append it, as appending causes exponential bloat.
//
// - The watermark payload is a fixed tracing identifier on the server side. Custom watermark content is not accepted.
//
// - Extraction: After streaming ends, pass the final cumulative watermarked output entirely to ExtractTextWatermark (up to 260 KiB, linked to the streaming limit). Streaming extraction is not required.
//
// @param request - EmbedStreamingTextWatermarkRequest
//
// @return EmbedStreamingTextWatermarkResponse
func (client *Client) EmbedStreamingTextWatermark(request *EmbedStreamingTextWatermarkRequest) (_result *EmbedStreamingTextWatermarkResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EmbedStreamingTextWatermarkResponse{}
	_body, _err := client.EmbedStreamingTextWatermarkWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Synchronously embeds an invisible watermark into Chinese or English text while preserving semantics and readability.
//
// Description:
//
// ## Request instructions
//
// - This operation supports synchronously embedding an invisible watermark into a piece of Chinese or English text, ensuring that the reading experience and the semantics of the original content remain unchanged.
//
// - The text must be passed in Base64 encoding. The maximum size of the decoded UTF-8 bytes is 64 KiB.
//
// - If the text length is less than 256 bytes, it may be returned as-is due to insufficient embedding positions. In this case, `Watermarked=false`.
//
// - Custom watermark content is not accepted. The watermark payload is a fixed tracing identifier on the server side.
//
// - Only Chinese and English are supported. Other languages will result in a `TextWatermarkUnsupportedLanguage` error.
//
// - All inputs and outputs are Base64-encoded UTF-8 text, and the server validates UTF-8 validity.
//
// @param request - EmbedTextWatermarkRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EmbedTextWatermarkResponse
func (client *Client) EmbedTextWatermarkWithOptions(request *EmbedTextWatermarkRequest, runtime *dara.RuntimeOptions) (_result *EmbedTextWatermarkResponse, _err error) {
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

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EmbedTextWatermark"),
		Version:     dara.String("2026-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EmbedTextWatermarkResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Synchronously embeds an invisible watermark into Chinese or English text while preserving semantics and readability.
//
// Description:
//
// ## Request instructions
//
// - This operation supports synchronously embedding an invisible watermark into a piece of Chinese or English text, ensuring that the reading experience and the semantics of the original content remain unchanged.
//
// - The text must be passed in Base64 encoding. The maximum size of the decoded UTF-8 bytes is 64 KiB.
//
// - If the text length is less than 256 bytes, it may be returned as-is due to insufficient embedding positions. In this case, `Watermarked=false`.
//
// - Custom watermark content is not accepted. The watermark payload is a fixed tracing identifier on the server side.
//
// - Only Chinese and English are supported. Other languages will result in a `TextWatermarkUnsupportedLanguage` error.
//
// - All inputs and outputs are Base64-encoded UTF-8 text, and the server validates UTF-8 validity.
//
// @param request - EmbedTextWatermarkRequest
//
// @return EmbedTextWatermarkResponse
func (client *Client) EmbedTextWatermark(request *EmbedTextWatermarkRequest) (_result *EmbedTextWatermarkResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EmbedTextWatermarkResponse{}
	_body, _err := client.EmbedTextWatermarkWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Synchronously detects whether text contains an invisible text watermark for a specified account and provides hit details.
//
// Description:
//
// ## Request description
//
// - This operation synchronously detects whether a piece of text contains an invisible text watermark embedded by this service and provides detailed hierarchical hit information.
//
// - Supported languages are Chinese and English. Other languages return a `TextWatermarkUnsupportedLanguage` error.
//
// - All text input parameters must be submitted in Base64-encoded UTF-8 format, and the decoded raw byte size must not exceed 260 KiB.
//
// - The watermark content is generated by the server and cannot be customized.
//
// - The extraction process may take a long time, especially for large texts close to the size limit. Set a reasonable timeout period for the client.
//
// - If `Detected` is `false` and the request is successful, no watermark is detected. This differs from a failure caused by a service exception.
//
// - The optional parameter `FromStart` specifies whether to start scanning from the beginning of the text. The default value is `false`. The `IncludePoints` parameter specifies whether to return specific hit point details. By default, hit point details are not returned.
//
// @param request - ExtractTextWatermarkRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ExtractTextWatermarkResponse
func (client *Client) ExtractTextWatermarkWithOptions(request *ExtractTextWatermarkRequest, runtime *dara.RuntimeOptions) (_result *ExtractTextWatermarkResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FromStart) {
		query["FromStart"] = request.FromStart
	}

	if !dara.IsNil(request.IncludePoints) {
		query["IncludePoints"] = request.IncludePoints
	}

	if !dara.IsNil(request.Text) {
		query["Text"] = request.Text
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ExtractTextWatermark"),
		Version:     dara.String("2026-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ExtractTextWatermarkResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Synchronously detects whether text contains an invisible text watermark for a specified account and provides hit details.
//
// Description:
//
// ## Request description
//
// - This operation synchronously detects whether a piece of text contains an invisible text watermark embedded by this service and provides detailed hierarchical hit information.
//
// - Supported languages are Chinese and English. Other languages return a `TextWatermarkUnsupportedLanguage` error.
//
// - All text input parameters must be submitted in Base64-encoded UTF-8 format, and the decoded raw byte size must not exceed 260 KiB.
//
// - The watermark content is generated by the server and cannot be customized.
//
// - The extraction process may take a long time, especially for large texts close to the size limit. Set a reasonable timeout period for the client.
//
// - If `Detected` is `false` and the request is successful, no watermark is detected. This differs from a failure caused by a service exception.
//
// - The optional parameter `FromStart` specifies whether to start scanning from the beginning of the text. The default value is `false`. The `IncludePoints` parameter specifies whether to return specific hit point details. By default, hit point details are not returned.
//
// @param request - ExtractTextWatermarkRequest
//
// @return ExtractTextWatermarkResponse
func (client *Client) ExtractTextWatermark(request *ExtractTextWatermarkRequest) (_result *ExtractTextWatermarkResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ExtractTextWatermarkResponse{}
	_body, _err := client.ExtractTextWatermarkWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the status and results of a single-file or OSS bucket batch C2PA signing task.
//
// Description:
//
// ## Request description
//
// - This operation queries the status and final results of a node created by calling `CreateC2paSignTask` or `CreateC2paBucketSignTask`.
//
// - It supports querying signing nodes for images, videos, and multiple audio formats such as FLAC, M4A, MP3, and WAV.
//
// - For `BUCKET` nodes, intermediate statistics information is not provided when the node is in the `PROCESSING`, `PAUSING`, `PAUSED`, or `CANCELING` state. Complete statistics information and the report location are returned only after the node enters the `SUCCEEDED` or `CANCELED` state.
//
// - A valid `TaskId` must be provided for the query. This ID must be the value returned when the node was created. Standard UUID formats and node IDs compatible with legacy decimal formats are supported.
//
// @param request - GetC2paSignResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetC2paSignResultResponse
func (client *Client) GetC2paSignResultWithOptions(request *GetC2paSignResultRequest, runtime *dara.RuntimeOptions) (_result *GetC2paSignResultResponse, _err error) {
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
		Action:      dara.String("GetC2paSignResult"),
		Version:     dara.String("2026-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetC2paSignResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the status and results of a single-file or OSS bucket batch C2PA signing task.
//
// Description:
//
// ## Request description
//
// - This operation queries the status and final results of a node created by calling `CreateC2paSignTask` or `CreateC2paBucketSignTask`.
//
// - It supports querying signing nodes for images, videos, and multiple audio formats such as FLAC, M4A, MP3, and WAV.
//
// - For `BUCKET` nodes, intermediate statistics information is not provided when the node is in the `PROCESSING`, `PAUSING`, `PAUSED`, or `CANCELING` state. Complete statistics information and the report location are returned only after the node enters the `SUCCEEDED` or `CANCELED` state.
//
// - A valid `TaskId` must be provided for the query. This ID must be the value returned when the node was created. Standard UUID formats and node IDs compatible with legacy decimal formats are supported.
//
// @param request - GetC2paSignResultRequest
//
// @return GetC2paSignResultResponse
func (client *Client) GetC2paSignResult(request *GetC2paSignResultRequest) (_result *GetC2paSignResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetC2paSignResultResponse{}
	_body, _err := client.GetC2paSignResultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the status and results of an image defect detection task, including the abnormality score and reason.
//
// Description:
//
// ## Request description
//
// This operation queries the execution status and results of an image defect detection task created by calling `CreateImageDefectDetectionTask`. Make sure to follow these polling conventions:
//
//   - **Recommended polling interval of no less than 5 seconds**: When a task is in the `running` state, each call to this operation triggers an actual downstream query. Polling too frequently only increases the system load and does not speed up the return of results.
//
//   - **Total timeout of 30 minutes**: If no result is received within 30 minutes after the task is created, the server marks the task as `failed` and attaches the message `poll timeout: no result within 30m0s`. After that, the task no longer initiates new query requests to the downstream service.
//
//   - After a task reaches the `succeeded` or `failed` desired state, subsequent calls to this operation directly return the stored results without triggering additional downstream processing.
//
// Note that the content in the `Result` field may be HTML-escaped JSON data. You must unescape the data before parsing it.
//
// @param request - GetImageDefectDetectionTaskResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetImageDefectDetectionTaskResultResponse
func (client *Client) GetImageDefectDetectionTaskResultWithOptions(request *GetImageDefectDetectionTaskResultRequest, runtime *dara.RuntimeOptions) (_result *GetImageDefectDetectionTaskResultResponse, _err error) {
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

	if !dara.IsNil(request.TaskId) {
		query["TaskId"] = request.TaskId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetImageDefectDetectionTaskResult"),
		Version:     dara.String("2026-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetImageDefectDetectionTaskResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the status and results of an image defect detection task, including the abnormality score and reason.
//
// Description:
//
// ## Request description
//
// This operation queries the execution status and results of an image defect detection task created by calling `CreateImageDefectDetectionTask`. Make sure to follow these polling conventions:
//
//   - **Recommended polling interval of no less than 5 seconds**: When a task is in the `running` state, each call to this operation triggers an actual downstream query. Polling too frequently only increases the system load and does not speed up the return of results.
//
//   - **Total timeout of 30 minutes**: If no result is received within 30 minutes after the task is created, the server marks the task as `failed` and attaches the message `poll timeout: no result within 30m0s`. After that, the task no longer initiates new query requests to the downstream service.
//
//   - After a task reaches the `succeeded` or `failed` desired state, subsequent calls to this operation directly return the stored results without triggering additional downstream processing.
//
// Note that the content in the `Result` field may be HTML-escaped JSON data. You must unescape the data before parsing it.
//
// @param request - GetImageDefectDetectionTaskResultRequest
//
// @return GetImageDefectDetectionTaskResultResponse
func (client *Client) GetImageDefectDetectionTaskResult(request *GetImageDefectDetectionTaskResultRequest) (_result *GetImageDefectDetectionTaskResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetImageDefectDetectionTaskResultResponse{}
	_body, _err := client.GetImageDefectDetectionTaskResultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the status and results of an image detection task created by calling CreateImageDetectionTask.
//
// Description:
//
// ## Request description
//
// Call this operation to query the execution status and results of a specified image detection task, including AIGC detection labels and tampering detection results. Poll the task at an interval of 2 to 5 seconds until the task status changes to succeeded or failed.
//
// ## Precautions
//
//   - Make sure that you use a valid TaskId for the query.
//
//   - If the task is not completed, appropriately increase the polling interval to avoid resource waste caused by frequent requests.
//
// @param request - GetImageDetectionTaskResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetImageDetectionTaskResultResponse
func (client *Client) GetImageDetectionTaskResultWithOptions(request *GetImageDetectionTaskResultRequest, runtime *dara.RuntimeOptions) (_result *GetImageDetectionTaskResultResponse, _err error) {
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

	if !dara.IsNil(request.TaskId) {
		query["TaskId"] = request.TaskId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetImageDetectionTaskResult"),
		Version:     dara.String("2026-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetImageDetectionTaskResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the status and results of an image detection task created by calling CreateImageDetectionTask.
//
// Description:
//
// ## Request description
//
// Call this operation to query the execution status and results of a specified image detection task, including AIGC detection labels and tampering detection results. Poll the task at an interval of 2 to 5 seconds until the task status changes to succeeded or failed.
//
// ## Precautions
//
//   - Make sure that you use a valid TaskId for the query.
//
//   - If the task is not completed, appropriately increase the polling interval to avoid resource waste caused by frequent requests.
//
// @param request - GetImageDetectionTaskResultRequest
//
// @return GetImageDetectionTaskResultResponse
func (client *Client) GetImageDetectionTaskResult(request *GetImageDetectionTaskResultRequest) (_result *GetImageDetectionTaskResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetImageDetectionTaskResultResponse{}
	_body, _err := client.GetImageDetectionTaskResultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the status and list of abnormal items for an individual income tax screenshot detection task.
//
// Description:
//
// ## Operation description
//
// - **Polling recommendation**: Set the polling interval to at least 5 seconds. Polling more frequently while the task is in `running` status does not return results faster.
//
// - **Total timeout**: If no result is obtained within 30 minutes after the task is created, the task is marked as `failed` with the Message `poll timeout: no result within 30m0s`.
//
// - **Desired state handling**: `succeeded` and `failed` are the final states of the task. The result does not change after the task reaches either state.
//
// - **Items is an empty array**: This indicates that no abnormal items are detected. It is not an error.
//
// - **Coordinates may be an empty array**: Some abnormalities are image-wide in nature (for example, quality issues affecting the entire image) and cannot be located within a specific bounding box. In this case, `Coordinates` is an empty array, but the abnormal item itself is still valid and should still be presented to the user.
//
// - **Stage is an open value set**: Future versions may introduce new `Stage` values. Display unknown values as-is. Do not perform whitelist validation on `Stage` or filter abnormal items based on it.
//
// - **quality stage**: A `Stage` value of `quality` indicates that the image quality is too low and the detection result has low confidence. Prompt the user to resubmit a clear original screenshot and run the detection again.
//
// @param request - GetImageIncomeTaxDetectionTaskResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetImageIncomeTaxDetectionTaskResultResponse
func (client *Client) GetImageIncomeTaxDetectionTaskResultWithOptions(request *GetImageIncomeTaxDetectionTaskResultRequest, runtime *dara.RuntimeOptions) (_result *GetImageIncomeTaxDetectionTaskResultResponse, _err error) {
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

	if !dara.IsNil(request.TaskId) {
		query["TaskId"] = request.TaskId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetImageIncomeTaxDetectionTaskResult"),
		Version:     dara.String("2026-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetImageIncomeTaxDetectionTaskResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the status and list of abnormal items for an individual income tax screenshot detection task.
//
// Description:
//
// ## Operation description
//
// - **Polling recommendation**: Set the polling interval to at least 5 seconds. Polling more frequently while the task is in `running` status does not return results faster.
//
// - **Total timeout**: If no result is obtained within 30 minutes after the task is created, the task is marked as `failed` with the Message `poll timeout: no result within 30m0s`.
//
// - **Desired state handling**: `succeeded` and `failed` are the final states of the task. The result does not change after the task reaches either state.
//
// - **Items is an empty array**: This indicates that no abnormal items are detected. It is not an error.
//
// - **Coordinates may be an empty array**: Some abnormalities are image-wide in nature (for example, quality issues affecting the entire image) and cannot be located within a specific bounding box. In this case, `Coordinates` is an empty array, but the abnormal item itself is still valid and should still be presented to the user.
//
// - **Stage is an open value set**: Future versions may introduce new `Stage` values. Display unknown values as-is. Do not perform whitelist validation on `Stage` or filter abnormal items based on it.
//
// - **quality stage**: A `Stage` value of `quality` indicates that the image quality is too low and the detection result has low confidence. Prompt the user to resubmit a clear original screenshot and run the detection again.
//
// @param request - GetImageIncomeTaxDetectionTaskResultRequest
//
// @return GetImageIncomeTaxDetectionTaskResultResponse
func (client *Client) GetImageIncomeTaxDetectionTaskResult(request *GetImageIncomeTaxDetectionTaskResultRequest) (_result *GetImageIncomeTaxDetectionTaskResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetImageIncomeTaxDetectionTaskResultResponse{}
	_body, _err := client.GetImageIncomeTaxDetectionTaskResultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the status and result of an asynchronous image generation task and retrieves the image download URL.
//
// Description:
//
// ## Operation description
//
// - Call this operation to query the execution status and result of an asynchronous image generation task created by `CreateImageTask`.
//
// - Poll at intervals of 2 to 5 seconds until the task status changes to `succeeded` or `failed`.
//
// - The image download URL (Url) returned after the task succeeds is a pre-signed URL that is valid for 1 hour.
//
// - To ensure idempotence of the request, set the `ClientToken` parameter.
//
// @param request - GetImageTaskResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetImageTaskResultResponse
func (client *Client) GetImageTaskResultWithOptions(request *GetImageTaskResultRequest, runtime *dara.RuntimeOptions) (_result *GetImageTaskResultResponse, _err error) {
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
		Action:      dara.String("GetImageTaskResult"),
		Version:     dara.String("2026-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetImageTaskResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the status and result of an asynchronous image generation task and retrieves the image download URL.
//
// Description:
//
// ## Operation description
//
// - Call this operation to query the execution status and result of an asynchronous image generation task created by `CreateImageTask`.
//
// - Poll at intervals of 2 to 5 seconds until the task status changes to `succeeded` or `failed`.
//
// - The image download URL (Url) returned after the task succeeds is a pre-signed URL that is valid for 1 hour.
//
// - To ensure idempotence of the request, set the `ClientToken` parameter.
//
// @param request - GetImageTaskResultRequest
//
// @return GetImageTaskResultResponse
func (client *Client) GetImageTaskResult(request *GetImageTaskResultRequest) (_result *GetImageTaskResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetImageTaskResultResponse{}
	_body, _err := client.GetImageTaskResultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the status and results of a sensitive information scan task, and returns the details of the sensitive data discovered by the scan.
//
// Description:
//
// ## Request description
//
// - Call this operation to query the execution status and results of a sensitive information scan task created by calling `CreateSensitiveScanTask`.
//
// - Poll the task at an interval of 3 to 5 seconds until the task status changes to `completed` or `terminated`.
//
// - The `ClientToken` parameter is used to ensure the idempotence of the request. It is generated by the client and must be unique across different requests. It supports ASCII characters and can be up to 64 characters in length.
//
// @param request - GetSensitiveScanResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSensitiveScanResultResponse
func (client *Client) GetSensitiveScanResultWithOptions(request *GetSensitiveScanResultRequest, runtime *dara.RuntimeOptions) (_result *GetSensitiveScanResultResponse, _err error) {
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
		Action:      dara.String("GetSensitiveScanResult"),
		Version:     dara.String("2026-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSensitiveScanResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the status and results of a sensitive information scan task, and returns the details of the sensitive data discovered by the scan.
//
// Description:
//
// ## Request description
//
// - Call this operation to query the execution status and results of a sensitive information scan task created by calling `CreateSensitiveScanTask`.
//
// - Poll the task at an interval of 3 to 5 seconds until the task status changes to `completed` or `terminated`.
//
// - The `ClientToken` parameter is used to ensure the idempotence of the request. It is generated by the client and must be unique across different requests. It supports ASCII characters and can be up to 64 characters in length.
//
// @param request - GetSensitiveScanResultRequest
//
// @return GetSensitiveScanResultResponse
func (client *Client) GetSensitiveScanResult(request *GetSensitiveScanResultRequest) (_result *GetSensitiveScanResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetSensitiveScanResultResponse{}
	_body, _err := client.GetSensitiveScanResultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the task result of a video generation node.
//
// Description:
//
// ## Request description
//
// - You can call this operation to query the execution status and result of an asynchronous video generation task created by calling `CreateVideoTask`.
//
// - Poll the task status at an interval of 2 to 5 seconds until the task status changes to `succeeded` or `failed`.
//
// @param request - GetVideoTaskResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetVideoTaskResultResponse
func (client *Client) GetVideoTaskResultWithOptions(request *GetVideoTaskResultRequest, runtime *dara.RuntimeOptions) (_result *GetVideoTaskResultResponse, _err error) {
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
		Action:      dara.String("GetVideoTaskResult"),
		Version:     dara.String("2026-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetVideoTaskResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the task result of a video generation node.
//
// Description:
//
// ## Request description
//
// - You can call this operation to query the execution status and result of an asynchronous video generation task created by calling `CreateVideoTask`.
//
// - Poll the task status at an interval of 2 to 5 seconds until the task status changes to `succeeded` or `failed`.
//
// @param request - GetVideoTaskResultRequest
//
// @return GetVideoTaskResultResponse
func (client *Client) GetVideoTaskResult(request *GetVideoTaskResultRequest) (_result *GetVideoTaskResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetVideoTaskResultResponse{}
	_body, _err := client.GetVideoTaskResultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the status and download URL of an invisible watermark embedding task.
//
// Description:
//
// ## Request description
//
// - This operation queries the execution status and results of an invisible watermark embedding task created by calling `CreateWatermarkEmbedTask`.
//
// - The task is processed asynchronously by the server. You can call this operation to obtain the latest status in real time.
//
// - **Polling recommendation**: Make sure that the polling interval is not less than 5 seconds. For video tasks, the expected completion time is approximately the duration of the media (about 1x speed). For image tasks, the expected completion time is within 5 minutes.
//
// - **Timeout mechanism**: The total timeout window is 10 minutes for video tasks and 5 minutes for image tasks. Tasks that are not completed within the timeout window are marked as failed, and corresponding error messages are returned.
//
// - When the task status is `succeeded` or `failed`, the task reaches the desired state, and the result does not change afterwards.
//
// @param request - GetWatermarkEmbedTaskResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetWatermarkEmbedTaskResultResponse
func (client *Client) GetWatermarkEmbedTaskResultWithOptions(request *GetWatermarkEmbedTaskResultRequest, runtime *dara.RuntimeOptions) (_result *GetWatermarkEmbedTaskResultResponse, _err error) {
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

	if !dara.IsNil(request.TaskId) {
		query["TaskId"] = request.TaskId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetWatermarkEmbedTaskResult"),
		Version:     dara.String("2026-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetWatermarkEmbedTaskResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the status and download URL of an invisible watermark embedding task.
//
// Description:
//
// ## Request description
//
// - This operation queries the execution status and results of an invisible watermark embedding task created by calling `CreateWatermarkEmbedTask`.
//
// - The task is processed asynchronously by the server. You can call this operation to obtain the latest status in real time.
//
// - **Polling recommendation**: Make sure that the polling interval is not less than 5 seconds. For video tasks, the expected completion time is approximately the duration of the media (about 1x speed). For image tasks, the expected completion time is within 5 minutes.
//
// - **Timeout mechanism**: The total timeout window is 10 minutes for video tasks and 5 minutes for image tasks. Tasks that are not completed within the timeout window are marked as failed, and corresponding error messages are returned.
//
// - When the task status is `succeeded` or `failed`, the task reaches the desired state, and the result does not change afterwards.
//
// @param request - GetWatermarkEmbedTaskResultRequest
//
// @return GetWatermarkEmbedTaskResultResponse
func (client *Client) GetWatermarkEmbedTaskResult(request *GetWatermarkEmbedTaskResultRequest) (_result *GetWatermarkEmbedTaskResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetWatermarkEmbedTaskResultResponse{}
	_body, _err := client.GetWatermarkEmbedTaskResultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the status and extraction results of an invisible watermark extraction task.
//
// Description:
//
// ## Request notes
//
// - **Polling recommendation**: Set the polling interval to at least 5 seconds. The task completion time is approximately equal to the media duration (about 1x speed).
//
// - **Timeout handling**: The total timeout window is 10 minutes for video tasks and 5 minutes for image tasks. If the task is not completed within this period, the task status changes to failed.
//
// - **Final state confirmation**: succeeded and failed are final states. The results do not change after a task reaches a final state.
//
// @param request - GetWatermarkExtractTaskResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetWatermarkExtractTaskResultResponse
func (client *Client) GetWatermarkExtractTaskResultWithOptions(request *GetWatermarkExtractTaskResultRequest, runtime *dara.RuntimeOptions) (_result *GetWatermarkExtractTaskResultResponse, _err error) {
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

	if !dara.IsNil(request.TaskId) {
		query["TaskId"] = request.TaskId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetWatermarkExtractTaskResult"),
		Version:     dara.String("2026-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetWatermarkExtractTaskResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the status and extraction results of an invisible watermark extraction task.
//
// Description:
//
// ## Request notes
//
// - **Polling recommendation**: Set the polling interval to at least 5 seconds. The task completion time is approximately equal to the media duration (about 1x speed).
//
// - **Timeout handling**: The total timeout window is 10 minutes for video tasks and 5 minutes for image tasks. If the task is not completed within this period, the task status changes to failed.
//
// - **Final state confirmation**: succeeded and failed are final states. The results do not change after a task reaches a final state.
//
// @param request - GetWatermarkExtractTaskResultRequest
//
// @return GetWatermarkExtractTaskResultResponse
func (client *Client) GetWatermarkExtractTaskResult(request *GetWatermarkExtractTaskResultRequest) (_result *GetWatermarkExtractTaskResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetWatermarkExtractTaskResultResponse{}
	_body, _err := client.GetWatermarkExtractTaskResultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the task result of a merged node for invisible watermark embedding and C2PA signing.
//
// Description:
//
// Queries the status and result of a merged task submitted by CreateWatermarkSignTask, and returns the current processing stage (watermark embedding or C2PA signing) and the URL of the final output.
//
// @param request - GetWatermarkSignTaskResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetWatermarkSignTaskResultResponse
func (client *Client) GetWatermarkSignTaskResultWithOptions(request *GetWatermarkSignTaskResultRequest, runtime *dara.RuntimeOptions) (_result *GetWatermarkSignTaskResultResponse, _err error) {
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

	if !dara.IsNil(request.TaskId) {
		query["TaskId"] = request.TaskId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetWatermarkSignTaskResult"),
		Version:     dara.String("2026-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetWatermarkSignTaskResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the task result of a merged node for invisible watermark embedding and C2PA signing.
//
// Description:
//
// Queries the status and result of a merged task submitted by CreateWatermarkSignTask, and returns the current processing stage (watermark embedding or C2PA signing) and the URL of the final output.
//
// @param request - GetWatermarkSignTaskResultRequest
//
// @return GetWatermarkSignTaskResultResponse
func (client *Client) GetWatermarkSignTaskResult(request *GetWatermarkSignTaskResultRequest) (_result *GetWatermarkSignTaskResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetWatermarkSignTaskResultResponse{}
	_body, _err := client.GetWatermarkSignTaskResultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Pauses the batch C2PA trusted signing task for a specified OSS bucket.
//
// Description:
//
// ## Request description
//
// - This operation pauses the parent batch trusted signing task for a bucket that is owned and controlled by the current authenticated account.
//
// - The paused state is persisted to the database and remains valid after a service restart.
//
// - If no files have been submitted to the trusted signing service, the task directly enters the `PAUSED` state. If files have been submitted, the task first enters the `PAUSING` state, stops scanning and submitting new files, and continues to query the actual results of these files. After all queries converge, the task enters the `PAUSED` state.
//
// - Pausing the task does not interrupt ongoing individual OSS or trusted signing service invocations, nor does it revoke completed signatures or metering.
//
// - If you invoke this operation repeatedly for a task that is already in the `PAUSING` or `PAUSED` state, the operation is idempotent and succeeds.
//
// - Tasks in the `SUCCEEDED`, `FAILED`, `CANCELING`, or `CANCELED` state cannot be paused.
//
// @param request - PauseC2paBucketSignTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return PauseC2paBucketSignTaskResponse
func (client *Client) PauseC2paBucketSignTaskWithOptions(request *PauseC2paBucketSignTaskRequest, runtime *dara.RuntimeOptions) (_result *PauseC2paBucketSignTaskResponse, _err error) {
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
		Action:      dara.String("PauseC2paBucketSignTask"),
		Version:     dara.String("2026-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &PauseC2paBucketSignTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Pauses the batch C2PA trusted signing task for a specified OSS bucket.
//
// Description:
//
// ## Request description
//
// - This operation pauses the parent batch trusted signing task for a bucket that is owned and controlled by the current authenticated account.
//
// - The paused state is persisted to the database and remains valid after a service restart.
//
// - If no files have been submitted to the trusted signing service, the task directly enters the `PAUSED` state. If files have been submitted, the task first enters the `PAUSING` state, stops scanning and submitting new files, and continues to query the actual results of these files. After all queries converge, the task enters the `PAUSED` state.
//
// - Pausing the task does not interrupt ongoing individual OSS or trusted signing service invocations, nor does it revoke completed signatures or metering.
//
// - If you invoke this operation repeatedly for a task that is already in the `PAUSING` or `PAUSED` state, the operation is idempotent and succeeds.
//
// - Tasks in the `SUCCEEDED`, `FAILED`, `CANCELING`, or `CANCELED` state cannot be paused.
//
// @param request - PauseC2paBucketSignTaskRequest
//
// @return PauseC2paBucketSignTaskResponse
func (client *Client) PauseC2paBucketSignTask(request *PauseC2paBucketSignTaskRequest) (_result *PauseC2paBucketSignTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &PauseC2paBucketSignTaskResponse{}
	_body, _err := client.PauseC2paBucketSignTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Resumes a paused or pausing batch C2PA trusted signing task for an OSS bucket.
//
// Description:
//
// ## Request description
//
// - This operation resumes a batch trusted signing parent task for a bucket owned by the current authenticated account.
//
// - After resumption, the task continues from the saved scan cursor and file-by-file stage. It does not rebuild the object inventory or resubmit persisted trusted signing service tasks.
//
// - This operation supports resumption from the `PAUSED` or `PAUSING` state. Repeated calls for tasks already in the `PROCESSING` state are idempotent and succeed.
//
// - If the task was previously auto-paused due to shared dependency failures such as user OSS, internal OSS, or the trusted signing service, the pause errors recorded on the parent task are cleared upon resumption. If the dependencies remain unresolved, the task may re-enter the `PAUSING` or `PAUSED` state and record a new cause.
//
// - Before resuming a task paused due to permission issues, restore the OSS permissions of `AliyunServiceRoleForAIDeepSign` for the source and output prefixes. Otherwise, the task will be auto-paused again.
//
// - Tasks in the `SUCCEEDED`, `FAILED`, `CANCELING`, or `CANCELED` state cannot be resumed.
//
// @param request - ResumeC2paBucketSignTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ResumeC2paBucketSignTaskResponse
func (client *Client) ResumeC2paBucketSignTaskWithOptions(request *ResumeC2paBucketSignTaskRequest, runtime *dara.RuntimeOptions) (_result *ResumeC2paBucketSignTaskResponse, _err error) {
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
		Action:      dara.String("ResumeC2paBucketSignTask"),
		Version:     dara.String("2026-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ResumeC2paBucketSignTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Resumes a paused or pausing batch C2PA trusted signing task for an OSS bucket.
//
// Description:
//
// ## Request description
//
// - This operation resumes a batch trusted signing parent task for a bucket owned by the current authenticated account.
//
// - After resumption, the task continues from the saved scan cursor and file-by-file stage. It does not rebuild the object inventory or resubmit persisted trusted signing service tasks.
//
// - This operation supports resumption from the `PAUSED` or `PAUSING` state. Repeated calls for tasks already in the `PROCESSING` state are idempotent and succeed.
//
// - If the task was previously auto-paused due to shared dependency failures such as user OSS, internal OSS, or the trusted signing service, the pause errors recorded on the parent task are cleared upon resumption. If the dependencies remain unresolved, the task may re-enter the `PAUSING` or `PAUSED` state and record a new cause.
//
// - Before resuming a task paused due to permission issues, restore the OSS permissions of `AliyunServiceRoleForAIDeepSign` for the source and output prefixes. Otherwise, the task will be auto-paused again.
//
// - Tasks in the `SUCCEEDED`, `FAILED`, `CANCELING`, or `CANCELED` state cannot be resumed.
//
// @param request - ResumeC2paBucketSignTaskRequest
//
// @return ResumeC2paBucketSignTaskResponse
func (client *Client) ResumeC2paBucketSignTask(request *ResumeC2paBucketSignTaskRequest) (_result *ResumeC2paBucketSignTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ResumeC2paBucketSignTaskResponse{}
	_body, _err := client.ResumeC2paBucketSignTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Signs an image with a basic C2PA signature by using a platform-owned certificate, supports content integrity verification, and returns the download URL of the signed image.
//
// Description:
//
// ## Signature types
//
// - **Basic signature**: Signs with a platform-owned certificate and supports content integrity verification.
//
// - **Trusted signature**: In addition to integrity verification, the signing certificate chain can be verified through the C2PA official trust list.
//
// This operation provides basic signing. For trusted signing, call `CreateC2paSignTask` to create a task and call `GetC2paSignResult` to query the result.
//
// ## Request description
//
// - `ImageUrl` is required and must be a publicly accessible HTTP/HTTPS URL.
//
// - External image URLs are not currently supported. Only image URLs that are publicly accessible within the Chinese mainland are supported. Upload the image to an Alibaba Cloud OSS bucket in a region within the Chinese mainland first, and then use the pre-signed URL of the image as the input parameter of this operation. References: [How to obtain the URL of a single file or the URLs of multiple files](https://www.alibabacloud.com/help/en/oss/user-guide/how-to-obtain-the-url-of-a-single-object-or-the-urls-of-multiple-objects).
//
// - Supported image formats: JPEG and PNG. Unsupported formats return the C2PA_FORMAT_UNSUPPORTED fault.
//
// @param request - SignUserImageRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SignUserImageResponse
func (client *Client) SignUserImageWithOptions(request *SignUserImageRequest, runtime *dara.RuntimeOptions) (_result *SignUserImageResponse, _err error) {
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

	if !dara.IsNil(request.ImageUrl) {
		query["ImageUrl"] = request.ImageUrl
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SignUserImage"),
		Version:     dara.String("2026-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SignUserImageResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Signs an image with a basic C2PA signature by using a platform-owned certificate, supports content integrity verification, and returns the download URL of the signed image.
//
// Description:
//
// ## Signature types
//
// - **Basic signature**: Signs with a platform-owned certificate and supports content integrity verification.
//
// - **Trusted signature**: In addition to integrity verification, the signing certificate chain can be verified through the C2PA official trust list.
//
// This operation provides basic signing. For trusted signing, call `CreateC2paSignTask` to create a task and call `GetC2paSignResult` to query the result.
//
// ## Request description
//
// - `ImageUrl` is required and must be a publicly accessible HTTP/HTTPS URL.
//
// - External image URLs are not currently supported. Only image URLs that are publicly accessible within the Chinese mainland are supported. Upload the image to an Alibaba Cloud OSS bucket in a region within the Chinese mainland first, and then use the pre-signed URL of the image as the input parameter of this operation. References: [How to obtain the URL of a single file or the URLs of multiple files](https://www.alibabacloud.com/help/en/oss/user-guide/how-to-obtain-the-url-of-a-single-object-or-the-urls-of-multiple-objects).
//
// - Supported image formats: JPEG and PNG. Unsupported formats return the C2PA_FORMAT_UNSUPPORTED fault.
//
// @param request - SignUserImageRequest
//
// @return SignUserImageResponse
func (client *Client) SignUserImage(request *SignUserImageRequest) (_result *SignUserImageResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SignUserImageResponse{}
	_body, _err := client.SignUserImageWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Verifies the C2PA signature in an image and returns the content integrity verification status and issuer certificate trust information.
//
// Description:
//
// ## Signature types
//
// - **Basic signature**: Uses the platform\\"s own certificate for signing. Supports content integrity verification.
//
// - **Trusted signature**: In addition to integrity verification, the signing certificate chain can be verified through the C2PA official trust list.
//
// ## Verification result description
//
// - Content integrity verification checks whether the image and its signature-protected provenance information remain consistent with the state at the time of signing. It does not indicate that the visual content itself is authentic.
//
// - `VerificationState=Valid` indicates that the signature and data hash are valid and content integrity verification has passed. This alone cannot be used to determine that the signature is a trusted signature.
//
// - `VerificationState=Trusted` and `IssuerTrusted` present the certificate trust verification results. Whether a signature qualifies as a trusted signature as defined in this topic depends on whether the signing certificate chain can be verified through the C2PA official trust list, not solely on the certificate issuer name.
//
// ## Request description
//
// - This operation verifies the C2PA (Coalition for Content Provenance and Authenticity) digital signature embedded in a specified image.
//
// - `ImageUrl` **does not currently support images from external networks. Only image URLs accessible over the China public network are supported. Upload the image to an Alibaba Cloud OSS bucket in a China region first, and then use the presigned URL of the image as the input parameter for this operation.*	- References: [How do I obtain the URL of one or more objects?](https://www.alibabacloud.com/help/en/oss/user-guide/how-to-obtain-the-url-of-a-single-object-or-the-urls-of-multiple-objects)
//
// @param request - VerifyImageSignatureRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return VerifyImageSignatureResponse
func (client *Client) VerifyImageSignatureWithOptions(request *VerifyImageSignatureRequest, runtime *dara.RuntimeOptions) (_result *VerifyImageSignatureResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ImageUrl) {
		query["ImageUrl"] = request.ImageUrl
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("VerifyImageSignature"),
		Version:     dara.String("2026-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &VerifyImageSignatureResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Verifies the C2PA signature in an image and returns the content integrity verification status and issuer certificate trust information.
//
// Description:
//
// ## Signature types
//
// - **Basic signature**: Uses the platform\\"s own certificate for signing. Supports content integrity verification.
//
// - **Trusted signature**: In addition to integrity verification, the signing certificate chain can be verified through the C2PA official trust list.
//
// ## Verification result description
//
// - Content integrity verification checks whether the image and its signature-protected provenance information remain consistent with the state at the time of signing. It does not indicate that the visual content itself is authentic.
//
// - `VerificationState=Valid` indicates that the signature and data hash are valid and content integrity verification has passed. This alone cannot be used to determine that the signature is a trusted signature.
//
// - `VerificationState=Trusted` and `IssuerTrusted` present the certificate trust verification results. Whether a signature qualifies as a trusted signature as defined in this topic depends on whether the signing certificate chain can be verified through the C2PA official trust list, not solely on the certificate issuer name.
//
// ## Request description
//
// - This operation verifies the C2PA (Coalition for Content Provenance and Authenticity) digital signature embedded in a specified image.
//
// - `ImageUrl` **does not currently support images from external networks. Only image URLs accessible over the China public network are supported. Upload the image to an Alibaba Cloud OSS bucket in a China region first, and then use the presigned URL of the image as the input parameter for this operation.*	- References: [How do I obtain the URL of one or more objects?](https://www.alibabacloud.com/help/en/oss/user-guide/how-to-obtain-the-url-of-a-single-object-or-the-urls-of-multiple-objects)
//
// @param request - VerifyImageSignatureRequest
//
// @return VerifyImageSignatureResponse
func (client *Client) VerifyImageSignature(request *VerifyImageSignatureRequest) (_result *VerifyImageSignatureResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &VerifyImageSignatureResponse{}
	_body, _err := client.VerifyImageSignatureWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}
