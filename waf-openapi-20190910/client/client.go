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
// Uploads the certificate and private key for an added domain name.
//
// Description:
//
// Updates the uploaded certificate and private key for a specified domain name.
//
// @param request - CreateCertificateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateCertificateResponse
func (client *Client) CreateCertificateWithOptions(request *CreateCertificateRequest, runtime *dara.RuntimeOptions) (_result *CreateCertificateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Certificate) {
		query["Certificate"] = request.Certificate
	}

	if !dara.IsNil(request.CertificateName) {
		query["CertificateName"] = request.CertificateName
	}

	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.PrivateKey) {
		query["PrivateKey"] = request.PrivateKey
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateCertificate"),
		Version:     dara.String("2019-09-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateCertificateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Uploads the certificate and private key for an added domain name.
//
// Description:
//
// Updates the uploaded certificate and private key for a specified domain name.
//
// @param request - CreateCertificateRequest
//
// @return CreateCertificateResponse
func (client *Client) CreateCertificate(request *CreateCertificateRequest) (_result *CreateCertificateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateCertificateResponse{}
	_body, _err := client.CreateCertificateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a certificate for a specified domain name based on the certificate ID.
//
// Description:
//
// This operation adds an SSL certificate to a specified domain name by using the certificate ID. Before you call this operation, you can call [DescribeCertificates](https://help.aliyun.com/document_detail/160783.html) to query the IDs of all SSL certificates associated with the domain name. To ensure system stability, the queries per second (QPS) limit per user is 10. If this limit is exceeded, API calls are throttled, which may affect your services. Plan your API calls accordingly.
//
// @param request - CreateCertificateByCertificateIdRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateCertificateByCertificateIdResponse
func (client *Client) CreateCertificateByCertificateIdWithOptions(request *CreateCertificateByCertificateIdRequest, runtime *dara.RuntimeOptions) (_result *CreateCertificateByCertificateIdResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CertificateId) {
		query["CertificateId"] = request.CertificateId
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

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateCertificateByCertificateId"),
		Version:     dara.String("2019-09-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateCertificateByCertificateIdResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a certificate for a specified domain name based on the certificate ID.
//
// Description:
//
// This operation adds an SSL certificate to a specified domain name by using the certificate ID. Before you call this operation, you can call [DescribeCertificates](https://help.aliyun.com/document_detail/160783.html) to query the IDs of all SSL certificates associated with the domain name. To ensure system stability, the queries per second (QPS) limit per user is 10. If this limit is exceeded, API calls are throttled, which may affect your services. Plan your API calls accordingly.
//
// @param request - CreateCertificateByCertificateIdRequest
//
// @return CreateCertificateByCertificateIdResponse
func (client *Client) CreateCertificateByCertificateId(request *CreateCertificateByCertificateIdRequest) (_result *CreateCertificateByCertificateIdResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateCertificateByCertificateIdResponse{}
	_body, _err := client.CreateCertificateByCertificateIdWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Adds a domain name to a WAF instance for protection.
//
// @param request - CreateDomainRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDomainResponse
func (client *Client) CreateDomainWithOptions(request *CreateDomainRequest, runtime *dara.RuntimeOptions) (_result *CreateDomainResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AccessHeaderMode) {
		query["AccessHeaderMode"] = request.AccessHeaderMode
	}

	if !dara.IsNil(request.AccessHeaders) {
		query["AccessHeaders"] = request.AccessHeaders
	}

	if !dara.IsNil(request.AccessType) {
		query["AccessType"] = request.AccessType
	}

	if !dara.IsNil(request.CloudNativeInstances) {
		query["CloudNativeInstances"] = request.CloudNativeInstances
	}

	if !dara.IsNil(request.ClusterType) {
		query["ClusterType"] = request.ClusterType
	}

	if !dara.IsNil(request.ConnectionTime) {
		query["ConnectionTime"] = request.ConnectionTime
	}

	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
	}

	if !dara.IsNil(request.Http2Port) {
		query["Http2Port"] = request.Http2Port
	}

	if !dara.IsNil(request.HttpPort) {
		query["HttpPort"] = request.HttpPort
	}

	if !dara.IsNil(request.HttpToUserIp) {
		query["HttpToUserIp"] = request.HttpToUserIp
	}

	if !dara.IsNil(request.HttpsPort) {
		query["HttpsPort"] = request.HttpsPort
	}

	if !dara.IsNil(request.HttpsRedirect) {
		query["HttpsRedirect"] = request.HttpsRedirect
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.IpFollowStatus) {
		query["IpFollowStatus"] = request.IpFollowStatus
	}

	if !dara.IsNil(request.IsAccessProduct) {
		query["IsAccessProduct"] = request.IsAccessProduct
	}

	if !dara.IsNil(request.Keepalive) {
		query["Keepalive"] = request.Keepalive
	}

	if !dara.IsNil(request.KeepaliveRequests) {
		query["KeepaliveRequests"] = request.KeepaliveRequests
	}

	if !dara.IsNil(request.KeepaliveTimeout) {
		query["KeepaliveTimeout"] = request.KeepaliveTimeout
	}

	if !dara.IsNil(request.LoadBalancing) {
		query["LoadBalancing"] = request.LoadBalancing
	}

	if !dara.IsNil(request.LogHeaders) {
		query["LogHeaders"] = request.LogHeaders
	}

	if !dara.IsNil(request.ReadTime) {
		query["ReadTime"] = request.ReadTime
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.Retry) {
		query["Retry"] = request.Retry
	}

	if !dara.IsNil(request.SniHost) {
		query["SniHost"] = request.SniHost
	}

	if !dara.IsNil(request.SniStatus) {
		query["SniStatus"] = request.SniStatus
	}

	if !dara.IsNil(request.SourceIps) {
		query["SourceIps"] = request.SourceIps
	}

	if !dara.IsNil(request.WriteTime) {
		query["WriteTime"] = request.WriteTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDomain"),
		Version:     dara.String("2019-09-10"),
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
// Adds a domain name to a WAF instance for protection.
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
// Creates a configuration rule in a specified Web Application Firewall (WAF) protection module, such as web intrusion prevention, data security, advanced protection, bot management, access control, or rate limiting.
//
// Description:
//
// This operation creates a rule configuration in a specified WAF protection module, such as web intrusion prevention, data security, advanced protection, bot management, access control, or rate limiting. You can specify the protection module by setting the **DefenseType*	- parameter. For more information about the valid values, see the description of the **DefenseType*	- request parameter.
//
// Note: To ensure system stability, the queries per second (QPS) limit for a single user is 10. If the limit is exceeded, API calls are throttled, which may affect your business. Call this operation as needed.
//
// @param request - CreateProtectionModuleRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateProtectionModuleRuleResponse
func (client *Client) CreateProtectionModuleRuleWithOptions(request *CreateProtectionModuleRuleRequest, runtime *dara.RuntimeOptions) (_result *CreateProtectionModuleRuleResponse, _err error) {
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

	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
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

	if !dara.IsNil(request.Rule) {
		query["Rule"] = request.Rule
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateProtectionModuleRule"),
		Version:     dara.String("2019-09-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateProtectionModuleRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a configuration rule in a specified Web Application Firewall (WAF) protection module, such as web intrusion prevention, data security, advanced protection, bot management, access control, or rate limiting.
//
// Description:
//
// This operation creates a rule configuration in a specified WAF protection module, such as web intrusion prevention, data security, advanced protection, bot management, access control, or rate limiting. You can specify the protection module by setting the **DefenseType*	- parameter. For more information about the valid values, see the description of the **DefenseType*	- request parameter.
//
// Note: To ensure system stability, the queries per second (QPS) limit for a single user is 10. If the limit is exceeded, API calls are throttled, which may affect your business. Call this operation as needed.
//
// @param request - CreateProtectionModuleRuleRequest
//
// @return CreateProtectionModuleRuleResponse
func (client *Client) CreateProtectionModuleRule(request *CreateProtectionModuleRuleRequest) (_result *CreateProtectionModuleRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateProtectionModuleRuleResponse{}
	_body, _err := client.CreateProtectionModuleRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes the configuration of a specified domain name.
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
	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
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

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDomain"),
		Version:     dara.String("2019-09-10"),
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
// Deletes the configuration of a specified domain name.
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
// Releases a pay-as-you-go Web Application Firewall (WAF) instance or an expired subscription instance.
//
// Description:
//
// After an instance is released, all data related to the instance is permanently lost and unrecoverable. Proceed with caution.
//
// @param request - DeleteInstanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteInstanceResponse
func (client *Client) DeleteInstanceWithOptions(request *DeleteInstanceRequest, runtime *dara.RuntimeOptions) (_result *DeleteInstanceResponse, _err error) {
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

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteInstance"),
		Version:     dara.String("2019-09-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteInstanceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Releases a pay-as-you-go Web Application Firewall (WAF) instance or an expired subscription instance.
//
// Description:
//
// After an instance is released, all data related to the instance is permanently lost and unrecoverable. Proceed with caution.
//
// @param request - DeleteInstanceRequest
//
// @return DeleteInstanceResponse
func (client *Client) DeleteInstance(request *DeleteInstanceRequest) (_result *DeleteInstanceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteInstanceResponse{}
	_body, _err := client.DeleteInstanceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a rule configured in a specified protection module.
//
// Description:
//
// This operation deletes a rule configured in a specified protection module. To ensure system stability, the queries per second (QPS) limit per user is 10. If you exceed this limit, API calls are throttled, which may affect your services. Call this API at a reasonable frequency.
//
// @param request - DeleteProtectionModuleRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteProtectionModuleRuleResponse
func (client *Client) DeleteProtectionModuleRuleWithOptions(request *DeleteProtectionModuleRuleRequest, runtime *dara.RuntimeOptions) (_result *DeleteProtectionModuleRuleResponse, _err error) {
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

	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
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

	if !dara.IsNil(request.RuleId) {
		query["RuleId"] = request.RuleId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteProtectionModuleRule"),
		Version:     dara.String("2019-09-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteProtectionModuleRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a rule configured in a specified protection module.
//
// Description:
//
// This operation deletes a rule configured in a specified protection module. To ensure system stability, the queries per second (QPS) limit per user is 10. If you exceed this limit, API calls are throttled, which may affect your services. Call this API at a reasonable frequency.
//
// @param request - DeleteProtectionModuleRuleRequest
//
// @return DeleteProtectionModuleRuleResponse
func (client *Client) DeleteProtectionModuleRule(request *DeleteProtectionModuleRuleRequest) (_result *DeleteProtectionModuleRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteProtectionModuleRuleResponse{}
	_body, _err := client.DeleteProtectionModuleRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Checks whether the uploaded certificate and private key match for the configuration of a specified domain name.
//
// @param request - DescribeCertMatchStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeCertMatchStatusResponse
func (client *Client) DescribeCertMatchStatusWithOptions(request *DescribeCertMatchStatusRequest, runtime *dara.RuntimeOptions) (_result *DescribeCertMatchStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Certificate) {
		query["Certificate"] = request.Certificate
	}

	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.PrivateKey) {
		query["PrivateKey"] = request.PrivateKey
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeCertMatchStatus"),
		Version:     dara.String("2019-09-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeCertMatchStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Checks whether the uploaded certificate and private key match for the configuration of a specified domain name.
//
// @param request - DescribeCertMatchStatusRequest
//
// @return DescribeCertMatchStatusResponse
func (client *Client) DescribeCertMatchStatus(request *DescribeCertMatchStatusRequest) (_result *DescribeCertMatchStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeCertMatchStatusResponse{}
	_body, _err := client.DescribeCertMatchStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the available existing certificates for a specified domain name, which are certificates already managed in SSL Certificates Service.
//
// Description:
//
// This operation queries the SSL certificates associated with a domain name. These certificates are purchased through Alibaba Cloud SSL Certificates Service or uploaded to the service for hosting. The query returns information such as the certificate ID, name, associated domain names, and Subject Alternative Name (SAN) extension attributes. To ensure system stability, the queries per second (QPS) limit per user is 10. If this limit is exceeded, API calls are throttled, which may affect your services. Call this operation at a reasonable frequency.
//
// @param request - DescribeCertificatesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeCertificatesResponse
func (client *Client) DescribeCertificatesWithOptions(request *DescribeCertificatesRequest, runtime *dara.RuntimeOptions) (_result *DescribeCertificatesResponse, _err error) {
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

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeCertificates"),
		Version:     dara.String("2019-09-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeCertificatesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the available existing certificates for a specified domain name, which are certificates already managed in SSL Certificates Service.
//
// Description:
//
// This operation queries the SSL certificates associated with a domain name. These certificates are purchased through Alibaba Cloud SSL Certificates Service or uploaded to the service for hosting. The query returns information such as the certificate ID, name, associated domain names, and Subject Alternative Name (SAN) extension attributes. To ensure system stability, the queries per second (QPS) limit per user is 10. If this limit is exceeded, API calls are throttled, which may affect your services. Call this operation at a reasonable frequency.
//
// @param request - DescribeCertificatesRequest
//
// @return DescribeCertificatesResponse
func (client *Client) DescribeCertificates(request *DescribeCertificatesRequest) (_result *DescribeCertificatesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeCertificatesResponse{}
	_body, _err := client.DescribeCertificatesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the configuration information of a domain name added to WAF.
//
// @param request - DescribeDomainRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDomainResponse
func (client *Client) DescribeDomainWithOptions(request *DescribeDomainRequest, runtime *dara.RuntimeOptions) (_result *DescribeDomainResponse, _err error) {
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

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDomain"),
		Version:     dara.String("2019-09-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDomainResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the configuration information of a domain name added to WAF.
//
// @param request - DescribeDomainRequest
//
// @return DescribeDomainResponse
func (client *Client) DescribeDomain(request *DescribeDomainRequest) (_result *DescribeDomainResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDomainResponse{}
	_body, _err := client.DescribeDomainWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the detailed configurations of domain names added to WAF for protection.
//
// Description:
//
// This operation queries the detailed configurations of domain names added to WAF for protection, such as the CNAME address, origin server addresses, and HTTP and HTTPS port lists. To ensure system stability, the queries per second (QPS) limit per user is 50. If this limit is exceeded, API calls are throttled, which may affect your services. Make API calls at a reasonable frequency.
//
// @param request - DescribeDomainAdvanceConfigsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDomainAdvanceConfigsResponse
func (client *Client) DescribeDomainAdvanceConfigsWithOptions(request *DescribeDomainAdvanceConfigsRequest, runtime *dara.RuntimeOptions) (_result *DescribeDomainAdvanceConfigsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DomainList) {
		query["DomainList"] = request.DomainList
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

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDomainAdvanceConfigs"),
		Version:     dara.String("2019-09-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDomainAdvanceConfigsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the detailed configurations of domain names added to WAF for protection.
//
// Description:
//
// This operation queries the detailed configurations of domain names added to WAF for protection, such as the CNAME address, origin server addresses, and HTTP and HTTPS port lists. To ensure system stability, the queries per second (QPS) limit per user is 50. If this limit is exceeded, API calls are throttled, which may affect your services. Make API calls at a reasonable frequency.
//
// @param request - DescribeDomainAdvanceConfigsRequest
//
// @return DescribeDomainAdvanceConfigsResponse
func (client *Client) DescribeDomainAdvanceConfigs(request *DescribeDomainAdvanceConfigsRequest) (_result *DescribeDomainAdvanceConfigsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDomainAdvanceConfigsResponse{}
	_body, _err := client.DescribeDomainAdvanceConfigsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the basic configurations of website domains that are added to WAF for protection.
//
// Description:
//
// This operation performs a paging query on the basic configurations (hereinafter referred to as domain configurations) of website domains that are added to WAF for protection. The configurations include the status of domain configurations and the status and mode of default protection modules, such as the rule protection engine, HTTP flood protection, and custom mitigation policy. To ensure system stability, the queries per second (QPS) limit for a single user is 50. If you call the API beyond the limit, the requests will be throttled, which may affect your business. Call this operation at a reasonable frequency.
//
// @param request - DescribeDomainBasicConfigsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDomainBasicConfigsResponse
func (client *Client) DescribeDomainBasicConfigsWithOptions(request *DescribeDomainBasicConfigsRequest, runtime *dara.RuntimeOptions) (_result *DescribeDomainBasicConfigsResponse, _err error) {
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

	if !dara.IsNil(request.CloudNativeProductId) {
		query["CloudNativeProductId"] = request.CloudNativeProductId
	}

	if !dara.IsNil(request.DomainKey) {
		query["DomainKey"] = request.DomainKey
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

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDomainBasicConfigs"),
		Version:     dara.String("2019-09-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDomainBasicConfigsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the basic configurations of website domains that are added to WAF for protection.
//
// Description:
//
// This operation performs a paging query on the basic configurations (hereinafter referred to as domain configurations) of website domains that are added to WAF for protection. The configurations include the status of domain configurations and the status and mode of default protection modules, such as the rule protection engine, HTTP flood protection, and custom mitigation policy. To ensure system stability, the queries per second (QPS) limit for a single user is 50. If you call the API beyond the limit, the requests will be throttled, which may affect your business. Call this operation at a reasonable frequency.
//
// @param request - DescribeDomainBasicConfigsRequest
//
// @return DescribeDomainBasicConfigsResponse
func (client *Client) DescribeDomainBasicConfigs(request *DescribeDomainBasicConfigsRequest) (_result *DescribeDomainBasicConfigsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDomainBasicConfigsResponse{}
	_body, _err := client.DescribeDomainBasicConfigsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Invokes DescribeDomainList to perform a paged query for the list of domain names added to WAF protection with paging support.
//
// Description:
//
// This operation can also be used to query all domain names added to WAF protection, but it does not support paged query (that is, it can only return all domain names at once without paging). For scenarios with a large number of domain names, invoke this operation to perform a paged query (which displays results by paging and supports conditional query).
//
// @param request - DescribeDomainListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDomainListResponse
func (client *Client) DescribeDomainListWithOptions(request *DescribeDomainListRequest, runtime *dara.RuntimeOptions) (_result *DescribeDomainListResponse, _err error) {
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

	if !dara.IsNil(request.DomainNames) {
		query["DomainNames"] = request.DomainNames
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.IsSub) {
		query["IsSub"] = request.IsSub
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

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDomainList"),
		Version:     dara.String("2019-09-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDomainListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Invokes DescribeDomainList to perform a paged query for the list of domain names added to WAF protection with paging support.
//
// Description:
//
// This operation can also be used to query all domain names added to WAF protection, but it does not support paged query (that is, it can only return all domain names at once without paging). For scenarios with a large number of domain names, invoke this operation to perform a paged query (which displays results by paging and supports conditional query).
//
// @param request - DescribeDomainListRequest
//
// @return DescribeDomainListResponse
func (client *Client) DescribeDomainList(request *DescribeDomainListRequest) (_result *DescribeDomainListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDomainListResponse{}
	_body, _err := client.DescribeDomainListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of domain names added to a specified WAF instance.
//
// @param request - DescribeDomainNamesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDomainNamesResponse
func (client *Client) DescribeDomainNamesWithOptions(request *DescribeDomainNamesRequest, runtime *dara.RuntimeOptions) (_result *DescribeDomainNamesResponse, _err error) {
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

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDomainNames"),
		Version:     dara.String("2019-09-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDomainNamesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of domain names added to a specified WAF instance.
//
// @param request - DescribeDomainNamesRequest
//
// @return DescribeDomainNamesResponse
func (client *Client) DescribeDomainNames(request *DescribeDomainNamesRequest) (_result *DescribeDomainNamesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDomainNamesResponse{}
	_body, _err := client.DescribeDomainNamesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the ID of the protection rule group bound to a domain name and the status of the intelligent rule hosting feature.
//
// Description:
//
// Queries the ID of the protection rule group bound to a specified domain name and the status of the intelligent rule hosting feature in the rule protection engine.
//
// Note that to ensure system stability, the queries per second (QPS) limit for a single user is 10. If the limit is exceeded, API calls are throttled, which may affect your business. Call this operation as needed.
//
// @param request - DescribeDomainRuleGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDomainRuleGroupResponse
func (client *Client) DescribeDomainRuleGroupWithOptions(request *DescribeDomainRuleGroupRequest, runtime *dara.RuntimeOptions) (_result *DescribeDomainRuleGroupResponse, _err error) {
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

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDomainRuleGroup"),
		Version:     dara.String("2019-09-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDomainRuleGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the ID of the protection rule group bound to a domain name and the status of the intelligent rule hosting feature.
//
// Description:
//
// Queries the ID of the protection rule group bound to a specified domain name and the status of the intelligent rule hosting feature in the rule protection engine.
//
// Note that to ensure system stability, the queries per second (QPS) limit for a single user is 10. If the limit is exceeded, API calls are throttled, which may affect your business. Call this operation as needed.
//
// @param request - DescribeDomainRuleGroupRequest
//
// @return DescribeDomainRuleGroupResponse
func (client *Client) DescribeDomainRuleGroup(request *DescribeDomainRuleGroupRequest) (_result *DescribeDomainRuleGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDomainRuleGroupResponse{}
	_body, _err := client.DescribeDomainRuleGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of the WAF instance within the current Alibaba Cloud account.
//
// Description:
//
// This operation queries the details of the WAF instance within the current Alibaba Cloud account, such as the instance ID, edition, status, and expiration time. To ensure system stability, the queries per second (QPS) limit for a single user is 50. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable frequency.
//
// @param request - DescribeInstanceInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeInstanceInfoResponse
func (client *Client) DescribeInstanceInfoWithOptions(request *DescribeInstanceInfoRequest, runtime *dara.RuntimeOptions) (_result *DescribeInstanceInfoResponse, _err error) {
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

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeInstanceInfo"),
		Version:     dara.String("2019-09-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeInstanceInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of the WAF instance within the current Alibaba Cloud account.
//
// Description:
//
// This operation queries the details of the WAF instance within the current Alibaba Cloud account, such as the instance ID, edition, status, and expiration time. To ensure system stability, the queries per second (QPS) limit for a single user is 50. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable frequency.
//
// @param request - DescribeInstanceInfoRequest
//
// @return DescribeInstanceInfoResponse
func (client *Client) DescribeInstanceInfo(request *DescribeInstanceInfoRequest) (_result *DescribeInstanceInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeInstanceInfoResponse{}
	_body, _err := client.DescribeInstanceInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the specification information of a WAF instance.
//
// @param request - DescribeInstanceSpecInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeInstanceSpecInfoResponse
func (client *Client) DescribeInstanceSpecInfoWithOptions(request *DescribeInstanceSpecInfoRequest, runtime *dara.RuntimeOptions) (_result *DescribeInstanceSpecInfoResponse, _err error) {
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

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeInstanceSpecInfo"),
		Version:     dara.String("2019-09-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeInstanceSpecInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the specification information of a WAF instance.
//
// @param request - DescribeInstanceSpecInfoRequest
//
// @return DescribeInstanceSpecInfoResponse
func (client *Client) DescribeInstanceSpecInfo(request *DescribeInstanceSpecInfoRequest) (_result *DescribeInstanceSpecInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeInstanceSpecInfoResponse{}
	_body, _err := client.DescribeInstanceSpecInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the log collection status of domain names that are added to WAF for protection.
//
// @param request - DescribeLogServiceStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeLogServiceStatusResponse
func (client *Client) DescribeLogServiceStatusWithOptions(request *DescribeLogServiceStatusRequest, runtime *dara.RuntimeOptions) (_result *DescribeLogServiceStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DomainNames) {
		query["DomainNames"] = request.DomainNames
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

	if !dara.IsNil(request.Region) {
		query["Region"] = request.Region
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeLogServiceStatus"),
		Version:     dara.String("2019-09-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeLogServiceStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the log collection status of domain names that are added to WAF for protection.
//
// @param request - DescribeLogServiceStatusRequest
//
// @return DescribeLogServiceStatusResponse
func (client *Client) DescribeLogServiceStatus(request *DescribeLogServiceStatusRequest) (_result *DescribeLogServiceStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeLogServiceStatusResponse{}
	_body, _err := client.DescribeLogServiceStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the region codes supported by the region-level IP blacklist of WAF.
//
// Description:
//
// Queries the region codes supported by the region-level IP blacklist of Web Application Firewall (WAF). To ensure system stability, the queries per second (QPS) limit per user is 100. If this limit is exceeded, API calls are throttled, which may affect your services. Call this API at a reasonable frequency.
//
// @param request - DescribeProtectionModuleCodeConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeProtectionModuleCodeConfigResponse
func (client *Client) DescribeProtectionModuleCodeConfigWithOptions(request *DescribeProtectionModuleCodeConfigRequest, runtime *dara.RuntimeOptions) (_result *DescribeProtectionModuleCodeConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CodeType) {
		query["CodeType"] = request.CodeType
	}

	if !dara.IsNil(request.CodeValue) {
		query["CodeValue"] = request.CodeValue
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

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeProtectionModuleCodeConfig"),
		Version:     dara.String("2019-09-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeProtectionModuleCodeConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the region codes supported by the region-level IP blacklist of WAF.
//
// Description:
//
// Queries the region codes supported by the region-level IP blacklist of Web Application Firewall (WAF). To ensure system stability, the queries per second (QPS) limit per user is 100. If this limit is exceeded, API calls are throttled, which may affect your services. Call this API at a reasonable frequency.
//
// @param request - DescribeProtectionModuleCodeConfigRequest
//
// @return DescribeProtectionModuleCodeConfigResponse
func (client *Client) DescribeProtectionModuleCodeConfig(request *DescribeProtectionModuleCodeConfigRequest) (_result *DescribeProtectionModuleCodeConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeProtectionModuleCodeConfigResponse{}
	_body, _err := client.DescribeProtectionModuleCodeConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the current protection pattern configured for a specified domain name, such as the regular expression protection engine, big data deep learning engine, HTTP flood protection, data risk control, and proactive defense.
//
// Description:
//
// This operation queries the current protection pattern used by a specified protection module in the website protection settings. Protection modules include the rule protection engine, deep learning engine, HTTP flood protection, data risk control, and proactive defense.
//
// You can set the **DefenseType*	- parameter to specify the protection module to query. For more information about the valid values of this parameter, see the description of the **DefenseType*	- request parameter.
//
// Before you call this operation, you must call the [CreateDomain](https://help.aliyun.com/document_detail/160780.html) operation to create a website configuration and add the domain name of your website to WAF for protection.
//
// To ensure system stability, the queries per second (QPS) limit for a single user is 10. If the limit is exceeded, the system throttles your requests, which may affect your business. Call the API at a reasonable frequency.
//
// @param request - DescribeProtectionModuleModeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeProtectionModuleModeResponse
func (client *Client) DescribeProtectionModuleModeWithOptions(request *DescribeProtectionModuleModeRequest, runtime *dara.RuntimeOptions) (_result *DescribeProtectionModuleModeResponse, _err error) {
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

	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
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

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeProtectionModuleMode"),
		Version:     dara.String("2019-09-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeProtectionModuleModeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the current protection pattern configured for a specified domain name, such as the regular expression protection engine, big data deep learning engine, HTTP flood protection, data risk control, and proactive defense.
//
// Description:
//
// This operation queries the current protection pattern used by a specified protection module in the website protection settings. Protection modules include the rule protection engine, deep learning engine, HTTP flood protection, data risk control, and proactive defense.
//
// You can set the **DefenseType*	- parameter to specify the protection module to query. For more information about the valid values of this parameter, see the description of the **DefenseType*	- request parameter.
//
// Before you call this operation, you must call the [CreateDomain](https://help.aliyun.com/document_detail/160780.html) operation to create a website configuration and add the domain name of your website to WAF for protection.
//
// To ensure system stability, the queries per second (QPS) limit for a single user is 10. If the limit is exceeded, the system throttles your requests, which may affect your business. Call the API at a reasonable frequency.
//
// @param request - DescribeProtectionModuleModeRequest
//
// @return DescribeProtectionModuleModeResponse
func (client *Client) DescribeProtectionModuleMode(request *DescribeProtectionModuleModeRequest) (_result *DescribeProtectionModuleModeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeProtectionModuleModeResponse{}
	_body, _err := client.DescribeProtectionModuleModeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the configuration records of WAF protection features, such as web intrusion prevention, data security, bot management, access control or throttling, and website whitelists.
//
// Description:
//
// Queries the configuration records of rules for a specified WAF protection feature module through a paged query. The modules include web intrusion prevention, data security, bot management, access control or throttling, and website whitelists.
//
// You can specify the protection feature module settings by using the **DefenseType*	- parameter. For more information about the valid values of this parameter, see the description of the **DefenseType*	- request parameter.
//
// To ensure system stability, the queries per second (QPS) limit for a single user is 50. If the limit is exceeded, API invocations are throttled, which may affect your business. Invoke this operation properly.
//
// @param request - DescribeProtectionModuleRulesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeProtectionModuleRulesResponse
func (client *Client) DescribeProtectionModuleRulesWithOptions(request *DescribeProtectionModuleRulesRequest, runtime *dara.RuntimeOptions) (_result *DescribeProtectionModuleRulesResponse, _err error) {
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

	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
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

	if !dara.IsNil(request.Query) {
		query["Query"] = request.Query
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeProtectionModuleRules"),
		Version:     dara.String("2019-09-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeProtectionModuleRulesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the configuration records of WAF protection features, such as web intrusion prevention, data security, bot management, access control or throttling, and website whitelists.
//
// Description:
//
// Queries the configuration records of rules for a specified WAF protection feature module through a paged query. The modules include web intrusion prevention, data security, bot management, access control or throttling, and website whitelists.
//
// You can specify the protection feature module settings by using the **DefenseType*	- parameter. For more information about the valid values of this parameter, see the description of the **DefenseType*	- request parameter.
//
// To ensure system stability, the queries per second (QPS) limit for a single user is 50. If the limit is exceeded, API invocations are throttled, which may affect your business. Invoke this operation properly.
//
// @param request - DescribeProtectionModuleRulesRequest
//
// @return DescribeProtectionModuleRulesResponse
func (client *Client) DescribeProtectionModuleRules(request *DescribeProtectionModuleRulesRequest) (_result *DescribeProtectionModuleRulesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeProtectionModuleRulesResponse{}
	_body, _err := client.DescribeProtectionModuleRulesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the status of WAF protection features, including web intrusion prevention, data security, advanced protection, bot management, and access control or throttling modules.
//
// Description:
//
// Queries the enabling status of a specified WAF protection feature module. You can set the **DefenseType*	- parameter to specify the protection feature module to query. For the meaning of specific parameter values, refer to the description of the **DefenseType*	- request parameter. To ensure system stability, the queries per second (QPS) limit for a single user is 50. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable frequency.
//
// @param request - DescribeProtectionModuleStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeProtectionModuleStatusResponse
func (client *Client) DescribeProtectionModuleStatusWithOptions(request *DescribeProtectionModuleStatusRequest, runtime *dara.RuntimeOptions) (_result *DescribeProtectionModuleStatusResponse, _err error) {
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

	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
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

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeProtectionModuleStatus"),
		Version:     dara.String("2019-09-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeProtectionModuleStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the status of WAF protection features, including web intrusion prevention, data security, advanced protection, bot management, and access control or throttling modules.
//
// Description:
//
// Queries the enabling status of a specified WAF protection feature module. You can set the **DefenseType*	- parameter to specify the protection feature module to query. For the meaning of specific parameter values, refer to the description of the **DefenseType*	- request parameter. To ensure system stability, the queries per second (QPS) limit for a single user is 50. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable frequency.
//
// @param request - DescribeProtectionModuleStatusRequest
//
// @return DescribeProtectionModuleStatusResponse
func (client *Client) DescribeProtectionModuleStatus(request *DescribeProtectionModuleStatusRequest) (_result *DescribeProtectionModuleStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeProtectionModuleStatusResponse{}
	_body, _err := client.DescribeProtectionModuleStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a paging query on regular expression rule groups.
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
	if !dara.IsNil(request.CurrentPage) {
		query["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.PolicyId) {
		query["PolicyId"] = request.PolicyId
	}

	if !dara.IsNil(request.Region) {
		query["Region"] = request.Region
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.SourceIp) {
		query["SourceIp"] = request.SourceIp
	}

	if !dara.IsNil(request.Type) {
		query["Type"] = request.Type
	}

	if !dara.IsNil(request.WafLang) {
		query["WafLang"] = request.WafLang
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeRuleGroups"),
		Version:     dara.String("2019-09-10"),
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
// Performs a paging query on regular expression rule groups.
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
// Performs paging for a paged query of rules in a regular expression rule group.
//
// @param request - DescribeRulesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeRulesResponse
func (client *Client) DescribeRulesWithOptions(request *DescribeRulesRequest, runtime *dara.RuntimeOptions) (_result *DescribeRulesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationType) {
		query["ApplicationType"] = request.ApplicationType
	}

	if !dara.IsNil(request.CveIdKey) {
		query["CveIdKey"] = request.CveIdKey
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

	if !dara.IsNil(request.ProtectionType) {
		query["ProtectionType"] = request.ProtectionType
	}

	if !dara.IsNil(request.Region) {
		query["Region"] = request.Region
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.RiskLevel) {
		query["RiskLevel"] = request.RiskLevel
	}

	if !dara.IsNil(request.RuleGroupId) {
		query["RuleGroupId"] = request.RuleGroupId
	}

	if !dara.IsNil(request.RuleIdKey) {
		query["RuleIdKey"] = request.RuleIdKey
	}

	if !dara.IsNil(request.SourceIp) {
		query["SourceIp"] = request.SourceIp
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeRules"),
		Version:     dara.String("2019-09-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeRulesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs paging for a paged query of rules in a regular expression rule group.
//
// @param request - DescribeRulesRequest
//
// @return DescribeRulesResponse
func (client *Client) DescribeRules(request *DescribeRulesRequest) (_result *DescribeRulesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeRulesResponse{}
	_body, _err := client.DescribeRulesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the CIDR blocks of back-to-origin IP addresses used by WAF protection clusters.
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

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeWafSourceIpSegment"),
		Version:     dara.String("2019-09-10"),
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
// Queries the CIDR blocks of back-to-origin IP addresses used by WAF protection clusters.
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
// Modifies the configuration of an existing domain name.
//
// @param request - ModifyDomainRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyDomainResponse
func (client *Client) ModifyDomainWithOptions(request *ModifyDomainRequest, runtime *dara.RuntimeOptions) (_result *ModifyDomainResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AccessHeaderMode) {
		query["AccessHeaderMode"] = request.AccessHeaderMode
	}

	if !dara.IsNil(request.AccessHeaders) {
		query["AccessHeaders"] = request.AccessHeaders
	}

	if !dara.IsNil(request.AccessType) {
		query["AccessType"] = request.AccessType
	}

	if !dara.IsNil(request.CloudNativeInstances) {
		query["CloudNativeInstances"] = request.CloudNativeInstances
	}

	if !dara.IsNil(request.ClusterType) {
		query["ClusterType"] = request.ClusterType
	}

	if !dara.IsNil(request.ConnectionTime) {
		query["ConnectionTime"] = request.ConnectionTime
	}

	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
	}

	if !dara.IsNil(request.Http2Port) {
		query["Http2Port"] = request.Http2Port
	}

	if !dara.IsNil(request.HttpPort) {
		query["HttpPort"] = request.HttpPort
	}

	if !dara.IsNil(request.HttpToUserIp) {
		query["HttpToUserIp"] = request.HttpToUserIp
	}

	if !dara.IsNil(request.HttpsPort) {
		query["HttpsPort"] = request.HttpsPort
	}

	if !dara.IsNil(request.HttpsRedirect) {
		query["HttpsRedirect"] = request.HttpsRedirect
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.IpFollowStatus) {
		query["IpFollowStatus"] = request.IpFollowStatus
	}

	if !dara.IsNil(request.IsAccessProduct) {
		query["IsAccessProduct"] = request.IsAccessProduct
	}

	if !dara.IsNil(request.Keepalive) {
		query["Keepalive"] = request.Keepalive
	}

	if !dara.IsNil(request.KeepaliveRequests) {
		query["KeepaliveRequests"] = request.KeepaliveRequests
	}

	if !dara.IsNil(request.KeepaliveTimeout) {
		query["KeepaliveTimeout"] = request.KeepaliveTimeout
	}

	if !dara.IsNil(request.LoadBalancing) {
		query["LoadBalancing"] = request.LoadBalancing
	}

	if !dara.IsNil(request.LogHeaders) {
		query["LogHeaders"] = request.LogHeaders
	}

	if !dara.IsNil(request.ReadTime) {
		query["ReadTime"] = request.ReadTime
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.Retry) {
		query["Retry"] = request.Retry
	}

	if !dara.IsNil(request.SniHost) {
		query["SniHost"] = request.SniHost
	}

	if !dara.IsNil(request.SniStatus) {
		query["SniStatus"] = request.SniStatus
	}

	if !dara.IsNil(request.SourceIps) {
		query["SourceIps"] = request.SourceIps
	}

	if !dara.IsNil(request.WriteTime) {
		query["WriteTime"] = request.WriteTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyDomain"),
		Version:     dara.String("2019-09-10"),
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
// Modifies the configuration of an existing domain name.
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
// Enables or disables the IPv6 security protection feature for a specified domain name.
//
// @param request - ModifyDomainIpv6StatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyDomainIpv6StatusResponse
func (client *Client) ModifyDomainIpv6StatusWithOptions(request *ModifyDomainIpv6StatusRequest, runtime *dara.RuntimeOptions) (_result *ModifyDomainIpv6StatusResponse, _err error) {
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

	if !dara.IsNil(request.Enabled) {
		query["Enabled"] = request.Enabled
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

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyDomainIpv6Status"),
		Version:     dara.String("2019-09-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyDomainIpv6StatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables or disables the IPv6 security protection feature for a specified domain name.
//
// @param request - ModifyDomainIpv6StatusRequest
//
// @return ModifyDomainIpv6StatusResponse
func (client *Client) ModifyDomainIpv6Status(request *ModifyDomainIpv6StatusRequest) (_result *ModifyDomainIpv6StatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyDomainIpv6StatusResponse{}
	_body, _err := client.ModifyDomainIpv6StatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables or disables the log search feature for a specified domain name.
//
// Description:
//
// The log search feature has been upgraded to the Simple Log Service for WAF feature. For more information, see [Simple Log Service for WAF](https://help.aliyun.com/document_detail/100503.html). This operation is applicable only to existing users who have the log search feature. To enable or disable Simple Log Service for WAF for a domain name, call the [ModifyLogServiceStatus](https://help.aliyun.com/document_detail/162742.html) operation.
//
// @param request - ModifyLogRetrievalStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyLogRetrievalStatusResponse
func (client *Client) ModifyLogRetrievalStatusWithOptions(request *ModifyLogRetrievalStatusRequest, runtime *dara.RuntimeOptions) (_result *ModifyLogRetrievalStatusResponse, _err error) {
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

	if !dara.IsNil(request.Enabled) {
		query["Enabled"] = request.Enabled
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

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyLogRetrievalStatus"),
		Version:     dara.String("2019-09-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyLogRetrievalStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables or disables the log search feature for a specified domain name.
//
// Description:
//
// The log search feature has been upgraded to the Simple Log Service for WAF feature. For more information, see [Simple Log Service for WAF](https://help.aliyun.com/document_detail/100503.html). This operation is applicable only to existing users who have the log search feature. To enable or disable Simple Log Service for WAF for a domain name, call the [ModifyLogServiceStatus](https://help.aliyun.com/document_detail/162742.html) operation.
//
// @param request - ModifyLogRetrievalStatusRequest
//
// @return ModifyLogRetrievalStatusResponse
func (client *Client) ModifyLogRetrievalStatus(request *ModifyLogRetrievalStatusRequest) (_result *ModifyLogRetrievalStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyLogRetrievalStatusResponse{}
	_body, _err := client.ModifyLogRetrievalStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables or disables the log collection feature for a specified domain name.
//
// Description:
//
// Before you enable the log collection feature for a domain name, make sure that the real-time log query and analysis feature is enabled for the WAF instance and that WAF is authorized to deliver recorded logs to your dedicated Logstore in Simple Log Service.
//
// For more information, see [Real-time log query and analysis](https://help.aliyun.com/document_detail/100503.html).
//
// @param request - ModifyLogServiceStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyLogServiceStatusResponse
func (client *Client) ModifyLogServiceStatusWithOptions(request *ModifyLogServiceStatusRequest, runtime *dara.RuntimeOptions) (_result *ModifyLogServiceStatusResponse, _err error) {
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

	if !dara.IsNil(request.Enabled) {
		query["Enabled"] = request.Enabled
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

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyLogServiceStatus"),
		Version:     dara.String("2019-09-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyLogServiceStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables or disables the log collection feature for a specified domain name.
//
// Description:
//
// Before you enable the log collection feature for a domain name, make sure that the real-time log query and analysis feature is enabled for the WAF instance and that WAF is authorized to deliver recorded logs to your dedicated Logstore in Simple Log Service.
//
// For more information, see [Real-time log query and analysis](https://help.aliyun.com/document_detail/100503.html).
//
// @param request - ModifyLogServiceStatusRequest
//
// @return ModifyLogServiceStatusResponse
func (client *Client) ModifyLogServiceStatus(request *ModifyLogServiceStatusRequest) (_result *ModifyLogServiceStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyLogServiceStatusResponse{}
	_body, _err := client.ModifyLogServiceStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the WAF protection mode for modules such as the RegEx protection engine, big data deep learning engine, CC attack protection, data risk control, and proactive defense.
//
// Description:
//
// You can specify the protection module by setting the **DefenseType*	- parameter. For more information about the valid values, see the description of the **DefenseType*	- request parameter.
//
// @param request - ModifyProtectionModuleModeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyProtectionModuleModeResponse
func (client *Client) ModifyProtectionModuleModeWithOptions(request *ModifyProtectionModuleModeRequest, runtime *dara.RuntimeOptions) (_result *ModifyProtectionModuleModeResponse, _err error) {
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

	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Mode) {
		query["Mode"] = request.Mode
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyProtectionModuleMode"),
		Version:     dara.String("2019-09-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyProtectionModuleModeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the WAF protection mode for modules such as the RegEx protection engine, big data deep learning engine, CC attack protection, data risk control, and proactive defense.
//
// Description:
//
// You can specify the protection module by setting the **DefenseType*	- parameter. For more information about the valid values, see the description of the **DefenseType*	- request parameter.
//
// @param request - ModifyProtectionModuleModeRequest
//
// @return ModifyProtectionModuleModeResponse
func (client *Client) ModifyProtectionModuleMode(request *ModifyProtectionModuleModeRequest) (_result *ModifyProtectionModuleModeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyProtectionModuleModeResponse{}
	_body, _err := client.ModifyProtectionModuleModeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the configuration rules of WAF protection features, such as web intrusion prevention, data security, advanced protection, bot management, access control, throttling, and whitelists.
//
// Description:
//
// This operation modifies the rule configurations of a specified WAF protection module, including web intrusion prevention, data security, advanced protection, bot management, access control or throttling, and whitelist modules. You can specify the protection module by setting the **DefenseType*	- parameter. For more information about the valid values, see the description of the **DefenseType*	- request parameter.
//
// To ensure system stability, the queries per second (QPS) is limited to 10 per user. If the limit is exceeded, API calls are throttled, which may affect your business. Call this operation appropriately.
//
// @param request - ModifyProtectionModuleRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyProtectionModuleRuleResponse
func (client *Client) ModifyProtectionModuleRuleWithOptions(request *ModifyProtectionModuleRuleRequest, runtime *dara.RuntimeOptions) (_result *ModifyProtectionModuleRuleResponse, _err error) {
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

	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.LockVersion) {
		query["LockVersion"] = request.LockVersion
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.Rule) {
		query["Rule"] = request.Rule
	}

	if !dara.IsNil(request.RuleId) {
		query["RuleId"] = request.RuleId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyProtectionModuleRule"),
		Version:     dara.String("2019-09-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyProtectionModuleRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the configuration rules of WAF protection features, such as web intrusion prevention, data security, advanced protection, bot management, access control, throttling, and whitelists.
//
// Description:
//
// This operation modifies the rule configurations of a specified WAF protection module, including web intrusion prevention, data security, advanced protection, bot management, access control or throttling, and whitelist modules. You can specify the protection module by setting the **DefenseType*	- parameter. For more information about the valid values, see the description of the **DefenseType*	- request parameter.
//
// To ensure system stability, the queries per second (QPS) is limited to 10 per user. If the limit is exceeded, API calls are throttled, which may affect your business. Call this operation appropriately.
//
// @param request - ModifyProtectionModuleRuleRequest
//
// @return ModifyProtectionModuleRuleResponse
func (client *Client) ModifyProtectionModuleRule(request *ModifyProtectionModuleRuleRequest) (_result *ModifyProtectionModuleRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyProtectionModuleRuleResponse{}
	_body, _err := client.ModifyProtectionModuleRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables or disables specified WAF protection features, such as web intrusion prevention, data security, advanced protection, bot management, access control, or rate limiting.
//
// Description:
//
// This operation enables or disables a specified WAF protection feature module.
//
// You can specify the protection feature module to configure by setting the **DefenseType*	- parameter. For more information about the valid values, see the description of the **DefenseType*	- request parameter.
//
// To ensure system stability, the queries per second (QPS) limit for a single user is 20. If the limit is exceeded, API calls are throttled, which may affect your services. Call the API at a reasonable frequency.
//
// @param request - ModifyProtectionModuleStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyProtectionModuleStatusResponse
func (client *Client) ModifyProtectionModuleStatusWithOptions(request *ModifyProtectionModuleStatusRequest, runtime *dara.RuntimeOptions) (_result *ModifyProtectionModuleStatusResponse, _err error) {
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

	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ModuleStatus) {
		query["ModuleStatus"] = request.ModuleStatus
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyProtectionModuleStatus"),
		Version:     dara.String("2019-09-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyProtectionModuleStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables or disables specified WAF protection features, such as web intrusion prevention, data security, advanced protection, bot management, access control, or rate limiting.
//
// Description:
//
// This operation enables or disables a specified WAF protection feature module.
//
// You can specify the protection feature module to configure by setting the **DefenseType*	- parameter. For more information about the valid values, see the description of the **DefenseType*	- request parameter.
//
// To ensure system stability, the queries per second (QPS) limit for a single user is 20. If the limit is exceeded, API calls are throttled, which may affect your services. Call the API at a reasonable frequency.
//
// @param request - ModifyProtectionModuleStatusRequest
//
// @return ModifyProtectionModuleStatusResponse
func (client *Client) ModifyProtectionModuleStatus(request *ModifyProtectionModuleStatusRequest) (_result *ModifyProtectionModuleStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyProtectionModuleStatusResponse{}
	_body, _err := client.ModifyProtectionModuleStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the cache of a page protected by a specified web tamper-proofing rule.
//
// @param request - ModifyProtectionRuleCacheStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyProtectionRuleCacheStatusResponse
func (client *Client) ModifyProtectionRuleCacheStatusWithOptions(request *ModifyProtectionRuleCacheStatusRequest, runtime *dara.RuntimeOptions) (_result *ModifyProtectionRuleCacheStatusResponse, _err error) {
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

	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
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

	if !dara.IsNil(request.RuleId) {
		query["RuleId"] = request.RuleId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyProtectionRuleCacheStatus"),
		Version:     dara.String("2019-09-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyProtectionRuleCacheStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the cache of a page protected by a specified web tamper-proofing rule.
//
// @param request - ModifyProtectionRuleCacheStatusRequest
//
// @return ModifyProtectionRuleCacheStatusResponse
func (client *Client) ModifyProtectionRuleCacheStatus(request *ModifyProtectionRuleCacheStatusRequest) (_result *ModifyProtectionRuleCacheStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyProtectionRuleCacheStatusResponse{}
	_body, _err := client.ModifyProtectionRuleCacheStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables or disables WAF protection feature modules for a domain name, such as web tamper-proofing, legitimate crawlers, crawler threat intelligence, custom protection policies, and website whitelists.
//
// Description:
//
// You can specify the protection module by setting the **DefenseType*	- parameter. For more information about the valid values, see the description of the **DefenseType*	- request parameter.
//
// @param request - ModifyProtectionRuleStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyProtectionRuleStatusResponse
func (client *Client) ModifyProtectionRuleStatusWithOptions(request *ModifyProtectionRuleStatusRequest, runtime *dara.RuntimeOptions) (_result *ModifyProtectionRuleStatusResponse, _err error) {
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

	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.LockVersion) {
		query["LockVersion"] = request.LockVersion
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.RuleId) {
		query["RuleId"] = request.RuleId
	}

	if !dara.IsNil(request.RuleStatus) {
		query["RuleStatus"] = request.RuleStatus
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyProtectionRuleStatus"),
		Version:     dara.String("2019-09-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyProtectionRuleStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables or disables WAF protection feature modules for a domain name, such as web tamper-proofing, legitimate crawlers, crawler threat intelligence, custom protection policies, and website whitelists.
//
// Description:
//
// You can specify the protection module by setting the **DefenseType*	- parameter. For more information about the valid values, see the description of the **DefenseType*	- request parameter.
//
// @param request - ModifyProtectionRuleStatusRequest
//
// @return ModifyProtectionRuleStatusResponse
func (client *Client) ModifyProtectionRuleStatus(request *ModifyProtectionRuleStatusRequest) (_result *ModifyProtectionRuleStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyProtectionRuleStatusResponse{}
	_body, _err := client.ModifyProtectionRuleStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Moves a WAF resource to a different resource group.
//
// Description:
//
// A WAF resource represents a domain name that is added to WAF for protection. A resource group is a mechanism for organizing and managing resources within an Alibaba Cloud account. Resource groups help you manage resources across multiple projects or applications and simplify user authorization management within a single account. Domain name resources added to WAF belong to the default resource group by default. You can move WAF domain name resources to a custom resource group for grouped resource management.
//
// You can create a resource group in the Alibaba Cloud Management Console. For related operations, see [Create a resource group](https://www.alibabacloud.com/help/en/resource-management/user-guide/create-a-resource-group). You can also create a resource group by invoking the Resource Management API. For more information, see [CreateResourceGroup](https://www.alibabacloud.com/help/en/resource-management/api-createresourcegroup).
//
// For more information about resource groups, see [What is Resource Management?](https://www.alibabacloud.com/help/en/resource-management/product-overview/what-is-resource-management).
//
// @param request - MoveResourceGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return MoveResourceGroupResponse
func (client *Client) MoveResourceGroupWithOptions(request *MoveResourceGroupRequest, runtime *dara.RuntimeOptions) (_result *MoveResourceGroupResponse, _err error) {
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

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.ResourceId) {
		query["ResourceId"] = request.ResourceId
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("MoveResourceGroup"),
		Version:     dara.String("2019-09-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &MoveResourceGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Moves a WAF resource to a different resource group.
//
// Description:
//
// A WAF resource represents a domain name that is added to WAF for protection. A resource group is a mechanism for organizing and managing resources within an Alibaba Cloud account. Resource groups help you manage resources across multiple projects or applications and simplify user authorization management within a single account. Domain name resources added to WAF belong to the default resource group by default. You can move WAF domain name resources to a custom resource group for grouped resource management.
//
// You can create a resource group in the Alibaba Cloud Management Console. For related operations, see [Create a resource group](https://www.alibabacloud.com/help/en/resource-management/user-guide/create-a-resource-group). You can also create a resource group by invoking the Resource Management API. For more information, see [CreateResourceGroup](https://www.alibabacloud.com/help/en/resource-management/api-createresourcegroup).
//
// For more information about resource groups, see [What is Resource Management?](https://www.alibabacloud.com/help/en/resource-management/product-overview/what-is-resource-management).
//
// @param request - MoveResourceGroupRequest
//
// @return MoveResourceGroupResponse
func (client *Client) MoveResourceGroup(request *MoveResourceGroupRequest) (_result *MoveResourceGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &MoveResourceGroupResponse{}
	_body, _err := client.MoveResourceGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Configures the protection rule group used by the regular expression protection engine for specified domain names. In addition to the three default system protection rule groups, you can also select a custom rule group.
//
// Description:
//
// This operation configures the protection rule group Settings of the rule protection DPI engine and the enablement status of the intelligent rule hosting feature for specified domain names.
//
// When configuring the Settings for the protection rule group, you can use the built-in Normal, Strict, and Loose protection rule groups of WAF, or select a custom rule group. To ensure system stability, the queries per second (QPS) limit for a single user is 10. If the limit is exceeded when you invoke the API, throttling is triggered, which may affect your services. Invoke this operation properly.
//
//	Notice:  You cannot create custom rule groups by invoking API operations. You must first create a rule group and obtain the corresponding rule group ID on the **Protection Rule Group*	- page under **system administration*	- in the [Web Application Firewall console](https://yundun.console.aliyun.com/?p=wafnext). Then, you can invoke this operation to apply the custom rule group to the domain name.
//
// @param request - SetDomainRuleGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetDomainRuleGroupResponse
func (client *Client) SetDomainRuleGroupWithOptions(request *SetDomainRuleGroupRequest, runtime *dara.RuntimeOptions) (_result *SetDomainRuleGroupResponse, _err error) {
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

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.RuleGroupId) {
		query["RuleGroupId"] = request.RuleGroupId
	}

	if !dara.IsNil(request.WafAiStatus) {
		query["WafAiStatus"] = request.WafAiStatus
	}

	if !dara.IsNil(request.WafVersion) {
		query["WafVersion"] = request.WafVersion
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetDomainRuleGroup"),
		Version:     dara.String("2019-09-10"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetDomainRuleGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Configures the protection rule group used by the regular expression protection engine for specified domain names. In addition to the three default system protection rule groups, you can also select a custom rule group.
//
// Description:
//
// This operation configures the protection rule group Settings of the rule protection DPI engine and the enablement status of the intelligent rule hosting feature for specified domain names.
//
// When configuring the Settings for the protection rule group, you can use the built-in Normal, Strict, and Loose protection rule groups of WAF, or select a custom rule group. To ensure system stability, the queries per second (QPS) limit for a single user is 10. If the limit is exceeded when you invoke the API, throttling is triggered, which may affect your services. Invoke this operation properly.
//
//	Notice:  You cannot create custom rule groups by invoking API operations. You must first create a rule group and obtain the corresponding rule group ID on the **Protection Rule Group*	- page under **system administration*	- in the [Web Application Firewall console](https://yundun.console.aliyun.com/?p=wafnext). Then, you can invoke this operation to apply the custom rule group to the domain name.
//
// @param request - SetDomainRuleGroupRequest
//
// @return SetDomainRuleGroupResponse
func (client *Client) SetDomainRuleGroup(request *SetDomainRuleGroupRequest) (_result *SetDomainRuleGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SetDomainRuleGroupResponse{}
	_body, _err := client.SetDomainRuleGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}
