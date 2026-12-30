// This file is auto-generated, don't edit it. Thanks.
package client

import (
	gatewayclient "github.com/alibabacloud-go/alibabacloud-gateway-pop/client"
	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	openapiutil "github.com/alibabacloud-go/darabonba-openapi/v2/utils"
	"github.com/alibabacloud-go/tea/dara"
	_uaReflect "reflect"
	_uaDebug "runtime/debug"
	_uaStrings "strings"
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
	_endpointSource := dara.StringValue(client.Endpoint)
	client.ProductId = dara.String("waf-openapi")
	gatewayClient, _err := gatewayclient.NewClient()
	if _err != nil {
		return _err
	}

	client.Spi = gatewayClient
	client.EndpointRule = dara.String("regional")
	client.EndpointMap = map[string]*string{
		"cn-qingdao":            dara.String("wafopenapi.cn-hangzhou.aliyuncs.com"),
		"cn-beijing":            dara.String("wafopenapi.cn-hangzhou.aliyuncs.com"),
		"cn-chengdu":            dara.String("wafopenapi.cn-hangzhou.aliyuncs.com"),
		"cn-zhangjiakou":        dara.String("wafopenapi.cn-hangzhou.aliyuncs.com"),
		"cn-huhehaote":          dara.String("wafopenapi.cn-hangzhou.aliyuncs.com"),
		"cn-hangzhou":           dara.String("wafopenapi.cn-hangzhou.aliyuncs.com"),
		"cn-shanghai":           dara.String("wafopenapi.cn-hangzhou.aliyuncs.com"),
		"cn-shenzhen":           dara.String("wafopenapi.cn-hangzhou.aliyuncs.com"),
		"cn-heyuan":             dara.String("wafopenapi.cn-hangzhou.aliyuncs.com"),
		"cn-wulanchabu":         dara.String("wafopenapi.cn-hangzhou.aliyuncs.com"),
		"cn-hongkong":           dara.String("wafopenapi.ap-southeast-1.aliyuncs.com"),
		"ap-southeast-1":        dara.String("wafopenapi.ap-southeast-1.aliyuncs.com"),
		"ap-southeast-2":        dara.String("wafopenapi.ap-southeast-1.aliyuncs.com"),
		"ap-southeast-3":        dara.String("wafopenapi.ap-southeast-1.aliyuncs.com"),
		"ap-southeast-5":        dara.String("wafopenapi.ap-southeast-1.aliyuncs.com"),
		"eu-west-1":             dara.String("wafopenapi.ap-southeast-1.aliyuncs.com"),
		"us-west-1":             dara.String("wafopenapi.ap-southeast-1.aliyuncs.com"),
		"us-east-1":             dara.String("wafopenapi.ap-southeast-1.aliyuncs.com"),
		"eu-central-1":          dara.String("wafopenapi.ap-southeast-1.aliyuncs.com"),
		"me-east-1":             dara.String("wafopenapi.ap-southeast-1.aliyuncs.com"),
		"ap-south-1":            dara.String("wafopenapi.ap-southeast-1.aliyuncs.com"),
		"cn-shanghai-finance-1": dara.String("wafopenapi.cn-hangzhou.aliyuncs.com"),
		"cn-shenzhen-finance-1": dara.String("wafopenapi.cn-hangzhou.aliyuncs.com"),
		"cn-north-2-gov-1":      dara.String("wafopenapi.cn-hangzhou.aliyuncs.com"),
	}
	_err = client.CheckConfig(config)
	if _err != nil {
		return _err
	}
	client.Endpoint, _err = client.GetEndpoint(dara.String("waf-openapi"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
	if _err != nil {
		return _err
	}

	if client.AttributeMap != nil && client.AttributeMap.Key != nil {
		client.AttributeMap.Key["productVersion"] = dara.String(_darabonbaProductVersion)
		if dara.StringValue(client.Endpoint) == "" {
			client.AttributeMap.Key["endpointSource"] = dara.String("u")
		} else if dara.StringValue(client.Endpoint) != _endpointSource {
			client.AttributeMap.Key["endpointSource"] = dara.String("l")
		} else {
			client.AttributeMap.Key["endpointSource"] = dara.String("p")
		}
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
// Adds addresses to an address book.
//
// @param request - AddAddressRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddAddressResponse
func (client *Client) AddAddressWithOptions(request *AddAddressRequest, runtime *dara.RuntimeOptions) (_result *AddAddressResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AddressList) {
		query["AddressList"] = request.AddressList
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.RuleId) {
		query["RuleId"] = request.RuleId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddAddress"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddAddressResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds addresses to an address book.
//
// @param request - AddAddressRequest
//
// @return AddAddressResponse
func (client *Client) AddAddress(request *AddAddressRequest) (_result *AddAddressResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddAddressResponse{}
	_body, _err := client.AddAddressWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the resource group of a protected object.
//
// @param request - ChangeResourceGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ChangeResourceGroupResponse
func (client *Client) ChangeResourceGroupWithOptions(request *ChangeResourceGroupRequest, runtime *dara.RuntimeOptions) (_result *ChangeResourceGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.NewResourceGroupId) {
		query["NewResourceGroupId"] = request.NewResourceGroupId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceId) {
		query["ResourceId"] = request.ResourceId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ChangeResourceGroup"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ChangeResourceGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the resource group of a protected object.
//
// @param request - ChangeResourceGroupRequest
//
// @return ChangeResourceGroupResponse
func (client *Client) ChangeResourceGroup(request *ChangeResourceGroupRequest) (_result *ChangeResourceGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ChangeResourceGroupResponse{}
	_body, _err := client.ChangeResourceGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Clears all addresses from an address book.
//
// @param request - ClearAddressRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ClearAddressResponse
func (client *Client) ClearAddressWithOptions(request *ClearAddressRequest, runtime *dara.RuntimeOptions) (_result *ClearAddressResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.RuleId) {
		query["RuleId"] = request.RuleId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ClearAddress"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ClearAddressResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Clears all addresses from an address book.
//
// @param request - ClearAddressRequest
//
// @return ClearAddressResponse
func (client *Client) ClearAddress(request *ClearAddressRequest) (_result *ClearAddressResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ClearAddressResponse{}
	_body, _err := client.ClearAddressWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Clears the IP blacklist for a critical event protection scenario.
//
// Description:
//
// Before calling this operation, make sure that the WAF instance supports critical event protection. Critical event protection requires a separate upgrade purchase. Call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the response parameter Details.MajorProtection is true, the instance supports critical event protection. If not, upgrade the instance to enable critical event protection.
//
// @param request - ClearMajorProtectionBlackIpRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ClearMajorProtectionBlackIpResponse
func (client *Client) ClearMajorProtectionBlackIpWithOptions(request *ClearMajorProtectionBlackIpRequest, runtime *dara.RuntimeOptions) (_result *ClearMajorProtectionBlackIpResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.RuleId) {
		query["RuleId"] = request.RuleId
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ClearMajorProtectionBlackIp"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ClearMajorProtectionBlackIpResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Clears the IP blacklist for a critical event protection scenario.
//
// Description:
//
// Before calling this operation, make sure that the WAF instance supports critical event protection. Critical event protection requires a separate upgrade purchase. Call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the response parameter Details.MajorProtection is true, the instance supports critical event protection. If not, upgrade the instance to enable critical event protection.
//
// @param request - ClearMajorProtectionBlackIpRequest
//
// @return ClearMajorProtectionBlackIpResponse
func (client *Client) ClearMajorProtectionBlackIp(request *ClearMajorProtectionBlackIpRequest) (_result *ClearMajorProtectionBlackIpResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ClearMajorProtectionBlackIpResponse{}
	_body, _err := client.ClearMajorProtectionBlackIpWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Copies the current protection template and generates a new protection template.
//
// @param request - CopyDefenseTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CopyDefenseTemplateResponse
func (client *Client) CopyDefenseTemplateWithOptions(request *CopyDefenseTemplateRequest, runtime *dara.RuntimeOptions) (_result *CopyDefenseTemplateResponse, _err error) {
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

	if !dara.IsNil(request.DryRun) {
		query["DryRun"] = request.DryRun
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CopyDefenseTemplate"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CopyDefenseTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Copies the current protection template and generates a new protection template.
//
// @param request - CopyDefenseTemplateRequest
//
// @return CopyDefenseTemplateResponse
func (client *Client) CopyDefenseTemplate(request *CopyDefenseTemplateRequest) (_result *CopyDefenseTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CopyDefenseTemplateResponse{}
	_body, _err := client.CopyDefenseTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an API security data export task.
//
// @param request - CreateApiExportRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateApiExportResponse
func (client *Client) CreateApiExportWithOptions(request *CreateApiExportRequest, runtime *dara.RuntimeOptions) (_result *CreateApiExportResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Param) {
		query["Param"] = request.Param
	}

	if !dara.IsNil(request.Region) {
		query["Region"] = request.Region
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.Type) {
		query["Type"] = request.Type
	}

	if !dara.IsNil(request.ZoneId) {
		query["ZoneId"] = request.ZoneId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateApiExport"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateApiExportResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an API security data export task.
//
// @param request - CreateApiExportRequest
//
// @return CreateApiExportResponse
func (client *Client) CreateApiExport(request *CreateApiExportRequest) (_result *CreateApiExportResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateApiExportResponse{}
	_body, _err := client.CreateApiExportWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Uploads an international certificate for WAF CNAME access.
//
// @param request - CreateCertsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateCertsResponse
func (client *Client) CreateCertsWithOptions(request *CreateCertsRequest, runtime *dara.RuntimeOptions) (_result *CreateCertsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CertContent) {
		query["CertContent"] = request.CertContent
	}

	if !dara.IsNil(request.CertKey) {
		query["CertKey"] = request.CertKey
	}

	if !dara.IsNil(request.CertName) {
		query["CertName"] = request.CertName
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateCerts"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateCertsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Uploads an international certificate for WAF CNAME access.
//
// @param request - CreateCertsRequest
//
// @return CreateCertsResponse
func (client *Client) CreateCerts(request *CreateCertsRequest) (_result *CreateCertsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateCertsResponse{}
	_body, _err := client.CreateCertsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Onboards resources to WAF in cloud native mode, including ECS, CLB, NLB, and Anti-DDoS.
//
// Description:
//
// Before you invoke this operation, make sure that the following prerequisites are met:
//
// 1. You have a WAF instance. You can invoke the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the ID of the WAF instance.
//
// 2. The resources that you want to onboard in cloud native mode meet the corresponding applicable scope. For ECS, CLB, and NLB, you must confirm the instance specifications and region. For more information, see the "Applicable scope" section in the [ECS onboarding](https://help.aliyun.com/document_detail/464617.html), [CLB onboarding](https://help.aliyun.com/document_detail/464614.html), and [NLB onboarding](https://help.aliyun.com/document_detail/2853925.html) documents. For Anti-DDoS, onboarding in cloud native mode applies to domain names. For the applicable scope of domain names, see the "Applicable scope" section in the [Anti-DDoS onboarding](https://help.aliyun.com/document_detail/3032763.html) document.
//
// After you complete the preceding steps, invoke this operation to onboard resources to WAF in cloud native mode.
//
// @param tmpReq - CreateCloudResourceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateCloudResourceResponse
func (client *Client) CreateCloudResourceWithOptions(tmpReq *CreateCloudResourceRequest, runtime *dara.RuntimeOptions) (_result *CreateCloudResourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateCloudResourceShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Listen) {
		request.ListenShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Listen, dara.String("Listen"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Redirect) {
		request.RedirectShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Redirect, dara.String("Redirect"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.DryRun) {
		query["DryRun"] = request.DryRun
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ListenShrink) {
		query["Listen"] = request.ListenShrink
	}

	if !dara.IsNil(request.OwnerUserId) {
		query["OwnerUserId"] = request.OwnerUserId
	}

	if !dara.IsNil(request.RedirectShrink) {
		query["Redirect"] = request.RedirectShrink
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.Tag) {
		query["Tag"] = request.Tag
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateCloudResource"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateCloudResourceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Onboards resources to WAF in cloud native mode, including ECS, CLB, NLB, and Anti-DDoS.
//
// Description:
//
// Before you invoke this operation, make sure that the following prerequisites are met:
//
// 1. You have a WAF instance. You can invoke the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the ID of the WAF instance.
//
// 2. The resources that you want to onboard in cloud native mode meet the corresponding applicable scope. For ECS, CLB, and NLB, you must confirm the instance specifications and region. For more information, see the "Applicable scope" section in the [ECS onboarding](https://help.aliyun.com/document_detail/464617.html), [CLB onboarding](https://help.aliyun.com/document_detail/464614.html), and [NLB onboarding](https://help.aliyun.com/document_detail/2853925.html) documents. For Anti-DDoS, onboarding in cloud native mode applies to domain names. For the applicable scope of domain names, see the "Applicable scope" section in the [Anti-DDoS onboarding](https://help.aliyun.com/document_detail/3032763.html) document.
//
// After you complete the preceding steps, invoke this operation to onboard resources to WAF in cloud native mode.
//
// @param request - CreateCloudResourceRequest
//
// @return CreateCloudResourceResponse
func (client *Client) CreateCloudResource(request *CreateCloudResourceRequest) (_result *CreateCloudResourceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateCloudResourceResponse{}
	_body, _err := client.CreateCloudResourceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Adds an extension certificate for cloud native mode.
//
// @param request - CreateCloudResourceExtensionCertRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateCloudResourceExtensionCertResponse
func (client *Client) CreateCloudResourceExtensionCertWithOptions(request *CreateCloudResourceExtensionCertRequest, runtime *dara.RuntimeOptions) (_result *CreateCloudResourceExtensionCertResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CertId) {
		query["CertId"] = request.CertId
	}

	if !dara.IsNil(request.CloudResourceId) {
		query["CloudResourceId"] = request.CloudResourceId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateCloudResourceExtensionCert"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateCloudResourceExtensionCertResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds an extension certificate for cloud native mode.
//
// @param request - CreateCloudResourceExtensionCertRequest
//
// @return CreateCloudResourceExtensionCertResponse
func (client *Client) CreateCloudResourceExtensionCert(request *CreateCloudResourceExtensionCertRequest) (_result *CreateCloudResourceExtensionCertResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateCloudResourceExtensionCertResponse{}
	_body, _err := client.CreateCloudResourceExtensionCertWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a protected object.
//
// @param tmpReq - CreateDefenseResourceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDefenseResourceResponse
func (client *Client) CreateDefenseResourceWithOptions(tmpReq *CreateDefenseResourceRequest, runtime *dara.RuntimeOptions) (_result *CreateDefenseResourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateDefenseResourceShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CustomHeaders) {
		request.CustomHeadersShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CustomHeaders, dara.String("CustomHeaders"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CustomHeadersShrink) {
		query["CustomHeaders"] = request.CustomHeadersShrink
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.Detail) {
		query["Detail"] = request.Detail
	}

	if !dara.IsNil(request.DryRun) {
		query["DryRun"] = request.DryRun
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.OwnerUserId) {
		query["OwnerUserId"] = request.OwnerUserId
	}

	if !dara.IsNil(request.Pattern) {
		query["Pattern"] = request.Pattern
	}

	if !dara.IsNil(request.Product) {
		query["Product"] = request.Product
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Resource) {
		query["Resource"] = request.Resource
	}

	if !dara.IsNil(request.ResourceGroup) {
		query["ResourceGroup"] = request.ResourceGroup
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.ResourceOrigin) {
		query["ResourceOrigin"] = request.ResourceOrigin
	}

	if !dara.IsNil(request.Tag) {
		query["Tag"] = request.Tag
	}

	if !dara.IsNil(request.XffStatus) {
		query["XffStatus"] = request.XffStatus
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDefenseResource"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDefenseResourceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a protected object.
//
// @param request - CreateDefenseResourceRequest
//
// @return CreateDefenseResourceResponse
func (client *Client) CreateDefenseResource(request *CreateDefenseResourceRequest) (_result *CreateDefenseResourceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateDefenseResourceResponse{}
	_body, _err := client.CreateDefenseResourceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a protected object group.
//
// @param request - CreateDefenseResourceGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDefenseResourceGroupResponse
func (client *Client) CreateDefenseResourceGroupWithOptions(request *CreateDefenseResourceGroupRequest, runtime *dara.RuntimeOptions) (_result *CreateDefenseResourceGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AddList) {
		query["AddList"] = request.AddList
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.GroupName) {
		query["GroupName"] = request.GroupName
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDefenseResourceGroup"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDefenseResourceGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a protected object group.
//
// @param request - CreateDefenseResourceGroupRequest
//
// @return CreateDefenseResourceGroupResponse
func (client *Client) CreateDefenseResourceGroup(request *CreateDefenseResourceGroupRequest) (_result *CreateDefenseResourceGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateDefenseResourceGroupResponse{}
	_body, _err := client.CreateDefenseResourceGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a core web protection rule.
//
// @param request - CreateDefenseRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDefenseRuleResponse
func (client *Client) CreateDefenseRuleWithOptions(request *CreateDefenseRuleRequest, runtime *dara.RuntimeOptions) (_result *CreateDefenseRuleResponse, _err error) {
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

	if !dara.IsNil(request.DefenseScene) {
		query["DefenseScene"] = request.DefenseScene
	}

	if !dara.IsNil(request.DefenseType) {
		query["DefenseType"] = request.DefenseType
	}

	if !dara.IsNil(request.DryRun) {
		query["DryRun"] = request.DryRun
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Resource) {
		query["Resource"] = request.Resource
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Rules) {
		body["Rules"] = request.Rules
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDefenseRule"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDefenseRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a core web protection rule.
//
// @param request - CreateDefenseRuleRequest
//
// @return CreateDefenseRuleResponse
func (client *Client) CreateDefenseRule(request *CreateDefenseRuleRequest) (_result *CreateDefenseRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateDefenseRuleResponse{}
	_body, _err := client.CreateDefenseRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a protection template.
//
// @param request - CreateDefenseTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDefenseTemplateResponse
func (client *Client) CreateDefenseTemplateWithOptions(request *CreateDefenseTemplateRequest, runtime *dara.RuntimeOptions) (_result *CreateDefenseTemplateResponse, _err error) {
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

	if !dara.IsNil(request.DefenseScene) {
		query["DefenseScene"] = request.DefenseScene
	}

	if !dara.IsNil(request.DefenseSubScene) {
		query["DefenseSubScene"] = request.DefenseSubScene
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.Detail) {
		query["Detail"] = request.Detail
	}

	if !dara.IsNil(request.DryRun) {
		query["DryRun"] = request.DryRun
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.TemplateName) {
		query["TemplateName"] = request.TemplateName
	}

	if !dara.IsNil(request.TemplateOrigin) {
		query["TemplateOrigin"] = request.TemplateOrigin
	}

	if !dara.IsNil(request.TemplateStatus) {
		query["TemplateStatus"] = request.TemplateStatus
	}

	if !dara.IsNil(request.TemplateType) {
		query["TemplateType"] = request.TemplateType
	}

	if !dara.IsNil(request.UnbindResourceGroups) {
		query["UnbindResourceGroups"] = request.UnbindResourceGroups
	}

	if !dara.IsNil(request.UnbindResources) {
		query["UnbindResources"] = request.UnbindResources
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDefenseTemplate"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDefenseTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a protection template.
//
// @param request - CreateDefenseTemplateRequest
//
// @return CreateDefenseTemplateResponse
func (client *Client) CreateDefenseTemplate(request *CreateDefenseTemplateRequest) (_result *CreateDefenseTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateDefenseTemplateResponse{}
	_body, _err := client.CreateDefenseTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Adds a website config to a WAF instance for protection.
//
// Description:
//
// Before you call this operation, the domain name (**Domain**) must meet the following requirements.
//
// - **Domain ownership authentication**: If **AccessType*	- is set to **share*	- (CNAME access) or **hybrid_cloud_cname*	- (hybrid cloud CNAME access) and public cloud disaster recovery is enabled, you must authenticate the ownership of the domain name first. Invoke the [DescribeVerifyContent](https://help.aliyun.com/document_detail/2985193.html) operation to obtain the domain name authentication information, configure a DNS TXT record or upload an HTTP authentication file based on the returned content, and then invoke the [VerifyDomainOwner](https://help.aliyun.com/document_detail/2985192.html) operation to authenticate the domain name ownership. When you invoke the [DescribeVerifyContent](https://help.aliyun.com/document_detail/2985193.html) and [VerifyDomainOwner](https://help.aliyun.com/document_detail/2985192.html) operations, you must use the **DomainName*	- parameter to specify the domain name. For the **DescribeVerifyContent*	- operation, you must also use the **AccessOrigin*	- parameter to specify the access source. For more information about the valid values, see the metric description of the DescribeVerifyContent operation.
//
// - **ICP filing**: If **AccessType*	- is set to **share*	- (CNAME access) or **hybrid_cloud_cname*	- (hybrid cloud CNAME access) and public cloud disaster recovery is enabled, and the website config is added to a region in the Chinese mainland, the domain name must have an ICP filing.
//
// @param tmpReq - CreateDomainRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDomainResponse
func (client *Client) CreateDomainWithOptions(tmpReq *CreateDomainRequest, runtime *dara.RuntimeOptions) (_result *CreateDomainResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateDomainShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Listen) {
		request.ListenShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Listen, dara.String("Listen"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Redirect) {
		request.RedirectShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Redirect, dara.String("Redirect"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AccessType) {
		query["AccessType"] = request.AccessType
	}

	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
	}

	if !dara.IsNil(request.DryRun) {
		query["DryRun"] = request.DryRun
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ListenShrink) {
		query["Listen"] = request.ListenShrink
	}

	if !dara.IsNil(request.RedirectShrink) {
		query["Redirect"] = request.RedirectShrink
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.Tag) {
		query["Tag"] = request.Tag
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDomain"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDomainResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds a website config to a WAF instance for protection.
//
// Description:
//
// Before you call this operation, the domain name (**Domain**) must meet the following requirements.
//
// - **Domain ownership authentication**: If **AccessType*	- is set to **share*	- (CNAME access) or **hybrid_cloud_cname*	- (hybrid cloud CNAME access) and public cloud disaster recovery is enabled, you must authenticate the ownership of the domain name first. Invoke the [DescribeVerifyContent](https://help.aliyun.com/document_detail/2985193.html) operation to obtain the domain name authentication information, configure a DNS TXT record or upload an HTTP authentication file based on the returned content, and then invoke the [VerifyDomainOwner](https://help.aliyun.com/document_detail/2985192.html) operation to authenticate the domain name ownership. When you invoke the [DescribeVerifyContent](https://help.aliyun.com/document_detail/2985193.html) and [VerifyDomainOwner](https://help.aliyun.com/document_detail/2985192.html) operations, you must use the **DomainName*	- parameter to specify the domain name. For the **DescribeVerifyContent*	- operation, you must also use the **AccessOrigin*	- parameter to specify the access source. For more information about the valid values, see the metric description of the DescribeVerifyContent operation.
//
// - **ICP filing**: If **AccessType*	- is set to **share*	- (CNAME access) or **hybrid_cloud_cname*	- (hybrid cloud CNAME access) and public cloud disaster recovery is enabled, and the website config is added to a region in the Chinese mainland, the domain name must have an ICP filing.
//
// @param request - CreateDomainRequest
//
// @return CreateDomainResponse
func (client *Client) CreateDomain(request *CreateDomainRequest) (_result *CreateDomainResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateDomainResponse{}
	_body, _err := client.CreateDomainWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a hybrid cloud cluster.
//
// Description:
//
// Before calling this operation, ensure that the hybrid cloud feature is enabled for the Web Application Firewall (WAF) instance. Specifically, when you call the DescribeInstance operation, the Details.HybridCloud parameter in the response must be true. If the feature is not enabled, upgrade the instance to a hybrid cloud-compatible version in the WAF console.
//
// @param request - CreateHybridCloudClusterRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateHybridCloudClusterResponse
func (client *Client) CreateHybridCloudClusterWithOptions(request *CreateHybridCloudClusterRequest, runtime *dara.RuntimeOptions) (_result *CreateHybridCloudClusterResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AccessMode) {
		query["AccessMode"] = request.AccessMode
	}

	if !dara.IsNil(request.AccessRegion) {
		query["AccessRegion"] = request.AccessRegion
	}

	if !dara.IsNil(request.ClusterName) {
		query["ClusterName"] = request.ClusterName
	}

	if !dara.IsNil(request.HttpPorts) {
		query["HttpPorts"] = request.HttpPorts
	}

	if !dara.IsNil(request.HttpsPorts) {
		query["HttpsPorts"] = request.HttpsPorts
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.LogFieldsNotReturned) {
		query["LogFieldsNotReturned"] = request.LogFieldsNotReturned
	}

	if !dara.IsNil(request.ProtectionServerCount) {
		query["ProtectionServerCount"] = request.ProtectionServerCount
	}

	if !dara.IsNil(request.ProxyStatus) {
		query["ProxyStatus"] = request.ProxyStatus
	}

	if !dara.IsNil(request.ProxyType) {
		query["ProxyType"] = request.ProxyType
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Remark) {
		query["Remark"] = request.Remark
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.RuleConfig) {
		query["RuleConfig"] = request.RuleConfig
	}

	if !dara.IsNil(request.RuleStatus) {
		query["RuleStatus"] = request.RuleStatus
	}

	if !dara.IsNil(request.RuleType) {
		query["RuleType"] = request.RuleType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateHybridCloudCluster"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateHybridCloudClusterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a hybrid cloud cluster.
//
// Description:
//
// Before calling this operation, ensure that the hybrid cloud feature is enabled for the Web Application Firewall (WAF) instance. Specifically, when you call the DescribeInstance operation, the Details.HybridCloud parameter in the response must be true. If the feature is not enabled, upgrade the instance to a hybrid cloud-compatible version in the WAF console.
//
// @param request - CreateHybridCloudClusterRequest
//
// @return CreateHybridCloudClusterResponse
func (client *Client) CreateHybridCloudCluster(request *CreateHybridCloudClusterRequest) (_result *CreateHybridCloudClusterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateHybridCloudClusterResponse{}
	_body, _err := client.CreateHybridCloudClusterWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates cluster rule information.
//
// Description:
//
// Before you call this operation, make sure that the hybrid cloud feature is enabled for the WAF instance. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the Details.HybridCloud response parameter is set to true, the hybrid cloud feature is enabled. If the feature is not enabled, log on to the WAF console and upgrade the instance to enable the hybrid cloud feature.
//
// @param request - CreateHybridCloudClusterRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateHybridCloudClusterRuleResponse
func (client *Client) CreateHybridCloudClusterRuleWithOptions(request *CreateHybridCloudClusterRuleRequest, runtime *dara.RuntimeOptions) (_result *CreateHybridCloudClusterRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.RuleConfig) {
		query["RuleConfig"] = request.RuleConfig
	}

	if !dara.IsNil(request.RuleStatus) {
		query["RuleStatus"] = request.RuleStatus
	}

	if !dara.IsNil(request.RuleType) {
		query["RuleType"] = request.RuleType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateHybridCloudClusterRule"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateHybridCloudClusterRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates cluster rule information.
//
// Description:
//
// Before you call this operation, make sure that the hybrid cloud feature is enabled for the WAF instance. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the Details.HybridCloud response parameter is set to true, the hybrid cloud feature is enabled. If the feature is not enabled, log on to the WAF console and upgrade the instance to enable the hybrid cloud feature.
//
// @param request - CreateHybridCloudClusterRuleRequest
//
// @return CreateHybridCloudClusterRuleResponse
func (client *Client) CreateHybridCloudClusterRule(request *CreateHybridCloudClusterRuleRequest) (_result *CreateHybridCloudClusterRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateHybridCloudClusterRuleResponse{}
	_body, _err := client.CreateHybridCloudClusterRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a node group in a Hybrid Cloud Web Application Firewall (WAF) cluster.
//
// @param request - CreateHybridCloudGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateHybridCloudGroupResponse
func (client *Client) CreateHybridCloudGroupWithOptions(request *CreateHybridCloudGroupRequest, runtime *dara.RuntimeOptions) (_result *CreateHybridCloudGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BackSourceMark) {
		query["BackSourceMark"] = request.BackSourceMark
	}

	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.GroupName) {
		query["GroupName"] = request.GroupName
	}

	if !dara.IsNil(request.GroupType) {
		query["GroupType"] = request.GroupType
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.LoadBalanceIp) {
		query["LoadBalanceIp"] = request.LoadBalanceIp
	}

	if !dara.IsNil(request.LocationCode) {
		query["LocationCode"] = request.LocationCode
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Remark) {
		query["Remark"] = request.Remark
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateHybridCloudGroup"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateHybridCloudGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a node group in a Hybrid Cloud Web Application Firewall (WAF) cluster.
//
// @param request - CreateHybridCloudGroupRequest
//
// @return CreateHybridCloudGroupResponse
func (client *Client) CreateHybridCloudGroup(request *CreateHybridCloudGroupRequest) (_result *CreateHybridCloudGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateHybridCloudGroupResponse{}
	_body, _err := client.CreateHybridCloudGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a Hybrid Cloud log delivery configuration.
//
// Description:
//
// Before you call this operation, make sure that you have purchased Hybrid Cloud extension nodes for your WAF instance. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the value of the Details.HybridCloudNodeExtend response parameter is greater than 0, Hybrid Cloud extension nodes are purchased. If no Hybrid Cloud extension nodes are purchased, log on to the WAF console and upgrade the instance to purchase Hybrid Cloud extension nodes.
//
// @param request - CreateLogDeliveryConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateLogDeliveryConfigResponse
func (client *Client) CreateLogDeliveryConfigWithOptions(request *CreateLogDeliveryConfigRequest, runtime *dara.RuntimeOptions) (_result *CreateLogDeliveryConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DeliveryDetail) {
		query["DeliveryDetail"] = request.DeliveryDetail
	}

	if !dara.IsNil(request.DeliveryName) {
		query["DeliveryName"] = request.DeliveryName
	}

	if !dara.IsNil(request.DeliveryType) {
		query["DeliveryType"] = request.DeliveryType
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateLogDeliveryConfig"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateLogDeliveryConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a Hybrid Cloud log delivery configuration.
//
// Description:
//
// Before you call this operation, make sure that you have purchased Hybrid Cloud extension nodes for your WAF instance. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the value of the Details.HybridCloudNodeExtend response parameter is greater than 0, Hybrid Cloud extension nodes are purchased. If no Hybrid Cloud extension nodes are purchased, log on to the WAF console and upgrade the instance to purchase Hybrid Cloud extension nodes.
//
// @param request - CreateLogDeliveryConfigRequest
//
// @return CreateLogDeliveryConfigResponse
func (client *Client) CreateLogDeliveryConfig(request *CreateLogDeliveryConfigRequest) (_result *CreateLogDeliveryConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateLogDeliveryConfigResponse{}
	_body, _err := client.CreateLogDeliveryConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Adds an IP blacklist for WAF critical event protection.
//
// Description:
//
// Before calling this operation, ensure that the WAF instance supports critical event protection. Critical event protection requires a separate upgrade. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the returned Details.MajorProtection parameter is true, the instance supports critical event protection. Otherwise, upgrade the instance to enable critical event protection.
//
// @param request - CreateMajorProtectionBlackIpRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateMajorProtectionBlackIpResponse
func (client *Client) CreateMajorProtectionBlackIpWithOptions(request *CreateMajorProtectionBlackIpRequest, runtime *dara.RuntimeOptions) (_result *CreateMajorProtectionBlackIpResponse, _err error) {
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

	if !dara.IsNil(request.ExpiredTime) {
		query["ExpiredTime"] = request.ExpiredTime
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.IpList) {
		query["IpList"] = request.IpList
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.RuleId) {
		query["RuleId"] = request.RuleId
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateMajorProtectionBlackIp"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateMajorProtectionBlackIpResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds an IP blacklist for WAF critical event protection.
//
// Description:
//
// Before calling this operation, ensure that the WAF instance supports critical event protection. Critical event protection requires a separate upgrade. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the returned Details.MajorProtection parameter is true, the instance supports critical event protection. Otherwise, upgrade the instance to enable critical event protection.
//
// @param request - CreateMajorProtectionBlackIpRequest
//
// @return CreateMajorProtectionBlackIpResponse
func (client *Client) CreateMajorProtectionBlackIp(request *CreateMajorProtectionBlackIpRequest) (_result *CreateMajorProtectionBlackIpResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateMajorProtectionBlackIpResponse{}
	_body, _err := client.CreateMajorProtectionBlackIpWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Adds Web Application Firewall (WAF) member accounts to the multi-account management feature.
//
// Description:
//
// Before you call this operation, make sure that the WAF instance supports the multi-account management feature and the current account is configured as a WAF delegated administrator. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the returned Details.ResourceDirectory parameter is set to true, the instance supports the multi-account management feature. If the instance does not support the feature, you can upgrade the instance to enable it. You can also call the [DescribeAccountDelegatedStatus](https://help.aliyun.com/document_detail/2716807.html) operation to check whether the current account is a WAF delegated administrator. If not, refer to the [Multi-account management feature](https://help.aliyun.com/document_detail/2709681.html) documentation to configure a WAF delegated administrator in the resource directory first.
//
// @param request - CreateMemberAccountsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateMemberAccountsResponse
func (client *Client) CreateMemberAccountsWithOptions(request *CreateMemberAccountsRequest, runtime *dara.RuntimeOptions) (_result *CreateMemberAccountsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MemberAccountIds) {
		query["MemberAccountIds"] = request.MemberAccountIds
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.SourceIp) {
		query["SourceIp"] = request.SourceIp
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateMemberAccounts"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateMemberAccountsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds Web Application Firewall (WAF) member accounts to the multi-account management feature.
//
// Description:
//
// Before you call this operation, make sure that the WAF instance supports the multi-account management feature and the current account is configured as a WAF delegated administrator. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the returned Details.ResourceDirectory parameter is set to true, the instance supports the multi-account management feature. If the instance does not support the feature, you can upgrade the instance to enable it. You can also call the [DescribeAccountDelegatedStatus](https://help.aliyun.com/document_detail/2716807.html) operation to check whether the current account is a WAF delegated administrator. If not, refer to the [Multi-account management feature](https://help.aliyun.com/document_detail/2709681.html) documentation to configure a WAF delegated administrator in the resource directory first.
//
// @param request - CreateMemberAccountsRequest
//
// @return CreateMemberAccountsResponse
func (client *Client) CreateMemberAccounts(request *CreateMemberAccountsRequest) (_result *CreateMemberAccountsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateMemberAccountsResponse{}
	_body, _err := client.CreateMemberAccountsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables the trial of the POC feature.
//
// Description:
//
// Only WAF editions that support the POC feature can call this operation, such as the Pro, Business, and Enterprise editions of the subscription billing method. The pay-as-you-go edition (`default_version`) is not supported. Before you call this operation, you can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation and check the `Edition` response parameter to determine whether the current instance meets the requirements.
//
// @param request - CreatePocFunctionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreatePocFunctionResponse
func (client *Client) CreatePocFunctionWithOptions(request *CreatePocFunctionRequest, runtime *dara.RuntimeOptions) (_result *CreatePocFunctionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.Type) {
		query["Type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreatePocFunction"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreatePocFunctionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables the trial of the POC feature.
//
// Description:
//
// Only WAF editions that support the POC feature can call this operation, such as the Pro, Business, and Enterprise editions of the subscription billing method. The pay-as-you-go edition (`default_version`) is not supported. Before you call this operation, you can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation and check the `Edition` response parameter to determine whether the current instance meets the requirements.
//
// @param request - CreatePocFunctionRequest
//
// @return CreatePocFunctionResponse
func (client *Client) CreatePocFunction(request *CreatePocFunctionRequest) (_result *CreatePocFunctionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreatePocFunctionResponse{}
	_body, _err := client.CreatePocFunctionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a Web Application Firewall (WAF) 3.0 (pay-as-you-go) instance.
//
// Description:
//
// Each Alibaba Cloud account can own only one WAF instance in a region (the Chinese mainland or outside the Chinese mainland). Before you call this operation, call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to check whether a WAF instance already exists in the region specified by **RegionId**. If a pay-as-you-go instance exists, you can call the [ReleaseInstance](https://help.aliyun.com/document_detail/2834183.html) operation to release it. If a subscription instance exists, you must unsubscribe from it in the WAF console. You can create a new pay-as-you-go instance only after the existing instance is released or unsubscribed.
//
// @param tmpReq - CreatePostpaidInstanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreatePostpaidInstanceResponse
func (client *Client) CreatePostpaidInstanceWithOptions(tmpReq *CreatePostpaidInstanceRequest, runtime *dara.RuntimeOptions) (_result *CreatePostpaidInstanceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreatePostpaidInstanceShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.SaleSpec) {
		request.SaleSpecShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.SaleSpec, dara.String("SaleSpec"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.SaleSpecShrink) {
		query["SaleSpec"] = request.SaleSpecShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreatePostpaidInstance"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreatePostpaidInstanceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a Web Application Firewall (WAF) 3.0 (pay-as-you-go) instance.
//
// Description:
//
// Each Alibaba Cloud account can own only one WAF instance in a region (the Chinese mainland or outside the Chinese mainland). Before you call this operation, call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to check whether a WAF instance already exists in the region specified by **RegionId**. If a pay-as-you-go instance exists, you can call the [ReleaseInstance](https://help.aliyun.com/document_detail/2834183.html) operation to release it. If a subscription instance exists, you must unsubscribe from it in the WAF console. You can create a new pay-as-you-go instance only after the existing instance is released or unsubscribed.
//
// @param request - CreatePostpaidInstanceRequest
//
// @return CreatePostpaidInstanceResponse
func (client *Client) CreatePostpaidInstance(request *CreatePostpaidInstanceRequest) (_result *CreatePostpaidInstanceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreatePostpaidInstanceResponse{}
	_body, _err := client.CreatePostpaidInstanceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Uploads an SM certificate for WAF CNAME access.
//
// @param request - CreateSM2CertRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateSM2CertResponse
func (client *Client) CreateSM2CertWithOptions(request *CreateSM2CertRequest, runtime *dara.RuntimeOptions) (_result *CreateSM2CertResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CertName) {
		query["CertName"] = request.CertName
	}

	if !dara.IsNil(request.EncryptCertificate) {
		query["EncryptCertificate"] = request.EncryptCertificate
	}

	if !dara.IsNil(request.EncryptPrivateKey) {
		query["EncryptPrivateKey"] = request.EncryptPrivateKey
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.SignCertificate) {
		query["SignCertificate"] = request.SignCertificate
	}

	if !dara.IsNil(request.SignPrivateKey) {
		query["SignPrivateKey"] = request.SignPrivateKey
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateSM2Cert"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateSM2CertResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Uploads an SM certificate for WAF CNAME access.
//
// @param request - CreateSM2CertRequest
//
// @return CreateSM2CertResponse
func (client *Client) CreateSM2Cert(request *CreateSM2CertRequest) (_result *CreateSM2CertResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateSM2CertResponse{}
	_body, _err := client.CreateSM2CertWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes addresses from an address book.
//
// @param request - DeleteAddressRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteAddressResponse
func (client *Client) DeleteAddressWithOptions(request *DeleteAddressRequest, runtime *dara.RuntimeOptions) (_result *DeleteAddressResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AddressList) {
		query["AddressList"] = request.AddressList
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.RuleId) {
		query["RuleId"] = request.RuleId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteAddress"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteAddressResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes addresses from an address book.
//
// @param request - DeleteAddressRequest
//
// @return DeleteAddressResponse
func (client *Client) DeleteAddress(request *DeleteAddressRequest) (_result *DeleteAddressResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteAddressResponse{}
	_body, _err := client.DeleteAddressWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes API security risks in batches.
//
// @param request - DeleteApisecAbnormalsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteApisecAbnormalsResponse
func (client *Client) DeleteApisecAbnormalsWithOptions(request *DeleteApisecAbnormalsRequest, runtime *dara.RuntimeOptions) (_result *DeleteApisecAbnormalsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AbnormalIds) {
		query["AbnormalIds"] = request.AbnormalIds
	}

	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteApisecAbnormals"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteApisecAbnormalsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes API security risks in batches.
//
// @param request - DeleteApisecAbnormalsRequest
//
// @return DeleteApisecAbnormalsResponse
func (client *Client) DeleteApisecAbnormals(request *DeleteApisecAbnormalsRequest) (_result *DeleteApisecAbnormalsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteApisecAbnormalsResponse{}
	_body, _err := client.DeleteApisecAbnormalsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes API security events in batches.
//
// @param request - DeleteApisecEventsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteApisecEventsResponse
func (client *Client) DeleteApisecEventsWithOptions(request *DeleteApisecEventsRequest, runtime *dara.RuntimeOptions) (_result *DeleteApisecEventsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.EventIds) {
		query["EventIds"] = request.EventIds
	}

	if !dara.IsNil(request.EventScope) {
		query["EventScope"] = request.EventScope
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteApisecEvents"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteApisecEventsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes API security events in batches.
//
// @param request - DeleteApisecEventsRequest
//
// @return DeleteApisecEventsResponse
func (client *Client) DeleteApisecEvents(request *DeleteApisecEventsRequest) (_result *DeleteApisecEventsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteApisecEventsResponse{}
	_body, _err := client.DeleteApisecEventsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Cancels cloud native mode. Only ECS and CLB are supported.
//
// @param request - DeleteCloudResourceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteCloudResourceResponse
func (client *Client) DeleteCloudResourceWithOptions(request *DeleteCloudResourceRequest, runtime *dara.RuntimeOptions) (_result *DeleteCloudResourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CloudResourceId) {
		query["CloudResourceId"] = request.CloudResourceId
	}

	if !dara.IsNil(request.DryRun) {
		query["DryRun"] = request.DryRun
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Port) {
		query["Port"] = request.Port
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceInstanceId) {
		query["ResourceInstanceId"] = request.ResourceInstanceId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.ResourceProduct) {
		query["ResourceProduct"] = request.ResourceProduct
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteCloudResource"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteCloudResourceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Cancels cloud native mode. Only ECS and CLB are supported.
//
// @param request - DeleteCloudResourceRequest
//
// @return DeleteCloudResourceResponse
func (client *Client) DeleteCloudResource(request *DeleteCloudResourceRequest) (_result *DeleteCloudResourceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteCloudResourceResponse{}
	_body, _err := client.DeleteCloudResourceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes the extension certificate for cloud native mode.
//
// @param request - DeleteCloudResourceExtensionCertRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteCloudResourceExtensionCertResponse
func (client *Client) DeleteCloudResourceExtensionCertWithOptions(request *DeleteCloudResourceExtensionCertRequest, runtime *dara.RuntimeOptions) (_result *DeleteCloudResourceExtensionCertResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CertId) {
		query["CertId"] = request.CertId
	}

	if !dara.IsNil(request.CloudResourceId) {
		query["CloudResourceId"] = request.CloudResourceId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteCloudResourceExtensionCert"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteCloudResourceExtensionCertResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes the extension certificate for cloud native mode.
//
// @param request - DeleteCloudResourceExtensionCertRequest
//
// @return DeleteCloudResourceExtensionCertResponse
func (client *Client) DeleteCloudResourceExtensionCert(request *DeleteCloudResourceExtensionCertRequest) (_result *DeleteCloudResourceExtensionCertResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteCloudResourceExtensionCertResponse{}
	_body, _err := client.DeleteCloudResourceExtensionCertWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a protected object.
//
// @param request - DeleteDefenseResourceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteDefenseResourceResponse
func (client *Client) DeleteDefenseResourceWithOptions(request *DeleteDefenseResourceRequest, runtime *dara.RuntimeOptions) (_result *DeleteDefenseResourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DryRun) {
		query["DryRun"] = request.DryRun
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Resource) {
		query["Resource"] = request.Resource
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDefenseResource"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteDefenseResourceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a protected object.
//
// @param request - DeleteDefenseResourceRequest
//
// @return DeleteDefenseResourceResponse
func (client *Client) DeleteDefenseResource(request *DeleteDefenseResourceRequest) (_result *DeleteDefenseResourceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteDefenseResourceResponse{}
	_body, _err := client.DeleteDefenseResourceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a protected object group.
//
// @param request - DeleteDefenseResourceGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteDefenseResourceGroupResponse
func (client *Client) DeleteDefenseResourceGroupWithOptions(request *DeleteDefenseResourceGroupRequest, runtime *dara.RuntimeOptions) (_result *DeleteDefenseResourceGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GroupName) {
		query["GroupName"] = request.GroupName
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDefenseResourceGroup"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteDefenseResourceGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a protected object group.
//
// @param request - DeleteDefenseResourceGroupRequest
//
// @return DeleteDefenseResourceGroupResponse
func (client *Client) DeleteDefenseResourceGroup(request *DeleteDefenseResourceGroupRequest) (_result *DeleteDefenseResourceGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteDefenseResourceGroupResponse{}
	_body, _err := client.DeleteDefenseResourceGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a protection rule.
//
// @param request - DeleteDefenseRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteDefenseRuleResponse
func (client *Client) DeleteDefenseRuleWithOptions(request *DeleteDefenseRuleRequest, runtime *dara.RuntimeOptions) (_result *DeleteDefenseRuleResponse, _err error) {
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

	if !dara.IsNil(request.DefenseType) {
		query["DefenseType"] = request.DefenseType
	}

	if !dara.IsNil(request.DryRun) {
		query["DryRun"] = request.DryRun
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Resource) {
		query["Resource"] = request.Resource
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.RuleIds) {
		query["RuleIds"] = request.RuleIds
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDefenseRule"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteDefenseRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a protection rule.
//
// @param request - DeleteDefenseRuleRequest
//
// @return DeleteDefenseRuleResponse
func (client *Client) DeleteDefenseRule(request *DeleteDefenseRuleRequest) (_result *DeleteDefenseRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteDefenseRuleResponse{}
	_body, _err := client.DeleteDefenseRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Unblocks IP addresses blocked by scan protection.
//
// @param request - DeleteDefenseRuleBlockIpRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteDefenseRuleBlockIpResponse
func (client *Client) DeleteDefenseRuleBlockIpWithOptions(request *DeleteDefenseRuleBlockIpRequest, runtime *dara.RuntimeOptions) (_result *DeleteDefenseRuleBlockIpResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.RuleId) {
		query["RuleId"] = request.RuleId
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDefenseRuleBlockIp"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteDefenseRuleBlockIpResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Unblocks IP addresses blocked by scan protection.
//
// @param request - DeleteDefenseRuleBlockIpRequest
//
// @return DeleteDefenseRuleBlockIpResponse
func (client *Client) DeleteDefenseRuleBlockIp(request *DeleteDefenseRuleBlockIpRequest) (_result *DeleteDefenseRuleBlockIpResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteDefenseRuleBlockIpResponse{}
	_body, _err := client.DeleteDefenseRuleBlockIpWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a protection template.
//
// @param request - DeleteDefenseTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteDefenseTemplateResponse
func (client *Client) DeleteDefenseTemplateWithOptions(request *DeleteDefenseTemplateRequest, runtime *dara.RuntimeOptions) (_result *DeleteDefenseTemplateResponse, _err error) {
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

	if !dara.IsNil(request.DryRun) {
		query["DryRun"] = request.DryRun
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDefenseTemplate"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteDefenseTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a protection template.
//
// @param request - DeleteDefenseTemplateRequest
//
// @return DeleteDefenseTemplateResponse
func (client *Client) DeleteDefenseTemplate(request *DeleteDefenseTemplateRequest) (_result *DeleteDefenseTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteDefenseTemplateResponse{}
	_body, _err := client.DeleteDefenseTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a CNAME-connected domain name.
//
// @param request - DeleteDomainRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteDomainResponse
func (client *Client) DeleteDomainWithOptions(request *DeleteDomainRequest, runtime *dara.RuntimeOptions) (_result *DeleteDomainResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AccessType) {
		query["AccessType"] = request.AccessType
	}

	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
	}

	if !dara.IsNil(request.DomainId) {
		query["DomainId"] = request.DomainId
	}

	if !dara.IsNil(request.DryRun) {
		query["DryRun"] = request.DryRun
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDomain"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteDomainResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a CNAME-connected domain name.
//
// @param request - DeleteDomainRequest
//
// @return DeleteDomainResponse
func (client *Client) DeleteDomain(request *DeleteDomainRequest) (_result *DeleteDomainResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteDomainResponse{}
	_body, _err := client.DeleteDomainWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes cluster rule information.
//
// Description:
//
// Before calling this operation, ensure that the hybrid cloud feature is enabled for the WAF instance. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the Details.HybridCloud response parameter is set to true, the hybrid cloud feature is enabled. If the feature is not enabled, log on to the WAF console and upgrade the instance to enable the hybrid cloud feature.
//
// @param request - DeleteHybridCloudClusterRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteHybridCloudClusterRuleResponse
func (client *Client) DeleteHybridCloudClusterRuleWithOptions(request *DeleteHybridCloudClusterRuleRequest, runtime *dara.RuntimeOptions) (_result *DeleteHybridCloudClusterRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClusterRuleResourceId) {
		query["ClusterRuleResourceId"] = request.ClusterRuleResourceId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteHybridCloudClusterRule"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteHybridCloudClusterRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes cluster rule information.
//
// Description:
//
// Before calling this operation, ensure that the hybrid cloud feature is enabled for the WAF instance. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the Details.HybridCloud response parameter is set to true, the hybrid cloud feature is enabled. If the feature is not enabled, log on to the WAF console and upgrade the instance to enable the hybrid cloud feature.
//
// @param request - DeleteHybridCloudClusterRuleRequest
//
// @return DeleteHybridCloudClusterRuleResponse
func (client *Client) DeleteHybridCloudClusterRule(request *DeleteHybridCloudClusterRuleRequest) (_result *DeleteHybridCloudClusterRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteHybridCloudClusterRuleResponse{}
	_body, _err := client.DeleteHybridCloudClusterRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes group information.
//
// @param request - DeleteHybridCloudGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteHybridCloudGroupResponse
func (client *Client) DeleteHybridCloudGroupWithOptions(request *DeleteHybridCloudGroupRequest, runtime *dara.RuntimeOptions) (_result *DeleteHybridCloudGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.GroupId) {
		query["GroupId"] = request.GroupId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteHybridCloudGroup"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteHybridCloudGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes group information.
//
// @param request - DeleteHybridCloudGroupRequest
//
// @return DeleteHybridCloudGroupResponse
func (client *Client) DeleteHybridCloudGroup(request *DeleteHybridCloudGroupRequest) (_result *DeleteHybridCloudGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteHybridCloudGroupResponse{}
	_body, _err := client.DeleteHybridCloudGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes the outbound log delivery configuration for Hybrid Cloud.
//
// Description:
//
// Before calling this operation, ensure that you have purchased hybrid cloud extension nodes for your WAF instance. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the returned Details.HybridCloudNodeExtend parameter is greater than 0, hybrid cloud extension nodes are purchased. If not, log on to the WAF console and upgrade the instance to purchase hybrid cloud extension nodes.
//
// @param request - DeleteLogDeliveryConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteLogDeliveryConfigResponse
func (client *Client) DeleteLogDeliveryConfigWithOptions(request *DeleteLogDeliveryConfigRequest, runtime *dara.RuntimeOptions) (_result *DeleteLogDeliveryConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DeliveryName) {
		query["DeliveryName"] = request.DeliveryName
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteLogDeliveryConfig"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteLogDeliveryConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes the outbound log delivery configuration for Hybrid Cloud.
//
// Description:
//
// Before calling this operation, ensure that you have purchased hybrid cloud extension nodes for your WAF instance. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the returned Details.HybridCloudNodeExtend parameter is greater than 0, hybrid cloud extension nodes are purchased. If not, log on to the WAF console and upgrade the instance to purchase hybrid cloud extension nodes.
//
// @param request - DeleteLogDeliveryConfigRequest
//
// @return DeleteLogDeliveryConfigResponse
func (client *Client) DeleteLogDeliveryConfig(request *DeleteLogDeliveryConfigRequest) (_result *DeleteLogDeliveryConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteLogDeliveryConfigResponse{}
	_body, _err := client.DeleteLogDeliveryConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes blacklisted IPs from a critical event protection scenario.
//
// Description:
//
// Before calling this operation, make sure that the WAF instance supports critical event protection. Critical event protection requires a separate upgrade purchase. Call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the response parameter Details.MajorProtection is true, the instance supports critical event protection. If not, upgrade the instance to enable critical event protection.
//
// @param request - DeleteMajorProtectionBlackIpRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteMajorProtectionBlackIpResponse
func (client *Client) DeleteMajorProtectionBlackIpWithOptions(request *DeleteMajorProtectionBlackIpRequest, runtime *dara.RuntimeOptions) (_result *DeleteMajorProtectionBlackIpResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.IpList) {
		query["IpList"] = request.IpList
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.RuleId) {
		query["RuleId"] = request.RuleId
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteMajorProtectionBlackIp"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteMajorProtectionBlackIpResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes blacklisted IPs from a critical event protection scenario.
//
// Description:
//
// Before calling this operation, make sure that the WAF instance supports critical event protection. Critical event protection requires a separate upgrade purchase. Call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the response parameter Details.MajorProtection is true, the instance supports critical event protection. If not, upgrade the instance to enable critical event protection.
//
// @param request - DeleteMajorProtectionBlackIpRequest
//
// @return DeleteMajorProtectionBlackIpResponse
func (client *Client) DeleteMajorProtectionBlackIp(request *DeleteMajorProtectionBlackIpRequest) (_result *DeleteMajorProtectionBlackIpResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteMajorProtectionBlackIpResponse{}
	_body, _err := client.DeleteMajorProtectionBlackIpWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes WAF member accounts in the multi-account management feature.
//
// Description:
//
// Before calling this operation, ensure that the WAF instance supports multi-account management and the current account is configured as a WAF delegated administrator. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the returned Details.ResourceDirectory parameter is true, the instance supports multi-account management. Otherwise, upgrade the instance to enable multi-account management. You can also call the [DescribeAccountDelegatedStatus](https://help.aliyun.com/document_detail/2716807.html) operation to check whether the current account is a WAF delegated administrator. If not, refer to [Multi-account management feature](https://help.aliyun.com/document_detail/2709681.html) to configure the WAF delegated administrator in the resource directory.
//
// @param request - DeleteMemberAccountRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteMemberAccountResponse
func (client *Client) DeleteMemberAccountWithOptions(request *DeleteMemberAccountRequest, runtime *dara.RuntimeOptions) (_result *DeleteMemberAccountResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MemberAccountId) {
		query["MemberAccountId"] = request.MemberAccountId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.SourceIp) {
		query["SourceIp"] = request.SourceIp
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteMemberAccount"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteMemberAccountResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes WAF member accounts in the multi-account management feature.
//
// Description:
//
// Before calling this operation, ensure that the WAF instance supports multi-account management and the current account is configured as a WAF delegated administrator. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the returned Details.ResourceDirectory parameter is true, the instance supports multi-account management. Otherwise, upgrade the instance to enable multi-account management. You can also call the [DescribeAccountDelegatedStatus](https://help.aliyun.com/document_detail/2716807.html) operation to check whether the current account is a WAF delegated administrator. If not, refer to [Multi-account management feature](https://help.aliyun.com/document_detail/2709681.html) to configure the WAF delegated administrator in the resource directory.
//
// @param request - DeleteMemberAccountRequest
//
// @return DeleteMemberAccountResponse
func (client *Client) DeleteMemberAccount(request *DeleteMemberAccountRequest) (_result *DeleteMemberAccountResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteMemberAccountResponse{}
	_body, _err := client.DeleteMemberAccountWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries abnormal resources in cloud native mode.
//
// @param request - DescribeAbnormalCloudResourcesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAbnormalCloudResourcesResponse
func (client *Client) DescribeAbnormalCloudResourcesWithOptions(request *DescribeAbnormalCloudResourcesRequest, runtime *dara.RuntimeOptions) (_result *DescribeAbnormalCloudResourcesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeAbnormalCloudResources"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAbnormalCloudResourcesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries abnormal resources in cloud native mode.
//
// @param request - DescribeAbnormalCloudResourcesRequest
//
// @return DescribeAbnormalCloudResourcesResponse
func (client *Client) DescribeAbnormalCloudResources(request *DescribeAbnormalCloudResourcesRequest) (_result *DescribeAbnormalCloudResourcesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeAbnormalCloudResourcesResponse{}
	_body, _err := client.DescribeAbnormalCloudResourcesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the access configuration.
//
// @param request - DescribeAccessConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAccessConfigResponse
func (client *Client) DescribeAccessConfigWithOptions(request *DescribeAccessConfigRequest, runtime *dara.RuntimeOptions) (_result *DescribeAccessConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConfigKey) {
		query["ConfigKey"] = request.ConfigKey
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeAccessConfig"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAccessConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the access configuration.
//
// @param request - DescribeAccessConfigRequest
//
// @return DescribeAccessConfigResponse
func (client *Client) DescribeAccessConfig(request *DescribeAccessConfigRequest) (_result *DescribeAccessConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeAccessConfigResponse{}
	_body, _err := client.DescribeAccessConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries whether the current user is a delegated administrator of WAF in the multi-account management feature.
//
// @param request - DescribeAccountDelegatedStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAccountDelegatedStatusResponse
func (client *Client) DescribeAccountDelegatedStatusWithOptions(request *DescribeAccountDelegatedStatusRequest, runtime *dara.RuntimeOptions) (_result *DescribeAccountDelegatedStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeAccountDelegatedStatus"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAccountDelegatedStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries whether the current user is a delegated administrator of WAF in the multi-account management feature.
//
// @param request - DescribeAccountDelegatedStatusRequest
//
// @return DescribeAccountDelegatedStatusResponse
func (client *Client) DescribeAccountDelegatedStatus(request *DescribeAccountDelegatedStatusRequest) (_result *DescribeAccountDelegatedStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeAccountDelegatedStatusResponse{}
	_body, _err := client.DescribeAccountDelegatedStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the addresses in an address book by paging.
//
// @param request - DescribeAddressesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAddressesResponse
func (client *Client) DescribeAddressesWithOptions(request *DescribeAddressesRequest, runtime *dara.RuntimeOptions) (_result *DescribeAddressesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AddressLike) {
		query["AddressLike"] = request.AddressLike
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.RuleId) {
		query["RuleId"] = request.RuleId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeAddresses"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAddressesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the addresses in an address book by paging.
//
// @param request - DescribeAddressesRequest
//
// @return DescribeAddressesResponse
func (client *Client) DescribeAddresses(request *DescribeAddressesRequest) (_result *DescribeAddressesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeAddressesResponse{}
	_body, _err := client.DescribeAddressesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of an AI Engine event.
//
// Description:
//
// Before calling this operation, ensure that the WAF instance is of the Agentic WAF edition. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the returned Details.AgenticWaf parameter is true, the instance is of the Agentic WAF edition. If it is not supported, upgrade the instance to the Agentic WAF edition.
//
// @param request - DescribeAiEngineEventRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAiEngineEventResponse
func (client *Client) DescribeAiEngineEventWithOptions(request *DescribeAiEngineEventRequest, runtime *dara.RuntimeOptions) (_result *DescribeAiEngineEventResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EventId) {
		query["EventId"] = request.EventId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Language) {
		query["Language"] = request.Language
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeAiEngineEvent"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAiEngineEventResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of an AI Engine event.
//
// Description:
//
// Before calling this operation, ensure that the WAF instance is of the Agentic WAF edition. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the returned Details.AgenticWaf parameter is true, the instance is of the Agentic WAF edition. If it is not supported, upgrade the instance to the Agentic WAF edition.
//
// @param request - DescribeAiEngineEventRequest
//
// @return DescribeAiEngineEventResponse
func (client *Client) DescribeAiEngineEvent(request *DescribeAiEngineEventRequest) (_result *DescribeAiEngineEventResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeAiEngineEventResponse{}
	_body, _err := client.DescribeAiEngineEventWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of AI Engine event nodes.
//
// Description:
//
// Before calling this operation, make sure that the WAF instance is of the Agentic WAF edition. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the returned Details.AgenticWaf parameter is set to true, the instance is of the Agentic WAF edition. If the instance does not support this edition, you can upgrade the instance to the Agentic WAF edition.
//
// @param request - DescribeAiEngineEventNodesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAiEngineEventNodesResponse
func (client *Client) DescribeAiEngineEventNodesWithOptions(request *DescribeAiEngineEventNodesRequest, runtime *dara.RuntimeOptions) (_result *DescribeAiEngineEventNodesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EventId) {
		query["EventId"] = request.EventId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Language) {
		query["Language"] = request.Language
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.SortBy) {
		query["SortBy"] = request.SortBy
	}

	if !dara.IsNil(request.SortOrder) {
		query["SortOrder"] = request.SortOrder
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeAiEngineEventNodes"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAiEngineEventNodesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of AI Engine event nodes.
//
// Description:
//
// Before calling this operation, make sure that the WAF instance is of the Agentic WAF edition. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the returned Details.AgenticWaf parameter is set to true, the instance is of the Agentic WAF edition. If the instance does not support this edition, you can upgrade the instance to the Agentic WAF edition.
//
// @param request - DescribeAiEngineEventNodesRequest
//
// @return DescribeAiEngineEventNodesResponse
func (client *Client) DescribeAiEngineEventNodes(request *DescribeAiEngineEventNodesRequest) (_result *DescribeAiEngineEventNodesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeAiEngineEventNodesResponse{}
	_body, _err := client.DescribeAiEngineEventNodesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the operation records of AI Engine events.
//
// Description:
//
// Before you call this operation, make sure that the WAF instance is of the Agentic WAF edition. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the returned Details.AgenticWaf parameter is set to true, the instance is of the Agentic WAF edition. If the instance does not support this edition, you can upgrade the instance to the Agentic WAF edition.
//
// @param request - DescribeAiEngineEventOperationsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAiEngineEventOperationsResponse
func (client *Client) DescribeAiEngineEventOperationsWithOptions(request *DescribeAiEngineEventOperationsRequest, runtime *dara.RuntimeOptions) (_result *DescribeAiEngineEventOperationsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EventId) {
		query["EventId"] = request.EventId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeAiEngineEventOperations"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAiEngineEventOperationsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the operation records of AI Engine events.
//
// Description:
//
// Before you call this operation, make sure that the WAF instance is of the Agentic WAF edition. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the returned Details.AgenticWaf parameter is set to true, the instance is of the Agentic WAF edition. If the instance does not support this edition, you can upgrade the instance to the Agentic WAF edition.
//
// @param request - DescribeAiEngineEventOperationsRequest
//
// @return DescribeAiEngineEventOperationsResponse
func (client *Client) DescribeAiEngineEventOperations(request *DescribeAiEngineEventOperationsRequest) (_result *DescribeAiEngineEventOperationsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeAiEngineEventOperationsResponse{}
	_body, _err := client.DescribeAiEngineEventOperationsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the AI Engine event trends.
//
// Description:
//
// Before calling this operation, ensure that the WAF instance is of the Agentic WAF edition. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the returned Details.AgenticWaf parameter is true, the instance is of the Agentic WAF edition. If not, upgrade the instance to the Agentic WAF edition.
//
// @param request - DescribeAiEngineEventTrendsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAiEngineEventTrendsResponse
func (client *Client) DescribeAiEngineEventTrendsWithOptions(request *DescribeAiEngineEventTrendsRequest, runtime *dara.RuntimeOptions) (_result *DescribeAiEngineEventTrendsResponse, _err error) {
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

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeAiEngineEventTrends"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAiEngineEventTrendsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the AI Engine event trends.
//
// Description:
//
// Before calling this operation, ensure that the WAF instance is of the Agentic WAF edition. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the returned Details.AgenticWaf parameter is true, the instance is of the Agentic WAF edition. If not, upgrade the instance to the Agentic WAF edition.
//
// @param request - DescribeAiEngineEventTrendsRequest
//
// @return DescribeAiEngineEventTrendsResponse
func (client *Client) DescribeAiEngineEventTrends(request *DescribeAiEngineEventTrendsRequest) (_result *DescribeAiEngineEventTrendsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeAiEngineEventTrendsResponse{}
	_body, _err := client.DescribeAiEngineEventTrendsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of AI Engine events.
//
// Description:
//
// Before calling this operation, make sure that the WAF instance is of the Agentic WAF edition. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the returned Details.AgenticWaf parameter is set to true, the instance is of the Agentic WAF edition. If the instance does not support this edition, upgrade the instance to the Agentic WAF edition.
//
// @param tmpReq - DescribeAiEngineEventsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAiEngineEventsResponse
func (client *Client) DescribeAiEngineEventsWithOptions(tmpReq *DescribeAiEngineEventsRequest, runtime *dara.RuntimeOptions) (_result *DescribeAiEngineEventsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DescribeAiEngineEventsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Filter) {
		request.FilterShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Filter, dara.String("Filter"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.FilterShrink) {
		query["Filter"] = request.FilterShrink
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Language) {
		query["Language"] = request.Language
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.SeachValue) {
		query["SeachValue"] = request.SeachValue
	}

	if !dara.IsNil(request.SearchKey) {
		query["SearchKey"] = request.SearchKey
	}

	if !dara.IsNil(request.SortBy) {
		query["SortBy"] = request.SortBy
	}

	if !dara.IsNil(request.SortOrder) {
		query["SortOrder"] = request.SortOrder
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeAiEngineEvents"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAiEngineEventsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of AI Engine events.
//
// Description:
//
// Before calling this operation, make sure that the WAF instance is of the Agentic WAF edition. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the returned Details.AgenticWaf parameter is set to true, the instance is of the Agentic WAF edition. If the instance does not support this edition, upgrade the instance to the Agentic WAF edition.
//
// @param request - DescribeAiEngineEventsRequest
//
// @return DescribeAiEngineEventsResponse
func (client *Client) DescribeAiEngineEvents(request *DescribeAiEngineEventsRequest) (_result *DescribeAiEngineEventsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeAiEngineEventsResponse{}
	_body, _err := client.DescribeAiEngineEventsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of an AI Engine evidence request.
//
// Description:
//
// Before calling this operation, make sure that the WAF instance is of the Agentic WAF edition. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the returned Details.AgenticWaf parameter is set to true, the instance is of the Agentic WAF edition. If the instance is not of this edition, upgrade the instance to the Agentic WAF edition.
//
// @param request - DescribeAiEngineEvidenceRequestRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAiEngineEvidenceRequestResponse
func (client *Client) DescribeAiEngineEvidenceRequestWithOptions(request *DescribeAiEngineEvidenceRequestRequest, runtime *dara.RuntimeOptions) (_result *DescribeAiEngineEvidenceRequestResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EventId) {
		query["EventId"] = request.EventId
	}

	if !dara.IsNil(request.EvidenceId) {
		query["EvidenceId"] = request.EvidenceId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Language) {
		query["Language"] = request.Language
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeAiEngineEvidenceRequest"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAiEngineEvidenceRequestResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of an AI Engine evidence request.
//
// Description:
//
// Before calling this operation, make sure that the WAF instance is of the Agentic WAF edition. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the returned Details.AgenticWaf parameter is set to true, the instance is of the Agentic WAF edition. If the instance is not of this edition, upgrade the instance to the Agentic WAF edition.
//
// @param request - DescribeAiEngineEvidenceRequestRequest
//
// @return DescribeAiEngineEvidenceRequestResponse
func (client *Client) DescribeAiEngineEvidenceRequest(request *DescribeAiEngineEvidenceRequestRequest) (_result *DescribeAiEngineEvidenceRequestResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeAiEngineEvidenceRequestResponse{}
	_body, _err := client.DescribeAiEngineEvidenceRequestWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of AI Engine evidence requests.
//
// Description:
//
// Before you call this operation, make sure that the WAF instance is of the Agentic WAF edition. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the returned Details.AgenticWaf parameter is set to true, the instance is of the Agentic WAF edition. If the instance does not support this edition, you can upgrade the instance to the Agentic WAF edition.
//
// @param tmpReq - DescribeAiEngineEvidenceRequestsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAiEngineEvidenceRequestsResponse
func (client *Client) DescribeAiEngineEvidenceRequestsWithOptions(tmpReq *DescribeAiEngineEvidenceRequestsRequest, runtime *dara.RuntimeOptions) (_result *DescribeAiEngineEvidenceRequestsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DescribeAiEngineEvidenceRequestsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Filter) {
		request.FilterShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Filter, dara.String("Filter"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.EventId) {
		query["EventId"] = request.EventId
	}

	if !dara.IsNil(request.FilterShrink) {
		query["Filter"] = request.FilterShrink
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Language) {
		query["Language"] = request.Language
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.SeachValue) {
		query["SeachValue"] = request.SeachValue
	}

	if !dara.IsNil(request.SearchKey) {
		query["SearchKey"] = request.SearchKey
	}

	if !dara.IsNil(request.SortBy) {
		query["SortBy"] = request.SortBy
	}

	if !dara.IsNil(request.SortOrder) {
		query["SortOrder"] = request.SortOrder
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeAiEngineEvidenceRequests"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAiEngineEvidenceRequestsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of AI Engine evidence requests.
//
// Description:
//
// Before you call this operation, make sure that the WAF instance is of the Agentic WAF edition. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the returned Details.AgenticWaf parameter is set to true, the instance is of the Agentic WAF edition. If the instance does not support this edition, you can upgrade the instance to the Agentic WAF edition.
//
// @param request - DescribeAiEngineEvidenceRequestsRequest
//
// @return DescribeAiEngineEvidenceRequestsResponse
func (client *Client) DescribeAiEngineEvidenceRequests(request *DescribeAiEngineEvidenceRequestsRequest) (_result *DescribeAiEngineEvidenceRequestsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeAiEngineEvidenceRequestsResponse{}
	_body, _err := client.DescribeAiEngineEvidenceRequestsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the AI Engine overview data.
//
// Description:
//
// Before calling this operation, ensure that the WAF instance is of the Agentic WAF edition. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the returned Details.AgenticWaf parameter is true, the instance is of the Agentic WAF edition. Otherwise, you can upgrade the instance to the Agentic WAF edition.
//
// @param request - DescribeAiEngineOverviewRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAiEngineOverviewResponse
func (client *Client) DescribeAiEngineOverviewWithOptions(request *DescribeAiEngineOverviewRequest, runtime *dara.RuntimeOptions) (_result *DescribeAiEngineOverviewResponse, _err error) {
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

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeAiEngineOverview"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAiEngineOverviewResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the AI Engine overview data.
//
// Description:
//
// Before calling this operation, ensure that the WAF instance is of the Agentic WAF edition. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the returned Details.AgenticWaf parameter is true, the instance is of the Agentic WAF edition. Otherwise, you can upgrade the instance to the Agentic WAF edition.
//
// @param request - DescribeAiEngineOverviewRequest
//
// @return DescribeAiEngineOverviewResponse
func (client *Client) DescribeAiEngineOverview(request *DescribeAiEngineOverviewRequest) (_result *DescribeAiEngineOverviewResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeAiEngineOverviewResponse{}
	_body, _err := client.DescribeAiEngineOverviewWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries alert banner information.
//
// @param request - DescribeAlarmBannerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAlarmBannerResponse
func (client *Client) DescribeAlarmBannerWithOptions(request *DescribeAlarmBannerRequest, runtime *dara.RuntimeOptions) (_result *DescribeAlarmBannerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeAlarmBanner"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAlarmBannerResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries alert banner information.
//
// @param request - DescribeAlarmBannerRequest
//
// @return DescribeAlarmBannerResponse
func (client *Client) DescribeAlarmBanner(request *DescribeAlarmBannerRequest) (_result *DescribeAlarmBannerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeAlarmBannerResponse{}
	_body, _err := client.DescribeAlarmBannerWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the alert list.
//
// @param request - DescribeAlarmListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAlarmListResponse
func (client *Client) DescribeAlarmListWithOptions(request *DescribeAlarmListRequest, runtime *dara.RuntimeOptions) (_result *DescribeAlarmListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeAlarmList"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAlarmListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the alert list.
//
// @param request - DescribeAlarmListRequest
//
// @return DescribeAlarmListResponse
func (client *Client) DescribeAlarmList(request *DescribeAlarmListRequest) (_result *DescribeAlarmListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeAlarmListResponse{}
	_body, _err := client.DescribeAlarmListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of API security export tasks.
//
// @param request - DescribeApiExportsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeApiExportsResponse
func (client *Client) DescribeApiExportsWithOptions(request *DescribeApiExportsRequest, runtime *dara.RuntimeOptions) (_result *DescribeApiExportsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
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

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeApiExports"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeApiExportsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of API security export tasks.
//
// @param request - DescribeApiExportsRequest
//
// @return DescribeApiExportsResponse
func (client *Client) DescribeApiExports(request *DescribeApiExportsRequest) (_result *DescribeApiExportsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeApiExportsResponse{}
	_body, _err := client.DescribeApiExportsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries statistics on API security risk domain names.
//
// @param request - DescribeApisecAbnormalDomainStatisticRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeApisecAbnormalDomainStatisticResponse
func (client *Client) DescribeApisecAbnormalDomainStatisticWithOptions(request *DescribeApisecAbnormalDomainStatisticRequest, runtime *dara.RuntimeOptions) (_result *DescribeApisecAbnormalDomainStatisticResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.OrderWay) {
		query["OrderWay"] = request.OrderWay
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

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeApisecAbnormalDomainStatistic"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeApisecAbnormalDomainStatisticResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries statistics on API security risk domain names.
//
// @param request - DescribeApisecAbnormalDomainStatisticRequest
//
// @return DescribeApisecAbnormalDomainStatisticResponse
func (client *Client) DescribeApisecAbnormalDomainStatistic(request *DescribeApisecAbnormalDomainStatisticRequest) (_result *DescribeApisecAbnormalDomainStatisticResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeApisecAbnormalDomainStatisticResponse{}
	_body, _err := client.DescribeApisecAbnormalDomainStatisticWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of API security risks.
//
// @param request - DescribeApisecAbnormalsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeApisecAbnormalsResponse
func (client *Client) DescribeApisecAbnormalsWithOptions(request *DescribeApisecAbnormalsRequest, runtime *dara.RuntimeOptions) (_result *DescribeApisecAbnormalsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AbnormalId) {
		query["AbnormalId"] = request.AbnormalId
	}

	if !dara.IsNil(request.AbnormalLevel) {
		query["AbnormalLevel"] = request.AbnormalLevel
	}

	if !dara.IsNil(request.AbnormalTag) {
		query["AbnormalTag"] = request.AbnormalTag
	}

	if !dara.IsNil(request.ApiFormat) {
		query["ApiFormat"] = request.ApiFormat
	}

	if !dara.IsNil(request.ApiId) {
		query["ApiId"] = request.ApiId
	}

	if !dara.IsNil(request.ApiTag) {
		query["ApiTag"] = request.ApiTag
	}

	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MatchedHost) {
		query["MatchedHost"] = request.MatchedHost
	}

	if !dara.IsNil(request.OrderKey) {
		query["OrderKey"] = request.OrderKey
	}

	if !dara.IsNil(request.OrderWay) {
		query["OrderWay"] = request.OrderWay
	}

	if !dara.IsNil(request.Origin) {
		query["Origin"] = request.Origin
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

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.UserStatus) {
		query["UserStatus"] = request.UserStatus
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeApisecAbnormals"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeApisecAbnormalsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of API security risks.
//
// @param request - DescribeApisecAbnormalsRequest
//
// @return DescribeApisecAbnormalsResponse
func (client *Client) DescribeApisecAbnormals(request *DescribeApisecAbnormalsRequest) (_result *DescribeApisecAbnormalsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeApisecAbnormalsResponse{}
	_body, _err := client.DescribeApisecAbnormalsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries API security assets.
//
// @param request - DescribeApisecApiResourcesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeApisecApiResourcesResponse
func (client *Client) DescribeApisecApiResourcesWithOptions(request *DescribeApisecApiResourcesRequest, runtime *dara.RuntimeOptions) (_result *DescribeApisecApiResourcesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApiFormat) {
		query["ApiFormat"] = request.ApiFormat
	}

	if !dara.IsNil(request.ApiId) {
		query["ApiId"] = request.ApiId
	}

	if !dara.IsNil(request.ApiIds) {
		query["ApiIds"] = request.ApiIds
	}

	if !dara.IsNil(request.ApiMethod) {
		query["ApiMethod"] = request.ApiMethod
	}

	if !dara.IsNil(request.ApiStatus) {
		query["ApiStatus"] = request.ApiStatus
	}

	if !dara.IsNil(request.ApiTag) {
		query["ApiTag"] = request.ApiTag
	}

	if !dara.IsNil(request.ApiType) {
		query["ApiType"] = request.ApiType
	}

	if !dara.IsNil(request.AuthFlag) {
		query["AuthFlag"] = request.AuthFlag
	}

	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.Follow) {
		query["Follow"] = request.Follow
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MatchedHost) {
		query["MatchedHost"] = request.MatchedHost
	}

	if !dara.IsNil(request.Note) {
		query["Note"] = request.Note
	}

	if !dara.IsNil(request.OrderKey) {
		query["OrderKey"] = request.OrderKey
	}

	if !dara.IsNil(request.OrderWay) {
		query["OrderWay"] = request.OrderWay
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

	if !dara.IsNil(request.RequestSensitiveType) {
		query["RequestSensitiveType"] = request.RequestSensitiveType
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.SensitiveLevel) {
		query["SensitiveLevel"] = request.SensitiveLevel
	}

	if !dara.IsNil(request.SensitiveType) {
		query["SensitiveType"] = request.SensitiveType
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeApisecApiResources"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeApisecApiResourcesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries API security assets.
//
// @param request - DescribeApisecApiResourcesRequest
//
// @return DescribeApisecApiResourcesResponse
func (client *Client) DescribeApisecApiResources(request *DescribeApisecApiResourcesRequest) (_result *DescribeApisecApiResourcesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeApisecApiResourcesResponse{}
	_body, _err := client.DescribeApisecApiResourcesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the trend of API security API assets.
//
// @param request - DescribeApisecAssetTrendRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeApisecAssetTrendResponse
func (client *Client) DescribeApisecAssetTrendWithOptions(request *DescribeApisecAssetTrendRequest, runtime *dara.RuntimeOptions) (_result *DescribeApisecAssetTrendResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeApisecAssetTrend"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeApisecAssetTrendResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the trend of API security API assets.
//
// @param request - DescribeApisecAssetTrendRequest
//
// @return DescribeApisecAssetTrendResponse
func (client *Client) DescribeApisecAssetTrend(request *DescribeApisecAssetTrendRequest) (_result *DescribeApisecAssetTrendResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeApisecAssetTrendResponse{}
	_body, _err := client.DescribeApisecAssetTrendWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of an API security event.
//
// @param request - DescribeApisecEventDetailRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeApisecEventDetailResponse
func (client *Client) DescribeApisecEventDetailWithOptions(request *DescribeApisecEventDetailRequest, runtime *dara.RuntimeOptions) (_result *DescribeApisecEventDetailResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.DetailType) {
		query["DetailType"] = request.DetailType
	}

	if !dara.IsNil(request.EventId) {
		query["EventId"] = request.EventId
	}

	if !dara.IsNil(request.EventScope) {
		query["EventScope"] = request.EventScope
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeApisecEventDetail"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeApisecEventDetailResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of an API security event.
//
// @param request - DescribeApisecEventDetailRequest
//
// @return DescribeApisecEventDetailResponse
func (client *Client) DescribeApisecEventDetail(request *DescribeApisecEventDetailRequest) (_result *DescribeApisecEventDetailResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeApisecEventDetailResponse{}
	_body, _err := client.DescribeApisecEventDetailWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the domain name statistics of API security events.
//
// @param request - DescribeApisecEventDomainStatisticRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeApisecEventDomainStatisticResponse
func (client *Client) DescribeApisecEventDomainStatisticWithOptions(request *DescribeApisecEventDomainStatisticRequest, runtime *dara.RuntimeOptions) (_result *DescribeApisecEventDomainStatisticResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.OrderWay) {
		query["OrderWay"] = request.OrderWay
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

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeApisecEventDomainStatistic"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeApisecEventDomainStatisticResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the domain name statistics of API security events.
//
// @param request - DescribeApisecEventDomainStatisticRequest
//
// @return DescribeApisecEventDomainStatisticResponse
func (client *Client) DescribeApisecEventDomainStatistic(request *DescribeApisecEventDomainStatisticRequest) (_result *DescribeApisecEventDomainStatisticResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeApisecEventDomainStatisticResponse{}
	_body, _err := client.DescribeApisecEventDomainStatisticWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries API security events.
//
// @param request - DescribeApisecEventsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeApisecEventsResponse
func (client *Client) DescribeApisecEventsWithOptions(request *DescribeApisecEventsRequest, runtime *dara.RuntimeOptions) (_result *DescribeApisecEventsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Account) {
		query["Account"] = request.Account
	}

	if !dara.IsNil(request.ApiFormat) {
		query["ApiFormat"] = request.ApiFormat
	}

	if !dara.IsNil(request.ApiId) {
		query["ApiId"] = request.ApiId
	}

	if !dara.IsNil(request.ApiTag) {
		query["ApiTag"] = request.ApiTag
	}

	if !dara.IsNil(request.AttackIp) {
		query["AttackIp"] = request.AttackIp
	}

	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.EndTs) {
		query["EndTs"] = request.EndTs
	}

	if !dara.IsNil(request.EventId) {
		query["EventId"] = request.EventId
	}

	if !dara.IsNil(request.EventLevel) {
		query["EventLevel"] = request.EventLevel
	}

	if !dara.IsNil(request.EventScope) {
		query["EventScope"] = request.EventScope
	}

	if !dara.IsNil(request.EventTag) {
		query["EventTag"] = request.EventTag
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MatchedHost) {
		query["MatchedHost"] = request.MatchedHost
	}

	if !dara.IsNil(request.OrderKey) {
		query["OrderKey"] = request.OrderKey
	}

	if !dara.IsNil(request.OrderWay) {
		query["OrderWay"] = request.OrderWay
	}

	if !dara.IsNil(request.Origin) {
		query["Origin"] = request.Origin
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

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.StartTs) {
		query["StartTs"] = request.StartTs
	}

	if !dara.IsNil(request.UserStatus) {
		query["UserStatus"] = request.UserStatus
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeApisecEvents"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeApisecEventsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries API security events.
//
// @param request - DescribeApisecEventsRequest
//
// @return DescribeApisecEventsResponse
func (client *Client) DescribeApisecEvents(request *DescribeApisecEventsRequest) (_result *DescribeApisecEventsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeApisecEventsResponse{}
	_body, _err := client.DescribeApisecEventsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries API security sample information.
//
// @param request - DescribeApisecExamplesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeApisecExamplesResponse
func (client *Client) DescribeApisecExamplesWithOptions(request *DescribeApisecExamplesRequest, runtime *dara.RuntimeOptions) (_result *DescribeApisecExamplesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AbnormalTag) {
		query["AbnormalTag"] = request.AbnormalTag
	}

	if !dara.IsNil(request.ApiId) {
		query["ApiId"] = request.ApiId
	}

	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.ExampleType) {
		query["ExampleType"] = request.ExampleType
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RequestSensitiveTypeList) {
		query["RequestSensitiveTypeList"] = request.RequestSensitiveTypeList
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.ResponseSensitiveTypeList) {
		query["ResponseSensitiveTypeList"] = request.ResponseSensitiveTypeList
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeApisecExamples"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeApisecExamplesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries API security sample information.
//
// @param request - DescribeApisecExamplesRequest
//
// @return DescribeApisecExamplesResponse
func (client *Client) DescribeApisecExamples(request *DescribeApisecExamplesRequest) (_result *DescribeApisecExamplesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeApisecExamplesResponse{}
	_body, _err := client.DescribeApisecExamplesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the configurations of API security log subscription.
//
// @param request - DescribeApisecLogDeliveriesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeApisecLogDeliveriesResponse
func (client *Client) DescribeApisecLogDeliveriesWithOptions(request *DescribeApisecLogDeliveriesRequest, runtime *dara.RuntimeOptions) (_result *DescribeApisecLogDeliveriesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeApisecLogDeliveries"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeApisecLogDeliveriesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the configurations of API security log subscription.
//
// @param request - DescribeApisecLogDeliveriesRequest
//
// @return DescribeApisecLogDeliveriesResponse
func (client *Client) DescribeApisecLogDeliveries(request *DescribeApisecLogDeliveriesRequest) (_result *DescribeApisecLogDeliveriesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeApisecLogDeliveriesResponse{}
	_body, _err := client.DescribeApisecLogDeliveriesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of domain names for API security detection.
//
// @param request - DescribeApisecMatchedHostsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeApisecMatchedHostsResponse
func (client *Client) DescribeApisecMatchedHostsWithOptions(request *DescribeApisecMatchedHostsRequest, runtime *dara.RuntimeOptions) (_result *DescribeApisecMatchedHostsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MatchedHost) {
		query["MatchedHost"] = request.MatchedHost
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

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.Type) {
		query["Type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeApisecMatchedHosts"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeApisecMatchedHostsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of domain names for API security detection.
//
// @param request - DescribeApisecMatchedHostsRequest
//
// @return DescribeApisecMatchedHostsResponse
func (client *Client) DescribeApisecMatchedHosts(request *DescribeApisecMatchedHostsRequest) (_result *DescribeApisecMatchedHostsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeApisecMatchedHostsResponse{}
	_body, _err := client.DescribeApisecMatchedHostsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a list of active API security protection object groups.
//
// @param request - DescribeApisecProtectionGroupsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeApisecProtectionGroupsResponse
func (client *Client) DescribeApisecProtectionGroupsWithOptions(request *DescribeApisecProtectionGroupsRequest, runtime *dara.RuntimeOptions) (_result *DescribeApisecProtectionGroupsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApisecStatus) {
		query["ApisecStatus"] = request.ApisecStatus
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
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

	if !dara.IsNil(request.ResourceGroup) {
		query["ResourceGroup"] = request.ResourceGroup
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeApisecProtectionGroups"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeApisecProtectionGroupsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of active API security protection object groups.
//
// @param request - DescribeApisecProtectionGroupsRequest
//
// @return DescribeApisecProtectionGroupsResponse
func (client *Client) DescribeApisecProtectionGroups(request *DescribeApisecProtectionGroupsRequest) (_result *DescribeApisecProtectionGroupsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeApisecProtectionGroupsResponse{}
	_body, _err := client.DescribeApisecProtectionGroupsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of protected objects for which API security protection is enabled.
//
// @param request - DescribeApisecProtectionResourcesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeApisecProtectionResourcesResponse
func (client *Client) DescribeApisecProtectionResourcesWithOptions(request *DescribeApisecProtectionResourcesRequest, runtime *dara.RuntimeOptions) (_result *DescribeApisecProtectionResourcesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApisecStatus) {
		query["ApisecStatus"] = request.ApisecStatus
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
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

	if !dara.IsNil(request.Resource) {
		query["Resource"] = request.Resource
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeApisecProtectionResources"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeApisecProtectionResourcesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of protected objects for which API security protection is enabled.
//
// @param request - DescribeApisecProtectionResourcesRequest
//
// @return DescribeApisecProtectionResourcesResponse
func (client *Client) DescribeApisecProtectionResources(request *DescribeApisecProtectionResourcesRequest) (_result *DescribeApisecProtectionResourcesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeApisecProtectionResourcesResponse{}
	_body, _err := client.DescribeApisecProtectionResourcesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the configuration rules for API security policies.
//
// @param request - DescribeApisecRulesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeApisecRulesResponse
func (client *Client) DescribeApisecRulesWithOptions(request *DescribeApisecRulesRequest, runtime *dara.RuntimeOptions) (_result *DescribeApisecRulesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.Level) {
		query["Level"] = request.Level
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.Origin) {
		query["Origin"] = request.Origin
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

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	if !dara.IsNil(request.Type) {
		query["Type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeApisecRules"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeApisecRulesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the configuration rules for API security policies.
//
// @param request - DescribeApisecRulesRequest
//
// @return DescribeApisecRulesResponse
func (client *Client) DescribeApisecRules(request *DescribeApisecRulesRequest) (_result *DescribeApisecRulesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeApisecRulesResponse{}
	_body, _err := client.DescribeApisecRulesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the data domain statistics for API security sensitive data.
//
// @param request - DescribeApisecSensitiveDomainStatisticRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeApisecSensitiveDomainStatisticResponse
func (client *Client) DescribeApisecSensitiveDomainStatisticWithOptions(request *DescribeApisecSensitiveDomainStatisticRequest, runtime *dara.RuntimeOptions) (_result *DescribeApisecSensitiveDomainStatisticResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.OrderWay) {
		query["OrderWay"] = request.OrderWay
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

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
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
		Action:      dara.String("DescribeApisecSensitiveDomainStatistic"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeApisecSensitiveDomainStatisticResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the data domain statistics for API security sensitive data.
//
// @param request - DescribeApisecSensitiveDomainStatisticRequest
//
// @return DescribeApisecSensitiveDomainStatisticResponse
func (client *Client) DescribeApisecSensitiveDomainStatistic(request *DescribeApisecSensitiveDomainStatisticRequest) (_result *DescribeApisecSensitiveDomainStatisticResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeApisecSensitiveDomainStatisticResponse{}
	_body, _err := client.DescribeApisecSensitiveDomainStatisticWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of Logstores in Simple Log Service.
//
// @param request - DescribeApisecSlsLogStoresRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeApisecSlsLogStoresResponse
func (client *Client) DescribeApisecSlsLogStoresWithOptions(request *DescribeApisecSlsLogStoresRequest, runtime *dara.RuntimeOptions) (_result *DescribeApisecSlsLogStoresResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.LogRegionId) {
		query["LogRegionId"] = request.LogRegionId
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeApisecSlsLogStores"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeApisecSlsLogStoresResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of Logstores in Simple Log Service.
//
// @param request - DescribeApisecSlsLogStoresRequest
//
// @return DescribeApisecSlsLogStoresResponse
func (client *Client) DescribeApisecSlsLogStores(request *DescribeApisecSlsLogStoresRequest) (_result *DescribeApisecSlsLogStoresResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeApisecSlsLogStoresResponse{}
	_body, _err := client.DescribeApisecSlsLogStoresWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of Simple Log Service projects.
//
// @param request - DescribeApisecSlsProjectsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeApisecSlsProjectsResponse
func (client *Client) DescribeApisecSlsProjectsWithOptions(request *DescribeApisecSlsProjectsRequest, runtime *dara.RuntimeOptions) (_result *DescribeApisecSlsProjectsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.LogRegionId) {
		query["LogRegionId"] = request.LogRegionId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeApisecSlsProjects"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeApisecSlsProjectsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of Simple Log Service projects.
//
// @param request - DescribeApisecSlsProjectsRequest
//
// @return DescribeApisecSlsProjectsResponse
func (client *Client) DescribeApisecSlsProjects(request *DescribeApisecSlsProjectsRequest) (_result *DescribeApisecSlsProjectsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeApisecSlsProjectsResponse{}
	_body, _err := client.DescribeApisecSlsProjectsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries statistics for API security risks or security events.
//
// @param request - DescribeApisecStatisticsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeApisecStatisticsResponse
func (client *Client) DescribeApisecStatisticsWithOptions(request *DescribeApisecStatisticsRequest, runtime *dara.RuntimeOptions) (_result *DescribeApisecStatisticsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.Type) {
		query["Type"] = request.Type
	}

	if !dara.IsNil(request.UserStatusList) {
		query["UserStatusList"] = request.UserStatusList
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeApisecStatistics"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeApisecStatisticsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries statistics for API security risks or security events.
//
// @param request - DescribeApisecStatisticsRequest
//
// @return DescribeApisecStatisticsResponse
func (client *Client) DescribeApisecStatistics(request *DescribeApisecStatisticsRequest) (_result *DescribeApisecStatisticsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeApisecStatisticsResponse{}
	_body, _err := client.DescribeApisecStatisticsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the protection suggestions for API assets.
//
// @param request - DescribeApisecSuggestionsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeApisecSuggestionsResponse
func (client *Client) DescribeApisecSuggestionsWithOptions(request *DescribeApisecSuggestionsRequest, runtime *dara.RuntimeOptions) (_result *DescribeApisecSuggestionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApiId) {
		query["ApiId"] = request.ApiId
	}

	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeApisecSuggestions"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeApisecSuggestionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the protection suggestions for API assets.
//
// @param request - DescribeApisecSuggestionsRequest
//
// @return DescribeApisecSuggestionsResponse
func (client *Client) DescribeApisecSuggestions(request *DescribeApisecSuggestionsRequest) (_result *DescribeApisecSuggestionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeApisecSuggestionsResponse{}
	_body, _err := client.DescribeApisecSuggestionsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries user operation records for API security of Web Application Firewall (WAF).
//
// @param request - DescribeApisecUserOperationsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeApisecUserOperationsResponse
func (client *Client) DescribeApisecUserOperationsWithOptions(request *DescribeApisecUserOperationsRequest, runtime *dara.RuntimeOptions) (_result *DescribeApisecUserOperationsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ObjectId) {
		query["ObjectId"] = request.ObjectId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.Type) {
		query["Type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeApisecUserOperations"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeApisecUserOperationsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries user operation records for API security of Web Application Firewall (WAF).
//
// @param request - DescribeApisecUserOperationsRequest
//
// @return DescribeApisecUserOperationsResponse
func (client *Client) DescribeApisecUserOperations(request *DescribeApisecUserOperationsRequest) (_result *DescribeApisecUserOperationsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeApisecUserOperationsResponse{}
	_body, _err := client.DescribeApisecUserOperationsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the change records of rules in a rule library by using paging.
//
// @param request - DescribeBaseRuleChangeLogRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeBaseRuleChangeLogResponse
func (client *Client) DescribeBaseRuleChangeLogWithOptions(request *DescribeBaseRuleChangeLogRequest, runtime *dara.RuntimeOptions) (_result *DescribeBaseRuleChangeLogResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Category) {
		query["Category"] = request.Category
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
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

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeBaseRuleChangeLog"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeBaseRuleChangeLogResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the change records of rules in a rule library by using paging.
//
// @param request - DescribeBaseRuleChangeLogRequest
//
// @return DescribeBaseRuleChangeLogResponse
func (client *Client) DescribeBaseRuleChangeLog(request *DescribeBaseRuleChangeLogRequest) (_result *DescribeBaseRuleChangeLogResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeBaseRuleChangeLogResponse{}
	_body, _err := client.DescribeBaseRuleChangeLogWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the system rules for web core protection.
//
// @param request - DescribeBaseSystemRulesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeBaseSystemRulesResponse
func (client *Client) DescribeBaseSystemRulesWithOptions(request *DescribeBaseSystemRulesRequest, runtime *dara.RuntimeOptions) (_result *DescribeBaseSystemRulesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Category) {
		query["Category"] = request.Category
	}

	if !dara.IsNil(request.DetectType) {
		query["DetectType"] = request.DetectType
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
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

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.RiskLevel) {
		query["RiskLevel"] = request.RiskLevel
	}

	if !dara.IsNil(request.RuleAction) {
		query["RuleAction"] = request.RuleAction
	}

	if !dara.IsNil(request.RuleId) {
		query["RuleId"] = request.RuleId
	}

	if !dara.IsNil(request.RuleIds) {
		query["RuleIds"] = request.RuleIds
	}

	if !dara.IsNil(request.RuleName) {
		query["RuleName"] = request.RuleName
	}

	if !dara.IsNil(request.RuleStatus) {
		query["RuleStatus"] = request.RuleStatus
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeBaseSystemRules"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeBaseSystemRulesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the system rules for web core protection.
//
// @param request - DescribeBaseSystemRulesRequest
//
// @return DescribeBaseSystemRulesResponse
func (client *Client) DescribeBaseSystemRules(request *DescribeBaseSystemRulesRequest) (_result *DescribeBaseSystemRulesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeBaseSystemRulesResponse{}
	_body, _err := client.DescribeBaseSystemRulesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the AppKey for bot management.
//
// @param request - DescribeBotAppKeyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeBotAppKeyResponse
func (client *Client) DescribeBotAppKeyWithOptions(request *DescribeBotAppKeyRequest, runtime *dara.RuntimeOptions) (_result *DescribeBotAppKeyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.KeyVersion) {
		query["KeyVersion"] = request.KeyVersion
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeBotAppKey"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeBotAppKeyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the AppKey for bot management.
//
// @param request - DescribeBotAppKeyRequest
//
// @return DescribeBotAppKeyResponse
func (client *Client) DescribeBotAppKey(request *DescribeBotAppKeyRequest) (_result *DescribeBotAppKeyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeBotAppKeyResponse{}
	_body, _err := client.DescribeBotAppKeyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the information about bot management rule labels.
//
// @param request - DescribeBotRuleLabelsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeBotRuleLabelsResponse
func (client *Client) DescribeBotRuleLabelsWithOptions(request *DescribeBotRuleLabelsRequest, runtime *dara.RuntimeOptions) (_result *DescribeBotRuleLabelsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.LabelType) {
		query["LabelType"] = request.LabelType
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.SubScene) {
		query["SubScene"] = request.SubScene
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeBotRuleLabels"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeBotRuleLabelsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the information about bot management rule labels.
//
// @param request - DescribeBotRuleLabelsRequest
//
// @return DescribeBotRuleLabelsResponse
func (client *Client) DescribeBotRuleLabels(request *DescribeBotRuleLabelsRequest) (_result *DescribeBotRuleLabelsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeBotRuleLabelsResponse{}
	_body, _err := client.DescribeBotRuleLabelsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of a certificate, such as the certificate name, expiration time, issuance time, and associated domain name.
//
// @param request - DescribeCertDetailRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeCertDetailResponse
func (client *Client) DescribeCertDetailWithOptions(request *DescribeCertDetailRequest, runtime *dara.RuntimeOptions) (_result *DescribeCertDetailResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CertIdentifier) {
		query["CertIdentifier"] = request.CertIdentifier
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeCertDetail"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeCertDetailResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a certificate, such as the certificate name, expiration time, issuance time, and associated domain name.
//
// @param request - DescribeCertDetailRequest
//
// @return DescribeCertDetailResponse
func (client *Client) DescribeCertDetail(request *DescribeCertDetailRequest) (_result *DescribeCertDetailResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeCertDetailResponse{}
	_body, _err := client.DescribeCertDetailWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the certificate list of a user.
//
// @param request - DescribeCertsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeCertsResponse
func (client *Client) DescribeCertsWithOptions(request *DescribeCertsRequest, runtime *dara.RuntimeOptions) (_result *DescribeCertsResponse, _err error) {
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

	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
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

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeCerts"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeCertsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the certificate list of a user.
//
// @param request - DescribeCertsRequest
//
// @return DescribeCertsResponse
func (client *Client) DescribeCerts(request *DescribeCertsRequest) (_result *DescribeCertsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeCertsResponse{}
	_body, _err := client.DescribeCertsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the billing module information of WAF.
//
// @param request - DescribeChargeModuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeChargeModuleResponse
func (client *Client) DescribeChargeModuleWithOptions(request *DescribeChargeModuleRequest, runtime *dara.RuntimeOptions) (_result *DescribeChargeModuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ChargeUnit) {
		query["ChargeUnit"] = request.ChargeUnit
	}

	if !dara.IsNil(request.PayType) {
		query["PayType"] = request.PayType
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeChargeModule"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeChargeModuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the billing module information of WAF.
//
// @param request - DescribeChargeModuleRequest
//
// @return DescribeChargeModuleResponse
func (client *Client) DescribeChargeModule(request *DescribeChargeModuleRequest) (_result *DescribeChargeModuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeChargeModuleResponse{}
	_body, _err := client.DescribeChargeModuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the pricing results of WAF billing modules.
//
// @param request - DescribeChargeResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeChargeResultResponse
func (client *Client) DescribeChargeResultWithOptions(request *DescribeChargeResultRequest, runtime *dara.RuntimeOptions) (_result *DescribeChargeResultResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ChargeCycle) {
		query["ChargeCycle"] = request.ChargeCycle
	}

	if !dara.IsNil(request.ChargeModules) {
		query["ChargeModules"] = request.ChargeModules
	}

	if !dara.IsNil(request.ChargeUnit) {
		query["ChargeUnit"] = request.ChargeUnit
	}

	if !dara.IsNil(request.PayType) {
		query["PayType"] = request.PayType
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeChargeResult"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeChargeResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the pricing results of WAF billing modules.
//
// @param request - DescribeChargeResultRequest
//
// @return DescribeChargeResultResponse
func (client *Client) DescribeChargeResult(request *DescribeChargeResultRequest) (_result *DescribeChargeResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeChargeResultResponse{}
	_body, _err := client.DescribeChargeResultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the port details of cloud service instances that are connected to WAF.
//
// @param request - DescribeCloudResourceAccessPortDetailsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeCloudResourceAccessPortDetailsResponse
func (client *Client) DescribeCloudResourceAccessPortDetailsWithOptions(request *DescribeCloudResourceAccessPortDetailsRequest, runtime *dara.RuntimeOptions) (_result *DescribeCloudResourceAccessPortDetailsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Port) {
		query["Port"] = request.Port
	}

	if !dara.IsNil(request.Protocol) {
		query["Protocol"] = request.Protocol
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceInstanceId) {
		query["ResourceInstanceId"] = request.ResourceInstanceId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.ResourceProduct) {
		query["ResourceProduct"] = request.ResourceProduct
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeCloudResourceAccessPortDetails"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeCloudResourceAccessPortDetailsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the port details of cloud service instances that are connected to WAF.
//
// @param request - DescribeCloudResourceAccessPortDetailsRequest
//
// @return DescribeCloudResourceAccessPortDetailsResponse
func (client *Client) DescribeCloudResourceAccessPortDetails(request *DescribeCloudResourceAccessPortDetailsRequest) (_result *DescribeCloudResourceAccessPortDetailsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeCloudResourceAccessPortDetailsResponse{}
	_body, _err := client.DescribeCloudResourceAccessPortDetailsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the ports of cloud service instances that are added to WAF. Only ECS and CLB instances are supported.
//
// @param request - DescribeCloudResourceAccessedPortsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeCloudResourceAccessedPortsResponse
func (client *Client) DescribeCloudResourceAccessedPortsWithOptions(request *DescribeCloudResourceAccessedPortsRequest, runtime *dara.RuntimeOptions) (_result *DescribeCloudResourceAccessedPortsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceInstanceId) {
		query["ResourceInstanceId"] = request.ResourceInstanceId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeCloudResourceAccessedPorts"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeCloudResourceAccessedPortsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the ports of cloud service instances that are added to WAF. Only ECS and CLB instances are supported.
//
// @param request - DescribeCloudResourceAccessedPortsRequest
//
// @return DescribeCloudResourceAccessedPortsResponse
func (client *Client) DescribeCloudResourceAccessedPorts(request *DescribeCloudResourceAccessedPortsRequest) (_result *DescribeCloudResourceAccessedPortsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeCloudResourceAccessedPortsResponse{}
	_body, _err := client.DescribeCloudResourceAccessedPortsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of resources onboarded to WAF in cloud native mode.
//
// @param request - DescribeCloudResourceListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeCloudResourceListResponse
func (client *Client) DescribeCloudResourceListWithOptions(request *DescribeCloudResourceListRequest, runtime *dara.RuntimeOptions) (_result *DescribeCloudResourceListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CloudResourceId) {
		query["CloudResourceId"] = request.CloudResourceId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.OwnerUserId) {
		query["OwnerUserId"] = request.OwnerUserId
	}

	if !dara.IsNil(request.Port) {
		query["Port"] = request.Port
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceDomain) {
		query["ResourceDomain"] = request.ResourceDomain
	}

	if !dara.IsNil(request.ResourceInstanceId) {
		query["ResourceInstanceId"] = request.ResourceInstanceId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.ResourceProduct) {
		query["ResourceProduct"] = request.ResourceProduct
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeCloudResourceList"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeCloudResourceListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of resources onboarded to WAF in cloud native mode.
//
// @param request - DescribeCloudResourceListRequest
//
// @return DescribeCloudResourceListResponse
func (client *Client) DescribeCloudResourceList(request *DescribeCloudResourceListRequest) (_result *DescribeCloudResourceListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeCloudResourceListResponse{}
	_body, _err := client.DescribeCloudResourceListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of cloud services added to Web Application Firewall (WAF).
//
// @param request - DescribeCloudResourcesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeCloudResourcesResponse
func (client *Client) DescribeCloudResourcesWithOptions(request *DescribeCloudResourcesRequest, runtime *dara.RuntimeOptions) (_result *DescribeCloudResourcesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.OwnerUserId) {
		query["OwnerUserId"] = request.OwnerUserId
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

	if !dara.IsNil(request.ResourceDomain) {
		query["ResourceDomain"] = request.ResourceDomain
	}

	if !dara.IsNil(request.ResourceFunction) {
		query["ResourceFunction"] = request.ResourceFunction
	}

	if !dara.IsNil(request.ResourceInstanceId) {
		query["ResourceInstanceId"] = request.ResourceInstanceId
	}

	if !dara.IsNil(request.ResourceInstanceName) {
		query["ResourceInstanceName"] = request.ResourceInstanceName
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.ResourceName) {
		query["ResourceName"] = request.ResourceName
	}

	if !dara.IsNil(request.ResourceProduct) {
		query["ResourceProduct"] = request.ResourceProduct
	}

	if !dara.IsNil(request.ResourceRegionId) {
		query["ResourceRegionId"] = request.ResourceRegionId
	}

	if !dara.IsNil(request.ResourceRouteName) {
		query["ResourceRouteName"] = request.ResourceRouteName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeCloudResources"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeCloudResourcesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of cloud services added to Web Application Firewall (WAF).
//
// @param request - DescribeCloudResourcesRequest
//
// @return DescribeCloudResourcesResponse
func (client *Client) DescribeCloudResources(request *DescribeCloudResourcesRequest) (_result *DescribeCloudResourcesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeCloudResourcesResponse{}
	_body, _err := client.DescribeCloudResourcesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the total number of domain names that are added to WAF, including domain names added through CNAME and hybrid cloud access.
//
// @param request - DescribeCnameCountRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeCnameCountResponse
func (client *Client) DescribeCnameCountWithOptions(request *DescribeCnameCountRequest, runtime *dara.RuntimeOptions) (_result *DescribeCnameCountResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeCnameCount"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeCnameCountResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the total number of domain names that are added to WAF, including domain names added through CNAME and hybrid cloud access.
//
// @param request - DescribeCnameCountRequest
//
// @return DescribeCnameCountResponse
func (client *Client) DescribeCnameCount(request *DescribeCnameCountRequest) (_result *DescribeCnameCountResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeCnameCountResponse{}
	_body, _err := client.DescribeCnameCountWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries all log fields supported by Simple Log Service for WAF.
//
// @param tmpReq - DescribeCommonLogFieldsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeCommonLogFieldsResponse
func (client *Client) DescribeCommonLogFieldsWithOptions(tmpReq *DescribeCommonLogFieldsRequest, runtime *dara.RuntimeOptions) (_result *DescribeCommonLogFieldsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DescribeCommonLogFieldsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.LogKeyList) {
		request.LogKeyListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.LogKeyList, dara.String("LogKeyList"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.IsDefault) {
		query["IsDefault"] = request.IsDefault
	}

	if !dara.IsNil(request.IsRequired) {
		query["IsRequired"] = request.IsRequired
	}

	if !dara.IsNil(request.LogKeyListShrink) {
		query["LogKeyList"] = request.LogKeyListShrink
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeCommonLogFields"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeCommonLogFieldsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries all log fields supported by Simple Log Service for WAF.
//
// @param request - DescribeCommonLogFieldsRequest
//
// @return DescribeCommonLogFieldsResponse
func (client *Client) DescribeCommonLogFields(request *DescribeCommonLogFieldsRequest) (_result *DescribeCommonLogFieldsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeCommonLogFieldsResponse{}
	_body, _err := client.DescribeCommonLogFieldsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Describes the compilation result of a custom regular expression rule.
//
// @param request - DescribeCustomBaseRuleCompileResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeCustomBaseRuleCompileResultResponse
func (client *Client) DescribeCustomBaseRuleCompileResultWithOptions(request *DescribeCustomBaseRuleCompileResultRequest, runtime *dara.RuntimeOptions) (_result *DescribeCustomBaseRuleCompileResultResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeCustomBaseRuleCompileResult"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeCustomBaseRuleCompileResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Describes the compilation result of a custom regular expression rule.
//
// @param request - DescribeCustomBaseRuleCompileResultRequest
//
// @return DescribeCustomBaseRuleCompileResultResponse
func (client *Client) DescribeCustomBaseRuleCompileResult(request *DescribeCustomBaseRuleCompileResultRequest) (_result *DescribeCustomBaseRuleCompileResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeCustomBaseRuleCompileResultResponse{}
	_body, _err := client.DescribeCustomBaseRuleCompileResultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries whether the current WAF instance is under a DDoS attack.
//
// @param request - DescribeDDoSStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDDoSStatusResponse
func (client *Client) DescribeDDoSStatusWithOptions(request *DescribeDDoSStatusRequest, runtime *dara.RuntimeOptions) (_result *DescribeDDoSStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDDoSStatus"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDDoSStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries whether the current WAF instance is under a DDoS attack.
//
// @param request - DescribeDDoSStatusRequest
//
// @return DescribeDDoSStatusResponse
func (client *Client) DescribeDDoSStatus(request *DescribeDDoSStatusRequest) (_result *DescribeDDoSStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDDoSStatusResponse{}
	_body, _err := client.DescribeDDoSStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the default SSL/TLS settings.
//
// @param request - DescribeDefaultHttpsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDefaultHttpsResponse
func (client *Client) DescribeDefaultHttpsWithOptions(request *DescribeDefaultHttpsRequest, runtime *dara.RuntimeOptions) (_result *DescribeDefaultHttpsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDefaultHttps"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDefaultHttpsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the default SSL/TLS settings.
//
// @param request - DescribeDefaultHttpsRequest
//
// @return DescribeDefaultHttpsResponse
func (client *Client) DescribeDefaultHttps(request *DescribeDefaultHttpsRequest) (_result *DescribeDefaultHttpsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDefaultHttpsResponse{}
	_body, _err := client.DescribeDefaultHttpsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the protection objects to associate with a protection group by using a paged query with paging.
//
// @param request - DescribeDefenseGroupValidResourcesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDefenseGroupValidResourcesResponse
func (client *Client) DescribeDefenseGroupValidResourcesWithOptions(request *DescribeDefenseGroupValidResourcesRequest, runtime *dara.RuntimeOptions) (_result *DescribeDefenseGroupValidResourcesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GroupName) {
		query["GroupName"] = request.GroupName
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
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

	if !dara.IsNil(request.Resource) {
		query["Resource"] = request.Resource
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDefenseGroupValidResources"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDefenseGroupValidResourcesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the protection objects to associate with a protection group by using a paged query with paging.
//
// @param request - DescribeDefenseGroupValidResourcesRequest
//
// @return DescribeDefenseGroupValidResourcesResponse
func (client *Client) DescribeDefenseGroupValidResources(request *DescribeDefenseGroupValidResourcesRequest) (_result *DescribeDefenseGroupValidResourcesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDefenseGroupValidResourcesResponse{}
	_body, _err := client.DescribeDefenseGroupValidResourcesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a single protected object.
//
// @param request - DescribeDefenseResourceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDefenseResourceResponse
func (client *Client) DescribeDefenseResourceWithOptions(request *DescribeDefenseResourceRequest, runtime *dara.RuntimeOptions) (_result *DescribeDefenseResourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Resource) {
		query["Resource"] = request.Resource
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDefenseResource"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDefenseResourceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a single protected object.
//
// @param request - DescribeDefenseResourceRequest
//
// @return DescribeDefenseResourceResponse
func (client *Client) DescribeDefenseResource(request *DescribeDefenseResourceRequest) (_result *DescribeDefenseResourceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDefenseResourceResponse{}
	_body, _err := client.DescribeDefenseResourceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details of a protected object group.
//
// @param request - DescribeDefenseResourceGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDefenseResourceGroupResponse
func (client *Client) DescribeDefenseResourceGroupWithOptions(request *DescribeDefenseResourceGroupRequest, runtime *dara.RuntimeOptions) (_result *DescribeDefenseResourceGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GroupName) {
		query["GroupName"] = request.GroupName
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDefenseResourceGroup"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDefenseResourceGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of a protected object group.
//
// @param request - DescribeDefenseResourceGroupRequest
//
// @return DescribeDefenseResourceGroupResponse
func (client *Client) DescribeDefenseResourceGroup(request *DescribeDefenseResourceGroupRequest) (_result *DescribeDefenseResourceGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDefenseResourceGroupResponse{}
	_body, _err := client.DescribeDefenseResourceGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the names of protected object groups.
//
// @param request - DescribeDefenseResourceGroupNamesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDefenseResourceGroupNamesResponse
func (client *Client) DescribeDefenseResourceGroupNamesWithOptions(request *DescribeDefenseResourceGroupNamesRequest, runtime *dara.RuntimeOptions) (_result *DescribeDefenseResourceGroupNamesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GroupNameLike) {
		query["GroupNameLike"] = request.GroupNameLike
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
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

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDefenseResourceGroupNames"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDefenseResourceGroupNamesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the names of protected object groups.
//
// @param request - DescribeDefenseResourceGroupNamesRequest
//
// @return DescribeDefenseResourceGroupNamesResponse
func (client *Client) DescribeDefenseResourceGroupNames(request *DescribeDefenseResourceGroupNamesRequest) (_result *DescribeDefenseResourceGroupNamesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDefenseResourceGroupNamesResponse{}
	_body, _err := client.DescribeDefenseResourceGroupNamesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves information about protected object groups using pagination.
//
// @param request - DescribeDefenseResourceGroupsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDefenseResourceGroupsResponse
func (client *Client) DescribeDefenseResourceGroupsWithOptions(request *DescribeDefenseResourceGroupsRequest, runtime *dara.RuntimeOptions) (_result *DescribeDefenseResourceGroupsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GroupNameLike) {
		query["GroupNameLike"] = request.GroupNameLike
	}

	if !dara.IsNil(request.GroupNames) {
		query["GroupNames"] = request.GroupNames
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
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

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDefenseResourceGroups"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDefenseResourceGroupsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves information about protected object groups using pagination.
//
// @param request - DescribeDefenseResourceGroupsRequest
//
// @return DescribeDefenseResourceGroupsResponse
func (client *Client) DescribeDefenseResourceGroups(request *DescribeDefenseResourceGroupsRequest) (_result *DescribeDefenseResourceGroupsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDefenseResourceGroupsResponse{}
	_body, _err := client.DescribeDefenseResourceGroupsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a pagination query to retrieve the names of protected objects.
//
// @param request - DescribeDefenseResourceNamesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDefenseResourceNamesResponse
func (client *Client) DescribeDefenseResourceNamesWithOptions(request *DescribeDefenseResourceNamesRequest, runtime *dara.RuntimeOptions) (_result *DescribeDefenseResourceNamesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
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

	if !dara.IsNil(request.Resource) {
		query["Resource"] = request.Resource
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDefenseResourceNames"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDefenseResourceNamesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a pagination query to retrieve the names of protected objects.
//
// @param request - DescribeDefenseResourceNamesRequest
//
// @return DescribeDefenseResourceNamesResponse
func (client *Client) DescribeDefenseResourceNames(request *DescribeDefenseResourceNamesRequest) (_result *DescribeDefenseResourceNamesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDefenseResourceNamesResponse{}
	_body, _err := client.DescribeDefenseResourceNamesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the asset owner account of a protected object in a multi-account management feature scenario.
//
// Description:
//
// Before calling this operation, make sure that a WAF instance already exists under the current Alibaba Cloud account. Call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the InstanceId parameter in the response has a value (in the format of waf_v2_public_cn********60f), the instance exists. If no instance exists, call the [CreatePostpaidInstance](https://help.aliyun.com/document_detail/2773874.html) operation to create a pay-as-you-go instance, or log on to the WAF console to purchase an instance.
//
// @param request - DescribeDefenseResourceOwnerUidRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDefenseResourceOwnerUidResponse
func (client *Client) DescribeDefenseResourceOwnerUidWithOptions(request *DescribeDefenseResourceOwnerUidRequest, runtime *dara.RuntimeOptions) (_result *DescribeDefenseResourceOwnerUidResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.ResourceNames) {
		query["ResourceNames"] = request.ResourceNames
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDefenseResourceOwnerUid"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDefenseResourceOwnerUidResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the asset owner account of a protected object in a multi-account management feature scenario.
//
// Description:
//
// Before calling this operation, make sure that a WAF instance already exists under the current Alibaba Cloud account. Call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the InstanceId parameter in the response has a value (in the format of waf_v2_public_cn********60f), the instance exists. If no instance exists, call the [CreatePostpaidInstance](https://help.aliyun.com/document_detail/2773874.html) operation to create a pay-as-you-go instance, or log on to the WAF console to purchase an instance.
//
// @param request - DescribeDefenseResourceOwnerUidRequest
//
// @return DescribeDefenseResourceOwnerUidResponse
func (client *Client) DescribeDefenseResourceOwnerUid(request *DescribeDefenseResourceOwnerUidRequest) (_result *DescribeDefenseResourceOwnerUidResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDefenseResourceOwnerUidResponse{}
	_body, _err := client.DescribeDefenseResourceOwnerUidWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the protection templates of a protected object or protected object group.
//
// @param request - DescribeDefenseResourceTemplatesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDefenseResourceTemplatesResponse
func (client *Client) DescribeDefenseResourceTemplatesWithOptions(request *DescribeDefenseResourceTemplatesRequest, runtime *dara.RuntimeOptions) (_result *DescribeDefenseResourceTemplatesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Resource) {
		query["Resource"] = request.Resource
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.RuleId) {
		query["RuleId"] = request.RuleId
	}

	if !dara.IsNil(request.RuleName) {
		query["RuleName"] = request.RuleName
	}

	if !dara.IsNil(request.RuleType) {
		query["RuleType"] = request.RuleType
	}

	if !dara.IsNil(request.TemplateName) {
		query["TemplateName"] = request.TemplateName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDefenseResourceTemplates"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDefenseResourceTemplatesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the protection templates of a protected object or protected object group.
//
// @param request - DescribeDefenseResourceTemplatesRequest
//
// @return DescribeDefenseResourceTemplatesResponse
func (client *Client) DescribeDefenseResourceTemplates(request *DescribeDefenseResourceTemplatesRequest) (_result *DescribeDefenseResourceTemplatesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDefenseResourceTemplatesResponse{}
	_body, _err := client.DescribeDefenseResourceTemplatesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a paged query of protected objects by using paging.
//
// @param request - DescribeDefenseResourcesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDefenseResourcesResponse
func (client *Client) DescribeDefenseResourcesWithOptions(request *DescribeDefenseResourcesRequest, runtime *dara.RuntimeOptions) (_result *DescribeDefenseResourcesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Query) {
		query["Query"] = request.Query
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.Tag) {
		query["Tag"] = request.Tag
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDefenseResources"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDefenseResourcesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paged query of protected objects by using paging.
//
// @param request - DescribeDefenseResourcesRequest
//
// @return DescribeDefenseResourcesResponse
func (client *Client) DescribeDefenseResources(request *DescribeDefenseResourcesRequest) (_result *DescribeDefenseResourcesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDefenseResourcesResponse{}
	_body, _err := client.DescribeDefenseResourcesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a single protection rule.
//
// @param request - DescribeDefenseRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDefenseRuleResponse
func (client *Client) DescribeDefenseRuleWithOptions(request *DescribeDefenseRuleRequest, runtime *dara.RuntimeOptions) (_result *DescribeDefenseRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DefenseType) {
		query["DefenseType"] = request.DefenseType
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Resource) {
		query["Resource"] = request.Resource
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.RuleId) {
		query["RuleId"] = request.RuleId
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDefenseRule"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDefenseRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a single protection rule.
//
// @param request - DescribeDefenseRuleRequest
//
// @return DescribeDefenseRuleResponse
func (client *Client) DescribeDefenseRule(request *DescribeDefenseRuleRequest) (_result *DescribeDefenseRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDefenseRuleResponse{}
	_body, _err := client.DescribeDefenseRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the statistics of rules in a specified Web Application Firewall (WAF) protection module.
//
// Description:
//
// This operation queries the rule statistics of protection templates in the Bot Management (bot_manager) and Web Core Protection (waf_base) scenarios.
//
// @param request - DescribeDefenseRuleStatisticsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDefenseRuleStatisticsResponse
func (client *Client) DescribeDefenseRuleStatisticsWithOptions(request *DescribeDefenseRuleStatisticsRequest, runtime *dara.RuntimeOptions) (_result *DescribeDefenseRuleStatisticsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FourthKey) {
		query["FourthKey"] = request.FourthKey
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.PrimaryKey) {
		query["PrimaryKey"] = request.PrimaryKey
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.SecondaryKey) {
		query["SecondaryKey"] = request.SecondaryKey
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	if !dara.IsNil(request.ThirdKey) {
		query["ThirdKey"] = request.ThirdKey
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDefenseRuleStatistics"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDefenseRuleStatisticsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the statistics of rules in a specified Web Application Firewall (WAF) protection module.
//
// Description:
//
// This operation queries the rule statistics of protection templates in the Bot Management (bot_manager) and Web Core Protection (waf_base) scenarios.
//
// @param request - DescribeDefenseRuleStatisticsRequest
//
// @return DescribeDefenseRuleStatisticsResponse
func (client *Client) DescribeDefenseRuleStatistics(request *DescribeDefenseRuleStatisticsRequest) (_result *DescribeDefenseRuleStatisticsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDefenseRuleStatisticsResponse{}
	_body, _err := client.DescribeDefenseRuleStatisticsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a paginated list of protection rules.
//
// @param request - DescribeDefenseRulesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDefenseRulesResponse
func (client *Client) DescribeDefenseRulesWithOptions(request *DescribeDefenseRulesRequest, runtime *dara.RuntimeOptions) (_result *DescribeDefenseRulesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DefenseType) {
		query["DefenseType"] = request.DefenseType
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Query) {
		query["Query"] = request.Query
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.RuleType) {
		query["RuleType"] = request.RuleType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDefenseRules"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDefenseRulesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a paginated list of protection rules.
//
// @param request - DescribeDefenseRulesRequest
//
// @return DescribeDefenseRulesResponse
func (client *Client) DescribeDefenseRules(request *DescribeDefenseRulesRequest) (_result *DescribeDefenseRulesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDefenseRulesResponse{}
	_body, _err := client.DescribeDefenseRulesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the protection settings for user protection scenarios.
//
// @param request - DescribeDefenseSceneConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDefenseSceneConfigResponse
func (client *Client) DescribeDefenseSceneConfigWithOptions(request *DescribeDefenseSceneConfigRequest, runtime *dara.RuntimeOptions) (_result *DescribeDefenseSceneConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConfigKey) {
		query["ConfigKey"] = request.ConfigKey
	}

	if !dara.IsNil(request.DefenseScene) {
		query["DefenseScene"] = request.DefenseScene
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDefenseSceneConfig"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDefenseSceneConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the protection settings for user protection scenarios.
//
// @param request - DescribeDefenseSceneConfigRequest
//
// @return DescribeDefenseSceneConfigResponse
func (client *Client) DescribeDefenseSceneConfig(request *DescribeDefenseSceneConfigRequest) (_result *DescribeDefenseSceneConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDefenseSceneConfigResponse{}
	_body, _err := client.DescribeDefenseSceneConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a single protection template.
//
// @param request - DescribeDefenseTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDefenseTemplateResponse
func (client *Client) DescribeDefenseTemplateWithOptions(request *DescribeDefenseTemplateRequest, runtime *dara.RuntimeOptions) (_result *DescribeDefenseTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDefenseTemplate"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDefenseTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a single protection template.
//
// @param request - DescribeDefenseTemplateRequest
//
// @return DescribeDefenseTemplateResponse
func (client *Client) DescribeDefenseTemplate(request *DescribeDefenseTemplateRequest) (_result *DescribeDefenseTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDefenseTemplateResponse{}
	_body, _err := client.DescribeDefenseTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the names of protected object groups that can be associated with a specific protection template.
//
// @param request - DescribeDefenseTemplateValidGroupsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDefenseTemplateValidGroupsResponse
func (client *Client) DescribeDefenseTemplateValidGroupsWithOptions(request *DescribeDefenseTemplateValidGroupsRequest, runtime *dara.RuntimeOptions) (_result *DescribeDefenseTemplateValidGroupsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DefenseScene) {
		query["DefenseScene"] = request.DefenseScene
	}

	if !dara.IsNil(request.GroupName) {
		query["GroupName"] = request.GroupName
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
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

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDefenseTemplateValidGroups"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDefenseTemplateValidGroupsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the names of protected object groups that can be associated with a specific protection template.
//
// @param request - DescribeDefenseTemplateValidGroupsRequest
//
// @return DescribeDefenseTemplateValidGroupsResponse
func (client *Client) DescribeDefenseTemplateValidGroups(request *DescribeDefenseTemplateValidGroupsRequest) (_result *DescribeDefenseTemplateValidGroupsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDefenseTemplateValidGroupsResponse{}
	_body, _err := client.DescribeDefenseTemplateValidGroupsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of protected objects pending to take effect for a protection template by using paging in a paged query.
//
// @param request - DescribeDefenseTemplateValidResourcesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDefenseTemplateValidResourcesResponse
func (client *Client) DescribeDefenseTemplateValidResourcesWithOptions(request *DescribeDefenseTemplateValidResourcesRequest, runtime *dara.RuntimeOptions) (_result *DescribeDefenseTemplateValidResourcesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DefenseScene) {
		query["DefenseScene"] = request.DefenseScene
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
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

	if !dara.IsNil(request.Resource) {
		query["Resource"] = request.Resource
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDefenseTemplateValidResources"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDefenseTemplateValidResourcesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of protected objects pending to take effect for a protection template by using paging in a paged query.
//
// @param request - DescribeDefenseTemplateValidResourcesRequest
//
// @return DescribeDefenseTemplateValidResourcesResponse
func (client *Client) DescribeDefenseTemplateValidResources(request *DescribeDefenseTemplateValidResourcesRequest) (_result *DescribeDefenseTemplateValidResourcesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDefenseTemplateValidResourcesResponse{}
	_body, _err := client.DescribeDefenseTemplateValidResourcesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a list of protection templates by paging.
//
// @param request - DescribeDefenseTemplatesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDefenseTemplatesResponse
func (client *Client) DescribeDefenseTemplatesWithOptions(request *DescribeDefenseTemplatesRequest, runtime *dara.RuntimeOptions) (_result *DescribeDefenseTemplatesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DefenseScene) {
		query["DefenseScene"] = request.DefenseScene
	}

	if !dara.IsNil(request.DefenseSubScene) {
		query["DefenseSubScene"] = request.DefenseSubScene
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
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

	if !dara.IsNil(request.Resource) {
		query["Resource"] = request.Resource
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	if !dara.IsNil(request.TemplateIds) {
		query["TemplateIds"] = request.TemplateIds
	}

	if !dara.IsNil(request.TemplateName) {
		query["TemplateName"] = request.TemplateName
	}

	if !dara.IsNil(request.TemplateType) {
		query["TemplateType"] = request.TemplateType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDefenseTemplates"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDefenseTemplatesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of protection templates by paging.
//
// @param request - DescribeDefenseTemplatesRequest
//
// @return DescribeDefenseTemplatesResponse
func (client *Client) DescribeDefenseTemplates(request *DescribeDefenseTemplatesRequest) (_result *DescribeDefenseTemplatesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDefenseTemplatesResponse{}
	_body, _err := client.DescribeDefenseTemplatesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries whether the DNS settings of a domain name are correct.
//
// @param request - DescribeDomainDNSRecordRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDomainDNSRecordResponse
func (client *Client) DescribeDomainDNSRecordWithOptions(request *DescribeDomainDNSRecordRequest, runtime *dara.RuntimeOptions) (_result *DescribeDomainDNSRecordResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDomainDNSRecord"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDomainDNSRecordResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries whether the DNS settings of a domain name are correct.
//
// @param request - DescribeDomainDNSRecordRequest
//
// @return DescribeDomainDNSRecordResponse
func (client *Client) DescribeDomainDNSRecord(request *DescribeDomainDNSRecordRequest) (_result *DescribeDomainDNSRecordResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDomainDNSRecordResponse{}
	_body, _err := client.DescribeDomainDNSRecordWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of a website configuration.
//
// @param request - DescribeDomainDetailRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDomainDetailResponse
func (client *Client) DescribeDomainDetailWithOptions(request *DescribeDomainDetailRequest, runtime *dara.RuntimeOptions) (_result *DescribeDomainDetailResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
	}

	if !dara.IsNil(request.DomainId) {
		query["DomainId"] = request.DomainId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDomainDetail"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDomainDetailResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a website configuration.
//
// @param request - DescribeDomainDetailRequest
//
// @return DescribeDomainDetailResponse
func (client *Client) DescribeDomainDetail(request *DescribeDomainDetailRequest) (_result *DescribeDomainDetailResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDomainDetailResponse{}
	_body, _err := client.DescribeDomainDetailWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the ports used by all domain names of a user, including only CNAME-accessed domain names and hybrid cloud CNAME domain names with public network disaster recovery enabled.
//
// @param request - DescribeDomainUsedPortsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDomainUsedPortsResponse
func (client *Client) DescribeDomainUsedPortsWithOptions(request *DescribeDomainUsedPortsRequest, runtime *dara.RuntimeOptions) (_result *DescribeDomainUsedPortsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDomainUsedPorts"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDomainUsedPortsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the ports used by all domain names of a user, including only CNAME-accessed domain names and hybrid cloud CNAME domain names with public network disaster recovery enabled.
//
// @param request - DescribeDomainUsedPortsRequest
//
// @return DescribeDomainUsedPortsResponse
func (client *Client) DescribeDomainUsedPorts(request *DescribeDomainUsedPortsRequest) (_result *DescribeDomainUsedPortsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDomainUsedPortsResponse{}
	_body, _err := client.DescribeDomainUsedPortsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the domain names that are added to Web Application Firewall (WAF).
//
// @param request - DescribeDomainsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDomainsResponse
func (client *Client) DescribeDomainsWithOptions(request *DescribeDomainsRequest, runtime *dara.RuntimeOptions) (_result *DescribeDomainsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Backend) {
		query["Backend"] = request.Backend
	}

	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
	}

	if !dara.IsNil(request.DomainId) {
		query["DomainId"] = request.DomainId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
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

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.Tag) {
		query["Tag"] = request.Tag
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDomains"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDomainsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the domain names that are added to Web Application Firewall (WAF).
//
// @param request - DescribeDomainsRequest
//
// @return DescribeDomainsResponse
func (client *Client) DescribeDomains(request *DescribeDomainsRequest) (_result *DescribeDomainsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDomainsResponse{}
	_body, _err := client.DescribeDomainsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the daily bills of a pay-as-you-go Web Application Firewall (WAF) instance over the last seven days.
//
// @param request - DescribeElasticBillsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeElasticBillsResponse
func (client *Client) DescribeElasticBillsWithOptions(request *DescribeElasticBillsRequest, runtime *dara.RuntimeOptions) (_result *DescribeElasticBillsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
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

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeElasticBills"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeElasticBillsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the daily bills of a pay-as-you-go Web Application Firewall (WAF) instance over the last seven days.
//
// @param request - DescribeElasticBillsRequest
//
// @return DescribeElasticBillsResponse
func (client *Client) DescribeElasticBills(request *DescribeElasticBillsRequest) (_result *DescribeElasticBillsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeElasticBillsResponse{}
	_body, _err := client.DescribeElasticBillsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries traffic statistics information.
//
// @param request - DescribeFlowChartRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeFlowChartResponse
func (client *Client) DescribeFlowChartWithOptions(request *DescribeFlowChartRequest, runtime *dara.RuntimeOptions) (_result *DescribeFlowChartResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EndTimestamp) {
		query["EndTimestamp"] = request.EndTimestamp
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Interval) {
		query["Interval"] = request.Interval
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Resource) {
		query["Resource"] = request.Resource
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.StartTimestamp) {
		query["StartTimestamp"] = request.StartTimestamp
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeFlowChart"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeFlowChartResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries traffic statistics information.
//
// @param request - DescribeFlowChartRequest
//
// @return DescribeFlowChartResponse
func (client *Client) DescribeFlowChart(request *DescribeFlowChartRequest) (_result *DescribeFlowChartResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeFlowChartResponse{}
	_body, _err := client.DescribeFlowChartWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the top 10 protected objects by request count.
//
// @param request - DescribeFlowTopResourceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeFlowTopResourceResponse
func (client *Client) DescribeFlowTopResourceWithOptions(request *DescribeFlowTopResourceRequest, runtime *dara.RuntimeOptions) (_result *DescribeFlowTopResourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EndTimestamp) {
		query["EndTimestamp"] = request.EndTimestamp
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.StartTimestamp) {
		query["StartTimestamp"] = request.StartTimestamp
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeFlowTopResource"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeFlowTopResourceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the top 10 protected objects by request count.
//
// @param request - DescribeFlowTopResourceRequest
//
// @return DescribeFlowTopResourceResponse
func (client *Client) DescribeFlowTopResource(request *DescribeFlowTopResourceRequest) (_result *DescribeFlowTopResourceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeFlowTopResourceResponse{}
	_body, _err := client.DescribeFlowTopResourceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the top 10 most requested URLs.
//
// @param request - DescribeFlowTopUrlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeFlowTopUrlResponse
func (client *Client) DescribeFlowTopUrlWithOptions(request *DescribeFlowTopUrlRequest, runtime *dara.RuntimeOptions) (_result *DescribeFlowTopUrlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EndTimestamp) {
		query["EndTimestamp"] = request.EndTimestamp
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Resource) {
		query["Resource"] = request.Resource
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.StartTimestamp) {
		query["StartTimestamp"] = request.StartTimestamp
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeFlowTopUrl"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeFlowTopUrlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the top 10 most requested URLs.
//
// @param request - DescribeFlowTopUrlRequest
//
// @return DescribeFlowTopUrlResponse
func (client *Client) DescribeFlowTopUrl(request *DescribeFlowTopUrlRequest) (_result *DescribeFlowTopUrlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeFlowTopUrlResponse{}
	_body, _err := client.DescribeFlowTopUrlWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the asset statistics information for API security basic detection.
//
// @param request - DescribeFreeUserAssetCountRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeFreeUserAssetCountResponse
func (client *Client) DescribeFreeUserAssetCountWithOptions(request *DescribeFreeUserAssetCountRequest, runtime *dara.RuntimeOptions) (_result *DescribeFreeUserAssetCountResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeFreeUserAssetCount"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeFreeUserAssetCountResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the asset statistics information for API security basic detection.
//
// @param request - DescribeFreeUserAssetCountRequest
//
// @return DescribeFreeUserAssetCountResponse
func (client *Client) DescribeFreeUserAssetCount(request *DescribeFreeUserAssetCountRequest) (_result *DescribeFreeUserAssetCountResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeFreeUserAssetCountResponse{}
	_body, _err := client.DescribeFreeUserAssetCountWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the statistics of security events for basic API security detection.
//
// @param request - DescribeFreeUserEventCountRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeFreeUserEventCountResponse
func (client *Client) DescribeFreeUserEventCountWithOptions(request *DescribeFreeUserEventCountRequest, runtime *dara.RuntimeOptions) (_result *DescribeFreeUserEventCountResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeFreeUserEventCount"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeFreeUserEventCountResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the statistics of security events for basic API security detection.
//
// @param request - DescribeFreeUserEventCountRequest
//
// @return DescribeFreeUserEventCountResponse
func (client *Client) DescribeFreeUserEventCount(request *DescribeFreeUserEventCountRequest) (_result *DescribeFreeUserEventCountResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeFreeUserEventCountResponse{}
	_body, _err := client.DescribeFreeUserEventCountWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the security event types for API security basic detection.
//
// @param request - DescribeFreeUserEventTypesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeFreeUserEventTypesResponse
func (client *Client) DescribeFreeUserEventTypesWithOptions(request *DescribeFreeUserEventTypesRequest, runtime *dara.RuntimeOptions) (_result *DescribeFreeUserEventTypesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeFreeUserEventTypes"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeFreeUserEventTypesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the security event types for API security basic detection.
//
// @param request - DescribeFreeUserEventTypesRequest
//
// @return DescribeFreeUserEventTypesResponse
func (client *Client) DescribeFreeUserEventTypes(request *DescribeFreeUserEventTypesRequest) (_result *DescribeFreeUserEventTypesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeFreeUserEventTypesResponse{}
	_body, _err := client.DescribeFreeUserEventTypesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of security events for API security basic detection.
//
// @param request - DescribeFreeUserEventsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeFreeUserEventsResponse
func (client *Client) DescribeFreeUserEventsWithOptions(request *DescribeFreeUserEventsRequest, runtime *dara.RuntimeOptions) (_result *DescribeFreeUserEventsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeFreeUserEvents"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeFreeUserEventsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of security events for API security basic detection.
//
// @param request - DescribeFreeUserEventsRequest
//
// @return DescribeFreeUserEventsResponse
func (client *Client) DescribeFreeUserEvents(request *DescribeFreeUserEventsRequest) (_result *DescribeFreeUserEventsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeFreeUserEventsResponse{}
	_body, _err := client.DescribeFreeUserEventsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the system status of nodes in a hybrid cloud cluster.
//
// Description:
//
// Before you call this operation, make sure that the hybrid cloud feature is enabled for the WAF instance. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the Details.HybridCloud parameter in the response is set to true, the hybrid cloud feature is enabled. If the feature is not enabled, log on to the WAF console and upgrade the instance to enable the hybrid cloud feature.
//
// @param request - DescribeHybridCloudBasicMonitorRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeHybridCloudBasicMonitorResponse
func (client *Client) DescribeHybridCloudBasicMonitorWithOptions(request *DescribeHybridCloudBasicMonitorRequest, runtime *dara.RuntimeOptions) (_result *DescribeHybridCloudBasicMonitorResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Mid) {
		query["Mid"] = request.Mid
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeHybridCloudBasicMonitor"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeHybridCloudBasicMonitorResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the system status of nodes in a hybrid cloud cluster.
//
// Description:
//
// Before you call this operation, make sure that the hybrid cloud feature is enabled for the WAF instance. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the Details.HybridCloud parameter in the response is set to true, the hybrid cloud feature is enabled. If the feature is not enabled, log on to the WAF console and upgrade the instance to enable the hybrid cloud feature.
//
// @param request - DescribeHybridCloudBasicMonitorRequest
//
// @return DescribeHybridCloudBasicMonitorResponse
func (client *Client) DescribeHybridCloudBasicMonitor(request *DescribeHybridCloudBasicMonitorRequest) (_result *DescribeHybridCloudBasicMonitorResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeHybridCloudBasicMonitorResponse{}
	_body, _err := client.DescribeHybridCloudBasicMonitorWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the hybrid cloud cluster rule information.
//
// Description:
//
// Before you call this operation, make sure that the hybrid cloud feature is enabled for the WAF instance. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the returned Details.HybridCloud parameter is set to true, the hybrid cloud feature is enabled. If the feature is not enabled, log on to the WAF console and upgrade the instance to enable the hybrid cloud feature.
//
// @param request - DescribeHybridCloudClusterRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeHybridCloudClusterRuleResponse
func (client *Client) DescribeHybridCloudClusterRuleWithOptions(request *DescribeHybridCloudClusterRuleRequest, runtime *dara.RuntimeOptions) (_result *DescribeHybridCloudClusterRuleResponse, _err error) {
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
		Action:      dara.String("DescribeHybridCloudClusterRule"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeHybridCloudClusterRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the hybrid cloud cluster rule information.
//
// Description:
//
// Before you call this operation, make sure that the hybrid cloud feature is enabled for the WAF instance. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the returned Details.HybridCloud parameter is set to true, the hybrid cloud feature is enabled. If the feature is not enabled, log on to the WAF console and upgrade the instance to enable the hybrid cloud feature.
//
// @param request - DescribeHybridCloudClusterRuleRequest
//
// @return DescribeHybridCloudClusterRuleResponse
func (client *Client) DescribeHybridCloudClusterRule(request *DescribeHybridCloudClusterRuleRequest) (_result *DescribeHybridCloudClusterRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeHybridCloudClusterRuleResponse{}
	_body, _err := client.DescribeHybridCloudClusterRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// # Cluster rules
//
// @param request - DescribeHybridCloudClusterRulesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeHybridCloudClusterRulesResponse
func (client *Client) DescribeHybridCloudClusterRulesWithOptions(request *DescribeHybridCloudClusterRulesRequest, runtime *dara.RuntimeOptions) (_result *DescribeHybridCloudClusterRulesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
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

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.RuleContent) {
		query["RuleContent"] = request.RuleContent
	}

	if !dara.IsNil(request.RuleMatchType) {
		query["RuleMatchType"] = request.RuleMatchType
	}

	if !dara.IsNil(request.RuleType) {
		query["RuleType"] = request.RuleType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeHybridCloudClusterRules"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeHybridCloudClusterRulesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// # Cluster rules
//
// @param request - DescribeHybridCloudClusterRulesRequest
//
// @return DescribeHybridCloudClusterRulesResponse
func (client *Client) DescribeHybridCloudClusterRules(request *DescribeHybridCloudClusterRulesRequest) (_result *DescribeHybridCloudClusterRulesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeHybridCloudClusterRulesResponse{}
	_body, _err := client.DescribeHybridCloudClusterRulesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of machines in a cluster.
//
// Description:
//
// Before calling this operation, make sure that the hybrid cloud feature is enabled for the WAF instance. Call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the Details.HybridCloud response parameter is true, the hybrid cloud feature is enabled. If the feature is not enabled, log on to the WAF console and upgrade the instance to enable the hybrid cloud feature.
//
// @param request - DescribeHybridCloudClusterServersRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeHybridCloudClusterServersResponse
func (client *Client) DescribeHybridCloudClusterServersWithOptions(request *DescribeHybridCloudClusterServersRequest, runtime *dara.RuntimeOptions) (_result *DescribeHybridCloudClusterServersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.GroupName) {
		query["GroupName"] = request.GroupName
	}

	if !dara.IsNil(request.GroupType) {
		query["GroupType"] = request.GroupType
	}

	if !dara.IsNil(request.HostName) {
		query["HostName"] = request.HostName
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Ip) {
		query["Ip"] = request.Ip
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

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeHybridCloudClusterServers"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeHybridCloudClusterServersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of machines in a cluster.
//
// Description:
//
// Before calling this operation, make sure that the hybrid cloud feature is enabled for the WAF instance. Call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the Details.HybridCloud response parameter is true, the hybrid cloud feature is enabled. If the feature is not enabled, log on to the WAF console and upgrade the instance to enable the hybrid cloud feature.
//
// @param request - DescribeHybridCloudClusterServersRequest
//
// @return DescribeHybridCloudClusterServersResponse
func (client *Client) DescribeHybridCloudClusterServers(request *DescribeHybridCloudClusterServersRequest) (_result *DescribeHybridCloudClusterServersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeHybridCloudClusterServersResponse{}
	_body, _err := client.DescribeHybridCloudClusterServersWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the hybrid cloud clusters.
//
// Description:
//
// Queries the hybrid cloud clusters of a specified Web Application Firewall (WAF) instance. The response includes information such as the cluster name, cluster type, network access mode, HTTP and HTTPS ports, proxy gateway mode, and the number of protection nodes that can be added.
//
// ## Before you begin
//
// Before calling this operation, make sure that the hybrid cloud feature is enabled for the WAF instance. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the returned parameter Details.HybridCloud is true, the hybrid cloud feature is enabled. If the feature is not enabled, log on to the WAF console and upgrade the instance to enable the hybrid cloud feature.
//
// If you call this API operation when the hybrid cloud feature is not enabled, the error code Waf.HybridCloud.HybridCloudNotsupport is returned.
//
// @param request - DescribeHybridCloudClustersRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeHybridCloudClustersResponse
func (client *Client) DescribeHybridCloudClustersWithOptions(request *DescribeHybridCloudClustersRequest, runtime *dara.RuntimeOptions) (_result *DescribeHybridCloudClustersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeHybridCloudClusters"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeHybridCloudClustersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the hybrid cloud clusters.
//
// Description:
//
// Queries the hybrid cloud clusters of a specified Web Application Firewall (WAF) instance. The response includes information such as the cluster name, cluster type, network access mode, HTTP and HTTPS ports, proxy gateway mode, and the number of protection nodes that can be added.
//
// ## Before you begin
//
// Before calling this operation, make sure that the hybrid cloud feature is enabled for the WAF instance. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the returned parameter Details.HybridCloud is true, the hybrid cloud feature is enabled. If the feature is not enabled, log on to the WAF console and upgrade the instance to enable the hybrid cloud feature.
//
// If you call this API operation when the hybrid cloud feature is not enabled, the error code Waf.HybridCloud.HybridCloudNotsupport is returned.
//
// @param request - DescribeHybridCloudClustersRequest
//
// @return DescribeHybridCloudClustersResponse
func (client *Client) DescribeHybridCloudClusters(request *DescribeHybridCloudClustersRequest) (_result *DescribeHybridCloudClustersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeHybridCloudClustersResponse{}
	_body, _err := client.DescribeHybridCloudClustersWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of hybrid cloud node groups added to Web Application Firewall (WAF).
//
// Description:
//
// Before calling this operation, make sure that the hybrid cloud feature is enabled for the WAF instance. Call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the returned Details.HybridCloud parameter is true, the hybrid cloud feature is enabled. If it is not enabled, log on to the WAF console and upgrade the instance to enable the hybrid cloud feature.
//
// @param request - DescribeHybridCloudGroupsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeHybridCloudGroupsResponse
func (client *Client) DescribeHybridCloudGroupsWithOptions(request *DescribeHybridCloudGroupsRequest, runtime *dara.RuntimeOptions) (_result *DescribeHybridCloudGroupsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.ClusterProxyType) {
		query["ClusterProxyType"] = request.ClusterProxyType
	}

	if !dara.IsNil(request.GroupDisplayName) {
		query["GroupDisplayName"] = request.GroupDisplayName
	}

	if !dara.IsNil(request.GroupName) {
		query["GroupName"] = request.GroupName
	}

	if !dara.IsNil(request.GroupType) {
		query["GroupType"] = request.GroupType
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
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

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeHybridCloudGroups"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeHybridCloudGroupsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of hybrid cloud node groups added to Web Application Firewall (WAF).
//
// Description:
//
// Before calling this operation, make sure that the hybrid cloud feature is enabled for the WAF instance. Call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the returned Details.HybridCloud parameter is true, the hybrid cloud feature is enabled. If it is not enabled, log on to the WAF console and upgrade the instance to enable the hybrid cloud feature.
//
// @param request - DescribeHybridCloudGroupsRequest
//
// @return DescribeHybridCloudGroupsResponse
func (client *Client) DescribeHybridCloudGroups(request *DescribeHybridCloudGroupsRequest) (_result *DescribeHybridCloudGroupsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeHybridCloudGroupsResponse{}
	_body, _err := client.DescribeHybridCloudGroupsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the application status of hybrid cloud cluster nodes.
//
// Description:
//
// Before calling this operation, make sure that the hybrid cloud feature is enabled for the WAF instance. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the returned parameter Details.HybridCloud is true, the hybrid cloud feature is enabled. If it is not enabled, log on to the WAF console and upgrade the instance to enable the hybrid cloud feature.
//
// @param request - DescribeHybridCloudProcessMonitorRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeHybridCloudProcessMonitorResponse
func (client *Client) DescribeHybridCloudProcessMonitorWithOptions(request *DescribeHybridCloudProcessMonitorRequest, runtime *dara.RuntimeOptions) (_result *DescribeHybridCloudProcessMonitorResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Mid) {
		query["Mid"] = request.Mid
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeHybridCloudProcessMonitor"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeHybridCloudProcessMonitorResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the application status of hybrid cloud cluster nodes.
//
// Description:
//
// Before calling this operation, make sure that the hybrid cloud feature is enabled for the WAF instance. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the returned parameter Details.HybridCloud is true, the hybrid cloud feature is enabled. If it is not enabled, log on to the WAF console and upgrade the instance to enable the hybrid cloud feature.
//
// @param request - DescribeHybridCloudProcessMonitorRequest
//
// @return DescribeHybridCloudProcessMonitorResponse
func (client *Client) DescribeHybridCloudProcessMonitor(request *DescribeHybridCloudProcessMonitorRequest) (_result *DescribeHybridCloudProcessMonitorResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeHybridCloudProcessMonitorResponse{}
	_body, _err := client.DescribeHybridCloudProcessMonitorWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the number of protection nodes that can be added to a hybrid cloud cluster.
//
// Description:
//
// ## Before you begin
//
// Before you call this operation, make sure that the hybrid cloud feature is enabled for your WAF instance. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the returned parameter Details.HybridCloud is true, the hybrid cloud feature is enabled. If the feature is not enabled, log on to the WAF console and upgrade the instance to enable the hybrid cloud feature.
//
// @param request - DescribeHybridCloudProtectableCountRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeHybridCloudProtectableCountResponse
func (client *Client) DescribeHybridCloudProtectableCountWithOptions(request *DescribeHybridCloudProtectableCountRequest, runtime *dara.RuntimeOptions) (_result *DescribeHybridCloudProtectableCountResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeHybridCloudProtectableCount"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeHybridCloudProtectableCountResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the number of protection nodes that can be added to a hybrid cloud cluster.
//
// Description:
//
// ## Before you begin
//
// Before you call this operation, make sure that the hybrid cloud feature is enabled for your WAF instance. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the returned parameter Details.HybridCloud is true, the hybrid cloud feature is enabled. If the feature is not enabled, log on to the WAF console and upgrade the instance to enable the hybrid cloud feature.
//
// @param request - DescribeHybridCloudProtectableCountRequest
//
// @return DescribeHybridCloudProtectableCountResponse
func (client *Client) DescribeHybridCloudProtectableCount(request *DescribeHybridCloudProtectableCountRequest) (_result *DescribeHybridCloudProtectableCountResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeHybridCloudProtectableCountResponse{}
	_body, _err := client.DescribeHybridCloudProtectableCountWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of a hybrid cloud domain name.
//
// @param request - DescribeHybridCloudResourceDetailRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeHybridCloudResourceDetailResponse
func (client *Client) DescribeHybridCloudResourceDetailWithOptions(request *DescribeHybridCloudResourceDetailRequest, runtime *dara.RuntimeOptions) (_result *DescribeHybridCloudResourceDetailResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Backend) {
		query["Backend"] = request.Backend
	}

	if !dara.IsNil(request.CnameEnabled) {
		query["CnameEnabled"] = request.CnameEnabled
	}

	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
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

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeHybridCloudResourceDetail"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeHybridCloudResourceDetailResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a hybrid cloud domain name.
//
// @param request - DescribeHybridCloudResourceDetailRequest
//
// @return DescribeHybridCloudResourceDetailResponse
func (client *Client) DescribeHybridCloudResourceDetail(request *DescribeHybridCloudResourceDetailRequest) (_result *DescribeHybridCloudResourceDetailResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeHybridCloudResourceDetailResponse{}
	_body, _err := client.DescribeHybridCloudResourceDetailWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of hybrid cloud domain names.
//
// @param request - DescribeHybridCloudResourcesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeHybridCloudResourcesResponse
func (client *Client) DescribeHybridCloudResourcesWithOptions(request *DescribeHybridCloudResourcesRequest, runtime *dara.RuntimeOptions) (_result *DescribeHybridCloudResourcesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Backend) {
		query["Backend"] = request.Backend
	}

	if !dara.IsNil(request.CnameEnabled) {
		query["CnameEnabled"] = request.CnameEnabled
	}

	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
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

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeHybridCloudResources"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeHybridCloudResourcesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of hybrid cloud domain names.
//
// @param request - DescribeHybridCloudResourcesRequest
//
// @return DescribeHybridCloudResourcesResponse
func (client *Client) DescribeHybridCloudResources(request *DescribeHybridCloudResourcesRequest) (_result *DescribeHybridCloudResourcesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeHybridCloudResourcesResponse{}
	_body, _err := client.DescribeHybridCloudResourcesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of hybrid cloud SDKs.
//
// Description:
//
// Before calling this operation, make sure that the hybrid cloud feature is enabled for the WAF instance. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the returned parameter Details.HybridCloud is true, the hybrid cloud feature is enabled. If it is not enabled, log on to the WAF console and upgrade the instance to enable the hybrid cloud feature.
//
// @param request - DescribeHybridCloudSdkServersRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeHybridCloudSdkServersResponse
func (client *Client) DescribeHybridCloudSdkServersWithOptions(request *DescribeHybridCloudSdkServersRequest, runtime *dara.RuntimeOptions) (_result *DescribeHybridCloudSdkServersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClusterName) {
		query["ClusterName"] = request.ClusterName
	}

	if !dara.IsNil(request.HostName) {
		query["HostName"] = request.HostName
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Ip) {
		query["Ip"] = request.Ip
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

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeHybridCloudSdkServers"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeHybridCloudSdkServersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of hybrid cloud SDKs.
//
// Description:
//
// Before calling this operation, make sure that the hybrid cloud feature is enabled for the WAF instance. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the returned parameter Details.HybridCloud is true, the hybrid cloud feature is enabled. If it is not enabled, log on to the WAF console and upgrade the instance to enable the hybrid cloud feature.
//
// @param request - DescribeHybridCloudSdkServersRequest
//
// @return DescribeHybridCloudSdkServersResponse
func (client *Client) DescribeHybridCloudSdkServers(request *DescribeHybridCloudSdkServersRequest) (_result *DescribeHybridCloudSdkServersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeHybridCloudSdkServersResponse{}
	_body, _err := client.DescribeHybridCloudSdkServersWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the region information dictionary for ISPs, continents, and cities supported by Hybrid Cloud.
//
// Description:
//
// Before calling this operation, ensure that the Hybrid Cloud feature is enabled for the WAF instance. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the returned Details.HybridCloud parameter is true, the Hybrid Cloud feature is enabled. If the feature is not enabled, log on to the WAF console and upgrade the instance to enable the Hybrid Cloud feature.
//
// @param request - DescribeHybridCloudServerRegionsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeHybridCloudServerRegionsResponse
func (client *Client) DescribeHybridCloudServerRegionsWithOptions(request *DescribeHybridCloudServerRegionsRequest, runtime *dara.RuntimeOptions) (_result *DescribeHybridCloudServerRegionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionCode) {
		query["RegionCode"] = request.RegionCode
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RegionType) {
		query["RegionType"] = request.RegionType
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeHybridCloudServerRegions"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeHybridCloudServerRegionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the region information dictionary for ISPs, continents, and cities supported by Hybrid Cloud.
//
// Description:
//
// Before calling this operation, ensure that the Hybrid Cloud feature is enabled for the WAF instance. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the returned Details.HybridCloud parameter is true, the Hybrid Cloud feature is enabled. If the feature is not enabled, log on to the WAF console and upgrade the instance to enable the Hybrid Cloud feature.
//
// @param request - DescribeHybridCloudServerRegionsRequest
//
// @return DescribeHybridCloudServerRegionsResponse
func (client *Client) DescribeHybridCloudServerRegions(request *DescribeHybridCloudServerRegionsRequest) (_result *DescribeHybridCloudServerRegionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeHybridCloudServerRegionsResponse{}
	_body, _err := client.DescribeHybridCloudServerRegionsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the access regions.
//
// Description:
//
// Before you call this operation, make sure that the hybrid cloud feature is enabled for the WAF instance. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the Details.HybridCloud response parameter is set to true, the hybrid cloud feature is enabled. If the feature is not enabled, log on to the WAF console and upgrade the instance to enable the hybrid cloud feature.
//
// @param request - DescribeHybridCloudSupportRegionsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeHybridCloudSupportRegionsResponse
func (client *Client) DescribeHybridCloudSupportRegionsWithOptions(request *DescribeHybridCloudSupportRegionsRequest, runtime *dara.RuntimeOptions) (_result *DescribeHybridCloudSupportRegionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeHybridCloudSupportRegions"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeHybridCloudSupportRegionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the access regions.
//
// Description:
//
// Before you call this operation, make sure that the hybrid cloud feature is enabled for the WAF instance. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the Details.HybridCloud response parameter is set to true, the hybrid cloud feature is enabled. If the feature is not enabled, log on to the WAF console and upgrade the instance to enable the hybrid cloud feature.
//
// @param request - DescribeHybridCloudSupportRegionsRequest
//
// @return DescribeHybridCloudSupportRegionsResponse
func (client *Client) DescribeHybridCloudSupportRegions(request *DescribeHybridCloudSupportRegionsRequest) (_result *DescribeHybridCloudSupportRegionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeHybridCloudSupportRegionsResponse{}
	_body, _err := client.DescribeHybridCloudSupportRegionsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of unassigned servers in a hybrid cloud cluster.
//
// Description:
//
// Before calling this operation, make sure that the hybrid cloud feature is enabled for the WAF instance. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the returned Details.HybridCloud parameter is set to true, the hybrid cloud feature is enabled. If the feature is not enabled, log on to the WAF console and upgrade the instance to enable the hybrid cloud feature.
//
// @param request - DescribeHybridCloudUnassignedMachinesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeHybridCloudUnassignedMachinesResponse
func (client *Client) DescribeHybridCloudUnassignedMachinesWithOptions(request *DescribeHybridCloudUnassignedMachinesRequest, runtime *dara.RuntimeOptions) (_result *DescribeHybridCloudUnassignedMachinesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.HostName) {
		query["HostName"] = request.HostName
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Ip) {
		query["Ip"] = request.Ip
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

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeHybridCloudUnassignedMachines"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeHybridCloudUnassignedMachinesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of unassigned servers in a hybrid cloud cluster.
//
// Description:
//
// Before calling this operation, make sure that the hybrid cloud feature is enabled for the WAF instance. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the returned Details.HybridCloud parameter is set to true, the hybrid cloud feature is enabled. If the feature is not enabled, log on to the WAF console and upgrade the instance to enable the hybrid cloud feature.
//
// @param request - DescribeHybridCloudUnassignedMachinesRequest
//
// @return DescribeHybridCloudUnassignedMachinesResponse
func (client *Client) DescribeHybridCloudUnassignedMachines(request *DescribeHybridCloudUnassignedMachinesRequest) (_result *DescribeHybridCloudUnassignedMachinesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeHybridCloudUnassignedMachinesResponse{}
	_body, _err := client.DescribeHybridCloudUnassignedMachinesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of unavailable ports for hybrid cloud.
//
// @param request - DescribeHybridCloudUnsupportPortsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeHybridCloudUnsupportPortsResponse
func (client *Client) DescribeHybridCloudUnsupportPortsWithOptions(request *DescribeHybridCloudUnsupportPortsRequest, runtime *dara.RuntimeOptions) (_result *DescribeHybridCloudUnsupportPortsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeHybridCloudUnsupportPorts"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeHybridCloudUnsupportPortsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of unavailable ports for hybrid cloud.
//
// @param request - DescribeHybridCloudUnsupportPortsRequest
//
// @return DescribeHybridCloudUnsupportPortsResponse
func (client *Client) DescribeHybridCloudUnsupportPorts(request *DescribeHybridCloudUnsupportPortsRequest) (_result *DescribeHybridCloudUnsupportPortsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeHybridCloudUnsupportPortsResponse{}
	_body, _err := client.DescribeHybridCloudUnsupportPortsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the port ranges that a customer is allowed to use for hybrid cloud access. The response includes both HTTP and HTTPS ports.
//
// Description:
//
// Before calling this operation, make sure that the hybrid cloud feature is enabled for the WAF instance. Call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the Details.HybridCloud parameter in the response is true, the hybrid cloud feature is enabled. If the feature is not enabled, log on to the WAF console and upgrade the instance to enable the hybrid cloud feature.
//
// @param request - DescribeHybridCloudUserRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeHybridCloudUserResponse
func (client *Client) DescribeHybridCloudUserWithOptions(request *DescribeHybridCloudUserRequest, runtime *dara.RuntimeOptions) (_result *DescribeHybridCloudUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeHybridCloudUser"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeHybridCloudUserResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the port ranges that a customer is allowed to use for hybrid cloud access. The response includes both HTTP and HTTPS ports.
//
// Description:
//
// Before calling this operation, make sure that the hybrid cloud feature is enabled for the WAF instance. Call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the Details.HybridCloud parameter in the response is true, the hybrid cloud feature is enabled. If the feature is not enabled, log on to the WAF console and upgrade the instance to enable the hybrid cloud feature.
//
// @param request - DescribeHybridCloudUserRequest
//
// @return DescribeHybridCloudUserResponse
func (client *Client) DescribeHybridCloudUser(request *DescribeHybridCloudUserRequest) (_result *DescribeHybridCloudUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeHybridCloudUserResponse{}
	_body, _err := client.DescribeHybridCloudUserWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of the WAF instance in the current Alibaba Cloud account.
//
// @param request - DescribeInstanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeInstanceResponse
func (client *Client) DescribeInstanceWithOptions(request *DescribeInstanceRequest, runtime *dara.RuntimeOptions) (_result *DescribeInstanceResponse, _err error) {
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

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeInstance"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeInstanceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of the WAF instance in the current Alibaba Cloud account.
//
// @param request - DescribeInstanceRequest
//
// @return DescribeInstanceResponse
func (client *Client) DescribeInstance(request *DescribeInstanceRequest) (_result *DescribeInstanceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeInstanceResponse{}
	_body, _err := client.DescribeInstanceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the countries and areas outside China supported by IP Location Blacklist.
//
// @param request - DescribeIpAbroadCountryInfosRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeIpAbroadCountryInfosResponse
func (client *Client) DescribeIpAbroadCountryInfosWithOptions(request *DescribeIpAbroadCountryInfosRequest, runtime *dara.RuntimeOptions) (_result *DescribeIpAbroadCountryInfosResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AbroadRegion) {
		query["AbroadRegion"] = request.AbroadRegion
	}

	if !dara.IsNil(request.Country) {
		query["Country"] = request.Country
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Language) {
		query["Language"] = request.Language
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeIpAbroadCountryInfos"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeIpAbroadCountryInfosResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the countries and areas outside China supported by IP Location Blacklist.
//
// @param request - DescribeIpAbroadCountryInfosRequest
//
// @return DescribeIpAbroadCountryInfosResponse
func (client *Client) DescribeIpAbroadCountryInfos(request *DescribeIpAbroadCountryInfosRequest) (_result *DescribeIpAbroadCountryInfosResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeIpAbroadCountryInfosResponse{}
	_body, _err := client.DescribeIpAbroadCountryInfosWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the automatic log capacity expansion policy for the pay-as-you-go billing method.
//
// Description:
//
// Before you call this operation, make sure that the Web Application Firewall (WAF) instance uses the pay-as-you-go billing method and the Log Service feature is enabled. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the returned Edition parameter is set to default_version, the instance uses the pay-as-you-go billing method. If the instance does not use the pay-as-you-go billing method, this operation is not supported, and you must purchase a new WAF instance. If the returned Details.LogService parameter is set to true, the Log Service feature is enabled. If the feature is not enabled, log on to the WAF console and upgrade the instance to enable the feature.
//
// @param request - DescribeLogAutoScalePolicyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeLogAutoScalePolicyResponse
func (client *Client) DescribeLogAutoScalePolicyWithOptions(request *DescribeLogAutoScalePolicyRequest, runtime *dara.RuntimeOptions) (_result *DescribeLogAutoScalePolicyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeLogAutoScalePolicy"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeLogAutoScalePolicyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the automatic log capacity expansion policy for the pay-as-you-go billing method.
//
// Description:
//
// Before you call this operation, make sure that the Web Application Firewall (WAF) instance uses the pay-as-you-go billing method and the Log Service feature is enabled. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the returned Edition parameter is set to default_version, the instance uses the pay-as-you-go billing method. If the instance does not use the pay-as-you-go billing method, this operation is not supported, and you must purchase a new WAF instance. If the returned Details.LogService parameter is set to true, the Log Service feature is enabled. If the feature is not enabled, log on to the WAF console and upgrade the instance to enable the feature.
//
// @param request - DescribeLogAutoScalePolicyRequest
//
// @return DescribeLogAutoScalePolicyResponse
func (client *Client) DescribeLogAutoScalePolicy(request *DescribeLogAutoScalePolicyRequest) (_result *DescribeLogAutoScalePolicyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeLogAutoScalePolicyResponse{}
	_body, _err := client.DescribeLogAutoScalePolicyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a single hybrid cloud log delivery configuration.
//
// @param request - DescribeLogDeliveryConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeLogDeliveryConfigResponse
func (client *Client) DescribeLogDeliveryConfigWithOptions(request *DescribeLogDeliveryConfigRequest, runtime *dara.RuntimeOptions) (_result *DescribeLogDeliveryConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DeliveryName) {
		query["DeliveryName"] = request.DeliveryName
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeLogDeliveryConfig"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeLogDeliveryConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a single hybrid cloud log delivery configuration.
//
// @param request - DescribeLogDeliveryConfigRequest
//
// @return DescribeLogDeliveryConfigResponse
func (client *Client) DescribeLogDeliveryConfig(request *DescribeLogDeliveryConfigRequest) (_result *DescribeLogDeliveryConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeLogDeliveryConfigResponse{}
	_body, _err := client.DescribeLogDeliveryConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries all hybrid cloud log delivery configurations.
//
// @param request - DescribeLogDeliveryConfigsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeLogDeliveryConfigsResponse
func (client *Client) DescribeLogDeliveryConfigsWithOptions(request *DescribeLogDeliveryConfigsRequest, runtime *dara.RuntimeOptions) (_result *DescribeLogDeliveryConfigsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DeliveryNameLike) {
		query["DeliveryNameLike"] = request.DeliveryNameLike
	}

	if !dara.IsNil(request.DeliveryType) {
		query["DeliveryType"] = request.DeliveryType
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeLogDeliveryConfigs"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeLogDeliveryConfigsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries all hybrid cloud log delivery configurations.
//
// @param request - DescribeLogDeliveryConfigsRequest
//
// @return DescribeLogDeliveryConfigsResponse
func (client *Client) DescribeLogDeliveryConfigs(request *DescribeLogDeliveryConfigsRequest) (_result *DescribeLogDeliveryConfigsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeLogDeliveryConfigsResponse{}
	_body, _err := client.DescribeLogDeliveryConfigsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries blacklisted IPs for critical event protection by paged query.
//
// Description:
//
// Before calling this operation, make sure that the WAF instance supports critical event protection. Critical event protection requires a separate upgrade purchase. Call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the response parameter Details.MajorProtection is true, the instance supports critical event protection. If not, upgrade the instance to enable critical event protection.
//
// @param request - DescribeMajorProtectionBlackIpsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeMajorProtectionBlackIpsResponse
func (client *Client) DescribeMajorProtectionBlackIpsWithOptions(request *DescribeMajorProtectionBlackIpsRequest, runtime *dara.RuntimeOptions) (_result *DescribeMajorProtectionBlackIpsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.IpLike) {
		query["IpLike"] = request.IpLike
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

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.RuleId) {
		query["RuleId"] = request.RuleId
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeMajorProtectionBlackIps"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeMajorProtectionBlackIpsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries blacklisted IPs for critical event protection by paged query.
//
// Description:
//
// Before calling this operation, make sure that the WAF instance supports critical event protection. Critical event protection requires a separate upgrade purchase. Call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the response parameter Details.MajorProtection is true, the instance supports critical event protection. If not, upgrade the instance to enable critical event protection.
//
// @param request - DescribeMajorProtectionBlackIpsRequest
//
// @return DescribeMajorProtectionBlackIpsResponse
func (client *Client) DescribeMajorProtectionBlackIps(request *DescribeMajorProtectionBlackIpsRequest) (_result *DescribeMajorProtectionBlackIpsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeMajorProtectionBlackIpsResponse{}
	_body, _err := client.DescribeMajorProtectionBlackIpsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the information about all member accounts in the WAF multi-account management feature.
//
// Description:
//
// Before you call this operation, make sure that the WAF instance supports the multi-account management feature and the current account is configured as a WAF delegated administrator. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the Details.ResourceDirectory response parameter is set to true, the instance supports the multi-account management feature. If the instance does not support this feature, you can upgrade the instance to enable it. You can also call the [DescribeAccountDelegatedStatus](https://help.aliyun.com/document_detail/2716807.html) operation to check whether the current account is a WAF delegated administrator. If the account is not a delegated administrator, refer to the [Multi-account management feature](https://help.aliyun.com/document_detail/2709681.html) documentation to configure a WAF delegated administrator in the resource directory first.
//
// @param request - DescribeMemberAccountsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeMemberAccountsResponse
func (client *Client) DescribeMemberAccountsWithOptions(request *DescribeMemberAccountsRequest, runtime *dara.RuntimeOptions) (_result *DescribeMemberAccountsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AccountStatus) {
		query["AccountStatus"] = request.AccountStatus
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.SourceIp) {
		query["SourceIp"] = request.SourceIp
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeMemberAccounts"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeMemberAccountsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the information about all member accounts in the WAF multi-account management feature.
//
// Description:
//
// Before you call this operation, make sure that the WAF instance supports the multi-account management feature and the current account is configured as a WAF delegated administrator. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the Details.ResourceDirectory response parameter is set to true, the instance supports the multi-account management feature. If the instance does not support this feature, you can upgrade the instance to enable it. You can also call the [DescribeAccountDelegatedStatus](https://help.aliyun.com/document_detail/2716807.html) operation to check whether the current account is a WAF delegated administrator. If the account is not a delegated administrator, refer to the [Multi-account management feature](https://help.aliyun.com/document_detail/2709681.html) documentation to configure a WAF delegated administrator in the resource directory first.
//
// @param request - DescribeMemberAccountsRequest
//
// @return DescribeMemberAccountsResponse
func (client *Client) DescribeMemberAccounts(request *DescribeMemberAccountsRequest) (_result *DescribeMemberAccountsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeMemberAccountsResponse{}
	_body, _err := client.DescribeMemberAccountsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the time-series statistics of all traffic, including malicious requests and normal service requests.
//
// @param tmpReq - DescribeNetworkFlowTimeSeriesMetricRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeNetworkFlowTimeSeriesMetricResponse
func (client *Client) DescribeNetworkFlowTimeSeriesMetricWithOptions(tmpReq *DescribeNetworkFlowTimeSeriesMetricRequest, runtime *dara.RuntimeOptions) (_result *DescribeNetworkFlowTimeSeriesMetricResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DescribeNetworkFlowTimeSeriesMetricShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Filter) {
		request.FilterShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Filter, dara.String("Filter"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.FilterShrink) {
		query["Filter"] = request.FilterShrink
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Metric) {
		query["Metric"] = request.Metric
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeNetworkFlowTimeSeriesMetric"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeNetworkFlowTimeSeriesMetricResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the time-series statistics of all traffic, including malicious requests and normal service requests.
//
// @param request - DescribeNetworkFlowTimeSeriesMetricRequest
//
// @return DescribeNetworkFlowTimeSeriesMetricResponse
func (client *Client) DescribeNetworkFlowTimeSeriesMetric(request *DescribeNetworkFlowTimeSeriesMetricRequest) (_result *DescribeNetworkFlowTimeSeriesMetricResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeNetworkFlowTimeSeriesMetricResponse{}
	_body, _err := client.DescribeNetworkFlowTimeSeriesMetricWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the top statistics of all traffic aggregated and sorted by various dimensions, including malicious requests and normal service traffic.
//
// @param tmpReq - DescribeNetworkFlowTopNMetricRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeNetworkFlowTopNMetricResponse
func (client *Client) DescribeNetworkFlowTopNMetricWithOptions(tmpReq *DescribeNetworkFlowTopNMetricRequest, runtime *dara.RuntimeOptions) (_result *DescribeNetworkFlowTopNMetricResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DescribeNetworkFlowTopNMetricShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Filter) {
		request.FilterShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Filter, dara.String("Filter"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.FilterShrink) {
		query["Filter"] = request.FilterShrink
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Limit) {
		query["Limit"] = request.Limit
	}

	if !dara.IsNil(request.Metric) {
		query["Metric"] = request.Metric
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeNetworkFlowTopNMetric"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeNetworkFlowTopNMetricResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the top statistics of all traffic aggregated and sorted by various dimensions, including malicious requests and normal service traffic.
//
// @param request - DescribeNetworkFlowTopNMetricRequest
//
// @return DescribeNetworkFlowTopNMetricResponse
func (client *Client) DescribeNetworkFlowTopNMetric(request *DescribeNetworkFlowTopNMetricRequest) (_result *DescribeNetworkFlowTopNMetricResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeNetworkFlowTopNMetricResponse{}
	_body, _err := client.DescribeNetworkFlowTopNMetricWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the protection pause status of a Web Application Firewall (WAF) instance.
//
// @param request - DescribePauseProtectionStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribePauseProtectionStatusResponse
func (client *Client) DescribePauseProtectionStatusWithOptions(request *DescribePauseProtectionStatusRequest, runtime *dara.RuntimeOptions) (_result *DescribePauseProtectionStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribePauseProtectionStatus"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribePauseProtectionStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the protection pause status of a Web Application Firewall (WAF) instance.
//
// @param request - DescribePauseProtectionStatusRequest
//
// @return DescribePauseProtectionStatusResponse
func (client *Client) DescribePauseProtectionStatus(request *DescribePauseProtectionStatusRequest) (_result *DescribePauseProtectionStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribePauseProtectionStatusResponse{}
	_body, _err := client.DescribePauseProtectionStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the trend of queries per second (QPS).
//
// @param request - DescribePeakTrendRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribePeakTrendResponse
func (client *Client) DescribePeakTrendWithOptions(request *DescribePeakTrendRequest, runtime *dara.RuntimeOptions) (_result *DescribePeakTrendResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EndTimestamp) {
		query["EndTimestamp"] = request.EndTimestamp
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Interval) {
		query["Interval"] = request.Interval
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Resource) {
		query["Resource"] = request.Resource
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.StartTimestamp) {
		query["StartTimestamp"] = request.StartTimestamp
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribePeakTrend"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribePeakTrendResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the trend of queries per second (QPS).
//
// @param request - DescribePeakTrendRequest
//
// @return DescribePeakTrendResponse
func (client *Client) DescribePeakTrend(request *DescribePeakTrendRequest) (_result *DescribePeakTrendResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribePeakTrendResponse{}
	_body, _err := client.DescribePeakTrendWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of enabled POC feature trials.
//
// @param request - DescribePocFunctionsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribePocFunctionsResponse
func (client *Client) DescribePocFunctionsWithOptions(request *DescribePocFunctionsRequest, runtime *dara.RuntimeOptions) (_result *DescribePocFunctionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribePocFunctions"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribePocFunctionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of enabled POC feature trials.
//
// @param request - DescribePocFunctionsRequest
//
// @return DescribePocFunctionsResponse
func (client *Client) DescribePocFunctions(request *DescribePocFunctionsRequest) (_result *DescribePocFunctionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribePocFunctionsResponse{}
	_body, _err := client.DescribePocFunctionsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of pay-as-you-go bills.
//
// @param request - DescribePostpayBillsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribePostpayBillsResponse
func (client *Client) DescribePostpayBillsWithOptions(request *DescribePostpayBillsRequest, runtime *dara.RuntimeOptions) (_result *DescribePostpayBillsResponse, _err error) {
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

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.PeriodType) {
		query["PeriodType"] = request.PeriodType
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribePostpayBills"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribePostpayBillsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of pay-as-you-go bills.
//
// @param request - DescribePostpayBillsRequest
//
// @return DescribePostpayBillsResponse
func (client *Client) DescribePostpayBills(request *DescribePostpayBillsRequest) (_result *DescribePostpayBillsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribePostpayBillsResponse{}
	_body, _err := client.DescribePostpayBillsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the elastic pay-as-you-go bills for an upfront WAF instance, such as burstable QPS.
//
// @param request - DescribePrepayDailyBillsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribePrepayDailyBillsResponse
func (client *Client) DescribePrepayDailyBillsWithOptions(request *DescribePrepayDailyBillsRequest, runtime *dara.RuntimeOptions) (_result *DescribePrepayDailyBillsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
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

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribePrepayDailyBills"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribePrepayDailyBillsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the elastic pay-as-you-go bills for an upfront WAF instance, such as burstable QPS.
//
// @param request - DescribePrepayDailyBillsRequest
//
// @return DescribePrepayDailyBillsResponse
func (client *Client) DescribePrepayDailyBills(request *DescribePrepayDailyBillsRequest) (_result *DescribePrepayDailyBillsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribePrepayDailyBillsResponse{}
	_body, _err := client.DescribePrepayDailyBillsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of synchronized cloud service assets.
//
// @param request - DescribeProductInstancesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeProductInstancesResponse
func (client *Client) DescribeProductInstancesWithOptions(request *DescribeProductInstancesRequest, runtime *dara.RuntimeOptions) (_result *DescribeProductInstancesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.OwnerUserId) {
		query["OwnerUserId"] = request.OwnerUserId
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

	if !dara.IsNil(request.ResourceDomain) {
		query["ResourceDomain"] = request.ResourceDomain
	}

	if !dara.IsNil(request.ResourceInstanceAccessStatus) {
		query["ResourceInstanceAccessStatus"] = request.ResourceInstanceAccessStatus
	}

	if !dara.IsNil(request.ResourceInstanceId) {
		query["ResourceInstanceId"] = request.ResourceInstanceId
	}

	if !dara.IsNil(request.ResourceInstanceIp) {
		query["ResourceInstanceIp"] = request.ResourceInstanceIp
	}

	if !dara.IsNil(request.ResourceInstanceName) {
		query["ResourceInstanceName"] = request.ResourceInstanceName
	}

	if !dara.IsNil(request.ResourceIp) {
		query["ResourceIp"] = request.ResourceIp
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.ResourceName) {
		query["ResourceName"] = request.ResourceName
	}

	if !dara.IsNil(request.ResourceProduct) {
		query["ResourceProduct"] = request.ResourceProduct
	}

	if !dara.IsNil(request.ResourceRegionId) {
		query["ResourceRegionId"] = request.ResourceRegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeProductInstances"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeProductInstancesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of synchronized cloud service assets.
//
// @param request - DescribeProductInstancesRequest
//
// @return DescribeProductInstancesResponse
func (client *Client) DescribeProductInstances(request *DescribeProductInstancesRequest) (_result *DescribeProductInstancesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeProductInstancesResponse{}
	_body, _err := client.DescribeProductInstancesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries penalties for domain names added to Web Application Firewall (WAF) without an Internet Content Provider (ICP) filing.
//
// @param request - DescribePunishedDomainsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribePunishedDomainsResponse
func (client *Client) DescribePunishedDomainsWithOptions(request *DescribePunishedDomainsRequest, runtime *dara.RuntimeOptions) (_result *DescribePunishedDomainsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Domains) {
		query["Domains"] = request.Domains
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.PunishType) {
		query["PunishType"] = request.PunishType
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribePunishedDomains"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribePunishedDomainsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries penalties for domain names added to Web Application Firewall (WAF) without an Internet Content Provider (ICP) filing.
//
// @param request - DescribePunishedDomainsRequest
//
// @return DescribePunishedDomainsResponse
func (client *Client) DescribePunishedDomains(request *DescribePunishedDomainsRequest) (_result *DescribePunishedDomainsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribePunishedDomainsResponse{}
	_body, _err := client.DescribePunishedDomainsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries associated protection rules by using paging.
//
// @param request - DescribeRelatedDefenseRulesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeRelatedDefenseRulesResponse
func (client *Client) DescribeRelatedDefenseRulesWithOptions(request *DescribeRelatedDefenseRulesRequest, runtime *dara.RuntimeOptions) (_result *DescribeRelatedDefenseRulesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DefenseScene) {
		query["DefenseScene"] = request.DefenseScene
	}

	if !dara.IsNil(request.DefenseType) {
		query["DefenseType"] = request.DefenseType
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.RuleId) {
		query["RuleId"] = request.RuleId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeRelatedDefenseRules"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeRelatedDefenseRulesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries associated protection rules by using paging.
//
// @param request - DescribeRelatedDefenseRulesRequest
//
// @return DescribeRelatedDefenseRulesResponse
func (client *Client) DescribeRelatedDefenseRules(request *DescribeRelatedDefenseRulesRequest) (_result *DescribeRelatedDefenseRulesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeRelatedDefenseRulesResponse{}
	_body, _err := client.DescribeRelatedDefenseRulesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the certificate list of a cloud service instance. This operation returns the certificate list of the current delegated administrator and the user who owns the instance. This operation is used only in multi-account scenarios. For example, if user A is the delegated administrator and has certificate cert1, and cloud service instance lb-xx-1 belongs to member user B and has certificate cert2, when you query instance lb-xx-1, the operation returns both cert1 and cert2.
//
// @param request - DescribeResourceInstanceCertsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeResourceInstanceCertsResponse
func (client *Client) DescribeResourceInstanceCertsWithOptions(request *DescribeResourceInstanceCertsRequest, runtime *dara.RuntimeOptions) (_result *DescribeResourceInstanceCertsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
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

	if !dara.IsNil(request.ResourceInstanceId) {
		query["ResourceInstanceId"] = request.ResourceInstanceId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeResourceInstanceCerts"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeResourceInstanceCertsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the certificate list of a cloud service instance. This operation returns the certificate list of the current delegated administrator and the user who owns the instance. This operation is used only in multi-account scenarios. For example, if user A is the delegated administrator and has certificate cert1, and cloud service instance lb-xx-1 belongs to member user B and has certificate cert2, when you query instance lb-xx-1, the operation returns both cert1 and cert2.
//
// @param request - DescribeResourceInstanceCertsRequest
//
// @return DescribeResourceInstanceCertsResponse
func (client *Client) DescribeResourceInstanceCerts(request *DescribeResourceInstanceCertsRequest) (_result *DescribeResourceInstanceCertsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeResourceInstanceCertsResponse{}
	_body, _err := client.DescribeResourceInstanceCertsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the log delivery status of protected objects.
//
// Description:
//
// Before you call this operation, make sure that you have purchased hybrid cloud extension nodes for your WAF instance. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the value of the Details.HybridCloudNodeExtend response parameter is greater than 0, hybrid cloud extension nodes are purchased. If not, log on to the WAF console and upgrade the instance to purchase hybrid cloud extension nodes.
//
// @param request - DescribeResourceLogDeliveryStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeResourceLogDeliveryStatusResponse
func (client *Client) DescribeResourceLogDeliveryStatusWithOptions(request *DescribeResourceLogDeliveryStatusRequest, runtime *dara.RuntimeOptions) (_result *DescribeResourceLogDeliveryStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.Resources) {
		query["Resources"] = request.Resources
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeResourceLogDeliveryStatus"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeResourceLogDeliveryStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the log delivery status of protected objects.
//
// Description:
//
// Before you call this operation, make sure that you have purchased hybrid cloud extension nodes for your WAF instance. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the value of the Details.HybridCloudNodeExtend response parameter is greater than 0, hybrid cloud extension nodes are purchased. If not, log on to the WAF console and upgrade the instance to purchase hybrid cloud extension nodes.
//
// @param request - DescribeResourceLogDeliveryStatusRequest
//
// @return DescribeResourceLogDeliveryStatusResponse
func (client *Client) DescribeResourceLogDeliveryStatus(request *DescribeResourceLogDeliveryStatusRequest) (_result *DescribeResourceLogDeliveryStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeResourceLogDeliveryStatusResponse{}
	_body, _err := client.DescribeResourceLogDeliveryStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the log field configuration of a protected object.
//
// @param request - DescribeResourceLogFieldConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeResourceLogFieldConfigResponse
func (client *Client) DescribeResourceLogFieldConfigWithOptions(request *DescribeResourceLogFieldConfigRequest, runtime *dara.RuntimeOptions) (_result *DescribeResourceLogFieldConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DeliveryType) {
		query["DeliveryType"] = request.DeliveryType
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Resource) {
		query["Resource"] = request.Resource
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeResourceLogFieldConfig"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeResourceLogFieldConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the log field configuration of a protected object.
//
// @param request - DescribeResourceLogFieldConfigRequest
//
// @return DescribeResourceLogFieldConfigResponse
func (client *Client) DescribeResourceLogFieldConfig(request *DescribeResourceLogFieldConfigRequest) (_result *DescribeResourceLogFieldConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeResourceLogFieldConfigResponse{}
	_body, _err := client.DescribeResourceLogFieldConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the log status of protected objects.
//
// @param request - DescribeResourceLogStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeResourceLogStatusResponse
func (client *Client) DescribeResourceLogStatusWithOptions(request *DescribeResourceLogStatusRequest, runtime *dara.RuntimeOptions) (_result *DescribeResourceLogStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.Resources) {
		query["Resources"] = request.Resources
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeResourceLogStatus"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeResourceLogStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the log status of protected objects.
//
// @param request - DescribeResourceLogStatusRequest
//
// @return DescribeResourceLogStatusResponse
func (client *Client) DescribeResourceLogStatus(request *DescribeResourceLogStatusRequest) (_result *DescribeResourceLogStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeResourceLogStatusResponse{}
	_body, _err := client.DescribeResourceLogStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the ports of a cloud service instance that are added to Web Application Firewall (WAF).
//
// @param request - DescribeResourcePortRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeResourcePortResponse
func (client *Client) DescribeResourcePortWithOptions(request *DescribeResourcePortRequest, runtime *dara.RuntimeOptions) (_result *DescribeResourcePortResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceInstanceId) {
		query["ResourceInstanceId"] = request.ResourceInstanceId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeResourcePort"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeResourcePortResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the ports of a cloud service instance that are added to Web Application Firewall (WAF).
//
// @param request - DescribeResourcePortRequest
//
// @return DescribeResourcePortResponse
func (client *Client) DescribeResourcePort(request *DescribeResourcePortRequest) (_result *DescribeResourcePortResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeResourcePortResponse{}
	_body, _err := client.DescribeResourcePortWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the region IDs of SDK-integrated resources, primarily for ALB and MSE.
//
// @param request - DescribeResourceRegionIdRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeResourceRegionIdResponse
func (client *Client) DescribeResourceRegionIdWithOptions(request *DescribeResourceRegionIdRequest, runtime *dara.RuntimeOptions) (_result *DescribeResourceRegionIdResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeResourceRegionId"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeResourceRegionIdResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the region IDs of SDK-integrated resources, primarily for ALB and MSE.
//
// @param request - DescribeResourceRegionIdRequest
//
// @return DescribeResourceRegionIdResponse
func (client *Client) DescribeResourceRegionId(request *DescribeResourceRegionIdRequest) (_result *DescribeResourceRegionIdResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeResourceRegionIdResponse{}
	_body, _err := client.DescribeResourceRegionIdWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of supported regions for cloud native mode, mainly for CLB and ECS products.
//
// @param request - DescribeResourceSupportRegionsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeResourceSupportRegionsResponse
func (client *Client) DescribeResourceSupportRegionsWithOptions(request *DescribeResourceSupportRegionsRequest, runtime *dara.RuntimeOptions) (_result *DescribeResourceSupportRegionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.ResourceProduct) {
		query["ResourceProduct"] = request.ResourceProduct
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeResourceSupportRegions"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeResourceSupportRegionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of supported regions for cloud native mode, mainly for CLB and ECS products.
//
// @param request - DescribeResourceSupportRegionsRequest
//
// @return DescribeResourceSupportRegionsResponse
func (client *Client) DescribeResourceSupportRegions(request *DescribeResourceSupportRegionsRequest) (_result *DescribeResourceSupportRegionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeResourceSupportRegionsResponse{}
	_body, _err := client.DescribeResourceSupportRegionsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the trends of abnormal response codes, such as 5XX, 405, 499, 302, and 444, returned by WAF to clients and by origin servers to WAF.
//
// @param request - DescribeResponseCodeTrendGraphRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeResponseCodeTrendGraphResponse
func (client *Client) DescribeResponseCodeTrendGraphWithOptions(request *DescribeResponseCodeTrendGraphRequest, runtime *dara.RuntimeOptions) (_result *DescribeResponseCodeTrendGraphResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EndTimestamp) {
		query["EndTimestamp"] = request.EndTimestamp
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Interval) {
		query["Interval"] = request.Interval
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Resource) {
		query["Resource"] = request.Resource
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.StartTimestamp) {
		query["StartTimestamp"] = request.StartTimestamp
	}

	if !dara.IsNil(request.Type) {
		query["Type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeResponseCodeTrendGraph"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeResponseCodeTrendGraphResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the trends of abnormal response codes, such as 5XX, 405, 499, 302, and 444, returned by WAF to clients and by origin servers to WAF.
//
// @param request - DescribeResponseCodeTrendGraphRequest
//
// @return DescribeResponseCodeTrendGraphResponse
func (client *Client) DescribeResponseCodeTrendGraph(request *DescribeResponseCodeTrendGraphRequest) (_result *DescribeResponseCodeTrendGraphResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeResponseCodeTrendGraphResponse{}
	_body, _err := client.DescribeResponseCodeTrendGraphWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the authorization status.
//
// @param request - DescribeRoleAuthStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeRoleAuthStatusResponse
func (client *Client) DescribeRoleAuthStatusWithOptions(request *DescribeRoleAuthStatusRequest, runtime *dara.RuntimeOptions) (_result *DescribeRoleAuthStatusResponse, _err error) {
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

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeRoleAuthStatus"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeRoleAuthStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the authorization status.
//
// @param request - DescribeRoleAuthStatusRequest
//
// @return DescribeRoleAuthStatusResponse
func (client *Client) DescribeRoleAuthStatus(request *DescribeRoleAuthStatusRequest) (_result *DescribeRoleAuthStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeRoleAuthStatusResponse{}
	_body, _err := client.DescribeRoleAuthStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a paginated list of regular expression rule groups.
//
// @param request - DescribeRuleGroupsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeRuleGroupsResponse
func (client *Client) DescribeRuleGroupsWithOptions(request *DescribeRuleGroupsRequest, runtime *dara.RuntimeOptions) (_result *DescribeRuleGroupsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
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

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.SearchType) {
		query["SearchType"] = request.SearchType
	}

	if !dara.IsNil(request.SearchValue) {
		query["SearchValue"] = request.SearchValue
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeRuleGroups"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeRuleGroupsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a paginated list of regular expression rule groups.
//
// @param request - DescribeRuleGroupsRequest
//
// @return DescribeRuleGroupsResponse
func (client *Client) DescribeRuleGroups(request *DescribeRuleGroupsRequest) (_result *DescribeRuleGroupsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeRuleGroupsResponse{}
	_body, _err := client.DescribeRuleGroupsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the top 10 source IP addresses from which the most attacks originated.
//
// @param request - DescribeRuleHitsTopClientIpRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeRuleHitsTopClientIpResponse
func (client *Client) DescribeRuleHitsTopClientIpWithOptions(request *DescribeRuleHitsTopClientIpRequest, runtime *dara.RuntimeOptions) (_result *DescribeRuleHitsTopClientIpResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EndTimestamp) {
		query["EndTimestamp"] = request.EndTimestamp
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Resource) {
		query["Resource"] = request.Resource
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.RuleType) {
		query["RuleType"] = request.RuleType
	}

	if !dara.IsNil(request.StartTimestamp) {
		query["StartTimestamp"] = request.StartTimestamp
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeRuleHitsTopClientIp"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeRuleHitsTopClientIpResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the top 10 source IP addresses from which the most attacks originated.
//
// @param request - DescribeRuleHitsTopClientIpRequest
//
// @return DescribeRuleHitsTopClientIpResponse
func (client *Client) DescribeRuleHitsTopClientIp(request *DescribeRuleHitsTopClientIpRequest) (_result *DescribeRuleHitsTopClientIpResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeRuleHitsTopClientIpResponse{}
	_body, _err := client.DescribeRuleHitsTopClientIpWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the top 10 protected objects that triggered protection rules most frequently.
//
// @param request - DescribeRuleHitsTopResourceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeRuleHitsTopResourceResponse
func (client *Client) DescribeRuleHitsTopResourceWithOptions(request *DescribeRuleHitsTopResourceRequest, runtime *dara.RuntimeOptions) (_result *DescribeRuleHitsTopResourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EndTimestamp) {
		query["EndTimestamp"] = request.EndTimestamp
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.RuleType) {
		query["RuleType"] = request.RuleType
	}

	if !dara.IsNil(request.StartTimestamp) {
		query["StartTimestamp"] = request.StartTimestamp
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeRuleHitsTopResource"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeRuleHitsTopResourceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the top 10 protected objects that triggered protection rules most frequently.
//
// @param request - DescribeRuleHitsTopResourceRequest
//
// @return DescribeRuleHitsTopResourceResponse
func (client *Client) DescribeRuleHitsTopResource(request *DescribeRuleHitsTopResourceRequest) (_result *DescribeRuleHitsTopResourceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeRuleHitsTopResourceResponse{}
	_body, _err := client.DescribeRuleHitsTopResourceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the top 10 rule IDs that have triggered mitigation policies the most times.
//
// @param request - DescribeRuleHitsTopRuleIdRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeRuleHitsTopRuleIdResponse
func (client *Client) DescribeRuleHitsTopRuleIdWithOptions(request *DescribeRuleHitsTopRuleIdRequest, runtime *dara.RuntimeOptions) (_result *DescribeRuleHitsTopRuleIdResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EndTimestamp) {
		query["EndTimestamp"] = request.EndTimestamp
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.IsGroupResource) {
		query["IsGroupResource"] = request.IsGroupResource
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Resource) {
		query["Resource"] = request.Resource
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.RuleType) {
		query["RuleType"] = request.RuleType
	}

	if !dara.IsNil(request.StartTimestamp) {
		query["StartTimestamp"] = request.StartTimestamp
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeRuleHitsTopRuleId"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeRuleHitsTopRuleIdResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the top 10 rule IDs that have triggered mitigation policies the most times.
//
// @param request - DescribeRuleHitsTopRuleIdRequest
//
// @return DescribeRuleHitsTopRuleIdResponse
func (client *Client) DescribeRuleHitsTopRuleId(request *DescribeRuleHitsTopRuleIdRequest) (_result *DescribeRuleHitsTopRuleIdResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeRuleHitsTopRuleIdResponse{}
	_body, _err := client.DescribeRuleHitsTopRuleIdWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the top 10 protection types with the most rule hits.
//
// @param request - DescribeRuleHitsTopTuleTypeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeRuleHitsTopTuleTypeResponse
func (client *Client) DescribeRuleHitsTopTuleTypeWithOptions(request *DescribeRuleHitsTopTuleTypeRequest, runtime *dara.RuntimeOptions) (_result *DescribeRuleHitsTopTuleTypeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EndTimestamp) {
		query["EndTimestamp"] = request.EndTimestamp
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Resource) {
		query["Resource"] = request.Resource
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.StartTimestamp) {
		query["StartTimestamp"] = request.StartTimestamp
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeRuleHitsTopTuleType"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeRuleHitsTopTuleTypeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the top 10 protection types with the most rule hits.
//
// @param request - DescribeRuleHitsTopTuleTypeRequest
//
// @return DescribeRuleHitsTopTuleTypeResponse
func (client *Client) DescribeRuleHitsTopTuleType(request *DescribeRuleHitsTopTuleTypeRequest) (_result *DescribeRuleHitsTopTuleTypeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeRuleHitsTopTuleTypeResponse{}
	_body, _err := client.DescribeRuleHitsTopTuleTypeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the top 10 User-Agents that initiated the most attacks.
//
// @param request - DescribeRuleHitsTopUaRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeRuleHitsTopUaResponse
func (client *Client) DescribeRuleHitsTopUaWithOptions(request *DescribeRuleHitsTopUaRequest, runtime *dara.RuntimeOptions) (_result *DescribeRuleHitsTopUaResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EndTimestamp) {
		query["EndTimestamp"] = request.EndTimestamp
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Resource) {
		query["Resource"] = request.Resource
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.StartTimestamp) {
		query["StartTimestamp"] = request.StartTimestamp
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeRuleHitsTopUa"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeRuleHitsTopUaResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the top 10 User-Agents that initiated the most attacks.
//
// @param request - DescribeRuleHitsTopUaRequest
//
// @return DescribeRuleHitsTopUaResponse
func (client *Client) DescribeRuleHitsTopUa(request *DescribeRuleHitsTopUaRequest) (_result *DescribeRuleHitsTopUaResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeRuleHitsTopUaResponse{}
	_body, _err := client.DescribeRuleHitsTopUaWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the top 10 URLs that trigger protection rules the most.
//
// @param request - DescribeRuleHitsTopUrlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeRuleHitsTopUrlResponse
func (client *Client) DescribeRuleHitsTopUrlWithOptions(request *DescribeRuleHitsTopUrlRequest, runtime *dara.RuntimeOptions) (_result *DescribeRuleHitsTopUrlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EndTimestamp) {
		query["EndTimestamp"] = request.EndTimestamp
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Resource) {
		query["Resource"] = request.Resource
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.RuleType) {
		query["RuleType"] = request.RuleType
	}

	if !dara.IsNil(request.StartTimestamp) {
		query["StartTimestamp"] = request.StartTimestamp
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeRuleHitsTopUrl"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeRuleHitsTopUrlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the top 10 URLs that trigger protection rules the most.
//
// @param request - DescribeRuleHitsTopUrlRequest
//
// @return DescribeRuleHitsTopUrlResponse
func (client *Client) DescribeRuleHitsTopUrl(request *DescribeRuleHitsTopUrlRequest) (_result *DescribeRuleHitsTopUrlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeRuleHitsTopUrlResponse{}
	_body, _err := client.DescribeRuleHitsTopUrlWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the detailed logs of attack traffic. Each log entry contains detailed information about a matched request.
//
// Description:
//
// Attack traffic refers to requests with rule hits that are identified as risky. The following three types of data are not included:
//
// - Requests with rule hits on whitelist rules.
//
// - Requests that match bot rules but the rule action is set to back-to-origin mark.
//
// - Requests with rule hits where the rule action is set to dynamic token, slider, strict slider, or JavaScript authenticate, but users authenticate successfully and are allowed.
//
// @param tmpReq - DescribeSecurityEventLogsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSecurityEventLogsResponse
func (client *Client) DescribeSecurityEventLogsWithOptions(tmpReq *DescribeSecurityEventLogsRequest, runtime *dara.RuntimeOptions) (_result *DescribeSecurityEventLogsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DescribeSecurityEventLogsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Filter) {
		request.FilterShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Filter, dara.String("Filter"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.FilterShrink) {
		query["Filter"] = request.FilterShrink
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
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

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSecurityEventLogs"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSecurityEventLogsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the detailed logs of attack traffic. Each log entry contains detailed information about a matched request.
//
// Description:
//
// Attack traffic refers to requests with rule hits that are identified as risky. The following three types of data are not included:
//
// - Requests with rule hits on whitelist rules.
//
// - Requests that match bot rules but the rule action is set to back-to-origin mark.
//
// - Requests with rule hits where the rule action is set to dynamic token, slider, strict slider, or JavaScript authenticate, but users authenticate successfully and are allowed.
//
// @param request - DescribeSecurityEventLogsRequest
//
// @return DescribeSecurityEventLogsResponse
func (client *Client) DescribeSecurityEventLogs(request *DescribeSecurityEventLogsRequest) (_result *DescribeSecurityEventLogsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSecurityEventLogsResponse{}
	_body, _err := client.DescribeSecurityEventLogsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the time series data of attack traffic. Attack requests refer to requests that hit rules and are identified as risky.
//
// Description:
//
// Attack traffic refers to requests that hit rules and are identified as risky. The following three types of data are not included:
//
// - Requests that hit whitelist rules.
//
// - Requests that hit bot rules, but the rule action is back-to-origin mark.
//
// - Requests that hit rules and the rule action is set to dynamic token, slider CAPTCHA, strict slider CAPTCHA, or JavaScript authenticate, but the requests passed user verification and were allowed.
//
// @param tmpReq - DescribeSecurityEventTimeSeriesMetricRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSecurityEventTimeSeriesMetricResponse
func (client *Client) DescribeSecurityEventTimeSeriesMetricWithOptions(tmpReq *DescribeSecurityEventTimeSeriesMetricRequest, runtime *dara.RuntimeOptions) (_result *DescribeSecurityEventTimeSeriesMetricResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DescribeSecurityEventTimeSeriesMetricShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Filter) {
		request.FilterShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Filter, dara.String("Filter"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.FilterShrink) {
		query["Filter"] = request.FilterShrink
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Metric) {
		query["Metric"] = request.Metric
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSecurityEventTimeSeriesMetric"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSecurityEventTimeSeriesMetricResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the time series data of attack traffic. Attack requests refer to requests that hit rules and are identified as risky.
//
// Description:
//
// Attack traffic refers to requests that hit rules and are identified as risky. The following three types of data are not included:
//
// - Requests that hit whitelist rules.
//
// - Requests that hit bot rules, but the rule action is back-to-origin mark.
//
// - Requests that hit rules and the rule action is set to dynamic token, slider CAPTCHA, strict slider CAPTCHA, or JavaScript authenticate, but the requests passed user verification and were allowed.
//
// @param request - DescribeSecurityEventTimeSeriesMetricRequest
//
// @return DescribeSecurityEventTimeSeriesMetricResponse
func (client *Client) DescribeSecurityEventTimeSeriesMetric(request *DescribeSecurityEventTimeSeriesMetricRequest) (_result *DescribeSecurityEventTimeSeriesMetricResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSecurityEventTimeSeriesMetricResponse{}
	_body, _err := client.DescribeSecurityEventTimeSeriesMetricWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the top N statistics of attack traffic, which is aggregated by a specified dimension, sorted, and returned.
//
// Description:
//
// Attack traffic refers to requests that have rule hits and are identified as risky. The following three types of data are excluded:
//
// - Requests that hit whitelist rules.
//
// - Requests that hit bot rules but whose rule action is set to "back-to-origin marking".
//
// - Requests that hit rules with actions set to "dynamic token", "slider", "strict slider", or "JS authenticate", but the user passes the verification and the requests are allowed.
//
// @param tmpReq - DescribeSecurityEventTopNMetricRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSecurityEventTopNMetricResponse
func (client *Client) DescribeSecurityEventTopNMetricWithOptions(tmpReq *DescribeSecurityEventTopNMetricRequest, runtime *dara.RuntimeOptions) (_result *DescribeSecurityEventTopNMetricResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DescribeSecurityEventTopNMetricShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Filter) {
		request.FilterShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Filter, dara.String("Filter"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.FilterShrink) {
		query["Filter"] = request.FilterShrink
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Limit) {
		query["Limit"] = request.Limit
	}

	if !dara.IsNil(request.Metric) {
		query["Metric"] = request.Metric
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSecurityEventTopNMetric"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSecurityEventTopNMetricResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the top N statistics of attack traffic, which is aggregated by a specified dimension, sorted, and returned.
//
// Description:
//
// Attack traffic refers to requests that have rule hits and are identified as risky. The following three types of data are excluded:
//
// - Requests that hit whitelist rules.
//
// - Requests that hit bot rules but whose rule action is set to "back-to-origin marking".
//
// - Requests that hit rules with actions set to "dynamic token", "slider", "strict slider", or "JS authenticate", but the user passes the verification and the requests are allowed.
//
// @param request - DescribeSecurityEventTopNMetricRequest
//
// @return DescribeSecurityEventTopNMetricResponse
func (client *Client) DescribeSecurityEventTopNMetric(request *DescribeSecurityEventTopNMetricRequest) (_result *DescribeSecurityEventTopNMetricResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSecurityEventTopNMetricResponse{}
	_body, _err := client.DescribeSecurityEventTopNMetricWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries statistics on sites and API operations that involve personal information.
//
// @param request - DescribeSensitiveApiStatisticRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSensitiveApiStatisticResponse
func (client *Client) DescribeSensitiveApiStatisticWithOptions(request *DescribeSensitiveApiStatisticRequest, runtime *dara.RuntimeOptions) (_result *DescribeSensitiveApiStatisticResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MatchedHost) {
		query["MatchedHost"] = request.MatchedHost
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

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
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
		Action:      dara.String("DescribeSensitiveApiStatistic"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSensitiveApiStatisticResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries statistics on sites and API operations that involve personal information.
//
// @param request - DescribeSensitiveApiStatisticRequest
//
// @return DescribeSensitiveApiStatisticResponse
func (client *Client) DescribeSensitiveApiStatistic(request *DescribeSensitiveApiStatisticRequest) (_result *DescribeSensitiveApiStatisticResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSensitiveApiStatisticResponse{}
	_body, _err := client.DescribeSensitiveApiStatisticWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the detection results of API security compliance requirements.
//
// @param request - DescribeSensitiveDetectionResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSensitiveDetectionResultResponse
func (client *Client) DescribeSensitiveDetectionResultWithOptions(request *DescribeSensitiveDetectionResultRequest, runtime *dara.RuntimeOptions) (_result *DescribeSensitiveDetectionResultResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSensitiveDetectionResult"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSensitiveDetectionResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the detection results of API security compliance requirements.
//
// @param request - DescribeSensitiveDetectionResultRequest
//
// @return DescribeSensitiveDetectionResultResponse
func (client *Client) DescribeSensitiveDetectionResult(request *DescribeSensitiveDetectionResultRequest) (_result *DescribeSensitiveDetectionResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSensitiveDetectionResultResponse{}
	_body, _err := client.DescribeSensitiveDetectionResultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the distribution of outbound traffic containing personal information.
//
// @param request - DescribeSensitiveOutboundDistributionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSensitiveOutboundDistributionResponse
func (client *Client) DescribeSensitiveOutboundDistributionWithOptions(request *DescribeSensitiveOutboundDistributionRequest, runtime *dara.RuntimeOptions) (_result *DescribeSensitiveOutboundDistributionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSensitiveOutboundDistribution"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSensitiveOutboundDistributionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the distribution of outbound traffic containing personal information.
//
// @param request - DescribeSensitiveOutboundDistributionRequest
//
// @return DescribeSensitiveOutboundDistributionResponse
func (client *Client) DescribeSensitiveOutboundDistribution(request *DescribeSensitiveOutboundDistributionRequest) (_result *DescribeSensitiveOutboundDistributionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSensitiveOutboundDistributionResponse{}
	_body, _err := client.DescribeSensitiveOutboundDistributionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the statistics on the types of outbound personal information.
//
// @param request - DescribeSensitiveOutboundStatisticRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSensitiveOutboundStatisticResponse
func (client *Client) DescribeSensitiveOutboundStatisticWithOptions(request *DescribeSensitiveOutboundStatisticRequest, runtime *dara.RuntimeOptions) (_result *DescribeSensitiveOutboundStatisticResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.DetectionResult) {
		query["DetectionResult"] = request.DetectionResult
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.OrderKey) {
		query["OrderKey"] = request.OrderKey
	}

	if !dara.IsNil(request.OrderWay) {
		query["OrderWay"] = request.OrderWay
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

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.SensitiveCode) {
		query["SensitiveCode"] = request.SensitiveCode
	}

	if !dara.IsNil(request.SensitiveLevel) {
		query["SensitiveLevel"] = request.SensitiveLevel
	}

	if !dara.IsNil(request.SensitiveType) {
		query["SensitiveType"] = request.SensitiveType
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSensitiveOutboundStatistic"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSensitiveOutboundStatisticResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the statistics on the types of outbound personal information.
//
// @param request - DescribeSensitiveOutboundStatisticRequest
//
// @return DescribeSensitiveOutboundStatisticResponse
func (client *Client) DescribeSensitiveOutboundStatistic(request *DescribeSensitiveOutboundStatisticRequest) (_result *DescribeSensitiveOutboundStatisticResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSensitiveOutboundStatisticResponse{}
	_body, _err := client.DescribeSensitiveOutboundStatisticWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the trend of outbound personal information.
//
// @param request - DescribeSensitiveOutboundTrendRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSensitiveOutboundTrendResponse
func (client *Client) DescribeSensitiveOutboundTrendWithOptions(request *DescribeSensitiveOutboundTrendRequest, runtime *dara.RuntimeOptions) (_result *DescribeSensitiveOutboundTrendResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSensitiveOutboundTrend"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSensitiveOutboundTrendResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the trend of outbound personal information.
//
// @param request - DescribeSensitiveOutboundTrendRequest
//
// @return DescribeSensitiveOutboundTrendResponse
func (client *Client) DescribeSensitiveOutboundTrend(request *DescribeSensitiveOutboundTrendRequest) (_result *DescribeSensitiveOutboundTrendResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSensitiveOutboundTrendResponse{}
	_body, _err := client.DescribeSensitiveOutboundTrendWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the access log information of sensitive data.
//
// @param request - DescribeSensitiveRequestLogRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSensitiveRequestLogResponse
func (client *Client) DescribeSensitiveRequestLogWithOptions(request *DescribeSensitiveRequestLogRequest, runtime *dara.RuntimeOptions) (_result *DescribeSensitiveRequestLogResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Account) {
		query["Account"] = request.Account
	}

	if !dara.IsNil(request.ApiFormat) {
		query["ApiFormat"] = request.ApiFormat
	}

	if !dara.IsNil(request.ClientIP) {
		query["ClientIP"] = request.ClientIP
	}

	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MatchedHost) {
		query["MatchedHost"] = request.MatchedHost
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

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.SensitiveCode) {
		query["SensitiveCode"] = request.SensitiveCode
	}

	if !dara.IsNil(request.SensitiveData) {
		query["SensitiveData"] = request.SensitiveData
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSensitiveRequestLog"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSensitiveRequestLogResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the access log information of sensitive data.
//
// @param request - DescribeSensitiveRequestLogRequest
//
// @return DescribeSensitiveRequestLogResponse
func (client *Client) DescribeSensitiveRequestLog(request *DescribeSensitiveRequestLogRequest) (_result *DescribeSensitiveRequestLogResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSensitiveRequestLogResponse{}
	_body, _err := client.DescribeSensitiveRequestLogWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries sensitive data tracing results.
//
// @param request - DescribeSensitiveRequestsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSensitiveRequestsResponse
func (client *Client) DescribeSensitiveRequestsWithOptions(request *DescribeSensitiveRequestsRequest, runtime *dara.RuntimeOptions) (_result *DescribeSensitiveRequestsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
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

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.SensitiveCode) {
		query["SensitiveCode"] = request.SensitiveCode
	}

	if !dara.IsNil(request.SensitiveData) {
		query["SensitiveData"] = request.SensitiveData
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSensitiveRequests"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSensitiveRequestsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries sensitive data tracing results.
//
// @param request - DescribeSensitiveRequestsRequest
//
// @return DescribeSensitiveRequestsResponse
func (client *Client) DescribeSensitiveRequests(request *DescribeSensitiveRequestsRequest) (_result *DescribeSensitiveRequestsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSensitiveRequestsResponse{}
	_body, _err := client.DescribeSensitiveRequestsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the sensitive data statistics for tracing audit.
//
// @param request - DescribeSensitiveStatisticRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSensitiveStatisticResponse
func (client *Client) DescribeSensitiveStatisticWithOptions(request *DescribeSensitiveStatisticRequest, runtime *dara.RuntimeOptions) (_result *DescribeSensitiveStatisticResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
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

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.StatisticType) {
		query["StatisticType"] = request.StatisticType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSensitiveStatistic"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSensitiveStatisticResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the sensitive data statistics for tracing audit.
//
// @param request - DescribeSensitiveStatisticRequest
//
// @return DescribeSensitiveStatisticResponse
func (client *Client) DescribeSensitiveStatistic(request *DescribeSensitiveStatisticRequest) (_result *DescribeSensitiveStatisticResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSensitiveStatisticResponse{}
	_body, _err := client.DescribeSensitiveStatisticWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the Logstore authorization status.
//
// @param request - DescribeSlsAuthStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSlsAuthStatusResponse
func (client *Client) DescribeSlsAuthStatusWithOptions(request *DescribeSlsAuthStatusRequest, runtime *dara.RuntimeOptions) (_result *DescribeSlsAuthStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSlsAuthStatus"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSlsAuthStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the Logstore authorization status.
//
// @param request - DescribeSlsAuthStatusRequest
//
// @return DescribeSlsAuthStatusResponse
func (client *Client) DescribeSlsAuthStatus(request *DescribeSlsAuthStatusRequest) (_result *DescribeSlsAuthStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSlsAuthStatusResponse{}
	_body, _err := client.DescribeSlsAuthStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves Logstore information, including total capacity, storage duration, and used capacity.
//
// @param request - DescribeSlsLogStoreRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSlsLogStoreResponse
func (client *Client) DescribeSlsLogStoreWithOptions(request *DescribeSlsLogStoreRequest, runtime *dara.RuntimeOptions) (_result *DescribeSlsLogStoreResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSlsLogStore"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSlsLogStoreResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves Logstore information, including total capacity, storage duration, and used capacity.
//
// @param request - DescribeSlsLogStoreRequest
//
// @return DescribeSlsLogStoreResponse
func (client *Client) DescribeSlsLogStore(request *DescribeSlsLogStoreRequest) (_result *DescribeSlsLogStoreResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSlsLogStoreResponse{}
	_body, _err := client.DescribeSlsLogStoreWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the status of a Simple Log Service Logstore.
//
// @param request - DescribeSlsLogStoreStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSlsLogStoreStatusResponse
func (client *Client) DescribeSlsLogStoreStatusWithOptions(request *DescribeSlsLogStoreStatusRequest, runtime *dara.RuntimeOptions) (_result *DescribeSlsLogStoreStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSlsLogStoreStatus"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSlsLogStoreStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the status of a Simple Log Service Logstore.
//
// @param request - DescribeSlsLogStoreStatusRequest
//
// @return DescribeSlsLogStoreStatusResponse
func (client *Client) DescribeSlsLogStoreStatus(request *DescribeSlsLogStoreStatusRequest) (_result *DescribeSlsLogStoreStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSlsLogStoreStatusResponse{}
	_body, _err := client.DescribeSlsLogStoreStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the number of protected resources that are associated with one or more protection templates.
//
// @param request - DescribeTemplateResourceCountRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeTemplateResourceCountResponse
func (client *Client) DescribeTemplateResourceCountWithOptions(request *DescribeTemplateResourceCountRequest, runtime *dara.RuntimeOptions) (_result *DescribeTemplateResourceCountResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.TemplateIds) {
		query["TemplateIds"] = request.TemplateIds
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeTemplateResourceCount"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeTemplateResourceCountResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the number of protected resources that are associated with one or more protection templates.
//
// @param request - DescribeTemplateResourceCountRequest
//
// @return DescribeTemplateResourceCountResponse
func (client *Client) DescribeTemplateResourceCount(request *DescribeTemplateResourceCountRequest) (_result *DescribeTemplateResourceCountResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeTemplateResourceCountResponse{}
	_body, _err := client.DescribeTemplateResourceCountWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the resources bound to a protection template.
//
// @param request - DescribeTemplateResourcesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeTemplateResourcesResponse
func (client *Client) DescribeTemplateResourcesWithOptions(request *DescribeTemplateResourcesRequest, runtime *dara.RuntimeOptions) (_result *DescribeTemplateResourcesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AssetApi) {
		query["AssetApi"] = request.AssetApi
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Resource) {
		query["Resource"] = request.Resource
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeTemplateResources"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeTemplateResourcesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the resources bound to a protection template.
//
// @param request - DescribeTemplateResourcesRequest
//
// @return DescribeTemplateResourcesResponse
func (client *Client) DescribeTemplateResources(request *DescribeTemplateResourcesRequest) (_result *DescribeTemplateResourcesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeTemplateResourcesResponse{}
	_body, _err := client.DescribeTemplateResourcesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of noteworthy security events by paging in a paged query.
//
// @param request - DescribeThreatEventRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeThreatEventResponse
func (client *Client) DescribeThreatEventWithOptions(request *DescribeThreatEventRequest, runtime *dara.RuntimeOptions) (_result *DescribeThreatEventResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DomainName) {
		query["DomainName"] = request.DomainName
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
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

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeThreatEvent"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeThreatEventResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of noteworthy security events by paging in a paged query.
//
// @param request - DescribeThreatEventRequest
//
// @return DescribeThreatEventResponse
func (client *Client) DescribeThreatEvent(request *DescribeThreatEventRequest) (_result *DescribeThreatEventResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeThreatEventResponse{}
	_body, _err := client.DescribeThreatEventWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details of noteworthy security events.
//
// @param request - DescribeThreatEventDetailRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeThreatEventDetailResponse
func (client *Client) DescribeThreatEventDetailWithOptions(request *DescribeThreatEventDetailRequest, runtime *dara.RuntimeOptions) (_result *DescribeThreatEventDetailResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EventId) {
		query["EventId"] = request.EventId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeThreatEventDetail"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeThreatEventDetailResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of noteworthy security events.
//
// @param request - DescribeThreatEventDetailRequest
//
// @return DescribeThreatEventDetailResponse
func (client *Client) DescribeThreatEventDetail(request *DescribeThreatEventDetailRequest) (_result *DescribeThreatEventDetailResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeThreatEventDetailResponse{}
	_body, _err := client.DescribeThreatEventDetailWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the top 5 statistics for security events, aggregated and sorted in descending order based on different metrics.
//
// @param request - DescribeThreatEventTopMetricRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeThreatEventTopMetricResponse
func (client *Client) DescribeThreatEventTopMetricWithOptions(request *DescribeThreatEventTopMetricRequest, runtime *dara.RuntimeOptions) (_result *DescribeThreatEventTopMetricResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EventId) {
		query["EventId"] = request.EventId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Metric) {
		query["Metric"] = request.Metric
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeThreatEventTopMetric"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeThreatEventTopMetricResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the top 5 statistics for security events, aggregated and sorted in descending order based on different metrics.
//
// @param request - DescribeThreatEventTopMetricRequest
//
// @return DescribeThreatEventTopMetricResponse
func (client *Client) DescribeThreatEventTopMetric(request *DescribeThreatEventTopMetricRequest) (_result *DescribeThreatEventTopMetricResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeThreatEventTopMetricResponse{}
	_body, _err := client.DescribeThreatEventTopMetricWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the trend of API security risks for a Web Application Firewall (WAF) instance.
//
// @param request - DescribeUserAbnormalTrendRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeUserAbnormalTrendResponse
func (client *Client) DescribeUserAbnormalTrendWithOptions(request *DescribeUserAbnormalTrendRequest, runtime *dara.RuntimeOptions) (_result *DescribeUserAbnormalTrendResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeUserAbnormalTrend"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeUserAbnormalTrendResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the trend of API security risks for a Web Application Firewall (WAF) instance.
//
// @param request - DescribeUserAbnormalTrendRequest
//
// @return DescribeUserAbnormalTrendResponse
func (client *Client) DescribeUserAbnormalTrend(request *DescribeUserAbnormalTrendRequest) (_result *DescribeUserAbnormalTrendResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeUserAbnormalTrendResponse{}
	_body, _err := client.DescribeUserAbnormalTrendWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries API security user risk types and statistics.
//
// @param request - DescribeUserAbnormalTypeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeUserAbnormalTypeResponse
func (client *Client) DescribeUserAbnormalTypeWithOptions(request *DescribeUserAbnormalTypeRequest, runtime *dara.RuntimeOptions) (_result *DescribeUserAbnormalTypeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.UserStatusList) {
		query["UserStatusList"] = request.UserStatusList
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeUserAbnormalType"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeUserAbnormalTypeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries API security user risk types and statistics.
//
// @param request - DescribeUserAbnormalTypeRequest
//
// @return DescribeUserAbnormalTypeResponse
func (client *Client) DescribeUserAbnormalType(request *DescribeUserAbnormalTypeRequest) (_result *DescribeUserAbnormalTypeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeUserAbnormalTypeResponse{}
	_body, _err := client.DescribeUserAbnormalTypeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries traffic statistics for an API operation.
//
// @param request - DescribeUserApiRequestRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeUserApiRequestResponse
func (client *Client) DescribeUserApiRequestWithOptions(request *DescribeUserApiRequestRequest, runtime *dara.RuntimeOptions) (_result *DescribeUserApiRequestResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApiFormat) {
		query["ApiFormat"] = request.ApiFormat
	}

	if !dara.IsNil(request.ApiId) {
		query["ApiId"] = request.ApiId
	}

	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.Type) {
		query["Type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeUserApiRequest"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeUserApiRequestResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries traffic statistics for an API operation.
//
// @param request - DescribeUserApiRequestRequest
//
// @return DescribeUserApiRequestResponse
func (client *Client) DescribeUserApiRequest(request *DescribeUserApiRequestRequest) (_result *DescribeUserApiRequestResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeUserApiRequestResponse{}
	_body, _err := client.DescribeUserApiRequestWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries API security user asset statistics.
//
// @param request - DescribeUserAssetRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeUserAssetResponse
func (client *Client) DescribeUserAssetWithOptions(request *DescribeUserAssetRequest, runtime *dara.RuntimeOptions) (_result *DescribeUserAssetResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.DataType) {
		query["DataType"] = request.DataType
	}

	if !dara.IsNil(request.Days) {
		query["Days"] = request.Days
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeUserAsset"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeUserAssetResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries API security user asset statistics.
//
// @param request - DescribeUserAssetRequest
//
// @return DescribeUserAssetResponse
func (client *Client) DescribeUserAsset(request *DescribeUserAssetRequest) (_result *DescribeUserAssetResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeUserAssetResponse{}
	_body, _err := client.DescribeUserAssetWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the trend of API security attacks.
//
// @param request - DescribeUserEventTrendRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeUserEventTrendResponse
func (client *Client) DescribeUserEventTrendWithOptions(request *DescribeUserEventTrendRequest, runtime *dara.RuntimeOptions) (_result *DescribeUserEventTrendResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.EventScope) {
		query["EventScope"] = request.EventScope
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeUserEventTrend"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeUserEventTrendResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the trend of API security attacks.
//
// @param request - DescribeUserEventTrendRequest
//
// @return DescribeUserEventTrendResponse
func (client *Client) DescribeUserEventTrend(request *DescribeUserEventTrendRequest) (_result *DescribeUserEventTrendResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeUserEventTrendResponse{}
	_body, _err := client.DescribeUserEventTrendWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the security event types and statistics for API security users.
//
// @param request - DescribeUserEventTypeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeUserEventTypeResponse
func (client *Client) DescribeUserEventTypeWithOptions(request *DescribeUserEventTypeRequest, runtime *dara.RuntimeOptions) (_result *DescribeUserEventTypeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.EventScope) {
		query["EventScope"] = request.EventScope
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.UserStatusList) {
		query["UserStatusList"] = request.UserStatusList
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeUserEventType"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeUserEventTypeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the security event types and statistics for API security users.
//
// @param request - DescribeUserEventTypeRequest
//
// @return DescribeUserEventTypeResponse
func (client *Client) DescribeUserEventType(request *DescribeUserEventTypeRequest) (_result *DescribeUserEventTypeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeUserEventTypeResponse{}
	_body, _err := client.DescribeUserEventTypeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the default log field configuration of a user.
//
// Description:
//
// Before calling this operation, make sure that the log service is enabled for the WAF instance. Call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the Details.LogService response parameter is true, the log service is enabled. If the log service is not enabled, log on to the WAF console and upgrade the instance to enable the log service.
//
// @param request - DescribeUserLogFieldConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeUserLogFieldConfigResponse
func (client *Client) DescribeUserLogFieldConfigWithOptions(request *DescribeUserLogFieldConfigRequest, runtime *dara.RuntimeOptions) (_result *DescribeUserLogFieldConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DeliveryType) {
		query["DeliveryType"] = request.DeliveryType
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeUserLogFieldConfig"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeUserLogFieldConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the default log field configuration of a user.
//
// Description:
//
// Before calling this operation, make sure that the log service is enabled for the WAF instance. Call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the Details.LogService response parameter is true, the log service is enabled. If the log service is not enabled, log on to the WAF console and upgrade the instance to enable the log service.
//
// @param request - DescribeUserLogFieldConfigRequest
//
// @return DescribeUserLogFieldConfigResponse
func (client *Client) DescribeUserLogFieldConfig(request *DescribeUserLogFieldConfigRequest) (_result *DescribeUserLogFieldConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeUserLogFieldConfigResponse{}
	_body, _err := client.DescribeUserLogFieldConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the log storage regions available to the user.
//
// @param request - DescribeUserSlsLogRegionsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeUserSlsLogRegionsResponse
func (client *Client) DescribeUserSlsLogRegionsWithOptions(request *DescribeUserSlsLogRegionsRequest, runtime *dara.RuntimeOptions) (_result *DescribeUserSlsLogRegionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeUserSlsLogRegions"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeUserSlsLogRegionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the log storage regions available to the user.
//
// @param request - DescribeUserSlsLogRegionsRequest
//
// @return DescribeUserSlsLogRegionsResponse
func (client *Client) DescribeUserSlsLogRegions(request *DescribeUserSlsLogRegionsRequest) (_result *DescribeUserSlsLogRegionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeUserSlsLogRegionsResponse{}
	_body, _err := client.DescribeUserSlsLogRegionsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the real-time traffic of a user by traffic type.
//
// @param request - DescribeUserTrafficRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeUserTrafficResponse
func (client *Client) DescribeUserTrafficWithOptions(request *DescribeUserTrafficRequest, runtime *dara.RuntimeOptions) (_result *DescribeUserTrafficResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EndTimestamp) {
		query["EndTimestamp"] = request.EndTimestamp
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Interval) {
		query["Interval"] = request.Interval
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.StartTimestamp) {
		query["StartTimestamp"] = request.StartTimestamp
	}

	if !dara.IsNil(request.Type) {
		query["Type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeUserTraffic"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeUserTrafficResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the real-time traffic of a user by traffic type.
//
// @param request - DescribeUserTrafficRequest
//
// @return DescribeUserTrafficResponse
func (client *Client) DescribeUserTraffic(request *DescribeUserTrafficRequest) (_result *DescribeUserTrafficResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeUserTrafficResponse{}
	_body, _err := client.DescribeUserTrafficWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the status, region ID, and status modification time of Web Application Firewall (WAF) logs.
//
// @param request - DescribeUserWafLogStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeUserWafLogStatusResponse
func (client *Client) DescribeUserWafLogStatusWithOptions(request *DescribeUserWafLogStatusRequest, runtime *dara.RuntimeOptions) (_result *DescribeUserWafLogStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeUserWafLogStatus"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeUserWafLogStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the status, region ID, and status modification time of Web Application Firewall (WAF) logs.
//
// @param request - DescribeUserWafLogStatusRequest
//
// @return DescribeUserWafLogStatusResponse
func (client *Client) DescribeUserWafLogStatus(request *DescribeUserWafLogStatusRequest) (_result *DescribeUserWafLogStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeUserWafLogStatusResponse{}
	_body, _err := client.DescribeUserWafLogStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the ownership verification content.
//
// @param request - DescribeVerifyContentRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeVerifyContentResponse
func (client *Client) DescribeVerifyContentWithOptions(request *DescribeVerifyContentRequest, runtime *dara.RuntimeOptions) (_result *DescribeVerifyContentResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AccessOrigin) {
		query["AccessOrigin"] = request.AccessOrigin
	}

	if !dara.IsNil(request.DomainName) {
		query["DomainName"] = request.DomainName
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeVerifyContent"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeVerifyContentResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the ownership verification content.
//
// @param request - DescribeVerifyContentRequest
//
// @return DescribeVerifyContentResponse
func (client *Client) DescribeVerifyContent(request *DescribeVerifyContentRequest) (_result *DescribeVerifyContentResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeVerifyContentResponse{}
	_body, _err := client.DescribeVerifyContentWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the top 10 IP addresses that initiate the most requests.
//
// @param request - DescribeVisitTopIpRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeVisitTopIpResponse
func (client *Client) DescribeVisitTopIpWithOptions(request *DescribeVisitTopIpRequest, runtime *dara.RuntimeOptions) (_result *DescribeVisitTopIpResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EndTimestamp) {
		query["EndTimestamp"] = request.EndTimestamp
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Resource) {
		query["Resource"] = request.Resource
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.StartTimestamp) {
		query["StartTimestamp"] = request.StartTimestamp
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeVisitTopIp"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeVisitTopIpResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the top 10 IP addresses that initiate the most requests.
//
// @param request - DescribeVisitTopIpRequest
//
// @return DescribeVisitTopIpResponse
func (client *Client) DescribeVisitTopIp(request *DescribeVisitTopIpRequest) (_result *DescribeVisitTopIpResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeVisitTopIpResponse{}
	_body, _err := client.DescribeVisitTopIpWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the top 10 User-Agents that initiate the most requests.
//
// @param request - DescribeVisitUasRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeVisitUasResponse
func (client *Client) DescribeVisitUasWithOptions(request *DescribeVisitUasRequest, runtime *dara.RuntimeOptions) (_result *DescribeVisitUasResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EndTimestamp) {
		query["EndTimestamp"] = request.EndTimestamp
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Resource) {
		query["Resource"] = request.Resource
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.StartTimestamp) {
		query["StartTimestamp"] = request.StartTimestamp
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeVisitUas"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeVisitUasResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the top 10 User-Agents that initiate the most requests.
//
// @param request - DescribeVisitUasRequest
//
// @return DescribeVisitUasResponse
func (client *Client) DescribeVisitUas(request *DescribeVisitUasRequest) (_result *DescribeVisitUasResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeVisitUasResponse{}
	_body, _err := client.DescribeVisitUasWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the back-to-origin CIDR blocks of WAF.
//
// @param request - DescribeWafSourceIpSegmentRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeWafSourceIpSegmentResponse
func (client *Client) DescribeWafSourceIpSegmentWithOptions(request *DescribeWafSourceIpSegmentRequest, runtime *dara.RuntimeOptions) (_result *DescribeWafSourceIpSegmentResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeWafSourceIpSegment"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeWafSourceIpSegmentResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the back-to-origin CIDR blocks of WAF.
//
// @param request - DescribeWafSourceIpSegmentRequest
//
// @return DescribeWafSourceIpSegmentResponse
func (client *Client) DescribeWafSourceIpSegment(request *DescribeWafSourceIpSegmentRequest) (_result *DescribeWafSourceIpSegmentResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeWafSourceIpSegmentResponse{}
	_body, _err := client.DescribeWafSourceIpSegmentWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a service-linked role for WAF.
//
// @param request - InitializeWafOperationRoleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return InitializeWafOperationRoleResponse
func (client *Client) InitializeWafOperationRoleWithOptions(request *InitializeWafOperationRoleRequest, runtime *dara.RuntimeOptions) (_result *InitializeWafOperationRoleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("InitializeWafOperationRole"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &InitializeWafOperationRoleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a service-linked role for WAF.
//
// @param request - InitializeWafOperationRoleRequest
//
// @return InitializeWafOperationRoleResponse
func (client *Client) InitializeWafOperationRole(request *InitializeWafOperationRoleRequest) (_result *InitializeWafOperationRoleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &InitializeWafOperationRoleResponse{}
	_body, _err := client.InitializeWafOperationRoleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries tag keys.
//
// @param request - ListTagKeysRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListTagKeysResponse
func (client *Client) ListTagKeysWithOptions(request *ListTagKeysRequest, runtime *dara.RuntimeOptions) (_result *ListTagKeysResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListTagKeys"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListTagKeysResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries tag keys.
//
// @param request - ListTagKeysRequest
//
// @return ListTagKeysResponse
func (client *Client) ListTagKeys(request *ListTagKeysRequest) (_result *ListTagKeysResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListTagKeysResponse{}
	_body, _err := client.ListTagKeysWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the tags bound to resources.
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

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceId) {
		query["ResourceId"] = request.ResourceId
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
		Version:     dara.String("2021-10-01"),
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
// Queries the tags bound to resources.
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
// Queries the tag values that correspond to a specified tag key.
//
// @param request - ListTagValuesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListTagValuesResponse
func (client *Client) ListTagValuesWithOptions(request *ListTagValuesRequest, runtime *dara.RuntimeOptions) (_result *ListTagValuesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Key) {
		query["Key"] = request.Key
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListTagValues"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListTagValuesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the tag values that correspond to a specified tag key.
//
// @param request - ListTagValuesRequest
//
// @return ListTagValuesResponse
func (client *Client) ListTagValues(request *ListTagValuesRequest) (_result *ListTagValuesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListTagValuesResponse{}
	_body, _err := client.ListTagValuesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the user provisioning configuration.
//
// @param request - ModifyAccessConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyAccessConfigResponse
func (client *Client) ModifyAccessConfigWithOptions(request *ModifyAccessConfigRequest, runtime *dara.RuntimeOptions) (_result *ModifyAccessConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConfigKey) {
		query["ConfigKey"] = request.ConfigKey
	}

	if !dara.IsNil(request.ConfigValue) {
		query["ConfigValue"] = request.ConfigValue
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyAccessConfig"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyAccessConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the user provisioning configuration.
//
// @param request - ModifyAccessConfigRequest
//
// @return ModifyAccessConfigResponse
func (client *Client) ModifyAccessConfig(request *ModifyAccessConfigRequest) (_result *ModifyAccessConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyAccessConfigResponse{}
	_body, _err := client.ModifyAccessConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the status of an AI Engine event.
//
// Description:
//
// Before calling this operation, ensure that the WAF instance is of the Agentic WAF edition. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the returned Details.AgenticWaf parameter is true, the instance is of the Agentic WAF edition. If not, upgrade the instance to the Agentic WAF edition.
//
// @param request - ModifyAiEngineEventStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyAiEngineEventStatusResponse
func (client *Client) ModifyAiEngineEventStatusWithOptions(request *ModifyAiEngineEventStatusRequest, runtime *dara.RuntimeOptions) (_result *ModifyAiEngineEventStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Comment) {
		query["Comment"] = request.Comment
	}

	if !dara.IsNil(request.EventId) {
		query["EventId"] = request.EventId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.TargetStatus) {
		query["TargetStatus"] = request.TargetStatus
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyAiEngineEventStatus"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyAiEngineEventStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the status of an AI Engine event.
//
// Description:
//
// Before calling this operation, ensure that the WAF instance is of the Agentic WAF edition. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the returned Details.AgenticWaf parameter is true, the instance is of the Agentic WAF edition. If not, upgrade the instance to the Agentic WAF edition.
//
// @param request - ModifyAiEngineEventStatusRequest
//
// @return ModifyAiEngineEventStatusResponse
func (client *Client) ModifyAiEngineEventStatus(request *ModifyAiEngineEventStatusRequest) (_result *ModifyAiEngineEventStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyAiEngineEventStatusResponse{}
	_body, _err := client.ModifyAiEngineEventStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the status of API security risks in batches.
//
// @param request - ModifyApisecAbnormalsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyApisecAbnormalsResponse
func (client *Client) ModifyApisecAbnormalsWithOptions(request *ModifyApisecAbnormalsRequest, runtime *dara.RuntimeOptions) (_result *ModifyApisecAbnormalsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AbnormalIds) {
		query["AbnormalIds"] = request.AbnormalIds
	}

	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Note) {
		query["Note"] = request.Note
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.UserStatus) {
		query["UserStatus"] = request.UserStatus
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyApisecAbnormals"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyApisecAbnormalsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the status of API security risks in batches.
//
// @param request - ModifyApisecAbnormalsRequest
//
// @return ModifyApisecAbnormalsResponse
func (client *Client) ModifyApisecAbnormals(request *ModifyApisecAbnormalsRequest) (_result *ModifyApisecAbnormalsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyApisecAbnormalsResponse{}
	_body, _err := client.ModifyApisecAbnormalsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the annotation of an API asset in the API security module of Web Application Firewall (WAF).
//
// @param request - ModifyApisecApiResourceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyApisecApiResourceResponse
func (client *Client) ModifyApisecApiResourceWithOptions(request *ModifyApisecApiResourceRequest, runtime *dara.RuntimeOptions) (_result *ModifyApisecApiResourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApiId) {
		query["ApiId"] = request.ApiId
	}

	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.Follow) {
		query["Follow"] = request.Follow
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Note) {
		query["Note"] = request.Note
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyApisecApiResource"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyApisecApiResourceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the annotation of an API asset in the API security module of Web Application Firewall (WAF).
//
// @param request - ModifyApisecApiResourceRequest
//
// @return ModifyApisecApiResourceResponse
func (client *Client) ModifyApisecApiResource(request *ModifyApisecApiResourceRequest) (_result *ModifyApisecApiResourceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyApisecApiResourceResponse{}
	_body, _err := client.ModifyApisecApiResourceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the status of multiple API security events.
//
// @param request - ModifyApisecEventsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyApisecEventsResponse
func (client *Client) ModifyApisecEventsWithOptions(request *ModifyApisecEventsRequest, runtime *dara.RuntimeOptions) (_result *ModifyApisecEventsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.EventIds) {
		query["EventIds"] = request.EventIds
	}

	if !dara.IsNil(request.EventScope) {
		query["EventScope"] = request.EventScope
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Note) {
		query["Note"] = request.Note
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.UserStatus) {
		query["UserStatus"] = request.UserStatus
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyApisecEvents"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyApisecEventsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the status of multiple API security events.
//
// @param request - ModifyApisecEventsRequest
//
// @return ModifyApisecEventsResponse
func (client *Client) ModifyApisecEvents(request *ModifyApisecEventsRequest) (_result *ModifyApisecEventsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyApisecEventsResponse{}
	_body, _err := client.ModifyApisecEventsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the API security log subscription.
//
// Description:
//
// Before you call this operation, ensure that the following prerequisites are met:
//
// 1. The API security feature is enabled. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details and check the relevant status. If the response parameter Details.AgenticApisec or Details.Apisec is set to true, the API security feature is enabled. If the feature is not enabled, log on to the WAF console and upgrade the instance to enable the API security feature.
//
// 2. WAF is authorized to access cloud resources. You can call the [DescribeRoleAuthStatus](https://help.aliyun.com/document_detail/2990717.html) operation to query the authorization status. If WAF is not authorized, call the [InitializeWafOperationRole](https://help.aliyun.com/document_detail/2990727.html) operation to grant the required permissions.
//
// 3. Query the available Simple Log Service (SLS) projects and Logstores by calling the [DescribeApisecSlsProjects](https://help.aliyun.com/document_detail/2932936.html) and [DescribeApisecSlsLogStores](https://help.aliyun.com/document_detail/2932935.html) operations.
//
// After you complete the preceding steps, call this operation to configure API security log delivery.
//
// @param request - ModifyApisecLogDeliveryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyApisecLogDeliveryResponse
func (client *Client) ModifyApisecLogDeliveryWithOptions(request *ModifyApisecLogDeliveryRequest, runtime *dara.RuntimeOptions) (_result *ModifyApisecLogDeliveryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AssertKey) {
		query["AssertKey"] = request.AssertKey
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.LogRegionId) {
		query["LogRegionId"] = request.LogRegionId
	}

	if !dara.IsNil(request.LogStoreName) {
		query["LogStoreName"] = request.LogStoreName
	}

	if !dara.IsNil(request.ProjectName) {
		query["ProjectName"] = request.ProjectName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyApisecLogDelivery"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyApisecLogDeliveryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the API security log subscription.
//
// Description:
//
// Before you call this operation, ensure that the following prerequisites are met:
//
// 1. The API security feature is enabled. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details and check the relevant status. If the response parameter Details.AgenticApisec or Details.Apisec is set to true, the API security feature is enabled. If the feature is not enabled, log on to the WAF console and upgrade the instance to enable the API security feature.
//
// 2. WAF is authorized to access cloud resources. You can call the [DescribeRoleAuthStatus](https://help.aliyun.com/document_detail/2990717.html) operation to query the authorization status. If WAF is not authorized, call the [InitializeWafOperationRole](https://help.aliyun.com/document_detail/2990727.html) operation to grant the required permissions.
//
// 3. Query the available Simple Log Service (SLS) projects and Logstores by calling the [DescribeApisecSlsProjects](https://help.aliyun.com/document_detail/2932936.html) and [DescribeApisecSlsLogStores](https://help.aliyun.com/document_detail/2932935.html) operations.
//
// After you complete the preceding steps, call this operation to configure API security log delivery.
//
// @param request - ModifyApisecLogDeliveryRequest
//
// @return ModifyApisecLogDeliveryResponse
func (client *Client) ModifyApisecLogDelivery(request *ModifyApisecLogDeliveryRequest) (_result *ModifyApisecLogDeliveryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyApisecLogDeliveryResponse{}
	_body, _err := client.ModifyApisecLogDeliveryWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the subscription status of API security logs.
//
// Description:
//
// Before you invoke this operation, make sure that you have created an API security log delivery configuration by invoking the [ModifyApisecLogDelivery](https://help.aliyun.com/document_detail/2932937.html) operation. If you have not created a delivery configuration, complete the following prerequisites:
//
// 1. Confirm that the API security feature is enabled. You can invoke the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details and check the relevant status. If the Details.AgenticApisec or Details.Apisec response parameter is set to true, the API security feature is enabled.
//
// 2. Confirm that Web Application Firewall (WAF) is authorized to access cloud resources. You can invoke the [DescribeRoleAuthStatus](https://help.aliyun.com/document_detail/2990717.html) operation to query the authorization status. If WAF is not authorized, invoke the [InitializeWafOperationRole](https://help.aliyun.com/document_detail/2990727.html) operation to grant the required permissions.
//
// 3. Invoke the [DescribeApisecSlsProjects](https://help.aliyun.com/document_detail/2932936.html) and [DescribeApisecSlsLogStores](https://help.aliyun.com/document_detail/2932935.html) operations to query the active Simple Log Service (SLS) projects and Logstores, and then invoke the [ModifyApisecLogDelivery](https://help.aliyun.com/document_detail/2932937.html) operation to create a delivery configuration.
//
// After you complete the preceding steps, invoke this operation to enable or disable the API security log delivery status.
//
// @param request - ModifyApisecLogDeliveryStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyApisecLogDeliveryStatusResponse
func (client *Client) ModifyApisecLogDeliveryStatusWithOptions(request *ModifyApisecLogDeliveryStatusRequest, runtime *dara.RuntimeOptions) (_result *ModifyApisecLogDeliveryStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AssertKey) {
		query["AssertKey"] = request.AssertKey
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyApisecLogDeliveryStatus"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyApisecLogDeliveryStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the subscription status of API security logs.
//
// Description:
//
// Before you invoke this operation, make sure that you have created an API security log delivery configuration by invoking the [ModifyApisecLogDelivery](https://help.aliyun.com/document_detail/2932937.html) operation. If you have not created a delivery configuration, complete the following prerequisites:
//
// 1. Confirm that the API security feature is enabled. You can invoke the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details and check the relevant status. If the Details.AgenticApisec or Details.Apisec response parameter is set to true, the API security feature is enabled.
//
// 2. Confirm that Web Application Firewall (WAF) is authorized to access cloud resources. You can invoke the [DescribeRoleAuthStatus](https://help.aliyun.com/document_detail/2990717.html) operation to query the authorization status. If WAF is not authorized, invoke the [InitializeWafOperationRole](https://help.aliyun.com/document_detail/2990727.html) operation to grant the required permissions.
//
// 3. Invoke the [DescribeApisecSlsProjects](https://help.aliyun.com/document_detail/2932936.html) and [DescribeApisecSlsLogStores](https://help.aliyun.com/document_detail/2932935.html) operations to query the active Simple Log Service (SLS) projects and Logstores, and then invoke the [ModifyApisecLogDelivery](https://help.aliyun.com/document_detail/2932937.html) operation to create a delivery configuration.
//
// After you complete the preceding steps, invoke this operation to enable or disable the API security log delivery status.
//
// @param request - ModifyApisecLogDeliveryStatusRequest
//
// @return ModifyApisecLogDeliveryStatusResponse
func (client *Client) ModifyApisecLogDeliveryStatus(request *ModifyApisecLogDeliveryStatusRequest) (_result *ModifyApisecLogDeliveryStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyApisecLogDeliveryStatusResponse{}
	_body, _err := client.ModifyApisecLogDeliveryStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the status of protected objects or protected object groups for the API security protection module.
//
// Description:
//
// Before calling this operation, ensure that protected objects or protected object groups exist. For protected objects added to WAF, you can call the [DescribeDefenseResources](https://help.aliyun.com/document_detail/461612.html) operation to query their names. For existing protected object groups, you can call the [DescribeDefenseResourceGroups](https://help.aliyun.com/document_detail/2773860.html) operation to query them. If no protected object group exists, you must first call the [CreateDefenseResourceGroup](https://help.aliyun.com/document_detail/461739.html) operation to create one.
//
// @param request - ModifyApisecModuleStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyApisecModuleStatusResponse
func (client *Client) ModifyApisecModuleStatusWithOptions(request *ModifyApisecModuleStatusRequest, runtime *dara.RuntimeOptions) (_result *ModifyApisecModuleStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ReportStatus) {
		query["ReportStatus"] = request.ReportStatus
	}

	if !dara.IsNil(request.ResourceGroups) {
		query["ResourceGroups"] = request.ResourceGroups
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.Resources) {
		query["Resources"] = request.Resources
	}

	if !dara.IsNil(request.TraceStatus) {
		query["TraceStatus"] = request.TraceStatus
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyApisecModuleStatus"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyApisecModuleStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the status of protected objects or protected object groups for the API security protection module.
//
// Description:
//
// Before calling this operation, ensure that protected objects or protected object groups exist. For protected objects added to WAF, you can call the [DescribeDefenseResources](https://help.aliyun.com/document_detail/461612.html) operation to query their names. For existing protected object groups, you can call the [DescribeDefenseResourceGroups](https://help.aliyun.com/document_detail/2773860.html) operation to query them. If no protected object group exists, you must first call the [CreateDefenseResourceGroup](https://help.aliyun.com/document_detail/461739.html) operation to create one.
//
// @param request - ModifyApisecModuleStatusRequest
//
// @return ModifyApisecModuleStatusResponse
func (client *Client) ModifyApisecModuleStatus(request *ModifyApisecModuleStatusRequest) (_result *ModifyApisecModuleStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyApisecModuleStatusResponse{}
	_body, _err := client.ModifyApisecModuleStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the status of API security protected objects or protected object groups.
//
// @param request - ModifyApisecStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyApisecStatusResponse
func (client *Client) ModifyApisecStatusWithOptions(request *ModifyApisecStatusRequest, runtime *dara.RuntimeOptions) (_result *ModifyApisecStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApisecStatus) {
		query["ApisecStatus"] = request.ApisecStatus
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceGroups) {
		query["ResourceGroups"] = request.ResourceGroups
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.Resources) {
		query["Resources"] = request.Resources
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyApisecStatus"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyApisecStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the status of API security protected objects or protected object groups.
//
// @param request - ModifyApisecStatusRequest
//
// @return ModifyApisecStatusResponse
func (client *Client) ModifyApisecStatus(request *ModifyApisecStatusRequest) (_result *ModifyApisecStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyApisecStatusResponse{}
	_body, _err := client.ModifyApisecStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the configuration of a cloud service that is added to WAF.
//
// @param tmpReq - ModifyCloudResourceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyCloudResourceResponse
func (client *Client) ModifyCloudResourceWithOptions(tmpReq *ModifyCloudResourceRequest, runtime *dara.RuntimeOptions) (_result *ModifyCloudResourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ModifyCloudResourceShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Listen) {
		request.ListenShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Listen, dara.String("Listen"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Redirect) {
		request.RedirectShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Redirect, dara.String("Redirect"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CloudResourceId) {
		query["CloudResourceId"] = request.CloudResourceId
	}

	if !dara.IsNil(request.DryRun) {
		query["DryRun"] = request.DryRun
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ListenShrink) {
		query["Listen"] = request.ListenShrink
	}

	if !dara.IsNil(request.RedirectShrink) {
		query["Redirect"] = request.RedirectShrink
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyCloudResource"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyCloudResourceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the configuration of a cloud service that is added to WAF.
//
// @param request - ModifyCloudResourceRequest
//
// @return ModifyCloudResourceResponse
func (client *Client) ModifyCloudResource(request *ModifyCloudResourceRequest) (_result *ModifyCloudResourceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyCloudResourceResponse{}
	_body, _err := client.ModifyCloudResourceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the certificates for cloud native mode.
//
// @param request - ModifyCloudResourceCertRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyCloudResourceCertResponse
func (client *Client) ModifyCloudResourceCertWithOptions(request *ModifyCloudResourceCertRequest, runtime *dara.RuntimeOptions) (_result *ModifyCloudResourceCertResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Certificates) {
		query["Certificates"] = request.Certificates
	}

	if !dara.IsNil(request.CloudResourceId) {
		query["CloudResourceId"] = request.CloudResourceId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Port) {
		query["Port"] = request.Port
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceInstanceId) {
		query["ResourceInstanceId"] = request.ResourceInstanceId
	}

	if !dara.IsNil(request.ResourceProduct) {
		query["ResourceProduct"] = request.ResourceProduct
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyCloudResourceCert"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyCloudResourceCertResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the certificates for cloud native mode.
//
// @param request - ModifyCloudResourceCertRequest
//
// @return ModifyCloudResourceCertResponse
func (client *Client) ModifyCloudResourceCert(request *ModifyCloudResourceCertRequest) (_result *ModifyCloudResourceCertResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyCloudResourceCertResponse{}
	_body, _err := client.ModifyCloudResourceCertWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the default certificate for cloud native mode.
//
// @param request - ModifyCloudResourceDefaultCertRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyCloudResourceDefaultCertResponse
func (client *Client) ModifyCloudResourceDefaultCertWithOptions(request *ModifyCloudResourceDefaultCertRequest, runtime *dara.RuntimeOptions) (_result *ModifyCloudResourceDefaultCertResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CertId) {
		query["CertId"] = request.CertId
	}

	if !dara.IsNil(request.CloudResourceId) {
		query["CloudResourceId"] = request.CloudResourceId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyCloudResourceDefaultCert"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyCloudResourceDefaultCertResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the default certificate for cloud native mode.
//
// @param request - ModifyCloudResourceDefaultCertRequest
//
// @return ModifyCloudResourceDefaultCertResponse
func (client *Client) ModifyCloudResourceDefaultCert(request *ModifyCloudResourceDefaultCertRequest) (_result *ModifyCloudResourceDefaultCertResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyCloudResourceDefaultCertResponse{}
	_body, _err := client.ModifyCloudResourceDefaultCertWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the default SSL/TLS settings.
//
// @param request - ModifyDefaultHttpsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyDefaultHttpsResponse
func (client *Client) ModifyDefaultHttpsWithOptions(request *ModifyDefaultHttpsRequest, runtime *dara.RuntimeOptions) (_result *ModifyDefaultHttpsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CertId) {
		query["CertId"] = request.CertId
	}

	if !dara.IsNil(request.CipherSuite) {
		query["CipherSuite"] = request.CipherSuite
	}

	if !dara.IsNil(request.CustomCiphers) {
		query["CustomCiphers"] = request.CustomCiphers
	}

	if !dara.IsNil(request.EnableTLSv3) {
		query["EnableTLSv3"] = request.EnableTLSv3
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.TLSVersion) {
		query["TLSVersion"] = request.TLSVersion
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyDefaultHttps"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyDefaultHttpsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the default SSL/TLS settings.
//
// @param request - ModifyDefaultHttpsRequest
//
// @return ModifyDefaultHttpsResponse
func (client *Client) ModifyDefaultHttps(request *ModifyDefaultHttpsRequest) (_result *ModifyDefaultHttpsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyDefaultHttpsResponse{}
	_body, _err := client.ModifyDefaultHttpsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the configuration of a protected object group.
//
// @param request - ModifyDefenseResourceGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyDefenseResourceGroupResponse
func (client *Client) ModifyDefenseResourceGroupWithOptions(request *ModifyDefenseResourceGroupRequest, runtime *dara.RuntimeOptions) (_result *ModifyDefenseResourceGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AddList) {
		query["AddList"] = request.AddList
	}

	if !dara.IsNil(request.DeleteList) {
		query["DeleteList"] = request.DeleteList
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.GroupName) {
		query["GroupName"] = request.GroupName
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyDefenseResourceGroup"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyDefenseResourceGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the configuration of a protected object group.
//
// @param request - ModifyDefenseResourceGroupRequest
//
// @return ModifyDefenseResourceGroupResponse
func (client *Client) ModifyDefenseResourceGroup(request *ModifyDefenseResourceGroupRequest) (_result *ModifyDefenseResourceGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyDefenseResourceGroupResponse{}
	_body, _err := client.ModifyDefenseResourceGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the client IP address and cookie settings of a protected object.
//
// Description:
//
// Before invoking this operation, make sure that a protected object is added to WAF. You can invoke the [CreateDomain](https://help.aliyun.com/document_detail/461413.html) operation to create a CNAME access resource, invoke the [CreateCloudResource](https://help.aliyun.com/document_detail/2839876.html) operation to create a cloud native mode resource, or invoke the [CreateDefenseResource](https://help.aliyun.com/document_detail/2930080.html) operation to create a custom protected object. You can invoke the [DescribeDefenseResources](https://help.aliyun.com/document_detail/461612.html) operation to query the protected objects added to WAF.
//
// @param tmpReq - ModifyDefenseResourceXffRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyDefenseResourceXffResponse
func (client *Client) ModifyDefenseResourceXffWithOptions(tmpReq *ModifyDefenseResourceXffRequest, runtime *dara.RuntimeOptions) (_result *ModifyDefenseResourceXffResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ModifyDefenseResourceXffShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CookieConfig) {
		request.CookieConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CookieConfig, dara.String("CookieConfig"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AcwCookieStatus) {
		query["AcwCookieStatus"] = request.AcwCookieStatus
	}

	if !dara.IsNil(request.AcwSecureStatus) {
		query["AcwSecureStatus"] = request.AcwSecureStatus
	}

	if !dara.IsNil(request.AcwV3SecureStatus) {
		query["AcwV3SecureStatus"] = request.AcwV3SecureStatus
	}

	if !dara.IsNil(request.CookieConfigShrink) {
		query["CookieConfig"] = request.CookieConfigShrink
	}

	if !dara.IsNil(request.CustomHeaders) {
		query["CustomHeaders"] = request.CustomHeaders
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Resource) {
		query["Resource"] = request.Resource
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.ResponseHeaders) {
		query["ResponseHeaders"] = request.ResponseHeaders
	}

	if !dara.IsNil(request.XffStatus) {
		query["XffStatus"] = request.XffStatus
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyDefenseResourceXff"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyDefenseResourceXffResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the client IP address and cookie settings of a protected object.
//
// Description:
//
// Before invoking this operation, make sure that a protected object is added to WAF. You can invoke the [CreateDomain](https://help.aliyun.com/document_detail/461413.html) operation to create a CNAME access resource, invoke the [CreateCloudResource](https://help.aliyun.com/document_detail/2839876.html) operation to create a cloud native mode resource, or invoke the [CreateDefenseResource](https://help.aliyun.com/document_detail/2930080.html) operation to create a custom protected object. You can invoke the [DescribeDefenseResources](https://help.aliyun.com/document_detail/461612.html) operation to query the protected objects added to WAF.
//
// @param request - ModifyDefenseResourceXffRequest
//
// @return ModifyDefenseResourceXffResponse
func (client *Client) ModifyDefenseResourceXff(request *ModifyDefenseResourceXffRequest) (_result *ModifyDefenseResourceXffResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyDefenseResourceXffResponse{}
	_body, _err := client.ModifyDefenseResourceXffWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the configuration of a protection rule.
//
// @param request - ModifyDefenseRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyDefenseRuleResponse
func (client *Client) ModifyDefenseRuleWithOptions(request *ModifyDefenseRuleRequest, runtime *dara.RuntimeOptions) (_result *ModifyDefenseRuleResponse, _err error) {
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

	if !dara.IsNil(request.DefenseScene) {
		query["DefenseScene"] = request.DefenseScene
	}

	if !dara.IsNil(request.DefenseType) {
		query["DefenseType"] = request.DefenseType
	}

	if !dara.IsNil(request.DryRun) {
		query["DryRun"] = request.DryRun
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Resource) {
		query["Resource"] = request.Resource
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Rules) {
		body["Rules"] = request.Rules
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyDefenseRule"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyDefenseRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the configuration of a protection rule.
//
// @param request - ModifyDefenseRuleRequest
//
// @return ModifyDefenseRuleResponse
func (client *Client) ModifyDefenseRule(request *ModifyDefenseRuleRequest) (_result *ModifyDefenseRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyDefenseRuleResponse{}
	_body, _err := client.ModifyDefenseRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the cache for a web tamper-proofing rule.
//
// @param request - ModifyDefenseRuleCacheRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyDefenseRuleCacheResponse
func (client *Client) ModifyDefenseRuleCacheWithOptions(request *ModifyDefenseRuleCacheRequest, runtime *dara.RuntimeOptions) (_result *ModifyDefenseRuleCacheResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.RuleId) {
		query["RuleId"] = request.RuleId
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyDefenseRuleCache"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyDefenseRuleCacheResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the cache for a web tamper-proofing rule.
//
// @param request - ModifyDefenseRuleCacheRequest
//
// @return ModifyDefenseRuleCacheResponse
func (client *Client) ModifyDefenseRuleCache(request *ModifyDefenseRuleCacheRequest) (_result *ModifyDefenseRuleCacheResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyDefenseRuleCacheResponse{}
	_body, _err := client.ModifyDefenseRuleCacheWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the status of a protection rule.
//
// Description:
//
// Before you call this operation, ensure that a protection rule has been created by calling the [CreateDefenseRule](https://help.aliyun.com/document_detail/461421.html) operation.
//
// @param request - ModifyDefenseRuleStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyDefenseRuleStatusResponse
func (client *Client) ModifyDefenseRuleStatusWithOptions(request *ModifyDefenseRuleStatusRequest, runtime *dara.RuntimeOptions) (_result *ModifyDefenseRuleStatusResponse, _err error) {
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

	if !dara.IsNil(request.DefenseType) {
		query["DefenseType"] = request.DefenseType
	}

	if !dara.IsNil(request.DryRun) {
		query["DryRun"] = request.DryRun
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Resource) {
		query["Resource"] = request.Resource
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.RuleId) {
		query["RuleId"] = request.RuleId
	}

	if !dara.IsNil(request.RuleStatus) {
		query["RuleStatus"] = request.RuleStatus
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyDefenseRuleStatus"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyDefenseRuleStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the status of a protection rule.
//
// Description:
//
// Before you call this operation, ensure that a protection rule has been created by calling the [CreateDefenseRule](https://help.aliyun.com/document_detail/461421.html) operation.
//
// @param request - ModifyDefenseRuleStatusRequest
//
// @return ModifyDefenseRuleStatusResponse
func (client *Client) ModifyDefenseRuleStatus(request *ModifyDefenseRuleStatusRequest) (_result *ModifyDefenseRuleStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyDefenseRuleStatusResponse{}
	_body, _err := client.ModifyDefenseRuleStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the protection settings for a defense scene.
//
// @param request - ModifyDefenseSceneConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyDefenseSceneConfigResponse
func (client *Client) ModifyDefenseSceneConfigWithOptions(request *ModifyDefenseSceneConfigRequest, runtime *dara.RuntimeOptions) (_result *ModifyDefenseSceneConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConfigKey) {
		query["ConfigKey"] = request.ConfigKey
	}

	if !dara.IsNil(request.ConfigValue) {
		query["ConfigValue"] = request.ConfigValue
	}

	if !dara.IsNil(request.DefenseScene) {
		query["DefenseScene"] = request.DefenseScene
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyDefenseSceneConfig"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyDefenseSceneConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the protection settings for a defense scene.
//
// @param request - ModifyDefenseSceneConfigRequest
//
// @return ModifyDefenseSceneConfigResponse
func (client *Client) ModifyDefenseSceneConfig(request *ModifyDefenseSceneConfigRequest) (_result *ModifyDefenseSceneConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyDefenseSceneConfigResponse{}
	_body, _err := client.ModifyDefenseSceneConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies a protection template.
//
// @param request - ModifyDefenseTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyDefenseTemplateResponse
func (client *Client) ModifyDefenseTemplateWithOptions(request *ModifyDefenseTemplateRequest, runtime *dara.RuntimeOptions) (_result *ModifyDefenseTemplateResponse, _err error) {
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

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.Detail) {
		query["Detail"] = request.Detail
	}

	if !dara.IsNil(request.DryRun) {
		query["DryRun"] = request.DryRun
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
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
		Action:      dara.String("ModifyDefenseTemplate"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyDefenseTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies a protection template.
//
// @param request - ModifyDefenseTemplateRequest
//
// @return ModifyDefenseTemplateResponse
func (client *Client) ModifyDefenseTemplate(request *ModifyDefenseTemplateRequest) (_result *ModifyDefenseTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyDefenseTemplateResponse{}
	_body, _err := client.ModifyDefenseTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the status of a protection template.
//
// @param request - ModifyDefenseTemplateStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyDefenseTemplateStatusResponse
func (client *Client) ModifyDefenseTemplateStatusWithOptions(request *ModifyDefenseTemplateStatusRequest, runtime *dara.RuntimeOptions) (_result *ModifyDefenseTemplateStatusResponse, _err error) {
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

	if !dara.IsNil(request.DryRun) {
		query["DryRun"] = request.DryRun
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	if !dara.IsNil(request.TemplateStatus) {
		query["TemplateStatus"] = request.TemplateStatus
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyDefenseTemplateStatus"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyDefenseTemplateStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the status of a protection template.
//
// @param request - ModifyDefenseTemplateStatusRequest
//
// @return ModifyDefenseTemplateStatusResponse
func (client *Client) ModifyDefenseTemplateStatus(request *ModifyDefenseTemplateStatusRequest) (_result *ModifyDefenseTemplateStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyDefenseTemplateStatusResponse{}
	_body, _err := client.ModifyDefenseTemplateStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies a domain name that is added to WAF in CNAME access mode.
//
// @param tmpReq - ModifyDomainRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyDomainResponse
func (client *Client) ModifyDomainWithOptions(tmpReq *ModifyDomainRequest, runtime *dara.RuntimeOptions) (_result *ModifyDomainResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ModifyDomainShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Listen) {
		request.ListenShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Listen, dara.String("Listen"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Redirect) {
		request.RedirectShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Redirect, dara.String("Redirect"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AccessType) {
		query["AccessType"] = request.AccessType
	}

	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
	}

	if !dara.IsNil(request.DomainId) {
		query["DomainId"] = request.DomainId
	}

	if !dara.IsNil(request.DryRun) {
		query["DryRun"] = request.DryRun
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ListenShrink) {
		query["Listen"] = request.ListenShrink
	}

	if !dara.IsNil(request.RedirectShrink) {
		query["Redirect"] = request.RedirectShrink
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyDomain"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyDomainResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies a domain name that is added to WAF in CNAME access mode.
//
// @param request - ModifyDomainRequest
//
// @return ModifyDomainResponse
func (client *Client) ModifyDomain(request *ModifyDomainRequest) (_result *ModifyDomainResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyDomainResponse{}
	_body, _err := client.ModifyDomainWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the certificate of a domain name.
//
// Description:
//
// This operation updates the certificate of a domain name that is added to WAF in CNAME record mode, where **AccessType*	- is set to **share*	- or **hybrid_cloud_cname**. If the domain name is added to WAF in cloud native mode, call the [ModifyCloudResourceCert](https://help.aliyun.com/document_detail/2990691.html) operation to update the certificate.
//
// @param request - ModifyDomainCertRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyDomainCertResponse
func (client *Client) ModifyDomainCertWithOptions(request *ModifyDomainCertRequest, runtime *dara.RuntimeOptions) (_result *ModifyDomainCertResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CertId) {
		query["CertId"] = request.CertId
	}

	if !dara.IsNil(request.CipherSuite) {
		query["CipherSuite"] = request.CipherSuite
	}

	if !dara.IsNil(request.CustomCiphers) {
		query["CustomCiphers"] = request.CustomCiphers
	}

	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
	}

	if !dara.IsNil(request.EnableTLSv3) {
		query["EnableTLSv3"] = request.EnableTLSv3
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TLSVersion) {
		query["TLSVersion"] = request.TLSVersion
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyDomainCert"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyDomainCertResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the certificate of a domain name.
//
// Description:
//
// This operation updates the certificate of a domain name that is added to WAF in CNAME record mode, where **AccessType*	- is set to **share*	- or **hybrid_cloud_cname**. If the domain name is added to WAF in cloud native mode, call the [ModifyCloudResourceCert](https://help.aliyun.com/document_detail/2990691.html) operation to update the certificate.
//
// @param request - ModifyDomainCertRequest
//
// @return ModifyDomainCertResponse
func (client *Client) ModifyDomainCert(request *ModifyDomainCertRequest) (_result *ModifyDomainCertResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyDomainCertResponse{}
	_body, _err := client.ModifyDomainCertWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Re-connects a domain name that is in the ICP filing violation penalty status.
//
// @param request - ModifyDomainPunishStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyDomainPunishStatusResponse
func (client *Client) ModifyDomainPunishStatusWithOptions(request *ModifyDomainPunishStatusRequest, runtime *dara.RuntimeOptions) (_result *ModifyDomainPunishStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyDomainPunishStatus"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyDomainPunishStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Re-connects a domain name that is in the ICP filing violation penalty status.
//
// @param request - ModifyDomainPunishStatusRequest
//
// @return ModifyDomainPunishStatusResponse
func (client *Client) ModifyDomainPunishStatus(request *ModifyDomainPunishStatusRequest) (_result *ModifyDomainPunishStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyDomainPunishStatusResponse{}
	_body, _err := client.ModifyDomainPunishStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies cluster information.
//
// Description:
//
// Before calling this operation, ensure that the Hybrid Cloud feature is enabled for the WAF instance. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the Details.HybridCloud response parameter is true, the Hybrid Cloud feature is enabled. If the feature is not enabled, log on to the WAF console and upgrade the instance to enable it.
//
// @param request - ModifyHybridCloudClusterRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyHybridCloudClusterResponse
func (client *Client) ModifyHybridCloudClusterWithOptions(request *ModifyHybridCloudClusterRequest, runtime *dara.RuntimeOptions) (_result *ModifyHybridCloudClusterResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AccessMode) {
		query["AccessMode"] = request.AccessMode
	}

	if !dara.IsNil(request.AccessRegion) {
		query["AccessRegion"] = request.AccessRegion
	}

	if !dara.IsNil(request.ClusterName) {
		query["ClusterName"] = request.ClusterName
	}

	if !dara.IsNil(request.HttpPorts) {
		query["HttpPorts"] = request.HttpPorts
	}

	if !dara.IsNil(request.HttpsPorts) {
		query["HttpsPorts"] = request.HttpsPorts
	}

	if !dara.IsNil(request.Id) {
		query["Id"] = request.Id
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.LogFieldsNotReturned) {
		query["LogFieldsNotReturned"] = request.LogFieldsNotReturned
	}

	if !dara.IsNil(request.ProtectionServerCount) {
		query["ProtectionServerCount"] = request.ProtectionServerCount
	}

	if !dara.IsNil(request.ProxyStatus) {
		query["ProxyStatus"] = request.ProxyStatus
	}

	if !dara.IsNil(request.ProxyType) {
		query["ProxyType"] = request.ProxyType
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Remark) {
		query["Remark"] = request.Remark
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.RuleConfig) {
		query["RuleConfig"] = request.RuleConfig
	}

	if !dara.IsNil(request.RuleStatus) {
		query["RuleStatus"] = request.RuleStatus
	}

	if !dara.IsNil(request.RuleType) {
		query["RuleType"] = request.RuleType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyHybridCloudCluster"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyHybridCloudClusterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies cluster information.
//
// Description:
//
// Before calling this operation, ensure that the Hybrid Cloud feature is enabled for the WAF instance. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the Details.HybridCloud response parameter is true, the Hybrid Cloud feature is enabled. If the feature is not enabled, log on to the WAF console and upgrade the instance to enable it.
//
// @param request - ModifyHybridCloudClusterRequest
//
// @return ModifyHybridCloudClusterResponse
func (client *Client) ModifyHybridCloudCluster(request *ModifyHybridCloudClusterRequest) (_result *ModifyHybridCloudClusterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyHybridCloudClusterResponse{}
	_body, _err := client.ModifyHybridCloudClusterWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the manual bypass switch for a hybrid cloud SDK integration cluster.
//
// Description:
//
// Before calling this operation, make sure that the hybrid cloud feature is enabled for the WAF instance. Call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the Details.HybridCloud parameter in the response is true, the hybrid cloud feature is enabled. If the feature is not enabled, log on to the WAF console and upgrade the instance to enable the hybrid cloud feature.
//
// @param request - ModifyHybridCloudClusterBypassStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyHybridCloudClusterBypassStatusResponse
func (client *Client) ModifyHybridCloudClusterBypassStatusWithOptions(request *ModifyHybridCloudClusterBypassStatusRequest, runtime *dara.RuntimeOptions) (_result *ModifyHybridCloudClusterBypassStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClusterResourceId) {
		query["ClusterResourceId"] = request.ClusterResourceId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.RuleStatus) {
		query["RuleStatus"] = request.RuleStatus
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyHybridCloudClusterBypassStatus"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyHybridCloudClusterBypassStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the manual bypass switch for a hybrid cloud SDK integration cluster.
//
// Description:
//
// Before calling this operation, make sure that the hybrid cloud feature is enabled for the WAF instance. Call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the Details.HybridCloud parameter in the response is true, the hybrid cloud feature is enabled. If the feature is not enabled, log on to the WAF console and upgrade the instance to enable the hybrid cloud feature.
//
// @param request - ModifyHybridCloudClusterBypassStatusRequest
//
// @return ModifyHybridCloudClusterBypassStatusResponse
func (client *Client) ModifyHybridCloudClusterBypassStatus(request *ModifyHybridCloudClusterBypassStatusRequest) (_result *ModifyHybridCloudClusterBypassStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyHybridCloudClusterBypassStatusResponse{}
	_body, _err := client.ModifyHybridCloudClusterBypassStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the information about a hybrid cloud cluster rule.
//
// Description:
//
// Before you call this operation, make sure that the hybrid cloud feature is enabled for the WAF instance. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the returned Details.HybridCloud parameter is set to true, the hybrid cloud feature is enabled. If the feature is not enabled, log on to the WAF console and upgrade the instance to enable the hybrid cloud feature.
//
// @param request - ModifyHybridCloudClusterRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyHybridCloudClusterRuleResponse
func (client *Client) ModifyHybridCloudClusterRuleWithOptions(request *ModifyHybridCloudClusterRuleRequest, runtime *dara.RuntimeOptions) (_result *ModifyHybridCloudClusterRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.ClusterRuleResourceId) {
		query["ClusterRuleResourceId"] = request.ClusterRuleResourceId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.RuleConfig) {
		query["RuleConfig"] = request.RuleConfig
	}

	if !dara.IsNil(request.RuleStatus) {
		query["RuleStatus"] = request.RuleStatus
	}

	if !dara.IsNil(request.RuleType) {
		query["RuleType"] = request.RuleType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyHybridCloudClusterRule"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyHybridCloudClusterRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the information about a hybrid cloud cluster rule.
//
// Description:
//
// Before you call this operation, make sure that the hybrid cloud feature is enabled for the WAF instance. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the returned Details.HybridCloud parameter is set to true, the hybrid cloud feature is enabled. If the feature is not enabled, log on to the WAF console and upgrade the instance to enable the hybrid cloud feature.
//
// @param request - ModifyHybridCloudClusterRuleRequest
//
// @return ModifyHybridCloudClusterRuleResponse
func (client *Client) ModifyHybridCloudClusterRule(request *ModifyHybridCloudClusterRuleRequest) (_result *ModifyHybridCloudClusterRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyHybridCloudClusterRuleResponse{}
	_body, _err := client.ModifyHybridCloudClusterRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies cluster group information.
//
// Description:
//
// Before calling this operation, make sure that the hybrid cloud feature is enabled for the WAF instance. Call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the returned Details.HybridCloud parameter is true, the hybrid cloud feature is enabled. If it is not enabled, log on to the WAF console and upgrade the instance to enable the hybrid cloud feature.
//
// @param request - ModifyHybridCloudGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyHybridCloudGroupResponse
func (client *Client) ModifyHybridCloudGroupWithOptions(request *ModifyHybridCloudGroupRequest, runtime *dara.RuntimeOptions) (_result *ModifyHybridCloudGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.GroupId) {
		query["GroupId"] = request.GroupId
	}

	if !dara.IsNil(request.GroupName) {
		query["GroupName"] = request.GroupName
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Remark) {
		query["Remark"] = request.Remark
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyHybridCloudGroup"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyHybridCloudGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies cluster group information.
//
// Description:
//
// Before calling this operation, make sure that the hybrid cloud feature is enabled for the WAF instance. Call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the returned Details.HybridCloud parameter is true, the hybrid cloud feature is enabled. If it is not enabled, log on to the WAF console and upgrade the instance to enable the hybrid cloud feature.
//
// @param request - ModifyHybridCloudGroupRequest
//
// @return ModifyHybridCloudGroupResponse
func (client *Client) ModifyHybridCloudGroup(request *ModifyHybridCloudGroupRequest) (_result *ModifyHybridCloudGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyHybridCloudGroupResponse{}
	_body, _err := client.ModifyHybridCloudGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Adds nodes to a cluster group.
//
// @param request - ModifyHybridCloudGroupExpansionServerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyHybridCloudGroupExpansionServerResponse
func (client *Client) ModifyHybridCloudGroupExpansionServerWithOptions(request *ModifyHybridCloudGroupExpansionServerRequest, runtime *dara.RuntimeOptions) (_result *ModifyHybridCloudGroupExpansionServerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.GroupId) {
		query["GroupId"] = request.GroupId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Mids) {
		query["Mids"] = request.Mids
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyHybridCloudGroupExpansionServer"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyHybridCloudGroupExpansionServerResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds nodes to a cluster group.
//
// @param request - ModifyHybridCloudGroupExpansionServerRequest
//
// @return ModifyHybridCloudGroupExpansionServerResponse
func (client *Client) ModifyHybridCloudGroupExpansionServer(request *ModifyHybridCloudGroupExpansionServerRequest) (_result *ModifyHybridCloudGroupExpansionServerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyHybridCloudGroupExpansionServerResponse{}
	_body, _err := client.ModifyHybridCloudGroupExpansionServerWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes nodes from a cluster group.
//
// Description:
//
// Before calling this operation, make sure that the hybrid cloud feature is enabled for the WAF instance. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the returned parameter Details.HybridCloud is true, the hybrid cloud feature is enabled. If it is not enabled, log on to the WAF console and upgrade the instance to enable the hybrid cloud feature.
//
// @param request - ModifyHybridCloudGroupShrinkServerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyHybridCloudGroupShrinkServerResponse
func (client *Client) ModifyHybridCloudGroupShrinkServerWithOptions(request *ModifyHybridCloudGroupShrinkServerRequest, runtime *dara.RuntimeOptions) (_result *ModifyHybridCloudGroupShrinkServerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.GroupId) {
		query["GroupId"] = request.GroupId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Mids) {
		query["Mids"] = request.Mids
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyHybridCloudGroupShrinkServer"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyHybridCloudGroupShrinkServerResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes nodes from a cluster group.
//
// Description:
//
// Before calling this operation, make sure that the hybrid cloud feature is enabled for the WAF instance. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the returned parameter Details.HybridCloud is true, the hybrid cloud feature is enabled. If it is not enabled, log on to the WAF console and upgrade the instance to enable the hybrid cloud feature.
//
// @param request - ModifyHybridCloudGroupShrinkServerRequest
//
// @return ModifyHybridCloudGroupShrinkServerResponse
func (client *Client) ModifyHybridCloudGroupShrinkServer(request *ModifyHybridCloudGroupShrinkServerRequest) (_result *ModifyHybridCloudGroupShrinkServerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyHybridCloudGroupShrinkServerResponse{}
	_body, _err := client.ModifyHybridCloudGroupShrinkServerWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the traffic redirection status of the hybrid cloud SDK.
//
// Description:
//
// Before calling this operation, make sure that the hybrid cloud feature is enabled for the WAF instance. Call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the Details.HybridCloud response parameter is true, the hybrid cloud feature is enabled. If the feature is not enabled, log on to the WAF console and upgrade the instance to enable the hybrid cloud feature.
//
// @param request - ModifyHybridCloudSdkPullinStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyHybridCloudSdkPullinStatusResponse
func (client *Client) ModifyHybridCloudSdkPullinStatusWithOptions(request *ModifyHybridCloudSdkPullinStatusRequest, runtime *dara.RuntimeOptions) (_result *ModifyHybridCloudSdkPullinStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Mid) {
		query["Mid"] = request.Mid
	}

	if !dara.IsNil(request.PullinStatus) {
		query["PullinStatus"] = request.PullinStatus
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyHybridCloudSdkPullinStatus"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyHybridCloudSdkPullinStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the traffic redirection status of the hybrid cloud SDK.
//
// Description:
//
// Before calling this operation, make sure that the hybrid cloud feature is enabled for the WAF instance. Call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the Details.HybridCloud response parameter is true, the hybrid cloud feature is enabled. If the feature is not enabled, log on to the WAF console and upgrade the instance to enable the hybrid cloud feature.
//
// @param request - ModifyHybridCloudSdkPullinStatusRequest
//
// @return ModifyHybridCloudSdkPullinStatusResponse
func (client *Client) ModifyHybridCloudSdkPullinStatus(request *ModifyHybridCloudSdkPullinStatusRequest) (_result *ModifyHybridCloudSdkPullinStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyHybridCloudSdkPullinStatusResponse{}
	_body, _err := client.ModifyHybridCloudSdkPullinStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies hybrid cloud node information.
//
// Description:
//
// Before calling this operation, make sure that the hybrid cloud feature is enabled for the WAF instance. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the returned parameter Details.HybridCloud is true, the hybrid cloud feature is enabled. If it is not enabled, log on to the WAF console and upgrade the instance to enable the hybrid cloud feature.
//
// @param request - ModifyHybridCloudServerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyHybridCloudServerResponse
func (client *Client) ModifyHybridCloudServerWithOptions(request *ModifyHybridCloudServerRequest, runtime *dara.RuntimeOptions) (_result *ModifyHybridCloudServerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Continents) {
		query["Continents"] = request.Continents
	}

	if !dara.IsNil(request.CustomName) {
		query["CustomName"] = request.CustomName
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Mid) {
		query["Mid"] = request.Mid
	}

	if !dara.IsNil(request.Operator) {
		query["Operator"] = request.Operator
	}

	if !dara.IsNil(request.RegionCode) {
		query["RegionCode"] = request.RegionCode
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyHybridCloudServer"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyHybridCloudServerResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies hybrid cloud node information.
//
// Description:
//
// Before calling this operation, make sure that the hybrid cloud feature is enabled for the WAF instance. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the returned parameter Details.HybridCloud is true, the hybrid cloud feature is enabled. If it is not enabled, log on to the WAF console and upgrade the instance to enable the hybrid cloud feature.
//
// @param request - ModifyHybridCloudServerRequest
//
// @return ModifyHybridCloudServerResponse
func (client *Client) ModifyHybridCloudServer(request *ModifyHybridCloudServerRequest) (_result *ModifyHybridCloudServerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyHybridCloudServerResponse{}
	_body, _err := client.ModifyHybridCloudServerWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the automatic scaling policy for the log storage capacity of an instance that uses the pay-as-you-go billing method.
//
// Description:
//
// Before you call this operation, make sure that your Web Application Firewall (WAF) instance uses the pay-as-you-go billing method and the log analysis feature is enabled. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the returned Edition parameter is set to default_version, the instance uses the pay-as-you-go billing method. If the instance does not use the pay-as-you-go billing method, this operation is not supported, and you must purchase a new WAF instance. If the returned Details.LogService parameter is set to true, the log analysis feature is enabled. If the feature is not enabled, log on to the WAF console and upgrade the instance to enable the feature.
//
// @param request - ModifyLogAutoScalePolicyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyLogAutoScalePolicyResponse
func (client *Client) ModifyLogAutoScalePolicyWithOptions(request *ModifyLogAutoScalePolicyRequest, runtime *dara.RuntimeOptions) (_result *ModifyLogAutoScalePolicyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ExpandEnabled) {
		query["ExpandEnabled"] = request.ExpandEnabled
	}

	if !dara.IsNil(request.ExpandMaxCapacityTB) {
		query["ExpandMaxCapacityTB"] = request.ExpandMaxCapacityTB
	}

	if !dara.IsNil(request.ExpandStepTB) {
		query["ExpandStepTB"] = request.ExpandStepTB
	}

	if !dara.IsNil(request.ExpandThresholdPercent) {
		query["ExpandThresholdPercent"] = request.ExpandThresholdPercent
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyLogAutoScalePolicy"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyLogAutoScalePolicyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the automatic scaling policy for the log storage capacity of an instance that uses the pay-as-you-go billing method.
//
// Description:
//
// Before you call this operation, make sure that your Web Application Firewall (WAF) instance uses the pay-as-you-go billing method and the log analysis feature is enabled. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the returned Edition parameter is set to default_version, the instance uses the pay-as-you-go billing method. If the instance does not use the pay-as-you-go billing method, this operation is not supported, and you must purchase a new WAF instance. If the returned Details.LogService parameter is set to true, the log analysis feature is enabled. If the feature is not enabled, log on to the WAF console and upgrade the instance to enable the feature.
//
// @param request - ModifyLogAutoScalePolicyRequest
//
// @return ModifyLogAutoScalePolicyResponse
func (client *Client) ModifyLogAutoScalePolicy(request *ModifyLogAutoScalePolicyRequest) (_result *ModifyLogAutoScalePolicyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyLogAutoScalePolicyResponse{}
	_body, _err := client.ModifyLogAutoScalePolicyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the log delivery configuration for hybrid cloud.
//
// Description:
//
// Before calling this operation, make sure that the WAF instance has purchased hybrid cloud extension nodes. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the returned Details.HybridCloudNodeExtend parameter is greater than 0, hybrid cloud extension nodes have been purchased. If not, log on to the WAF console and purchase hybrid cloud extension nodes by upgrading the instance.
//
// @param request - ModifyLogDeliveryConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyLogDeliveryConfigResponse
func (client *Client) ModifyLogDeliveryConfigWithOptions(request *ModifyLogDeliveryConfigRequest, runtime *dara.RuntimeOptions) (_result *ModifyLogDeliveryConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DeliveryDetail) {
		query["DeliveryDetail"] = request.DeliveryDetail
	}

	if !dara.IsNil(request.DeliveryName) {
		query["DeliveryName"] = request.DeliveryName
	}

	if !dara.IsNil(request.DeliveryType) {
		query["DeliveryType"] = request.DeliveryType
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyLogDeliveryConfig"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyLogDeliveryConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the log delivery configuration for hybrid cloud.
//
// Description:
//
// Before calling this operation, make sure that the WAF instance has purchased hybrid cloud extension nodes. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the returned Details.HybridCloudNodeExtend parameter is greater than 0, hybrid cloud extension nodes have been purchased. If not, log on to the WAF console and purchase hybrid cloud extension nodes by upgrading the instance.
//
// @param request - ModifyLogDeliveryConfigRequest
//
// @return ModifyLogDeliveryConfigResponse
func (client *Client) ModifyLogDeliveryConfig(request *ModifyLogDeliveryConfigRequest) (_result *ModifyLogDeliveryConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyLogDeliveryConfigResponse{}
	_body, _err := client.ModifyLogDeliveryConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the IP blacklist for critical event protection.
//
// Description:
//
// Before you call this operation, make sure that the WAF instance supports critical event protection. Critical event protection must be purchased separately as an upgrade. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the returned Details.MajorProtection parameter is set to true, the instance supports critical event protection. If the instance does not support critical event protection, you can upgrade the instance to enable this feature.
//
// @param request - ModifyMajorProtectionBlackIpRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyMajorProtectionBlackIpResponse
func (client *Client) ModifyMajorProtectionBlackIpWithOptions(request *ModifyMajorProtectionBlackIpRequest, runtime *dara.RuntimeOptions) (_result *ModifyMajorProtectionBlackIpResponse, _err error) {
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

	if !dara.IsNil(request.ExpiredTime) {
		query["ExpiredTime"] = request.ExpiredTime
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.IpList) {
		query["IpList"] = request.IpList
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.RuleId) {
		query["RuleId"] = request.RuleId
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyMajorProtectionBlackIp"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyMajorProtectionBlackIpResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the IP blacklist for critical event protection.
//
// Description:
//
// Before you call this operation, make sure that the WAF instance supports critical event protection. Critical event protection must be purchased separately as an upgrade. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the returned Details.MajorProtection parameter is set to true, the instance supports critical event protection. If the instance does not support critical event protection, you can upgrade the instance to enable this feature.
//
// @param request - ModifyMajorProtectionBlackIpRequest
//
// @return ModifyMajorProtectionBlackIpResponse
func (client *Client) ModifyMajorProtectionBlackIp(request *ModifyMajorProtectionBlackIpRequest) (_result *ModifyMajorProtectionBlackIpResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyMajorProtectionBlackIpResponse{}
	_body, _err := client.ModifyMajorProtectionBlackIpWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the information of member accounts in the multi-account management feature.
//
// Description:
//
// Before you call this operation, make sure that the WAF instance supports the multi-account management feature and the current account is configured as a WAF delegated administrator. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the Details.ResourceDirectory response parameter is set to true, the instance supports the multi-account management feature. If the instance does not support the feature, you can upgrade the instance to enable it. You can also call the [DescribeAccountDelegatedStatus](https://help.aliyun.com/document_detail/2716807.html) operation to check whether the current account is a WAF delegated administrator. If the account is not a delegated administrator, refer to the [Multi-account management](https://help.aliyun.com/document_detail/2709681.html) documentation to configure a WAF delegated administrator in the resource directory first.
//
// @param request - ModifyMemberAccountRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyMemberAccountResponse
func (client *Client) ModifyMemberAccountWithOptions(request *ModifyMemberAccountRequest, runtime *dara.RuntimeOptions) (_result *ModifyMemberAccountResponse, _err error) {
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

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MemberAccountId) {
		query["MemberAccountId"] = request.MemberAccountId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.SourceIp) {
		query["SourceIp"] = request.SourceIp
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyMemberAccount"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyMemberAccountResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the information of member accounts in the multi-account management feature.
//
// Description:
//
// Before you call this operation, make sure that the WAF instance supports the multi-account management feature and the current account is configured as a WAF delegated administrator. You can call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query the instance details. If the Details.ResourceDirectory response parameter is set to true, the instance supports the multi-account management feature. If the instance does not support the feature, you can upgrade the instance to enable it. You can also call the [DescribeAccountDelegatedStatus](https://help.aliyun.com/document_detail/2716807.html) operation to check whether the current account is a WAF delegated administrator. If the account is not a delegated administrator, refer to the [Multi-account management](https://help.aliyun.com/document_detail/2709681.html) documentation to configure a WAF delegated administrator in the resource directory first.
//
// @param request - ModifyMemberAccountRequest
//
// @return ModifyMemberAccountResponse
func (client *Client) ModifyMemberAccount(request *ModifyMemberAccountRequest) (_result *ModifyMemberAccountResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyMemberAccountResponse{}
	_body, _err := client.ModifyMemberAccountWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the protection status of Web Application Firewall (WAF).
//
// @param request - ModifyPauseProtectionStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyPauseProtectionStatusResponse
func (client *Client) ModifyPauseProtectionStatusWithOptions(request *ModifyPauseProtectionStatusRequest, runtime *dara.RuntimeOptions) (_result *ModifyPauseProtectionStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.PauseStatus) {
		query["PauseStatus"] = request.PauseStatus
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyPauseProtectionStatus"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyPauseProtectionStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the protection status of Web Application Firewall (WAF).
//
// @param request - ModifyPauseProtectionStatusRequest
//
// @return ModifyPauseProtectionStatusResponse
func (client *Client) ModifyPauseProtectionStatus(request *ModifyPauseProtectionStatusRequest) (_result *ModifyPauseProtectionStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyPauseProtectionStatusResponse{}
	_body, _err := client.ModifyPauseProtectionStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the external log delivery status of a protected object.
//
// @param request - ModifyResourceLogDeliveryStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyResourceLogDeliveryStatusResponse
func (client *Client) ModifyResourceLogDeliveryStatusWithOptions(request *ModifyResourceLogDeliveryStatusRequest, runtime *dara.RuntimeOptions) (_result *ModifyResourceLogDeliveryStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DeliveryName) {
		query["DeliveryName"] = request.DeliveryName
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Resource) {
		query["Resource"] = request.Resource
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyResourceLogDeliveryStatus"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyResourceLogDeliveryStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the external log delivery status of a protected object.
//
// @param request - ModifyResourceLogDeliveryStatusRequest
//
// @return ModifyResourceLogDeliveryStatusResponse
func (client *Client) ModifyResourceLogDeliveryStatus(request *ModifyResourceLogDeliveryStatusRequest) (_result *ModifyResourceLogDeliveryStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyResourceLogDeliveryStatusResponse{}
	_body, _err := client.ModifyResourceLogDeliveryStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the log field configuration of a protected object.
//
// Description:
//
// Before you invoke this operation, make sure you have completed the following steps:
//
// 1. Invoke the [DescribeDefenseResourceNames](https://help.aliyun.com/document_detail/2773867.html) operation to obtain the names of created protected objects.
//
// 2. Invoke the [DescribeResourceLogStatus](https://help.aliyun.com/document_detail/461429.html) operation to query the enabling status of logs for the protected object. If logging is not enabled, invoke the [ModifyResourceLogStatus](https://help.aliyun.com/document_detail/461427.html) operation to enable logging (Status=true).
//
// After completing the preceding steps, invoke this operation to modify the log field configuration of the protected object.
//
// @param request - ModifyResourceLogFieldConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyResourceLogFieldConfigResponse
func (client *Client) ModifyResourceLogFieldConfigWithOptions(request *ModifyResourceLogFieldConfigRequest, runtime *dara.RuntimeOptions) (_result *ModifyResourceLogFieldConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DeliveryType) {
		query["DeliveryType"] = request.DeliveryType
	}

	if !dara.IsNil(request.ExtendConfig) {
		query["ExtendConfig"] = request.ExtendConfig
	}

	if !dara.IsNil(request.FieldList) {
		query["FieldList"] = request.FieldList
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.LogDeliveryStrategy) {
		query["LogDeliveryStrategy"] = request.LogDeliveryStrategy
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Resource) {
		query["Resource"] = request.Resource
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyResourceLogFieldConfig"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyResourceLogFieldConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the log field configuration of a protected object.
//
// Description:
//
// Before you invoke this operation, make sure you have completed the following steps:
//
// 1. Invoke the [DescribeDefenseResourceNames](https://help.aliyun.com/document_detail/2773867.html) operation to obtain the names of created protected objects.
//
// 2. Invoke the [DescribeResourceLogStatus](https://help.aliyun.com/document_detail/461429.html) operation to query the enabling status of logs for the protected object. If logging is not enabled, invoke the [ModifyResourceLogStatus](https://help.aliyun.com/document_detail/461427.html) operation to enable logging (Status=true).
//
// After completing the preceding steps, invoke this operation to modify the log field configuration of the protected object.
//
// @param request - ModifyResourceLogFieldConfigRequest
//
// @return ModifyResourceLogFieldConfigResponse
func (client *Client) ModifyResourceLogFieldConfig(request *ModifyResourceLogFieldConfigRequest) (_result *ModifyResourceLogFieldConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyResourceLogFieldConfigResponse{}
	_body, _err := client.ModifyResourceLogFieldConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the log status of a protected object.
//
// @param tmpReq - ModifyResourceLogStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyResourceLogStatusResponse
func (client *Client) ModifyResourceLogStatusWithOptions(tmpReq *ModifyResourceLogStatusRequest, runtime *dara.RuntimeOptions) (_result *ModifyResourceLogStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ModifyResourceLogStatusShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.TraceConfig) {
		request.TraceConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TraceConfig, dara.String("TraceConfig"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.DryRun) {
		query["DryRun"] = request.DryRun
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Resource) {
		query["Resource"] = request.Resource
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	if !dara.IsNil(request.TraceConfigShrink) {
		query["TraceConfig"] = request.TraceConfigShrink
	}

	if !dara.IsNil(request.TraceStatus) {
		query["TraceStatus"] = request.TraceStatus
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyResourceLogStatus"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyResourceLogStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the log status of a protected object.
//
// @param request - ModifyResourceLogStatusRequest
//
// @return ModifyResourceLogStatusResponse
func (client *Client) ModifyResourceLogStatus(request *ModifyResourceLogStatusRequest) (_result *ModifyResourceLogStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyResourceLogStatusResponse{}
	_body, _err := client.ModifyResourceLogStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Binds or unbinds protection resources to or from a protection template.
//
// @param request - ModifyTemplateResourcesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyTemplateResourcesResponse
func (client *Client) ModifyTemplateResourcesWithOptions(request *ModifyTemplateResourcesRequest, runtime *dara.RuntimeOptions) (_result *ModifyTemplateResourcesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BindAssets) {
		query["BindAssets"] = request.BindAssets
	}

	if !dara.IsNil(request.BindResourceGroups) {
		query["BindResourceGroups"] = request.BindResourceGroups
	}

	if !dara.IsNil(request.BindResources) {
		query["BindResources"] = request.BindResources
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.DryRun) {
		query["DryRun"] = request.DryRun
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	if !dara.IsNil(request.UnbindAssets) {
		query["UnbindAssets"] = request.UnbindAssets
	}

	if !dara.IsNil(request.UnbindResourceGroups) {
		query["UnbindResourceGroups"] = request.UnbindResourceGroups
	}

	if !dara.IsNil(request.UnbindResources) {
		query["UnbindResources"] = request.UnbindResources
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyTemplateResources"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyTemplateResourcesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Binds or unbinds protection resources to or from a protection template.
//
// @param request - ModifyTemplateResourcesRequest
//
// @return ModifyTemplateResourcesResponse
func (client *Client) ModifyTemplateResources(request *ModifyTemplateResourcesRequest) (_result *ModifyTemplateResourcesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyTemplateResourcesResponse{}
	_body, _err := client.ModifyTemplateResourcesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the default field configuration of the log service for a user.
//
// Description:
//
// Before calling this operation, make sure that the log service is activated for the WAF instance. Call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the Details.LogService response parameter is true, the log service is activated. If the log service is not activated, log on to the WAF console and upgrade the instance to activate the log service.
//
// @param request - ModifyUserLogFieldConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyUserLogFieldConfigResponse
func (client *Client) ModifyUserLogFieldConfigWithOptions(request *ModifyUserLogFieldConfigRequest, runtime *dara.RuntimeOptions) (_result *ModifyUserLogFieldConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DeliveryType) {
		query["DeliveryType"] = request.DeliveryType
	}

	if !dara.IsNil(request.ExtendConfig) {
		query["ExtendConfig"] = request.ExtendConfig
	}

	if !dara.IsNil(request.FieldList) {
		query["FieldList"] = request.FieldList
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.LogDeliveryStrategy) {
		query["LogDeliveryStrategy"] = request.LogDeliveryStrategy
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyUserLogFieldConfig"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyUserLogFieldConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the default field configuration of the log service for a user.
//
// Description:
//
// Before calling this operation, make sure that the log service is activated for the WAF instance. Call the [DescribeInstance](https://help.aliyun.com/document_detail/433756.html) operation to query instance details. If the Details.LogService response parameter is true, the log service is activated. If the log service is not activated, log on to the WAF console and upgrade the instance to activate the log service.
//
// @param request - ModifyUserLogFieldConfigRequest
//
// @return ModifyUserLogFieldConfigResponse
func (client *Client) ModifyUserLogFieldConfig(request *ModifyUserLogFieldConfigRequest) (_result *ModifyUserLogFieldConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyUserLogFieldConfigResponse{}
	_body, _err := client.ModifyUserLogFieldConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables or disables Simple Log Service for WAF.
//
// @param request - ModifyUserWafLogStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyUserWafLogStatusResponse
func (client *Client) ModifyUserWafLogStatusWithOptions(request *ModifyUserWafLogStatusRequest, runtime *dara.RuntimeOptions) (_result *ModifyUserWafLogStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.LogRegionId) {
		query["LogRegionId"] = request.LogRegionId
	}

	if !dara.IsNil(request.LogStatus) {
		query["LogStatus"] = request.LogStatus
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyUserWafLogStatus"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyUserWafLogStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables or disables Simple Log Service for WAF.
//
// @param request - ModifyUserWafLogStatusRequest
//
// @return ModifyUserWafLogStatusResponse
func (client *Client) ModifyUserWafLogStatus(request *ModifyUserWafLogStatusRequest) (_result *ModifyUserWafLogStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyUserWafLogStatusResponse{}
	_body, _err := client.ModifyUserWafLogStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Re-onboards a cloud service to Web Application Firewall (WAF). This operation is used only when the cloud native mode status is Protection Exception.
//
// @param request - ReCreateCloudResourceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ReCreateCloudResourceResponse
func (client *Client) ReCreateCloudResourceWithOptions(request *ReCreateCloudResourceRequest, runtime *dara.RuntimeOptions) (_result *ReCreateCloudResourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CloudResourceId) {
		query["CloudResourceId"] = request.CloudResourceId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Port) {
		query["Port"] = request.Port
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceInstanceId) {
		query["ResourceInstanceId"] = request.ResourceInstanceId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	if !dara.IsNil(request.ResourceProduct) {
		query["ResourceProduct"] = request.ResourceProduct
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ReCreateCloudResource"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ReCreateCloudResourceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Re-onboards a cloud service to Web Application Firewall (WAF). This operation is used only when the cloud native mode status is Protection Exception.
//
// @param request - ReCreateCloudResourceRequest
//
// @return ReCreateCloudResourceResponse
func (client *Client) ReCreateCloudResource(request *ReCreateCloudResourceRequest) (_result *ReCreateCloudResourceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ReCreateCloudResourceResponse{}
	_body, _err := client.ReCreateCloudResourceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Releases a WAF 3.0 instance.
//
// @param request - ReleaseInstanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ReleaseInstanceResponse
func (client *Client) ReleaseInstanceWithOptions(request *ReleaseInstanceRequest, runtime *dara.RuntimeOptions) (_result *ReleaseInstanceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ReleaseInstance"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ReleaseInstanceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Releases a WAF 3.0 instance.
//
// @param request - ReleaseInstanceRequest
//
// @return ReleaseInstanceResponse
func (client *Client) ReleaseInstance(request *ReleaseInstanceRequest) (_result *ReleaseInstanceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ReleaseInstanceResponse{}
	_body, _err := client.ReleaseInstanceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Synchronizes Elastic Compute Service (ECS), Classic Load Balancer (CLB), and Network Load Balancer (NLB) instances to Web Application Firewall (WAF).
//
// Description:
//
// After you call this operation, the system performs the synchronization asynchronously. You can call the [DescribeProductInstances](https://help.aliyun.com/document_detail/2743168.html) operation to query the synchronization result.
//
// @param request - SyncProductInstanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SyncProductInstanceResponse
func (client *Client) SyncProductInstanceWithOptions(request *SyncProductInstanceRequest, runtime *dara.RuntimeOptions) (_result *SyncProductInstanceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceManagerResourceGroupId) {
		query["ResourceManagerResourceGroupId"] = request.ResourceManagerResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SyncProductInstance"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SyncProductInstanceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Synchronizes Elastic Compute Service (ECS), Classic Load Balancer (CLB), and Network Load Balancer (NLB) instances to Web Application Firewall (WAF).
//
// Description:
//
// After you call this operation, the system performs the synchronization asynchronously. You can call the [DescribeProductInstances](https://help.aliyun.com/document_detail/2743168.html) operation to query the synchronization result.
//
// @param request - SyncProductInstanceRequest
//
// @return SyncProductInstanceResponse
func (client *Client) SyncProductInstance(request *SyncProductInstanceRequest) (_result *SyncProductInstanceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SyncProductInstanceResponse{}
	_body, _err := client.SyncProductInstanceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Adds tags to resources.
//
// @param request - TagResourcesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return TagResourcesResponse
func (client *Client) TagResourcesWithOptions(request *TagResourcesRequest, runtime *dara.RuntimeOptions) (_result *TagResourcesResponse, _err error) {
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

	if !dara.IsNil(request.ResourceId) {
		query["ResourceId"] = request.ResourceId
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
		Action:      dara.String("TagResources"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &TagResourcesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds tags to resources.
//
// @param request - TagResourcesRequest
//
// @return TagResourcesResponse
func (client *Client) TagResources(request *TagResourcesRequest) (_result *TagResourcesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &TagResourcesResponse{}
	_body, _err := client.TagResourcesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Removes and deletes tags from one or more specified resources.
//
// @param request - UntagResourcesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UntagResourcesResponse
func (client *Client) UntagResourcesWithOptions(request *UntagResourcesRequest, runtime *dara.RuntimeOptions) (_result *UntagResourcesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.All) {
		query["All"] = request.All
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceId) {
		query["ResourceId"] = request.ResourceId
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.TagKey) {
		query["TagKey"] = request.TagKey
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UntagResources"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UntagResourcesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Removes and deletes tags from one or more specified resources.
//
// @param request - UntagResourcesRequest
//
// @return UntagResourcesResponse
func (client *Client) UntagResources(request *UntagResourcesRequest) (_result *UntagResourcesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UntagResourcesResponse{}
	_body, _err := client.UntagResourcesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Verifies the ownership of a domain name.
//
// @param request - VerifyDomainOwnerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return VerifyDomainOwnerResponse
func (client *Client) VerifyDomainOwnerWithOptions(request *VerifyDomainOwnerRequest, runtime *dara.RuntimeOptions) (_result *VerifyDomainOwnerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DomainName) {
		query["DomainName"] = request.DomainName
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Protocol) {
		query["Protocol"] = request.Protocol
	}

	if !dara.IsNil(request.VerifyType) {
		query["VerifyType"] = request.VerifyType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("VerifyDomainOwner"),
		Version:     dara.String("2021-10-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &VerifyDomainOwnerResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Verifies the ownership of a domain name.
//
// @param request - VerifyDomainOwnerRequest
//
// @return VerifyDomainOwnerResponse
func (client *Client) VerifyDomainOwner(request *VerifyDomainOwnerRequest) (_result *VerifyDomainOwnerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &VerifyDomainOwnerResponse{}
	_body, _err := client.VerifyDomainOwnerWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

var _darabonbaProductVersion = func() string {
	info, ok := _uaDebug.ReadBuildInfo()
	if !ok {
		return "u"
	}
	pkg := _uaReflect.TypeOf((*Client)(nil)).Elem().PkgPath()
	for _, dep := range info.Deps {
		if dep.Path != pkg && dep.Path+"/client" != pkg {
			continue
		}
		if dep.Replace != nil {
			dep = dep.Replace
		}
		if _uaStrings.HasPrefix(dep.Version, "v") {
			return dep.Version
		}
	}
	return "u"
}()
