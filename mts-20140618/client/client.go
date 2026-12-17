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
	client.ProductId = dara.String("Mts")
	gatewayClient, _err := gatewayclient.NewClient()
	if _err != nil {
		return _err
	}

	client.Spi = gatewayClient
	client.EndpointRule = dara.String("regional")
	client.EndpointMap = map[string]*string{
		"ap-northeast-2-pop":          dara.String("mts.aliyuncs.com"),
		"ap-southeast-2":              dara.String("mts.aliyuncs.com"),
		"ap-southeast-3":              dara.String("mts.aliyuncs.com"),
		"cn-beijing-finance-1":        dara.String("mts.aliyuncs.com"),
		"cn-beijing-finance-pop":      dara.String("mts.aliyuncs.com"),
		"cn-beijing-gov-1":            dara.String("mts.aliyuncs.com"),
		"cn-beijing-nu16-b01":         dara.String("mts.aliyuncs.com"),
		"cn-chengdu":                  dara.String("mts.aliyuncs.com"),
		"cn-edge-1":                   dara.String("mts.aliyuncs.com"),
		"cn-fujian":                   dara.String("mts.aliyuncs.com"),
		"cn-haidian-cm12-c01":         dara.String("mts.aliyuncs.com"),
		"cn-hangzhou-bj-b01":          dara.String("mts.aliyuncs.com"),
		"cn-hangzhou-finance":         dara.String("mts.aliyuncs.com"),
		"cn-hangzhou-internal-prod-1": dara.String("mts.aliyuncs.com"),
		"cn-hangzhou-internal-test-1": dara.String("mts.aliyuncs.com"),
		"cn-hangzhou-internal-test-2": dara.String("mts.aliyuncs.com"),
		"cn-hangzhou-internal-test-3": dara.String("mts.aliyuncs.com"),
		"cn-hangzhou-test-306":        dara.String("mts.aliyuncs.com"),
		"cn-hongkong-finance-pop":     dara.String("mts.aliyuncs.com"),
		"cn-huhehaote-nebula-1":       dara.String("mts.aliyuncs.com"),
		"cn-north-2-gov-1":            dara.String("mts.aliyuncs.com"),
		"cn-qingdao-nebula":           dara.String("mts.aliyuncs.com"),
		"cn-shanghai-et15-b01":        dara.String("mts.aliyuncs.com"),
		"cn-shanghai-et2-b01":         dara.String("mts.aliyuncs.com"),
		"cn-shanghai-finance-1":       dara.String("mts.aliyuncs.com"),
		"cn-shanghai-inner":           dara.String("mts.aliyuncs.com"),
		"cn-shanghai-internal-test-1": dara.String("mts.aliyuncs.com"),
		"cn-shenzhen-finance-1":       dara.String("mts.aliyuncs.com"),
		"cn-shenzhen-inner":           dara.String("mts.aliyuncs.com"),
		"cn-shenzhen-st4-d01":         dara.String("mts.aliyuncs.com"),
		"cn-shenzhen-su18-b01":        dara.String("mts.aliyuncs.com"),
		"cn-wuhan":                    dara.String("mts.aliyuncs.com"),
		"cn-wulanchabu":               dara.String("mts.aliyuncs.com"),
		"cn-yushanfang":               dara.String("mts.aliyuncs.com"),
		"cn-zhangbei":                 dara.String("mts.aliyuncs.com"),
		"cn-zhangbei-na61-b01":        dara.String("mts.aliyuncs.com"),
		"cn-zhangjiakou-na62-a01":     dara.String("mts.aliyuncs.com"),
		"cn-zhengzhou-nebula-1":       dara.String("mts.aliyuncs.com"),
		"eu-west-1-oxs":               dara.String("mts.aliyuncs.com"),
		"me-east-1":                   dara.String("mts.aliyuncs.com"),
		"rus-west-1-pop":              dara.String("mts.aliyuncs.com"),
		"us-east-1":                   dara.String("mts.aliyuncs.com"),
	}
	_err = client.CheckConfig(config)
	if _err != nil {
		return _err
	}
	client.Endpoint, _err = client.GetEndpoint(dara.String("mts"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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
// Activates a media workflow.
//
// Description:
//
// Activates a media workflow that is in the inactive state. When a media workflow is in the active state, you cannot modify the workflow information, such as the name, topology, and trigger mode. A newly created workflow is in the Active state by default and does not require manual activation.
//
// ## QPS limit
//
// The QPS limit for a single user is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - ActivateMediaWorkflowRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ActivateMediaWorkflowResponse
func (client *Client) ActivateMediaWorkflowWithOptions(request *ActivateMediaWorkflowRequest, runtime *dara.RuntimeOptions) (_result *ActivateMediaWorkflowResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.MediaWorkflowId) {
		query["MediaWorkflowId"] = request.MediaWorkflowId
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ActivateMediaWorkflow"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ActivateMediaWorkflowResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Activates a media workflow.
//
// Description:
//
// Activates a media workflow that is in the inactive state. When a media workflow is in the active state, you cannot modify the workflow information, such as the name, topology, and trigger mode. A newly created workflow is in the Active state by default and does not require manual activation.
//
// ## QPS limit
//
// The QPS limit for a single user is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - ActivateMediaWorkflowRequest
//
// @return ActivateMediaWorkflowResponse
func (client *Client) ActivateMediaWorkflow(request *ActivateMediaWorkflowRequest) (_result *ActivateMediaWorkflowResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ActivateMediaWorkflowResponse{}
	_body, _err := client.ActivateMediaWorkflowWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits a job to add media.
//
// Description:
//
// - If you have existing videos in OSS, you can use this operation to process them without re-uploading the videos to OSS. If a workflow is configured, OSS automatically notifies ApsaraVideo Media Processing (MPS) after a media file is uploaded to OSS. Based on the configured OSS bucket, the object automatically matches and triggers an active workflow. Therefore, you usually do not need to manually call the AddMedia operation to process files.
//
// - Media information is automatically retrieved only when an active workflow is specified to process the media file. If no workflow is specified or a workflow in another state is specified, media information is not retrieved.
//
// ## QPS limit
//
// The QPS limit for a single user for this operation is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls properly. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - AddMediaRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddMediaResponse
func (client *Client) AddMediaWithOptions(request *AddMediaRequest, runtime *dara.RuntimeOptions) (_result *AddMediaResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CateId) {
		query["CateId"] = request.CateId
	}

	if !dara.IsNil(request.CoverURL) {
		query["CoverURL"] = request.CoverURL
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.FileURL) {
		query["FileURL"] = request.FileURL
	}

	if !dara.IsNil(request.InputUnbind) {
		query["InputUnbind"] = request.InputUnbind
	}

	if !dara.IsNil(request.MediaWorkflowId) {
		query["MediaWorkflowId"] = request.MediaWorkflowId
	}

	if !dara.IsNil(request.MediaWorkflowUserData) {
		query["MediaWorkflowUserData"] = request.MediaWorkflowUserData
	}

	if !dara.IsNil(request.OverrideParams) {
		query["OverrideParams"] = request.OverrideParams
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.Tags) {
		query["Tags"] = request.Tags
	}

	if !dara.IsNil(request.Title) {
		query["Title"] = request.Title
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddMedia"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddMediaResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits a job to add media.
//
// Description:
//
// - If you have existing videos in OSS, you can use this operation to process them without re-uploading the videos to OSS. If a workflow is configured, OSS automatically notifies ApsaraVideo Media Processing (MPS) after a media file is uploaded to OSS. Based on the configured OSS bucket, the object automatically matches and triggers an active workflow. Therefore, you usually do not need to manually call the AddMedia operation to process files.
//
// - Media information is automatically retrieved only when an active workflow is specified to process the media file. If no workflow is specified or a workflow in another state is specified, media information is not retrieved.
//
// ## QPS limit
//
// The QPS limit for a single user for this operation is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls properly. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - AddMediaRequest
//
// @return AddMediaResponse
func (client *Client) AddMedia(request *AddMediaRequest) (_result *AddMediaResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddMediaResponse{}
	_body, _err := client.AddMediaWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Adds a tag to a media file.
//
// Description:
//
// You can call this operation to add only one tag. To add multiple tags at a time, you can call the [UpdateMedia](https://help.aliyun.com/document_detail/44464.html) operation.
//
// ### QPS limit
//
// You can call this operation up to 100 times per second per account. Requests that exceed this limit are dropped and you will experience service interruptions. We recommend that you take note of this limit when you call this operation. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - AddMediaTagRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddMediaTagResponse
func (client *Client) AddMediaTagWithOptions(request *AddMediaTagRequest, runtime *dara.RuntimeOptions) (_result *AddMediaTagResponse, _err error) {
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

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.Tag) {
		query["Tag"] = request.Tag
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddMediaTag"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddMediaTagResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds a tag to a media file.
//
// Description:
//
// You can call this operation to add only one tag. To add multiple tags at a time, you can call the [UpdateMedia](https://help.aliyun.com/document_detail/44464.html) operation.
//
// ### QPS limit
//
// You can call this operation up to 100 times per second per account. Requests that exceed this limit are dropped and you will experience service interruptions. We recommend that you take note of this limit when you call this operation. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - AddMediaTagRequest
//
// @return AddMediaTagResponse
func (client *Client) AddMediaTag(request *AddMediaTagRequest) (_result *AddMediaTagResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddMediaTagResponse{}
	_body, _err := client.AddMediaTagWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a media workflow.
//
// Description:
//
// - This operation defines the topology (DAG), activities, and dependencies of a media workflow. For more information about activities, see [Introduction to media workflow activities](https://help.aliyun.com/document_detail/68494.html). Workflows created by using this operation can be viewed and called in the ApsaraVideo Media Processing console.
//
// - ApsaraVideo Media Processing media workflows can only be automatically triggered by prefixes (file paths). They cannot be triggered by file name extensions. For detailed trigger rules, see [File trigger matching rules for media workflows](https://help.aliyun.com/document_detail/68574.html).
//
// ## QPS limit
//
// The QPS limit for a single user is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Call the API operation at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - AddMediaWorkflowRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddMediaWorkflowResponse
func (client *Client) AddMediaWorkflowWithOptions(request *AddMediaWorkflowRequest, runtime *dara.RuntimeOptions) (_result *AddMediaWorkflowResponse, _err error) {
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

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.Topology) {
		query["Topology"] = request.Topology
	}

	if !dara.IsNil(request.TriggerMode) {
		query["TriggerMode"] = request.TriggerMode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddMediaWorkflow"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddMediaWorkflowResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a media workflow.
//
// Description:
//
// - This operation defines the topology (DAG), activities, and dependencies of a media workflow. For more information about activities, see [Introduction to media workflow activities](https://help.aliyun.com/document_detail/68494.html). Workflows created by using this operation can be viewed and called in the ApsaraVideo Media Processing console.
//
// - ApsaraVideo Media Processing media workflows can only be automatically triggered by prefixes (file paths). They cannot be triggered by file name extensions. For detailed trigger rules, see [File trigger matching rules for media workflows](https://help.aliyun.com/document_detail/68574.html).
//
// ## QPS limit
//
// The QPS limit for a single user is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Call the API operation at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - AddMediaWorkflowRequest
//
// @return AddMediaWorkflowResponse
func (client *Client) AddMediaWorkflow(request *AddMediaWorkflowRequest) (_result *AddMediaWorkflowResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddMediaWorkflowResponse{}
	_body, _err := client.AddMediaWorkflowWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an MPS queue.
//
// @param request - AddPipelineRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddPipelineResponse
func (client *Client) AddPipelineWithOptions(request *AddPipelineRequest, runtime *dara.RuntimeOptions) (_result *AddPipelineResponse, _err error) {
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

	if !dara.IsNil(request.NotifyConfig) {
		query["NotifyConfig"] = request.NotifyConfig
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.Role) {
		query["Role"] = request.Role
	}

	if !dara.IsNil(request.Speed) {
		query["Speed"] = request.Speed
	}

	if !dara.IsNil(request.SpeedLevel) {
		query["SpeedLevel"] = request.SpeedLevel
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddPipeline"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddPipelineResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an MPS queue.
//
// @param request - AddPipelineRequest
//
// @return AddPipelineResponse
func (client *Client) AddPipeline(request *AddPipelineRequest) (_result *AddPipelineResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddPipelineResponse{}
	_body, _err := client.AddPipelineWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Adds an analysis template for a smart tagging job.
//
// Description:
//
// The template added by this operation specifies the analysis algorithms used in a smart tagging job. You can combine different parameters based on your actual business requirements.
//
// ## QPS limit
//
// The QPS limit for a single user is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - AddSmarttagTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddSmarttagTemplateResponse
func (client *Client) AddSmarttagTemplateWithOptions(request *AddSmarttagTemplateRequest, runtime *dara.RuntimeOptions) (_result *AddSmarttagTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AnalyseTypes) {
		query["AnalyseTypes"] = request.AnalyseTypes
	}

	if !dara.IsNil(request.FaceCategoryIds) {
		query["FaceCategoryIds"] = request.FaceCategoryIds
	}

	if !dara.IsNil(request.FaceCustomParamsConfig) {
		query["FaceCustomParamsConfig"] = request.FaceCustomParamsConfig
	}

	if !dara.IsNil(request.Industry) {
		query["Industry"] = request.Industry
	}

	if !dara.IsNil(request.IsDefault) {
		query["IsDefault"] = request.IsDefault
	}

	if !dara.IsNil(request.KeywordConfig) {
		query["KeywordConfig"] = request.KeywordConfig
	}

	if !dara.IsNil(request.KnowledgeConfig) {
		query["KnowledgeConfig"] = request.KnowledgeConfig
	}

	if !dara.IsNil(request.LabelCustomCategoryIds) {
		query["LabelCustomCategoryIds"] = request.LabelCustomCategoryIds
	}

	if !dara.IsNil(request.LabelCustomParamsConfig) {
		query["LabelCustomParamsConfig"] = request.LabelCustomParamsConfig
	}

	if !dara.IsNil(request.LabelType) {
		query["LabelType"] = request.LabelType
	}

	if !dara.IsNil(request.LabelVersion) {
		query["LabelVersion"] = request.LabelVersion
	}

	if !dara.IsNil(request.LandmarkGroupIds) {
		query["LandmarkGroupIds"] = request.LandmarkGroupIds
	}

	if !dara.IsNil(request.ObjectGroupIds) {
		query["ObjectGroupIds"] = request.ObjectGroupIds
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.Scene) {
		query["Scene"] = request.Scene
	}

	if !dara.IsNil(request.TemplateConfig) {
		query["TemplateConfig"] = request.TemplateConfig
	}

	if !dara.IsNil(request.TemplateName) {
		query["TemplateName"] = request.TemplateName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddSmarttagTemplate"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddSmarttagTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds an analysis template for a smart tagging job.
//
// Description:
//
// The template added by this operation specifies the analysis algorithms used in a smart tagging job. You can combine different parameters based on your actual business requirements.
//
// ## QPS limit
//
// The QPS limit for a single user is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - AddSmarttagTemplateRequest
//
// @return AddSmarttagTemplateResponse
func (client *Client) AddSmarttagTemplate(request *AddSmarttagTemplateRequest) (_result *AddSmarttagTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddSmarttagTemplateResponse{}
	_body, _err := client.AddSmarttagTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a custom template that includes container information, video stream settings, and audio stream settings.
//
// Description:
//
// The request parameters of this operation include container information, video stream settings, and audio stream settings. If you do not configure a specific part, the corresponding information is not included in the output stream transcoded by using the template.
//
// ## QPS limit
//
// The QPS limit for a single user is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - AddTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddTemplateResponse
func (client *Client) AddTemplateWithOptions(request *AddTemplateRequest, runtime *dara.RuntimeOptions) (_result *AddTemplateResponse, _err error) {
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

	if !dara.IsNil(request.Container) {
		query["Container"] = request.Container
	}

	if !dara.IsNil(request.MuxConfig) {
		query["MuxConfig"] = request.MuxConfig
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.TransConfig) {
		query["TransConfig"] = request.TransConfig
	}

	if !dara.IsNil(request.Video) {
		query["Video"] = request.Video
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddTemplate"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a custom template that includes container information, video stream settings, and audio stream settings.
//
// Description:
//
// The request parameters of this operation include container information, video stream settings, and audio stream settings. If you do not configure a specific part, the corresponding information is not included in the output stream transcoded by using the template.
//
// ## QPS limit
//
// The QPS limit for a single user is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - AddTemplateRequest
//
// @return AddTemplateResponse
func (client *Client) AddTemplate(request *AddTemplateRequest) (_result *AddTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddTemplateResponse{}
	_body, _err := client.AddTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a watermark template.
//
// Description:
//
// After you create a watermark template by calling this operation, you can specify the watermark template and watermark asset when you [submit a transcoding job](https://help.aliyun.com/document_detail/29226.html). This allows you to add watermark information to the output video.
//
// ### QPS limit
//
// You can call this operation up to 100 times per second per account. Requests that exceed this limit are dropped and you will experience service interruptions. We recommend that you take note of this limit when you call this operation. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - AddWaterMarkTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddWaterMarkTemplateResponse
func (client *Client) AddWaterMarkTemplateWithOptions(request *AddWaterMarkTemplateRequest, runtime *dara.RuntimeOptions) (_result *AddWaterMarkTemplateResponse, _err error) {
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

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddWaterMarkTemplate"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddWaterMarkTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a watermark template.
//
// Description:
//
// After you create a watermark template by calling this operation, you can specify the watermark template and watermark asset when you [submit a transcoding job](https://help.aliyun.com/document_detail/29226.html). This allows you to add watermark information to the output video.
//
// ### QPS limit
//
// You can call this operation up to 100 times per second per account. Requests that exceed this limit are dropped and you will experience service interruptions. We recommend that you take note of this limit when you call this operation. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - AddWaterMarkTemplateRequest
//
// @return AddWaterMarkTemplateResponse
func (client *Client) AddWaterMarkTemplate(request *AddWaterMarkTemplateRequest) (_result *AddWaterMarkTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddWaterMarkTemplateResponse{}
	_body, _err := client.AddWaterMarkTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Binds an input media bucket.
//
// Description:
//
// Before you call this operation to bind an input media bucket, you must create a media bucket. For more information, see [Add media buckets](https://help.aliyun.com/document_detail/42430.html).
//
// ### QPS limit
//
// You can call this operation up to 100 times per second per account. Requests that exceed this limit are dropped and you will experience service interruptions. We recommend that you take note of this limit when you call this operation. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - BindInputBucketRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BindInputBucketResponse
func (client *Client) BindInputBucketWithOptions(request *BindInputBucketRequest, runtime *dara.RuntimeOptions) (_result *BindInputBucketResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Bucket) {
		query["Bucket"] = request.Bucket
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.Referer) {
		query["Referer"] = request.Referer
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("BindInputBucket"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &BindInputBucketResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Binds an input media bucket.
//
// Description:
//
// Before you call this operation to bind an input media bucket, you must create a media bucket. For more information, see [Add media buckets](https://help.aliyun.com/document_detail/42430.html).
//
// ### QPS limit
//
// You can call this operation up to 100 times per second per account. Requests that exceed this limit are dropped and you will experience service interruptions. We recommend that you take note of this limit when you call this operation. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - BindInputBucketRequest
//
// @return BindInputBucketResponse
func (client *Client) BindInputBucket(request *BindInputBucketRequest) (_result *BindInputBucketResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &BindInputBucketResponse{}
	_body, _err := client.BindInputBucketWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Binds an output media bucket. Media buckets are Object Storage Service (OSS) buckets that are used by ApsaraVideo Media Processing (MPS) to store media resources. After you bind an OSS bucket to MPS as an input media bucket or output media bucket, MPS has the permissions to listen to the messages of the bucket, which indicate that files are uploaded to the bucket. This way, MPS can trigger workflows and return files that are processed. You can all this operation to bind an output media bucket to the media library.
//
// Description:
//
// Before you call this operation to bind an output media bucket to the media library, you must create a media bucket. For more information, see [Add media buckets](https://help.aliyun.com/document_detail/42430.html).
//
// ### QPS limit
//
// You can call this operation up to 100 times per second per account. Requests that exceed this limit are dropped and you will experience service interruptions. We recommend that you take note of this limit when you call this operation. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - BindOutputBucketRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BindOutputBucketResponse
func (client *Client) BindOutputBucketWithOptions(request *BindOutputBucketRequest, runtime *dara.RuntimeOptions) (_result *BindOutputBucketResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Bucket) {
		query["Bucket"] = request.Bucket
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("BindOutputBucket"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &BindOutputBucketResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Binds an output media bucket. Media buckets are Object Storage Service (OSS) buckets that are used by ApsaraVideo Media Processing (MPS) to store media resources. After you bind an OSS bucket to MPS as an input media bucket or output media bucket, MPS has the permissions to listen to the messages of the bucket, which indicate that files are uploaded to the bucket. This way, MPS can trigger workflows and return files that are processed. You can all this operation to bind an output media bucket to the media library.
//
// Description:
//
// Before you call this operation to bind an output media bucket to the media library, you must create a media bucket. For more information, see [Add media buckets](https://help.aliyun.com/document_detail/42430.html).
//
// ### QPS limit
//
// You can call this operation up to 100 times per second per account. Requests that exceed this limit are dropped and you will experience service interruptions. We recommend that you take note of this limit when you call this operation. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - BindOutputBucketRequest
//
// @return BindOutputBucketResponse
func (client *Client) BindOutputBucket(request *BindOutputBucketRequest) (_result *BindOutputBucketResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &BindOutputBucketResponse{}
	_body, _err := client.BindOutputBucketWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Cancels a transcoding job.
//
// Description:
//
//	  You can cancel a transcoding job only if the job is in the Submitted state.
//
//		- We recommend that you call the **UpdatePipeline*	- operation to set the status of the ApsaraVideo Media Processing (MPS) queue to Paused before you cancel a job. This suspends job scheduling in the MPS queue. After the job is canceled, you must set the status of the MPS queue back to Active so that the other jobs in the MPS queue can be scheduled.
//
// ### QPS limit
//
// You can call this operation up to 100 times per second per account. Requests that exceed this limit are dropped and you will experience service interruptions. We recommend that you take note of this limit when you call this operation. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - CancelJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CancelJobResponse
func (client *Client) CancelJobWithOptions(request *CancelJobRequest, runtime *dara.RuntimeOptions) (_result *CancelJobResponse, _err error) {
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

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CancelJob"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CancelJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Cancels a transcoding job.
//
// Description:
//
//	  You can cancel a transcoding job only if the job is in the Submitted state.
//
//		- We recommend that you call the **UpdatePipeline*	- operation to set the status of the ApsaraVideo Media Processing (MPS) queue to Paused before you cancel a job. This suspends job scheduling in the MPS queue. After the job is canceled, you must set the status of the MPS queue back to Active so that the other jobs in the MPS queue can be scheduled.
//
// ### QPS limit
//
// You can call this operation up to 100 times per second per account. Requests that exceed this limit are dropped and you will experience service interruptions. We recommend that you take note of this limit when you call this operation. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - CancelJobRequest
//
// @return CancelJobResponse
func (client *Client) CancelJob(request *CancelJobRequest) (_result *CancelJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CancelJobResponse{}
	_body, _err := client.CancelJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a custom entity in the specified custom library.
//
// Description:
//
// This operation is currently supported in the China (Beijing), China (Shanghai), and China (Hangzhou) regions. Other regions are not supported.
//
// ## QPS limit
//
// The QPS limit per user for this operation is 50 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - CreateCustomEntityRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateCustomEntityResponse
func (client *Client) CreateCustomEntityWithOptions(request *CreateCustomEntityRequest, runtime *dara.RuntimeOptions) (_result *CreateCustomEntityResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Algorithm) {
		query["Algorithm"] = request.Algorithm
	}

	if !dara.IsNil(request.CustomEntityInfo) {
		query["CustomEntityInfo"] = request.CustomEntityInfo
	}

	if !dara.IsNil(request.CustomEntityName) {
		query["CustomEntityName"] = request.CustomEntityName
	}

	if !dara.IsNil(request.CustomGroupId) {
		query["CustomGroupId"] = request.CustomGroupId
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateCustomEntity"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateCustomEntityResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a custom entity in the specified custom library.
//
// Description:
//
// This operation is currently supported in the China (Beijing), China (Shanghai), and China (Hangzhou) regions. Other regions are not supported.
//
// ## QPS limit
//
// The QPS limit per user for this operation is 50 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - CreateCustomEntityRequest
//
// @return CreateCustomEntityResponse
func (client *Client) CreateCustomEntity(request *CreateCustomEntityRequest) (_result *CreateCustomEntityResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateCustomEntityResponse{}
	_body, _err := client.CreateCustomEntityWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a custom library.
//
// Description:
//
// - This operation is currently supported only in the China (Beijing), China (Shanghai), and China (Hangzhou) regions.
//
// - To use self-registered objects or landmarks (taking objects as an example): create a custom object library and a custom object entity. After creation, register images for the custom object entity. After registration, create Template A that includes the self-registered object library, submit an analysis job by using Template A, and then query the results.
//
// ## QPS limits
//
// The QPS limit for a single user is 50 calls per second. If the limit is exceeded, API calls are throttled, which may affect your services. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - CreateCustomGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateCustomGroupResponse
func (client *Client) CreateCustomGroupWithOptions(request *CreateCustomGroupRequest, runtime *dara.RuntimeOptions) (_result *CreateCustomGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Algorithm) {
		query["Algorithm"] = request.Algorithm
	}

	if !dara.IsNil(request.CustomGroupDescription) {
		query["CustomGroupDescription"] = request.CustomGroupDescription
	}

	if !dara.IsNil(request.CustomGroupName) {
		query["CustomGroupName"] = request.CustomGroupName
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateCustomGroup"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateCustomGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a custom library.
//
// Description:
//
// - This operation is currently supported only in the China (Beijing), China (Shanghai), and China (Hangzhou) regions.
//
// - To use self-registered objects or landmarks (taking objects as an example): create a custom object library and a custom object entity. After creation, register images for the custom object entity. After registration, create Template A that includes the self-registered object library, submit an analysis job by using Template A, and then query the results.
//
// ## QPS limits
//
// The QPS limit for a single user is 50 calls per second. If the limit is exceeded, API calls are throttled, which may affect your services. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - CreateCustomGroupRequest
//
// @return CreateCustomGroupResponse
func (client *Client) CreateCustomGroup(request *CreateCustomGroupRequest) (_result *CreateCustomGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateCustomGroupResponse{}
	_body, _err := client.CreateCustomGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits a job to create a DNA library.
//
// Description:
//
// - This operation creates video, audio, image, and text DNA libraries.
//
// - Text DNA-related operations are currently supported only in the China (Shanghai) region.
//
// - By default, each user can create up to 5 fingerprint libraries. To increase the quota, submit a ticket. You can call the SubmitFpDBDeleteJob operation to delete unused fingerprint libraries.
//
// ## QPS limit
//
// The QPS limit for this operation is 100 requests per second per user. If the limit is exceeded, API calls are throttled, which may affect your services. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - CreateFpShotDBRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateFpShotDBResponse
func (client *Client) CreateFpShotDBWithOptions(request *CreateFpShotDBRequest, runtime *dara.RuntimeOptions) (_result *CreateFpShotDBResponse, _err error) {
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

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.ModelId) {
		query["ModelId"] = request.ModelId
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateFpShotDB"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateFpShotDBResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits a job to create a DNA library.
//
// Description:
//
// - This operation creates video, audio, image, and text DNA libraries.
//
// - Text DNA-related operations are currently supported only in the China (Shanghai) region.
//
// - By default, each user can create up to 5 fingerprint libraries. To increase the quota, submit a ticket. You can call the SubmitFpDBDeleteJob operation to delete unused fingerprint libraries.
//
// ## QPS limit
//
// The QPS limit for this operation is 100 requests per second per user. If the limit is exceeded, API calls are throttled, which may affect your services. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - CreateFpShotDBRequest
//
// @return CreateFpShotDBResponse
func (client *Client) CreateFpShotDB(request *CreateFpShotDBRequest) (_result *CreateFpShotDBResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateFpShotDBResponse{}
	_body, _err := client.CreateFpShotDBWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deactivates a media workflow.
//
// Description:
//
// - You can modify the information about a media workflow when it is deactivated.
//
// - After a media workflow is deleted or deactivated, it becomes unavailable. If you upload a file to the bucket path specified for the workflow, the workflow is not automatically triggered.
//
// <props="china">
//
//	Notice: Deleting or deactivating a media workflow does not affect submitted jobs. If you delete or deactivate a workflow after submitting a job, the job that is already queued for processing cannot be canceled. The job will be executed as usual and you will be charged for it.
//
// ## QPS limits
//
// The Queries Per Second (QPS) limit per user for this API operation is 100. If the number of calls per second exceeds the limit, throttling is triggered, which may affect your business. Call this API operation at a reasonable frequency. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - DeactivateMediaWorkflowRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeactivateMediaWorkflowResponse
func (client *Client) DeactivateMediaWorkflowWithOptions(request *DeactivateMediaWorkflowRequest, runtime *dara.RuntimeOptions) (_result *DeactivateMediaWorkflowResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.MediaWorkflowId) {
		query["MediaWorkflowId"] = request.MediaWorkflowId
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeactivateMediaWorkflow"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeactivateMediaWorkflowResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deactivates a media workflow.
//
// Description:
//
// - You can modify the information about a media workflow when it is deactivated.
//
// - After a media workflow is deleted or deactivated, it becomes unavailable. If you upload a file to the bucket path specified for the workflow, the workflow is not automatically triggered.
//
// <props="china">
//
//	Notice: Deleting or deactivating a media workflow does not affect submitted jobs. If you delete or deactivate a workflow after submitting a job, the job that is already queued for processing cannot be canceled. The job will be executed as usual and you will be charged for it.
//
// ## QPS limits
//
// The Queries Per Second (QPS) limit per user for this API operation is 100. If the number of calls per second exceeds the limit, throttling is triggered, which may affect your business. Call this API operation at a reasonable frequency. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - DeactivateMediaWorkflowRequest
//
// @return DeactivateMediaWorkflowResponse
func (client *Client) DeactivateMediaWorkflow(request *DeactivateMediaWorkflowRequest) (_result *DeactivateMediaWorkflowResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeactivateMediaWorkflowResponse{}
	_body, _err := client.DeactivateMediaWorkflowWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a custom library entity.
//
// Description:
//
// This operation is currently supported in the China (Beijing), China (Shanghai), and China (Hangzhou) regions. Other regions are not supported.
//
// ## QPS limits
//
// The QPS limit per user for this operation is 50 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - DeleteCustomEntityRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteCustomEntityResponse
func (client *Client) DeleteCustomEntityWithOptions(request *DeleteCustomEntityRequest, runtime *dara.RuntimeOptions) (_result *DeleteCustomEntityResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Algorithm) {
		query["Algorithm"] = request.Algorithm
	}

	if !dara.IsNil(request.CustomEntityId) {
		query["CustomEntityId"] = request.CustomEntityId
	}

	if !dara.IsNil(request.CustomGroupId) {
		query["CustomGroupId"] = request.CustomGroupId
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteCustomEntity"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteCustomEntityResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a custom library entity.
//
// Description:
//
// This operation is currently supported in the China (Beijing), China (Shanghai), and China (Hangzhou) regions. Other regions are not supported.
//
// ## QPS limits
//
// The QPS limit per user for this operation is 50 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - DeleteCustomEntityRequest
//
// @return DeleteCustomEntityResponse
func (client *Client) DeleteCustomEntity(request *DeleteCustomEntityRequest) (_result *DeleteCustomEntityResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteCustomEntityResponse{}
	_body, _err := client.DeleteCustomEntityWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a custom library.
//
// Description:
//
// This operation is currently supported only in the China (Beijing), China (Shanghai), and China (Hangzhou) regions. Other regions are not supported.
//
// ## QPS limit
//
// The QPS limit for a single user is 50 calls per second. If the limit is exceeded, API calls are throttled, which may affect your services. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - DeleteCustomGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteCustomGroupResponse
func (client *Client) DeleteCustomGroupWithOptions(request *DeleteCustomGroupRequest, runtime *dara.RuntimeOptions) (_result *DeleteCustomGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Algorithm) {
		query["Algorithm"] = request.Algorithm
	}

	if !dara.IsNil(request.CustomGroupId) {
		query["CustomGroupId"] = request.CustomGroupId
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteCustomGroup"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteCustomGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a custom library.
//
// Description:
//
// This operation is currently supported only in the China (Beijing), China (Shanghai), and China (Hangzhou) regions. Other regions are not supported.
//
// ## QPS limit
//
// The QPS limit for a single user is 50 calls per second. If the limit is exceeded, API calls are throttled, which may affect your services. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - DeleteCustomGroupRequest
//
// @return DeleteCustomGroupResponse
func (client *Client) DeleteCustomGroup(request *DeleteCustomGroupRequest) (_result *DeleteCustomGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteCustomGroupResponse{}
	_body, _err := client.DeleteCustomGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes custom entity photos.
//
// Description:
//
// This operation is currently supported only in the China (Beijing), China (Shanghai), and China (Hangzhou) regions.
//
// ## QPS limit
//
// The QPS limit per user for this operation is 50 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - DeleteCustomViewRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteCustomViewResponse
func (client *Client) DeleteCustomViewWithOptions(request *DeleteCustomViewRequest, runtime *dara.RuntimeOptions) (_result *DeleteCustomViewResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Algorithm) {
		query["Algorithm"] = request.Algorithm
	}

	if !dara.IsNil(request.CustomEntityId) {
		query["CustomEntityId"] = request.CustomEntityId
	}

	if !dara.IsNil(request.CustomGroupId) {
		query["CustomGroupId"] = request.CustomGroupId
	}

	if !dara.IsNil(request.CustomViewId) {
		query["CustomViewId"] = request.CustomViewId
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteCustomView"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteCustomViewResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes custom entity photos.
//
// Description:
//
// This operation is currently supported only in the China (Beijing), China (Shanghai), and China (Hangzhou) regions.
//
// ## QPS limit
//
// The QPS limit per user for this operation is 50 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - DeleteCustomViewRequest
//
// @return DeleteCustomViewResponse
func (client *Client) DeleteCustomView(request *DeleteCustomViewRequest) (_result *DeleteCustomViewResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteCustomViewResponse{}
	_body, _err := client.DeleteCustomViewWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes media files from ApsaraVideo Media Processing (MPS).
//
// Description:
//
// This operation allows you to logically delete a media file. The media file can no longer be processed, but the corresponding objects in the input and output Object Storage Service (OSS) buckets are retained.
//
// ### QPS limit
//
// You can call this operation up to 100 times per second per account. Requests that exceed this limit are dropped and you will experience service interruptions. We recommend that you take note of this limit when you call this operation. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - DeleteMediaRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteMediaResponse
func (client *Client) DeleteMediaWithOptions(request *DeleteMediaRequest, runtime *dara.RuntimeOptions) (_result *DeleteMediaResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.MediaIds) {
		query["MediaIds"] = request.MediaIds
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteMedia"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteMediaResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes media files from ApsaraVideo Media Processing (MPS).
//
// Description:
//
// This operation allows you to logically delete a media file. The media file can no longer be processed, but the corresponding objects in the input and output Object Storage Service (OSS) buckets are retained.
//
// ### QPS limit
//
// You can call this operation up to 100 times per second per account. Requests that exceed this limit are dropped and you will experience service interruptions. We recommend that you take note of this limit when you call this operation. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - DeleteMediaRequest
//
// @return DeleteMediaResponse
func (client *Client) DeleteMedia(request *DeleteMediaRequest) (_result *DeleteMediaResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteMediaResponse{}
	_body, _err := client.DeleteMediaWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Removes a tag for a media file.
//
// Description:
//
// You can call this operation to remove only one tag at a time.
//
// ### QPS limit
//
// You can call this operation up to 100 times per second per account. Requests that exceed this limit are dropped and you will experience service interruptions. We recommend that you take note of this limit when you call this operation. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - DeleteMediaTagRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteMediaTagResponse
func (client *Client) DeleteMediaTagWithOptions(request *DeleteMediaTagRequest, runtime *dara.RuntimeOptions) (_result *DeleteMediaTagResponse, _err error) {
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

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.Tag) {
		query["Tag"] = request.Tag
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteMediaTag"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteMediaTagResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Removes a tag for a media file.
//
// Description:
//
// You can call this operation to remove only one tag at a time.
//
// ### QPS limit
//
// You can call this operation up to 100 times per second per account. Requests that exceed this limit are dropped and you will experience service interruptions. We recommend that you take note of this limit when you call this operation. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - DeleteMediaTagRequest
//
// @return DeleteMediaTagResponse
func (client *Client) DeleteMediaTag(request *DeleteMediaTagRequest) (_result *DeleteMediaTagResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteMediaTagResponse{}
	_body, _err := client.DeleteMediaTagWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a media workflow.
//
// Description:
//
// After a workflow is deleted or disabled, it becomes unavailable. In this case, if you upload a file to the bucket path specified by the workflow, the workflow is not automatically triggered.
//
// <props="china">
//
//	Notice: Deleting or disabling a workflow does not affect submitted jobs. If you delete or disable a workflow after submitting a job, jobs that have entered the processing queue cannot be canceled. They are executed normally and you are charged accordingly.
//
// ## QPS limit
//
// The QPS limit for a single user calling this API operation is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - DeleteMediaWorkflowRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteMediaWorkflowResponse
func (client *Client) DeleteMediaWorkflowWithOptions(request *DeleteMediaWorkflowRequest, runtime *dara.RuntimeOptions) (_result *DeleteMediaWorkflowResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.MediaWorkflowId) {
		query["MediaWorkflowId"] = request.MediaWorkflowId
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteMediaWorkflow"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteMediaWorkflowResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a media workflow.
//
// Description:
//
// After a workflow is deleted or disabled, it becomes unavailable. In this case, if you upload a file to the bucket path specified by the workflow, the workflow is not automatically triggered.
//
// <props="china">
//
//	Notice: Deleting or disabling a workflow does not affect submitted jobs. If you delete or disable a workflow after submitting a job, jobs that have entered the processing queue cannot be canceled. They are executed normally and you are charged accordingly.
//
// ## QPS limit
//
// The QPS limit for a single user calling this API operation is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - DeleteMediaWorkflowRequest
//
// @return DeleteMediaWorkflowResponse
func (client *Client) DeleteMediaWorkflow(request *DeleteMediaWorkflowRequest) (_result *DeleteMediaWorkflowResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteMediaWorkflowResponse{}
	_body, _err := client.DeleteMediaWorkflowWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an ApsaraVideo Media Processing (MPS) queue.
//
// Description:
//
// You can call this operation to delete only one MPS queue at a time.
//
// ### QPS limit
//
// You can call this operation up to 100 times per second per account. Requests that exceed this limit are dropped and you will experience service interruptions. We recommend that you take note of this limit when you call this operation. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - DeletePipelineRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeletePipelineResponse
func (client *Client) DeletePipelineWithOptions(request *DeletePipelineRequest, runtime *dara.RuntimeOptions) (_result *DeletePipelineResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PipelineId) {
		query["PipelineId"] = request.PipelineId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeletePipeline"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeletePipelineResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an ApsaraVideo Media Processing (MPS) queue.
//
// Description:
//
// You can call this operation to delete only one MPS queue at a time.
//
// ### QPS limit
//
// You can call this operation up to 100 times per second per account. Requests that exceed this limit are dropped and you will experience service interruptions. We recommend that you take note of this limit when you call this operation. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - DeletePipelineRequest
//
// @return DeletePipelineResponse
func (client *Client) DeletePipeline(request *DeletePipelineRequest) (_result *DeletePipelineResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeletePipelineResponse{}
	_body, _err := client.DeletePipelineWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an analysis template for an intelligent tag job.
//
// Description:
//
// You can delete only one template at a time by calling this operation.
//
// ## QPS limits
//
// The QPS limit per user is 100 calls per second. If this limit is exceeded, API calls are throttled, which may affect your services. Call this operation at a reasonable frequency. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - DeleteSmarttagTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteSmarttagTemplateResponse
func (client *Client) DeleteSmarttagTemplateWithOptions(request *DeleteSmarttagTemplateRequest, runtime *dara.RuntimeOptions) (_result *DeleteSmarttagTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteSmarttagTemplate"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteSmarttagTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an analysis template for an intelligent tag job.
//
// Description:
//
// You can delete only one template at a time by calling this operation.
//
// ## QPS limits
//
// The QPS limit per user is 100 calls per second. If this limit is exceeded, API calls are throttled, which may affect your services. Call this operation at a reasonable frequency. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - DeleteSmarttagTemplateRequest
//
// @return DeleteSmarttagTemplateResponse
func (client *Client) DeleteSmarttagTemplate(request *DeleteSmarttagTemplateRequest) (_result *DeleteSmarttagTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteSmarttagTemplateResponse{}
	_body, _err := client.DeleteSmarttagTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a custom transcoding template.
//
// Description:
//
// A custom transcoding template cannot be deleted if it is being used by a job that has been submitted.
//
// ### QPS limit
//
// You can call this operation up to 100 times per second per account. Requests that exceed this limit are dropped and you will experience service interruptions. We recommend that you take note of this limit when you call this operation. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - DeleteTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteTemplateResponse
func (client *Client) DeleteTemplateWithOptions(request *DeleteTemplateRequest, runtime *dara.RuntimeOptions) (_result *DeleteTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteTemplate"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a custom transcoding template.
//
// Description:
//
// A custom transcoding template cannot be deleted if it is being used by a job that has been submitted.
//
// ### QPS limit
//
// You can call this operation up to 100 times per second per account. Requests that exceed this limit are dropped and you will experience service interruptions. We recommend that you take note of this limit when you call this operation. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - DeleteTemplateRequest
//
// @return DeleteTemplateResponse
func (client *Client) DeleteTemplate(request *DeleteTemplateRequest) (_result *DeleteTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteTemplateResponse{}
	_body, _err := client.DeleteTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a watermark template.
//
// Description:
//
// A watermark template cannot be deleted if it is being used by a submitted job.
//
// ### QPS limit
//
// You can call this operation up to 100 times per second per account. Requests that exceed this limit are dropped and you will experience service interruptions. We recommend that you take note of this limit when you call this operation. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - DeleteWaterMarkTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteWaterMarkTemplateResponse
func (client *Client) DeleteWaterMarkTemplateWithOptions(request *DeleteWaterMarkTemplateRequest, runtime *dara.RuntimeOptions) (_result *DeleteWaterMarkTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.WaterMarkTemplateId) {
		query["WaterMarkTemplateId"] = request.WaterMarkTemplateId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteWaterMarkTemplate"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteWaterMarkTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a watermark template.
//
// Description:
//
// A watermark template cannot be deleted if it is being used by a submitted job.
//
// ### QPS limit
//
// You can call this operation up to 100 times per second per account. Requests that exceed this limit are dropped and you will experience service interruptions. We recommend that you take note of this limit when you call this operation. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - DeleteWaterMarkTemplateRequest
//
// @return DeleteWaterMarkTemplateResponse
func (client *Client) DeleteWaterMarkTemplate(request *DeleteWaterMarkTemplateRequest) (_result *DeleteWaterMarkTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteWaterMarkTemplateResponse{}
	_body, _err := client.DeleteWaterMarkTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Moderates image and text content and synchronously returns the moderation results.
//
// Description:
//
// - The moderation results are synchronously returned after the moderation is completed.
//
// - The image and text moderation feature is currently available in the China (Beijing), China (Shanghai), and Singapore regions. Other regions are not supported.
//
// ## QPS limits
//
// The QPS limit per user is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable frequency. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - ImAuditRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ImAuditResponse
func (client *Client) ImAuditWithOptions(request *ImAuditRequest, runtime *dara.RuntimeOptions) (_result *ImAuditResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BizType) {
		query["BizType"] = request.BizType
	}

	if !dara.IsNil(request.Contents) {
		query["Contents"] = request.Contents
	}

	if !dara.IsNil(request.Images) {
		query["Images"] = request.Images
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.Scenes) {
		query["Scenes"] = request.Scenes
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ImAudit"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ImAuditResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Moderates image and text content and synchronously returns the moderation results.
//
// Description:
//
// - The moderation results are synchronously returned after the moderation is completed.
//
// - The image and text moderation feature is currently available in the China (Beijing), China (Shanghai), and Singapore regions. Other regions are not supported.
//
// ## QPS limits
//
// The QPS limit per user is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable frequency. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - ImAuditRequest
//
// @return ImAuditResponse
func (client *Client) ImAudit(request *ImAuditRequest) (_result *ImAuditResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ImAuditResponse{}
	_body, _err := client.ImAuditWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits a text library import job.
//
// Description:
//
// - This operation imports text in batches into a text DNA library by extracting and saving text features.
//
// - Text DNA features are currently supported only in the China (Shanghai) region.
//
// ## QPS limits
//
// The QPS limit per user for this operation is 100 calls per second. If this limit is exceeded, API calls are throttled, which may affect your services. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - ImportFpShotJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ImportFpShotJobResponse
func (client *Client) ImportFpShotJobWithOptions(request *ImportFpShotJobRequest, runtime *dara.RuntimeOptions) (_result *ImportFpShotJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FpDBId) {
		query["FpDBId"] = request.FpDBId
	}

	if !dara.IsNil(request.FpImportConfig) {
		query["FpImportConfig"] = request.FpImportConfig
	}

	if !dara.IsNil(request.Input) {
		query["Input"] = request.Input
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PipelineId) {
		query["PipelineId"] = request.PipelineId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ImportFpShotJob"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ImportFpShotJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits a text library import job.
//
// Description:
//
// - This operation imports text in batches into a text DNA library by extracting and saving text features.
//
// - Text DNA features are currently supported only in the China (Shanghai) region.
//
// ## QPS limits
//
// The QPS limit per user for this operation is 100 calls per second. If this limit is exceeded, API calls are throttled, which may affect your services. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - ImportFpShotJobRequest
//
// @return ImportFpShotJobResponse
func (client *Client) ImportFpShotJob(request *ImportFpShotJobRequest) (_result *ImportFpShotJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ImportFpShotJobResponse{}
	_body, _err := client.ImportFpShotJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries all media buckets bound to the media library.
//
// Description:
//
// A maximum of 100 media buckets can be returned.
//
// ### QPS limit
//
// You can call this operation up to 10 times per second per account. Requests that exceed this limit are dropped and you will experience service interruptions. We recommend that you take note of this limit when you call this operation. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - ListAllMediaBucketRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAllMediaBucketResponse
func (client *Client) ListAllMediaBucketWithOptions(request *ListAllMediaBucketRequest, runtime *dara.RuntimeOptions) (_result *ListAllMediaBucketResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.MaximumPageSize) {
		query["MaximumPageSize"] = request.MaximumPageSize
	}

	if !dara.IsNil(request.NextPageToken) {
		query["NextPageToken"] = request.NextPageToken
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAllMediaBucket"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAllMediaBucketResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries all media buckets bound to the media library.
//
// Description:
//
// A maximum of 100 media buckets can be returned.
//
// ### QPS limit
//
// You can call this operation up to 10 times per second per account. Requests that exceed this limit are dropped and you will experience service interruptions. We recommend that you take note of this limit when you call this operation. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - ListAllMediaBucketRequest
//
// @return ListAllMediaBucketResponse
func (client *Client) ListAllMediaBucket(request *ListAllMediaBucketRequest) (_result *ListAllMediaBucketResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListAllMediaBucketResponse{}
	_body, _err := client.ListAllMediaBucketWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of entities in a custom library.
//
// Description:
//
// This API operation is currently available only in the China (Beijing), China (Shanghai), and China (Hangzhou) regions.
//
// ## QPS limits
//
// The QPS limit per user for this API operation is 50 queries per second. If the limit is exceeded, API calls are throttled, which may affect your services. Call the API operation at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - ListCustomEntitiesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListCustomEntitiesResponse
func (client *Client) ListCustomEntitiesWithOptions(request *ListCustomEntitiesRequest, runtime *dara.RuntimeOptions) (_result *ListCustomEntitiesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Algorithm) {
		query["Algorithm"] = request.Algorithm
	}

	if !dara.IsNil(request.CustomGroupId) {
		query["CustomGroupId"] = request.CustomGroupId
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListCustomEntities"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListCustomEntitiesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of entities in a custom library.
//
// Description:
//
// This API operation is currently available only in the China (Beijing), China (Shanghai), and China (Hangzhou) regions.
//
// ## QPS limits
//
// The QPS limit per user for this API operation is 50 queries per second. If the limit is exceeded, API calls are throttled, which may affect your services. Call the API operation at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - ListCustomEntitiesRequest
//
// @return ListCustomEntitiesResponse
func (client *Client) ListCustomEntities(request *ListCustomEntitiesRequest) (_result *ListCustomEntitiesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListCustomEntitiesResponse{}
	_body, _err := client.ListCustomEntitiesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of custom libraries.
//
// Description:
//
// This API operation is currently available only in the China (Beijing), China (Shanghai), and China (Hangzhou) regions.
//
// ## QPS limits
//
// The QPS limit per user is 50 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Call the API operation at a reasonable frequency. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - ListCustomGroupsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListCustomGroupsResponse
func (client *Client) ListCustomGroupsWithOptions(request *ListCustomGroupsRequest, runtime *dara.RuntimeOptions) (_result *ListCustomGroupsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Algorithm) {
		query["Algorithm"] = request.Algorithm
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListCustomGroups"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListCustomGroupsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of custom libraries.
//
// Description:
//
// This API operation is currently available only in the China (Beijing), China (Shanghai), and China (Hangzhou) regions.
//
// ## QPS limits
//
// The QPS limit per user is 50 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Call the API operation at a reasonable frequency. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - ListCustomGroupsRequest
//
// @return ListCustomGroupsResponse
func (client *Client) ListCustomGroups(request *ListCustomGroupsRequest) (_result *ListCustomGroupsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListCustomGroupsResponse{}
	_body, _err := client.ListCustomGroupsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists all persons and face information in a specified person library.
//
// Description:
//
// This operation queries by person ID and person library ID. If neither is specified, all person libraries and face information of the current Resource Access Management (RAM) user are listed by default.
//
// ## QPS limit
//
// The single-user QPS limit for this operation is 100 calls per second. If this limit is exceeded, the API invocation is throttled, which may affect your business. Invoke this operation appropriately. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - ListCustomPersonsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListCustomPersonsResponse
func (client *Client) ListCustomPersonsWithOptions(request *ListCustomPersonsRequest, runtime *dara.RuntimeOptions) (_result *ListCustomPersonsResponse, _err error) {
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

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PersonId) {
		query["PersonId"] = request.PersonId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListCustomPersons"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListCustomPersonsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists all persons and face information in a specified person library.
//
// Description:
//
// This operation queries by person ID and person library ID. If neither is specified, all person libraries and face information of the current Resource Access Management (RAM) user are listed by default.
//
// ## QPS limit
//
// The single-user QPS limit for this operation is 100 calls per second. If this limit is exceeded, the API invocation is throttled, which may affect your business. Invoke this operation appropriately. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - ListCustomPersonsRequest
//
// @return ListCustomPersonsResponse
func (client *Client) ListCustomPersons(request *ListCustomPersonsRequest) (_result *ListCustomPersonsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListCustomPersonsResponse{}
	_body, _err := client.ListCustomPersonsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of images from different views for an entity in a custom library.
//
// Description:
//
// This operation is currently supported in the China (Beijing), China (Shanghai), and China (Hangzhou) regions. Other regions are not supported.
//
// ## QPS limits
//
// The QPS limit for a single user is 50 calls per second. If the limit is exceeded, API calls are throttled, which may affect your services. Make API calls at a reasonable frequency. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - ListCustomViewsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListCustomViewsResponse
func (client *Client) ListCustomViewsWithOptions(request *ListCustomViewsRequest, runtime *dara.RuntimeOptions) (_result *ListCustomViewsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Algorithm) {
		query["Algorithm"] = request.Algorithm
	}

	if !dara.IsNil(request.CustomEntityId) {
		query["CustomEntityId"] = request.CustomEntityId
	}

	if !dara.IsNil(request.CustomGroupId) {
		query["CustomGroupId"] = request.CustomGroupId
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListCustomViews"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListCustomViewsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of images from different views for an entity in a custom library.
//
// Description:
//
// This operation is currently supported in the China (Beijing), China (Shanghai), and China (Hangzhou) regions. Other regions are not supported.
//
// ## QPS limits
//
// The QPS limit for a single user is 50 calls per second. If the limit is exceeded, API calls are throttled, which may affect your services. Make API calls at a reasonable frequency. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - ListCustomViewsRequest
//
// @return ListCustomViewsResponse
func (client *Client) ListCustomViews(request *ListCustomViewsRequest) (_result *ListCustomViewsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListCustomViewsResponse{}
	_body, _err := client.ListCustomViewsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries DNA libraries.
//
// Description:
//
// - This operation returns the status and information of DNA libraries based on their IDs.
//
// - Text DNA-related features are currently supported only in the China (Shanghai) region.
//
// - You can query up to 10 DNA libraries in a single call.
//
// ## QPS limits
//
// The QPS limit for a single user is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - ListFpShotDBRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListFpShotDBResponse
func (client *Client) ListFpShotDBWithOptions(request *ListFpShotDBRequest, runtime *dara.RuntimeOptions) (_result *ListFpShotDBResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FpDBIds) {
		query["FpDBIds"] = request.FpDBIds
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListFpShotDB"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListFpShotDBResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries DNA libraries.
//
// Description:
//
// - This operation returns the status and information of DNA libraries based on their IDs.
//
// - Text DNA-related features are currently supported only in the China (Shanghai) region.
//
// - You can query up to 10 DNA libraries in a single call.
//
// ## QPS limits
//
// The QPS limit for a single user is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - ListFpShotDBRequest
//
// @return ListFpShotDBResponse
func (client *Client) ListFpShotDB(request *ListFpShotDBRequest) (_result *ListFpShotDBResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListFpShotDBResponse{}
	_body, _err := client.ListFpShotDBWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of files in a media fingerprint library.
//
// Description:
//
// - This operation queries the file list by media fingerprint library ID and supports paging.
//
// - This operation is currently available in the China (Beijing), China (Hangzhou), China (Shanghai), Asia-Pacific Southeast 1 (Singapore), and Saudi Arabia (Riyadh) regions.
//
// ## QPS limit
//
// A single user can invoke this operation up to 100 times per second. If the number of calls per second exceeds the limit, throttling is triggered. This may affect your business. Manage your calls appropriately. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - ListFpShotFilesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListFpShotFilesResponse
func (client *Client) ListFpShotFilesWithOptions(request *ListFpShotFilesRequest, runtime *dara.RuntimeOptions) (_result *ListFpShotFilesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.FpDBId) {
		query["FpDBId"] = request.FpDBId
	}

	if !dara.IsNil(request.NextPageToken) {
		query["NextPageToken"] = request.NextPageToken
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListFpShotFiles"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListFpShotFilesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of files in a media fingerprint library.
//
// Description:
//
// - This operation queries the file list by media fingerprint library ID and supports paging.
//
// - This operation is currently available in the China (Beijing), China (Hangzhou), China (Shanghai), Asia-Pacific Southeast 1 (Singapore), and Saudi Arabia (Riyadh) regions.
//
// ## QPS limit
//
// A single user can invoke this operation up to 100 times per second. If the number of calls per second exceeds the limit, throttling is triggered. This may affect your business. Manage your calls appropriately. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - ListFpShotFilesRequest
//
// @return ListFpShotFilesResponse
func (client *Client) ListFpShotFiles(request *ListFpShotFilesRequest) (_result *ListFpShotFilesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListFpShotFilesResponse{}
	_body, _err := client.ListFpShotFilesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries text fingerprint import jobs.
//
// Description:
//
// Text fingerprint-related API operations are currently supported only in the China (Shanghai) region.
//
// ## QPS limits
//
// The QPS limit for a single user is 100 queries per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - ListFpShotImportJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListFpShotImportJobResponse
func (client *Client) ListFpShotImportJobWithOptions(request *ListFpShotImportJobRequest, runtime *dara.RuntimeOptions) (_result *ListFpShotImportJobResponse, _err error) {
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

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListFpShotImportJob"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListFpShotImportJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries text fingerprint import jobs.
//
// Description:
//
// Text fingerprint-related API operations are currently supported only in the China (Shanghai) region.
//
// ## QPS limits
//
// The QPS limit for a single user is 100 queries per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - ListFpShotImportJobRequest
//
// @return ListFpShotImportJobResponse
func (client *Client) ListFpShotImportJob(request *ListFpShotImportJobRequest) (_result *ListFpShotImportJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListFpShotImportJobResponse{}
	_body, _err := client.ListFpShotImportJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries transcoding jobs.
//
// Description:
//
// - By default, the response returned by this operation is sorted in descending order of CreationTime.
//
// - This operation returns only the nodes created within the last 90 days. If the specified time range is less than 90 days, the nodes are returned based on the actual Settings time.
//
// - You can perform a filtered query based on the Settings of request parameters such as the job status, creation time range, and MPS queue.
//
// - By default, data in different regions within the same account is not interconnected in ApsaraVideo Media Processing. Before you invoke this operation, confirm that the region you specify is the same as the region where the files to be queried are stored. Otherwise, it may result in a failed API invocation or inconsistent information.
//
// ## QPS limit
//
// The QPS limit for a single user is 100 invocations per second. If the limit is exceeded, API invocations are throttled, which may affect your business. Make API invocations at a reasonable rate. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - ListJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListJobResponse
func (client *Client) ListJobWithOptions(request *ListJobRequest, runtime *dara.RuntimeOptions) (_result *ListJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EndOfJobCreatedTimeRange) {
		query["EndOfJobCreatedTimeRange"] = request.EndOfJobCreatedTimeRange
	}

	if !dara.IsNil(request.MaximumPageSize) {
		query["MaximumPageSize"] = request.MaximumPageSize
	}

	if !dara.IsNil(request.NextPageToken) {
		query["NextPageToken"] = request.NextPageToken
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PipelineId) {
		query["PipelineId"] = request.PipelineId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.StartOfJobCreatedTimeRange) {
		query["StartOfJobCreatedTimeRange"] = request.StartOfJobCreatedTimeRange
	}

	if !dara.IsNil(request.State) {
		query["State"] = request.State
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListJob"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries transcoding jobs.
//
// Description:
//
// - By default, the response returned by this operation is sorted in descending order of CreationTime.
//
// - This operation returns only the nodes created within the last 90 days. If the specified time range is less than 90 days, the nodes are returned based on the actual Settings time.
//
// - You can perform a filtered query based on the Settings of request parameters such as the job status, creation time range, and MPS queue.
//
// - By default, data in different regions within the same account is not interconnected in ApsaraVideo Media Processing. Before you invoke this operation, confirm that the region you specify is the same as the region where the files to be queried are stored. Otherwise, it may result in a failed API invocation or inconsistent information.
//
// ## QPS limit
//
// The QPS limit for a single user is 100 invocations per second. If the limit is exceeded, API invocations are throttled, which may affect your business. Make API invocations at a reasonable rate. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - ListJobRequest
//
// @return ListJobResponse
func (client *Client) ListJob(request *ListJobRequest) (_result *ListJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListJobResponse{}
	_body, _err := client.ListJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists media workflow execution instances.
//
// Description:
//
// This operation returns only the execution instances from the last 90 days.
//
// ## QPS limits
//
// The QPS limit for a single user is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable frequency. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - ListMediaWorkflowExecutionsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListMediaWorkflowExecutionsResponse
func (client *Client) ListMediaWorkflowExecutionsWithOptions(request *ListMediaWorkflowExecutionsRequest, runtime *dara.RuntimeOptions) (_result *ListMediaWorkflowExecutionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InputFileURL) {
		query["InputFileURL"] = request.InputFileURL
	}

	if !dara.IsNil(request.MaximumPageSize) {
		query["MaximumPageSize"] = request.MaximumPageSize
	}

	if !dara.IsNil(request.MediaWorkflowId) {
		query["MediaWorkflowId"] = request.MediaWorkflowId
	}

	if !dara.IsNil(request.MediaWorkflowName) {
		query["MediaWorkflowName"] = request.MediaWorkflowName
	}

	if !dara.IsNil(request.NextPageToken) {
		query["NextPageToken"] = request.NextPageToken
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListMediaWorkflowExecutions"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListMediaWorkflowExecutionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists media workflow execution instances.
//
// Description:
//
// This operation returns only the execution instances from the last 90 days.
//
// ## QPS limits
//
// The QPS limit for a single user is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable frequency. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - ListMediaWorkflowExecutionsRequest
//
// @return ListMediaWorkflowExecutionsResponse
func (client *Client) ListMediaWorkflowExecutions(request *ListMediaWorkflowExecutionsRequest) (_result *ListMediaWorkflowExecutionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListMediaWorkflowExecutionsResponse{}
	_body, _err := client.ListMediaWorkflowExecutionsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries template analysis jobs and returns a list of available preset templates after the template analysis jobs are completed.
//
// Description:
//
// This operation queries up to 10 template analysis jobs at a time.
//
// ## QPS limits
//
// The QPS limit for a single user is 100 queries per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable frequency. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - QueryAnalysisJobListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryAnalysisJobListResponse
func (client *Client) QueryAnalysisJobListWithOptions(request *QueryAnalysisJobListRequest, runtime *dara.RuntimeOptions) (_result *QueryAnalysisJobListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AnalysisJobIds) {
		query["AnalysisJobIds"] = request.AnalysisJobIds
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryAnalysisJobList"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryAnalysisJobListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries template analysis jobs and returns a list of available preset templates after the template analysis jobs are completed.
//
// Description:
//
// This operation queries up to 10 template analysis jobs at a time.
//
// ## QPS limits
//
// The QPS limit for a single user is 100 queries per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable frequency. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - QueryAnalysisJobListRequest
//
// @return QueryAnalysisJobListResponse
func (client *Client) QueryAnalysisJobList(request *QueryAnalysisJobListRequest) (_result *QueryAnalysisJobListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryAnalysisJobListResponse{}
	_body, _err := client.QueryAnalysisJobListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a copyright watermark extraction job.
//
// Description:
//
// Currently, digital watermarking API operations are supported only in the China (Shanghai) and China (Beijing) regions.
//
// @param request - QueryCopyrightExtractJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryCopyrightExtractJobResponse
func (client *Client) QueryCopyrightExtractJobWithOptions(request *QueryCopyrightExtractJobRequest, runtime *dara.RuntimeOptions) (_result *QueryCopyrightExtractJobResponse, _err error) {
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
		Action:      dara.String("QueryCopyrightExtractJob"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryCopyrightExtractJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a copyright watermark extraction job.
//
// Description:
//
// Currently, digital watermarking API operations are supported only in the China (Shanghai) and China (Beijing) regions.
//
// @param request - QueryCopyrightExtractJobRequest
//
// @return QueryCopyrightExtractJobResponse
func (client *Client) QueryCopyrightExtractJob(request *QueryCopyrightExtractJobRequest) (_result *QueryCopyrightExtractJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryCopyrightExtractJobResponse{}
	_body, _err := client.QueryCopyrightExtractJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries video copyright watermark jobs.
//
// Description:
//
// - Currently, digital watermarking API operations are supported only in the China (Shanghai) and China (Beijing) regions.
//
// - The maximum time range for querying historical data (job information) is six months.
//
// @param request - QueryCopyrightJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryCopyrightJobResponse
func (client *Client) QueryCopyrightJobWithOptions(request *QueryCopyrightJobRequest, runtime *dara.RuntimeOptions) (_result *QueryCopyrightJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CreateTimeEnd) {
		query["CreateTimeEnd"] = request.CreateTimeEnd
	}

	if !dara.IsNil(request.CreateTimeStart) {
		query["CreateTimeStart"] = request.CreateTimeStart
	}

	if !dara.IsNil(request.JobId) {
		query["JobId"] = request.JobId
	}

	if !dara.IsNil(request.Level) {
		query["Level"] = request.Level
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
		Action:      dara.String("QueryCopyrightJob"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryCopyrightJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries video copyright watermark jobs.
//
// Description:
//
// - Currently, digital watermarking API operations are supported only in the China (Shanghai) and China (Beijing) regions.
//
// - The maximum time range for querying historical data (job information) is six months.
//
// @param request - QueryCopyrightJobRequest
//
// @return QueryCopyrightJobResponse
func (client *Client) QueryCopyrightJob(request *QueryCopyrightJobRequest) (_result *QueryCopyrightJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryCopyrightJobResponse{}
	_body, _err := client.QueryCopyrightJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries DNA library deletion jobs.
//
// Description:
//
// This operation queries jobs based on the IDs of jobs that clear or delete DNA libraries. If no IDs are specified, a list of the latest 20 jobs is returned by default.
//
// ## QPS limits
//
// The QPS limit for a single user is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your services. Call this operation properly. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - QueryFpDBDeleteJobListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryFpDBDeleteJobListResponse
func (client *Client) QueryFpDBDeleteJobListWithOptions(request *QueryFpDBDeleteJobListRequest, runtime *dara.RuntimeOptions) (_result *QueryFpDBDeleteJobListResponse, _err error) {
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

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryFpDBDeleteJobList"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryFpDBDeleteJobListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries DNA library deletion jobs.
//
// Description:
//
// This operation queries jobs based on the IDs of jobs that clear or delete DNA libraries. If no IDs are specified, a list of the latest 20 jobs is returned by default.
//
// ## QPS limits
//
// The QPS limit for a single user is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your services. Call this operation properly. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - QueryFpDBDeleteJobListRequest
//
// @return QueryFpDBDeleteJobListResponse
func (client *Client) QueryFpDBDeleteJobList(request *QueryFpDBDeleteJobListRequest) (_result *QueryFpDBDeleteJobListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryFpDBDeleteJobListResponse{}
	_body, _err := client.QueryFpDBDeleteJobListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries DNA file deletion jobs.
//
// Description:
//
// This operation queries the details of DNA file deletion jobs by job ID. If no job ID is specified, it returns a list of the 20 most recent jobs.
//
// ## QPS limits
//
// The QPS limit for a single user is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - QueryFpFileDeleteJobListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryFpFileDeleteJobListResponse
func (client *Client) QueryFpFileDeleteJobListWithOptions(request *QueryFpFileDeleteJobListRequest, runtime *dara.RuntimeOptions) (_result *QueryFpFileDeleteJobListResponse, _err error) {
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

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryFpFileDeleteJobList"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryFpFileDeleteJobListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries DNA file deletion jobs.
//
// Description:
//
// This operation queries the details of DNA file deletion jobs by job ID. If no job ID is specified, it returns a list of the 20 most recent jobs.
//
// ## QPS limits
//
// The QPS limit for a single user is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - QueryFpFileDeleteJobListRequest
//
// @return QueryFpFileDeleteJobListResponse
func (client *Client) QueryFpFileDeleteJobList(request *QueryFpFileDeleteJobListRequest) (_result *QueryFpFileDeleteJobListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryFpFileDeleteJobListResponse{}
	_body, _err := client.QueryFpFileDeleteJobListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the results of DNA jobs. This operation supports querying the results of all types of DNA jobs.
//
// Description:
//
// - After you submit a DNA job, the DNA service performs DNA comparison. You can call this operation to query the job results.
//
// - Querying text DNA jobs is currently supported only in the China (Shanghai) region.
//
// - This operation supports querying DNA job information only within the last six months.
//
// ## QPS limits
//
// The QPS limit for a single user is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls properly. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - QueryFpShotJobListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryFpShotJobListResponse
func (client *Client) QueryFpShotJobListWithOptions(request *QueryFpShotJobListRequest, runtime *dara.RuntimeOptions) (_result *QueryFpShotJobListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EndOfJobCreatedTimeRange) {
		query["EndOfJobCreatedTimeRange"] = request.EndOfJobCreatedTimeRange
	}

	if !dara.IsNil(request.JobIds) {
		query["JobIds"] = request.JobIds
	}

	if !dara.IsNil(request.MaximumPageSize) {
		query["MaximumPageSize"] = request.MaximumPageSize
	}

	if !dara.IsNil(request.NextPageToken) {
		query["NextPageToken"] = request.NextPageToken
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PipelineId) {
		query["PipelineId"] = request.PipelineId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.StartOfJobCreatedTimeRange) {
		query["StartOfJobCreatedTimeRange"] = request.StartOfJobCreatedTimeRange
	}

	if !dara.IsNil(request.State) {
		query["State"] = request.State
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryFpShotJobList"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryFpShotJobListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the results of DNA jobs. This operation supports querying the results of all types of DNA jobs.
//
// Description:
//
// - After you submit a DNA job, the DNA service performs DNA comparison. You can call this operation to query the job results.
//
// - Querying text DNA jobs is currently supported only in the China (Shanghai) region.
//
// - This operation supports querying DNA job information only within the last six months.
//
// ## QPS limits
//
// The QPS limit for a single user is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls properly. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - QueryFpShotJobListRequest
//
// @return QueryFpShotJobListResponse
func (client *Client) QueryFpShotJobList(request *QueryFpShotJobListRequest) (_result *QueryFpShotJobListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryFpShotJobListResponse{}
	_body, _err := client.QueryFpShotJobListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries an intelligent production job.
//
// Description:
//
// - The query results of this operation contain the processing results of the corresponding request algorithm.
//
// - If the response contains only RequestId and JobId, confirm whether the job is an intelligent production job.
//
// ## QPS limit
//
// The queries per second (QPS) limit for a single user of this operation is 100. If the limit is exceeded, API calls are throttled, which may affect your business. Call this operation appropriately. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - QueryIProductionJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryIProductionJobResponse
func (client *Client) QueryIProductionJobWithOptions(request *QueryIProductionJobRequest, runtime *dara.RuntimeOptions) (_result *QueryIProductionJobResponse, _err error) {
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

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryIProductionJob"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryIProductionJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries an intelligent production job.
//
// Description:
//
// - The query results of this operation contain the processing results of the corresponding request algorithm.
//
// - If the response contains only RequestId and JobId, confirm whether the job is an intelligent production job.
//
// ## QPS limit
//
// The queries per second (QPS) limit for a single user of this operation is 100. If the limit is exceeded, API calls are throttled, which may affect your business. Call this operation appropriately. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - QueryIProductionJobRequest
//
// @return QueryIProductionJobResponse
func (client *Client) QueryIProductionJob(request *QueryIProductionJobRequest) (_result *QueryIProductionJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryIProductionJobResponse{}
	_body, _err := client.QueryIProductionJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries transcoding jobs in batches by job ID.
//
// Description:
//
// - This operation queries up to 10 transcoding jobs at a time.
//
// - If you do not specify JobIds, the `InvalidParameter` error code is returned.
//
// ## QPS limit
//
// The QPS limit for a single user is 100 queries per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable frequency. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - QueryJobListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryJobListResponse
func (client *Client) QueryJobListWithOptions(request *QueryJobListRequest, runtime *dara.RuntimeOptions) (_result *QueryJobListResponse, _err error) {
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

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryJobList"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryJobListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries transcoding jobs in batches by job ID.
//
// Description:
//
// - This operation queries up to 10 transcoding jobs at a time.
//
// - If you do not specify JobIds, the `InvalidParameter` error code is returned.
//
// ## QPS limit
//
// The QPS limit for a single user is 100 queries per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable frequency. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - QueryJobListRequest
//
// @return QueryJobListResponse
func (client *Client) QueryJobList(request *QueryJobListRequest) (_result *QueryJobListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryJobListResponse{}
	_body, _err := client.QueryJobListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of a content moderation job.
//
// Description:
//
// In the content moderation results, the video section is organized into a timeline sorted by timestamp in ascending order. If the video is very long, the query returns only the first page of results. To query the full results of the video section, call this operation separately.
//
// ## QPS limit
//
// The QPS limit for a single user for this operation is 100 queries per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - QueryMediaCensorJobDetailRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryMediaCensorJobDetailResponse
func (client *Client) QueryMediaCensorJobDetailWithOptions(request *QueryMediaCensorJobDetailRequest, runtime *dara.RuntimeOptions) (_result *QueryMediaCensorJobDetailResponse, _err error) {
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

	if !dara.IsNil(request.MaximumPageSize) {
		query["MaximumPageSize"] = request.MaximumPageSize
	}

	if !dara.IsNil(request.NextPageToken) {
		query["NextPageToken"] = request.NextPageToken
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryMediaCensorJobDetail"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryMediaCensorJobDetailResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a content moderation job.
//
// Description:
//
// In the content moderation results, the video section is organized into a timeline sorted by timestamp in ascending order. If the video is very long, the query returns only the first page of results. To query the full results of the video section, call this operation separately.
//
// ## QPS limit
//
// The QPS limit for a single user for this operation is 100 queries per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - QueryMediaCensorJobDetailRequest
//
// @return QueryMediaCensorJobDetailResponse
func (client *Client) QueryMediaCensorJobDetail(request *QueryMediaCensorJobDetailRequest) (_result *QueryMediaCensorJobDetailResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryMediaCensorJobDetailResponse{}
	_body, _err := client.QueryMediaCensorJobDetailWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a list of content moderation jobs.
//
// Description:
//
// This operation only supports querying content moderation jobs from the past three months.
//
// ## QPS limits
//
// The QPS limit for a single user is 100 queries per second. If the limit is exceeded, API calls are throttled, which may affect your services. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - QueryMediaCensorJobListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryMediaCensorJobListResponse
func (client *Client) QueryMediaCensorJobListWithOptions(request *QueryMediaCensorJobListRequest, runtime *dara.RuntimeOptions) (_result *QueryMediaCensorJobListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EndOfJobCreatedTimeRange) {
		query["EndOfJobCreatedTimeRange"] = request.EndOfJobCreatedTimeRange
	}

	if !dara.IsNil(request.JobIds) {
		query["JobIds"] = request.JobIds
	}

	if !dara.IsNil(request.MaximumPageSize) {
		query["MaximumPageSize"] = request.MaximumPageSize
	}

	if !dara.IsNil(request.NextPageToken) {
		query["NextPageToken"] = request.NextPageToken
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PipelineId) {
		query["PipelineId"] = request.PipelineId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.StartOfJobCreatedTimeRange) {
		query["StartOfJobCreatedTimeRange"] = request.StartOfJobCreatedTimeRange
	}

	if !dara.IsNil(request.State) {
		query["State"] = request.State
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryMediaCensorJobList"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryMediaCensorJobListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of content moderation jobs.
//
// Description:
//
// This operation only supports querying content moderation jobs from the past three months.
//
// ## QPS limits
//
// The QPS limit for a single user is 100 queries per second. If the limit is exceeded, API calls are throttled, which may affect your services. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - QueryMediaCensorJobListRequest
//
// @return QueryMediaCensorJobListResponse
func (client *Client) QueryMediaCensorJobList(request *QueryMediaCensorJobListRequest) (_result *QueryMediaCensorJobListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryMediaCensorJobListResponse{}
	_body, _err := client.QueryMediaCensorJobListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries media information analysis jobs.
//
// Description:
//
// - In asynchronous mode, media information can be queried only after the Message Service (MNS) callback for the **[Submit a media information analysis job](https://help.aliyun.com/document_detail/602827.html)*	- operation succeeds. If you cannot query the media information after a long period of time, the media information analysis job may have failed.
//
// - You can query up to 10 media information analysis jobs at a time by calling this operation.
//
// - By default, the response elements are sorted in descending order of CreationTime.
//
// ## QPS limit
//
// The queries per second (QPS) limit for a single user is 100. If the limit is exceeded, API calls are throttled, which may affect your business. Call this operation at a reasonable frequency. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - QueryMediaInfoJobListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryMediaInfoJobListResponse
func (client *Client) QueryMediaInfoJobListWithOptions(request *QueryMediaInfoJobListRequest, runtime *dara.RuntimeOptions) (_result *QueryMediaInfoJobListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.MediaInfoJobIds) {
		query["MediaInfoJobIds"] = request.MediaInfoJobIds
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryMediaInfoJobList"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryMediaInfoJobListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries media information analysis jobs.
//
// Description:
//
// - In asynchronous mode, media information can be queried only after the Message Service (MNS) callback for the **[Submit a media information analysis job](https://help.aliyun.com/document_detail/602827.html)*	- operation succeeds. If you cannot query the media information after a long period of time, the media information analysis job may have failed.
//
// - You can query up to 10 media information analysis jobs at a time by calling this operation.
//
// - By default, the response elements are sorted in descending order of CreationTime.
//
// ## QPS limit
//
// The queries per second (QPS) limit for a single user is 100. If the limit is exceeded, API calls are throttled, which may affect your business. Call this operation at a reasonable frequency. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - QueryMediaInfoJobListRequest
//
// @return QueryMediaInfoJobListResponse
func (client *Client) QueryMediaInfoJobList(request *QueryMediaInfoJobListRequest) (_result *QueryMediaInfoJobListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryMediaInfoJobListResponse{}
	_body, _err := client.QueryMediaInfoJobListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries media files by media ID.
//
// Description:
//
// This operation queries up to 10 media files at a time.
//
// ## QPS limit
//
// The QPS limit for this operation is 100 requests per second per user. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - QueryMediaListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryMediaListResponse
func (client *Client) QueryMediaListWithOptions(request *QueryMediaListRequest, runtime *dara.RuntimeOptions) (_result *QueryMediaListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.IncludeMediaInfo) {
		query["IncludeMediaInfo"] = request.IncludeMediaInfo
	}

	if !dara.IsNil(request.IncludePlayList) {
		query["IncludePlayList"] = request.IncludePlayList
	}

	if !dara.IsNil(request.IncludeSnapshotList) {
		query["IncludeSnapshotList"] = request.IncludeSnapshotList
	}

	if !dara.IsNil(request.IncludeSummaryList) {
		query["IncludeSummaryList"] = request.IncludeSummaryList
	}

	if !dara.IsNil(request.MediaIds) {
		query["MediaIds"] = request.MediaIds
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryMediaList"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryMediaListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries media files by media ID.
//
// Description:
//
// This operation queries up to 10 media files at a time.
//
// ## QPS limit
//
// The QPS limit for this operation is 100 requests per second per user. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - QueryMediaListRequest
//
// @return QueryMediaListResponse
func (client *Client) QueryMediaList(request *QueryMediaListRequest) (_result *QueryMediaListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryMediaListResponse{}
	_body, _err := client.QueryMediaListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries media by using OSS file URLs.
//
// Description:
//
// - This operation queries up to 10 media files at a time.
//
// - Before you call this operation, call the [Add media](https://help.aliyun.com/document_detail/44458.html) operation to add media files, and then call this operation to query media information.
//
// - This operation only supports querying file information processed by workflows. For newly uploaded media files, the file information obtained by using this operation is complete only after the workflow execution is completed. To obtain video data information for non-workflow processing tasks, you must call the [SubmitMediaInfoJob](https://help.aliyun.com/document_detail/29220.html) operation to submit a media information analysis job before you can view the information.
//
// ## QPS limits
//
// The QPS limit for a single user is 100 queries per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - QueryMediaListByURLRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryMediaListByURLResponse
func (client *Client) QueryMediaListByURLWithOptions(request *QueryMediaListByURLRequest, runtime *dara.RuntimeOptions) (_result *QueryMediaListByURLResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FileURLs) {
		query["FileURLs"] = request.FileURLs
	}

	if !dara.IsNil(request.IncludeMediaInfo) {
		query["IncludeMediaInfo"] = request.IncludeMediaInfo
	}

	if !dara.IsNil(request.IncludePlayList) {
		query["IncludePlayList"] = request.IncludePlayList
	}

	if !dara.IsNil(request.IncludeSnapshotList) {
		query["IncludeSnapshotList"] = request.IncludeSnapshotList
	}

	if !dara.IsNil(request.IncludeSummaryList) {
		query["IncludeSummaryList"] = request.IncludeSummaryList
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryMediaListByURL"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryMediaListByURLResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries media by using OSS file URLs.
//
// Description:
//
// - This operation queries up to 10 media files at a time.
//
// - Before you call this operation, call the [Add media](https://help.aliyun.com/document_detail/44458.html) operation to add media files, and then call this operation to query media information.
//
// - This operation only supports querying file information processed by workflows. For newly uploaded media files, the file information obtained by using this operation is complete only after the workflow execution is completed. To obtain video data information for non-workflow processing tasks, you must call the [SubmitMediaInfoJob](https://help.aliyun.com/document_detail/29220.html) operation to submit a media information analysis job before you can view the information.
//
// ## QPS limits
//
// The QPS limit for a single user is 100 queries per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - QueryMediaListByURLRequest
//
// @return QueryMediaListByURLResponse
func (client *Client) QueryMediaListByURL(request *QueryMediaListByURLRequest) (_result *QueryMediaListByURLResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryMediaListByURLResponse{}
	_body, _err := client.QueryMediaListByURLWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries media workflow execution instances.
//
// Description:
//
// - This operation queries up to 10 media workflow execute instances at a time.
//
// - Make sure that the MPS queue used in the workflow is in the enabling status. Otherwise, the workflow may not operate in a Normal state. For example, the workflow streaming node may be displayed as invalid, or the workflow status may remain stuck in the commit state.
//
// ## QPS limit
//
// The QPS limit for a single user is 100 times per second. If the limit is exceeded, API invoke requests are throttled, which may affect your business. Invoke APIs at a reasonable frequency. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - QueryMediaWorkflowExecutionListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryMediaWorkflowExecutionListResponse
func (client *Client) QueryMediaWorkflowExecutionListWithOptions(request *QueryMediaWorkflowExecutionListRequest, runtime *dara.RuntimeOptions) (_result *QueryMediaWorkflowExecutionListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.RunIds) {
		query["RunIds"] = request.RunIds
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryMediaWorkflowExecutionList"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryMediaWorkflowExecutionListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries media workflow execution instances.
//
// Description:
//
// - This operation queries up to 10 media workflow execute instances at a time.
//
// - Make sure that the MPS queue used in the workflow is in the enabling status. Otherwise, the workflow may not operate in a Normal state. For example, the workflow streaming node may be displayed as invalid, or the workflow status may remain stuck in the commit state.
//
// ## QPS limit
//
// The QPS limit for a single user is 100 times per second. If the limit is exceeded, API invoke requests are throttled, which may affect your business. Invoke APIs at a reasonable frequency. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - QueryMediaWorkflowExecutionListRequest
//
// @return QueryMediaWorkflowExecutionListResponse
func (client *Client) QueryMediaWorkflowExecutionList(request *QueryMediaWorkflowExecutionListRequest) (_result *QueryMediaWorkflowExecutionListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryMediaWorkflowExecutionListResponse{}
	_body, _err := client.QueryMediaWorkflowExecutionListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries registered media workflows.
//
// Description:
//
// This operation queries up to 10 media workflows at a time.
//
// ## QPS limits
//
// The QPS limit for a single user is 100 queries per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - QueryMediaWorkflowListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryMediaWorkflowListResponse
func (client *Client) QueryMediaWorkflowListWithOptions(request *QueryMediaWorkflowListRequest, runtime *dara.RuntimeOptions) (_result *QueryMediaWorkflowListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.MediaWorkflowIds) {
		query["MediaWorkflowIds"] = request.MediaWorkflowIds
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryMediaWorkflowList"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryMediaWorkflowListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries registered media workflows.
//
// Description:
//
// This operation queries up to 10 media workflows at a time.
//
// ## QPS limits
//
// The QPS limit for a single user is 100 queries per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - QueryMediaWorkflowListRequest
//
// @return QueryMediaWorkflowListResponse
func (client *Client) QueryMediaWorkflowList(request *QueryMediaWorkflowListRequest) (_result *QueryMediaWorkflowListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryMediaWorkflowListResponse{}
	_body, _err := client.QueryMediaWorkflowListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries MPS queues by MPS queue ID.
//
// Description:
//
// - You can query up to 10 MPS queues at a time by calling this operation.
//
// - If the response contains `"Code": "InvalidIdentity.ServiceDisabled","Message": "The request identity was not allowed operated.","Recommend"`, check whether you have the permissions on ApsaraVideo Media Processing (whether the AliyunMTSDefaultRole role is authorized) and whether your account has overdue payments.
//
// ## QPS limits
//
// The QPS limit for a single user is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls properly. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - QueryPipelineListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryPipelineListResponse
func (client *Client) QueryPipelineListWithOptions(request *QueryPipelineListRequest, runtime *dara.RuntimeOptions) (_result *QueryPipelineListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PipelineIds) {
		query["PipelineIds"] = request.PipelineIds
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryPipelineList"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryPipelineListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries MPS queues by MPS queue ID.
//
// Description:
//
// - You can query up to 10 MPS queues at a time by calling this operation.
//
// - If the response contains `"Code": "InvalidIdentity.ServiceDisabled","Message": "The request identity was not allowed operated.","Recommend"`, check whether you have the permissions on ApsaraVideo Media Processing (whether the AliyunMTSDefaultRole role is authorized) and whether your account has overdue payments.
//
// ## QPS limits
//
// The QPS limit for a single user is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls properly. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - QueryPipelineListRequest
//
// @return QueryPipelineListResponse
func (client *Client) QueryPipelineList(request *QueryPipelineListRequest) (_result *QueryPipelineListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryPipelineListResponse{}
	_body, _err := client.QueryPipelineListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a smart tag job.
//
// Description:
//
// - The response data of this operation includes data obtained through intelligent algorithm analysis, such as figures, scenes, and keywords in a video.
//
// - The smart tag feature is currently available only in the China (Beijing), China (Shanghai), and China (Hangzhou) regions. Other regions are not supported.
//
// ### QPS limit
//
// The queries per second (QPS) limit on this API operation is 100 calls per second for a single user. If the limit is exceeded, API calls are throttled, which may affect your business. Plan your API calls accordingly. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - QuerySmarttagJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QuerySmarttagJobResponse
func (client *Client) QuerySmarttagJobWithOptions(request *QuerySmarttagJobRequest, runtime *dara.RuntimeOptions) (_result *QuerySmarttagJobResponse, _err error) {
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

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.Params) {
		query["Params"] = request.Params
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QuerySmarttagJob"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QuerySmarttagJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a smart tag job.
//
// Description:
//
// - The response data of this operation includes data obtained through intelligent algorithm analysis, such as figures, scenes, and keywords in a video.
//
// - The smart tag feature is currently available only in the China (Beijing), China (Shanghai), and China (Hangzhou) regions. Other regions are not supported.
//
// ### QPS limit
//
// The queries per second (QPS) limit on this API operation is 100 calls per second for a single user. If the limit is exceeded, API calls are throttled, which may affect your business. Plan your API calls accordingly. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - QuerySmarttagJobRequest
//
// @return QuerySmarttagJobResponse
func (client *Client) QuerySmarttagJob(request *QuerySmarttagJobRequest) (_result *QuerySmarttagJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QuerySmarttagJobResponse{}
	_body, _err := client.QuerySmarttagJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the analysis template of an intelligent tagging job.
//
// Description:
//
// This operation queries a template by template ID. If no template ID is specified, all templates of the current Resource Access Management (RAM) user are queried by default.
//
// ## QPS limit
//
// The single-user QPS limit for this operation is 100 calls per second. If this limit is exceeded, the API invoke is throttled, which may affect your business. Invoke this operation appropriately. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - QuerySmarttagTemplateListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QuerySmarttagTemplateListResponse
func (client *Client) QuerySmarttagTemplateListWithOptions(request *QuerySmarttagTemplateListRequest, runtime *dara.RuntimeOptions) (_result *QuerySmarttagTemplateListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QuerySmarttagTemplateList"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QuerySmarttagTemplateListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the analysis template of an intelligent tagging job.
//
// Description:
//
// This operation queries a template by template ID. If no template ID is specified, all templates of the current Resource Access Management (RAM) user are queried by default.
//
// ## QPS limit
//
// The single-user QPS limit for this operation is 100 calls per second. If this limit is exceeded, the API invoke is throttled, which may affect your business. Invoke this operation appropriately. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - QuerySmarttagTemplateListRequest
//
// @return QuerySmarttagTemplateListResponse
func (client *Client) QuerySmarttagTemplateList(request *QuerySmarttagTemplateListRequest) (_result *QuerySmarttagTemplateListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QuerySmarttagTemplateListResponse{}
	_body, _err := client.QuerySmarttagTemplateListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries snapshot jobs.
//
// Description:
//
// - You can specify multiple snapshot job IDs (SnapshotJobIds) to query. Alternatively, you can perform a paging query by filtering conditions such as snapshot status, creation time, and MPS queue without specifying specific snapshot job IDs.
//
// - This operation can query up to 10 snapshot jobs at a time.
//
// - By default, the response of this operation is sorted in descending order of CreationTime.
//
// ## QPS limit
//
// The queries per second (QPS) limit for a single user is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Call the API properly. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - QuerySnapshotJobListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QuerySnapshotJobListResponse
func (client *Client) QuerySnapshotJobListWithOptions(request *QuerySnapshotJobListRequest, runtime *dara.RuntimeOptions) (_result *QuerySnapshotJobListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EndOfJobCreatedTimeRange) {
		query["EndOfJobCreatedTimeRange"] = request.EndOfJobCreatedTimeRange
	}

	if !dara.IsNil(request.MaximumPageSize) {
		query["MaximumPageSize"] = request.MaximumPageSize
	}

	if !dara.IsNil(request.NextPageToken) {
		query["NextPageToken"] = request.NextPageToken
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PipelineId) {
		query["PipelineId"] = request.PipelineId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.SnapshotJobIds) {
		query["SnapshotJobIds"] = request.SnapshotJobIds
	}

	if !dara.IsNil(request.StartOfJobCreatedTimeRange) {
		query["StartOfJobCreatedTimeRange"] = request.StartOfJobCreatedTimeRange
	}

	if !dara.IsNil(request.State) {
		query["State"] = request.State
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QuerySnapshotJobList"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QuerySnapshotJobListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries snapshot jobs.
//
// Description:
//
// - You can specify multiple snapshot job IDs (SnapshotJobIds) to query. Alternatively, you can perform a paging query by filtering conditions such as snapshot status, creation time, and MPS queue without specifying specific snapshot job IDs.
//
// - This operation can query up to 10 snapshot jobs at a time.
//
// - By default, the response of this operation is sorted in descending order of CreationTime.
//
// ## QPS limit
//
// The queries per second (QPS) limit for a single user is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Call the API properly. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - QuerySnapshotJobListRequest
//
// @return QuerySnapshotJobListResponse
func (client *Client) QuerySnapshotJobList(request *QuerySnapshotJobListRequest) (_result *QuerySnapshotJobListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QuerySnapshotJobListResponse{}
	_body, _err := client.QuerySnapshotJobListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of transcoding templates.
//
// Description:
//
// You can query the information of up to 10 templates in a single request.
//
// ## QPS limit
//
// The QPS limit for a single user is 100 requests per second. If the limit is exceeded, API calls are throttled, which may affect your services. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - QueryTemplateListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryTemplateListResponse
func (client *Client) QueryTemplateListWithOptions(request *QueryTemplateListRequest, runtime *dara.RuntimeOptions) (_result *QueryTemplateListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.TemplateIds) {
		query["TemplateIds"] = request.TemplateIds
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryTemplateList"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryTemplateListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of transcoding templates.
//
// Description:
//
// You can query the information of up to 10 templates in a single request.
//
// ## QPS limit
//
// The QPS limit for a single user is 100 requests per second. If the limit is exceeded, API calls are throttled, which may affect your services. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - QueryTemplateListRequest
//
// @return QueryTemplateListResponse
func (client *Client) QueryTemplateList(request *QueryTemplateListRequest) (_result *QueryTemplateListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryTemplateListResponse{}
	_body, _err := client.QueryTemplateListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries video tracing watermark A/B stream jobs.
//
// Description:
//
// Currently, API operations related to digital watermarking are supported only in the China (Shanghai) and China (Beijing) regions.
//
// @param request - QueryTraceAbJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryTraceAbJobResponse
func (client *Client) QueryTraceAbJobWithOptions(request *QueryTraceAbJobRequest, runtime *dara.RuntimeOptions) (_result *QueryTraceAbJobResponse, _err error) {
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

	if !dara.IsNil(request.MediaId) {
		query["MediaId"] = request.MediaId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryTraceAbJob"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryTraceAbJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries video tracing watermark A/B stream jobs.
//
// Description:
//
// Currently, API operations related to digital watermarking are supported only in the China (Shanghai) and China (Beijing) regions.
//
// @param request - QueryTraceAbJobRequest
//
// @return QueryTraceAbJobResponse
func (client *Client) QueryTraceAbJob(request *QueryTraceAbJobRequest) (_result *QueryTraceAbJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryTraceAbJobResponse{}
	_body, _err := client.QueryTraceAbJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of a tracing watermark extraction job.
//
// Description:
//
// Digital watermarking API operations are currently supported only in the China (Shanghai) and China (Beijing) regions.
//
// @param request - QueryTraceExtractJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryTraceExtractJobResponse
func (client *Client) QueryTraceExtractJobWithOptions(request *QueryTraceExtractJobRequest, runtime *dara.RuntimeOptions) (_result *QueryTraceExtractJobResponse, _err error) {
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
		Action:      dara.String("QueryTraceExtractJob"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryTraceExtractJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a tracing watermark extraction job.
//
// Description:
//
// Digital watermarking API operations are currently supported only in the China (Shanghai) and China (Beijing) regions.
//
// @param request - QueryTraceExtractJobRequest
//
// @return QueryTraceExtractJobResponse
func (client *Client) QueryTraceExtractJob(request *QueryTraceExtractJobRequest) (_result *QueryTraceExtractJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryTraceExtractJobResponse{}
	_body, _err := client.QueryTraceExtractJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries video tracing watermark M3U8 jobs.
//
// Description:
//
// - Currently, API operations related to digital watermarking are supported only in the China (Shanghai) and China (Beijing) regions.
//
// - The signature authentication for the absolute path of the M3U8 file generated by a video tracing watermark M3U8 job is valid for 24 hours starting from the completion of the job. Query the result promptly. After the signature authentication expires, the watermark information of the job cannot be queried. To obtain the information after expiration, recommit the video tracing watermark M3U8 job.
//
// - The maximum time range for querying historical data (job information) is six months.
//
// @param request - QueryTraceM3u8JobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryTraceM3u8JobResponse
func (client *Client) QueryTraceM3u8JobWithOptions(request *QueryTraceM3u8JobRequest, runtime *dara.RuntimeOptions) (_result *QueryTraceM3u8JobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CreateTimeEnd) {
		query["CreateTimeEnd"] = request.CreateTimeEnd
	}

	if !dara.IsNil(request.CreateTimeStart) {
		query["CreateTimeStart"] = request.CreateTimeStart
	}

	if !dara.IsNil(request.JobId) {
		query["JobId"] = request.JobId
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
		Action:      dara.String("QueryTraceM3u8Job"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryTraceM3u8JobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries video tracing watermark M3U8 jobs.
//
// Description:
//
// - Currently, API operations related to digital watermarking are supported only in the China (Shanghai) and China (Beijing) regions.
//
// - The signature authentication for the absolute path of the M3U8 file generated by a video tracing watermark M3U8 job is valid for 24 hours starting from the completion of the job. Query the result promptly. After the signature authentication expires, the watermark information of the job cannot be queried. To obtain the information after expiration, recommit the video tracing watermark M3U8 job.
//
// - The maximum time range for querying historical data (job information) is six months.
//
// @param request - QueryTraceM3u8JobRequest
//
// @return QueryTraceM3u8JobResponse
func (client *Client) QueryTraceM3u8Job(request *QueryTraceM3u8JobRequest) (_result *QueryTraceM3u8JobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryTraceM3u8JobResponse{}
	_body, _err := client.QueryTraceM3u8JobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries watermark templates.
//
// Description:
//
// You can call this operation to query up to 10 watermark templates at a time.
//
// ### QPS limit
//
// You can call this operation up to 100 times per second per account. Requests that exceed this limit are dropped and you will experience service interruptions. We recommend that you take note of this limit when you call this operation. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - QueryWaterMarkTemplateListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryWaterMarkTemplateListResponse
func (client *Client) QueryWaterMarkTemplateListWithOptions(request *QueryWaterMarkTemplateListRequest, runtime *dara.RuntimeOptions) (_result *QueryWaterMarkTemplateListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.WaterMarkTemplateIds) {
		query["WaterMarkTemplateIds"] = request.WaterMarkTemplateIds
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryWaterMarkTemplateList"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryWaterMarkTemplateListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries watermark templates.
//
// Description:
//
// You can call this operation to query up to 10 watermark templates at a time.
//
// ### QPS limit
//
// You can call this operation up to 100 times per second per account. Requests that exceed this limit are dropped and you will experience service interruptions. We recommend that you take note of this limit when you call this operation. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - QueryWaterMarkTemplateListRequest
//
// @return QueryWaterMarkTemplateListResponse
func (client *Client) QueryWaterMarkTemplateList(request *QueryWaterMarkTemplateListRequest) (_result *QueryWaterMarkTemplateListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryWaterMarkTemplateListResponse{}
	_body, _err := client.QueryWaterMarkTemplateListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Registers a custom face.
//
// Description:
//
// - This operation can register only one custom face at a time.
//
// - You can register up to 10 images for a single custom face.
//
// ## Rate limit
//
// The rate limit for a single user is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your services. Call the API at a reasonable frequency. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - RegisterCustomFaceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RegisterCustomFaceResponse
func (client *Client) RegisterCustomFaceWithOptions(request *RegisterCustomFaceRequest, runtime *dara.RuntimeOptions) (_result *RegisterCustomFaceResponse, _err error) {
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

	if !dara.IsNil(request.ImageUrl) {
		query["ImageUrl"] = request.ImageUrl
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PersonId) {
		query["PersonId"] = request.PersonId
	}

	if !dara.IsNil(request.PersonName) {
		query["PersonName"] = request.PersonName
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RegisterCustomFace"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RegisterCustomFaceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Registers a custom face.
//
// Description:
//
// - This operation can register only one custom face at a time.
//
// - You can register up to 10 images for a single custom face.
//
// ## Rate limit
//
// The rate limit for a single user is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your services. Call the API at a reasonable frequency. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - RegisterCustomFaceRequest
//
// @return RegisterCustomFaceResponse
func (client *Client) RegisterCustomFace(request *RegisterCustomFaceRequest) (_result *RegisterCustomFaceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RegisterCustomFaceResponse{}
	_body, _err := client.RegisterCustomFaceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Registers a custom entity photo.
//
// Description:
//
// This API operation is currently supported in the China (Beijing), China (Shanghai), and China (Hangzhou) regions. Other regions are not supported.
//
// ## QPS limits
//
// The QPS limit per user for this API operation is 50 calls per second. If this limit is exceeded, API calls are throttled, which may affect your services. Call this API operation at a reasonable frequency. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - RegisterCustomViewRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RegisterCustomViewResponse
func (client *Client) RegisterCustomViewWithOptions(request *RegisterCustomViewRequest, runtime *dara.RuntimeOptions) (_result *RegisterCustomViewResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Algorithm) {
		query["Algorithm"] = request.Algorithm
	}

	if !dara.IsNil(request.CustomEntityId) {
		query["CustomEntityId"] = request.CustomEntityId
	}

	if !dara.IsNil(request.CustomGroupId) {
		query["CustomGroupId"] = request.CustomGroupId
	}

	if !dara.IsNil(request.ImageUrl) {
		query["ImageUrl"] = request.ImageUrl
	}

	if !dara.IsNil(request.LabelPrompt) {
		query["LabelPrompt"] = request.LabelPrompt
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RegisterCustomView"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RegisterCustomViewResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Registers a custom entity photo.
//
// Description:
//
// This API operation is currently supported in the China (Beijing), China (Shanghai), and China (Hangzhou) regions. Other regions are not supported.
//
// ## QPS limits
//
// The QPS limit per user for this API operation is 50 calls per second. If this limit is exceeded, API calls are throttled, which may affect your services. Call this API operation at a reasonable frequency. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - RegisterCustomViewRequest
//
// @return RegisterCustomViewResponse
func (client *Client) RegisterCustomView(request *RegisterCustomViewRequest) (_result *RegisterCustomViewResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RegisterCustomViewResponse{}
	_body, _err := client.RegisterCustomViewWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Searches for media workflows.
//
// Description:
//
// This operation searches for media workflows by workflow state. If no state is specified, workflows in all states are searched by default.
//
// ## QPS limits
//
// The queries per second (QPS) limit per user is 100. If the limit is exceeded, API calls are throttled, which may affect your services. Call the operation at a reasonable frequency. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - SearchMediaWorkflowRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SearchMediaWorkflowResponse
func (client *Client) SearchMediaWorkflowWithOptions(request *SearchMediaWorkflowRequest, runtime *dara.RuntimeOptions) (_result *SearchMediaWorkflowResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.StateList) {
		query["StateList"] = request.StateList
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SearchMediaWorkflow"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SearchMediaWorkflowResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Searches for media workflows.
//
// Description:
//
// This operation searches for media workflows by workflow state. If no state is specified, workflows in all states are searched by default.
//
// ## QPS limits
//
// The queries per second (QPS) limit per user is 100. If the limit is exceeded, API calls are throttled, which may affect your services. Call the operation at a reasonable frequency. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - SearchMediaWorkflowRequest
//
// @return SearchMediaWorkflowResponse
func (client *Client) SearchMediaWorkflow(request *SearchMediaWorkflowRequest) (_result *SearchMediaWorkflowResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SearchMediaWorkflowResponse{}
	_body, _err := client.SearchMediaWorkflowWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Searches for MPS queues by status.
//
// Description:
//
// This operation searches for MPS queues by status. If no status is specified, all MPS queues are searched by default.
//
// ## QPS limits
//
// The QPS limit for a single user is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - SearchPipelineRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SearchPipelineResponse
func (client *Client) SearchPipelineWithOptions(request *SearchPipelineRequest, runtime *dara.RuntimeOptions) (_result *SearchPipelineResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.State) {
		query["State"] = request.State
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SearchPipeline"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SearchPipelineResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Searches for MPS queues by status.
//
// Description:
//
// This operation searches for MPS queues by status. If no status is specified, all MPS queues are searched by default.
//
// ## QPS limits
//
// The QPS limit for a single user is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - SearchPipelineRequest
//
// @return SearchPipelineResponse
func (client *Client) SearchPipeline(request *SearchPipelineRequest) (_result *SearchPipelineResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SearchPipelineResponse{}
	_body, _err := client.SearchPipelineWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// You can call this operation to query custom transcoding templates in the specified state.
//
// Description:
//
// You can call this operation up to 100 times per second. If the number of calls per second exceeds the limit, throttling is triggered. As a result, your business may be affected. We recommend that you take note of the limit when you call this operation. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - SearchTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SearchTemplateResponse
func (client *Client) SearchTemplateWithOptions(request *SearchTemplateRequest, runtime *dara.RuntimeOptions) (_result *SearchTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.NamePrefix) {
		query["NamePrefix"] = request.NamePrefix
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.State) {
		query["State"] = request.State
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SearchTemplate"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SearchTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// You can call this operation to query custom transcoding templates in the specified state.
//
// Description:
//
// You can call this operation up to 100 times per second. If the number of calls per second exceeds the limit, throttling is triggered. As a result, your business may be affected. We recommend that you take note of the limit when you call this operation. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - SearchTemplateRequest
//
// @return SearchTemplateResponse
func (client *Client) SearchTemplate(request *SearchTemplateRequest) (_result *SearchTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SearchTemplateResponse{}
	_body, _err := client.SearchTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Searches for watermark templates.
//
// Description:
//
// This operation searches for watermark templates by status. If no status is specified, all templates are searched by default.
//
// ## QPS limits
//
// The queries per second (QPS) limit for a single user is 100. If the limit is exceeded, API calls are throttled, which may affect your services. Call the operation at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - SearchWaterMarkTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SearchWaterMarkTemplateResponse
func (client *Client) SearchWaterMarkTemplateWithOptions(request *SearchWaterMarkTemplateRequest, runtime *dara.RuntimeOptions) (_result *SearchWaterMarkTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.State) {
		query["State"] = request.State
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SearchWaterMarkTemplate"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SearchWaterMarkTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Searches for watermark templates.
//
// Description:
//
// This operation searches for watermark templates by status. If no status is specified, all templates are searched by default.
//
// ## QPS limits
//
// The queries per second (QPS) limit for a single user is 100. If the limit is exceeded, API calls are throttled, which may affect your services. Call the operation at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - SearchWaterMarkTemplateRequest
//
// @return SearchWaterMarkTemplateResponse
func (client *Client) SearchWaterMarkTemplate(request *SearchWaterMarkTemplateRequest) (_result *SearchWaterMarkTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SearchWaterMarkTemplateResponse{}
	_body, _err := client.SearchWaterMarkTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits a preset template analysis job.
//
// Description:
//
// - After you submit a job by calling this operation, ApsaraVideo Media Processing intelligently analyzes the input file and recommends preset templates that are suitable for the input file. You can obtain the template analysis job result by calling the [Query template analysis jobs](https://help.aliyun.com/document_detail/29224.html) operation, or use the asynchronous notification mechanism.
//
// - The preset template analysis results are retained for only half a month from the time the results are generated. After half a month, the results are deleted. If you use a recommended preset template to submit a job after half a month, the transcoding job fails and the `AnalysisResultNotFound` error code is returned.
//
// ## QPS limits
//
// The QPS limit for a single user is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - SubmitAnalysisJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitAnalysisJobResponse
func (client *Client) SubmitAnalysisJobWithOptions(request *SubmitAnalysisJobRequest, runtime *dara.RuntimeOptions) (_result *SubmitAnalysisJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AnalysisConfig) {
		query["AnalysisConfig"] = request.AnalysisConfig
	}

	if !dara.IsNil(request.Input) {
		query["Input"] = request.Input
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PipelineId) {
		query["PipelineId"] = request.PipelineId
	}

	if !dara.IsNil(request.Priority) {
		query["Priority"] = request.Priority
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitAnalysisJob"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitAnalysisJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits a preset template analysis job.
//
// Description:
//
// - After you submit a job by calling this operation, ApsaraVideo Media Processing intelligently analyzes the input file and recommends preset templates that are suitable for the input file. You can obtain the template analysis job result by calling the [Query template analysis jobs](https://help.aliyun.com/document_detail/29224.html) operation, or use the asynchronous notification mechanism.
//
// - The preset template analysis results are retained for only half a month from the time the results are generated. After half a month, the results are deleted. If you use a recommended preset template to submit a job after half a month, the transcoding job fails and the `AnalysisResultNotFound` error code is returned.
//
// ## QPS limits
//
// The QPS limit for a single user is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - SubmitAnalysisJobRequest
//
// @return SubmitAnalysisJobResponse
func (client *Client) SubmitAnalysisJob(request *SubmitAnalysisJobRequest) (_result *SubmitAnalysisJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitAnalysisJobResponse{}
	_body, _err := client.SubmitAnalysisJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits a copyright watermark extraction job.
//
// Description:
//
// - Currently, digital watermarking-related API operations are only supported in the China (Shanghai) and China (Beijing) regions.
//
// - This is an [asynchronous API operation](https://help.aliyun.com/document_detail/3027615.html). After you submit a node, a node ID is returned. The node is not completed at this time and is queued to execute asynchronously in the background. The final result is sent through a callback notification. You can also call the [Query copyright watermark extraction jobs](https://help.aliyun.com/document_detail/2834790.html) operation to query the node status.
//
// @param request - SubmitCopyrightExtractJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitCopyrightExtractJobResponse
func (client *Client) SubmitCopyrightExtractJobWithOptions(request *SubmitCopyrightExtractJobRequest, runtime *dara.RuntimeOptions) (_result *SubmitCopyrightExtractJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CallBack) {
		query["CallBack"] = request.CallBack
	}

	if !dara.IsNil(request.Input) {
		query["Input"] = request.Input
	}

	if !dara.IsNil(request.Params) {
		query["Params"] = request.Params
	}

	if !dara.IsNil(request.Url) {
		query["Url"] = request.Url
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitCopyrightExtractJob"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitCopyrightExtractJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits a copyright watermark extraction job.
//
// Description:
//
// - Currently, digital watermarking-related API operations are only supported in the China (Shanghai) and China (Beijing) regions.
//
// - This is an [asynchronous API operation](https://help.aliyun.com/document_detail/3027615.html). After you submit a node, a node ID is returned. The node is not completed at this time and is queued to execute asynchronously in the background. The final result is sent through a callback notification. You can also call the [Query copyright watermark extraction jobs](https://help.aliyun.com/document_detail/2834790.html) operation to query the node status.
//
// @param request - SubmitCopyrightExtractJobRequest
//
// @return SubmitCopyrightExtractJobResponse
func (client *Client) SubmitCopyrightExtractJob(request *SubmitCopyrightExtractJobRequest) (_result *SubmitCopyrightExtractJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitCopyrightExtractJobResponse{}
	_body, _err := client.SubmitCopyrightExtractJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits a video copyright watermark job.
//
// Description:
//
// - By default, submitting a video copyright watermark job supports only videos that are 3 minutes or longer. If the video is too short, the API call may fail or produce no output. To add a copyright watermark to a short video that is less than 3 minutes long, you can specify this by using the Params parameter. For more information, see the parameter description.
//
// - Each API call for submitting a video copyright watermark job adds a watermark to a single video. Submitting multiple videos at the same time is not supported.
//
// - Digital watermark-related API operations are currently supported only in the China (Shanghai) and China (Beijing) regions. For more information about limits, see [Digital watermarking](~~2527021#893034503fwvw~~).
//
// - This API operation is an [asynchronous operation](https://help.aliyun.com/document_detail/3027615.html). After you submit a job, a job ID is returned. The job is not completed at this time and enters the background queue for asynchronous execution. The final result is notified by using a callback. You can also call the [Query a video copyright watermark job](https://help.aliyun.com/document_detail/2834792.html) operation to query the job status.
//
// @param request - SubmitCopyrightJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitCopyrightJobResponse
func (client *Client) SubmitCopyrightJobWithOptions(request *SubmitCopyrightJobRequest, runtime *dara.RuntimeOptions) (_result *SubmitCopyrightJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CallBack) {
		query["CallBack"] = request.CallBack
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.Input) {
		query["Input"] = request.Input
	}

	if !dara.IsNil(request.Level) {
		query["Level"] = request.Level
	}

	if !dara.IsNil(request.Message) {
		query["Message"] = request.Message
	}

	if !dara.IsNil(request.Output) {
		query["Output"] = request.Output
	}

	if !dara.IsNil(request.Params) {
		query["Params"] = request.Params
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.TotalTime) {
		query["TotalTime"] = request.TotalTime
	}

	if !dara.IsNil(request.Url) {
		query["Url"] = request.Url
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitCopyrightJob"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitCopyrightJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits a video copyright watermark job.
//
// Description:
//
// - By default, submitting a video copyright watermark job supports only videos that are 3 minutes or longer. If the video is too short, the API call may fail or produce no output. To add a copyright watermark to a short video that is less than 3 minutes long, you can specify this by using the Params parameter. For more information, see the parameter description.
//
// - Each API call for submitting a video copyright watermark job adds a watermark to a single video. Submitting multiple videos at the same time is not supported.
//
// - Digital watermark-related API operations are currently supported only in the China (Shanghai) and China (Beijing) regions. For more information about limits, see [Digital watermarking](~~2527021#893034503fwvw~~).
//
// - This API operation is an [asynchronous operation](https://help.aliyun.com/document_detail/3027615.html). After you submit a job, a job ID is returned. The job is not completed at this time and enters the background queue for asynchronous execution. The final result is notified by using a callback. You can also call the [Query a video copyright watermark job](https://help.aliyun.com/document_detail/2834792.html) operation to query the job status.
//
// @param request - SubmitCopyrightJobRequest
//
// @return SubmitCopyrightJobResponse
func (client *Client) SubmitCopyrightJob(request *SubmitCopyrightJobRequest) (_result *SubmitCopyrightJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitCopyrightJobResponse{}
	_body, _err := client.SubmitCopyrightJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits a DNA library deletion job.
//
// Description:
//
// This operation clears or deletes a DNA library by specifying the DNA library ID. Clearing a DNA library removes all content in the library without deleting the library itself, whereas deleting a DNA library removes the library entirely. If the operation type is not specified, the DNA library is cleared by default. Note that new fingerprint libraries with a modelId in the range of [11, 14] only support the delete operation, which means DelType must be set to Delete.
//
// ## QPS limit
//
// The QPS limit for a single user is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - SubmitFpDBDeleteJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitFpDBDeleteJobResponse
func (client *Client) SubmitFpDBDeleteJobWithOptions(request *SubmitFpDBDeleteJobRequest, runtime *dara.RuntimeOptions) (_result *SubmitFpDBDeleteJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DelType) {
		query["DelType"] = request.DelType
	}

	if !dara.IsNil(request.FpDBId) {
		query["FpDBId"] = request.FpDBId
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PipelineId) {
		query["PipelineId"] = request.PipelineId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitFpDBDeleteJob"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitFpDBDeleteJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits a DNA library deletion job.
//
// Description:
//
// This operation clears or deletes a DNA library by specifying the DNA library ID. Clearing a DNA library removes all content in the library without deleting the library itself, whereas deleting a DNA library removes the library entirely. If the operation type is not specified, the DNA library is cleared by default. Note that new fingerprint libraries with a modelId in the range of [11, 14] only support the delete operation, which means DelType must be set to Delete.
//
// ## QPS limit
//
// The QPS limit for a single user is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - SubmitFpDBDeleteJobRequest
//
// @return SubmitFpDBDeleteJobResponse
func (client *Client) SubmitFpDBDeleteJob(request *SubmitFpDBDeleteJobRequest) (_result *SubmitFpDBDeleteJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitFpDBDeleteJobResponse{}
	_body, _err := client.SubmitFpDBDeleteJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits a job to delete DNA files.
//
// Description:
//
// - This operation deletes up to 200 DNA files at a time.
//
// - This operation is currently supported in the China (Beijing), China (Hangzhou), China (Shanghai), Singapore, and Saudi Arabia (Riyadh) regions.
//
// ## QPS limits
//
// The QPS limit for a single user is 10 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - SubmitFpFileDeleteJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitFpFileDeleteJobResponse
func (client *Client) SubmitFpFileDeleteJobWithOptions(request *SubmitFpFileDeleteJobRequest, runtime *dara.RuntimeOptions) (_result *SubmitFpFileDeleteJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FileIds) {
		query["FileIds"] = request.FileIds
	}

	if !dara.IsNil(request.FpDBId) {
		query["FpDBId"] = request.FpDBId
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PipelineId) {
		query["PipelineId"] = request.PipelineId
	}

	if !dara.IsNil(request.PrimaryKeys) {
		query["PrimaryKeys"] = request.PrimaryKeys
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitFpFileDeleteJob"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitFpFileDeleteJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits a job to delete DNA files.
//
// Description:
//
// - This operation deletes up to 200 DNA files at a time.
//
// - This operation is currently supported in the China (Beijing), China (Hangzhou), China (Shanghai), Singapore, and Saudi Arabia (Riyadh) regions.
//
// ## QPS limits
//
// The QPS limit for a single user is 10 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - SubmitFpFileDeleteJobRequest
//
// @return SubmitFpFileDeleteJobResponse
func (client *Client) SubmitFpFileDeleteJob(request *SubmitFpFileDeleteJobRequest) (_result *SubmitFpFileDeleteJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitFpFileDeleteJobResponse{}
	_body, _err := client.SubmitFpFileDeleteJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries whether identical or similar media fingerprint results exist in the media fingerprint library.
//
// Description:
//
// - You can call this operation to submit video, audio, image, and text DNA jobs.
//
// - This operation is an [asynchronous operation](https://help.aliyun.com/document_detail/3027615.html). After you submit a job, a job ID is returned. The job is not completed immediately but queued for asynchronous execution in the background. The final result is sent through a callback notification. You can also call the [Query DNA job results](https://help.aliyun.com/document_detail/602896.html) operation to actively query the job status.
//
// - DNA-related operations are currently available in the China (Beijing), China (Shanghai), China (Hangzhou), Singapore, and Saudi Arabia (Riyadh) regions. The Saudi Arabia (Riyadh) region is operated by a partner. Other regions are not supported. Text DNA-related features are currently available only in the China (Shanghai) region.
//
// - Input file format limits:
//
//   - Image formats: JPEG, PNG, and BMP.
//
//   - Video formats: MP4, AVI, MKV, MPG, TS, MOV, FLV, and MXF.
//
//   - Video codecs: MPEG-2, MPEG-4, H.264, HEVC, and WMV.
//
// - Text DNA scenarios: The library only supports importing long text strings with TextType=Text. For search, the input with TextType=ASR is the ASR recognition result, which is a JSON string array containing start, end, and text.
//
// ## QPS limits
//
// The queries per second (QPS) limit on this operation is 100 per user. If the limit is exceeded, API calls are throttled, which may affect your business. Call this operation within the limit. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - SubmitFpShotJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitFpShotJobResponse
func (client *Client) SubmitFpShotJobWithOptions(request *SubmitFpShotJobRequest, runtime *dara.RuntimeOptions) (_result *SubmitFpShotJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FpShotConfig) {
		query["FpShotConfig"] = request.FpShotConfig
	}

	if !dara.IsNil(request.Input) {
		query["Input"] = request.Input
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PipelineId) {
		query["PipelineId"] = request.PipelineId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitFpShotJob"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitFpShotJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries whether identical or similar media fingerprint results exist in the media fingerprint library.
//
// Description:
//
// - You can call this operation to submit video, audio, image, and text DNA jobs.
//
// - This operation is an [asynchronous operation](https://help.aliyun.com/document_detail/3027615.html). After you submit a job, a job ID is returned. The job is not completed immediately but queued for asynchronous execution in the background. The final result is sent through a callback notification. You can also call the [Query DNA job results](https://help.aliyun.com/document_detail/602896.html) operation to actively query the job status.
//
// - DNA-related operations are currently available in the China (Beijing), China (Shanghai), China (Hangzhou), Singapore, and Saudi Arabia (Riyadh) regions. The Saudi Arabia (Riyadh) region is operated by a partner. Other regions are not supported. Text DNA-related features are currently available only in the China (Shanghai) region.
//
// - Input file format limits:
//
//   - Image formats: JPEG, PNG, and BMP.
//
//   - Video formats: MP4, AVI, MKV, MPG, TS, MOV, FLV, and MXF.
//
//   - Video codecs: MPEG-2, MPEG-4, H.264, HEVC, and WMV.
//
// - Text DNA scenarios: The library only supports importing long text strings with TextType=Text. For search, the input with TextType=ASR is the ASR recognition result, which is a JSON string array containing start, end, and text.
//
// ## QPS limits
//
// The queries per second (QPS) limit on this operation is 100 per user. If the limit is exceeded, API calls are throttled, which may affect your business. Call this operation within the limit. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - SubmitFpShotJobRequest
//
// @return SubmitFpShotJobResponse
func (client *Client) SubmitFpShotJob(request *SubmitFpShotJobRequest) (_result *SubmitFpShotJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitFpShotJobResponse{}
	_body, _err := client.SubmitFpShotJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits an intelligent production job.
//
// Description:
//
// Jobs committed by invoking this operation are executed in [asynchronous mode](https://help.aliyun.com/document_detail/3027615.html). The job is added to an MPS queue for scheduling and execution. You can invoke the [QueryIProductionJob](https://help.aliyun.com/document_detail/170217.html) operation to query the job execution result, or use the asynchronous message notification mechanism to obtain the result.
//
// ## QPS limit
//
// You can call this operation up to 100 times per second per account. If the number of calls per second exceeds the limit, throttling is triggered. This may affect your business. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - SubmitIProductionJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitIProductionJobResponse
func (client *Client) SubmitIProductionJobWithOptions(request *SubmitIProductionJobRequest, runtime *dara.RuntimeOptions) (_result *SubmitIProductionJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FunctionName) {
		query["FunctionName"] = request.FunctionName
	}

	if !dara.IsNil(request.Input) {
		query["Input"] = request.Input
	}

	if !dara.IsNil(request.JobParams) {
		query["JobParams"] = request.JobParams
	}

	if !dara.IsNil(request.ModelId) {
		query["ModelId"] = request.ModelId
	}

	if !dara.IsNil(request.NotifyUrl) {
		query["NotifyUrl"] = request.NotifyUrl
	}

	if !dara.IsNil(request.Output) {
		query["Output"] = request.Output
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PipelineId) {
		query["PipelineId"] = request.PipelineId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.ScheduleParams) {
		query["ScheduleParams"] = request.ScheduleParams
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitIProductionJob"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitIProductionJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits an intelligent production job.
//
// Description:
//
// Jobs committed by invoking this operation are executed in [asynchronous mode](https://help.aliyun.com/document_detail/3027615.html). The job is added to an MPS queue for scheduling and execution. You can invoke the [QueryIProductionJob](https://help.aliyun.com/document_detail/170217.html) operation to query the job execution result, or use the asynchronous message notification mechanism to obtain the result.
//
// ## QPS limit
//
// You can call this operation up to 100 times per second per account. If the number of calls per second exceeds the limit, throttling is triggered. This may affect your business. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - SubmitIProductionJobRequest
//
// @return SubmitIProductionJobResponse
func (client *Client) SubmitIProductionJob(request *SubmitIProductionJobRequest) (_result *SubmitIProductionJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitIProductionJobResponse{}
	_body, _err := client.SubmitIProductionJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits a job to generate a transparent image watermark.
//
// Description:
//
// - This operation currently supports transparent image watermarks. A transparent image watermark is a transparent image that contains invisible watermark information. You can place this image at the top layer of a web page to defend against attacks such as screenshot capturing. You must specify the Params, Output, and Message parameters.
//
// - This operation is available only in the China (Shanghai) region.
//
// - This operation is an [asynchronous operation](https://help.aliyun.com/document_detail/3027615.html). After you submit a job, the system returns a job ID. The job is not completed immediately and is queued for asynchronous execution in the background. The final result is returned through a callback notification.
//
// @param request - SubmitImageCopyrightRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitImageCopyrightResponse
func (client *Client) SubmitImageCopyrightWithOptions(request *SubmitImageCopyrightRequest, runtime *dara.RuntimeOptions) (_result *SubmitImageCopyrightResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Message) {
		query["Message"] = request.Message
	}

	if !dara.IsNil(request.Output) {
		query["Output"] = request.Output
	}

	if !dara.IsNil(request.Params) {
		query["Params"] = request.Params
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitImageCopyright"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitImageCopyrightResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits a job to generate a transparent image watermark.
//
// Description:
//
// - This operation currently supports transparent image watermarks. A transparent image watermark is a transparent image that contains invisible watermark information. You can place this image at the top layer of a web page to defend against attacks such as screenshot capturing. You must specify the Params, Output, and Message parameters.
//
// - This operation is available only in the China (Shanghai) region.
//
// - This operation is an [asynchronous operation](https://help.aliyun.com/document_detail/3027615.html). After you submit a job, the system returns a job ID. The job is not completed immediately and is queued for asynchronous execution in the background. The final result is returned through a callback notification.
//
// @param request - SubmitImageCopyrightRequest
//
// @return SubmitImageCopyrightResponse
func (client *Client) SubmitImageCopyright(request *SubmitImageCopyrightRequest) (_result *SubmitImageCopyrightResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitImageCopyrightResponse{}
	_body, _err := client.SubmitImageCopyrightWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits a transcoding job. When the transcoding tasks and workflows created in the console cannot meet your business scenarios, you can call the SubmitJobs operation to perform transcoding as needed. Configure the required transcoding parameters based on your business logic.
//
// Description:
//
// - A transcoding job is an [asynchronous job](https://help.aliyun.com/document_detail/3027615.html), and its completion time is not guaranteed. After you submit a transcoding job, the job is added to an ApsaraVideo Media Processing (MPS) queue for scheduling and execution. Therefore, when the operation returns, transcoding may not be complete. After the job completes, call the [Query transcoding jobs](https://help.aliyun.com/document_detail/602836.html) operation to poll the execution result, or attach a Message Service (MNS) message to the MPS queue to receive the execution result. For more information, see <props="china">[Receive message notifications](https://help.aliyun.com/document_detail/42618.html)<props="intl">[Receive message notifications](https://www.alibabacloud.com/help/zh/apsaravideo-for-media-processing/latest/receive-message-notifications).
//
// - The maximum size of a single input file is 100 GB. If the size exceeds 100 GB, the job may fail.
//
// - To transcode an input file by using a **preset intelligent template**, you must first call the operation that submits a preset template analysis job ([SubmitAnalysisJob](https://help.aliyun.com/document_detail/29223.html)). After the analysis job succeeds, you can call the operation that queries template analysis jobs ([QueryAnalysisJobList](https://help.aliyun.com/document_detail/29224.html)) to obtain the list of available preset templates for the input file. When you submit a transcoding job, the TemplateId parameter Settings must be an available preset template ID. If the template specified in the submitted transcoding job is not in the list of available preset templates, the transcoding job fails.
//
// - To transcode an input file by using a **preset static template**, you do not need to submit a template analysis job.
//
// - If you need to use multiple accounts in MPS, you can create a Resource Access Management (RAM) user for your Alibaba Cloud account and grant permissions to the user. For more information, see [Create a RAM user and grant permissions](https://help.aliyun.com/document_detail/42841.html). If you use different Alibaba Cloud accounts to submit and query a transcoding job, the query returns no data.
//
// <props="china">- If your account has an overdue payment, the service is paused within 24 hours after the payment becomes overdue. For more information, see [Overdue payments](https://help.aliyun.com/document_detail/29203.html).
//
// - For more frequently asked questions about transcoding, see [ApsaraVideo Media Processing FAQ](https://help.aliyun.com/document_detail/38986.html).
//
// ## QPS limit
//
// The single-user queries per second (QPS) limit for this operation is 100 requests per second. If you exceed this limit, API calls are throttled. This may affect your business. Call this operation as needed. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - SubmitJobsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitJobsResponse
func (client *Client) SubmitJobsWithOptions(request *SubmitJobsRequest, runtime *dara.RuntimeOptions) (_result *SubmitJobsResponse, _err error) {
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

	if !dara.IsNil(request.OutputBucket) {
		query["OutputBucket"] = request.OutputBucket
	}

	if !dara.IsNil(request.OutputLocation) {
		query["OutputLocation"] = request.OutputLocation
	}

	if !dara.IsNil(request.Outputs) {
		query["Outputs"] = request.Outputs
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PipelineId) {
		query["PipelineId"] = request.PipelineId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitJobs"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitJobsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits a transcoding job. When the transcoding tasks and workflows created in the console cannot meet your business scenarios, you can call the SubmitJobs operation to perform transcoding as needed. Configure the required transcoding parameters based on your business logic.
//
// Description:
//
// - A transcoding job is an [asynchronous job](https://help.aliyun.com/document_detail/3027615.html), and its completion time is not guaranteed. After you submit a transcoding job, the job is added to an ApsaraVideo Media Processing (MPS) queue for scheduling and execution. Therefore, when the operation returns, transcoding may not be complete. After the job completes, call the [Query transcoding jobs](https://help.aliyun.com/document_detail/602836.html) operation to poll the execution result, or attach a Message Service (MNS) message to the MPS queue to receive the execution result. For more information, see <props="china">[Receive message notifications](https://help.aliyun.com/document_detail/42618.html)<props="intl">[Receive message notifications](https://www.alibabacloud.com/help/zh/apsaravideo-for-media-processing/latest/receive-message-notifications).
//
// - The maximum size of a single input file is 100 GB. If the size exceeds 100 GB, the job may fail.
//
// - To transcode an input file by using a **preset intelligent template**, you must first call the operation that submits a preset template analysis job ([SubmitAnalysisJob](https://help.aliyun.com/document_detail/29223.html)). After the analysis job succeeds, you can call the operation that queries template analysis jobs ([QueryAnalysisJobList](https://help.aliyun.com/document_detail/29224.html)) to obtain the list of available preset templates for the input file. When you submit a transcoding job, the TemplateId parameter Settings must be an available preset template ID. If the template specified in the submitted transcoding job is not in the list of available preset templates, the transcoding job fails.
//
// - To transcode an input file by using a **preset static template**, you do not need to submit a template analysis job.
//
// - If you need to use multiple accounts in MPS, you can create a Resource Access Management (RAM) user for your Alibaba Cloud account and grant permissions to the user. For more information, see [Create a RAM user and grant permissions](https://help.aliyun.com/document_detail/42841.html). If you use different Alibaba Cloud accounts to submit and query a transcoding job, the query returns no data.
//
// <props="china">- If your account has an overdue payment, the service is paused within 24 hours after the payment becomes overdue. For more information, see [Overdue payments](https://help.aliyun.com/document_detail/29203.html).
//
// - For more frequently asked questions about transcoding, see [ApsaraVideo Media Processing FAQ](https://help.aliyun.com/document_detail/38986.html).
//
// ## QPS limit
//
// The single-user queries per second (QPS) limit for this operation is 100 requests per second. If you exceed this limit, API calls are throttled. This may affect your business. Call this operation as needed. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - SubmitJobsRequest
//
// @return SubmitJobsResponse
func (client *Client) SubmitJobs(request *SubmitJobsRequest) (_result *SubmitJobsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitJobsResponse{}
	_body, _err := client.SubmitJobsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits a content moderation job.
//
// Description:
//
// - This is an [asynchronous operation](https://help.aliyun.com/document_detail/3027615.html). After you submit a task, the task ID is returned. The task is not yet complete at this point and enters a backend queue for asynchronous execution. The final result is sent through a callback notification. You can also proactively query the task status by calling [QueryMediaCensorJobDetail](https://help.aliyun.com/document_detail/91779.html).
//
// - The content moderation feature is currently available only in the China (Beijing), China (Shanghai), and Asia-Pacific Southeast 1 (Singapore) regions. Other regions are not supported.
//
// ## QPS limit
//
// The queries per second (QPS) limit for a single user for this operation is 100. If the limit is exceeded, API calls are throttled, which may affect your business. Call this operation as needed. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - SubmitMediaCensorJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitMediaCensorJobResponse
func (client *Client) SubmitMediaCensorJobWithOptions(request *SubmitMediaCensorJobRequest, runtime *dara.RuntimeOptions) (_result *SubmitMediaCensorJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Barrages) {
		query["Barrages"] = request.Barrages
	}

	if !dara.IsNil(request.CoverImages) {
		query["CoverImages"] = request.CoverImages
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.ExternalUrl) {
		query["ExternalUrl"] = request.ExternalUrl
	}

	if !dara.IsNil(request.Input) {
		query["Input"] = request.Input
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PipelineId) {
		query["PipelineId"] = request.PipelineId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.Title) {
		query["Title"] = request.Title
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	if !dara.IsNil(request.VideoCensorConfig) {
		query["VideoCensorConfig"] = request.VideoCensorConfig
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitMediaCensorJob"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitMediaCensorJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits a content moderation job.
//
// Description:
//
// - This is an [asynchronous operation](https://help.aliyun.com/document_detail/3027615.html). After you submit a task, the task ID is returned. The task is not yet complete at this point and enters a backend queue for asynchronous execution. The final result is sent through a callback notification. You can also proactively query the task status by calling [QueryMediaCensorJobDetail](https://help.aliyun.com/document_detail/91779.html).
//
// - The content moderation feature is currently available only in the China (Beijing), China (Shanghai), and Asia-Pacific Southeast 1 (Singapore) regions. Other regions are not supported.
//
// ## QPS limit
//
// The queries per second (QPS) limit for a single user for this operation is 100. If the limit is exceeded, API calls are throttled, which may affect your business. Call this operation as needed. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - SubmitMediaCensorJobRequest
//
// @return SubmitMediaCensorJobResponse
func (client *Client) SubmitMediaCensorJob(request *SubmitMediaCensorJobRequest) (_result *SubmitMediaCensorJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitMediaCensorJobResponse{}
	_body, _err := client.SubmitMediaCensorJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits a media information analysis job. After this operation is called, ApsaraVideo Media Processing (MPS) analyzes the input file and returns its media information.
//
// Description:
//
// - Make sure that the file is successfully uploaded to OSS before you submit a media information analysis job. Otherwise, the job fails. You can check the file upload status by **configuring OSS callback messages**.
//
// - Media information analysis jobs support synchronous and asynchronous modes.
//
// - The asynchronous mode does not guarantee timeliness. After you submit a media information analysis job, the task is added to the MPS queue for scheduling and execution. Therefore, the job may not be generated when the API response is returned. After the execution is complete, you must call the [Query media information analysis jobs](https://help.aliyun.com/document_detail/602828.html) operation to poll the execution result, or bind an MNS message to the MPS queue to receive the execution result. For more information, see <props="china">[Receive message notifications](https://help.aliyun.com/document_detail/42618.html)<props="intl">[Receive message notifications](https://www.alibabacloud.com/help/en/mps/receive-message-notifications/?spm=a2c63.p38356.0.0.b48576d2jxNSca).
//
// ## QPS limit
//
// The QPS limit for a single user is 50 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable frequency. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - SubmitMediaInfoJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitMediaInfoJobResponse
func (client *Client) SubmitMediaInfoJobWithOptions(request *SubmitMediaInfoJobRequest, runtime *dara.RuntimeOptions) (_result *SubmitMediaInfoJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Async) {
		query["Async"] = request.Async
	}

	if !dara.IsNil(request.Config) {
		query["Config"] = request.Config
	}

	if !dara.IsNil(request.Input) {
		query["Input"] = request.Input
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PipelineId) {
		query["PipelineId"] = request.PipelineId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitMediaInfoJob"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitMediaInfoJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits a media information analysis job. After this operation is called, ApsaraVideo Media Processing (MPS) analyzes the input file and returns its media information.
//
// Description:
//
// - Make sure that the file is successfully uploaded to OSS before you submit a media information analysis job. Otherwise, the job fails. You can check the file upload status by **configuring OSS callback messages**.
//
// - Media information analysis jobs support synchronous and asynchronous modes.
//
// - The asynchronous mode does not guarantee timeliness. After you submit a media information analysis job, the task is added to the MPS queue for scheduling and execution. Therefore, the job may not be generated when the API response is returned. After the execution is complete, you must call the [Query media information analysis jobs](https://help.aliyun.com/document_detail/602828.html) operation to poll the execution result, or bind an MNS message to the MPS queue to receive the execution result. For more information, see <props="china">[Receive message notifications](https://help.aliyun.com/document_detail/42618.html)<props="intl">[Receive message notifications](https://www.alibabacloud.com/help/en/mps/receive-message-notifications/?spm=a2c63.p38356.0.0.b48576d2jxNSca).
//
// ## QPS limit
//
// The QPS limit for a single user is 50 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable frequency. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - SubmitMediaInfoJobRequest
//
// @return SubmitMediaInfoJobResponse
func (client *Client) SubmitMediaInfoJob(request *SubmitMediaInfoJobRequest) (_result *SubmitMediaInfoJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitMediaInfoJobResponse{}
	_body, _err := client.SubmitMediaInfoJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits a smart tagging job.
//
// Description:
//
// - When you call this operation to submit a smart tagging job, you must first configure the analysis type by using a template. For more information, see [Add a template](https://help.aliyun.com/document_detail/187759.html).
//
// - The smart tagging feature is available only in the China (Beijing), China (Shanghai), and China (Hangzhou) regions.
//
// - This operation is an [asynchronous operation](https://help.aliyun.com/document_detail/3027615.html). After you submit a job, a job ID is returned. The job is not completed at this time and is queued for asynchronous execution in the background. The final result is sent by using a callback notification. You can also call the [Query smart tagging jobs](https://help.aliyun.com/document_detail/602909.html) operation to query the job status.
//
// - The default concurrency of a smart tagging MPS queue is 2. If you require a higher concurrency, <props="china">[submit a ticket](https://smartservice.console.aliyun.com/service/create-ticket?product=mts)<props="intl">[submit a ticket](https://workorder-intl.console.aliyun.com/?spm=5176.12246746.top-nav.dticket.68797bbcm8H408#/ticket/add/?productId=1232) to contact Alibaba Cloud technical support for evaluation and configuration.
//
// - Smart tagging jobs and related results are retained for 180 days and are automatically cleared after this period.
//
// ## QPS limits
//
// The queries per second (QPS) limit for a single user calling this operation is 100. If the limit is exceeded, API calls are throttled, which may affect your business. Call the operation at a reasonable frequency. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - SubmitSmarttagJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitSmarttagJobResponse
func (client *Client) SubmitSmarttagJobWithOptions(request *SubmitSmarttagJobRequest, runtime *dara.RuntimeOptions) (_result *SubmitSmarttagJobResponse, _err error) {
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

	if !dara.IsNil(request.ContentAddr) {
		query["ContentAddr"] = request.ContentAddr
	}

	if !dara.IsNil(request.ContentType) {
		query["ContentType"] = request.ContentType
	}

	if !dara.IsNil(request.Input) {
		query["Input"] = request.Input
	}

	if !dara.IsNil(request.NotifyUrl) {
		query["NotifyUrl"] = request.NotifyUrl
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.Params) {
		query["Params"] = request.Params
	}

	if !dara.IsNil(request.PipelineId) {
		query["PipelineId"] = request.PipelineId
	}

	if !dara.IsNil(request.Priority) {
		query["Priority"] = request.Priority
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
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
		Action:      dara.String("SubmitSmarttagJob"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitSmarttagJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits a smart tagging job.
//
// Description:
//
// - When you call this operation to submit a smart tagging job, you must first configure the analysis type by using a template. For more information, see [Add a template](https://help.aliyun.com/document_detail/187759.html).
//
// - The smart tagging feature is available only in the China (Beijing), China (Shanghai), and China (Hangzhou) regions.
//
// - This operation is an [asynchronous operation](https://help.aliyun.com/document_detail/3027615.html). After you submit a job, a job ID is returned. The job is not completed at this time and is queued for asynchronous execution in the background. The final result is sent by using a callback notification. You can also call the [Query smart tagging jobs](https://help.aliyun.com/document_detail/602909.html) operation to query the job status.
//
// - The default concurrency of a smart tagging MPS queue is 2. If you require a higher concurrency, <props="china">[submit a ticket](https://smartservice.console.aliyun.com/service/create-ticket?product=mts)<props="intl">[submit a ticket](https://workorder-intl.console.aliyun.com/?spm=5176.12246746.top-nav.dticket.68797bbcm8H408#/ticket/add/?productId=1232) to contact Alibaba Cloud technical support for evaluation and configuration.
//
// - Smart tagging jobs and related results are retained for 180 days and are automatically cleared after this period.
//
// ## QPS limits
//
// The queries per second (QPS) limit for a single user calling this operation is 100. If the limit is exceeded, API calls are throttled, which may affect your business. Call the operation at a reasonable frequency. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - SubmitSmarttagJobRequest
//
// @return SubmitSmarttagJobResponse
func (client *Client) SubmitSmarttagJob(request *SubmitSmarttagJobRequest) (_result *SubmitSmarttagJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitSmarttagJobResponse{}
	_body, _err := client.SubmitSmarttagJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits a snapshot job. After you call this operation, ApsaraVideo Media Processing takes snapshots and generates image sprites for the input file.
//
// Description:
//
// - The maximum size of a single input file is 100 GB. If the file size exceeds this limit, the job may fail.
//
// - Make sure that the file is uploaded to Object Storage Service (OSS) before you submit the snapshot job. Otherwise, the job fails. You can configure OSS callback messages to check the file upload status.
//
// - Snapshot jobs support synchronous and asynchronous modes.
//
//   - The synchronous mode supports only single-frame snapshots. The snapshot is generated when the API response is returned.
//
//   - The [asynchronous mode](https://help.aliyun.com/document_detail/3027615.html) does not guarantee real-time processing. After you submit a snapshot job, the task is added to an MPS queue for scheduling and execution. Therefore, the snapshot may not be generated when the API response is returned. After the job is completed, you must call the [query snapshot job result](https://help.aliyun.com/document_detail/602858.html) operation to poll the execution result, or bind an MNS message to the MPS queue to receive the execution result. For more information, see <props="china">[Receive message notifications](https://help.aliyun.com/document_detail/42618.html)<props="intl">[Receive message notifications](https://www.alibabacloud.com/help/zh/apsaravideo-for-media-processing/latest/receive-message-notifications).
//
//   - If you specify the **Interval*	- or **Num*	- parameter, the asynchronous mode is used.
//
// - Only JPG images can be generated.
//
// - For more information about snapshot FAQs, see [FAQ about snapshots](https://help.aliyun.com/document_detail/60805.html).
//
// ## QPS limits
//
// The QPS limit for a single user is 50 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - SubmitSnapshotJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitSnapshotJobResponse
func (client *Client) SubmitSnapshotJobWithOptions(request *SubmitSnapshotJobRequest, runtime *dara.RuntimeOptions) (_result *SubmitSnapshotJobResponse, _err error) {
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

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PipelineId) {
		query["PipelineId"] = request.PipelineId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.SnapshotConfig) {
		query["SnapshotConfig"] = request.SnapshotConfig
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitSnapshotJob"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitSnapshotJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits a snapshot job. After you call this operation, ApsaraVideo Media Processing takes snapshots and generates image sprites for the input file.
//
// Description:
//
// - The maximum size of a single input file is 100 GB. If the file size exceeds this limit, the job may fail.
//
// - Make sure that the file is uploaded to Object Storage Service (OSS) before you submit the snapshot job. Otherwise, the job fails. You can configure OSS callback messages to check the file upload status.
//
// - Snapshot jobs support synchronous and asynchronous modes.
//
//   - The synchronous mode supports only single-frame snapshots. The snapshot is generated when the API response is returned.
//
//   - The [asynchronous mode](https://help.aliyun.com/document_detail/3027615.html) does not guarantee real-time processing. After you submit a snapshot job, the task is added to an MPS queue for scheduling and execution. Therefore, the snapshot may not be generated when the API response is returned. After the job is completed, you must call the [query snapshot job result](https://help.aliyun.com/document_detail/602858.html) operation to poll the execution result, or bind an MNS message to the MPS queue to receive the execution result. For more information, see <props="china">[Receive message notifications](https://help.aliyun.com/document_detail/42618.html)<props="intl">[Receive message notifications](https://www.alibabacloud.com/help/zh/apsaravideo-for-media-processing/latest/receive-message-notifications).
//
//   - If you specify the **Interval*	- or **Num*	- parameter, the asynchronous mode is used.
//
// - Only JPG images can be generated.
//
// - For more information about snapshot FAQs, see [FAQ about snapshots](https://help.aliyun.com/document_detail/60805.html).
//
// ## QPS limits
//
// The QPS limit for a single user is 50 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - SubmitSnapshotJobRequest
//
// @return SubmitSnapshotJobResponse
func (client *Client) SubmitSnapshotJob(request *SubmitSnapshotJobRequest) (_result *SubmitSnapshotJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitSnapshotJobResponse{}
	_body, _err := client.SubmitSnapshotJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// The SubmitTraceAbJob operation submits a video tracing watermark A/B stream job.
//
// Description:
//
// - You can submit a video tracing watermark A/B stream job only for videos that are 3 minutes or longer. Processing shorter videos may cause the operation to fail or produce no output.
//
// - Digital watermark-related operations are currently available only in the China (Shanghai) and China (Beijing) regions.
//
// - This is an [asynchronous operation](https://help.aliyun.com/document_detail/3027615.html). After submission, the system returns a job ID and processes the job in the background. A callback notification delivers the final result. You can also call the [QueryTraceAbJob](https://help.aliyun.com/document_detail/2834788.html) operation to query the job status.
//
// @param request - SubmitTraceAbJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitTraceAbJobResponse
func (client *Client) SubmitTraceAbJobWithOptions(request *SubmitTraceAbJobRequest, runtime *dara.RuntimeOptions) (_result *SubmitTraceAbJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CallBack) {
		query["CallBack"] = request.CallBack
	}

	if !dara.IsNil(request.CipherBase64ed) {
		query["CipherBase64ed"] = request.CipherBase64ed
	}

	if !dara.IsNil(request.Input) {
		query["Input"] = request.Input
	}

	if !dara.IsNil(request.Level) {
		query["Level"] = request.Level
	}

	if !dara.IsNil(request.Output) {
		query["Output"] = request.Output
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.TotalTime) {
		query["TotalTime"] = request.TotalTime
	}

	if !dara.IsNil(request.Url) {
		query["Url"] = request.Url
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitTraceAbJob"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitTraceAbJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// The SubmitTraceAbJob operation submits a video tracing watermark A/B stream job.
//
// Description:
//
// - You can submit a video tracing watermark A/B stream job only for videos that are 3 minutes or longer. Processing shorter videos may cause the operation to fail or produce no output.
//
// - Digital watermark-related operations are currently available only in the China (Shanghai) and China (Beijing) regions.
//
// - This is an [asynchronous operation](https://help.aliyun.com/document_detail/3027615.html). After submission, the system returns a job ID and processes the job in the background. A callback notification delivers the final result. You can also call the [QueryTraceAbJob](https://help.aliyun.com/document_detail/2834788.html) operation to query the job status.
//
// @param request - SubmitTraceAbJobRequest
//
// @return SubmitTraceAbJobResponse
func (client *Client) SubmitTraceAbJob(request *SubmitTraceAbJobRequest) (_result *SubmitTraceAbJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitTraceAbJobResponse{}
	_body, _err := client.SubmitTraceAbJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits a trace watermark extraction job.
//
// Description:
//
// - Digital watermark APIs are available only in the China (Shanghai) and China (Beijing) regions.
//
// - This is an [asynchronous API](https://help.aliyun.com/document_detail/3027615.html). After you submit a job, a job ID is returned. The job is then queued for background processing. The final result is sent via a callback. You can also check the job status by calling the [Query Trace Extraction Job](https://help.aliyun.com/document_detail/2834787.html) operation.
//
// @param request - SubmitTraceExtractJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitTraceExtractJobResponse
func (client *Client) SubmitTraceExtractJobWithOptions(request *SubmitTraceExtractJobRequest, runtime *dara.RuntimeOptions) (_result *SubmitTraceExtractJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CallBack) {
		query["CallBack"] = request.CallBack
	}

	if !dara.IsNil(request.Input) {
		query["Input"] = request.Input
	}

	if !dara.IsNil(request.Params) {
		query["Params"] = request.Params
	}

	if !dara.IsNil(request.Url) {
		query["Url"] = request.Url
	}

	if !dara.IsNil(request.UserData) {
		query["UserData"] = request.UserData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitTraceExtractJob"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitTraceExtractJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits a trace watermark extraction job.
//
// Description:
//
// - Digital watermark APIs are available only in the China (Shanghai) and China (Beijing) regions.
//
// - This is an [asynchronous API](https://help.aliyun.com/document_detail/3027615.html). After you submit a job, a job ID is returned. The job is then queued for background processing. The final result is sent via a callback. You can also check the job status by calling the [Query Trace Extraction Job](https://help.aliyun.com/document_detail/2834787.html) operation.
//
// @param request - SubmitTraceExtractJobRequest
//
// @return SubmitTraceExtractJobResponse
func (client *Client) SubmitTraceExtractJob(request *SubmitTraceExtractJobRequest) (_result *SubmitTraceExtractJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitTraceExtractJobResponse{}
	_body, _err := client.SubmitTraceExtractJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits a video tracing watermark M3U8 job.
//
// Description:
//
// - Before invoking this operation, invoke the operation for committing a video tracing watermark AB stream to obtain the media ID of the processed AB stream, and then invoke this operation.
//
// - Currently, operations related to digital watermarking are supported only in the China (Shanghai) and China (Beijing) regions.
//
// - This operation is an [asynchronous operation](https://help.aliyun.com/document_detail/3027615.html). After a node is committed, a node ID is returned. The node is not completed immediately but is queued and executed asynchronously in the background. The final result is notified through a callback. You can also invoke the [Query a video tracing watermark M3U8 job](https://help.aliyun.com/document_detail/2834784.html) operation to query the node status.
//
// - The signature authentication for the M3U8 file generated by the video tracing watermark M3U8 job is valid for 24 hours starting from the completion of the job. Query the result promptly. After the signature authentication expires, the watermark information of the job cannot be queried. To obtain the watermark information after expiration, recommit the video tracing watermark M3U8 job.
//
// @param request - SubmitTraceM3u8JobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitTraceM3u8JobResponse
func (client *Client) SubmitTraceM3u8JobWithOptions(request *SubmitTraceM3u8JobRequest, runtime *dara.RuntimeOptions) (_result *SubmitTraceM3u8JobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.KeyUri) {
		query["KeyUri"] = request.KeyUri
	}

	if !dara.IsNil(request.MediaId) {
		query["MediaId"] = request.MediaId
	}

	if !dara.IsNil(request.Output) {
		query["Output"] = request.Output
	}

	if !dara.IsNil(request.Params) {
		query["Params"] = request.Params
	}

	if !dara.IsNil(request.Trace) {
		query["Trace"] = request.Trace
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitTraceM3u8Job"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitTraceM3u8JobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits a video tracing watermark M3U8 job.
//
// Description:
//
// - Before invoking this operation, invoke the operation for committing a video tracing watermark AB stream to obtain the media ID of the processed AB stream, and then invoke this operation.
//
// - Currently, operations related to digital watermarking are supported only in the China (Shanghai) and China (Beijing) regions.
//
// - This operation is an [asynchronous operation](https://help.aliyun.com/document_detail/3027615.html). After a node is committed, a node ID is returned. The node is not completed immediately but is queued and executed asynchronously in the background. The final result is notified through a callback. You can also invoke the [Query a video tracing watermark M3U8 job](https://help.aliyun.com/document_detail/2834784.html) operation to query the node status.
//
// - The signature authentication for the M3U8 file generated by the video tracing watermark M3U8 job is valid for 24 hours starting from the completion of the job. Query the result promptly. After the signature authentication expires, the watermark information of the job cannot be queried. To obtain the watermark information after expiration, recommit the video tracing watermark M3U8 job.
//
// @param request - SubmitTraceM3u8JobRequest
//
// @return SubmitTraceM3u8JobResponse
func (client *Client) SubmitTraceM3u8Job(request *SubmitTraceM3u8JobRequest) (_result *SubmitTraceM3u8JobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitTraceM3u8JobResponse{}
	_body, _err := client.SubmitTraceM3u8JobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Add labels to a custom person library or a person.
//
// Description:
//
// You can add labels to a custom person library or a person in two ways:
//
// - Specify CategoryId, and set CategoryName and CategoryDescription.
//
// - Specify PersonId, and set PersonName and PersonDescription.
//
// You can set both at the same time or set only one at a time.
//
// ## Queries per second (QPS) limit
//
// The queries per second (QPS) limit for this API is 100 requests per second per user. If you exceed this limit, your API calls will be subject to rate limiting, which may impact your business. Call the API appropriately. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - TagCustomPersonRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return TagCustomPersonResponse
func (client *Client) TagCustomPersonWithOptions(request *TagCustomPersonRequest, runtime *dara.RuntimeOptions) (_result *TagCustomPersonResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CategoryDescription) {
		query["CategoryDescription"] = request.CategoryDescription
	}

	if !dara.IsNil(request.CategoryId) {
		query["CategoryId"] = request.CategoryId
	}

	if !dara.IsNil(request.CategoryName) {
		query["CategoryName"] = request.CategoryName
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PersonDescription) {
		query["PersonDescription"] = request.PersonDescription
	}

	if !dara.IsNil(request.PersonId) {
		query["PersonId"] = request.PersonId
	}

	if !dara.IsNil(request.PersonName) {
		query["PersonName"] = request.PersonName
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("TagCustomPerson"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &TagCustomPersonResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Add labels to a custom person library or a person.
//
// Description:
//
// You can add labels to a custom person library or a person in two ways:
//
// - Specify CategoryId, and set CategoryName and CategoryDescription.
//
// - Specify PersonId, and set PersonName and PersonDescription.
//
// You can set both at the same time or set only one at a time.
//
// ## Queries per second (QPS) limit
//
// The queries per second (QPS) limit for this API is 100 requests per second per user. If you exceed this limit, your API calls will be subject to rate limiting, which may impact your business. Call the API appropriately. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - TagCustomPersonRequest
//
// @return TagCustomPersonResponse
func (client *Client) TagCustomPerson(request *TagCustomPersonRequest) (_result *TagCustomPersonResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &TagCustomPersonResponse{}
	_body, _err := client.TagCustomPersonWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Unbinds an input media bucket from the media library.
//
// Description:
//
// # Usage notes
//
// You can call this operation to unbind an input media bucket from the media library based on the name of the output media bucket.
//
// # QPS limits
//
// You can call this API operation up to 100 times per second per account. Requests that exceed this limit are dropped and you will experience service interruptions. We recommend that you take note of this limit when you call this operation. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - UnbindInputBucketRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UnbindInputBucketResponse
func (client *Client) UnbindInputBucketWithOptions(request *UnbindInputBucketRequest, runtime *dara.RuntimeOptions) (_result *UnbindInputBucketResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Bucket) {
		query["Bucket"] = request.Bucket
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.RoleArn) {
		query["RoleArn"] = request.RoleArn
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UnbindInputBucket"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UnbindInputBucketResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Unbinds an input media bucket from the media library.
//
// Description:
//
// # Usage notes
//
// You can call this operation to unbind an input media bucket from the media library based on the name of the output media bucket.
//
// # QPS limits
//
// You can call this API operation up to 100 times per second per account. Requests that exceed this limit are dropped and you will experience service interruptions. We recommend that you take note of this limit when you call this operation. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - UnbindInputBucketRequest
//
// @return UnbindInputBucketResponse
func (client *Client) UnbindInputBucket(request *UnbindInputBucketRequest) (_result *UnbindInputBucketResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UnbindInputBucketResponse{}
	_body, _err := client.UnbindInputBucketWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Detaches an output media bucket.
//
// Description:
//
// This API operation detaches the specified output media bucket by its bucket name.
//
// ## QPS limit
//
// The queries per second (QPS) limit for this API operation is 100 per user. Exceeding this limit triggers rate limiting, which may affect your business. Call this operation only as needed. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - UnbindOutputBucketRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UnbindOutputBucketResponse
func (client *Client) UnbindOutputBucketWithOptions(request *UnbindOutputBucketRequest, runtime *dara.RuntimeOptions) (_result *UnbindOutputBucketResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Bucket) {
		query["Bucket"] = request.Bucket
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UnbindOutputBucket"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UnbindOutputBucketResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Detaches an output media bucket.
//
// Description:
//
// This API operation detaches the specified output media bucket by its bucket name.
//
// ## QPS limit
//
// The queries per second (QPS) limit for this API operation is 100 per user. Exceeding this limit triggers rate limiting, which may affect your business. Call this operation only as needed. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - UnbindOutputBucketRequest
//
// @return UnbindOutputBucketResponse
func (client *Client) UnbindOutputBucket(request *UnbindOutputBucketRequest) (_result *UnbindOutputBucketResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UnbindOutputBucketResponse{}
	_body, _err := client.UnbindOutputBucketWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Unregisters a custom face or all faces under a specific custom person.
//
// Description:
//
// This operation unregisters a custom face, or all faces or the person library under a specific custom person library.
//
// ## QPS limit
//
// The QPS limit per user is 100 queries per second (QPS). If the limit is exceeded, API calls are throttled, which may affect your services. Call the operation at a reasonable frequency. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - UnregisterCustomFaceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UnregisterCustomFaceResponse
func (client *Client) UnregisterCustomFaceWithOptions(request *UnregisterCustomFaceRequest, runtime *dara.RuntimeOptions) (_result *UnregisterCustomFaceResponse, _err error) {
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

	if !dara.IsNil(request.FaceId) {
		query["FaceId"] = request.FaceId
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PersonId) {
		query["PersonId"] = request.PersonId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UnregisterCustomFace"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UnregisterCustomFaceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Unregisters a custom face or all faces under a specific custom person.
//
// Description:
//
// This operation unregisters a custom face, or all faces or the person library under a specific custom person library.
//
// ## QPS limit
//
// The QPS limit per user is 100 queries per second (QPS). If the limit is exceeded, API calls are throttled, which may affect your services. Call the operation at a reasonable frequency. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - UnregisterCustomFaceRequest
//
// @return UnregisterCustomFaceResponse
func (client *Client) UnregisterCustomFace(request *UnregisterCustomFaceRequest) (_result *UnregisterCustomFaceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UnregisterCustomFaceResponse{}
	_body, _err := client.UnregisterCustomFaceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the basic information of a media file.
//
// Description:
//
// This operation updates the basic information of a media file, including the title, description, and category. Note that this is a full update. You must specify all properties. Unspecified properties will be overwritten with null values.
//
// ## QPS limits
//
// The QPS limit for a single user is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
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
	if !dara.IsNil(request.CateId) {
		query["CateId"] = request.CateId
	}

	if !dara.IsNil(request.CoverURL) {
		query["CoverURL"] = request.CoverURL
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.MediaId) {
		query["MediaId"] = request.MediaId
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.Tags) {
		query["Tags"] = request.Tags
	}

	if !dara.IsNil(request.Title) {
		query["Title"] = request.Title
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateMedia"),
		Version:     dara.String("2014-06-18"),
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
// Updates the basic information of a media file.
//
// Description:
//
// This operation updates the basic information of a media file, including the title, description, and category. Note that this is a full update. You must specify all properties. Unspecified properties will be overwritten with null values.
//
// ## QPS limits
//
// The QPS limit for a single user is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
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
// Updates the category to which a media file belongs.
//
// Description:
//
// You can call this operation to update only the category of a media file. For more information about how to update all the information about a media file, see [UpdateMedia](https://help.aliyun.com/document_detail/44464.html).
//
// ### QPS limit
//
// You can call this operation up to 100 times per second per account. Requests that exceed this limit are dropped and you will experience service interruptions. We recommend that you take note of this limit when you call this operation. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - UpdateMediaCategoryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateMediaCategoryResponse
func (client *Client) UpdateMediaCategoryWithOptions(request *UpdateMediaCategoryRequest, runtime *dara.RuntimeOptions) (_result *UpdateMediaCategoryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CateId) {
		query["CateId"] = request.CateId
	}

	if !dara.IsNil(request.MediaId) {
		query["MediaId"] = request.MediaId
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateMediaCategory"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateMediaCategoryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the category to which a media file belongs.
//
// Description:
//
// You can call this operation to update only the category of a media file. For more information about how to update all the information about a media file, see [UpdateMedia](https://help.aliyun.com/document_detail/44464.html).
//
// ### QPS limit
//
// You can call this operation up to 100 times per second per account. Requests that exceed this limit are dropped and you will experience service interruptions. We recommend that you take note of this limit when you call this operation. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - UpdateMediaCategoryRequest
//
// @return UpdateMediaCategoryResponse
func (client *Client) UpdateMediaCategory(request *UpdateMediaCategoryRequest) (_result *UpdateMediaCategoryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateMediaCategoryResponse{}
	_body, _err := client.UpdateMediaCategoryWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the thumbnail of a media file.
//
// Description:
//
// You can call this operation to update only the thumbnail of a media file. For more information about how to update all the information about a media file, see [UpdateMedia](https://help.aliyun.com/document_detail/44464.html).
//
// ## Limits on QPS
//
// You can call this operation up to 100 times per second. If the number of calls per second exceeds the limit, throttling is triggered. As a result, your business may be affected. We recommend that you take note of the limit when you call this operation. For more information, see [QPS limits](https://www.alibabacloud.com/help/en/apsaravideo-for-media-processing/latest/qps-limit).
//
// @param request - UpdateMediaCoverRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateMediaCoverResponse
func (client *Client) UpdateMediaCoverWithOptions(request *UpdateMediaCoverRequest, runtime *dara.RuntimeOptions) (_result *UpdateMediaCoverResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CoverURL) {
		query["CoverURL"] = request.CoverURL
	}

	if !dara.IsNil(request.MediaId) {
		query["MediaId"] = request.MediaId
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateMediaCover"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateMediaCoverResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the thumbnail of a media file.
//
// Description:
//
// You can call this operation to update only the thumbnail of a media file. For more information about how to update all the information about a media file, see [UpdateMedia](https://help.aliyun.com/document_detail/44464.html).
//
// ## Limits on QPS
//
// You can call this operation up to 100 times per second. If the number of calls per second exceeds the limit, throttling is triggered. As a result, your business may be affected. We recommend that you take note of the limit when you call this operation. For more information, see [QPS limits](https://www.alibabacloud.com/help/en/apsaravideo-for-media-processing/latest/qps-limit).
//
// @param request - UpdateMediaCoverRequest
//
// @return UpdateMediaCoverResponse
func (client *Client) UpdateMediaCover(request *UpdateMediaCoverRequest) (_result *UpdateMediaCoverResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateMediaCoverResponse{}
	_body, _err := client.UpdateMediaCoverWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the publishing status of a media file.
//
// Description:
//
// The published state indicates that the access control list (ACL) of media playback resources and snapshot files is set to inherit the ACL of the bucket to which they belong. The unpublished state indicates that the ACL of media playback resources and snapshot files is set to private.
//
// ### QPS limit
//
// You can call this operation up to 100 times per second per account. Requests that exceed this limit are dropped and you will experience service interruptions. We recommend that you take note of this limit when you call this operation. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - UpdateMediaPublishStateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateMediaPublishStateResponse
func (client *Client) UpdateMediaPublishStateWithOptions(request *UpdateMediaPublishStateRequest, runtime *dara.RuntimeOptions) (_result *UpdateMediaPublishStateResponse, _err error) {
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

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.Publish) {
		query["Publish"] = request.Publish
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateMediaPublishState"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateMediaPublishStateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the publishing status of a media file.
//
// Description:
//
// The published state indicates that the access control list (ACL) of media playback resources and snapshot files is set to inherit the ACL of the bucket to which they belong. The unpublished state indicates that the ACL of media playback resources and snapshot files is set to private.
//
// ### QPS limit
//
// You can call this operation up to 100 times per second per account. Requests that exceed this limit are dropped and you will experience service interruptions. We recommend that you take note of this limit when you call this operation. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - UpdateMediaPublishStateRequest
//
// @return UpdateMediaPublishStateResponse
func (client *Client) UpdateMediaPublishState(request *UpdateMediaPublishStateRequest) (_result *UpdateMediaPublishStateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateMediaPublishStateResponse{}
	_body, _err := client.UpdateMediaPublishStateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates a media workflow.
//
// Description:
//
// - This operation updates the topology of a media workflow. To update the trigger mode of a media workflow, see [Update the trigger mode of a media workflow](https://help.aliyun.com/document_detail/70372.html).
//
// - After a workflow is deleted or disabled, the workflow becomes unavailable. In this case, if you upload a file to the Object Storage Service (OSS) bucket path specified by the workflow, the workflow is not automatically triggered.
//
// <props="china">
//
//	Notice: Deleting or disabling a workflow does not affect submitted jobs. If you delete or disable a workflow after submitting a job, jobs that have entered the processing queue cannot be canceled. These jobs are executed as usual and you are charged for the execution.
//
// ## QPS limit
//
// The QPS limit for a single user is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - UpdateMediaWorkflowRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateMediaWorkflowResponse
func (client *Client) UpdateMediaWorkflowWithOptions(request *UpdateMediaWorkflowRequest, runtime *dara.RuntimeOptions) (_result *UpdateMediaWorkflowResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.MediaWorkflowId) {
		query["MediaWorkflowId"] = request.MediaWorkflowId
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.Topology) {
		query["Topology"] = request.Topology
	}

	if !dara.IsNil(request.TriggerMode) {
		query["TriggerMode"] = request.TriggerMode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateMediaWorkflow"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateMediaWorkflowResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a media workflow.
//
// Description:
//
// - This operation updates the topology of a media workflow. To update the trigger mode of a media workflow, see [Update the trigger mode of a media workflow](https://help.aliyun.com/document_detail/70372.html).
//
// - After a workflow is deleted or disabled, the workflow becomes unavailable. In this case, if you upload a file to the Object Storage Service (OSS) bucket path specified by the workflow, the workflow is not automatically triggered.
//
// <props="china">
//
//	Notice: Deleting or disabling a workflow does not affect submitted jobs. If you delete or disable a workflow after submitting a job, jobs that have entered the processing queue cannot be canceled. These jobs are executed as usual and you are charged for the execution.
//
// ## QPS limit
//
// The QPS limit for a single user is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - UpdateMediaWorkflowRequest
//
// @return UpdateMediaWorkflowResponse
func (client *Client) UpdateMediaWorkflow(request *UpdateMediaWorkflowRequest) (_result *UpdateMediaWorkflowResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateMediaWorkflowResponse{}
	_body, _err := client.UpdateMediaWorkflowWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the trigger mode of a media workflow.
//
// Description:
//
// This operation only modifies the trigger mode of a workflow. To modify other information, refer to [Update a media workflow](https://help.aliyun.com/document_detail/44438.html).
//
// ## QPS limit
//
// The QPS limit per user is 100 calls per second. If this limit is exceeded, API calls are throttled, which may affect your services. Call the API at a reasonable frequency. For more information, refer to [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - UpdateMediaWorkflowTriggerModeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateMediaWorkflowTriggerModeResponse
func (client *Client) UpdateMediaWorkflowTriggerModeWithOptions(request *UpdateMediaWorkflowTriggerModeRequest, runtime *dara.RuntimeOptions) (_result *UpdateMediaWorkflowTriggerModeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.MediaWorkflowId) {
		query["MediaWorkflowId"] = request.MediaWorkflowId
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.TriggerMode) {
		query["TriggerMode"] = request.TriggerMode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateMediaWorkflowTriggerMode"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateMediaWorkflowTriggerModeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the trigger mode of a media workflow.
//
// Description:
//
// This operation only modifies the trigger mode of a workflow. To modify other information, refer to [Update a media workflow](https://help.aliyun.com/document_detail/44438.html).
//
// ## QPS limit
//
// The QPS limit per user is 100 calls per second. If this limit is exceeded, API calls are throttled, which may affect your services. Call the API at a reasonable frequency. For more information, refer to [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - UpdateMediaWorkflowTriggerModeRequest
//
// @return UpdateMediaWorkflowTriggerModeResponse
func (client *Client) UpdateMediaWorkflowTriggerMode(request *UpdateMediaWorkflowTriggerModeRequest) (_result *UpdateMediaWorkflowTriggerModeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateMediaWorkflowTriggerModeResponse{}
	_body, _err := client.UpdateMediaWorkflowTriggerModeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Update an MPS queue.
//
// Description:
//
// - This API allows you to modify the name, status, and notification settings of a specified MPS queue.
//
// - If an MPS queue is paused, any pipeline or individual job (such as automated review or media fingerprint) that uses this paused queue will fail and cannot proceed.
//
// <props="china">
//
//	Notice: Pausing an MPS queue does not affect jobs already submitted. If an MPS queue is shut down after a job is submitted, any job already queued for processing cannot be canceled and will execute normally, incurring the corresponding fee.
//
// ## Queries per second (QPS) limit
//
// The QPS limit for this API is 100 requests per second per user. If this limit is exceeded, API calls will be rate-limited, which may impact your business operations. Please invoke the API appropriately. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - UpdatePipelineRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdatePipelineResponse
func (client *Client) UpdatePipelineWithOptions(request *UpdatePipelineRequest, runtime *dara.RuntimeOptions) (_result *UpdatePipelineResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ExtendConfig) {
		query["ExtendConfig"] = request.ExtendConfig
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.NotifyConfig) {
		query["NotifyConfig"] = request.NotifyConfig
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PipelineId) {
		query["PipelineId"] = request.PipelineId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.Role) {
		query["Role"] = request.Role
	}

	if !dara.IsNil(request.State) {
		query["State"] = request.State
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdatePipeline"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdatePipelineResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Update an MPS queue.
//
// Description:
//
// - This API allows you to modify the name, status, and notification settings of a specified MPS queue.
//
// - If an MPS queue is paused, any pipeline or individual job (such as automated review or media fingerprint) that uses this paused queue will fail and cannot proceed.
//
// <props="china">
//
//	Notice: Pausing an MPS queue does not affect jobs already submitted. If an MPS queue is shut down after a job is submitted, any job already queued for processing cannot be canceled and will execute normally, incurring the corresponding fee.
//
// ## Queries per second (QPS) limit
//
// The QPS limit for this API is 100 requests per second per user. If this limit is exceeded, API calls will be rate-limited, which may impact your business operations. Please invoke the API appropriately. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - UpdatePipelineRequest
//
// @return UpdatePipelineResponse
func (client *Client) UpdatePipeline(request *UpdatePipelineRequest) (_result *UpdatePipelineResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdatePipelineResponse{}
	_body, _err := client.UpdatePipelineWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the analysis template of a smart tag job.
//
// Description:
//
// The template updated by this operation specifies the analysis algorithm for a smart tag job. You can combine different parameters based on your business requirements.
//
// ## QPS limit
//
// The QPS limit for a single user is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your services. Make API calls at a reasonable frequency. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - UpdateSmarttagTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateSmarttagTemplateResponse
func (client *Client) UpdateSmarttagTemplateWithOptions(request *UpdateSmarttagTemplateRequest, runtime *dara.RuntimeOptions) (_result *UpdateSmarttagTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AnalyseTypes) {
		query["AnalyseTypes"] = request.AnalyseTypes
	}

	if !dara.IsNil(request.FaceCategoryIds) {
		query["FaceCategoryIds"] = request.FaceCategoryIds
	}

	if !dara.IsNil(request.FaceCustomParamsConfig) {
		query["FaceCustomParamsConfig"] = request.FaceCustomParamsConfig
	}

	if !dara.IsNil(request.Industry) {
		query["Industry"] = request.Industry
	}

	if !dara.IsNil(request.IsDefault) {
		query["IsDefault"] = request.IsDefault
	}

	if !dara.IsNil(request.KeywordConfig) {
		query["KeywordConfig"] = request.KeywordConfig
	}

	if !dara.IsNil(request.KnowledgeConfig) {
		query["KnowledgeConfig"] = request.KnowledgeConfig
	}

	if !dara.IsNil(request.LabelType) {
		query["LabelType"] = request.LabelType
	}

	if !dara.IsNil(request.LabelVersion) {
		query["LabelVersion"] = request.LabelVersion
	}

	if !dara.IsNil(request.LandmarkGroupIds) {
		query["LandmarkGroupIds"] = request.LandmarkGroupIds
	}

	if !dara.IsNil(request.ObjectGroupIds) {
		query["ObjectGroupIds"] = request.ObjectGroupIds
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.Scene) {
		query["Scene"] = request.Scene
	}

	if !dara.IsNil(request.TemplateConfig) {
		query["TemplateConfig"] = request.TemplateConfig
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	if !dara.IsNil(request.TemplateName) {
		query["TemplateName"] = request.TemplateName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateSmarttagTemplate"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateSmarttagTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the analysis template of a smart tag job.
//
// Description:
//
// The template updated by this operation specifies the analysis algorithm for a smart tag job. You can combine different parameters based on your business requirements.
//
// ## QPS limit
//
// The QPS limit for a single user is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your services. Make API calls at a reasonable frequency. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - UpdateSmarttagTemplateRequest
//
// @return UpdateSmarttagTemplateResponse
func (client *Client) UpdateSmarttagTemplate(request *UpdateSmarttagTemplateRequest) (_result *UpdateSmarttagTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateSmarttagTemplateResponse{}
	_body, _err := client.UpdateSmarttagTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the settings of a custom transcoding template.
//
// Description:
//
// If a job in the Submitted state is configured to use this custom template, the corresponding transcoding template information cannot be updated.
//
// ## QPS limits
//
// The QPS limit for a single user is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your services. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - UpdateTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateTemplateResponse
func (client *Client) UpdateTemplateWithOptions(request *UpdateTemplateRequest, runtime *dara.RuntimeOptions) (_result *UpdateTemplateResponse, _err error) {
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

	if !dara.IsNil(request.Container) {
		query["Container"] = request.Container
	}

	if !dara.IsNil(request.MuxConfig) {
		query["MuxConfig"] = request.MuxConfig
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	if !dara.IsNil(request.TransConfig) {
		query["TransConfig"] = request.TransConfig
	}

	if !dara.IsNil(request.Video) {
		query["Video"] = request.Video
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateTemplate"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the settings of a custom transcoding template.
//
// Description:
//
// If a job in the Submitted state is configured to use this custom template, the corresponding transcoding template information cannot be updated.
//
// ## QPS limits
//
// The QPS limit for a single user is 100 calls per second. If the limit is exceeded, API calls are throttled, which may affect your services. Make API calls at a reasonable rate. For more information, see [QPS limits](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - UpdateTemplateRequest
//
// @return UpdateTemplateResponse
func (client *Client) UpdateTemplate(request *UpdateTemplateRequest) (_result *UpdateTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateTemplateResponse{}
	_body, _err := client.UpdateTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the name and configurations of the specified watermark template.
//
// Description:
//
//	  You can call this operation to update the information about a watermark template based on the ID of the watermark template. For example, you can update the name and configurations of a watermark template.
//
//		- A watermark template cannot be updated if it is being used by a job that has been submitted.
//
// ### QPS limit
//
// You can call this operation up to 100 times per second per account. Requests that exceed this limit are dropped and you will experience service interruptions. We recommend that you take note of this limit when you call this operation. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - UpdateWaterMarkTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateWaterMarkTemplateResponse
func (client *Client) UpdateWaterMarkTemplateWithOptions(request *UpdateWaterMarkTemplateRequest, runtime *dara.RuntimeOptions) (_result *UpdateWaterMarkTemplateResponse, _err error) {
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

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.WaterMarkTemplateId) {
		query["WaterMarkTemplateId"] = request.WaterMarkTemplateId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateWaterMarkTemplate"),
		Version:     dara.String("2014-06-18"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateWaterMarkTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the name and configurations of the specified watermark template.
//
// Description:
//
//	  You can call this operation to update the information about a watermark template based on the ID of the watermark template. For example, you can update the name and configurations of a watermark template.
//
//		- A watermark template cannot be updated if it is being used by a job that has been submitted.
//
// ### QPS limit
//
// You can call this operation up to 100 times per second per account. Requests that exceed this limit are dropped and you will experience service interruptions. We recommend that you take note of this limit when you call this operation. For more information, see [QPS limit](https://help.aliyun.com/document_detail/342832.html).
//
// @param request - UpdateWaterMarkTemplateRequest
//
// @return UpdateWaterMarkTemplateResponse
func (client *Client) UpdateWaterMarkTemplate(request *UpdateWaterMarkTemplateRequest) (_result *UpdateWaterMarkTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateWaterMarkTemplateResponse{}
	_body, _err := client.UpdateWaterMarkTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}
