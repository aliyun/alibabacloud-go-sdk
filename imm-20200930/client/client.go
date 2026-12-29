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
	client.ProductId = dara.String("imm")
	gatewayClient, _err := gatewayclient.NewClient()
	if _err != nil {
		return _err
	}

	client.Spi = gatewayClient
	client.EndpointRule = dara.String("regional")
	client.EndpointMap = map[string]*string{
		"cn-beijing-gov-1": dara.String("imm-vpc.cn-beijing-gov-1.aliyuncs.com"),
	}
	_err = client.CheckConfig(config)
	if _err != nil {
		return _err
	}
	client.Endpoint, _err = client.GetEndpoint(dara.String("imm"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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
// Adds mosaics, Gaussian blurs, or solid color shapes to blur one or more areas of an image for privacy protection and saves the output image to the specified path in Object Storage Service (OSS).
//
// Description:
//
//	  Before you call this operation, make sure that you are familiar with the [billing](https://help.aliyun.com/document_detail/88317.html) of Intelligent Media Management (IMM).****
//
//		- Make sure that the specified project exists in the current region. For more information, see [Project management](https://help.aliyun.com/document_detail/478152.html).
//
//		- The operation accepts JPG and PNG images with a maximum side length of 30,000 pixels and a total of up to 250 million pixels.
//
// @param tmpReq - AddImageMosaicRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddImageMosaicResponse
func (client *Client) AddImageMosaicWithOptions(tmpReq *AddImageMosaicRequest, runtime *dara.RuntimeOptions) (_result *AddImageMosaicResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &AddImageMosaicShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CredentialConfig) {
		request.CredentialConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CredentialConfig, dara.String("CredentialConfig"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Targets) {
		request.TargetsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Targets, dara.String("Targets"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CredentialConfigShrink) {
		query["CredentialConfig"] = request.CredentialConfigShrink
	}

	if !dara.IsNil(request.ImageFormat) {
		query["ImageFormat"] = request.ImageFormat
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.Quality) {
		query["Quality"] = request.Quality
	}

	if !dara.IsNil(request.SourceURI) {
		query["SourceURI"] = request.SourceURI
	}

	if !dara.IsNil(request.TargetURI) {
		query["TargetURI"] = request.TargetURI
	}

	if !dara.IsNil(request.TargetsShrink) {
		query["Targets"] = request.TargetsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddImageMosaic"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddImageMosaicResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds mosaics, Gaussian blurs, or solid color shapes to blur one or more areas of an image for privacy protection and saves the output image to the specified path in Object Storage Service (OSS).
//
// Description:
//
//	  Before you call this operation, make sure that you are familiar with the [billing](https://help.aliyun.com/document_detail/88317.html) of Intelligent Media Management (IMM).****
//
//		- Make sure that the specified project exists in the current region. For more information, see [Project management](https://help.aliyun.com/document_detail/478152.html).
//
//		- The operation accepts JPG and PNG images with a maximum side length of 30,000 pixels and a total of up to 250 million pixels.
//
// @param request - AddImageMosaicRequest
//
// @return AddImageMosaicResponse
func (client *Client) AddImageMosaic(request *AddImageMosaicRequest) (_result *AddImageMosaicResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddImageMosaicResponse{}
	_body, _err := client.AddImageMosaicWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Adds files to a story.
//
// @param tmpReq - AddStoryFilesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddStoryFilesResponse
func (client *Client) AddStoryFilesWithOptions(tmpReq *AddStoryFilesRequest, runtime *dara.RuntimeOptions) (_result *AddStoryFilesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &AddStoryFilesShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Files) {
		request.FilesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Files, dara.String("Files"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DatasetName) {
		body["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.FilesShrink) {
		body["Files"] = request.FilesShrink
	}

	if !dara.IsNil(request.ObjectId) {
		body["ObjectId"] = request.ObjectId
	}

	if !dara.IsNil(request.ProjectName) {
		body["ProjectName"] = request.ProjectName
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddStoryFiles"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddStoryFilesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds files to a story.
//
// @param request - AddStoryFilesRequest
//
// @return AddStoryFilesResponse
func (client *Client) AddStoryFiles(request *AddStoryFilesRequest) (_result *AddStoryFilesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddStoryFilesResponse{}
	_body, _err := client.AddStoryFilesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Binds an Object Storage Service (OSS) bucket to the specified project. The binding enables you to use IMM features by using the x-oss-process parameter.
//
// Description:
//
//	  Before you call this operation, make sure that you are familiar with the [billing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management (IMM).****
//
//		- To use data processing capabilities of IMM based on the x-oss-process parameter, you must bind an OSS bucket to an IMM project. For more information, see [x-oss-process](https://help.aliyun.com/document_detail/2391270.html).
//
//		- Make sure that the specified project exists in the current region. For more information, see [Project management](https://help.aliyun.com/document_detail/478152.html).
//
// @param request - AttachOSSBucketRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AttachOSSBucketResponse
func (client *Client) AttachOSSBucketWithOptions(request *AttachOSSBucketRequest, runtime *dara.RuntimeOptions) (_result *AttachOSSBucketResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.OSSBucket) {
		query["OSSBucket"] = request.OSSBucket
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AttachOSSBucket"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AttachOSSBucketResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Binds an Object Storage Service (OSS) bucket to the specified project. The binding enables you to use IMM features by using the x-oss-process parameter.
//
// Description:
//
//	  Before you call this operation, make sure that you are familiar with the [billing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management (IMM).****
//
//		- To use data processing capabilities of IMM based on the x-oss-process parameter, you must bind an OSS bucket to an IMM project. For more information, see [x-oss-process](https://help.aliyun.com/document_detail/2391270.html).
//
//		- Make sure that the specified project exists in the current region. For more information, see [Project management](https://help.aliyun.com/document_detail/478152.html).
//
// @param request - AttachOSSBucketRequest
//
// @return AttachOSSBucketResponse
func (client *Client) AttachOSSBucket(request *AttachOSSBucketRequest) (_result *AttachOSSBucketResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AttachOSSBucketResponse{}
	_body, _err := client.AttachOSSBucketWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes the metadata of multiple files from a dataset.
//
// Description:
//
//	  Before you call this operation, make sure that you are familiar with the [billing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management (IMM).****
//
//		- A successful deletion message is returned regardless of whether the metadata of the file exists in the dataset.
//
// >
//
//   - If you delete the metadata of a file from a dataset, the file stored in Object Storage Service (OSS) or Photo and Drive Service is **not*	- deleted. If you want to delete the file, use the operations provided by OSS or Photo and Drive Service.
//
//   - Metadata deletion affects existing face groups and stories but does not affect existing spatiotemporal groups.
//
// @param tmpReq - BatchDeleteFileMetaRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BatchDeleteFileMetaResponse
func (client *Client) BatchDeleteFileMetaWithOptions(tmpReq *BatchDeleteFileMetaRequest, runtime *dara.RuntimeOptions) (_result *BatchDeleteFileMetaResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &BatchDeleteFileMetaShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.URIs) {
		request.URIsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.URIs, dara.String("URIs"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.DatasetName) {
		query["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.URIsShrink) {
		query["URIs"] = request.URIsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("BatchDeleteFileMeta"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &BatchDeleteFileMetaResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes the metadata of multiple files from a dataset.
//
// Description:
//
//	  Before you call this operation, make sure that you are familiar with the [billing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management (IMM).****
//
//		- A successful deletion message is returned regardless of whether the metadata of the file exists in the dataset.
//
// >
//
//   - If you delete the metadata of a file from a dataset, the file stored in Object Storage Service (OSS) or Photo and Drive Service is **not*	- deleted. If you want to delete the file, use the operations provided by OSS or Photo and Drive Service.
//
//   - Metadata deletion affects existing face groups and stories but does not affect existing spatiotemporal groups.
//
// @param request - BatchDeleteFileMetaRequest
//
// @return BatchDeleteFileMetaResponse
func (client *Client) BatchDeleteFileMeta(request *BatchDeleteFileMetaRequest) (_result *BatchDeleteFileMetaResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &BatchDeleteFileMetaResponse{}
	_body, _err := client.BatchDeleteFileMetaWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves multiple figure clusters and their information.
//
// @param tmpReq - BatchGetFigureClusterRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BatchGetFigureClusterResponse
func (client *Client) BatchGetFigureClusterWithOptions(tmpReq *BatchGetFigureClusterRequest, runtime *dara.RuntimeOptions) (_result *BatchGetFigureClusterResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &BatchGetFigureClusterShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ObjectIds) {
		request.ObjectIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ObjectIds, dara.String("ObjectIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.DatasetName) {
		query["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.ObjectIdsShrink) {
		query["ObjectIds"] = request.ObjectIdsShrink
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("BatchGetFigureCluster"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &BatchGetFigureClusterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves multiple figure clusters and their information.
//
// @param request - BatchGetFigureClusterRequest
//
// @return BatchGetFigureClusterResponse
func (client *Client) BatchGetFigureCluster(request *BatchGetFigureClusterRequest) (_result *BatchGetFigureClusterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &BatchGetFigureClusterResponse{}
	_body, _err := client.BatchGetFigureClusterWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the metadata of multiple indexed files in a dataset.
//
// Description:
//
// - **Before calling this operation, make sure that you fully understand the billing method and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// - Before calling this operation, make sure that you have indexed the files into a dataset by using the binding method ([CreateBinding](https://help.aliyun.com/document_detail/478202.html)) or the active indexing method ([IndexFileMeta](https://help.aliyun.com/document_detail/478166.html) or [BatchIndexFileMeta](https://help.aliyun.com/document_detail/478167.html)).
//
// - The response is only an example. Depending on the [workflow template configuration](https://help.aliyun.com/document_detail/466304.html), the categories and content of the retrieved file metadata may differ from the example. If you have any questions, join the DingTalk group for feedback. For the DingTalk group ID, refer to [Contact us](https://help.aliyun.com/document_detail/84454.html).
//
// @param tmpReq - BatchGetFileMetaRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BatchGetFileMetaResponse
func (client *Client) BatchGetFileMetaWithOptions(tmpReq *BatchGetFileMetaRequest, runtime *dara.RuntimeOptions) (_result *BatchGetFileMetaResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &BatchGetFileMetaShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.URIs) {
		request.URIsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.URIs, dara.String("URIs"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.WithFields) {
		request.WithFieldsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.WithFields, dara.String("WithFields"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.DatasetName) {
		query["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.URIsShrink) {
		query["URIs"] = request.URIsShrink
	}

	if !dara.IsNil(request.WithFieldsShrink) {
		query["WithFields"] = request.WithFieldsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("BatchGetFileMeta"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &BatchGetFileMetaResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the metadata of multiple indexed files in a dataset.
//
// Description:
//
// - **Before calling this operation, make sure that you fully understand the billing method and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// - Before calling this operation, make sure that you have indexed the files into a dataset by using the binding method ([CreateBinding](https://help.aliyun.com/document_detail/478202.html)) or the active indexing method ([IndexFileMeta](https://help.aliyun.com/document_detail/478166.html) or [BatchIndexFileMeta](https://help.aliyun.com/document_detail/478167.html)).
//
// - The response is only an example. Depending on the [workflow template configuration](https://help.aliyun.com/document_detail/466304.html), the categories and content of the retrieved file metadata may differ from the example. If you have any questions, join the DingTalk group for feedback. For the DingTalk group ID, refer to [Contact us](https://help.aliyun.com/document_detail/84454.html).
//
// @param request - BatchGetFileMetaRequest
//
// @return BatchGetFileMetaResponse
func (client *Client) BatchGetFileMeta(request *BatchGetFileMetaRequest) (_result *BatchGetFileMetaResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &BatchGetFileMetaResponse{}
	_body, _err := client.BatchGetFileMetaWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// This operation performs a batch index of object metadata by processing input files for tasks such as label detection, face detection, and location detection. The object metadata is then indexed into a dataset to support various data retrieval methods.
//
// Description:
//
// - **Before you use this API, review the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// - For a list of supported data processing tasks, see [Define a workflow](https://help.aliyun.com/document_detail/466304.html).
//
// - The files to be indexed are subject to limits on their total number and size. For more information about dataset limits, see [Limits](https://help.aliyun.com/document_detail/475569.html). For information about how to create a dataset, see the parameter descriptions.
//
// - For information about the regions that support file indexing, see the dataset and index information in [Limits](https://help.aliyun.com/document_detail/475569.html).
//
// @param tmpReq - BatchIndexFileMetaRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BatchIndexFileMetaResponse
func (client *Client) BatchIndexFileMetaWithOptions(tmpReq *BatchIndexFileMetaRequest, runtime *dara.RuntimeOptions) (_result *BatchIndexFileMetaResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &BatchIndexFileMetaShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Files) {
		request.FilesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Files, dara.String("Files"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Notification) {
		request.NotificationShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Notification, dara.String("Notification"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.DatasetName) {
		query["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.FilesShrink) {
		query["Files"] = request.FilesShrink
	}

	if !dara.IsNil(request.NotificationShrink) {
		query["Notification"] = request.NotificationShrink
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("BatchIndexFileMeta"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &BatchIndexFileMetaResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// This operation performs a batch index of object metadata by processing input files for tasks such as label detection, face detection, and location detection. The object metadata is then indexed into a dataset to support various data retrieval methods.
//
// Description:
//
// - **Before you use this API, review the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// - For a list of supported data processing tasks, see [Define a workflow](https://help.aliyun.com/document_detail/466304.html).
//
// - The files to be indexed are subject to limits on their total number and size. For more information about dataset limits, see [Limits](https://help.aliyun.com/document_detail/475569.html). For information about how to create a dataset, see the parameter descriptions.
//
// - For information about the regions that support file indexing, see the dataset and index information in [Limits](https://help.aliyun.com/document_detail/475569.html).
//
// @param request - BatchIndexFileMetaRequest
//
// @return BatchIndexFileMetaResponse
func (client *Client) BatchIndexFileMeta(request *BatchIndexFileMetaRequest) (_result *BatchIndexFileMetaResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &BatchIndexFileMetaResponse{}
	_body, _err := client.BatchIndexFileMetaWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates some metadata items of files indexed into a dataset.
//
// Description:
//
//	  Before you call this operation, make sure that you are familiar with the [billing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management (IMM).****
//
//		- You cannot call this operation to update all metadata. You can update only metadata fields such as CustomLabels, CustomId, and Figures. For more information, see the "Request parameters" section of this topic.
//
// @param tmpReq - BatchUpdateFileMetaRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BatchUpdateFileMetaResponse
func (client *Client) BatchUpdateFileMetaWithOptions(tmpReq *BatchUpdateFileMetaRequest, runtime *dara.RuntimeOptions) (_result *BatchUpdateFileMetaResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &BatchUpdateFileMetaShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Files) {
		request.FilesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Files, dara.String("Files"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.DatasetName) {
		query["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.FilesShrink) {
		query["Files"] = request.FilesShrink
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("BatchUpdateFileMeta"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &BatchUpdateFileMetaResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates some metadata items of files indexed into a dataset.
//
// Description:
//
//	  Before you call this operation, make sure that you are familiar with the [billing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management (IMM).****
//
//		- You cannot call this operation to update all metadata. You can update only metadata fields such as CustomLabels, CustomId, and Figures. For more information, see the "Request parameters" section of this topic.
//
// @param request - BatchUpdateFileMetaRequest
//
// @return BatchUpdateFileMetaResponse
func (client *Client) BatchUpdateFileMeta(request *BatchUpdateFileMetaRequest) (_result *BatchUpdateFileMetaResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &BatchUpdateFileMetaResponse{}
	_body, _err := client.BatchUpdateFileMetaWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Compares the similarity of the largest faces in two images. The largest face refers to the largest face frame in an image after face detection.
//
// Description:
//
//	  Before you call this operation, make sure that you are familiar with the [billing](https://help.aliyun.com/document_detail/88317.html) of Intelligent Media Management (IMM).****
//
//		- For the input image, only the face with the largest face frame in the image is used for face comparison. The face frame detection result is consistent with the responses of the [DetectImageFaces](https://help.aliyun.com/document_detail/478213.html) operation.
//
// @param tmpReq - CompareImageFacesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CompareImageFacesResponse
func (client *Client) CompareImageFacesWithOptions(tmpReq *CompareImageFacesRequest, runtime *dara.RuntimeOptions) (_result *CompareImageFacesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CompareImageFacesShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CredentialConfig) {
		request.CredentialConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CredentialConfig, dara.String("CredentialConfig"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Source) {
		request.SourceShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Source, dara.String("Source"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CredentialConfigShrink) {
		query["CredentialConfig"] = request.CredentialConfigShrink
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.SourceShrink) {
		query["Source"] = request.SourceShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CompareImageFaces"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CompareImageFacesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Compares the similarity of the largest faces in two images. The largest face refers to the largest face frame in an image after face detection.
//
// Description:
//
//	  Before you call this operation, make sure that you are familiar with the [billing](https://help.aliyun.com/document_detail/88317.html) of Intelligent Media Management (IMM).****
//
//		- For the input image, only the face with the largest face frame in the image is used for face comparison. The face frame detection result is consistent with the responses of the [DetectImageFaces](https://help.aliyun.com/document_detail/478213.html) operation.
//
// @param request - CompareImageFacesRequest
//
// @return CompareImageFacesResponse
func (client *Client) CompareImageFaces(request *CompareImageFacesRequest) (_result *CompareImageFacesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CompareImageFacesResponse{}
	_body, _err := client.CompareImageFacesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Generates question and answer content in conversations for the AI assistant and provides relevant answers based on context.
//
// Description:
//
// ### Precautions
//
// - Before calling this operation, make sure that you fully understand the billing methods and [pricing](https://www.alibabacloud.com/help/en/imm/product-overview/billable-items) of Intelligent Media Management.
//
// - Before calling this operation, make sure that you have indexed files into a dataset by using bindings ([CreateBinding](https://www.alibabacloud.com/help/en/imm/developer-reference/api-imm-2020-09-30-createbinding)) or active indexing ([IndexFileMeta](https://www.alibabacloud.com/help/en/imm/developer-reference/api-imm-2020-09-30-indexfilemeta) or [BatchIndexFileMeta](https://www.alibabacloud.com/help/en/imm/developer-reference/api-imm-2020-09-30-batchindexfilemeta)).
//
// - The returned results are for reference only. Depending on the [workflow template configurations](https://www.alibabacloud.com/help/en/imm/user-guide/workflow-templates-and-operators), the categories and content of the obtained file metadata may differ from the examples. If you have any questions, search for the DingTalk group ID 21714099 in DingTalk to join the group and provide feedback.
//
// ### Limits
//
// - The maximum length of the conversation history is 100 messages, including user and assistant messages.
//
// - The length of each message cannot exceed 1,000 Chinese characters.
//
// @param tmpReq - ContextualAnswerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ContextualAnswerResponse
func (client *Client) ContextualAnswerWithSSE(tmpReq *ContextualAnswerRequest, runtime *dara.RuntimeOptions, _yield chan *ContextualAnswerResponse, _yieldErr chan error) {
	defer close(_yield)
	client.contextualAnswerWithSSE_opYieldFunc(_yield, _yieldErr, tmpReq, runtime)
	return
}

// Summary:
//
// Generates question and answer content in conversations for the AI assistant and provides relevant answers based on context.
//
// Description:
//
// ### Precautions
//
// - Before calling this operation, make sure that you fully understand the billing methods and [pricing](https://www.alibabacloud.com/help/en/imm/product-overview/billable-items) of Intelligent Media Management.
//
// - Before calling this operation, make sure that you have indexed files into a dataset by using bindings ([CreateBinding](https://www.alibabacloud.com/help/en/imm/developer-reference/api-imm-2020-09-30-createbinding)) or active indexing ([IndexFileMeta](https://www.alibabacloud.com/help/en/imm/developer-reference/api-imm-2020-09-30-indexfilemeta) or [BatchIndexFileMeta](https://www.alibabacloud.com/help/en/imm/developer-reference/api-imm-2020-09-30-batchindexfilemeta)).
//
// - The returned results are for reference only. Depending on the [workflow template configurations](https://www.alibabacloud.com/help/en/imm/user-guide/workflow-templates-and-operators), the categories and content of the obtained file metadata may differ from the examples. If you have any questions, search for the DingTalk group ID 21714099 in DingTalk to join the group and provide feedback.
//
// ### Limits
//
// - The maximum length of the conversation history is 100 messages, including user and assistant messages.
//
// - The length of each message cannot exceed 1,000 Chinese characters.
//
// @param tmpReq - ContextualAnswerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ContextualAnswerResponse
func (client *Client) ContextualAnswerWithOptions(tmpReq *ContextualAnswerRequest, runtime *dara.RuntimeOptions) (_result *ContextualAnswerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ContextualAnswerShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Files) {
		request.FilesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Files, dara.String("Files"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Messages) {
		request.MessagesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Messages, dara.String("Messages"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.FilesShrink) {
		body["Files"] = request.FilesShrink
	}

	if !dara.IsNil(request.MessagesShrink) {
		body["Messages"] = request.MessagesShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ContextualAnswer"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ContextualAnswerResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Generates question and answer content in conversations for the AI assistant and provides relevant answers based on context.
//
// Description:
//
// ### Precautions
//
// - Before calling this operation, make sure that you fully understand the billing methods and [pricing](https://www.alibabacloud.com/help/en/imm/product-overview/billable-items) of Intelligent Media Management.
//
// - Before calling this operation, make sure that you have indexed files into a dataset by using bindings ([CreateBinding](https://www.alibabacloud.com/help/en/imm/developer-reference/api-imm-2020-09-30-createbinding)) or active indexing ([IndexFileMeta](https://www.alibabacloud.com/help/en/imm/developer-reference/api-imm-2020-09-30-indexfilemeta) or [BatchIndexFileMeta](https://www.alibabacloud.com/help/en/imm/developer-reference/api-imm-2020-09-30-batchindexfilemeta)).
//
// - The returned results are for reference only. Depending on the [workflow template configurations](https://www.alibabacloud.com/help/en/imm/user-guide/workflow-templates-and-operators), the categories and content of the obtained file metadata may differ from the examples. If you have any questions, search for the DingTalk group ID 21714099 in DingTalk to join the group and provide feedback.
//
// ### Limits
//
// - The maximum length of the conversation history is 100 messages, including user and assistant messages.
//
// - The length of each message cannot exceed 1,000 Chinese characters.
//
// @param request - ContextualAnswerRequest
//
// @return ContextualAnswerResponse
func (client *Client) ContextualAnswer(request *ContextualAnswerRequest) (_result *ContextualAnswerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ContextualAnswerResponse{}
	_body, _err := client.ContextualAnswerWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves semantically similar documents for multi-turn conversation scenarios by processing message inputs that include conversation history. By deeply analyzing context information, this operation ensures that retrieval results are highly relevant to the current conversation, applies to complex interaction environments, and provides consistent and efficient information retrieval for multi-turn conversations.
//
// Description:
//
// ### Precautions
//
// - Make sure that you fully understand the billing methods and [pricing](https://www.alibabacloud.com/help/en/imm/product-overview/billable-items) of Intelligent Media Management before you call this operation.
//
// - Before you call this operation, make sure that you have indexed files into a dataset by using the binding method ([CreateBinding](https://www.alibabacloud.com/help/en/imm/developer-reference/api-imm-2020-09-30-createbinding)) or the active indexing method ([IndexFileMeta](https://www.alibabacloud.com/help/en/imm/developer-reference/api-imm-2020-09-30-indexfilemeta) or [BatchIndexFileMeta](https://www.alibabacloud.com/help/en/imm/developer-reference/api-imm-2020-09-30-batchindexfilemeta)).
//
// - The return results are for reference only. Depending on the [workflow template configurations](https://www.alibabacloud.com/help/en/imm/user-guide/workflow-templates-and-operators), the categories and content of the obtained file metadata may differ from the examples. If you have any questions, search for the DingTalk group number 21714099 in DingTalk to join the group and provide feedback.
//
// ### Limits
//
// - The maximum length of the conversation history is 100, including user messages and assistant messages.
//
// - The length of each message cannot exceed 1,000 Chinese characters.
//
// @param tmpReq - ContextualRetrievalRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ContextualRetrievalResponse
func (client *Client) ContextualRetrievalWithOptions(tmpReq *ContextualRetrievalRequest, runtime *dara.RuntimeOptions) (_result *ContextualRetrievalResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ContextualRetrievalShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Messages) {
		request.MessagesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Messages, dara.String("Messages"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.SmartClusterIds) {
		request.SmartClusterIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.SmartClusterIds, dara.String("SmartClusterIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.DatasetName) {
		query["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.RecallOnly) {
		query["RecallOnly"] = request.RecallOnly
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.MessagesShrink) {
		body["Messages"] = request.MessagesShrink
	}

	if !dara.IsNil(request.SmartClusterIdsShrink) {
		body["SmartClusterIds"] = request.SmartClusterIdsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ContextualRetrieval"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ContextualRetrievalResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves semantically similar documents for multi-turn conversation scenarios by processing message inputs that include conversation history. By deeply analyzing context information, this operation ensures that retrieval results are highly relevant to the current conversation, applies to complex interaction environments, and provides consistent and efficient information retrieval for multi-turn conversations.
//
// Description:
//
// ### Precautions
//
// - Make sure that you fully understand the billing methods and [pricing](https://www.alibabacloud.com/help/en/imm/product-overview/billable-items) of Intelligent Media Management before you call this operation.
//
// - Before you call this operation, make sure that you have indexed files into a dataset by using the binding method ([CreateBinding](https://www.alibabacloud.com/help/en/imm/developer-reference/api-imm-2020-09-30-createbinding)) or the active indexing method ([IndexFileMeta](https://www.alibabacloud.com/help/en/imm/developer-reference/api-imm-2020-09-30-indexfilemeta) or [BatchIndexFileMeta](https://www.alibabacloud.com/help/en/imm/developer-reference/api-imm-2020-09-30-batchindexfilemeta)).
//
// - The return results are for reference only. Depending on the [workflow template configurations](https://www.alibabacloud.com/help/en/imm/user-guide/workflow-templates-and-operators), the categories and content of the obtained file metadata may differ from the examples. If you have any questions, search for the DingTalk group number 21714099 in DingTalk to join the group and provide feedback.
//
// ### Limits
//
// - The maximum length of the conversation history is 100, including user messages and assistant messages.
//
// - The length of each message cannot exceed 1,000 Chinese characters.
//
// @param request - ContextualRetrievalRequest
//
// @return ContextualRetrievalResponse
func (client *Client) ContextualRetrieval(request *ContextualRetrievalRequest) (_result *ContextualRetrievalResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ContextualRetrievalResponse{}
	_body, _err := client.ContextualRetrievalWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an archive preview and parsing task to retrieve the list of files in an archive without decompressing it.
//
// Description:
//
// > This API operation is in public preview. If you encounter any issues, join the DingTalk group for feedback. For the DingTalk group ID, refer to [Contact us](https://help.aliyun.com/document_detail/84454.html).
//
//   - **Before calling this API operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
//     Notice: Asynchronous tasks do not guarantee timeliness.
//
//   - File count limit: An archive can contain up to 80,000 files.
//
//   - File size limit: The maximum size is 200 GB for ZIP and RAR formats, and 50 GB for 7z format.
//
//   - This API operation is asynchronous. After a task starts, the task information is retained for only 7 days and cannot be retrieved after this period. Call the [GetTask](https://help.aliyun.com/document_detail/478241.html) or [ListTasks](https://help.aliyun.com/document_detail/478242.html) API operation to obtain the returned `TaskId` and view the task information. You can also configure the [Notification](https://help.aliyun.com/document_detail/2743997.html) parameter to receive task information through message notifications.
//
// @param tmpReq - CreateArchiveFileInspectionTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateArchiveFileInspectionTaskResponse
func (client *Client) CreateArchiveFileInspectionTaskWithOptions(tmpReq *CreateArchiveFileInspectionTaskRequest, runtime *dara.RuntimeOptions) (_result *CreateArchiveFileInspectionTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateArchiveFileInspectionTaskShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CredentialConfig) {
		request.CredentialConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CredentialConfig, dara.String("CredentialConfig"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Notification) {
		request.NotificationShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Notification, dara.String("Notification"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CredentialConfigShrink) {
		query["CredentialConfig"] = request.CredentialConfigShrink
	}

	if !dara.IsNil(request.NotificationShrink) {
		query["Notification"] = request.NotificationShrink
	}

	if !dara.IsNil(request.Password) {
		query["Password"] = request.Password
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.SourceURI) {
		query["SourceURI"] = request.SourceURI
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateArchiveFileInspectionTask"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateArchiveFileInspectionTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an archive preview and parsing task to retrieve the list of files in an archive without decompressing it.
//
// Description:
//
// > This API operation is in public preview. If you encounter any issues, join the DingTalk group for feedback. For the DingTalk group ID, refer to [Contact us](https://help.aliyun.com/document_detail/84454.html).
//
//   - **Before calling this API operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
//     Notice: Asynchronous tasks do not guarantee timeliness.
//
//   - File count limit: An archive can contain up to 80,000 files.
//
//   - File size limit: The maximum size is 200 GB for ZIP and RAR formats, and 50 GB for 7z format.
//
//   - This API operation is asynchronous. After a task starts, the task information is retained for only 7 days and cannot be retrieved after this period. Call the [GetTask](https://help.aliyun.com/document_detail/478241.html) or [ListTasks](https://help.aliyun.com/document_detail/478242.html) API operation to obtain the returned `TaskId` and view the task information. You can also configure the [Notification](https://help.aliyun.com/document_detail/2743997.html) parameter to receive task information through message notifications.
//
// @param request - CreateArchiveFileInspectionTaskRequest
//
// @return CreateArchiveFileInspectionTaskResponse
func (client *Client) CreateArchiveFileInspectionTask(request *CreateArchiveFileInspectionTaskRequest) (_result *CreateArchiveFileInspectionTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateArchiveFileInspectionTaskResponse{}
	_body, _err := client.CreateArchiveFileInspectionTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a batch task to perform specified operations, such as transcoding and format conversion, on multiple existing files in a storage service in batches.
//
// Description:
//
// Creates a batch task. If you need to process data by using the [OSS data processing method](https://help.aliyun.com/document_detail/99372.html), make sure that you have [bound an OSS bucket](https://help.aliyun.com/document_detail/478206.html).
//
// @param tmpReq - CreateBatchRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateBatchResponse
func (client *Client) CreateBatchWithOptions(tmpReq *CreateBatchRequest, runtime *dara.RuntimeOptions) (_result *CreateBatchResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateBatchShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Actions) {
		request.ActionsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Actions, dara.String("Actions"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Input) {
		request.InputShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Input, dara.String("Input"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Notification) {
		request.NotificationShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Notification, dara.String("Notification"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Tags) {
		request.TagsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Tags, dara.String("Tags"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ActionsShrink) {
		body["Actions"] = request.ActionsShrink
	}

	if !dara.IsNil(request.InputShrink) {
		body["Input"] = request.InputShrink
	}

	if !dara.IsNil(request.NotificationShrink) {
		body["Notification"] = request.NotificationShrink
	}

	if !dara.IsNil(request.ProjectName) {
		body["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.ServiceRole) {
		body["ServiceRole"] = request.ServiceRole
	}

	if !dara.IsNil(request.TagsShrink) {
		body["Tags"] = request.TagsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateBatch"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateBatchResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a batch task to perform specified operations, such as transcoding and format conversion, on multiple existing files in a storage service in batches.
//
// Description:
//
// Creates a batch task. If you need to process data by using the [OSS data processing method](https://help.aliyun.com/document_detail/99372.html), make sure that you have [bound an OSS bucket](https://help.aliyun.com/document_detail/478206.html).
//
// @param request - CreateBatchRequest
//
// @return CreateBatchResponse
func (client *Client) CreateBatch(request *CreateBatchRequest) (_result *CreateBatchResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateBatchResponse{}
	_body, _err := client.CreateBatchWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Attaches a dataset to an Object Storage Service (OSS) bucket for automatic synchronization and indexing of full and incremental files.
//
// Description:
//
// *Make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/2743997.html) of Intelligent Media Management (IMM) before you call this operation.**
//
//	Notice: Asynchronous tasks do not guarantee immediate completion.
//
// Before you create a binding relationship, make sure that you have created the corresponding project and dataset.
//
//   - [Create a project](https://help.aliyun.com/document_detail/478153.html)
//
//   - [Create a dataset](https://help.aliyun.com/document_detail/478160.html)
//
// > Data binding uses the [workflow template](https://help.aliyun.com/document_detail/466304.html) specified when the project or dataset is created to process files.
//
// After the binding relationship is created, IMM first performs a full scan on the existing data in the OSS bucket and extracts file metadata for indexing. After the full scan is complete, IMM continues to perform near real-time incremental tracking, extraction, and indexing for new files in the OSS bucket. After files are indexed in this way, you can use file query operations such as [SimpleQuery](https://help.aliyun.com/document_detail/478175.html) to query, manage, and collect statistics on the files.
//
// @param request - CreateBindingRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateBindingResponse
func (client *Client) CreateBindingWithOptions(request *CreateBindingRequest, runtime *dara.RuntimeOptions) (_result *CreateBindingResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DatasetName) {
		query["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.URI) {
		query["URI"] = request.URI
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateBinding"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateBindingResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Attaches a dataset to an Object Storage Service (OSS) bucket for automatic synchronization and indexing of full and incremental files.
//
// Description:
//
// *Make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/2743997.html) of Intelligent Media Management (IMM) before you call this operation.**
//
//	Notice: Asynchronous tasks do not guarantee immediate completion.
//
// Before you create a binding relationship, make sure that you have created the corresponding project and dataset.
//
//   - [Create a project](https://help.aliyun.com/document_detail/478153.html)
//
//   - [Create a dataset](https://help.aliyun.com/document_detail/478160.html)
//
// > Data binding uses the [workflow template](https://help.aliyun.com/document_detail/466304.html) specified when the project or dataset is created to process files.
//
// After the binding relationship is created, IMM first performs a full scan on the existing data in the OSS bucket and extracts file metadata for indexing. After the full scan is complete, IMM continues to perform near real-time incremental tracking, extraction, and indexing for new files in the OSS bucket. After files are indexed in this way, you can use file query operations such as [SimpleQuery](https://help.aliyun.com/document_detail/478175.html) to query, manage, and collect statistics on the files.
//
// @param request - CreateBindingRequest
//
// @return CreateBindingResponse
func (client *Client) CreateBinding(request *CreateBindingRequest) (_result *CreateBindingResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateBindingResponse{}
	_body, _err := client.CreateBindingWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Compresses point cloud data stored in Object Storage Service (OSS) to reduce network data transmission.
//
// Description:
//
// **Before you use this operation, make sure that you are familiar with the billing of Intelligent Media Management (IMM). For more information, see [Billing](https://help.aliyun.com/document_detail/477042.html).**
//
// <notice>Asynchronous tasks do not guarantee timeliness.</notice>
//
//   - File format limit: Only point cloud files in PCD format are supported.
//
//   - This is an asynchronous operation. After the task starts, task information is retained for only 7 days. After 7 days, the task information can no longer be retrieved. Call the [GetTask](https://help.aliyun.com/document_detail/478241.html) or [ListTasks](https://help.aliyun.com/document_detail/478242.html) operation to obtain the returned `TaskId` and view the task information. You can also configure the [Notification](https://help.aliyun.com/document_detail/2743997.html) parameter to receive task information through message notifications.
//
// @param tmpReq - CreateCompressPointCloudTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateCompressPointCloudTaskResponse
func (client *Client) CreateCompressPointCloudTaskWithOptions(tmpReq *CreateCompressPointCloudTaskRequest, runtime *dara.RuntimeOptions) (_result *CreateCompressPointCloudTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateCompressPointCloudTaskShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CredentialConfig) {
		request.CredentialConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CredentialConfig, dara.String("CredentialConfig"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.KdtreeOption) {
		request.KdtreeOptionShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.KdtreeOption, dara.String("KdtreeOption"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Notification) {
		request.NotificationShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Notification, dara.String("Notification"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.OctreeOption) {
		request.OctreeOptionShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.OctreeOption, dara.String("OctreeOption"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.PointCloudFields) {
		request.PointCloudFieldsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.PointCloudFields, dara.String("PointCloudFields"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Tags) {
		request.TagsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Tags, dara.String("Tags"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CompressMethod) {
		query["CompressMethod"] = request.CompressMethod
	}

	if !dara.IsNil(request.CredentialConfigShrink) {
		query["CredentialConfig"] = request.CredentialConfigShrink
	}

	if !dara.IsNil(request.KdtreeOptionShrink) {
		query["KdtreeOption"] = request.KdtreeOptionShrink
	}

	if !dara.IsNil(request.NotificationShrink) {
		query["Notification"] = request.NotificationShrink
	}

	if !dara.IsNil(request.OctreeOptionShrink) {
		query["OctreeOption"] = request.OctreeOptionShrink
	}

	if !dara.IsNil(request.PointCloudFieldsShrink) {
		query["PointCloudFields"] = request.PointCloudFieldsShrink
	}

	if !dara.IsNil(request.PointCloudFileFormat) {
		query["PointCloudFileFormat"] = request.PointCloudFileFormat
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.SourceURI) {
		query["SourceURI"] = request.SourceURI
	}

	if !dara.IsNil(request.TagsShrink) {
		query["Tags"] = request.TagsShrink
	}

	if !dara.IsNil(request.TargetURI) {
		query["TargetURI"] = request.TargetURI
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateCompressPointCloudTask"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateCompressPointCloudTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Compresses point cloud data stored in Object Storage Service (OSS) to reduce network data transmission.
//
// Description:
//
// **Before you use this operation, make sure that you are familiar with the billing of Intelligent Media Management (IMM). For more information, see [Billing](https://help.aliyun.com/document_detail/477042.html).**
//
// <notice>Asynchronous tasks do not guarantee timeliness.</notice>
//
//   - File format limit: Only point cloud files in PCD format are supported.
//
//   - This is an asynchronous operation. After the task starts, task information is retained for only 7 days. After 7 days, the task information can no longer be retrieved. Call the [GetTask](https://help.aliyun.com/document_detail/478241.html) or [ListTasks](https://help.aliyun.com/document_detail/478242.html) operation to obtain the returned `TaskId` and view the task information. You can also configure the [Notification](https://help.aliyun.com/document_detail/2743997.html) parameter to receive task information through message notifications.
//
// @param request - CreateCompressPointCloudTaskRequest
//
// @return CreateCompressPointCloudTaskResponse
func (client *Client) CreateCompressPointCloudTask(request *CreateCompressPointCloudTaskRequest) (_result *CreateCompressPointCloudTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateCompressPointCloudTaskResponse{}
	_body, _err := client.CreateCompressPointCloudTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a story using selected images and videos.
//
// Description:
//
// - **Before calling this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// - Before calling this operation, make sure that you have indexed files into a dataset by creating a binding ([CreateBinding](https://help.aliyun.com/document_detail/478202.html)) or actively indexing files ([IndexFileMeta](https://help.aliyun.com/document_detail/478166.html) or [BatchIndexFileMeta](https://help.aliyun.com/document_detail/478167.html)).
//
// @param tmpReq - CreateCustomizedStoryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateCustomizedStoryResponse
func (client *Client) CreateCustomizedStoryWithOptions(tmpReq *CreateCustomizedStoryRequest, runtime *dara.RuntimeOptions) (_result *CreateCustomizedStoryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateCustomizedStoryShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Cover) {
		request.CoverShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Cover, dara.String("Cover"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.CustomLabels) {
		request.CustomLabelsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CustomLabels, dara.String("CustomLabels"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Files) {
		request.FilesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Files, dara.String("Files"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CoverShrink) {
		body["Cover"] = request.CoverShrink
	}

	if !dara.IsNil(request.CustomLabelsShrink) {
		body["CustomLabels"] = request.CustomLabelsShrink
	}

	if !dara.IsNil(request.DatasetName) {
		body["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.FilesShrink) {
		body["Files"] = request.FilesShrink
	}

	if !dara.IsNil(request.ProjectName) {
		body["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.StoryName) {
		body["StoryName"] = request.StoryName
	}

	if !dara.IsNil(request.StorySubType) {
		body["StorySubType"] = request.StorySubType
	}

	if !dara.IsNil(request.StoryType) {
		body["StoryType"] = request.StoryType
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateCustomizedStory"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateCustomizedStoryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a story using selected images and videos.
//
// Description:
//
// - **Before calling this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// - Before calling this operation, make sure that you have indexed files into a dataset by creating a binding ([CreateBinding](https://help.aliyun.com/document_detail/478202.html)) or actively indexing files ([IndexFileMeta](https://help.aliyun.com/document_detail/478166.html) or [BatchIndexFileMeta](https://help.aliyun.com/document_detail/478167.html)).
//
// @param request - CreateCustomizedStoryRequest
//
// @return CreateCustomizedStoryResponse
func (client *Client) CreateCustomizedStory(request *CreateCustomizedStoryRequest) (_result *CreateCustomizedStoryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateCustomizedStoryResponse{}
	_body, _err := client.CreateCustomizedStoryWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a dataset.
//
// Description:
//
// - **Before calling this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management**.
//
// - The dataset name must be unique within a project.
//
// - The number of datasets that you can create is limited. You can call the [GetProjcet](https://help.aliyun.com/document_detail/478155.html) operation to query the limit.
//
// - After creating a dataset, you can call the [IndexFileMeta](https://help.aliyun.com/document_detail/478166.html) operation to create file metadata indexes for diversified [data retrieval and statistics](https://help.aliyun.com/document_detail/478175.html) and intelligent management.
//
// @param tmpReq - CreateDatasetRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDatasetResponse
func (client *Client) CreateDatasetWithOptions(tmpReq *CreateDatasetRequest, runtime *dara.RuntimeOptions) (_result *CreateDatasetResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateDatasetShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.WorkflowParameters) {
		request.WorkflowParametersShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.WorkflowParameters, dara.String("WorkflowParameters"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.DatasetMaxBindCount) {
		query["DatasetMaxBindCount"] = request.DatasetMaxBindCount
	}

	if !dara.IsNil(request.DatasetMaxEntityCount) {
		query["DatasetMaxEntityCount"] = request.DatasetMaxEntityCount
	}

	if !dara.IsNil(request.DatasetMaxFileCount) {
		query["DatasetMaxFileCount"] = request.DatasetMaxFileCount
	}

	if !dara.IsNil(request.DatasetMaxRelationCount) {
		query["DatasetMaxRelationCount"] = request.DatasetMaxRelationCount
	}

	if !dara.IsNil(request.DatasetMaxTotalFileSize) {
		query["DatasetMaxTotalFileSize"] = request.DatasetMaxTotalFileSize
	}

	if !dara.IsNil(request.DatasetName) {
		query["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	if !dara.IsNil(request.WorkflowParametersShrink) {
		query["WorkflowParameters"] = request.WorkflowParametersShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDataset"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDatasetResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a dataset.
//
// Description:
//
// - **Before calling this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management**.
//
// - The dataset name must be unique within a project.
//
// - The number of datasets that you can create is limited. You can call the [GetProjcet](https://help.aliyun.com/document_detail/478155.html) operation to query the limit.
//
// - After creating a dataset, you can call the [IndexFileMeta](https://help.aliyun.com/document_detail/478166.html) operation to create file metadata indexes for diversified [data retrieval and statistics](https://help.aliyun.com/document_detail/478175.html) and intelligent management.
//
// @param request - CreateDatasetRequest
//
// @return CreateDatasetResponse
func (client *Client) CreateDataset(request *CreateDatasetRequest) (_result *CreateDatasetResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateDatasetResponse{}
	_body, _err := client.CreateDatasetWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Extracts a blind watermark.
//
// Description:
//
// - Before you call this operation, make sure that you fully understand the billing methods and pricing of Intelligent Media Management.
//
//	Notice: Asynchronous tasks do not guarantee real-time processing.
//
// - Make sure that you have created a project in Intelligent Media Management. For more information, see [Create a project](https://help.aliyun.com/document_detail/478153.html).
//
// - Make sure that the region and project used for extracting the blind watermark are the same as those used for adding the blind watermark ([EncodeBlindWatermark](https://help.aliyun.com/document_detail/2743655.html)). Otherwise, the extraction fails.
//
// - You can still extract the watermark content from an image with a blind watermark even if the image has undergone certain attacks, such as compression, scaling, cropping, and color transformation.
//
// - This operation is compatible with the legacy blind watermark feature. Some operation parameters are from the legacy DecodeBlindWatermark operation.
//
// - This operation is asynchronous. After a task starts, the task information is retained for only 7 days. You cannot retrieve the information after 7 days. Call the [GetTask](https://help.aliyun.com/document_detail/478241.html) or [ListTasks](https://help.aliyun.com/document_detail/478242.html) operation to obtain the returned TaskId and view the task information. You can also configure the [Notification](https://help.aliyun.com/document_detail/2743997.html) parameter to receive task information through message notifications.
//
// @param tmpReq - CreateDecodeBlindWatermarkTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDecodeBlindWatermarkTaskResponse
func (client *Client) CreateDecodeBlindWatermarkTaskWithOptions(tmpReq *CreateDecodeBlindWatermarkTaskRequest, runtime *dara.RuntimeOptions) (_result *CreateDecodeBlindWatermarkTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateDecodeBlindWatermarkTaskShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Notification) {
		request.NotificationShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Notification, dara.String("Notification"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.ImageQuality) {
		query["ImageQuality"] = request.ImageQuality
	}

	if !dara.IsNil(request.Model) {
		query["Model"] = request.Model
	}

	if !dara.IsNil(request.NotificationShrink) {
		query["Notification"] = request.NotificationShrink
	}

	if !dara.IsNil(request.OriginalImageURI) {
		query["OriginalImageURI"] = request.OriginalImageURI
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.SourceURI) {
		query["SourceURI"] = request.SourceURI
	}

	if !dara.IsNil(request.StrengthLevel) {
		query["StrengthLevel"] = request.StrengthLevel
	}

	if !dara.IsNil(request.TargetURI) {
		query["TargetURI"] = request.TargetURI
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	if !dara.IsNil(request.WatermarkType) {
		query["WatermarkType"] = request.WatermarkType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDecodeBlindWatermarkTask"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDecodeBlindWatermarkTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Extracts a blind watermark.
//
// Description:
//
// - Before you call this operation, make sure that you fully understand the billing methods and pricing of Intelligent Media Management.
//
//	Notice: Asynchronous tasks do not guarantee real-time processing.
//
// - Make sure that you have created a project in Intelligent Media Management. For more information, see [Create a project](https://help.aliyun.com/document_detail/478153.html).
//
// - Make sure that the region and project used for extracting the blind watermark are the same as those used for adding the blind watermark ([EncodeBlindWatermark](https://help.aliyun.com/document_detail/2743655.html)). Otherwise, the extraction fails.
//
// - You can still extract the watermark content from an image with a blind watermark even if the image has undergone certain attacks, such as compression, scaling, cropping, and color transformation.
//
// - This operation is compatible with the legacy blind watermark feature. Some operation parameters are from the legacy DecodeBlindWatermark operation.
//
// - This operation is asynchronous. After a task starts, the task information is retained for only 7 days. You cannot retrieve the information after 7 days. Call the [GetTask](https://help.aliyun.com/document_detail/478241.html) or [ListTasks](https://help.aliyun.com/document_detail/478242.html) operation to obtain the returned TaskId and view the task information. You can also configure the [Notification](https://help.aliyun.com/document_detail/2743997.html) parameter to receive task information through message notifications.
//
// @param request - CreateDecodeBlindWatermarkTaskRequest
//
// @return CreateDecodeBlindWatermarkTaskResponse
func (client *Client) CreateDecodeBlindWatermarkTask(request *CreateDecodeBlindWatermarkTaskRequest) (_result *CreateDecodeBlindWatermarkTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateDecodeBlindWatermarkTaskResponse{}
	_body, _err := client.CreateDecodeBlindWatermarkTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Searches a media set for the top N images that are most similar to a specified image or face ID, and returns the corresponding face IDs and bounding boxes. The results are sorted in descending order of similarity.
//
// Description:
//
// - **Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
//	Notice: Asynchronous tasks do not guarantee immediate completion.
//
// - For each input image, only the face with the largest bounding box is selected for the face search.
//
// - This operation is asynchronous. After a task starts, the task information is retained for only 7 days and cannot be retrieved after this period. Call the [GetTask](https://help.aliyun.com/document_detail/478241.html) or [ListTasks](https://help.aliyun.com/document_detail/478242.html) operation to obtain the returned `TaskId` and view the task information. You can also configure the [Notification](https://help.aliyun.com/document_detail/2743997.html) parameter to receive task information through message notifications.
//
// @param tmpReq - CreateFacesSearchingTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateFacesSearchingTaskResponse
func (client *Client) CreateFacesSearchingTaskWithOptions(tmpReq *CreateFacesSearchingTaskRequest, runtime *dara.RuntimeOptions) (_result *CreateFacesSearchingTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateFacesSearchingTaskShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Notification) {
		request.NotificationShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Notification, dara.String("Notification"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Sources) {
		request.SourcesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Sources, dara.String("Sources"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.DatasetName) {
		query["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.MaxResult) {
		query["MaxResult"] = request.MaxResult
	}

	if !dara.IsNil(request.NotificationShrink) {
		query["Notification"] = request.NotificationShrink
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.SourcesShrink) {
		query["Sources"] = request.SourcesShrink
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateFacesSearchingTask"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateFacesSearchingTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Searches a media set for the top N images that are most similar to a specified image or face ID, and returns the corresponding face IDs and bounding boxes. The results are sorted in descending order of similarity.
//
// Description:
//
// - **Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
//	Notice: Asynchronous tasks do not guarantee immediate completion.
//
// - For each input image, only the face with the largest bounding box is selected for the face search.
//
// - This operation is asynchronous. After a task starts, the task information is retained for only 7 days and cannot be retrieved after this period. Call the [GetTask](https://help.aliyun.com/document_detail/478241.html) or [ListTasks](https://help.aliyun.com/document_detail/478242.html) operation to obtain the returned `TaskId` and view the task information. You can also configure the [Notification](https://help.aliyun.com/document_detail/2743997.html) parameter to receive task information through message notifications.
//
// @param request - CreateFacesSearchingTaskRequest
//
// @return CreateFacesSearchingTaskResponse
func (client *Client) CreateFacesSearchingTask(request *CreateFacesSearchingTaskRequest) (_result *CreateFacesSearchingTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateFacesSearchingTaskResponse{}
	_body, _err := client.CreateFacesSearchingTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a figure clustering task. This task uses an intelligent algorithm to group the faces of different people in images that are indexed in a dataset.
//
// Description:
//
// - **Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
//	Notice: The completion time of asynchronous tasks is not guaranteed.
//
// - Before you call this operation, make sure that you have indexed files to a dataset ([CreateDataset](~~CreateDataset~~)) by attaching them ([CreateBinding](~~CreateBinding~~)) or by indexing them ([IndexFileMeta](~~IndexFileMeta~~) or [BatchIndexFileMeta](~~BatchIndexFileMeta~~)).
//
// - Each time you call this operation, files in the dataset ([CreateDataset](~~CreateDataset~~)) are incrementally processed. You can periodically call this operation to process new files.
//
// - After the clustering is complete, you can call the [GetFigureCluster](~~GetFigureCluster~~) or [BatchGetFigureCluster](~~BatchGetFigureCluster~~) operation to retrieve information about specific groups. You can also call [QueryFigureClusters](~~QueryFigureClusters~~) to query and list the groups in the dataset.
//
// - Deleting files from a dataset changes the face clustering results. When all images that contain the faces in a cluster are deleted, the cluster is also deleted.
//
// - This is an asynchronous operation. After a task starts, its information is saved for only 7 days. You cannot retrieve the task information after this period. You can call the [GetTask](~~GetTask~~) or [ListTasks](~~ListTasks~~) operation to view the task information. Alternatively, you can set the [Notification](https://help.aliyun.com/document_detail/2743997.html) parameter to receive task information from asynchronous notification messages.
//
// @param tmpReq - CreateFigureClusteringTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateFigureClusteringTaskResponse
func (client *Client) CreateFigureClusteringTaskWithOptions(tmpReq *CreateFigureClusteringTaskRequest, runtime *dara.RuntimeOptions) (_result *CreateFigureClusteringTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateFigureClusteringTaskShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Notification) {
		request.NotificationShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Notification, dara.String("Notification"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Tags) {
		request.TagsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Tags, dara.String("Tags"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.DatasetName) {
		query["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.NotificationShrink) {
		query["Notification"] = request.NotificationShrink
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.TagsShrink) {
		query["Tags"] = request.TagsShrink
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateFigureClusteringTask"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateFigureClusteringTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a figure clustering task. This task uses an intelligent algorithm to group the faces of different people in images that are indexed in a dataset.
//
// Description:
//
// - **Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
//	Notice: The completion time of asynchronous tasks is not guaranteed.
//
// - Before you call this operation, make sure that you have indexed files to a dataset ([CreateDataset](~~CreateDataset~~)) by attaching them ([CreateBinding](~~CreateBinding~~)) or by indexing them ([IndexFileMeta](~~IndexFileMeta~~) or [BatchIndexFileMeta](~~BatchIndexFileMeta~~)).
//
// - Each time you call this operation, files in the dataset ([CreateDataset](~~CreateDataset~~)) are incrementally processed. You can periodically call this operation to process new files.
//
// - After the clustering is complete, you can call the [GetFigureCluster](~~GetFigureCluster~~) or [BatchGetFigureCluster](~~BatchGetFigureCluster~~) operation to retrieve information about specific groups. You can also call [QueryFigureClusters](~~QueryFigureClusters~~) to query and list the groups in the dataset.
//
// - Deleting files from a dataset changes the face clustering results. When all images that contain the faces in a cluster are deleted, the cluster is also deleted.
//
// - This is an asynchronous operation. After a task starts, its information is saved for only 7 days. You cannot retrieve the task information after this period. You can call the [GetTask](~~GetTask~~) or [ListTasks](~~ListTasks~~) operation to view the task information. Alternatively, you can set the [Notification](https://help.aliyun.com/document_detail/2743997.html) parameter to receive task information from asynchronous notification messages.
//
// @param request - CreateFigureClusteringTaskRequest
//
// @return CreateFigureClusteringTaskResponse
func (client *Client) CreateFigureClusteringTask(request *CreateFigureClusteringTaskRequest) (_result *CreateFigureClusteringTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateFigureClusteringTaskResponse{}
	_body, _err := client.CreateFigureClusteringTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Merges two or more figure clustering groups into a single figure clustering group.
//
// Description:
//
// - **Before you call this operation, make sure that you understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// - Before you call this operation, make sure that you have clustered all faces in the dataset by calling the [CreateFigureClusteringTask](https://help.aliyun.com/document_detail/478180.html) operation.
//
// - Merging unrelated groups affects the feature values of the destination group. This may cause inaccurate grouping of incremental data when you create a figure clustering task.
//
// - This operation is asynchronous. Task information is retained for only 7 days. During this period, you can query task information by calling the [GetTask](https://help.aliyun.com/document_detail/478241.html) or [ListTasks](https://help.aliyun.com/document_detail/478242.html) operation with the returned `TaskId`. You can also set the [Notification](https://help.aliyun.com/document_detail/2743997.html) parameter to receive asynchronous notification messages about the task.
//
// @param tmpReq - CreateFigureClustersMergingTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateFigureClustersMergingTaskResponse
func (client *Client) CreateFigureClustersMergingTaskWithOptions(tmpReq *CreateFigureClustersMergingTaskRequest, runtime *dara.RuntimeOptions) (_result *CreateFigureClustersMergingTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateFigureClustersMergingTaskShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Froms) {
		request.FromsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Froms, dara.String("Froms"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Notification) {
		request.NotificationShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Notification, dara.String("Notification"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Tags) {
		request.TagsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Tags, dara.String("Tags"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.DatasetName) {
		query["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.From) {
		query["From"] = request.From
	}

	if !dara.IsNil(request.FromsShrink) {
		query["Froms"] = request.FromsShrink
	}

	if !dara.IsNil(request.NotificationShrink) {
		query["Notification"] = request.NotificationShrink
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.TagsShrink) {
		query["Tags"] = request.TagsShrink
	}

	if !dara.IsNil(request.To) {
		query["To"] = request.To
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateFigureClustersMergingTask"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateFigureClustersMergingTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Merges two or more figure clustering groups into a single figure clustering group.
//
// Description:
//
// - **Before you call this operation, make sure that you understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// - Before you call this operation, make sure that you have clustered all faces in the dataset by calling the [CreateFigureClusteringTask](https://help.aliyun.com/document_detail/478180.html) operation.
//
// - Merging unrelated groups affects the feature values of the destination group. This may cause inaccurate grouping of incremental data when you create a figure clustering task.
//
// - This operation is asynchronous. Task information is retained for only 7 days. During this period, you can query task information by calling the [GetTask](https://help.aliyun.com/document_detail/478241.html) or [ListTasks](https://help.aliyun.com/document_detail/478242.html) operation with the returned `TaskId`. You can also set the [Notification](https://help.aliyun.com/document_detail/2743997.html) parameter to receive asynchronous notification messages about the task.
//
// @param request - CreateFigureClustersMergingTaskRequest
//
// @return CreateFigureClustersMergingTaskResponse
func (client *Client) CreateFigureClustersMergingTask(request *CreateFigureClustersMergingTaskRequest) (_result *CreateFigureClustersMergingTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateFigureClustersMergingTaskResponse{}
	_body, _err := client.CreateFigureClustersMergingTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// # Package Download API
//
// Description:
//
// > This API is in public preview. If you have any questions, join our DingTalk group to provide feedback. For the group number, see [Contact us](https://help.aliyun.com/document_detail/84454.html).
//
// > This API currently supports packaging but not compression. The compression feature will be added later.
//
// - **Before using this API, make sure you understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management (IMM)**.
//
//	Notice: The completion time of asynchronous tasks is not guaranteed.
//
// - File count limit: You can package up to 80,000 files.
//
// - File size limit: The total size of all files before packaging must not exceed 200 GB.
//
// - This feature supports files of the Standard storage class on OSS. To package files of other storage classes, first [convert their storage class](https://help.aliyun.com/document_detail/90090.html).
//
// - This is an asynchronous API. After a task starts, its information is stored for 7 days. After 7 days, the information can no longer be retrieved. To view task information, call the [GetTask](https://help.aliyun.com/document_detail/478241.html) or [ListTasks](https://help.aliyun.com/document_detail/478242.html) operation with the returned `TaskId`. You can also set the [Notification](https://help.aliyun.com/document_detail/2743997.html) parameter to receive task information through asynchronous notification messages.
//
// @param tmpReq - CreateFileCompressionTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateFileCompressionTaskResponse
func (client *Client) CreateFileCompressionTaskWithOptions(tmpReq *CreateFileCompressionTaskRequest, runtime *dara.RuntimeOptions) (_result *CreateFileCompressionTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateFileCompressionTaskShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CredentialConfig) {
		request.CredentialConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CredentialConfig, dara.String("CredentialConfig"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Notification) {
		request.NotificationShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Notification, dara.String("Notification"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Sources) {
		request.SourcesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Sources, dara.String("Sources"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CompressedFormat) {
		query["CompressedFormat"] = request.CompressedFormat
	}

	if !dara.IsNil(request.CredentialConfigShrink) {
		query["CredentialConfig"] = request.CredentialConfigShrink
	}

	if !dara.IsNil(request.NotificationShrink) {
		query["Notification"] = request.NotificationShrink
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.SourceManifestURI) {
		query["SourceManifestURI"] = request.SourceManifestURI
	}

	if !dara.IsNil(request.SourcesShrink) {
		query["Sources"] = request.SourcesShrink
	}

	if !dara.IsNil(request.TargetURI) {
		query["TargetURI"] = request.TargetURI
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateFileCompressionTask"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateFileCompressionTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// # Package Download API
//
// Description:
//
// > This API is in public preview. If you have any questions, join our DingTalk group to provide feedback. For the group number, see [Contact us](https://help.aliyun.com/document_detail/84454.html).
//
// > This API currently supports packaging but not compression. The compression feature will be added later.
//
// - **Before using this API, make sure you understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management (IMM)**.
//
//	Notice: The completion time of asynchronous tasks is not guaranteed.
//
// - File count limit: You can package up to 80,000 files.
//
// - File size limit: The total size of all files before packaging must not exceed 200 GB.
//
// - This feature supports files of the Standard storage class on OSS. To package files of other storage classes, first [convert their storage class](https://help.aliyun.com/document_detail/90090.html).
//
// - This is an asynchronous API. After a task starts, its information is stored for 7 days. After 7 days, the information can no longer be retrieved. To view task information, call the [GetTask](https://help.aliyun.com/document_detail/478241.html) or [ListTasks](https://help.aliyun.com/document_detail/478242.html) operation with the returned `TaskId`. You can also set the [Notification](https://help.aliyun.com/document_detail/2743997.html) parameter to receive task information through asynchronous notification messages.
//
// @param request - CreateFileCompressionTaskRequest
//
// @return CreateFileCompressionTaskResponse
func (client *Client) CreateFileCompressionTask(request *CreateFileCompressionTaskRequest) (_result *CreateFileCompressionTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateFileCompressionTaskResponse{}
	_body, _err := client.CreateFileCompressionTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a file extraction task to decompress specified files from an archive to a specific location, or decompress the entire archive. Supported compression formats include ZIP, RAR, and 7z.
//
// Description:
//
// > This API operation is in public preview. If you encounter any issues, join the DingTalk group for feedback. For the DingTalk group ID, refer to [Contact us](https://help.aliyun.com/document_detail/84454.html).
//
//   - **Before you call this API operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// <notice>Asynchronous tasks do not guarantee timeliness.</notice>
//
//   - File count limit: An archive can contain up to 80,000 files.
//
//   - File size limit: ZIP and RAR formats support up to 200 GB, and the 7z format supports up to 50 GB.
//
//   - File extraction tasks use streaming decompression, decompressing and outputting files simultaneously during processing. If file corruption occurs during decompression, causing the decompression operation to abort, the already decompressed files are not deleted.
//
//   - This API operation is asynchronous. After a task starts, task information is retained for only 7 days. You cannot retrieve the information after 7 days. Call the [GetTask](https://help.aliyun.com/document_detail/478241.html) or [ListTasks](https://help.aliyun.com/document_detail/478242.html) API operation to obtain the returned `TaskId` and view the task information. You can also configure the [Notification](https://help.aliyun.com/document_detail/2743997.html) parameter to receive task information through message notifications.
//
// @param tmpReq - CreateFileUncompressionTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateFileUncompressionTaskResponse
func (client *Client) CreateFileUncompressionTaskWithOptions(tmpReq *CreateFileUncompressionTaskRequest, runtime *dara.RuntimeOptions) (_result *CreateFileUncompressionTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateFileUncompressionTaskShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CredentialConfig) {
		request.CredentialConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CredentialConfig, dara.String("CredentialConfig"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Notification) {
		request.NotificationShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Notification, dara.String("Notification"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.SelectedFiles) {
		request.SelectedFilesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.SelectedFiles, dara.String("SelectedFiles"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CredentialConfigShrink) {
		query["CredentialConfig"] = request.CredentialConfigShrink
	}

	if !dara.IsNil(request.NotificationShrink) {
		query["Notification"] = request.NotificationShrink
	}

	if !dara.IsNil(request.Password) {
		query["Password"] = request.Password
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.SelectedFilesShrink) {
		query["SelectedFiles"] = request.SelectedFilesShrink
	}

	if !dara.IsNil(request.SourceURI) {
		query["SourceURI"] = request.SourceURI
	}

	if !dara.IsNil(request.TargetURI) {
		query["TargetURI"] = request.TargetURI
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateFileUncompressionTask"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateFileUncompressionTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a file extraction task to decompress specified files from an archive to a specific location, or decompress the entire archive. Supported compression formats include ZIP, RAR, and 7z.
//
// Description:
//
// > This API operation is in public preview. If you encounter any issues, join the DingTalk group for feedback. For the DingTalk group ID, refer to [Contact us](https://help.aliyun.com/document_detail/84454.html).
//
//   - **Before you call this API operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// <notice>Asynchronous tasks do not guarantee timeliness.</notice>
//
//   - File count limit: An archive can contain up to 80,000 files.
//
//   - File size limit: ZIP and RAR formats support up to 200 GB, and the 7z format supports up to 50 GB.
//
//   - File extraction tasks use streaming decompression, decompressing and outputting files simultaneously during processing. If file corruption occurs during decompression, causing the decompression operation to abort, the already decompressed files are not deleted.
//
//   - This API operation is asynchronous. After a task starts, task information is retained for only 7 days. You cannot retrieve the information after 7 days. Call the [GetTask](https://help.aliyun.com/document_detail/478241.html) or [ListTasks](https://help.aliyun.com/document_detail/478242.html) API operation to obtain the returned `TaskId` and view the task information. You can also configure the [Notification](https://help.aliyun.com/document_detail/2743997.html) parameter to receive task information through message notifications.
//
// @param request - CreateFileUncompressionTaskRequest
//
// @return CreateFileUncompressionTaskResponse
func (client *Client) CreateFileUncompressionTask(request *CreateFileUncompressionTaskRequest) (_result *CreateFileUncompressionTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateFileUncompressionTaskResponse{}
	_body, _err := client.CreateFileUncompressionTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a highlight task. This feature is in invitational preview.
//
// Description:
//
// - **Before you call this operation, make sure that you fully understand the billing methods and **[pricing](https://www.alibabacloud.com/help/en/imm/product-overview/billing-overview)*	- of Intelligent Media Management. You will be charged for highlight extraction and media processing.
//
// - Before you call this operation, make sure that an available project exists in the current region. For more information, see [Project management](https://www.alibabacloud.com/help/en/imm/developer-reference/api-imm-2020-09-30-createproject).
//
//	Notice: Asynchronous tasks do not guarantee immediate completion.
//
// @param tmpReq - CreateHighlightTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateHighlightTaskResponse
func (client *Client) CreateHighlightTaskWithOptions(tmpReq *CreateHighlightTaskRequest, runtime *dara.RuntimeOptions) (_result *CreateHighlightTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateHighlightTaskShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CredentialConfig) {
		request.CredentialConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CredentialConfig, dara.String("CredentialConfig"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Edit) {
		request.EditShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Edit, dara.String("Edit"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Highlight) {
		request.HighlightShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Highlight, dara.String("Highlight"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Notification) {
		request.NotificationShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Notification, dara.String("Notification"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Output) {
		request.OutputShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Output, dara.String("Output"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Sources) {
		request.SourcesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Sources, dara.String("Sources"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Tags) {
		request.TagsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Tags, dara.String("Tags"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CredentialConfigShrink) {
		body["CredentialConfig"] = request.CredentialConfigShrink
	}

	if !dara.IsNil(request.EditShrink) {
		body["Edit"] = request.EditShrink
	}

	if !dara.IsNil(request.HighlightShrink) {
		body["Highlight"] = request.HighlightShrink
	}

	if !dara.IsNil(request.Mode) {
		body["Mode"] = request.Mode
	}

	if !dara.IsNil(request.NotificationShrink) {
		body["Notification"] = request.NotificationShrink
	}

	if !dara.IsNil(request.OutputShrink) {
		body["Output"] = request.OutputShrink
	}

	if !dara.IsNil(request.SourcesShrink) {
		body["Sources"] = request.SourcesShrink
	}

	if !dara.IsNil(request.TagsShrink) {
		body["Tags"] = request.TagsShrink
	}

	if !dara.IsNil(request.Type) {
		body["Type"] = request.Type
	}

	if !dara.IsNil(request.UserData) {
		body["UserData"] = request.UserData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateHighlightTask"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateHighlightTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a highlight task. This feature is in invitational preview.
//
// Description:
//
// - **Before you call this operation, make sure that you fully understand the billing methods and **[pricing](https://www.alibabacloud.com/help/en/imm/product-overview/billing-overview)*	- of Intelligent Media Management. You will be charged for highlight extraction and media processing.
//
// - Before you call this operation, make sure that an available project exists in the current region. For more information, see [Project management](https://www.alibabacloud.com/help/en/imm/developer-reference/api-imm-2020-09-30-createproject).
//
//	Notice: Asynchronous tasks do not guarantee immediate completion.
//
// @param request - CreateHighlightTaskRequest
//
// @return CreateHighlightTaskResponse
func (client *Client) CreateHighlightTask(request *CreateHighlightTaskRequest) (_result *CreateHighlightTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateHighlightTaskResponse{}
	_body, _err := client.CreateHighlightTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Checks whether image content is compliant, including detection scenarios such as pornography, terrorism and political content, undesirable scenes, logos, and text and image violations.
//
// Description:
//
// **Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// <notice>Asynchronous tasks do not guarantee timeliness.</notice>
//
//   - Image requirements:
//
//   - Image URLs support the following protocols: HTTP and HTTPS.
//
//   - Images support the following formats: PNG, JPG, JPEG, BMP, GIF, and WEBP.
//
//   - The image size is limited to 20 MB (applicable to both synchronous and asynchronous calls). The height or width cannot exceed 30,000 pixels (px), and the total number of pixels cannot exceed 250 million (px). For GIF images, the total number of pixels cannot exceed 4,194,304 (px), and the height or width cannot exceed 30,000 pixels (px).
//
//   - The image download time is limited to 3 seconds. If the download time exceeds 3 seconds, a download timeout error is returned.
//
//   - We recommend that the image resolution be no less than 256 × 256 px. A low resolution may affect the recognition effect.
//
//   - The response time of the image detection API operation depends on the image download time. Make sure that the storage service where the detected images are stored is stable and reliable. We recommend that you use Alibaba Cloud OSS or CDN caching.
//
//   - This operation is asynchronous. After a task starts, the task information is retained for only 7 days. You cannot obtain the task information after 7 days. Call the [GetTask](https://help.aliyun.com/document_detail/478241.html) or [ListTasks](https://help.aliyun.com/document_detail/478242.html) operation to obtain the returned `TaskId` and view the task information. You can also set the [Notification](https://help.aliyun.com/document_detail/2743997.html) parameter to obtain the task information through message notifications.
//
// > Detection results are returned through asynchronous message notifications. Valid values of the Suggestion field in asynchronous message notifications:
//
// > - pass: The image passes the check. No non-compliant content is detected.
//
// > - block: Non-compliant content is detected. The Categories field indicates the non-compliant categories. For more information, see content moderation results.
//
// > - review: Manual review is required. After the manual review is completed, another asynchronous message notification is sent to inform you of the review result.>
//
// @param tmpReq - CreateImageModerationTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateImageModerationTaskResponse
func (client *Client) CreateImageModerationTaskWithOptions(tmpReq *CreateImageModerationTaskRequest, runtime *dara.RuntimeOptions) (_result *CreateImageModerationTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateImageModerationTaskShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CredentialConfig) {
		request.CredentialConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CredentialConfig, dara.String("CredentialConfig"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Notification) {
		request.NotificationShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Notification, dara.String("Notification"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Scenes) {
		request.ScenesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Scenes, dara.String("Scenes"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Tags) {
		request.TagsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Tags, dara.String("Tags"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CredentialConfigShrink) {
		query["CredentialConfig"] = request.CredentialConfigShrink
	}

	if !dara.IsNil(request.Interval) {
		query["Interval"] = request.Interval
	}

	if !dara.IsNil(request.MaxFrames) {
		query["MaxFrames"] = request.MaxFrames
	}

	if !dara.IsNil(request.NotificationShrink) {
		query["Notification"] = request.NotificationShrink
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.ScenesShrink) {
		query["Scenes"] = request.ScenesShrink
	}

	if !dara.IsNil(request.SourceURI) {
		query["SourceURI"] = request.SourceURI
	}

	if !dara.IsNil(request.TagsShrink) {
		query["Tags"] = request.TagsShrink
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateImageModerationTask"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateImageModerationTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Checks whether image content is compliant, including detection scenarios such as pornography, terrorism and political content, undesirable scenes, logos, and text and image violations.
//
// Description:
//
// **Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// <notice>Asynchronous tasks do not guarantee timeliness.</notice>
//
//   - Image requirements:
//
//   - Image URLs support the following protocols: HTTP and HTTPS.
//
//   - Images support the following formats: PNG, JPG, JPEG, BMP, GIF, and WEBP.
//
//   - The image size is limited to 20 MB (applicable to both synchronous and asynchronous calls). The height or width cannot exceed 30,000 pixels (px), and the total number of pixels cannot exceed 250 million (px). For GIF images, the total number of pixels cannot exceed 4,194,304 (px), and the height or width cannot exceed 30,000 pixels (px).
//
//   - The image download time is limited to 3 seconds. If the download time exceeds 3 seconds, a download timeout error is returned.
//
//   - We recommend that the image resolution be no less than 256 × 256 px. A low resolution may affect the recognition effect.
//
//   - The response time of the image detection API operation depends on the image download time. Make sure that the storage service where the detected images are stored is stable and reliable. We recommend that you use Alibaba Cloud OSS or CDN caching.
//
//   - This operation is asynchronous. After a task starts, the task information is retained for only 7 days. You cannot obtain the task information after 7 days. Call the [GetTask](https://help.aliyun.com/document_detail/478241.html) or [ListTasks](https://help.aliyun.com/document_detail/478242.html) operation to obtain the returned `TaskId` and view the task information. You can also set the [Notification](https://help.aliyun.com/document_detail/2743997.html) parameter to obtain the task information through message notifications.
//
// > Detection results are returned through asynchronous message notifications. Valid values of the Suggestion field in asynchronous message notifications:
//
// > - pass: The image passes the check. No non-compliant content is detected.
//
// > - block: Non-compliant content is detected. The Categories field indicates the non-compliant categories. For more information, see content moderation results.
//
// > - review: Manual review is required. After the manual review is completed, another asynchronous message notification is sent to inform you of the review result.>
//
// @param request - CreateImageModerationTaskRequest
//
// @return CreateImageModerationTaskResponse
func (client *Client) CreateImageModerationTask(request *CreateImageModerationTaskRequest) (_result *CreateImageModerationTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateImageModerationTaskResponse{}
	_body, _err := client.CreateImageModerationTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Stitches multiple images into a single image based on specified rules and saves the output to a specified OSS object.
//
// Description:
//
// - **Before you call this operation, make sure that you understand the billing methods and [pricing](https://help.aliyun.com/document_detail/88317.html) of Intelligent Media Management.**
//
// - Before you call this operation, ensure that an active project exists in the current region. For more information, see [Project management](https://help.aliyun.com/document_detail/478152.html).
//
// - You can stitch a maximum of 10 images in this operation. The length of a single edge of each image cannot exceed 32,876 pixels. The total number of pixels cannot exceed 1 billion.
//
// - This is an asynchronous operation. After a task starts, its information is saved for 7 days. After this period, you can no longer query the task information. To query task information, call the [GetTask](https://help.aliyun.com/document_detail/478241.html) or [ListTasks](https://help.aliyun.com/document_detail/478242.html) operation and use the returned `TaskId`. You can also set the [Notification](https://help.aliyun.com/document_detail/2743997.html) parameter to receive asynchronous notifications about the task.
//
// @param tmpReq - CreateImageSplicingTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateImageSplicingTaskResponse
func (client *Client) CreateImageSplicingTaskWithOptions(tmpReq *CreateImageSplicingTaskRequest, runtime *dara.RuntimeOptions) (_result *CreateImageSplicingTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateImageSplicingTaskShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CredentialConfig) {
		request.CredentialConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CredentialConfig, dara.String("CredentialConfig"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Notification) {
		request.NotificationShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Notification, dara.String("Notification"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Sources) {
		request.SourcesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Sources, dara.String("Sources"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Tags) {
		request.TagsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Tags, dara.String("Tags"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.Align) {
		query["Align"] = request.Align
	}

	if !dara.IsNil(request.BackgroundColor) {
		query["BackgroundColor"] = request.BackgroundColor
	}

	if !dara.IsNil(request.CredentialConfigShrink) {
		query["CredentialConfig"] = request.CredentialConfigShrink
	}

	if !dara.IsNil(request.Direction) {
		query["Direction"] = request.Direction
	}

	if !dara.IsNil(request.ImageFormat) {
		query["ImageFormat"] = request.ImageFormat
	}

	if !dara.IsNil(request.Margin) {
		query["Margin"] = request.Margin
	}

	if !dara.IsNil(request.NotificationShrink) {
		query["Notification"] = request.NotificationShrink
	}

	if !dara.IsNil(request.Padding) {
		query["Padding"] = request.Padding
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.Quality) {
		query["Quality"] = request.Quality
	}

	if !dara.IsNil(request.ScaleType) {
		query["ScaleType"] = request.ScaleType
	}

	if !dara.IsNil(request.SourcesShrink) {
		query["Sources"] = request.SourcesShrink
	}

	if !dara.IsNil(request.TagsShrink) {
		query["Tags"] = request.TagsShrink
	}

	if !dara.IsNil(request.TargetURI) {
		query["TargetURI"] = request.TargetURI
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateImageSplicingTask"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateImageSplicingTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Stitches multiple images into a single image based on specified rules and saves the output to a specified OSS object.
//
// Description:
//
// - **Before you call this operation, make sure that you understand the billing methods and [pricing](https://help.aliyun.com/document_detail/88317.html) of Intelligent Media Management.**
//
// - Before you call this operation, ensure that an active project exists in the current region. For more information, see [Project management](https://help.aliyun.com/document_detail/478152.html).
//
// - You can stitch a maximum of 10 images in this operation. The length of a single edge of each image cannot exceed 32,876 pixels. The total number of pixels cannot exceed 1 billion.
//
// - This is an asynchronous operation. After a task starts, its information is saved for 7 days. After this period, you can no longer query the task information. To query task information, call the [GetTask](https://help.aliyun.com/document_detail/478241.html) or [ListTasks](https://help.aliyun.com/document_detail/478242.html) operation and use the returned `TaskId`. You can also set the [Notification](https://help.aliyun.com/document_detail/2743997.html) parameter to receive asynchronous notifications about the task.
//
// @param request - CreateImageSplicingTaskRequest
//
// @return CreateImageSplicingTaskResponse
func (client *Client) CreateImageSplicingTask(request *CreateImageSplicingTaskRequest) (_result *CreateImageSplicingTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateImageSplicingTaskResponse{}
	_body, _err := client.CreateImageSplicingTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Converts multiple images into a single PDF file and saves the file as a specified OSS object.
//
// Description:
//
// - **Before using this API, make sure you understand the billing methods and [pricing](https://help.aliyun.com/document_detail/88317.html) of Intelligent Media Management.**
//
// - Before calling this API, make sure that an active project exists in the current region. For more information, see [Project management](https://help.aliyun.com/document_detail/478152.html).
//
// - This API supports up to 100 input images.
//
// - This is an asynchronous API. After a task starts, its information is stored for only 7 days and cannot be retrieved after this period. To view task information, call the [GetTask](https://help.aliyun.com/document_detail/478241.html) or [ListTasks](https://help.aliyun.com/document_detail/478242.html) API with the returned `TaskId`. You can also receive task information through asynchronous notification messages by setting the [Notification](https://help.aliyun.com/document_detail/2743997.html) parameter.
//
// @param tmpReq - CreateImageToPDFTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateImageToPDFTaskResponse
func (client *Client) CreateImageToPDFTaskWithOptions(tmpReq *CreateImageToPDFTaskRequest, runtime *dara.RuntimeOptions) (_result *CreateImageToPDFTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateImageToPDFTaskShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CredentialConfig) {
		request.CredentialConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CredentialConfig, dara.String("CredentialConfig"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Notification) {
		request.NotificationShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Notification, dara.String("Notification"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Sources) {
		request.SourcesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Sources, dara.String("Sources"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Tags) {
		request.TagsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Tags, dara.String("Tags"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CredentialConfigShrink) {
		query["CredentialConfig"] = request.CredentialConfigShrink
	}

	if !dara.IsNil(request.NotificationShrink) {
		query["Notification"] = request.NotificationShrink
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.SourcesShrink) {
		query["Sources"] = request.SourcesShrink
	}

	if !dara.IsNil(request.TagsShrink) {
		query["Tags"] = request.TagsShrink
	}

	if !dara.IsNil(request.TargetURI) {
		query["TargetURI"] = request.TargetURI
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateImageToPDFTask"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateImageToPDFTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Converts multiple images into a single PDF file and saves the file as a specified OSS object.
//
// Description:
//
// - **Before using this API, make sure you understand the billing methods and [pricing](https://help.aliyun.com/document_detail/88317.html) of Intelligent Media Management.**
//
// - Before calling this API, make sure that an active project exists in the current region. For more information, see [Project management](https://help.aliyun.com/document_detail/478152.html).
//
// - This API supports up to 100 input images.
//
// - This is an asynchronous API. After a task starts, its information is stored for only 7 days and cannot be retrieved after this period. To view task information, call the [GetTask](https://help.aliyun.com/document_detail/478241.html) or [ListTasks](https://help.aliyun.com/document_detail/478242.html) API with the returned `TaskId`. You can also receive task information through asynchronous notification messages by setting the [Notification](https://help.aliyun.com/document_detail/2743997.html) parameter.
//
// @param request - CreateImageToPDFTaskRequest
//
// @return CreateImageToPDFTaskResponse
func (client *Client) CreateImageToPDFTask(request *CreateImageToPDFTaskRequest) (_result *CreateImageToPDFTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateImageToPDFTaskResponse{}
	_body, _err := client.CreateImageToPDFTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a spatiotemporal clustering task. It classifies files such as images and videos that are indexed in a dataset and contain capture time and location information based on time and geographic location. These clusters can represent content captured during a trip or at different living and working places. By analyzing the locations and time ranges of these clusters, you can classify and select media files, and generate photo and video stories.
//
// Description:
//
// **Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
//	Notice: The completion time of asynchronous tasks is not guaranteed.
//
//	- Before you call this operation, make sure that you have indexed files into a dataset by using the binding method ([CreateBinding](https://help.aliyun.com/document_detail/478202.html)) or the active indexing method ([IndexFileMeta](https://help.aliyun.com/document_detail/478166.html) or [BatchIndexFileMeta](https://help.aliyun.com/document_detail/478167.html)).
//
//	- Each time you call this operation, the files in the dataset are processed **incrementally**. You can call this operation on a regular basis to process new files based on the newly added files.
//
//	- After the clustering is complete, you can call the [QueryLocationDateClusters](https://help.aliyun.com/document_detail/478189.html) operation to obtain the clustering results.
//
//	- Deleting files from a dataset does not change the spatiotemporal clusters. To delete existing spatiotemporal clusters, call the [DeleteLocationDateCluster](https://help.aliyun.com/document_detail/478191.html) operation.
//
//	- This operation is asynchronous. After the task starts, the task information is retained for only 7 days. You cannot obtain the task information after 7 days. Call the [GetTask](~~GetTask~~) or [ListTasks](~~ListTasks~~) operation to obtain the returned TaskId and view the task information. You can also set the [Notification](https://help.aliyun.com/document_detail/2743997.html) parameter to obtain the task information through message notifications.
//
// @param tmpReq - CreateLocationDateClusteringTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateLocationDateClusteringTaskResponse
func (client *Client) CreateLocationDateClusteringTaskWithOptions(tmpReq *CreateLocationDateClusteringTaskRequest, runtime *dara.RuntimeOptions) (_result *CreateLocationDateClusteringTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateLocationDateClusteringTaskShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.DateOptions) {
		request.DateOptionsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.DateOptions, dara.String("DateOptions"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.LocationOptions) {
		request.LocationOptionsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.LocationOptions, dara.String("LocationOptions"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Notification) {
		request.NotificationShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Notification, dara.String("Notification"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Tags) {
		request.TagsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Tags, dara.String("Tags"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.DatasetName) {
		query["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.DateOptionsShrink) {
		query["DateOptions"] = request.DateOptionsShrink
	}

	if !dara.IsNil(request.LocationOptionsShrink) {
		query["LocationOptions"] = request.LocationOptionsShrink
	}

	if !dara.IsNil(request.NotificationShrink) {
		query["Notification"] = request.NotificationShrink
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.TagsShrink) {
		query["Tags"] = request.TagsShrink
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateLocationDateClusteringTask"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateLocationDateClusteringTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a spatiotemporal clustering task. It classifies files such as images and videos that are indexed in a dataset and contain capture time and location information based on time and geographic location. These clusters can represent content captured during a trip or at different living and working places. By analyzing the locations and time ranges of these clusters, you can classify and select media files, and generate photo and video stories.
//
// Description:
//
// **Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
//	Notice: The completion time of asynchronous tasks is not guaranteed.
//
//	- Before you call this operation, make sure that you have indexed files into a dataset by using the binding method ([CreateBinding](https://help.aliyun.com/document_detail/478202.html)) or the active indexing method ([IndexFileMeta](https://help.aliyun.com/document_detail/478166.html) or [BatchIndexFileMeta](https://help.aliyun.com/document_detail/478167.html)).
//
//	- Each time you call this operation, the files in the dataset are processed **incrementally**. You can call this operation on a regular basis to process new files based on the newly added files.
//
//	- After the clustering is complete, you can call the [QueryLocationDateClusters](https://help.aliyun.com/document_detail/478189.html) operation to obtain the clustering results.
//
//	- Deleting files from a dataset does not change the spatiotemporal clusters. To delete existing spatiotemporal clusters, call the [DeleteLocationDateCluster](https://help.aliyun.com/document_detail/478191.html) operation.
//
//	- This operation is asynchronous. After the task starts, the task information is retained for only 7 days. You cannot obtain the task information after 7 days. Call the [GetTask](~~GetTask~~) or [ListTasks](~~ListTasks~~) operation to obtain the returned TaskId and view the task information. You can also set the [Notification](https://help.aliyun.com/document_detail/2743997.html) parameter to obtain the task information through message notifications.
//
// @param request - CreateLocationDateClusteringTaskRequest
//
// @return CreateLocationDateClusteringTaskResponse
func (client *Client) CreateLocationDateClusteringTask(request *CreateLocationDateClusteringTaskRequest) (_result *CreateLocationDateClusteringTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateLocationDateClusteringTaskResponse{}
	_body, _err := client.CreateLocationDateClusteringTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an asynchronous media transcoding task. Provides audio and video media file processing capabilities such as media transcoding, media concatenation, video frame extraction, and video-to-animated-image conversion.
//
// Description:
//
// - **Before using this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/88317.html) of Intelligent Media Management.**
//
// - Before calling this operation, make sure that an available project exists in the current region. For more information, see [Project management](https://help.aliyun.com/document_detail/478152.html).
//
//	Notice: Asynchronous tasks do not guarantee immediate execution.
//
// - When you use this operation for media transcoding, only one video, audio, or subtitle stream is processed by default. You can configure the number of video, audio, or subtitle streams to be processed.
//
// - When you use this operation for media concatenation, a maximum of 11 media files are supported. The configured parameters such as transcoding and frame extraction apply to the concatenated media data.
//
// - This operation is asynchronous. After a task starts, the task information is retained for only 7 days and cannot be retrieved after 7 days. Call the [GetTask](https://help.aliyun.com/document_detail/478241.html) or [ListTasks](https://help.aliyun.com/document_detail/478242.html) operation to obtain the returned TaskId and view the task information. You can also configure the [Notification](https://help.aliyun.com/document_detail/2743997.html) parameter to obtain the task information through message notifications.
//
// @param tmpReq - CreateMediaConvertTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateMediaConvertTaskResponse
func (client *Client) CreateMediaConvertTaskWithOptions(tmpReq *CreateMediaConvertTaskRequest, runtime *dara.RuntimeOptions) (_result *CreateMediaConvertTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateMediaConvertTaskShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CredentialConfig) {
		request.CredentialConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CredentialConfig, dara.String("CredentialConfig"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Notification) {
		request.NotificationShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Notification, dara.String("Notification"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Sources) {
		request.SourcesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Sources, dara.String("Sources"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Tags) {
		request.TagsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Tags, dara.String("Tags"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.TargetGroups) {
		request.TargetGroupsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TargetGroups, dara.String("TargetGroups"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Targets) {
		request.TargetsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Targets, dara.String("Targets"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AlignmentIndex) {
		query["AlignmentIndex"] = request.AlignmentIndex
	}

	if !dara.IsNil(request.CredentialConfigShrink) {
		query["CredentialConfig"] = request.CredentialConfigShrink
	}

	if !dara.IsNil(request.NotificationShrink) {
		query["Notification"] = request.NotificationShrink
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.SourcesShrink) {
		query["Sources"] = request.SourcesShrink
	}

	if !dara.IsNil(request.TagsShrink) {
		query["Tags"] = request.TagsShrink
	}

	if !dara.IsNil(request.TargetGroupsShrink) {
		query["TargetGroups"] = request.TargetGroupsShrink
	}

	if !dara.IsNil(request.TargetsShrink) {
		query["Targets"] = request.TargetsShrink
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateMediaConvertTask"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateMediaConvertTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an asynchronous media transcoding task. Provides audio and video media file processing capabilities such as media transcoding, media concatenation, video frame extraction, and video-to-animated-image conversion.
//
// Description:
//
// - **Before using this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/88317.html) of Intelligent Media Management.**
//
// - Before calling this operation, make sure that an available project exists in the current region. For more information, see [Project management](https://help.aliyun.com/document_detail/478152.html).
//
//	Notice: Asynchronous tasks do not guarantee immediate execution.
//
// - When you use this operation for media transcoding, only one video, audio, or subtitle stream is processed by default. You can configure the number of video, audio, or subtitle streams to be processed.
//
// - When you use this operation for media concatenation, a maximum of 11 media files are supported. The configured parameters such as transcoding and frame extraction apply to the concatenated media data.
//
// - This operation is asynchronous. After a task starts, the task information is retained for only 7 days and cannot be retrieved after 7 days. Call the [GetTask](https://help.aliyun.com/document_detail/478241.html) or [ListTasks](https://help.aliyun.com/document_detail/478242.html) operation to obtain the returned TaskId and view the task information. You can also configure the [Notification](https://help.aliyun.com/document_detail/2743997.html) parameter to obtain the task information through message notifications.
//
// @param request - CreateMediaConvertTaskRequest
//
// @return CreateMediaConvertTaskResponse
func (client *Client) CreateMediaConvertTask(request *CreateMediaConvertTaskRequest) (_result *CreateMediaConvertTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateMediaConvertTaskResponse{}
	_body, _err := client.CreateMediaConvertTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a document conversion task that converts documents, such as Word, PowerPoint, Excel, and PDF files, stored in Object Storage Service (OSS) into images, text files, or PDF files.
//
// Description:
//
// - **Before you use this operation, make sure that you understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management (IMM).**
//
//	Notice: The execution time of asynchronous tasks is not guaranteed.
//
// - Supported input file formats:
//
//   - Word processor documents (Word): doc, docx, wps, wpss, docm, dotm, dot, and dotx.
//
//   - Presentation documents (PowerPoint): pptx, ppt, pot, potx, pps, ppsx, dps, dpt, pptm, potm, ppsm, and dpss.
//
//   - Spreadsheet documents (Excel): xls, xlt, et, ett, xlsx, xltx, csv, xlsb, xlsm, xltm, and ets.
//
//   - PDF documents: pdf.
//
// - Supported output file formats:
//
//   - Images: png and jpg.
//
//   - Text: txt.
//
//   - PDF: pdf.
//
// - The maximum size of a single file is 200 MB. This limit cannot be changed.
//
// - If a file is large or its content is complex, the conversion may time out.
//
// - The number of requests per second is limited to 50 for a single user.
//
// - Task information is stored for only 7 days after a task starts. After this period, the information cannot be retrieved. You can promptly obtain task information using one of the following methods:
//
//   - You can call the [GetTask](https://help.aliyun.com/document_detail/478241.html) or [ListTasks](https://help.aliyun.com/document_detail/478242.html) operation to obtain the returned `TaskId` and view the task information.
//
//   - You can activate Message Service (MNS) in the same region as IMM and configure a subscription to promptly receive task information notifications. For more information about the format of asynchronous notification messages, see [Asynchronous notification message format](https://help.aliyun.com/document_detail/2743997.html). For more information about the MNS software development kit (SDK), see [Receive and delete messages](https://help.aliyun.com/document_detail/32449.html).
//
//   - You can activate RocketMQ in the same region as IMM, and create a RocketMQ 4.0 instance, a topic, and a group to promptly receive task information notifications. For more information about the format of asynchronous notification messages, see [Asynchronous notification message format](https://help.aliyun.com/document_detail/2743997.html). For more information about how to use RocketMQ, see [Use an SDK for HTTP to send and receive normal messages](https://help.aliyun.com/document_detail/169009.html).
//
//   - You can activate and connect to [EventBridge](https://www.aliyun.com/product/aliware/eventbridge) in the same region as IMM to promptly receive task information notifications. For more information, see [Intelligent Media Management IMM events](https://help.aliyun.com/document_detail/205730.html).
//
// @param tmpReq - CreateOfficeConversionTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateOfficeConversionTaskResponse
func (client *Client) CreateOfficeConversionTaskWithOptions(tmpReq *CreateOfficeConversionTaskRequest, runtime *dara.RuntimeOptions) (_result *CreateOfficeConversionTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateOfficeConversionTaskShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CredentialConfig) {
		request.CredentialConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CredentialConfig, dara.String("CredentialConfig"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Notification) {
		request.NotificationShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Notification, dara.String("Notification"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Sources) {
		request.SourcesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Sources, dara.String("Sources"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Tags) {
		request.TagsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Tags, dara.String("Tags"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.TrimPolicy) {
		request.TrimPolicyShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TrimPolicy, dara.String("TrimPolicy"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CredentialConfigShrink) {
		query["CredentialConfig"] = request.CredentialConfigShrink
	}

	if !dara.IsNil(request.EndPage) {
		query["EndPage"] = request.EndPage
	}

	if !dara.IsNil(request.FirstPage) {
		query["FirstPage"] = request.FirstPage
	}

	if !dara.IsNil(request.FitToHeight) {
		query["FitToHeight"] = request.FitToHeight
	}

	if !dara.IsNil(request.FitToWidth) {
		query["FitToWidth"] = request.FitToWidth
	}

	if !dara.IsNil(request.HoldLineFeed) {
		query["HoldLineFeed"] = request.HoldLineFeed
	}

	if !dara.IsNil(request.ImageDPI) {
		query["ImageDPI"] = request.ImageDPI
	}

	if !dara.IsNil(request.LongPicture) {
		query["LongPicture"] = request.LongPicture
	}

	if !dara.IsNil(request.LongText) {
		query["LongText"] = request.LongText
	}

	if !dara.IsNil(request.MaxSheetColumn) {
		query["MaxSheetColumn"] = request.MaxSheetColumn
	}

	if !dara.IsNil(request.MaxSheetRow) {
		query["MaxSheetRow"] = request.MaxSheetRow
	}

	if !dara.IsNil(request.NotificationShrink) {
		query["Notification"] = request.NotificationShrink
	}

	if !dara.IsNil(request.Pages) {
		query["Pages"] = request.Pages
	}

	if !dara.IsNil(request.PaperHorizontal) {
		query["PaperHorizontal"] = request.PaperHorizontal
	}

	if !dara.IsNil(request.PaperSize) {
		query["PaperSize"] = request.PaperSize
	}

	if !dara.IsNil(request.Password) {
		query["Password"] = request.Password
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.Quality) {
		query["Quality"] = request.Quality
	}

	if !dara.IsNil(request.ScalePercentage) {
		query["ScalePercentage"] = request.ScalePercentage
	}

	if !dara.IsNil(request.SheetCount) {
		query["SheetCount"] = request.SheetCount
	}

	if !dara.IsNil(request.SheetIndex) {
		query["SheetIndex"] = request.SheetIndex
	}

	if !dara.IsNil(request.ShowComments) {
		query["ShowComments"] = request.ShowComments
	}

	if !dara.IsNil(request.SourceType) {
		query["SourceType"] = request.SourceType
	}

	if !dara.IsNil(request.SourceURI) {
		query["SourceURI"] = request.SourceURI
	}

	if !dara.IsNil(request.StartPage) {
		query["StartPage"] = request.StartPage
	}

	if !dara.IsNil(request.TagsShrink) {
		query["Tags"] = request.TagsShrink
	}

	if !dara.IsNil(request.TargetType) {
		query["TargetType"] = request.TargetType
	}

	if !dara.IsNil(request.TargetURI) {
		query["TargetURI"] = request.TargetURI
	}

	if !dara.IsNil(request.TargetURIPrefix) {
		query["TargetURIPrefix"] = request.TargetURIPrefix
	}

	if !dara.IsNil(request.TrimPolicyShrink) {
		query["TrimPolicy"] = request.TrimPolicyShrink
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.SourcesShrink) {
		body["Sources"] = request.SourcesShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateOfficeConversionTask"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateOfficeConversionTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a document conversion task that converts documents, such as Word, PowerPoint, Excel, and PDF files, stored in Object Storage Service (OSS) into images, text files, or PDF files.
//
// Description:
//
// - **Before you use this operation, make sure that you understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management (IMM).**
//
//	Notice: The execution time of asynchronous tasks is not guaranteed.
//
// - Supported input file formats:
//
//   - Word processor documents (Word): doc, docx, wps, wpss, docm, dotm, dot, and dotx.
//
//   - Presentation documents (PowerPoint): pptx, ppt, pot, potx, pps, ppsx, dps, dpt, pptm, potm, ppsm, and dpss.
//
//   - Spreadsheet documents (Excel): xls, xlt, et, ett, xlsx, xltx, csv, xlsb, xlsm, xltm, and ets.
//
//   - PDF documents: pdf.
//
// - Supported output file formats:
//
//   - Images: png and jpg.
//
//   - Text: txt.
//
//   - PDF: pdf.
//
// - The maximum size of a single file is 200 MB. This limit cannot be changed.
//
// - If a file is large or its content is complex, the conversion may time out.
//
// - The number of requests per second is limited to 50 for a single user.
//
// - Task information is stored for only 7 days after a task starts. After this period, the information cannot be retrieved. You can promptly obtain task information using one of the following methods:
//
//   - You can call the [GetTask](https://help.aliyun.com/document_detail/478241.html) or [ListTasks](https://help.aliyun.com/document_detail/478242.html) operation to obtain the returned `TaskId` and view the task information.
//
//   - You can activate Message Service (MNS) in the same region as IMM and configure a subscription to promptly receive task information notifications. For more information about the format of asynchronous notification messages, see [Asynchronous notification message format](https://help.aliyun.com/document_detail/2743997.html). For more information about the MNS software development kit (SDK), see [Receive and delete messages](https://help.aliyun.com/document_detail/32449.html).
//
//   - You can activate RocketMQ in the same region as IMM, and create a RocketMQ 4.0 instance, a topic, and a group to promptly receive task information notifications. For more information about the format of asynchronous notification messages, see [Asynchronous notification message format](https://help.aliyun.com/document_detail/2743997.html). For more information about how to use RocketMQ, see [Use an SDK for HTTP to send and receive normal messages](https://help.aliyun.com/document_detail/169009.html).
//
//   - You can activate and connect to [EventBridge](https://www.aliyun.com/product/aliware/eventbridge) in the same region as IMM to promptly receive task information notifications. For more information, see [Intelligent Media Management IMM events](https://help.aliyun.com/document_detail/205730.html).
//
// @param request - CreateOfficeConversionTaskRequest
//
// @return CreateOfficeConversionTaskResponse
func (client *Client) CreateOfficeConversionTask(request *CreateOfficeConversionTaskRequest) (_result *CreateOfficeConversionTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateOfficeConversionTaskResponse{}
	_body, _err := client.CreateOfficeConversionTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a project.
//
// Description:
//
// The project name must be unique within a region.
//
//   - The number of projects you can create is limited. By default, you can create up to 100 projects. To increase the quota, submit a ticket or search for the DingTalk group number 88490020073 in DingTalk to join the group and apply for an increase.
//
//   - After you create a project, you can continue to create other Intelligent Media Management (IMM) resources:
//
//   - [Create a dataset](https://help.aliyun.com/document_detail/478160.html)
//
//   - [Create a trigger](https://help.aliyun.com/document_detail/479912.html)
//
//   - [Create a batch task](https://help.aliyun.com/document_detail/606694.html)
//
//   - [Create a binding task](https://help.aliyun.com/document_detail/478202.html)
//
// @param tmpReq - CreateProjectRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateProjectResponse
func (client *Client) CreateProjectWithOptions(tmpReq *CreateProjectRequest, runtime *dara.RuntimeOptions) (_result *CreateProjectResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateProjectShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Tag) {
		request.TagShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Tag, dara.String("Tag"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.DatasetMaxBindCount) {
		query["DatasetMaxBindCount"] = request.DatasetMaxBindCount
	}

	if !dara.IsNil(request.DatasetMaxEntityCount) {
		query["DatasetMaxEntityCount"] = request.DatasetMaxEntityCount
	}

	if !dara.IsNil(request.DatasetMaxFileCount) {
		query["DatasetMaxFileCount"] = request.DatasetMaxFileCount
	}

	if !dara.IsNil(request.DatasetMaxRelationCount) {
		query["DatasetMaxRelationCount"] = request.DatasetMaxRelationCount
	}

	if !dara.IsNil(request.DatasetMaxTotalFileSize) {
		query["DatasetMaxTotalFileSize"] = request.DatasetMaxTotalFileSize
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.ProjectMaxDatasetCount) {
		query["ProjectMaxDatasetCount"] = request.ProjectMaxDatasetCount
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.ServiceRole) {
		query["ServiceRole"] = request.ServiceRole
	}

	if !dara.IsNil(request.TagShrink) {
		query["Tag"] = request.TagShrink
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateProject"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateProjectResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a project.
//
// Description:
//
// The project name must be unique within a region.
//
//   - The number of projects you can create is limited. By default, you can create up to 100 projects. To increase the quota, submit a ticket or search for the DingTalk group number 88490020073 in DingTalk to join the group and apply for an increase.
//
//   - After you create a project, you can continue to create other Intelligent Media Management (IMM) resources:
//
//   - [Create a dataset](https://help.aliyun.com/document_detail/478160.html)
//
//   - [Create a trigger](https://help.aliyun.com/document_detail/479912.html)
//
//   - [Create a batch task](https://help.aliyun.com/document_detail/606694.html)
//
//   - [Create a binding task](https://help.aliyun.com/document_detail/478202.html)
//
// @param request - CreateProjectRequest
//
// @return CreateProjectResponse
func (client *Client) CreateProject(request *CreateProjectRequest) (_result *CreateProjectResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateProjectResponse{}
	_body, _err := client.CreateProjectWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a similar image clustering task that groups images indexed in a dataset by similarity for scenarios such as image deduplication and selection. For example, you can use this feature to filter burst photos in an album.
//
// Description:
//
// **Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
//	Notice: Asynchronous tasks do not guarantee timeliness.
//
//	- Before you call this operation, make sure that you have indexed files into a dataset by using bindings ([CreateBinding](https://help.aliyun.com/document_detail/478202.html)) or active indexing ([IndexFileMeta](https://help.aliyun.com/document_detail/478166.html) or [BatchIndexFileMeta](https://help.aliyun.com/document_detail/478167.html)).
//
//	- Each time you call this operation, the files in the `Dataset` are processed **incrementally**. You can call this operation on a regular basis to process new files as they are added.
//
//	- After the clustering is complete, you can call the [QuerySimilarImageClusters](https://help.aliyun.com/document_detail/611304.html) operation to obtain the clustering results.
//
//	- Each similar image cluster must contain at least two images. Deleting files from the dataset causes changes to the similar image clusters. If the number of images in a cluster drops below two after you delete images from the dataset, the cluster is automatically deleted.
//
//	- This operation is asynchronous. After the task starts, the task information is retained for only 7 days and cannot be retrieved after 7 days. Call the [GetTask](https://help.aliyun.com/document_detail/478241.html) or [ListTasks](https://help.aliyun.com/document_detail/478242.html) operation to obtain the returned `TaskId` and view the task information. You can also configure the [Notification](https://help.aliyun.com/document_detail/2743997.html) parameter to obtain the task information through message notifications.
//
// @param tmpReq - CreateSimilarImageClusteringTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateSimilarImageClusteringTaskResponse
func (client *Client) CreateSimilarImageClusteringTaskWithOptions(tmpReq *CreateSimilarImageClusteringTaskRequest, runtime *dara.RuntimeOptions) (_result *CreateSimilarImageClusteringTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateSimilarImageClusteringTaskShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Notification) {
		request.NotificationShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Notification, dara.String("Notification"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Tags) {
		request.TagsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Tags, dara.String("Tags"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.DatasetName) {
		query["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.NotificationShrink) {
		query["Notification"] = request.NotificationShrink
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.TagsShrink) {
		query["Tags"] = request.TagsShrink
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateSimilarImageClusteringTask"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateSimilarImageClusteringTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a similar image clustering task that groups images indexed in a dataset by similarity for scenarios such as image deduplication and selection. For example, you can use this feature to filter burst photos in an album.
//
// Description:
//
// **Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
//	Notice: Asynchronous tasks do not guarantee timeliness.
//
//	- Before you call this operation, make sure that you have indexed files into a dataset by using bindings ([CreateBinding](https://help.aliyun.com/document_detail/478202.html)) or active indexing ([IndexFileMeta](https://help.aliyun.com/document_detail/478166.html) or [BatchIndexFileMeta](https://help.aliyun.com/document_detail/478167.html)).
//
//	- Each time you call this operation, the files in the `Dataset` are processed **incrementally**. You can call this operation on a regular basis to process new files as they are added.
//
//	- After the clustering is complete, you can call the [QuerySimilarImageClusters](https://help.aliyun.com/document_detail/611304.html) operation to obtain the clustering results.
//
//	- Each similar image cluster must contain at least two images. Deleting files from the dataset causes changes to the similar image clusters. If the number of images in a cluster drops below two after you delete images from the dataset, the cluster is automatically deleted.
//
//	- This operation is asynchronous. After the task starts, the task information is retained for only 7 days and cannot be retrieved after 7 days. Call the [GetTask](https://help.aliyun.com/document_detail/478241.html) or [ListTasks](https://help.aliyun.com/document_detail/478242.html) operation to obtain the returned `TaskId` and view the task information. You can also configure the [Notification](https://help.aliyun.com/document_detail/2743997.html) parameter to obtain the task information through message notifications.
//
// @param request - CreateSimilarImageClusteringTaskRequest
//
// @return CreateSimilarImageClusteringTaskResponse
func (client *Client) CreateSimilarImageClusteringTask(request *CreateSimilarImageClusteringTaskRequest) (_result *CreateSimilarImageClusteringTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateSimilarImageClusteringTaskResponse{}
	_body, _err := client.CreateSimilarImageClusteringTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a story.
//
// Description:
//
// - **Before calling this operation, understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management (IMM).**
//
// - Before calling this operation, index files to a dataset by calling [CreateBinding](https://help.aliyun.com/document_detail/478202.html), [IndexFileMeta](https://help.aliyun.com/document_detail/478166.html), or [BatchIndexFileMeta](https://help.aliyun.com/document_detail/478167.html).
//
// - This is an asynchronous operation. After a task starts, its information is saved for only 7 days. The information cannot be retrieved after this period. Call [GetTask](https://help.aliyun.com/document_detail/478241.html) or [ListTasks](https://help.aliyun.com/document_detail/478242.html) with the returned TaskId to view task information. Alternatively, set the [Notification](https://help.aliyun.com/document_detail/2743997.html) parameter to obtain task information from notification messages.
//
// @param tmpReq - CreateStoryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateStoryResponse
func (client *Client) CreateStoryWithOptions(tmpReq *CreateStoryRequest, runtime *dara.RuntimeOptions) (_result *CreateStoryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateStoryShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Address) {
		request.AddressShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Address, dara.String("Address"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.CustomLabels) {
		request.CustomLabelsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CustomLabels, dara.String("CustomLabels"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Notification) {
		request.NotificationShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Notification, dara.String("Notification"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Tags) {
		request.TagsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Tags, dara.String("Tags"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.NotificationShrink) {
		query["Notification"] = request.NotificationShrink
	}

	if !dara.IsNil(request.TagsShrink) {
		query["Tags"] = request.TagsShrink
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AddressShrink) {
		body["Address"] = request.AddressShrink
	}

	if !dara.IsNil(request.CustomId) {
		body["CustomId"] = request.CustomId
	}

	if !dara.IsNil(request.CustomLabelsShrink) {
		body["CustomLabels"] = request.CustomLabelsShrink
	}

	if !dara.IsNil(request.DatasetName) {
		body["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.MaxFileCount) {
		body["MaxFileCount"] = request.MaxFileCount
	}

	if !dara.IsNil(request.MinFileCount) {
		body["MinFileCount"] = request.MinFileCount
	}

	if !dara.IsNil(request.NotifyTopicName) {
		body["NotifyTopicName"] = request.NotifyTopicName
	}

	if !dara.IsNil(request.ObjectId) {
		body["ObjectId"] = request.ObjectId
	}

	if !dara.IsNil(request.ProjectName) {
		body["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.StoryEndTime) {
		body["StoryEndTime"] = request.StoryEndTime
	}

	if !dara.IsNil(request.StoryName) {
		body["StoryName"] = request.StoryName
	}

	if !dara.IsNil(request.StoryStartTime) {
		body["StoryStartTime"] = request.StoryStartTime
	}

	if !dara.IsNil(request.StorySubType) {
		body["StorySubType"] = request.StorySubType
	}

	if !dara.IsNil(request.StoryType) {
		body["StoryType"] = request.StoryType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateStory"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateStoryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a story.
//
// Description:
//
// - **Before calling this operation, understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management (IMM).**
//
// - Before calling this operation, index files to a dataset by calling [CreateBinding](https://help.aliyun.com/document_detail/478202.html), [IndexFileMeta](https://help.aliyun.com/document_detail/478166.html), or [BatchIndexFileMeta](https://help.aliyun.com/document_detail/478167.html).
//
// - This is an asynchronous operation. After a task starts, its information is saved for only 7 days. The information cannot be retrieved after this period. Call [GetTask](https://help.aliyun.com/document_detail/478241.html) or [ListTasks](https://help.aliyun.com/document_detail/478242.html) with the returned TaskId to view task information. Alternatively, set the [Notification](https://help.aliyun.com/document_detail/2743997.html) parameter to obtain task information from notification messages.
//
// @param request - CreateStoryRequest
//
// @return CreateStoryResponse
func (client *Client) CreateStory(request *CreateStoryRequest) (_result *CreateStoryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateStoryResponse{}
	_body, _err := client.CreateStoryWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a trigger task that uses event sources such as OSS to trigger Intelligent Media Management (IMM) data processing, and supports multiple data processing templates to process media files such as images, videos, and documents.
//
// Description:
//
// Creates a trigger task. If you need to process data by using the [OSS data processing method](https://help.aliyun.com/document_detail/99372.html), make sure that you have [bound an OSS bucket](https://help.aliyun.com/document_detail/478206.html).
//
// @param tmpReq - CreateTriggerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateTriggerResponse
func (client *Client) CreateTriggerWithOptions(tmpReq *CreateTriggerRequest, runtime *dara.RuntimeOptions) (_result *CreateTriggerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateTriggerShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Actions) {
		request.ActionsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Actions, dara.String("Actions"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Input) {
		request.InputShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Input, dara.String("Input"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Notification) {
		request.NotificationShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Notification, dara.String("Notification"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Tags) {
		request.TagsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Tags, dara.String("Tags"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ActionsShrink) {
		body["Actions"] = request.ActionsShrink
	}

	if !dara.IsNil(request.InputShrink) {
		body["Input"] = request.InputShrink
	}

	if !dara.IsNil(request.NotificationShrink) {
		body["Notification"] = request.NotificationShrink
	}

	if !dara.IsNil(request.ProjectName) {
		body["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.ServiceRole) {
		body["ServiceRole"] = request.ServiceRole
	}

	if !dara.IsNil(request.TagsShrink) {
		body["Tags"] = request.TagsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateTrigger"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateTriggerResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a trigger task that uses event sources such as OSS to trigger Intelligent Media Management (IMM) data processing, and supports multiple data processing templates to process media files such as images, videos, and documents.
//
// Description:
//
// Creates a trigger task. If you need to process data by using the [OSS data processing method](https://help.aliyun.com/document_detail/99372.html), make sure that you have [bound an OSS bucket](https://help.aliyun.com/document_detail/478206.html).
//
// @param request - CreateTriggerRequest
//
// @return CreateTriggerResponse
func (client *Client) CreateTrigger(request *CreateTriggerRequest) (_result *CreateTriggerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateTriggerResponse{}
	_body, _err := client.CreateTriggerWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Detects scene, object, and event label information in video content. Scene information includes major categories such as natural landscapes, daily life scenes, and disaster scenes. Event information includes major categories such as talent shows, office work, performances, and production. Object information includes major categories such as tableware, electronic products, furniture, and vehicles. Video label detection currently supports more than 30 categories and thousands of labels.
//
// Description:
//
// - **Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/2747104.html) of Intelligent Media Management.**
//
// - Before you call this operation, make sure that you have created a project in Intelligent Media Management. For more information, see [Create a project](https://help.aliyun.com/document_detail/478153.html).
//
//	Notice: Asynchronous tasks do not guarantee real-time processing.
//
// - For more information about the features of this operation, see [Video label detection](https://help.aliyun.com/document_detail/477189.html).
//
// - This operation supports multiple video formats, such as MP4, MPEG-TS, MKV, MOV, AVI, FLV, and M3U8.
//
// - This operation is asynchronous. After a task starts, the task information is retained for only 7 days. You cannot obtain the task information after 7 days. Call the [GetTask](https://help.aliyun.com/document_detail/478241.html) or [ListTasks](https://help.aliyun.com/document_detail/478242.html) operation to obtain the returned `TaskId` and view the task information. You can also configure the [Notification](https://help.aliyun.com/document_detail/2743997.html) parameter to obtain the task information through message notifications.
//
// @param tmpReq - CreateVideoLabelClassificationTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateVideoLabelClassificationTaskResponse
func (client *Client) CreateVideoLabelClassificationTaskWithOptions(tmpReq *CreateVideoLabelClassificationTaskRequest, runtime *dara.RuntimeOptions) (_result *CreateVideoLabelClassificationTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateVideoLabelClassificationTaskShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CredentialConfig) {
		request.CredentialConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CredentialConfig, dara.String("CredentialConfig"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Notification) {
		request.NotificationShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Notification, dara.String("Notification"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Tags) {
		request.TagsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Tags, dara.String("Tags"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CredentialConfigShrink) {
		query["CredentialConfig"] = request.CredentialConfigShrink
	}

	if !dara.IsNil(request.NotificationShrink) {
		query["Notification"] = request.NotificationShrink
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.SourceURI) {
		query["SourceURI"] = request.SourceURI
	}

	if !dara.IsNil(request.TagsShrink) {
		query["Tags"] = request.TagsShrink
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateVideoLabelClassificationTask"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateVideoLabelClassificationTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Detects scene, object, and event label information in video content. Scene information includes major categories such as natural landscapes, daily life scenes, and disaster scenes. Event information includes major categories such as talent shows, office work, performances, and production. Object information includes major categories such as tableware, electronic products, furniture, and vehicles. Video label detection currently supports more than 30 categories and thousands of labels.
//
// Description:
//
// - **Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/2747104.html) of Intelligent Media Management.**
//
// - Before you call this operation, make sure that you have created a project in Intelligent Media Management. For more information, see [Create a project](https://help.aliyun.com/document_detail/478153.html).
//
//	Notice: Asynchronous tasks do not guarantee real-time processing.
//
// - For more information about the features of this operation, see [Video label detection](https://help.aliyun.com/document_detail/477189.html).
//
// - This operation supports multiple video formats, such as MP4, MPEG-TS, MKV, MOV, AVI, FLV, and M3U8.
//
// - This operation is asynchronous. After a task starts, the task information is retained for only 7 days. You cannot obtain the task information after 7 days. Call the [GetTask](https://help.aliyun.com/document_detail/478241.html) or [ListTasks](https://help.aliyun.com/document_detail/478242.html) operation to obtain the returned `TaskId` and view the task information. You can also configure the [Notification](https://help.aliyun.com/document_detail/2743997.html) parameter to obtain the task information through message notifications.
//
// @param request - CreateVideoLabelClassificationTaskRequest
//
// @return CreateVideoLabelClassificationTaskResponse
func (client *Client) CreateVideoLabelClassificationTask(request *CreateVideoLabelClassificationTaskRequest) (_result *CreateVideoLabelClassificationTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateVideoLabelClassificationTaskResponse{}
	_body, _err := client.CreateVideoLabelClassificationTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Detects risky or non-compliant content in videos, including intelligent pornography detection, terrorism and political content detection, text and image violation detection, undesirable scene detection, and logo detection.
//
// Description:
//
// - **Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/88317.html) of Intelligent Media Management.**
//
// <notice>Asynchronous tasks do not guarantee timeliness.</notice>
//
// - Detection results are returned through asynchronous message notifications. Valid values of the Suggestion field in the asynchronous message notification:
//
//   - pass: Approved. No non-compliant content is detected.
//
//   - block: Blocked. Non-compliant content is detected. The Categories field indicates the non-compliant categories. For more information about the categories, see [Content moderation results](https://help.aliyun.com/document_detail/2743995.html).
//
//   - review: Manual review required. After the manual review is completed, another asynchronous message notification is sent to inform you of the manual review result.
//
// - Requirements for video frame capture:
//
//   - Video frame URLs support the following protocols: HTTP and HTTPS.
//
//   - Video frames support the following formats: PNG, JPG, JPEG, BMP, GIF, and WEBP.
//
//   - The size of a video frame cannot exceed 10 MB.
//
//   - The resolution of a video frame should be no less than 256 × 256 pixels. A lower resolution may affect the recognition accuracy.
//
//   - The response time of the video detection API operation depends on the download time of video frames. Make sure that the storage service where the video frames are stored is stable and reliable. We recommend that you use Alibaba Cloud Object Storage Service (OSS) or Content Delivery Network (CDN) caching.
//
// - This operation is asynchronous. After a task starts, the task information is retained for only 7 days. You cannot obtain the task information after 7 days. Call the [GetTask](https://help.aliyun.com/document_detail/478241.html) or [ListTasks](https://help.aliyun.com/document_detail/478242.html) operation to obtain the returned TaskId and view the task information. You can also set the [Notification](https://help.aliyun.com/document_detail/2743997.html) parameter to obtain the task information through message notifications.>
//
// @param tmpReq - CreateVideoModerationTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateVideoModerationTaskResponse
func (client *Client) CreateVideoModerationTaskWithOptions(tmpReq *CreateVideoModerationTaskRequest, runtime *dara.RuntimeOptions) (_result *CreateVideoModerationTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateVideoModerationTaskShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CredentialConfig) {
		request.CredentialConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CredentialConfig, dara.String("CredentialConfig"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Notification) {
		request.NotificationShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Notification, dara.String("Notification"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Scenes) {
		request.ScenesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Scenes, dara.String("Scenes"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Tags) {
		request.TagsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Tags, dara.String("Tags"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CredentialConfigShrink) {
		query["CredentialConfig"] = request.CredentialConfigShrink
	}

	if !dara.IsNil(request.Interval) {
		query["Interval"] = request.Interval
	}

	if !dara.IsNil(request.MaxFrames) {
		query["MaxFrames"] = request.MaxFrames
	}

	if !dara.IsNil(request.NotificationShrink) {
		query["Notification"] = request.NotificationShrink
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.ScenesShrink) {
		query["Scenes"] = request.ScenesShrink
	}

	if !dara.IsNil(request.SourceURI) {
		query["SourceURI"] = request.SourceURI
	}

	if !dara.IsNil(request.TagsShrink) {
		query["Tags"] = request.TagsShrink
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateVideoModerationTask"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateVideoModerationTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Detects risky or non-compliant content in videos, including intelligent pornography detection, terrorism and political content detection, text and image violation detection, undesirable scene detection, and logo detection.
//
// Description:
//
// - **Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/88317.html) of Intelligent Media Management.**
//
// <notice>Asynchronous tasks do not guarantee timeliness.</notice>
//
// - Detection results are returned through asynchronous message notifications. Valid values of the Suggestion field in the asynchronous message notification:
//
//   - pass: Approved. No non-compliant content is detected.
//
//   - block: Blocked. Non-compliant content is detected. The Categories field indicates the non-compliant categories. For more information about the categories, see [Content moderation results](https://help.aliyun.com/document_detail/2743995.html).
//
//   - review: Manual review required. After the manual review is completed, another asynchronous message notification is sent to inform you of the manual review result.
//
// - Requirements for video frame capture:
//
//   - Video frame URLs support the following protocols: HTTP and HTTPS.
//
//   - Video frames support the following formats: PNG, JPG, JPEG, BMP, GIF, and WEBP.
//
//   - The size of a video frame cannot exceed 10 MB.
//
//   - The resolution of a video frame should be no less than 256 × 256 pixels. A lower resolution may affect the recognition accuracy.
//
//   - The response time of the video detection API operation depends on the download time of video frames. Make sure that the storage service where the video frames are stored is stable and reliable. We recommend that you use Alibaba Cloud Object Storage Service (OSS) or Content Delivery Network (CDN) caching.
//
// - This operation is asynchronous. After a task starts, the task information is retained for only 7 days. You cannot obtain the task information after 7 days. Call the [GetTask](https://help.aliyun.com/document_detail/478241.html) or [ListTasks](https://help.aliyun.com/document_detail/478242.html) operation to obtain the returned TaskId and view the task information. You can also set the [Notification](https://help.aliyun.com/document_detail/2743997.html) parameter to obtain the task information through message notifications.>
//
// @param request - CreateVideoModerationTaskRequest
//
// @return CreateVideoModerationTaskResponse
func (client *Client) CreateVideoModerationTask(request *CreateVideoModerationTaskRequest) (_result *CreateVideoModerationTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateVideoModerationTaskResponse{}
	_body, _err := client.CreateVideoModerationTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a specified batch task.
//
// Description:
//
// - You can delete a batch task only when it is in the Ready, Failed, Suspended, or Succeeded state. You cannot delete tasks in other running states.
//
// - Before deleting a batch task, call [GetBatch](https://help.aliyun.com/document_detail/479922.html) to query the batch task status and ensure that the task can be successfully deleted.
//
// @param request - DeleteBatchRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteBatchResponse
func (client *Client) DeleteBatchWithOptions(request *DeleteBatchRequest, runtime *dara.RuntimeOptions) (_result *DeleteBatchResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Id) {
		body["Id"] = request.Id
	}

	if !dara.IsNil(request.ProjectName) {
		body["ProjectName"] = request.ProjectName
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteBatch"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteBatchResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a specified batch task.
//
// Description:
//
// - You can delete a batch task only when it is in the Ready, Failed, Suspended, or Succeeded state. You cannot delete tasks in other running states.
//
// - Before deleting a batch task, call [GetBatch](https://help.aliyun.com/document_detail/479922.html) to query the batch task status and ensure that the task can be successfully deleted.
//
// @param request - DeleteBatchRequest
//
// @return DeleteBatchResponse
func (client *Client) DeleteBatch(request *DeleteBatchRequest) (_result *DeleteBatchResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteBatchResponse{}
	_body, _err := client.DeleteBatchWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes the binding between a dataset and an Object Storage Service (OSS) bucket.
//
// Description:
//
// - Before you call this operation, make sure that you are familiar with the [billing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management (IMM).\\*\\*\\*\\*
//
// - If you delete a binding, new changes in the OSS bucket are not synchronized to the dataset. Exercise caution when you perform this operation.
//
// @param request - DeleteBindingRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteBindingResponse
func (client *Client) DeleteBindingWithOptions(request *DeleteBindingRequest, runtime *dara.RuntimeOptions) (_result *DeleteBindingResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DatasetName) {
		query["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.URI) {
		query["URI"] = request.URI
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteBinding"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteBindingResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes the binding between a dataset and an Object Storage Service (OSS) bucket.
//
// Description:
//
// - Before you call this operation, make sure that you are familiar with the [billing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management (IMM).\\*\\*\\*\\*
//
// - If you delete a binding, new changes in the OSS bucket are not synchronized to the dataset. Exercise caution when you perform this operation.
//
// @param request - DeleteBindingRequest
//
// @return DeleteBindingResponse
func (client *Client) DeleteBinding(request *DeleteBindingRequest) (_result *DeleteBindingResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteBindingResponse{}
	_body, _err := client.DeleteBindingWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a dataset.
//
// Description:
//
// - Before you delete a dataset, make sure that you have deleted all index files created in the dataset. For more information about how to delete index files, refer to [DeleteFileMeta](https://help.aliyun.com/document_detail/478172.html) and [BatchDeleteFileMeta](https://help.aliyun.com/document_detail/478173.html).
//
// - Before you delete a [dataset](https://help.aliyun.com/document_detail/478160.html), make sure that you have dissociated the dataset from the OSS bucket. For more information about how to dissociate the dataset, refer to [DeleteBinding](https://help.aliyun.com/document_detail/478205.html). Even if you set the “Cleanup“ request parameter of [DeleteBinding](https://help.aliyun.com/document_detail/478205.html) to “true“, manually added index files are not deleted. In this case, you must still use [DeleteFileMeta](https://help.aliyun.com/document_detail/478172.html) and [BatchDeleteFileMeta](https://help.aliyun.com/document_detail/478173.html) to manually delete the index files. For more information about the differences between automatically and manually created index files, refer to [Create metadata indexes](https://help.aliyun.com/document_detail/478166.html).
//
// @param request - DeleteDatasetRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteDatasetResponse
func (client *Client) DeleteDatasetWithOptions(request *DeleteDatasetRequest, runtime *dara.RuntimeOptions) (_result *DeleteDatasetResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DatasetName) {
		query["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDataset"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteDatasetResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a dataset.
//
// Description:
//
// - Before you delete a dataset, make sure that you have deleted all index files created in the dataset. For more information about how to delete index files, refer to [DeleteFileMeta](https://help.aliyun.com/document_detail/478172.html) and [BatchDeleteFileMeta](https://help.aliyun.com/document_detail/478173.html).
//
// - Before you delete a [dataset](https://help.aliyun.com/document_detail/478160.html), make sure that you have dissociated the dataset from the OSS bucket. For more information about how to dissociate the dataset, refer to [DeleteBinding](https://help.aliyun.com/document_detail/478205.html). Even if you set the “Cleanup“ request parameter of [DeleteBinding](https://help.aliyun.com/document_detail/478205.html) to “true“, manually added index files are not deleted. In this case, you must still use [DeleteFileMeta](https://help.aliyun.com/document_detail/478172.html) and [BatchDeleteFileMeta](https://help.aliyun.com/document_detail/478173.html) to manually delete the index files. For more information about the differences between automatically and manually created index files, refer to [Create metadata indexes](https://help.aliyun.com/document_detail/478166.html).
//
// @param request - DeleteDatasetRequest
//
// @return DeleteDatasetResponse
func (client *Client) DeleteDataset(request *DeleteDatasetRequest) (_result *DeleteDatasetResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteDatasetResponse{}
	_body, _err := client.DeleteDatasetWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes the metadata of a file from a dataset.
//
// Description:
//
// - **Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// - A success response is returned regardless of whether the metadata of the file exists in the dataset.
//
// > - Deleting metadata in a dataset **does not*	- delete the files stored in OSS or PDS. To delete the files, use the operations provided by OSS or PDS.
//
// - When you delete the metadata of a file, the corresponding face clustering group information and stories (if any) are updated accordingly, but the spatiotemporal clustering remains unchanged.
//
// @param request - DeleteFileMetaRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteFileMetaResponse
func (client *Client) DeleteFileMetaWithOptions(request *DeleteFileMetaRequest, runtime *dara.RuntimeOptions) (_result *DeleteFileMetaResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DatasetName) {
		query["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.URI) {
		query["URI"] = request.URI
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteFileMeta"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteFileMetaResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes the metadata of a file from a dataset.
//
// Description:
//
// - **Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// - A success response is returned regardless of whether the metadata of the file exists in the dataset.
//
// > - Deleting metadata in a dataset **does not*	- delete the files stored in OSS or PDS. To delete the files, use the operations provided by OSS or PDS.
//
// - When you delete the metadata of a file, the corresponding face clustering group information and stories (if any) are updated accordingly, but the spatiotemporal clustering remains unchanged.
//
// @param request - DeleteFileMetaRequest
//
// @return DeleteFileMetaResponse
func (client *Client) DeleteFileMeta(request *DeleteFileMetaRequest) (_result *DeleteFileMetaResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteFileMetaResponse{}
	_body, _err := client.DeleteFileMetaWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a spatiotemporal clustering group.
//
// Description:
//
// - **Make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management before you call this operation.**
//
// - Before you call this operation, call the [CreateLocationDateClusteringTask](https://help.aliyun.com/document_detail/478188.html) operation to perform spatiotemporal clustering.
//
// - A success response is returned regardless of whether the specified spatiotemporal clustering group ID exists.
//
// @param request - DeleteLocationDateClusterRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteLocationDateClusterResponse
func (client *Client) DeleteLocationDateClusterWithOptions(request *DeleteLocationDateClusterRequest, runtime *dara.RuntimeOptions) (_result *DeleteLocationDateClusterResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DatasetName) {
		query["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ObjectId) {
		body["ObjectId"] = request.ObjectId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteLocationDateCluster"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteLocationDateClusterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a spatiotemporal clustering group.
//
// Description:
//
// - **Make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management before you call this operation.**
//
// - Before you call this operation, call the [CreateLocationDateClusteringTask](https://help.aliyun.com/document_detail/478188.html) operation to perform spatiotemporal clustering.
//
// - A success response is returned regardless of whether the specified spatiotemporal clustering group ID exists.
//
// @param request - DeleteLocationDateClusterRequest
//
// @return DeleteLocationDateClusterResponse
func (client *Client) DeleteLocationDateCluster(request *DeleteLocationDateClusterRequest) (_result *DeleteLocationDateClusterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteLocationDateClusterResponse{}
	_body, _err := client.DeleteLocationDateClusterWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a project.
//
// Description:
//
// - Before you delete a project, make sure that all resources in the project, such as datasets, bindings, batch processing tasks, and triggers, are deleted. For more information, see [DeleteDataset](https://help.aliyun.com/document_detail/478164.html), [DeleteBatch](https://help.aliyun.com/document_detail/479918.html), and [DeleteTrigger](https://help.aliyun.com/document_detail/479915.html).
//
// - After a project is deleted, all resources used by the project are recycled, and all related data is lost and cannot be recovered.
//
// @param request - DeleteProjectRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteProjectResponse
func (client *Client) DeleteProjectWithOptions(request *DeleteProjectRequest, runtime *dara.RuntimeOptions) (_result *DeleteProjectResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteProject"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteProjectResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a project.
//
// Description:
//
// - Before you delete a project, make sure that all resources in the project, such as datasets, bindings, batch processing tasks, and triggers, are deleted. For more information, see [DeleteDataset](https://help.aliyun.com/document_detail/478164.html), [DeleteBatch](https://help.aliyun.com/document_detail/479918.html), and [DeleteTrigger](https://help.aliyun.com/document_detail/479915.html).
//
// - After a project is deleted, all resources used by the project are recycled, and all related data is lost and cannot be recovered.
//
// @param request - DeleteProjectRequest
//
// @return DeleteProjectResponse
func (client *Client) DeleteProject(request *DeleteProjectRequest) (_result *DeleteProjectResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteProjectResponse{}
	_body, _err := client.DeleteProjectWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a story.
//
// Description:
//
//	  Before you call this operation, make sure that you are familiar with the [billing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management (IMM).****
//
//		- Before you call this operation, make sure that you have indexed file metadata into the dataset automatically by calling the [CreateBinding](https://help.aliyun.com/document_detail/478202.html) operation or manually by calling the [IndexFileMeta](https://help.aliyun.com/document_detail/478166.html) or [BatchIndexFileMeta](https://help.aliyun.com/document_detail/478167.html) operation.
//
//		- Before you call this operation, make sure that you have called the [CreateStory](https://help.aliyun.com/document_detail/478193.html) or [CreateCustomizedStory](https://help.aliyun.com/document_detail/478196.html) operation to create a story.
//
// @param request - DeleteStoryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteStoryResponse
func (client *Client) DeleteStoryWithOptions(request *DeleteStoryRequest, runtime *dara.RuntimeOptions) (_result *DeleteStoryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DatasetName) {
		query["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.ObjectId) {
		query["ObjectId"] = request.ObjectId
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteStory"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteStoryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a story.
//
// Description:
//
//	  Before you call this operation, make sure that you are familiar with the [billing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management (IMM).****
//
//		- Before you call this operation, make sure that you have indexed file metadata into the dataset automatically by calling the [CreateBinding](https://help.aliyun.com/document_detail/478202.html) operation or manually by calling the [IndexFileMeta](https://help.aliyun.com/document_detail/478166.html) or [BatchIndexFileMeta](https://help.aliyun.com/document_detail/478167.html) operation.
//
//		- Before you call this operation, make sure that you have called the [CreateStory](https://help.aliyun.com/document_detail/478193.html) or [CreateCustomizedStory](https://help.aliyun.com/document_detail/478196.html) operation to create a story.
//
// @param request - DeleteStoryRequest
//
// @return DeleteStoryResponse
func (client *Client) DeleteStory(request *DeleteStoryRequest) (_result *DeleteStoryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteStoryResponse{}
	_body, _err := client.DeleteStoryWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a specified trigger.
//
// Description:
//
// You can delete a trigger when the task is in the Ready, Failed, Suspended, or Succeeded state. You cannot delete a trigger for a task that is in the Running state.
//
// @param request - DeleteTriggerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteTriggerResponse
func (client *Client) DeleteTriggerWithOptions(request *DeleteTriggerRequest, runtime *dara.RuntimeOptions) (_result *DeleteTriggerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Id) {
		body["Id"] = request.Id
	}

	if !dara.IsNil(request.ProjectName) {
		body["ProjectName"] = request.ProjectName
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteTrigger"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteTriggerResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a specified trigger.
//
// Description:
//
// You can delete a trigger when the task is in the Ready, Failed, Suspended, or Succeeded state. You cannot delete a trigger for a task that is in the Running state.
//
// @param request - DeleteTriggerRequest
//
// @return DeleteTriggerResponse
func (client *Client) DeleteTrigger(request *DeleteTriggerRequest) (_result *DeleteTriggerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteTriggerResponse{}
	_body, _err := client.DeleteTriggerWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Unbinds an Object Storage Service (OSS) bucket from the corresponding project.
//
// Description:
//
//	  Before you call this operation, make sure that you are familiar with the [billing](https://help.aliyun.com/document_detail/88317.html) of Intelligent Media Management (IMM).****
//
//		- Before you call this operation, make sure that the project is bound to a bucket. For more information, see [AttachOSSBucket](https://help.aliyun.com/document_detail/478206.html).
//
// @param request - DetachOSSBucketRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DetachOSSBucketResponse
func (client *Client) DetachOSSBucketWithOptions(request *DetachOSSBucketRequest, runtime *dara.RuntimeOptions) (_result *DetachOSSBucketResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OSSBucket) {
		query["OSSBucket"] = request.OSSBucket
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DetachOSSBucket"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DetachOSSBucketResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Unbinds an Object Storage Service (OSS) bucket from the corresponding project.
//
// Description:
//
//	  Before you call this operation, make sure that you are familiar with the [billing](https://help.aliyun.com/document_detail/88317.html) of Intelligent Media Management (IMM).****
//
//		- Before you call this operation, make sure that the project is bound to a bucket. For more information, see [AttachOSSBucket](https://help.aliyun.com/document_detail/478206.html).
//
// @param request - DetachOSSBucketRequest
//
// @return DetachOSSBucketResponse
func (client *Client) DetachOSSBucket(request *DetachOSSBucketRequest) (_result *DetachOSSBucketResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DetachOSSBucketResponse{}
	_body, _err := client.DetachOSSBucketWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Detects human body information, such as the confidence level and body bounding box, in an image.
//
// Description:
//
//	  Before you call this operation, make sure that an Intelligent Media Management (IMM) project is created. For information about how to create a project, see [CreateProject](https://help.aliyun.com/document_detail/478153.html).
//
//		- For information about the image encoding formats supported by this operation, see [Limits on images](https://help.aliyun.com/document_detail/475569.html).
//
// @param tmpReq - DetectImageBodiesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DetectImageBodiesResponse
func (client *Client) DetectImageBodiesWithOptions(tmpReq *DetectImageBodiesRequest, runtime *dara.RuntimeOptions) (_result *DetectImageBodiesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DetectImageBodiesShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CredentialConfig) {
		request.CredentialConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CredentialConfig, dara.String("CredentialConfig"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CredentialConfigShrink) {
		query["CredentialConfig"] = request.CredentialConfigShrink
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.Sensitivity) {
		query["Sensitivity"] = request.Sensitivity
	}

	if !dara.IsNil(request.SourceURI) {
		query["SourceURI"] = request.SourceURI
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DetectImageBodies"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DetectImageBodiesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Detects human body information, such as the confidence level and body bounding box, in an image.
//
// Description:
//
//	  Before you call this operation, make sure that an Intelligent Media Management (IMM) project is created. For information about how to create a project, see [CreateProject](https://help.aliyun.com/document_detail/478153.html).
//
//		- For information about the image encoding formats supported by this operation, see [Limits on images](https://help.aliyun.com/document_detail/475569.html).
//
// @param request - DetectImageBodiesRequest
//
// @return DetectImageBodiesResponse
func (client *Client) DetectImageBodies(request *DetectImageBodiesRequest) (_result *DetectImageBodiesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DetectImageBodiesResponse{}
	_body, _err := client.DetectImageBodiesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Detects the outline data, attributes, and license plate information of vehicles in an image. The vehicle attributes include the vehicle color (CarColor) and vehicle type (CarType). The license plate information includes the recognition content (Content) and plate frame (Boundary).
//
// Description:
//
//	For information about the image encoding formats supported by this operation, see [Limits](https://help.aliyun.com/document_detail/475569.html).
//
// @param tmpReq - DetectImageCarsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DetectImageCarsResponse
func (client *Client) DetectImageCarsWithOptions(tmpReq *DetectImageCarsRequest, runtime *dara.RuntimeOptions) (_result *DetectImageCarsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DetectImageCarsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CredentialConfig) {
		request.CredentialConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CredentialConfig, dara.String("CredentialConfig"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CredentialConfigShrink) {
		query["CredentialConfig"] = request.CredentialConfigShrink
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.SourceURI) {
		query["SourceURI"] = request.SourceURI
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DetectImageCars"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DetectImageCarsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Detects the outline data, attributes, and license plate information of vehicles in an image. The vehicle attributes include the vehicle color (CarColor) and vehicle type (CarType). The license plate information includes the recognition content (Content) and plate frame (Boundary).
//
// Description:
//
//	For information about the image encoding formats supported by this operation, see [Limits](https://help.aliyun.com/document_detail/475569.html).
//
// @param request - DetectImageCarsRequest
//
// @return DetectImageCarsResponse
func (client *Client) DetectImageCars(request *DetectImageCarsRequest) (_result *DetectImageCarsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DetectImageCarsResponse{}
	_body, _err := client.DetectImageCarsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Detects barcodes and QR codes in an image.
//
// Description:
//
//	For information about the image encoding formats supported by this operation, see [Limits on images](https://help.aliyun.com/document_detail/475569.html).
//
// @param tmpReq - DetectImageCodesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DetectImageCodesResponse
func (client *Client) DetectImageCodesWithOptions(tmpReq *DetectImageCodesRequest, runtime *dara.RuntimeOptions) (_result *DetectImageCodesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DetectImageCodesShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CredentialConfig) {
		request.CredentialConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CredentialConfig, dara.String("CredentialConfig"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CredentialConfigShrink) {
		query["CredentialConfig"] = request.CredentialConfigShrink
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.SourceURI) {
		query["SourceURI"] = request.SourceURI
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DetectImageCodes"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DetectImageCodesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Detects barcodes and QR codes in an image.
//
// Description:
//
//	For information about the image encoding formats supported by this operation, see [Limits on images](https://help.aliyun.com/document_detail/475569.html).
//
// @param request - DetectImageCodesRequest
//
// @return DetectImageCodesResponse
func (client *Client) DetectImageCodes(request *DetectImageCodesRequest) (_result *DetectImageCodesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DetectImageCodesResponse{}
	_body, _err := client.DetectImageCodesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Detects visually optimal cropping regions in an image at a specified aspect ratio by using AI model capabilities.
//
// @param tmpReq - DetectImageCroppingRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DetectImageCroppingResponse
func (client *Client) DetectImageCroppingWithOptions(tmpReq *DetectImageCroppingRequest, runtime *dara.RuntimeOptions) (_result *DetectImageCroppingResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DetectImageCroppingShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CredentialConfig) {
		request.CredentialConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CredentialConfig, dara.String("CredentialConfig"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.InclusionHints) {
		request.InclusionHintsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.InclusionHints, dara.String("InclusionHints"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AspectRatios) {
		query["AspectRatios"] = request.AspectRatios
	}

	if !dara.IsNil(request.CredentialConfigShrink) {
		query["CredentialConfig"] = request.CredentialConfigShrink
	}

	if !dara.IsNil(request.InclusionHintsShrink) {
		query["InclusionHints"] = request.InclusionHintsShrink
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.SourceURI) {
		query["SourceURI"] = request.SourceURI
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DetectImageCropping"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DetectImageCroppingResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Detects visually optimal cropping regions in an image at a specified aspect ratio by using AI model capabilities.
//
// @param request - DetectImageCroppingRequest
//
// @return DetectImageCroppingResponse
func (client *Client) DetectImageCropping(request *DetectImageCroppingRequest) (_result *DetectImageCroppingResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DetectImageCroppingResponse{}
	_body, _err := client.DetectImageCroppingWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Detects faces from an image, including face boundary information, attributes, and quality. The boundary information includes the distance from the y-coordinate of the vertex to the top edge (Top), distance from the x-coordinate of the vertex to the left edge (Left), height (Height), and width (Width). Face attributes include the age (Age), age standard deviation (AgeSD), gender (Gender), emotion (Emotion), mouth opening (Mouth), beard (Beard), hat wearing (Hat), mask wearing (Mask), glasses wearing (Glasses), head orientation (HeadPose), attractiveness (Attractive), and confidence levels for preceding attributes. Quality information includes the face quality score (FaceQuality) and face resolution (Sharpness).
//
// Description:
//
//	  Before you call this operation, make sure that you are familiar with the [billing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management (IMM).****
//
//		- For information about the image encoding formats supported by this operation, see [Limits](https://help.aliyun.com/document_detail/475569.html).
//
// @param tmpReq - DetectImageFacesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DetectImageFacesResponse
func (client *Client) DetectImageFacesWithOptions(tmpReq *DetectImageFacesRequest, runtime *dara.RuntimeOptions) (_result *DetectImageFacesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DetectImageFacesShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CredentialConfig) {
		request.CredentialConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CredentialConfig, dara.String("CredentialConfig"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CredentialConfigShrink) {
		query["CredentialConfig"] = request.CredentialConfigShrink
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.SourceURI) {
		query["SourceURI"] = request.SourceURI
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DetectImageFaces"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DetectImageFacesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Detects faces from an image, including face boundary information, attributes, and quality. The boundary information includes the distance from the y-coordinate of the vertex to the top edge (Top), distance from the x-coordinate of the vertex to the left edge (Left), height (Height), and width (Width). Face attributes include the age (Age), age standard deviation (AgeSD), gender (Gender), emotion (Emotion), mouth opening (Mouth), beard (Beard), hat wearing (Hat), mask wearing (Mask), glasses wearing (Glasses), head orientation (HeadPose), attractiveness (Attractive), and confidence levels for preceding attributes. Quality information includes the face quality score (FaceQuality) and face resolution (Sharpness).
//
// Description:
//
//	  Before you call this operation, make sure that you are familiar with the [billing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management (IMM).****
//
//		- For information about the image encoding formats supported by this operation, see [Limits](https://help.aliyun.com/document_detail/475569.html).
//
// @param request - DetectImageFacesRequest
//
// @return DetectImageFacesResponse
func (client *Client) DetectImageFaces(request *DetectImageFacesRequest) (_result *DetectImageFacesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DetectImageFacesResponse{}
	_body, _err := client.DetectImageFacesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Detects scene, object, and event information in an image. Scene information includes natural landscapes, daily life, and disasters. Event information includes talent shows, office events, performances, and production events. Object information includes tableware, electronics, furniture, and transportation. The DetectImageLabels operation supports more than 30 different categories and thousands of labels.
//
// Description:
//
// - Before you call this operation, make sure that you are familiar with the [billing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management (IMM).\\*\\*\\*\\*
//
// - Make sure that an IMM [project](https://help.aliyun.com/document_detail/478273.html) is created. For information about how to create a project, see [CreateProject](https://help.aliyun.com/document_detail/478153.html).
//
// - For more information about the features of this operation, see [Image label detection](https://help.aliyun.com/document_detail/477179.html).
//
// - For more information about the input images supported by this operation, see [Limits on images](https://help.aliyun.com/document_detail/475569.html).
//
// @param tmpReq - DetectImageLabelsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DetectImageLabelsResponse
func (client *Client) DetectImageLabelsWithOptions(tmpReq *DetectImageLabelsRequest, runtime *dara.RuntimeOptions) (_result *DetectImageLabelsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DetectImageLabelsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CredentialConfig) {
		request.CredentialConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CredentialConfig, dara.String("CredentialConfig"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CredentialConfigShrink) {
		query["CredentialConfig"] = request.CredentialConfigShrink
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.SourceURI) {
		query["SourceURI"] = request.SourceURI
	}

	if !dara.IsNil(request.Threshold) {
		query["Threshold"] = request.Threshold
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DetectImageLabels"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DetectImageLabelsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Detects scene, object, and event information in an image. Scene information includes natural landscapes, daily life, and disasters. Event information includes talent shows, office events, performances, and production events. Object information includes tableware, electronics, furniture, and transportation. The DetectImageLabels operation supports more than 30 different categories and thousands of labels.
//
// Description:
//
// - Before you call this operation, make sure that you are familiar with the [billing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management (IMM).\\*\\*\\*\\*
//
// - Make sure that an IMM [project](https://help.aliyun.com/document_detail/478273.html) is created. For information about how to create a project, see [CreateProject](https://help.aliyun.com/document_detail/478153.html).
//
// - For more information about the features of this operation, see [Image label detection](https://help.aliyun.com/document_detail/477179.html).
//
// - For more information about the input images supported by this operation, see [Limits on images](https://help.aliyun.com/document_detail/475569.html).
//
// @param request - DetectImageLabelsRequest
//
// @return DetectImageLabelsResponse
func (client *Client) DetectImageLabels(request *DetectImageLabelsRequest) (_result *DetectImageLabelsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DetectImageLabelsResponse{}
	_body, _err := client.DetectImageLabelsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Evaluates the visual quality of an image based on subjective aesthetics, considering factors such as composition, brightness, contrast, color, and clarity. This feature returns an image quality score ranging from 0 to 1, where a higher score indicates better visual quality.
//
// Description:
//
// - **Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/88317.html) of Intelligent Media Management.**
//
// - Before you call this operation, make sure that an available project ([Project](https://help.aliyun.com/document_detail/478273.html)) exists in the current region. For more information, see [Project management](https://help.aliyun.com/document_detail/478152.html).
//
// - For more information about the input images supported by this feature, see [Image limits](https://help.aliyun.com/document_detail/475569.html).
//
// @param tmpReq - DetectImageScoreRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DetectImageScoreResponse
func (client *Client) DetectImageScoreWithOptions(tmpReq *DetectImageScoreRequest, runtime *dara.RuntimeOptions) (_result *DetectImageScoreResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DetectImageScoreShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CredentialConfig) {
		request.CredentialConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CredentialConfig, dara.String("CredentialConfig"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CredentialConfigShrink) {
		query["CredentialConfig"] = request.CredentialConfigShrink
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.SourceURI) {
		query["SourceURI"] = request.SourceURI
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DetectImageScore"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DetectImageScoreResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Evaluates the visual quality of an image based on subjective aesthetics, considering factors such as composition, brightness, contrast, color, and clarity. This feature returns an image quality score ranging from 0 to 1, where a higher score indicates better visual quality.
//
// Description:
//
// - **Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/88317.html) of Intelligent Media Management.**
//
// - Before you call this operation, make sure that an available project ([Project](https://help.aliyun.com/document_detail/478273.html)) exists in the current region. For more information, see [Project management](https://help.aliyun.com/document_detail/478152.html).
//
// - For more information about the input images supported by this feature, see [Image limits](https://help.aliyun.com/document_detail/475569.html).
//
// @param request - DetectImageScoreRequest
//
// @return DetectImageScoreResponse
func (client *Client) DetectImageScore(request *DetectImageScoreRequest) (_result *DetectImageScoreResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DetectImageScoreResponse{}
	_body, _err := client.DetectImageScoreWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Recognizes and extracts text content from an image.
//
// Description:
//
//	  Before you call this operation, make sure that you are familiar with the [billing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management (IMM).****
//
//		- The size of the image cannot exceed 20 MB.
//
//		- The shortest side of the image is not less than 20 px, and the longest side is not more than 30,000 px.
//
//		- The aspect ratio of the image is less than 1:2.
//
//		- We recommend that you do not use an image that is smaller than 15 px × 15 px in size. Otherwise, the recognition rate is low.
//
// @param tmpReq - DetectImageTextsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DetectImageTextsResponse
func (client *Client) DetectImageTextsWithOptions(tmpReq *DetectImageTextsRequest, runtime *dara.RuntimeOptions) (_result *DetectImageTextsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DetectImageTextsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CredentialConfig) {
		request.CredentialConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CredentialConfig, dara.String("CredentialConfig"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CredentialConfigShrink) {
		query["CredentialConfig"] = request.CredentialConfigShrink
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.SourceURI) {
		query["SourceURI"] = request.SourceURI
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DetectImageTexts"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DetectImageTextsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Recognizes and extracts text content from an image.
//
// Description:
//
//	  Before you call this operation, make sure that you are familiar with the [billing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management (IMM).****
//
//		- The size of the image cannot exceed 20 MB.
//
//		- The shortest side of the image is not less than 20 px, and the longest side is not more than 30,000 px.
//
//		- The aspect ratio of the image is less than 1:2.
//
//		- We recommend that you do not use an image that is smaller than 15 px × 15 px in size. Otherwise, the recognition rate is low.
//
// @param request - DetectImageTextsRequest
//
// @return DetectImageTextsResponse
func (client *Client) DetectImageTexts(request *DetectImageTextsRequest) (_result *DetectImageTextsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DetectImageTextsResponse{}
	_body, _err := client.DetectImageTextsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the metadata of a media file, including media format information and media stream information.
//
// Description:
//
// - **Before you use this operation, make sure that you are familiar with the billing of Intelligent Media Management (IMM) and its [pricing](https://help.aliyun.com/document_detail/88317.html).**
//
// - Before you call this operation, make sure that a project is available in the current region. For more information, see [Project management](https://help.aliyun.com/document_detail/478152.html).
//
// @param tmpReq - DetectMediaMetaRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DetectMediaMetaResponse
func (client *Client) DetectMediaMetaWithOptions(tmpReq *DetectMediaMetaRequest, runtime *dara.RuntimeOptions) (_result *DetectMediaMetaResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DetectMediaMetaShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CredentialConfig) {
		request.CredentialConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CredentialConfig, dara.String("CredentialConfig"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CredentialConfigShrink) {
		query["CredentialConfig"] = request.CredentialConfigShrink
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.SourceURI) {
		query["SourceURI"] = request.SourceURI
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DetectMediaMeta"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DetectMediaMetaResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the metadata of a media file, including media format information and media stream information.
//
// Description:
//
// - **Before you use this operation, make sure that you are familiar with the billing of Intelligent Media Management (IMM) and its [pricing](https://help.aliyun.com/document_detail/88317.html).**
//
// - Before you call this operation, make sure that a project is available in the current region. For more information, see [Project management](https://help.aliyun.com/document_detail/478152.html).
//
// @param request - DetectMediaMetaRequest
//
// @return DetectMediaMetaResponse
func (client *Client) DetectMediaMeta(request *DetectMediaMetaRequest) (_result *DetectMediaMetaResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DetectMediaMetaResponse{}
	_body, _err := client.DetectMediaMetaWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Detects whether the specified text content contains non-compliant content such as pornography, advertising, spam, political content, or abuse.
//
// Description:
//
// - **Before you use this API operation, make sure that you fully understand the billing method and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// > Text compliance detection supports only Chinese.
//
// @param request - DetectTextAnomalyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DetectTextAnomalyResponse
func (client *Client) DetectTextAnomalyWithOptions(request *DetectTextAnomalyRequest, runtime *dara.RuntimeOptions) (_result *DetectTextAnomalyResponse, _err error) {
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

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DetectTextAnomaly"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DetectTextAnomalyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Detects whether the specified text content contains non-compliant content such as pornography, advertising, spam, political content, or abuse.
//
// Description:
//
// - **Before you use this API operation, make sure that you fully understand the billing method and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// > Text compliance detection supports only Chinese.
//
// @param request - DetectTextAnomalyRequest
//
// @return DetectTextAnomalyResponse
func (client *Client) DetectTextAnomaly(request *DetectTextAnomalyRequest) (_result *DetectTextAnomalyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DetectTextAnomalyResponse{}
	_body, _err := client.DetectTextAnomalyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Embeds specific textual information into an image as watermarks. These watermarks are visually imperceptible and do not affect the aesthetics of the image or the integrity of the original data. The watermarks can be extracted by using the CreateDecodeBlindWatermarkTask operation.
//
// Description:
//
//	  Before you call this operation, make sure that you are familiar with the billing of Intelligent Media Management (IMM).
//
//		- Make sure that an IMM project is created. For information about how to create a project, see [CreateProject](https://help.aliyun.com/document_detail/478153.html).
//
//		- You can embed only text as blind watermarks to an image.
//
//		- The format of the output image is the same as that of the input image.
//
//		- A blind watermark can still be extracted even if attacks, such as compression, scaling, cropping, and color transformation, are performed on the image.
//
//		- Pure black and white images and images with low resolution (roughly less than 200 px × 200 px,) are not supported.
//
// @param request - EncodeBlindWatermarkRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EncodeBlindWatermarkResponse
func (client *Client) EncodeBlindWatermarkWithOptions(request *EncodeBlindWatermarkRequest, runtime *dara.RuntimeOptions) (_result *EncodeBlindWatermarkResponse, _err error) {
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

	if !dara.IsNil(request.ImageQuality) {
		query["ImageQuality"] = request.ImageQuality
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.SourceURI) {
		query["SourceURI"] = request.SourceURI
	}

	if !dara.IsNil(request.StrengthLevel) {
		query["StrengthLevel"] = request.StrengthLevel
	}

	if !dara.IsNil(request.TargetURI) {
		query["TargetURI"] = request.TargetURI
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EncodeBlindWatermark"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EncodeBlindWatermarkResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Embeds specific textual information into an image as watermarks. These watermarks are visually imperceptible and do not affect the aesthetics of the image or the integrity of the original data. The watermarks can be extracted by using the CreateDecodeBlindWatermarkTask operation.
//
// Description:
//
//	  Before you call this operation, make sure that you are familiar with the billing of Intelligent Media Management (IMM).
//
//		- Make sure that an IMM project is created. For information about how to create a project, see [CreateProject](https://help.aliyun.com/document_detail/478153.html).
//
//		- You can embed only text as blind watermarks to an image.
//
//		- The format of the output image is the same as that of the input image.
//
//		- A blind watermark can still be extracted even if attacks, such as compression, scaling, cropping, and color transformation, are performed on the image.
//
//		- Pure black and white images and images with low resolution (roughly less than 200 px × 200 px,) are not supported.
//
// @param request - EncodeBlindWatermarkRequest
//
// @return EncodeBlindWatermarkResponse
func (client *Client) EncodeBlindWatermark(request *EncodeBlindWatermarkRequest) (_result *EncodeBlindWatermarkResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EncodeBlindWatermarkResponse{}
	_body, _err := client.EncodeBlindWatermarkWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// # Extract text from the document
//
// Description:
//
// - **Before using this interface, please make sure you fully understand the billing method and [pricing](https://help.aliyun.com/document_detail/88317.html) of the Intelligent Media Management product.**
//
// - Before calling this interface, ensure that there is an available project ([Project](https://help.aliyun.com/document_detail/478273.html)) in the current Region. For more details, see [Project Management](https://help.aliyun.com/document_detail/478152.html).
//
// - Supports common Word, Excel, PPT, PDF, and TXT documents.
//
// - The file size must not exceed 200 MB. The extracted plain text file size should not exceed 2 MB (approximately 600,000 Chinese characters).
//
//	Notice: If the document format is complex or the text volume is too large, a timeout error may occur. In such scenarios, it is recommended to use the [CreateOfficeConversionTask](478228) interface and specify the output format as txt to achieve similar functionality.
//
// @param tmpReq - ExtractDocumentTextRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ExtractDocumentTextResponse
func (client *Client) ExtractDocumentTextWithOptions(tmpReq *ExtractDocumentTextRequest, runtime *dara.RuntimeOptions) (_result *ExtractDocumentTextResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ExtractDocumentTextShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CredentialConfig) {
		request.CredentialConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CredentialConfig, dara.String("CredentialConfig"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CredentialConfigShrink) {
		query["CredentialConfig"] = request.CredentialConfigShrink
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.SourceType) {
		query["SourceType"] = request.SourceType
	}

	if !dara.IsNil(request.SourceURI) {
		query["SourceURI"] = request.SourceURI
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ExtractDocumentText"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ExtractDocumentTextResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// # Extract text from the document
//
// Description:
//
// - **Before using this interface, please make sure you fully understand the billing method and [pricing](https://help.aliyun.com/document_detail/88317.html) of the Intelligent Media Management product.**
//
// - Before calling this interface, ensure that there is an available project ([Project](https://help.aliyun.com/document_detail/478273.html)) in the current Region. For more details, see [Project Management](https://help.aliyun.com/document_detail/478152.html).
//
// - Supports common Word, Excel, PPT, PDF, and TXT documents.
//
// - The file size must not exceed 200 MB. The extracted plain text file size should not exceed 2 MB (approximately 600,000 Chinese characters).
//
//	Notice: If the document format is complex or the text volume is too large, a timeout error may occur. In such scenarios, it is recommended to use the [CreateOfficeConversionTask](478228) interface and specify the output format as txt to achieve similar functionality.
//
// @param request - ExtractDocumentTextRequest
//
// @return ExtractDocumentTextResponse
func (client *Client) ExtractDocumentText(request *ExtractDocumentTextRequest) (_result *ExtractDocumentTextResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ExtractDocumentTextResponse{}
	_body, _err := client.ExtractDocumentTextWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the extracted file metadata, including fields such as the file name, tags, path, and custom tags. The metadata of a file is returned if the value of at least one field in the file metadata matches the specified string.
//
// Description:
//
// - **Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// - Before you call this operation, make sure that you have indexed files into a dataset by using bindings ([CreateBinding](https://help.aliyun.com/document_detail/478202.html)) or active indexing ([IndexFileMeta](https://help.aliyun.com/document_detail/478166.html) or [BatchIndexFileMeta](https://help.aliyun.com/document_detail/478167.html)).
//
// - The returned results are for reference only. Depending on the [workflow template configuration](https://help.aliyun.com/document_detail/466304.html), the categories and content of the obtained file metadata may differ from the examples. If you have any questions, join the DingTalk group for feedback. For the DingTalk group ID, refer to [Contact us](https://help.aliyun.com/document_detail/84454.html).
//
// - For the fields that participate in the search, refer to the [list of supported fields and operators](https://help.aliyun.com/document_detail/2743991.html).
//
// @param tmpReq - FuzzyQueryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return FuzzyQueryResponse
func (client *Client) FuzzyQueryWithOptions(tmpReq *FuzzyQueryRequest, runtime *dara.RuntimeOptions) (_result *FuzzyQueryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &FuzzyQueryShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.WithFields) {
		request.WithFieldsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.WithFields, dara.String("WithFields"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.DatasetName) {
		query["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.Order) {
		query["Order"] = request.Order
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.Query) {
		query["Query"] = request.Query
	}

	if !dara.IsNil(request.Sort) {
		query["Sort"] = request.Sort
	}

	if !dara.IsNil(request.WithFieldsShrink) {
		query["WithFields"] = request.WithFieldsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("FuzzyQuery"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &FuzzyQueryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the extracted file metadata, including fields such as the file name, tags, path, and custom tags. The metadata of a file is returned if the value of at least one field in the file metadata matches the specified string.
//
// Description:
//
// - **Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// - Before you call this operation, make sure that you have indexed files into a dataset by using bindings ([CreateBinding](https://help.aliyun.com/document_detail/478202.html)) or active indexing ([IndexFileMeta](https://help.aliyun.com/document_detail/478166.html) or [BatchIndexFileMeta](https://help.aliyun.com/document_detail/478167.html)).
//
// - The returned results are for reference only. Depending on the [workflow template configuration](https://help.aliyun.com/document_detail/466304.html), the categories and content of the obtained file metadata may differ from the examples. If you have any questions, join the DingTalk group for feedback. For the DingTalk group ID, refer to [Contact us](https://help.aliyun.com/document_detail/84454.html).
//
// - For the fields that participate in the search, refer to the [list of supported fields and operators](https://help.aliyun.com/document_detail/2743991.html).
//
// @param request - FuzzyQueryRequest
//
// @return FuzzyQueryResponse
func (client *Client) FuzzyQuery(request *FuzzyQueryRequest) (_result *FuzzyQueryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &FuzzyQueryResponse{}
	_body, _err := client.FuzzyQueryWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a just-in-time transcoding playlist that generates an M3U8 file from a video file, enables instant playback after playlist generation, and performs on-demand transcoding based on playback progress. Compared with offline transcoding, this significantly reduces transcoding wait time and greatly lowers transcoding and storage costs.
//
// Description:
//
// - **Before using this operation, make sure that you fully understand the billing of Intelligent Media Management and its [pricing](https://help.aliyun.com/document_detail/88317.html).**
//
// - Before invoking this operation, make sure that an active project exists in the current region. For details, see [Project management](https://help.aliyun.com/document_detail/478152.html).
//
// - By default, this operation processes only one video, audio, or subtitle stream. You can configure the number of video, audio, and subtitle streams to process.
//
// <notice>The Video, Audio, and Subtitle parameters under Targets cannot all be empty. An empty value indicates that the corresponding processing is disabled. For example, if Video is empty, video processing is disabled and the output TS files do not contain a video stream.</notice>
//
// - This operation requires the source video to have a minimum duration of approximately 0.x seconds, which varies depending on the output frame rate.
//
// - This operation supports generating both Media Playlists and Master Playlists. Pay attention to the metric descriptions in this document.
//
// - This is a synchronous operation. Synchronous or asynchronous transcoding is triggered only during playback or pre-transcoding. You can set the [Notification](https://help.aliyun.com/document_detail/2743997.html) message notification parameter to obtain the transcoding task result through message notifications.
//
// - For more information about this feature, see [Just-in-time transcoding](https://help.aliyun.com/document_detail/477192.html).
//
// - The data processing capability of OSS also provides a playlist generation feature, but it only supports generating Media Playlists with simplified parameters. For details, see [Generate a playlist](https://help.aliyun.com/document_detail/2709281.html) in OSS data processing.
//
// @param tmpReq - GenerateVideoPlaylistRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GenerateVideoPlaylistResponse
func (client *Client) GenerateVideoPlaylistWithOptions(tmpReq *GenerateVideoPlaylistRequest, runtime *dara.RuntimeOptions) (_result *GenerateVideoPlaylistResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GenerateVideoPlaylistShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CredentialConfig) {
		request.CredentialConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CredentialConfig, dara.String("CredentialConfig"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Notification) {
		request.NotificationShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Notification, dara.String("Notification"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.SourceSubtitles) {
		request.SourceSubtitlesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.SourceSubtitles, dara.String("SourceSubtitles"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Tags) {
		request.TagsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Tags, dara.String("Tags"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Targets) {
		request.TargetsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Targets, dara.String("Targets"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CredentialConfigShrink) {
		query["CredentialConfig"] = request.CredentialConfigShrink
	}

	if !dara.IsNil(request.MasterURI) {
		query["MasterURI"] = request.MasterURI
	}

	if !dara.IsNil(request.NotificationShrink) {
		query["Notification"] = request.NotificationShrink
	}

	if !dara.IsNil(request.OverwritePolicy) {
		query["OverwritePolicy"] = request.OverwritePolicy
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.SourceDuration) {
		query["SourceDuration"] = request.SourceDuration
	}

	if !dara.IsNil(request.SourceStartTime) {
		query["SourceStartTime"] = request.SourceStartTime
	}

	if !dara.IsNil(request.SourceSubtitlesShrink) {
		query["SourceSubtitles"] = request.SourceSubtitlesShrink
	}

	if !dara.IsNil(request.SourceURI) {
		query["SourceURI"] = request.SourceURI
	}

	if !dara.IsNil(request.TagsShrink) {
		query["Tags"] = request.TagsShrink
	}

	if !dara.IsNil(request.TargetsShrink) {
		query["Targets"] = request.TargetsShrink
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GenerateVideoPlaylist"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GenerateVideoPlaylistResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a just-in-time transcoding playlist that generates an M3U8 file from a video file, enables instant playback after playlist generation, and performs on-demand transcoding based on playback progress. Compared with offline transcoding, this significantly reduces transcoding wait time and greatly lowers transcoding and storage costs.
//
// Description:
//
// - **Before using this operation, make sure that you fully understand the billing of Intelligent Media Management and its [pricing](https://help.aliyun.com/document_detail/88317.html).**
//
// - Before invoking this operation, make sure that an active project exists in the current region. For details, see [Project management](https://help.aliyun.com/document_detail/478152.html).
//
// - By default, this operation processes only one video, audio, or subtitle stream. You can configure the number of video, audio, and subtitle streams to process.
//
// <notice>The Video, Audio, and Subtitle parameters under Targets cannot all be empty. An empty value indicates that the corresponding processing is disabled. For example, if Video is empty, video processing is disabled and the output TS files do not contain a video stream.</notice>
//
// - This operation requires the source video to have a minimum duration of approximately 0.x seconds, which varies depending on the output frame rate.
//
// - This operation supports generating both Media Playlists and Master Playlists. Pay attention to the metric descriptions in this document.
//
// - This is a synchronous operation. Synchronous or asynchronous transcoding is triggered only during playback or pre-transcoding. You can set the [Notification](https://help.aliyun.com/document_detail/2743997.html) message notification parameter to obtain the transcoding task result through message notifications.
//
// - For more information about this feature, see [Just-in-time transcoding](https://help.aliyun.com/document_detail/477192.html).
//
// - The data processing capability of OSS also provides a playlist generation feature, but it only supports generating Media Playlists with simplified parameters. For details, see [Generate a playlist](https://help.aliyun.com/document_detail/2709281.html) in OSS data processing.
//
// @param request - GenerateVideoPlaylistRequest
//
// @return GenerateVideoPlaylistResponse
func (client *Client) GenerateVideoPlaylist(request *GenerateVideoPlaylistRequest) (_result *GenerateVideoPlaylistResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GenerateVideoPlaylistResponse{}
	_body, _err := client.GenerateVideoPlaylistWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the preview and editing credentials for a document.
//
// Description:
//
// - **Before you use this operation, make sure that you are familiar with the billing of Intelligent Media Management. For more information, see [Pricing](https://help.aliyun.com/document_detail/477042.html)**.
//
// - Do not perform cross-border access on OSS files. For example, if a file is stored in a bucket in the Singapore region, do not initiate preview, read, or download requests from the Chinese mainland. In such scenarios, the network link quality is significantly affected by the cross-border network environment, which may cause increased access latency, preview failures, download interruptions, or unstable connections. Network stability and access experience cannot be guaranteed. Make sure that the access point and the bucket are in the same region to avoid uncertainties caused by cross-border access.
//
// - The access credential expires in 30 minutes, and the refresh credential expires in 1 day.
//
// - The returned expiration time is in UTC, which is 8 hours behind UTC+8.
//
// - Supported input file formats:
//
//   - Word documents: doc, docx, txt, dot, wps, wpt, dotx, docm, dotm, and rtf.
//
//   - Presentation documents (PPT): ppt, pptx, pptm, ppsx, ppsm, pps, potx, potm, dpt, and dps.
//
//   - Excel documents: et, xls, xlt, xlsx, xlsm, xltx, xltm, and csv.
//
//   - PDF documents: pdf.
//
// - The maximum supported file size is 200 MB.
//
// - The maximum supported number of document pages is 5,000.
//
// - For projects created before December 1, 2023, billing is based on the number of document opens. Currently, billing is based on the number of API calls. To switch to the new billing mode, create a new project. Note that each API call can be used by only one user. If the call is reused, only the last user can access the document normally, and the access permissions of other users are revoked.
//
// - Activate Message Service (MNS) in the same region as Intelligent Media Management, create a topic and a queue, and configure a subscription. You can pass in the MNS topic name by using the NotifyTopicName parameter to receive message notifications about file saves. For more information about the MNS SDK, see [Receive and delete messages](https://help.aliyun.com/document_detail/32449.html).
//
// For an example of the JSON format of the Message field in file save message notifications, see [WebOffice message notification format](https://help.aliyun.com/document_detail/2743999.html).
//
// > To use the versioning feature, you must first enable versioning in OSS and then set the History parameter to true.
//
// >.
//
// @param tmpReq - GenerateWebofficeTokenRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GenerateWebofficeTokenResponse
func (client *Client) GenerateWebofficeTokenWithOptions(tmpReq *GenerateWebofficeTokenRequest, runtime *dara.RuntimeOptions) (_result *GenerateWebofficeTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GenerateWebofficeTokenShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CredentialConfig) {
		request.CredentialConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CredentialConfig, dara.String("CredentialConfig"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Notification) {
		request.NotificationShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Notification, dara.String("Notification"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Permission) {
		request.PermissionShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Permission, dara.String("Permission"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.User) {
		request.UserShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.User, dara.String("User"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Watermark) {
		request.WatermarkShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Watermark, dara.String("Watermark"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CachePreview) {
		query["CachePreview"] = request.CachePreview
	}

	if !dara.IsNil(request.CredentialConfigShrink) {
		query["CredentialConfig"] = request.CredentialConfigShrink
	}

	if !dara.IsNil(request.ExternalUploaded) {
		query["ExternalUploaded"] = request.ExternalUploaded
	}

	if !dara.IsNil(request.Filename) {
		query["Filename"] = request.Filename
	}

	if !dara.IsNil(request.Hidecmb) {
		query["Hidecmb"] = request.Hidecmb
	}

	if !dara.IsNil(request.NotificationShrink) {
		query["Notification"] = request.NotificationShrink
	}

	if !dara.IsNil(request.NotifyTopicName) {
		query["NotifyTopicName"] = request.NotifyTopicName
	}

	if !dara.IsNil(request.Password) {
		query["Password"] = request.Password
	}

	if !dara.IsNil(request.PermissionShrink) {
		query["Permission"] = request.PermissionShrink
	}

	if !dara.IsNil(request.PreviewPages) {
		query["PreviewPages"] = request.PreviewPages
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.Referer) {
		query["Referer"] = request.Referer
	}

	if !dara.IsNil(request.SourceURI) {
		query["SourceURI"] = request.SourceURI
	}

	if !dara.IsNil(request.UserShrink) {
		query["User"] = request.UserShrink
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	if !dara.IsNil(request.WatermarkShrink) {
		query["Watermark"] = request.WatermarkShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GenerateWebofficeToken"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GenerateWebofficeTokenResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the preview and editing credentials for a document.
//
// Description:
//
// - **Before you use this operation, make sure that you are familiar with the billing of Intelligent Media Management. For more information, see [Pricing](https://help.aliyun.com/document_detail/477042.html)**.
//
// - Do not perform cross-border access on OSS files. For example, if a file is stored in a bucket in the Singapore region, do not initiate preview, read, or download requests from the Chinese mainland. In such scenarios, the network link quality is significantly affected by the cross-border network environment, which may cause increased access latency, preview failures, download interruptions, or unstable connections. Network stability and access experience cannot be guaranteed. Make sure that the access point and the bucket are in the same region to avoid uncertainties caused by cross-border access.
//
// - The access credential expires in 30 minutes, and the refresh credential expires in 1 day.
//
// - The returned expiration time is in UTC, which is 8 hours behind UTC+8.
//
// - Supported input file formats:
//
//   - Word documents: doc, docx, txt, dot, wps, wpt, dotx, docm, dotm, and rtf.
//
//   - Presentation documents (PPT): ppt, pptx, pptm, ppsx, ppsm, pps, potx, potm, dpt, and dps.
//
//   - Excel documents: et, xls, xlt, xlsx, xlsm, xltx, xltm, and csv.
//
//   - PDF documents: pdf.
//
// - The maximum supported file size is 200 MB.
//
// - The maximum supported number of document pages is 5,000.
//
// - For projects created before December 1, 2023, billing is based on the number of document opens. Currently, billing is based on the number of API calls. To switch to the new billing mode, create a new project. Note that each API call can be used by only one user. If the call is reused, only the last user can access the document normally, and the access permissions of other users are revoked.
//
// - Activate Message Service (MNS) in the same region as Intelligent Media Management, create a topic and a queue, and configure a subscription. You can pass in the MNS topic name by using the NotifyTopicName parameter to receive message notifications about file saves. For more information about the MNS SDK, see [Receive and delete messages](https://help.aliyun.com/document_detail/32449.html).
//
// For an example of the JSON format of the Message field in file save message notifications, see [WebOffice message notification format](https://help.aliyun.com/document_detail/2743999.html).
//
// > To use the versioning feature, you must first enable versioning in OSS and then set the History parameter to true.
//
// >.
//
// @param request - GenerateWebofficeTokenRequest
//
// @return GenerateWebofficeTokenResponse
func (client *Client) GenerateWebofficeToken(request *GenerateWebofficeTokenRequest) (_result *GenerateWebofficeTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GenerateWebofficeTokenResponse{}
	_body, _err := client.GenerateWebofficeTokenWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the information about a batch processing task.
//
// @param request - GetBatchRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetBatchResponse
func (client *Client) GetBatchWithOptions(request *GetBatchRequest, runtime *dara.RuntimeOptions) (_result *GetBatchResponse, _err error) {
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

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetBatch"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetBatchResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the information about a batch processing task.
//
// @param request - GetBatchRequest
//
// @return GetBatchResponse
func (client *Client) GetBatch(request *GetBatchRequest) (_result *GetBatchResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetBatchResponse{}
	_body, _err := client.GetBatchWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of the binding relationship between a specified dataset and an Object Storage Service (OSS) bucket.
//
// Description:
//
// - **Ensure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management before you call this operation.**
//
// - Ensure that you have created the corresponding binding relationship by calling the [CreateBinding](https://help.aliyun.com/document_detail/478202.html) operation.
//
// @param request - GetBindingRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetBindingResponse
func (client *Client) GetBindingWithOptions(request *GetBindingRequest, runtime *dara.RuntimeOptions) (_result *GetBindingResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DatasetName) {
		query["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.URI) {
		query["URI"] = request.URI
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetBinding"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetBindingResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of the binding relationship between a specified dataset and an Object Storage Service (OSS) bucket.
//
// Description:
//
// - **Ensure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management before you call this operation.**
//
// - Ensure that you have created the corresponding binding relationship by calling the [CreateBinding](https://help.aliyun.com/document_detail/478202.html) operation.
//
// @param request - GetBindingRequest
//
// @return GetBindingResponse
func (client *Client) GetBinding(request *GetBindingRequest) (_result *GetBindingResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetBindingResponse{}
	_body, _err := client.GetBindingWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Deprecated: OpenAPI GetDRMLicense is deprecated
//
// Summary:
//
// drmlicense获取
//
// @param request - GetDRMLicenseRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDRMLicenseResponse
func (client *Client) GetDRMLicenseWithOptions(request *GetDRMLicenseRequest, runtime *dara.RuntimeOptions) (_result *GetDRMLicenseResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.KeyId) {
		query["KeyId"] = request.KeyId
	}

	if !dara.IsNil(request.NotifyEndpoint) {
		query["NotifyEndpoint"] = request.NotifyEndpoint
	}

	if !dara.IsNil(request.NotifyTopicName) {
		query["NotifyTopicName"] = request.NotifyTopicName
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.ProtectionSystem) {
		query["ProtectionSystem"] = request.ProtectionSystem
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDRMLicense"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDRMLicenseResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Deprecated: OpenAPI GetDRMLicense is deprecated
//
// Summary:
//
// drmlicense获取
//
// @param request - GetDRMLicenseRequest
//
// @return GetDRMLicenseResponse
// Deprecated
func (client *Client) GetDRMLicense(request *GetDRMLicenseRequest) (_result *GetDRMLicenseResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetDRMLicenseResponse{}
	_body, _err := client.GetDRMLicenseWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the information of a dataset.
//
// Description:
//
// - **Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// - You can obtain real-time file statistics information when you query dataset information. This feature is enabled through parameter settings. For more details, see the request parameters section.
//
// @param request - GetDatasetRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDatasetResponse
func (client *Client) GetDatasetWithOptions(request *GetDatasetRequest, runtime *dara.RuntimeOptions) (_result *GetDatasetResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DatasetName) {
		query["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.WithStatistics) {
		query["WithStatistics"] = request.WithStatistics
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDataset"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDatasetResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the information of a dataset.
//
// Description:
//
// - **Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// - You can obtain real-time file statistics information when you query dataset information. This feature is enabled through parameter settings. For more details, see the request parameters section.
//
// @param request - GetDatasetRequest
//
// @return GetDatasetResponse
func (client *Client) GetDataset(request *GetDatasetRequest) (_result *GetDatasetResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetDatasetResponse{}
	_body, _err := client.GetDatasetWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the result of an image blind watermark extraction task.
//
// Description:
//
// - Before calling this operation, ensure that you have created a project in Intelligent Media Management. For more information, see [Create a project](https://help.aliyun.com/document_detail/478153.html).
//
// - Before calling this operation, ensure that you have created an image blind watermark extraction task and obtained the `TaskId` of the task.
//
// @param request - GetDecodeBlindWatermarkResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDecodeBlindWatermarkResultResponse
func (client *Client) GetDecodeBlindWatermarkResultWithOptions(request *GetDecodeBlindWatermarkResultRequest, runtime *dara.RuntimeOptions) (_result *GetDecodeBlindWatermarkResultResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.TaskId) {
		query["TaskId"] = request.TaskId
	}

	if !dara.IsNil(request.TaskType) {
		query["TaskType"] = request.TaskType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDecodeBlindWatermarkResult"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDecodeBlindWatermarkResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the result of an image blind watermark extraction task.
//
// Description:
//
// - Before calling this operation, ensure that you have created a project in Intelligent Media Management. For more information, see [Create a project](https://help.aliyun.com/document_detail/478153.html).
//
// - Before calling this operation, ensure that you have created an image blind watermark extraction task and obtained the `TaskId` of the task.
//
// @param request - GetDecodeBlindWatermarkResultRequest
//
// @return GetDecodeBlindWatermarkResultResponse
func (client *Client) GetDecodeBlindWatermarkResult(request *GetDecodeBlindWatermarkResultRequest) (_result *GetDecodeBlindWatermarkResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetDecodeBlindWatermarkResultResponse{}
	_body, _err := client.GetDecodeBlindWatermarkResultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the basic information of a face group, including the creation time, number of photos, and group cover.
//
// Description:
//
// - **Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// - Before you call this operation, make sure that you have grouped all faces in the dataset ([CreateDataset](~~CreateDataset~~)) by creating a face clustering task ([CreateFigureClusteringTask](~~CreateFigureClusteringTask~~)).
//
// @param request - GetFigureClusterRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetFigureClusterResponse
func (client *Client) GetFigureClusterWithOptions(request *GetFigureClusterRequest, runtime *dara.RuntimeOptions) (_result *GetFigureClusterResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DatasetName) {
		query["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.ObjectId) {
		query["ObjectId"] = request.ObjectId
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetFigureCluster"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetFigureClusterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the basic information of a face group, including the creation time, number of photos, and group cover.
//
// Description:
//
// - **Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// - Before you call this operation, make sure that you have grouped all faces in the dataset ([CreateDataset](~~CreateDataset~~)) by creating a face clustering task ([CreateFigureClusteringTask](~~CreateFigureClusteringTask~~)).
//
// @param request - GetFigureClusterRequest
//
// @return GetFigureClusterResponse
func (client *Client) GetFigureCluster(request *GetFigureClusterRequest) (_result *GetFigureClusterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetFigureClusterResponse{}
	_body, _err := client.GetFigureClusterWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the metadata of indexed files in a dataset.
//
// Description:
//
// - **Before calling this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// - Before calling this operation, make sure that you have indexed the files into a dataset by using the binding method ([CreateBinding](https://help.aliyun.com/document_detail/478202.html)) or the active indexing method ([IndexFileMeta](https://help.aliyun.com/document_detail/478166.html) or [BatchIndexFileMeta](https://help.aliyun.com/document_detail/478167.html)).
//
// - The response is only an example. The categories and content of the retrieved file metadata may vary from the example based on the [workflow template configuration](https://help.aliyun.com/document_detail/466304.html). If you have any questions, join the DingTalk group for feedback. For the DingTalk group ID, refer to [Contact us](https://help.aliyun.com/document_detail/84454.html).
//
// @param tmpReq - GetFileMetaRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetFileMetaResponse
func (client *Client) GetFileMetaWithOptions(tmpReq *GetFileMetaRequest, runtime *dara.RuntimeOptions) (_result *GetFileMetaResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetFileMetaShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.WithFields) {
		request.WithFieldsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.WithFields, dara.String("WithFields"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.DatasetName) {
		query["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.URI) {
		query["URI"] = request.URI
	}

	if !dara.IsNil(request.WithFieldsShrink) {
		query["WithFields"] = request.WithFieldsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetFileMeta"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetFileMetaResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the metadata of indexed files in a dataset.
//
// Description:
//
// - **Before calling this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// - Before calling this operation, make sure that you have indexed the files into a dataset by using the binding method ([CreateBinding](https://help.aliyun.com/document_detail/478202.html)) or the active indexing method ([IndexFileMeta](https://help.aliyun.com/document_detail/478166.html) or [BatchIndexFileMeta](https://help.aliyun.com/document_detail/478167.html)).
//
// - The response is only an example. The categories and content of the retrieved file metadata may vary from the example based on the [workflow template configuration](https://help.aliyun.com/document_detail/466304.html). If you have any questions, join the DingTalk group for feedback. For the DingTalk group ID, refer to [Contact us](https://help.aliyun.com/document_detail/84454.html).
//
// @param request - GetFileMetaRequest
//
// @return GetFileMetaResponse
func (client *Client) GetFileMeta(request *GetFileMetaRequest) (_result *GetFileMetaResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetFileMetaResponse{}
	_body, _err := client.GetFileMetaWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves an image moderation task.
//
// @param request - GetImageModerationResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetImageModerationResultResponse
func (client *Client) GetImageModerationResultWithOptions(request *GetImageModerationResultRequest, runtime *dara.RuntimeOptions) (_result *GetImageModerationResultResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.TaskId) {
		query["TaskId"] = request.TaskId
	}

	if !dara.IsNil(request.TaskType) {
		query["TaskType"] = request.TaskType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetImageModerationResult"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetImageModerationResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves an image moderation task.
//
// @param request - GetImageModerationResultRequest
//
// @return GetImageModerationResultResponse
func (client *Client) GetImageModerationResult(request *GetImageModerationResultRequest) (_result *GetImageModerationResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetImageModerationResultResponse{}
	_body, _err := client.GetImageModerationResultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the name of the project that is bound to a specified OSS bucket in the same region.
//
// Description:
//
// - **Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// - Before you call this operation, make sure that you have called the [Bind an OSS bucket](https://help.aliyun.com/document_detail/478206.html) operation to bind the project to an OSS bucket.
//
// @param request - GetOSSBucketAttachmentRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetOSSBucketAttachmentResponse
func (client *Client) GetOSSBucketAttachmentWithOptions(request *GetOSSBucketAttachmentRequest, runtime *dara.RuntimeOptions) (_result *GetOSSBucketAttachmentResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OSSBucket) {
		query["OSSBucket"] = request.OSSBucket
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetOSSBucketAttachment"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetOSSBucketAttachmentResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the name of the project that is bound to a specified OSS bucket in the same region.
//
// Description:
//
// - **Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// - Before you call this operation, make sure that you have called the [Bind an OSS bucket](https://help.aliyun.com/document_detail/478206.html) operation to bind the project to an OSS bucket.
//
// @param request - GetOSSBucketAttachmentRequest
//
// @return GetOSSBucketAttachmentResponse
func (client *Client) GetOSSBucketAttachment(request *GetOSSBucketAttachmentRequest) (_result *GetOSSBucketAttachmentResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetOSSBucketAttachmentResponse{}
	_body, _err := client.GetOSSBucketAttachmentWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the information about a specified project, including basic information, datasets, and file-related statistics information.
//
// Description:
//
// Querying project information supports obtaining real-time file statistics information, which is enabled through parameter settings. For details, see the request parameters section.
//
//	Notice: File statistics are supported only for datasets created before December 20, 2025.
//
// @param request - GetProjectRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetProjectResponse
func (client *Client) GetProjectWithOptions(request *GetProjectRequest, runtime *dara.RuntimeOptions) (_result *GetProjectResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.WithStatistics) {
		query["WithStatistics"] = request.WithStatistics
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetProject"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetProjectResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the information about a specified project, including basic information, datasets, and file-related statistics information.
//
// Description:
//
// Querying project information supports obtaining real-time file statistics information, which is enabled through parameter settings. For details, see the request parameters section.
//
//	Notice: File statistics are supported only for datasets created before December 20, 2025.
//
// @param request - GetProjectRequest
//
// @return GetProjectResponse
func (client *Client) GetProject(request *GetProjectRequest) (_result *GetProjectResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetProjectResponse{}
	_body, _err := client.GetProjectWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the information about a story.
//
// Description:
//
// - **Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// - Before calling this operation, make sure that you have indexed files into a dataset by using bindings ([CreateBinding](https://help.aliyun.com/document_detail/478202.html)) or active indexing ([IndexFileMeta](https://help.aliyun.com/document_detail/478166.html) or [BatchIndexFileMeta](https://help.aliyun.com/document_detail/478167.html)).
//
// - Before calling this operation, make sure that you have generated album stories by using the [Create a story](https://help.aliyun.com/document_detail/478193.html) or [Create a custom story](https://help.aliyun.com/document_detail/478196.html) operation.
//
// @param request - GetStoryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetStoryResponse
func (client *Client) GetStoryWithOptions(request *GetStoryRequest, runtime *dara.RuntimeOptions) (_result *GetStoryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DatasetName) {
		query["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.ObjectId) {
		query["ObjectId"] = request.ObjectId
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetStory"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetStoryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the information about a story.
//
// Description:
//
// - **Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// - Before calling this operation, make sure that you have indexed files into a dataset by using bindings ([CreateBinding](https://help.aliyun.com/document_detail/478202.html)) or active indexing ([IndexFileMeta](https://help.aliyun.com/document_detail/478166.html) or [BatchIndexFileMeta](https://help.aliyun.com/document_detail/478167.html)).
//
// - Before calling this operation, make sure that you have generated album stories by using the [Create a story](https://help.aliyun.com/document_detail/478193.html) or [Create a custom story](https://help.aliyun.com/document_detail/478196.html) operation.
//
// @param request - GetStoryRequest
//
// @return GetStoryResponse
func (client *Client) GetStory(request *GetStoryRequest) (_result *GetStoryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetStoryResponse{}
	_body, _err := client.GetStoryWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of a specified asynchronous task. Intelligent Media Management (IMM) supports various asynchronous data processing capabilities, each with its own task creation API operation, such as CreateFigureClusteringTask for face clustering tasks and CreateFileCompressionTask for file compression tasks. This general-purpose API operation allows you to query the details of an asynchronous task by using the task ID and task type.
//
// Description:
//
// *Before you call this API operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// @param request - GetTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetTaskResponse
func (client *Client) GetTaskWithOptions(request *GetTaskRequest, runtime *dara.RuntimeOptions) (_result *GetTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.RequestDefinition) {
		query["RequestDefinition"] = request.RequestDefinition
	}

	if !dara.IsNil(request.TaskId) {
		query["TaskId"] = request.TaskId
	}

	if !dara.IsNil(request.TaskType) {
		query["TaskType"] = request.TaskType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetTask"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a specified asynchronous task. Intelligent Media Management (IMM) supports various asynchronous data processing capabilities, each with its own task creation API operation, such as CreateFigureClusteringTask for face clustering tasks and CreateFileCompressionTask for file compression tasks. This general-purpose API operation allows you to query the details of an asynchronous task by using the task ID and task type.
//
// Description:
//
// *Before you call this API operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// @param request - GetTaskRequest
//
// @return GetTaskResponse
func (client *Client) GetTask(request *GetTaskRequest) (_result *GetTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetTaskResponse{}
	_body, _err := client.GetTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the information about a trigger.
//
// @param request - GetTriggerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetTriggerResponse
func (client *Client) GetTriggerWithOptions(request *GetTriggerRequest, runtime *dara.RuntimeOptions) (_result *GetTriggerResponse, _err error) {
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

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetTrigger"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetTriggerResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the information about a trigger.
//
// @param request - GetTriggerRequest
//
// @return GetTriggerResponse
func (client *Client) GetTrigger(request *GetTriggerRequest) (_result *GetTriggerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetTriggerResponse{}
	_body, _err := client.GetTriggerWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the results of a video tagging task.
//
// Description:
//
// - Before calling this operation, ensure that you have created a project ([Project](https://help.aliyun.com/document_detail/478273.html)) in Intelligent Media Management. For more information, see [Create a project](https://help.aliyun.com/document_detail/478153.html).
//
// - Before calling this operation, ensure that you have created a [video tagging task](https://help.aliyun.com/document_detail/478223.html) and obtained the `TaskId` of the task.
//
// @param request - GetVideoLabelClassificationResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetVideoLabelClassificationResultResponse
func (client *Client) GetVideoLabelClassificationResultWithOptions(request *GetVideoLabelClassificationResultRequest, runtime *dara.RuntimeOptions) (_result *GetVideoLabelClassificationResultResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.TaskId) {
		query["TaskId"] = request.TaskId
	}

	if !dara.IsNil(request.TaskType) {
		query["TaskType"] = request.TaskType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetVideoLabelClassificationResult"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetVideoLabelClassificationResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the results of a video tagging task.
//
// Description:
//
// - Before calling this operation, ensure that you have created a project ([Project](https://help.aliyun.com/document_detail/478273.html)) in Intelligent Media Management. For more information, see [Create a project](https://help.aliyun.com/document_detail/478153.html).
//
// - Before calling this operation, ensure that you have created a [video tagging task](https://help.aliyun.com/document_detail/478223.html) and obtained the `TaskId` of the task.
//
// @param request - GetVideoLabelClassificationResultRequest
//
// @return GetVideoLabelClassificationResultResponse
func (client *Client) GetVideoLabelClassificationResult(request *GetVideoLabelClassificationResultRequest) (_result *GetVideoLabelClassificationResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetVideoLabelClassificationResultResponse{}
	_body, _err := client.GetVideoLabelClassificationResultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a video moderation task.
//
// @param request - GetVideoModerationResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetVideoModerationResultResponse
func (client *Client) GetVideoModerationResultWithOptions(request *GetVideoModerationResultRequest, runtime *dara.RuntimeOptions) (_result *GetVideoModerationResultResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.TaskId) {
		query["TaskId"] = request.TaskId
	}

	if !dara.IsNil(request.TaskType) {
		query["TaskType"] = request.TaskType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetVideoModerationResult"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetVideoModerationResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a video moderation task.
//
// @param request - GetVideoModerationResultRequest
//
// @return GetVideoModerationResultResponse
func (client *Client) GetVideoModerationResult(request *GetVideoModerationResultRequest) (_result *GetVideoModerationResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetVideoModerationResultResponse{}
	_body, _err := client.GetVideoModerationResultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs data processing on input files for tasks such as label detection, face detection, and location detection. This operation extracts object metadata and creates an index, which lets you retrieve data from a dataset.
//
// Description:
//
// - **Make sure you understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management before you use this API.**
//
// - For a list of supported data processing operations for indexing object metadata, see [Workflow templates and operators](https://help.aliyun.com/document_detail/466304.html).
//
// - The total number and size of files that can be indexed are limited. For more information, see the Dataset limits section in [Limits](https://help.aliyun.com/document_detail/475569.html). For information about how to create a dataset, see the parameter descriptions.
//
// - For a list of regions where you can index object metadata, see the \\"Features supported by region, Datasets and indexes\\" section in [Limits](https://help.aliyun.com/document_detail/475569.html).
//
// - After you index object metadata, you can retrieve data using [Simple query](https://help.aliyun.com/document_detail/478175.html). For information about other retrieval features, see [Query and statistics](https://help.aliyun.com/document_detail/2402363.html). You can also create face groups using [Create a face clustering task](https://help.aliyun.com/document_detail/478180.html). For information about other clustering features, see [Intelligent management](https://help.aliyun.com/document_detail/2402365.html).
//
// > 	- This is an asynchronous operation. After you submit a request, the file is processed. The processing time can range from several seconds to several minutes or longer, depending on the [workflow template and operators](https://help.aliyun.com/document_detail/466304.html) and file content. After the processing is complete, the metadata is stored in the dataset. You can use the [message subscription](https://help.aliyun.com/document_detail/603317.html) feature to receive a notification when the task is complete.
//
// @param tmpReq - IndexFileMetaRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return IndexFileMetaResponse
func (client *Client) IndexFileMetaWithOptions(tmpReq *IndexFileMetaRequest, runtime *dara.RuntimeOptions) (_result *IndexFileMetaResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &IndexFileMetaShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.File) {
		request.FileShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.File, dara.String("File"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Notification) {
		request.NotificationShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Notification, dara.String("Notification"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.DatasetName) {
		query["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.FileShrink) {
		query["File"] = request.FileShrink
	}

	if !dara.IsNil(request.NotificationShrink) {
		query["Notification"] = request.NotificationShrink
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("IndexFileMeta"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &IndexFileMetaResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs data processing on input files for tasks such as label detection, face detection, and location detection. This operation extracts object metadata and creates an index, which lets you retrieve data from a dataset.
//
// Description:
//
// - **Make sure you understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management before you use this API.**
//
// - For a list of supported data processing operations for indexing object metadata, see [Workflow templates and operators](https://help.aliyun.com/document_detail/466304.html).
//
// - The total number and size of files that can be indexed are limited. For more information, see the Dataset limits section in [Limits](https://help.aliyun.com/document_detail/475569.html). For information about how to create a dataset, see the parameter descriptions.
//
// - For a list of regions where you can index object metadata, see the \\"Features supported by region, Datasets and indexes\\" section in [Limits](https://help.aliyun.com/document_detail/475569.html).
//
// - After you index object metadata, you can retrieve data using [Simple query](https://help.aliyun.com/document_detail/478175.html). For information about other retrieval features, see [Query and statistics](https://help.aliyun.com/document_detail/2402363.html). You can also create face groups using [Create a face clustering task](https://help.aliyun.com/document_detail/478180.html). For information about other clustering features, see [Intelligent management](https://help.aliyun.com/document_detail/2402365.html).
//
// > 	- This is an asynchronous operation. After you submit a request, the file is processed. The processing time can range from several seconds to several minutes or longer, depending on the [workflow template and operators](https://help.aliyun.com/document_detail/466304.html) and file content. After the processing is complete, the metadata is stored in the dataset. You can use the [message subscription](https://help.aliyun.com/document_detail/603317.html) feature to receive a notification when the task is complete.
//
// @param request - IndexFileMetaRequest
//
// @return IndexFileMetaResponse
func (client *Client) IndexFileMeta(request *IndexFileMetaRequest) (_result *IndexFileMetaResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &IndexFileMetaResponse{}
	_body, _err := client.IndexFileMetaWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// # List bound attachments
//
// Description:
//
// - **Please ensure that you fully understand the billing method and [pricing](https://help.aliyun.com/document_detail/88317.html) of the Intelligent Media Management product before using this interface.**
//
// - Ensure that you have called [Bind Object Storage Bucket](～～478206～～) to bind the OSS Bucket to the project.
//
// @param request - ListAttachedOSSBucketsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAttachedOSSBucketsResponse
func (client *Client) ListAttachedOSSBucketsWithOptions(request *ListAttachedOSSBucketsRequest, runtime *dara.RuntimeOptions) (_result *ListAttachedOSSBucketsResponse, _err error) {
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

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAttachedOSSBuckets"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAttachedOSSBucketsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// # List bound attachments
//
// Description:
//
// - **Please ensure that you fully understand the billing method and [pricing](https://help.aliyun.com/document_detail/88317.html) of the Intelligent Media Management product before using this interface.**
//
// - Ensure that you have called [Bind Object Storage Bucket](～～478206～～) to bind the OSS Bucket to the project.
//
// @param request - ListAttachedOSSBucketsRequest
//
// @return ListAttachedOSSBucketsResponse
func (client *Client) ListAttachedOSSBuckets(request *ListAttachedOSSBucketsRequest) (_result *ListAttachedOSSBucketsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListAttachedOSSBucketsResponse{}
	_body, _err := client.ListAttachedOSSBucketsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a list of batch nodes. Supports sorting and conditional query based on conditions such as node labels and node status.
//
// @param request - ListBatchesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListBatchesResponse
func (client *Client) ListBatchesWithOptions(request *ListBatchesRequest, runtime *dara.RuntimeOptions) (_result *ListBatchesResponse, _err error) {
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

	if !dara.IsNil(request.Order) {
		query["Order"] = request.Order
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.Sort) {
		query["Sort"] = request.Sort
	}

	if !dara.IsNil(request.State) {
		query["State"] = request.State
	}

	if !dara.IsNil(request.TagSelector) {
		query["TagSelector"] = request.TagSelector
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListBatches"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListBatchesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of batch nodes. Supports sorting and conditional query based on conditions such as node labels and node status.
//
// @param request - ListBatchesRequest
//
// @return ListBatchesResponse
func (client *Client) ListBatches(request *ListBatchesRequest) (_result *ListBatchesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListBatchesResponse{}
	_body, _err := client.ListBatchesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of bindings between datasets and Object Storage Service (OSS) buckets.
//
// Description:
//
// *Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// @param request - ListBindingsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListBindingsResponse
func (client *Client) ListBindingsWithOptions(request *ListBindingsRequest, runtime *dara.RuntimeOptions) (_result *ListBindingsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DatasetName) {
		query["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.URI) {
		query["URI"] = request.URI
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListBindings"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListBindingsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of bindings between datasets and Object Storage Service (OSS) buckets.
//
// Description:
//
// *Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// @param request - ListBindingsRequest
//
// @return ListBindingsResponse
func (client *Client) ListBindings(request *ListBindingsRequest) (_result *ListBindingsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListBindingsResponse{}
	_body, _err := client.ListBindingsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a list of datasets. You can filter the list by specifying a prefix for the dataset name.
//
// @param request - ListDatasetsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDatasetsResponse
func (client *Client) ListDatasetsWithOptions(request *ListDatasetsRequest, runtime *dara.RuntimeOptions) (_result *ListDatasetsResponse, _err error) {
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

	if !dara.IsNil(request.Prefix) {
		query["Prefix"] = request.Prefix
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDatasets"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDatasetsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of datasets. You can filter the list by specifying a prefix for the dataset name.
//
// @param request - ListDatasetsRequest
//
// @return ListDatasetsResponse
func (client *Client) ListDatasets(request *ListDatasetsRequest) (_result *ListDatasetsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListDatasetsResponse{}
	_body, _err := client.ListDatasetsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the information about all projects, including basic information and statistics information related to datasets and files.
//
// Description:
//
// Supports paginated data retrieval. Paged query the first page, set MaxResults to limit the number of returned entries. The NextToken value in the response serves as the token for querying subsequent pages. Paged query subsequent pages, set the NextToken parameter to the NextToken value obtained from the previous response, and set MaxResults to limit the number of returned entries.
//
// @param tmpReq - ListProjectsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListProjectsResponse
func (client *Client) ListProjectsWithOptions(tmpReq *ListProjectsRequest, runtime *dara.RuntimeOptions) (_result *ListProjectsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListProjectsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Tag) {
		request.TagShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Tag, dara.String("Tag"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.Prefix) {
		query["Prefix"] = request.Prefix
	}

	if !dara.IsNil(request.TagShrink) {
		query["Tag"] = request.TagShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListProjects"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListProjectsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the information about all projects, including basic information and statistics information related to datasets and files.
//
// Description:
//
// Supports paginated data retrieval. Paged query the first page, set MaxResults to limit the number of returned entries. The NextToken value in the response serves as the token for querying subsequent pages. Paged query subsequent pages, set the NextToken parameter to the NextToken value obtained from the previous response, and set MaxResults to limit the number of returned entries.
//
// @param request - ListProjectsRequest
//
// @return ListProjectsResponse
func (client *Client) ListProjects(request *ListProjectsRequest) (_result *ListProjectsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListProjectsResponse{}
	_body, _err := client.ListProjectsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// # Get the list of regions
//
// @param request - ListRegionsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListRegionsResponse
func (client *Client) ListRegionsWithOptions(request *ListRegionsRequest, runtime *dara.RuntimeOptions) (_result *ListRegionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AcceptLanguage) {
		query["AcceptLanguage"] = request.AcceptLanguage
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListRegions"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListRegionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// # Get the list of regions
//
// @param request - ListRegionsRequest
//
// @return ListRegionsResponse
func (client *Client) ListRegions(request *ListRegionsRequest) (_result *ListRegionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListRegionsResponse{}
	_body, _err := client.ListRegionsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a list of nodes based on various conditions. You can use this operation to query nodes within a specified time range or search for nodes by using the tags specified during node creation.
//
// Description:
//
// *Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// @param tmpReq - ListTasksRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListTasksResponse
func (client *Client) ListTasksWithOptions(tmpReq *ListTasksRequest, runtime *dara.RuntimeOptions) (_result *ListTasksResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListTasksShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.EndTimeRange) {
		request.EndTimeRangeShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.EndTimeRange, dara.String("EndTimeRange"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.StartTimeRange) {
		request.StartTimeRangeShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.StartTimeRange, dara.String("StartTimeRange"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.TaskTypes) {
		request.TaskTypesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TaskTypes, dara.String("TaskTypes"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.EndTimeRangeShrink) {
		query["EndTimeRange"] = request.EndTimeRangeShrink
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.Order) {
		query["Order"] = request.Order
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.RequestDefinition) {
		query["RequestDefinition"] = request.RequestDefinition
	}

	if !dara.IsNil(request.Sort) {
		query["Sort"] = request.Sort
	}

	if !dara.IsNil(request.StartTimeRangeShrink) {
		query["StartTimeRange"] = request.StartTimeRangeShrink
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	if !dara.IsNil(request.TagSelector) {
		query["TagSelector"] = request.TagSelector
	}

	if !dara.IsNil(request.TaskTypesShrink) {
		query["TaskTypes"] = request.TaskTypesShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListTasks"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListTasksResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of nodes based on various conditions. You can use this operation to query nodes within a specified time range or search for nodes by using the tags specified during node creation.
//
// Description:
//
// *Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// @param request - ListTasksRequest
//
// @return ListTasksResponse
func (client *Client) ListTasks(request *ListTasksRequest) (_result *ListTasksResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListTasksResponse{}
	_body, _err := client.ListTasksWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a list of trigger nodes, and supports sorting and conditional query based on conditions such as node labels and node status.
//
// @param request - ListTriggersRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListTriggersResponse
func (client *Client) ListTriggersWithOptions(request *ListTriggersRequest, runtime *dara.RuntimeOptions) (_result *ListTriggersResponse, _err error) {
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

	if !dara.IsNil(request.Order) {
		query["Order"] = request.Order
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.Sort) {
		query["Sort"] = request.Sort
	}

	if !dara.IsNil(request.State) {
		query["State"] = request.State
	}

	if !dara.IsNil(request.TagSelector) {
		query["TagSelector"] = request.TagSelector
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListTriggers"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListTriggersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of trigger nodes, and supports sorting and conditional query based on conditions such as node labels and node status.
//
// @param request - ListTriggersRequest
//
// @return ListTriggersResponse
func (client *Client) ListTriggers(request *ListTriggersRequest) (_result *ListTriggersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListTriggersResponse{}
	_body, _err := client.ListTriggersWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries figure clustering and its information based on a conditional query.
//
// Description:
//
// - **Before calling this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// - Before calling this operation, make sure that you have grouped all faces in the dataset ([CreateDataset](~~CreateDataset~~)) by creating a face clustering task ([CreateFigureClusteringTask](~~CreateFigureClusteringTask~~)).
//
// @param tmpReq - QueryFigureClustersRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryFigureClustersResponse
func (client *Client) QueryFigureClustersWithOptions(tmpReq *QueryFigureClustersRequest, runtime *dara.RuntimeOptions) (_result *QueryFigureClustersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &QueryFigureClustersShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CreateTimeRange) {
		request.CreateTimeRangeShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CreateTimeRange, dara.String("CreateTimeRange"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.UpdateTimeRange) {
		request.UpdateTimeRangeShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.UpdateTimeRange, dara.String("UpdateTimeRange"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CreateTimeRangeShrink) {
		query["CreateTimeRange"] = request.CreateTimeRangeShrink
	}

	if !dara.IsNil(request.CustomLabels) {
		query["CustomLabels"] = request.CustomLabels
	}

	if !dara.IsNil(request.DatasetName) {
		query["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.Order) {
		query["Order"] = request.Order
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.Sort) {
		query["Sort"] = request.Sort
	}

	if !dara.IsNil(request.UpdateTimeRangeShrink) {
		query["UpdateTimeRange"] = request.UpdateTimeRangeShrink
	}

	if !dara.IsNil(request.WithTotalCount) {
		query["WithTotalCount"] = request.WithTotalCount
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryFigureClusters"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryFigureClustersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries figure clustering and its information based on a conditional query.
//
// Description:
//
// - **Before calling this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// - Before calling this operation, make sure that you have grouped all faces in the dataset ([CreateDataset](~~CreateDataset~~)) by creating a face clustering task ([CreateFigureClusteringTask](~~CreateFigureClusteringTask~~)).
//
// @param request - QueryFigureClustersRequest
//
// @return QueryFigureClustersResponse
func (client *Client) QueryFigureClusters(request *QueryFigureClustersRequest) (_result *QueryFigureClustersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryFigureClustersResponse{}
	_body, _err := client.QueryFigureClustersWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a list of spatiotemporal clusters based on the specified conditions.
//
// Description:
//
//	  Before you call this operation, make sure that you are familiar with the [billing](https://help.aliyun.com/document_detail/477042.html) of IMM.****
//
//		- Before you call this operation, make sure that you have called the [CreateLocationDateClusteringTask](https://help.aliyun.com/document_detail/478188.html) operation to create spatiotemporal clusters in the project.
//
// @param tmpReq - QueryLocationDateClustersRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryLocationDateClustersResponse
func (client *Client) QueryLocationDateClustersWithOptions(tmpReq *QueryLocationDateClustersRequest, runtime *dara.RuntimeOptions) (_result *QueryLocationDateClustersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &QueryLocationDateClustersShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Address) {
		request.AddressShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Address, dara.String("Address"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.CreateTimeRange) {
		request.CreateTimeRangeShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CreateTimeRange, dara.String("CreateTimeRange"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.LocationDateClusterEndTimeRange) {
		request.LocationDateClusterEndTimeRangeShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.LocationDateClusterEndTimeRange, dara.String("LocationDateClusterEndTimeRange"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.LocationDateClusterLevels) {
		request.LocationDateClusterLevelsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.LocationDateClusterLevels, dara.String("LocationDateClusterLevels"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.LocationDateClusterStartTimeRange) {
		request.LocationDateClusterStartTimeRangeShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.LocationDateClusterStartTimeRange, dara.String("LocationDateClusterStartTimeRange"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.UpdateTimeRange) {
		request.UpdateTimeRangeShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.UpdateTimeRange, dara.String("UpdateTimeRange"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AddressShrink) {
		query["Address"] = request.AddressShrink
	}

	if !dara.IsNil(request.CreateTimeRangeShrink) {
		query["CreateTimeRange"] = request.CreateTimeRangeShrink
	}

	if !dara.IsNil(request.CustomLabels) {
		query["CustomLabels"] = request.CustomLabels
	}

	if !dara.IsNil(request.DatasetName) {
		query["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.LocationDateClusterEndTimeRangeShrink) {
		query["LocationDateClusterEndTimeRange"] = request.LocationDateClusterEndTimeRangeShrink
	}

	if !dara.IsNil(request.LocationDateClusterLevelsShrink) {
		query["LocationDateClusterLevels"] = request.LocationDateClusterLevelsShrink
	}

	if !dara.IsNil(request.LocationDateClusterStartTimeRangeShrink) {
		query["LocationDateClusterStartTimeRange"] = request.LocationDateClusterStartTimeRangeShrink
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.ObjectId) {
		query["ObjectId"] = request.ObjectId
	}

	if !dara.IsNil(request.Order) {
		query["Order"] = request.Order
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.Sort) {
		query["Sort"] = request.Sort
	}

	if !dara.IsNil(request.Title) {
		query["Title"] = request.Title
	}

	if !dara.IsNil(request.UpdateTimeRangeShrink) {
		query["UpdateTimeRange"] = request.UpdateTimeRangeShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryLocationDateClusters"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryLocationDateClustersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of spatiotemporal clusters based on the specified conditions.
//
// Description:
//
//	  Before you call this operation, make sure that you are familiar with the [billing](https://help.aliyun.com/document_detail/477042.html) of IMM.****
//
//		- Before you call this operation, make sure that you have called the [CreateLocationDateClusteringTask](https://help.aliyun.com/document_detail/478188.html) operation to create spatiotemporal clusters in the project.
//
// @param request - QueryLocationDateClustersRequest
//
// @return QueryLocationDateClustersResponse
func (client *Client) QueryLocationDateClusters(request *QueryLocationDateClustersRequest) (_result *QueryLocationDateClustersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryLocationDateClustersResponse{}
	_body, _err := client.QueryLocationDateClustersWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of similar image clusters.
//
// Description:
//
// - **Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// - Before you call this operation, call the [CreateSimilarImageClusteringTask](https://help.aliyun.com/document_detail/611302.html) operation to cluster similar images in the dataset.
//
// @param request - QuerySimilarImageClustersRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QuerySimilarImageClustersResponse
func (client *Client) QuerySimilarImageClustersWithOptions(request *QuerySimilarImageClustersRequest, runtime *dara.RuntimeOptions) (_result *QuerySimilarImageClustersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CustomLabels) {
		query["CustomLabels"] = request.CustomLabels
	}

	if !dara.IsNil(request.DatasetName) {
		query["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.Order) {
		query["Order"] = request.Order
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.Sort) {
		query["Sort"] = request.Sort
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QuerySimilarImageClusters"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QuerySimilarImageClustersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of similar image clusters.
//
// Description:
//
// - **Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// - Before you call this operation, call the [CreateSimilarImageClusteringTask](https://help.aliyun.com/document_detail/611302.html) operation to cluster similar images in the dataset.
//
// @param request - QuerySimilarImageClustersRequest
//
// @return QuerySimilarImageClustersResponse
func (client *Client) QuerySimilarImageClusters(request *QuerySimilarImageClustersRequest) (_result *QuerySimilarImageClustersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QuerySimilarImageClustersResponse{}
	_body, _err := client.QuerySimilarImageClustersWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a conditional query for stories and their information.
//
// Description:
//
// - **Before calling this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// - Before calling this operation, make sure that you have indexed files into a dataset by using the binding method ([CreateBinding](https://help.aliyun.com/document_detail/478202.html)) or the active indexing method ([IndexFileMeta](https://help.aliyun.com/document_detail/478166.html) or [BatchIndexFileMeta](https://help.aliyun.com/document_detail/478167.html)).
//
// - Before calling this operation, make sure that you have generated album stories by using the [Create a story](https://help.aliyun.com/document_detail/478193.html) or [Create a custom story](https://help.aliyun.com/document_detail/478196.html) operation.
//
// @param tmpReq - QueryStoriesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryStoriesResponse
func (client *Client) QueryStoriesWithOptions(tmpReq *QueryStoriesRequest, runtime *dara.RuntimeOptions) (_result *QueryStoriesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &QueryStoriesShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CreateTimeRange) {
		request.CreateTimeRangeShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CreateTimeRange, dara.String("CreateTimeRange"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.FigureClusterIds) {
		request.FigureClusterIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.FigureClusterIds, dara.String("FigureClusterIds"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.StoryEndTimeRange) {
		request.StoryEndTimeRangeShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.StoryEndTimeRange, dara.String("StoryEndTimeRange"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.StoryStartTimeRange) {
		request.StoryStartTimeRangeShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.StoryStartTimeRange, dara.String("StoryStartTimeRange"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CreateTimeRangeShrink) {
		query["CreateTimeRange"] = request.CreateTimeRangeShrink
	}

	if !dara.IsNil(request.CustomLabels) {
		query["CustomLabels"] = request.CustomLabels
	}

	if !dara.IsNil(request.DatasetName) {
		query["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.FigureClusterIdsShrink) {
		query["FigureClusterIds"] = request.FigureClusterIdsShrink
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.ObjectId) {
		query["ObjectId"] = request.ObjectId
	}

	if !dara.IsNil(request.Order) {
		query["Order"] = request.Order
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.Sort) {
		query["Sort"] = request.Sort
	}

	if !dara.IsNil(request.StoryEndTimeRangeShrink) {
		query["StoryEndTimeRange"] = request.StoryEndTimeRangeShrink
	}

	if !dara.IsNil(request.StoryName) {
		query["StoryName"] = request.StoryName
	}

	if !dara.IsNil(request.StoryStartTimeRangeShrink) {
		query["StoryStartTimeRange"] = request.StoryStartTimeRangeShrink
	}

	if !dara.IsNil(request.StorySubType) {
		query["StorySubType"] = request.StorySubType
	}

	if !dara.IsNil(request.StoryType) {
		query["StoryType"] = request.StoryType
	}

	if !dara.IsNil(request.WithEmptyStories) {
		query["WithEmptyStories"] = request.WithEmptyStories
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryStories"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryStoriesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a conditional query for stories and their information.
//
// Description:
//
// - **Before calling this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// - Before calling this operation, make sure that you have indexed files into a dataset by using the binding method ([CreateBinding](https://help.aliyun.com/document_detail/478202.html)) or the active indexing method ([IndexFileMeta](https://help.aliyun.com/document_detail/478166.html) or [BatchIndexFileMeta](https://help.aliyun.com/document_detail/478167.html)).
//
// - Before calling this operation, make sure that you have generated album stories by using the [Create a story](https://help.aliyun.com/document_detail/478193.html) or [Create a custom story](https://help.aliyun.com/document_detail/478196.html) operation.
//
// @param request - QueryStoriesRequest
//
// @return QueryStoriesResponse
func (client *Client) QueryStories(request *QueryStoriesRequest) (_result *QueryStoriesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryStoriesResponse{}
	_body, _err := client.QueryStoriesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Refreshes a Weboffice access token. A Weboffice access token is valid for 30 minutes. After it expires, you can no longer access Weboffice. To continue accessing Weboffice, call this operation to refresh the Weboffice access token and obtain a new token that is also valid for 30 minutes.
//
// Description:
//
// *Make sure that you are familiar with the billing method and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management (IMM) before you invoke this operation.**
//
// - For billing details, refer to [WebOffice billing](https://help.aliyun.com/document_detail/2639703.html).
//
// - The access token expires in 30 minutes. Open the preview before the access token expires. After the token expires, previewing is no longer available.
//
// - The refresh token expires in 1 day. Invoke the refresh operation before the refresh token expires. After the token expires, it becomes invalid.
//
// - The returned expiration time is in UTC, which is 8 hours behind UTC+8.
//
// > The access token is used for actual preview session access. The refresh token simplifies the parameter settings required for refreshing tokens. You can use the refresh token to directly obtain a new token with the previously configured settings.
//
// >
//
// @param tmpReq - RefreshWebofficeTokenRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RefreshWebofficeTokenResponse
func (client *Client) RefreshWebofficeTokenWithOptions(tmpReq *RefreshWebofficeTokenRequest, runtime *dara.RuntimeOptions) (_result *RefreshWebofficeTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &RefreshWebofficeTokenShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CredentialConfig) {
		request.CredentialConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CredentialConfig, dara.String("CredentialConfig"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AccessToken) {
		query["AccessToken"] = request.AccessToken
	}

	if !dara.IsNil(request.CredentialConfigShrink) {
		query["CredentialConfig"] = request.CredentialConfigShrink
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.RefreshToken) {
		query["RefreshToken"] = request.RefreshToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RefreshWebofficeToken"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RefreshWebofficeTokenResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Refreshes a Weboffice access token. A Weboffice access token is valid for 30 minutes. After it expires, you can no longer access Weboffice. To continue accessing Weboffice, call this operation to refresh the Weboffice access token and obtain a new token that is also valid for 30 minutes.
//
// Description:
//
// *Make sure that you are familiar with the billing method and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management (IMM) before you invoke this operation.**
//
// - For billing details, refer to [WebOffice billing](https://help.aliyun.com/document_detail/2639703.html).
//
// - The access token expires in 30 minutes. Open the preview before the access token expires. After the token expires, previewing is no longer available.
//
// - The refresh token expires in 1 day. Invoke the refresh operation before the refresh token expires. After the token expires, it becomes invalid.
//
// - The returned expiration time is in UTC, which is 8 hours behind UTC+8.
//
// > The access token is used for actual preview session access. The refresh token simplifies the parameter settings required for refreshing tokens. You can use the refresh token to directly obtain a new token with the previously configured settings.
//
// >
//
// @param request - RefreshWebofficeTokenRequest
//
// @return RefreshWebofficeTokenResponse
func (client *Client) RefreshWebofficeToken(request *RefreshWebofficeTokenRequest) (_result *RefreshWebofficeTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RefreshWebofficeTokenResponse{}
	_body, _err := client.RefreshWebofficeTokenWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes files from a story.
//
// @param tmpReq - RemoveStoryFilesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RemoveStoryFilesResponse
func (client *Client) RemoveStoryFilesWithOptions(tmpReq *RemoveStoryFilesRequest, runtime *dara.RuntimeOptions) (_result *RemoveStoryFilesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &RemoveStoryFilesShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Files) {
		request.FilesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Files, dara.String("Files"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DatasetName) {
		body["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.FilesShrink) {
		body["Files"] = request.FilesShrink
	}

	if !dara.IsNil(request.ObjectId) {
		body["ObjectId"] = request.ObjectId
	}

	if !dara.IsNil(request.ProjectName) {
		body["ProjectName"] = request.ProjectName
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RemoveStoryFiles"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RemoveStoryFilesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes files from a story.
//
// @param request - RemoveStoryFilesRequest
//
// @return RemoveStoryFilesResponse
func (client *Client) RemoveStoryFiles(request *RemoveStoryFilesRequest) (_result *RemoveStoryFilesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RemoveStoryFilesResponse{}
	_body, _err := client.RemoveStoryFilesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Resumes a suspended or failed batch task.
//
// Description:
//
// Only batch tasks in the Suspended or Failed state can be resumed. After a batch task is resumed, it continues to execute unfinished tasks.
//
// @param request - ResumeBatchRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ResumeBatchResponse
func (client *Client) ResumeBatchWithOptions(request *ResumeBatchRequest, runtime *dara.RuntimeOptions) (_result *ResumeBatchResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Id) {
		body["Id"] = request.Id
	}

	if !dara.IsNil(request.ProjectName) {
		body["ProjectName"] = request.ProjectName
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ResumeBatch"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ResumeBatchResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Resumes a suspended or failed batch task.
//
// Description:
//
// Only batch tasks in the Suspended or Failed state can be resumed. After a batch task is resumed, it continues to execute unfinished tasks.
//
// @param request - ResumeBatchRequest
//
// @return ResumeBatchResponse
func (client *Client) ResumeBatch(request *ResumeBatchRequest) (_result *ResumeBatchResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ResumeBatchResponse{}
	_body, _err := client.ResumeBatchWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Resumes a trigger that is in the Suspended or Failed state.
//
// Description:
//
// Only triggers in the Suspended or Failed state can be resumed. After a trigger is resumed, it continues to execute unfinished tasks.
//
// @param request - ResumeTriggerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ResumeTriggerResponse
func (client *Client) ResumeTriggerWithOptions(request *ResumeTriggerRequest, runtime *dara.RuntimeOptions) (_result *ResumeTriggerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Id) {
		body["Id"] = request.Id
	}

	if !dara.IsNil(request.ProjectName) {
		body["ProjectName"] = request.ProjectName
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ResumeTrigger"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ResumeTriggerResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Resumes a trigger that is in the Suspended or Failed state.
//
// Description:
//
// Only triggers in the Suspended or Failed state can be resumed. After a trigger is resumed, it continues to execute unfinished tasks.
//
// @param request - ResumeTriggerRequest
//
// @return ResumeTriggerResponse
func (client *Client) ResumeTrigger(request *ResumeTriggerRequest) (_result *ResumeTriggerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ResumeTriggerResponse{}
	_body, _err := client.ResumeTriggerWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the figure clusters for all faces in a specified image. Each figure cluster includes information such as the face bounding box and similarity.
//
// Description:
//
// - **Before you use this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/88317.html) of Intelligent Media Management.**
//
// - Before you call this operation, make sure that you have clustered all faces in the dataset by creating a figure clustering task ([CreateFigureClusteringTask](https://help.aliyun.com/document_detail/478180.html)).
//
// @param tmpReq - SearchImageFigureClusterRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SearchImageFigureClusterResponse
func (client *Client) SearchImageFigureClusterWithOptions(tmpReq *SearchImageFigureClusterRequest, runtime *dara.RuntimeOptions) (_result *SearchImageFigureClusterResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &SearchImageFigureClusterShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CredentialConfig) {
		request.CredentialConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CredentialConfig, dara.String("CredentialConfig"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CredentialConfigShrink) {
		query["CredentialConfig"] = request.CredentialConfigShrink
	}

	if !dara.IsNil(request.DatasetName) {
		query["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.SourceURI) {
		query["SourceURI"] = request.SourceURI
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SearchImageFigureCluster"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SearchImageFigureClusterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the figure clusters for all faces in a specified image. Each figure cluster includes information such as the face bounding box and similarity.
//
// Description:
//
// - **Before you use this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/88317.html) of Intelligent Media Management.**
//
// - Before you call this operation, make sure that you have clustered all faces in the dataset by creating a figure clustering task ([CreateFigureClusteringTask](https://help.aliyun.com/document_detail/478180.html)).
//
// @param request - SearchImageFigureClusterRequest
//
// @return SearchImageFigureClusterResponse
func (client *Client) SearchImageFigureCluster(request *SearchImageFigureClusterRequest) (_result *SearchImageFigureClusterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SearchImageFigureClusterResponse{}
	_body, _err := client.SearchImageFigureClusterWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs semantic searches on metadata in a dataset by using natural language input.
//
// Description:
//
// ### Precautions
//
// - **Before calling this operation, ensure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.*	- Each request to this operation incurs one semantic understanding fee and one query fee.
//
// - Before calling this operation, ensure that you have indexed files into a dataset by binding ([CreateBinding](https://help.aliyun.com/document_detail/478202.html)) or active indexing ([IndexFileMeta](https://help.aliyun.com/document_detail/478166.html) or [BatchIndexFileMeta](https://help.aliyun.com/document_detail/478167.html)).
//
// - The returned results are for reference only. Depending on the [workflow template configuration](https://help.aliyun.com/document_detail/466304.html), the categories and content of the retrieved file metadata may differ from the examples. If you have any questions, join the DingTalk group for feedback. For the DingTalk group ID, refer to [Contact us](https://help.aliyun.com/document_detail/84454.html).
//
// ### Limits
//
// - A maximum of 100 file records are returned for each query.
//
// - Paged queries are not supported.
//
// - Natural language understanding is not guaranteed to be completely accurate.
//
// - This feature is not supported in the US (Silicon Valley) and US (Virginia) regions.
//
// ### Usage
//
// Use natural language keywords to search for files in a dataset. Currently, the supported key information includes labels (Labels.LabelName), time (ProduceTime), and locations (Address.AddressLine). For example, if you use `scenery in Hangzhou in 2023` as the query condition, it is intelligently split into the following three conditions to find files that meet all these conditions:
//
//   - ProduceTime: From 00:00:00 on January 1, 2023 to 23:59:59 on December 31, 2023.
//
// - Address.AddressLine: Contains the keyword `Hangzhou`.
//
// - Labels.LabelName: Contains the `scenery` label.
//
// In combination with the [workflow template configuration](https://help.aliyun.com/document_detail/466304.html), when the template includes the `ImageEmbeddingExtraction` operator, the search request provides content-based image search. This means the `Query` content you enter is also understood as the content contained in the image, thereby implementing intelligent image retrieval.
//
// @param tmpReq - SemanticQueryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SemanticQueryResponse
func (client *Client) SemanticQueryWithOptions(tmpReq *SemanticQueryRequest, runtime *dara.RuntimeOptions) (_result *SemanticQueryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &SemanticQueryShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.MediaTypes) {
		request.MediaTypesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.MediaTypes, dara.String("MediaTypes"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.WithFields) {
		request.WithFieldsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.WithFields, dara.String("WithFields"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.DatasetName) {
		query["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.MediaTypesShrink) {
		query["MediaTypes"] = request.MediaTypesShrink
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.Query) {
		query["Query"] = request.Query
	}

	if !dara.IsNil(request.SourceURI) {
		query["SourceURI"] = request.SourceURI
	}

	if !dara.IsNil(request.WithFieldsShrink) {
		query["WithFields"] = request.WithFieldsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SemanticQuery"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SemanticQueryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs semantic searches on metadata in a dataset by using natural language input.
//
// Description:
//
// ### Precautions
//
// - **Before calling this operation, ensure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.*	- Each request to this operation incurs one semantic understanding fee and one query fee.
//
// - Before calling this operation, ensure that you have indexed files into a dataset by binding ([CreateBinding](https://help.aliyun.com/document_detail/478202.html)) or active indexing ([IndexFileMeta](https://help.aliyun.com/document_detail/478166.html) or [BatchIndexFileMeta](https://help.aliyun.com/document_detail/478167.html)).
//
// - The returned results are for reference only. Depending on the [workflow template configuration](https://help.aliyun.com/document_detail/466304.html), the categories and content of the retrieved file metadata may differ from the examples. If you have any questions, join the DingTalk group for feedback. For the DingTalk group ID, refer to [Contact us](https://help.aliyun.com/document_detail/84454.html).
//
// ### Limits
//
// - A maximum of 100 file records are returned for each query.
//
// - Paged queries are not supported.
//
// - Natural language understanding is not guaranteed to be completely accurate.
//
// - This feature is not supported in the US (Silicon Valley) and US (Virginia) regions.
//
// ### Usage
//
// Use natural language keywords to search for files in a dataset. Currently, the supported key information includes labels (Labels.LabelName), time (ProduceTime), and locations (Address.AddressLine). For example, if you use `scenery in Hangzhou in 2023` as the query condition, it is intelligently split into the following three conditions to find files that meet all these conditions:
//
//   - ProduceTime: From 00:00:00 on January 1, 2023 to 23:59:59 on December 31, 2023.
//
// - Address.AddressLine: Contains the keyword `Hangzhou`.
//
// - Labels.LabelName: Contains the `scenery` label.
//
// In combination with the [workflow template configuration](https://help.aliyun.com/document_detail/466304.html), when the template includes the `ImageEmbeddingExtraction` operator, the search request provides content-based image search. This means the `Query` content you enter is also understood as the content contained in the image, thereby implementing intelligent image retrieval.
//
// @param request - SemanticQueryRequest
//
// @return SemanticQueryResponse
func (client *Client) SemanticQuery(request *SemanticQueryRequest) (_result *SemanticQueryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SemanticQueryResponse{}
	_body, _err := client.SemanticQueryWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries and aggregates files in a dataset, and supports logical expressions.
//
// Description:
//
// - **Before calling this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// - Before calling this operation, make sure that you have indexed files into a dataset by using bindings ([CreateBinding](https://help.aliyun.com/document_detail/478202.html)) or active indexing ([IndexFileMeta](https://help.aliyun.com/document_detail/478166.html) or [BatchIndexFileMeta](https://help.aliyun.com/document_detail/478167.html)).
//
// - The returned results are only examples. Depending on the [workflow template configuration](https://help.aliyun.com/document_detail/466304.html), the categories and content of the obtained file metadata may differ from the examples. If you have any questions, join the DingTalk group for feedback. For the DingTalk group ID, refer to [Contact us](https://help.aliyun.com/document_detail/84454.html).
//
// **Limits**
//
// - Each query returns a maximum of 100 files.
//
// - Each query returns a maximum of 2,000 pieces of aggregation statistics information.
//
// - A maximum of 100 subquery conditions are supported.
//
// - A maximum nesting depth of 5 levels is supported for subqueries.
//
// **Query condition examples**
//
// - To search for JPEG images with a size greater than 1,000 pixels, specify the Query parameter as follows:
//
// ```
//
// {
//
//	"SubQueries":[
//
//	  {
//
//	    "Field":"ContentType",
//
//	    "Value": "image/jpeg",
//
//	    "Operation":"eq"
//
//	  },
//
//	  {
//
//	    "Field":"ImageWidth",
//
//	    "Value":"1000",
//
//	    "Operation":"gt"
//
//	  }
//
//	],
//
//	"Operation":"and"
//
// }
//
// ```
//
// - To search for all files in `oss://examplebucket/path/` that contain the `TV` or `Speaker` tag and are larger than 10 MB, specify the Query parameter as follows:
//
// > Here, `TV` and `Speaker` are different tags of the same file and exist as two independent objects in the `Labels` field. Note the difference between this and the next example.
//
// ```
//
// {
//
//	"SubQueries": [
//
//	  {
//
//	    "Field": "URI",
//
//	    "Value": "oss://examplebucket/path/",
//
//	    "Operation": "prefix"
//
//	  },
//
//	  {
//
//	    "Field": "Size",
//
//	    "Value": "1048576",
//
//	    "Operation": "gt"
//
//	  },
//
//	  {
//
//	    "SubQueries": [
//
//	      {
//
//	        "Field": "Labels.LabelName",
//
//	        "Value": "TV",
//
//	        "Operation": "eq"
//
//	      },
//
//	      {
//
//	        "Field": "Labels.LabelName",
//
//	        "Value": "Speaker",
//
//	        "Operation": "eq"
//
//	      }
//
//	    ],
//
//	    "Operation": "or"
//
//	  }
//
//	],
//
//	"Operation": "and"
//
// }
//
// ```
//
// - To exclude files that contain face information of a male older than 36 years, specify the Query parameter as follows:
//
// > Unlike the previous example, this requires a single face to meet both conditions: older than 36 years and male. This is different from a requirement where an image contains multiple faces, one of which is male and another is older than 36 years. In this request, you must use a `nested` query to ensure that the conditions are met within the same element.
//
// ```
//
// {
//
//	"Operation": "not",
//
//	"SubQueries": [{
//
//		"Operation": "nested",
//
//		"SubQueries": [{
//
//			"Operation": "and",
//
//			"SubQueries": [{
//
//				"Field": "Figures.Age",
//
//				"Operation": "gt",
//
//				"Value": "36"
//
//			}, {
//
//				"Field": "Figures.Gender",
//
//				"Operation": "eq",
//
//				"Value": "male"
//
//			}]
//
//		}]
//
//	}]
//
// }
//
// ```
//
// - To search for JPEG images that have both custom tags and system tags, specify the Query parameter as follows:
//
// ```
//
// {
//
//	"SubQueries":[
//
//	  {
//
//	    "Field":"ContentType",
//
//	    "Value": "image/jpeg",
//
//	    "Operation":"eq"
//
//	  },
//
//	  {
//
//	    "Field":"CustomLabels.test",
//
//	    "Operation":"exist"
//
//	  },
//
//	  {
//
//	    "Field":"Labels.LabelName",
//
//	    "Operation":"exist"
//
//	  }
//
//	],
//
//	"Operation":"and"
//
// }
//
// ```
//
// Based on the preceding search conditions, you can also use aggregation operations to collect statistics and analyze different data. For example, you can calculate the total size, count, average, or extreme values of all files that meet the search conditions, or collect statistics on the size distribution of all images that meet the search conditions.
//
// @param tmpReq - SimpleQueryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SimpleQueryResponse
func (client *Client) SimpleQueryWithOptions(tmpReq *SimpleQueryRequest, runtime *dara.RuntimeOptions) (_result *SimpleQueryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &SimpleQueryShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Aggregations) {
		request.AggregationsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Aggregations, dara.String("Aggregations"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Query) {
		request.QueryShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Query, dara.String("Query"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.WithFields) {
		request.WithFieldsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.WithFields, dara.String("WithFields"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AggregationsShrink) {
		query["Aggregations"] = request.AggregationsShrink
	}

	if !dara.IsNil(request.DatasetName) {
		query["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.Order) {
		query["Order"] = request.Order
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.QueryShrink) {
		query["Query"] = request.QueryShrink
	}

	if !dara.IsNil(request.Sort) {
		query["Sort"] = request.Sort
	}

	if !dara.IsNil(request.WithFieldsShrink) {
		query["WithFields"] = request.WithFieldsShrink
	}

	if !dara.IsNil(request.WithoutTotalHits) {
		query["WithoutTotalHits"] = request.WithoutTotalHits
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SimpleQuery"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SimpleQueryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries and aggregates files in a dataset, and supports logical expressions.
//
// Description:
//
// - **Before calling this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management.**
//
// - Before calling this operation, make sure that you have indexed files into a dataset by using bindings ([CreateBinding](https://help.aliyun.com/document_detail/478202.html)) or active indexing ([IndexFileMeta](https://help.aliyun.com/document_detail/478166.html) or [BatchIndexFileMeta](https://help.aliyun.com/document_detail/478167.html)).
//
// - The returned results are only examples. Depending on the [workflow template configuration](https://help.aliyun.com/document_detail/466304.html), the categories and content of the obtained file metadata may differ from the examples. If you have any questions, join the DingTalk group for feedback. For the DingTalk group ID, refer to [Contact us](https://help.aliyun.com/document_detail/84454.html).
//
// **Limits**
//
// - Each query returns a maximum of 100 files.
//
// - Each query returns a maximum of 2,000 pieces of aggregation statistics information.
//
// - A maximum of 100 subquery conditions are supported.
//
// - A maximum nesting depth of 5 levels is supported for subqueries.
//
// **Query condition examples**
//
// - To search for JPEG images with a size greater than 1,000 pixels, specify the Query parameter as follows:
//
// ```
//
// {
//
//	"SubQueries":[
//
//	  {
//
//	    "Field":"ContentType",
//
//	    "Value": "image/jpeg",
//
//	    "Operation":"eq"
//
//	  },
//
//	  {
//
//	    "Field":"ImageWidth",
//
//	    "Value":"1000",
//
//	    "Operation":"gt"
//
//	  }
//
//	],
//
//	"Operation":"and"
//
// }
//
// ```
//
// - To search for all files in `oss://examplebucket/path/` that contain the `TV` or `Speaker` tag and are larger than 10 MB, specify the Query parameter as follows:
//
// > Here, `TV` and `Speaker` are different tags of the same file and exist as two independent objects in the `Labels` field. Note the difference between this and the next example.
//
// ```
//
// {
//
//	"SubQueries": [
//
//	  {
//
//	    "Field": "URI",
//
//	    "Value": "oss://examplebucket/path/",
//
//	    "Operation": "prefix"
//
//	  },
//
//	  {
//
//	    "Field": "Size",
//
//	    "Value": "1048576",
//
//	    "Operation": "gt"
//
//	  },
//
//	  {
//
//	    "SubQueries": [
//
//	      {
//
//	        "Field": "Labels.LabelName",
//
//	        "Value": "TV",
//
//	        "Operation": "eq"
//
//	      },
//
//	      {
//
//	        "Field": "Labels.LabelName",
//
//	        "Value": "Speaker",
//
//	        "Operation": "eq"
//
//	      }
//
//	    ],
//
//	    "Operation": "or"
//
//	  }
//
//	],
//
//	"Operation": "and"
//
// }
//
// ```
//
// - To exclude files that contain face information of a male older than 36 years, specify the Query parameter as follows:
//
// > Unlike the previous example, this requires a single face to meet both conditions: older than 36 years and male. This is different from a requirement where an image contains multiple faces, one of which is male and another is older than 36 years. In this request, you must use a `nested` query to ensure that the conditions are met within the same element.
//
// ```
//
// {
//
//	"Operation": "not",
//
//	"SubQueries": [{
//
//		"Operation": "nested",
//
//		"SubQueries": [{
//
//			"Operation": "and",
//
//			"SubQueries": [{
//
//				"Field": "Figures.Age",
//
//				"Operation": "gt",
//
//				"Value": "36"
//
//			}, {
//
//				"Field": "Figures.Gender",
//
//				"Operation": "eq",
//
//				"Value": "male"
//
//			}]
//
//		}]
//
//	}]
//
// }
//
// ```
//
// - To search for JPEG images that have both custom tags and system tags, specify the Query parameter as follows:
//
// ```
//
// {
//
//	"SubQueries":[
//
//	  {
//
//	    "Field":"ContentType",
//
//	    "Value": "image/jpeg",
//
//	    "Operation":"eq"
//
//	  },
//
//	  {
//
//	    "Field":"CustomLabels.test",
//
//	    "Operation":"exist"
//
//	  },
//
//	  {
//
//	    "Field":"Labels.LabelName",
//
//	    "Operation":"exist"
//
//	  }
//
//	],
//
//	"Operation":"and"
//
// }
//
// ```
//
// Based on the preceding search conditions, you can also use aggregation operations to collect statistics and analyze different data. For example, you can calculate the total size, count, average, or extreme values of all files that meet the search conditions, or collect statistics on the size distribution of all images that meet the search conditions.
//
// @param request - SimpleQueryRequest
//
// @return SimpleQueryResponse
func (client *Client) SimpleQuery(request *SimpleQueryRequest) (_result *SimpleQueryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SimpleQueryResponse{}
	_body, _err := client.SimpleQueryWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Pauses a running batch task.
//
// Description:
//
// You can pause a task when it is in the Running state. To resume the task, call the [ResumeBatch](https://help.aliyun.com/document_detail/479914.html) operation.
//
// @param request - SuspendBatchRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SuspendBatchResponse
func (client *Client) SuspendBatchWithOptions(request *SuspendBatchRequest, runtime *dara.RuntimeOptions) (_result *SuspendBatchResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Id) {
		body["Id"] = request.Id
	}

	if !dara.IsNil(request.ProjectName) {
		body["ProjectName"] = request.ProjectName
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SuspendBatch"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SuspendBatchResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Pauses a running batch task.
//
// Description:
//
// You can pause a task when it is in the Running state. To resume the task, call the [ResumeBatch](https://help.aliyun.com/document_detail/479914.html) operation.
//
// @param request - SuspendBatchRequest
//
// @return SuspendBatchResponse
func (client *Client) SuspendBatch(request *SuspendBatchRequest) (_result *SuspendBatchResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SuspendBatchResponse{}
	_body, _err := client.SuspendBatchWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Pauses a trigger that is in the Running state.
//
// Description:
//
// You can pause a trigger when it is in the Running state. To resume execution, call the [ResumeTrigger](https://help.aliyun.com/document_detail/479919.html) operation.
//
// @param request - SuspendTriggerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SuspendTriggerResponse
func (client *Client) SuspendTriggerWithOptions(request *SuspendTriggerRequest, runtime *dara.RuntimeOptions) (_result *SuspendTriggerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Id) {
		body["Id"] = request.Id
	}

	if !dara.IsNil(request.ProjectName) {
		body["ProjectName"] = request.ProjectName
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SuspendTrigger"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SuspendTriggerResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Pauses a trigger that is in the Running state.
//
// Description:
//
// You can pause a trigger when it is in the Running state. To resume execution, call the [ResumeTrigger](https://help.aliyun.com/document_detail/479919.html) operation.
//
// @param request - SuspendTriggerRequest
//
// @return SuspendTriggerResponse
func (client *Client) SuspendTrigger(request *SuspendTriggerRequest) (_result *SuspendTriggerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SuspendTriggerResponse{}
	_body, _err := client.SuspendTriggerWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the information of a batch task, such as the input datasource config, data processing configurations, and batch task tags.
//
// Description:
//
// - When you update a batch task, the task can be updated only when its status is Ready or Failed. The update does not change the current task status.
//
// - After the update is complete, the previously unfinished batch task does not automatically resume execution. You can call the [ResumeBatch](https://help.aliyun.com/document_detail/479914.html) operation to resume the execution of the batch task.
//
// @param tmpReq - UpdateBatchRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateBatchResponse
func (client *Client) UpdateBatchWithOptions(tmpReq *UpdateBatchRequest, runtime *dara.RuntimeOptions) (_result *UpdateBatchResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpdateBatchShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Actions) {
		request.ActionsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Actions, dara.String("Actions"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Input) {
		request.InputShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Input, dara.String("Input"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Tags) {
		request.TagsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Tags, dara.String("Tags"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ActionsShrink) {
		body["Actions"] = request.ActionsShrink
	}

	if !dara.IsNil(request.Id) {
		body["Id"] = request.Id
	}

	if !dara.IsNil(request.InputShrink) {
		body["Input"] = request.InputShrink
	}

	if !dara.IsNil(request.ProjectName) {
		body["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.TagsShrink) {
		body["Tags"] = request.TagsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateBatch"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateBatchResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the information of a batch task, such as the input datasource config, data processing configurations, and batch task tags.
//
// Description:
//
// - When you update a batch task, the task can be updated only when its status is Ready or Failed. The update does not change the current task status.
//
// - After the update is complete, the previously unfinished batch task does not automatically resume execution. You can call the [ResumeBatch](https://help.aliyun.com/document_detail/479914.html) operation to resume the execution of the batch task.
//
// @param request - UpdateBatchRequest
//
// @return UpdateBatchResponse
func (client *Client) UpdateBatch(request *UpdateBatchRequest) (_result *UpdateBatchResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateBatchResponse{}
	_body, _err := client.UpdateBatchWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the information of a dataset.
//
// Description:
//
// - **Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management**.
//
// - When you update a dataset, make sure that the dataset is created. For more information about how to create a dataset, see the request parameter description.
//
// - When you update a dataset, you only need to specify the fields that you want to update. Unspecified fields remain unchanged.
//
// - The dataset update does not take effect immediately. It takes up to 5 minutes for the update to take effect.
//
// @param tmpReq - UpdateDatasetRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateDatasetResponse
func (client *Client) UpdateDatasetWithOptions(tmpReq *UpdateDatasetRequest, runtime *dara.RuntimeOptions) (_result *UpdateDatasetResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpdateDatasetShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.WorkflowParameters) {
		request.WorkflowParametersShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.WorkflowParameters, dara.String("WorkflowParameters"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.DatasetMaxBindCount) {
		query["DatasetMaxBindCount"] = request.DatasetMaxBindCount
	}

	if !dara.IsNil(request.DatasetMaxEntityCount) {
		query["DatasetMaxEntityCount"] = request.DatasetMaxEntityCount
	}

	if !dara.IsNil(request.DatasetMaxFileCount) {
		query["DatasetMaxFileCount"] = request.DatasetMaxFileCount
	}

	if !dara.IsNil(request.DatasetMaxRelationCount) {
		query["DatasetMaxRelationCount"] = request.DatasetMaxRelationCount
	}

	if !dara.IsNil(request.DatasetMaxTotalFileSize) {
		query["DatasetMaxTotalFileSize"] = request.DatasetMaxTotalFileSize
	}

	if !dara.IsNil(request.DatasetName) {
		query["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	if !dara.IsNil(request.WorkflowParametersShrink) {
		query["WorkflowParameters"] = request.WorkflowParametersShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateDataset"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateDatasetResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the information of a dataset.
//
// Description:
//
// - **Before you call this operation, make sure that you fully understand the billing methods and [pricing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management**.
//
// - When you update a dataset, make sure that the dataset is created. For more information about how to create a dataset, see the request parameter description.
//
// - When you update a dataset, you only need to specify the fields that you want to update. Unspecified fields remain unchanged.
//
// - The dataset update does not take effect immediately. It takes up to 5 minutes for the update to take effect.
//
// @param request - UpdateDatasetRequest
//
// @return UpdateDatasetResponse
func (client *Client) UpdateDataset(request *UpdateDatasetRequest) (_result *UpdateDatasetResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateDatasetResponse{}
	_body, _err := client.UpdateDatasetWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates information about a face cluster, such as the cluster name and labels.
//
// Description:
//
//	  Before you call this operation, make sure that you are familiar with the [billing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management (IMM).****
//
//		- Before you call this operation, make sure that you have called the [CreateFigureClusteringTask](https://help.aliyun.com/document_detail/478180.html) operation to cluster all faces in the dataset.
//
//		- The operation updates only the cover image, cluster name, and tags.
//
//		- After the operation is successful, you can call the [GetFigureCluster](https://help.aliyun.com/document_detail/478182.html) or [BatchGetFigureCluster](https://help.aliyun.com/document_detail/2248450.html) operation to query the updated cluster.
//
// @param tmpReq - UpdateFigureClusterRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateFigureClusterResponse
func (client *Client) UpdateFigureClusterWithOptions(tmpReq *UpdateFigureClusterRequest, runtime *dara.RuntimeOptions) (_result *UpdateFigureClusterResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpdateFigureClusterShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.FigureCluster) {
		request.FigureClusterShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.FigureCluster, dara.String("FigureCluster"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.DatasetName) {
		query["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.FigureClusterShrink) {
		query["FigureCluster"] = request.FigureClusterShrink
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateFigureCluster"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateFigureClusterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates information about a face cluster, such as the cluster name and labels.
//
// Description:
//
//	  Before you call this operation, make sure that you are familiar with the [billing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management (IMM).****
//
//		- Before you call this operation, make sure that you have called the [CreateFigureClusteringTask](https://help.aliyun.com/document_detail/478180.html) operation to cluster all faces in the dataset.
//
//		- The operation updates only the cover image, cluster name, and tags.
//
//		- After the operation is successful, you can call the [GetFigureCluster](https://help.aliyun.com/document_detail/478182.html) or [BatchGetFigureCluster](https://help.aliyun.com/document_detail/2248450.html) operation to query the updated cluster.
//
// @param request - UpdateFigureClusterRequest
//
// @return UpdateFigureClusterResponse
func (client *Client) UpdateFigureCluster(request *UpdateFigureClusterRequest) (_result *UpdateFigureClusterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateFigureClusterResponse{}
	_body, _err := client.UpdateFigureClusterWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the partial metadata of the indexed files in a dataset.
//
// Description:
//
//	  Before you call this operation, make sure that you are familiar with the [billing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management (IMM).****
//
//		- You cannot call this operation to update all metadata. You can update only metadata specified by CustomLabels, CustomId, and Figures. For more information, see the "Request parameters" section of this topic.
//
// @param tmpReq - UpdateFileMetaRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateFileMetaResponse
func (client *Client) UpdateFileMetaWithOptions(tmpReq *UpdateFileMetaRequest, runtime *dara.RuntimeOptions) (_result *UpdateFileMetaResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpdateFileMetaShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.File) {
		request.FileShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.File, dara.String("File"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.DatasetName) {
		query["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.FileShrink) {
		query["File"] = request.FileShrink
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateFileMeta"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateFileMetaResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the partial metadata of the indexed files in a dataset.
//
// Description:
//
//	  Before you call this operation, make sure that you are familiar with the [billing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management (IMM).****
//
//		- You cannot call this operation to update all metadata. You can update only metadata specified by CustomLabels, CustomId, and Figures. For more information, see the "Request parameters" section of this topic.
//
// @param request - UpdateFileMetaRequest
//
// @return UpdateFileMetaResponse
func (client *Client) UpdateFileMeta(request *UpdateFileMetaRequest) (_result *UpdateFileMetaResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateFileMetaResponse{}
	_body, _err := client.UpdateFileMetaWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates a spatiotemporal cluster.
//
// Description:
//
//	  Before you call this operation, make sure that you are familiar with the [billing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management (IMM).****
//
//		- Before you call this operation, make sure that you have called the [CreateLocationDateClusteringTask](https://help.aliyun.com/document_detail/478188.html) operation to create spatiotemporal clusters in the project.
//
// @param tmpReq - UpdateLocationDateClusterRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateLocationDateClusterResponse
func (client *Client) UpdateLocationDateClusterWithOptions(tmpReq *UpdateLocationDateClusterRequest, runtime *dara.RuntimeOptions) (_result *UpdateLocationDateClusterResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpdateLocationDateClusterShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CustomLabels) {
		request.CustomLabelsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CustomLabels, dara.String("CustomLabels"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CustomId) {
		query["CustomId"] = request.CustomId
	}

	if !dara.IsNil(request.CustomLabelsShrink) {
		query["CustomLabels"] = request.CustomLabelsShrink
	}

	if !dara.IsNil(request.DatasetName) {
		query["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.ObjectId) {
		query["ObjectId"] = request.ObjectId
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.Title) {
		query["Title"] = request.Title
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateLocationDateCluster"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateLocationDateClusterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a spatiotemporal cluster.
//
// Description:
//
//	  Before you call this operation, make sure that you are familiar with the [billing](https://help.aliyun.com/document_detail/477042.html) of Intelligent Media Management (IMM).****
//
//		- Before you call this operation, make sure that you have called the [CreateLocationDateClusteringTask](https://help.aliyun.com/document_detail/478188.html) operation to create spatiotemporal clusters in the project.
//
// @param request - UpdateLocationDateClusterRequest
//
// @return UpdateLocationDateClusterResponse
func (client *Client) UpdateLocationDateCluster(request *UpdateLocationDateClusterRequest) (_result *UpdateLocationDateClusterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateLocationDateClusterResponse{}
	_body, _err := client.UpdateLocationDateClusterWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the information of an existing project.
//
// Description:
//
// - When updating project information, ensure that the project has been successfully created. For more information about creating a project, refer to the request parameter descriptions.
//
// - When updating project information, you only need to specify the fields that you want to update. Unspecified fields remain unchanged.
//
// - Project updates do not take effect immediately. It may take up to 5 minutes for the updates to take effect.
//
// @param tmpReq - UpdateProjectRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateProjectResponse
func (client *Client) UpdateProjectWithOptions(tmpReq *UpdateProjectRequest, runtime *dara.RuntimeOptions) (_result *UpdateProjectResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpdateProjectShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Tag) {
		request.TagShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Tag, dara.String("Tag"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.DatasetMaxBindCount) {
		query["DatasetMaxBindCount"] = request.DatasetMaxBindCount
	}

	if !dara.IsNil(request.DatasetMaxEntityCount) {
		query["DatasetMaxEntityCount"] = request.DatasetMaxEntityCount
	}

	if !dara.IsNil(request.DatasetMaxFileCount) {
		query["DatasetMaxFileCount"] = request.DatasetMaxFileCount
	}

	if !dara.IsNil(request.DatasetMaxRelationCount) {
		query["DatasetMaxRelationCount"] = request.DatasetMaxRelationCount
	}

	if !dara.IsNil(request.DatasetMaxTotalFileSize) {
		query["DatasetMaxTotalFileSize"] = request.DatasetMaxTotalFileSize
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.ProjectMaxDatasetCount) {
		query["ProjectMaxDatasetCount"] = request.ProjectMaxDatasetCount
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.ServiceRole) {
		query["ServiceRole"] = request.ServiceRole
	}

	if !dara.IsNil(request.TagShrink) {
		query["Tag"] = request.TagShrink
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateProject"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateProjectResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the information of an existing project.
//
// Description:
//
// - When updating project information, ensure that the project has been successfully created. For more information about creating a project, refer to the request parameter descriptions.
//
// - When updating project information, you only need to specify the fields that you want to update. Unspecified fields remain unchanged.
//
// - Project updates do not take effect immediately. It may take up to 5 minutes for the updates to take effect.
//
// @param request - UpdateProjectRequest
//
// @return UpdateProjectResponse
func (client *Client) UpdateProject(request *UpdateProjectRequest) (_result *UpdateProjectResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateProjectResponse{}
	_body, _err := client.UpdateProjectWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates story information, such as the name and cover.
//
// @param tmpReq - UpdateStoryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateStoryResponse
func (client *Client) UpdateStoryWithOptions(tmpReq *UpdateStoryRequest, runtime *dara.RuntimeOptions) (_result *UpdateStoryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpdateStoryShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Cover) {
		request.CoverShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Cover, dara.String("Cover"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.CustomLabels) {
		request.CustomLabelsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CustomLabels, dara.String("CustomLabels"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CoverShrink) {
		body["Cover"] = request.CoverShrink
	}

	if !dara.IsNil(request.CustomId) {
		body["CustomId"] = request.CustomId
	}

	if !dara.IsNil(request.CustomLabelsShrink) {
		body["CustomLabels"] = request.CustomLabelsShrink
	}

	if !dara.IsNil(request.DatasetName) {
		body["DatasetName"] = request.DatasetName
	}

	if !dara.IsNil(request.ObjectId) {
		body["ObjectId"] = request.ObjectId
	}

	if !dara.IsNil(request.ProjectName) {
		body["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.StoryName) {
		body["StoryName"] = request.StoryName
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateStory"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateStoryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates story information, such as the name and cover.
//
// @param request - UpdateStoryRequest
//
// @return UpdateStoryResponse
func (client *Client) UpdateStory(request *UpdateStoryRequest) (_result *UpdateStoryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateStoryResponse{}
	_body, _err := client.UpdateStoryWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates trigger information, such as the input datasource config, data processing configurations, and trigger labels.
//
// Description:
//
// - Only trigger tasks in the Ready or Failed state can be updated. The update does not change the task status.
//
// - After the update is complete, previously unfinished trigger tasks are no longer executed. You can call the [ResumeTrigger](https://help.aliyun.com/document_detail/479916.html) operation to resume the execution of the trigger task.
//
// @param tmpReq - UpdateTriggerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateTriggerResponse
func (client *Client) UpdateTriggerWithOptions(tmpReq *UpdateTriggerRequest, runtime *dara.RuntimeOptions) (_result *UpdateTriggerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpdateTriggerShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Actions) {
		request.ActionsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Actions, dara.String("Actions"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Input) {
		request.InputShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Input, dara.String("Input"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Tags) {
		request.TagsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Tags, dara.String("Tags"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ActionsShrink) {
		body["Actions"] = request.ActionsShrink
	}

	if !dara.IsNil(request.Id) {
		body["Id"] = request.Id
	}

	if !dara.IsNil(request.InputShrink) {
		body["Input"] = request.InputShrink
	}

	if !dara.IsNil(request.ProjectName) {
		body["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.TagsShrink) {
		body["Tags"] = request.TagsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateTrigger"),
		Version:     dara.String("2020-09-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateTriggerResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates trigger information, such as the input datasource config, data processing configurations, and trigger labels.
//
// Description:
//
// - Only trigger tasks in the Ready or Failed state can be updated. The update does not change the task status.
//
// - After the update is complete, previously unfinished trigger tasks are no longer executed. You can call the [ResumeTrigger](https://help.aliyun.com/document_detail/479916.html) operation to resume the execution of the trigger task.
//
// @param request - UpdateTriggerRequest
//
// @return UpdateTriggerResponse
func (client *Client) UpdateTrigger(request *UpdateTriggerRequest) (_result *UpdateTriggerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateTriggerResponse{}
	_body, _err := client.UpdateTriggerWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

func (client *Client) contextualAnswerWithSSE_opYieldFunc(_yield chan *ContextualAnswerResponse, _yieldErr chan error, tmpReq *ContextualAnswerRequest, runtime *dara.RuntimeOptions) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err := tmpReq.Validate()
		if _err != nil {
			_yieldErr <- _err
			return
		}
	}
	request := &ContextualAnswerShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Files) {
		request.FilesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Files, dara.String("Files"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Messages) {
		request.MessagesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Messages, dara.String("Messages"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.FilesShrink) {
		body["Files"] = request.FilesShrink
	}

	if !dara.IsNil(request.MessagesShrink) {
		body["Messages"] = request.MessagesShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ContextualAnswer"),
		Version:     dara.String("2020-09-30"),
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
