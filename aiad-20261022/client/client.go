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
	client.ProductId = dara.String("Aiad")
	gatewayClient, _err := gatewayclient.NewClient()
	if _err != nil {
		return _err
	}

	client.Spi = gatewayClient
	client.EndpointRule = dara.String("regional")
	client.EndpointMap = map[string]*string{
		"cn-shanghai": dara.String("aiadinner-pre.cn-shanghai.aliyuncs.com"),
	}
	_err = client.CheckConfig(config)
	if _err != nil {
		return _err
	}
	client.Endpoint, _err = client.GetEndpoint(dara.String("aiad"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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
// Queries the details of up to 100 media assets in a batch and lists the ignored items.
//
// Description:
//
// Queries up to 100 items at a time. If an empty array is passed, both MediaInfos and IgnoredList are empty. If some media assets are not found, deleted, inaccessible, or temporarily unavailable, their IDs may appear in IgnoredList, and the remaining visible results are returned as usual.
//
// When the original asset is available and watermark processing information exists, the outer MediaId identifies the original asset, and Watermark.Status indicates whether the watermark is being processed, available, or failed. Read the file URL of the watermarked version only when the status is SUCCESS. File and cover URLs are temporary. Query them again after they expire.
//
// @param tmpReq - BatchGetMediaInfosRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BatchGetMediaInfosResponse
func (client *Client) BatchGetMediaInfosWithOptions(tmpReq *BatchGetMediaInfosRequest, runtime *dara.RuntimeOptions) (_result *BatchGetMediaInfosResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &BatchGetMediaInfosShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.MediaIds) {
		request.MediaIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.MediaIds, dara.String("MediaIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.MediaIdsShrink) {
		query["MediaIds"] = request.MediaIdsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("BatchGetMediaInfos"),
		Version:     dara.String("2026-10-22"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &BatchGetMediaInfosResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of up to 100 media assets in a batch and lists the ignored items.
//
// Description:
//
// Queries up to 100 items at a time. If an empty array is passed, both MediaInfos and IgnoredList are empty. If some media assets are not found, deleted, inaccessible, or temporarily unavailable, their IDs may appear in IgnoredList, and the remaining visible results are returned as usual.
//
// When the original asset is available and watermark processing information exists, the outer MediaId identifies the original asset, and Watermark.Status indicates whether the watermark is being processed, available, or failed. Read the file URL of the watermarked version only when the status is SUCCESS. File and cover URLs are temporary. Query them again after they expire.
//
// @param request - BatchGetMediaInfosRequest
//
// @return BatchGetMediaInfosResponse
func (client *Client) BatchGetMediaInfos(request *BatchGetMediaInfosRequest) (_result *BatchGetMediaInfosResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &BatchGetMediaInfosResponse{}
	_body, _err := client.BatchGetMediaInfosWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Confirms a directly uploaded file and registers the uploaded media asset.
//
// Description:
//
// After you upload a file to OSS, confirm the upload by using the `UploadRecordId`. The media asset is available for use once it is ready.
//
// @param request - ConfirmUploadRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ConfirmUploadResponse
func (client *Client) ConfirmUploadWithOptions(request *ConfirmUploadRequest, runtime *dara.RuntimeOptions) (_result *ConfirmUploadResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.UploadRecordId) {
		query["UploadRecordId"] = request.UploadRecordId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ConfirmUpload"),
		Version:     dara.String("2026-10-22"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ConfirmUploadResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Confirms a directly uploaded file and registers the uploaded media asset.
//
// Description:
//
// After you upload a file to OSS, confirm the upload by using the `UploadRecordId`. The media asset is available for use once it is ready.
//
// @param request - ConfirmUploadRequest
//
// @return ConfirmUploadResponse
func (client *Client) ConfirmUpload(request *ConfirmUploadRequest) (_result *ConfirmUploadResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ConfirmUploadResponse{}
	_body, _err := client.ConfirmUploadWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Obtains temporary credentials for uploading files directly to OSS.
//
// Description:
//
// Use the temporary credentials provided by this operation to upload a file to OSS, and then call ConfirmUpload to confirm the upload.
//
// @param request - CreateOssUploadRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateOssUploadResponse
func (client *Client) CreateOssUploadWithOptions(request *CreateOssUploadRequest, runtime *dara.RuntimeOptions) (_result *CreateOssUploadResponse, _err error) {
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

	if !dara.IsNil(request.FileExt) {
		query["FileExt"] = request.FileExt
	}

	if !dara.IsNil(request.FileName) {
		query["FileName"] = request.FileName
	}

	if !dara.IsNil(request.FileType) {
		query["FileType"] = request.FileType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateOssUpload"),
		Version:     dara.String("2026-10-22"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateOssUploadResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Obtains temporary credentials for uploading files directly to OSS.
//
// Description:
//
// Use the temporary credentials provided by this operation to upload a file to OSS, and then call ConfirmUpload to confirm the upload.
//
// @param request - CreateOssUploadRequest
//
// @return CreateOssUploadResponse
func (client *Client) CreateOssUpload(request *CreateOssUploadRequest) (_result *CreateOssUploadResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateOssUploadResponse{}
	_body, _err := client.CreateOssUploadWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the video generation parameters, super-resolution configurations, task status, and final video by task ID.
//
// Description:
//
// Queries a task submitted by calling SubmitAiGenerationWithSuperResolutionJob.
//
// @param request - GetAiGenerationWithSuperResolutionJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAiGenerationWithSuperResolutionJobResponse
func (client *Client) GetAiGenerationWithSuperResolutionJobWithOptions(request *GetAiGenerationWithSuperResolutionJobRequest, runtime *dara.RuntimeOptions) (_result *GetAiGenerationWithSuperResolutionJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.JobId) {
		query["JobId"] = request.JobId
	}

	if !dara.IsNil(request.TeamId) {
		query["TeamId"] = request.TeamId
	}

	if !dara.IsNil(request.YikeLang) {
		query["YikeLang"] = request.YikeLang
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAiGenerationWithSuperResolutionJob"),
		Version:     dara.String("2026-10-22"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAiGenerationWithSuperResolutionJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the video generation parameters, super-resolution configurations, task status, and final video by task ID.
//
// Description:
//
// Queries a task submitted by calling SubmitAiGenerationWithSuperResolutionJob.
//
// @param request - GetAiGenerationWithSuperResolutionJobRequest
//
// @return GetAiGenerationWithSuperResolutionJobResponse
func (client *Client) GetAiGenerationWithSuperResolutionJob(request *GetAiGenerationWithSuperResolutionJobRequest) (_result *GetAiGenerationWithSuperResolutionJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetAiGenerationWithSuperResolutionJobResponse{}
	_body, _err := client.GetAiGenerationWithSuperResolutionJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of a single media asset.
//
// Description:
//
// Queries a specified media asset. Returns `ResourceNotFound` if the media asset does not exist or you do not have permission to access it.
//
// @param request - GetMediaInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetMediaInfoResponse
func (client *Client) GetMediaInfoWithOptions(request *GetMediaInfoRequest, runtime *dara.RuntimeOptions) (_result *GetMediaInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.MediaId) {
		query["MediaId"] = request.MediaId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetMediaInfo"),
		Version:     dara.String("2026-10-22"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetMediaInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a single media asset.
//
// Description:
//
// Queries a specified media asset. Returns `ResourceNotFound` if the media asset does not exist or you do not have permission to access it.
//
// @param request - GetMediaInfoRequest
//
// @return GetMediaInfoResponse
func (client *Client) GetMediaInfo(request *GetMediaInfoRequest) (_result *GetMediaInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetMediaInfoResponse{}
	_body, _err := client.GetMediaInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries video orientation conversion tasks.
//
// Description:
//
// Queries the progress and output video of a video orientation conversion task by job ID.
//
// @param request - GetVideoAutoFlipJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetVideoAutoFlipJobResponse
func (client *Client) GetVideoAutoFlipJobWithOptions(request *GetVideoAutoFlipJobRequest, runtime *dara.RuntimeOptions) (_result *GetVideoAutoFlipJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.JobId) {
		query["JobId"] = request.JobId
	}

	if !dara.IsNil(request.YikeLang) {
		query["YikeLang"] = request.YikeLang
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetVideoAutoFlipJob"),
		Version:     dara.String("2026-10-22"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetVideoAutoFlipJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries video orientation conversion tasks.
//
// Description:
//
// Queries the progress and output video of a video orientation conversion task by job ID.
//
// @param request - GetVideoAutoFlipJobRequest
//
// @return GetVideoAutoFlipJobResponse
func (client *Client) GetVideoAutoFlipJob(request *GetVideoAutoFlipJobRequest) (_result *GetVideoAutoFlipJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetVideoAutoFlipJobResponse{}
	_body, _err := client.GetVideoAutoFlipJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the super-resolution progress, processing parameters, and output video of an existing video by job ID.
//
// Description:
//
// Queries the video super-resolution processing progress and output video by job ID.
//
// @param request - GetVideoSuperResolutionJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetVideoSuperResolutionJobResponse
func (client *Client) GetVideoSuperResolutionJobWithOptions(request *GetVideoSuperResolutionJobRequest, runtime *dara.RuntimeOptions) (_result *GetVideoSuperResolutionJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.JobId) {
		query["JobId"] = request.JobId
	}

	if !dara.IsNil(request.TeamId) {
		query["TeamId"] = request.TeamId
	}

	if !dara.IsNil(request.YikeLang) {
		query["YikeLang"] = request.YikeLang
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetVideoSuperResolutionJob"),
		Version:     dara.String("2026-10-22"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetVideoSuperResolutionJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the super-resolution progress, processing parameters, and output video of an existing video by job ID.
//
// Description:
//
// Queries the video super-resolution processing progress and output video by job ID.
//
// @param request - GetVideoSuperResolutionJobRequest
//
// @return GetVideoSuperResolutionJobResponse
func (client *Client) GetVideoSuperResolutionJob(request *GetVideoSuperResolutionJobRequest) (_result *GetVideoSuperResolutionJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetVideoSuperResolutionJobResponse{}
	_body, _err := client.GetVideoSuperResolutionJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries video generation and super-resolution tasks filtered by status and creation time, and returns the results in descending order of creation time.
//
// Description:
//
// You can filter tasks by multiple statuses simultaneously. To query only completed tasks, set Statuses to ["Finished"].
//
// @param tmpReq - ListAiGenerationWithSuperResolutionJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAiGenerationWithSuperResolutionJobResponse
func (client *Client) ListAiGenerationWithSuperResolutionJobWithOptions(tmpReq *ListAiGenerationWithSuperResolutionJobRequest, runtime *dara.RuntimeOptions) (_result *ListAiGenerationWithSuperResolutionJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListAiGenerationWithSuperResolutionJobShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Statuses) {
		request.StatusesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Statuses, dara.String("Statuses"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.StatusesShrink) {
		query["Statuses"] = request.StatusesShrink
	}

	if !dara.IsNil(request.TeamId) {
		query["TeamId"] = request.TeamId
	}

	if !dara.IsNil(request.YikeLang) {
		query["YikeLang"] = request.YikeLang
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAiGenerationWithSuperResolutionJob"),
		Version:     dara.String("2026-10-22"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAiGenerationWithSuperResolutionJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries video generation and super-resolution tasks filtered by status and creation time, and returns the results in descending order of creation time.
//
// Description:
//
// You can filter tasks by multiple statuses simultaneously. To query only completed tasks, set Statuses to ["Finished"].
//
// @param request - ListAiGenerationWithSuperResolutionJobRequest
//
// @return ListAiGenerationWithSuperResolutionJobResponse
func (client *Client) ListAiGenerationWithSuperResolutionJob(request *ListAiGenerationWithSuperResolutionJobRequest) (_result *ListAiGenerationWithSuperResolutionJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListAiGenerationWithSuperResolutionJobResponse{}
	_body, _err := client.ListAiGenerationWithSuperResolutionJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a paged query on video landscape-to-portrait transform nodes and returns the results with paging.
//
// Description:
//
// Filters video landscape-to-portrait conversion tasks by status and returns the results by page.
//
// @param request - ListVideoAutoFlipJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListVideoAutoFlipJobResponse
func (client *Client) ListVideoAutoFlipJobWithOptions(request *ListVideoAutoFlipJobRequest, runtime *dara.RuntimeOptions) (_result *ListVideoAutoFlipJobResponse, _err error) {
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

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	if !dara.IsNil(request.YikeLang) {
		query["YikeLang"] = request.YikeLang
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListVideoAutoFlipJob"),
		Version:     dara.String("2026-10-22"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListVideoAutoFlipJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paged query on video landscape-to-portrait transform nodes and returns the results with paging.
//
// Description:
//
// Filters video landscape-to-portrait conversion tasks by status and returns the results by page.
//
// @param request - ListVideoAutoFlipJobRequest
//
// @return ListVideoAutoFlipJobResponse
func (client *Client) ListVideoAutoFlipJob(request *ListVideoAutoFlipJobRequest) (_result *ListVideoAutoFlipJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListVideoAutoFlipJobResponse{}
	_body, _err := client.ListVideoAutoFlipJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries existing super resolution jobs by status with paging and returns them in descending order of creation time.
//
// Description:
//
// Filters video super resolution jobs by status and returns the results by paging.
//
// @param request - ListVideoSuperResolutionJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListVideoSuperResolutionJobResponse
func (client *Client) ListVideoSuperResolutionJobWithOptions(request *ListVideoSuperResolutionJobRequest, runtime *dara.RuntimeOptions) (_result *ListVideoSuperResolutionJobResponse, _err error) {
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

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	if !dara.IsNil(request.TeamId) {
		query["TeamId"] = request.TeamId
	}

	if !dara.IsNil(request.YikeLang) {
		query["YikeLang"] = request.YikeLang
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListVideoSuperResolutionJob"),
		Version:     dara.String("2026-10-22"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListVideoSuperResolutionJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries existing super resolution jobs by status with paging and returns them in descending order of creation time.
//
// Description:
//
// Filters video super resolution jobs by status and returns the results by paging.
//
// @param request - ListVideoSuperResolutionJobRequest
//
// @return ListVideoSuperResolutionJobResponse
func (client *Client) ListVideoSuperResolutionJob(request *ListVideoSuperResolutionJobRequest) (_result *ListVideoSuperResolutionJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListVideoSuperResolutionJobResponse{}
	_body, _err := client.ListVideoSuperResolutionJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Generates a video based on a prompt and optional materials, and then applies Video Ultra HD super resolution to the video to a specified short-side resolution.
//
// Description:
//
// Select a HappyWan or Wan 3.0 series model to generate the original video. Use Resolution to specify the resolution of the original video, and use SuperResolution.TargetResolution to specify the number of pixels for the short side of the final video.
//
// @param tmpReq - SubmitAiGenerationWithSuperResolutionJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitAiGenerationWithSuperResolutionJobResponse
func (client *Client) SubmitAiGenerationWithSuperResolutionJobWithOptions(tmpReq *SubmitAiGenerationWithSuperResolutionJobRequest, runtime *dara.RuntimeOptions) (_result *SubmitAiGenerationWithSuperResolutionJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &SubmitAiGenerationWithSuperResolutionJobShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.InputAssets) {
		request.InputAssetsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.InputAssets, dara.String("InputAssets"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.JobParams) {
		request.JobParamsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.JobParams, dara.String("JobParams"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.SuperResolution) {
		request.SuperResolutionShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.SuperResolution, dara.String("SuperResolution"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AspectRatio) {
		query["AspectRatio"] = request.AspectRatio
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.Duration) {
		query["Duration"] = request.Duration
	}

	if !dara.IsNil(request.InputAssetsShrink) {
		query["InputAssets"] = request.InputAssetsShrink
	}

	if !dara.IsNil(request.JobParamsShrink) {
		query["JobParams"] = request.JobParamsShrink
	}

	if !dara.IsNil(request.JobType) {
		query["JobType"] = request.JobType
	}

	if !dara.IsNil(request.Model) {
		query["Model"] = request.Model
	}

	if !dara.IsNil(request.Prompt) {
		query["Prompt"] = request.Prompt
	}

	if !dara.IsNil(request.Resolution) {
		query["Resolution"] = request.Resolution
	}

	if !dara.IsNil(request.SuperResolutionShrink) {
		query["SuperResolution"] = request.SuperResolutionShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitAiGenerationWithSuperResolutionJob"),
		Version:     dara.String("2026-10-22"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitAiGenerationWithSuperResolutionJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Generates a video based on a prompt and optional materials, and then applies Video Ultra HD super resolution to the video to a specified short-side resolution.
//
// Description:
//
// Select a HappyWan or Wan 3.0 series model to generate the original video. Use Resolution to specify the resolution of the original video, and use SuperResolution.TargetResolution to specify the number of pixels for the short side of the final video.
//
// @param request - SubmitAiGenerationWithSuperResolutionJobRequest
//
// @return SubmitAiGenerationWithSuperResolutionJobResponse
func (client *Client) SubmitAiGenerationWithSuperResolutionJob(request *SubmitAiGenerationWithSuperResolutionJobRequest) (_result *SubmitAiGenerationWithSuperResolutionJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitAiGenerationWithSuperResolutionJobResponse{}
	_body, _err := client.SubmitAiGenerationWithSuperResolutionJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits an intelligent landscape-to-portrait video conversion job.
//
// Description:
//
// Specifies the source video and output dimensions. After the job is completed, you can use the returned media asset ID to query the video.
//
// @param request - SubmitVideoAutoFlipJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitVideoAutoFlipJobResponse
func (client *Client) SubmitVideoAutoFlipJobWithOptions(request *SubmitVideoAutoFlipJobRequest, runtime *dara.RuntimeOptions) (_result *SubmitVideoAutoFlipJobResponse, _err error) {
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

	if !dara.IsNil(request.MediaId) {
		query["MediaId"] = request.MediaId
	}

	if !dara.IsNil(request.OutputHeight) {
		query["OutputHeight"] = request.OutputHeight
	}

	if !dara.IsNil(request.OutputWidth) {
		query["OutputWidth"] = request.OutputWidth
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitVideoAutoFlipJob"),
		Version:     dara.String("2026-10-22"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitVideoAutoFlipJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits an intelligent landscape-to-portrait video conversion job.
//
// Description:
//
// Specifies the source video and output dimensions. After the job is completed, you can use the returned media asset ID to query the video.
//
// @param request - SubmitVideoAutoFlipJobRequest
//
// @return SubmitVideoAutoFlipJobResponse
func (client *Client) SubmitVideoAutoFlipJob(request *SubmitVideoAutoFlipJobRequest) (_result *SubmitVideoAutoFlipJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitVideoAutoFlipJobResponse{}
	_body, _err := client.SubmitVideoAutoFlipJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits a super-resolution task for a registered video and returns a task ID for querying the processing progress and the output video.
//
// Description:
//
// By default, the short side of the output video is 1080 pixels and the algorithm is standard. If you select pro, you can specify the enhancement strength, which defaults to mid. If you select standard, omit Strength.
//
// @param request - SubmitVideoSuperResolutionJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitVideoSuperResolutionJobResponse
func (client *Client) SubmitVideoSuperResolutionJobWithOptions(request *SubmitVideoSuperResolutionJobRequest, runtime *dara.RuntimeOptions) (_result *SubmitVideoSuperResolutionJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AlgoType) {
		query["AlgoType"] = request.AlgoType
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.MediaId) {
		query["MediaId"] = request.MediaId
	}

	if !dara.IsNil(request.Strength) {
		query["Strength"] = request.Strength
	}

	if !dara.IsNil(request.TargetResolution) {
		query["TargetResolution"] = request.TargetResolution
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitVideoSuperResolutionJob"),
		Version:     dara.String("2026-10-22"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitVideoSuperResolutionJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits a super-resolution task for a registered video and returns a task ID for querying the processing progress and the output video.
//
// Description:
//
// By default, the short side of the output video is 1080 pixels and the algorithm is standard. If you select pro, you can specify the enhancement strength, which defaults to mid. If you select standard, omit Strength.
//
// @param request - SubmitVideoSuperResolutionJobRequest
//
// @return SubmitVideoSuperResolutionJobResponse
func (client *Client) SubmitVideoSuperResolutionJob(request *SubmitVideoSuperResolutionJobRequest) (_result *SubmitVideoSuperResolutionJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitVideoSuperResolutionJobResponse{}
	_body, _err := client.SubmitVideoSuperResolutionJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}
