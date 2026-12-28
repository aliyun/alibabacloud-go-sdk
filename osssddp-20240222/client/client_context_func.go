// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"context"
	openapiutil "github.com/alibabacloud-go/darabonba-openapi/v2/utils"
	"github.com/alibabacloud-go/tea/dara"
)

// Summary:
//
// Queries the version information of Sensitive Data Discovery and Protection (SDDP).
//
// @param request - GetSddpVersionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSddpVersionResponse
func (client *Client) GetSddpVersionWithContext(ctx context.Context, request *GetSddpVersionRequest, runtime *dara.RuntimeOptions) (_result *GetSddpVersionResponse, _err error) {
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

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSddpVersion"),
		Version:     dara.String("2024-02-22"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSddpVersionResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates multiple OSS console recognition tasks.
//
// @param request - SddpBatchCreateTasksRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SddpBatchCreateTasksResponse
func (client *Client) SddpBatchCreateTasksWithContext(ctx context.Context, request *SddpBatchCreateTasksRequest, runtime *dara.RuntimeOptions) (_result *SddpBatchCreateTasksResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BucketList) {
		query["BucketList"] = request.BucketList
	}

	if !dara.IsNil(request.BucketRegionId) {
		query["BucketRegionId"] = request.BucketRegionId
	}

	if !dara.IsNil(request.Concurrency) {
		query["Concurrency"] = request.Concurrency
	}

	if !dara.IsNil(request.IncrementScan) {
		query["IncrementScan"] = request.IncrementScan
	}

	if !dara.IsNil(request.InstantlyScan) {
		query["InstantlyScan"] = request.InstantlyScan
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.ScanPeriodConfig) {
		query["ScanPeriodConfig"] = request.ScanPeriodConfig
	}

	if !dara.IsNil(request.UnStructIdentifyRange) {
		query["UnStructIdentifyRange"] = request.UnStructIdentifyRange
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SddpBatchCreateTasks"),
		Version:     dara.String("2024-02-22"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SddpBatchCreateTasksResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Checks whether a service-linked role for Sensitive Data Discovery and Protection has been created for the current account.
//
// Description:
//
// If the role does not exist, Exists returns false. Call SddpCreateServiceLinkedRole to create the role.
//
// @param request - SddpCheckServiceLinkedRoleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SddpCheckServiceLinkedRoleResponse
func (client *Client) SddpCheckServiceLinkedRoleWithContext(ctx context.Context, request *SddpCheckServiceLinkedRoleRequest, runtime *dara.RuntimeOptions) (_result *SddpCheckServiceLinkedRoleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SddpCheckServiceLinkedRole"),
		Version:     dara.String("2024-02-22"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SddpCheckServiceLinkedRoleResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a service-linked role for Sensitive Data Discovery and Protection for the current account to allow the service to access authorized OSS resources.
//
// Description:
//
// The caller must have the permissions to create the service-linked role. You can call SddpCheckServiceLinkedRole to check whether the role already exists.
//
// @param request - SddpCreateServiceLinkedRoleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SddpCreateServiceLinkedRoleResponse
func (client *Client) SddpCreateServiceLinkedRoleWithContext(ctx context.Context, request *SddpCreateServiceLinkedRoleRequest, runtime *dara.RuntimeOptions) (_result *SddpCreateServiceLinkedRoleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SddpCreateServiceLinkedRole"),
		Version:     dara.String("2024-02-22"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SddpCreateServiceLinkedRoleResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a periodic sensitive data detection task for a specified OSS bucket and returns the task ID.
//
// Description:
//
// The scan configuration applies to the bucket specified in the request. If the bucket already has a task of this type, the operation returns the existing task ID. You can call SddpGetTask to query the task or call SddpModifyTask to modify the scan scope and scheduling configuration.
//
// @param request - SddpCreateTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SddpCreateTaskResponse
func (client *Client) SddpCreateTaskWithContext(ctx context.Context, request *SddpCreateTaskRequest, runtime *dara.RuntimeOptions) (_result *SddpCreateTaskResponse, _err error) {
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

	if !dara.IsNil(request.Concurrency) {
		query["Concurrency"] = request.Concurrency
	}

	if !dara.IsNil(request.IncrementScan) {
		query["IncrementScan"] = request.IncrementScan
	}

	if !dara.IsNil(request.InstantlyScan) {
		query["InstantlyScan"] = request.InstantlyScan
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.ScanPeriodConfig) {
		query["ScanPeriodConfig"] = request.ScanPeriodConfig
	}

	if !dara.IsNil(request.UnStructIdentifyRange) {
		query["UnStructIdentifyRange"] = request.UnStructIdentifyRange
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SddpCreateTask"),
		Version:     dara.String("2024-02-22"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SddpCreateTaskResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes the periodic recognition task for a specified OSS bucket and revokes the data security authorization for the bucket.
//
// Description:
//
// Deleting a task also clears associated subtasks and execution records. If the bucket does not have a corresponding task, the API operation still returns a success response. To temporarily suspend scheduling, use SddpUpdateTaskStatus.
//
// @param request - SddpDeleteTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SddpDeleteTaskResponse
func (client *Client) SddpDeleteTaskWithContext(ctx context.Context, request *SddpDeleteTaskRequest, runtime *dara.RuntimeOptions) (_result *SddpDeleteTaskResponse, _err error) {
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

	if !dara.IsNil(request.Id) {
		query["Id"] = request.Id
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SddpDeleteTask"),
		Version:     dara.String("2024-02-22"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SddpDeleteTaskResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Initiates an asynchronous commit for sensitive data recognition on a specified OSS object, or queries the recognition results of a previous commit by result ID.
//
// Description:
//
// When submitting a task, specify BucketRegionId, BucketName, and ObjectKey, and omit ResultId. Save the returned ResultId and call this operation to query the results by using the same account, region, bucket, and object name. You can continue to query the results when State is PROCESSING, read Result when State is SUCCESS, and read ErrorMessage when State is FAILED. Result status records are retained for 24 hours.
//
// @param request - SddpDetectOssObjectRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SddpDetectOssObjectResponse
func (client *Client) SddpDetectOssObjectWithContext(ctx context.Context, request *SddpDetectOssObjectRequest, runtime *dara.RuntimeOptions) (_result *SddpDetectOssObjectResponse, _err error) {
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

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.ObjectKey) {
		query["ObjectKey"] = request.ObjectKey
	}

	if !dara.IsNil(request.ResultId) {
		query["ResultId"] = request.ResultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SddpDetectOssObject"),
		Version:     dara.String("2024-02-22"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SddpDetectOssObjectResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the name and actual region of a specified OSS bucket in the current account.
//
// Description:
//
// This operation queries bucket metadata from OSS by using a service-linked role. Use the returned RegionId to call subsequent recognition tasks or dashboard operations.
//
// @param request - SddpGetBucketInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SddpGetBucketInfoResponse
func (client *Client) SddpGetBucketInfoWithContext(ctx context.Context, request *SddpGetBucketInfoRequest, runtime *dara.RuntimeOptions) (_result *SddpGetBucketInfoResponse, _err error) {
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

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SddpGetBucketInfo"),
		Version:     dara.String("2024-02-22"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SddpGetBucketInfoResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the recognition summary of a specified OSS bucket, including the number of objects, sensitive data, rule hits, model tags, and scan usage.
//
// Description:
//
// Calculated based on the OSS recognition results in the specified region, where each object is subject to its latest recognition result. Usage is calculated in UTC+8, comparing the cumulative usage of the current month with that of the previous full calendar month. The unit of textDetectSize is bytes, and the units of aiTextUsed and aiImageUsed are the number of calls. If available is false, the usage data is temporarily unavailable.
//
// @param request - SddpGetBucketStatisticsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SddpGetBucketStatisticsResponse
func (client *Client) SddpGetBucketStatisticsWithContext(ctx context.Context, request *SddpGetBucketStatisticsRequest, runtime *dara.RuntimeOptions) (_result *SddpGetBucketStatisticsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AsyncQuery) {
		query["AsyncQuery"] = request.AsyncQuery
	}

	if !dara.IsNil(request.BucketName) {
		query["BucketName"] = request.BucketName
	}

	if !dara.IsNil(request.BucketRegionId) {
		query["BucketRegionId"] = request.BucketRegionId
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SddpGetBucketStatistics"),
		Version:     dara.String("2024-02-22"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SddpGetBucketStatisticsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the OSS recognition overview for a specified region of the current account, including asset counts, rule hits, file categorization, trends, and recognition usage.
//
// Description:
//
// Calculates data based on OSS recognition results in the specified region. Each object is evaluated based on its latest recognition result. The aggregation scope is the specified region. Usage is calculated in UTC+8, comparing the cumulative usage of the current month with that of the previous full calendar month. The unit of textDetectSize is bytes. The units of aiTextUsed and aiImageUsed are API calls. If available is false, usage data is temporarily unavailable.
//
// @param request - SddpGetDataDashboardRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SddpGetDataDashboardResponse
func (client *Client) SddpGetDataDashboardWithContext(ctx context.Context, request *SddpGetDataDashboardRequest, runtime *dara.RuntimeOptions) (_result *SddpGetDataDashboardResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AsyncQuery) {
		query["AsyncQuery"] = request.AsyncQuery
	}

	if !dara.IsNil(request.BucketName) {
		query["BucketName"] = request.BucketName
	}

	if !dara.IsNil(request.BucketRegionId) {
		query["BucketRegionId"] = request.BucketRegionId
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SddpGetDataDashboard"),
		Version:     dara.String("2024-02-22"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SddpGetDataDashboardResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of rule hits in the latest recognition result of a specified OSS object.
//
// Description:
//
// You can obtain the object name by calling SddpListObjects. This operation reads existing results. To submit a new single-file recognition task, call SddpDetectOssObject.
//
// @param request - SddpGetObjectRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SddpGetObjectResponse
func (client *Client) SddpGetObjectWithContext(ctx context.Context, request *SddpGetObjectRequest, runtime *dara.RuntimeOptions) (_result *SddpGetObjectResponse, _err error) {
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

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.ObjectName) {
		query["ObjectName"] = request.ObjectName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SddpGetObject"),
		Version:     dara.String("2024-02-22"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SddpGetObjectResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the configuration and last run time of a recognition task for a specified OSS bucket.
//
// Description:
//
// Locates a recognition task by region and bucket. If no corresponding task is created, the task details are empty. If an ID is provided, it must match the task of the specified bucket.
//
// @param request - SddpGetTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SddpGetTaskResponse
func (client *Client) SddpGetTaskWithContext(ctx context.Context, request *SddpGetTaskRequest, runtime *dara.RuntimeOptions) (_result *SddpGetTaskResponse, _err error) {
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

	if !dara.IsNil(request.Id) {
		query["Id"] = request.Id
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SddpGetTask"),
		Version:     dara.String("2024-02-22"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SddpGetTaskResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the categories, recognition models, and model switches of the built-in new national standard recognition template for OSS for the current account.
//
// Description:
//
// Returns the categories and recognition models in the fixed OSS template. You can call SddpUpdateTemplateRuleStatus by using a model ID to modify the model switch or the AI recognition switch.
//
// @param request - SddpGetTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SddpGetTemplateResponse
func (client *Client) SddpGetTemplateWithContext(ctx context.Context, request *SddpGetTemplateRequest, runtime *dara.RuntimeOptions) (_result *SddpGetTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SddpGetTemplate"),
		Version:     dara.String("2024-02-22"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SddpGetTemplateResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paging query of OSS buckets that have been synchronized in a specified region and filters the results by name and Data Security Center authorization status.
//
// Description:
//
// The authorization status is based on whether an OSS identification task exists for the bucket. Paused tasks still retain authorization. For newly created buckets, you can call SddpSyncAssets to trigger asset synchronization and then query the synchronized records.
//
// @param request - SddpListBucketStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SddpListBucketStatusResponse
func (client *Client) SddpListBucketStatusWithContext(ctx context.Context, request *SddpListBucketStatusRequest, runtime *dara.RuntimeOptions) (_result *SddpListBucketStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AuthStatus) {
		query["AuthStatus"] = request.AuthStatus
	}

	if !dara.IsNil(request.BucketName) {
		query["BucketName"] = request.BucketName
	}

	if !dara.IsNil(request.BucketRegionId) {
		query["BucketRegionId"] = request.BucketRegionId
	}

	if !dara.IsNil(request.CurrentPage) {
		query["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SddpListBucketStatus"),
		Version:     dara.String("2024-02-22"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SddpListBucketStatusResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paging query to retrieve OSS buckets that have recognition results in a specified region, including the number of objects, the highest risk level, and the latest scan time.
//
// Description:
//
// Calculates based on the OSS recognition results in the specified region. Each object is subject to its latest recognition result. Filters are applied after aggregation by bucket. The pagination offset, which is calculated by subtracting 1 from CurrentPage and then multiplying by PageSize, must not exceed 1,000,000.
//
// @param request - SddpListDashboardBucketsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SddpListDashboardBucketsResponse
func (client *Client) SddpListDashboardBucketsWithContext(ctx context.Context, request *SddpListDashboardBucketsRequest, runtime *dara.RuntimeOptions) (_result *SddpListDashboardBucketsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AsyncQuery) {
		query["AsyncQuery"] = request.AsyncQuery
	}

	if !dara.IsNil(request.BucketName) {
		query["BucketName"] = request.BucketName
	}

	if !dara.IsNil(request.BucketRegionId) {
		query["BucketRegionId"] = request.BucketRegionId
	}

	if !dara.IsNil(request.CurrentPage) {
		query["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.OrderBy) {
		query["OrderBy"] = request.OrderBy
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RiskLevels) {
		query["RiskLevels"] = request.RiskLevels
	}

	if !dara.IsNil(request.SearchKey) {
		query["SearchKey"] = request.SearchKey
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SddpListDashboardBuckets"),
		Version:     dara.String("2024-02-22"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SddpListDashboardBucketsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the file category codes and names that can be used to filter OSS object recognition results.
//
// Description:
//
// Use the returned Code as the FileCategoryCode for SddpListObjects to filter objects by file category.
//
// @param request - SddpListFileCategoriesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SddpListFileCategoriesResponse
func (client *Client) SddpListFileCategoriesWithContext(ctx context.Context, request *SddpListFileCategoriesRequest, runtime *dara.RuntimeOptions) (_result *SddpListFileCategoriesResponse, _err error) {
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

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SddpListFileCategories"),
		Version:     dara.String("2024-02-22"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SddpListFileCategoriesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paged query on the object recognition results of a specified Object Storage Service (OSS) bucket. Supports paging. You can filter the results by object name, risk level, rule, or file categorization.
//
// Description:
//
// The results are calculated based on the OSS recognition results in the specified region. For each object, the latest recognition result prevails. If no sort field is specified, the results are sorted in descending order by scan time. Objects with the same scan time are sorted in ascending order by object name. If Truncated is true, you can add 1 to CurrentPage to query the next page. The pagination offset, which is calculated by subtracting 1 from CurrentPage and then multiplying the result by PageSize, must not exceed 1,000,000.
//
// @param request - SddpListObjectsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SddpListObjectsResponse
func (client *Client) SddpListObjectsWithContext(ctx context.Context, request *SddpListObjectsRequest, runtime *dara.RuntimeOptions) (_result *SddpListObjectsResponse, _err error) {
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

	if !dara.IsNil(request.CurrentPage) {
		query["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.FileCategoryCode) {
		query["FileCategoryCode"] = request.FileCategoryCode
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.OrderBy) {
		query["OrderBy"] = request.OrderBy
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RiskLevels) {
		query["RiskLevels"] = request.RiskLevels
	}

	if !dara.IsNil(request.RuleIds) {
		query["RuleIds"] = request.RuleIds
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SddpListObjects"),
		Version:     dara.String("2024-02-22"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SddpListObjectsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the regions where OSS assets of the current account are synchronized, and the number of buckets in each region.
//
// Description:
//
// Results are sorted in descending order by bucket count. If the bucket count is the same, results are sorted in ascending order by region ID. Regions without synchronized asset records are not included in the results.
//
// @param request - SddpListRegionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SddpListRegionResponse
func (client *Client) SddpListRegionWithContext(ctx context.Context, request *SddpListRegionRequest, runtime *dara.RuntimeOptions) (_result *SddpListRegionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SddpListRegion"),
		Version:     dara.String("2024-02-22"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SddpListRegionResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries OSS epoch identification nodes in a specified region by paging. You can filter the results by node name.
//
// @param request - SddpListTasksRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SddpListTasksResponse
func (client *Client) SddpListTasksWithContext(ctx context.Context, request *SddpListTasksRequest, runtime *dara.RuntimeOptions) (_result *SddpListTasksResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BucketRegionId) {
		query["BucketRegionId"] = request.BucketRegionId
	}

	if !dara.IsNil(request.CurrentPage) {
		query["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SddpListTasks"),
		Version:     dara.String("2024-02-22"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SddpListTasksResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the periodic identification task for a specified OSS bucket, including the scheduling cycle, scan scope, and scan concurrency.
//
// Description:
//
// The bucket must have an existing identification task. The request must include the complete periodic configuration and scan scope. To pause or resume the task, call SddpUpdateTaskStatus.
//
// @param request - SddpModifyTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SddpModifyTaskResponse
func (client *Client) SddpModifyTaskWithContext(ctx context.Context, request *SddpModifyTaskRequest, runtime *dara.RuntimeOptions) (_result *SddpModifyTaskResponse, _err error) {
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

	if !dara.IsNil(request.Concurrency) {
		query["Concurrency"] = request.Concurrency
	}

	if !dara.IsNil(request.Id) {
		query["Id"] = request.Id
	}

	if !dara.IsNil(request.IncrementScan) {
		query["IncrementScan"] = request.IncrementScan
	}

	if !dara.IsNil(request.InstantlyScan) {
		query["InstantlyScan"] = request.InstantlyScan
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.ScanPeriodConfig) {
		query["ScanPeriodConfig"] = request.ScanPeriodConfig
	}

	if !dara.IsNil(request.UnStructIdentifyRange) {
		query["UnStructIdentifyRange"] = request.UnStructIdentifyRange
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SddpModifyTask"),
		Version:     dara.String("2024-02-22"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SddpModifyTaskResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Triggers asynchronous OSS bucket asset synchronization for the current account. You can query the synchronized asset records after the request is accepted.
//
// Description:
//
// Accepted indicates that the synchronization request is accepted. You can call SddpListRegion to view the regions of existing assets, and then call SddpListBucketStatus to query the buckets in each region.
//
// @param request - SddpSyncAssetsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SddpSyncAssetsResponse
func (client *Client) SddpSyncAssetsWithContext(ctx context.Context, request *SddpSyncAssetsRequest, runtime *dara.RuntimeOptions) (_result *SddpSyncAssetsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SddpSyncAssets"),
		Version:     dara.String("2024-02-22"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SddpSyncAssetsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Pauses or resumes the periodic recognition task for a specified OSS bucket.
//
// Description:
//
// Pausing prevents subsequent periodic runs and stops subtasks that are still being created or running. After resumption, subsequent tasks continue to be scheduled based on the original cycle.
//
// @param request - SddpUpdateTaskStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SddpUpdateTaskStatusResponse
func (client *Client) SddpUpdateTaskStatusWithContext(ctx context.Context, request *SddpUpdateTaskStatusRequest, runtime *dara.RuntimeOptions) (_result *SddpUpdateTaskStatusResponse, _err error) {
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

	if !dara.IsNil(request.Id) {
		query["Id"] = request.Id
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SddpUpdateTaskStatus"),
		Version:     dara.String("2024-02-22"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SddpUpdateTaskStatusResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the model switch or AI recognition switch for a specified recognition model in the built-in new national standard template for OSS for the current account.
//
// Description:
//
// Call SddpGetTemplate to obtain the model ID whose CategoryType is 1. You must specify at least one of Status and LlmStatus. If you specify only one of them, the other switch retains its existing setting.
//
// @param request - SddpUpdateTemplateRuleStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SddpUpdateTemplateRuleStatusResponse
func (client *Client) SddpUpdateTemplateRuleStatusWithContext(ctx context.Context, request *SddpUpdateTemplateRuleStatusRequest, runtime *dara.RuntimeOptions) (_result *SddpUpdateTemplateRuleStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Id) {
		query["Id"] = request.Id
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.LlmStatus) {
		query["LlmStatus"] = request.LlmStatus
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SddpUpdateTemplateRuleStatus"),
		Version:     dara.String("2024-02-22"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SddpUpdateTemplateRuleStatusResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Upgrades the Sensitive Data Protection version.
//
// @param request - UpgradeSddpVersionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpgradeSddpVersionResponse
func (client *Client) UpgradeSddpVersionWithContext(ctx context.Context, request *UpgradeSddpVersionRequest, runtime *dara.RuntimeOptions) (_result *UpgradeSddpVersionResponse, _err error) {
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

	if !dara.IsNil(request.OssVersion) {
		query["OssVersion"] = request.OssVersion
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpgradeSddpVersion"),
		Version:     dara.String("2024-02-22"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpgradeSddpVersionResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}
