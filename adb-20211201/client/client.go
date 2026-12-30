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
	client.ProductId = dara.String("adb")
	gatewayClient, _err := gatewayclient.NewClient()
	if _err != nil {
		return _err
	}

	client.Spi = gatewayClient
	client.EndpointRule = dara.String("regional")
	client.EndpointMap = map[string]*string{
		"cn-qingdao":                  dara.String("adb.aliyuncs.com"),
		"cn-beijing":                  dara.String("adb.aliyuncs.com"),
		"cn-hangzhou":                 dara.String("adb.aliyuncs.com"),
		"cn-shanghai":                 dara.String("adb.aliyuncs.com"),
		"cn-shenzhen":                 dara.String("adb.aliyuncs.com"),
		"cn-hongkong":                 dara.String("adb.aliyuncs.com"),
		"ap-southeast-1":              dara.String("adb.aliyuncs.com"),
		"us-west-1":                   dara.String("adb.aliyuncs.com"),
		"us-east-1":                   dara.String("adb.aliyuncs.com"),
		"cn-hangzhou-finance":         dara.String("adb.aliyuncs.com"),
		"cn-north-2-gov-1":            dara.String("adb.aliyuncs.com"),
		"ap-northeast-2-pop":          dara.String("adb.ap-northeast-1.aliyuncs.com"),
		"cn-beijing-finance-1":        dara.String("adb.aliyuncs.com"),
		"cn-beijing-finance-pop":      dara.String("adb.aliyuncs.com"),
		"cn-beijing-gov-1":            dara.String("adb.aliyuncs.com"),
		"cn-beijing-nu16-b01":         dara.String("adb.aliyuncs.com"),
		"cn-edge-1":                   dara.String("adb.aliyuncs.com"),
		"cn-fujian":                   dara.String("adb.aliyuncs.com"),
		"cn-haidian-cm12-c01":         dara.String("adb.aliyuncs.com"),
		"cn-hangzhou-bj-b01":          dara.String("adb.aliyuncs.com"),
		"cn-hangzhou-internal-prod-1": dara.String("adb.aliyuncs.com"),
		"cn-hangzhou-internal-test-1": dara.String("adb.aliyuncs.com"),
		"cn-hangzhou-internal-test-2": dara.String("adb.aliyuncs.com"),
		"cn-hangzhou-internal-test-3": dara.String("adb.aliyuncs.com"),
		"cn-hangzhou-test-306":        dara.String("adb.aliyuncs.com"),
		"cn-hongkong-finance-pop":     dara.String("adb.aliyuncs.com"),
		"cn-qingdao-nebula":           dara.String("adb.aliyuncs.com"),
		"cn-shanghai-et15-b01":        dara.String("adb.aliyuncs.com"),
		"cn-shanghai-et2-b01":         dara.String("adb.aliyuncs.com"),
		"cn-shanghai-finance-1":       dara.String("adb.aliyuncs.com"),
		"cn-shanghai-inner":           dara.String("adb.aliyuncs.com"),
		"cn-shanghai-internal-test-1": dara.String("adb.aliyuncs.com"),
		"cn-shenzhen-finance-1":       dara.String("adb.aliyuncs.com"),
		"cn-shenzhen-inner":           dara.String("adb.aliyuncs.com"),
		"cn-shenzhen-st4-d01":         dara.String("adb.aliyuncs.com"),
		"cn-shenzhen-su18-b01":        dara.String("adb.aliyuncs.com"),
		"cn-wuhan":                    dara.String("adb.aliyuncs.com"),
		"cn-yushanfang":               dara.String("adb.aliyuncs.com"),
		"cn-zhangbei-na61-b01":        dara.String("adb.aliyuncs.com"),
		"cn-zhangjiakou-na62-a01":     dara.String("adb.aliyuncs.com"),
		"cn-zhengzhou-nebula-1":       dara.String("adb.aliyuncs.com"),
		"eu-west-1-oxs":               dara.String("adb.ap-northeast-1.aliyuncs.com"),
		"me-east-1":                   dara.String("adb.ap-northeast-1.aliyuncs.com"),
		"rus-west-1-pop":              dara.String("adb.ap-northeast-1.aliyuncs.com"),
	}
	_err = client.CheckConfig(config)
	if _err != nil {
		return _err
	}
	client.Endpoint, _err = client.GetEndpoint(dara.String("adb"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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
// Adds a document to a knowledge base.
//
// @param request - AddKnowledgeFileRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddKnowledgeFileResponse
func (client *Client) AddKnowledgeFileWithOptions(request *AddKnowledgeFileRequest, runtime *dara.RuntimeOptions) (_result *AddKnowledgeFileResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.FileLocation) {
		query["FileLocation"] = request.FileLocation
	}

	if !dara.IsNil(request.FileType) {
		query["FileType"] = request.FileType
	}

	if !dara.IsNil(request.IsDir) {
		query["IsDir"] = request.IsDir
	}

	if !dara.IsNil(request.Priority) {
		query["Priority"] = request.Priority
	}

	if !dara.IsNil(request.Tags) {
		query["Tags"] = request.Tags
	}

	if !dara.IsNil(request.UploadUser) {
		query["UploadUser"] = request.UploadUser
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddKnowledgeFile"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddKnowledgeFileResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds a document to a knowledge base.
//
// @param request - AddKnowledgeFileRequest
//
// @return AddKnowledgeFileResponse
func (client *Client) AddKnowledgeFile(request *AddKnowledgeFileRequest) (_result *AddKnowledgeFileResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddKnowledgeFileResponse{}
	_body, _err := client.AddKnowledgeFileWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Adds tags to a knowledge base document.
//
// @param request - AddKnowledgeTagsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddKnowledgeTagsResponse
func (client *Client) AddKnowledgeTagsWithOptions(request *AddKnowledgeTagsRequest, runtime *dara.RuntimeOptions) (_result *AddKnowledgeTagsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.FileId) {
		query["FileId"] = request.FileId
	}

	if !dara.IsNil(request.FileLocation) {
		query["FileLocation"] = request.FileLocation
	}

	if !dara.IsNil(request.Tags) {
		query["Tags"] = request.Tags
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddKnowledgeTags"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddKnowledgeTagsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds tags to a knowledge base document.
//
// @param request - AddKnowledgeTagsRequest
//
// @return AddKnowledgeTagsResponse
func (client *Client) AddKnowledgeTags(request *AddKnowledgeTagsRequest) (_result *AddKnowledgeTagsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddKnowledgeTagsResponse{}
	_body, _err := client.AddKnowledgeTagsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Adds authorized users to a knowledge base document.
//
// @param request - AddKnowledgeUploadUserRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddKnowledgeUploadUserResponse
func (client *Client) AddKnowledgeUploadUserWithOptions(request *AddKnowledgeUploadUserRequest, runtime *dara.RuntimeOptions) (_result *AddKnowledgeUploadUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.FileId) {
		query["FileId"] = request.FileId
	}

	if !dara.IsNil(request.FileLocation) {
		query["FileLocation"] = request.FileLocation
	}

	if !dara.IsNil(request.Users) {
		query["Users"] = request.Users
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddKnowledgeUploadUser"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddKnowledgeUploadUserResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds authorized users to a knowledge base document.
//
// @param request - AddKnowledgeUploadUserRequest
//
// @return AddKnowledgeUploadUserResponse
func (client *Client) AddKnowledgeUploadUser(request *AddKnowledgeUploadUserRequest) (_result *AddKnowledgeUploadUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddKnowledgeUploadUserResponse{}
	_body, _err := client.AddKnowledgeUploadUserWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Applies for a public network connection endpoint for a cluster.
//
// Description:
//
// For the service registration endpoint of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - AllocateClusterPublicConnectionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AllocateClusterPublicConnectionResponse
func (client *Client) AllocateClusterPublicConnectionWithOptions(request *AllocateClusterPublicConnectionRequest, runtime *dara.RuntimeOptions) (_result *AllocateClusterPublicConnectionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConnectionStringPrefix) {
		query["ConnectionStringPrefix"] = request.ConnectionStringPrefix
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Engine) {
		query["Engine"] = request.Engine
	}

	if !dara.IsNil(request.ResourceGroupName) {
		query["ResourceGroupName"] = request.ResourceGroupName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AllocateClusterPublicConnection"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AllocateClusterPublicConnectionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Applies for a public network connection endpoint for a cluster.
//
// Description:
//
// For the service registration endpoint of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - AllocateClusterPublicConnectionRequest
//
// @return AllocateClusterPublicConnectionResponse
func (client *Client) AllocateClusterPublicConnection(request *AllocateClusterPublicConnectionRequest) (_result *AllocateClusterPublicConnectionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AllocateClusterPublicConnectionResponse{}
	_body, _err := client.AllocateClusterPublicConnectionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Applies one of the optimization suggestions.
//
// Description:
//
// For the service registration address of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - ApplyAdviceByIdRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ApplyAdviceByIdResponse
func (client *Client) ApplyAdviceByIdWithOptions(request *ApplyAdviceByIdRequest, runtime *dara.RuntimeOptions) (_result *ApplyAdviceByIdResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AdviceDate) {
		query["AdviceDate"] = request.AdviceDate
	}

	if !dara.IsNil(request.AdviceId) {
		query["AdviceId"] = request.AdviceId
	}

	if !dara.IsNil(request.ApplyType) {
		query["ApplyType"] = request.ApplyType
	}

	if !dara.IsNil(request.BuildImmediately) {
		query["BuildImmediately"] = request.BuildImmediately
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ApplyAdviceById"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ApplyAdviceByIdResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Applies one of the optimization suggestions.
//
// Description:
//
// For the service registration address of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - ApplyAdviceByIdRequest
//
// @return ApplyAdviceByIdResponse
func (client *Client) ApplyAdviceById(request *ApplyAdviceByIdRequest) (_result *ApplyAdviceByIdResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ApplyAdviceByIdResponse{}
	_body, _err := client.ApplyAdviceByIdWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a VPC elastic network interface (ENI) for a cluster.
//
// Description:
//
// For the endpoint of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - AttachUserENIRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AttachUserENIResponse
func (client *Client) AttachUserENIWithOptions(request *AttachUserENIRequest, runtime *dara.RuntimeOptions) (_result *AttachUserENIResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AttachUserENI"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AttachUserENIResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a VPC elastic network interface (ENI) for a cluster.
//
// Description:
//
// For the endpoint of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - AttachUserENIRequest
//
// @return AttachUserENIResponse
func (client *Client) AttachUserENI(request *AttachUserENIRequest) (_result *AttachUserENIResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AttachUserENIResponse{}
	_body, _err := client.AttachUserENIWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Applies optimization suggestions in batches.
//
// Description:
//
// For the service registration address of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - BatchApplyAdviceByIdListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BatchApplyAdviceByIdListResponse
func (client *Client) BatchApplyAdviceByIdListWithOptions(request *BatchApplyAdviceByIdListRequest, runtime *dara.RuntimeOptions) (_result *BatchApplyAdviceByIdListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AdviceDate) {
		query["AdviceDate"] = request.AdviceDate
	}

	if !dara.IsNil(request.AdviceIdList) {
		query["AdviceIdList"] = request.AdviceIdList
	}

	if !dara.IsNil(request.ApplyType) {
		query["ApplyType"] = request.ApplyType
	}

	if !dara.IsNil(request.BuildImmediately) {
		query["BuildImmediately"] = request.BuildImmediately
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("BatchApplyAdviceByIdList"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &BatchApplyAdviceByIdListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Applies optimization suggestions in batches.
//
// Description:
//
// For the service registration address of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - BatchApplyAdviceByIdListRequest
//
// @return BatchApplyAdviceByIdListResponse
func (client *Client) BatchApplyAdviceByIdList(request *BatchApplyAdviceByIdListRequest) (_result *BatchApplyAdviceByIdListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &BatchApplyAdviceByIdListResponse{}
	_body, _err := client.BatchApplyAdviceByIdListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Attaches a Resource Access Management (RAM) user to a standard database account of a cluster.
//
// Description:
//
// For the service registration endpoint of this service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param tmpReq - BindAccountRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BindAccountResponse
func (client *Client) BindAccountWithOptions(tmpReq *BindAccountRequest, runtime *dara.RuntimeOptions) (_result *BindAccountResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &BindAccountShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.RamUserList) {
		request.RamUserListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.RamUserList, dara.String("RamUserList"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AccountName) {
		query["AccountName"] = request.AccountName
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RamUser) {
		query["RamUser"] = request.RamUser
	}

	if !dara.IsNil(request.RamUserListShrink) {
		query["RamUserList"] = request.RamUserListShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("BindAccount"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &BindAccountResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Attaches a Resource Access Management (RAM) user to a standard database account of a cluster.
//
// Description:
//
// For the service registration endpoint of this service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - BindAccountRequest
//
// @return BindAccountResponse
func (client *Client) BindAccount(request *BindAccountRequest) (_result *BindAccountResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &BindAccountResponse{}
	_body, _err := client.BindAccountWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Binds a resource group.
//
// Description:
//
// For the service registration address of the current service, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - BindDBResourceGroupWithUserRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BindDBResourceGroupWithUserResponse
func (client *Client) BindDBResourceGroupWithUserWithOptions(request *BindDBResourceGroupWithUserRequest, runtime *dara.RuntimeOptions) (_result *BindDBResourceGroupWithUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.GroupName) {
		query["GroupName"] = request.GroupName
	}

	if !dara.IsNil(request.GroupUser) {
		query["GroupUser"] = request.GroupUser
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("BindDBResourceGroupWithUser"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &BindDBResourceGroupWithUserResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Binds a resource group.
//
// Description:
//
// For the service registration address of the current service, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - BindDBResourceGroupWithUserRequest
//
// @return BindDBResourceGroupWithUserResponse
func (client *Client) BindDBResourceGroupWithUser(request *BindDBResourceGroupWithUserRequest) (_result *BindDBResourceGroupWithUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &BindDBResourceGroupWithUserResponse{}
	_body, _err := client.BindDBResourceGroupWithUserWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Cancels operator items that have not entered the publishing phase. Returns CANCELLED, TOO_LATE, or ALREADY_TERMINAL for each item. The CANCELLED status guarantees that no data is written to the customer\\"s OSS, and items that have already acquired publishing rights are not forcibly interrupted.
//
// @param request - CancelOperatorTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CancelOperatorTaskResponse
func (client *Client) CancelOperatorTaskWithOptions(request *CancelOperatorTaskRequest, runtime *dara.RuntimeOptions) (_result *CancelOperatorTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.ItemIds) {
		query["ItemIds"] = request.ItemIds
	}

	if !dara.IsNil(request.TaskId) {
		query["TaskId"] = request.TaskId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CancelOperatorTask"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CancelOperatorTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Cancels operator items that have not entered the publishing phase. Returns CANCELLED, TOO_LATE, or ALREADY_TERMINAL for each item. The CANCELLED status guarantees that no data is written to the customer\\"s OSS, and items that have already acquired publishing rights are not forcibly interrupted.
//
// @param request - CancelOperatorTaskRequest
//
// @return CancelOperatorTaskResponse
func (client *Client) CancelOperatorTask(request *CancelOperatorTaskRequest) (_result *CancelOperatorTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CancelOperatorTaskResponse{}
	_body, _err := client.CancelOperatorTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Terminates a code block in a Spark job.
//
// @param request - CancelSparkReplStatementRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CancelSparkReplStatementResponse
func (client *Client) CancelSparkReplStatementWithOptions(request *CancelSparkReplStatementRequest, runtime *dara.RuntimeOptions) (_result *CancelSparkReplStatementResponse, _err error) {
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

	if !dara.IsNil(request.SessionId) {
		body["SessionId"] = request.SessionId
	}

	if !dara.IsNil(request.StatementId) {
		body["StatementId"] = request.StatementId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CancelSparkReplStatement"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CancelSparkReplStatementResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Terminates a code block in a Spark job.
//
// @param request - CancelSparkReplStatementRequest
//
// @return CancelSparkReplStatementResponse
func (client *Client) CancelSparkReplStatement(request *CancelSparkReplStatementRequest) (_result *CancelSparkReplStatementResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CancelSparkReplStatementResponse{}
	_body, _err := client.CancelSparkReplStatementWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Cancels the execution of a Spark SQL statement.
//
// Description:
//
// - The public endpoint for the region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint for the region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// > If you encounter a 409 fault when initiating requests in China (Qingdao), China (Shenzhen), China (Guangzhou), or Hong Kong (China), contact technical support.
//
// @param request - CancelSparkWarehouseBatchSQLRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CancelSparkWarehouseBatchSQLResponse
func (client *Client) CancelSparkWarehouseBatchSQLWithOptions(request *CancelSparkWarehouseBatchSQLRequest, runtime *dara.RuntimeOptions) (_result *CancelSparkWarehouseBatchSQLResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Agency) {
		body["Agency"] = request.Agency
	}

	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.QueryId) {
		body["QueryId"] = request.QueryId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CancelSparkWarehouseBatchSQL"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CancelSparkWarehouseBatchSQLResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Cancels the execution of a Spark SQL statement.
//
// Description:
//
// - The public endpoint for the region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint for the region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// > If you encounter a 409 fault when initiating requests in China (Qingdao), China (Shenzhen), China (Guangzhou), or Hong Kong (China), contact technical support.
//
// @param request - CancelSparkWarehouseBatchSQLRequest
//
// @return CancelSparkWarehouseBatchSQLResponse
func (client *Client) CancelSparkWarehouseBatchSQL(request *CancelSparkWarehouseBatchSQLRequest) (_result *CancelSparkWarehouseBatchSQLResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CancelSparkWarehouseBatchSQLResponse{}
	_body, _err := client.CancelSparkWarehouseBatchSQLWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Cancels an SQL pattern comparison report.
//
// Description:
//
// Cancels a specified SQL pattern comparison report. You can cancel reports in the following states:
//
// - `PENDING`: Pending generation.
//
// - `RUNNING`: Generation in progress.
//
// > - Only reports with `CancelAvailable` set to `true` can be canceled.
//
// > - Completed, failed, or expired reports cannot be canceled.
//
// > - If you cancel an already canceled report again, `Canceled` still returns `true`, and `CancelTime` remains the time of the first cancellation.
//
// > - Reports are isolated by instance and Alibaba Cloud account.
//
// @param request - CancelSqlPatternCompareReportRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CancelSqlPatternCompareReportResponse
func (client *Client) CancelSqlPatternCompareReportWithOptions(request *CancelSqlPatternCompareReportRequest, runtime *dara.RuntimeOptions) (_result *CancelSqlPatternCompareReportResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ReportId) {
		query["ReportId"] = request.ReportId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CancelSqlPatternCompareReport"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CancelSqlPatternCompareReportResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Cancels an SQL pattern comparison report.
//
// Description:
//
// Cancels a specified SQL pattern comparison report. You can cancel reports in the following states:
//
// - `PENDING`: Pending generation.
//
// - `RUNNING`: Generation in progress.
//
// > - Only reports with `CancelAvailable` set to `true` can be canceled.
//
// > - Completed, failed, or expired reports cannot be canceled.
//
// > - If you cancel an already canceled report again, `Canceled` still returns `true`, and `CancelTime` remains the time of the first cancellation.
//
// > - Reports are isolated by instance and Alibaba Cloud account.
//
// @param request - CancelSqlPatternCompareReportRequest
//
// @return CancelSqlPatternCompareReportResponse
func (client *Client) CancelSqlPatternCompareReport(request *CancelSqlPatternCompareReportRequest) (_result *CancelSqlPatternCompareReportResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CancelSqlPatternCompareReportResponse{}
	_body, _err := client.CancelSqlPatternCompareReportWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Checks whether the Resource Access Management (RAM) user that invokes the API operation is attached to a cluster database account.
//
// Description:
//
// For the service registration address of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - CheckBindRamUserRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CheckBindRamUserResponse
func (client *Client) CheckBindRamUserWithOptions(request *CheckBindRamUserRequest, runtime *dara.RuntimeOptions) (_result *CheckBindRamUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CheckBindRamUser"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CheckBindRamUserResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Checks whether the Resource Access Management (RAM) user that invokes the API operation is attached to a cluster database account.
//
// Description:
//
// For the service registration address of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - CheckBindRamUserRequest
//
// @return CheckBindRamUserResponse
func (client *Client) CheckBindRamUser(request *CheckBindRamUserRequest) (_result *CheckBindRamUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CheckBindRamUserResponse{}
	_body, _err := client.CheckBindRamUserWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Checks whether the metadata discovery schema exists.
//
// @param request - CheckFormationSchemaExistsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CheckFormationSchemaExistsResponse
func (client *Client) CheckFormationSchemaExistsWithOptions(request *CheckFormationSchemaExistsRequest, runtime *dara.RuntimeOptions) (_result *CheckFormationSchemaExistsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.PrefixMode) {
		body["PrefixMode"] = request.PrefixMode
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Schema) {
		body["Schema"] = request.Schema
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CheckFormationSchemaExists"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CheckFormationSchemaExistsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Checks whether the metadata discovery schema exists.
//
// @param request - CheckFormationSchemaExistsRequest
//
// @return CheckFormationSchemaExistsResponse
func (client *Client) CheckFormationSchemaExists(request *CheckFormationSchemaExistsRequest) (_result *CheckFormationSchemaExistsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CheckFormationSchemaExistsResponse{}
	_body, _err := client.CheckFormationSchemaExistsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Checks the status of the built-in dataset.
//
// Description:
//
// For the service registration address of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - CheckSampleDataSetRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CheckSampleDataSetResponse
func (client *Client) CheckSampleDataSetWithOptions(request *CheckSampleDataSetRequest, runtime *dara.RuntimeOptions) (_result *CheckSampleDataSetResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CheckSampleDataSet"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CheckSampleDataSetResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Checks the status of the built-in dataset.
//
// Description:
//
// For the service registration address of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - CheckSampleDataSetRequest
//
// @return CheckSampleDataSetResponse
func (client *Client) CheckSampleDataSet(request *CheckSampleDataSetRequest) (_result *CheckSampleDataSetResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CheckSampleDataSetResponse{}
	_body, _err := client.CheckSampleDataSetWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables log synchronization to Simple Log Service (SLS).
//
// Description:
//
// - The public endpoint for the center: `adb.aliyuncs.com`.
//
// - The public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - CloseLogSyncToSLSRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CloseLogSyncToSLSResponse
func (client *Client) CloseLogSyncToSLSWithOptions(request *CloseLogSyncToSLSRequest, runtime *dara.RuntimeOptions) (_result *CloseLogSyncToSLSResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.LogType) {
		query["LogType"] = request.LogType
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CloseLogSyncToSLS"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CloseLogSyncToSLSResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables log synchronization to Simple Log Service (SLS).
//
// Description:
//
// - The public endpoint for the center: `adb.aliyuncs.com`.
//
// - The public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - CloseLogSyncToSLSRequest
//
// @return CloseLogSyncToSLSResponse
func (client *Client) CloseLogSyncToSLS(request *CloseLogSyncToSLSRequest) (_result *CloseLogSyncToSLSResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CloseLogSyncToSLSResponse{}
	_body, _err := client.CloseLogSyncToSLSWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Configures the Simple Log Service (SLS) or Object Storage Service (OSS) export information. The configuration is unique at the instance level and can be reused across multiple operations.
//
// @param tmpReq - ConfigureResultExportRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ConfigureResultExportResponse
func (client *Client) ConfigureResultExportWithOptions(tmpReq *ConfigureResultExportRequest, runtime *dara.RuntimeOptions) (_result *ConfigureResultExportResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ConfigureResultExportShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.OssInfo) {
		request.OssInfoShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.OssInfo, dara.String("OssInfo"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.SlsInfo) {
		request.SlsInfoShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.SlsInfo, dara.String("SlsInfo"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.ExportType) {
		body["ExportType"] = request.ExportType
	}

	if !dara.IsNil(request.OssInfoShrink) {
		body["OssInfo"] = request.OssInfoShrink
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SlsInfoShrink) {
		body["SlsInfo"] = request.SlsInfoShrink
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ConfigureResultExport"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ConfigureResultExportResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Configures the Simple Log Service (SLS) or Object Storage Service (OSS) export information. The configuration is unique at the instance level and can be reused across multiple operations.
//
// @param request - ConfigureResultExportRequest
//
// @return ConfigureResultExportResponse
func (client *Client) ConfigureResultExport(request *ConfigureResultExportRequest) (_result *ConfigureResultExportResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ConfigureResultExportResponse{}
	_body, _err := client.ConfigureResultExportWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an APS task.
//
// Description:
//
// For the service registration address of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - CreateAPSJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateAPSJobResponse
func (client *Client) CreateAPSJobWithOptions(request *CreateAPSJobRequest, runtime *dara.RuntimeOptions) (_result *CreateAPSJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ApsJobName) {
		body["ApsJobName"] = request.ApsJobName
	}

	if !dara.IsNil(request.DbList) {
		body["DbList"] = request.DbList
	}

	if !dara.IsNil(request.DestinationEndpointInstanceID) {
		body["DestinationEndpointInstanceID"] = request.DestinationEndpointInstanceID
	}

	if !dara.IsNil(request.DestinationEndpointPassword) {
		body["DestinationEndpointPassword"] = request.DestinationEndpointPassword
	}

	if !dara.IsNil(request.DestinationEndpointUserName) {
		body["DestinationEndpointUserName"] = request.DestinationEndpointUserName
	}

	if !dara.IsNil(request.PartitionList) {
		body["PartitionList"] = request.PartitionList
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SourceEndpointInstanceID) {
		body["SourceEndpointInstanceID"] = request.SourceEndpointInstanceID
	}

	if !dara.IsNil(request.SourceEndpointPassword) {
		body["SourceEndpointPassword"] = request.SourceEndpointPassword
	}

	if !dara.IsNil(request.SourceEndpointRegion) {
		body["SourceEndpointRegion"] = request.SourceEndpointRegion
	}

	if !dara.IsNil(request.SourceEndpointUserName) {
		body["SourceEndpointUserName"] = request.SourceEndpointUserName
	}

	if !dara.IsNil(request.TargetTableMode) {
		body["TargetTableMode"] = request.TargetTableMode
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateAPSJob"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateAPSJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an APS task.
//
// Description:
//
// For the service registration address of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - CreateAPSJobRequest
//
// @return CreateAPSJobResponse
func (client *Client) CreateAPSJob(request *CreateAPSJobRequest) (_result *CreateAPSJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateAPSJobResponse{}
	_body, _err := client.CreateAPSJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a database account for a cluster.
//
// Description:
//
// For the access address of the current service registration, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param tmpReq - CreateAccountRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateAccountResponse
func (client *Client) CreateAccountWithOptions(tmpReq *CreateAccountRequest, runtime *dara.RuntimeOptions) (_result *CreateAccountResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateAccountShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.PromqlInsertPrivileges) {
		request.PromqlInsertPrivilegesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.PromqlInsertPrivileges, dara.String("PromqlInsertPrivileges"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.PromqlSelectPrivileges) {
		request.PromqlSelectPrivilegesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.PromqlSelectPrivileges, dara.String("PromqlSelectPrivileges"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.RamUserList) {
		request.RamUserListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.RamUserList, dara.String("RamUserList"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AccountDescription) {
		query["AccountDescription"] = request.AccountDescription
	}

	if !dara.IsNil(request.AccountName) {
		query["AccountName"] = request.AccountName
	}

	if !dara.IsNil(request.AccountPassword) {
		query["AccountPassword"] = request.AccountPassword
	}

	if !dara.IsNil(request.AccountType) {
		query["AccountType"] = request.AccountType
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Engine) {
		query["Engine"] = request.Engine
	}

	if !dara.IsNil(request.PromqlInsertPrivilegesShrink) {
		query["PromqlInsertPrivileges"] = request.PromqlInsertPrivilegesShrink
	}

	if !dara.IsNil(request.PromqlSelectNodePercentage) {
		query["PromqlSelectNodePercentage"] = request.PromqlSelectNodePercentage
	}

	if !dara.IsNil(request.PromqlSelectPrivilegesShrink) {
		query["PromqlSelectPrivileges"] = request.PromqlSelectPrivilegesShrink
	}

	if !dara.IsNil(request.RamUserListShrink) {
		query["RamUserList"] = request.RamUserListShrink
	}

	if !dara.IsNil(request.ResourceGroupName) {
		query["ResourceGroupName"] = request.ResourceGroupName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateAccount"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateAccountResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a database account for a cluster.
//
// Description:
//
// For the access address of the current service registration, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - CreateAccountRequest
//
// @return CreateAccountResponse
func (client *Client) CreateAccount(request *CreateAccountRequest) (_result *CreateAccountResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateAccountResponse{}
	_body, _err := client.CreateAccountWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an APS replication task.
//
// @param request - CreateApsCopyWorkloadRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateApsCopyWorkloadResponse
func (client *Client) CreateApsCopyWorkloadWithOptions(request *CreateApsCopyWorkloadRequest, runtime *dara.RuntimeOptions) (_result *CreateApsCopyWorkloadResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.DatasourceId) {
		body["DatasourceId"] = request.DatasourceId
	}

	if !dara.IsNil(request.DbName) {
		body["DbName"] = request.DbName
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TableName) {
		body["TableName"] = request.TableName
	}

	if !dara.IsNil(request.WorkloadId) {
		body["WorkloadId"] = request.WorkloadId
	}

	if !dara.IsNil(request.WorkloadType) {
		body["WorkloadType"] = request.WorkloadType
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateApsCopyWorkload"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateApsCopyWorkloadResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an APS replication task.
//
// @param request - CreateApsCopyWorkloadRequest
//
// @return CreateApsCopyWorkloadResponse
func (client *Client) CreateApsCopyWorkload(request *CreateApsCopyWorkloadRequest) (_result *CreateApsCopyWorkloadResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateApsCopyWorkloadResponse{}
	_body, _err := client.CreateApsCopyWorkloadWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an APS data source.
//
// Description:
//
// For the service registration address of this service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param tmpReq - CreateApsDatasoureRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateApsDatasoureResponse
func (client *Client) CreateApsDatasoureWithOptions(tmpReq *CreateApsDatasoureRequest, runtime *dara.RuntimeOptions) (_result *CreateApsDatasoureResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateApsDatasoureShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.DatabricksInfo) {
		request.DatabricksInfoShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.DatabricksInfo, dara.String("DatabricksInfo"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.HiveInfo) {
		request.HiveInfoShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.HiveInfo, dara.String("HiveInfo"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.KafkaInfo) {
		request.KafkaInfoShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.KafkaInfo, dara.String("KafkaInfo"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.PolarDBMysqlInfo) {
		request.PolarDBMysqlInfoShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.PolarDBMysqlInfo, dara.String("PolarDBMysqlInfo"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.PolarDBXInfo) {
		request.PolarDBXInfoShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.PolarDBXInfo, dara.String("PolarDBXInfo"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.RdsMysqlInfo) {
		request.RdsMysqlInfoShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.RdsMysqlInfo, dara.String("RdsMysqlInfo"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.SlsInfo) {
		request.SlsInfoShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.SlsInfo, dara.String("SlsInfo"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.DatabricksInfoShrink) {
		body["DatabricksInfo"] = request.DatabricksInfoShrink
	}

	if !dara.IsNil(request.DatasourceDescription) {
		body["DatasourceDescription"] = request.DatasourceDescription
	}

	if !dara.IsNil(request.DatasourceName) {
		body["DatasourceName"] = request.DatasourceName
	}

	if !dara.IsNil(request.DatasourceType) {
		body["DatasourceType"] = request.DatasourceType
	}

	if !dara.IsNil(request.HiveInfoShrink) {
		body["HiveInfo"] = request.HiveInfoShrink
	}

	if !dara.IsNil(request.KafkaInfoShrink) {
		body["KafkaInfo"] = request.KafkaInfoShrink
	}

	if !dara.IsNil(request.Mode) {
		body["Mode"] = request.Mode
	}

	if !dara.IsNil(request.PolarDBMysqlInfoShrink) {
		body["PolarDBMysqlInfo"] = request.PolarDBMysqlInfoShrink
	}

	if !dara.IsNil(request.PolarDBXInfoShrink) {
		body["PolarDBXInfo"] = request.PolarDBXInfoShrink
	}

	if !dara.IsNil(request.RdsMysqlInfoShrink) {
		body["RdsMysqlInfo"] = request.RdsMysqlInfoShrink
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SlsInfoShrink) {
		body["SlsInfo"] = request.SlsInfoShrink
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateApsDatasoure"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateApsDatasoureResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an APS data source.
//
// Description:
//
// For the service registration address of this service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - CreateApsDatasoureRequest
//
// @return CreateApsDatasoureResponse
func (client *Client) CreateApsDatasoure(request *CreateApsDatasoureRequest) (_result *CreateApsDatasoureResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateApsDatasoureResponse{}
	_body, _err := client.CreateApsDatasoureWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an APS Hive task.
//
// Description:
//
// For the service registration address of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - CreateApsHiveJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateApsHiveJobResponse
func (client *Client) CreateApsHiveJobWithOptions(request *CreateApsHiveJobRequest, runtime *dara.RuntimeOptions) (_result *CreateApsHiveJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.AdvancedConfig) {
		body["AdvancedConfig"] = request.AdvancedConfig
	}

	if !dara.IsNil(request.ConflictStrategy) {
		body["ConflictStrategy"] = request.ConflictStrategy
	}

	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.DatasourceId) {
		body["DatasourceId"] = request.DatasourceId
	}

	if !dara.IsNil(request.FullComputeUnit) {
		body["FullComputeUnit"] = request.FullComputeUnit
	}

	if !dara.IsNil(request.OssLocation) {
		body["OssLocation"] = request.OssLocation
	}

	if !dara.IsNil(request.Parallelism) {
		body["Parallelism"] = request.Parallelism
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceGroup) {
		body["ResourceGroup"] = request.ResourceGroup
	}

	if !dara.IsNil(request.SyncAllowExpression) {
		body["SyncAllowExpression"] = request.SyncAllowExpression
	}

	if !dara.IsNil(request.SyncDenyExpression) {
		body["SyncDenyExpression"] = request.SyncDenyExpression
	}

	if !dara.IsNil(request.TargetType) {
		body["TargetType"] = request.TargetType
	}

	if !dara.IsNil(request.WorkloadName) {
		body["WorkloadName"] = request.WorkloadName
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateApsHiveJob"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateApsHiveJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an APS Hive task.
//
// Description:
//
// For the service registration address of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - CreateApsHiveJobRequest
//
// @return CreateApsHiveJobResponse
func (client *Client) CreateApsHiveJob(request *CreateApsHiveJobRequest) (_result *CreateApsHiveJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateApsHiveJobResponse{}
	_body, _err := client.CreateApsHiveJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an APS Kafka data lake ingestion task.
//
// @param tmpReq - CreateApsKafkaHudiJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateApsKafkaHudiJobResponse
func (client *Client) CreateApsKafkaHudiJobWithOptions(tmpReq *CreateApsKafkaHudiJobRequest, runtime *dara.RuntimeOptions) (_result *CreateApsKafkaHudiJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateApsKafkaHudiJobShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Columns) {
		request.ColumnsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Columns, dara.String("Columns"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.PartitionSpecs) {
		request.PartitionSpecsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.PartitionSpecs, dara.String("PartitionSpecs"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AcrossRole) {
		body["AcrossRole"] = request.AcrossRole
	}

	if !dara.IsNil(request.AcrossUid) {
		body["AcrossUid"] = request.AcrossUid
	}

	if !dara.IsNil(request.AdvancedConfig) {
		body["AdvancedConfig"] = request.AdvancedConfig
	}

	if !dara.IsNil(request.ColumnsShrink) {
		body["Columns"] = request.ColumnsShrink
	}

	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.DataFormatType) {
		body["DataFormatType"] = request.DataFormatType
	}

	if !dara.IsNil(request.DataOutputFormat) {
		body["DataOutputFormat"] = request.DataOutputFormat
	}

	if !dara.IsNil(request.DatasourceId) {
		body["DatasourceId"] = request.DatasourceId
	}

	if !dara.IsNil(request.DbName) {
		body["DbName"] = request.DbName
	}

	if !dara.IsNil(request.FullComputeUnit) {
		body["FullComputeUnit"] = request.FullComputeUnit
	}

	if !dara.IsNil(request.HudiAdvancedConfig) {
		body["HudiAdvancedConfig"] = request.HudiAdvancedConfig
	}

	if !dara.IsNil(request.IncrementalComputeUnit) {
		body["IncrementalComputeUnit"] = request.IncrementalComputeUnit
	}

	if !dara.IsNil(request.JsonParseLevel) {
		body["JsonParseLevel"] = request.JsonParseLevel
	}

	if !dara.IsNil(request.KafkaClusterId) {
		body["KafkaClusterId"] = request.KafkaClusterId
	}

	if !dara.IsNil(request.KafkaTopic) {
		body["KafkaTopic"] = request.KafkaTopic
	}

	if !dara.IsNil(request.LakehouseId) {
		body["LakehouseId"] = request.LakehouseId
	}

	if !dara.IsNil(request.MaxOffsetsPerTrigger) {
		body["MaxOffsetsPerTrigger"] = request.MaxOffsetsPerTrigger
	}

	if !dara.IsNil(request.OssLocation) {
		body["OssLocation"] = request.OssLocation
	}

	if !dara.IsNil(request.OutputFormat) {
		body["OutputFormat"] = request.OutputFormat
	}

	if !dara.IsNil(request.PartitionSpecsShrink) {
		body["PartitionSpecs"] = request.PartitionSpecsShrink
	}

	if !dara.IsNil(request.PrimaryKeyDefinition) {
		body["PrimaryKeyDefinition"] = request.PrimaryKeyDefinition
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceGroup) {
		body["ResourceGroup"] = request.ResourceGroup
	}

	if !dara.IsNil(request.SourceRegionId) {
		body["SourceRegionId"] = request.SourceRegionId
	}

	if !dara.IsNil(request.StartingOffsets) {
		body["StartingOffsets"] = request.StartingOffsets
	}

	if !dara.IsNil(request.TableName) {
		body["TableName"] = request.TableName
	}

	if !dara.IsNil(request.TargetGenerateRule) {
		body["TargetGenerateRule"] = request.TargetGenerateRule
	}

	if !dara.IsNil(request.TargetType) {
		body["TargetType"] = request.TargetType
	}

	if !dara.IsNil(request.WorkloadName) {
		body["WorkloadName"] = request.WorkloadName
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateApsKafkaHudiJob"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateApsKafkaHudiJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an APS Kafka data lake ingestion task.
//
// @param request - CreateApsKafkaHudiJobRequest
//
// @return CreateApsKafkaHudiJobResponse
func (client *Client) CreateApsKafkaHudiJob(request *CreateApsKafkaHudiJobRequest) (_result *CreateApsKafkaHudiJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateApsKafkaHudiJobResponse{}
	_body, _err := client.CreateApsKafkaHudiJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an APS link from SLS to an ADB data warehouse.
//
// @param tmpReq - CreateApsSlsADBJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateApsSlsADBJobResponse
func (client *Client) CreateApsSlsADBJobWithOptions(tmpReq *CreateApsSlsADBJobRequest, runtime *dara.RuntimeOptions) (_result *CreateApsSlsADBJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateApsSlsADBJobShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Columns) {
		request.ColumnsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Columns, dara.String("Columns"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.PartitionSpecs) {
		request.PartitionSpecsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.PartitionSpecs, dara.String("PartitionSpecs"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.UnixTimestampConvert) {
		request.UnixTimestampConvertShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.UnixTimestampConvert, dara.String("UnixTimestampConvert"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AcrossRole) {
		body["AcrossRole"] = request.AcrossRole
	}

	if !dara.IsNil(request.AcrossUid) {
		body["AcrossUid"] = request.AcrossUid
	}

	if !dara.IsNil(request.AdvancedConfig) {
		body["AdvancedConfig"] = request.AdvancedConfig
	}

	if !dara.IsNil(request.ColumnsShrink) {
		body["Columns"] = request.ColumnsShrink
	}

	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.DatasourceId) {
		body["DatasourceId"] = request.DatasourceId
	}

	if !dara.IsNil(request.DbName) {
		body["DbName"] = request.DbName
	}

	if !dara.IsNil(request.DirtyDataHandleMode) {
		body["DirtyDataHandleMode"] = request.DirtyDataHandleMode
	}

	if !dara.IsNil(request.DirtyDataProcessPattern) {
		body["DirtyDataProcessPattern"] = request.DirtyDataProcessPattern
	}

	if !dara.IsNil(request.ExactlyOnce) {
		body["ExactlyOnce"] = request.ExactlyOnce
	}

	if !dara.IsNil(request.FullComputeUnit) {
		body["FullComputeUnit"] = request.FullComputeUnit
	}

	if !dara.IsNil(request.HudiAdvancedConfig) {
		body["HudiAdvancedConfig"] = request.HudiAdvancedConfig
	}

	if !dara.IsNil(request.IncrementalComputeUnit) {
		body["IncrementalComputeUnit"] = request.IncrementalComputeUnit
	}

	if !dara.IsNil(request.LakehouseId) {
		body["LakehouseId"] = request.LakehouseId
	}

	if !dara.IsNil(request.MaxOffsetsPerTrigger) {
		body["MaxOffsetsPerTrigger"] = request.MaxOffsetsPerTrigger
	}

	if !dara.IsNil(request.OssLocation) {
		body["OssLocation"] = request.OssLocation
	}

	if !dara.IsNil(request.OutputFormat) {
		body["OutputFormat"] = request.OutputFormat
	}

	if !dara.IsNil(request.PartitionSpecsShrink) {
		body["PartitionSpecs"] = request.PartitionSpecsShrink
	}

	if !dara.IsNil(request.Password) {
		body["Password"] = request.Password
	}

	if !dara.IsNil(request.PrimaryKeyDefinition) {
		body["PrimaryKeyDefinition"] = request.PrimaryKeyDefinition
	}

	if !dara.IsNil(request.Project) {
		body["Project"] = request.Project
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceGroup) {
		body["ResourceGroup"] = request.ResourceGroup
	}

	if !dara.IsNil(request.SourceRegionId) {
		body["SourceRegionId"] = request.SourceRegionId
	}

	if !dara.IsNil(request.StartingOffsets) {
		body["StartingOffsets"] = request.StartingOffsets
	}

	if !dara.IsNil(request.Store) {
		body["Store"] = request.Store
	}

	if !dara.IsNil(request.TableName) {
		body["TableName"] = request.TableName
	}

	if !dara.IsNil(request.TargetGenerateRule) {
		body["TargetGenerateRule"] = request.TargetGenerateRule
	}

	if !dara.IsNil(request.TargetType) {
		body["TargetType"] = request.TargetType
	}

	if !dara.IsNil(request.UnixTimestampConvertShrink) {
		body["UnixTimestampConvert"] = request.UnixTimestampConvertShrink
	}

	if !dara.IsNil(request.UserName) {
		body["UserName"] = request.UserName
	}

	if !dara.IsNil(request.WorkloadName) {
		body["WorkloadName"] = request.WorkloadName
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateApsSlsADBJob"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateApsSlsADBJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an APS link from SLS to an ADB data warehouse.
//
// @param request - CreateApsSlsADBJobRequest
//
// @return CreateApsSlsADBJobResponse
func (client *Client) CreateApsSlsADBJob(request *CreateApsSlsADBJobRequest) (_result *CreateApsSlsADBJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateApsSlsADBJobResponse{}
	_body, _err := client.CreateApsSlsADBJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a new webhook for a specified database cluster and job type.
//
// @param tmpReq - CreateApsWebhookRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateApsWebhookResponse
func (client *Client) CreateApsWebhookWithOptions(tmpReq *CreateApsWebhookRequest, runtime *dara.RuntimeOptions) (_result *CreateApsWebhookResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateApsWebhookShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Webhook) {
		request.WebhookShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Webhook, dara.String("Webhook"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.JobType) {
		body["JobType"] = request.JobType
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.WebhookShrink) {
		body["Webhook"] = request.WebhookShrink
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateApsWebhook"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateApsWebhookResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a new webhook for a specified database cluster and job type.
//
// @param request - CreateApsWebhookRequest
//
// @return CreateApsWebhookResponse
func (client *Client) CreateApsWebhook(request *CreateApsWebhookRequest) (_result *CreateApsWebhookResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateApsWebhookResponse{}
	_body, _err := client.CreateApsWebhookWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a backup set immediately.
//
// Description:
//
// *Before you call this operation, make sure that you fully understand the billing methods and <props="china">[pricing](https://www.aliyun.com/price/product#/ads/detail/ads_pre
//
// )
//
// <props="intl">[pricing](https://www.alibabacloud.com/zh/zh/pricing-calculator?_p_lc=1#/) of AnalyticDB for MySQL.*	-
//
// Temporary backups and regular backups have the same pricing and backup set retention periods.
//
// @param request - CreateBackupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateBackupResponse
func (client *Client) CreateBackupWithOptions(request *CreateBackupRequest, runtime *dara.RuntimeOptions) (_result *CreateBackupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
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
		Action:      dara.String("CreateBackup"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateBackupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a backup set immediately.
//
// Description:
//
// *Before you call this operation, make sure that you fully understand the billing methods and <props="china">[pricing](https://www.aliyun.com/price/product#/ads/detail/ads_pre
//
// )
//
// <props="intl">[pricing](https://www.alibabacloud.com/zh/zh/pricing-calculator?_p_lc=1#/) of AnalyticDB for MySQL.*	-
//
// Temporary backups and regular backups have the same pricing and backup set retention periods.
//
// @param request - CreateBackupRequest
//
// @return CreateBackupResponse
func (client *Client) CreateBackup(request *CreateBackupRequest) (_result *CreateBackupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateBackupResponse{}
	_body, _err := client.CreateBackupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a Data Lakehouse Edition cluster.
//
// Description:
//
// For the service registration of the current service, see [Service registration](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - CreateDBClusterRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDBClusterResponse
func (client *Client) CreateDBClusterWithOptions(request *CreateDBClusterRequest, runtime *dara.RuntimeOptions) (_result *CreateDBClusterResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AINodeNumber) {
		query["AINodeNumber"] = request.AINodeNumber
	}

	if !dara.IsNil(request.AINodeSpec) {
		query["AINodeSpec"] = request.AINodeSpec
	}

	if !dara.IsNil(request.BackupSetId) {
		query["BackupSetId"] = request.BackupSetId
	}

	if !dara.IsNil(request.CloneSourceRegionId) {
		query["CloneSourceRegionId"] = request.CloneSourceRegionId
	}

	if !dara.IsNil(request.ComputeResource) {
		query["ComputeResource"] = request.ComputeResource
	}

	if !dara.IsNil(request.DBClusterDescription) {
		query["DBClusterDescription"] = request.DBClusterDescription
	}

	if !dara.IsNil(request.DBClusterNetworkType) {
		query["DBClusterNetworkType"] = request.DBClusterNetworkType
	}

	if !dara.IsNil(request.DBClusterVersion) {
		query["DBClusterVersion"] = request.DBClusterVersion
	}

	if !dara.IsNil(request.DiskEncryption) {
		query["DiskEncryption"] = request.DiskEncryption
	}

	if !dara.IsNil(request.EnableDefaultResourcePool) {
		query["EnableDefaultResourcePool"] = request.EnableDefaultResourcePool
	}

	if !dara.IsNil(request.EnableSSL) {
		query["EnableSSL"] = request.EnableSSL
	}

	if !dara.IsNil(request.KmsId) {
		query["KmsId"] = request.KmsId
	}

	if !dara.IsNil(request.PayType) {
		query["PayType"] = request.PayType
	}

	if !dara.IsNil(request.Period) {
		query["Period"] = request.Period
	}

	if !dara.IsNil(request.ProductForm) {
		query["ProductForm"] = request.ProductForm
	}

	if !dara.IsNil(request.ProductVersion) {
		query["ProductVersion"] = request.ProductVersion
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ReservedNodeCount) {
		query["ReservedNodeCount"] = request.ReservedNodeCount
	}

	if !dara.IsNil(request.ReservedNodeSize) {
		query["ReservedNodeSize"] = request.ReservedNodeSize
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.RestoreToTime) {
		query["RestoreToTime"] = request.RestoreToTime
	}

	if !dara.IsNil(request.RestoreType) {
		query["RestoreType"] = request.RestoreType
	}

	if !dara.IsNil(request.RoutingControllerNodeCountPaid) {
		query["RoutingControllerNodeCountPaid"] = request.RoutingControllerNodeCountPaid
	}

	if !dara.IsNil(request.RoutingControllerNodeSize) {
		query["RoutingControllerNodeSize"] = request.RoutingControllerNodeSize
	}

	if !dara.IsNil(request.SecondaryVSwitchId) {
		query["SecondaryVSwitchId"] = request.SecondaryVSwitchId
	}

	if !dara.IsNil(request.SecondaryZoneId) {
		query["SecondaryZoneId"] = request.SecondaryZoneId
	}

	if !dara.IsNil(request.SourceDbClusterId) {
		query["SourceDbClusterId"] = request.SourceDbClusterId
	}

	if !dara.IsNil(request.StorageResource) {
		query["StorageResource"] = request.StorageResource
	}

	if !dara.IsNil(request.Tag) {
		query["Tag"] = request.Tag
	}

	if !dara.IsNil(request.UsedTime) {
		query["UsedTime"] = request.UsedTime
	}

	if !dara.IsNil(request.VPCId) {
		query["VPCId"] = request.VPCId
	}

	if !dara.IsNil(request.VSwitchId) {
		query["VSwitchId"] = request.VSwitchId
	}

	if !dara.IsNil(request.ZoneId) {
		query["ZoneId"] = request.ZoneId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDBCluster"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDBClusterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a Data Lakehouse Edition cluster.
//
// Description:
//
// For the service registration of the current service, see [Service registration](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - CreateDBClusterRequest
//
// @return CreateDBClusterResponse
func (client *Client) CreateDBCluster(request *CreateDBClusterRequest) (_result *CreateDBClusterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateDBClusterResponse{}
	_body, _err := client.CreateDBClusterWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a resource group for a specified Enterprise Edition, Basic Edition, or Data Lakehouse Edition cluster.
//
// Description:
//
// For the service registration endpoint of the current service, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param tmpReq - CreateDBResourceGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDBResourceGroupResponse
func (client *Client) CreateDBResourceGroupWithOptions(tmpReq *CreateDBResourceGroupRequest, runtime *dara.RuntimeOptions) (_result *CreateDBResourceGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateDBResourceGroupShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.AtmConfig) {
		request.AtmConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.AtmConfig, dara.String("AtmConfig"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.EngineParams) {
		request.EngineParamsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.EngineParams, dara.String("EngineParams"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.GpuElasticPlan) {
		request.GpuElasticPlanShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.GpuElasticPlan, dara.String("GpuElasticPlan"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.RayConfig) {
		request.RayConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.RayConfig, dara.String("RayConfig"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Rules) {
		request.RulesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Rules, dara.String("Rules"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AtmConfigShrink) {
		query["AtmConfig"] = request.AtmConfigShrink
	}

	if !dara.IsNil(request.AutoStopInterval) {
		query["AutoStopInterval"] = request.AutoStopInterval
	}

	if !dara.IsNil(request.Classification) {
		query["Classification"] = request.Classification
	}

	if !dara.IsNil(request.ClusterMode) {
		query["ClusterMode"] = request.ClusterMode
	}

	if !dara.IsNil(request.ClusterSizeResource) {
		query["ClusterSizeResource"] = request.ClusterSizeResource
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.EnableSpot) {
		query["EnableSpot"] = request.EnableSpot
	}

	if !dara.IsNil(request.Engine) {
		query["Engine"] = request.Engine
	}

	if !dara.IsNil(request.EngineParamsShrink) {
		query["EngineParams"] = request.EngineParamsShrink
	}

	if !dara.IsNil(request.GpuElasticPlanShrink) {
		query["GpuElasticPlan"] = request.GpuElasticPlanShrink
	}

	if !dara.IsNil(request.GroupName) {
		query["GroupName"] = request.GroupName
	}

	if !dara.IsNil(request.GroupType) {
		query["GroupType"] = request.GroupType
	}

	if !dara.IsNil(request.MaxClusterCount) {
		query["MaxClusterCount"] = request.MaxClusterCount
	}

	if !dara.IsNil(request.MaxComputeResource) {
		query["MaxComputeResource"] = request.MaxComputeResource
	}

	if !dara.IsNil(request.MaxGpuQuantity) {
		query["MaxGpuQuantity"] = request.MaxGpuQuantity
	}

	if !dara.IsNil(request.MinClusterCount) {
		query["MinClusterCount"] = request.MinClusterCount
	}

	if !dara.IsNil(request.MinComputeResource) {
		query["MinComputeResource"] = request.MinComputeResource
	}

	if !dara.IsNil(request.MinGpuQuantity) {
		query["MinGpuQuantity"] = request.MinGpuQuantity
	}

	if !dara.IsNil(request.RayConfigShrink) {
		query["RayConfig"] = request.RayConfigShrink
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RulesShrink) {
		query["Rules"] = request.RulesShrink
	}

	if !dara.IsNil(request.ScalePolicy) {
		query["ScalePolicy"] = request.ScalePolicy
	}

	if !dara.IsNil(request.SpecName) {
		query["SpecName"] = request.SpecName
	}

	if !dara.IsNil(request.TargetResourceGroupName) {
		query["TargetResourceGroupName"] = request.TargetResourceGroupName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDBResourceGroup"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDBResourceGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a resource group for a specified Enterprise Edition, Basic Edition, or Data Lakehouse Edition cluster.
//
// Description:
//
// For the service registration endpoint of the current service, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - CreateDBResourceGroupRequest
//
// @return CreateDBResourceGroupResponse
func (client *Client) CreateDBResourceGroup(request *CreateDBResourceGroupRequest) (_result *CreateDBResourceGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateDBResourceGroupResponse{}
	_body, _err := client.CreateDBResourceGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an elastic plan for a cluster.
//
// Description:
//
// For the service registration endpoint of this service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - CreateElasticPlanRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateElasticPlanResponse
func (client *Client) CreateElasticPlanWithOptions(request *CreateElasticPlanRequest, runtime *dara.RuntimeOptions) (_result *CreateElasticPlanResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AutoScale) {
		query["AutoScale"] = request.AutoScale
	}

	if !dara.IsNil(request.CronExpression) {
		query["CronExpression"] = request.CronExpression
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.ElasticPlanName) {
		query["ElasticPlanName"] = request.ElasticPlanName
	}

	if !dara.IsNil(request.Enabled) {
		query["Enabled"] = request.Enabled
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.ResourceGroupName) {
		query["ResourceGroupName"] = request.ResourceGroupName
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.TargetSize) {
		query["TargetSize"] = request.TargetSize
	}

	if !dara.IsNil(request.Type) {
		query["Type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateElasticPlan"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateElasticPlanResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an elastic plan for a cluster.
//
// Description:
//
// For the service registration endpoint of this service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - CreateElasticPlanRequest
//
// @return CreateElasticPlanResponse
func (client *Client) CreateElasticPlan(request *CreateElasticPlanRequest) (_result *CreateElasticPlanResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateElasticPlanResponse{}
	_body, _err := client.CreateElasticPlanWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a Formation Crawler metadata discovery task in an AnalyticDB for MySQL instance.
//
// Description:
//
// ## Operation description
//
// - This operation creates a Formation Crawler metadata discovery task in an AnalyticDB for MySQL instance.
//
// - The created task configuration is not executed immediately. You must call StartFormationCrawler to start the task.
//
// - The CrawlerInfo field is a JSON string that contains the core configuration information of the task, such as the destination database name and data source type.
//
// - Note that some parameters, such as classifiers and frequency, require double JSON encoding.
//
// - The database name specified by dbName is automatically converted to lowercase by the server.
//
// - schemaChangePolicy is required. You must specify both updateRule and deleteRule.
//
// - Use the RUN_ON_DEMAND scheduling mode to avoid unnecessary repeated scans.
//
// - Make sure that the product name is adb and the domain name format is adb.{regionId}.aliyuncs.com.
//
// - After the task is created, you must manually call StartFormationCrawler to trigger the first metadata discovery.
//
// @param request - CreateFormationCrawlerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateFormationCrawlerResponse
func (client *Client) CreateFormationCrawlerWithOptions(request *CreateFormationCrawlerRequest, runtime *dara.RuntimeOptions) (_result *CreateFormationCrawlerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.CrawlerInfo) {
		body["CrawlerInfo"] = request.CrawlerInfo
	}

	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateFormationCrawler"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateFormationCrawlerResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a Formation Crawler metadata discovery task in an AnalyticDB for MySQL instance.
//
// Description:
//
// ## Operation description
//
// - This operation creates a Formation Crawler metadata discovery task in an AnalyticDB for MySQL instance.
//
// - The created task configuration is not executed immediately. You must call StartFormationCrawler to start the task.
//
// - The CrawlerInfo field is a JSON string that contains the core configuration information of the task, such as the destination database name and data source type.
//
// - Note that some parameters, such as classifiers and frequency, require double JSON encoding.
//
// - The database name specified by dbName is automatically converted to lowercase by the server.
//
// - schemaChangePolicy is required. You must specify both updateRule and deleteRule.
//
// - Use the RUN_ON_DEMAND scheduling mode to avoid unnecessary repeated scans.
//
// - Make sure that the product name is adb and the domain name format is adb.{regionId}.aliyuncs.com.
//
// - After the task is created, you must manually call StartFormationCrawler to trigger the first metadata discovery.
//
// @param request - CreateFormationCrawlerRequest
//
// @return CreateFormationCrawlerResponse
func (client *Client) CreateFormationCrawler(request *CreateFormationCrawlerRequest) (_result *CreateFormationCrawlerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateFormationCrawlerResponse{}
	_body, _err := client.CreateFormationCrawlerWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a lake storage.
//
// @param tmpReq - CreateLakeStorageRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateLakeStorageResponse
func (client *Client) CreateLakeStorageWithOptions(tmpReq *CreateLakeStorageRequest, runtime *dara.RuntimeOptions) (_result *CreateLakeStorageResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateLakeStorageShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Permissions) {
		request.PermissionsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Permissions, dara.String("Permissions"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Description) {
		body["Description"] = request.Description
	}

	if !dara.IsNil(request.PermissionsShrink) {
		body["Permissions"] = request.PermissionsShrink
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateLakeStorage"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateLakeStorageResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a lake storage.
//
// @param request - CreateLakeStorageRequest
//
// @return CreateLakeStorageResponse
func (client *Client) CreateLakeStorage(request *CreateLakeStorageRequest) (_result *CreateLakeStorageResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateLakeStorageResponse{}
	_body, _err := client.CreateLakeStorageWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an automatic recommendation task for materialized views.
//
// @param request - CreateMaterializedViewRecommendRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateMaterializedViewRecommendResponse
func (client *Client) CreateMaterializedViewRecommendWithOptions(request *CreateMaterializedViewRecommendRequest, runtime *dara.RuntimeOptions) (_result *CreateMaterializedViewRecommendResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.MinRewriteQueryCount) {
		query["MinRewriteQueryCount"] = request.MinRewriteQueryCount
	}

	if !dara.IsNil(request.MinRewriteQueryPattern) {
		query["MinRewriteQueryPattern"] = request.MinRewriteQueryPattern
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.ScanQueriesRange) {
		query["ScanQueriesRange"] = request.ScanQueriesRange
	}

	if !dara.IsNil(request.SchedulingDay) {
		query["SchedulingDay"] = request.SchedulingDay
	}

	if !dara.IsNil(request.SchedulingPolicy) {
		query["SchedulingPolicy"] = request.SchedulingPolicy
	}

	if !dara.IsNil(request.SlowQueryThreshold) {
		query["SlowQueryThreshold"] = request.SlowQueryThreshold
	}

	if !dara.IsNil(request.SpecifiedTime) {
		query["SpecifiedTime"] = request.SpecifiedTime
	}

	if !dara.IsNil(request.TaskName) {
		query["TaskName"] = request.TaskName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateMaterializedViewRecommend"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateMaterializedViewRecommendResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an automatic recommendation task for materialized views.
//
// @param request - CreateMaterializedViewRecommendRequest
//
// @return CreateMaterializedViewRecommendResponse
func (client *Client) CreateMaterializedViewRecommend(request *CreateMaterializedViewRecommendRequest) (_result *CreateMaterializedViewRecommendResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateMaterializedViewRecommendResponse{}
	_body, _err := client.CreateMaterializedViewRecommendWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a subdirectory in OSS.
//
// Description:
//
// - Public endpoint for the center: `adb.aliyuncs.com`.
//
// - Public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - CreateOssSubDirectoryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateOssSubDirectoryResponse
func (client *Client) CreateOssSubDirectoryWithOptions(request *CreateOssSubDirectoryRequest, runtime *dara.RuntimeOptions) (_result *CreateOssSubDirectoryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Path) {
		body["Path"] = request.Path
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateOssSubDirectory"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateOssSubDirectoryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a subdirectory in OSS.
//
// Description:
//
// - Public endpoint for the center: `adb.aliyuncs.com`.
//
// - Public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - CreateOssSubDirectoryRequest
//
// @return CreateOssSubDirectoryResponse
func (client *Client) CreateOssSubDirectory(request *CreateOssSubDirectoryRequest) (_result *CreateOssSubDirectoryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateOssSubDirectoryResponse{}
	_body, _err := client.CreateOssSubDirectoryWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a custom monitoring view.
//
// @param tmpReq - CreatePerformanceViewRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreatePerformanceViewResponse
func (client *Client) CreatePerformanceViewWithOptions(tmpReq *CreatePerformanceViewRequest, runtime *dara.RuntimeOptions) (_result *CreatePerformanceViewResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreatePerformanceViewShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ViewDetail) {
		request.ViewDetailShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ViewDetail, dara.String("ViewDetail"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CreateFromViewType) {
		query["CreateFromViewType"] = request.CreateFromViewType
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.FillOriginViewKeys) {
		query["FillOriginViewKeys"] = request.FillOriginViewKeys
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.ViewDetailShrink) {
		query["ViewDetail"] = request.ViewDetailShrink
	}

	if !dara.IsNil(request.ViewName) {
		query["ViewName"] = request.ViewName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreatePerformanceView"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreatePerformanceViewResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a custom monitoring view.
//
// @param request - CreatePerformanceViewRequest
//
// @return CreatePerformanceViewResponse
func (client *Client) CreatePerformanceView(request *CreatePerformanceViewRequest) (_result *CreatePerformanceViewResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreatePerformanceViewResponse{}
	_body, _err := client.CreatePerformanceViewWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a semantic view.
//
// Description:
//
// Creates a semantic view. Before you call this operation, ensure that the following conditions are met:
//
// 1. An AnalyticDB for MySQL cluster is created. You can call the DescribeDBClusters operation to obtain the cluster ID (DBClusterId).
//
// 2. A Super database account exists in the cluster. You can call the CreateAccount operation to create one.
//
// 3. The current Resource Access Management (RAM) user is bound to the database account. The BindAccount operation only supports binding regular database accounts. If the target account is a Super account, use the RamUserList parameter of the CreateAccount operation to bind the RAM user.
//
// 4. The database specified by SchemaName exists.
//
// @param request - CreateSemanticViewRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateSemanticViewResponse
func (client *Client) CreateSemanticViewWithOptions(request *CreateSemanticViewRequest, runtime *dara.RuntimeOptions) (_result *CreateSemanticViewResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Definition) {
		query["Definition"] = request.Definition
	}

	if !dara.IsNil(request.SchemaName) {
		query["SchemaName"] = request.SchemaName
	}

	if !dara.IsNil(request.ViewName) {
		query["ViewName"] = request.ViewName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateSemanticView"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateSemanticViewResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a semantic view.
//
// Description:
//
// Creates a semantic view. Before you call this operation, ensure that the following conditions are met:
//
// 1. An AnalyticDB for MySQL cluster is created. You can call the DescribeDBClusters operation to obtain the cluster ID (DBClusterId).
//
// 2. A Super database account exists in the cluster. You can call the CreateAccount operation to create one.
//
// 3. The current Resource Access Management (RAM) user is bound to the database account. The BindAccount operation only supports binding regular database accounts. If the target account is a Super account, use the RamUserList parameter of the CreateAccount operation to bind the RAM user.
//
// 4. The database specified by SchemaName exists.
//
// @param request - CreateSemanticViewRequest
//
// @return CreateSemanticViewResponse
func (client *Client) CreateSemanticView(request *CreateSemanticViewRequest) (_result *CreateSemanticViewResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateSemanticViewResponse{}
	_body, _err := client.CreateSemanticViewWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a Spark application template.
//
// Description:
//
// - The public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// > If you encounter a 409 fault when initiating a request from China (Qingdao), China (Shenzhen), China (Guangzhou), or Hong Kong (China), contact technical support.
//
// @param request - CreateSparkTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateSparkTemplateResponse
func (client *Client) CreateSparkTemplateWithOptions(request *CreateSparkTemplateRequest, runtime *dara.RuntimeOptions) (_result *CreateSparkTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.AppType) {
		body["AppType"] = request.AppType
	}

	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Name) {
		body["Name"] = request.Name
	}

	if !dara.IsNil(request.ParentId) {
		body["ParentId"] = request.ParentId
	}

	if !dara.IsNil(request.Type) {
		body["Type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateSparkTemplate"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateSparkTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a Spark application template.
//
// Description:
//
// - The public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// > If you encounter a 409 fault when initiating a request from China (Qingdao), China (Shenzhen), China (Guangzhou), or Hong Kong (China), contact technical support.
//
// @param request - CreateSparkTemplateRequest
//
// @return CreateSparkTemplateResponse
func (client *Client) CreateSparkTemplate(request *CreateSparkTemplateRequest) (_result *CreateSparkTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateSparkTemplateResponse{}
	_body, _err := client.CreateSparkTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a SQL pattern comparison report.
//
// Description:
//
// Compares two time windows and asynchronously generates a SQL pattern comparison report.
//
// > - The start time of each window must be earlier than the end time, and the duration must not exceed 24 hours. Select windows with the same duration and similar business cycles.
//
// > - The returned `ReportId` only indicates that the request is accepted. Call `DescribeSqlPatternCompareReports` to query the report status, and query the details when `DetailEnabled` is `true`.
//
// > - Only one report can be generated for an instance at a time.
//
// > - The report is valid for 7 days and is isolated by instance and Alibaba Cloud account.
//
// @param request - CreateSqlPatternCompareReportRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateSqlPatternCompareReportResponse
func (client *Client) CreateSqlPatternCompareReportWithOptions(request *CreateSqlPatternCompareReportRequest, runtime *dara.RuntimeOptions) (_result *CreateSqlPatternCompareReportResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CompareEndTime) {
		query["CompareEndTime"] = request.CompareEndTime
	}

	if !dara.IsNil(request.CompareStartTime) {
		query["CompareStartTime"] = request.CompareStartTime
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.PatternType) {
		query["PatternType"] = request.PatternType
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateSqlPatternCompareReport"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateSqlPatternCompareReportResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a SQL pattern comparison report.
//
// Description:
//
// Compares two time windows and asynchronously generates a SQL pattern comparison report.
//
// > - The start time of each window must be earlier than the end time, and the duration must not exceed 24 hours. Select windows with the same duration and similar business cycles.
//
// > - The returned `ReportId` only indicates that the request is accepted. Call `DescribeSqlPatternCompareReports` to query the report status, and query the details when `DetailEnabled` is `true`.
//
// > - Only one report can be generated for an instance at a time.
//
// > - The report is valid for 7 days and is isolated by instance and Alibaba Cloud account.
//
// @param request - CreateSqlPatternCompareReportRequest
//
// @return CreateSqlPatternCompareReportResponse
func (client *Client) CreateSqlPatternCompareReport(request *CreateSqlPatternCompareReportRequest) (_result *CreateSqlPatternCompareReportResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateSqlPatternCompareReportResponse{}
	_body, _err := client.CreateSqlPatternCompareReportWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a database account of a cluster.
//
// Description:
//
// For the service registration address of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DeleteAccountRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteAccountResponse
func (client *Client) DeleteAccountWithOptions(request *DeleteAccountRequest, runtime *dara.RuntimeOptions) (_result *DeleteAccountResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AccountName) {
		query["AccountName"] = request.AccountName
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Engine) {
		query["Engine"] = request.Engine
	}

	if !dara.IsNil(request.ResourceGroupName) {
		query["ResourceGroupName"] = request.ResourceGroupName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteAccount"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteAccountResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a database account of a cluster.
//
// Description:
//
// For the service registration address of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DeleteAccountRequest
//
// @return DeleteAccountResponse
func (client *Client) DeleteAccount(request *DeleteAccountRequest) (_result *DeleteAccountResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteAccountResponse{}
	_body, _err := client.DeleteAccountWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an APS data source.
//
// Description:
//
// For the service registration address of the current service, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DeleteApsDatasoureRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteApsDatasoureResponse
func (client *Client) DeleteApsDatasoureWithOptions(request *DeleteApsDatasoureRequest, runtime *dara.RuntimeOptions) (_result *DeleteApsDatasoureResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.DatasourceId) {
		body["DatasourceId"] = request.DatasourceId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteApsDatasoure"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteApsDatasoureResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an APS data source.
//
// Description:
//
// For the service registration address of the current service, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DeleteApsDatasoureRequest
//
// @return DeleteApsDatasoureResponse
func (client *Client) DeleteApsDatasoure(request *DeleteApsDatasoureRequest) (_result *DeleteApsDatasoureResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteApsDatasoureResponse{}
	_body, _err := client.DeleteApsDatasoureWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an APS task.
//
// Description:
//
// - Deleting a backup set is an asynchronous operation. The frontend display may be delayed, and it takes about 10 to 20 minutes to take effect.
//
// - You can delete a maximum of 100 backup sets at a time. To delete more than 100 backup sets, make multiple calls.
//
// - To ensure data security, the system forcibly retains one valid backup set. If you attempt to delete the only remaining backup set, the API rejects the request.
//
// @param request - DeleteApsJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteApsJobResponse
func (client *Client) DeleteApsJobWithOptions(request *DeleteApsJobRequest, runtime *dara.RuntimeOptions) (_result *DeleteApsJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ApsJobId) {
		body["ApsJobId"] = request.ApsJobId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteApsJob"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteApsJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an APS task.
//
// Description:
//
// - Deleting a backup set is an asynchronous operation. The frontend display may be delayed, and it takes about 10 to 20 minutes to take effect.
//
// - You can delete a maximum of 100 backup sets at a time. To delete more than 100 backup sets, make multiple calls.
//
// - To ensure data security, the system forcibly retains one valid backup set. If you attempt to delete the only remaining backup set, the API rejects the request.
//
// @param request - DeleteApsJobRequest
//
// @return DeleteApsJobResponse
func (client *Client) DeleteApsJob(request *DeleteApsJobRequest) (_result *DeleteApsJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteApsJobResponse{}
	_body, _err := client.DeleteApsJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a specific webhook in a specified database cluster.
//
// Description:
//
// This operation deletes an existing webhook configuration by specifying the region ID, cluster ID, and webhook ID. Ensure that the parameter values are accurate to prevent accidental deletion of important settings.
//
// @param request - DeleteApsWebhookRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteApsWebhookResponse
func (client *Client) DeleteApsWebhookWithOptions(request *DeleteApsWebhookRequest, runtime *dara.RuntimeOptions) (_result *DeleteApsWebhookResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.WebhookId) {
		body["WebhookId"] = request.WebhookId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteApsWebhook"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteApsWebhookResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a specific webhook in a specified database cluster.
//
// Description:
//
// This operation deletes an existing webhook configuration by specifying the region ID, cluster ID, and webhook ID. Ensure that the parameter values are accurate to prevent accidental deletion of important settings.
//
// @param request - DeleteApsWebhookRequest
//
// @return DeleteApsWebhookResponse
func (client *Client) DeleteApsWebhook(request *DeleteApsWebhookRequest) (_result *DeleteApsWebhookResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteApsWebhookResponse{}
	_body, _err := client.DeleteApsWebhookWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes backup sets manually.
//
// Description:
//
// - You can delete up to 100 backup sets in a single call. To delete more than 100 backup sets, make multiple calls.
//
// - To ensure data security, the system forcibly retains one valid backup set. The API rejects requests to delete the only remaining backup set.
//
// @param request - DeleteBackupsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteBackupsResponse
func (client *Client) DeleteBackupsWithOptions(request *DeleteBackupsRequest, runtime *dara.RuntimeOptions) (_result *DeleteBackupsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BackupIds) {
		query["BackupIds"] = request.BackupIds
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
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
		Action:      dara.String("DeleteBackups"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteBackupsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes backup sets manually.
//
// Description:
//
// - You can delete up to 100 backup sets in a single call. To delete more than 100 backup sets, make multiple calls.
//
// - To ensure data security, the system forcibly retains one valid backup set. The API rejects requests to delete the only remaining backup set.
//
// @param request - DeleteBackupsRequest
//
// @return DeleteBackupsResponse
func (client *Client) DeleteBackups(request *DeleteBackupsRequest) (_result *DeleteBackupsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteBackupsResponse{}
	_body, _err := client.DeleteBackupsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a cluster.
//
// Description:
//
// ### Precautions
//
// - Only pay-as-you-go clusters can be deleted.
//
// - The cluster must be in the Running state.
//
// - For the current service registration address, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DeleteDBClusterRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteDBClusterResponse
func (client *Client) DeleteDBClusterWithOptions(request *DeleteDBClusterRequest, runtime *dara.RuntimeOptions) (_result *DeleteDBClusterResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDBCluster"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteDBClusterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a cluster.
//
// Description:
//
// ### Precautions
//
// - Only pay-as-you-go clusters can be deleted.
//
// - The cluster must be in the Running state.
//
// - For the current service registration address, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DeleteDBClusterRequest
//
// @return DeleteDBClusterResponse
func (client *Client) DeleteDBCluster(request *DeleteDBClusterRequest) (_result *DeleteDBClusterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteDBClusterResponse{}
	_body, _err := client.DeleteDBClusterWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a resource group in a specified cluster.
//
// Description:
//
// For the service registration endpoint of this service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DeleteDBResourceGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteDBResourceGroupResponse
func (client *Client) DeleteDBResourceGroupWithOptions(request *DeleteDBResourceGroupRequest, runtime *dara.RuntimeOptions) (_result *DeleteDBResourceGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.GroupName) {
		query["GroupName"] = request.GroupName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDBResourceGroup"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteDBResourceGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a resource group in a specified cluster.
//
// Description:
//
// For the service registration endpoint of this service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DeleteDBResourceGroupRequest
//
// @return DeleteDBResourceGroupResponse
func (client *Client) DeleteDBResourceGroup(request *DeleteDBResourceGroupRequest) (_result *DeleteDBResourceGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteDBResourceGroupResponse{}
	_body, _err := client.DeleteDBResourceGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes the elastic plan of a cluster.
//
// Description:
//
// - Before you delete an elastic plan, disable it.
//
// - For the service registration address, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DeleteElasticPlanRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteElasticPlanResponse
func (client *Client) DeleteElasticPlanWithOptions(request *DeleteElasticPlanRequest, runtime *dara.RuntimeOptions) (_result *DeleteElasticPlanResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.ElasticPlanName) {
		query["ElasticPlanName"] = request.ElasticPlanName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteElasticPlan"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteElasticPlanResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes the elastic plan of a cluster.
//
// Description:
//
// - Before you delete an elastic plan, disable it.
//
// - For the service registration address, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DeleteElasticPlanRequest
//
// @return DeleteElasticPlanResponse
func (client *Client) DeleteElasticPlan(request *DeleteElasticPlanRequest) (_result *DeleteElasticPlanResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteElasticPlanResponse{}
	_body, _err := client.DeleteElasticPlanWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a metadata discovery task.
//
// @param request - DeleteFormationCrawlerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteFormationCrawlerResponse
func (client *Client) DeleteFormationCrawlerWithOptions(request *DeleteFormationCrawlerRequest, runtime *dara.RuntimeOptions) (_result *DeleteFormationCrawlerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.CrawlerTaskId) {
		body["CrawlerTaskId"] = request.CrawlerTaskId
	}

	if !dara.IsNil(request.CrawlerTaskName) {
		body["CrawlerTaskName"] = request.CrawlerTaskName
	}

	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteFormationCrawler"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteFormationCrawlerResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a metadata discovery task.
//
// @param request - DeleteFormationCrawlerRequest
//
// @return DeleteFormationCrawlerResponse
func (client *Client) DeleteFormationCrawler(request *DeleteFormationCrawlerRequest) (_result *DeleteFormationCrawlerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteFormationCrawlerResponse{}
	_body, _err := client.DeleteFormationCrawlerWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a knowledge base document.
//
// @param request - DeleteKnowledgeFileRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteKnowledgeFileResponse
func (client *Client) DeleteKnowledgeFileWithOptions(request *DeleteKnowledgeFileRequest, runtime *dara.RuntimeOptions) (_result *DeleteKnowledgeFileResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.FileId) {
		query["FileId"] = request.FileId
	}

	if !dara.IsNil(request.FileLocation) {
		query["FileLocation"] = request.FileLocation
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteKnowledgeFile"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteKnowledgeFileResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a knowledge base document.
//
// @param request - DeleteKnowledgeFileRequest
//
// @return DeleteKnowledgeFileResponse
func (client *Client) DeleteKnowledgeFile(request *DeleteKnowledgeFileRequest) (_result *DeleteKnowledgeFileResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteKnowledgeFileResponse{}
	_body, _err := client.DeleteKnowledgeFileWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes lake storage.
//
// Description:
//
// For the service registration address of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DeleteLakeStorageRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteLakeStorageResponse
func (client *Client) DeleteLakeStorageWithOptions(request *DeleteLakeStorageRequest, runtime *dara.RuntimeOptions) (_result *DeleteLakeStorageResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.LakeStorageId) {
		body["LakeStorageId"] = request.LakeStorageId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteLakeStorage"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteLakeStorageResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes lake storage.
//
// Description:
//
// For the service registration address of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DeleteLakeStorageRequest
//
// @return DeleteLakeStorageResponse
func (client *Client) DeleteLakeStorage(request *DeleteLakeStorageRequest) (_result *DeleteLakeStorageResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteLakeStorageResponse{}
	_body, _err := client.DeleteLakeStorageWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an automatic recommendation task for materialized views.
//
// @param request - DeleteMaterializedViewRecommendRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteMaterializedViewRecommendResponse
func (client *Client) DeleteMaterializedViewRecommendWithOptions(request *DeleteMaterializedViewRecommendRequest, runtime *dara.RuntimeOptions) (_result *DeleteMaterializedViewRecommendResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.TaskName) {
		query["TaskName"] = request.TaskName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteMaterializedViewRecommend"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteMaterializedViewRecommendResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an automatic recommendation task for materialized views.
//
// @param request - DeleteMaterializedViewRecommendRequest
//
// @return DeleteMaterializedViewRecommendResponse
func (client *Client) DeleteMaterializedViewRecommend(request *DeleteMaterializedViewRecommendRequest) (_result *DeleteMaterializedViewRecommendResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteMaterializedViewRecommendResponse{}
	_body, _err := client.DeleteMaterializedViewRecommendWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a monitoring view.
//
// @param request - DeletePerformanceViewRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeletePerformanceViewResponse
func (client *Client) DeletePerformanceViewWithOptions(request *DeletePerformanceViewRequest, runtime *dara.RuntimeOptions) (_result *DeletePerformanceViewResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.ViewName) {
		query["ViewName"] = request.ViewName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeletePerformanceView"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeletePerformanceViewResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a monitoring view.
//
// @param request - DeletePerformanceViewRequest
//
// @return DeletePerformanceViewResponse
func (client *Client) DeletePerformanceView(request *DeletePerformanceViewRequest) (_result *DeletePerformanceViewResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeletePerformanceViewResponse{}
	_body, _err := client.DeletePerformanceViewWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a specified semantic view.
//
// @param request - DeleteSemanticViewRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteSemanticViewResponse
func (client *Client) DeleteSemanticViewWithOptions(request *DeleteSemanticViewRequest, runtime *dara.RuntimeOptions) (_result *DeleteSemanticViewResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.SchemaName) {
		query["SchemaName"] = request.SchemaName
	}

	if !dara.IsNil(request.ViewName) {
		query["ViewName"] = request.ViewName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteSemanticView"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteSemanticViewResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a specified semantic view.
//
// @param request - DeleteSemanticViewRequest
//
// @return DeleteSemanticViewResponse
func (client *Client) DeleteSemanticView(request *DeleteSemanticViewRequest) (_result *DeleteSemanticViewResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteSemanticViewResponse{}
	_body, _err := client.DeleteSemanticViewWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a Spark template file.
//
// Description:
//
// - Public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// > If you encounter a 409 fault when sending a request from China (Qingdao), China (Shenzhen), China (Guangzhou), or Hong Kong (China), contact technical support.
//
// @param request - DeleteSparkTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteSparkTemplateResponse
func (client *Client) DeleteSparkTemplateWithOptions(request *DeleteSparkTemplateRequest, runtime *dara.RuntimeOptions) (_result *DeleteSparkTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Id) {
		body["Id"] = request.Id
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteSparkTemplate"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteSparkTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a Spark template file.
//
// Description:
//
// - Public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// > If you encounter a 409 fault when sending a request from China (Qingdao), China (Shenzhen), China (Guangzhou), or Hong Kong (China), contact technical support.
//
// @param request - DeleteSparkTemplateRequest
//
// @return DeleteSparkTemplateResponse
func (client *Client) DeleteSparkTemplate(request *DeleteSparkTemplateRequest) (_result *DeleteSparkTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteSparkTemplateResponse{}
	_body, _err := client.DeleteSparkTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a Spark template file.
//
// Description:
//
// - The public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// > If you encounter a 409 fault when initiating requests in China (Qingdao), China (Shenzhen), China (Guangzhou), or Hong Kong (China), contact technical support.
//
// @param request - DeleteSparkTemplateFileRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteSparkTemplateFileResponse
func (client *Client) DeleteSparkTemplateFileWithOptions(request *DeleteSparkTemplateFileRequest, runtime *dara.RuntimeOptions) (_result *DeleteSparkTemplateFileResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Id) {
		body["Id"] = request.Id
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteSparkTemplateFile"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteSparkTemplateFileResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a Spark template file.
//
// Description:
//
// - The public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// > If you encounter a 409 fault when initiating requests in China (Qingdao), China (Shenzhen), China (Guangzhou), or Hong Kong (China), contact technical support.
//
// @param request - DeleteSparkTemplateFileRequest
//
// @return DeleteSparkTemplateFileResponse
func (client *Client) DeleteSparkTemplateFile(request *DeleteSparkTemplateFileRequest) (_result *DeleteSparkTemplateFileResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteSparkTemplateFileResponse{}
	_body, _err := client.DeleteSparkTemplateFileWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the list of AnalyticDB instances for APS federated analytics.
//
// Description:
//
// Queries the performance monitoring data of a specific cluster within a specified time range based on performance parameters. The collection granularity is 30 seconds. You can query slow SQL statements and view monitoring metrics such as SQL query duration, number of scanned rows, and amount of scanned data.
//
// @param request - DescribeAPSADBInstancesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAPSADBInstancesResponse
func (client *Client) DescribeAPSADBInstancesWithOptions(request *DescribeAPSADBInstancesRequest, runtime *dara.RuntimeOptions) (_result *DescribeAPSADBInstancesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := openapiutil.Query(dara.ToMap(request))
	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeAPSADBInstances"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAPSADBInstancesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the list of AnalyticDB instances for APS federated analytics.
//
// Description:
//
// Queries the performance monitoring data of a specific cluster within a specified time range based on performance parameters. The collection granularity is 30 seconds. You can query slow SQL statements and view monitoring metrics such as SQL query duration, number of scanned rows, and amount of scanned data.
//
// @param request - DescribeAPSADBInstancesRequest
//
// @return DescribeAPSADBInstancesResponse
func (client *Client) DescribeAPSADBInstances(request *DescribeAPSADBInstancesRequest) (_result *DescribeAPSADBInstancesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeAPSADBInstancesResponse{}
	_body, _err := client.DescribeAPSADBInstancesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries abnormal SQL patterns within a time range.
//
// @param request - DescribeAbnormalPatternDetectionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAbnormalPatternDetectionResponse
func (client *Client) DescribeAbnormalPatternDetectionWithOptions(request *DescribeAbnormalPatternDetectionRequest, runtime *dara.RuntimeOptions) (_result *DescribeAbnormalPatternDetectionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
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
		Action:      dara.String("DescribeAbnormalPatternDetection"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAbnormalPatternDetectionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries abnormal SQL patterns within a time range.
//
// @param request - DescribeAbnormalPatternDetectionRequest
//
// @return DescribeAbnormalPatternDetectionResponse
func (client *Client) DescribeAbnormalPatternDetection(request *DescribeAbnormalPatternDetectionRequest) (_result *DescribeAbnormalPatternDetectionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeAbnormalPatternDetectionResponse{}
	_body, _err := client.DescribeAbnormalPatternDetectionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves all permissions granted to a specified account, including permissions at the global, database, table, and column levels.
//
// Description:
//
// For the service registration address of the current service, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeAccountAllPrivilegesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAccountAllPrivilegesResponse
func (client *Client) DescribeAccountAllPrivilegesWithOptions(request *DescribeAccountAllPrivilegesRequest, runtime *dara.RuntimeOptions) (_result *DescribeAccountAllPrivilegesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AccountName) {
		query["AccountName"] = request.AccountName
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Marker) {
		query["Marker"] = request.Marker
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeAccountAllPrivileges"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAccountAllPrivilegesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves all permissions granted to a specified account, including permissions at the global, database, table, and column levels.
//
// Description:
//
// For the service registration address of the current service, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeAccountAllPrivilegesRequest
//
// @return DescribeAccountAllPrivilegesResponse
func (client *Client) DescribeAccountAllPrivileges(request *DescribeAccountAllPrivilegesRequest) (_result *DescribeAccountAllPrivilegesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeAccountAllPrivilegesResponse{}
	_body, _err := client.DescribeAccountAllPrivilegesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the databases, tables, and columns visible to a specified account.
//
// Description:
//
// For the service registration endpoint of the current service, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeAccountPrivilegeObjectsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAccountPrivilegeObjectsResponse
func (client *Client) DescribeAccountPrivilegeObjectsWithOptions(request *DescribeAccountPrivilegeObjectsRequest, runtime *dara.RuntimeOptions) (_result *DescribeAccountPrivilegeObjectsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AccountName) {
		query["AccountName"] = request.AccountName
	}

	if !dara.IsNil(request.ColumnPrivilegeObject) {
		query["ColumnPrivilegeObject"] = request.ColumnPrivilegeObject
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.DatabasePrivilegeObject) {
		query["DatabasePrivilegeObject"] = request.DatabasePrivilegeObject
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.PrivilegeType) {
		query["PrivilegeType"] = request.PrivilegeType
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TablePrivilegeObject) {
		query["TablePrivilegeObject"] = request.TablePrivilegeObject
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeAccountPrivilegeObjects"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAccountPrivilegeObjectsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the databases, tables, and columns visible to a specified account.
//
// Description:
//
// For the service registration endpoint of the current service, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeAccountPrivilegeObjectsRequest
//
// @return DescribeAccountPrivilegeObjectsResponse
func (client *Client) DescribeAccountPrivilegeObjects(request *DescribeAccountPrivilegeObjectsRequest) (_result *DescribeAccountPrivilegeObjectsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeAccountPrivilegeObjectsResponse{}
	_body, _err := client.DescribeAccountPrivilegeObjectsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the permissions granted to a specified database account at a specific level.
//
// Description:
//
// For the service registration endpoint of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeAccountPrivilegesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAccountPrivilegesResponse
func (client *Client) DescribeAccountPrivilegesWithOptions(request *DescribeAccountPrivilegesRequest, runtime *dara.RuntimeOptions) (_result *DescribeAccountPrivilegesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AccountName) {
		query["AccountName"] = request.AccountName
	}

	if !dara.IsNil(request.ColumnPrivilegeObject) {
		query["ColumnPrivilegeObject"] = request.ColumnPrivilegeObject
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.DatabasePrivilegeObject) {
		query["DatabasePrivilegeObject"] = request.DatabasePrivilegeObject
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.PrivilegeType) {
		query["PrivilegeType"] = request.PrivilegeType
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TablePrivilegeObject) {
		query["TablePrivilegeObject"] = request.TablePrivilegeObject
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeAccountPrivileges"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAccountPrivilegesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the permissions granted to a specified database account at a specific level.
//
// Description:
//
// For the service registration endpoint of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeAccountPrivilegesRequest
//
// @return DescribeAccountPrivilegesResponse
func (client *Client) DescribeAccountPrivileges(request *DescribeAccountPrivilegesRequest) (_result *DescribeAccountPrivilegesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeAccountPrivilegesResponse{}
	_body, _err := client.DescribeAccountPrivilegesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the database accounts of a cluster.
//
// Description:
//
// For the service registration endpoint of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeAccountsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAccountsResponse
func (client *Client) DescribeAccountsWithOptions(request *DescribeAccountsRequest, runtime *dara.RuntimeOptions) (_result *DescribeAccountsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AccountName) {
		query["AccountName"] = request.AccountName
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Engine) {
		query["Engine"] = request.Engine
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceGroupName) {
		query["ResourceGroupName"] = request.ResourceGroupName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeAccounts"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAccountsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the database accounts of a cluster.
//
// Description:
//
// For the service registration endpoint of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeAccountsRequest
//
// @return DescribeAccountsResponse
func (client *Client) DescribeAccounts(request *DescribeAccountsRequest) (_result *DescribeAccountsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeAccountsResponse{}
	_body, _err := client.DescribeAccountsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the column information of a specified table in a cluster.
//
// Description:
//
// - Public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - DescribeAdbMySqlColumnsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAdbMySqlColumnsResponse
func (client *Client) DescribeAdbMySqlColumnsWithOptions(request *DescribeAdbMySqlColumnsRequest, runtime *dara.RuntimeOptions) (_result *DescribeAdbMySqlColumnsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Catalog) {
		query["Catalog"] = request.Catalog
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Schema) {
		query["Schema"] = request.Schema
	}

	if !dara.IsNil(request.TableName) {
		query["TableName"] = request.TableName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeAdbMySqlColumns"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAdbMySqlColumnsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the column information of a specified table in a cluster.
//
// Description:
//
// - Public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - DescribeAdbMySqlColumnsRequest
//
// @return DescribeAdbMySqlColumnsResponse
func (client *Client) DescribeAdbMySqlColumns(request *DescribeAdbMySqlColumnsRequest) (_result *DescribeAdbMySqlColumnsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeAdbMySqlColumnsResponse{}
	_body, _err := client.DescribeAdbMySqlColumnsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the index information of a table.
//
// @param request - DescribeAdbMySqlIndexesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAdbMySqlIndexesResponse
func (client *Client) DescribeAdbMySqlIndexesWithOptions(request *DescribeAdbMySqlIndexesRequest, runtime *dara.RuntimeOptions) (_result *DescribeAdbMySqlIndexesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Schema) {
		query["Schema"] = request.Schema
	}

	if !dara.IsNil(request.TableName) {
		query["TableName"] = request.TableName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeAdbMySqlIndexes"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAdbMySqlIndexesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the index information of a table.
//
// @param request - DescribeAdbMySqlIndexesRequest
//
// @return DescribeAdbMySqlIndexesResponse
func (client *Client) DescribeAdbMySqlIndexes(request *DescribeAdbMySqlIndexesRequest) (_result *DescribeAdbMySqlIndexesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeAdbMySqlIndexesResponse{}
	_body, _err := client.DescribeAdbMySqlIndexesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists all databases in a specified cluster.
//
// Description:
//
// - The public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - DescribeAdbMySqlSchemasRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAdbMySqlSchemasResponse
func (client *Client) DescribeAdbMySqlSchemasWithOptions(request *DescribeAdbMySqlSchemasRequest, runtime *dara.RuntimeOptions) (_result *DescribeAdbMySqlSchemasResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Catalog) {
		query["Catalog"] = request.Catalog
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeAdbMySqlSchemas"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAdbMySqlSchemasResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists all databases in a specified cluster.
//
// Description:
//
// - The public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - DescribeAdbMySqlSchemasRequest
//
// @return DescribeAdbMySqlSchemasResponse
func (client *Client) DescribeAdbMySqlSchemas(request *DescribeAdbMySqlSchemasRequest) (_result *DescribeAdbMySqlSchemasResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeAdbMySqlSchemasResponse{}
	_body, _err := client.DescribeAdbMySqlSchemasWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the metadata of a table.
//
// @param request - DescribeAdbMySqlTableMetaRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAdbMySqlTableMetaResponse
func (client *Client) DescribeAdbMySqlTableMetaWithOptions(request *DescribeAdbMySqlTableMetaRequest, runtime *dara.RuntimeOptions) (_result *DescribeAdbMySqlTableMetaResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Schema) {
		query["Schema"] = request.Schema
	}

	if !dara.IsNil(request.TableName) {
		query["TableName"] = request.TableName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeAdbMySqlTableMeta"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAdbMySqlTableMetaResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the metadata of a table.
//
// @param request - DescribeAdbMySqlTableMetaRequest
//
// @return DescribeAdbMySqlTableMetaResponse
func (client *Client) DescribeAdbMySqlTableMeta(request *DescribeAdbMySqlTableMetaRequest) (_result *DescribeAdbMySqlTableMetaResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeAdbMySqlTableMetaResponse{}
	_body, _err := client.DescribeAdbMySqlTableMetaWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists all tables in a specified database of a cluster.
//
// Description:
//
// - The public endpoint of a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint of a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - DescribeAdbMySqlTablesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAdbMySqlTablesResponse
func (client *Client) DescribeAdbMySqlTablesWithOptions(request *DescribeAdbMySqlTablesRequest, runtime *dara.RuntimeOptions) (_result *DescribeAdbMySqlTablesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Catalog) {
		query["Catalog"] = request.Catalog
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Schema) {
		query["Schema"] = request.Schema
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeAdbMySqlTables"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAdbMySqlTablesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists all tables in a specified database of a cluster.
//
// Description:
//
// - The public endpoint of a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint of a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - DescribeAdbMySqlTablesRequest
//
// @return DescribeAdbMySqlTablesResponse
func (client *Client) DescribeAdbMySqlTables(request *DescribeAdbMySqlTablesRequest) (_result *DescribeAdbMySqlTablesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeAdbMySqlTablesResponse{}
	_body, _err := client.DescribeAdbMySqlTablesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries whether the advisory service is enabled.
//
// Description:
//
// For the service registration address of the current service, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeAdviceServiceEnabledRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAdviceServiceEnabledResponse
func (client *Client) DescribeAdviceServiceEnabledWithOptions(request *DescribeAdviceServiceEnabledRequest, runtime *dara.RuntimeOptions) (_result *DescribeAdviceServiceEnabledResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeAdviceServiceEnabled"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAdviceServiceEnabledResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries whether the advisory service is enabled.
//
// Description:
//
// For the service registration address of the current service, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeAdviceServiceEnabledRequest
//
// @return DescribeAdviceServiceEnabledResponse
func (client *Client) DescribeAdviceServiceEnabled(request *DescribeAdviceServiceEnabledRequest) (_result *DescribeAdviceServiceEnabledResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeAdviceServiceEnabledResponse{}
	_body, _err := client.DescribeAdviceServiceEnabledWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a list of databases, tables, and columns in an AnalyticDB for MySQL cluster.
//
// Description:
//
//	  Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - DescribeAllDataSourceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAllDataSourceResponse
func (client *Client) DescribeAllDataSourceWithOptions(request *DescribeAllDataSourceRequest, runtime *dara.RuntimeOptions) (_result *DescribeAllDataSourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SchemaName) {
		query["SchemaName"] = request.SchemaName
	}

	if !dara.IsNil(request.TableName) {
		query["TableName"] = request.TableName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeAllDataSource"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAllDataSourceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of databases, tables, and columns in an AnalyticDB for MySQL cluster.
//
// Description:
//
//	  Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - DescribeAllDataSourceRequest
//
// @return DescribeAllDataSourceResponse
func (client *Client) DescribeAllDataSource(request *DescribeAllDataSourceRequest) (_result *DescribeAllDataSourceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeAllDataSourceResponse{}
	_body, _err := client.DescribeAllDataSourceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the accepted optimization suggestions.
//
// @param request - DescribeAppliedAdvicesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAppliedAdvicesResponse
func (client *Client) DescribeAppliedAdvicesWithOptions(request *DescribeAppliedAdvicesRequest, runtime *dara.RuntimeOptions) (_result *DescribeAppliedAdvicesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AdviceType) {
		query["AdviceType"] = request.AdviceType
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.Keyword) {
		query["Keyword"] = request.Keyword
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.Order) {
		query["Order"] = request.Order
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SchemaTableName) {
		query["SchemaTableName"] = request.SchemaTableName
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeAppliedAdvices"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAppliedAdvicesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the accepted optimization suggestions.
//
// @param request - DescribeAppliedAdvicesRequest
//
// @return DescribeAppliedAdvicesResponse
func (client *Client) DescribeAppliedAdvices(request *DescribeAppliedAdvicesRequest) (_result *DescribeAppliedAdvicesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeAppliedAdvicesResponse{}
	_body, _err := client.DescribeAppliedAdvicesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the detailed log information of real-time data ingestion tasks for a cluster.
//
// Description:
//
// - The central public endpoint: `adb.aliyuncs.com`.
//
// - The public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - DescribeApsActionLogsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeApsActionLogsResponse
func (client *Client) DescribeApsActionLogsWithOptions(request *DescribeApsActionLogsRequest, runtime *dara.RuntimeOptions) (_result *DescribeApsActionLogsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.Keyword) {
		query["Keyword"] = request.Keyword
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

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.Stage) {
		query["Stage"] = request.Stage
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.State) {
		query["State"] = request.State
	}

	if !dara.IsNil(request.WorkloadId) {
		query["WorkloadId"] = request.WorkloadId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeApsActionLogs"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeApsActionLogsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the detailed log information of real-time data ingestion tasks for a cluster.
//
// Description:
//
// - The central public endpoint: `adb.aliyuncs.com`.
//
// - The public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - DescribeApsActionLogsRequest
//
// @return DescribeApsActionLogsResponse
func (client *Client) DescribeApsActionLogs(request *DescribeApsActionLogsRequest) (_result *DescribeApsActionLogsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeApsActionLogsResponse{}
	_body, _err := client.DescribeApsActionLogsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of an APS data source.
//
// @param request - DescribeApsDatasourceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeApsDatasourceResponse
func (client *Client) DescribeApsDatasourceWithOptions(request *DescribeApsDatasourceRequest, runtime *dara.RuntimeOptions) (_result *DescribeApsDatasourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.DatasourceId) {
		body["DatasourceId"] = request.DatasourceId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeApsDatasource"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeApsDatasourceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of an APS data source.
//
// @param request - DescribeApsDatasourceRequest
//
// @return DescribeApsDatasourceResponse
func (client *Client) DescribeApsDatasource(request *DescribeApsDatasourceRequest) (_result *DescribeApsDatasourceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeApsDatasourceResponse{}
	_body, _err := client.DescribeApsDatasourceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of APS data sources.
//
// @param request - DescribeApsDatasourcesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeApsDatasourcesResponse
func (client *Client) DescribeApsDatasourcesWithOptions(request *DescribeApsDatasourcesRequest, runtime *dara.RuntimeOptions) (_result *DescribeApsDatasourcesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.DatasourceName) {
		body["DatasourceName"] = request.DatasourceName
	}

	if !dara.IsNil(request.DatasourceType) {
		body["DatasourceType"] = request.DatasourceType
	}

	if !dara.IsNil(request.EndTime) {
		body["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.PageNumber) {
		body["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.StartTime) {
		body["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeApsDatasources"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeApsDatasourcesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of APS data sources.
//
// @param request - DescribeApsDatasourcesRequest
//
// @return DescribeApsDatasourcesResponse
func (client *Client) DescribeApsDatasources(request *DescribeApsDatasourcesRequest) (_result *DescribeApsDatasourcesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeApsDatasourcesResponse{}
	_body, _err := client.DescribeApsDatasourcesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of an APS Hive workload.
//
// @param request - DescribeApsHiveWorkloadRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeApsHiveWorkloadResponse
func (client *Client) DescribeApsHiveWorkloadWithOptions(request *DescribeApsHiveWorkloadRequest, runtime *dara.RuntimeOptions) (_result *DescribeApsHiveWorkloadResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.WorkloadId) {
		body["WorkloadId"] = request.WorkloadId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeApsHiveWorkload"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeApsHiveWorkloadResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of an APS Hive workload.
//
// @param request - DescribeApsHiveWorkloadRequest
//
// @return DescribeApsHiveWorkloadResponse
func (client *Client) DescribeApsHiveWorkload(request *DescribeApsHiveWorkloadRequest) (_result *DescribeApsHiveWorkloadResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeApsHiveWorkloadResponse{}
	_body, _err := client.DescribeApsHiveWorkloadWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of an APS job.
//
// @param request - DescribeApsJobDetailRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeApsJobDetailResponse
func (client *Client) DescribeApsJobDetailWithOptions(request *DescribeApsJobDetailRequest, runtime *dara.RuntimeOptions) (_result *DescribeApsJobDetailResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ApsJobId) {
		body["ApsJobId"] = request.ApsJobId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeApsJobDetail"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeApsJobDetailResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of an APS job.
//
// @param request - DescribeApsJobDetailRequest
//
// @return DescribeApsJobDetailResponse
func (client *Client) DescribeApsJobDetail(request *DescribeApsJobDetailRequest) (_result *DescribeApsJobDetailResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeApsJobDetailResponse{}
	_body, _err := client.DescribeApsJobDetailWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of APS tasks.
//
// @param request - DescribeApsJobsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeApsJobsResponse
func (client *Client) DescribeApsJobsWithOptions(request *DescribeApsJobsRequest, runtime *dara.RuntimeOptions) (_result *DescribeApsJobsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ApsJobName) {
		body["ApsJobName"] = request.ApsJobName
	}

	if !dara.IsNil(request.CreateTimeEnd) {
		body["CreateTimeEnd"] = request.CreateTimeEnd
	}

	if !dara.IsNil(request.CreateTimeStart) {
		body["CreateTimeStart"] = request.CreateTimeStart
	}

	if !dara.IsNil(request.PageNumber) {
		body["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeApsJobs"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeApsJobsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of APS tasks.
//
// @param request - DescribeApsJobsRequest
//
// @return DescribeApsJobsResponse
func (client *Client) DescribeApsJobs(request *DescribeApsJobsRequest) (_result *DescribeApsJobsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeApsJobsResponse{}
	_body, _err := client.DescribeApsJobsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of workloads for APS migration tasks.
//
// @param request - DescribeApsMigrationWorkloadsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeApsMigrationWorkloadsResponse
func (client *Client) DescribeApsMigrationWorkloadsWithOptions(request *DescribeApsMigrationWorkloadsRequest, runtime *dara.RuntimeOptions) (_result *DescribeApsMigrationWorkloadsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.EndTime) {
		body["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.OssLocation) {
		body["OssLocation"] = request.OssLocation
	}

	if !dara.IsNil(request.PageNumber) {
		body["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.StartTime) {
		body["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.WorkloadName) {
		body["WorkloadName"] = request.WorkloadName
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeApsMigrationWorkloads"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeApsMigrationWorkloadsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of workloads for APS migration tasks.
//
// @param request - DescribeApsMigrationWorkloadsRequest
//
// @return DescribeApsMigrationWorkloadsResponse
func (client *Client) DescribeApsMigrationWorkloads(request *DescribeApsMigrationWorkloadsRequest) (_result *DescribeApsMigrationWorkloadsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeApsMigrationWorkloadsResponse{}
	_body, _err := client.DescribeApsMigrationWorkloadsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the APS progress.
//
// @param request - DescribeApsProgressRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeApsProgressResponse
func (client *Client) DescribeApsProgressWithOptions(request *DescribeApsProgressRequest, runtime *dara.RuntimeOptions) (_result *DescribeApsProgressResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.WorkloadId) {
		body["WorkloadId"] = request.WorkloadId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeApsProgress"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeApsProgressResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the APS progress.
//
// @param request - DescribeApsProgressRequest
//
// @return DescribeApsProgressResponse
func (client *Client) DescribeApsProgress(request *DescribeApsProgressRequest) (_result *DescribeApsProgressResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeApsProgressResponse{}
	_body, _err := client.DescribeApsProgressWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of the resource groups used for data synchronization.
//
// Description:
//
// - Public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - DescribeApsResourceGroupsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeApsResourceGroupsResponse
func (client *Client) DescribeApsResourceGroupsWithOptions(request *DescribeApsResourceGroupsRequest, runtime *dara.RuntimeOptions) (_result *DescribeApsResourceGroupsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.WorkloadId) {
		body["WorkloadId"] = request.WorkloadId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeApsResourceGroups"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeApsResourceGroupsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of the resource groups used for data synchronization.
//
// Description:
//
// - Public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - DescribeApsResourceGroupsRequest
//
// @return DescribeApsResourceGroupsResponse
func (client *Client) DescribeApsResourceGroups(request *DescribeApsResourceGroupsRequest) (_result *DescribeApsResourceGroupsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeApsResourceGroupsResponse{}
	_body, _err := client.DescribeApsResourceGroupsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the SQL audit logs of a cluster.
//
// Description:
//
// - You can query SQL audit logs only when the SQL audit feature is enabled. You can query only the SQL audit logs generated within the last 30 days. If you shutdown the SQL audit feature and then enable it again, you can query only the SQL audit logs generated after the feature is re-enabled. SQL audit logs do not record **INSERT INTO VALUES**, **REPLACE INTO VALUES**, and **UPSERT INTO VALUES*	- operations.
//
// - For the service registration address of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeAuditLogRecordsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAuditLogRecordsResponse
func (client *Client) DescribeAuditLogRecordsWithOptions(request *DescribeAuditLogRecordsRequest, runtime *dara.RuntimeOptions) (_result *DescribeAuditLogRecordsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.DBName) {
		query["DBName"] = request.DBName
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.EngineType) {
		query["EngineType"] = request.EngineType
	}

	if !dara.IsNil(request.HostAddress) {
		query["HostAddress"] = request.HostAddress
	}

	if !dara.IsNil(request.Order) {
		query["Order"] = request.Order
	}

	if !dara.IsNil(request.OrderType) {
		query["OrderType"] = request.OrderType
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

	if !dara.IsNil(request.ProcessId) {
		query["ProcessId"] = request.ProcessId
	}

	if !dara.IsNil(request.ProxyUser) {
		query["ProxyUser"] = request.ProxyUser
	}

	if !dara.IsNil(request.QueryKeyword) {
		query["QueryKeyword"] = request.QueryKeyword
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.SqlType) {
		query["SqlType"] = request.SqlType
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.Succeed) {
		query["Succeed"] = request.Succeed
	}

	if !dara.IsNil(request.User) {
		query["User"] = request.User
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeAuditLogRecords"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAuditLogRecordsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the SQL audit logs of a cluster.
//
// Description:
//
// - You can query SQL audit logs only when the SQL audit feature is enabled. You can query only the SQL audit logs generated within the last 30 days. If you shutdown the SQL audit feature and then enable it again, you can query only the SQL audit logs generated after the feature is re-enabled. SQL audit logs do not record **INSERT INTO VALUES**, **REPLACE INTO VALUES**, and **UPSERT INTO VALUES*	- operations.
//
// - For the service registration address of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeAuditLogRecordsRequest
//
// @return DescribeAuditLogRecordsResponse
func (client *Client) DescribeAuditLogRecords(request *DescribeAuditLogRecordsRequest) (_result *DescribeAuditLogRecordsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeAuditLogRecordsResponse{}
	_body, _err := client.DescribeAuditLogRecordsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the auto-renewal status of subscription clusters.
//
// @param tmpReq - DescribeAutoRenewalAttributeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAutoRenewalAttributeResponse
func (client *Client) DescribeAutoRenewalAttributeWithOptions(tmpReq *DescribeAutoRenewalAttributeRequest, runtime *dara.RuntimeOptions) (_result *DescribeAutoRenewalAttributeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DescribeAutoRenewalAttributeShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.DBClusterId) {
		request.DBClusterIdShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.DBClusterId, dara.String("DBClusterId"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterIdShrink) {
		query["DBClusterId"] = request.DBClusterIdShrink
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

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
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
		Action:      dara.String("DescribeAutoRenewalAttribute"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAutoRenewalAttributeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the auto-renewal status of subscription clusters.
//
// @param request - DescribeAutoRenewalAttributeRequest
//
// @return DescribeAutoRenewalAttributeResponse
func (client *Client) DescribeAutoRenewalAttribute(request *DescribeAutoRenewalAttributeRequest) (_result *DescribeAutoRenewalAttributeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeAutoRenewalAttributeResponse{}
	_body, _err := client.DescribeAutoRenewalAttributeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries available optimization suggestions.
//
// @param request - DescribeAvailableAdvicesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAvailableAdvicesResponse
func (client *Client) DescribeAvailableAdvicesWithOptions(request *DescribeAvailableAdvicesRequest, runtime *dara.RuntimeOptions) (_result *DescribeAvailableAdvicesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AdviceDate) {
		query["AdviceDate"] = request.AdviceDate
	}

	if !dara.IsNil(request.AdviceType) {
		query["AdviceType"] = request.AdviceType
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Keyword) {
		query["Keyword"] = request.Keyword
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.Order) {
		query["Order"] = request.Order
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SchemaTableName) {
		query["SchemaTableName"] = request.SchemaTableName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeAvailableAdvices"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAvailableAdvicesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries available optimization suggestions.
//
// @param request - DescribeAvailableAdvicesRequest
//
// @return DescribeAvailableAdvicesResponse
func (client *Client) DescribeAvailableAdvices(request *DescribeAvailableAdvicesRequest) (_result *DescribeAvailableAdvicesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeAvailableAdvicesResponse{}
	_body, _err := client.DescribeAvailableAdvicesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the backup settings of a cluster.
//
// Description:
//
// For the endpoint of the current service, see [service registration](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeBackupPolicyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeBackupPolicyResponse
func (client *Client) DescribeBackupPolicyWithOptions(request *DescribeBackupPolicyRequest, runtime *dara.RuntimeOptions) (_result *DescribeBackupPolicyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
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
		Action:      dara.String("DescribeBackupPolicy"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeBackupPolicyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the backup settings of a cluster.
//
// Description:
//
// For the endpoint of the current service, see [service registration](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeBackupPolicyRequest
//
// @return DescribeBackupPolicyResponse
func (client *Client) DescribeBackupPolicy(request *DescribeBackupPolicyRequest) (_result *DescribeBackupPolicyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeBackupPolicyResponse{}
	_body, _err := client.DescribeBackupPolicyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the backup sets of an instance.
//
// Description:
//
// For the service registration address of the current service, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeBackupsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeBackupsResponse
func (client *Client) DescribeBackupsWithOptions(request *DescribeBackupsRequest, runtime *dara.RuntimeOptions) (_result *DescribeBackupsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BackupId) {
		query["BackupId"] = request.BackupId
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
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

	if !dara.IsNil(request.Remote) {
		query["Remote"] = request.Remote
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
		Action:      dara.String("DescribeBackups"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeBackupsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the backup sets of an instance.
//
// Description:
//
// For the service registration address of the current service, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeBackupsRequest
//
// @return DescribeBackupsResponse
func (client *Client) DescribeBackups(request *DescribeBackupsRequest) (_result *DescribeBackupsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeBackupsResponse{}
	_body, _err := client.DescribeBackupsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries bad SQL statements that affect instance stability within a specified time range.
//
// @param request - DescribeBadSqlDetectionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeBadSqlDetectionResponse
func (client *Client) DescribeBadSqlDetectionWithOptions(request *DescribeBadSqlDetectionRequest, runtime *dara.RuntimeOptions) (_result *DescribeBadSqlDetectionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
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
		Action:      dara.String("DescribeBadSqlDetection"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeBadSqlDetectionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries bad SQL statements that affect instance stability within a specified time range.
//
// @param request - DescribeBadSqlDetectionRequest
//
// @return DescribeBadSqlDetectionResponse
func (client *Client) DescribeBadSqlDetection(request *DescribeBadSqlDetectionRequest) (_result *DescribeBadSqlDetectionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeBadSqlDetectionResponse{}
	_body, _err := client.DescribeBadSqlDetectionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the IP whitelist for a specified cluster.
//
// Description:
//
// For information about endpoints, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeClusterAccessWhiteListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeClusterAccessWhiteListResponse
func (client *Client) DescribeClusterAccessWhiteListWithOptions(request *DescribeClusterAccessWhiteListRequest, runtime *dara.RuntimeOptions) (_result *DescribeClusterAccessWhiteListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeClusterAccessWhiteList"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeClusterAccessWhiteListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the IP whitelist for a specified cluster.
//
// Description:
//
// For information about endpoints, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeClusterAccessWhiteListRequest
//
// @return DescribeClusterAccessWhiteListResponse
func (client *Client) DescribeClusterAccessWhiteList(request *DescribeClusterAccessWhiteListRequest) (_result *DescribeClusterAccessWhiteListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeClusterAccessWhiteListResponse{}
	_body, _err := client.DescribeClusterAccessWhiteListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the network information of a specified cluster.
//
// Description:
//
// For the endpoint of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeClusterNetInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeClusterNetInfoResponse
func (client *Client) DescribeClusterNetInfoWithOptions(request *DescribeClusterNetInfoRequest, runtime *dara.RuntimeOptions) (_result *DescribeClusterNetInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Engine) {
		query["Engine"] = request.Engine
	}

	if !dara.IsNil(request.ResourceGroupName) {
		query["ResourceGroupName"] = request.ResourceGroupName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeClusterNetInfo"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeClusterNetInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the network information of a specified cluster.
//
// Description:
//
// For the endpoint of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeClusterNetInfoRequest
//
// @return DescribeClusterNetInfoResponse
func (client *Client) DescribeClusterNetInfo(request *DescribeClusterNetInfoRequest) (_result *DescribeClusterNetInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeClusterNetInfoResponse{}
	_body, _err := client.DescribeClusterNetInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the detailed usage of cluster resources.
//
// Description:
//
// For the service registration endpoint of the current service, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeClusterResourceDetailRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeClusterResourceDetailResponse
func (client *Client) DescribeClusterResourceDetailWithOptions(request *DescribeClusterResourceDetailRequest, runtime *dara.RuntimeOptions) (_result *DescribeClusterResourceDetailResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeClusterResourceDetail"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeClusterResourceDetailResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the detailed usage of cluster resources.
//
// Description:
//
// For the service registration endpoint of the current service, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeClusterResourceDetailRequest
//
// @return DescribeClusterResourceDetailResponse
func (client *Client) DescribeClusterResourceDetail(request *DescribeClusterResourceDetailRequest) (_result *DescribeClusterResourceDetailResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeClusterResourceDetailResponse{}
	_body, _err := client.DescribeClusterResourceDetailWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the resource usage of a cluster.
//
// Description:
//
// For the service registration endpoint of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeClusterResourceUsageRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeClusterResourceUsageResponse
func (client *Client) DescribeClusterResourceUsageWithOptions(request *DescribeClusterResourceUsageRequest, runtime *dara.RuntimeOptions) (_result *DescribeClusterResourceUsageResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := openapiutil.Query(dara.ToMap(request))
	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeClusterResourceUsage"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeClusterResourceUsageResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the resource usage of a cluster.
//
// Description:
//
// For the service registration endpoint of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeClusterResourceUsageRequest
//
// @return DescribeClusterResourceUsageResponse
func (client *Client) DescribeClusterResourceUsage(request *DescribeClusterResourceUsageRequest) (_result *DescribeClusterResourceUsageResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeClusterResourceUsageResponse{}
	_body, _err := client.DescribeClusterResourceUsageWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of columns for a specified table.
//
// Description:
//
// - The public endpoint of the region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint of the region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - DescribeColumnsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeColumnsResponse
func (client *Client) DescribeColumnsWithOptions(request *DescribeColumnsRequest, runtime *dara.RuntimeOptions) (_result *DescribeColumnsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SchemaName) {
		query["SchemaName"] = request.SchemaName
	}

	if !dara.IsNil(request.TableName) {
		query["TableName"] = request.TableName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeColumns"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeColumnsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of columns for a specified table.
//
// Description:
//
// - The public endpoint of the region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint of the region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - DescribeColumnsRequest
//
// @return DescribeColumnsResponse
func (client *Client) DescribeColumns(request *DescribeColumnsRequest) (_result *DescribeColumnsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeColumnsResponse{}
	_body, _err := client.DescribeColumnsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries whether the remote build service is enabled in the cluster acceleration configuration.
//
// @param request - DescribeCompactionServiceSwitchRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeCompactionServiceSwitchResponse
func (client *Client) DescribeCompactionServiceSwitchWithOptions(request *DescribeCompactionServiceSwitchRequest, runtime *dara.RuntimeOptions) (_result *DescribeCompactionServiceSwitchResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeCompactionServiceSwitch"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeCompactionServiceSwitchResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries whether the remote build service is enabled in the cluster acceleration configuration.
//
// @param request - DescribeCompactionServiceSwitchRequest
//
// @return DescribeCompactionServiceSwitchResponse
func (client *Client) DescribeCompactionServiceSwitch(request *DescribeCompactionServiceSwitchRequest) (_result *DescribeCompactionServiceSwitchResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeCompactionServiceSwitchResponse{}
	_body, _err := client.DescribeCompactionServiceSwitchWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the compute resource usage of a cluster resource group.
//
// Description:
//
// For the service registration address of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeComputeResourceUsageRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeComputeResourceUsageResponse
func (client *Client) DescribeComputeResourceUsageWithOptions(request *DescribeComputeResourceUsageRequest, runtime *dara.RuntimeOptions) (_result *DescribeComputeResourceUsageResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.ResourceGroupName) {
		query["ResourceGroupName"] = request.ResourceGroupName
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeComputeResourceUsage"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeComputeResourceUsageResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the compute resource usage of a cluster resource group.
//
// Description:
//
// For the service registration address of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeComputeResourceUsageRequest
//
// @return DescribeComputeResourceUsageResponse
func (client *Client) DescribeComputeResourceUsage(request *DescribeComputeResourceUsageRequest) (_result *DescribeComputeResourceUsageResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeComputeResourceUsageResponse{}
	_body, _err := client.DescribeComputeResourceUsageWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the access layer diagnostic results.
//
// @param request - DescribeControllerDetectionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeControllerDetectionResponse
func (client *Client) DescribeControllerDetectionWithOptions(request *DescribeControllerDetectionRequest, runtime *dara.RuntimeOptions) (_result *DescribeControllerDetectionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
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
		Action:      dara.String("DescribeControllerDetection"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeControllerDetectionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the access layer diagnostic results.
//
// @param request - DescribeControllerDetectionRequest
//
// @return DescribeControllerDetectionResponse
func (client *Client) DescribeControllerDetection(request *DescribeControllerDetectionRequest) (_result *DescribeControllerDetectionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeControllerDetectionResponse{}
	_body, _err := client.DescribeControllerDetectionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of a specified cluster.
//
// Description:
//
// For the service registration addresses of this service, see [service registration](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeDBClusterAttributeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDBClusterAttributeResponse
func (client *Client) DescribeDBClusterAttributeWithOptions(request *DescribeDBClusterAttributeRequest, runtime *dara.RuntimeOptions) (_result *DescribeDBClusterAttributeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDBClusterAttribute"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDBClusterAttributeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a specified cluster.
//
// Description:
//
// For the service registration addresses of this service, see [service registration](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeDBClusterAttributeRequest
//
// @return DescribeDBClusterAttributeResponse
func (client *Client) DescribeDBClusterAttribute(request *DescribeDBClusterAttributeRequest) (_result *DescribeDBClusterAttributeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDBClusterAttributeResponse{}
	_body, _err := client.DescribeDBClusterAttributeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Checks the health status of a cluster.
//
// Description:
//
// For the service registration endpoint of the current service, see [Service registration](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeDBClusterHealthStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDBClusterHealthStatusResponse
func (client *Client) DescribeDBClusterHealthStatusWithOptions(request *DescribeDBClusterHealthStatusRequest, runtime *dara.RuntimeOptions) (_result *DescribeDBClusterHealthStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDBClusterHealthStatus"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDBClusterHealthStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Checks the health status of a cluster.
//
// Description:
//
// For the service registration endpoint of the current service, see [Service registration](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeDBClusterHealthStatusRequest
//
// @return DescribeDBClusterHealthStatusResponse
func (client *Client) DescribeDBClusterHealthStatus(request *DescribeDBClusterHealthStatusRequest) (_result *DescribeDBClusterHealthStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDBClusterHealthStatusResponse{}
	_body, _err := client.DescribeDBClusterHealthStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the performance data of a specified cluster.
//
// Description:
//
// For the service registration endpoint of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeDBClusterPerformanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDBClusterPerformanceResponse
func (client *Client) DescribeDBClusterPerformanceWithOptions(request *DescribeDBClusterPerformanceRequest, runtime *dara.RuntimeOptions) (_result *DescribeDBClusterPerformanceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.Key) {
		query["Key"] = request.Key
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourcePools) {
		query["ResourcePools"] = request.ResourcePools
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDBClusterPerformance"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDBClusterPerformanceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the performance data of a specified cluster.
//
// Description:
//
// For the service registration endpoint of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeDBClusterPerformanceRequest
//
// @return DescribeDBClusterPerformanceResponse
func (client *Client) DescribeDBClusterPerformance(request *DescribeDBClusterPerformanceRequest) (_result *DescribeDBClusterPerformanceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDBClusterPerformanceResponse{}
	_body, _err := client.DescribeDBClusterPerformanceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the SSL configuration of a cluster.
//
// Description:
//
//	Warning: This feature is in the invitational preview stage. The console interface and API operations are not yet stable and may be subject to change.
//
// @param request - DescribeDBClusterSSLRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDBClusterSSLResponse
func (client *Client) DescribeDBClusterSSLWithOptions(request *DescribeDBClusterSSLRequest, runtime *dara.RuntimeOptions) (_result *DescribeDBClusterSSLResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDBClusterSSL"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDBClusterSSLResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the SSL configuration of a cluster.
//
// Description:
//
//	Warning: This feature is in the invitational preview stage. The console interface and API operations are not yet stable and may be subject to change.
//
// @param request - DescribeDBClusterSSLRequest
//
// @return DescribeDBClusterSSLResponse
func (client *Client) DescribeDBClusterSSL(request *DescribeDBClusterSSLRequest) (_result *DescribeDBClusterSSLResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDBClusterSSLResponse{}
	_body, _err := client.DescribeDBClusterSSLWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the storage overview of an instance, including the total data size, hot data size, cold data size, and data growth.
//
// Description:
//
// For the service registration address of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeDBClusterSpaceSummaryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDBClusterSpaceSummaryResponse
func (client *Client) DescribeDBClusterSpaceSummaryWithOptions(request *DescribeDBClusterSpaceSummaryRequest, runtime *dara.RuntimeOptions) (_result *DescribeDBClusterSpaceSummaryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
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
		Action:      dara.String("DescribeDBClusterSpaceSummary"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDBClusterSpaceSummaryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the storage overview of an instance, including the total data size, hot data size, cold data size, and data growth.
//
// Description:
//
// For the service registration address of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeDBClusterSpaceSummaryRequest
//
// @return DescribeDBClusterSpaceSummaryResponse
func (client *Client) DescribeDBClusterSpaceSummary(request *DescribeDBClusterSpaceSummaryRequest) (_result *DescribeDBClusterSpaceSummaryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDBClusterSpaceSummaryResponse{}
	_body, _err := client.DescribeDBClusterSpaceSummaryWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the status list of a cluster.
//
// Description:
//
// For the service registration address of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeDBClusterStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDBClusterStatusResponse
func (client *Client) DescribeDBClusterStatusWithOptions(request *DescribeDBClusterStatusRequest, runtime *dara.RuntimeOptions) (_result *DescribeDBClusterStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDBClusterStatus"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDBClusterStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the status list of a cluster.
//
// Description:
//
// For the service registration address of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeDBClusterStatusRequest
//
// @return DescribeDBClusterStatusResponse
func (client *Client) DescribeDBClusterStatus(request *DescribeDBClusterStatusRequest) (_result *DescribeDBClusterStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDBClusterStatusResponse{}
	_body, _err := client.DescribeDBClusterStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// View the Data Lakehouse Edition clusters in the destination region.
//
// Description:
//
// For a current list of service endpoints, see [Service Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeDBClustersRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDBClustersResponse
func (client *Client) DescribeDBClustersWithOptions(request *DescribeDBClustersRequest, runtime *dara.RuntimeOptions) (_result *DescribeDBClustersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterDescription) {
		query["DBClusterDescription"] = request.DBClusterDescription
	}

	if !dara.IsNil(request.DBClusterIds) {
		query["DBClusterIds"] = request.DBClusterIds
	}

	if !dara.IsNil(request.DBClusterStatus) {
		query["DBClusterStatus"] = request.DBClusterStatus
	}

	if !dara.IsNil(request.DBClusterVersion) {
		query["DBClusterVersion"] = request.DBClusterVersion
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ProductVersion) {
		query["ProductVersion"] = request.ProductVersion
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.Tag) {
		query["Tag"] = request.Tag
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDBClusters"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDBClustersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// View the Data Lakehouse Edition clusters in the destination region.
//
// Description:
//
// For a current list of service endpoints, see [Service Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeDBClustersRequest
//
// @return DescribeDBClustersResponse
func (client *Client) DescribeDBClusters(request *DescribeDBClustersRequest) (_result *DescribeDBClustersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDBClustersResponse{}
	_body, _err := client.DescribeDBClustersWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the resource group information of a cluster.
//
// Description:
//
// For the service registration endpoint of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeDBResourceGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDBResourceGroupResponse
func (client *Client) DescribeDBResourceGroupWithOptions(request *DescribeDBResourceGroupRequest, runtime *dara.RuntimeOptions) (_result *DescribeDBResourceGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.GroupName) {
		query["GroupName"] = request.GroupName
	}

	if !dara.IsNil(request.GroupType) {
		query["GroupType"] = request.GroupType
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDBResourceGroup"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDBResourceGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the resource group information of a cluster.
//
// Description:
//
// For the service registration endpoint of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeDBResourceGroupRequest
//
// @return DescribeDBResourceGroupResponse
func (client *Client) DescribeDBResourceGroup(request *DescribeDBResourceGroupRequest) (_result *DescribeDBResourceGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDBResourceGroupResponse{}
	_body, _err := client.DescribeDBResourceGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the deduplicated statistics information of SQL statements that meet the specified conditional retrieve in an AnalyticDB for MySQL Data Lakehouse Edition (3.0) cluster across dimensions such as resource groups, database names, usernames, and access source addresses.
//
// Description:
//
// For the service registration endpoint of this service, see [Service registration endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeDiagnosisDimensionsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDiagnosisDimensionsResponse
func (client *Client) DescribeDiagnosisDimensionsWithOptions(request *DescribeDiagnosisDimensionsRequest, runtime *dara.RuntimeOptions) (_result *DescribeDiagnosisDimensionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.QueryCondition) {
		query["QueryCondition"] = request.QueryCondition
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDiagnosisDimensions"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDiagnosisDimensionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the deduplicated statistics information of SQL statements that meet the specified conditional retrieve in an AnalyticDB for MySQL Data Lakehouse Edition (3.0) cluster across dimensions such as resource groups, database names, usernames, and access source addresses.
//
// Description:
//
// For the service registration endpoint of this service, see [Service registration endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeDiagnosisDimensionsRequest
//
// @return DescribeDiagnosisDimensionsResponse
func (client *Client) DescribeDiagnosisDimensions(request *DescribeDiagnosisDimensionsRequest) (_result *DescribeDiagnosisDimensionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDiagnosisDimensionsResponse{}
	_body, _err := client.DescribeDiagnosisDimensionsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the SQL summary information that meets specified conditions in a specified AnalyticDB for MySQL cluster.
//
// Description:
//
// For the service registration address of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeDiagnosisRecordsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDiagnosisRecordsResponse
func (client *Client) DescribeDiagnosisRecordsWithOptions(request *DescribeDiagnosisRecordsRequest, runtime *dara.RuntimeOptions) (_result *DescribeDiagnosisRecordsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientIp) {
		query["ClientIp"] = request.ClientIp
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Database) {
		query["Database"] = request.Database
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.Keyword) {
		query["Keyword"] = request.Keyword
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.MaxPeakMemory) {
		query["MaxPeakMemory"] = request.MaxPeakMemory
	}

	if !dara.IsNil(request.MaxScanSize) {
		query["MaxScanSize"] = request.MaxScanSize
	}

	if !dara.IsNil(request.MinPeakMemory) {
		query["MinPeakMemory"] = request.MinPeakMemory
	}

	if !dara.IsNil(request.MinScanSize) {
		query["MinScanSize"] = request.MinScanSize
	}

	if !dara.IsNil(request.Order) {
		query["Order"] = request.Order
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.PatternId) {
		query["PatternId"] = request.PatternId
	}

	if !dara.IsNil(request.QueryCondition) {
		query["QueryCondition"] = request.QueryCondition
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceGroup) {
		query["ResourceGroup"] = request.ResourceGroup
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.UserName) {
		query["UserName"] = request.UserName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDiagnosisRecords"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDiagnosisRecordsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the SQL summary information that meets specified conditions in a specified AnalyticDB for MySQL cluster.
//
// Description:
//
// For the service registration address of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeDiagnosisRecordsRequest
//
// @return DescribeDiagnosisRecordsResponse
func (client *Client) DescribeDiagnosisRecords(request *DescribeDiagnosisRecordsRequest) (_result *DescribeDiagnosisRecordsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDiagnosisRecordsResponse{}
	_body, _err := client.DescribeDiagnosisRecordsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the execution details of a specific SQL statement, including the execution plan, runtime information, resource usage, and self-diagnosis results.
//
// Description:
//
// For the service registration address of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeDiagnosisSQLInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDiagnosisSQLInfoResponse
func (client *Client) DescribeDiagnosisSQLInfoWithOptions(request *DescribeDiagnosisSQLInfoRequest, runtime *dara.RuntimeOptions) (_result *DescribeDiagnosisSQLInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.ProcessId) {
		query["ProcessId"] = request.ProcessId
	}

	if !dara.IsNil(request.ProcessRcHost) {
		query["ProcessRcHost"] = request.ProcessRcHost
	}

	if !dara.IsNil(request.ProcessStartTime) {
		query["ProcessStartTime"] = request.ProcessStartTime
	}

	if !dara.IsNil(request.ProcessState) {
		query["ProcessState"] = request.ProcessState
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDiagnosisSQLInfo"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDiagnosisSQLInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the execution details of a specific SQL statement, including the execution plan, runtime information, resource usage, and self-diagnosis results.
//
// Description:
//
// For the service registration address of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeDiagnosisSQLInfoRequest
//
// @return DescribeDiagnosisSQLInfoResponse
func (client *Client) DescribeDiagnosisSQLInfo(request *DescribeDiagnosisSQLInfoRequest) (_result *DescribeDiagnosisSQLInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDiagnosisSQLInfoResponse{}
	_body, _err := client.DescribeDiagnosisSQLInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the list of the last five SQL query download tasks in the specified AnalyticDB for MySQL Data Lakehouse Edition (3.0) cluster.
//
// Description:
//
// For the service registration endpoint of the current service, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeDownloadRecordsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDownloadRecordsResponse
func (client *Client) DescribeDownloadRecordsWithOptions(request *DescribeDownloadRecordsRequest, runtime *dara.RuntimeOptions) (_result *DescribeDownloadRecordsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDownloadRecords"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDownloadRecordsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the list of the last five SQL query download tasks in the specified AnalyticDB for MySQL Data Lakehouse Edition (3.0) cluster.
//
// Description:
//
// For the service registration endpoint of the current service, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeDownloadRecordsRequest
//
// @return DescribeDownloadRecordsResponse
func (client *Client) DescribeDownloadRecords(request *DescribeDownloadRecordsRequest) (_result *DescribeDownloadRecordsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDownloadRecordsResponse{}
	_body, _err := client.DescribeDownloadRecordsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of an elastic plan for a cluster.
//
// Description:
//
// For the service registration endpoint of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeElasticPlanAttributeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeElasticPlanAttributeResponse
func (client *Client) DescribeElasticPlanAttributeWithOptions(request *DescribeElasticPlanAttributeRequest, runtime *dara.RuntimeOptions) (_result *DescribeElasticPlanAttributeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.ElasticPlanName) {
		query["ElasticPlanName"] = request.ElasticPlanName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeElasticPlanAttribute"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeElasticPlanAttributeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of an elastic plan for a cluster.
//
// Description:
//
// For the service registration endpoint of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeElasticPlanAttributeRequest
//
// @return DescribeElasticPlanAttributeResponse
func (client *Client) DescribeElasticPlanAttribute(request *DescribeElasticPlanAttributeRequest) (_result *DescribeElasticPlanAttributeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeElasticPlanAttributeResponse{}
	_body, _err := client.DescribeElasticPlanAttributeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the elastic plan jobs of a cluster.
//
// Description:
//
// For the service registration address of the current service, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeElasticPlanJobsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeElasticPlanJobsResponse
func (client *Client) DescribeElasticPlanJobsWithOptions(request *DescribeElasticPlanJobsRequest, runtime *dara.RuntimeOptions) (_result *DescribeElasticPlanJobsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.ElasticPlanName) {
		query["ElasticPlanName"] = request.ElasticPlanName
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ResourceGroupName) {
		query["ResourceGroupName"] = request.ResourceGroupName
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeElasticPlanJobs"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeElasticPlanJobsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the elastic plan jobs of a cluster.
//
// Description:
//
// For the service registration address of the current service, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeElasticPlanJobsRequest
//
// @return DescribeElasticPlanJobsResponse
func (client *Client) DescribeElasticPlanJobs(request *DescribeElasticPlanJobsRequest) (_result *DescribeElasticPlanJobsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeElasticPlanJobsResponse{}
	_body, _err := client.DescribeElasticPlanJobsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of specifications supported by different types of elastic plans for a cluster.
//
// Description:
//
// For the service registration endpoint of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeElasticPlanSpecificationsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeElasticPlanSpecificationsResponse
func (client *Client) DescribeElasticPlanSpecificationsWithOptions(request *DescribeElasticPlanSpecificationsRequest, runtime *dara.RuntimeOptions) (_result *DescribeElasticPlanSpecificationsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.ResourceGroupName) {
		query["ResourceGroupName"] = request.ResourceGroupName
	}

	if !dara.IsNil(request.Type) {
		query["Type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeElasticPlanSpecifications"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeElasticPlanSpecificationsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of specifications supported by different types of elastic plans for a cluster.
//
// Description:
//
// For the service registration endpoint of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeElasticPlanSpecificationsRequest
//
// @return DescribeElasticPlanSpecificationsResponse
func (client *Client) DescribeElasticPlanSpecifications(request *DescribeElasticPlanSpecificationsRequest) (_result *DescribeElasticPlanSpecificationsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeElasticPlanSpecificationsResponse{}
	_body, _err := client.DescribeElasticPlanSpecificationsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the elastic plans of a cluster by using a conditional query.
//
// Description:
//
// For the service registration address of the current service, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeElasticPlansRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeElasticPlansResponse
func (client *Client) DescribeElasticPlansWithOptions(request *DescribeElasticPlansRequest, runtime *dara.RuntimeOptions) (_result *DescribeElasticPlansResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.ElasticPlanName) {
		query["ElasticPlanName"] = request.ElasticPlanName
	}

	if !dara.IsNil(request.Enabled) {
		query["Enabled"] = request.Enabled
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ResourceGroupName) {
		query["ResourceGroupName"] = request.ResourceGroupName
	}

	if !dara.IsNil(request.Type) {
		query["Type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeElasticPlans"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeElasticPlansResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the elastic plans of a cluster by using a conditional query.
//
// Description:
//
// For the service registration address of the current service, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeElasticPlansRequest
//
// @return DescribeElasticPlansResponse
func (client *Client) DescribeElasticPlans(request *DescribeElasticPlansRequest) (_result *DescribeElasticPlansResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeElasticPlansResponse{}
	_body, _err := client.DescribeElasticPlansWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the supported permission levels and permissions.
//
// Description:
//
// - The global public endpoint: `adb.aliyuncs.com`.
//
// - The public endpoint of a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint of a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - DescribeEnabledPrivilegesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeEnabledPrivilegesResponse
func (client *Client) DescribeEnabledPrivilegesWithOptions(request *DescribeEnabledPrivilegesRequest, runtime *dara.RuntimeOptions) (_result *DescribeEnabledPrivilegesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := openapiutil.Query(dara.ToMap(request))
	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeEnabledPrivileges"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeEnabledPrivilegesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the supported permission levels and permissions.
//
// Description:
//
// - The global public endpoint: `adb.aliyuncs.com`.
//
// - The public endpoint of a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint of a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - DescribeEnabledPrivilegesRequest
//
// @return DescribeEnabledPrivilegesResponse
func (client *Client) DescribeEnabledPrivileges(request *DescribeEnabledPrivilegesRequest) (_result *DescribeEnabledPrivilegesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeEnabledPrivilegesResponse{}
	_body, _err := client.DescribeEnabledPrivilegesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the acceleration configuration of a cluster and the cloud disk cache size in GB.
//
// @param request - DescribeEssdCacheConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeEssdCacheConfigResponse
func (client *Client) DescribeEssdCacheConfigWithOptions(request *DescribeEssdCacheConfigRequest, runtime *dara.RuntimeOptions) (_result *DescribeEssdCacheConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeEssdCacheConfig"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeEssdCacheConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the acceleration configuration of a cluster and the cloud disk cache size in GB.
//
// @param request - DescribeEssdCacheConfigRequest
//
// @return DescribeEssdCacheConfigResponse
func (client *Client) DescribeEssdCacheConfig(request *DescribeEssdCacheConfigRequest) (_result *DescribeEssdCacheConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeEssdCacheConfigResponse{}
	_body, _err := client.DescribeEssdCacheConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the information about tables that have excessive primary key fields in an AnalyticDB for MySQL Data Lakehouse Edition (V5.0) cluster.
//
// @param request - DescribeExcessivePrimaryKeysRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeExcessivePrimaryKeysResponse
func (client *Client) DescribeExcessivePrimaryKeysWithOptions(request *DescribeExcessivePrimaryKeysRequest, runtime *dara.RuntimeOptions) (_result *DescribeExcessivePrimaryKeysResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.Order) {
		query["Order"] = request.Order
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

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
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
		Action:      dara.String("DescribeExcessivePrimaryKeys"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeExcessivePrimaryKeysResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the information about tables that have excessive primary key fields in an AnalyticDB for MySQL Data Lakehouse Edition (V5.0) cluster.
//
// @param request - DescribeExcessivePrimaryKeysRequest
//
// @return DescribeExcessivePrimaryKeysResponse
func (client *Client) DescribeExcessivePrimaryKeys(request *DescribeExcessivePrimaryKeysRequest) (_result *DescribeExcessivePrimaryKeysResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeExcessivePrimaryKeysResponse{}
	_body, _err := client.DescribeExcessivePrimaryKeysWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the diagnostic results of the compute layer.
//
// @param request - DescribeExecutorDetectionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeExecutorDetectionResponse
func (client *Client) DescribeExecutorDetectionWithOptions(request *DescribeExecutorDetectionRequest, runtime *dara.RuntimeOptions) (_result *DescribeExecutorDetectionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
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
		Action:      dara.String("DescribeExecutorDetection"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeExecutorDetectionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the diagnostic results of the compute layer.
//
// @param request - DescribeExecutorDetectionRequest
//
// @return DescribeExecutorDetectionResponse
func (client *Client) DescribeExecutorDetection(request *DescribeExecutorDetectionRequest) (_result *DescribeExecutorDetectionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeExecutorDetectionResponse{}
	_body, _err := client.DescribeExecutorDetectionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries historical task records.
//
// Description:
//
// Only tasks from the last 30 days can be viewed.
//
// @param request - DescribeHistoryTasksRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeHistoryTasksResponse
func (client *Client) DescribeHistoryTasksWithOptions(request *DescribeHistoryTasksRequest, runtime *dara.RuntimeOptions) (_result *DescribeHistoryTasksResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FromExecTime) {
		query["FromExecTime"] = request.FromExecTime
	}

	if !dara.IsNil(request.FromStartTime) {
		query["FromStartTime"] = request.FromStartTime
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.InstanceType) {
		query["InstanceType"] = request.InstanceType
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	if !dara.IsNil(request.TaskId) {
		query["TaskId"] = request.TaskId
	}

	if !dara.IsNil(request.TaskType) {
		query["TaskType"] = request.TaskType
	}

	if !dara.IsNil(request.ToExecTime) {
		query["ToExecTime"] = request.ToExecTime
	}

	if !dara.IsNil(request.ToStartTime) {
		query["ToStartTime"] = request.ToStartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeHistoryTasks"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeHistoryTasksResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries historical task records.
//
// Description:
//
// Only tasks from the last 30 days can be viewed.
//
// @param request - DescribeHistoryTasksRequest
//
// @return DescribeHistoryTasksResponse
func (client *Client) DescribeHistoryTasks(request *DescribeHistoryTasksRequest) (_result *DescribeHistoryTasksResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeHistoryTasksResponse{}
	_body, _err := client.DescribeHistoryTasksWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries task statistics in the task center.
//
// @param request - DescribeHistoryTasksStatRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeHistoryTasksStatResponse
func (client *Client) DescribeHistoryTasksStatWithOptions(request *DescribeHistoryTasksStatRequest, runtime *dara.RuntimeOptions) (_result *DescribeHistoryTasksStatResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FromExecTime) {
		query["FromExecTime"] = request.FromExecTime
	}

	if !dara.IsNil(request.FromStartTime) {
		query["FromStartTime"] = request.FromStartTime
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	if !dara.IsNil(request.TaskId) {
		query["TaskId"] = request.TaskId
	}

	if !dara.IsNil(request.TaskType) {
		query["TaskType"] = request.TaskType
	}

	if !dara.IsNil(request.ToExecTime) {
		query["ToExecTime"] = request.ToExecTime
	}

	if !dara.IsNil(request.ToStartTime) {
		query["ToStartTime"] = request.ToStartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeHistoryTasksStat"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeHistoryTasksStatResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries task statistics in the task center.
//
// @param request - DescribeHistoryTasksStatRequest
//
// @return DescribeHistoryTasksStatResponse
func (client *Client) DescribeHistoryTasksStat(request *DescribeHistoryTasksStatRequest) (_result *DescribeHistoryTasksStatResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeHistoryTasksStatResponse{}
	_body, _err := client.DescribeHistoryTasksStatWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the disk usage of all storage nodes.
//
// Description:
//
// For the endpoint of the current service, refer to [service registration](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeInclinedNodesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeInclinedNodesResponse
func (client *Client) DescribeInclinedNodesWithOptions(request *DescribeInclinedNodesRequest, runtime *dara.RuntimeOptions) (_result *DescribeInclinedNodesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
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
		Action:      dara.String("DescribeInclinedNodes"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeInclinedNodesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the disk usage of all storage nodes.
//
// Description:
//
// For the endpoint of the current service, refer to [service registration](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeInclinedNodesRequest
//
// @return DescribeInclinedNodesResponse
func (client *Client) DescribeInclinedNodes(request *DescribeInclinedNodesRequest) (_result *DescribeInclinedNodesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeInclinedNodesResponse{}
	_body, _err := client.DescribeInclinedNodesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the information about skewed tables for an AnalyticDB for MySQL cluster.
//
// @param request - DescribeInclinedTablesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeInclinedTablesResponse
func (client *Client) DescribeInclinedTablesWithOptions(request *DescribeInclinedTablesRequest, runtime *dara.RuntimeOptions) (_result *DescribeInclinedTablesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.Order) {
		query["Order"] = request.Order
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TableType) {
		query["TableType"] = request.TableType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeInclinedTables"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeInclinedTablesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the information about skewed tables for an AnalyticDB for MySQL cluster.
//
// @param request - DescribeInclinedTablesRequest
//
// @return DescribeInclinedTablesResponse
func (client *Client) DescribeInclinedTables(request *DescribeInclinedTablesRequest) (_result *DescribeInclinedTablesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeInclinedTablesResponse{}
	_body, _err := client.DescribeInclinedTablesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the resource usage statistics of jobs.
//
// Description:
//
// For the service registration endpoint of the current service, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeJobResourceUsageRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeJobResourceUsageResponse
func (client *Client) DescribeJobResourceUsageWithOptions(request *DescribeJobResourceUsageRequest, runtime *dara.RuntimeOptions) (_result *DescribeJobResourceUsageResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SparkAppName) {
		query["SparkAppName"] = request.SparkAppName
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeJobResourceUsage"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeJobResourceUsageResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the resource usage statistics of jobs.
//
// Description:
//
// For the service registration endpoint of the current service, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeJobResourceUsageRequest
//
// @return DescribeJobResourceUsageResponse
func (client *Client) DescribeJobResourceUsage(request *DescribeJobResourceUsageRequest) (_result *DescribeJobResourceUsageResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeJobResourceUsageResponse{}
	_body, _err := client.DescribeJobResourceUsageWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Calls the DescrbeKernelVersion operation to query the kernel version information of the target cluster.
//
// @param request - DescribeKernelVersionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeKernelVersionResponse
func (client *Client) DescribeKernelVersionWithOptions(request *DescribeKernelVersionRequest, runtime *dara.RuntimeOptions) (_result *DescribeKernelVersionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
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
		Action:      dara.String("DescribeKernelVersion"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeKernelVersionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Calls the DescrbeKernelVersion operation to query the kernel version information of the target cluster.
//
// @param request - DescribeKernelVersionRequest
//
// @return DescribeKernelVersionResponse
func (client *Client) DescribeKernelVersion(request *DescribeKernelVersionRequest) (_result *DescribeKernelVersionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeKernelVersionResponse{}
	_body, _err := client.DescribeKernelVersionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the size of the lake storage acceleration cache space for a cluster.
//
// @param request - DescribeLakeCacheSizeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeLakeCacheSizeResponse
func (client *Client) DescribeLakeCacheSizeWithOptions(request *DescribeLakeCacheSizeRequest, runtime *dara.RuntimeOptions) (_result *DescribeLakeCacheSizeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeLakeCacheSize"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeLakeCacheSizeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the size of the lake storage acceleration cache space for a cluster.
//
// @param request - DescribeLakeCacheSizeRequest
//
// @return DescribeLakeCacheSizeResponse
func (client *Client) DescribeLakeCacheSize(request *DescribeLakeCacheSizeRequest) (_result *DescribeLakeCacheSizeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeLakeCacheSizeResponse{}
	_body, _err := client.DescribeLakeCacheSizeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the results of a materialized view recommendation task.
//
// Description:
//
// For information about the endpoints of this service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeMVRecommendResultsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeMVRecommendResultsResponse
func (client *Client) DescribeMVRecommendResultsWithOptions(request *DescribeMVRecommendResultsRequest, runtime *dara.RuntimeOptions) (_result *DescribeMVRecommendResultsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ActionInner) {
		query["ActionInner"] = request.ActionInner
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.From) {
		query["From"] = request.From
	}

	if !dara.IsNil(request.OrderBy) {
		query["OrderBy"] = request.OrderBy
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SubQueryId) {
		query["SubQueryId"] = request.SubQueryId
	}

	if !dara.IsNil(request.SubtaskId) {
		query["SubtaskId"] = request.SubtaskId
	}

	if !dara.IsNil(request.TaskName) {
		query["TaskName"] = request.TaskName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeMVRecommendResults"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeMVRecommendResultsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the results of a materialized view recommendation task.
//
// Description:
//
// For information about the endpoints of this service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeMVRecommendResultsRequest
//
// @return DescribeMVRecommendResultsResponse
func (client *Client) DescribeMVRecommendResults(request *DescribeMVRecommendResultsRequest) (_result *DescribeMVRecommendResultsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeMVRecommendResultsResponse{}
	_body, _err := client.DescribeMVRecommendResultsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of subtask executions for a materialized view recommendation task.
//
// @param request - DescribeMvRecommendSubTasksRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeMvRecommendSubTasksResponse
func (client *Client) DescribeMvRecommendSubTasksWithOptions(request *DescribeMvRecommendSubTasksRequest, runtime *dara.RuntimeOptions) (_result *DescribeMvRecommendSubTasksResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ActionInner) {
		query["ActionInner"] = request.ActionInner
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.From) {
		query["From"] = request.From
	}

	if !dara.IsNil(request.OrderBy) {
		query["OrderBy"] = request.OrderBy
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SubtaskId) {
		query["SubtaskId"] = request.SubtaskId
	}

	if !dara.IsNil(request.TaskName) {
		query["TaskName"] = request.TaskName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeMvRecommendSubTasks"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeMvRecommendSubTasksResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of subtask executions for a materialized view recommendation task.
//
// @param request - DescribeMvRecommendSubTasksRequest
//
// @return DescribeMvRecommendSubTasksResponse
func (client *Client) DescribeMvRecommendSubTasks(request *DescribeMvRecommendSubTasksRequest) (_result *DescribeMvRecommendSubTasksResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeMvRecommendSubTasksResponse{}
	_body, _err := client.DescribeMvRecommendSubTasksWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of materialized view recommendation tasks.
//
// @param request - DescribeMvRecommendTasksRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeMvRecommendTasksResponse
func (client *Client) DescribeMvRecommendTasksWithOptions(request *DescribeMvRecommendTasksRequest, runtime *dara.RuntimeOptions) (_result *DescribeMvRecommendTasksResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ActionInner) {
		query["ActionInner"] = request.ActionInner
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.From) {
		query["From"] = request.From
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TaskName) {
		query["TaskName"] = request.TaskName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeMvRecommendTasks"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeMvRecommendTasksResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of materialized view recommendation tasks.
//
// @param request - DescribeMvRecommendTasksRequest
//
// @return DescribeMvRecommendTasksResponse
func (client *Client) DescribeMvRecommendTasks(request *DescribeMvRecommendTasksRequest) (_result *DescribeMvRecommendTasksResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeMvRecommendTasksResponse{}
	_body, _err := client.DescribeMvRecommendTasksWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the authorization status of a service account.
//
// @param request - DescribeOperatorPermissionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeOperatorPermissionResponse
func (client *Client) DescribeOperatorPermissionWithOptions(request *DescribeOperatorPermissionRequest, runtime *dara.RuntimeOptions) (_result *DescribeOperatorPermissionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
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
		Action:      dara.String("DescribeOperatorPermission"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeOperatorPermissionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the authorization status of a service account.
//
// @param request - DescribeOperatorPermissionRequest
//
// @return DescribeOperatorPermissionResponse
func (client *Client) DescribeOperatorPermission(request *DescribeOperatorPermissionRequest) (_result *DescribeOperatorPermissionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeOperatorPermissionResponse{}
	_body, _err := client.DescribeOperatorPermissionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Checks non-partitioned tables in a cluster for unreasonable configurations.
//
// @param request - DescribeOversizeNonPartitionTableInfosRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeOversizeNonPartitionTableInfosResponse
func (client *Client) DescribeOversizeNonPartitionTableInfosWithOptions(request *DescribeOversizeNonPartitionTableInfosRequest, runtime *dara.RuntimeOptions) (_result *DescribeOversizeNonPartitionTableInfosResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.Order) {
		query["Order"] = request.Order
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

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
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
		Action:      dara.String("DescribeOversizeNonPartitionTableInfos"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeOversizeNonPartitionTableInfosResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Checks non-partitioned tables in a cluster for unreasonable configurations.
//
// @param request - DescribeOversizeNonPartitionTableInfosRequest
//
// @return DescribeOversizeNonPartitionTableInfosResponse
func (client *Client) DescribeOversizeNonPartitionTableInfos(request *DescribeOversizeNonPartitionTableInfosRequest) (_result *DescribeOversizeNonPartitionTableInfosResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeOversizeNonPartitionTableInfosResponse{}
	_body, _err := client.DescribeOversizeNonPartitionTableInfosWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of various metrics, such as query time and average memory consumption, for SQL patterns in a cluster within a specified time period.
//
// Description:
//
// For the endpoint of the current service, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribePatternPerformanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribePatternPerformanceResponse
func (client *Client) DescribePatternPerformanceWithOptions(request *DescribePatternPerformanceRequest, runtime *dara.RuntimeOptions) (_result *DescribePatternPerformanceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.PatternId) {
		query["PatternId"] = request.PatternId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribePatternPerformance"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribePatternPerformanceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of various metrics, such as query time and average memory consumption, for SQL patterns in a cluster within a specified time period.
//
// Description:
//
// For the endpoint of the current service, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribePatternPerformanceRequest
//
// @return DescribePatternPerformanceResponse
func (client *Client) DescribePatternPerformance(request *DescribePatternPerformanceRequest) (_result *DescribePatternPerformanceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribePatternPerformanceResponse{}
	_body, _err := client.DescribePatternPerformanceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of a monitoring view.
//
// @param request - DescribePerformanceViewAttributeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribePerformanceViewAttributeResponse
func (client *Client) DescribePerformanceViewAttributeWithOptions(request *DescribePerformanceViewAttributeRequest, runtime *dara.RuntimeOptions) (_result *DescribePerformanceViewAttributeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.ViewName) {
		query["ViewName"] = request.ViewName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribePerformanceViewAttribute"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribePerformanceViewAttributeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a monitoring view.
//
// @param request - DescribePerformanceViewAttributeRequest
//
// @return DescribePerformanceViewAttributeResponse
func (client *Client) DescribePerformanceViewAttribute(request *DescribePerformanceViewAttributeRequest) (_result *DescribePerformanceViewAttributeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribePerformanceViewAttributeResponse{}
	_body, _err := client.DescribePerformanceViewAttributeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a list of monitoring views.
//
// @param request - DescribePerformanceViewsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribePerformanceViewsResponse
func (client *Client) DescribePerformanceViewsWithOptions(request *DescribePerformanceViewsRequest, runtime *dara.RuntimeOptions) (_result *DescribePerformanceViewsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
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
		Action:      dara.String("DescribePerformanceViews"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribePerformanceViewsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of monitoring views.
//
// @param request - DescribePerformanceViewsRequest
//
// @return DescribePerformanceViewsResponse
func (client *Client) DescribePerformanceViews(request *DescribePerformanceViewsRequest) (_result *DescribePerformanceViewsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribePerformanceViewsResponse{}
	_body, _err := client.DescribePerformanceViewsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the running queries of an instance.
//
// @param request - DescribeProcessListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeProcessListResponse
func (client *Client) DescribeProcessListWithOptions(request *DescribeProcessListRequest, runtime *dara.RuntimeOptions) (_result *DescribeProcessListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Keyword) {
		query["Keyword"] = request.Keyword
	}

	if !dara.IsNil(request.Order) {
		query["Order"] = request.Order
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

	if !dara.IsNil(request.RunningTime) {
		query["RunningTime"] = request.RunningTime
	}

	if !dara.IsNil(request.ShowFull) {
		query["ShowFull"] = request.ShowFull
	}

	if !dara.IsNil(request.User) {
		query["User"] = request.User
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeProcessList"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeProcessListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the running queries of an instance.
//
// @param request - DescribeProcessListRequest
//
// @return DescribeProcessListResponse
func (client *Client) DescribeProcessList(request *DescribeProcessListRequest) (_result *DescribeProcessListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeProcessListResponse{}
	_body, _err := client.DescribeProcessListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the regions and zones supported by AnalyticDB for MySQL Data Lakehouse Edition.
//
// Description:
//
// For the service registration endpoint of this service, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeRegionsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeRegionsResponse
func (client *Client) DescribeRegionsWithOptions(request *DescribeRegionsRequest, runtime *dara.RuntimeOptions) (_result *DescribeRegionsResponse, _err error) {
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

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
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
		Action:      dara.String("DescribeRegions"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeRegionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the regions and zones supported by AnalyticDB for MySQL Data Lakehouse Edition.
//
// Description:
//
// For the service registration endpoint of this service, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeRegionsRequest
//
// @return DescribeRegionsResponse
func (client *Client) DescribeRegions(request *DescribeRegionsRequest) (_result *DescribeRegionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeRegionsResponse{}
	_body, _err := client.DescribeRegionsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the information about resource group specifications.
//
// Description:
//
// For the service registration address of the current service, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeResourceGroupSpecRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeResourceGroupSpecResponse
func (client *Client) DescribeResourceGroupSpecWithOptions(request *DescribeResourceGroupSpecRequest, runtime *dara.RuntimeOptions) (_result *DescribeResourceGroupSpecResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceGroupType) {
		query["ResourceGroupType"] = request.ResourceGroupType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeResourceGroupSpec"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeResourceGroupSpecResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the information about resource group specifications.
//
// Description:
//
// For the service registration address of the current service, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeResourceGroupSpecRequest
//
// @return DescribeResourceGroupSpecResponse
func (client *Client) DescribeResourceGroupSpec(request *DescribeResourceGroupSpecRequest) (_result *DescribeResourceGroupSpecResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeResourceGroupSpecResponse{}
	_body, _err := client.DescribeResourceGroupSpecWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the result set export configurations.
//
// @param request - DescribeResultExportConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeResultExportConfigResponse
func (client *Client) DescribeResultExportConfigWithOptions(request *DescribeResultExportConfigRequest, runtime *dara.RuntimeOptions) (_result *DescribeResultExportConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.ExportType) {
		query["ExportType"] = request.ExportType
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeResultExportConfig"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeResultExportConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the result set export configurations.
//
// @param request - DescribeResultExportConfigRequest
//
// @return DescribeResultExportConfigResponse
func (client *Client) DescribeResultExportConfig(request *DescribeResultExportConfigRequest) (_result *DescribeResultExportConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeResultExportConfigResponse{}
	_body, _err := client.DescribeResultExportConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of SQL patterns for an AnalyticDB for MySQL Data Lakehouse Edition cluster within a specified date range.
//
// Description:
//
// - The public endpoint for the center: `adb.aliyuncs.com`.
//
// - The public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - DescribeSQLPatternsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSQLPatternsResponse
func (client *Client) DescribeSQLPatternsWithOptions(request *DescribeSQLPatternsRequest, runtime *dara.RuntimeOptions) (_result *DescribeSQLPatternsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.Keyword) {
		query["Keyword"] = request.Keyword
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.Order) {
		query["Order"] = request.Order
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SqlPatternHash) {
		query["SqlPatternHash"] = request.SqlPatternHash
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.UserName) {
		query["UserName"] = request.UserName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSQLPatterns"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSQLPatternsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of SQL patterns for an AnalyticDB for MySQL Data Lakehouse Edition cluster within a specified date range.
//
// Description:
//
// - The public endpoint for the center: `adb.aliyuncs.com`.
//
// - The public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - DescribeSQLPatternsRequest
//
// @return DescribeSQLPatternsResponse
func (client *Client) DescribeSQLPatterns(request *DescribeSQLPatternsRequest) (_result *DescribeSQLPatternsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSQLPatternsResponse{}
	_body, _err := client.DescribeSQLPatternsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the registered WebSocket domain names.
//
// @param request - DescribeSQLWebSocketDomainRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSQLWebSocketDomainResponse
func (client *Client) DescribeSQLWebSocketDomainWithOptions(request *DescribeSQLWebSocketDomainRequest, runtime *dara.RuntimeOptions) (_result *DescribeSQLWebSocketDomainResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Module) {
		query["Module"] = request.Module
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSQLWebSocketDomain"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSQLWebSocketDomainResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the registered WebSocket domain names.
//
// @param request - DescribeSQLWebSocketDomainRequest
//
// @return DescribeSQLWebSocketDomainResponse
func (client *Client) DescribeSQLWebSocketDomain(request *DescribeSQLWebSocketDomainRequest) (_result *DescribeSQLWebSocketDomainResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSQLWebSocketDomainResponse{}
	_body, _err := client.DescribeSQLWebSocketDomainWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a list of databases in an AnalyticDB for MySQL cluster.
//
// Description:
//
//	  Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - DescribeSchemasRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSchemasResponse
func (client *Client) DescribeSchemasWithOptions(request *DescribeSchemasRequest, runtime *dara.RuntimeOptions) (_result *DescribeSchemasResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSchemas"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSchemasResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of databases in an AnalyticDB for MySQL cluster.
//
// Description:
//
//	  Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - DescribeSchemasRequest
//
// @return DescribeSchemasResponse
func (client *Client) DescribeSchemas(request *DescribeSchemasRequest) (_result *DescribeSchemasResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSchemasResponse{}
	_body, _err := client.DescribeSchemasWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the diagnostic information of a Spark application.
//
// @param request - DescribeSparkAppDiagnosisInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSparkAppDiagnosisInfoResponse
func (client *Client) DescribeSparkAppDiagnosisInfoWithOptions(request *DescribeSparkAppDiagnosisInfoRequest, runtime *dara.RuntimeOptions) (_result *DescribeSparkAppDiagnosisInfoResponse, _err error) {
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

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Language) {
		query["Language"] = request.Language
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSparkAppDiagnosisInfo"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSparkAppDiagnosisInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the diagnostic information of a Spark application.
//
// @param request - DescribeSparkAppDiagnosisInfoRequest
//
// @return DescribeSparkAppDiagnosisInfoResponse
func (client *Client) DescribeSparkAppDiagnosisInfo(request *DescribeSparkAppDiagnosisInfoRequest) (_result *DescribeSparkAppDiagnosisInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSparkAppDiagnosisInfoResponse{}
	_body, _err := client.DescribeSparkAppDiagnosisInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the type of a Spark application.
//
// @param request - DescribeSparkAppTypeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSparkAppTypeResponse
func (client *Client) DescribeSparkAppTypeWithOptions(request *DescribeSparkAppTypeRequest, runtime *dara.RuntimeOptions) (_result *DescribeSparkAppTypeResponse, _err error) {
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

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSparkAppType"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSparkAppTypeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the type of a Spark application.
//
// @param request - DescribeSparkAppTypeRequest
//
// @return DescribeSparkAppTypeResponse
func (client *Client) DescribeSparkAppType(request *DescribeSparkAppTypeRequest) (_result *DescribeSparkAppTypeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSparkAppTypeResponse{}
	_body, _err := client.DescribeSparkAppTypeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the SQL audit logs of a Spark Interactive resource group.
//
// Description:
//
// SQL audit logs can be queried only when the SQL audit feature is enabled, and only logs generated within the last 30 days are supported. If the SQL audit feature is disabled and then re-enabled, only the logs generated after it is re-enabled can be queried.
//
//	Notice: This operation can only query SQL audit logs executed through **Spark Interactive resource groups**.
//
// @param request - DescribeSparkAuditLogRecordsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSparkAuditLogRecordsResponse
func (client *Client) DescribeSparkAuditLogRecordsWithOptions(request *DescribeSparkAuditLogRecordsRequest, runtime *dara.RuntimeOptions) (_result *DescribeSparkAuditLogRecordsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientIp) {
		query["ClientIp"] = request.ClientIp
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.Order) {
		query["Order"] = request.Order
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

	if !dara.IsNil(request.ProcessId) {
		query["ProcessId"] = request.ProcessId
	}

	if !dara.IsNil(request.ProxyUser) {
		query["ProxyUser"] = request.ProxyUser
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceGroupName) {
		query["ResourceGroupName"] = request.ResourceGroupName
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.SQLText) {
		query["SQLText"] = request.SQLText
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.StatementId) {
		query["StatementId"] = request.StatementId
	}

	if !dara.IsNil(request.StatementSource) {
		query["StatementSource"] = request.StatementSource
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	if !dara.IsNil(request.TotalTime) {
		query["TotalTime"] = request.TotalTime
	}

	if !dara.IsNil(request.User) {
		query["User"] = request.User
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSparkAuditLogRecords"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSparkAuditLogRecordsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the SQL audit logs of a Spark Interactive resource group.
//
// Description:
//
// SQL audit logs can be queried only when the SQL audit feature is enabled, and only logs generated within the last 30 days are supported. If the SQL audit feature is disabled and then re-enabled, only the logs generated after it is re-enabled can be queried.
//
//	Notice: This operation can only query SQL audit logs executed through **Spark Interactive resource groups**.
//
// @param request - DescribeSparkAuditLogRecordsRequest
//
// @return DescribeSparkAuditLogRecordsResponse
func (client *Client) DescribeSparkAuditLogRecords(request *DescribeSparkAuditLogRecordsRequest) (_result *DescribeSparkAuditLogRecordsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSparkAuditLogRecordsResponse{}
	_body, _err := client.DescribeSparkAuditLogRecordsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the execution logs of Spark code.
//
// Description:
//
// - The public endpoint of the region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint of the region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - DescribeSparkCodeLogRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSparkCodeLogResponse
func (client *Client) DescribeSparkCodeLogWithOptions(request *DescribeSparkCodeLogRequest, runtime *dara.RuntimeOptions) (_result *DescribeSparkCodeLogResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.JobId) {
		query["JobId"] = request.JobId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSparkCodeLog"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSparkCodeLogResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the execution logs of Spark code.
//
// Description:
//
// - The public endpoint of the region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint of the region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - DescribeSparkCodeLogRequest
//
// @return DescribeSparkCodeLogResponse
func (client *Client) DescribeSparkCodeLog(request *DescribeSparkCodeLogRequest) (_result *DescribeSparkCodeLogResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSparkCodeLogResponse{}
	_body, _err := client.DescribeSparkCodeLogWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the execution result of Spark code.
//
// Description:
//
//	  Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - DescribeSparkCodeOutputRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSparkCodeOutputResponse
func (client *Client) DescribeSparkCodeOutputWithOptions(request *DescribeSparkCodeOutputRequest, runtime *dara.RuntimeOptions) (_result *DescribeSparkCodeOutputResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.JobId) {
		query["JobId"] = request.JobId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSparkCodeOutput"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSparkCodeOutputResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the execution result of Spark code.
//
// Description:
//
//	  Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - DescribeSparkCodeOutputRequest
//
// @return DescribeSparkCodeOutputResponse
func (client *Client) DescribeSparkCodeOutput(request *DescribeSparkCodeOutputRequest) (_result *DescribeSparkCodeOutputResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSparkCodeOutputResponse{}
	_body, _err := client.DescribeSparkCodeOutputWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the URL of the web UI for a Spark application.
//
// Description:
//
//	  Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - DescribeSparkCodeWebUiRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSparkCodeWebUiResponse
func (client *Client) DescribeSparkCodeWebUiWithOptions(request *DescribeSparkCodeWebUiRequest, runtime *dara.RuntimeOptions) (_result *DescribeSparkCodeWebUiResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.JobId) {
		query["JobId"] = request.JobId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSparkCodeWebUi"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSparkCodeWebUiResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the URL of the web UI for a Spark application.
//
// Description:
//
//	  Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - DescribeSparkCodeWebUiRequest
//
// @return DescribeSparkCodeWebUiResponse
func (client *Client) DescribeSparkCodeWebUi(request *DescribeSparkCodeWebUiRequest) (_result *DescribeSparkCodeWebUiResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSparkCodeWebUiResponse{}
	_body, _err := client.DescribeSparkCodeWebUiWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the diagnostic details of a single Spark SQL query.
//
// @param request - DescribeSparkSQLDiagnosisAttributeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSparkSQLDiagnosisAttributeResponse
func (client *Client) DescribeSparkSQLDiagnosisAttributeWithOptions(request *DescribeSparkSQLDiagnosisAttributeRequest, runtime *dara.RuntimeOptions) (_result *DescribeSparkSQLDiagnosisAttributeResponse, _err error) {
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

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.InnerQueryId) {
		query["InnerQueryId"] = request.InnerQueryId
	}

	if !dara.IsNil(request.Language) {
		query["Language"] = request.Language
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSparkSQLDiagnosisAttribute"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSparkSQLDiagnosisAttributeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the diagnostic details of a single Spark SQL query.
//
// @param request - DescribeSparkSQLDiagnosisAttributeRequest
//
// @return DescribeSparkSQLDiagnosisAttributeResponse
func (client *Client) DescribeSparkSQLDiagnosisAttribute(request *DescribeSparkSQLDiagnosisAttributeRequest) (_result *DescribeSparkSQLDiagnosisAttributeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSparkSQLDiagnosisAttributeResponse{}
	_body, _err := client.DescribeSparkSQLDiagnosisAttributeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of Spark SQL diagnostics.
//
// @param request - DescribeSparkSQLDiagnosisListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSparkSQLDiagnosisListResponse
func (client *Client) DescribeSparkSQLDiagnosisListWithOptions(request *DescribeSparkSQLDiagnosisListRequest, runtime *dara.RuntimeOptions) (_result *DescribeSparkSQLDiagnosisListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.MaxStartTime) {
		query["MaxStartTime"] = request.MaxStartTime
	}

	if !dara.IsNil(request.MinStartTime) {
		query["MinStartTime"] = request.MinStartTime
	}

	if !dara.IsNil(request.Order) {
		query["Order"] = request.Order
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.StatementId) {
		query["StatementId"] = request.StatementId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSparkSQLDiagnosisList"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSparkSQLDiagnosisListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of Spark SQL diagnostics.
//
// @param request - DescribeSparkSQLDiagnosisListRequest
//
// @return DescribeSparkSQLDiagnosisListResponse
func (client *Client) DescribeSparkSQLDiagnosisList(request *DescribeSparkSQLDiagnosisListRequest) (_result *DescribeSparkSQLDiagnosisListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSparkSQLDiagnosisListResponse{}
	_body, _err := client.DescribeSparkSQLDiagnosisListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of SQL patterns for an AnalyticDB for MySQL cluster on a specified date.
//
// Description:
//
// For the service registration address, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeSqlPatternRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSqlPatternResponse
func (client *Client) DescribeSqlPatternWithOptions(request *DescribeSqlPatternRequest, runtime *dara.RuntimeOptions) (_result *DescribeSqlPatternResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Order) {
		query["Order"] = request.Order
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SqlPattern) {
		query["SqlPattern"] = request.SqlPattern
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.Type) {
		query["Type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSqlPattern"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSqlPatternResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of SQL patterns for an AnalyticDB for MySQL cluster on a specified date.
//
// Description:
//
// For the service registration address, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeSqlPatternRequest
//
// @return DescribeSqlPatternResponse
func (client *Client) DescribeSqlPattern(request *DescribeSqlPatternRequest) (_result *DescribeSqlPatternResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSqlPatternResponse{}
	_body, _err := client.DescribeSqlPatternWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of an SQL pattern comparison report.
//
// Description:
//
// Queries the details of an SQL pattern comparison report by using paging based on `MetricType`. Report types:
//
// - NEW: Returns patterns added at Time 2. `MetricValues` returns `Time2`.
//
// - CHANGED: Returns patterns that exist in both time windows and have an increased average value in the current dimension. `MetricValues` returns `Avg`, `Sum`, and `Max`.
//
// Metric calculation methods:
//
// - `Sum`: The sum of metric values in valid query minute buckets.
//
// - `Avg`: The average of metric values in valid query minute buckets.
//
// - `Max`: The peak metric value in a single minute bucket.
//
// Metric units:
//
// - `QUERY_COUNT`: Count.
//
// - `CPU_COST`: Seconds.
//
// - `SHUFFLE_SIZE`, `PEAK_MEMORY`, and `SCAN_SIZE`: GB.
//
// > - You can query the details of only reports whose `DetailEnabled` is set to `true`. You cannot query reports that are incomplete, canceled, or expired.
//
// > - Fields ending with `Percent` are already percentages. If the metric value at Time 1 is 0, `ChangeRatePercent` may not be returned and should not be considered as 0%.
//
// > - Reports are isolated by instance and Alibaba Cloud account.
//
// @param request - DescribeSqlPatternCompareReportRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSqlPatternCompareReportResponse
func (client *Client) DescribeSqlPatternCompareReportWithOptions(request *DescribeSqlPatternCompareReportRequest, runtime *dara.RuntimeOptions) (_result *DescribeSqlPatternCompareReportResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ChangeRate) {
		query["ChangeRate"] = request.ChangeRate
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.IncludePattern) {
		query["IncludePattern"] = request.IncludePattern
	}

	if !dara.IsNil(request.MetricType) {
		query["MetricType"] = request.MetricType
	}

	if !dara.IsNil(request.Order) {
		query["Order"] = request.Order
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ReportId) {
		query["ReportId"] = request.ReportId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSqlPatternCompareReport"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSqlPatternCompareReportResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of an SQL pattern comparison report.
//
// Description:
//
// Queries the details of an SQL pattern comparison report by using paging based on `MetricType`. Report types:
//
// - NEW: Returns patterns added at Time 2. `MetricValues` returns `Time2`.
//
// - CHANGED: Returns patterns that exist in both time windows and have an increased average value in the current dimension. `MetricValues` returns `Avg`, `Sum`, and `Max`.
//
// Metric calculation methods:
//
// - `Sum`: The sum of metric values in valid query minute buckets.
//
// - `Avg`: The average of metric values in valid query minute buckets.
//
// - `Max`: The peak metric value in a single minute bucket.
//
// Metric units:
//
// - `QUERY_COUNT`: Count.
//
// - `CPU_COST`: Seconds.
//
// - `SHUFFLE_SIZE`, `PEAK_MEMORY`, and `SCAN_SIZE`: GB.
//
// > - You can query the details of only reports whose `DetailEnabled` is set to `true`. You cannot query reports that are incomplete, canceled, or expired.
//
// > - Fields ending with `Percent` are already percentages. If the metric value at Time 1 is 0, `ChangeRatePercent` may not be returned and should not be considered as 0%.
//
// > - Reports are isolated by instance and Alibaba Cloud account.
//
// @param request - DescribeSqlPatternCompareReportRequest
//
// @return DescribeSqlPatternCompareReportResponse
func (client *Client) DescribeSqlPatternCompareReport(request *DescribeSqlPatternCompareReportRequest) (_result *DescribeSqlPatternCompareReportResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSqlPatternCompareReportResponse{}
	_body, _err := client.DescribeSqlPatternCompareReportWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries SQL pattern comparison reports.
//
// Description:
//
// Queries SQL pattern comparison reports created by the current Alibaba Cloud account for a specified instance. RAM users can query reports that belong to their Alibaba Cloud account.
//
// The following pagination methods are supported:
//
// - Page number pagination (recommended): Use PageNumber and PageSize.
//
// - Token pagination: Use MaxResults and NextToken.
//
// > - You cannot mix the two pagination methods. When you use page number pagination, the MaxResults parameter automatically added by the platform does not take effect.
//
// > - The list returns only unexpired reports in the PENDING, RUNNING, or SUCCESS state.
//
// > - You can use DetailEnabled to check whether details can be queried, and CancelAvailable to check whether the report can be canceled.
//
// > - Reports are valid for 7 days and are isolated by instance and Alibaba Cloud account.
//
// @param request - DescribeSqlPatternCompareReportsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSqlPatternCompareReportsResponse
func (client *Client) DescribeSqlPatternCompareReportsWithOptions(request *DescribeSqlPatternCompareReportsRequest, runtime *dara.RuntimeOptions) (_result *DescribeSqlPatternCompareReportsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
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

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSqlPatternCompareReports"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSqlPatternCompareReportsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries SQL pattern comparison reports.
//
// Description:
//
// Queries SQL pattern comparison reports created by the current Alibaba Cloud account for a specified instance. RAM users can query reports that belong to their Alibaba Cloud account.
//
// The following pagination methods are supported:
//
// - Page number pagination (recommended): Use PageNumber and PageSize.
//
// - Token pagination: Use MaxResults and NextToken.
//
// > - You cannot mix the two pagination methods. When you use page number pagination, the MaxResults parameter automatically added by the platform does not take effect.
//
// > - The list returns only unexpired reports in the PENDING, RUNNING, or SUCCESS state.
//
// > - You can use DetailEnabled to check whether details can be queried, and CancelAvailable to check whether the report can be canceled.
//
// > - Reports are valid for 7 days and are isolated by instance and Alibaba Cloud account.
//
// @param request - DescribeSqlPatternCompareReportsRequest
//
// @return DescribeSqlPatternCompareReportsResponse
func (client *Client) DescribeSqlPatternCompareReports(request *DescribeSqlPatternCompareReportsRequest) (_result *DescribeSqlPatternCompareReportsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSqlPatternCompareReportsResponse{}
	_body, _err := client.DescribeSqlPatternCompareReportsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the storage resource usage of an AnalyticDB for MySQL cluster.
//
// Description:
//
// For information about the endpoints of AnalyticDB for MySQL, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeStorageResourceUsageRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeStorageResourceUsageResponse
func (client *Client) DescribeStorageResourceUsageWithOptions(request *DescribeStorageResourceUsageRequest, runtime *dara.RuntimeOptions) (_result *DescribeStorageResourceUsageResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeStorageResourceUsage"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeStorageResourceUsageResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the storage resource usage of an AnalyticDB for MySQL cluster.
//
// Description:
//
// For information about the endpoints of AnalyticDB for MySQL, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeStorageResourceUsageRequest
//
// @return DescribeStorageResourceUsageResponse
func (client *Client) DescribeStorageResourceUsage(request *DescribeStorageResourceUsageRequest) (_result *DescribeStorageResourceUsageResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeStorageResourceUsageResponse{}
	_body, _err := client.DescribeStorageResourceUsageWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the access count of a specified table or all tables in a cluster within a specified date range.
//
// Description:
//
// For the endpoint of the current service, refer to [service registration](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeTableAccessCountRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeTableAccessCountResponse
func (client *Client) DescribeTableAccessCountWithOptions(request *DescribeTableAccessCountRequest, runtime *dara.RuntimeOptions) (_result *DescribeTableAccessCountResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Order) {
		query["Order"] = request.Order
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.TableName) {
		query["TableName"] = request.TableName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeTableAccessCount"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeTableAccessCountResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the access count of a specified table or all tables in a cluster within a specified date range.
//
// Description:
//
// For the endpoint of the current service, refer to [service registration](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeTableAccessCountRequest
//
// @return DescribeTableAccessCountResponse
func (client *Client) DescribeTableAccessCount(request *DescribeTableAccessCountRequest) (_result *DescribeTableAccessCountResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeTableAccessCountResponse{}
	_body, _err := client.DescribeTableAccessCountWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the data distribution of a table across shards.
//
// @param request - DescribeTableDetailRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeTableDetailResponse
func (client *Client) DescribeTableDetailWithOptions(request *DescribeTableDetailRequest, runtime *dara.RuntimeOptions) (_result *DescribeTableDetailResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SchemaName) {
		query["SchemaName"] = request.SchemaName
	}

	if !dara.IsNil(request.TableName) {
		query["TableName"] = request.TableName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeTableDetail"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeTableDetailResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the data distribution of a table across shards.
//
// @param request - DescribeTableDetailRequest
//
// @return DescribeTableDetailResponse
func (client *Client) DescribeTableDetail(request *DescribeTableDetailRequest) (_result *DescribeTableDetailResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeTableDetailResponse{}
	_body, _err := client.DescribeTableDetailWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries partition diagnostics information.
//
// @param request - DescribeTablePartitionDiagnoseRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeTablePartitionDiagnoseResponse
func (client *Client) DescribeTablePartitionDiagnoseWithOptions(request *DescribeTablePartitionDiagnoseRequest, runtime *dara.RuntimeOptions) (_result *DescribeTablePartitionDiagnoseResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.Order) {
		query["Order"] = request.Order
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeTablePartitionDiagnose"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeTablePartitionDiagnoseResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries partition diagnostics information.
//
// @param request - DescribeTablePartitionDiagnoseRequest
//
// @return DescribeTablePartitionDiagnoseResponse
func (client *Client) DescribeTablePartitionDiagnose(request *DescribeTablePartitionDiagnoseRequest) (_result *DescribeTablePartitionDiagnoseResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeTablePartitionDiagnoseResponse{}
	_body, _err := client.DescribeTablePartitionDiagnoseWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the table statistics information of a cluster.
//
// @param request - DescribeTableStatisticsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeTableStatisticsResponse
func (client *Client) DescribeTableStatisticsWithOptions(request *DescribeTableStatisticsRequest, runtime *dara.RuntimeOptions) (_result *DescribeTableStatisticsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Keyword) {
		query["Keyword"] = request.Keyword
	}

	if !dara.IsNil(request.Order) {
		query["Order"] = request.Order
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SchemaName) {
		query["SchemaName"] = request.SchemaName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeTableStatistics"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeTableStatisticsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the table statistics information of a cluster.
//
// @param request - DescribeTableStatisticsRequest
//
// @return DescribeTableStatisticsResponse
func (client *Client) DescribeTableStatistics(request *DescribeTableStatisticsRequest) (_result *DescribeTableStatisticsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeTableStatisticsResponse{}
	_body, _err := client.DescribeTableStatisticsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a list of tables in a database.
//
// Description:
//
//	  Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - DescribeTablesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeTablesResponse
func (client *Client) DescribeTablesWithOptions(request *DescribeTablesRequest, runtime *dara.RuntimeOptions) (_result *DescribeTablesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SchemaName) {
		query["SchemaName"] = request.SchemaName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeTables"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeTablesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of tables in a database.
//
// Description:
//
//	  Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - DescribeTablesRequest
//
// @return DescribeTablesResponse
func (client *Client) DescribeTables(request *DescribeTablesRequest) (_result *DescribeTablesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeTablesResponse{}
	_body, _err := client.DescribeTablesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the available quotas.
//
// Description:
//
// For the service registration address of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeUserQuotaRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeUserQuotaResponse
func (client *Client) DescribeUserQuotaWithOptions(request *DescribeUserQuotaRequest, runtime *dara.RuntimeOptions) (_result *DescribeUserQuotaResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := openapiutil.Query(dara.ToMap(request))
	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeUserQuota"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeUserQuotaResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the available quotas.
//
// Description:
//
// For the service registration address of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DescribeUserQuotaRequest
//
// @return DescribeUserQuotaResponse
func (client *Client) DescribeUserQuota(request *DescribeUserQuotaRequest) (_result *DescribeUserQuotaResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeUserQuotaResponse{}
	_body, _err := client.DescribeUserQuotaWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries view tasks.
//
// @param request - DescribeViewJobsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeViewJobsResponse
func (client *Client) DescribeViewJobsWithOptions(request *DescribeViewJobsRequest, runtime *dara.RuntimeOptions) (_result *DescribeViewJobsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.FilterOwner) {
		query["FilterOwner"] = request.FilterOwner
	}

	if !dara.IsNil(request.FilterViewName) {
		query["FilterViewName"] = request.FilterViewName
	}

	if !dara.IsNil(request.FilterViewType) {
		query["FilterViewType"] = request.FilterViewType
	}

	if !dara.IsNil(request.OrderBy) {
		query["OrderBy"] = request.OrderBy
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SchemaName) {
		query["SchemaName"] = request.SchemaName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeViewJobs"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeViewJobsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries view tasks.
//
// @param request - DescribeViewJobsRequest
//
// @return DescribeViewJobsResponse
func (client *Client) DescribeViewJobs(request *DescribeViewJobsRequest) (_result *DescribeViewJobsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeViewJobsResponse{}
	_body, _err := client.DescribeViewJobsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the diagnostics results of the storage layer.
//
// @param request - DescribeWorkerDetectionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeWorkerDetectionResponse
func (client *Client) DescribeWorkerDetectionWithOptions(request *DescribeWorkerDetectionRequest, runtime *dara.RuntimeOptions) (_result *DescribeWorkerDetectionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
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
		Action:      dara.String("DescribeWorkerDetection"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeWorkerDetectionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the diagnostics results of the storage layer.
//
// @param request - DescribeWorkerDetectionRequest
//
// @return DescribeWorkerDetectionResponse
func (client *Client) DescribeWorkerDetection(request *DescribeWorkerDetectionRequest) (_result *DescribeWorkerDetectionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeWorkerDetectionResponse{}
	_body, _err := client.DescribeWorkerDetectionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Detaches an Elastic Network Interface (ENI).
//
// Description:
//
// For the service endpoint, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DetachUserENIRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DetachUserENIResponse
func (client *Client) DetachUserENIWithOptions(request *DetachUserENIRequest, runtime *dara.RuntimeOptions) (_result *DetachUserENIResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DetachUserENI"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DetachUserENIResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Detaches an Elastic Network Interface (ENI).
//
// Description:
//
// For the service endpoint, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DetachUserENIRequest
//
// @return DetachUserENIResponse
func (client *Client) DetachUserENI(request *DetachUserENIRequest) (_result *DetachUserENIResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DetachUserENIResponse{}
	_body, _err := client.DetachUserENIWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables the suggestion feature.
//
// @param request - DisableAdviceServiceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableAdviceServiceResponse
func (client *Client) DisableAdviceServiceWithOptions(request *DisableAdviceServiceRequest, runtime *dara.RuntimeOptions) (_result *DisableAdviceServiceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableAdviceService"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableAdviceServiceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables the suggestion feature.
//
// @param request - DisableAdviceServiceRequest
//
// @return DisableAdviceServiceResponse
func (client *Client) DisableAdviceService(request *DisableAdviceServiceRequest) (_result *DisableAdviceServiceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableAdviceServiceResponse{}
	_body, _err := client.DisableAdviceServiceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables the elastic plan of a cluster.
//
// Description:
//
// For the service registration address of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DisableElasticPlanRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableElasticPlanResponse
func (client *Client) DisableElasticPlanWithOptions(request *DisableElasticPlanRequest, runtime *dara.RuntimeOptions) (_result *DisableElasticPlanResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.ElasticPlanName) {
		query["ElasticPlanName"] = request.ElasticPlanName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableElasticPlan"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableElasticPlanResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables the elastic plan of a cluster.
//
// Description:
//
// For the service registration address of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DisableElasticPlanRequest
//
// @return DisableElasticPlanResponse
func (client *Client) DisableElasticPlan(request *DisableElasticPlanRequest) (_result *DisableElasticPlanResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableElasticPlanResponse{}
	_body, _err := client.DisableElasticPlanWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Downloads the diagnostic information about SQL statements that meet a query condition for an AnalyticDB for MySQL Data Lakehouse Edition (V3.0) cluster.
//
// Description:
//
// For information about the endpoints of AnalyticDB for MySQL, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DownloadDiagnosisRecordsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DownloadDiagnosisRecordsResponse
func (client *Client) DownloadDiagnosisRecordsWithOptions(request *DownloadDiagnosisRecordsRequest, runtime *dara.RuntimeOptions) (_result *DownloadDiagnosisRecordsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientIp) {
		query["ClientIp"] = request.ClientIp
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Database) {
		query["Database"] = request.Database
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.Keyword) {
		query["Keyword"] = request.Keyword
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.MaxPeakMemory) {
		query["MaxPeakMemory"] = request.MaxPeakMemory
	}

	if !dara.IsNil(request.MaxScanSize) {
		query["MaxScanSize"] = request.MaxScanSize
	}

	if !dara.IsNil(request.MinPeakMemory) {
		query["MinPeakMemory"] = request.MinPeakMemory
	}

	if !dara.IsNil(request.MinScanSize) {
		query["MinScanSize"] = request.MinScanSize
	}

	if !dara.IsNil(request.QueryCondition) {
		query["QueryCondition"] = request.QueryCondition
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceGroup) {
		query["ResourceGroup"] = request.ResourceGroup
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.UserName) {
		query["UserName"] = request.UserName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DownloadDiagnosisRecords"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DownloadDiagnosisRecordsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Downloads the diagnostic information about SQL statements that meet a query condition for an AnalyticDB for MySQL Data Lakehouse Edition (V3.0) cluster.
//
// Description:
//
// For information about the endpoints of AnalyticDB for MySQL, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - DownloadDiagnosisRecordsRequest
//
// @return DownloadDiagnosisRecordsResponse
func (client *Client) DownloadDiagnosisRecords(request *DownloadDiagnosisRecordsRequest) (_result *DownloadDiagnosisRecordsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DownloadDiagnosisRecordsResponse{}
	_body, _err := client.DownloadDiagnosisRecordsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the OSS download path of a CA certificate for connecting to the wide table engine.
//
// @param request - DownloadInstanceCACertificateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DownloadInstanceCACertificateResponse
func (client *Client) DownloadInstanceCACertificateWithOptions(request *DownloadInstanceCACertificateRequest, runtime *dara.RuntimeOptions) (_result *DownloadInstanceCACertificateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Engine) {
		query["Engine"] = request.Engine
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DownloadInstanceCACertificate"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DownloadInstanceCACertificateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the OSS download path of a CA certificate for connecting to the wide table engine.
//
// @param request - DownloadInstanceCACertificateRequest
//
// @return DownloadInstanceCACertificateResponse
func (client *Client) DownloadInstanceCACertificate(request *DownloadInstanceCACertificateRequest) (_result *DownloadInstanceCACertificateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DownloadInstanceCACertificateResponse{}
	_body, _err := client.DownloadInstanceCACertificateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables the advice service.
//
// @param request - EnableAdviceServiceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableAdviceServiceResponse
func (client *Client) EnableAdviceServiceWithOptions(request *EnableAdviceServiceRequest, runtime *dara.RuntimeOptions) (_result *EnableAdviceServiceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableAdviceService"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableAdviceServiceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables the advice service.
//
// @param request - EnableAdviceServiceRequest
//
// @return EnableAdviceServiceResponse
func (client *Client) EnableAdviceService(request *EnableAdviceServiceRequest) (_result *EnableAdviceServiceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EnableAdviceServiceResponse{}
	_body, _err := client.EnableAdviceServiceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables a scaling plan for an AnalyticDB for MySQL cluster.
//
// Description:
//
// For information about the endpoints of AnalyticDB for MySQL, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - EnableElasticPlanRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableElasticPlanResponse
func (client *Client) EnableElasticPlanWithOptions(request *EnableElasticPlanRequest, runtime *dara.RuntimeOptions) (_result *EnableElasticPlanResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.ElasticPlanName) {
		query["ElasticPlanName"] = request.ElasticPlanName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableElasticPlan"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableElasticPlanResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables a scaling plan for an AnalyticDB for MySQL cluster.
//
// Description:
//
// For information about the endpoints of AnalyticDB for MySQL, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - EnableElasticPlanRequest
//
// @return EnableElasticPlanResponse
func (client *Client) EnableElasticPlan(request *EnableElasticPlanRequest) (_result *EnableElasticPlanResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EnableElasticPlanResponse{}
	_body, _err := client.EnableElasticPlanWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Executes a portion of code in a Spark job.
//
// @param request - ExecuteSparkReplStatementRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ExecuteSparkReplStatementResponse
func (client *Client) ExecuteSparkReplStatementWithOptions(request *ExecuteSparkReplStatementRequest, runtime *dara.RuntimeOptions) (_result *ExecuteSparkReplStatementResponse, _err error) {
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

	if !dara.IsNil(request.Code) {
		body["Code"] = request.Code
	}

	if !dara.IsNil(request.CodeType) {
		body["CodeType"] = request.CodeType
	}

	if !dara.IsNil(request.SessionId) {
		body["SessionId"] = request.SessionId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ExecuteSparkReplStatement"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ExecuteSparkReplStatementResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Executes a portion of code in a Spark job.
//
// @param request - ExecuteSparkReplStatementRequest
//
// @return ExecuteSparkReplStatementResponse
func (client *Client) ExecuteSparkReplStatement(request *ExecuteSparkReplStatementRequest) (_result *ExecuteSparkReplStatementResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ExecuteSparkReplStatementResponse{}
	_body, _err := client.ExecuteSparkReplStatementWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Executes Spark SQL statements in batches.
//
// Description:
//
// - The public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// > If you encounter a 409 error when sending requests from China (Qingdao), China (Shenzhen), China (Guangzhou), or Hong Kong (China), contact technical support.
//
// @param request - ExecuteSparkWarehouseBatchSQLRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ExecuteSparkWarehouseBatchSQLResponse
func (client *Client) ExecuteSparkWarehouseBatchSQLWithOptions(request *ExecuteSparkWarehouseBatchSQLRequest, runtime *dara.RuntimeOptions) (_result *ExecuteSparkWarehouseBatchSQLResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Agency) {
		body["Agency"] = request.Agency
	}

	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.ExecuteResultLimit) {
		body["ExecuteResultLimit"] = request.ExecuteResultLimit
	}

	if !dara.IsNil(request.ExecuteTimeLimitInSeconds) {
		body["ExecuteTimeLimitInSeconds"] = request.ExecuteTimeLimitInSeconds
	}

	if !dara.IsNil(request.Query) {
		body["Query"] = request.Query
	}

	if !dara.IsNil(request.ResourceGroupName) {
		body["ResourceGroupName"] = request.ResourceGroupName
	}

	if !dara.IsNil(request.RuntimeConfig) {
		body["RuntimeConfig"] = request.RuntimeConfig
	}

	if !dara.IsNil(request.Schema) {
		body["Schema"] = request.Schema
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ExecuteSparkWarehouseBatchSQL"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ExecuteSparkWarehouseBatchSQLResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Executes Spark SQL statements in batches.
//
// Description:
//
// - The public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// > If you encounter a 409 error when sending requests from China (Qingdao), China (Shenzhen), China (Guangzhou), or Hong Kong (China), contact technical support.
//
// @param request - ExecuteSparkWarehouseBatchSQLRequest
//
// @return ExecuteSparkWarehouseBatchSQLResponse
func (client *Client) ExecuteSparkWarehouseBatchSQL(request *ExecuteSparkWarehouseBatchSQLRequest) (_result *ExecuteSparkWarehouseBatchSQLResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ExecuteSparkWarehouseBatchSQLResponse{}
	_body, _err := client.ExecuteSparkWarehouseBatchSQLWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Deprecated: OpenAPI ExistRunningSQLEngine is deprecated
//
// Summary:
//
// Queries whether a running SQL engine exists.
//
// Description:
//
//	  Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// >  If HTTP status code 409 is returned when you call this operation in the China (Qingdao), China (Shenzhen), China (Guangzhou), or China (Hong Kong) region, contact technical support.
//
// @param request - ExistRunningSQLEngineRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ExistRunningSQLEngineResponse
func (client *Client) ExistRunningSQLEngineWithOptions(request *ExistRunningSQLEngineRequest, runtime *dara.RuntimeOptions) (_result *ExistRunningSQLEngineResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.ResourceGroupName) {
		body["ResourceGroupName"] = request.ResourceGroupName
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ExistRunningSQLEngine"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ExistRunningSQLEngineResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Deprecated: OpenAPI ExistRunningSQLEngine is deprecated
//
// Summary:
//
// Queries whether a running SQL engine exists.
//
// Description:
//
//	  Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// >  If HTTP status code 409 is returned when you call this operation in the China (Qingdao), China (Shenzhen), China (Guangzhou), or China (Hong Kong) region, contact technical support.
//
// @param request - ExistRunningSQLEngineRequest
//
// @return ExistRunningSQLEngineResponse
// Deprecated
func (client *Client) ExistRunningSQLEngine(request *ExistRunningSQLEngineRequest) (_result *ExistRunningSQLEngineResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ExistRunningSQLEngineResponse{}
	_body, _err := client.ExistRunningSQLEngineWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a knowledge base file reference record.
//
// Description:
//
// Creates a knowledge base file reference record. Before calling this operation, make sure that the current RAM user is bound to a database account of the ADB instance. You can bind the RAM user by using the RamUserList parameter of CreateAccount or by calling BindAccount. If the RAM user is not bound, the operation returns error code 119.
//
// @param request - ForkKnowledgeFileRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ForkKnowledgeFileResponse
func (client *Client) ForkKnowledgeFileWithOptions(request *ForkKnowledgeFileRequest, runtime *dara.RuntimeOptions) (_result *ForkKnowledgeFileResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.FileId) {
		query["FileId"] = request.FileId
	}

	if !dara.IsNil(request.FileLocation) {
		query["FileLocation"] = request.FileLocation
	}

	if !dara.IsNil(request.Tags) {
		query["Tags"] = request.Tags
	}

	if !dara.IsNil(request.UploadUser) {
		query["UploadUser"] = request.UploadUser
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ForkKnowledgeFile"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ForkKnowledgeFileResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a knowledge base file reference record.
//
// Description:
//
// Creates a knowledge base file reference record. Before calling this operation, make sure that the current RAM user is bound to a database account of the ADB instance. You can bind the RAM user by using the RamUserList parameter of CreateAccount or by calling BindAccount. If the RAM user is not bound, the operation returns error code 119.
//
// @param request - ForkKnowledgeFileRequest
//
// @return ForkKnowledgeFileResponse
func (client *Client) ForkKnowledgeFile(request *ForkKnowledgeFileRequest) (_result *ForkKnowledgeFileResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ForkKnowledgeFileResponse{}
	_body, _err := client.ForkKnowledgeFileWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Generates executable SQL from semantic SQL.
//
// @param request - GenerateSqlBySemanticSqlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GenerateSqlBySemanticSqlResponse
func (client *Client) GenerateSqlBySemanticSqlWithOptions(request *GenerateSqlBySemanticSqlRequest, runtime *dara.RuntimeOptions) (_result *GenerateSqlBySemanticSqlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.SchemaName) {
		query["SchemaName"] = request.SchemaName
	}

	if !dara.IsNil(request.Sql) {
		query["Sql"] = request.Sql
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GenerateSqlBySemanticSql"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GenerateSqlBySemanticSqlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Generates executable SQL from semantic SQL.
//
// @param request - GenerateSqlBySemanticSqlRequest
//
// @return GenerateSqlBySemanticSqlResponse
func (client *Client) GenerateSqlBySemanticSql(request *GenerateSqlBySemanticSqlRequest) (_result *GenerateSqlBySemanticSqlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GenerateSqlBySemanticSqlResponse{}
	_body, _err := client.GenerateSqlBySemanticSqlWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the Spark basic permission diagnostic report for the current user.
//
// Description:
//
// The API diagnostic report indicates whether the current user has all the permissions required for ADB Spark-related features. The scope of the checked permissions may exceed the minimum business requirements. The diagnostic report of this API is used for the quick environment initialization scenario of ADB Spark. For fine-grained permission configuration, refer to the [ADB Spark fine-grained permission configuration documentation](https://www.alibabacloud.com/help/zh/analyticdb/analyticdb-for-mysql/user-guide/create-the-aliyunadbsparkprocessingdatarole-role-for-a-ram-user-and-grant-permissions-to-the-role?spm=a2c63.p38356.help-menu-92664.d_2_5_0.48362a487dMzm9#section-y2z-ucd-1ko).
//
// @param request - GetADBSparkNecessaryRAMPermissionsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetADBSparkNecessaryRAMPermissionsResponse
func (client *Client) GetADBSparkNecessaryRAMPermissionsWithOptions(request *GetADBSparkNecessaryRAMPermissionsRequest, runtime *dara.RuntimeOptions) (_result *GetADBSparkNecessaryRAMPermissionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetADBSparkNecessaryRAMPermissions"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetADBSparkNecessaryRAMPermissionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the Spark basic permission diagnostic report for the current user.
//
// Description:
//
// The API diagnostic report indicates whether the current user has all the permissions required for ADB Spark-related features. The scope of the checked permissions may exceed the minimum business requirements. The diagnostic report of this API is used for the quick environment initialization scenario of ADB Spark. For fine-grained permission configuration, refer to the [ADB Spark fine-grained permission configuration documentation](https://www.alibabacloud.com/help/zh/analyticdb/analyticdb-for-mysql/user-guide/create-the-aliyunadbsparkprocessingdatarole-role-for-a-ram-user-and-grant-permissions-to-the-role?spm=a2c63.p38356.help-menu-92664.d_2_5_0.48362a487dMzm9#section-y2z-ucd-1ko).
//
// @param request - GetADBSparkNecessaryRAMPermissionsRequest
//
// @return GetADBSparkNecessaryRAMPermissionsResponse
func (client *Client) GetADBSparkNecessaryRAMPermissions(request *GetADBSparkNecessaryRAMPermissionsRequest) (_result *GetADBSparkNecessaryRAMPermissionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetADBSparkNecessaryRAMPermissionsResponse{}
	_body, _err := client.GetADBSparkNecessaryRAMPermissionsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the CREATE TABLE statement of a specified table.
//
// @param request - GetCreateTableSQLRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetCreateTableSQLResponse
func (client *Client) GetCreateTableSQLWithOptions(request *GetCreateTableSQLRequest, runtime *dara.RuntimeOptions) (_result *GetCreateTableSQLResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.SchemaName) {
		query["SchemaName"] = request.SchemaName
	}

	if !dara.IsNil(request.TableName) {
		query["TableName"] = request.TableName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetCreateTableSQL"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetCreateTableSQLResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the CREATE TABLE statement of a specified table.
//
// @param request - GetCreateTableSQLRequest
//
// @return GetCreateTableSQLResponse
func (client *Client) GetCreateTableSQL(request *GetCreateTableSQLRequest) (_result *GetCreateTableSQLResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetCreateTableSQLResponse{}
	_body, _err := client.GetCreateTableSQLWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries database information.
//
// Description:
//
// - The public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - GetDatabaseObjectsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDatabaseObjectsResponse
func (client *Client) GetDatabaseObjectsWithOptions(request *GetDatabaseObjectsRequest, runtime *dara.RuntimeOptions) (_result *GetDatabaseObjectsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.FilterOwner) {
		query["FilterOwner"] = request.FilterOwner
	}

	if !dara.IsNil(request.FilterSchemaName) {
		query["FilterSchemaName"] = request.FilterSchemaName
	}

	if !dara.IsNil(request.OrderBy) {
		query["OrderBy"] = request.OrderBy
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDatabaseObjects"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDatabaseObjectsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries database information.
//
// Description:
//
// - The public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - GetDatabaseObjectsRequest
//
// @return GetDatabaseObjectsResponse
func (client *Client) GetDatabaseObjects(request *GetDatabaseObjectsRequest) (_result *GetDatabaseObjectsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetDatabaseObjectsResponse{}
	_body, _err := client.GetDatabaseObjectsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of a metadata discovery task.
//
// @param request - GetFormationCrawlerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetFormationCrawlerResponse
func (client *Client) GetFormationCrawlerWithOptions(request *GetFormationCrawlerRequest, runtime *dara.RuntimeOptions) (_result *GetFormationCrawlerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.CrawlerTaskId) {
		body["CrawlerTaskId"] = request.CrawlerTaskId
	}

	if !dara.IsNil(request.CrawlerTaskName) {
		body["CrawlerTaskName"] = request.CrawlerTaskName
	}

	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetFormationCrawler"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetFormationCrawlerResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a metadata discovery task.
//
// @param request - GetFormationCrawlerRequest
//
// @return GetFormationCrawlerResponse
func (client *Client) GetFormationCrawler(request *GetFormationCrawlerRequest) (_result *GetFormationCrawlerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetFormationCrawlerResponse{}
	_body, _err := client.GetFormationCrawlerWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Adds a document to a knowledge base.
//
// @param request - GetKnowledgeRecallRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetKnowledgeRecallResponse
func (client *Client) GetKnowledgeRecallWithOptions(request *GetKnowledgeRecallRequest, runtime *dara.RuntimeOptions) (_result *GetKnowledgeRecallResponse, _err error) {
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

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Path) {
		query["Path"] = request.Path
	}

	if !dara.IsNil(request.Question) {
		query["Question"] = request.Question
	}

	if !dara.IsNil(request.SemanticRules) {
		query["SemanticRules"] = request.SemanticRules
	}

	if !dara.IsNil(request.Tags) {
		query["Tags"] = request.Tags
	}

	if !dara.IsNil(request.Topk) {
		query["Topk"] = request.Topk
	}

	if !dara.IsNil(request.User) {
		query["User"] = request.User
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Images) {
		body["Images"] = request.Images
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetKnowledgeRecall"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetKnowledgeRecallResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds a document to a knowledge base.
//
// @param request - GetKnowledgeRecallRequest
//
// @return GetKnowledgeRecallResponse
func (client *Client) GetKnowledgeRecall(request *GetKnowledgeRecallRequest) (_result *GetKnowledgeRecallResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetKnowledgeRecallResponse{}
	_body, _err := client.GetKnowledgeRecallWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the lake storage.
//
// @param request - GetLakeStorageRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetLakeStorageResponse
func (client *Client) GetLakeStorageWithOptions(request *GetLakeStorageRequest, runtime *dara.RuntimeOptions) (_result *GetLakeStorageResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.LakeStorageId) {
		query["LakeStorageId"] = request.LakeStorageId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetLakeStorage"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetLakeStorageResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the lake storage.
//
// @param request - GetLakeStorageRequest
//
// @return GetLakeStorageResponse
func (client *Client) GetLakeStorage(request *GetLakeStorageRequest) (_result *GetLakeStorageResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetLakeStorageResponse{}
	_body, _err := client.GetLakeStorageWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the direct upstream and downstream relationships of a specified object. You can filter the results by direction and the time range of recent lineage events. This operation returns only one level of relationships.
//
// @param request - GetLineageEdgesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetLineageEdgesResponse
func (client *Client) GetLineageEdgesWithOptions(request *GetLineageEdgesRequest, runtime *dara.RuntimeOptions) (_result *GetLineageEdgesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Direction) {
		query["Direction"] = request.Direction
	}

	if !dara.IsNil(request.ObjectName) {
		query["ObjectName"] = request.ObjectName
	}

	if !dara.IsNil(request.RecentSeconds) {
		query["RecentSeconds"] = request.RecentSeconds
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetLineageEdges"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetLineageEdgesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the direct upstream and downstream relationships of a specified object. You can filter the results by direction and the time range of recent lineage events. This operation returns only one level of relationships.
//
// @param request - GetLineageEdgesRequest
//
// @return GetLineageEdgesResponse
func (client *Client) GetLineageEdges(request *GetLineageEdgesRequest) (_result *GetLineageEdgesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetLineageEdgesResponse{}
	_body, _err := client.GetLineageEdgesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the raw SQL of specified lineage evidence based on the process ID. If the evidence originates from Spark, the returned RawSql is an empty string.
//
// @param request - GetLineageEvidenceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetLineageEvidenceResponse
func (client *Client) GetLineageEvidenceWithOptions(request *GetLineageEvidenceRequest, runtime *dara.RuntimeOptions) (_result *GetLineageEvidenceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.ProcessId) {
		query["ProcessId"] = request.ProcessId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetLineageEvidence"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetLineageEvidenceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the raw SQL of specified lineage evidence based on the process ID. If the evidence originates from Spark, the returned RawSql is an empty string.
//
// @param request - GetLineageEvidenceRequest
//
// @return GetLineageEvidenceResponse
func (client *Client) GetLineageEvidence(request *GetLineageEvidenceRequest) (_result *GetLineageEvidenceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetLineageEvidenceResponse{}
	_body, _err := client.GetLineageEvidenceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the current catalog name, database name, table or view name, and column name of a lineage object based on its canonical physical identifier.
//
// @param request - GetLineageLogicalObjectRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetLineageLogicalObjectResponse
func (client *Client) GetLineageLogicalObjectWithOptions(request *GetLineageLogicalObjectRequest, runtime *dara.RuntimeOptions) (_result *GetLineageLogicalObjectResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.ObjectName) {
		query["ObjectName"] = request.ObjectName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetLineageLogicalObject"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetLineageLogicalObjectResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the current catalog name, database name, table or view name, and column name of a lineage object based on its canonical physical identifier.
//
// @param request - GetLineageLogicalObjectRequest
//
// @return GetLineageLogicalObjectResponse
func (client *Client) GetLineageLogicalObject(request *GetLineageLogicalObjectRequest) (_result *GetLineageLogicalObjectResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetLineageLogicalObjectResponse{}
	_body, _err := client.GetLineageLogicalObjectWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the canonical physical identifier of a lineage object based on the database name, table or view name, and an optional column name. You can use the returned ObjectName to query the upstream and downstream relationships of the object.
//
// @param request - GetLineageObjectNameRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetLineageObjectNameResponse
func (client *Client) GetLineageObjectNameWithOptions(request *GetLineageObjectNameRequest, runtime *dara.RuntimeOptions) (_result *GetLineageObjectNameResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Catalog) {
		query["Catalog"] = request.Catalog
	}

	if !dara.IsNil(request.Column) {
		query["Column"] = request.Column
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Schema) {
		query["Schema"] = request.Schema
	}

	if !dara.IsNil(request.Table) {
		query["Table"] = request.Table
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetLineageObjectName"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetLineageObjectNameResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the canonical physical identifier of a lineage object based on the database name, table or view name, and an optional column name. You can use the returned ObjectName to query the upstream and downstream relationships of the object.
//
// @param request - GetLineageObjectNameRequest
//
// @return GetLineageObjectNameResponse
func (client *Client) GetLineageObjectName(request *GetLineageObjectNameRequest) (_result *GetLineageObjectNameResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetLineageObjectNameResponse{}
	_body, _err := client.GetLineageObjectNameWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the log synchronization configuration.
//
// Description:
//
// - The central public endpoint: `adb.aliyuncs.com`.
//
// - The public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - GetLogSyncToSLSRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetLogSyncToSLSResponse
func (client *Client) GetLogSyncToSLSWithOptions(request *GetLogSyncToSLSRequest, runtime *dara.RuntimeOptions) (_result *GetLogSyncToSLSResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.LogType) {
		query["LogType"] = request.LogType
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetLogSyncToSLS"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetLogSyncToSLSResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the log synchronization configuration.
//
// Description:
//
// - The central public endpoint: `adb.aliyuncs.com`.
//
// - The public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - GetLogSyncToSLSRequest
//
// @return GetLogSyncToSLSResponse
func (client *Client) GetLogSyncToSLS(request *GetLogSyncToSLSRequest) (_result *GetLogSyncToSLSResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetLogSyncToSLSResponse{}
	_body, _err := client.GetLogSyncToSLSWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询在线算子任务进度与逐条结果。按不透明任务 ID 索引查询，响应结构与 InvokeOperator 完全一致，终态为 SUCCEEDED、PARTIAL、FAILED、CANCELLED。
//
// @param request - GetOperatorTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetOperatorTaskResponse
func (client *Client) GetOperatorTaskWithOptions(request *GetOperatorTaskRequest, runtime *dara.RuntimeOptions) (_result *GetOperatorTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.IncludeData) {
		query["IncludeData"] = request.IncludeData
	}

	if !dara.IsNil(request.ItemIds) {
		query["ItemIds"] = request.ItemIds
	}

	if !dara.IsNil(request.TaskId) {
		query["TaskId"] = request.TaskId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetOperatorTask"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetOperatorTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询在线算子任务进度与逐条结果。按不透明任务 ID 索引查询，响应结构与 InvokeOperator 完全一致，终态为 SUCCEEDED、PARTIAL、FAILED、CANCELLED。
//
// @param request - GetOperatorTaskRequest
//
// @return GetOperatorTaskResponse
func (client *Client) GetOperatorTask(request *GetOperatorTaskRequest) (_result *GetOperatorTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetOperatorTaskResponse{}
	_body, _err := client.GetOperatorTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a semantic view.
//
// @param request - GetSemanticViewRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSemanticViewResponse
func (client *Client) GetSemanticViewWithOptions(request *GetSemanticViewRequest, runtime *dara.RuntimeOptions) (_result *GetSemanticViewResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.SchemaName) {
		query["SchemaName"] = request.SchemaName
	}

	if !dara.IsNil(request.ViewName) {
		query["ViewName"] = request.ViewName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSemanticView"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSemanticViewResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a semantic view.
//
// @param request - GetSemanticViewRequest
//
// @return GetSemanticViewResponse
func (client *Client) GetSemanticView(request *GetSemanticViewRequest) (_result *GetSemanticViewResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetSemanticViewResponse{}
	_body, _err := client.GetSemanticViewWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the retry logs of a Spark application.
//
// Description:
//
// - Public endpoint of a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - VPC endpoint of a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// > If you encounter a 409 error when sending requests from China (Qingdao), China (Shenzhen), China (Guangzhou), or Hong Kong (China), contact technical support.
//
// @param request - GetSparkAppAttemptLogRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSparkAppAttemptLogResponse
func (client *Client) GetSparkAppAttemptLogWithOptions(request *GetSparkAppAttemptLogRequest, runtime *dara.RuntimeOptions) (_result *GetSparkAppAttemptLogResponse, _err error) {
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

	body := map[string]interface{}{}
	if !dara.IsNil(request.AttemptId) {
		body["AttemptId"] = request.AttemptId
	}

	if !dara.IsNil(request.LogLength) {
		body["LogLength"] = request.LogLength
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSparkAppAttemptLog"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSparkAppAttemptLogResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the retry logs of a Spark application.
//
// Description:
//
// - Public endpoint of a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - VPC endpoint of a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// > If you encounter a 409 error when sending requests from China (Qingdao), China (Shenzhen), China (Guangzhou), or Hong Kong (China), contact technical support.
//
// @param request - GetSparkAppAttemptLogRequest
//
// @return GetSparkAppAttemptLogResponse
func (client *Client) GetSparkAppAttemptLog(request *GetSparkAppAttemptLogRequest) (_result *GetSparkAppAttemptLogResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetSparkAppAttemptLogResponse{}
	_body, _err := client.GetSparkAppAttemptLogWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the information about a Spark application.
//
// Description:
//
// - Public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// > If you encounter a 409 error when making requests in China (Qingdao), China (Shenzhen), China (Guangzhou), or Hong Kong (China), contact technical support.
//
// @param request - GetSparkAppInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSparkAppInfoResponse
func (client *Client) GetSparkAppInfoWithOptions(request *GetSparkAppInfoRequest, runtime *dara.RuntimeOptions) (_result *GetSparkAppInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AppId) {
		body["AppId"] = request.AppId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSparkAppInfo"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSparkAppInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the information about a Spark application.
//
// Description:
//
// - Public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// > If you encounter a 409 error when making requests in China (Qingdao), China (Shenzhen), China (Guangzhou), or Hong Kong (China), contact technical support.
//
// @param request - GetSparkAppInfoRequest
//
// @return GetSparkAppInfoResponse
func (client *Client) GetSparkAppInfo(request *GetSparkAppInfoRequest) (_result *GetSparkAppInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetSparkAppInfoResponse{}
	_body, _err := client.GetSparkAppInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the logs of a Spark application.
//
// Description:
//
// - Public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// > If you encounter a 409 fault when initiating requests from China (Qingdao), China (Shenzhen), China (Guangzhou), or Hong Kong (China), contact technical support.
//
// @param request - GetSparkAppLogRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSparkAppLogResponse
func (client *Client) GetSparkAppLogWithOptions(request *GetSparkAppLogRequest, runtime *dara.RuntimeOptions) (_result *GetSparkAppLogResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AppId) {
		body["AppId"] = request.AppId
	}

	if !dara.IsNil(request.LogLength) {
		body["LogLength"] = request.LogLength
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSparkAppLog"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSparkAppLogResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the logs of a Spark application.
//
// Description:
//
// - Public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// > If you encounter a 409 fault when initiating requests from China (Qingdao), China (Shenzhen), China (Guangzhou), or Hong Kong (China), contact technical support.
//
// @param request - GetSparkAppLogRequest
//
// @return GetSparkAppLogResponse
func (client *Client) GetSparkAppLog(request *GetSparkAppLogRequest) (_result *GetSparkAppLogResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetSparkAppLogResponse{}
	_body, _err := client.GetSparkAppLogWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the metric data of a Spark application.
//
// Description:
//
// - Before invoking this operation, invoke the [PreloadSparkAppMetrics](https://help.aliyun.com/document_detail/612447.html) operation to preload the metric data of the Spark node. Otherwise, the invocation will be failed.
//
// - Public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// > If you encounter a 409 fault when initiating requests in China (Qingdao), China (Shenzhen), China (Guangzhou), or Hong Kong (China), contact technical support.
//
// @param request - GetSparkAppMetricsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSparkAppMetricsResponse
func (client *Client) GetSparkAppMetricsWithOptions(request *GetSparkAppMetricsRequest, runtime *dara.RuntimeOptions) (_result *GetSparkAppMetricsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AppId) {
		body["AppId"] = request.AppId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSparkAppMetrics"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSparkAppMetricsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the metric data of a Spark application.
//
// Description:
//
// - Before invoking this operation, invoke the [PreloadSparkAppMetrics](https://help.aliyun.com/document_detail/612447.html) operation to preload the metric data of the Spark node. Otherwise, the invocation will be failed.
//
// - Public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// > If you encounter a 409 fault when initiating requests in China (Qingdao), China (Shenzhen), China (Guangzhou), or Hong Kong (China), contact technical support.
//
// @param request - GetSparkAppMetricsRequest
//
// @return GetSparkAppMetricsResponse
func (client *Client) GetSparkAppMetrics(request *GetSparkAppMetricsRequest) (_result *GetSparkAppMetricsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetSparkAppMetricsResponse{}
	_body, _err := client.GetSparkAppMetricsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the status of a Spark application.
//
// Description:
//
// - The public endpoint of the region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint of the region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// > If you encounter a 409 fault when initiating requests from China (Qingdao), China (Shenzhen), China (Guangzhou), or Hong Kong (China), contact technical support.
//
// @param request - GetSparkAppStateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSparkAppStateResponse
func (client *Client) GetSparkAppStateWithOptions(request *GetSparkAppStateRequest, runtime *dara.RuntimeOptions) (_result *GetSparkAppStateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AppId) {
		body["AppId"] = request.AppId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSparkAppState"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSparkAppStateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the status of a Spark application.
//
// Description:
//
// - The public endpoint of the region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint of the region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// > If you encounter a 409 fault when initiating requests from China (Qingdao), China (Shenzhen), China (Guangzhou), or Hong Kong (China), contact technical support.
//
// @param request - GetSparkAppStateRequest
//
// @return GetSparkAppStateResponse
func (client *Client) GetSparkAppState(request *GetSparkAppStateRequest) (_result *GetSparkAppStateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetSparkAppStateResponse{}
	_body, _err := client.GetSparkAppStateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the URL of the web UI for a Spark application.
//
// Description:
//
//	  General endpoint: `adb.aliyuncs.com`.
//
//		- Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - GetSparkAppWebUiAddressRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSparkAppWebUiAddressResponse
func (client *Client) GetSparkAppWebUiAddressWithOptions(request *GetSparkAppWebUiAddressRequest, runtime *dara.RuntimeOptions) (_result *GetSparkAppWebUiAddressResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AppId) {
		body["AppId"] = request.AppId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSparkAppWebUiAddress"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSparkAppWebUiAddressResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the URL of the web UI for a Spark application.
//
// Description:
//
//	  General endpoint: `adb.aliyuncs.com`.
//
//		- Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - GetSparkAppWebUiAddressRequest
//
// @return GetSparkAppWebUiAddressResponse
func (client *Client) GetSparkAppWebUiAddress(request *GetSparkAppWebUiAddressRequest) (_result *GetSparkAppWebUiAddressResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetSparkAppWebUiAddressResponse{}
	_body, _err := client.GetSparkAppWebUiAddressWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the Spark log configuration of an AnalyticDB for MySQL cluster, including the default Spark log path.
//
// Description:
//
//	  Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// >  If HTTP status code 409 is returned when you call this operation in the China (Qingdao), China (Shenzhen), China (Guangzhou), or China (Hong Kong) region, contact technical support.
//
// @param request - GetSparkConfigLogPathRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSparkConfigLogPathResponse
func (client *Client) GetSparkConfigLogPathWithOptions(request *GetSparkConfigLogPathRequest, runtime *dara.RuntimeOptions) (_result *GetSparkConfigLogPathResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSparkConfigLogPath"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSparkConfigLogPathResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the Spark log configuration of an AnalyticDB for MySQL cluster, including the default Spark log path.
//
// Description:
//
//	  Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// >  If HTTP status code 409 is returned when you call this operation in the China (Qingdao), China (Shenzhen), China (Guangzhou), or China (Hong Kong) region, contact technical support.
//
// @param request - GetSparkConfigLogPathRequest
//
// @return GetSparkConfigLogPathResponse
func (client *Client) GetSparkConfigLogPath(request *GetSparkConfigLogPathRequest) (_result *GetSparkConfigLogPathResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetSparkConfigLogPathResponse{}
	_body, _err := client.GetSparkConfigLogPathWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the results of a Spark log analysis task.
//
// Description:
//
//	  Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// >  If HTTP status code 409 is returned when you call this operation in the China (Qingdao), China (Shenzhen), China (Guangzhou), or China (Hong Kong) region, contact technical support.
//
// @param request - GetSparkLogAnalyzeTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSparkLogAnalyzeTaskResponse
func (client *Client) GetSparkLogAnalyzeTaskWithOptions(request *GetSparkLogAnalyzeTaskRequest, runtime *dara.RuntimeOptions) (_result *GetSparkLogAnalyzeTaskResponse, _err error) {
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
		Action:      dara.String("GetSparkLogAnalyzeTask"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSparkLogAnalyzeTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the results of a Spark log analysis task.
//
// Description:
//
//	  Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// >  If HTTP status code 409 is returned when you call this operation in the China (Qingdao), China (Shenzhen), China (Guangzhou), or China (Hong Kong) region, contact technical support.
//
// @param request - GetSparkLogAnalyzeTaskRequest
//
// @return GetSparkLogAnalyzeTaskResponse
func (client *Client) GetSparkLogAnalyzeTask(request *GetSparkLogAnalyzeTaskRequest) (_result *GetSparkLogAnalyzeTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetSparkLogAnalyzeTaskResponse{}
	_body, _err := client.GetSparkLogAnalyzeTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the session status.
//
// @param request - GetSparkReplSessionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSparkReplSessionResponse
func (client *Client) GetSparkReplSessionWithOptions(request *GetSparkReplSessionRequest, runtime *dara.RuntimeOptions) (_result *GetSparkReplSessionResponse, _err error) {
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

	if !dara.IsNil(request.SessionId) {
		body["SessionId"] = request.SessionId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSparkReplSession"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSparkReplSessionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the session status.
//
// @param request - GetSparkReplSessionRequest
//
// @return GetSparkReplSessionResponse
func (client *Client) GetSparkReplSession(request *GetSparkReplSessionRequest) (_result *GetSparkReplSessionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetSparkReplSessionResponse{}
	_body, _err := client.GetSparkReplSessionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the execution result of a code snippet.
//
// @param request - GetSparkReplStatementRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSparkReplStatementResponse
func (client *Client) GetSparkReplStatementWithOptions(request *GetSparkReplStatementRequest, runtime *dara.RuntimeOptions) (_result *GetSparkReplStatementResponse, _err error) {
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

	if !dara.IsNil(request.SessionId) {
		body["SessionId"] = request.SessionId
	}

	if !dara.IsNil(request.StatementId) {
		body["StatementId"] = request.StatementId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSparkReplStatement"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSparkReplStatementResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the execution result of a code snippet.
//
// @param request - GetSparkReplStatementRequest
//
// @return GetSparkReplStatementResponse
func (client *Client) GetSparkReplStatement(request *GetSparkReplStatementRequest) (_result *GetSparkReplStatementResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetSparkReplStatementResponse{}
	_body, _err := client.GetSparkReplStatementWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Deprecated: OpenAPI GetSparkSQLEngineState is deprecated
//
// Summary:
//
// Queries the status of the Spark SQL engine.
//
// Description:
//
// - The public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// > If you encounter a 409 fault when initiating requests from China (Qingdao), China (Shenzhen), China (Guangzhou), or Hong Kong (China), contact technical support.
//
// @param request - GetSparkSQLEngineStateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSparkSQLEngineStateResponse
func (client *Client) GetSparkSQLEngineStateWithOptions(request *GetSparkSQLEngineStateRequest, runtime *dara.RuntimeOptions) (_result *GetSparkSQLEngineStateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.ResourceGroupName) {
		body["ResourceGroupName"] = request.ResourceGroupName
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSparkSQLEngineState"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSparkSQLEngineStateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Deprecated: OpenAPI GetSparkSQLEngineState is deprecated
//
// Summary:
//
// Queries the status of the Spark SQL engine.
//
// Description:
//
// - The public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// > If you encounter a 409 fault when initiating requests from China (Qingdao), China (Shenzhen), China (Guangzhou), or Hong Kong (China), contact technical support.
//
// @param request - GetSparkSQLEngineStateRequest
//
// @return GetSparkSQLEngineStateResponse
// Deprecated
func (client *Client) GetSparkSQLEngineState(request *GetSparkSQLEngineStateRequest) (_result *GetSparkSQLEngineStateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetSparkSQLEngineStateResponse{}
	_body, _err := client.GetSparkSQLEngineStateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the content of a Spark application template.
//
// Description:
//
//	  Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// >  If HTTP status code 409 is returned when you call this operation in the China (Qingdao), China (Shenzhen), China (Guangzhou), or China (Hong Kong) region, contact technical support.
//
// @param request - GetSparkTemplateFileContentRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSparkTemplateFileContentResponse
func (client *Client) GetSparkTemplateFileContentWithOptions(request *GetSparkTemplateFileContentRequest, runtime *dara.RuntimeOptions) (_result *GetSparkTemplateFileContentResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Id) {
		body["Id"] = request.Id
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSparkTemplateFileContent"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSparkTemplateFileContentResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the content of a Spark application template.
//
// Description:
//
//	  Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// >  If HTTP status code 409 is returned when you call this operation in the China (Qingdao), China (Shenzhen), China (Guangzhou), or China (Hong Kong) region, contact technical support.
//
// @param request - GetSparkTemplateFileContentRequest
//
// @return GetSparkTemplateFileContentResponse
func (client *Client) GetSparkTemplateFileContent(request *GetSparkTemplateFileContentRequest) (_result *GetSparkTemplateFileContentResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetSparkTemplateFileContentResponse{}
	_body, _err := client.GetSparkTemplateFileContentWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the directory structure of Spark applications.
//
// Description:
//
//	  Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// >  If HTTP status code 409 is returned when you call this operation in the China (Qingdao), China (Shenzhen), China (Guangzhou), or China (Hong Kong) region, contact technical support.
//
// @param request - GetSparkTemplateFolderTreeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSparkTemplateFolderTreeResponse
func (client *Client) GetSparkTemplateFolderTreeWithOptions(request *GetSparkTemplateFolderTreeRequest, runtime *dara.RuntimeOptions) (_result *GetSparkTemplateFolderTreeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSparkTemplateFolderTree"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSparkTemplateFolderTreeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the directory structure of Spark applications.
//
// Description:
//
//	  Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// >  If HTTP status code 409 is returned when you call this operation in the China (Qingdao), China (Shenzhen), China (Guangzhou), or China (Hong Kong) region, contact technical support.
//
// @param request - GetSparkTemplateFolderTreeRequest
//
// @return GetSparkTemplateFolderTreeResponse
func (client *Client) GetSparkTemplateFolderTree(request *GetSparkTemplateFolderTreeRequest) (_result *GetSparkTemplateFolderTreeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetSparkTemplateFolderTreeResponse{}
	_body, _err := client.GetSparkTemplateFolderTreeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the directory structure of Spark applications.
//
// Description:
//
//	  Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// >  If HTTP status code 409 is returned when you call this operation in the China (Qingdao), China (Shenzhen), China (Guangzhou), or China (Hong Kong) region, contact technical support.
//
// @param request - GetSparkTemplateFullTreeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSparkTemplateFullTreeResponse
func (client *Client) GetSparkTemplateFullTreeWithOptions(request *GetSparkTemplateFullTreeRequest, runtime *dara.RuntimeOptions) (_result *GetSparkTemplateFullTreeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSparkTemplateFullTree"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSparkTemplateFullTreeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the directory structure of Spark applications.
//
// Description:
//
//	  Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// >  If HTTP status code 409 is returned when you call this operation in the China (Qingdao), China (Shenzhen), China (Guangzhou), or China (Hong Kong) region, contact technical support.
//
// @param request - GetSparkTemplateFullTreeRequest
//
// @return GetSparkTemplateFullTreeResponse
func (client *Client) GetSparkTemplateFullTree(request *GetSparkTemplateFullTreeRequest) (_result *GetSparkTemplateFullTreeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetSparkTemplateFullTreeResponse{}
	_body, _err := client.GetSparkTemplateFullTreeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the execution results of Spark SQL.
//
// Description:
//
// - The public endpoint for the region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint for the region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// > If you encounter a 409 fault when sending requests from China (Qingdao), China (Shenzhen), China (Guangzhou), or Hong Kong (China), contact technical support.
//
// @param request - GetSparkWarehouseBatchSQLRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSparkWarehouseBatchSQLResponse
func (client *Client) GetSparkWarehouseBatchSQLWithOptions(request *GetSparkWarehouseBatchSQLRequest, runtime *dara.RuntimeOptions) (_result *GetSparkWarehouseBatchSQLResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Agency) {
		body["Agency"] = request.Agency
	}

	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.QueryId) {
		body["QueryId"] = request.QueryId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSparkWarehouseBatchSQL"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSparkWarehouseBatchSQLResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the execution results of Spark SQL.
//
// Description:
//
// - The public endpoint for the region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint for the region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// > If you encounter a 409 fault when sending requests from China (Qingdao), China (Shenzhen), China (Guangzhou), or Hong Kong (China), contact technical support.
//
// @param request - GetSparkWarehouseBatchSQLRequest
//
// @return GetSparkWarehouseBatchSQLResponse
func (client *Client) GetSparkWarehouseBatchSQL(request *GetSparkWarehouseBatchSQLRequest) (_result *GetSparkWarehouseBatchSQLResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetSparkWarehouseBatchSQLResponse{}
	_body, _err := client.GetSparkWarehouseBatchSQLWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves table information.
//
// Description:
//
// - The public endpoint for the region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint for the region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - GetTableRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetTableResponse
func (client *Client) GetTableWithOptions(request *GetTableRequest, runtime *dara.RuntimeOptions) (_result *GetTableResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.DbName) {
		query["DbName"] = request.DbName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TableName) {
		query["TableName"] = request.TableName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetTable"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetTableResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves table information.
//
// Description:
//
// - The public endpoint for the region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint for the region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - GetTableRequest
//
// @return GetTableResponse
func (client *Client) GetTable(request *GetTableRequest) (_result *GetTableResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetTableResponse{}
	_body, _err := client.GetTableWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries column information.
//
// Description:
//
// - Public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - GetTableColumnsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetTableColumnsResponse
func (client *Client) GetTableColumnsWithOptions(request *GetTableColumnsRequest, runtime *dara.RuntimeOptions) (_result *GetTableColumnsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ColumnName) {
		query["ColumnName"] = request.ColumnName
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SchemaName) {
		query["SchemaName"] = request.SchemaName
	}

	if !dara.IsNil(request.TableName) {
		query["TableName"] = request.TableName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetTableColumns"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetTableColumnsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries column information.
//
// Description:
//
// - Public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - GetTableColumnsRequest
//
// @return GetTableColumnsResponse
func (client *Client) GetTableColumns(request *GetTableColumnsRequest) (_result *GetTableColumnsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetTableColumnsResponse{}
	_body, _err := client.GetTableColumnsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the CREATE TABLE statement.
//
// Description:
//
// - Public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - GetTableDDLRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetTableDDLResponse
func (client *Client) GetTableDDLWithOptions(request *GetTableDDLRequest, runtime *dara.RuntimeOptions) (_result *GetTableDDLResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SchemaName) {
		query["SchemaName"] = request.SchemaName
	}

	if !dara.IsNil(request.TableName) {
		query["TableName"] = request.TableName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetTableDDL"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetTableDDLResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the CREATE TABLE statement.
//
// Description:
//
// - Public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - GetTableDDLRequest
//
// @return GetTableDDLResponse
func (client *Client) GetTableDDL(request *GetTableDDLRequest) (_result *GetTableDDLResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetTableDDLResponse{}
	_body, _err := client.GetTableDDLWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries table information.
//
// Description:
//
// - Public endpoint of a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.ap-southeast-1.aliyuncs.com`.
//
// - VPC endpoint of a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.ap-southeast-1.aliyuncs.com`.
//
// @param request - GetTableObjectsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetTableObjectsResponse
func (client *Client) GetTableObjectsWithOptions(request *GetTableObjectsRequest, runtime *dara.RuntimeOptions) (_result *GetTableObjectsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.FilterDescription) {
		query["FilterDescription"] = request.FilterDescription
	}

	if !dara.IsNil(request.FilterOwner) {
		query["FilterOwner"] = request.FilterOwner
	}

	if !dara.IsNil(request.FilterTblName) {
		query["FilterTblName"] = request.FilterTblName
	}

	if !dara.IsNil(request.FilterTblType) {
		query["FilterTblType"] = request.FilterTblType
	}

	if !dara.IsNil(request.OrderBy) {
		query["OrderBy"] = request.OrderBy
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SchemaName) {
		query["SchemaName"] = request.SchemaName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetTableObjects"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetTableObjectsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries table information.
//
// Description:
//
// - Public endpoint of a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.ap-southeast-1.aliyuncs.com`.
//
// - VPC endpoint of a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.ap-southeast-1.aliyuncs.com`.
//
// @param request - GetTableObjectsRequest
//
// @return GetTableObjectsResponse
func (client *Client) GetTableObjects(request *GetTableObjectsRequest) (_result *GetTableObjectsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetTableObjectsResponse{}
	_body, _err := client.GetTableObjectsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the creation statement of a view.
//
// Description:
//
// - The public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - GetViewDDLRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetViewDDLResponse
func (client *Client) GetViewDDLWithOptions(request *GetViewDDLRequest, runtime *dara.RuntimeOptions) (_result *GetViewDDLResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SchemaName) {
		query["SchemaName"] = request.SchemaName
	}

	if !dara.IsNil(request.ViewName) {
		query["ViewName"] = request.ViewName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetViewDDL"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetViewDDLResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the creation statement of a view.
//
// Description:
//
// - The public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - GetViewDDLRequest
//
// @return GetViewDDLResponse
func (client *Client) GetViewDDL(request *GetViewDDLRequest) (_result *GetViewDDLResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetViewDDLResponse{}
	_body, _err := client.GetViewDDLWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries view information.
//
// Description:
//
// - The public endpoint for the region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint for the region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - GetViewObjectsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetViewObjectsResponse
func (client *Client) GetViewObjectsWithOptions(request *GetViewObjectsRequest, runtime *dara.RuntimeOptions) (_result *GetViewObjectsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.FilterOwner) {
		query["FilterOwner"] = request.FilterOwner
	}

	if !dara.IsNil(request.FilterViewName) {
		query["FilterViewName"] = request.FilterViewName
	}

	if !dara.IsNil(request.FilterViewType) {
		query["FilterViewType"] = request.FilterViewType
	}

	if !dara.IsNil(request.OrderBy) {
		query["OrderBy"] = request.OrderBy
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SchemaName) {
		query["SchemaName"] = request.SchemaName
	}

	if !dara.IsNil(request.ShowMvBaseTable) {
		query["ShowMvBaseTable"] = request.ShowMvBaseTable
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetViewObjects"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetViewObjectsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries view information.
//
// Description:
//
// - The public endpoint for the region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint for the region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - GetViewObjectsRequest
//
// @return GetViewObjectsResponse
func (client *Client) GetViewObjects(request *GetViewObjectsRequest) (_result *GetViewObjectsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetViewObjectsResponse{}
	_body, _err := client.GetViewObjectsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Grants permissions to the service account of an AnalyticDB for MySQL cluster.
//
// @param request - GrantOperatorPermissionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GrantOperatorPermissionResponse
func (client *Client) GrantOperatorPermissionWithOptions(request *GrantOperatorPermissionRequest, runtime *dara.RuntimeOptions) (_result *GrantOperatorPermissionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.ExpiredTime) {
		query["ExpiredTime"] = request.ExpiredTime
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.Privileges) {
		query["Privileges"] = request.Privileges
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
		Action:      dara.String("GrantOperatorPermission"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GrantOperatorPermissionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Grants permissions to the service account of an AnalyticDB for MySQL cluster.
//
// @param request - GrantOperatorPermissionRequest
//
// @return GrantOperatorPermissionResponse
func (client *Client) GrantOperatorPermission(request *GrantOperatorPermissionRequest) (_result *GrantOperatorPermissionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GrantOperatorPermissionResponse{}
	_body, _err := client.GrantOperatorPermissionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Terminates an ongoing query.
//
// @param request - KillProcessRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return KillProcessResponse
func (client *Client) KillProcessWithOptions(request *KillProcessRequest, runtime *dara.RuntimeOptions) (_result *KillProcessResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := openapiutil.Query(dara.ToMap(request))
	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("KillProcess"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &KillProcessResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Terminates an ongoing query.
//
// @param request - KillProcessRequest
//
// @return KillProcessResponse
func (client *Client) KillProcess(request *KillProcessRequest) (_result *KillProcessResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &KillProcessResponse{}
	_body, _err := client.KillProcessWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Terminates a Spark application.
//
// Description:
//
//	  Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// >  If HTTP status code 409 is returned when you call this operation in the China (Qingdao), China (Shenzhen), China (Guangzhou), or China (Hong Kong) region, contact technical support.
//
// @param request - KillSparkAppRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return KillSparkAppResponse
func (client *Client) KillSparkAppWithOptions(request *KillSparkAppRequest, runtime *dara.RuntimeOptions) (_result *KillSparkAppResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AppId) {
		body["AppId"] = request.AppId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("KillSparkApp"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &KillSparkAppResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Terminates a Spark application.
//
// Description:
//
//	  Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// >  If HTTP status code 409 is returned when you call this operation in the China (Qingdao), China (Shenzhen), China (Guangzhou), or China (Hong Kong) region, contact technical support.
//
// @param request - KillSparkAppRequest
//
// @return KillSparkAppResponse
func (client *Client) KillSparkApp(request *KillSparkAppRequest) (_result *KillSparkAppResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &KillSparkAppResponse{}
	_body, _err := client.KillSparkAppWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Terminates a Spark log analysis task and queries the information about the analysis task.
//
// Description:
//
//	  Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// >  If HTTP status code 409 is returned when you call this operation in the China (Qingdao), China (Shenzhen), China (Guangzhou), or China (Hong Kong) region, contact technical support.
//
// @param request - KillSparkLogAnalyzeTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return KillSparkLogAnalyzeTaskResponse
func (client *Client) KillSparkLogAnalyzeTaskWithOptions(request *KillSparkLogAnalyzeTaskRequest, runtime *dara.RuntimeOptions) (_result *KillSparkLogAnalyzeTaskResponse, _err error) {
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
		Action:      dara.String("KillSparkLogAnalyzeTask"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &KillSparkLogAnalyzeTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Terminates a Spark log analysis task and queries the information about the analysis task.
//
// Description:
//
//	  Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// >  If HTTP status code 409 is returned when you call this operation in the China (Qingdao), China (Shenzhen), China (Guangzhou), or China (Hong Kong) region, contact technical support.
//
// @param request - KillSparkLogAnalyzeTaskRequest
//
// @return KillSparkLogAnalyzeTaskResponse
func (client *Client) KillSparkLogAnalyzeTask(request *KillSparkLogAnalyzeTaskRequest) (_result *KillSparkLogAnalyzeTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &KillSparkLogAnalyzeTaskResponse{}
	_body, _err := client.KillSparkLogAnalyzeTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Deprecated: OpenAPI KillSparkSQLEngine is deprecated
//
// Summary:
//
// Shuts down a Spark SQL engine.
//
// Description:
//
//	  Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// >  If HTTP status code 409 is returned when you call this operation in the China (Qingdao), China (Shenzhen), China (Guangzhou), or China (Hong Kong) region, contact technical support.
//
// @param request - KillSparkSQLEngineRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return KillSparkSQLEngineResponse
func (client *Client) KillSparkSQLEngineWithOptions(request *KillSparkSQLEngineRequest, runtime *dara.RuntimeOptions) (_result *KillSparkSQLEngineResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.ResourceGroupName) {
		body["ResourceGroupName"] = request.ResourceGroupName
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("KillSparkSQLEngine"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &KillSparkSQLEngineResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Deprecated: OpenAPI KillSparkSQLEngine is deprecated
//
// Summary:
//
// Shuts down a Spark SQL engine.
//
// Description:
//
//	  Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// >  If HTTP status code 409 is returned when you call this operation in the China (Qingdao), China (Shenzhen), China (Guangzhou), or China (Hong Kong) region, contact technical support.
//
// @param request - KillSparkSQLEngineRequest
//
// @return KillSparkSQLEngineResponse
// Deprecated
func (client *Client) KillSparkSQLEngine(request *KillSparkSQLEngineRequest) (_result *KillSparkSQLEngineResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &KillSparkSQLEngineResponse{}
	_body, _err := client.KillSparkSQLEngineWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the webhook configuration information for a specified database cluster.
//
// Description:
//
// Retrieves a list of configured webhooks based on `RegionId`, `DBClusterId`, and the optional `JobType`. The `JobType` parameter specifies the task type, such as an SLS or OSS export task. If this parameter is provided, webhooks related to the specified task type are returned. If this parameter is not provided, webhooks of all types are returned.
//
// Note: Ensure that the `RegionId` and `DBClusterId` you provide are correct. Otherwise, the webhook information may not be retrieved correctly.
//
// @param request - ListApsWebhookRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListApsWebhookResponse
func (client *Client) ListApsWebhookWithOptions(request *ListApsWebhookRequest, runtime *dara.RuntimeOptions) (_result *ListApsWebhookResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.JobType) {
		body["JobType"] = request.JobType
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListApsWebhook"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListApsWebhookResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the webhook configuration information for a specified database cluster.
//
// Description:
//
// Retrieves a list of configured webhooks based on `RegionId`, `DBClusterId`, and the optional `JobType`. The `JobType` parameter specifies the task type, such as an SLS or OSS export task. If this parameter is provided, webhooks related to the specified task type are returned. If this parameter is not provided, webhooks of all types are returned.
//
// Note: Ensure that the `RegionId` and `DBClusterId` you provide are correct. Otherwise, the webhook information may not be retrieved correctly.
//
// @param request - ListApsWebhookRequest
//
// @return ListApsWebhookResponse
func (client *Client) ListApsWebhook(request *ListApsWebhookRequest) (_result *ListApsWebhookResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListApsWebhookResponse{}
	_body, _err := client.ListApsWebhookWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a paging query for the lineage evidence between a source object and a target object based on their canonical physical identity. Use the returned ProcessId to call GetLineageEvidence to query the evidence details.
//
// @param request - ListEdgeEvidenceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListEdgeEvidenceResponse
func (client *Client) ListEdgeEvidenceWithOptions(request *ListEdgeEvidenceRequest, runtime *dara.RuntimeOptions) (_result *ListEdgeEvidenceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AfterProcessId) {
		query["AfterProcessId"] = request.AfterProcessId
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SourceObjectName) {
		query["SourceObjectName"] = request.SourceObjectName
	}

	if !dara.IsNil(request.TargetObjectName) {
		query["TargetObjectName"] = request.TargetObjectName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListEdgeEvidence"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListEdgeEvidenceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paging query for the lineage evidence between a source object and a target object based on their canonical physical identity. Use the returned ProcessId to call GetLineageEvidence to query the evidence details.
//
// @param request - ListEdgeEvidenceRequest
//
// @return ListEdgeEvidenceResponse
func (client *Client) ListEdgeEvidence(request *ListEdgeEvidenceRequest) (_result *ListEdgeEvidenceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListEdgeEvidenceResponse{}
	_body, _err := client.ListEdgeEvidenceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries knowledge base files.
//
// @param request - ListKnowledgeFilesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListKnowledgeFilesResponse
func (client *Client) ListKnowledgeFilesWithOptions(request *ListKnowledgeFilesRequest, runtime *dara.RuntimeOptions) (_result *ListKnowledgeFilesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.FileIds) {
		query["FileIds"] = request.FileIds
	}

	if !dara.IsNil(request.FileLocation) {
		query["FileLocation"] = request.FileLocation
	}

	if !dara.IsNil(request.Page) {
		query["Page"] = request.Page
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	if !dara.IsNil(request.User) {
		query["User"] = request.User
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListKnowledgeFiles"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListKnowledgeFilesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries knowledge base files.
//
// @param request - ListKnowledgeFilesRequest
//
// @return ListKnowledgeFilesResponse
func (client *Client) ListKnowledgeFiles(request *ListKnowledgeFilesRequest) (_result *ListKnowledgeFilesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListKnowledgeFilesResponse{}
	_body, _err := client.ListKnowledgeFilesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the tags of a knowledge base document.
//
// @param request - ListKnowledgeTagsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListKnowledgeTagsResponse
func (client *Client) ListKnowledgeTagsWithOptions(request *ListKnowledgeTagsRequest, runtime *dara.RuntimeOptions) (_result *ListKnowledgeTagsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.FileId) {
		query["FileId"] = request.FileId
	}

	if !dara.IsNil(request.FileLocation) {
		query["FileLocation"] = request.FileLocation
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListKnowledgeTags"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListKnowledgeTagsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the tags of a knowledge base document.
//
// @param request - ListKnowledgeTagsRequest
//
// @return ListKnowledgeTagsResponse
func (client *Client) ListKnowledgeTags(request *ListKnowledgeTagsRequest) (_result *ListKnowledgeTagsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListKnowledgeTagsResponse{}
	_body, _err := client.ListKnowledgeTagsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the authorized users of a knowledge base document.
//
// @param request - ListKnowledgeUploadUserRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListKnowledgeUploadUserResponse
func (client *Client) ListKnowledgeUploadUserWithOptions(request *ListKnowledgeUploadUserRequest, runtime *dara.RuntimeOptions) (_result *ListKnowledgeUploadUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.FileId) {
		query["FileId"] = request.FileId
	}

	if !dara.IsNil(request.FileLocation) {
		query["FileLocation"] = request.FileLocation
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListKnowledgeUploadUser"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListKnowledgeUploadUserResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the authorized users of a knowledge base document.
//
// @param request - ListKnowledgeUploadUserRequest
//
// @return ListKnowledgeUploadUserResponse
func (client *Client) ListKnowledgeUploadUser(request *ListKnowledgeUploadUserRequest) (_result *ListKnowledgeUploadUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListKnowledgeUploadUserResponse{}
	_body, _err := client.ListKnowledgeUploadUserWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists lake storage instances.
//
// @param request - ListLakeStoragesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListLakeStoragesResponse
func (client *Client) ListLakeStoragesWithOptions(request *ListLakeStoragesRequest, runtime *dara.RuntimeOptions) (_result *ListLakeStoragesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := openapiutil.Query(dara.ToMap(request))
	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListLakeStorages"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListLakeStoragesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists lake storage instances.
//
// @param request - ListLakeStoragesRequest
//
// @return ListLakeStoragesResponse
func (client *Client) ListLakeStorages(request *ListLakeStoragesRequest) (_result *ListLakeStoragesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListLakeStoragesResponse{}
	_body, _err := client.ListLakeStoragesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Invokes the ListResultExportJobHistory operation to query the list of history records of result set export tasks executed by the current Resource Access Management (RAM) user.
//
// @param tmpReq - ListResultExportJobHistoryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListResultExportJobHistoryResponse
func (client *Client) ListResultExportJobHistoryWithOptions(tmpReq *ListResultExportJobHistoryRequest, runtime *dara.RuntimeOptions) (_result *ListResultExportJobHistoryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListResultExportJobHistoryShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Order) {
		request.OrderShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Order, dara.String("Order"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.StatusList) {
		request.StatusListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.StatusList, dara.String("StatusList"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.DatabaseUser) {
		body["DatabaseUser"] = request.DatabaseUser
	}

	if !dara.IsNil(request.EndTime) {
		body["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.OrderShrink) {
		body["Order"] = request.OrderShrink
	}

	if !dara.IsNil(request.PageNumber) {
		body["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceGroup) {
		body["ResourceGroup"] = request.ResourceGroup
	}

	if !dara.IsNil(request.StartTime) {
		body["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.StatusListShrink) {
		body["StatusList"] = request.StatusListShrink
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListResultExportJobHistory"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListResultExportJobHistoryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Invokes the ListResultExportJobHistory operation to query the list of history records of result set export tasks executed by the current Resource Access Management (RAM) user.
//
// @param request - ListResultExportJobHistoryRequest
//
// @return ListResultExportJobHistoryResponse
func (client *Client) ListResultExportJobHistory(request *ListResultExportJobHistoryRequest) (_result *ListResultExportJobHistoryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListResultExportJobHistoryResponse{}
	_body, _err := client.ListResultExportJobHistoryWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a list of semantic views.
//
// Description:
//
// For the service registration address of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - ListSemanticViewNamesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListSemanticViewNamesResponse
func (client *Client) ListSemanticViewNamesWithOptions(request *ListSemanticViewNamesRequest, runtime *dara.RuntimeOptions) (_result *ListSemanticViewNamesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.SchemaName) {
		query["SchemaName"] = request.SchemaName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListSemanticViewNames"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListSemanticViewNamesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of semantic views.
//
// Description:
//
// For the service registration address of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - ListSemanticViewNamesRequest
//
// @return ListSemanticViewNamesResponse
func (client *Client) ListSemanticViewNames(request *ListSemanticViewNamesRequest) (_result *ListSemanticViewNamesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListSemanticViewNamesResponse{}
	_body, _err := client.ListSemanticViewNamesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the retry information of a specified Spark application.
//
// Description:
//
// - The public endpoint of the region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint of the region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// > If you encounter a 409 error when initiating a request in China (Qingdao), China (Shenzhen), China (Guangzhou), or Hong Kong (China), contact technical support.
//
// @param request - ListSparkAppAttemptsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListSparkAppAttemptsResponse
func (client *Client) ListSparkAppAttemptsWithOptions(request *ListSparkAppAttemptsRequest, runtime *dara.RuntimeOptions) (_result *ListSparkAppAttemptsResponse, _err error) {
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

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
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
		Action:      dara.String("ListSparkAppAttempts"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListSparkAppAttemptsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the retry information of a specified Spark application.
//
// Description:
//
// - The public endpoint of the region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint of the region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// > If you encounter a 409 error when initiating a request in China (Qingdao), China (Shenzhen), China (Guangzhou), or Hong Kong (China), contact technical support.
//
// @param request - ListSparkAppAttemptsRequest
//
// @return ListSparkAppAttemptsResponse
func (client *Client) ListSparkAppAttempts(request *ListSparkAppAttemptsRequest) (_result *ListSparkAppAttemptsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListSparkAppAttemptsResponse{}
	_body, _err := client.ListSparkAppAttemptsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of Spark applications.
//
// Description:
//
// - The public endpoint for the region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint for the region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// > If you encounter a 409 fault when initiating requests from China (Qingdao), China (Shenzhen), China (Guangzhou), or Hong Kong (China), contact technical support.
//
// @param request - ListSparkAppsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListSparkAppsResponse
func (client *Client) ListSparkAppsWithOptions(request *ListSparkAppsRequest, runtime *dara.RuntimeOptions) (_result *ListSparkAppsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Filters) {
		query["Filters"] = request.Filters
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ResourceGroupName) {
		query["ResourceGroupName"] = request.ResourceGroupName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListSparkApps"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListSparkAppsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of Spark applications.
//
// Description:
//
// - The public endpoint for the region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint for the region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// > If you encounter a 409 fault when initiating requests from China (Qingdao), China (Shenzhen), China (Guangzhou), or Hong Kong (China), contact technical support.
//
// @param request - ListSparkAppsRequest
//
// @return ListSparkAppsResponse
func (client *Client) ListSparkApps(request *ListSparkAppsRequest) (_result *ListSparkAppsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListSparkAppsResponse{}
	_body, _err := client.ListSparkAppsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a list of Spark log analysis tasks.
//
// Description:
//
//	  Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// >  If HTTP status code 409 is returned when you call this operation in the China (Qingdao), China (Shenzhen), China (Guangzhou), or China (Hong Kong) region, contact technical support.
//
// @param request - ListSparkLogAnalyzeTasksRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListSparkLogAnalyzeTasksResponse
func (client *Client) ListSparkLogAnalyzeTasksWithOptions(request *ListSparkLogAnalyzeTasksRequest, runtime *dara.RuntimeOptions) (_result *ListSparkLogAnalyzeTasksResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.PageNumber) {
		body["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListSparkLogAnalyzeTasks"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListSparkLogAnalyzeTasksResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of Spark log analysis tasks.
//
// Description:
//
//	  Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// >  If HTTP status code 409 is returned when you call this operation in the China (Qingdao), China (Shenzhen), China (Guangzhou), or China (Hong Kong) region, contact technical support.
//
// @param request - ListSparkLogAnalyzeTasksRequest
//
// @return ListSparkLogAnalyzeTasksResponse
func (client *Client) ListSparkLogAnalyzeTasks(request *ListSparkLogAnalyzeTasksRequest) (_result *ListSparkLogAnalyzeTasksResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListSparkLogAnalyzeTasksResponse{}
	_body, _err := client.ListSparkLogAnalyzeTasksWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a list of Spark template file IDs for AnalyticDB for MySQL clusters.
//
// Description:
//
//	  Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// >  If HTTP status code 409 is returned when you call this operation in the China (Qingdao), China (Shenzhen), China (Guangzhou), or China (Hong Kong) region, contact technical support.
//
// @param request - ListSparkTemplateFileIdsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListSparkTemplateFileIdsResponse
func (client *Client) ListSparkTemplateFileIdsWithOptions(request *ListSparkTemplateFileIdsRequest, runtime *dara.RuntimeOptions) (_result *ListSparkTemplateFileIdsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListSparkTemplateFileIds"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListSparkTemplateFileIdsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of Spark template file IDs for AnalyticDB for MySQL clusters.
//
// Description:
//
//	  Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// >  If HTTP status code 409 is returned when you call this operation in the China (Qingdao), China (Shenzhen), China (Guangzhou), or China (Hong Kong) region, contact technical support.
//
// @param request - ListSparkTemplateFileIdsRequest
//
// @return ListSparkTemplateFileIdsResponse
func (client *Client) ListSparkTemplateFileIds(request *ListSparkTemplateFileIdsRequest) (_result *ListSparkTemplateFileIdsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListSparkTemplateFileIdsResponse{}
	_body, _err := client.ListSparkTemplateFileIdsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries all executed Spark SQL statements by paging.
//
// Description:
//
// - The public endpoint of the region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint of the region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// > If you encounter a 409 error when sending requests from the China (Qingdao), China (Shenzhen), China (Guangzhou), or Hong Kong (China) regions, contact technical support.
//
// @param request - ListSparkWarehouseBatchSQLRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListSparkWarehouseBatchSQLResponse
func (client *Client) ListSparkWarehouseBatchSQLWithOptions(request *ListSparkWarehouseBatchSQLRequest, runtime *dara.RuntimeOptions) (_result *ListSparkWarehouseBatchSQLResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.PageNumber) {
		body["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ResourceGroupName) {
		body["ResourceGroupName"] = request.ResourceGroupName
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListSparkWarehouseBatchSQL"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListSparkWarehouseBatchSQLResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries all executed Spark SQL statements by paging.
//
// Description:
//
// - The public endpoint of the region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint of the region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// > If you encounter a 409 error when sending requests from the China (Qingdao), China (Shenzhen), China (Guangzhou), or Hong Kong (China) regions, contact technical support.
//
// @param request - ListSparkWarehouseBatchSQLRequest
//
// @return ListSparkWarehouseBatchSQLResponse
func (client *Client) ListSparkWarehouseBatchSQL(request *ListSparkWarehouseBatchSQLRequest) (_result *ListSparkWarehouseBatchSQLResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListSparkWarehouseBatchSQLResponse{}
	_body, _err := client.ListSparkWarehouseBatchSQLWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the tags that are added to AnalyticDB for MySQL clusters, or the AnalyticDB for MySQL clusters that have tags added.
//
// @param request - ListTagResourcesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListTagResourcesResponse
func (client *Client) ListTagResourcesWithOptions(request *ListTagResourcesRequest, runtime *dara.RuntimeOptions) (_result *ListTagResourcesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceId) {
		query["ResourceId"] = request.ResourceId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.Tag) {
		query["Tag"] = request.Tag
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListTagResources"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListTagResourcesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the tags that are added to AnalyticDB for MySQL clusters, or the AnalyticDB for MySQL clusters that have tags added.
//
// @param request - ListTagResourcesRequest
//
// @return ListTagResourcesResponse
func (client *Client) ListTagResources(request *ListTagResourcesRequest) (_result *ListTagResourcesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListTagResourcesResponse{}
	_body, _err := client.ListTagResourcesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Loads a built-in dataset.
//
// Description:
//
// For information about the endpoints of AnalyticDB for MySQL, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - LoadSampleDataSetRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return LoadSampleDataSetResponse
func (client *Client) LoadSampleDataSetWithOptions(request *LoadSampleDataSetRequest, runtime *dara.RuntimeOptions) (_result *LoadSampleDataSetResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("LoadSampleDataSet"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &LoadSampleDataSetResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Loads a built-in dataset.
//
// Description:
//
// For information about the endpoints of AnalyticDB for MySQL, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - LoadSampleDataSetRequest
//
// @return LoadSampleDataSetResponse
func (client *Client) LoadSampleDataSet(request *LoadSampleDataSetRequest) (_result *LoadSampleDataSetResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &LoadSampleDataSetResponse{}
	_body, _err := client.LoadSampleDataSetWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the description of a database account in a specified cluster.
//
// Description:
//
// For the endpoint of the current service, refer to [service registration](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - ModifyAccountDescriptionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyAccountDescriptionResponse
func (client *Client) ModifyAccountDescriptionWithOptions(request *ModifyAccountDescriptionRequest, runtime *dara.RuntimeOptions) (_result *ModifyAccountDescriptionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AccountDescription) {
		query["AccountDescription"] = request.AccountDescription
	}

	if !dara.IsNil(request.AccountName) {
		query["AccountName"] = request.AccountName
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Engine) {
		query["Engine"] = request.Engine
	}

	if !dara.IsNil(request.ResourceGroupName) {
		query["ResourceGroupName"] = request.ResourceGroupName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyAccountDescription"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyAccountDescriptionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the description of a database account in a specified cluster.
//
// Description:
//
// For the endpoint of the current service, refer to [service registration](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - ModifyAccountDescriptionRequest
//
// @return ModifyAccountDescriptionResponse
func (client *Client) ModifyAccountDescription(request *ModifyAccountDescriptionRequest) (_result *ModifyAccountDescriptionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyAccountDescriptionResponse{}
	_body, _err := client.ModifyAccountDescriptionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the permissions of a database account.
//
// Description:
//
// For the service registration address of the current service, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param tmpReq - ModifyAccountPrivilegesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyAccountPrivilegesResponse
func (client *Client) ModifyAccountPrivilegesWithOptions(tmpReq *ModifyAccountPrivilegesRequest, runtime *dara.RuntimeOptions) (_result *ModifyAccountPrivilegesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ModifyAccountPrivilegesShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.AccountPrivileges) {
		request.AccountPrivilegesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.AccountPrivileges, dara.String("AccountPrivileges"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.PromqlInsertPrivileges) {
		request.PromqlInsertPrivilegesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.PromqlInsertPrivileges, dara.String("PromqlInsertPrivileges"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.PromqlSelectPrivileges) {
		request.PromqlSelectPrivilegesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.PromqlSelectPrivileges, dara.String("PromqlSelectPrivileges"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AccountName) {
		query["AccountName"] = request.AccountName
	}

	if !dara.IsNil(request.AccountPrivilegesShrink) {
		query["AccountPrivileges"] = request.AccountPrivilegesShrink
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.PromqlInsertPrivilegesShrink) {
		query["PromqlInsertPrivileges"] = request.PromqlInsertPrivilegesShrink
	}

	if !dara.IsNil(request.PromqlSelectNodePercentage) {
		query["PromqlSelectNodePercentage"] = request.PromqlSelectNodePercentage
	}

	if !dara.IsNil(request.PromqlSelectPrivilegesShrink) {
		query["PromqlSelectPrivileges"] = request.PromqlSelectPrivilegesShrink
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceGroupName) {
		query["ResourceGroupName"] = request.ResourceGroupName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyAccountPrivileges"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyAccountPrivilegesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the permissions of a database account.
//
// Description:
//
// For the service registration address of the current service, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - ModifyAccountPrivilegesRequest
//
// @return ModifyAccountPrivilegesResponse
func (client *Client) ModifyAccountPrivileges(request *ModifyAccountPrivilegesRequest) (_result *ModifyAccountPrivilegesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyAccountPrivilegesResponse{}
	_body, _err := client.ModifyAccountPrivilegesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies an APS data source.
//
// Description:
//
// ### Precautions
//
// - This operation is applicable only to elastic mode Cluster Edition (new version) clusters with 32 or more cores.
//
// - You cannot modify the number of nodes in the default resource group USER_DEFAULT.
//
// @param tmpReq - ModifyApsDatasoureRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyApsDatasoureResponse
func (client *Client) ModifyApsDatasoureWithOptions(tmpReq *ModifyApsDatasoureRequest, runtime *dara.RuntimeOptions) (_result *ModifyApsDatasoureResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ModifyApsDatasoureShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.KafkaInfo) {
		request.KafkaInfoShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.KafkaInfo, dara.String("KafkaInfo"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.LakehouseId) {
		request.LakehouseIdShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.LakehouseId, dara.String("LakehouseId"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.PolarDBMysqlInfo) {
		request.PolarDBMysqlInfoShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.PolarDBMysqlInfo, dara.String("PolarDBMysqlInfo"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.RdsMysqlInfo) {
		request.RdsMysqlInfoShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.RdsMysqlInfo, dara.String("RdsMysqlInfo"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.SlsInfo) {
		request.SlsInfoShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.SlsInfo, dara.String("SlsInfo"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.DatasourceDescription) {
		body["DatasourceDescription"] = request.DatasourceDescription
	}

	if !dara.IsNil(request.DatasourceId) {
		body["DatasourceId"] = request.DatasourceId
	}

	if !dara.IsNil(request.DatasourceName) {
		body["DatasourceName"] = request.DatasourceName
	}

	if !dara.IsNil(request.KafkaInfoShrink) {
		body["KafkaInfo"] = request.KafkaInfoShrink
	}

	if !dara.IsNil(request.LakehouseIdShrink) {
		body["LakehouseId"] = request.LakehouseIdShrink
	}

	if !dara.IsNil(request.PolarDBMysqlInfoShrink) {
		body["PolarDBMysqlInfo"] = request.PolarDBMysqlInfoShrink
	}

	if !dara.IsNil(request.RdsMysqlInfoShrink) {
		body["RdsMysqlInfo"] = request.RdsMysqlInfoShrink
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SlsInfoShrink) {
		body["SlsInfo"] = request.SlsInfoShrink
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyApsDatasoure"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyApsDatasoureResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies an APS data source.
//
// Description:
//
// ### Precautions
//
// - This operation is applicable only to elastic mode Cluster Edition (new version) clusters with 32 or more cores.
//
// - You cannot modify the number of nodes in the default resource group USER_DEFAULT.
//
// @param request - ModifyApsDatasoureRequest
//
// @return ModifyApsDatasoureResponse
func (client *Client) ModifyApsDatasoure(request *ModifyApsDatasoureRequest) (_result *ModifyApsDatasoureResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyApsDatasoureResponse{}
	_body, _err := client.ModifyApsDatasoureWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies an APS task.
//
// Description:
//
// For the service registration address of the current service, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - ModifyApsJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyApsJobResponse
func (client *Client) ModifyApsJobWithOptions(request *ModifyApsJobRequest, runtime *dara.RuntimeOptions) (_result *ModifyApsJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ApsJobId) {
		body["ApsJobId"] = request.ApsJobId
	}

	if !dara.IsNil(request.DbList) {
		body["DbList"] = request.DbList
	}

	if !dara.IsNil(request.PartitionList) {
		body["PartitionList"] = request.PartitionList
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyApsJob"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyApsJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies an APS task.
//
// Description:
//
// For the service registration address of the current service, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - ModifyApsJobRequest
//
// @return ModifyApsJobResponse
func (client *Client) ModifyApsJob(request *ModifyApsJobRequest) (_result *ModifyApsJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyApsJobResponse{}
	_body, _err := client.ModifyApsJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies a Simple Log Service (SLS) data shipping task to an AnalyticDB data warehouse.
//
// Description:
//
// 修改 SLS 投递 ADB 数仓任务。调用前需确认：
//
// 1. 已创建并处于运行中的 ADB 集群，可通过 CreateDBCluster 创建、DescribeDBClusters 查询状态。
//
// 2. 集群已创建数据库账号，可通过 CreateAccount 创建。
//
// 3. 已通过 CreateApsSlsADBJob 创建 SLS 数据链路任务，并从响应获取 WorkloadId。
//
// @param tmpReq - ModifyApsSlsADBJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyApsSlsADBJobResponse
func (client *Client) ModifyApsSlsADBJobWithOptions(tmpReq *ModifyApsSlsADBJobRequest, runtime *dara.RuntimeOptions) (_result *ModifyApsSlsADBJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ModifyApsSlsADBJobShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Columns) {
		request.ColumnsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Columns, dara.String("Columns"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ColumnsShrink) {
		body["Columns"] = request.ColumnsShrink
	}

	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.DbName) {
		body["DbName"] = request.DbName
	}

	if !dara.IsNil(request.DirtyDataProcessPattern) {
		body["DirtyDataProcessPattern"] = request.DirtyDataProcessPattern
	}

	if !dara.IsNil(request.ExactlyOnce) {
		body["ExactlyOnce"] = request.ExactlyOnce
	}

	if !dara.IsNil(request.Password) {
		body["Password"] = request.Password
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.StartingOffsets) {
		body["StartingOffsets"] = request.StartingOffsets
	}

	if !dara.IsNil(request.TableName) {
		body["TableName"] = request.TableName
	}

	if !dara.IsNil(request.UnixTimestampConvert) {
		body["UnixTimestampConvert"] = request.UnixTimestampConvert
	}

	if !dara.IsNil(request.UserName) {
		body["UserName"] = request.UserName
	}

	if !dara.IsNil(request.WorkloadId) {
		body["WorkloadId"] = request.WorkloadId
	}

	if !dara.IsNil(request.WorkloadName) {
		body["WorkloadName"] = request.WorkloadName
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyApsSlsADBJob"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyApsSlsADBJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies a Simple Log Service (SLS) data shipping task to an AnalyticDB data warehouse.
//
// Description:
//
// 修改 SLS 投递 ADB 数仓任务。调用前需确认：
//
// 1. 已创建并处于运行中的 ADB 集群，可通过 CreateDBCluster 创建、DescribeDBClusters 查询状态。
//
// 2. 集群已创建数据库账号，可通过 CreateAccount 创建。
//
// 3. 已通过 CreateApsSlsADBJob 创建 SLS 数据链路任务，并从响应获取 WorkloadId。
//
// @param request - ModifyApsSlsADBJobRequest
//
// @return ModifyApsSlsADBJobResponse
func (client *Client) ModifyApsSlsADBJob(request *ModifyApsSlsADBJobRequest) (_result *ModifyApsSlsADBJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyApsSlsADBJobResponse{}
	_body, _err := client.ModifyApsSlsADBJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the AnalyticDB Pipeline Service (APS) workload name.
//
// Description:
//
// For information about the endpoints of AnalyticDB for MySQL, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - ModifyApsWorkloadNameRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyApsWorkloadNameResponse
func (client *Client) ModifyApsWorkloadNameWithOptions(request *ModifyApsWorkloadNameRequest, runtime *dara.RuntimeOptions) (_result *ModifyApsWorkloadNameResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.WorkloadId) {
		body["WorkloadId"] = request.WorkloadId
	}

	if !dara.IsNil(request.WorkloadName) {
		body["WorkloadName"] = request.WorkloadName
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyApsWorkloadName"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyApsWorkloadNameResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the AnalyticDB Pipeline Service (APS) workload name.
//
// Description:
//
// For information about the endpoints of AnalyticDB for MySQL, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - ModifyApsWorkloadNameRequest
//
// @return ModifyApsWorkloadNameResponse
func (client *Client) ModifyApsWorkloadName(request *ModifyApsWorkloadNameRequest) (_result *ModifyApsWorkloadNameResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyApsWorkloadNameResponse{}
	_body, _err := client.ModifyApsWorkloadNameWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the SQL audit log settings of a cluster.
//
// Description:
//
// For the endpoint of this service, see [Endpoint](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - ModifyAuditLogConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyAuditLogConfigResponse
func (client *Client) ModifyAuditLogConfigWithOptions(request *ModifyAuditLogConfigRequest, runtime *dara.RuntimeOptions) (_result *ModifyAuditLogConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AuditLogStatus) {
		query["AuditLogStatus"] = request.AuditLogStatus
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.EngineType) {
		query["EngineType"] = request.EngineType
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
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
		Action:      dara.String("ModifyAuditLogConfig"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyAuditLogConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the SQL audit log settings of a cluster.
//
// Description:
//
// For the endpoint of this service, see [Endpoint](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - ModifyAuditLogConfigRequest
//
// @return ModifyAuditLogConfigResponse
func (client *Client) ModifyAuditLogConfig(request *ModifyAuditLogConfigRequest) (_result *ModifyAuditLogConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyAuditLogConfigResponse{}
	_body, _err := client.ModifyAuditLogConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Configures auto-renewal for a subscription cluster.
//
// @param request - ModifyAutoRenewalAttributeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyAutoRenewalAttributeResponse
func (client *Client) ModifyAutoRenewalAttributeWithOptions(request *ModifyAutoRenewalAttributeRequest, runtime *dara.RuntimeOptions) (_result *ModifyAutoRenewalAttributeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AutoRenewalPeriod) {
		query["AutoRenewalPeriod"] = request.AutoRenewalPeriod
	}

	if !dara.IsNil(request.AutoRenewalPeriodUnit) {
		query["AutoRenewalPeriodUnit"] = request.AutoRenewalPeriodUnit
	}

	if !dara.IsNil(request.AutoRenewalStatus) {
		query["AutoRenewalStatus"] = request.AutoRenewalStatus
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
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
		Action:      dara.String("ModifyAutoRenewalAttribute"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyAutoRenewalAttributeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Configures auto-renewal for a subscription cluster.
//
// @param request - ModifyAutoRenewalAttributeRequest
//
// @return ModifyAutoRenewalAttributeResponse
func (client *Client) ModifyAutoRenewalAttribute(request *ModifyAutoRenewalAttributeRequest) (_result *ModifyAutoRenewalAttributeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyAutoRenewalAttributeResponse{}
	_body, _err := client.ModifyAutoRenewalAttributeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the backup policy of a cluster.
//
// Description:
//
// For information about the endpoint of the current service, see [Endpoint](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - ModifyBackupPolicyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyBackupPolicyResponse
func (client *Client) ModifyBackupPolicyWithOptions(request *ModifyBackupPolicyRequest, runtime *dara.RuntimeOptions) (_result *ModifyBackupPolicyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BackupRetentionPeriod) {
		query["BackupRetentionPeriod"] = request.BackupRetentionPeriod
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.EnableBackupLog) {
		query["EnableBackupLog"] = request.EnableBackupLog
	}

	if !dara.IsNil(request.LogBackupRetentionPeriod) {
		query["LogBackupRetentionPeriod"] = request.LogBackupRetentionPeriod
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.PreferredBackupPeriod) {
		query["PreferredBackupPeriod"] = request.PreferredBackupPeriod
	}

	if !dara.IsNil(request.PreferredBackupTime) {
		query["PreferredBackupTime"] = request.PreferredBackupTime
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
		Action:      dara.String("ModifyBackupPolicy"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyBackupPolicyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the backup policy of a cluster.
//
// Description:
//
// For information about the endpoint of the current service, see [Endpoint](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - ModifyBackupPolicyRequest
//
// @return ModifyBackupPolicyResponse
func (client *Client) ModifyBackupPolicy(request *ModifyBackupPolicyRequest) (_result *ModifyBackupPolicyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyBackupPolicyResponse{}
	_body, _err := client.ModifyBackupPolicyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables the wide table engine feature for an AnalyticDB for MySQL cluster or modifies the disk cache size of the wide table engine of an AnalyticDB for MySQL cluster for which you enabled the wide table engine feature.
//
// @param request - ModifyClickhouseEngineRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyClickhouseEngineResponse
func (client *Client) ModifyClickhouseEngineWithOptions(request *ModifyClickhouseEngineRequest, runtime *dara.RuntimeOptions) (_result *ModifyClickhouseEngineResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CacheSize) {
		query["CacheSize"] = request.CacheSize
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Enabled) {
		query["Enabled"] = request.Enabled
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyClickhouseEngine"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyClickhouseEngineResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables the wide table engine feature for an AnalyticDB for MySQL cluster or modifies the disk cache size of the wide table engine of an AnalyticDB for MySQL cluster for which you enabled the wide table engine feature.
//
// @param request - ModifyClickhouseEngineRequest
//
// @return ModifyClickhouseEngineResponse
func (client *Client) ModifyClickhouseEngine(request *ModifyClickhouseEngineRequest) (_result *ModifyClickhouseEngineResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyClickhouseEngineResponse{}
	_body, _err := client.ModifyClickhouseEngineWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the IP address whitelist of an AnalyticDB for MySQL cluster.
//
// Description:
//
// For information about the endpoints of AnalyticDB for MySQL, see Endpoints.
//
// @param request - ModifyClusterAccessWhiteListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyClusterAccessWhiteListResponse
func (client *Client) ModifyClusterAccessWhiteListWithOptions(request *ModifyClusterAccessWhiteListRequest, runtime *dara.RuntimeOptions) (_result *ModifyClusterAccessWhiteListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterIPArrayAttribute) {
		query["DBClusterIPArrayAttribute"] = request.DBClusterIPArrayAttribute
	}

	if !dara.IsNil(request.DBClusterIPArrayName) {
		query["DBClusterIPArrayName"] = request.DBClusterIPArrayName
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.ModifyMode) {
		query["ModifyMode"] = request.ModifyMode
	}

	if !dara.IsNil(request.SecurityIps) {
		query["SecurityIps"] = request.SecurityIps
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyClusterAccessWhiteList"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyClusterAccessWhiteListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the IP address whitelist of an AnalyticDB for MySQL cluster.
//
// Description:
//
// For information about the endpoints of AnalyticDB for MySQL, see Endpoints.
//
// @param request - ModifyClusterAccessWhiteListRequest
//
// @return ModifyClusterAccessWhiteListResponse
func (client *Client) ModifyClusterAccessWhiteList(request *ModifyClusterAccessWhiteListRequest) (_result *ModifyClusterAccessWhiteListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyClusterAccessWhiteListResponse{}
	_body, _err := client.ModifyClusterAccessWhiteListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the status of the remote build feature in the query acceleration configuration of an AnalyticDB for MySQL cluster.
//
// @param request - ModifyCompactionServiceSwitchRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyCompactionServiceSwitchResponse
func (client *Client) ModifyCompactionServiceSwitchWithOptions(request *ModifyCompactionServiceSwitchRequest, runtime *dara.RuntimeOptions) (_result *ModifyCompactionServiceSwitchResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.EnableCompactionService) {
		query["EnableCompactionService"] = request.EnableCompactionService
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyCompactionServiceSwitch"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyCompactionServiceSwitchResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the status of the remote build feature in the query acceleration configuration of an AnalyticDB for MySQL cluster.
//
// @param request - ModifyCompactionServiceSwitchRequest
//
// @return ModifyCompactionServiceSwitchResponse
func (client *Client) ModifyCompactionServiceSwitch(request *ModifyCompactionServiceSwitchRequest) (_result *ModifyCompactionServiceSwitchResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyCompactionServiceSwitchResponse{}
	_body, _err := client.ModifyCompactionServiceSwitchWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Upgrades or downgrades a Data Lakehouse Edition cluster.
//
// Description:
//
// ### Precautions
//
// - During scale-out or scale-in, the `submit job` operation for submitting asynchronous tasks is prohibited. If your business relies on this feature, execute the scaling operation during off-peak hours based on your business requirements.
//
// - Scaling operations trigger data redistribution and migration. The migration duration is proportional to the data volume, and services are not interrupted during the scaling process. When you scale down a cluster from a large specification to a small specification, data migration typically takes several hours or even dozens of hours. Exercise caution when scaling down clusters with a large amount of data.
//
// - If the cluster has built-in datasets loaded, ensure that the cluster has at least 24 ACUs of reserved storage resources during scale-in. Otherwise, the built-in datasets become unavailable.
//
// - Transient disconnections may occur when the scaling operation is about to complete. Perform scaling operations during off-peak hours or ensure that your applications have an automatic reconnection mechanism.
//
// - You cannot change a Data Lakehouse Edition cluster to a Data Warehouse Edition cluster. You can change a Data Warehouse Edition cluster to a Data Lakehouse Edition cluster. For more information, see Change a Data Warehouse Edition cluster to a Data Lakehouse Edition cluster.
//
// - For the endpoint of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - ModifyDBClusterRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyDBClusterResponse
func (client *Client) ModifyDBClusterWithOptions(request *ModifyDBClusterRequest, runtime *dara.RuntimeOptions) (_result *ModifyDBClusterResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AINodeNumber) {
		query["AINodeNumber"] = request.AINodeNumber
	}

	if !dara.IsNil(request.AINodeSpec) {
		query["AINodeSpec"] = request.AINodeSpec
	}

	if !dara.IsNil(request.ComputeResource) {
		query["ComputeResource"] = request.ComputeResource
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.EnableDefaultResourcePool) {
		query["EnableDefaultResourcePool"] = request.EnableDefaultResourcePool
	}

	if !dara.IsNil(request.ProductForm) {
		query["ProductForm"] = request.ProductForm
	}

	if !dara.IsNil(request.ProductVersion) {
		query["ProductVersion"] = request.ProductVersion
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ReservedNodeCount) {
		query["ReservedNodeCount"] = request.ReservedNodeCount
	}

	if !dara.IsNil(request.ReservedNodeSize) {
		query["ReservedNodeSize"] = request.ReservedNodeSize
	}

	if !dara.IsNil(request.RoutingControllerNodeCountPaid) {
		query["RoutingControllerNodeCountPaid"] = request.RoutingControllerNodeCountPaid
	}

	if !dara.IsNil(request.RoutingControllerNodeSize) {
		query["RoutingControllerNodeSize"] = request.RoutingControllerNodeSize
	}

	if !dara.IsNil(request.StorageResource) {
		query["StorageResource"] = request.StorageResource
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyDBCluster"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyDBClusterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Upgrades or downgrades a Data Lakehouse Edition cluster.
//
// Description:
//
// ### Precautions
//
// - During scale-out or scale-in, the `submit job` operation for submitting asynchronous tasks is prohibited. If your business relies on this feature, execute the scaling operation during off-peak hours based on your business requirements.
//
// - Scaling operations trigger data redistribution and migration. The migration duration is proportional to the data volume, and services are not interrupted during the scaling process. When you scale down a cluster from a large specification to a small specification, data migration typically takes several hours or even dozens of hours. Exercise caution when scaling down clusters with a large amount of data.
//
// - If the cluster has built-in datasets loaded, ensure that the cluster has at least 24 ACUs of reserved storage resources during scale-in. Otherwise, the built-in datasets become unavailable.
//
// - Transient disconnections may occur when the scaling operation is about to complete. Perform scaling operations during off-peak hours or ensure that your applications have an automatic reconnection mechanism.
//
// - You cannot change a Data Lakehouse Edition cluster to a Data Warehouse Edition cluster. You can change a Data Warehouse Edition cluster to a Data Lakehouse Edition cluster. For more information, see Change a Data Warehouse Edition cluster to a Data Lakehouse Edition cluster.
//
// - For the endpoint of the current service, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - ModifyDBClusterRequest
//
// @return ModifyDBClusterResponse
func (client *Client) ModifyDBCluster(request *ModifyDBClusterRequest) (_result *ModifyDBClusterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyDBClusterResponse{}
	_body, _err := client.ModifyDBClusterWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the description of an AnalyticDB for MySQL cluster to facilitate the maintenance and management of the cluster.
//
// Description:
//
// For information about the endpoints of AnalyticDB for MySQL, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - ModifyDBClusterDescriptionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyDBClusterDescriptionResponse
func (client *Client) ModifyDBClusterDescriptionWithOptions(request *ModifyDBClusterDescriptionRequest, runtime *dara.RuntimeOptions) (_result *ModifyDBClusterDescriptionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterDescription) {
		query["DBClusterDescription"] = request.DBClusterDescription
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyDBClusterDescription"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyDBClusterDescriptionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the description of an AnalyticDB for MySQL cluster to facilitate the maintenance and management of the cluster.
//
// Description:
//
// For information about the endpoints of AnalyticDB for MySQL, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - ModifyDBClusterDescriptionRequest
//
// @return ModifyDBClusterDescriptionResponse
func (client *Client) ModifyDBClusterDescription(request *ModifyDBClusterDescriptionRequest) (_result *ModifyDBClusterDescriptionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyDBClusterDescriptionResponse{}
	_body, _err := client.ModifyDBClusterDescriptionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the maintenance window of an AnalyticDB for MySQL cluster.
//
// Description:
//
// For information about the endpoints of AnalyticDB for MySQL, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - ModifyDBClusterMaintainTimeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyDBClusterMaintainTimeResponse
func (client *Client) ModifyDBClusterMaintainTimeWithOptions(request *ModifyDBClusterMaintainTimeRequest, runtime *dara.RuntimeOptions) (_result *ModifyDBClusterMaintainTimeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.MaintainTime) {
		query["MaintainTime"] = request.MaintainTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyDBClusterMaintainTime"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyDBClusterMaintainTimeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the maintenance window of an AnalyticDB for MySQL cluster.
//
// Description:
//
// For information about the endpoints of AnalyticDB for MySQL, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - ModifyDBClusterMaintainTimeRequest
//
// @return ModifyDBClusterMaintainTimeResponse
func (client *Client) ModifyDBClusterMaintainTime(request *ModifyDBClusterMaintainTimeRequest) (_result *ModifyDBClusterMaintainTimeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyDBClusterMaintainTimeResponse{}
	_body, _err := client.ModifyDBClusterMaintainTimeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Changes the resource group to which an AnalyticDB for MySQL cluster belongs.
//
// @param request - ModifyDBClusterResourceGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyDBClusterResourceGroupResponse
func (client *Client) ModifyDBClusterResourceGroupWithOptions(request *ModifyDBClusterResourceGroupRequest, runtime *dara.RuntimeOptions) (_result *ModifyDBClusterResourceGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.NewResourceGroupId) {
		query["NewResourceGroupId"] = request.NewResourceGroupId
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
		Action:      dara.String("ModifyDBClusterResourceGroup"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyDBClusterResourceGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Changes the resource group to which an AnalyticDB for MySQL cluster belongs.
//
// @param request - ModifyDBClusterResourceGroupRequest
//
// @return ModifyDBClusterResourceGroupResponse
func (client *Client) ModifyDBClusterResourceGroup(request *ModifyDBClusterResourceGroupRequest) (_result *ModifyDBClusterResourceGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyDBClusterResourceGroupResponse{}
	_body, _err := client.ModifyDBClusterResourceGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the SSL connection configuration of a cluster.
//
// @param request - ModifyDBClusterSSLRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyDBClusterSSLResponse
func (client *Client) ModifyDBClusterSSLWithOptions(request *ModifyDBClusterSSLRequest, runtime *dara.RuntimeOptions) (_result *ModifyDBClusterSSLResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConnectionString) {
		query["ConnectionString"] = request.ConnectionString
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.EnableSSL) {
		query["EnableSSL"] = request.EnableSSL
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SSLEnabled) {
		query["SSLEnabled"] = request.SSLEnabled
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyDBClusterSSL"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyDBClusterSSLResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the SSL connection configuration of a cluster.
//
// @param request - ModifyDBClusterSSLRequest
//
// @return ModifyDBClusterSSLResponse
func (client *Client) ModifyDBClusterSSL(request *ModifyDBClusterSSLRequest) (_result *ModifyDBClusterSSLResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyDBClusterSSLResponse{}
	_body, _err := client.ModifyDBClusterSSLWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the VIP for cluster access.
//
// @param request - ModifyDBClusterVipRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyDBClusterVipResponse
func (client *Client) ModifyDBClusterVipWithOptions(request *ModifyDBClusterVipRequest, runtime *dara.RuntimeOptions) (_result *ModifyDBClusterVipResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConnectString) {
		query["ConnectString"] = request.ConnectString
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.VPCId) {
		query["VPCId"] = request.VPCId
	}

	if !dara.IsNil(request.VSwitchId) {
		query["VSwitchId"] = request.VSwitchId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyDBClusterVip"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyDBClusterVipResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the VIP for cluster access.
//
// @param request - ModifyDBClusterVipRequest
//
// @return ModifyDBClusterVipResponse
func (client *Client) ModifyDBClusterVip(request *ModifyDBClusterVipRequest) (_result *ModifyDBClusterVipResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyDBClusterVipResponse{}
	_body, _err := client.ModifyDBClusterVipWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the resource group of a cluster.
//
// Description:
//
// For the service registration address of the current service, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param tmpReq - ModifyDBResourceGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyDBResourceGroupResponse
func (client *Client) ModifyDBResourceGroupWithOptions(tmpReq *ModifyDBResourceGroupRequest, runtime *dara.RuntimeOptions) (_result *ModifyDBResourceGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ModifyDBResourceGroupShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.AtmConfig) {
		request.AtmConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.AtmConfig, dara.String("AtmConfig"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.EngineParams) {
		request.EngineParamsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.EngineParams, dara.String("EngineParams"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.GpuElasticPlan) {
		request.GpuElasticPlanShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.GpuElasticPlan, dara.String("GpuElasticPlan"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.RayConfig) {
		request.RayConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.RayConfig, dara.String("RayConfig"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Rules) {
		request.RulesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Rules, dara.String("Rules"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AtmConfigShrink) {
		query["AtmConfig"] = request.AtmConfigShrink
	}

	if !dara.IsNil(request.AutoStopInterval) {
		query["AutoStopInterval"] = request.AutoStopInterval
	}

	if !dara.IsNil(request.ClusterMode) {
		query["ClusterMode"] = request.ClusterMode
	}

	if !dara.IsNil(request.ClusterSizeResource) {
		query["ClusterSizeResource"] = request.ClusterSizeResource
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.EnableSpot) {
		query["EnableSpot"] = request.EnableSpot
	}

	if !dara.IsNil(request.EngineParamsShrink) {
		query["EngineParams"] = request.EngineParamsShrink
	}

	if !dara.IsNil(request.GpuElasticPlanShrink) {
		query["GpuElasticPlan"] = request.GpuElasticPlanShrink
	}

	if !dara.IsNil(request.GroupName) {
		query["GroupName"] = request.GroupName
	}

	if !dara.IsNil(request.GroupType) {
		query["GroupType"] = request.GroupType
	}

	if !dara.IsNil(request.MaxClusterCount) {
		query["MaxClusterCount"] = request.MaxClusterCount
	}

	if !dara.IsNil(request.MaxComputeResource) {
		query["MaxComputeResource"] = request.MaxComputeResource
	}

	if !dara.IsNil(request.MaxGpuQuantity) {
		query["MaxGpuQuantity"] = request.MaxGpuQuantity
	}

	if !dara.IsNil(request.MinClusterCount) {
		query["MinClusterCount"] = request.MinClusterCount
	}

	if !dara.IsNil(request.MinComputeResource) {
		query["MinComputeResource"] = request.MinComputeResource
	}

	if !dara.IsNil(request.MinGpuQuantity) {
		query["MinGpuQuantity"] = request.MinGpuQuantity
	}

	if !dara.IsNil(request.RayConfigShrink) {
		query["RayConfig"] = request.RayConfigShrink
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RulesShrink) {
		query["Rules"] = request.RulesShrink
	}

	if !dara.IsNil(request.SpecName) {
		query["SpecName"] = request.SpecName
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	if !dara.IsNil(request.TargetResourceGroupName) {
		query["TargetResourceGroupName"] = request.TargetResourceGroupName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyDBResourceGroup"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyDBResourceGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the resource group of a cluster.
//
// Description:
//
// For the service registration address of the current service, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - ModifyDBResourceGroupRequest
//
// @return ModifyDBResourceGroupResponse
func (client *Client) ModifyDBResourceGroup(request *ModifyDBResourceGroupRequest) (_result *ModifyDBResourceGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyDBResourceGroupResponse{}
	_body, _err := client.ModifyDBResourceGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies a scaling plan for an AnalyticDB for MySQL cluster.
//
// Description:
//
// For information about the endpoints of AnalyticDB for MySQL, see Endpoints.
//
// @param request - ModifyElasticPlanRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyElasticPlanResponse
func (client *Client) ModifyElasticPlanWithOptions(request *ModifyElasticPlanRequest, runtime *dara.RuntimeOptions) (_result *ModifyElasticPlanResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CronExpression) {
		query["CronExpression"] = request.CronExpression
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.ElasticPlanName) {
		query["ElasticPlanName"] = request.ElasticPlanName
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.TargetSize) {
		query["TargetSize"] = request.TargetSize
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyElasticPlan"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyElasticPlanResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies a scaling plan for an AnalyticDB for MySQL cluster.
//
// Description:
//
// For information about the endpoints of AnalyticDB for MySQL, see Endpoints.
//
// @param request - ModifyElasticPlanRequest
//
// @return ModifyElasticPlanResponse
func (client *Client) ModifyElasticPlan(request *ModifyElasticPlanRequest) (_result *ModifyElasticPlanResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyElasticPlanResponse{}
	_body, _err := client.ModifyElasticPlanWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the disk cache size in the query acceleration configuration of an AnalyticDB for MySQL cluster.
//
// @param request - ModifyEssdCacheConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyEssdCacheConfigResponse
func (client *Client) ModifyEssdCacheConfigWithOptions(request *ModifyEssdCacheConfigRequest, runtime *dara.RuntimeOptions) (_result *ModifyEssdCacheConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.EnableEssdCache) {
		query["EnableEssdCache"] = request.EnableEssdCache
	}

	if !dara.IsNil(request.EssdCacheSize) {
		query["EssdCacheSize"] = request.EssdCacheSize
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyEssdCacheConfig"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyEssdCacheConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the disk cache size in the query acceleration configuration of an AnalyticDB for MySQL cluster.
//
// @param request - ModifyEssdCacheConfigRequest
//
// @return ModifyEssdCacheConfigResponse
func (client *Client) ModifyEssdCacheConfig(request *ModifyEssdCacheConfigRequest) (_result *ModifyEssdCacheConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyEssdCacheConfigResponse{}
	_body, _err := client.ModifyEssdCacheConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the lake cache size of an AnalyticDB for MySQL cluster.
//
// @param request - ModifyLakeCacheSizeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyLakeCacheSizeResponse
func (client *Client) ModifyLakeCacheSizeWithOptions(request *ModifyLakeCacheSizeRequest, runtime *dara.RuntimeOptions) (_result *ModifyLakeCacheSizeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Capacity) {
		query["Capacity"] = request.Capacity
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.EnableLakeCache) {
		query["EnableLakeCache"] = request.EnableLakeCache
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyLakeCacheSize"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyLakeCacheSizeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the lake cache size of an AnalyticDB for MySQL cluster.
//
// @param request - ModifyLakeCacheSizeRequest
//
// @return ModifyLakeCacheSizeResponse
func (client *Client) ModifyLakeCacheSize(request *ModifyLakeCacheSizeRequest) (_result *ModifyLakeCacheSizeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyLakeCacheSizeResponse{}
	_body, _err := client.ModifyLakeCacheSizeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies a materialized view.
//
// @param request - ModifyMaterializedViewRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyMaterializedViewResponse
func (client *Client) ModifyMaterializedViewWithOptions(request *ModifyMaterializedViewRequest, runtime *dara.RuntimeOptions) (_result *ModifyMaterializedViewResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.DbName) {
		query["DbName"] = request.DbName
	}

	if !dara.IsNil(request.EnableDelayAlert) {
		query["EnableDelayAlert"] = request.EnableDelayAlert
	}

	if !dara.IsNil(request.EnableFailureAlert) {
		query["EnableFailureAlert"] = request.EnableFailureAlert
	}

	if !dara.IsNil(request.GroupName) {
		query["GroupName"] = request.GroupName
	}

	if !dara.IsNil(request.LatencyTolerance) {
		query["LatencyTolerance"] = request.LatencyTolerance
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.QueryWrite) {
		query["QueryWrite"] = request.QueryWrite
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.ViewName) {
		query["ViewName"] = request.ViewName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyMaterializedView"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyMaterializedViewResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies a materialized view.
//
// @param request - ModifyMaterializedViewRequest
//
// @return ModifyMaterializedViewResponse
func (client *Client) ModifyMaterializedView(request *ModifyMaterializedViewRequest) (_result *ModifyMaterializedViewResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyMaterializedViewResponse{}
	_body, _err := client.ModifyMaterializedViewWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies a materialized view automatic recommendation task.
//
// @param request - ModifyMaterializedViewRecommendRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyMaterializedViewRecommendResponse
func (client *Client) ModifyMaterializedViewRecommendWithOptions(request *ModifyMaterializedViewRecommendRequest, runtime *dara.RuntimeOptions) (_result *ModifyMaterializedViewRecommendResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.MinRewriteQueryCount) {
		query["MinRewriteQueryCount"] = request.MinRewriteQueryCount
	}

	if !dara.IsNil(request.MinRewriteQueryPattern) {
		query["MinRewriteQueryPattern"] = request.MinRewriteQueryPattern
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.ScanQueriesRange) {
		query["ScanQueriesRange"] = request.ScanQueriesRange
	}

	if !dara.IsNil(request.SchedulingDay) {
		query["SchedulingDay"] = request.SchedulingDay
	}

	if !dara.IsNil(request.SchedulingPolicy) {
		query["SchedulingPolicy"] = request.SchedulingPolicy
	}

	if !dara.IsNil(request.SlowQueryThreshold) {
		query["SlowQueryThreshold"] = request.SlowQueryThreshold
	}

	if !dara.IsNil(request.SpecifiedTime) {
		query["SpecifiedTime"] = request.SpecifiedTime
	}

	if !dara.IsNil(request.TaskName) {
		query["TaskName"] = request.TaskName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyMaterializedViewRecommend"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyMaterializedViewRecommendResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies a materialized view automatic recommendation task.
//
// @param request - ModifyMaterializedViewRecommendRequest
//
// @return ModifyMaterializedViewRecommendResponse
func (client *Client) ModifyMaterializedViewRecommend(request *ModifyMaterializedViewRecommendRequest) (_result *ModifyMaterializedViewRecommendResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyMaterializedViewRecommendResponse{}
	_body, _err := client.ModifyMaterializedViewRecommendWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the information about a custom monitoring view.
//
// @param tmpReq - ModifyPerformanceViewRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyPerformanceViewResponse
func (client *Client) ModifyPerformanceViewWithOptions(tmpReq *ModifyPerformanceViewRequest, runtime *dara.RuntimeOptions) (_result *ModifyPerformanceViewResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ModifyPerformanceViewShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ViewDetail) {
		request.ViewDetailShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ViewDetail, dara.String("ViewDetail"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.ViewDetailShrink) {
		query["ViewDetail"] = request.ViewDetailShrink
	}

	if !dara.IsNil(request.ViewName) {
		query["ViewName"] = request.ViewName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyPerformanceView"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyPerformanceViewResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the information about a custom monitoring view.
//
// @param request - ModifyPerformanceViewRequest
//
// @return ModifyPerformanceViewResponse
func (client *Client) ModifyPerformanceView(request *ModifyPerformanceViewRequest) (_result *ModifyPerformanceViewResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyPerformanceViewResponse{}
	_body, _err := client.ModifyPerformanceViewWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the directory location of SQL templates.
//
// Description:
//
// For information about the endpoints of AnalyticDB for MySQL, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - ModifySqlTemplatePositionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifySqlTemplatePositionResponse
func (client *Client) ModifySqlTemplatePositionWithOptions(request *ModifySqlTemplatePositionRequest, runtime *dara.RuntimeOptions) (_result *ModifySqlTemplatePositionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TargetTemplateGroupId) {
		query["TargetTemplateGroupId"] = request.TargetTemplateGroupId
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifySqlTemplatePosition"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifySqlTemplatePositionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the directory location of SQL templates.
//
// Description:
//
// For information about the endpoints of AnalyticDB for MySQL, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - ModifySqlTemplatePositionRequest
//
// @return ModifySqlTemplatePositionResponse
func (client *Client) ModifySqlTemplatePosition(request *ModifySqlTemplatePositionRequest) (_result *ModifySqlTemplatePositionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifySqlTemplatePositionResponse{}
	_body, _err := client.ModifySqlTemplatePositionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the vSwitches that are connected to elastic network interfaces (ENIs).
//
// @param request - ModifyUserEniVswitchOptionsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyUserEniVswitchOptionsResponse
func (client *Client) ModifyUserEniVswitchOptionsWithOptions(request *ModifyUserEniVswitchOptionsRequest, runtime *dara.RuntimeOptions) (_result *ModifyUserEniVswitchOptionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DbClusterId) {
		query["DbClusterId"] = request.DbClusterId
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.VSwitchOptions) {
		body["VSwitchOptions"] = request.VSwitchOptions
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyUserEniVswitchOptions"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyUserEniVswitchOptionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the vSwitches that are connected to elastic network interfaces (ENIs).
//
// @param request - ModifyUserEniVswitchOptionsRequest
//
// @return ModifyUserEniVswitchOptionsResponse
func (client *Client) ModifyUserEniVswitchOptions(request *ModifyUserEniVswitchOptionsRequest) (_result *ModifyUserEniVswitchOptionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyUserEniVswitchOptionsResponse{}
	_body, _err := client.ModifyUserEniVswitchOptionsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables log synchronization to Simple Log Service.
//
// Description:
//
// - The central public endpoint: `adb.aliyuncs.com`.
//
// - The public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - OpenLogSyncToSLSRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return OpenLogSyncToSLSResponse
func (client *Client) OpenLogSyncToSLSWithOptions(request *OpenLogSyncToSLSRequest, runtime *dara.RuntimeOptions) (_result *OpenLogSyncToSLSResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.LogType) {
		query["LogType"] = request.LogType
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TargetLogStore) {
		query["TargetLogStore"] = request.TargetLogStore
	}

	if !dara.IsNil(request.TargetProject) {
		query["TargetProject"] = request.TargetProject
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("OpenLogSyncToSLS"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &OpenLogSyncToSLSResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables log synchronization to Simple Log Service.
//
// Description:
//
// - The central public endpoint: `adb.aliyuncs.com`.
//
// - The public endpoint for a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint for a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// @param request - OpenLogSyncToSLSRequest
//
// @return OpenLogSyncToSLSResponse
func (client *Client) OpenLogSyncToSLS(request *OpenLogSyncToSLSRequest) (_result *OpenLogSyncToSLSResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &OpenLogSyncToSLSResponse{}
	_body, _err := client.OpenLogSyncToSLSWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Preloads metrics for a Spark application.
//
// Description:
//
//	  Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// >  If HTTP status code 409 is returned when you call this operation in the China (Qingdao), China (Shenzhen), China (Guangzhou), or China (Hong Kong) region, contact technical support.
//
// @param request - PreloadSparkAppMetricsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return PreloadSparkAppMetricsResponse
func (client *Client) PreloadSparkAppMetricsWithOptions(request *PreloadSparkAppMetricsRequest, runtime *dara.RuntimeOptions) (_result *PreloadSparkAppMetricsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AppId) {
		body["AppId"] = request.AppId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("PreloadSparkAppMetrics"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &PreloadSparkAppMetricsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Preloads metrics for a Spark application.
//
// Description:
//
//	  Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// >  If HTTP status code 409 is returned when you call this operation in the China (Qingdao), China (Shenzhen), China (Guangzhou), or China (Hong Kong) region, contact technical support.
//
// @param request - PreloadSparkAppMetricsRequest
//
// @return PreloadSparkAppMetricsResponse
func (client *Client) PreloadSparkAppMetrics(request *PreloadSparkAppMetricsRequest) (_result *PreloadSparkAppMetricsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &PreloadSparkAppMetricsResponse{}
	_body, _err := client.PreloadSparkAppMetricsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the metadata discovery task instances.
//
// @param request - QueryFormationInstsByTaskIDRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryFormationInstsByTaskIDResponse
func (client *Client) QueryFormationInstsByTaskIDWithOptions(request *QueryFormationInstsByTaskIDRequest, runtime *dara.RuntimeOptions) (_result *QueryFormationInstsByTaskIDResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TaskId) {
		body["TaskId"] = request.TaskId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryFormationInstsByTaskID"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryFormationInstsByTaskIDResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the metadata discovery task instances.
//
// @param request - QueryFormationInstsByTaskIDRequest
//
// @return QueryFormationInstsByTaskIDResponse
func (client *Client) QueryFormationInstsByTaskID(request *QueryFormationInstsByTaskIDRequest) (_result *QueryFormationInstsByTaskIDResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryFormationInstsByTaskIDResponse{}
	_body, _err := client.QueryFormationInstsByTaskIDWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a metadata discovery task by ID.
//
// @param request - QueryFormationTaskByIDRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryFormationTaskByIDResponse
func (client *Client) QueryFormationTaskByIDWithOptions(request *QueryFormationTaskByIDRequest, runtime *dara.RuntimeOptions) (_result *QueryFormationTaskByIDResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TaskId) {
		body["TaskId"] = request.TaskId
	}

	if !dara.IsNil(request.TaskType) {
		body["TaskType"] = request.TaskType
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryFormationTaskByID"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryFormationTaskByIDResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a metadata discovery task by ID.
//
// @param request - QueryFormationTaskByIDRequest
//
// @return QueryFormationTaskByIDResponse
func (client *Client) QueryFormationTaskByID(request *QueryFormationTaskByIDRequest) (_result *QueryFormationTaskByIDResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryFormationTaskByIDResponse{}
	_body, _err := client.QueryFormationTaskByIDWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// # Query metadata discovery tasks by task type
//
// @param request - QueryFormationTasksByTypeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryFormationTasksByTypeResponse
func (client *Client) QueryFormationTasksByTypeWithOptions(request *QueryFormationTasksByTypeRequest, runtime *dara.RuntimeOptions) (_result *QueryFormationTasksByTypeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TaskType) {
		body["TaskType"] = request.TaskType
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryFormationTasksByType"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryFormationTasksByTypeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// # Query metadata discovery tasks by task type
//
// @param request - QueryFormationTasksByTypeRequest
//
// @return QueryFormationTasksByTypeResponse
func (client *Client) QueryFormationTasksByType(request *QueryFormationTasksByTypeRequest) (_result *QueryFormationTasksByTypeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryFormationTasksByTypeResponse{}
	_body, _err := client.QueryFormationTasksByTypeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Releases the public network connection endpoint of a specified cluster.
//
// Description:
//
// Refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html) for the service registration endpoint of the current service.
//
// @param request - ReleaseClusterPublicConnectionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ReleaseClusterPublicConnectionResponse
func (client *Client) ReleaseClusterPublicConnectionWithOptions(request *ReleaseClusterPublicConnectionRequest, runtime *dara.RuntimeOptions) (_result *ReleaseClusterPublicConnectionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Engine) {
		query["Engine"] = request.Engine
	}

	if !dara.IsNil(request.ResourceGroupName) {
		query["ResourceGroupName"] = request.ResourceGroupName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ReleaseClusterPublicConnection"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ReleaseClusterPublicConnectionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Releases the public network connection endpoint of a specified cluster.
//
// Description:
//
// Refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html) for the service registration endpoint of the current service.
//
// @param request - ReleaseClusterPublicConnectionRequest
//
// @return ReleaseClusterPublicConnectionResponse
func (client *Client) ReleaseClusterPublicConnection(request *ReleaseClusterPublicConnectionRequest) (_result *ReleaseClusterPublicConnectionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ReleaseClusterPublicConnectionResponse{}
	_body, _err := client.ReleaseClusterPublicConnectionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes tags from a knowledge base document.
//
// @param request - RemoveKnowledgeTagsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RemoveKnowledgeTagsResponse
func (client *Client) RemoveKnowledgeTagsWithOptions(request *RemoveKnowledgeTagsRequest, runtime *dara.RuntimeOptions) (_result *RemoveKnowledgeTagsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.FileId) {
		query["FileId"] = request.FileId
	}

	if !dara.IsNil(request.FileLocation) {
		query["FileLocation"] = request.FileLocation
	}

	if !dara.IsNil(request.Tags) {
		query["Tags"] = request.Tags
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RemoveKnowledgeTags"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RemoveKnowledgeTagsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes tags from a knowledge base document.
//
// @param request - RemoveKnowledgeTagsRequest
//
// @return RemoveKnowledgeTagsResponse
func (client *Client) RemoveKnowledgeTags(request *RemoveKnowledgeTagsRequest) (_result *RemoveKnowledgeTagsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RemoveKnowledgeTagsResponse{}
	_body, _err := client.RemoveKnowledgeTagsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes authorized users from a knowledge base document.
//
// @param request - RemoveKnowledgeUploadUserRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RemoveKnowledgeUploadUserResponse
func (client *Client) RemoveKnowledgeUploadUserWithOptions(request *RemoveKnowledgeUploadUserRequest, runtime *dara.RuntimeOptions) (_result *RemoveKnowledgeUploadUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.FileId) {
		query["FileId"] = request.FileId
	}

	if !dara.IsNil(request.FileLocation) {
		query["FileLocation"] = request.FileLocation
	}

	if !dara.IsNil(request.Users) {
		query["Users"] = request.Users
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RemoveKnowledgeUploadUser"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RemoveKnowledgeUploadUserResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes authorized users from a knowledge base document.
//
// @param request - RemoveKnowledgeUploadUserRequest
//
// @return RemoveKnowledgeUploadUserResponse
func (client *Client) RemoveKnowledgeUploadUser(request *RemoveKnowledgeUploadUserRequest) (_result *RemoveKnowledgeUploadUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RemoveKnowledgeUploadUserResponse{}
	_body, _err := client.RemoveKnowledgeUploadUserWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the name of a semantic view.
//
// @param request - RenameSemanticViewRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RenameSemanticViewResponse
func (client *Client) RenameSemanticViewWithOptions(request *RenameSemanticViewRequest, runtime *dara.RuntimeOptions) (_result *RenameSemanticViewResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.NewSchemaName) {
		query["NewSchemaName"] = request.NewSchemaName
	}

	if !dara.IsNil(request.NewViewName) {
		query["NewViewName"] = request.NewViewName
	}

	if !dara.IsNil(request.OldSchemaName) {
		query["OldSchemaName"] = request.OldSchemaName
	}

	if !dara.IsNil(request.OldViewName) {
		query["OldViewName"] = request.OldViewName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RenameSemanticView"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RenameSemanticViewResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the name of a semantic view.
//
// @param request - RenameSemanticViewRequest
//
// @return RenameSemanticViewResponse
func (client *Client) RenameSemanticView(request *RenameSemanticViewRequest) (_result *RenameSemanticViewResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RenameSemanticViewResponse{}
	_body, _err := client.RenameSemanticViewWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the definition of a semantic view.
//
// @param request - ReplaceSemanticViewRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ReplaceSemanticViewResponse
func (client *Client) ReplaceSemanticViewWithOptions(request *ReplaceSemanticViewRequest, runtime *dara.RuntimeOptions) (_result *ReplaceSemanticViewResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Definition) {
		query["Definition"] = request.Definition
	}

	if !dara.IsNil(request.SchemaName) {
		query["SchemaName"] = request.SchemaName
	}

	if !dara.IsNil(request.ViewName) {
		query["ViewName"] = request.ViewName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ReplaceSemanticView"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ReplaceSemanticViewResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the definition of a semantic view.
//
// @param request - ReplaceSemanticViewRequest
//
// @return ReplaceSemanticViewResponse
func (client *Client) ReplaceSemanticView(request *ReplaceSemanticViewRequest) (_result *ReplaceSemanticViewResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ReplaceSemanticViewResponse{}
	_body, _err := client.ReplaceSemanticViewWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Resets the password of a database account for a specified cluster.
//
// Description:
//
// For the service registration address of the current service, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - ResetAccountPasswordRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ResetAccountPasswordResponse
func (client *Client) ResetAccountPasswordWithOptions(request *ResetAccountPasswordRequest, runtime *dara.RuntimeOptions) (_result *ResetAccountPasswordResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AccountDescription) {
		query["AccountDescription"] = request.AccountDescription
	}

	if !dara.IsNil(request.AccountName) {
		query["AccountName"] = request.AccountName
	}

	if !dara.IsNil(request.AccountPassword) {
		query["AccountPassword"] = request.AccountPassword
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Engine) {
		query["Engine"] = request.Engine
	}

	if !dara.IsNil(request.ResourceGroupName) {
		query["ResourceGroupName"] = request.ResourceGroupName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ResetAccountPassword"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ResetAccountPasswordResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Resets the password of a database account for a specified cluster.
//
// Description:
//
// For the service registration address of the current service, refer to [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - ResetAccountPasswordRequest
//
// @return ResetAccountPasswordResponse
func (client *Client) ResetAccountPassword(request *ResetAccountPasswordRequest) (_result *ResetAccountPasswordResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ResetAccountPasswordResponse{}
	_body, _err := client.ResetAccountPasswordWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Revokes permissions from the service account of an AnalyticDB for MySQL cluster.
//
// @param request - RevokeOperatorPermissionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RevokeOperatorPermissionResponse
func (client *Client) RevokeOperatorPermissionWithOptions(request *RevokeOperatorPermissionRequest, runtime *dara.RuntimeOptions) (_result *RevokeOperatorPermissionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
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
		Action:      dara.String("RevokeOperatorPermission"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RevokeOperatorPermissionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Revokes permissions from the service account of an AnalyticDB for MySQL cluster.
//
// @param request - RevokeOperatorPermissionRequest
//
// @return RevokeOperatorPermissionResponse
func (client *Client) RevokeOperatorPermission(request *RevokeOperatorPermissionRequest) (_result *RevokeOperatorPermissionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RevokeOperatorPermissionResponse{}
	_body, _err := client.RevokeOperatorPermissionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Runs an automated recommendation task for Materialized Views.
//
// @param request - RunMaterializedViewRecommendRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RunMaterializedViewRecommendResponse
func (client *Client) RunMaterializedViewRecommendWithOptions(request *RunMaterializedViewRecommendRequest, runtime *dara.RuntimeOptions) (_result *RunMaterializedViewRecommendResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ResourceOwnerId) {
		query["ResourceOwnerId"] = request.ResourceOwnerId
	}

	if !dara.IsNil(request.TaskName) {
		query["TaskName"] = request.TaskName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RunMaterializedViewRecommend"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RunMaterializedViewRecommendResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Runs an automated recommendation task for Materialized Views.
//
// @param request - RunMaterializedViewRecommendRequest
//
// @return RunMaterializedViewRecommendResponse
func (client *Client) RunMaterializedViewRecommend(request *RunMaterializedViewRecommendRequest) (_result *RunMaterializedViewRecommendResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RunMaterializedViewRecommendResponse{}
	_body, _err := client.RunMaterializedViewRecommendWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves semantic views.
//
// @param request - SearchSemanticViewsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SearchSemanticViewsResponse
func (client *Client) SearchSemanticViewsWithOptions(request *SearchSemanticViewsRequest, runtime *dara.RuntimeOptions) (_result *SearchSemanticViewsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.QueryText) {
		query["QueryText"] = request.QueryText
	}

	if !dara.IsNil(request.TopK) {
		query["TopK"] = request.TopK
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SearchSemanticViews"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SearchSemanticViewsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves semantic views.
//
// @param request - SearchSemanticViewsRequest
//
// @return SearchSemanticViewsResponse
func (client *Client) SearchSemanticViews(request *SearchSemanticViewsRequest) (_result *SearchSemanticViewsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SearchSemanticViewsResponse{}
	_body, _err := client.SearchSemanticViewsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the Spark log configuration for a user.
//
// Description:
//
// - Public endpoint of a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - VPC endpoint of a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// > If you encounter a 409 fault when making requests in the China (Qingdao), China (Shenzhen), China (Guangzhou), or Hong Kong (China) regions, contact technical support.
//
// @param request - SetSparkAppLogRootPathRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetSparkAppLogRootPathResponse
func (client *Client) SetSparkAppLogRootPathWithOptions(request *SetSparkAppLogRootPathRequest, runtime *dara.RuntimeOptions) (_result *SetSparkAppLogRootPathResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.OssLogPath) {
		body["OssLogPath"] = request.OssLogPath
	}

	if !dara.IsNil(request.UseDefaultOss) {
		body["UseDefaultOss"] = request.UseDefaultOss
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetSparkAppLogRootPath"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetSparkAppLogRootPathResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the Spark log configuration for a user.
//
// Description:
//
// - Public endpoint of a region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - VPC endpoint of a region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// > If you encounter a 409 fault when making requests in the China (Qingdao), China (Shenzhen), China (Guangzhou), or Hong Kong (China) regions, contact technical support.
//
// @param request - SetSparkAppLogRootPathRequest
//
// @return SetSparkAppLogRootPathResponse
func (client *Client) SetSparkAppLogRootPath(request *SetSparkAppLogRootPathRequest) (_result *SetSparkAppLogRootPathResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SetSparkAppLogRootPathResponse{}
	_body, _err := client.SetSparkAppLogRootPathWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Starts an AnalyticDB Pipeline Service (APS) job.
//
// @param request - StartApsJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StartApsJobResponse
func (client *Client) StartApsJobWithOptions(request *StartApsJobRequest, runtime *dara.RuntimeOptions) (_result *StartApsJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ApsJobId) {
		body["ApsJobId"] = request.ApsJobId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("StartApsJob"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &StartApsJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Starts an AnalyticDB Pipeline Service (APS) job.
//
// @param request - StartApsJobRequest
//
// @return StartApsJobResponse
func (client *Client) StartApsJob(request *StartApsJobRequest) (_result *StartApsJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &StartApsJobResponse{}
	_body, _err := client.StartApsJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Manually triggers a metadata discovery task.
//
// Description:
//
// ### Usage notes
//
// When you use a cloud-native data repository AnalyticDB for MySQL cluster and require technical support from Alibaba Cloud, if the helpdesk needs to perform operations on your cluster during the support procedure, you must authorize the service account of the AnalyticDB for MySQL cluster. This allows the helpdesk to provide technical support through the service account. After the authorization validity period expires, the permissions of the service account are automatically revoked.
//
// @param request - StartFormationCrawlerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StartFormationCrawlerResponse
func (client *Client) StartFormationCrawlerWithOptions(request *StartFormationCrawlerRequest, runtime *dara.RuntimeOptions) (_result *StartFormationCrawlerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.CrawlerTaskId) {
		body["CrawlerTaskId"] = request.CrawlerTaskId
	}

	if !dara.IsNil(request.CrawlerTaskName) {
		body["CrawlerTaskName"] = request.CrawlerTaskName
	}

	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("StartFormationCrawler"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &StartFormationCrawlerResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Manually triggers a metadata discovery task.
//
// Description:
//
// ### Usage notes
//
// When you use a cloud-native data repository AnalyticDB for MySQL cluster and require technical support from Alibaba Cloud, if the helpdesk needs to perform operations on your cluster during the support procedure, you must authorize the service account of the AnalyticDB for MySQL cluster. This allows the helpdesk to provide technical support through the service account. After the authorization validity period expires, the permissions of the service account are automatically revoked.
//
// @param request - StartFormationCrawlerRequest
//
// @return StartFormationCrawlerResponse
func (client *Client) StartFormationCrawler(request *StartFormationCrawlerRequest) (_result *StartFormationCrawlerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &StartFormationCrawlerResponse{}
	_body, _err := client.StartFormationCrawlerWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Starts a Spark session.
//
// @param request - StartSparkReplSessionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StartSparkReplSessionResponse
func (client *Client) StartSparkReplSessionWithOptions(request *StartSparkReplSessionRequest, runtime *dara.RuntimeOptions) (_result *StartSparkReplSessionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Config) {
		body["Config"] = request.Config
	}

	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.ResourceGroupName) {
		body["ResourceGroupName"] = request.ResourceGroupName
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("StartSparkReplSession"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &StartSparkReplSessionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Starts a Spark session.
//
// @param request - StartSparkReplSessionRequest
//
// @return StartSparkReplSessionResponse
func (client *Client) StartSparkReplSession(request *StartSparkReplSessionRequest) (_result *StartSparkReplSessionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &StartSparkReplSessionResponse{}
	_body, _err := client.StartSparkReplSessionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Deprecated: OpenAPI StartSparkSQLEngine is deprecated
//
// Summary:
//
// Starts the Spark SQL engine.
//
// Description:
//
//	  Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// >  If HTTP status code 409 is returned when you call this operation in the China (Qingdao), China (Shenzhen), China (Guangzhou), or China (Hong Kong) region, contact technical support.
//
// @param request - StartSparkSQLEngineRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StartSparkSQLEngineResponse
func (client *Client) StartSparkSQLEngineWithOptions(request *StartSparkSQLEngineRequest, runtime *dara.RuntimeOptions) (_result *StartSparkSQLEngineResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Config) {
		body["Config"] = request.Config
	}

	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Jars) {
		body["Jars"] = request.Jars
	}

	if !dara.IsNil(request.MaxExecutor) {
		body["MaxExecutor"] = request.MaxExecutor
	}

	if !dara.IsNil(request.MinExecutor) {
		body["MinExecutor"] = request.MinExecutor
	}

	if !dara.IsNil(request.ResourceGroupName) {
		body["ResourceGroupName"] = request.ResourceGroupName
	}

	if !dara.IsNil(request.SlotNum) {
		body["SlotNum"] = request.SlotNum
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("StartSparkSQLEngine"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &StartSparkSQLEngineResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Deprecated: OpenAPI StartSparkSQLEngine is deprecated
//
// Summary:
//
// Starts the Spark SQL engine.
//
// Description:
//
//	  Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// >  If HTTP status code 409 is returned when you call this operation in the China (Qingdao), China (Shenzhen), China (Guangzhou), or China (Hong Kong) region, contact technical support.
//
// @param request - StartSparkSQLEngineRequest
//
// @return StartSparkSQLEngineResponse
// Deprecated
func (client *Client) StartSparkSQLEngine(request *StartSparkSQLEngineRequest) (_result *StartSparkSQLEngineResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &StartSparkSQLEngineResponse{}
	_body, _err := client.StartSparkSQLEngineWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Stops the currently running metadata discovery task.
//
// Description:
//
// Stops only the currently running task without stopping subsequent cron schedules.
//
// @param request - StopFormationCrawlerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StopFormationCrawlerResponse
func (client *Client) StopFormationCrawlerWithOptions(request *StopFormationCrawlerRequest, runtime *dara.RuntimeOptions) (_result *StopFormationCrawlerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.CrawlerTaskId) {
		body["CrawlerTaskId"] = request.CrawlerTaskId
	}

	if !dara.IsNil(request.CrawlerTaskName) {
		body["CrawlerTaskName"] = request.CrawlerTaskName
	}

	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("StopFormationCrawler"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &StopFormationCrawlerResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Stops the currently running metadata discovery task.
//
// Description:
//
// Stops only the currently running task without stopping subsequent cron schedules.
//
// @param request - StopFormationCrawlerRequest
//
// @return StopFormationCrawlerResponse
func (client *Client) StopFormationCrawler(request *StopFormationCrawlerRequest) (_result *StopFormationCrawlerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &StopFormationCrawlerResponse{}
	_body, _err := client.StopFormationCrawlerWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs an asynchronous commit of 1 to 50 online operator nodes and immediately returns the node ID. If a request with the same idempotency key is resubmitted, the latest snapshot of the existing node is returned directly without duplicate processing.
//
// @param request - SubmitOperatorTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitOperatorTaskResponse
func (client *Client) SubmitOperatorTaskWithOptions(request *SubmitOperatorTaskRequest, runtime *dara.RuntimeOptions) (_result *SubmitOperatorTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.IdempotencyKey) {
		query["IdempotencyKey"] = request.IdempotencyKey
	}

	if !dara.IsNil(request.Inputs) {
		query["Inputs"] = request.Inputs
	}

	if !dara.IsNil(request.Operator) {
		query["Operator"] = request.Operator
	}

	if !dara.IsNil(request.Output) {
		query["Output"] = request.Output
	}

	if !dara.IsNil(request.Parameters) {
		query["Parameters"] = request.Parameters
	}

	if !dara.IsNil(request.Version) {
		query["Version"] = request.Version
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitOperatorTask"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitOperatorTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs an asynchronous commit of 1 to 50 online operator nodes and immediately returns the node ID. If a request with the same idempotency key is resubmitted, the latest snapshot of the existing node is returned directly without duplicate processing.
//
// @param request - SubmitOperatorTaskRequest
//
// @return SubmitOperatorTaskResponse
func (client *Client) SubmitOperatorTask(request *SubmitOperatorTaskRequest) (_result *SubmitOperatorTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitOperatorTaskResponse{}
	_body, _err := client.SubmitOperatorTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits an SQL query and exports a result set.
//
// Description:
//
// 提交结果集导出任务。调用前须先调用 ConfigureResultExport 配置导出目标（SLS 或 OSS），否则接口返回 APS.NotExists 错误。
//
// @param request - SubmitResultExportJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitResultExportJobResponse
func (client *Client) SubmitResultExportJobWithOptions(request *SubmitResultExportJobRequest, runtime *dara.RuntimeOptions) (_result *SubmitResultExportJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Engine) {
		body["Engine"] = request.Engine
	}

	if !dara.IsNil(request.ExportType) {
		body["ExportType"] = request.ExportType
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceGroup) {
		body["ResourceGroup"] = request.ResourceGroup
	}

	if !dara.IsNil(request.SQL) {
		body["SQL"] = request.SQL
	}

	if !dara.IsNil(request.Schema) {
		body["Schema"] = request.Schema
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitResultExportJob"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitResultExportJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits an SQL query and exports a result set.
//
// Description:
//
// 提交结果集导出任务。调用前须先调用 ConfigureResultExport 配置导出目标（SLS 或 OSS），否则接口返回 APS.NotExists 错误。
//
// @param request - SubmitResultExportJobRequest
//
// @return SubmitResultExportJobResponse
func (client *Client) SubmitResultExportJob(request *SubmitResultExportJobRequest) (_result *SubmitResultExportJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitResultExportJobResponse{}
	_body, _err := client.SubmitResultExportJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits a Spark application.
//
// Description:
//
//	  Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// >  If HTTP status code 409 is returned when you call this operation in the China (Qingdao), China (Shenzhen), China (Guangzhou), or China (Hong Kong) region, contact technical support.
//
// @param request - SubmitSparkAppRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitSparkAppResponse
func (client *Client) SubmitSparkAppWithOptions(request *SubmitSparkAppRequest, runtime *dara.RuntimeOptions) (_result *SubmitSparkAppResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.AgentSource) {
		body["AgentSource"] = request.AgentSource
	}

	if !dara.IsNil(request.AgentVersion) {
		body["AgentVersion"] = request.AgentVersion
	}

	if !dara.IsNil(request.AppName) {
		body["AppName"] = request.AppName
	}

	if !dara.IsNil(request.AppType) {
		body["AppType"] = request.AppType
	}

	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Data) {
		body["Data"] = request.Data
	}

	if !dara.IsNil(request.ResourceGroupName) {
		body["ResourceGroupName"] = request.ResourceGroupName
	}

	if !dara.IsNil(request.TemplateFileId) {
		body["TemplateFileId"] = request.TemplateFileId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitSparkApp"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitSparkAppResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits a Spark application.
//
// Description:
//
//	  Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// >  If HTTP status code 409 is returned when you call this operation in the China (Qingdao), China (Shenzhen), China (Guangzhou), or China (Hong Kong) region, contact technical support.
//
// @param request - SubmitSparkAppRequest
//
// @return SubmitSparkAppResponse
func (client *Client) SubmitSparkApp(request *SubmitSparkAppRequest) (_result *SubmitSparkAppResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitSparkAppResponse{}
	_body, _err := client.SubmitSparkAppWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits a Spark log analysis task. The server starts the analysis process for the logs of the specified Spark job and returns the analysis results.
//
// Description:
//
// - The public endpoint for the region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint for the region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// > If you encounter a 409 fault when initiating requests in China (Qingdao), China (Shenzhen), China (Guangzhou), or Hong Kong (China), contact technical support.
//
// @param request - SubmitSparkLogAnalyzeTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitSparkLogAnalyzeTaskResponse
func (client *Client) SubmitSparkLogAnalyzeTaskWithOptions(request *SubmitSparkLogAnalyzeTaskRequest, runtime *dara.RuntimeOptions) (_result *SubmitSparkLogAnalyzeTaskResponse, _err error) {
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

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitSparkLogAnalyzeTask"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitSparkLogAnalyzeTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits a Spark log analysis task. The server starts the analysis process for the logs of the specified Spark job and returns the analysis results.
//
// Description:
//
// - The public endpoint for the region: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
// - The VPC endpoint for the region: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// > If you encounter a 409 fault when initiating requests in China (Qingdao), China (Shenzhen), China (Guangzhou), or Hong Kong (China), contact technical support.
//
// @param request - SubmitSparkLogAnalyzeTaskRequest
//
// @return SubmitSparkLogAnalyzeTaskResponse
func (client *Client) SubmitSparkLogAnalyzeTask(request *SubmitSparkLogAnalyzeTaskRequest) (_result *SubmitSparkLogAnalyzeTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitSparkLogAnalyzeTaskResponse{}
	_body, _err := client.SubmitSparkLogAnalyzeTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Suspends an AnalyticDB Pipeline Service (APS) job.
//
// @param request - SuspendApsJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SuspendApsJobResponse
func (client *Client) SuspendApsJobWithOptions(request *SuspendApsJobRequest, runtime *dara.RuntimeOptions) (_result *SuspendApsJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ApsJobId) {
		body["ApsJobId"] = request.ApsJobId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SuspendApsJob"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SuspendApsJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Suspends an AnalyticDB Pipeline Service (APS) job.
//
// @param request - SuspendApsJobRequest
//
// @return SuspendApsJobResponse
func (client *Client) SuspendApsJob(request *SuspendApsJobRequest) (_result *SuspendApsJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SuspendApsJobResponse{}
	_body, _err := client.SuspendApsJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits a task to reparse a knowledge base file.
//
// @param request - TriggerKnowledgeFileParseRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return TriggerKnowledgeFileParseResponse
func (client *Client) TriggerKnowledgeFileParseWithOptions(request *TriggerKnowledgeFileParseRequest, runtime *dara.RuntimeOptions) (_result *TriggerKnowledgeFileParseResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.FileId) {
		query["FileId"] = request.FileId
	}

	if !dara.IsNil(request.FileLocation) {
		query["FileLocation"] = request.FileLocation
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("TriggerKnowledgeFileParse"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &TriggerKnowledgeFileParseResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits a task to reparse a knowledge base file.
//
// @param request - TriggerKnowledgeFileParseRequest
//
// @return TriggerKnowledgeFileParseResponse
func (client *Client) TriggerKnowledgeFileParse(request *TriggerKnowledgeFileParseRequest) (_result *TriggerKnowledgeFileParseResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &TriggerKnowledgeFileParseResponse{}
	_body, _err := client.TriggerKnowledgeFileParseWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disassociates a standard account of an AnalyticDB for MySQL cluster from a Resource Access Management (RAM) user.
//
// Description:
//
// For information about the endpoints of AnalyticDB for MySQL, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - UnbindAccountRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UnbindAccountResponse
func (client *Client) UnbindAccountWithOptions(request *UnbindAccountRequest, runtime *dara.RuntimeOptions) (_result *UnbindAccountResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AccountName) {
		query["AccountName"] = request.AccountName
	}

	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UnbindAccount"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UnbindAccountResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disassociates a standard account of an AnalyticDB for MySQL cluster from a Resource Access Management (RAM) user.
//
// Description:
//
// For information about the endpoints of AnalyticDB for MySQL, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - UnbindAccountRequest
//
// @return UnbindAccountResponse
func (client *Client) UnbindAccount(request *UnbindAccountRequest) (_result *UnbindAccountResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UnbindAccountResponse{}
	_body, _err := client.UnbindAccountWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disassociates a database account from a resource group of an AnalyticDB for MySQL cluster.
//
// Description:
//
// For information about the endpoints of AnalyticDB for MySQL, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - UnbindDBResourceGroupWithUserRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UnbindDBResourceGroupWithUserResponse
func (client *Client) UnbindDBResourceGroupWithUserWithOptions(request *UnbindDBResourceGroupWithUserRequest, runtime *dara.RuntimeOptions) (_result *UnbindDBResourceGroupWithUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.GroupName) {
		query["GroupName"] = request.GroupName
	}

	if !dara.IsNil(request.GroupUser) {
		query["GroupUser"] = request.GroupUser
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UnbindDBResourceGroupWithUser"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UnbindDBResourceGroupWithUserResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disassociates a database account from a resource group of an AnalyticDB for MySQL cluster.
//
// Description:
//
// For information about the endpoints of AnalyticDB for MySQL, see [Endpoints](https://help.aliyun.com/document_detail/612373.html).
//
// @param request - UnbindDBResourceGroupWithUserRequest
//
// @return UnbindDBResourceGroupWithUserResponse
func (client *Client) UnbindDBResourceGroupWithUser(request *UnbindDBResourceGroupWithUserRequest) (_result *UnbindDBResourceGroupWithUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UnbindDBResourceGroupWithUserResponse{}
	_body, _err := client.UnbindDBResourceGroupWithUserWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the webhook configuration of a specified database cluster.
//
// @param tmpReq - UpdateApsWebhookRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateApsWebhookResponse
func (client *Client) UpdateApsWebhookWithOptions(tmpReq *UpdateApsWebhookRequest, runtime *dara.RuntimeOptions) (_result *UpdateApsWebhookResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpdateApsWebhookShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Webhook) {
		request.WebhookShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Webhook, dara.String("Webhook"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.WebhookShrink) {
		body["Webhook"] = request.WebhookShrink
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateApsWebhook"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateApsWebhookResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the webhook configuration of a specified database cluster.
//
// @param request - UpdateApsWebhookRequest
//
// @return UpdateApsWebhookResponse
func (client *Client) UpdateApsWebhook(request *UpdateApsWebhookRequest) (_result *UpdateApsWebhookResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateApsWebhookResponse{}
	_body, _err := client.UpdateApsWebhookWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the metadata discovery task information.
//
// @param request - UpdateFormationCrawlerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateFormationCrawlerResponse
func (client *Client) UpdateFormationCrawlerWithOptions(request *UpdateFormationCrawlerRequest, runtime *dara.RuntimeOptions) (_result *UpdateFormationCrawlerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.CrawlerInfo) {
		body["CrawlerInfo"] = request.CrawlerInfo
	}

	if !dara.IsNil(request.CrawlerTaskId) {
		body["CrawlerTaskId"] = request.CrawlerTaskId
	}

	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateFormationCrawler"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateFormationCrawlerResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the metadata discovery task information.
//
// @param request - UpdateFormationCrawlerRequest
//
// @return UpdateFormationCrawlerResponse
func (client *Client) UpdateFormationCrawler(request *UpdateFormationCrawlerRequest) (_result *UpdateFormationCrawlerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateFormationCrawlerResponse{}
	_body, _err := client.UpdateFormationCrawlerWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// # Pause or resume periodic scheduling for metadata discovery
//
// @param request - UpdateFormationCrawlerScheduleStateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateFormationCrawlerScheduleStateResponse
func (client *Client) UpdateFormationCrawlerScheduleStateWithOptions(request *UpdateFormationCrawlerScheduleStateRequest, runtime *dara.RuntimeOptions) (_result *UpdateFormationCrawlerScheduleStateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.CrawlerTaskId) {
		body["CrawlerTaskId"] = request.CrawlerTaskId
	}

	if !dara.IsNil(request.CrawlerTaskName) {
		body["CrawlerTaskName"] = request.CrawlerTaskName
	}

	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ScheduleState) {
		body["ScheduleState"] = request.ScheduleState
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateFormationCrawlerScheduleState"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateFormationCrawlerScheduleStateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// # Pause or resume periodic scheduling for metadata discovery
//
// @param request - UpdateFormationCrawlerScheduleStateRequest
//
// @return UpdateFormationCrawlerScheduleStateResponse
func (client *Client) UpdateFormationCrawlerScheduleState(request *UpdateFormationCrawlerScheduleStateRequest) (_result *UpdateFormationCrawlerScheduleStateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateFormationCrawlerScheduleStateResponse{}
	_body, _err := client.UpdateFormationCrawlerScheduleStateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies or restores the title of a knowledge base document.
//
// @param request - UpdateKnowledgeFileTitleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateKnowledgeFileTitleResponse
func (client *Client) UpdateKnowledgeFileTitleWithOptions(request *UpdateKnowledgeFileTitleRequest, runtime *dara.RuntimeOptions) (_result *UpdateKnowledgeFileTitleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.FileId) {
		query["FileId"] = request.FileId
	}

	if !dara.IsNil(request.FileLocation) {
		query["FileLocation"] = request.FileLocation
	}

	if !dara.IsNil(request.Title) {
		query["Title"] = request.Title
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateKnowledgeFileTitle"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateKnowledgeFileTitleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies or restores the title of a knowledge base document.
//
// @param request - UpdateKnowledgeFileTitleRequest
//
// @return UpdateKnowledgeFileTitleResponse
func (client *Client) UpdateKnowledgeFileTitle(request *UpdateKnowledgeFileTitleRequest) (_result *UpdateKnowledgeFileTitleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateKnowledgeFileTitleResponse{}
	_body, _err := client.UpdateKnowledgeFileTitleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the lake storage.
//
// Description:
//
// 更新湖存储。LakeStorageId 和 DBClusterId 为更新湖存储的必要标识，实际调用时需同时传入，未传时请求会被拒绝。
//
// @param tmpReq - UpdateLakeStorageRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateLakeStorageResponse
func (client *Client) UpdateLakeStorageWithOptions(tmpReq *UpdateLakeStorageRequest, runtime *dara.RuntimeOptions) (_result *UpdateLakeStorageResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpdateLakeStorageShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Permissions) {
		request.PermissionsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Permissions, dara.String("Permissions"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Description) {
		body["Description"] = request.Description
	}

	if !dara.IsNil(request.LakeStorageId) {
		body["LakeStorageId"] = request.LakeStorageId
	}

	if !dara.IsNil(request.PermissionsShrink) {
		body["Permissions"] = request.PermissionsShrink
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateLakeStorage"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateLakeStorageResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the lake storage.
//
// Description:
//
// 更新湖存储。LakeStorageId 和 DBClusterId 为更新湖存储的必要标识，实际调用时需同时传入，未传时请求会被拒绝。
//
// @param request - UpdateLakeStorageRequest
//
// @return UpdateLakeStorageResponse
func (client *Client) UpdateLakeStorage(request *UpdateLakeStorageRequest) (_result *UpdateLakeStorageResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateLakeStorageResponse{}
	_body, _err := client.UpdateLakeStorageWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates a Spark application template.
//
// Description:
//
//	  Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// >  If HTTP status code 409 is returned when you call this operation in the China (Qingdao), China (Shenzhen), China (Guangzhou), or China (Hong Kong) region, contact technical support.
//
// @param request - UpdateSparkTemplateFileRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateSparkTemplateFileResponse
func (client *Client) UpdateSparkTemplateFileWithOptions(request *UpdateSparkTemplateFileRequest, runtime *dara.RuntimeOptions) (_result *UpdateSparkTemplateFileResponse, _err error) {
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

	if !dara.IsNil(request.DBClusterId) {
		body["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.Id) {
		body["Id"] = request.Id
	}

	if !dara.IsNil(request.ResourceGroupName) {
		body["ResourceGroupName"] = request.ResourceGroupName
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateSparkTemplateFile"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateSparkTemplateFileResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a Spark application template.
//
// Description:
//
//	  Regional public endpoint: `adb.<region-id>.aliyuncs.com`. Example: `adb.cn-hangzhou.aliyuncs.com`.
//
//		- Regional Virtual Private Cloud (VPC) endpoint: `adb-vpc.<region-id>.aliyuncs.com`. Example: `adb-vpc.cn-hangzhou.aliyuncs.com`.
//
// >  If HTTP status code 409 is returned when you call this operation in the China (Qingdao), China (Shenzhen), China (Guangzhou), or China (Hong Kong) region, contact technical support.
//
// @param request - UpdateSparkTemplateFileRequest
//
// @return UpdateSparkTemplateFileResponse
func (client *Client) UpdateSparkTemplateFile(request *UpdateSparkTemplateFileRequest) (_result *UpdateSparkTemplateFileResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateSparkTemplateFileResponse{}
	_body, _err := client.UpdateSparkTemplateFileWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the minor version of an AnalyticDB for MySQL cluster.
//
// @param request - UpgradeKernelVersionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpgradeKernelVersionResponse
func (client *Client) UpgradeKernelVersionWithOptions(request *UpgradeKernelVersionRequest, runtime *dara.RuntimeOptions) (_result *UpgradeKernelVersionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBClusterId) {
		query["DBClusterId"] = request.DBClusterId
	}

	if !dara.IsNil(request.DBVersion) {
		query["DBVersion"] = request.DBVersion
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

	if !dara.IsNil(request.SwitchMode) {
		query["SwitchMode"] = request.SwitchMode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpgradeKernelVersion"),
		Version:     dara.String("2021-12-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpgradeKernelVersionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the minor version of an AnalyticDB for MySQL cluster.
//
// @param request - UpgradeKernelVersionRequest
//
// @return UpgradeKernelVersionResponse
func (client *Client) UpgradeKernelVersion(request *UpgradeKernelVersionRequest) (_result *UpgradeKernelVersionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpgradeKernelVersionResponse{}
	_body, _err := client.UpgradeKernelVersionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}
