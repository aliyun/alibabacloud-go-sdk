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
	client.ProductId = dara.String("Yike")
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
	client.Endpoint, _err = client.GetEndpoint(dara.String("yike"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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
// Adds members to a project.
//
// Description:
//
// Adds users under the same Alibaba Cloud account to a specified project in the default workspace of the Alibaba Cloud account, and grants the Edit permission by default. ProjectId specifies the project ID. YikeUserIds specifies a comma-separated list of Yike user IDs, which are not Alibaba Cloud UIDs. Currently, only the default workspace of the Alibaba Cloud account is supported, and projects in newly created workspaces are not supported. This operation follows the behavior of the original member API operation: adding an existing member resets the project permissions. Regular members are assigned the Edit permission, and SuperAdmins of the default workspace retain the Manage permission. Only Alibaba Cloud accounts that have activated ProductionOpenAPI are supported. Default Alibaba Cloud account projects (pd_Alibaba Cloud account ID) are not supported.
//
// @param request - AddProjectMembersRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddProjectMembersResponse
func (client *Client) AddProjectMembersWithOptions(request *AddProjectMembersRequest, runtime *dara.RuntimeOptions) (_result *AddProjectMembersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ProjectId) {
		query["ProjectId"] = request.ProjectId
	}

	if !dara.IsNil(request.YikeUserIds) {
		query["YikeUserIds"] = request.YikeUserIds
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddProjectMembers"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddProjectMembersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds members to a project.
//
// Description:
//
// Adds users under the same Alibaba Cloud account to a specified project in the default workspace of the Alibaba Cloud account, and grants the Edit permission by default. ProjectId specifies the project ID. YikeUserIds specifies a comma-separated list of Yike user IDs, which are not Alibaba Cloud UIDs. Currently, only the default workspace of the Alibaba Cloud account is supported, and projects in newly created workspaces are not supported. This operation follows the behavior of the original member API operation: adding an existing member resets the project permissions. Regular members are assigned the Edit permission, and SuperAdmins of the default workspace retain the Manage permission. Only Alibaba Cloud accounts that have activated ProductionOpenAPI are supported. Default Alibaba Cloud account projects (pd_Alibaba Cloud account ID) are not supported.
//
// @param request - AddProjectMembersRequest
//
// @return AddProjectMembersResponse
func (client *Client) AddProjectMembers(request *AddProjectMembersRequest) (_result *AddProjectMembersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddProjectMembersResponse{}
	_body, _err := client.AddProjectMembersWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the information of multiple media assets.
//
// Description:
//
// ## Request description
//
// This API operation queries media asset content understanding jobs.
//
// @param request - BatchGetMediasRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BatchGetMediasResponse
func (client *Client) BatchGetMediasWithOptions(request *BatchGetMediasRequest, runtime *dara.RuntimeOptions) (_result *BatchGetMediasResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AuthTimeout) {
		query["AuthTimeout"] = request.AuthTimeout
	}

	if !dara.IsNil(request.BizConfig) {
		query["BizConfig"] = request.BizConfig
	}

	if !dara.IsNil(request.IsPublicAsset) {
		query["IsPublicAsset"] = request.IsPublicAsset
	}

	if !dara.IsNil(request.MediaIds) {
		query["MediaIds"] = request.MediaIds
	}

	if !dara.IsNil(request.ProjectId) {
		query["ProjectId"] = request.ProjectId
	}

	if !dara.IsNil(request.ReferenceIds) {
		query["ReferenceIds"] = request.ReferenceIds
	}

	if !dara.IsNil(request.ReturnDynamicMeta) {
		query["ReturnDynamicMeta"] = request.ReturnDynamicMeta
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("BatchGetMedias"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &BatchGetMediasResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the information of multiple media assets.
//
// Description:
//
// ## Request description
//
// This API operation queries media asset content understanding jobs.
//
// @param request - BatchGetMediasRequest
//
// @return BatchGetMediasResponse
func (client *Client) BatchGetMedias(request *BatchGetMediasRequest) (_result *BatchGetMediasResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &BatchGetMediasResponse{}
	_body, _err := client.BatchGetMediasWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries multiple video character replacement jobs.
//
// Description:
//
// Queries the status and results of multiple video character replacement jobs. JobIds is a comma-separated string of job IDs. The response includes a JobList. The input parameters for each job are located in the AppInputConfig field. For the single query operation GetVideoCharacterReplaceJob, the corresponding field is AppParams. When the Status is Finished, you can retrieve the output media assets from the Result field.
//
// @param request - BatchGetVideoCharacterReplaceJobsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BatchGetVideoCharacterReplaceJobsResponse
func (client *Client) BatchGetVideoCharacterReplaceJobsWithOptions(request *BatchGetVideoCharacterReplaceJobsRequest, runtime *dara.RuntimeOptions) (_result *BatchGetVideoCharacterReplaceJobsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.JobIds) {
		query["JobIds"] = request.JobIds
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("BatchGetVideoCharacterReplaceJobs"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &BatchGetVideoCharacterReplaceJobsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries multiple video character replacement jobs.
//
// Description:
//
// Queries the status and results of multiple video character replacement jobs. JobIds is a comma-separated string of job IDs. The response includes a JobList. The input parameters for each job are located in the AppInputConfig field. For the single query operation GetVideoCharacterReplaceJob, the corresponding field is AppParams. When the Status is Finished, you can retrieve the output media assets from the Result field.
//
// @param request - BatchGetVideoCharacterReplaceJobsRequest
//
// @return BatchGetVideoCharacterReplaceJobsResponse
func (client *Client) BatchGetVideoCharacterReplaceJobs(request *BatchGetVideoCharacterReplaceJobsRequest) (_result *BatchGetVideoCharacterReplaceJobsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &BatchGetVideoCharacterReplaceJobsResponse{}
	_body, _err := client.BatchGetVideoCharacterReplaceJobsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Cancels a generation task.
//
// @param request - CancelGenerationJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CancelGenerationJobResponse
func (client *Client) CancelGenerationJobWithOptions(request *CancelGenerationJobRequest, runtime *dara.RuntimeOptions) (_result *CancelGenerationJobResponse, _err error) {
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

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CancelGenerationJob"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CancelGenerationJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Cancels a generation task.
//
// @param request - CancelGenerationJobRequest
//
// @return CancelGenerationJobResponse
func (client *Client) CancelGenerationJob(request *CancelGenerationJobRequest) (_result *CancelGenerationJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CancelGenerationJobResponse{}
	_body, _err := client.CancelGenerationJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a media asset category.
//
// Description:
//
// Categories support up to three levels of hierarchy, and each level supports up to 100 subcategories.
//
// @param request - CreateAssetCategoryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateAssetCategoryResponse
func (client *Client) CreateAssetCategoryWithOptions(request *CreateAssetCategoryRequest, runtime *dara.RuntimeOptions) (_result *CreateAssetCategoryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CategoryName) {
		query["CategoryName"] = request.CategoryName
	}

	if !dara.IsNil(request.ParentId) {
		query["ParentId"] = request.ParentId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateAssetCategory"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateAssetCategoryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a media asset category.
//
// Description:
//
// Categories support up to three levels of hierarchy, and each level supports up to 100 subcategories.
//
// @param request - CreateAssetCategoryRequest
//
// @return CreateAssetCategoryResponse
func (client *Client) CreateAssetCategory(request *CreateAssetCategoryRequest) (_result *CreateAssetCategoryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateAssetCategoryResponse{}
	_body, _err := client.CreateAssetCategoryWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an infinite canvas.
//
// Description:
//
// ## Request description
//
// This API queries media asset content understanding jobs.
//
// @param request - CreateInfiniteCanvasRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateInfiniteCanvasResponse
func (client *Client) CreateInfiniteCanvasWithOptions(request *CreateInfiniteCanvasRequest, runtime *dara.RuntimeOptions) (_result *CreateInfiniteCanvasResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CoverUrl) {
		query["CoverUrl"] = request.CoverUrl
	}

	if !dara.IsNil(request.ProductionId) {
		query["ProductionId"] = request.ProductionId
	}

	if !dara.IsNil(request.ProjectId) {
		query["ProjectId"] = request.ProjectId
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
		Action:      dara.String("CreateInfiniteCanvas"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateInfiniteCanvasResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an infinite canvas.
//
// Description:
//
// ## Request description
//
// This API queries media asset content understanding jobs.
//
// @param request - CreateInfiniteCanvasRequest
//
// @return CreateInfiniteCanvasResponse
func (client *Client) CreateInfiniteCanvas(request *CreateInfiniteCanvasRequest) (_result *CreateInfiniteCanvasResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateInfiniteCanvasResponse{}
	_body, _err := client.CreateInfiniteCanvasWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Generates Object Storage Service (OSS) upload credentials for client-side direct upload without registering media assets or creating media asset records.
//
// Description:
//
// ## Request description
//
// - This operation generates temporary OSS upload credentials to allow clients to upload files directly to a specified OSS bucket.
//
// - The FileExt parameter is required. It specifies the extension of the file to upload, such as mp4 or wav. Do not include a period.
//
// - The FileType parameter is optional. The default value is Media. It affects the path segment in the returned ObjectKey.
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
	if !dara.IsNil(request.BizConfig) {
		query["BizConfig"] = request.BizConfig
	}

	if !dara.IsNil(request.CredentialType) {
		query["CredentialType"] = request.CredentialType
	}

	if !dara.IsNil(request.FileExt) {
		query["FileExt"] = request.FileExt
	}

	if !dara.IsNil(request.FileType) {
		query["FileType"] = request.FileType
	}

	if !dara.IsNil(request.TargetBucket) {
		query["TargetBucket"] = request.TargetBucket
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateOssUpload"),
		Version:     dara.String("2026-07-07"),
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
// Generates Object Storage Service (OSS) upload credentials for client-side direct upload without registering media assets or creating media asset records.
//
// Description:
//
// ## Request description
//
// - This operation generates temporary OSS upload credentials to allow clients to upload files directly to a specified OSS bucket.
//
// - The FileExt parameter is required. It specifies the extension of the file to upload, such as mp4 or wav. Do not include a period.
//
// - The FileType parameter is optional. The default value is Media. It affects the path segment in the returned ObjectKey.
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
// Creates a project.
//
// Description:
//
// Creates a project in a specified workspace and returns the project ID. If WorkspaceId is not specified, the default workspace of the current account is used. After the project is created, you can call GetProject to query the details or call ListProjects to list projects.
//
// @param request - CreateProjectRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateProjectResponse
func (client *Client) CreateProjectWithOptions(request *CreateProjectRequest, runtime *dara.RuntimeOptions) (_result *CreateProjectResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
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
		Action:      dara.String("CreateProject"),
		Version:     dara.String("2026-07-07"),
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
// Creates a project in a specified workspace and returns the project ID. If WorkspaceId is not specified, the default workspace of the current account is used. After the project is created, you can call GetProject to query the details or call ListProjects to list projects.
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
// Creates a storyboard and saves it to the database. A storyboard serves as a container for the entire video production workflow, storing basic information such as the type, name, resolution, aspect ratio, style, and description, along with material lists, shot lists, and status nodes for script generation and final video synthesis. Upon successful creation, a storyboard ID is returned as the unique credential for all subsequent operations, including script generation, shot generation, synthesis, and querying.
//
// @param request - CreateStoryboardRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateStoryboardResponse
func (client *Client) CreateStoryboardWithOptions(request *CreateStoryboardRequest, runtime *dara.RuntimeOptions) (_result *CreateStoryboardResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AspectRatio) {
		query["AspectRatio"] = request.AspectRatio
	}

	if !dara.IsNil(request.CustomParams) {
		query["CustomParams"] = request.CustomParams
	}

	if !dara.IsNil(request.Language) {
		query["Language"] = request.Language
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.Resolution) {
		query["Resolution"] = request.Resolution
	}

	if !dara.IsNil(request.ScriptType) {
		query["ScriptType"] = request.ScriptType
	}

	if !dara.IsNil(request.ScriptUrl) {
		query["ScriptUrl"] = request.ScriptUrl
	}

	if !dara.IsNil(request.StoryboardType) {
		query["StoryboardType"] = request.StoryboardType
	}

	if !dara.IsNil(request.Style) {
		query["Style"] = request.Style
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	if !dara.IsNil(request.VideoModel) {
		query["VideoModel"] = request.VideoModel
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateStoryboard"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateStoryboardResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a storyboard and saves it to the database. A storyboard serves as a container for the entire video production workflow, storing basic information such as the type, name, resolution, aspect ratio, style, and description, along with material lists, shot lists, and status nodes for script generation and final video synthesis. Upon successful creation, a storyboard ID is returned as the unique credential for all subsequent operations, including script generation, shot generation, synthesis, and querying.
//
// @param request - CreateStoryboardRequest
//
// @return CreateStoryboardResponse
func (client *Client) CreateStoryboard(request *CreateStoryboardRequest) (_result *CreateStoryboardResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateStoryboardResponse{}
	_body, _err := client.CreateStoryboardWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates or overwrites a media asset for upload and retrieves upload credentials.
//
// Description:
//
// ## Request description
//
// - This operation supports two modes: creating a new media asset and overwriting an existing one.
//
// - When creating a new media asset, the FileInfo and MediaMetaData parameters are required.
//
// - When overwriting an existing media asset, set Overwrite to true and provide MediaId.
//
// - You can specify the credential type by using CredentialType. The default value is STS_TOKEN.
//
// @param request - CreateUploadMediaRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateUploadMediaResponse
func (client *Client) CreateUploadMediaWithOptions(request *CreateUploadMediaRequest, runtime *dara.RuntimeOptions) (_result *CreateUploadMediaResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BizConfig) {
		query["BizConfig"] = request.BizConfig
	}

	if !dara.IsNil(request.CredentialType) {
		query["CredentialType"] = request.CredentialType
	}

	if !dara.IsNil(request.EntityId) {
		query["EntityId"] = request.EntityId
	}

	if !dara.IsNil(request.FileInfo) {
		query["FileInfo"] = request.FileInfo
	}

	if !dara.IsNil(request.MediaId) {
		query["MediaId"] = request.MediaId
	}

	if !dara.IsNil(request.MediaMetaData) {
		query["MediaMetaData"] = request.MediaMetaData
	}

	if !dara.IsNil(request.Overwrite) {
		query["Overwrite"] = request.Overwrite
	}

	if !dara.IsNil(request.ProjectId) {
		query["ProjectId"] = request.ProjectId
	}

	if !dara.IsNil(request.StorageLocation) {
		query["StorageLocation"] = request.StorageLocation
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateUploadMedia"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateUploadMediaResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates or overwrites a media asset for upload and retrieves upload credentials.
//
// Description:
//
// ## Request description
//
// - This operation supports two modes: creating a new media asset and overwriting an existing one.
//
// - When creating a new media asset, the FileInfo and MediaMetaData parameters are required.
//
// - When overwriting an existing media asset, set Overwrite to true and provide MediaId.
//
// - You can specify the credential type by using CredentialType. The default value is STS_TOKEN.
//
// @param request - CreateUploadMediaRequest
//
// @return CreateUploadMediaResponse
func (client *Client) CreateUploadMedia(request *CreateUploadMediaRequest) (_result *CreateUploadMediaResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateUploadMediaResponse{}
	_body, _err := client.CreateUploadMediaWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a studio.
//
// Description:
//
// Creates a studio and triggers the automatic creation of a default project for the studio. Returns the WorkspaceId and the ProjectId of the default project. You can use the ProjectId directly without creating the default project again.
//
// @param request - CreateWorkspaceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateWorkspaceResponse
func (client *Client) CreateWorkspaceWithOptions(request *CreateWorkspaceRequest, runtime *dara.RuntimeOptions) (_result *CreateWorkspaceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Title) {
		query["Title"] = request.Title
	}

	if !dara.IsNil(request.UserCountLimit) {
		query["UserCountLimit"] = request.UserCountLimit
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateWorkspace"),
		Version:     dara.String("2026-07-07"),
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
// Creates a studio.
//
// Description:
//
// Creates a studio and triggers the automatic creation of a default project for the studio. Returns the WorkspaceId and the ProjectId of the default project. You can use the ProjectId directly without creating the default project again.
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
// Deletes a media asset category.
//
// Description:
//
// This operation also deletes its subcategories, including level-2 and level-3 subcategories. Proceed with caution.
//
// @param request - DeleteAssetCategoryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteAssetCategoryResponse
func (client *Client) DeleteAssetCategoryWithOptions(request *DeleteAssetCategoryRequest, runtime *dara.RuntimeOptions) (_result *DeleteAssetCategoryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CategoryId) {
		query["CategoryId"] = request.CategoryId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteAssetCategory"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteAssetCategoryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a media asset category.
//
// Description:
//
// This operation also deletes its subcategories, including level-2 and level-3 subcategories. Proceed with caution.
//
// @param request - DeleteAssetCategoryRequest
//
// @return DeleteAssetCategoryResponse
func (client *Client) DeleteAssetCategory(request *DeleteAssetCategoryRequest) (_result *DeleteAssetCategoryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteAssetCategoryResponse{}
	_body, _err := client.DeleteAssetCategoryWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an infinite canvas.
//
// Description:
//
// ## Request description
//
// This API operation queries media asset content understanding jobs.
//
// @param request - DeleteInfiniteCanvasRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteInfiniteCanvasResponse
func (client *Client) DeleteInfiniteCanvasWithOptions(request *DeleteInfiniteCanvasRequest, runtime *dara.RuntimeOptions) (_result *DeleteInfiniteCanvasResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CanvasId) {
		query["CanvasId"] = request.CanvasId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteInfiniteCanvas"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteInfiniteCanvasResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an infinite canvas.
//
// Description:
//
// ## Request description
//
// This API operation queries media asset content understanding jobs.
//
// @param request - DeleteInfiniteCanvasRequest
//
// @return DeleteInfiniteCanvasResponse
func (client *Client) DeleteInfiniteCanvas(request *DeleteInfiniteCanvasRequest) (_result *DeleteInfiniteCanvasResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteInfiniteCanvasResponse{}
	_body, _err := client.DeleteInfiniteCanvasWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes media asset information.
//
// @param request - DeleteMediasRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteMediasResponse
func (client *Client) DeleteMediasWithOptions(request *DeleteMediasRequest, runtime *dara.RuntimeOptions) (_result *DeleteMediasResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BizConfig) {
		query["BizConfig"] = request.BizConfig
	}

	if !dara.IsNil(request.DeletePhysicalFiles) {
		query["DeletePhysicalFiles"] = request.DeletePhysicalFiles
	}

	if !dara.IsNil(request.InputURLs) {
		query["InputURLs"] = request.InputURLs
	}

	if !dara.IsNil(request.MediaIds) {
		query["MediaIds"] = request.MediaIds
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteMedias"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteMediasResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes media asset information.
//
// @param request - DeleteMediasRequest
//
// @return DeleteMediasResponse
func (client *Client) DeleteMedias(request *DeleteMediasRequest) (_result *DeleteMediasResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteMediasResponse{}
	_body, _err := client.DeleteMediasWithOptions(request, runtime)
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
// Deletes a project by ProjectId. The caller must have project management permissions.
//
// Default projects cannot be deleted. If you attempt to delete a default project, DefaultProductionNotSupported is returned. This operation marks the project as deleted and does not physically delete all assets in the project.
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
	if !dara.IsNil(request.ProjectId) {
		query["ProjectId"] = request.ProjectId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteProject"),
		Version:     dara.String("2026-07-07"),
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
// Deletes a project by ProjectId. The caller must have project management permissions.
//
// Default projects cannot be deleted. If you attempt to delete a default project, DefaultProductionNotSupported is returned. This operation marks the project as deleted and does not physically delete all assets in the project.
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
// Retrieves the logon token for an enterprise account.
//
// Description:
//
//	Notice:  The AI generation-related API operations in the current 2026-03-19 API version will be retired soon. Upgrade to the 2026-07-07 API version.
//
// @param request - GenerateYikeLoginTokenRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GenerateYikeLoginTokenResponse
func (client *Client) GenerateYikeLoginTokenWithOptions(request *GenerateYikeLoginTokenRequest, runtime *dara.RuntimeOptions) (_result *GenerateYikeLoginTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AutoCreateProduction) {
		query["AutoCreateProduction"] = request.AutoCreateProduction
	}

	if !dara.IsNil(request.Expires) {
		query["Expires"] = request.Expires
	}

	if !dara.IsNil(request.NickName) {
		query["NickName"] = request.NickName
	}

	if !dara.IsNil(request.ProductionAuth) {
		query["ProductionAuth"] = request.ProductionAuth
	}

	if !dara.IsNil(request.SubUserCredit) {
		query["SubUserCredit"] = request.SubUserCredit
	}

	if !dara.IsNil(request.Tenant) {
		query["Tenant"] = request.Tenant
	}

	if !dara.IsNil(request.UserName) {
		query["UserName"] = request.UserName
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GenerateYikeLoginToken"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GenerateYikeLoginTokenResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the logon token for an enterprise account.
//
// Description:
//
//	Notice:  The AI generation-related API operations in the current 2026-03-19 API version will be retired soon. Upgrade to the 2026-07-07 API version.
//
// @param request - GenerateYikeLoginTokenRequest
//
// @return GenerateYikeLoginTokenResponse
func (client *Client) GenerateYikeLoginToken(request *GenerateYikeLoginTokenRequest) (_result *GenerateYikeLoginTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GenerateYikeLoginTokenResponse{}
	_body, _err := client.GenerateYikeLoginTokenWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves an intelligent workflow task.
//
// @param request - GetAIAppJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAIAppJobResponse
func (client *Client) GetAIAppJobWithOptions(request *GetAIAppJobRequest, runtime *dara.RuntimeOptions) (_result *GetAIAppJobResponse, _err error) {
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

	if !dara.IsNil(request.OnlyOutputs) {
		query["OnlyOutputs"] = request.OnlyOutputs
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAIAppJob"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAIAppJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves an intelligent workflow task.
//
// @param request - GetAIAppJobRequest
//
// @return GetAIAppJobResponse
func (client *Client) GetAIAppJob(request *GetAIAppJobRequest) (_result *GetAIAppJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetAIAppJobResponse{}
	_body, _err := client.GetAIAppJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries an asynchronous task of the agent node.
//
// @param request - GetAgentJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAgentJobResponse
func (client *Client) GetAgentJobWithOptions(request *GetAgentJobRequest, runtime *dara.RuntimeOptions) (_result *GetAgentJobResponse, _err error) {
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

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAgentJob"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAgentJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries an asynchronous task of the agent node.
//
// @param request - GetAgentJobRequest
//
// @return GetAgentJobResponse
func (client *Client) GetAgentJob(request *GetAgentJobRequest) (_result *GetAgentJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetAgentJobResponse{}
	_body, _err := client.GetAgentJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details of a specified category and a list of its subcategories.
//
// @param request - GetAssetCategoryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAssetCategoryResponse
func (client *Client) GetAssetCategoryWithOptions(request *GetAssetCategoryRequest, runtime *dara.RuntimeOptions) (_result *GetAssetCategoryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CategoryId) {
		query["CategoryId"] = request.CategoryId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAssetCategory"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAssetCategoryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of a specified category and a list of its subcategories.
//
// @param request - GetAssetCategoryRequest
//
// @return GetAssetCategoryResponse
func (client *Client) GetAssetCategory(request *GetAssetCategoryRequest) (_result *GetAssetCategoryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetAssetCategoryResponse{}
	_body, _err := client.GetAssetCategoryWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries an image generation task.
//
// @param request - GetImageGenerationJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetImageGenerationJobResponse
func (client *Client) GetImageGenerationJobWithOptions(request *GetImageGenerationJobRequest, runtime *dara.RuntimeOptions) (_result *GetImageGenerationJobResponse, _err error) {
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

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetImageGenerationJob"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetImageGenerationJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries an image generation task.
//
// @param request - GetImageGenerationJobRequest
//
// @return GetImageGenerationJobResponse
func (client *Client) GetImageGenerationJob(request *GetImageGenerationJobRequest) (_result *GetImageGenerationJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetImageGenerationJobResponse{}
	_body, _err := client.GetImageGenerationJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries an infinite canvas.
//
// Description:
//
// ## Request description
//
// This API queries media asset content understanding jobs.
//
// @param request - GetInfiniteCanvasRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetInfiniteCanvasResponse
func (client *Client) GetInfiniteCanvasWithOptions(request *GetInfiniteCanvasRequest, runtime *dara.RuntimeOptions) (_result *GetInfiniteCanvasResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CanvasId) {
		query["CanvasId"] = request.CanvasId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetInfiniteCanvas"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetInfiniteCanvasResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries an infinite canvas.
//
// Description:
//
// ## Request description
//
// This API queries media asset content understanding jobs.
//
// @param request - GetInfiniteCanvasRequest
//
// @return GetInfiniteCanvasResponse
func (client *Client) GetInfiniteCanvas(request *GetInfiniteCanvasRequest) (_result *GetInfiniteCanvasResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetInfiniteCanvasResponse{}
	_body, _err := client.GetInfiniteCanvasWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries media assets.
//
// Description:
//
// ## Request description
//
// This API operation queries media asset content understanding jobs.
//
// @param request - GetMediaRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetMediaResponse
func (client *Client) GetMediaWithOptions(request *GetMediaRequest, runtime *dara.RuntimeOptions) (_result *GetMediaResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AuthTimeout) {
		query["AuthTimeout"] = request.AuthTimeout
	}

	if !dara.IsNil(request.BizConfig) {
		query["BizConfig"] = request.BizConfig
	}

	if !dara.IsNil(request.InputURL) {
		query["InputURL"] = request.InputURL
	}

	if !dara.IsNil(request.IsPublicAsset) {
		query["IsPublicAsset"] = request.IsPublicAsset
	}

	if !dara.IsNil(request.MediaId) {
		query["MediaId"] = request.MediaId
	}

	if !dara.IsNil(request.ProjectId) {
		query["ProjectId"] = request.ProjectId
	}

	if !dara.IsNil(request.ReferenceId) {
		query["ReferenceId"] = request.ReferenceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetMedia"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetMediaResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries media assets.
//
// Description:
//
// ## Request description
//
// This API operation queries media asset content understanding jobs.
//
// @param request - GetMediaRequest
//
// @return GetMediaResponse
func (client *Client) GetMedia(request *GetMediaRequest) (_result *GetMediaResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetMediaResponse{}
	_body, _err := client.GetMediaWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries media content comprehension jobs.
//
// Description:
//
// ## Request description
//
// This operation queries media content comprehension jobs.
//
// @param request - GetMediaComprehensionJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetMediaComprehensionJobResponse
func (client *Client) GetMediaComprehensionJobWithOptions(request *GetMediaComprehensionJobRequest, runtime *dara.RuntimeOptions) (_result *GetMediaComprehensionJobResponse, _err error) {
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

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetMediaComprehensionJob"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetMediaComprehensionJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries media content comprehension jobs.
//
// Description:
//
// ## Request description
//
// This operation queries media content comprehension jobs.
//
// @param request - GetMediaComprehensionJobRequest
//
// @return GetMediaComprehensionJobResponse
func (client *Client) GetMediaComprehensionJob(request *GetMediaComprehensionJobRequest) (_result *GetMediaComprehensionJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetMediaComprehensionJobResponse{}
	_body, _err := client.GetMediaComprehensionJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries an intelligent video montage task.
//
// Description:
//
// The IDs in the examples are masked. When querying, use the complete JobId returned when the task is submitted. Do not pass example values that contain `****`. Pass the JobId returned by SubmitMontageJob to query the task progress and delivery results. Query the task every 5 to 10 seconds until the task succeeds or fails.
//
// ### Determine task status
//
// - When MontageJob.Status is Queued or Running, the task is queued or running. You can check the current stage through MontageJob.Stage. ShotsScript indicates generating the shot script, MaterialSupplement indicates supplementing materials, EditAssemble indicates assembling the timeline and rendering based on the configuration, and Completed indicates completion.
//
// - When Status is Succeeded, you can obtain the results. When Status is Failed, stop polling. When troubleshooting a failed task, keep the JobId, RequestId, and Stage.
//
// ### Obtain results
//
// The following fields show examples of two delivery modes. The actual return depends on the configuration during submission.
//
// - By default, a final video is generated. Parse MontageJob.ResultUrls from a JSON string into an array, and read the Url of each item to obtain the final video. MediaId indicates the media asset ID of the final video, and Duration indicates the duration of the final video in seconds.
//
// - If you set Config.Assemble.RenderEnabled to false during submission, only the timeline is output. Parse MontageJob.Timelines from a JSON string into an array, and read TimelineId and DownloadURL.
//
// If the download URL expires, you can use the same JobId to query again.
//
// @param request - GetMontageJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetMontageJobResponse
func (client *Client) GetMontageJobWithOptions(request *GetMontageJobRequest, runtime *dara.RuntimeOptions) (_result *GetMontageJobResponse, _err error) {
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

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetMontageJob"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetMontageJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries an intelligent video montage task.
//
// Description:
//
// The IDs in the examples are masked. When querying, use the complete JobId returned when the task is submitted. Do not pass example values that contain `****`. Pass the JobId returned by SubmitMontageJob to query the task progress and delivery results. Query the task every 5 to 10 seconds until the task succeeds or fails.
//
// ### Determine task status
//
// - When MontageJob.Status is Queued or Running, the task is queued or running. You can check the current stage through MontageJob.Stage. ShotsScript indicates generating the shot script, MaterialSupplement indicates supplementing materials, EditAssemble indicates assembling the timeline and rendering based on the configuration, and Completed indicates completion.
//
// - When Status is Succeeded, you can obtain the results. When Status is Failed, stop polling. When troubleshooting a failed task, keep the JobId, RequestId, and Stage.
//
// ### Obtain results
//
// The following fields show examples of two delivery modes. The actual return depends on the configuration during submission.
//
// - By default, a final video is generated. Parse MontageJob.ResultUrls from a JSON string into an array, and read the Url of each item to obtain the final video. MediaId indicates the media asset ID of the final video, and Duration indicates the duration of the final video in seconds.
//
// - If you set Config.Assemble.RenderEnabled to false during submission, only the timeline is output. Parse MontageJob.Timelines from a JSON string into an array, and read TimelineId and DownloadURL.
//
// If the download URL expires, you can use the same JobId to query again.
//
// @param request - GetMontageJobRequest
//
// @return GetMontageJobResponse
func (client *Client) GetMontageJob(request *GetMontageJobRequest) (_result *GetMontageJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetMontageJobResponse{}
	_body, _err := client.GetMontageJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of a project.
//
// Description:
//
// Queries the basic information of a project and the permissions of the current caller on the project based on the ProjectId. The project information is contained in the Project object of the response and does not include the list of project assets.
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
	if !dara.IsNil(request.ProjectId) {
		query["ProjectId"] = request.ProjectId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetProject"),
		Version:     dara.String("2026-07-07"),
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
// Queries the details of a project.
//
// Description:
//
// Queries the basic information of a project and the permissions of the current caller on the project based on the ProjectId. The project information is contained in the Project object of the response and does not include the list of project assets.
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
// Queries the complete JSON of a storyboard, including the latest generation status (init, generating, completed, or failed) of each node such as materials, shots, final video composition, and script generation, as well as the exact echo of the UserData provided during creation.
//
// @param request - GetStoryboardRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetStoryboardResponse
func (client *Client) GetStoryboardWithOptions(request *GetStoryboardRequest, runtime *dara.RuntimeOptions) (_result *GetStoryboardResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.StoryboardId) {
		query["StoryboardId"] = request.StoryboardId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetStoryboard"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetStoryboardResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the complete JSON of a storyboard, including the latest generation status (init, generating, completed, or failed) of each node such as materials, shots, final video composition, and script generation, as well as the exact echo of the UserData provided during creation.
//
// @param request - GetStoryboardRequest
//
// @return GetStoryboardResponse
func (client *Client) GetStoryboard(request *GetStoryboardRequest) (_result *GetStoryboardResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetStoryboardResponse{}
	_body, _err := client.GetStoryboardWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the status of storyboard generation tasks.
//
// @param request - GetStoryboardTaskStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetStoryboardTaskStatusResponse
func (client *Client) GetStoryboardTaskStatusWithOptions(request *GetStoryboardTaskStatusRequest, runtime *dara.RuntimeOptions) (_result *GetStoryboardTaskStatusResponse, _err error) {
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

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetStoryboardTaskStatus"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetStoryboardTaskStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the status of storyboard generation tasks.
//
// @param request - GetStoryboardTaskStatusRequest
//
// @return GetStoryboardTaskStatusResponse
func (client *Client) GetStoryboardTaskStatus(request *GetStoryboardTaskStatusRequest) (_result *GetStoryboardTaskStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetStoryboardTaskStatusResponse{}
	_body, _err := client.GetStoryboardTaskStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a video character replacement task.
//
// Description:
//
// Queries the status and result of a single task by using the JobId returned by the submit operation. When the Status is Finished, you can read the output media assets in Result. Executing indicates that the task is still running.
//
// This operation uses AppParams to return the task input parameters. The corresponding field name in the batch query operation is AppInputConfig. The output results are categorized into ImageResult, VideoResult, and AudioResult. Each category contains MediaId and OutputUrl.
//
// @param request - GetVideoCharacterReplaceJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetVideoCharacterReplaceJobResponse
func (client *Client) GetVideoCharacterReplaceJobWithOptions(request *GetVideoCharacterReplaceJobRequest, runtime *dara.RuntimeOptions) (_result *GetVideoCharacterReplaceJobResponse, _err error) {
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

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetVideoCharacterReplaceJob"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetVideoCharacterReplaceJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a video character replacement task.
//
// Description:
//
// Queries the status and result of a single task by using the JobId returned by the submit operation. When the Status is Finished, you can read the output media assets in Result. Executing indicates that the task is still running.
//
// This operation uses AppParams to return the task input parameters. The corresponding field name in the batch query operation is AppInputConfig. The output results are categorized into ImageResult, VideoResult, and AudioResult. Each category contains MediaId and OutputUrl.
//
// @param request - GetVideoCharacterReplaceJobRequest
//
// @return GetVideoCharacterReplaceJobResponse
func (client *Client) GetVideoCharacterReplaceJob(request *GetVideoCharacterReplaceJobRequest) (_result *GetVideoCharacterReplaceJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetVideoCharacterReplaceJobResponse{}
	_body, _err := client.GetVideoCharacterReplaceJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a video creative generation job.
//
// @param request - GetVideoCreativeGenerationJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetVideoCreativeGenerationJobResponse
func (client *Client) GetVideoCreativeGenerationJobWithOptions(request *GetVideoCreativeGenerationJobRequest, runtime *dara.RuntimeOptions) (_result *GetVideoCreativeGenerationJobResponse, _err error) {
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

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetVideoCreativeGenerationJob"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetVideoCreativeGenerationJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a video creative generation job.
//
// @param request - GetVideoCreativeGenerationJobRequest
//
// @return GetVideoCreativeGenerationJobResponse
func (client *Client) GetVideoCreativeGenerationJob(request *GetVideoCreativeGenerationJobRequest) (_result *GetVideoCreativeGenerationJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetVideoCreativeGenerationJobResponse{}
	_body, _err := client.GetVideoCreativeGenerationJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the status, input parameters, and video results of a video text removal job.
//
// Description:
//
// Queries the status, input, parameters, and final results of a video text removal job based on the `JobId`.
//
// @param request - GetVideoDetextJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetVideoDetextJobResponse
func (client *Client) GetVideoDetextJobWithOptions(request *GetVideoDetextJobRequest, runtime *dara.RuntimeOptions) (_result *GetVideoDetextJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.JobId) {
		body["JobId"] = request.JobId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetVideoDetextJob"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetVideoDetextJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the status, input parameters, and video results of a video text removal job.
//
// Description:
//
// Queries the status, input, parameters, and final results of a video text removal job based on the `JobId`.
//
// @param request - GetVideoDetextJobRequest
//
// @return GetVideoDetextJobResponse
func (client *Client) GetVideoDetextJob(request *GetVideoDetextJobRequest) (_result *GetVideoDetextJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetVideoDetextJobResponse{}
	_body, _err := client.GetVideoDetextJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a video enhancement task.
//
// @param request - GetVideoEnhanceJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetVideoEnhanceJobResponse
func (client *Client) GetVideoEnhanceJobWithOptions(request *GetVideoEnhanceJobRequest, runtime *dara.RuntimeOptions) (_result *GetVideoEnhanceJobResponse, _err error) {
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

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetVideoEnhanceJob"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetVideoEnhanceJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a video enhancement task.
//
// @param request - GetVideoEnhanceJobRequest
//
// @return GetVideoEnhanceJobResponse
func (client *Client) GetVideoEnhanceJob(request *GetVideoEnhanceJobRequest) (_result *GetVideoEnhanceJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetVideoEnhanceJobResponse{}
	_body, _err := client.GetVideoEnhanceJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a video generation job.
//
// @param request - GetVideoGenerationJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetVideoGenerationJobResponse
func (client *Client) GetVideoGenerationJobWithOptions(request *GetVideoGenerationJobRequest, runtime *dara.RuntimeOptions) (_result *GetVideoGenerationJobResponse, _err error) {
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

	if !dara.IsNil(request.JobId) {
		query["JobId"] = request.JobId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetVideoGenerationJob"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetVideoGenerationJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a video generation job.
//
// @param request - GetVideoGenerationJobRequest
//
// @return GetVideoGenerationJobResponse
func (client *Client) GetVideoGenerationJob(request *GetVideoGenerationJobRequest) (_result *GetVideoGenerationJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetVideoGenerationJobResponse{}
	_body, _err := client.GetVideoGenerationJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a viral video remake job by using the job ID returned by SubmitVideoRemakeRenderJob, and returns the job status, current stage, content comprehension result, creative script, and rendered video.
//
// Description:
//
// Queries a viral video remake job by using the job ID returned by SubmitVideoRemakeRenderJob, and returns the job status, current stage, content comprehension result, creative script, and rendered video.
//
// @param request - GetVideoRemakeRenderJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetVideoRemakeRenderJobResponse
func (client *Client) GetVideoRemakeRenderJobWithOptions(request *GetVideoRemakeRenderJobRequest, runtime *dara.RuntimeOptions) (_result *GetVideoRemakeRenderJobResponse, _err error) {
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

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetVideoRemakeRenderJob"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetVideoRemakeRenderJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a viral video remake job by using the job ID returned by SubmitVideoRemakeRenderJob, and returns the job status, current stage, content comprehension result, creative script, and rendered video.
//
// Description:
//
// Queries a viral video remake job by using the job ID returned by SubmitVideoRemakeRenderJob, and returns the job status, current stage, content comprehension result, creative script, and rendered video.
//
// @param request - GetVideoRemakeRenderJobRequest
//
// @return GetVideoRemakeRenderJobResponse
func (client *Client) GetVideoRemakeRenderJob(request *GetVideoRemakeRenderJobRequest) (_result *GetVideoRemakeRenderJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetVideoRemakeRenderJobResponse{}
	_body, _err := client.GetVideoRemakeRenderJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the status, input parameters, and multilingual outputs of a video translation job.
//
// Description:
//
// Queries the status, input, parameters, and final results of a video translation job based on JobId.
//
// @param request - GetVideoTranslationJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetVideoTranslationJobResponse
func (client *Client) GetVideoTranslationJobWithOptions(request *GetVideoTranslationJobRequest, runtime *dara.RuntimeOptions) (_result *GetVideoTranslationJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.JobId) {
		body["JobId"] = request.JobId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetVideoTranslationJob"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetVideoTranslationJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the status, input parameters, and multilingual outputs of a video translation job.
//
// Description:
//
// Queries the status, input, parameters, and final results of a video translation job based on JobId.
//
// @param request - GetVideoTranslationJobRequest
//
// @return GetVideoTranslationJobResponse
func (client *Client) GetVideoTranslationJob(request *GetVideoTranslationJobRequest) (_result *GetVideoTranslationJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetVideoTranslationJobResponse{}
	_body, _err := client.GetVideoTranslationJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the membership plan and credit information of the Yike main account.
//
// @param request - GetYikeAccountCreditRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetYikeAccountCreditResponse
func (client *Client) GetYikeAccountCreditWithOptions(request *GetYikeAccountCreditRequest, runtime *dara.RuntimeOptions) (_result *GetYikeAccountCreditResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	req := &openapiutil.OpenApiRequest{}
	params := &openapiutil.Params{
		Action:      dara.String("GetYikeAccountCredit"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetYikeAccountCreditResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the membership plan and credit information of the Yike main account.
//
// @param request - GetYikeAccountCreditRequest
//
// @return GetYikeAccountCreditResponse
func (client *Client) GetYikeAccountCredit(request *GetYikeAccountCreditRequest) (_result *GetYikeAccountCreditResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetYikeAccountCreditResponse{}
	_body, _err := client.GetYikeAccountCreditWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the actual credits consumed by a task.
//
// @param request - GetYikeJobCreditRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetYikeJobCreditResponse
func (client *Client) GetYikeJobCreditWithOptions(request *GetYikeJobCreditRequest, runtime *dara.RuntimeOptions) (_result *GetYikeJobCreditResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.JobId) {
		body["JobId"] = request.JobId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetYikeJobCredit"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetYikeJobCreditResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the actual credits consumed by a task.
//
// @param request - GetYikeJobCreditRequest
//
// @return GetYikeJobCreditResponse
func (client *Client) GetYikeJobCredit(request *GetYikeJobCreditRequest) (_result *GetYikeJobCreditResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetYikeJobCreditResponse{}
	_body, _err := client.GetYikeJobCreditWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Imports media assets.
//
// Description:
//
// ## Request description
//
// This operation queries media content understanding jobs.
//
// @param request - ImportMediaRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ImportMediaResponse
func (client *Client) ImportMediaWithOptions(request *ImportMediaRequest, runtime *dara.RuntimeOptions) (_result *ImportMediaResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BizConfig) {
		query["BizConfig"] = request.BizConfig
	}

	if !dara.IsNil(request.CategoryId) {
		query["CategoryId"] = request.CategoryId
	}

	if !dara.IsNil(request.CoverURL) {
		query["CoverURL"] = request.CoverURL
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.DynamicMetaData) {
		query["DynamicMetaData"] = request.DynamicMetaData
	}

	if !dara.IsNil(request.EntityId) {
		query["EntityId"] = request.EntityId
	}

	if !dara.IsNil(request.ImportSource) {
		query["ImportSource"] = request.ImportSource
	}

	if !dara.IsNil(request.InputURL) {
		query["InputURL"] = request.InputURL
	}

	if !dara.IsNil(request.MediaTags) {
		query["MediaTags"] = request.MediaTags
	}

	if !dara.IsNil(request.MediaType) {
		query["MediaType"] = request.MediaType
	}

	if !dara.IsNil(request.Overwrite) {
		query["Overwrite"] = request.Overwrite
	}

	if !dara.IsNil(request.ProjectId) {
		query["ProjectId"] = request.ProjectId
	}

	if !dara.IsNil(request.ReferenceId) {
		query["ReferenceId"] = request.ReferenceId
	}

	if !dara.IsNil(request.RegisterConfig) {
		query["RegisterConfig"] = request.RegisterConfig
	}

	if !dara.IsNil(request.Title) {
		query["Title"] = request.Title
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	if !dara.IsNil(request.YikeAssetConfig) {
		query["YikeAssetConfig"] = request.YikeAssetConfig
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ImportMedia"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ImportMediaResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Imports media assets.
//
// Description:
//
// ## Request description
//
// This operation queries media content understanding jobs.
//
// @param request - ImportMediaRequest
//
// @return ImportMediaResponse
func (client *Client) ImportMedia(request *ImportMediaRequest) (_result *ImportMediaResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ImportMediaResponse{}
	_body, _err := client.ImportMediaWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a paginated list of categories.
//
// @param request - ListAssetCategoriesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAssetCategoriesResponse
func (client *Client) ListAssetCategoriesWithOptions(request *ListAssetCategoriesRequest, runtime *dara.RuntimeOptions) (_result *ListAssetCategoriesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.PageNo) {
		query["PageNo"] = request.PageNo
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAssetCategories"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAssetCategoriesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a paginated list of categories.
//
// @param request - ListAssetCategoriesRequest
//
// @return ListAssetCategoriesResponse
func (client *Client) ListAssetCategories(request *ListAssetCategoriesRequest) (_result *ListAssetCategoriesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListAssetCategoriesResponse{}
	_body, _err := client.ListAssetCategoriesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of infinite canvases.
//
// Description:
//
// ## Request description
//
// This operation queries media asset content understanding jobs.
//
// @param request - ListInfiniteCanvasesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListInfiniteCanvasesResponse
func (client *Client) ListInfiniteCanvasesWithOptions(request *ListInfiniteCanvasesRequest, runtime *dara.RuntimeOptions) (_result *ListInfiniteCanvasesResponse, _err error) {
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

	if !dara.IsNil(request.PageNo) {
		query["PageNo"] = request.PageNo
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ProductionId) {
		query["ProductionId"] = request.ProductionId
	}

	if !dara.IsNil(request.SortBy) {
		query["SortBy"] = request.SortBy
	}

	if !dara.IsNil(request.SortOrder) {
		query["SortOrder"] = request.SortOrder
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListInfiniteCanvases"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListInfiniteCanvasesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of infinite canvases.
//
// Description:
//
// ## Request description
//
// This operation queries media asset content understanding jobs.
//
// @param request - ListInfiniteCanvasesRequest
//
// @return ListInfiniteCanvasesResponse
func (client *Client) ListInfiniteCanvases(request *ListInfiniteCanvasesRequest) (_result *ListInfiniteCanvasesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListInfiniteCanvasesResponse{}
	_body, _err := client.ListInfiniteCanvasesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the media folders in a specified project. Pagination is supported.
//
// Description:
//
// ## Request description
//
// - This operation retrieves all media folders in a specified project (`ProductionId`). Pagination is supported by using the `PageNo` and `PageSize` parameters.
//
// - If `ProductionId` is not provided, the default project of the current account is used.
//
// @param request - ListMediaFoldersRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListMediaFoldersResponse
func (client *Client) ListMediaFoldersWithOptions(request *ListMediaFoldersRequest, runtime *dara.RuntimeOptions) (_result *ListMediaFoldersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.PageNo) {
		query["PageNo"] = request.PageNo
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ProductionId) {
		query["ProductionId"] = request.ProductionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListMediaFolders"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListMediaFoldersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the media folders in a specified project. Pagination is supported.
//
// Description:
//
// ## Request description
//
// - This operation retrieves all media folders in a specified project (`ProductionId`). Pagination is supported by using the `PageNo` and `PageSize` parameters.
//
// - If `ProductionId` is not provided, the default project of the current account is used.
//
// @param request - ListMediaFoldersRequest
//
// @return ListMediaFoldersResponse
func (client *Client) ListMediaFolders(request *ListMediaFoldersRequest) (_result *ListMediaFoldersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListMediaFoldersResponse{}
	_body, _err := client.ListMediaFoldersWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of projects.
//
// Description:
//
// Queries the list of projects accessible to the current caller. You can use WorkspaceId to filter projects by workspace. For pagination, specify both PageNo and PageSize as positive integers starting from 1. If valid values are not provided for both parameters, the query defaults to page 1 with 10 entries per page. The response includes ProjectList but does not include TotalCount. MaxResults and NextToken are retained for backward compatibility and are not used for pagination.
//
// @param request - ListProjectsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListProjectsResponse
func (client *Client) ListProjectsWithOptions(request *ListProjectsRequest, runtime *dara.RuntimeOptions) (_result *ListProjectsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.PageNo) {
		query["PageNo"] = request.PageNo
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListProjects"),
		Version:     dara.String("2026-07-07"),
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
// Queries the list of projects.
//
// Description:
//
// Queries the list of projects accessible to the current caller. You can use WorkspaceId to filter projects by workspace. For pagination, specify both PageNo and PageSize as positive integers starting from 1. If valid values are not provided for both parameters, the query defaults to page 1 with 10 entries per page. The response includes ProjectList but does not include TotalCount. MaxResults and NextToken are retained for backward compatibility and are not used for pagination.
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
// Queries a list of workspaces.
//
// Description:
//
// Queries the list of workspaces accessible to the current caller. You can use PageNo and PageSize to paginate the results. The default page number is 1, and the default page size is 10. The response includes WorkspaceList and TotalCount. The ID of the default project for a workspace is returned in the DefaultProjectId field.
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
	if !dara.IsNil(request.PageNo) {
		query["PageNo"] = request.PageNo
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListWorkspaces"),
		Version:     dara.String("2026-07-07"),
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
// Queries a list of workspaces.
//
// Description:
//
// Queries the list of workspaces accessible to the current caller. You can use PageNo and PageSize to paginate the results. The default page number is 1, and the default page size is 10. The response includes WorkspaceList and TotalCount. The ID of the default project for a workspace is returned in the DefaultProjectId field.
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
// Pre-validates a video character replacement task.
//
// Description:
//
// Before submitting a task, validates the input materials for a specified application. AppParams is a JSON-serialized string. The field names must match the input definition of the application corresponding to the AppId. Image, audio, and video materials must match the input types and be accessible.
//
// If Status is Success, the validation passes and Result is an empty array. If Status is Failed, Result returns the failed parameter keys and error codes for each item. This operation does not create a task. After the validation passes, call SubmitVideoCharacterReplaceJob to submit the task.
//
// @param request - PrecheckVideoCharacterReplaceJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return PrecheckVideoCharacterReplaceJobResponse
func (client *Client) PrecheckVideoCharacterReplaceJobWithOptions(request *PrecheckVideoCharacterReplaceJobRequest, runtime *dara.RuntimeOptions) (_result *PrecheckVideoCharacterReplaceJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppId) {
		query["AppId"] = request.AppId
	}

	if !dara.IsNil(request.AppParams) {
		query["AppParams"] = request.AppParams
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("PrecheckVideoCharacterReplaceJob"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &PrecheckVideoCharacterReplaceJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Pre-validates a video character replacement task.
//
// Description:
//
// Before submitting a task, validates the input materials for a specified application. AppParams is a JSON-serialized string. The field names must match the input definition of the application corresponding to the AppId. Image, audio, and video materials must match the input types and be accessible.
//
// If Status is Success, the validation passes and Result is an empty array. If Status is Failed, Result returns the failed parameter keys and error codes for each item. This operation does not create a task. After the validation passes, call SubmitVideoCharacterReplaceJob to submit the task.
//
// @param request - PrecheckVideoCharacterReplaceJobRequest
//
// @return PrecheckVideoCharacterReplaceJobResponse
func (client *Client) PrecheckVideoCharacterReplaceJob(request *PrecheckVideoCharacterReplaceJobRequest) (_result *PrecheckVideoCharacterReplaceJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &PrecheckVideoCharacterReplaceJobResponse{}
	_body, _err := client.PrecheckVideoCharacterReplaceJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves media asset information that matches the specified parameters.
//
// @param request - SearchMediaRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SearchMediaResponse
func (client *Client) SearchMediaWithOptions(request *SearchMediaRequest, runtime *dara.RuntimeOptions) (_result *SearchMediaResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BizConfig) {
		query["BizConfig"] = request.BizConfig
	}

	if !dara.IsNil(request.CategoryId) {
		query["CategoryId"] = request.CategoryId
	}

	if !dara.IsNil(request.IsPublicAsset) {
		query["IsPublicAsset"] = request.IsPublicAsset
	}

	if !dara.IsNil(request.Match) {
		query["Match"] = request.Match
	}

	if !dara.IsNil(request.PageNo) {
		query["PageNo"] = request.PageNo
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ProjectId) {
		query["ProjectId"] = request.ProjectId
	}

	if !dara.IsNil(request.ScrollToken) {
		query["ScrollToken"] = request.ScrollToken
	}

	if !dara.IsNil(request.SortBy) {
		query["SortBy"] = request.SortBy
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SearchMedia"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SearchMediaResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves media asset information that matches the specified parameters.
//
// @param request - SearchMediaRequest
//
// @return SearchMediaResponse
func (client *Client) SearchMedia(request *SearchMediaRequest) (_result *SearchMediaResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SearchMediaResponse{}
	_body, _err := client.SearchMediaWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Starts an AI application task.
//
// @param request - SubmitAIAppJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitAIAppJobResponse
func (client *Client) SubmitAIAppJobWithOptions(request *SubmitAIAppJobRequest, runtime *dara.RuntimeOptions) (_result *SubmitAIAppJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppId) {
		query["AppId"] = request.AppId
	}

	if !dara.IsNil(request.AppVersion) {
		query["AppVersion"] = request.AppVersion
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Inputs) {
		body["Inputs"] = request.Inputs
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitAIAppJob"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitAIAppJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Starts an AI application task.
//
// @param request - SubmitAIAppJobRequest
//
// @return SubmitAIAppJobResponse
func (client *Client) SubmitAIAppJob(request *SubmitAIAppJobRequest) (_result *SubmitAIAppJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitAIAppJobResponse{}
	_body, _err := client.SubmitAIAppJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits an asynchronous task for an agent node.
//
// @param request - SubmitAgentJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitAgentJobResponse
func (client *Client) SubmitAgentJobWithOptions(request *SubmitAgentJobRequest, runtime *dara.RuntimeOptions) (_result *SubmitAgentJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Model) {
		query["Model"] = request.Model
	}

	if !dara.IsNil(request.NotifyUrl) {
		query["NotifyUrl"] = request.NotifyUrl
	}

	if !dara.IsNil(request.Prompt) {
		query["Prompt"] = request.Prompt
	}

	if !dara.IsNil(request.Skill) {
		query["Skill"] = request.Skill
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitAgentJob"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitAgentJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits an asynchronous task for an agent node.
//
// @param request - SubmitAgentJobRequest
//
// @return SubmitAgentJobResponse
func (client *Client) SubmitAgentJob(request *SubmitAgentJobRequest) (_result *SubmitAgentJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitAgentJobResponse{}
	_body, _err := client.SubmitAgentJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits an image generation task.
//
// @param request - SubmitImageGenerationJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitImageGenerationJobResponse
func (client *Client) SubmitImageGenerationJobWithOptions(request *SubmitImageGenerationJobRequest, runtime *dara.RuntimeOptions) (_result *SubmitImageGenerationJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AspectRatio) {
		query["AspectRatio"] = request.AspectRatio
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.Input) {
		query["Input"] = request.Input
	}

	if !dara.IsNil(request.JobParameters) {
		query["JobParameters"] = request.JobParameters
	}

	if !dara.IsNil(request.JobType) {
		query["JobType"] = request.JobType
	}

	if !dara.IsNil(request.Model) {
		query["Model"] = request.Model
	}

	if !dara.IsNil(request.N) {
		query["N"] = request.N
	}

	if !dara.IsNil(request.Resolution) {
		query["Resolution"] = request.Resolution
	}

	if !dara.IsNil(request.Scene) {
		query["Scene"] = request.Scene
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitImageGenerationJob"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitImageGenerationJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits an image generation task.
//
// @param request - SubmitImageGenerationJobRequest
//
// @return SubmitImageGenerationJobResponse
func (client *Client) SubmitImageGenerationJob(request *SubmitImageGenerationJobRequest) (_result *SubmitImageGenerationJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitImageGenerationJobResponse{}
	_body, _err := client.SubmitImageGenerationJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits a media content understanding job.
//
// Description:
//
// ## Request description
//
// This API operation performs content understanding based on provided media files, such as video URLs. Additionally, you can pass custom parameters through the `UserData` field, which are returned as-is in the callback.
//
// @param request - SubmitMediaComprehensionJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitMediaComprehensionJobResponse
func (client *Client) SubmitMediaComprehensionJobWithOptions(request *SubmitMediaComprehensionJobRequest, runtime *dara.RuntimeOptions) (_result *SubmitMediaComprehensionJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Input) {
		query["Input"] = request.Input
	}

	if !dara.IsNil(request.JobParams) {
		query["JobParams"] = request.JobParams
	}

	if !dara.IsNil(request.JobType) {
		query["JobType"] = request.JobType
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitMediaComprehensionJob"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitMediaComprehensionJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits a media content understanding job.
//
// Description:
//
// ## Request description
//
// This API operation performs content understanding based on provided media files, such as video URLs. Additionally, you can pass custom parameters through the `UserData` field, which are returned as-is in the callback.
//
// @param request - SubmitMediaComprehensionJobRequest
//
// @return SubmitMediaComprehensionJobResponse
func (client *Client) SubmitMediaComprehensionJob(request *SubmitMediaComprehensionJobRequest) (_result *SubmitMediaComprehensionJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitMediaComprehensionJobResponse{}
	_body, _err := client.SubmitMediaComprehensionJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits an intelligent video montage job.
//
// Description:
//
// Submit a single request to generate storyboards, supplement media, and complete editing. The job runs asynchronously and generates a vertical video with voiceover and no automatic subtitles by default.
//
// **The IDs in the examples are masked.*	- When making a call, replace values containing ***	- with actual IDs that you have permission to use. When using the default voice, omit VoiceId.
//
// **Quick configuration guide**
//
// - To provide only media and requirements, fill in Input.Media and Input.Prompt, and set Config to {}.
//
// - To fix the voiceover script and duration, fill in Input.CreativeScript and Config.DurationTarget. For deduplication across multiple plans, refer to Config.Shots.
//
// - To select a voice or adjust the synthesis speed, refer to Config.Voiceover and Config.Supplement.Voiceover respectively.
//
// - To retrieve only the timeline, adjust the pacing, or add background music, refer to Config.Assemble. To borrow the style of a reference video, refer to the reference editing section at the end.
//
// ### First invocation
//
// 1. Prepare 1 to 50 videos or images that you have permission to use. Replace the media IDs and URLs in the examples with your own values.
//
// 2. Paste the corresponding JSON into the **Input*	- and **Config*	- input boxes in the OpenAPI Explorer. You can leave ProjectId empty for the first creation. When using an SDK, convert each object into a sequence once and pass them to the string parameters with the same names.
//
// 3. After a successful commit, save the returned JobId and ProjectId. Use the JobId to invoke [GetMontageJob](https://api.aliyun.com/api/Yike/2026-07-07/GetMontageJob). Query the status every 5 to 10 seconds. Queued and Running indicate that the job is still being processed. When the status is Succeeded, parse the JSON array string in MontageJob.ResultUrls to obtain the final video. When the status is Failed, stop polling. For troubleshooting, keep the RequestId, JobId, and MontageJob.Stage.
//
// **Simplest request**
//
// Fill in the media and editing requirements in Input.
//
// ```json
//
// {
//
//	"Media": [
//
//	  {
//
//	    "MediaId": "4a5f****e297"
//
//	  }
//
//	],
//
//	"Prompt": "Edit a hoodie showcase video, highlight fabric details, and add a Chinese voiceover."
//
// }
//
// ```
//
// Config is required. To use the default configurations, set it to {}.
//
// ### Example 1: Generate a 10-second vertical video with voiceover based on the original script
//
// **Input**: The following example uses a mix of media IDs and video URLs. Place the original voiceover script in CreativeScript and the shot requirements in Prompt.
//
// ```json
//
// {
//
//	"Media": [
//
//	  {
//
//	    "MediaId": "4a5f****e297",
//
//	    "Type": "video",
//
//	    "Description": "Full-body shot of the hoodie"
//
//	  },
//
//	  {
//
//	    "MediaUrl": "https://example-bucket.oss-cn-shanghai.aliyuncs.com/sleeve.mp4",
//
//	    "Type": "video",
//
//	    "Description": "Close-up of cuffs and fabric"
//
//	  }
//
//	],
//
//	"Prompt": "Edit according to the original voiceover script. First show the full-body effect, then cut to close-ups of the fabric and cuffs. Use only the provided footage.",
//
//	"CreativeScript": "This hoodie has a loose fit, allowing you to raise your arms freely. The fabric is soft and skin-friendly, and the cuffs are gently gathered, making it simple and comfortable for daily wear."
//
// }
//
// ```
//
// **Config**: Outputs a 1080 × 1920 video at 30 frames per second. Disabling automatic subtitles preserves the existing text in the original media.
//
// ```json
//
// {
//
//	"DurationTarget": 10,
//
//	"AspectRatio": "9:16",
//
//	"Voiceover": {
//
//	  "VoiceId": "long****yue"
//
//	},
//
//	"SubtitleEnabled": false,
//
//	"OutputMediaConfig": {
//
//	  "Width": 1080,
//
//	  "Height": 1920,
//
//	  "Fps": 30
//
//	}
//
// }
//
// ```
//
// ### Example 2: Preserve the original audio and retrieve only the editing timeline
//
// Provide videos with audio in Input.Media, set Input.Prompt to "Preserve the original on-site audio and edit the complete operation process", and omit CreativeScript. Fill the following object into Config. After the job succeeds, parse MontageJob.Timelines. You do not need to wait for the final video URL.
//
// ```json
//
// {
//
//	"Voiceover": {
//
//	  "Enabled": false
//
//	},
//
//	"PreserveOriginalAudio": true,
//
//	"Assemble": {
//
//	  "RenderEnabled": false
//
//	}
//
// }
//
// ```
//
// ### Request parameter quick reference
//
// The following tables list subfields by object. A dot indicates a nested level. For example, Voiceover.Enabled is written as {"Voiceover":{"Enabled":false}}. Field names and enum values are case-sensitive. Omit optional fields that are not used, and do not pass null. Write Boolean values as true or false, and do not enclose numbers in quotes.
//
// | Field | Type | Required | Purpose and method |
//
// | --- | --- | --- | --- |
//
// | Input | String | Yes | The JSON string for media and creation requirements. It must include Media and Prompt. |
//
// | Config | String | Yes | The JSON string for editing configuration. Set it to {} for the default configurations. Do not leave it empty. |
//
// | ProjectId | String | No | The ID of an existing editing project. It must be 1 to 64 characters in length. If omitted, automatic creation is performed. Use JobId to query the node. |
//
// ### Input: Media and creation requirements
//
// | Field | Type | Required | Purpose and usage |
//
// | --- | --- | --- | --- |
//
// | Media | Object[] | Yes | 1 to 50 videos or images. You can use a mix of both. Do not pass the same media repeatedly. |
//
// | Media[].MediaId | String | Mutually exclusive with MediaUrl | The registered media ID that you have permission to use. It must be 1 to 128 characters in length. |
//
// | Media[].MediaUrl | String | Mutually exclusive with MediaId | A readable HTTP or HTTPS direct link to the media. It can be up to 4,096 characters in length. MediaURL is also supported, but the two spellings cannot be used at the same time. HTTPS is recommended. The service imports the media before editing. |
//
// | Media[].Type | String | Required when MediaUrl is passed | Set to video for videos and image for images. It can be omitted when MediaId is used. |
//
// | Media[].Description | String | No | Describes the footage. It can be up to 2,000 characters in length. For example, "Model raises arm, close-up of cuffs". |
//
// | Prompt | String | Yes | 1 to 20,000 characters. Specifies the purpose, shot sequence, and pacing. The storyboard, media supplementation, and editing stages all receive this requirement. |
//
// | CreativeScript | String | No | Specifies the original voiceover script. It must be 1 to 20,000 characters in length. If omitted, the voiceover can be planned based on the Prompt. When a script is provided, Prompt is still required, and ScriptCount can only be 1. |
//
// | StructureDescription | String | No | 1 to 20,000 characters. For example, "First demonstrate the pain point, then show the operation, and finally summarize the effect". |
//
// | Products | Object[] | No | Product information. Up to 1 item. For example, [{"Title":"Hooded sweatshirt","SellingPoints":["Soft","Loose fit"]}]. |
//
// | Products[].Title | String | Required when product is provided | The product name. It must be 1 to 100 characters in length. |
//
// | Products[].SellingPoints | String[] | No | A list of selling points. Up to 20 items, each 1 to 200 characters in length. |
//
// | ReferenceMedia | Object | No | The reference video and sampling range. For details, see the "Reference editing" section below. |
//
// **When using media URLs**, make sure that the URL import capability is enabled in the current region. Use direct links that include the domain name and file path, without ports, fragment identifiers, or encoded path separators. Private media must have read permissions, and temporary URLs must remain valid during the import period. Use registered MediaIds whenever possible.
//
// ### Config: Duration, audio, and output specifications
//
// Default values are used when the fields in the following table are not specified. Advanced configurations for storyboards, media supplementation, and editing are placed in the Shots, Supplement, and Assemble objects respectively.
//
// | Field | Type | Required | Purpose and usage |
//
// | --- | --- | --- | --- |
//
// | DurationTarget | Number | No | The target duration in seconds. Valid values: 1.5 to 600. Decimals are supported. When set, the system plans for a fixed duration by default. If omitted, the duration is planned based on the Prompt and media. |
//
// | AspectRatio | String | No | The aspect ratio of the final video. Valid values: 9:16 for vertical (default), 16:9 for horizontal, and 1:1 for square. |
//
// | Voiceover.Enabled | Boolean | No | Specifies whether to arrange a voiceover. Default value: true. Set to false if no voiceover is needed, and omit VoiceId at the same time. |
//
// | Voiceover.VoiceId | String | No | The ID of an available voice. It must be 1 to 160 characters in length. During automatic voiceover, if no voice, model, or intelligent voice selection is specified, the system uses the default voice. |
//
// | SubtitleEnabled | Boolean | No | Specifies whether to add voiceover subtitles. Default value: false. Set to true if subtitles are needed. |
//
// | PreserveOriginalAudio | Boolean | No | Specifies whether to preserve the original audio of the media. Default value: false. When using only the original audio, disable Voiceover.Enabled at the same time. |
//
// | OutputMediaConfig.Width | Integer | Required when Height is specified | The output width in pixels. It must be an even number from 2 to 4,096. |
//
// | OutputMediaConfig.Height | Integer | Required when Width is specified | The output height in pixels. It must be an even number from 2 to 4,096. The aspect ratio must match AspectRatio. |
//
// | OutputMediaConfig.Fps | Integer | No | The frames per second. Valid values: 1 to 60. Default value: 30. |
//
// When width and height are not specified, the resolution is 720 × 1280 for vertical, 1280 × 720 for horizontal, and 720 × 720 for square.
//
// ### Config.AutoRepair: Automatic repair
//
// | Field | Type | Required | Purpose and usage |
//
// | --- | --- | --- | --- |
//
// | Enabled | Boolean | No | Specifies whether to attempt to repair recoverable issues. Default value: true. |
//
// | MaxRounds | Integer | No | The maximum number of repair rounds. Valid values: 0 to 5. Default value: 2. |
//
// | AllowReplaceVisual | Boolean | No | Specifies whether to allow reselecting footage. Default value: true. |
//
// | AllowRewriteNarration | Boolean | No | Specifies whether to allow rewriting the voiceover. Default value: false. Keep it disabled when the original script must be preserved. |
//
// | AllowRegenerateVoiceover | Boolean | No | Specifies whether to allow regenerating the voiceover. Default value: false. When explicitly specifying a synthesis model and enabling regeneration, you must specify a matching VoiceId. |
//
// **When specifying both duration and original script**, keep the default repair strategy and provide more available shots than the target duration requires. The job may still fail if the voiceover is too long, the footage is insufficient, or the speed adjustment exceeds the allowed range.
//
// ### Config.Shots: Storyboard planning
//
// You can omit the entire Shots object when you only need to specify the duration, aspect ratio, and voice. The availability of the following advanced configurations depends on the current region and enabled capabilities.
//
// | Field | Type | Required | Purpose and usage |
//
// | --- | --- | --- | --- |
//
// | ScriptCount | Integer | No | The number of storyboard plans to generate. Valid values: 1 to 10. Default value: 1. It can only be 1 when CreativeScript is provided. |
//
// | OutputLanguage | String | No | The output language. Valid values: zh for Chinese (default) and en for English. |
//
// | Industry | String | No | The industry name. Default value: "General". For example, "Apparel". |
//
// | CustomPrompt | String | No | Supplementary requirements used only for the storyboard. It must be 1 to 20,000 characters in length. Place full-process requirements in Input.Prompt. |
//
// | Structure | String[] | No | Lists content segments in order. At least 1 item is required, and no duplicates are allowed. For example, ["Show finished product","Operation process","Effect comparison"]. |
//
// | DurationPolicy.Mode | String | No | fixed sets a fixed target. Do not fill in Min or Max. flexible allows adjustment within a range. Fill in DurationTarget at the same time. |
//
// | DurationPolicy.Min | Number | Required when flexible is used | The minimum duration in seconds. When setting a range, ensure 1.5 ≤ Min ≤ DurationTarget ≤ Max ≤ 600. |
//
// | DurationPolicy.Max | Number | Required when flexible is used | The maximum duration in seconds. For example, if the target is 30 seconds, allow 28 to 32 seconds. |
//
// | Voiceover.Speed | String | No | The estimated voiceover speed for the storyboard. Valid values: Slow, Normal (default), and Fast. |
//
// | Voiceover.SpeechRate | Number | No | The estimated speech rate multiplier. Valid values: 0.5 to 2. It takes precedence over Speed. To adjust the actual synthesis speed, use Supplement.Voiceover.Speed. |
//
// | PlanningStrategy | String | No | Valid values: auto (default), material_first, creative_first, and hybrid. |
//
// | CreativeFreedom | String | No | The degree of creative freedom. Valid values: conservative, balanced (default), and exploratory. |
//
// | MaterialPolicy.AllowSupplement | Boolean | No | Specifies whether to allow the storyboard to request additional footage. Default value: false. Voiceovers can still be generated when this is disabled. |
//
// | MaterialPolicy.AllowedSources | String[] | No | Must include provided for your own media. You can add search for retrieval and generate for generation. By default, only your own media is used. When supplementation is enabled, retrieval is allowed by default. You must also configure the corresponding Supplement strategy. |
//
// | Background.MediaId | String | Required when Background is set | The media ID of the full-video background image. It cannot be used together with Assemble.BackgroundTemplate. |
//
// | Background.Scope | String | No | The scope of the background application. Only FullTimeline is supported. |
//
// | Background.FitMode | String | No | Valid values: Contain to display fully (default) and Cover to fill and crop. |
//
// | EditorialPreset | String | No | Set to Promo to use the promotional preset. If omitted, no preset is specified. EditorialPreset is set separately for each stage. |
//
// **Deduplication rules for batch generation*	- are placed in Config.Shots.DiversityPolicy. It measures the overlap within the same job based on the time intervals of the source media.
//
// | Field | Type | Required | Purpose and usage |
//
// | --- | --- | --- | --- |
//
// | Enabled | Boolean | No | Specifies whether to enable deduplication. Default value: false. |
//
// | Scope | String | No | The effective scope. Only job is supported. |
//
// | MaxPairwiseOverlapRatio | Number | No | The maximum allowed overlap ratio between any two plans. Valid values: 0 to 1. Default value: 0.2. |
//
// | MaxSourceIntervalUses | Integer | No | The maximum number of times the same source interval can be used. Valid values: 1 to 10. Default value: 2. |
//
// | ExemptRequiredSegments | Boolean | No | Specifies whether to exempt required segments. Default value: true. |
//
// | OnInsufficient | String | No | When media is insufficient, partial_failure allows some plans to fail (default), and best_effort tries to minimize overlap. |
//
// **Candidate shot evaluation*	- is placed in Config.Shots.EditorialPolicy. All quantities and durations are integers.
//
// | Field | Type | Required | Purpose and usage |
//
// | --- | --- | --- | --- |
//
// | Enabled | Boolean | No | Specifies whether to evaluate the editing suitability of candidate clips. Default value: true. |
//
// | MaxCandidates | Integer | No | The maximum number of candidates to evaluate. Valid values: 1 to 32. Default value: 12. |
//
// | InitialCandidates | Integer | No | The number of candidates to evaluate in the first round. Valid values: 1 to 16. Default value: 6. It cannot exceed MaxCandidates. |
//
// | MaxReviewSeconds | Integer | No | The maximum total duration of media to evaluate. Valid values: 1 to 600 seconds. Default value: 180. |
//
// | MaxClipSeconds | Integer | No | The maximum evaluation duration for a single candidate. Valid values: 1 to 60 seconds. Default value: 30. |
//
// | SamplingFps | Integer | No | The number of frames extracted per second during evaluation. Valid values: 2 to 10. Default value: 4. |
//
// ### Config.Supplement: Media supplementation and synthesized voiceover
//
// By default, the system retrieves footage from the input media, reuses existing image overlays and music, and does not automatically generate new videos or images. To use a specified voice for the voiceover, simply fill in Config.Voiceover.VoiceId.
//
// #### Voiceover: Actual voiceover
//
// | Field | Type | Required | Purpose and usage |
//
// | --- | --- | --- | --- |
//
// | Mode | String | No | Auto synthesizes on demand (default). ReuseOnly only reuses existing voiceovers. When reusing, pass only Mode and omit Config.Voiceover.VoiceId. You can omit the entire Supplement.Voiceover when voiceover is disabled. |
//
// | Preset | String | No | Adaptive automatically selects a voiceover scheme. It is only used for Auto. You cannot specify VoiceId, Model, Speed, Volume, or SampleRate at the same time. |
//
// | Model | String | Required when manually adjusting synthesis parameters | Select Wonder-TTS-2.0 or Wonder-TTS-3.0. It is only used for Auto. If a voice is specified, it must match the model. |
//
// | Speed | Number | No | The synthesis speed multiplier. Valid values: 0.5 to 2. Default value: 1 when a model is specified. A value greater than 1 speeds up the voiceover. |
//
// | Volume | Number | No | The synthesis volume multiplier. Valid values: 0.5 to 2. Default value: 1 when a model is specified. |
//
// | SampleRate | Integer | No | The sampling rate in Hz. Valid values: 8000, 16000, 22050, 24000, 32000, 44100, or 48000. Default value: 24000 when a model is specified. |
//
// For example, the following Config estimates the voiceover duration at a 1.1× speech rate and synthesizes the voiceover. The first parameter is used for shot selection, and the second parameter affects the synthesized audio. The final video will also be adapted to the duration according to DurationFit.
//
// ```json
//
// {
//
//	"Shots": {
//
//	  "Voiceover": {
//
//	    "SpeechRate": 1.1
//
//	  }
//
//	},
//
//	"Supplement": {
//
//	  "Voiceover": {
//
//	    "Mode": "Auto",
//
//	    "Model": "Wonder-TTS-3.0",
//
//	    "Speed": 1.1
//
//	  }
//
//	}
//
// }
//
// ```
//
// #### Visual, ImageOverlay, and Music: Media supplementation strategies
//
// Visual controls the main footage. The default is SearchOnly, with 3 candidates. ImageOverlay controls image overlays, and Music controls the background music in the storyboard. The default for both is ReuseOnly, with 1 candidate. The fields in the following table are written into the corresponding objects, such as Config.Supplement.Visual.Strategy.
//
// | Field | Type | Required | Purpose and usage |
//
// | --- | --- | --- | --- |
//
// | Strategy | String | No | ReuseOnly reuses only, SearchOnly searches only, SearchThenGenerate searches first and then generates, and GenerateOnly generates only. Music only supports the first two. |
//
// | CandidateCount | Integer | No | The number of candidates. Valid values: 1 to 10. |
//
// | Search.Sources | String[] | No | Can be filled for search-only strategies. InputMedia uses input media (default), and SearchLibrary uses the media library. Both can be specified at the same time, but no duplicates are allowed. |
//
// | Search.SearchLibraryIds | String[] | Required when SearchLibrary is selected | 1 to 20 media library IDs that you have permission to search. No duplicates are allowed. Omit if no media library is selected. |
//
// | Generation.AllowedMediaTypes | String[] | Required for generation strategies | Specifies the types that can be generated. For Visual, you can fill in ["video","image"] or one of them. For ImageOverlay, you can only fill in ["image"]. |
//
// | Generation.ReferenceMediaIds | String[] | No | Can be filled for generation-only strategies. Up to 20 unique generation reference media IDs. Do not use the IDs from Input.ReferenceMedia. |
//
// #### GenerationBudget: Generation quota
//
// | Field | Type | Required | Purpose and usage |
//
// | --- | --- | --- | --- |
//
// | MaxVideoSeconds | Number | No | The total number of seconds of video that can be generated. Must be non-negative. Default value: 0. |
//
// | MaxImages | Integer | No | The total number of images that can be generated. Must be non-negative. Default value: 0. |
//
// | MaxAttemptsPerSlot | Integer | No | The maximum number of attempts per media slot. Valid values: 1 to 3. Default value: 2. |
//
// When using a generation strategy, set a positive quota for at least one allowed media type. When no generation strategy is used, the video and image quotas must be 0 or omitted. Generation quotas do not apply to repair rounds.
//
// For example, the following Config allows searching the input media when your own media is insufficient, and generates up to two images if footage is still lacking. If only original footage is allowed, omit this configuration.
//
// ```json
//
// {
//
//	"Shots": {
//
//	  "MaterialPolicy": {
//
//	    "AllowSupplement": true,
//
//	    "AllowedSources": [
//
//	      "provided",
//
//	      "search",
//
//	      "generate"
//
//	    ]
//
//	  }
//
//	},
//
//	"Supplement": {
//
//	  "Visual": {
//
//	    "Strategy": "SearchThenGenerate",
//
//	    "Search": {
//
//	      "Sources": [
//
//	        "InputMedia"
//
//	      ]
//
//	    },
//
//	    "Generation": {
//
//	      "AllowedMediaTypes": [
//
//	        "image"
//
//	      ]
//
//	    }
//
//	  },
//
//	  "GenerationBudget": {
//
//	    "MaxImages": 2
//
//	  }
//
//	}
//
// }
//
// ```
//
// ### Config.Assemble: Editing and output
//
// | Field | Type | Required | Purpose and usage |
//
// | --- | --- | --- | --- |
//
// | SelectionMode | String | No | QualityFirst prioritizes candidates with better quality (default). PreferDiversity prioritizes diversity. |
//
// | DurationFit | String | No | GlobalSpeed assembles first and then adjusts the overall time (default). Speed allows clip speed changes to fit the duration. Constraints edits according to existing duration constraints. When using a fixed duration and preserving the original script, use the default value first. |
//
// | RenderEnabled | Boolean | No | Default value: true, which renders the final video. Set to false to generate only the timeline. This field is placed in Assemble, while the subtitle switch is placed under Config. |
//
// | QualityFailurePolicy | String | No | When quality does not meet the standards, DeliverPreview returns a preview if deliverable (default), and Fail marks the job as failed. Errors such as the inability to assemble a timeline may still cause failure. |
//
// | PacingPolicy.Style | String | No | The editing pacing. Natural (default) or Fast, which allows denser shot transitions. |
//
// | KenBurnsEnabled | Boolean | No | Specifies whether to apply slow zoom or pan effects to static images. |
//
// | BackgroundTemplate | String | No | wanjingyike-v1 is a built-in background. It only supports horizontal and vertical formats. It cannot be used together with the full-video background in the storyboard. |
//
// | SourceFraming | Object[] | No | Specifies the framing range for original video intervals. Up to 100 items. Each item must fill in all fields listed below. |
//
// | CreativeEditing | Object | No | Configures visual packaging such as titles and transitions, as well as sound effects. |
//
// | BackgroundMusic | Object | No | Specifies or generates background music for the entire video. Do not set this repeatedly if the storyboard has already arranged background music. |
//
// | SoundEffects | Object | No | Generates foley sounds for on-screen actions. |
//
// | EditingKnowledge | Object | No | Retrieves editing methods based on specified conditions. |
//
// **Framing example**: In SourceFraming, each item uses MediaId to specify the original video. Start and End are the start and end seconds of the source video, satisfying 0 ≤ Start < End. Intervals for the same media cannot overlap. X and Y are the coordinates of the upper-left corner, ranging from 0 to 1. Width and Height are the width and height ratios, ranging from 0.01 to 1. The rectangle must not exceed the frame. The following object crops the middle 80% width from the 2nd to the 6th second.
//
// ```json
//
// {"MediaId":"4a5f****e297","Start":2,"End":6,"X":0.1,"Y":0,"Width":0.8,"Height":1}
//
// ```
//
// #### CreativeEditing: Creative packaging
//
// | Field | Type | Required | Purpose and usage |
//
// | --- | --- | --- | --- |
//
// | Enabled | Boolean | No | Set to true to enable autonomous packaging. If this object is passed but Enabled is omitted in non-reference editing, the default is false. Reference editing enables this by default. |
//
// | Brief | String | No | Packaging requirements. Up to 2,000 characters. For example, "Display a concise title only at the beginning". |
//
// | AllowedEffects | String[] | No | Allowed effect categories. No duplicates. Select from the list below when only some effects are needed. |
//
// | RequiredEffects | String[] | No | Required categories. Default is empty. Packaging must be enabled, and the selected items must be within the allowed range. |
//
// | AllowVisualTransitions | Boolean | No | Specifies whether to allow visual transitions. Default is false for normal packaging. It must be enabled when Transition or GraphicTransition is required. |
//
// | RequireApplied | Boolean | No | Specifies whether to require the actual application of effects. Default value: false. When enabled, packaging must be enabled and at least one category of effects must be allowed. |
//
// | PreferredEffectIds | String[] | No | Preferred effect IDs. Up to 20 unique valid catalog IDs. |
//
// Supported effect categories include Title, Motion, Music, SoundEffect, Transition, Sticker, TextMotion, Inset, GraphicTransition, Accent, Layout, LayerComposition, VFX, Filter, and Bubble.
//
// #### BackgroundMusic and SoundEffects: Background music and foley
//
// | Field | Type | Required | Purpose and usage |
//
// | --- | --- | --- | --- |
//
// | Mode | String | Required when this object is specified | Background music supports Reuse or Generate. Foley only supports Generate. |
//
// | MediaId | String | Required when reusing music | The media ID of the music you have permission to use. When reusing, omit Model, Brief, and MaxGenerationJobs. |
//
// | Model | String | No | Used only for generation. Supports Wonder-Audio-1.5. If omitted, this model is used. |
//
// | MaxGenerationJobs | Integer | Required for generation | The maximum number of jobs for each audio type. The minimum is Shots.ScriptCount, and the maximum is 10. RenderEnabled must be enabled during generation, and MediaId cannot be passed. |
//
// | Required | Boolean | No | Specifies whether this type of audio must be delivered. Default value: true for background music and false for foley. |
//
// | Brief | String | No | Can be filled only when generating background music. Up to 1,000 characters. Describes the style of the background music. |
//
// | AllowLoop | Boolean | No | Can be filled only for background music. Specifies whether to allow looping. Default value: false. |
//
// | DuckUnderSpeech | Boolean | No | Can be filled only for background music. Specifies whether to automatically lower the music volume during voiceovers. Default value: true. |
//
// When autonomous packaging is enabled at the same time, the allowed effects must include the corresponding Music or SoundEffect. Use Required to control whether it is mandatory, and do not repeat the requirement in RequiredEffects.
//
// #### EditingKnowledge: Editing method retrieval
//
// | Field | Type | Required | Purpose and usage |
//
// | --- | --- | --- | --- |
//
// | Enabled | Boolean | No | Specifies whether to enable this feature. Default value: false. |
//
// | Query | String | No | The search query. Up to 2,000 characters. |
//
// | MethodIds | String[] | No | Limits the editing methods. Up to 20 unique method IDs. |
//
// | Limit | Integer | No | The number of returned items. Valid values: 1 to 10. Default value: 5. |
//
// ### Shared options for media supplementation and editing
//
// The following fields are filled into Config.Supplement or Config.Assemble respectively, and only take effect in the respective stage.
//
// | Field | Type | Required | Purpose and usage |
//
// | --- | --- | --- | --- |
//
// | ValidationMode | String | No | Deferred defers some checks (default). Strict performs strict validation. |
//
// | ReviewMode | String | No | Draft performs draft-level evaluation (default). Full performs full evaluation. It does not exempt media authorization and necessary format validation. |
//
// | EditorialPreset | String | No | Promo for the promotional preset. The storyboard also supports specifying it separately under Config.Shots. |
//
// ### Reference editing
//
// When you need to borrow the style of another video, specify the reference video in Input.ReferenceMedia. Do not use the reference video as production media, background, background music, or generation reference image. Keep creative packaging enabled, and do not enable AllowRewriteNarration.
//
// | Field | Type | Required | Purpose and usage |
//
// | --- | --- | --- | --- |
//
// | ReferenceMedia.MediaId | String | Required when a reference video is provided | The ID of an independent reference video. It must be 1 to 128 characters in length and contain only letters, numbers, underscores, or hyphens. URLs are not supported. |
//
// | ReferenceMedia.StartTime | Number | No | The sampling start time in seconds. Must be non-negative. Default value: 0. |
//
// | ReferenceMedia.EndTime | Number | No | The sampling end time in seconds. Must be greater than StartTime. |
//
// | ReferenceMedia.Crop | Number[] | No | Fill in the relative frame ratios as [x,y,width,height]. Each value ranges from 0 to 1. Width and height must be greater than 0, and the area must not exceed the boundaries. |
//
// Config.ReferenceEditing is only available when a reference video is provided. When this object is omitted, the system adaptively references all dimensions.
//
// | Field | Type | Required | Purpose and usage |
//
// | --- | --- | --- | --- |
//
// | Mode | String | No | Only Adaptive is supported for adaptive referencing. |
//
// | PreserveNarration | Boolean | No | Preserves the original voiceover script. Only true is supported. |
//
// | Dimensions | Object | No | Controls each dimension with a Boolean value. When the entire object is omitted, all dimensions are enabled. After filling it in, only dimensions explicitly set to true are enabled. At least 1 item must be selected. |
//
// | Priority | String[] | No | The dimensions to prioritize. You can only fill in enabled names, and no duplicates are allowed. |
//
// Optional dimensions include Typography, VisualEffects, Transitions, Layout, ColorStyle, ShotRhythm, and CameraMotion.
//
// For example, to borrow only the pacing and transitions, add {"ReferenceMedia":{"MediaId":"reference_video_ID"}} to Input, and add the following fields to Config.
//
// ```json
//
// {
//
//	"ReferenceEditing": {
//
//	  "Dimensions": {
//
//	    "ShotRhythm": true,
//
//	    "Transitions": true
//
//	  },
//
//	  "Priority": [
//
//	    "ShotRhythm"
//
//	  ]
//
//	}
//
// }
//
// ```
//
// @param request - SubmitMontageJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitMontageJobResponse
func (client *Client) SubmitMontageJobWithOptions(request *SubmitMontageJobRequest, runtime *dara.RuntimeOptions) (_result *SubmitMontageJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Config) {
		query["Config"] = request.Config
	}

	if !dara.IsNil(request.Input) {
		query["Input"] = request.Input
	}

	if !dara.IsNil(request.ProjectId) {
		query["ProjectId"] = request.ProjectId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitMontageJob"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitMontageJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits an intelligent video montage job.
//
// Description:
//
// Submit a single request to generate storyboards, supplement media, and complete editing. The job runs asynchronously and generates a vertical video with voiceover and no automatic subtitles by default.
//
// **The IDs in the examples are masked.*	- When making a call, replace values containing ***	- with actual IDs that you have permission to use. When using the default voice, omit VoiceId.
//
// **Quick configuration guide**
//
// - To provide only media and requirements, fill in Input.Media and Input.Prompt, and set Config to {}.
//
// - To fix the voiceover script and duration, fill in Input.CreativeScript and Config.DurationTarget. For deduplication across multiple plans, refer to Config.Shots.
//
// - To select a voice or adjust the synthesis speed, refer to Config.Voiceover and Config.Supplement.Voiceover respectively.
//
// - To retrieve only the timeline, adjust the pacing, or add background music, refer to Config.Assemble. To borrow the style of a reference video, refer to the reference editing section at the end.
//
// ### First invocation
//
// 1. Prepare 1 to 50 videos or images that you have permission to use. Replace the media IDs and URLs in the examples with your own values.
//
// 2. Paste the corresponding JSON into the **Input*	- and **Config*	- input boxes in the OpenAPI Explorer. You can leave ProjectId empty for the first creation. When using an SDK, convert each object into a sequence once and pass them to the string parameters with the same names.
//
// 3. After a successful commit, save the returned JobId and ProjectId. Use the JobId to invoke [GetMontageJob](https://api.aliyun.com/api/Yike/2026-07-07/GetMontageJob). Query the status every 5 to 10 seconds. Queued and Running indicate that the job is still being processed. When the status is Succeeded, parse the JSON array string in MontageJob.ResultUrls to obtain the final video. When the status is Failed, stop polling. For troubleshooting, keep the RequestId, JobId, and MontageJob.Stage.
//
// **Simplest request**
//
// Fill in the media and editing requirements in Input.
//
// ```json
//
// {
//
//	"Media": [
//
//	  {
//
//	    "MediaId": "4a5f****e297"
//
//	  }
//
//	],
//
//	"Prompt": "Edit a hoodie showcase video, highlight fabric details, and add a Chinese voiceover."
//
// }
//
// ```
//
// Config is required. To use the default configurations, set it to {}.
//
// ### Example 1: Generate a 10-second vertical video with voiceover based on the original script
//
// **Input**: The following example uses a mix of media IDs and video URLs. Place the original voiceover script in CreativeScript and the shot requirements in Prompt.
//
// ```json
//
// {
//
//	"Media": [
//
//	  {
//
//	    "MediaId": "4a5f****e297",
//
//	    "Type": "video",
//
//	    "Description": "Full-body shot of the hoodie"
//
//	  },
//
//	  {
//
//	    "MediaUrl": "https://example-bucket.oss-cn-shanghai.aliyuncs.com/sleeve.mp4",
//
//	    "Type": "video",
//
//	    "Description": "Close-up of cuffs and fabric"
//
//	  }
//
//	],
//
//	"Prompt": "Edit according to the original voiceover script. First show the full-body effect, then cut to close-ups of the fabric and cuffs. Use only the provided footage.",
//
//	"CreativeScript": "This hoodie has a loose fit, allowing you to raise your arms freely. The fabric is soft and skin-friendly, and the cuffs are gently gathered, making it simple and comfortable for daily wear."
//
// }
//
// ```
//
// **Config**: Outputs a 1080 × 1920 video at 30 frames per second. Disabling automatic subtitles preserves the existing text in the original media.
//
// ```json
//
// {
//
//	"DurationTarget": 10,
//
//	"AspectRatio": "9:16",
//
//	"Voiceover": {
//
//	  "VoiceId": "long****yue"
//
//	},
//
//	"SubtitleEnabled": false,
//
//	"OutputMediaConfig": {
//
//	  "Width": 1080,
//
//	  "Height": 1920,
//
//	  "Fps": 30
//
//	}
//
// }
//
// ```
//
// ### Example 2: Preserve the original audio and retrieve only the editing timeline
//
// Provide videos with audio in Input.Media, set Input.Prompt to "Preserve the original on-site audio and edit the complete operation process", and omit CreativeScript. Fill the following object into Config. After the job succeeds, parse MontageJob.Timelines. You do not need to wait for the final video URL.
//
// ```json
//
// {
//
//	"Voiceover": {
//
//	  "Enabled": false
//
//	},
//
//	"PreserveOriginalAudio": true,
//
//	"Assemble": {
//
//	  "RenderEnabled": false
//
//	}
//
// }
//
// ```
//
// ### Request parameter quick reference
//
// The following tables list subfields by object. A dot indicates a nested level. For example, Voiceover.Enabled is written as {"Voiceover":{"Enabled":false}}. Field names and enum values are case-sensitive. Omit optional fields that are not used, and do not pass null. Write Boolean values as true or false, and do not enclose numbers in quotes.
//
// | Field | Type | Required | Purpose and method |
//
// | --- | --- | --- | --- |
//
// | Input | String | Yes | The JSON string for media and creation requirements. It must include Media and Prompt. |
//
// | Config | String | Yes | The JSON string for editing configuration. Set it to {} for the default configurations. Do not leave it empty. |
//
// | ProjectId | String | No | The ID of an existing editing project. It must be 1 to 64 characters in length. If omitted, automatic creation is performed. Use JobId to query the node. |
//
// ### Input: Media and creation requirements
//
// | Field | Type | Required | Purpose and usage |
//
// | --- | --- | --- | --- |
//
// | Media | Object[] | Yes | 1 to 50 videos or images. You can use a mix of both. Do not pass the same media repeatedly. |
//
// | Media[].MediaId | String | Mutually exclusive with MediaUrl | The registered media ID that you have permission to use. It must be 1 to 128 characters in length. |
//
// | Media[].MediaUrl | String | Mutually exclusive with MediaId | A readable HTTP or HTTPS direct link to the media. It can be up to 4,096 characters in length. MediaURL is also supported, but the two spellings cannot be used at the same time. HTTPS is recommended. The service imports the media before editing. |
//
// | Media[].Type | String | Required when MediaUrl is passed | Set to video for videos and image for images. It can be omitted when MediaId is used. |
//
// | Media[].Description | String | No | Describes the footage. It can be up to 2,000 characters in length. For example, "Model raises arm, close-up of cuffs". |
//
// | Prompt | String | Yes | 1 to 20,000 characters. Specifies the purpose, shot sequence, and pacing. The storyboard, media supplementation, and editing stages all receive this requirement. |
//
// | CreativeScript | String | No | Specifies the original voiceover script. It must be 1 to 20,000 characters in length. If omitted, the voiceover can be planned based on the Prompt. When a script is provided, Prompt is still required, and ScriptCount can only be 1. |
//
// | StructureDescription | String | No | 1 to 20,000 characters. For example, "First demonstrate the pain point, then show the operation, and finally summarize the effect". |
//
// | Products | Object[] | No | Product information. Up to 1 item. For example, [{"Title":"Hooded sweatshirt","SellingPoints":["Soft","Loose fit"]}]. |
//
// | Products[].Title | String | Required when product is provided | The product name. It must be 1 to 100 characters in length. |
//
// | Products[].SellingPoints | String[] | No | A list of selling points. Up to 20 items, each 1 to 200 characters in length. |
//
// | ReferenceMedia | Object | No | The reference video and sampling range. For details, see the "Reference editing" section below. |
//
// **When using media URLs**, make sure that the URL import capability is enabled in the current region. Use direct links that include the domain name and file path, without ports, fragment identifiers, or encoded path separators. Private media must have read permissions, and temporary URLs must remain valid during the import period. Use registered MediaIds whenever possible.
//
// ### Config: Duration, audio, and output specifications
//
// Default values are used when the fields in the following table are not specified. Advanced configurations for storyboards, media supplementation, and editing are placed in the Shots, Supplement, and Assemble objects respectively.
//
// | Field | Type | Required | Purpose and usage |
//
// | --- | --- | --- | --- |
//
// | DurationTarget | Number | No | The target duration in seconds. Valid values: 1.5 to 600. Decimals are supported. When set, the system plans for a fixed duration by default. If omitted, the duration is planned based on the Prompt and media. |
//
// | AspectRatio | String | No | The aspect ratio of the final video. Valid values: 9:16 for vertical (default), 16:9 for horizontal, and 1:1 for square. |
//
// | Voiceover.Enabled | Boolean | No | Specifies whether to arrange a voiceover. Default value: true. Set to false if no voiceover is needed, and omit VoiceId at the same time. |
//
// | Voiceover.VoiceId | String | No | The ID of an available voice. It must be 1 to 160 characters in length. During automatic voiceover, if no voice, model, or intelligent voice selection is specified, the system uses the default voice. |
//
// | SubtitleEnabled | Boolean | No | Specifies whether to add voiceover subtitles. Default value: false. Set to true if subtitles are needed. |
//
// | PreserveOriginalAudio | Boolean | No | Specifies whether to preserve the original audio of the media. Default value: false. When using only the original audio, disable Voiceover.Enabled at the same time. |
//
// | OutputMediaConfig.Width | Integer | Required when Height is specified | The output width in pixels. It must be an even number from 2 to 4,096. |
//
// | OutputMediaConfig.Height | Integer | Required when Width is specified | The output height in pixels. It must be an even number from 2 to 4,096. The aspect ratio must match AspectRatio. |
//
// | OutputMediaConfig.Fps | Integer | No | The frames per second. Valid values: 1 to 60. Default value: 30. |
//
// When width and height are not specified, the resolution is 720 × 1280 for vertical, 1280 × 720 for horizontal, and 720 × 720 for square.
//
// ### Config.AutoRepair: Automatic repair
//
// | Field | Type | Required | Purpose and usage |
//
// | --- | --- | --- | --- |
//
// | Enabled | Boolean | No | Specifies whether to attempt to repair recoverable issues. Default value: true. |
//
// | MaxRounds | Integer | No | The maximum number of repair rounds. Valid values: 0 to 5. Default value: 2. |
//
// | AllowReplaceVisual | Boolean | No | Specifies whether to allow reselecting footage. Default value: true. |
//
// | AllowRewriteNarration | Boolean | No | Specifies whether to allow rewriting the voiceover. Default value: false. Keep it disabled when the original script must be preserved. |
//
// | AllowRegenerateVoiceover | Boolean | No | Specifies whether to allow regenerating the voiceover. Default value: false. When explicitly specifying a synthesis model and enabling regeneration, you must specify a matching VoiceId. |
//
// **When specifying both duration and original script**, keep the default repair strategy and provide more available shots than the target duration requires. The job may still fail if the voiceover is too long, the footage is insufficient, or the speed adjustment exceeds the allowed range.
//
// ### Config.Shots: Storyboard planning
//
// You can omit the entire Shots object when you only need to specify the duration, aspect ratio, and voice. The availability of the following advanced configurations depends on the current region and enabled capabilities.
//
// | Field | Type | Required | Purpose and usage |
//
// | --- | --- | --- | --- |
//
// | ScriptCount | Integer | No | The number of storyboard plans to generate. Valid values: 1 to 10. Default value: 1. It can only be 1 when CreativeScript is provided. |
//
// | OutputLanguage | String | No | The output language. Valid values: zh for Chinese (default) and en for English. |
//
// | Industry | String | No | The industry name. Default value: "General". For example, "Apparel". |
//
// | CustomPrompt | String | No | Supplementary requirements used only for the storyboard. It must be 1 to 20,000 characters in length. Place full-process requirements in Input.Prompt. |
//
// | Structure | String[] | No | Lists content segments in order. At least 1 item is required, and no duplicates are allowed. For example, ["Show finished product","Operation process","Effect comparison"]. |
//
// | DurationPolicy.Mode | String | No | fixed sets a fixed target. Do not fill in Min or Max. flexible allows adjustment within a range. Fill in DurationTarget at the same time. |
//
// | DurationPolicy.Min | Number | Required when flexible is used | The minimum duration in seconds. When setting a range, ensure 1.5 ≤ Min ≤ DurationTarget ≤ Max ≤ 600. |
//
// | DurationPolicy.Max | Number | Required when flexible is used | The maximum duration in seconds. For example, if the target is 30 seconds, allow 28 to 32 seconds. |
//
// | Voiceover.Speed | String | No | The estimated voiceover speed for the storyboard. Valid values: Slow, Normal (default), and Fast. |
//
// | Voiceover.SpeechRate | Number | No | The estimated speech rate multiplier. Valid values: 0.5 to 2. It takes precedence over Speed. To adjust the actual synthesis speed, use Supplement.Voiceover.Speed. |
//
// | PlanningStrategy | String | No | Valid values: auto (default), material_first, creative_first, and hybrid. |
//
// | CreativeFreedom | String | No | The degree of creative freedom. Valid values: conservative, balanced (default), and exploratory. |
//
// | MaterialPolicy.AllowSupplement | Boolean | No | Specifies whether to allow the storyboard to request additional footage. Default value: false. Voiceovers can still be generated when this is disabled. |
//
// | MaterialPolicy.AllowedSources | String[] | No | Must include provided for your own media. You can add search for retrieval and generate for generation. By default, only your own media is used. When supplementation is enabled, retrieval is allowed by default. You must also configure the corresponding Supplement strategy. |
//
// | Background.MediaId | String | Required when Background is set | The media ID of the full-video background image. It cannot be used together with Assemble.BackgroundTemplate. |
//
// | Background.Scope | String | No | The scope of the background application. Only FullTimeline is supported. |
//
// | Background.FitMode | String | No | Valid values: Contain to display fully (default) and Cover to fill and crop. |
//
// | EditorialPreset | String | No | Set to Promo to use the promotional preset. If omitted, no preset is specified. EditorialPreset is set separately for each stage. |
//
// **Deduplication rules for batch generation*	- are placed in Config.Shots.DiversityPolicy. It measures the overlap within the same job based on the time intervals of the source media.
//
// | Field | Type | Required | Purpose and usage |
//
// | --- | --- | --- | --- |
//
// | Enabled | Boolean | No | Specifies whether to enable deduplication. Default value: false. |
//
// | Scope | String | No | The effective scope. Only job is supported. |
//
// | MaxPairwiseOverlapRatio | Number | No | The maximum allowed overlap ratio between any two plans. Valid values: 0 to 1. Default value: 0.2. |
//
// | MaxSourceIntervalUses | Integer | No | The maximum number of times the same source interval can be used. Valid values: 1 to 10. Default value: 2. |
//
// | ExemptRequiredSegments | Boolean | No | Specifies whether to exempt required segments. Default value: true. |
//
// | OnInsufficient | String | No | When media is insufficient, partial_failure allows some plans to fail (default), and best_effort tries to minimize overlap. |
//
// **Candidate shot evaluation*	- is placed in Config.Shots.EditorialPolicy. All quantities and durations are integers.
//
// | Field | Type | Required | Purpose and usage |
//
// | --- | --- | --- | --- |
//
// | Enabled | Boolean | No | Specifies whether to evaluate the editing suitability of candidate clips. Default value: true. |
//
// | MaxCandidates | Integer | No | The maximum number of candidates to evaluate. Valid values: 1 to 32. Default value: 12. |
//
// | InitialCandidates | Integer | No | The number of candidates to evaluate in the first round. Valid values: 1 to 16. Default value: 6. It cannot exceed MaxCandidates. |
//
// | MaxReviewSeconds | Integer | No | The maximum total duration of media to evaluate. Valid values: 1 to 600 seconds. Default value: 180. |
//
// | MaxClipSeconds | Integer | No | The maximum evaluation duration for a single candidate. Valid values: 1 to 60 seconds. Default value: 30. |
//
// | SamplingFps | Integer | No | The number of frames extracted per second during evaluation. Valid values: 2 to 10. Default value: 4. |
//
// ### Config.Supplement: Media supplementation and synthesized voiceover
//
// By default, the system retrieves footage from the input media, reuses existing image overlays and music, and does not automatically generate new videos or images. To use a specified voice for the voiceover, simply fill in Config.Voiceover.VoiceId.
//
// #### Voiceover: Actual voiceover
//
// | Field | Type | Required | Purpose and usage |
//
// | --- | --- | --- | --- |
//
// | Mode | String | No | Auto synthesizes on demand (default). ReuseOnly only reuses existing voiceovers. When reusing, pass only Mode and omit Config.Voiceover.VoiceId. You can omit the entire Supplement.Voiceover when voiceover is disabled. |
//
// | Preset | String | No | Adaptive automatically selects a voiceover scheme. It is only used for Auto. You cannot specify VoiceId, Model, Speed, Volume, or SampleRate at the same time. |
//
// | Model | String | Required when manually adjusting synthesis parameters | Select Wonder-TTS-2.0 or Wonder-TTS-3.0. It is only used for Auto. If a voice is specified, it must match the model. |
//
// | Speed | Number | No | The synthesis speed multiplier. Valid values: 0.5 to 2. Default value: 1 when a model is specified. A value greater than 1 speeds up the voiceover. |
//
// | Volume | Number | No | The synthesis volume multiplier. Valid values: 0.5 to 2. Default value: 1 when a model is specified. |
//
// | SampleRate | Integer | No | The sampling rate in Hz. Valid values: 8000, 16000, 22050, 24000, 32000, 44100, or 48000. Default value: 24000 when a model is specified. |
//
// For example, the following Config estimates the voiceover duration at a 1.1× speech rate and synthesizes the voiceover. The first parameter is used for shot selection, and the second parameter affects the synthesized audio. The final video will also be adapted to the duration according to DurationFit.
//
// ```json
//
// {
//
//	"Shots": {
//
//	  "Voiceover": {
//
//	    "SpeechRate": 1.1
//
//	  }
//
//	},
//
//	"Supplement": {
//
//	  "Voiceover": {
//
//	    "Mode": "Auto",
//
//	    "Model": "Wonder-TTS-3.0",
//
//	    "Speed": 1.1
//
//	  }
//
//	}
//
// }
//
// ```
//
// #### Visual, ImageOverlay, and Music: Media supplementation strategies
//
// Visual controls the main footage. The default is SearchOnly, with 3 candidates. ImageOverlay controls image overlays, and Music controls the background music in the storyboard. The default for both is ReuseOnly, with 1 candidate. The fields in the following table are written into the corresponding objects, such as Config.Supplement.Visual.Strategy.
//
// | Field | Type | Required | Purpose and usage |
//
// | --- | --- | --- | --- |
//
// | Strategy | String | No | ReuseOnly reuses only, SearchOnly searches only, SearchThenGenerate searches first and then generates, and GenerateOnly generates only. Music only supports the first two. |
//
// | CandidateCount | Integer | No | The number of candidates. Valid values: 1 to 10. |
//
// | Search.Sources | String[] | No | Can be filled for search-only strategies. InputMedia uses input media (default), and SearchLibrary uses the media library. Both can be specified at the same time, but no duplicates are allowed. |
//
// | Search.SearchLibraryIds | String[] | Required when SearchLibrary is selected | 1 to 20 media library IDs that you have permission to search. No duplicates are allowed. Omit if no media library is selected. |
//
// | Generation.AllowedMediaTypes | String[] | Required for generation strategies | Specifies the types that can be generated. For Visual, you can fill in ["video","image"] or one of them. For ImageOverlay, you can only fill in ["image"]. |
//
// | Generation.ReferenceMediaIds | String[] | No | Can be filled for generation-only strategies. Up to 20 unique generation reference media IDs. Do not use the IDs from Input.ReferenceMedia. |
//
// #### GenerationBudget: Generation quota
//
// | Field | Type | Required | Purpose and usage |
//
// | --- | --- | --- | --- |
//
// | MaxVideoSeconds | Number | No | The total number of seconds of video that can be generated. Must be non-negative. Default value: 0. |
//
// | MaxImages | Integer | No | The total number of images that can be generated. Must be non-negative. Default value: 0. |
//
// | MaxAttemptsPerSlot | Integer | No | The maximum number of attempts per media slot. Valid values: 1 to 3. Default value: 2. |
//
// When using a generation strategy, set a positive quota for at least one allowed media type. When no generation strategy is used, the video and image quotas must be 0 or omitted. Generation quotas do not apply to repair rounds.
//
// For example, the following Config allows searching the input media when your own media is insufficient, and generates up to two images if footage is still lacking. If only original footage is allowed, omit this configuration.
//
// ```json
//
// {
//
//	"Shots": {
//
//	  "MaterialPolicy": {
//
//	    "AllowSupplement": true,
//
//	    "AllowedSources": [
//
//	      "provided",
//
//	      "search",
//
//	      "generate"
//
//	    ]
//
//	  }
//
//	},
//
//	"Supplement": {
//
//	  "Visual": {
//
//	    "Strategy": "SearchThenGenerate",
//
//	    "Search": {
//
//	      "Sources": [
//
//	        "InputMedia"
//
//	      ]
//
//	    },
//
//	    "Generation": {
//
//	      "AllowedMediaTypes": [
//
//	        "image"
//
//	      ]
//
//	    }
//
//	  },
//
//	  "GenerationBudget": {
//
//	    "MaxImages": 2
//
//	  }
//
//	}
//
// }
//
// ```
//
// ### Config.Assemble: Editing and output
//
// | Field | Type | Required | Purpose and usage |
//
// | --- | --- | --- | --- |
//
// | SelectionMode | String | No | QualityFirst prioritizes candidates with better quality (default). PreferDiversity prioritizes diversity. |
//
// | DurationFit | String | No | GlobalSpeed assembles first and then adjusts the overall time (default). Speed allows clip speed changes to fit the duration. Constraints edits according to existing duration constraints. When using a fixed duration and preserving the original script, use the default value first. |
//
// | RenderEnabled | Boolean | No | Default value: true, which renders the final video. Set to false to generate only the timeline. This field is placed in Assemble, while the subtitle switch is placed under Config. |
//
// | QualityFailurePolicy | String | No | When quality does not meet the standards, DeliverPreview returns a preview if deliverable (default), and Fail marks the job as failed. Errors such as the inability to assemble a timeline may still cause failure. |
//
// | PacingPolicy.Style | String | No | The editing pacing. Natural (default) or Fast, which allows denser shot transitions. |
//
// | KenBurnsEnabled | Boolean | No | Specifies whether to apply slow zoom or pan effects to static images. |
//
// | BackgroundTemplate | String | No | wanjingyike-v1 is a built-in background. It only supports horizontal and vertical formats. It cannot be used together with the full-video background in the storyboard. |
//
// | SourceFraming | Object[] | No | Specifies the framing range for original video intervals. Up to 100 items. Each item must fill in all fields listed below. |
//
// | CreativeEditing | Object | No | Configures visual packaging such as titles and transitions, as well as sound effects. |
//
// | BackgroundMusic | Object | No | Specifies or generates background music for the entire video. Do not set this repeatedly if the storyboard has already arranged background music. |
//
// | SoundEffects | Object | No | Generates foley sounds for on-screen actions. |
//
// | EditingKnowledge | Object | No | Retrieves editing methods based on specified conditions. |
//
// **Framing example**: In SourceFraming, each item uses MediaId to specify the original video. Start and End are the start and end seconds of the source video, satisfying 0 ≤ Start < End. Intervals for the same media cannot overlap. X and Y are the coordinates of the upper-left corner, ranging from 0 to 1. Width and Height are the width and height ratios, ranging from 0.01 to 1. The rectangle must not exceed the frame. The following object crops the middle 80% width from the 2nd to the 6th second.
//
// ```json
//
// {"MediaId":"4a5f****e297","Start":2,"End":6,"X":0.1,"Y":0,"Width":0.8,"Height":1}
//
// ```
//
// #### CreativeEditing: Creative packaging
//
// | Field | Type | Required | Purpose and usage |
//
// | --- | --- | --- | --- |
//
// | Enabled | Boolean | No | Set to true to enable autonomous packaging. If this object is passed but Enabled is omitted in non-reference editing, the default is false. Reference editing enables this by default. |
//
// | Brief | String | No | Packaging requirements. Up to 2,000 characters. For example, "Display a concise title only at the beginning". |
//
// | AllowedEffects | String[] | No | Allowed effect categories. No duplicates. Select from the list below when only some effects are needed. |
//
// | RequiredEffects | String[] | No | Required categories. Default is empty. Packaging must be enabled, and the selected items must be within the allowed range. |
//
// | AllowVisualTransitions | Boolean | No | Specifies whether to allow visual transitions. Default is false for normal packaging. It must be enabled when Transition or GraphicTransition is required. |
//
// | RequireApplied | Boolean | No | Specifies whether to require the actual application of effects. Default value: false. When enabled, packaging must be enabled and at least one category of effects must be allowed. |
//
// | PreferredEffectIds | String[] | No | Preferred effect IDs. Up to 20 unique valid catalog IDs. |
//
// Supported effect categories include Title, Motion, Music, SoundEffect, Transition, Sticker, TextMotion, Inset, GraphicTransition, Accent, Layout, LayerComposition, VFX, Filter, and Bubble.
//
// #### BackgroundMusic and SoundEffects: Background music and foley
//
// | Field | Type | Required | Purpose and usage |
//
// | --- | --- | --- | --- |
//
// | Mode | String | Required when this object is specified | Background music supports Reuse or Generate. Foley only supports Generate. |
//
// | MediaId | String | Required when reusing music | The media ID of the music you have permission to use. When reusing, omit Model, Brief, and MaxGenerationJobs. |
//
// | Model | String | No | Used only for generation. Supports Wonder-Audio-1.5. If omitted, this model is used. |
//
// | MaxGenerationJobs | Integer | Required for generation | The maximum number of jobs for each audio type. The minimum is Shots.ScriptCount, and the maximum is 10. RenderEnabled must be enabled during generation, and MediaId cannot be passed. |
//
// | Required | Boolean | No | Specifies whether this type of audio must be delivered. Default value: true for background music and false for foley. |
//
// | Brief | String | No | Can be filled only when generating background music. Up to 1,000 characters. Describes the style of the background music. |
//
// | AllowLoop | Boolean | No | Can be filled only for background music. Specifies whether to allow looping. Default value: false. |
//
// | DuckUnderSpeech | Boolean | No | Can be filled only for background music. Specifies whether to automatically lower the music volume during voiceovers. Default value: true. |
//
// When autonomous packaging is enabled at the same time, the allowed effects must include the corresponding Music or SoundEffect. Use Required to control whether it is mandatory, and do not repeat the requirement in RequiredEffects.
//
// #### EditingKnowledge: Editing method retrieval
//
// | Field | Type | Required | Purpose and usage |
//
// | --- | --- | --- | --- |
//
// | Enabled | Boolean | No | Specifies whether to enable this feature. Default value: false. |
//
// | Query | String | No | The search query. Up to 2,000 characters. |
//
// | MethodIds | String[] | No | Limits the editing methods. Up to 20 unique method IDs. |
//
// | Limit | Integer | No | The number of returned items. Valid values: 1 to 10. Default value: 5. |
//
// ### Shared options for media supplementation and editing
//
// The following fields are filled into Config.Supplement or Config.Assemble respectively, and only take effect in the respective stage.
//
// | Field | Type | Required | Purpose and usage |
//
// | --- | --- | --- | --- |
//
// | ValidationMode | String | No | Deferred defers some checks (default). Strict performs strict validation. |
//
// | ReviewMode | String | No | Draft performs draft-level evaluation (default). Full performs full evaluation. It does not exempt media authorization and necessary format validation. |
//
// | EditorialPreset | String | No | Promo for the promotional preset. The storyboard also supports specifying it separately under Config.Shots. |
//
// ### Reference editing
//
// When you need to borrow the style of another video, specify the reference video in Input.ReferenceMedia. Do not use the reference video as production media, background, background music, or generation reference image. Keep creative packaging enabled, and do not enable AllowRewriteNarration.
//
// | Field | Type | Required | Purpose and usage |
//
// | --- | --- | --- | --- |
//
// | ReferenceMedia.MediaId | String | Required when a reference video is provided | The ID of an independent reference video. It must be 1 to 128 characters in length and contain only letters, numbers, underscores, or hyphens. URLs are not supported. |
//
// | ReferenceMedia.StartTime | Number | No | The sampling start time in seconds. Must be non-negative. Default value: 0. |
//
// | ReferenceMedia.EndTime | Number | No | The sampling end time in seconds. Must be greater than StartTime. |
//
// | ReferenceMedia.Crop | Number[] | No | Fill in the relative frame ratios as [x,y,width,height]. Each value ranges from 0 to 1. Width and height must be greater than 0, and the area must not exceed the boundaries. |
//
// Config.ReferenceEditing is only available when a reference video is provided. When this object is omitted, the system adaptively references all dimensions.
//
// | Field | Type | Required | Purpose and usage |
//
// | --- | --- | --- | --- |
//
// | Mode | String | No | Only Adaptive is supported for adaptive referencing. |
//
// | PreserveNarration | Boolean | No | Preserves the original voiceover script. Only true is supported. |
//
// | Dimensions | Object | No | Controls each dimension with a Boolean value. When the entire object is omitted, all dimensions are enabled. After filling it in, only dimensions explicitly set to true are enabled. At least 1 item must be selected. |
//
// | Priority | String[] | No | The dimensions to prioritize. You can only fill in enabled names, and no duplicates are allowed. |
//
// Optional dimensions include Typography, VisualEffects, Transitions, Layout, ColorStyle, ShotRhythm, and CameraMotion.
//
// For example, to borrow only the pacing and transitions, add {"ReferenceMedia":{"MediaId":"reference_video_ID"}} to Input, and add the following fields to Config.
//
// ```json
//
// {
//
//	"ReferenceEditing": {
//
//	  "Dimensions": {
//
//	    "ShotRhythm": true,
//
//	    "Transitions": true
//
//	  },
//
//	  "Priority": [
//
//	    "ShotRhythm"
//
//	  ]
//
//	}
//
// }
//
// ```
//
// @param request - SubmitMontageJobRequest
//
// @return SubmitMontageJobResponse
func (client *Client) SubmitMontageJob(request *SubmitMontageJobRequest) (_result *SubmitMontageJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitMontageJobResponse{}
	_body, _err := client.SubmitMontageJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits a final video composition task.
//
// @param request - SubmitStoryboardComposeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitStoryboardComposeResponse
func (client *Client) SubmitStoryboardComposeWithOptions(request *SubmitStoryboardComposeRequest, runtime *dara.RuntimeOptions) (_result *SubmitStoryboardComposeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ComposeParams) {
		query["ComposeParams"] = request.ComposeParams
	}

	if !dara.IsNil(request.StoryboardId) {
		query["StoryboardId"] = request.StoryboardId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitStoryboardCompose"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitStoryboardComposeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits a final video composition task.
//
// @param request - SubmitStoryboardComposeRequest
//
// @return SubmitStoryboardComposeResponse
func (client *Client) SubmitStoryboardCompose(request *SubmitStoryboardComposeRequest) (_result *SubmitStoryboardComposeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitStoryboardComposeResponse{}
	_body, _err := client.SubmitStoryboardComposeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits materials for batch generation.
//
// @param request - SubmitStoryboardMaterialGenerateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitStoryboardMaterialGenerateResponse
func (client *Client) SubmitStoryboardMaterialGenerateWithOptions(request *SubmitStoryboardMaterialGenerateRequest, runtime *dara.RuntimeOptions) (_result *SubmitStoryboardMaterialGenerateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GenerateType) {
		query["GenerateType"] = request.GenerateType
	}

	if !dara.IsNil(request.MaterialIds) {
		query["MaterialIds"] = request.MaterialIds
	}

	if !dara.IsNil(request.StoryboardId) {
		query["StoryboardId"] = request.StoryboardId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitStoryboardMaterialGenerate"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitStoryboardMaterialGenerateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits materials for batch generation.
//
// @param request - SubmitStoryboardMaterialGenerateRequest
//
// @return SubmitStoryboardMaterialGenerateResponse
func (client *Client) SubmitStoryboardMaterialGenerate(request *SubmitStoryboardMaterialGenerateRequest) (_result *SubmitStoryboardMaterialGenerateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitStoryboardMaterialGenerateResponse{}
	_body, _err := client.SubmitStoryboardMaterialGenerateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits a storyboard shot script generation task.
//
// @param request - SubmitStoryboardScriptGenerateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitStoryboardScriptGenerateResponse
func (client *Client) SubmitStoryboardScriptGenerateWithOptions(request *SubmitStoryboardScriptGenerateRequest, runtime *dara.RuntimeOptions) (_result *SubmitStoryboardScriptGenerateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AvatarPortrait) {
		query["AvatarPortrait"] = request.AvatarPortrait
	}

	if !dara.IsNil(request.DurationTargetSeconds) {
		query["DurationTargetSeconds"] = request.DurationTargetSeconds
	}

	if !dara.IsNil(request.EnableAvatar) {
		query["EnableAvatar"] = request.EnableAvatar
	}

	if !dara.IsNil(request.OverwriteShots) {
		query["OverwriteShots"] = request.OverwriteShots
	}

	if !dara.IsNil(request.ScriptParams) {
		query["ScriptParams"] = request.ScriptParams
	}

	if !dara.IsNil(request.ScriptType) {
		query["ScriptType"] = request.ScriptType
	}

	if !dara.IsNil(request.StoryboardId) {
		query["StoryboardId"] = request.StoryboardId
	}

	if !dara.IsNil(request.TextContent) {
		query["TextContent"] = request.TextContent
	}

	if !dara.IsNil(request.TextType) {
		query["TextType"] = request.TextType
	}

	if !dara.IsNil(request.UserMaterials) {
		query["UserMaterials"] = request.UserMaterials
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitStoryboardScriptGenerate"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitStoryboardScriptGenerateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits a storyboard shot script generation task.
//
// @param request - SubmitStoryboardScriptGenerateRequest
//
// @return SubmitStoryboardScriptGenerateResponse
func (client *Client) SubmitStoryboardScriptGenerate(request *SubmitStoryboardScriptGenerateRequest) (_result *SubmitStoryboardScriptGenerateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitStoryboardScriptGenerateResponse{}
	_body, _err := client.SubmitStoryboardScriptGenerateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits batch shot generation.
//
// @param request - SubmitStoryboardShotGenerateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitStoryboardShotGenerateResponse
func (client *Client) SubmitStoryboardShotGenerateWithOptions(request *SubmitStoryboardShotGenerateRequest, runtime *dara.RuntimeOptions) (_result *SubmitStoryboardShotGenerateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Mode) {
		query["Mode"] = request.Mode
	}

	if !dara.IsNil(request.Params) {
		query["Params"] = request.Params
	}

	if !dara.IsNil(request.ShotIds) {
		query["ShotIds"] = request.ShotIds
	}

	if !dara.IsNil(request.StoryboardId) {
		query["StoryboardId"] = request.StoryboardId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitStoryboardShotGenerate"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitStoryboardShotGenerateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits batch shot generation.
//
// @param request - SubmitStoryboardShotGenerateRequest
//
// @return SubmitStoryboardShotGenerateResponse
func (client *Client) SubmitStoryboardShotGenerate(request *SubmitStoryboardShotGenerateRequest) (_result *SubmitStoryboardShotGenerateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitStoryboardShotGenerateResponse{}
	_body, _err := client.SubmitStoryboardShotGenerateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits a video character replacement job.
//
// Description:
//
// Performs an asynchronous commit for a video character replacement node. First, call PrecheckVideoCharacterReplaceJob with the same AppId and AppParams to check the input materials.
//
// A returned JobId only indicates that the node has been submitted, not that it has been completed. Use GetVideoCharacterReplaceJob or BatchGetVideoCharacterReplaceJobs to query the status and output results. ProjectId is used to specify a project, and FolderId is used to specify a file folder.
//
// @param request - SubmitVideoCharacterReplaceJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitVideoCharacterReplaceJobResponse
func (client *Client) SubmitVideoCharacterReplaceJobWithOptions(request *SubmitVideoCharacterReplaceJobRequest, runtime *dara.RuntimeOptions) (_result *SubmitVideoCharacterReplaceJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.AppId) {
		body["AppId"] = request.AppId
	}

	if !dara.IsNil(request.AppParams) {
		body["AppParams"] = request.AppParams
	}

	if !dara.IsNil(request.FolderId) {
		body["FolderId"] = request.FolderId
	}

	if !dara.IsNil(request.ProjectId) {
		body["ProjectId"] = request.ProjectId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitVideoCharacterReplaceJob"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitVideoCharacterReplaceJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits a video character replacement job.
//
// Description:
//
// Performs an asynchronous commit for a video character replacement node. First, call PrecheckVideoCharacterReplaceJob with the same AppId and AppParams to check the input materials.
//
// A returned JobId only indicates that the node has been submitted, not that it has been completed. Use GetVideoCharacterReplaceJob or BatchGetVideoCharacterReplaceJobs to query the status and output results. ProjectId is used to specify a project, and FolderId is used to specify a file folder.
//
// @param request - SubmitVideoCharacterReplaceJobRequest
//
// @return SubmitVideoCharacterReplaceJobResponse
func (client *Client) SubmitVideoCharacterReplaceJob(request *SubmitVideoCharacterReplaceJobRequest) (_result *SubmitVideoCharacterReplaceJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitVideoCharacterReplaceJobResponse{}
	_body, _err := client.SubmitVideoCharacterReplaceJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits a video creative generation job.
//
// @param request - SubmitVideoCreativeGenerationJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitVideoCreativeGenerationJobResponse
func (client *Client) SubmitVideoCreativeGenerationJobWithOptions(request *SubmitVideoCreativeGenerationJobRequest, runtime *dara.RuntimeOptions) (_result *SubmitVideoCreativeGenerationJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AspectRatio) {
		query["AspectRatio"] = request.AspectRatio
	}

	if !dara.IsNil(request.AvatarData) {
		query["AvatarData"] = request.AvatarData
	}

	if !dara.IsNil(request.JobParams) {
		query["JobParams"] = request.JobParams
	}

	if !dara.IsNil(request.OutputLanguages) {
		query["OutputLanguages"] = request.OutputLanguages
	}

	if !dara.IsNil(request.Resolution) {
		query["Resolution"] = request.Resolution
	}

	if !dara.IsNil(request.SceneType) {
		query["SceneType"] = request.SceneType
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	if !dara.IsNil(request.UserMaterials) {
		query["UserMaterials"] = request.UserMaterials
	}

	if !dara.IsNil(request.WithSubtitles) {
		query["WithSubtitles"] = request.WithSubtitles
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitVideoCreativeGenerationJob"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitVideoCreativeGenerationJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits a video creative generation job.
//
// @param request - SubmitVideoCreativeGenerationJobRequest
//
// @return SubmitVideoCreativeGenerationJobResponse
func (client *Client) SubmitVideoCreativeGenerationJob(request *SubmitVideoCreativeGenerationJobRequest) (_result *SubmitVideoCreativeGenerationJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitVideoCreativeGenerationJobResponse{}
	_body, _err := client.SubmitVideoCreativeGenerationJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits an asynchronous video text erasure task that supports full-area erasure, time ranges, and specified regions.
//
// Description:
//
// Submits an asynchronous video text erasure task. The input can be an accessible video URL or a Yike video media asset ID. You can configure the erasure time range and text region.
//
// @param request - SubmitVideoDetextJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitVideoDetextJobResponse
func (client *Client) SubmitVideoDetextJobWithOptions(request *SubmitVideoDetextJobRequest, runtime *dara.RuntimeOptions) (_result *SubmitVideoDetextJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.Input) {
		body["Input"] = request.Input
	}

	if !dara.IsNil(request.JobParameters) {
		body["JobParameters"] = request.JobParameters
	}

	if !dara.IsNil(request.Output) {
		body["Output"] = request.Output
	}

	if !dara.IsNil(request.UserData) {
		body["UserData"] = request.UserData
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitVideoDetextJob"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitVideoDetextJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits an asynchronous video text erasure task that supports full-area erasure, time ranges, and specified regions.
//
// Description:
//
// Submits an asynchronous video text erasure task. The input can be an accessible video URL or a Yike video media asset ID. You can configure the erasure time range and text region.
//
// @param request - SubmitVideoDetextJobRequest
//
// @return SubmitVideoDetextJobResponse
func (client *Client) SubmitVideoDetextJob(request *SubmitVideoDetextJobRequest) (_result *SubmitVideoDetextJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitVideoDetextJobResponse{}
	_body, _err := client.SubmitVideoDetextJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits a video enhancement task.
//
// @param request - SubmitVideoEnhanceJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitVideoEnhanceJobResponse
func (client *Client) SubmitVideoEnhanceJobWithOptions(request *SubmitVideoEnhanceJobRequest, runtime *dara.RuntimeOptions) (_result *SubmitVideoEnhanceJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Height) {
		query["Height"] = request.Height
	}

	if !dara.IsNil(request.Input) {
		query["Input"] = request.Input
	}

	if !dara.IsNil(request.JobParams) {
		query["JobParams"] = request.JobParams
	}

	if !dara.IsNil(request.Model) {
		query["Model"] = request.Model
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.Output) {
		query["Output"] = request.Output
	}

	if !dara.IsNil(request.TargetShortEdge) {
		query["TargetShortEdge"] = request.TargetShortEdge
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	if !dara.IsNil(request.Width) {
		query["Width"] = request.Width
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitVideoEnhanceJob"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitVideoEnhanceJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits a video enhancement task.
//
// @param request - SubmitVideoEnhanceJobRequest
//
// @return SubmitVideoEnhanceJobResponse
func (client *Client) SubmitVideoEnhanceJob(request *SubmitVideoEnhanceJobRequest) (_result *SubmitVideoEnhanceJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitVideoEnhanceJobResponse{}
	_body, _err := client.SubmitVideoEnhanceJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits a video generation task.
//
// @param request - SubmitVideoGenerationJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitVideoGenerationJobResponse
func (client *Client) SubmitVideoGenerationJobWithOptions(request *SubmitVideoGenerationJobRequest, runtime *dara.RuntimeOptions) (_result *SubmitVideoGenerationJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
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

	if !dara.IsNil(request.Input) {
		query["Input"] = request.Input
	}

	if !dara.IsNil(request.JobParameters) {
		query["JobParameters"] = request.JobParameters
	}

	if !dara.IsNil(request.JobType) {
		query["JobType"] = request.JobType
	}

	if !dara.IsNil(request.MediaProcessing) {
		query["MediaProcessing"] = request.MediaProcessing
	}

	if !dara.IsNil(request.Model) {
		query["Model"] = request.Model
	}

	if !dara.IsNil(request.N) {
		query["N"] = request.N
	}

	if !dara.IsNil(request.Output) {
		query["Output"] = request.Output
	}

	if !dara.IsNil(request.Resolution) {
		query["Resolution"] = request.Resolution
	}

	if !dara.IsNil(request.Scene) {
		query["Scene"] = request.Scene
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitVideoGenerationJob"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitVideoGenerationJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits a video generation task.
//
// @param request - SubmitVideoGenerationJobRequest
//
// @return SubmitVideoGenerationJobResponse
func (client *Client) SubmitVideoGenerationJob(request *SubmitVideoGenerationJobRequest) (_result *SubmitVideoGenerationJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitVideoGenerationJobResponse{}
	_body, _err := client.SubmitVideoGenerationJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits the original video, product information, optional avatar materials, and rendering parameters in a single request to asynchronously perform content understanding, creative script generation, and video rendering, and uses the returned JobId to call GetVideoRemakeRenderJob to query the progress and the final video.
//
// Description:
//
// Submits the original video, product information, optional avatar materials, and rendering parameters in a single request to asynchronously perform content understanding, creative script generation, and video rendering, and uses the returned JobId to call GetVideoRemakeRenderJob to query the progress and the final video.
//
// @param request - SubmitVideoRemakeRenderJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitVideoRemakeRenderJobResponse
func (client *Client) SubmitVideoRemakeRenderJobWithOptions(request *SubmitVideoRemakeRenderJobRequest, runtime *dara.RuntimeOptions) (_result *SubmitVideoRemakeRenderJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Input) {
		query["Input"] = request.Input
	}

	if !dara.IsNil(request.RemakeParams) {
		query["RemakeParams"] = request.RemakeParams
	}

	if !dara.IsNil(request.RemakeType) {
		query["RemakeType"] = request.RemakeType
	}

	if !dara.IsNil(request.RenderParams) {
		query["RenderParams"] = request.RenderParams
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitVideoRemakeRenderJob"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitVideoRemakeRenderJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits the original video, product information, optional avatar materials, and rendering parameters in a single request to asynchronously perform content understanding, creative script generation, and video rendering, and uses the returned JobId to call GetVideoRemakeRenderJob to query the progress and the final video.
//
// Description:
//
// Submits the original video, product information, optional avatar materials, and rendering parameters in a single request to asynchronously perform content understanding, creative script generation, and video rendering, and uses the returned JobId to call GetVideoRemakeRenderJob to query the progress and the final video.
//
// @param request - SubmitVideoRemakeRenderJobRequest
//
// @return SubmitVideoRemakeRenderJobResponse
func (client *Client) SubmitVideoRemakeRenderJob(request *SubmitVideoRemakeRenderJobRequest) (_result *SubmitVideoRemakeRenderJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitVideoRemakeRenderJobResponse{}
	_body, _err := client.SubmitVideoRemakeRenderJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits an asynchronous video translation task that supports subtitle translation, voice translation, primary subtitle erasure, and on-screen text translation.
//
// Description:
//
// Submits an asynchronous video translation task. The input supports a media URL or a Yike media asset ID. The task parameters are used to select the source language, target language, and the translation capabilities to enable.
//
// @param request - SubmitVideoTranslationJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitVideoTranslationJobResponse
func (client *Client) SubmitVideoTranslationJobWithOptions(request *SubmitVideoTranslationJobRequest, runtime *dara.RuntimeOptions) (_result *SubmitVideoTranslationJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.Description) {
		body["Description"] = request.Description
	}

	if !dara.IsNil(request.Input) {
		body["Input"] = request.Input
	}

	if !dara.IsNil(request.JobParameters) {
		body["JobParameters"] = request.JobParameters
	}

	if !dara.IsNil(request.JobType) {
		body["JobType"] = request.JobType
	}

	if !dara.IsNil(request.Output) {
		body["Output"] = request.Output
	}

	if !dara.IsNil(request.Title) {
		body["Title"] = request.Title
	}

	if !dara.IsNil(request.UserData) {
		body["UserData"] = request.UserData
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitVideoTranslationJob"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitVideoTranslationJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits an asynchronous video translation task that supports subtitle translation, voice translation, primary subtitle erasure, and on-screen text translation.
//
// Description:
//
// Submits an asynchronous video translation task. The input supports a media URL or a Yike media asset ID. The task parameters are used to select the source language, target language, and the translation capabilities to enable.
//
// @param request - SubmitVideoTranslationJobRequest
//
// @return SubmitVideoTranslationJobResponse
func (client *Client) SubmitVideoTranslationJob(request *SubmitVideoTranslationJobRequest) (_result *SubmitVideoTranslationJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitVideoTranslationJobResponse{}
	_body, _err := client.SubmitVideoTranslationJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates a media asset category.
//
// Description:
//
// After you create a media asset category, you can call this operation to update the name of the category by specifying its ID.
//
// @param request - UpdateAssetCategoryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateAssetCategoryResponse
func (client *Client) UpdateAssetCategoryWithOptions(request *UpdateAssetCategoryRequest, runtime *dara.RuntimeOptions) (_result *UpdateAssetCategoryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CategoryId) {
		query["CategoryId"] = request.CategoryId
	}

	if !dara.IsNil(request.CategoryName) {
		query["CategoryName"] = request.CategoryName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateAssetCategory"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateAssetCategoryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a media asset category.
//
// Description:
//
// After you create a media asset category, you can call this operation to update the name of the category by specifying its ID.
//
// @param request - UpdateAssetCategoryRequest
//
// @return UpdateAssetCategoryResponse
func (client *Client) UpdateAssetCategory(request *UpdateAssetCategoryRequest) (_result *UpdateAssetCategoryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateAssetCategoryResponse{}
	_body, _err := client.UpdateAssetCategoryWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the information of an infinite canvas.
//
// Description:
//
// ## Request description
//
// This API queries media asset content understanding jobs.
//
// @param request - UpdateInfiniteCanvasRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateInfiniteCanvasResponse
func (client *Client) UpdateInfiniteCanvasWithOptions(request *UpdateInfiniteCanvasRequest, runtime *dara.RuntimeOptions) (_result *UpdateInfiniteCanvasResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CanvasId) {
		query["CanvasId"] = request.CanvasId
	}

	if !dara.IsNil(request.CoverUrl) {
		query["CoverUrl"] = request.CoverUrl
	}

	if !dara.IsNil(request.Title) {
		query["Title"] = request.Title
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateInfiniteCanvas"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateInfiniteCanvasResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the information of an infinite canvas.
//
// Description:
//
// ## Request description
//
// This API queries media asset content understanding jobs.
//
// @param request - UpdateInfiniteCanvasRequest
//
// @return UpdateInfiniteCanvasResponse
func (client *Client) UpdateInfiniteCanvas(request *UpdateInfiniteCanvasRequest) (_result *UpdateInfiniteCanvasResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateInfiniteCanvasResponse{}
	_body, _err := client.UpdateInfiniteCanvasWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates media asset information.
//
// Description:
//
// ## Request description
//
// This API queries media asset content understanding jobs.
//
// @param request - UpdateMediaRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateMediaResponse
func (client *Client) UpdateMediaWithOptions(request *UpdateMediaRequest, runtime *dara.RuntimeOptions) (_result *UpdateMediaResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppendTags) {
		query["AppendTags"] = request.AppendTags
	}

	if !dara.IsNil(request.BizConfig) {
		query["BizConfig"] = request.BizConfig
	}

	if !dara.IsNil(request.CategoryId) {
		query["CategoryId"] = request.CategoryId
	}

	if !dara.IsNil(request.CoverURL) {
		query["CoverURL"] = request.CoverURL
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.DynamicMetaData) {
		query["DynamicMetaData"] = request.DynamicMetaData
	}

	if !dara.IsNil(request.InputURL) {
		query["InputURL"] = request.InputURL
	}

	if !dara.IsNil(request.MediaId) {
		query["MediaId"] = request.MediaId
	}

	if !dara.IsNil(request.MediaTags) {
		query["MediaTags"] = request.MediaTags
	}

	if !dara.IsNil(request.Title) {
		query["Title"] = request.Title
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateMedia"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateMediaResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates media asset information.
//
// Description:
//
// ## Request description
//
// This API queries media asset content understanding jobs.
//
// @param request - UpdateMediaRequest
//
// @return UpdateMediaResponse
func (client *Client) UpdateMedia(request *UpdateMediaRequest) (_result *UpdateMediaResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateMediaResponse{}
	_body, _err := client.UpdateMediaWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the name of a project.
//
// Description:
//
// Updates the name of a project based on the ProjectId and uses Title to specify the new name. This operation only supports modifying the name and does not support modifying the description or cover image. The caller must have edit permissions for the project.
//
// @param request - UpdateProjectRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateProjectResponse
func (client *Client) UpdateProjectWithOptions(request *UpdateProjectRequest, runtime *dara.RuntimeOptions) (_result *UpdateProjectResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ProjectId) {
		query["ProjectId"] = request.ProjectId
	}

	if !dara.IsNil(request.Title) {
		query["Title"] = request.Title
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateProject"),
		Version:     dara.String("2026-07-07"),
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
// Updates the name of a project.
//
// Description:
//
// Updates the name of a project based on the ProjectId and uses Title to specify the new name. This operation only supports modifying the name and does not support modifying the description or cover image. The caller must have edit permissions for the project.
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
// Updates the material.
//
// @param request - UpdateStoryboardMaterialRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateStoryboardMaterialResponse
func (client *Client) UpdateStoryboardMaterialWithOptions(request *UpdateStoryboardMaterialRequest, runtime *dara.RuntimeOptions) (_result *UpdateStoryboardMaterialResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Materials) {
		query["Materials"] = request.Materials
	}

	if !dara.IsNil(request.StoryboardId) {
		query["StoryboardId"] = request.StoryboardId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateStoryboardMaterial"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateStoryboardMaterialResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the material.
//
// @param request - UpdateStoryboardMaterialRequest
//
// @return UpdateStoryboardMaterialResponse
func (client *Client) UpdateStoryboardMaterial(request *UpdateStoryboardMaterialRequest) (_result *UpdateStoryboardMaterialResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateStoryboardMaterialResponse{}
	_body, _err := client.UpdateStoryboardMaterialWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates a shot.
//
// @param request - UpdateStoryboardShotRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateStoryboardShotResponse
func (client *Client) UpdateStoryboardShotWithOptions(request *UpdateStoryboardShotRequest, runtime *dara.RuntimeOptions) (_result *UpdateStoryboardShotResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DurationSeconds) {
		query["DurationSeconds"] = request.DurationSeconds
	}

	if !dara.IsNil(request.ShotDesc) {
		query["ShotDesc"] = request.ShotDesc
	}

	if !dara.IsNil(request.ShotId) {
		query["ShotId"] = request.ShotId
	}

	if !dara.IsNil(request.StoryboardId) {
		query["StoryboardId"] = request.StoryboardId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateStoryboardShot"),
		Version:     dara.String("2026-07-07"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateStoryboardShotResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a shot.
//
// @param request - UpdateStoryboardShotRequest
//
// @return UpdateStoryboardShotResponse
func (client *Client) UpdateStoryboardShot(request *UpdateStoryboardShotRequest) (_result *UpdateStoryboardShotResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateStoryboardShotResponse{}
	_body, _err := client.UpdateStoryboardShotWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}
