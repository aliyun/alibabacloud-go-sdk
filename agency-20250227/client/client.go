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
	client.ProductId = dara.String("Agency")
	gatewayClient, _err := gatewayclient.NewClient()
	if _err != nil {
		return _err
	}

	client.Spi = gatewayClient
	client.EndpointRule = dara.String("regional")
	client.EndpointMap = map[string]*string{
		"ap-northeast-1":              dara.String("agency.aliyuncs.com"),
		"ap-northeast-2-pop":          dara.String("agency.aliyuncs.com"),
		"ap-south-1":                  dara.String("agency.aliyuncs.com"),
		"ap-southeast-2":              dara.String("agency.aliyuncs.com"),
		"ap-southeast-3":              dara.String("agency.aliyuncs.com"),
		"ap-southeast-5":              dara.String("agency.aliyuncs.com"),
		"cn-beijing":                  dara.String("agency.aliyuncs.com"),
		"cn-beijing-finance-1":        dara.String("agency.aliyuncs.com"),
		"cn-beijing-finance-pop":      dara.String("agency.aliyuncs.com"),
		"cn-beijing-gov-1":            dara.String("agency.aliyuncs.com"),
		"cn-beijing-nu16-b01":         dara.String("agency.aliyuncs.com"),
		"cn-chengdu":                  dara.String("agency.aliyuncs.com"),
		"cn-edge-1":                   dara.String("agency.aliyuncs.com"),
		"cn-fujian":                   dara.String("agency.aliyuncs.com"),
		"cn-haidian-cm12-c01":         dara.String("agency.aliyuncs.com"),
		"cn-hangzhou":                 dara.String("agency.aliyuncs.com"),
		"cn-hangzhou-bj-b01":          dara.String("agency.aliyuncs.com"),
		"cn-hangzhou-finance":         dara.String("agency.aliyuncs.com"),
		"cn-hangzhou-internal-prod-1": dara.String("agency.aliyuncs.com"),
		"cn-hangzhou-internal-test-1": dara.String("agency.aliyuncs.com"),
		"cn-hangzhou-internal-test-2": dara.String("agency.aliyuncs.com"),
		"cn-hangzhou-internal-test-3": dara.String("agency.aliyuncs.com"),
		"cn-hangzhou-test-306":        dara.String("agency.aliyuncs.com"),
		"cn-hongkong":                 dara.String("agency.aliyuncs.com"),
		"cn-hongkong-finance-pop":     dara.String("agency.aliyuncs.com"),
		"cn-huhehaote":                dara.String("agency.aliyuncs.com"),
		"cn-huhehaote-nebula-1":       dara.String("agency.aliyuncs.com"),
		"cn-north-2-gov-1":            dara.String("agency.aliyuncs.com"),
		"cn-qingdao":                  dara.String("agency.aliyuncs.com"),
		"cn-qingdao-nebula":           dara.String("agency.aliyuncs.com"),
		"cn-shanghai":                 dara.String("agency.aliyuncs.com"),
		"cn-shanghai-et15-b01":        dara.String("agency.aliyuncs.com"),
		"cn-shanghai-et2-b01":         dara.String("agency.aliyuncs.com"),
		"cn-shanghai-finance-1":       dara.String("agency.aliyuncs.com"),
		"cn-shanghai-inner":           dara.String("agency.aliyuncs.com"),
		"cn-shanghai-internal-test-1": dara.String("agency.aliyuncs.com"),
		"cn-shenzhen":                 dara.String("agency.aliyuncs.com"),
		"cn-shenzhen-finance-1":       dara.String("agency.aliyuncs.com"),
		"cn-shenzhen-inner":           dara.String("agency.aliyuncs.com"),
		"cn-shenzhen-st4-d01":         dara.String("agency.aliyuncs.com"),
		"cn-shenzhen-su18-b01":        dara.String("agency.aliyuncs.com"),
		"cn-wuhan":                    dara.String("agency.aliyuncs.com"),
		"cn-wulanchabu":               dara.String("agency.aliyuncs.com"),
		"cn-yushanfang":               dara.String("agency.aliyuncs.com"),
		"cn-zhangbei":                 dara.String("agency.aliyuncs.com"),
		"cn-zhangbei-na61-b01":        dara.String("agency.aliyuncs.com"),
		"cn-zhangjiakou":              dara.String("agency.aliyuncs.com"),
		"cn-zhangjiakou-na62-a01":     dara.String("agency.aliyuncs.com"),
		"cn-zhengzhou-nebula-1":       dara.String("agency.aliyuncs.com"),
		"eu-central-1":                dara.String("agency.aliyuncs.com"),
		"eu-west-1":                   dara.String("agency.aliyuncs.com"),
		"eu-west-1-oxs":               dara.String("agency.aliyuncs.com"),
		"me-east-1":                   dara.String("agency.aliyuncs.com"),
		"rus-west-1-pop":              dara.String("agency.aliyuncs.com"),
		"us-east-1":                   dara.String("agency.aliyuncs.com"),
		"us-west-1":                   dara.String("agency.aliyuncs.com"),
	}
	_err = client.CheckConfig(config)
	if _err != nil {
		return _err
	}
	client.Endpoint, _err = client.GetEndpoint(dara.String("agency"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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
// Creates a customer note.
//
// @param request - CustomerNoteCreateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CustomerNoteCreateResponse
func (client *Client) CustomerNoteCreateWithOptions(request *CustomerNoteCreateRequest, runtime *dara.RuntimeOptions) (_result *CustomerNoteCreateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ContactInformation) {
		body["ContactInformation"] = request.ContactInformation
	}

	if !dara.IsNil(request.ContactName) {
		body["ContactName"] = request.ContactName
	}

	if !dara.IsNil(request.CustomerName) {
		body["CustomerName"] = request.CustomerName
	}

	if !dara.IsNil(request.CustomerUid) {
		body["CustomerUid"] = request.CustomerUid
	}

	if !dara.IsNil(request.NoteContent) {
		body["NoteContent"] = request.NoteContent
	}

	if !dara.IsNil(request.TouchDate) {
		body["TouchDate"] = request.TouchDate
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CustomerNoteCreate"),
		Version:     dara.String("2025-02-27"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CustomerNoteCreateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a customer note.
//
// @param request - CustomerNoteCreateRequest
//
// @return CustomerNoteCreateResponse
func (client *Client) CustomerNoteCreate(request *CustomerNoteCreateRequest) (_result *CustomerNoteCreateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CustomerNoteCreateResponse{}
	_body, _err := client.CustomerNoteCreateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates a customer note.
//
// @param request - CustomerNoteEditRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CustomerNoteEditResponse
func (client *Client) CustomerNoteEditWithOptions(request *CustomerNoteEditRequest, runtime *dara.RuntimeOptions) (_result *CustomerNoteEditResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ContactInformation) {
		body["ContactInformation"] = request.ContactInformation
	}

	if !dara.IsNil(request.ContactName) {
		body["ContactName"] = request.ContactName
	}

	if !dara.IsNil(request.NoteContent) {
		body["NoteContent"] = request.NoteContent
	}

	if !dara.IsNil(request.NoteId) {
		body["NoteId"] = request.NoteId
	}

	if !dara.IsNil(request.TouchDate) {
		body["TouchDate"] = request.TouchDate
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CustomerNoteEdit"),
		Version:     dara.String("2025-02-27"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CustomerNoteEditResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a customer note.
//
// @param request - CustomerNoteEditRequest
//
// @return CustomerNoteEditResponse
func (client *Client) CustomerNoteEdit(request *CustomerNoteEditRequest) (_result *CustomerNoteEditResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CustomerNoteEditResponse{}
	_body, _err := client.CustomerNoteEditWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of customer notes by using paging.
//
// @param request - CustomerNoteListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CustomerNoteListResponse
func (client *Client) CustomerNoteListWithOptions(request *CustomerNoteListRequest, runtime *dara.RuntimeOptions) (_result *CustomerNoteListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.CustomerUid) {
		body["CustomerUid"] = request.CustomerUid
	}

	if !dara.IsNil(request.PageNum) {
		body["PageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CustomerNoteList"),
		Version:     dara.String("2025-02-27"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CustomerNoteListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of customer notes by using paging.
//
// @param request - CustomerNoteListRequest
//
// @return CustomerNoteListResponse
func (client *Client) CustomerNoteList(request *CustomerNoteListRequest) (_result *CustomerNoteListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CustomerNoteListResponse{}
	_body, _err := client.CustomerNoteListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of a customer note.
//
// @param request - CustomerNoteListDetailRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CustomerNoteListDetailResponse
func (client *Client) CustomerNoteListDetailWithOptions(request *CustomerNoteListDetailRequest, runtime *dara.RuntimeOptions) (_result *CustomerNoteListDetailResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.NoteId) {
		body["NoteId"] = request.NoteId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CustomerNoteListDetail"),
		Version:     dara.String("2025-02-27"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CustomerNoteListDetailResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a customer note.
//
// @param request - CustomerNoteListDetailRequest
//
// @return CustomerNoteListDetailResponse
func (client *Client) CustomerNoteListDetail(request *CustomerNoteListDetailRequest) (_result *CustomerNoteListDetailResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CustomerNoteListDetailResponse{}
	_body, _err := client.CustomerNoteListDetailWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the bill export file for a specific billing cycle of a domestic partner and pushes the file to the OSS bucket specified by the partner.
//
// Description:
//
// 1. You must call this operation by using an Alibaba Cloud account (Alibaba Cloud UID).
//
// 2. The caller must be a valid ecosystem distribution partner.
//
// 3. If you call this operation multiple times for the same billing cycle within the minimum interval (8 hours by default), the system returns the previously generated file and does not export it again.
//
// 4. If a generated file is matched for a historical billing cycle (3 months by default), the system reuses the file and does not export it again.
//
// 5. Billing cycle range: Only billing cycles within a specific number of recent months (12 months by default) are supported.
//
// @param request - GetBillDetailFileListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetBillDetailFileListResponse
func (client *Client) GetBillDetailFileListWithOptions(request *GetBillDetailFileListRequest, runtime *dara.RuntimeOptions) (_result *GetBillDetailFileListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BillMonth) {
		query["BillMonth"] = request.BillMonth
	}

	if !dara.IsNil(request.OssAccessKeyId) {
		query["OssAccessKeyId"] = request.OssAccessKeyId
	}

	if !dara.IsNil(request.OssAccessKeySecret) {
		query["OssAccessKeySecret"] = request.OssAccessKeySecret
	}

	if !dara.IsNil(request.OssBucketName) {
		query["OssBucketName"] = request.OssBucketName
	}

	if !dara.IsNil(request.OssEndpoint) {
		query["OssEndpoint"] = request.OssEndpoint
	}

	if !dara.IsNil(request.OssRegion) {
		query["OssRegion"] = request.OssRegion
	}

	if !dara.IsNil(request.OssSecurityToken) {
		query["OssSecurityToken"] = request.OssSecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetBillDetailFileList"),
		Version:     dara.String("2025-02-27"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetBillDetailFileListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the bill export file for a specific billing cycle of a domestic partner and pushes the file to the OSS bucket specified by the partner.
//
// Description:
//
// 1. You must call this operation by using an Alibaba Cloud account (Alibaba Cloud UID).
//
// 2. The caller must be a valid ecosystem distribution partner.
//
// 3. If you call this operation multiple times for the same billing cycle within the minimum interval (8 hours by default), the system returns the previously generated file and does not export it again.
//
// 4. If a generated file is matched for a historical billing cycle (3 months by default), the system reuses the file and does not export it again.
//
// 5. Billing cycle range: Only billing cycles within a specific number of recent months (12 months by default) are supported.
//
// @param request - GetBillDetailFileListRequest
//
// @return GetBillDetailFileListResponse
func (client *Client) GetBillDetailFileList(request *GetBillDetailFileListRequest) (_result *GetBillDetailFileListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetBillDetailFileListResponse{}
	_body, _err := client.GetBillDetailFileListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the commission details of a partner.
//
// @param request - GetCommissionDetailFileListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetCommissionDetailFileListResponse
func (client *Client) GetCommissionDetailFileListWithOptions(request *GetCommissionDetailFileListRequest, runtime *dara.RuntimeOptions) (_result *GetCommissionDetailFileListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BillMonth) {
		query["BillMonth"] = request.BillMonth
	}

	if !dara.IsNil(request.OssAccessKeyId) {
		query["OssAccessKeyId"] = request.OssAccessKeyId
	}

	if !dara.IsNil(request.OssAccessKeySecret) {
		query["OssAccessKeySecret"] = request.OssAccessKeySecret
	}

	if !dara.IsNil(request.OssBucketName) {
		query["OssBucketName"] = request.OssBucketName
	}

	if !dara.IsNil(request.OssEndpoint) {
		query["OssEndpoint"] = request.OssEndpoint
	}

	if !dara.IsNil(request.OssRegion) {
		query["OssRegion"] = request.OssRegion
	}

	if !dara.IsNil(request.OssSecurityToken) {
		query["OssSecurityToken"] = request.OssSecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetCommissionDetailFileList"),
		Version:     dara.String("2025-02-27"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetCommissionDetailFileListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the commission details of a partner.
//
// @param request - GetCommissionDetailFileListRequest
//
// @return GetCommissionDetailFileListResponse
func (client *Client) GetCommissionDetailFileList(request *GetCommissionDetailFileListRequest) (_result *GetCommissionDetailFileListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetCommissionDetailFileListResponse{}
	_body, _err := client.GetCommissionDetailFileListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the basic details of a customer (basic information block).
//
// @param request - GetCustomerBasicDetailRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetCustomerBasicDetailResponse
func (client *Client) GetCustomerBasicDetailWithOptions(request *GetCustomerBasicDetailRequest, runtime *dara.RuntimeOptions) (_result *GetCustomerBasicDetailResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BusinessRelationType) {
		query["BusinessRelationType"] = request.BusinessRelationType
	}

	if !dara.IsNil(request.CustomerPk) {
		query["CustomerPk"] = request.CustomerPk
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetCustomerBasicDetail"),
		Version:     dara.String("2025-02-27"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetCustomerBasicDetailResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the basic details of a customer (basic information block).
//
// @param request - GetCustomerBasicDetailRequest
//
// @return GetCustomerBasicDetailResponse
func (client *Client) GetCustomerBasicDetail(request *GetCustomerBasicDetailRequest) (_result *GetCustomerBasicDetailResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetCustomerBasicDetailResponse{}
	_body, _err := client.GetCustomerBasicDetailWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the customer invitations for a registration record.
//
// @param request - GetCustomerInvitationListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetCustomerInvitationListResponse
func (client *Client) GetCustomerInvitationListWithOptions(request *GetCustomerInvitationListRequest, runtime *dara.RuntimeOptions) (_result *GetCustomerInvitationListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RecordId) {
		query["RecordId"] = request.RecordId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetCustomerInvitationList"),
		Version:     dara.String("2025-02-27"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetCustomerInvitationListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the customer invitations for a registration record.
//
// @param request - GetCustomerInvitationListRequest
//
// @return GetCustomerInvitationListResponse
func (client *Client) GetCustomerInvitationList(request *GetCustomerInvitationListRequest) (_result *GetCustomerInvitationListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetCustomerInvitationListResponse{}
	_body, _err := client.GetCustomerInvitationListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a paging query to retrieve the customers associated with a partner.
//
// @param tmpReq - GetCustomerListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetCustomerListResponse
func (client *Client) GetCustomerListWithOptions(tmpReq *GetCustomerListRequest, runtime *dara.RuntimeOptions) (_result *GetCustomerListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetCustomerListShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.GlobalConsumptionTag) {
		request.GlobalConsumptionTagShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.GlobalConsumptionTag, dara.String("GlobalConsumptionTag"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.MaasConsumptionTag) {
		request.MaasConsumptionTagShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.MaasConsumptionTag, dara.String("MaasConsumptionTag"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.BusinessRelationType) {
		query["BusinessRelationType"] = request.BusinessRelationType
	}

	if !dara.IsNil(request.CashBalanceMax) {
		query["CashBalanceMax"] = request.CashBalanceMax
	}

	if !dara.IsNil(request.CashBalanceMin) {
		query["CashBalanceMin"] = request.CashBalanceMin
	}

	if !dara.IsNil(request.CustomerAccount) {
		query["CustomerAccount"] = request.CustomerAccount
	}

	if !dara.IsNil(request.CustomerClassification) {
		query["CustomerClassification"] = request.CustomerClassification
	}

	if !dara.IsNil(request.CustomerPk) {
		query["CustomerPk"] = request.CustomerPk
	}

	if !dara.IsNil(request.CustomerRebateType) {
		query["CustomerRebateType"] = request.CustomerRebateType
	}

	if !dara.IsNil(request.GlobalConsumptionTagShrink) {
		query["GlobalConsumptionTag"] = request.GlobalConsumptionTagShrink
	}

	if !dara.IsNil(request.IsNewCustomer) {
		query["IsNewCustomer"] = request.IsNewCustomer
	}

	if !dara.IsNil(request.MaasConsumptionTagShrink) {
		query["MaasConsumptionTag"] = request.MaasConsumptionTagShrink
	}

	if !dara.IsNil(request.MaasLibraryType) {
		query["MaasLibraryType"] = request.MaasLibraryType
	}

	if !dara.IsNil(request.PageNum) {
		query["PageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.PaymentNotificationStatus) {
		query["PaymentNotificationStatus"] = request.PaymentNotificationStatus
	}

	if !dara.IsNil(request.PendingInvoiceAmountMax) {
		query["PendingInvoiceAmountMax"] = request.PendingInvoiceAmountMax
	}

	if !dara.IsNil(request.PendingInvoiceAmountMin) {
		query["PendingInvoiceAmountMin"] = request.PendingInvoiceAmountMin
	}

	if !dara.IsNil(request.PlanReleaseDateEnd) {
		query["PlanReleaseDateEnd"] = request.PlanReleaseDateEnd
	}

	if !dara.IsNil(request.PlanReleaseDateStart) {
		query["PlanReleaseDateStart"] = request.PlanReleaseDateStart
	}

	if !dara.IsNil(request.PlanReleaseReason) {
		query["PlanReleaseReason"] = request.PlanReleaseReason
	}

	if !dara.IsNil(request.RealName) {
		query["RealName"] = request.RealName
	}

	if !dara.IsNil(request.ReportType) {
		query["ReportType"] = request.ReportType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetCustomerList"),
		Version:     dara.String("2025-02-27"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetCustomerListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paging query to retrieve the customers associated with a partner.
//
// @param request - GetCustomerListRequest
//
// @return GetCustomerListResponse
func (client *Client) GetCustomerList(request *GetCustomerListRequest) (_result *GetCustomerListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetCustomerListResponse{}
	_body, _err := client.GetCustomerListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries partner customer acquisition orders.
//
// @param tmpReq - GetCustomerOrderListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetCustomerOrderListResponse
func (client *Client) GetCustomerOrderListWithOptions(tmpReq *GetCustomerOrderListRequest, runtime *dara.RuntimeOptions) (_result *GetCustomerOrderListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetCustomerOrderListShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.OrderTypeList) {
		request.OrderTypeListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.OrderTypeList, dara.String("OrderTypeList"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CustomerAccount) {
		query["CustomerAccount"] = request.CustomerAccount
	}

	if !dara.IsNil(request.CustomerUid) {
		query["CustomerUid"] = request.CustomerUid
	}

	if !dara.IsNil(request.OrderCreateAfter) {
		query["OrderCreateAfter"] = request.OrderCreateAfter
	}

	if !dara.IsNil(request.OrderCreateBefore) {
		query["OrderCreateBefore"] = request.OrderCreateBefore
	}

	if !dara.IsNil(request.OrderId) {
		query["OrderId"] = request.OrderId
	}

	if !dara.IsNil(request.OrderPayAfter) {
		query["OrderPayAfter"] = request.OrderPayAfter
	}

	if !dara.IsNil(request.OrderPayBefore) {
		query["OrderPayBefore"] = request.OrderPayBefore
	}

	if !dara.IsNil(request.OrderStatus) {
		query["OrderStatus"] = request.OrderStatus
	}

	if !dara.IsNil(request.OrderTypeListShrink) {
		query["OrderTypeList"] = request.OrderTypeListShrink
	}

	if !dara.IsNil(request.PageNo) {
		query["PageNo"] = request.PageNo
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.PayAmountAfter) {
		query["PayAmountAfter"] = request.PayAmountAfter
	}

	if !dara.IsNil(request.PayAmountBefore) {
		query["PayAmountBefore"] = request.PayAmountBefore
	}

	if !dara.IsNil(request.PayType) {
		query["PayType"] = request.PayType
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.ProductName) {
		query["ProductName"] = request.ProductName
	}

	if !dara.IsNil(request.ProjectId) {
		query["ProjectId"] = request.ProjectId
	}

	if !dara.IsNil(request.RamAccountForCustomerManager) {
		query["RamAccountForCustomerManager"] = request.RamAccountForCustomerManager
	}

	if !dara.IsNil(request.RebateType) {
		query["RebateType"] = request.RebateType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetCustomerOrderList"),
		Version:     dara.String("2025-02-27"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetCustomerOrderListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries partner customer acquisition orders.
//
// @param request - GetCustomerOrderListRequest
//
// @return GetCustomerOrderListResponse
func (client *Client) GetCustomerOrderList(request *GetCustomerOrderListRequest) (_result *GetCustomerOrderListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetCustomerOrderListResponse{}
	_body, _err := client.GetCustomerOrderListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a list of customer registration records by using paging.
//
// @param request - GetCustomerReportListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetCustomerReportListResponse
func (client *Client) GetCustomerReportListWithOptions(request *GetCustomerReportListRequest, runtime *dara.RuntimeOptions) (_result *GetCustomerReportListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplyType) {
		query["ApplyType"] = request.ApplyType
	}

	if !dara.IsNil(request.BusinessRelationType) {
		query["BusinessRelationType"] = request.BusinessRelationType
	}

	if !dara.IsNil(request.CustomerAccount) {
		query["CustomerAccount"] = request.CustomerAccount
	}

	if !dara.IsNil(request.CustomerPk) {
		query["CustomerPk"] = request.CustomerPk
	}

	if !dara.IsNil(request.PageNum) {
		query["PageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ReportInvalidTimeEnd) {
		query["ReportInvalidTimeEnd"] = request.ReportInvalidTimeEnd
	}

	if !dara.IsNil(request.ReportInvalidTimeStart) {
		query["ReportInvalidTimeStart"] = request.ReportInvalidTimeStart
	}

	if !dara.IsNil(request.ReportName) {
		query["ReportName"] = request.ReportName
	}

	if !dara.IsNil(request.ReportStatus) {
		query["ReportStatus"] = request.ReportStatus
	}

	if !dara.IsNil(request.ReportTimeEnd) {
		query["ReportTimeEnd"] = request.ReportTimeEnd
	}

	if !dara.IsNil(request.ReportTimeStart) {
		query["ReportTimeStart"] = request.ReportTimeStart
	}

	if !dara.IsNil(request.SceneType) {
		query["SceneType"] = request.SceneType
	}

	if !dara.IsNil(request.SubmittedByAccount) {
		query["SubmittedByAccount"] = request.SubmittedByAccount
	}

	if !dara.IsNil(request.SubmittedByName) {
		query["SubmittedByName"] = request.SubmittedByName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetCustomerReportList"),
		Version:     dara.String("2025-02-27"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetCustomerReportListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of customer registration records by using paging.
//
// @param request - GetCustomerReportListRequest
//
// @return GetCustomerReportListResponse
func (client *Client) GetCustomerReportList(request *GetCustomerReportListRequest) (_result *GetCustomerReportListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetCustomerReportListResponse{}
	_body, _err := client.GetCustomerReportListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Downloads the commission details of international partners.
//
// Description:
//
// Ensure that the current caller account is a T1 distribution partner.
//
// <notice>Available only on the international site.</notice>
//
// @param request - GetIntlCommissionDetailFileListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetIntlCommissionDetailFileListResponse
func (client *Client) GetIntlCommissionDetailFileListWithOptions(request *GetIntlCommissionDetailFileListRequest, runtime *dara.RuntimeOptions) (_result *GetIntlCommissionDetailFileListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BillMonth) {
		query["BillMonth"] = request.BillMonth
	}

	if !dara.IsNil(request.OssAccessKeyId) {
		query["OssAccessKeyId"] = request.OssAccessKeyId
	}

	if !dara.IsNil(request.OssAccessKeySecret) {
		query["OssAccessKeySecret"] = request.OssAccessKeySecret
	}

	if !dara.IsNil(request.OssBucketName) {
		query["OssBucketName"] = request.OssBucketName
	}

	if !dara.IsNil(request.OssEndpoint) {
		query["OssEndpoint"] = request.OssEndpoint
	}

	if !dara.IsNil(request.OssRegion) {
		query["OssRegion"] = request.OssRegion
	}

	if !dara.IsNil(request.OssSecurityToken) {
		query["OssSecurityToken"] = request.OssSecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetIntlCommissionDetailFileList"),
		Version:     dara.String("2025-02-27"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetIntlCommissionDetailFileListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Downloads the commission details of international partners.
//
// Description:
//
// Ensure that the current caller account is a T1 distribution partner.
//
// <notice>Available only on the international site.</notice>
//
// @param request - GetIntlCommissionDetailFileListRequest
//
// @return GetIntlCommissionDetailFileListResponse
func (client *Client) GetIntlCommissionDetailFileList(request *GetIntlCommissionDetailFileListRequest) (_result *GetIntlCommissionDetailFileListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetIntlCommissionDetailFileListResponse{}
	_body, _err := client.GetIntlCommissionDetailFileListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a paging query to retrieve the list of released customers for a partner.
//
// @param request - GetReleasedCustomerListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetReleasedCustomerListResponse
func (client *Client) GetReleasedCustomerListWithOptions(request *GetReleasedCustomerListRequest, runtime *dara.RuntimeOptions) (_result *GetReleasedCustomerListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ActualReleaseDateEnd) {
		query["ActualReleaseDateEnd"] = request.ActualReleaseDateEnd
	}

	if !dara.IsNil(request.ActualReleaseDateStart) {
		query["ActualReleaseDateStart"] = request.ActualReleaseDateStart
	}

	if !dara.IsNil(request.ActualReleaseReason) {
		query["ActualReleaseReason"] = request.ActualReleaseReason
	}

	if !dara.IsNil(request.BusinessRelationType) {
		query["BusinessRelationType"] = request.BusinessRelationType
	}

	if !dara.IsNil(request.CashBalanceMax) {
		query["CashBalanceMax"] = request.CashBalanceMax
	}

	if !dara.IsNil(request.CashBalanceMin) {
		query["CashBalanceMin"] = request.CashBalanceMin
	}

	if !dara.IsNil(request.CustomerAccount) {
		query["CustomerAccount"] = request.CustomerAccount
	}

	if !dara.IsNil(request.CustomerClassification) {
		query["CustomerClassification"] = request.CustomerClassification
	}

	if !dara.IsNil(request.CustomerPk) {
		query["CustomerPk"] = request.CustomerPk
	}

	if !dara.IsNil(request.CustomerRebateType) {
		query["CustomerRebateType"] = request.CustomerRebateType
	}

	if !dara.IsNil(request.PageNum) {
		query["PageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.PaymentNotificationStatus) {
		query["PaymentNotificationStatus"] = request.PaymentNotificationStatus
	}

	if !dara.IsNil(request.PendingInvoiceAmountMax) {
		query["PendingInvoiceAmountMax"] = request.PendingInvoiceAmountMax
	}

	if !dara.IsNil(request.PendingInvoiceAmountMin) {
		query["PendingInvoiceAmountMin"] = request.PendingInvoiceAmountMin
	}

	if !dara.IsNil(request.RealName) {
		query["RealName"] = request.RealName
	}

	if !dara.IsNil(request.ReportType) {
		query["ReportType"] = request.ReportType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetReleasedCustomerList"),
		Version:     dara.String("2025-02-27"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetReleasedCustomerListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paging query to retrieve the list of released customers for a partner.
//
// @param request - GetReleasedCustomerListRequest
//
// @return GetReleasedCustomerListResponse
func (client *Client) GetReleasedCustomerList(request *GetReleasedCustomerListRequest) (_result *GetReleasedCustomerListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetReleasedCustomerListResponse{}
	_body, _err := client.GetReleasedCustomerListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the partner renewal rate.
//
// @param request - GetRenewalRateListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetRenewalRateListResponse
func (client *Client) GetRenewalRateListWithOptions(request *GetRenewalRateListRequest, runtime *dara.RuntimeOptions) (_result *GetRenewalRateListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FiscalYearAndQuarter) {
		query["FiscalYearAndQuarter"] = request.FiscalYearAndQuarter
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetRenewalRateList"),
		Version:     dara.String("2025-02-27"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetRenewalRateListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the partner renewal rate.
//
// @param request - GetRenewalRateListRequest
//
// @return GetRenewalRateListResponse
func (client *Client) GetRenewalRateList(request *GetRenewalRateListRequest) (_result *GetRenewalRateListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetRenewalRateListResponse{}
	_body, _err := client.GetRenewalRateListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of secondary distributors.
//
// @param request - GetSubPartnerListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSubPartnerListResponse
func (client *Client) GetSubPartnerListWithOptions(request *GetSubPartnerListRequest, runtime *dara.RuntimeOptions) (_result *GetSubPartnerListResponse, _err error) {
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

	if !dara.IsNil(request.SubPartnerCompanyName) {
		query["SubPartnerCompanyName"] = request.SubPartnerCompanyName
	}

	if !dara.IsNil(request.SubPartnerPid) {
		query["SubPartnerPid"] = request.SubPartnerPid
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSubPartnerList"),
		Version:     dara.String("2025-02-27"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSubPartnerListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of secondary distributors.
//
// @param request - GetSubPartnerListRequest
//
// @return GetSubPartnerListResponse
func (client *Client) GetSubPartnerList(request *GetSubPartnerListRequest) (_result *GetSubPartnerListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetSubPartnerListResponse{}
	_body, _err := client.GetSubPartnerListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries channel expansion orders.
//
// @param tmpReq - GetSubPartnerOrderListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSubPartnerOrderListResponse
func (client *Client) GetSubPartnerOrderListWithOptions(tmpReq *GetSubPartnerOrderListRequest, runtime *dara.RuntimeOptions) (_result *GetSubPartnerOrderListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetSubPartnerOrderListShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.OrderTypeList) {
		request.OrderTypeListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.OrderTypeList, dara.String("OrderTypeList"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.OrderCreateAfter) {
		query["OrderCreateAfter"] = request.OrderCreateAfter
	}

	if !dara.IsNil(request.OrderCreateBefore) {
		query["OrderCreateBefore"] = request.OrderCreateBefore
	}

	if !dara.IsNil(request.OrderId) {
		query["OrderId"] = request.OrderId
	}

	if !dara.IsNil(request.OrderPayAfter) {
		query["OrderPayAfter"] = request.OrderPayAfter
	}

	if !dara.IsNil(request.OrderPayBefore) {
		query["OrderPayBefore"] = request.OrderPayBefore
	}

	if !dara.IsNil(request.OrderStatus) {
		query["OrderStatus"] = request.OrderStatus
	}

	if !dara.IsNil(request.OrderTypeListShrink) {
		query["OrderTypeList"] = request.OrderTypeListShrink
	}

	if !dara.IsNil(request.PageNo) {
		query["PageNo"] = request.PageNo
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.PayAmountAfter) {
		query["PayAmountAfter"] = request.PayAmountAfter
	}

	if !dara.IsNil(request.PayAmountBefore) {
		query["PayAmountBefore"] = request.PayAmountBefore
	}

	if !dara.IsNil(request.PayType) {
		query["PayType"] = request.PayType
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.ProductName) {
		query["ProductName"] = request.ProductName
	}

	if !dara.IsNil(request.ProjectId) {
		query["ProjectId"] = request.ProjectId
	}

	if !dara.IsNil(request.SubPartnerName) {
		query["SubPartnerName"] = request.SubPartnerName
	}

	if !dara.IsNil(request.SubPartnerUid) {
		query["SubPartnerUid"] = request.SubPartnerUid
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSubPartnerOrderList"),
		Version:     dara.String("2025-02-27"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSubPartnerOrderListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries channel expansion orders.
//
// @param request - GetSubPartnerOrderListRequest
//
// @return GetSubPartnerOrderListResponse
func (client *Client) GetSubPartnerOrderList(request *GetSubPartnerOrderListRequest) (_result *GetSubPartnerOrderListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetSubPartnerOrderListResponse{}
	_body, _err := client.GetSubPartnerOrderListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of an intelligence group by group ID. The group ID is grouped by customer UID and can be queried from the intelligence list API.
//
// @param request - IntelligenceDetailRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return IntelligenceDetailResponse
func (client *Client) IntelligenceDetailWithOptions(request *IntelligenceDetailRequest, runtime *dara.RuntimeOptions) (_result *IntelligenceDetailResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.GroupId) {
		body["GroupId"] = request.GroupId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("IntelligenceDetail"),
		Version:     dara.String("2025-02-27"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &IntelligenceDetailResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of an intelligence group by group ID. The group ID is grouped by customer UID and can be queried from the intelligence list API.
//
// @param request - IntelligenceDetailRequest
//
// @return IntelligenceDetailResponse
func (client *Client) IntelligenceDetail(request *IntelligenceDetailRequest) (_result *IntelligenceDetailResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &IntelligenceDetailResponse{}
	_body, _err := client.IntelligenceDetailWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits batch feedback for intelligence groups.
//
// @param request - IntelligenceFeedbackRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return IntelligenceFeedbackResponse
func (client *Client) IntelligenceFeedbackWithOptions(request *IntelligenceFeedbackRequest, runtime *dara.RuntimeOptions) (_result *IntelligenceFeedbackResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.FeedbackInfo) {
		body["FeedbackInfo"] = request.FeedbackInfo
	}

	if !dara.IsNil(request.FeedbackJson) {
		body["FeedbackJson"] = request.FeedbackJson
	}

	if !dara.IsNil(request.GroupId) {
		body["GroupId"] = request.GroupId
	}

	if !dara.IsNil(request.OpportunityId) {
		body["OpportunityId"] = request.OpportunityId
	}

	if !dara.IsNil(request.OpportunityName) {
		body["OpportunityName"] = request.OpportunityName
	}

	if !dara.IsNil(request.TargetStatus) {
		body["TargetStatus"] = request.TargetStatus
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("IntelligenceFeedback"),
		Version:     dara.String("2025-02-27"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &IntelligenceFeedbackResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits batch feedback for intelligence groups.
//
// @param request - IntelligenceFeedbackRequest
//
// @return IntelligenceFeedbackResponse
func (client *Client) IntelligenceFeedback(request *IntelligenceFeedbackRequest) (_result *IntelligenceFeedbackResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &IntelligenceFeedbackResponse{}
	_body, _err := client.IntelligenceFeedbackWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the intelligence records grouped by customer.
//
// @param tmpReq - IntelligenceListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return IntelligenceListResponse
func (client *Client) IntelligenceListWithOptions(tmpReq *IntelligenceListRequest, runtime *dara.RuntimeOptions) (_result *IntelligenceListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &IntelligenceListShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.IntelligenceStatusList) {
		request.IntelligenceStatusListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.IntelligenceStatusList, dara.String("IntelligenceStatusList"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AccountName) {
		body["AccountName"] = request.AccountName
	}

	if !dara.IsNil(request.BusinessRelationType) {
		body["BusinessRelationType"] = request.BusinessRelationType
	}

	if !dara.IsNil(request.CustomerName) {
		body["CustomerName"] = request.CustomerName
	}

	if !dara.IsNil(request.EmployeeAccountName) {
		body["EmployeeAccountName"] = request.EmployeeAccountName
	}

	if !dara.IsNil(request.FollowDaysMax) {
		body["FollowDaysMax"] = request.FollowDaysMax
	}

	if !dara.IsNil(request.FollowDaysMin) {
		body["FollowDaysMin"] = request.FollowDaysMin
	}

	if !dara.IsNil(request.GmtCreateEnd) {
		body["GmtCreateEnd"] = request.GmtCreateEnd
	}

	if !dara.IsNil(request.GmtCreateStart) {
		body["GmtCreateStart"] = request.GmtCreateStart
	}

	if !dara.IsNil(request.IntelligenceName) {
		body["IntelligenceName"] = request.IntelligenceName
	}

	if !dara.IsNil(request.IntelligenceStatusListShrink) {
		body["IntelligenceStatusList"] = request.IntelligenceStatusListShrink
	}

	if !dara.IsNil(request.OrderDirection) {
		body["OrderDirection"] = request.OrderDirection
	}

	if !dara.IsNil(request.OrderField) {
		body["OrderField"] = request.OrderField
	}

	if !dara.IsNil(request.PageNo) {
		body["PageNo"] = request.PageNo
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("IntelligenceList"),
		Version:     dara.String("2025-02-27"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &IntelligenceListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the intelligence records grouped by customer.
//
// @param request - IntelligenceListRequest
//
// @return IntelligenceListResponse
func (client *Client) IntelligenceList(request *IntelligenceListRequest) (_result *IntelligenceListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &IntelligenceListResponse{}
	_body, _err := client.IntelligenceListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the processing records of a lead group by group ID. The records are sorted in descending order of feedback time.
//
// @param request - IntelligenceProcessRecordsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return IntelligenceProcessRecordsResponse
func (client *Client) IntelligenceProcessRecordsWithOptions(request *IntelligenceProcessRecordsRequest, runtime *dara.RuntimeOptions) (_result *IntelligenceProcessRecordsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.GroupId) {
		body["GroupId"] = request.GroupId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("IntelligenceProcessRecords"),
		Version:     dara.String("2025-02-27"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &IntelligenceProcessRecordsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the processing records of a lead group by group ID. The records are sorted in descending order of feedback time.
//
// @param request - IntelligenceProcessRecordsRequest
//
// @return IntelligenceProcessRecordsResponse
func (client *Client) IntelligenceProcessRecords(request *IntelligenceProcessRecordsRequest) (_result *IntelligenceProcessRecordsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &IntelligenceProcessRecordsResponse{}
	_body, _err := client.IntelligenceProcessRecordsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of a lead based on the lead ID.
//
// @param request - LeadsDetailRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return LeadsDetailResponse
func (client *Client) LeadsDetailWithOptions(request *LeadsDetailRequest, runtime *dara.RuntimeOptions) (_result *LeadsDetailResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.LeadsId) {
		body["LeadsId"] = request.LeadsId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("LeadsDetail"),
		Version:     dara.String("2025-02-27"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &LeadsDetailResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a lead based on the lead ID.
//
// @param request - LeadsDetailRequest
//
// @return LeadsDetailResponse
func (client *Client) LeadsDetail(request *LeadsDetailRequest) (_result *LeadsDetailResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &LeadsDetailResponse{}
	_body, _err := client.LeadsDetailWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the leads list with pagination. A master account can query all leads under the partner, while an employee account can only query leads assigned to that employee.
//
// @param request - LeadsListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return LeadsListResponse
func (client *Client) LeadsListWithOptions(request *LeadsListRequest, runtime *dara.RuntimeOptions) (_result *LeadsListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.AssignedEmpId) {
		body["AssignedEmpId"] = request.AssignedEmpId
	}

	if !dara.IsNil(request.BusinessRelationType) {
		body["BusinessRelationType"] = request.BusinessRelationType
	}

	if !dara.IsNil(request.CustomerName) {
		body["CustomerName"] = request.CustomerName
	}

	if !dara.IsNil(request.GmtCreateEnd) {
		body["GmtCreateEnd"] = request.GmtCreateEnd
	}

	if !dara.IsNil(request.GmtCreateStart) {
		body["GmtCreateStart"] = request.GmtCreateStart
	}

	if !dara.IsNil(request.GmtProtectionEndEnd) {
		body["GmtProtectionEndEnd"] = request.GmtProtectionEndEnd
	}

	if !dara.IsNil(request.GmtProtectionEndStart) {
		body["GmtProtectionEndStart"] = request.GmtProtectionEndStart
	}

	if !dara.IsNil(request.LeadsName) {
		body["LeadsName"] = request.LeadsName
	}

	if !dara.IsNil(request.LeadsStatus) {
		body["LeadsStatus"] = request.LeadsStatus
	}

	if !dara.IsNil(request.LeadsTag) {
		body["LeadsTag"] = request.LeadsTag
	}

	if !dara.IsNil(request.OrderDirection) {
		body["OrderDirection"] = request.OrderDirection
	}

	if !dara.IsNil(request.OrderField) {
		body["OrderField"] = request.OrderField
	}

	if !dara.IsNil(request.PageNo) {
		body["PageNo"] = request.PageNo
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("LeadsList"),
		Version:     dara.String("2025-02-27"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &LeadsListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the leads list with pagination. A master account can query all leads under the partner, while an employee account can only query leads assigned to that employee.
//
// @param request - LeadsListRequest
//
// @return LeadsListResponse
func (client *Client) LeadsList(request *LeadsListRequest) (_result *LeadsListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &LeadsListResponse{}
	_body, _err := client.LeadsListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the feedback records for a lead by lead ID, sorted in descending order by time.
//
// @param request - LeadsProcessRecordsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return LeadsProcessRecordsResponse
func (client *Client) LeadsProcessRecordsWithOptions(request *LeadsProcessRecordsRequest, runtime *dara.RuntimeOptions) (_result *LeadsProcessRecordsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.LeadsId) {
		body["LeadsId"] = request.LeadsId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("LeadsProcessRecords"),
		Version:     dara.String("2025-02-27"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &LeadsProcessRecordsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the feedback records for a lead by lead ID, sorted in descending order by time.
//
// @param request - LeadsProcessRecordsRequest
//
// @return LeadsProcessRecordsResponse
func (client *Client) LeadsProcessRecords(request *LeadsProcessRecordsRequest) (_result *LeadsProcessRecordsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &LeadsProcessRecordsResponse{}
	_body, _err := client.LeadsProcessRecordsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the registration records of a lead customer based on the lead ID.
//
// @param request - LeadsReportRecordsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return LeadsReportRecordsResponse
func (client *Client) LeadsReportRecordsWithOptions(request *LeadsReportRecordsRequest, runtime *dara.RuntimeOptions) (_result *LeadsReportRecordsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.LeadsId) {
		body["LeadsId"] = request.LeadsId
	}

	if !dara.IsNil(request.PageNo) {
		body["PageNo"] = request.PageNo
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("LeadsReportRecords"),
		Version:     dara.String("2025-02-27"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &LeadsReportRecordsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the registration records of a lead customer based on the lead ID.
//
// @param request - LeadsReportRecordsRequest
//
// @return LeadsReportRecordsResponse
func (client *Client) LeadsReportRecords(request *LeadsReportRecordsRequest) (_result *LeadsReportRecordsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &LeadsReportRecordsResponse{}
	_body, _err := client.LeadsReportRecordsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits lead feedback information.
//
// @param request - LeadsSubmitFeedbackRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return LeadsSubmitFeedbackResponse
func (client *Client) LeadsSubmitFeedbackWithOptions(request *LeadsSubmitFeedbackRequest, runtime *dara.RuntimeOptions) (_result *LeadsSubmitFeedbackResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.FeedbackInfo) {
		body["FeedbackInfo"] = request.FeedbackInfo
	}

	if !dara.IsNil(request.FeedbackJson) {
		body["FeedbackJson"] = request.FeedbackJson
	}

	if !dara.IsNil(request.LeadsId) {
		body["LeadsId"] = request.LeadsId
	}

	if !dara.IsNil(request.LeadsStatus) {
		body["LeadsStatus"] = request.LeadsStatus
	}

	if !dara.IsNil(request.NoIntentionReason) {
		body["NoIntentionReason"] = request.NoIntentionReason
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("LeadsSubmitFeedback"),
		Version:     dara.String("2025-02-27"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &LeadsSubmitFeedbackResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits lead feedback information.
//
// @param request - LeadsSubmitFeedbackRequest
//
// @return LeadsSubmitFeedbackResponse
func (client *Client) LeadsSubmitFeedback(request *LeadsSubmitFeedbackRequest) (_result *LeadsSubmitFeedbackResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &LeadsSubmitFeedbackResponse{}
	_body, _err := client.LeadsSubmitFeedbackWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a paging query on outbound call records and returns information such as call records, call statuses, recording playback URLs, and automatic speech recognition (ASR) transcriptions. Data visibility is controlled based on the caller identity: the primary account can view all partner records, department administrators can view records of their department and sub-departments, and regular employees can view only their own records.
//
// @param request - OutboundQueryRecordListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return OutboundQueryRecordListResponse
func (client *Client) OutboundQueryRecordListWithOptions(request *OutboundQueryRecordListRequest, runtime *dara.RuntimeOptions) (_result *OutboundQueryRecordListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CallStatus) {
		query["CallStatus"] = request.CallStatus
	}

	if !dara.IsNil(request.CallTimeEnd) {
		query["CallTimeEnd"] = request.CallTimeEnd
	}

	if !dara.IsNil(request.CallTimeStart) {
		query["CallTimeStart"] = request.CallTimeStart
	}

	if !dara.IsNil(request.CallerName) {
		query["CallerName"] = request.CallerName
	}

	if !dara.IsNil(request.CustomerName) {
		query["CustomerName"] = request.CustomerName
	}

	if !dara.IsNil(request.Language) {
		query["Language"] = request.Language
	}

	if !dara.IsNil(request.LeadName) {
		query["LeadName"] = request.LeadName
	}

	if !dara.IsNil(request.PageNum) {
		query["PageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.PhoneLast4) {
		query["PhoneLast4"] = request.PhoneLast4
	}

	if !dara.IsNil(request.SortField) {
		query["SortField"] = request.SortField
	}

	if !dara.IsNil(request.SortOrder) {
		query["SortOrder"] = request.SortOrder
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ViewPartnerUid) {
		body["ViewPartnerUid"] = request.ViewPartnerUid
	}

	if !dara.IsNil(request.ViewRamUid) {
		body["ViewRamUid"] = request.ViewRamUid
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("OutboundQueryRecordList"),
		Version:     dara.String("2025-02-27"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &OutboundQueryRecordListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paging query on outbound call records and returns information such as call records, call statuses, recording playback URLs, and automatic speech recognition (ASR) transcriptions. Data visibility is controlled based on the caller identity: the primary account can view all partner records, department administrators can view records of their department and sub-departments, and regular employees can view only their own records.
//
// @param request - OutboundQueryRecordListRequest
//
// @return OutboundQueryRecordListResponse
func (client *Client) OutboundQueryRecordList(request *OutboundQueryRecordListRequest) (_result *OutboundQueryRecordListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &OutboundQueryRecordListResponse{}
	_body, _err := client.OutboundQueryRecordListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of a visit.
//
// @param request - VisitDetailRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return VisitDetailResponse
func (client *Client) VisitDetailWithOptions(request *VisitDetailRequest, runtime *dara.RuntimeOptions) (_result *VisitDetailResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.VisitId) {
		body["VisitId"] = request.VisitId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("VisitDetail"),
		Version:     dara.String("2025-02-27"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &VisitDetailResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a visit.
//
// @param request - VisitDetailRequest
//
// @return VisitDetailResponse
func (client *Client) VisitDetail(request *VisitDetailRequest) (_result *VisitDetailResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &VisitDetailResponse{}
	_body, _err := client.VisitDetailWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a paged query on the visit list with paging support.
//
// @param request - VisitListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return VisitListResponse
func (client *Client) VisitListWithOptions(request *VisitListRequest, runtime *dara.RuntimeOptions) (_result *VisitListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CreatorName) {
		query["CreatorName"] = request.CreatorName
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CustomerName) {
		body["CustomerName"] = request.CustomerName
	}

	if !dara.IsNil(request.CustomerUid) {
		body["CustomerUid"] = request.CustomerUid
	}

	if !dara.IsNil(request.PageNum) {
		body["PageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Status) {
		body["Status"] = request.Status
	}

	if !dara.IsNil(request.VisitBeginDate) {
		body["VisitBeginDate"] = request.VisitBeginDate
	}

	if !dara.IsNil(request.VisitEndDate) {
		body["VisitEndDate"] = request.VisitEndDate
	}

	if !dara.IsNil(request.VisitId) {
		body["VisitId"] = request.VisitId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("VisitList"),
		Version:     dara.String("2025-02-27"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &VisitListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paged query on the visit list with paging support.
//
// @param request - VisitListRequest
//
// @return VisitListResponse
func (client *Client) VisitList(request *VisitListRequest) (_result *VisitListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &VisitListResponse{}
	_body, _err := client.VisitListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}
