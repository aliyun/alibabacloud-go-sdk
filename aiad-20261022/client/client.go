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
	client.EndpointRule = dara.String("")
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
// 批量查询媒资详情并列出忽略项
//
// Description:
//
// MediaIds 可为空列表；最多 100 个。不可见、无效或已删除的媒资进入 IgnoredList，不代表整次请求失败。 水印功能启用且有记录时，POP 保留原始媒资/原始 MediaId，并可能附加 Watermark 状态与可用水印信息；无记录或未启用时不出现 Watermark。GetCreativeJob 的 Watermark 仅含状态/媒资 ID/错误，不交付 URL。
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
// 批量查询媒资详情并列出忽略项
//
// Description:
//
// MediaIds 可为空列表；最多 100 个。不可见、无效或已删除的媒资进入 IgnoredList，不代表整次请求失败。 水印功能启用且有记录时，POP 保留原始媒资/原始 MediaId，并可能附加 Watermark 状态与可用水印信息；无记录或未启用时不出现 Watermark。GetCreativeJob 的 Watermark 仅含状态/媒资 ID/错误，不交付 URL。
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
// 确认直传文件并登记上传媒资
//
// Description:
//
// 必须先完成实际 OSS 上传。服务端验证文件并登记媒资；成功返回不等于所有异步媒资处理已完成。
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
// 确认直传文件并登记上传媒资
//
// Description:
//
// 必须先完成实际 OSS 上传。服务端验证文件并登记媒资；成功返回不等于所有异步媒资处理已完成。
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
// 申请文件直传 OSS 的临时凭证
//
// Description:
//
// 只返回临时上传凭证及 UploadRecordId，不代表文件已上传。前端/客户端直传完成后调用 ConfirmUpload。响应含临时 AK/SK/STS，沿用旧包 responseLog=false。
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
// 申请文件直传 OSS 的临时凭证
//
// Description:
//
// 只返回临时上传凭证及 UploadRecordId，不代表文件已上传。前端/客户端直传完成后调用 ConfirmUpload。响应含临时 AK/SK/STS，沿用旧包 responseLog=false。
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
// 查询单个媒资详细信息
//
// Description:
//
// 按 ID 查询详情；不存在或不可访问时 ResourceNotFound。与列表查询不同，不能以列表曾出现推断详情必然存在。 水印功能启用且有记录时，POP 保留原始媒资/原始 MediaId，并可能附加 Watermark 状态与可用水印信息；无记录或未启用时不出现 Watermark。GetCreativeJob 的 Watermark 仅含状态/媒资 ID/错误，不交付 URL。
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
// 查询单个媒资详细信息
//
// Description:
//
// 按 ID 查询详情；不存在或不可访问时 ResourceNotFound。与列表查询不同，不能以列表曾出现推断详情必然存在。 水印功能启用且有记录时，POP 保留原始媒资/原始 MediaId，并可能附加 Watermark 状态与可用水印信息；无记录或未启用时不出现 Watermark。GetCreativeJob 的 Watermark 仅含状态/媒资 ID/错误，不交付 URL。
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
// 查询视频横竖屏转换任务
//
// Description:
//
// 查询视频横竖屏转换任务。字段结构以本页契约为准；请求成功与异步业务成功需分别判断。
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
// 查询视频横竖屏转换任务
//
// Description:
//
// 查询视频横竖屏转换任务。字段结构以本页契约为准；请求成功与异步业务成功需分别判断。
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
// 分页查询视频横竖屏转换任务
//
// Description:
//
// 分页查询视频横竖屏转换任务。字段结构以本页契约为准；请求成功与异步业务成功需分别判断。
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
// 分页查询视频横竖屏转换任务
//
// Description:
//
// 分页查询视频横竖屏转换任务。字段结构以本页契约为准；请求成功与异步业务成功需分别判断。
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
// 提交视频智能横竖屏转换
//
// Description:
//
// 输入 MediaId，OutputWidth/OutputHeight 为必填正整数。UserData 不支持 NotifyAddress。任务完成后输出媒资仍应按媒资可用状态使用。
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
// 提交视频智能横竖屏转换
//
// Description:
//
// 输入 MediaId，OutputWidth/OutputHeight 为必填正整数。UserData 不支持 NotifyAddress。任务完成后输出媒资仍应按媒资可用状态使用。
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
