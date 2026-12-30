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
	client.ProductId = dara.String("cas")
	gatewayClient, _err := gatewayclient.NewClient()
	if _err != nil {
		return _err
	}

	client.Spi = gatewayClient
	client.EndpointRule = dara.String("regional")
	client.EndpointMap = map[string]*string{
		"cn-hangzhou":                 dara.String("cas.aliyuncs.com"),
		"ap-northeast-2-pop":          dara.String("cas.aliyuncs.com"),
		"ap-southeast-3":              dara.String("cas.aliyuncs.com"),
		"ap-southeast-5":              dara.String("cas.aliyuncs.com"),
		"cn-beijing":                  dara.String("cas.aliyuncs.com"),
		"cn-beijing-finance-1":        dara.String("cas.aliyuncs.com"),
		"cn-beijing-finance-pop":      dara.String("cas.aliyuncs.com"),
		"cn-beijing-gov-1":            dara.String("cas.aliyuncs.com"),
		"cn-beijing-nu16-b01":         dara.String("cas.aliyuncs.com"),
		"cn-chengdu":                  dara.String("cas.aliyuncs.com"),
		"cn-edge-1":                   dara.String("cas.aliyuncs.com"),
		"cn-fujian":                   dara.String("cas.aliyuncs.com"),
		"cn-haidian-cm12-c01":         dara.String("cas.aliyuncs.com"),
		"cn-hangzhou-bj-b01":          dara.String("cas.aliyuncs.com"),
		"cn-hangzhou-finance":         dara.String("cas.aliyuncs.com"),
		"cn-hangzhou-internal-prod-1": dara.String("cas.aliyuncs.com"),
		"cn-hangzhou-internal-test-1": dara.String("cas.aliyuncs.com"),
		"cn-hangzhou-internal-test-2": dara.String("cas.aliyuncs.com"),
		"cn-hangzhou-internal-test-3": dara.String("cas.aliyuncs.com"),
		"cn-hangzhou-test-306":        dara.String("cas.aliyuncs.com"),
		"cn-hongkong":                 dara.String("cas.aliyuncs.com"),
		"cn-hongkong-finance-pop":     dara.String("cas.aliyuncs.com"),
		"cn-huhehaote":                dara.String("cas.aliyuncs.com"),
		"cn-huhehaote-nebula-1":       dara.String("cas.aliyuncs.com"),
		"cn-north-2-gov-1":            dara.String("cas.aliyuncs.com"),
		"cn-qingdao":                  dara.String("cas.aliyuncs.com"),
		"cn-qingdao-nebula":           dara.String("cas.aliyuncs.com"),
		"cn-shanghai":                 dara.String("cas.aliyuncs.com"),
		"cn-shanghai-et15-b01":        dara.String("cas.aliyuncs.com"),
		"cn-shanghai-et2-b01":         dara.String("cas.aliyuncs.com"),
		"cn-shanghai-finance-1":       dara.String("cas.aliyuncs.com"),
		"cn-shanghai-inner":           dara.String("cas.aliyuncs.com"),
		"cn-shanghai-internal-test-1": dara.String("cas.aliyuncs.com"),
		"cn-shenzhen":                 dara.String("cas.aliyuncs.com"),
		"cn-shenzhen-finance-1":       dara.String("cas.aliyuncs.com"),
		"cn-shenzhen-inner":           dara.String("cas.aliyuncs.com"),
		"cn-shenzhen-st4-d01":         dara.String("cas.aliyuncs.com"),
		"cn-shenzhen-su18-b01":        dara.String("cas.aliyuncs.com"),
		"cn-wuhan":                    dara.String("cas.aliyuncs.com"),
		"cn-wulanchabu":               dara.String("cas.aliyuncs.com"),
		"cn-yushanfang":               dara.String("cas.aliyuncs.com"),
		"cn-zhangbei":                 dara.String("cas.aliyuncs.com"),
		"cn-zhangbei-na61-b01":        dara.String("cas.aliyuncs.com"),
		"cn-zhangjiakou":              dara.String("cas.aliyuncs.com"),
		"cn-zhangjiakou-na62-a01":     dara.String("cas.aliyuncs.com"),
		"cn-zhengzhou-nebula-1":       dara.String("cas.aliyuncs.com"),
		"eu-west-1":                   dara.String("cas.aliyuncs.com"),
		"eu-west-1-oxs":               dara.String("cas.aliyuncs.com"),
		"rus-west-1-pop":              dara.String("cas.aliyuncs.com"),
		"us-east-1":                   dara.String("cas.aliyuncs.com"),
		"us-west-1":                   dara.String("cas.aliyuncs.com"),
	}
	_err = client.CheckConfig(config)
	if _err != nil {
		return _err
	}
	client.Endpoint, _err = client.GetEndpoint(dara.String("cas"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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
// Allocates the number of certificates to use.
//
// Description:
//
// This operation queries the number of CA certificates (including root CA certificates and subordinate CA certificates) that you have created.
//
// ## QPS limit
//
// The QPS limit for a single user is 10 calls per second. If the limit is exceeded, API calls are throttled, which may affect your services. Make API calls at a reasonable rate.
//
// @param request - AssignCertificateCountRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AssignCertificateCountResponse
func (client *Client) AssignCertificateCountWithOptions(request *AssignCertificateCountRequest, runtime *dara.RuntimeOptions) (_result *AssignCertificateCountResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CaIdentifier) {
		query["CaIdentifier"] = request.CaIdentifier
	}

	if !dara.IsNil(request.CertTotalCount) {
		query["CertTotalCount"] = request.CertTotalCount
	}

	if !dara.IsNil(request.Id) {
		query["Id"] = request.Id
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AssignCertificateCount"),
		Version:     dara.String("2020-06-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AssignCertificateCountResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Allocates the number of certificates to use.
//
// Description:
//
// This operation queries the number of CA certificates (including root CA certificates and subordinate CA certificates) that you have created.
//
// ## QPS limit
//
// The QPS limit for a single user is 10 calls per second. If the limit is exceeded, API calls are throttled, which may affect your services. Make API calls at a reasonable rate.
//
// @param request - AssignCertificateCountRequest
//
// @return AssignCertificateCountResponse
func (client *Client) AssignCertificateCount(request *AssignCertificateCountRequest) (_result *AssignCertificateCountResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AssignCertificateCountResponse{}
	_body, _err := client.AssignCertificateCountWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Issues a single client certificate based on a system-generated certificate signing request (CSR).
//
// Description:
//
// Before you call this operation, you must call [CreateRootCACertificate](https://help.aliyun.com/document_detail/465962.html) to create a root CA certificate and call [CreateSubCACertificate](https://help.aliyun.com/document_detail/465959.html) to create a subordinate CA certificate. Only subordinate CA certificates can issue client certificates.
//
// ## QPS limits
//
// The QPS limit for a single user is 10 queries per second. If the limit is exceeded, API calls are throttled, which may affect your services. Call this operation at a reasonable frequency.
//
// @param request - CreateClientCertificateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateClientCertificateResponse
func (client *Client) CreateClientCertificateWithOptions(request *CreateClientCertificateRequest, runtime *dara.RuntimeOptions) (_result *CreateClientCertificateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AfterTime) {
		query["AfterTime"] = request.AfterTime
	}

	if !dara.IsNil(request.Algorithm) {
		query["Algorithm"] = request.Algorithm
	}

	if !dara.IsNil(request.AliasName) {
		query["AliasName"] = request.AliasName
	}

	if !dara.IsNil(request.AsynchronousFlag) {
		query["AsynchronousFlag"] = request.AsynchronousFlag
	}

	if !dara.IsNil(request.BeforeTime) {
		query["BeforeTime"] = request.BeforeTime
	}

	if !dara.IsNil(request.CommonName) {
		query["CommonName"] = request.CommonName
	}

	if !dara.IsNil(request.Country) {
		query["Country"] = request.Country
	}

	if !dara.IsNil(request.CustomIdentifier) {
		query["CustomIdentifier"] = request.CustomIdentifier
	}

	if !dara.IsNil(request.Days) {
		query["Days"] = request.Days
	}

	if !dara.IsNil(request.EnableCrl) {
		query["EnableCrl"] = request.EnableCrl
	}

	if !dara.IsNil(request.Immediately) {
		query["Immediately"] = request.Immediately
	}

	if !dara.IsNil(request.Locality) {
		query["Locality"] = request.Locality
	}

	if !dara.IsNil(request.Months) {
		query["Months"] = request.Months
	}

	if !dara.IsNil(request.Organization) {
		query["Organization"] = request.Organization
	}

	if !dara.IsNil(request.OrganizationUnit) {
		query["OrganizationUnit"] = request.OrganizationUnit
	}

	if !dara.IsNil(request.ParentIdentifier) {
		query["ParentIdentifier"] = request.ParentIdentifier
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.SanType) {
		query["SanType"] = request.SanType
	}

	if !dara.IsNil(request.SanValue) {
		query["SanValue"] = request.SanValue
	}

	if !dara.IsNil(request.State) {
		query["State"] = request.State
	}

	if !dara.IsNil(request.Tags) {
		query["Tags"] = request.Tags
	}

	if !dara.IsNil(request.Years) {
		query["Years"] = request.Years
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateClientCertificate"),
		Version:     dara.String("2020-06-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateClientCertificateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Issues a single client certificate based on a system-generated certificate signing request (CSR).
//
// Description:
//
// Before you call this operation, you must call [CreateRootCACertificate](https://help.aliyun.com/document_detail/465962.html) to create a root CA certificate and call [CreateSubCACertificate](https://help.aliyun.com/document_detail/465959.html) to create a subordinate CA certificate. Only subordinate CA certificates can issue client certificates.
//
// ## QPS limits
//
// The QPS limit for a single user is 10 queries per second. If the limit is exceeded, API calls are throttled, which may affect your services. Call this operation at a reasonable frequency.
//
// @param request - CreateClientCertificateRequest
//
// @return CreateClientCertificateResponse
func (client *Client) CreateClientCertificate(request *CreateClientCertificateRequest) (_result *CreateClientCertificateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateClientCertificateResponse{}
	_body, _err := client.CreateClientCertificateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Issues a single client certificate based on a custom certificate signing request (CSR).
//
// Description:
//
// Before you call this operation, you must have called [CreateRootCACertificate](https://help.aliyun.com/document_detail/465962.html) to create a root CA certificate and called [CreateSubCACertificate](https://help.aliyun.com/document_detail/465959.html) to create a sub-CA certificate. Only sub-CA certificates can issue client certificates.
//
// ## QPS limit
//
// The single-user QPS limit for this operation is 10 calls per second. If the number of calls per second exceeds the limit, throttling is triggered. This may affect your business. Call this operation as appropriate.
//
// @param request - CreateClientCertificateWithCsrRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateClientCertificateWithCsrResponse
func (client *Client) CreateClientCertificateWithCsrWithOptions(request *CreateClientCertificateWithCsrRequest, runtime *dara.RuntimeOptions) (_result *CreateClientCertificateWithCsrResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AfterTime) {
		query["AfterTime"] = request.AfterTime
	}

	if !dara.IsNil(request.Algorithm) {
		query["Algorithm"] = request.Algorithm
	}

	if !dara.IsNil(request.AsynchronousFlag) {
		query["AsynchronousFlag"] = request.AsynchronousFlag
	}

	if !dara.IsNil(request.BeforeTime) {
		query["BeforeTime"] = request.BeforeTime
	}

	if !dara.IsNil(request.CommonName) {
		query["CommonName"] = request.CommonName
	}

	if !dara.IsNil(request.Country) {
		query["Country"] = request.Country
	}

	if !dara.IsNil(request.Csr) {
		query["Csr"] = request.Csr
	}

	if !dara.IsNil(request.CustomIdentifier) {
		query["CustomIdentifier"] = request.CustomIdentifier
	}

	if !dara.IsNil(request.Days) {
		query["Days"] = request.Days
	}

	if !dara.IsNil(request.EnableCrl) {
		query["EnableCrl"] = request.EnableCrl
	}

	if !dara.IsNil(request.Immediately) {
		query["Immediately"] = request.Immediately
	}

	if !dara.IsNil(request.Locality) {
		query["Locality"] = request.Locality
	}

	if !dara.IsNil(request.Months) {
		query["Months"] = request.Months
	}

	if !dara.IsNil(request.Organization) {
		query["Organization"] = request.Organization
	}

	if !dara.IsNil(request.OrganizationUnit) {
		query["OrganizationUnit"] = request.OrganizationUnit
	}

	if !dara.IsNil(request.ParentIdentifier) {
		query["ParentIdentifier"] = request.ParentIdentifier
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.SanType) {
		query["SanType"] = request.SanType
	}

	if !dara.IsNil(request.SanValue) {
		query["SanValue"] = request.SanValue
	}

	if !dara.IsNil(request.State) {
		query["State"] = request.State
	}

	if !dara.IsNil(request.Tags) {
		query["Tags"] = request.Tags
	}

	if !dara.IsNil(request.Years) {
		query["Years"] = request.Years
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateClientCertificateWithCsr"),
		Version:     dara.String("2020-06-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateClientCertificateWithCsrResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Issues a single client certificate based on a custom certificate signing request (CSR).
//
// Description:
//
// Before you call this operation, you must have called [CreateRootCACertificate](https://help.aliyun.com/document_detail/465962.html) to create a root CA certificate and called [CreateSubCACertificate](https://help.aliyun.com/document_detail/465959.html) to create a sub-CA certificate. Only sub-CA certificates can issue client certificates.
//
// ## QPS limit
//
// The single-user QPS limit for this operation is 10 calls per second. If the number of calls per second exceeds the limit, throttling is triggered. This may affect your business. Call this operation as appropriate.
//
// @param request - CreateClientCertificateWithCsrRequest
//
// @return CreateClientCertificateWithCsrResponse
func (client *Client) CreateClientCertificateWithCsr(request *CreateClientCertificateWithCsrRequest) (_result *CreateClientCertificateWithCsrResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateClientCertificateWithCsrResponse{}
	_body, _err := client.CreateClientCertificateWithCsrWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Issues a digital certificate with the specified subject name, subject alternative names, key usages, and extended key usages.
//
// Before you call this API operation, if the SUB_ROOT CA specified by ParentIdentifier is newly created, you must first call AssignCertificateCount (set the CaIdentifier parameter to the value of ParentIdentifier) to allocate a certificate quota (CertTotalCount) for the CA. Otherwise, the QuotaExceeded error is returned.
//
// Description:
//
// Before you call this API operation, if the SUB_ROOT CA specified by ParentIdentifier is newly created, you must first call AssignCertificateCount (set the CaIdentifier parameter to the value of ParentIdentifier) to allocate a certificate quota (CertTotalCount) for the CA. Otherwise, the QuotaExceeded error is returned.
//
// By default, the certificate subject name is obtained from the CSR to issue the certificate. If a certificate subject name is specified, the certificate subject name in the CSR becomes invalid, and the specified certificate subject name is used to issue the certificate.
//
// You must specify key usages or extension key usages based on common scenarios. The following examples show common scenarios:
//
// - Server authentication certificate.
//
// Key usages: digitalSignature and keyEncipherment.
//
// Extended key usage: serverAuth.
//
// - Client authentication certificate.
//
// Key usages: digitalSignature and keyEncipherment.
//
// Extended key usage: clientAuth.
//
// - mTLS mutual authentication certificate.
//
// Key usages: digitalSignature and keyEncipherment.
//
// Extended key usages: serverAuth and clientAuth.
//
// - Email signing certificate.
//
// Key usages: digitalSignature and contentCommitment.
//
// Extended key usage: emailProtection.
//
// Note: Compliance CAs are managed by third-party authorities and do not support this API operation.
//
// @param request - CreateCustomCertificateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateCustomCertificateResponse
func (client *Client) CreateCustomCertificateWithOptions(request *CreateCustomCertificateRequest, runtime *dara.RuntimeOptions) (_result *CreateCustomCertificateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApiPassthrough) {
		query["ApiPassthrough"] = request.ApiPassthrough
	}

	if !dara.IsNil(request.Csr) {
		query["Csr"] = request.Csr
	}

	if !dara.IsNil(request.EnableCrl) {
		query["EnableCrl"] = request.EnableCrl
	}

	if !dara.IsNil(request.Immediately) {
		query["Immediately"] = request.Immediately
	}

	if !dara.IsNil(request.ParentIdentifier) {
		query["ParentIdentifier"] = request.ParentIdentifier
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.Tags) {
		query["Tags"] = request.Tags
	}

	if !dara.IsNil(request.Validity) {
		query["Validity"] = request.Validity
	}

	if !dara.IsNil(request.CustomIdentifier) {
		query["customIdentifier"] = request.CustomIdentifier
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateCustomCertificate"),
		Version:     dara.String("2020-06-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateCustomCertificateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Issues a digital certificate with the specified subject name, subject alternative names, key usages, and extended key usages.
//
// Before you call this API operation, if the SUB_ROOT CA specified by ParentIdentifier is newly created, you must first call AssignCertificateCount (set the CaIdentifier parameter to the value of ParentIdentifier) to allocate a certificate quota (CertTotalCount) for the CA. Otherwise, the QuotaExceeded error is returned.
//
// Description:
//
// Before you call this API operation, if the SUB_ROOT CA specified by ParentIdentifier is newly created, you must first call AssignCertificateCount (set the CaIdentifier parameter to the value of ParentIdentifier) to allocate a certificate quota (CertTotalCount) for the CA. Otherwise, the QuotaExceeded error is returned.
//
// By default, the certificate subject name is obtained from the CSR to issue the certificate. If a certificate subject name is specified, the certificate subject name in the CSR becomes invalid, and the specified certificate subject name is used to issue the certificate.
//
// You must specify key usages or extension key usages based on common scenarios. The following examples show common scenarios:
//
// - Server authentication certificate.
//
// Key usages: digitalSignature and keyEncipherment.
//
// Extended key usage: serverAuth.
//
// - Client authentication certificate.
//
// Key usages: digitalSignature and keyEncipherment.
//
// Extended key usage: clientAuth.
//
// - mTLS mutual authentication certificate.
//
// Key usages: digitalSignature and keyEncipherment.
//
// Extended key usages: serverAuth and clientAuth.
//
// - Email signing certificate.
//
// Key usages: digitalSignature and contentCommitment.
//
// Extended key usage: emailProtection.
//
// Note: Compliance CAs are managed by third-party authorities and do not support this API operation.
//
// @param request - CreateCustomCertificateRequest
//
// @return CreateCustomCertificateResponse
func (client *Client) CreateCustomCertificate(request *CreateCustomCertificateRequest) (_result *CreateCustomCertificateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateCustomCertificateResponse{}
	_body, _err := client.CreateCustomCertificateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates and issues an external subordinate CA certificate based on a CSR and API parameters.
//
// Description:
//
// ## Operation description
//
// - This operation creates an external subordinate CA certificate based on the provided certificate signing request (CSR) and optional API pass-through parameters.
//
// - `InstanceId` is required and specifies the instance ID of the external subordinate CA to be enabled.
//
// - The `Csr` field must contain valid certificate signing request content.
//
// - The `Validity` parameter defines the certificate validity period and supports both relative time and absolute time formats.
//
// - You can use `ApiPassthrough` to overwrite specific information in the CSR or add additional certificate extensions, such as the subject and extensions.
//
// - Note: For EndEntity CA certificates, the pathLenConstraint must be set to 0.
//
// @param tmpReq - CreateExternalCACertificateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateExternalCACertificateResponse
func (client *Client) CreateExternalCACertificateWithOptions(tmpReq *CreateExternalCACertificateRequest, runtime *dara.RuntimeOptions) (_result *CreateExternalCACertificateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateExternalCACertificateShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ApiPassthrough) {
		request.ApiPassthroughShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ApiPassthrough, dara.String("ApiPassthrough"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.ApiPassthroughShrink) {
		query["ApiPassthrough"] = request.ApiPassthroughShrink
	}

	if !dara.IsNil(request.CertMaxTime) {
		query["CertMaxTime"] = request.CertMaxTime
	}

	if !dara.IsNil(request.Csr) {
		query["Csr"] = request.Csr
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.Tags) {
		query["Tags"] = request.Tags
	}

	if !dara.IsNil(request.Validity) {
		query["Validity"] = request.Validity
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateExternalCACertificate"),
		Version:     dara.String("2020-06-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateExternalCACertificateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates and issues an external subordinate CA certificate based on a CSR and API parameters.
//
// Description:
//
// ## Operation description
//
// - This operation creates an external subordinate CA certificate based on the provided certificate signing request (CSR) and optional API pass-through parameters.
//
// - `InstanceId` is required and specifies the instance ID of the external subordinate CA to be enabled.
//
// - The `Csr` field must contain valid certificate signing request content.
//
// - The `Validity` parameter defines the certificate validity period and supports both relative time and absolute time formats.
//
// - You can use `ApiPassthrough` to overwrite specific information in the CSR or add additional certificate extensions, such as the subject and extensions.
//
// - Note: For EndEntity CA certificates, the pathLenConstraint must be set to 0.
//
// @param request - CreateExternalCACertificateRequest
//
// @return CreateExternalCACertificateResponse
func (client *Client) CreateExternalCACertificate(request *CreateExternalCACertificateRequest) (_result *CreateExternalCACertificateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateExternalCACertificateResponse{}
	_body, _err := client.CreateExternalCACertificateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Revokes a client certificate or a server certificate.
//
// Description:
//
// After a client certificate or a server certificate is revoked, the client or server on which the certificate is installed cannot establish HTTPS connections with other devices.
//
// After you revoke a client certificate or a server certificate, you can call the [DeleteClientCertificate](https://help.aliyun.com/document_detail/465981.html) operation to permanently delete the certificate.
//
// ## QPS limit
//
// The QPS limit on this operation is 10 queries per second per user. If the limit is exceeded, API calls are throttled, which may affect your business. Call the operation at a reasonable rate.
//
// @param request - CreateRevokeClientCertificateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateRevokeClientCertificateResponse
func (client *Client) CreateRevokeClientCertificateWithOptions(request *CreateRevokeClientCertificateRequest, runtime *dara.RuntimeOptions) (_result *CreateRevokeClientCertificateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Identifier) {
		query["Identifier"] = request.Identifier
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateRevokeClientCertificate"),
		Version:     dara.String("2020-06-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateRevokeClientCertificateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Revokes a client certificate or a server certificate.
//
// Description:
//
// After a client certificate or a server certificate is revoked, the client or server on which the certificate is installed cannot establish HTTPS connections with other devices.
//
// After you revoke a client certificate or a server certificate, you can call the [DeleteClientCertificate](https://help.aliyun.com/document_detail/465981.html) operation to permanently delete the certificate.
//
// ## QPS limit
//
// The QPS limit on this operation is 10 queries per second per user. If the limit is exceeded, API calls are throttled, which may affect your business. Call the operation at a reasonable rate.
//
// @param request - CreateRevokeClientCertificateRequest
//
// @return CreateRevokeClientCertificateResponse
func (client *Client) CreateRevokeClientCertificate(request *CreateRevokeClientCertificateRequest) (_result *CreateRevokeClientCertificateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateRevokeClientCertificateResponse{}
	_body, _err := client.CreateRevokeClientCertificateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a root CA certificate.
//
// Description:
//
// This operation creates a self-signed root CA certificate. A root CA certificate is the starting point of the trust chain for private certificates within an enterprise. You can use the root CA certificate to issue subordinate CA certificates only after you create the root CA certificate, and then use the subordinate CA certificates to issue client and server certificates.
//
// Before you call this operation, you must purchase a private root CA in the [Certificate Management Service console](https://yundun.console.aliyun.com/?p=cas#/pca/rootlist). Otherwise, the call fails. For more information, see [Purchase a private CA](https://help.aliyun.com/document_detail/208553.html).
//
// ## Rate limit
//
// The rate limit for a single user is 10 calls per second. If the limit is exceeded, API calls are throttled, which may affect your services. Call the API at a reasonable rate.
//
// @param request - CreateRootCACertificateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateRootCACertificateResponse
func (client *Client) CreateRootCACertificateWithOptions(request *CreateRootCACertificateRequest, runtime *dara.RuntimeOptions) (_result *CreateRootCACertificateResponse, _err error) {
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

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.CommonName) {
		query["CommonName"] = request.CommonName
	}

	if !dara.IsNil(request.CountryCode) {
		query["CountryCode"] = request.CountryCode
	}

	if !dara.IsNil(request.Locality) {
		query["Locality"] = request.Locality
	}

	if !dara.IsNil(request.Organization) {
		query["Organization"] = request.Organization
	}

	if !dara.IsNil(request.OrganizationUnit) {
		query["OrganizationUnit"] = request.OrganizationUnit
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.State) {
		query["State"] = request.State
	}

	if !dara.IsNil(request.Tags) {
		query["Tags"] = request.Tags
	}

	if !dara.IsNil(request.Years) {
		query["Years"] = request.Years
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateRootCACertificate"),
		Version:     dara.String("2020-06-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateRootCACertificateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a root CA certificate.
//
// Description:
//
// This operation creates a self-signed root CA certificate. A root CA certificate is the starting point of the trust chain for private certificates within an enterprise. You can use the root CA certificate to issue subordinate CA certificates only after you create the root CA certificate, and then use the subordinate CA certificates to issue client and server certificates.
//
// Before you call this operation, you must purchase a private root CA in the [Certificate Management Service console](https://yundun.console.aliyun.com/?p=cas#/pca/rootlist). Otherwise, the call fails. For more information, see [Purchase a private CA](https://help.aliyun.com/document_detail/208553.html).
//
// ## Rate limit
//
// The rate limit for a single user is 10 calls per second. If the limit is exceeded, API calls are throttled, which may affect your services. Call the API at a reasonable rate.
//
// @param request - CreateRootCACertificateRequest
//
// @return CreateRootCACertificateResponse
func (client *Client) CreateRootCACertificate(request *CreateRootCACertificateRequest) (_result *CreateRootCACertificateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateRootCACertificateResponse{}
	_body, _err := client.CreateRootCACertificateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Issues a single server certificate based on a system-generated certificate signing request (CSR).
//
// Description:
//
// Before you call this operation, you must have called [CreateRootCACertificate](https://help.aliyun.com/document_detail/465962.html) to create a root CA certificate and called [CreateSubCACertificate](https://help.aliyun.com/document_detail/465975.html) to create a subordinate CA certificate. Only subordinate CA certificates can issue server certificates.
//
// ## QPS limit
//
// The single-user QPS limit for this operation is 10 calls per second. If the limit is exceeded, the API call is throttled, which may affect your business. Call this operation appropriately.
//
// @param request - CreateServerCertificateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateServerCertificateResponse
func (client *Client) CreateServerCertificateWithOptions(request *CreateServerCertificateRequest, runtime *dara.RuntimeOptions) (_result *CreateServerCertificateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AfterTime) {
		query["AfterTime"] = request.AfterTime
	}

	if !dara.IsNil(request.Algorithm) {
		query["Algorithm"] = request.Algorithm
	}

	if !dara.IsNil(request.AsynchronousFlag) {
		query["AsynchronousFlag"] = request.AsynchronousFlag
	}

	if !dara.IsNil(request.BeforeTime) {
		query["BeforeTime"] = request.BeforeTime
	}

	if !dara.IsNil(request.CommonName) {
		query["CommonName"] = request.CommonName
	}

	if !dara.IsNil(request.Country) {
		query["Country"] = request.Country
	}

	if !dara.IsNil(request.CustomIdentifier) {
		query["CustomIdentifier"] = request.CustomIdentifier
	}

	if !dara.IsNil(request.Days) {
		query["Days"] = request.Days
	}

	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
	}

	if !dara.IsNil(request.EnableCrl) {
		query["EnableCrl"] = request.EnableCrl
	}

	if !dara.IsNil(request.Immediately) {
		query["Immediately"] = request.Immediately
	}

	if !dara.IsNil(request.Locality) {
		query["Locality"] = request.Locality
	}

	if !dara.IsNil(request.Months) {
		query["Months"] = request.Months
	}

	if !dara.IsNil(request.Organization) {
		query["Organization"] = request.Organization
	}

	if !dara.IsNil(request.OrganizationUnit) {
		query["OrganizationUnit"] = request.OrganizationUnit
	}

	if !dara.IsNil(request.ParentIdentifier) {
		query["ParentIdentifier"] = request.ParentIdentifier
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.State) {
		query["State"] = request.State
	}

	if !dara.IsNil(request.Tags) {
		query["Tags"] = request.Tags
	}

	if !dara.IsNil(request.Years) {
		query["Years"] = request.Years
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateServerCertificate"),
		Version:     dara.String("2020-06-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateServerCertificateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Issues a single server certificate based on a system-generated certificate signing request (CSR).
//
// Description:
//
// Before you call this operation, you must have called [CreateRootCACertificate](https://help.aliyun.com/document_detail/465962.html) to create a root CA certificate and called [CreateSubCACertificate](https://help.aliyun.com/document_detail/465975.html) to create a subordinate CA certificate. Only subordinate CA certificates can issue server certificates.
//
// ## QPS limit
//
// The single-user QPS limit for this operation is 10 calls per second. If the limit is exceeded, the API call is throttled, which may affect your business. Call this operation appropriately.
//
// @param request - CreateServerCertificateRequest
//
// @return CreateServerCertificateResponse
func (client *Client) CreateServerCertificate(request *CreateServerCertificateRequest) (_result *CreateServerCertificateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateServerCertificateResponse{}
	_body, _err := client.CreateServerCertificateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Issues a single server certificate based on a custom CSR.
//
// Description:
//
// Before you call this operation, you must have called [CreateRootCACertificate](https://help.aliyun.com/document_detail/465962.html) to create a root CA certificate and called [CreateSubCACertificate](https://help.aliyun.com/document_detail/465959.html) to create a sub-CA certificate. Only sub-CA certificates can issue server certificates.
//
// ## QPS limit
//
// The single-user QPS limit for this operation is 10 calls per second. If the limit is exceeded, the API call is throttled, which may affect your business. Call this operation appropriately.
//
// @param request - CreateServerCertificateWithCsrRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateServerCertificateWithCsrResponse
func (client *Client) CreateServerCertificateWithCsrWithOptions(request *CreateServerCertificateWithCsrRequest, runtime *dara.RuntimeOptions) (_result *CreateServerCertificateWithCsrResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AfterTime) {
		query["AfterTime"] = request.AfterTime
	}

	if !dara.IsNil(request.Algorithm) {
		query["Algorithm"] = request.Algorithm
	}

	if !dara.IsNil(request.AsynchronousFlag) {
		query["AsynchronousFlag"] = request.AsynchronousFlag
	}

	if !dara.IsNil(request.BeforeTime) {
		query["BeforeTime"] = request.BeforeTime
	}

	if !dara.IsNil(request.CommonName) {
		query["CommonName"] = request.CommonName
	}

	if !dara.IsNil(request.Country) {
		query["Country"] = request.Country
	}

	if !dara.IsNil(request.Csr) {
		query["Csr"] = request.Csr
	}

	if !dara.IsNil(request.CustomIdentifier) {
		query["CustomIdentifier"] = request.CustomIdentifier
	}

	if !dara.IsNil(request.Days) {
		query["Days"] = request.Days
	}

	if !dara.IsNil(request.Domain) {
		query["Domain"] = request.Domain
	}

	if !dara.IsNil(request.EnableCrl) {
		query["EnableCrl"] = request.EnableCrl
	}

	if !dara.IsNil(request.Immediately) {
		query["Immediately"] = request.Immediately
	}

	if !dara.IsNil(request.Locality) {
		query["Locality"] = request.Locality
	}

	if !dara.IsNil(request.Months) {
		query["Months"] = request.Months
	}

	if !dara.IsNil(request.Organization) {
		query["Organization"] = request.Organization
	}

	if !dara.IsNil(request.OrganizationUnit) {
		query["OrganizationUnit"] = request.OrganizationUnit
	}

	if !dara.IsNil(request.ParentIdentifier) {
		query["ParentIdentifier"] = request.ParentIdentifier
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.State) {
		query["State"] = request.State
	}

	if !dara.IsNil(request.Tags) {
		query["Tags"] = request.Tags
	}

	if !dara.IsNil(request.Years) {
		query["Years"] = request.Years
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateServerCertificateWithCsr"),
		Version:     dara.String("2020-06-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateServerCertificateWithCsrResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Issues a single server certificate based on a custom CSR.
//
// Description:
//
// Before you call this operation, you must have called [CreateRootCACertificate](https://help.aliyun.com/document_detail/465962.html) to create a root CA certificate and called [CreateSubCACertificate](https://help.aliyun.com/document_detail/465959.html) to create a sub-CA certificate. Only sub-CA certificates can issue server certificates.
//
// ## QPS limit
//
// The single-user QPS limit for this operation is 10 calls per second. If the limit is exceeded, the API call is throttled, which may affect your business. Call this operation appropriately.
//
// @param request - CreateServerCertificateWithCsrRequest
//
// @return CreateServerCertificateWithCsrResponse
func (client *Client) CreateServerCertificateWithCsr(request *CreateServerCertificateWithCsrRequest) (_result *CreateServerCertificateWithCsrResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateServerCertificateWithCsrResponse{}
	_body, _err := client.CreateServerCertificateWithCsrWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a subordinate CA certificate.
//
// Description:
//
// This operation issues a subordinate CA certificate by using an existing root CA certificate. Subordinate CA certificates can be used to issue client and server certificates.
//
// Before calling this operation, you must call [CreateRootCACertificate](https://help.aliyun.com/document_detail/465962.html) to create a root CA certificate.
//
// ## QPS limits
//
// The rate limit for a single user is 10 queries per second (QPS). If the limit is exceeded, API calls are throttled, which may affect your services. Make API calls at a reasonable frequency.
//
// @param request - CreateSubCACertificateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateSubCACertificateResponse
func (client *Client) CreateSubCACertificateWithOptions(request *CreateSubCACertificateRequest, runtime *dara.RuntimeOptions) (_result *CreateSubCACertificateResponse, _err error) {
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

	if !dara.IsNil(request.CertMaxTime) {
		query["CertMaxTime"] = request.CertMaxTime
	}

	if !dara.IsNil(request.CommonName) {
		query["CommonName"] = request.CommonName
	}

	if !dara.IsNil(request.CountryCode) {
		query["CountryCode"] = request.CountryCode
	}

	if !dara.IsNil(request.CrlDay) {
		query["CrlDay"] = request.CrlDay
	}

	if !dara.IsNil(request.EnableCrl) {
		query["EnableCrl"] = request.EnableCrl
	}

	if !dara.IsNil(request.ExtendedKeyUsages) {
		query["ExtendedKeyUsages"] = request.ExtendedKeyUsages
	}

	if !dara.IsNil(request.Locality) {
		query["Locality"] = request.Locality
	}

	if !dara.IsNil(request.Organization) {
		query["Organization"] = request.Organization
	}

	if !dara.IsNil(request.OrganizationUnit) {
		query["OrganizationUnit"] = request.OrganizationUnit
	}

	if !dara.IsNil(request.ParentIdentifier) {
		query["ParentIdentifier"] = request.ParentIdentifier
	}

	if !dara.IsNil(request.PathLenConstraint) {
		query["PathLenConstraint"] = request.PathLenConstraint
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.State) {
		query["State"] = request.State
	}

	if !dara.IsNil(request.Tags) {
		query["Tags"] = request.Tags
	}

	if !dara.IsNil(request.Years) {
		query["Years"] = request.Years
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateSubCACertificate"),
		Version:     dara.String("2020-06-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateSubCACertificateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a subordinate CA certificate.
//
// Description:
//
// This operation issues a subordinate CA certificate by using an existing root CA certificate. Subordinate CA certificates can be used to issue client and server certificates.
//
// Before calling this operation, you must call [CreateRootCACertificate](https://help.aliyun.com/document_detail/465962.html) to create a root CA certificate.
//
// ## QPS limits
//
// The rate limit for a single user is 10 queries per second (QPS). If the limit is exceeded, API calls are throttled, which may affect your services. Make API calls at a reasonable frequency.
//
// @param request - CreateSubCACertificateRequest
//
// @return CreateSubCACertificateResponse
func (client *Client) CreateSubCACertificate(request *CreateSubCACertificateRequest) (_result *CreateSubCACertificateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateSubCACertificateResponse{}
	_body, _err := client.CreateSubCACertificateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a revoked client certificate or server certificate.
//
// Description:
//
// Before calling this operation, you must call [CreateRevokeClientCertificate](https://help.aliyun.com/document_detail/465972.html) to revoke a client certificate or server certificate.
//
// ## Rate limit
//
// The rate limit for this operation is 10 calls per second per user. If the limit is exceeded, API calls are throttled, which may affect your services. Make API calls at a reasonable rate.
//
// @param request - DeleteClientCertificateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteClientCertificateResponse
func (client *Client) DeleteClientCertificateWithOptions(request *DeleteClientCertificateRequest, runtime *dara.RuntimeOptions) (_result *DeleteClientCertificateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Identifier) {
		query["Identifier"] = request.Identifier
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteClientCertificate"),
		Version:     dara.String("2020-06-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteClientCertificateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a revoked client certificate or server certificate.
//
// Description:
//
// Before calling this operation, you must call [CreateRevokeClientCertificate](https://help.aliyun.com/document_detail/465972.html) to revoke a client certificate or server certificate.
//
// ## Rate limit
//
// The rate limit for this operation is 10 calls per second per user. If the limit is exceeded, API calls are throttled, which may affect your services. Make API calls at a reasonable rate.
//
// @param request - DeleteClientCertificateRequest
//
// @return DeleteClientCertificateResponse
func (client *Client) DeleteClientCertificate(request *DeleteClientCertificateRequest) (_result *DeleteClientCertificateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteClientCertificateResponse{}
	_body, _err := client.DeleteClientCertificateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of a certificate authority (CA).
//
// Description:
//
// Queries the details of a single root CA certificate or subordinate CA certificate by using the unique identifier of the certificate. The details include the serial number, subject information, and certificate content of the CA certificate.
//
// Before you call this operation, you must call the [CreateRootCACertificate](https://help.aliyun.com/document_detail/465962.html) operation to create a root CA certificate and call the [CreateSubCACertificate](https://help.aliyun.com/document_detail/465959.html) operation to create a subordinate CA certificate.
//
// ## QPS limits
//
// The queries per second (QPS) limit on this operation is 10 requests per second per user. If the number of requests per second exceeds the limit, throttling is triggered, which may affect your business. Call this operation at a reasonable frequency.
//
// @param request - DescribeCACertificateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeCACertificateResponse
func (client *Client) DescribeCACertificateWithOptions(request *DescribeCACertificateRequest, runtime *dara.RuntimeOptions) (_result *DescribeCACertificateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Identifier) {
		query["Identifier"] = request.Identifier
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeCACertificate"),
		Version:     dara.String("2020-06-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeCACertificateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a certificate authority (CA).
//
// Description:
//
// Queries the details of a single root CA certificate or subordinate CA certificate by using the unique identifier of the certificate. The details include the serial number, subject information, and certificate content of the CA certificate.
//
// Before you call this operation, you must call the [CreateRootCACertificate](https://help.aliyun.com/document_detail/465962.html) operation to create a root CA certificate and call the [CreateSubCACertificate](https://help.aliyun.com/document_detail/465959.html) operation to create a subordinate CA certificate.
//
// ## QPS limits
//
// The queries per second (QPS) limit on this operation is 10 requests per second per user. If the number of requests per second exceeds the limit, throttling is triggered, which may affect your business. Call this operation at a reasonable frequency.
//
// @param request - DescribeCACertificateRequest
//
// @return DescribeCACertificateResponse
func (client *Client) DescribeCACertificate(request *DescribeCACertificateRequest) (_result *DescribeCACertificateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeCACertificateResponse{}
	_body, _err := client.DescribeCACertificateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the number of created CA certificates.
//
// Description:
//
// This operation queries the number of CA certificates that you have created, including root CA certificates and subordinate CA certificates.
//
// ## QPS limits
//
// The QPS limit per user for this API is 10. If the limit is exceeded, API calls are throttled, which may affect your services. Make API calls at a reasonable rate.
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeCACertificateCountResponse
func (client *Client) DescribeCACertificateCountWithOptions(runtime *dara.RuntimeOptions) (_result *DescribeCACertificateCountResponse, _err error) {
	req := &openapiutil.OpenApiRequest{}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeCACertificateCount"),
		Version:     dara.String("2020-06-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeCACertificateCountResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the number of created CA certificates.
//
// Description:
//
// This operation queries the number of CA certificates that you have created, including root CA certificates and subordinate CA certificates.
//
// ## QPS limits
//
// The QPS limit per user for this API is 10. If the limit is exceeded, API calls are throttled, which may affect your services. Make API calls at a reasonable rate.
//
// @return DescribeCACertificateCountResponse
func (client *Client) DescribeCACertificateCount() (_result *DescribeCACertificateCountResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeCACertificateCountResponse{}
	_body, _err := client.DescribeCACertificateCountWithOptions(runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of all root and subordinate CA certificates.
//
// Description:
//
// This operation supports paging and paged query to retrieve the details of all CA certificates (including root and subordinate CA certificates) that you have created. The details include the unique identifier, serial number, subject information, and certificate content of the CA certificates.
//
// ## QPS limits
//
// The queries per second (QPS) limit per user is 10. If the limit is exceeded, API invocations are throttled, which may affect your services. Invoke the API at a reasonable frequency.
//
// @param request - DescribeCACertificateListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeCACertificateListResponse
func (client *Client) DescribeCACertificateListWithOptions(request *DescribeCACertificateListRequest, runtime *dara.RuntimeOptions) (_result *DescribeCACertificateListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CaStatus) {
		query["CaStatus"] = request.CaStatus
	}

	if !dara.IsNil(request.CertType) {
		query["CertType"] = request.CertType
	}

	if !dara.IsNil(request.CurrentPage) {
		query["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.Identifier) {
		query["Identifier"] = request.Identifier
	}

	if !dara.IsNil(request.IssuerType) {
		query["IssuerType"] = request.IssuerType
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.ShowSize) {
		query["ShowSize"] = request.ShowSize
	}

	if !dara.IsNil(request.ValidStatus) {
		query["ValidStatus"] = request.ValidStatus
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeCACertificateList"),
		Version:     dara.String("2020-06-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeCACertificateListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of all root and subordinate CA certificates.
//
// Description:
//
// This operation supports paging and paged query to retrieve the details of all CA certificates (including root and subordinate CA certificates) that you have created. The details include the unique identifier, serial number, subject information, and certificate content of the CA certificates.
//
// ## QPS limits
//
// The queries per second (QPS) limit per user is 10. If the limit is exceeded, API invocations are throttled, which may affect your services. Invoke the API at a reasonable frequency.
//
// @param request - DescribeCACertificateListRequest
//
// @return DescribeCACertificateListResponse
func (client *Client) DescribeCACertificateList(request *DescribeCACertificateListRequest) (_result *DescribeCACertificateListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeCACertificateListResponse{}
	_body, _err := client.DescribeCACertificateListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the private key (in encrypted format) of a single client certificate or server certificate.
//
// Description:
//
// This operation applies only to certificates issued based on a system-generated certificate signing request (CSR). It is used to retrieve the private key (in encrypted format) of a client certificate or server certificate. Before you call this operation, you must call one of the following operations to issue a client certificate or server certificate:
//
// - [CreateClientCertificate](https://help.aliyun.com/document_detail/465967.html)
//
// - [CreateServerCertificate](https://help.aliyun.com/document_detail/465975.html)
//
// To ensure the security of the private key during transmission, this operation encrypts the private key by using a private key password (an encryption string) that you specify, and returns the encrypted private key. After you obtain the private key in encrypted format, you can decrypt the private key by using one of the following methods:
//
// - If the encryption algorithm of the certificate is RSA, run the `openssl rsa -in <Encrypted private key file> -passin pass:<Private key password> -out <Decrypted private key file>` command on a computer where [OpenSSL](https://www.openssl.org/source/) or [BabaSSL](https://github.com/BabaSSL/BabaSSL) is installed to decrypt the private key.
//
// - If the encryption algorithm of the certificate is ECC, run the `openssl ec -in <Encrypted private key file> -passin pass:<Private key password> -out <Decrypted private key file>` command on a computer where [OpenSSL](https://www.openssl.org/source/) or [BabaSSL](https://github.com/BabaSSL/BabaSSL) is installed to decrypt the private key.
//
// - If the encryption algorithm of the certificate is SM2, run the `openssl ec -in <Encrypted private key file> -passin pass:<Private key password> -out <Decrypted private key file>` command on a computer where [BabaSSL](https://github.com/BabaSSL/BabaSSL) is installed to decrypt the private key.
//
// > You can call the [DescribeClientCertificate](https://help.aliyun.com/document_detail/465985.html) operation to query the encryption algorithm type of the client certificate or server certificate.
//
// ## QPS limit
//
// The queries per second (QPS) limit on this operation is 10 per user. If the limit is exceeded, API calls are throttled, which may affect your business. Call this operation as needed.
//
// @param request - DescribeCertificatePrivateKeyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeCertificatePrivateKeyResponse
func (client *Client) DescribeCertificatePrivateKeyWithOptions(request *DescribeCertificatePrivateKeyRequest, runtime *dara.RuntimeOptions) (_result *DescribeCertificatePrivateKeyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EncryptedCode) {
		query["EncryptedCode"] = request.EncryptedCode
	}

	if !dara.IsNil(request.Identifier) {
		query["Identifier"] = request.Identifier
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeCertificatePrivateKey"),
		Version:     dara.String("2020-06-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeCertificatePrivateKeyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the private key (in encrypted format) of a single client certificate or server certificate.
//
// Description:
//
// This operation applies only to certificates issued based on a system-generated certificate signing request (CSR). It is used to retrieve the private key (in encrypted format) of a client certificate or server certificate. Before you call this operation, you must call one of the following operations to issue a client certificate or server certificate:
//
// - [CreateClientCertificate](https://help.aliyun.com/document_detail/465967.html)
//
// - [CreateServerCertificate](https://help.aliyun.com/document_detail/465975.html)
//
// To ensure the security of the private key during transmission, this operation encrypts the private key by using a private key password (an encryption string) that you specify, and returns the encrypted private key. After you obtain the private key in encrypted format, you can decrypt the private key by using one of the following methods:
//
// - If the encryption algorithm of the certificate is RSA, run the `openssl rsa -in <Encrypted private key file> -passin pass:<Private key password> -out <Decrypted private key file>` command on a computer where [OpenSSL](https://www.openssl.org/source/) or [BabaSSL](https://github.com/BabaSSL/BabaSSL) is installed to decrypt the private key.
//
// - If the encryption algorithm of the certificate is ECC, run the `openssl ec -in <Encrypted private key file> -passin pass:<Private key password> -out <Decrypted private key file>` command on a computer where [OpenSSL](https://www.openssl.org/source/) or [BabaSSL](https://github.com/BabaSSL/BabaSSL) is installed to decrypt the private key.
//
// - If the encryption algorithm of the certificate is SM2, run the `openssl ec -in <Encrypted private key file> -passin pass:<Private key password> -out <Decrypted private key file>` command on a computer where [BabaSSL](https://github.com/BabaSSL/BabaSSL) is installed to decrypt the private key.
//
// > You can call the [DescribeClientCertificate](https://help.aliyun.com/document_detail/465985.html) operation to query the encryption algorithm type of the client certificate or server certificate.
//
// ## QPS limit
//
// The queries per second (QPS) limit on this operation is 10 per user. If the limit is exceeded, API calls are throttled, which may affect your business. Call this operation as needed.
//
// @param request - DescribeCertificatePrivateKeyRequest
//
// @return DescribeCertificatePrivateKeyResponse
func (client *Client) DescribeCertificatePrivateKey(request *DescribeCertificatePrivateKeyRequest) (_result *DescribeCertificatePrivateKeyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeCertificatePrivateKeyResponse{}
	_body, _err := client.DescribeCertificatePrivateKeyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of a single client certificate or server certificate by using the unique identifier of the certificate.
//
// Description:
//
// Queries the details of a single client certificate or server certificate by using the unique identifier of the certificate. The details include the serial number, subject information, content, and status of the certificate.
//
// Before you call this operation, you must create a client certificate or a server certificate.
//
// For more information about how to call an API operation to create a client certificate, see:
//
// - [CreateClientCertificate](https://help.aliyun.com/document_detail/465967.html)
//
// - [CreateClientCertificateWithCsr](https://help.aliyun.com/document_detail/465970.html)
//
// For more information about how to call an API operation to create a server certificate, see:
//
// - [CreateServerCertificate](https://help.aliyun.com/document_detail/465975.html)
//
// - [CreateServerCertificateWithCsr](https://help.aliyun.com/document_detail/465979.html)
//
// ## QPS limit
//
// The queries per second (QPS) limit for a single user is 10. If the limit is exceeded, API calls are throttled, which may affect your services. Call this operation at a reasonable rate.
//
// @param request - DescribeClientCertificateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeClientCertificateResponse
func (client *Client) DescribeClientCertificateWithOptions(request *DescribeClientCertificateRequest, runtime *dara.RuntimeOptions) (_result *DescribeClientCertificateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Identifier) {
		query["Identifier"] = request.Identifier
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeClientCertificate"),
		Version:     dara.String("2020-06-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeClientCertificateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a single client certificate or server certificate by using the unique identifier of the certificate.
//
// Description:
//
// Queries the details of a single client certificate or server certificate by using the unique identifier of the certificate. The details include the serial number, subject information, content, and status of the certificate.
//
// Before you call this operation, you must create a client certificate or a server certificate.
//
// For more information about how to call an API operation to create a client certificate, see:
//
// - [CreateClientCertificate](https://help.aliyun.com/document_detail/465967.html)
//
// - [CreateClientCertificateWithCsr](https://help.aliyun.com/document_detail/465970.html)
//
// For more information about how to call an API operation to create a server certificate, see:
//
// - [CreateServerCertificate](https://help.aliyun.com/document_detail/465975.html)
//
// - [CreateServerCertificateWithCsr](https://help.aliyun.com/document_detail/465979.html)
//
// ## QPS limit
//
// The queries per second (QPS) limit for a single user is 10. If the limit is exceeded, API calls are throttled, which may affect your services. Call this operation at a reasonable rate.
//
// @param request - DescribeClientCertificateRequest
//
// @return DescribeClientCertificateResponse
func (client *Client) DescribeClientCertificate(request *DescribeClientCertificateRequest) (_result *DescribeClientCertificateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeClientCertificateResponse{}
	_body, _err := client.DescribeClientCertificateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Deprecated: OpenAPI DescribeClientCertificateForSerialNumber is deprecated, please use cas::2020-06-30::DescribeClientCertificate instead.
//
// Summary:
//
// Queries the details of one or more client certificates or server certificates by serial number.
//
// Description:
//
// # Usage notes
//
// This operation queries the details of one or more client certificates or server certificates by serial number, such as the serial number, subject information, content, and status of the certificates.
//
// Before you call this operation, make sure that you have created a client certificate or a server certificate.
//
// For more information about how to call an API operation to create a client certificate, see:
//
// - [CreateClientCertificate](https://help.aliyun.com/document_detail/330873.html)
//
// - [CreateClientCertificateWithCsr](https://help.aliyun.com/document_detail/330875.html)
//
// For more information about how to call an API operation to create a server certificate, see:
//
// - [CreateServerCertificate](https://help.aliyun.com/document_detail/330877.html)
//
// - [CreateServerCertificateWithCsr](https://help.aliyun.com/document_detail/330878.html)
//
// # QPS limit
//
// The QPS limit on this operation is 10 queries per second per account. If the number of queries per second exceeds the limit, throttling is triggered, which may affect your business. Call this operation as needed.
//
// @param request - DescribeClientCertificateForSerialNumberRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeClientCertificateForSerialNumberResponse
func (client *Client) DescribeClientCertificateForSerialNumberWithOptions(request *DescribeClientCertificateForSerialNumberRequest, runtime *dara.RuntimeOptions) (_result *DescribeClientCertificateForSerialNumberResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.SerialNumber) {
		query["SerialNumber"] = request.SerialNumber
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeClientCertificateForSerialNumber"),
		Version:     dara.String("2020-06-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeClientCertificateForSerialNumberResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Deprecated: OpenAPI DescribeClientCertificateForSerialNumber is deprecated, please use cas::2020-06-30::DescribeClientCertificate instead.
//
// Summary:
//
// Queries the details of one or more client certificates or server certificates by serial number.
//
// Description:
//
// # Usage notes
//
// This operation queries the details of one or more client certificates or server certificates by serial number, such as the serial number, subject information, content, and status of the certificates.
//
// Before you call this operation, make sure that you have created a client certificate or a server certificate.
//
// For more information about how to call an API operation to create a client certificate, see:
//
// - [CreateClientCertificate](https://help.aliyun.com/document_detail/330873.html)
//
// - [CreateClientCertificateWithCsr](https://help.aliyun.com/document_detail/330875.html)
//
// For more information about how to call an API operation to create a server certificate, see:
//
// - [CreateServerCertificate](https://help.aliyun.com/document_detail/330877.html)
//
// - [CreateServerCertificateWithCsr](https://help.aliyun.com/document_detail/330878.html)
//
// # QPS limit
//
// The QPS limit on this operation is 10 queries per second per account. If the number of queries per second exceeds the limit, throttling is triggered, which may affect your business. Call this operation as needed.
//
// @param request - DescribeClientCertificateForSerialNumberRequest
//
// @return DescribeClientCertificateForSerialNumberResponse
// Deprecated
func (client *Client) DescribeClientCertificateForSerialNumber(request *DescribeClientCertificateForSerialNumberRequest) (_result *DescribeClientCertificateForSerialNumberResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeClientCertificateForSerialNumberResponse{}
	_body, _err := client.DescribeClientCertificateForSerialNumberWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the status information of client certificates and server certificates by their unique identifiers.
//
// Description:
//
// This operation allows you to query the status of client certificates or server certificates in batches by their unique identifiers. For example, you can check whether a certificate has been revoked.
//
// ## QPS limit
//
// The single-user QPS limit for this operation is 10 calls per second. If this limit is exceeded, the API call is throttled, which may affect your business. Call this operation appropriately.
//
// @param request - DescribeClientCertificateStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeClientCertificateStatusResponse
func (client *Client) DescribeClientCertificateStatusWithOptions(request *DescribeClientCertificateStatusRequest, runtime *dara.RuntimeOptions) (_result *DescribeClientCertificateStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Identifier) {
		query["Identifier"] = request.Identifier
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeClientCertificateStatus"),
		Version:     dara.String("2020-06-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeClientCertificateStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the status information of client certificates and server certificates by their unique identifiers.
//
// Description:
//
// This operation allows you to query the status of client certificates or server certificates in batches by their unique identifiers. For example, you can check whether a certificate has been revoked.
//
// ## QPS limit
//
// The single-user QPS limit for this operation is 10 calls per second. If this limit is exceeded, the API call is throttled, which may affect your business. Call this operation appropriately.
//
// @param request - DescribeClientCertificateStatusRequest
//
// @return DescribeClientCertificateStatusResponse
func (client *Client) DescribeClientCertificateStatus(request *DescribeClientCertificateStatusRequest) (_result *DescribeClientCertificateStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeClientCertificateStatusResponse{}
	_body, _err := client.DescribeClientCertificateStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the status information of client certificates and server certificates by certificate serial number.
//
// Description:
//
// This operation queries the status of client certificates or server certificates in batches by certificate serial number, such as whether a certificate has been revoked.
//
// ## QPS limit
//
// The QPS limit for a single user is 10 calls per second. If the limit is exceeded, API calls are throttled, which may affect your services. Call this operation as needed.
//
// @param request - DescribeClientCertificateStatusForSerialNumberRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeClientCertificateStatusForSerialNumberResponse
func (client *Client) DescribeClientCertificateStatusForSerialNumberWithOptions(request *DescribeClientCertificateStatusForSerialNumberRequest, runtime *dara.RuntimeOptions) (_result *DescribeClientCertificateStatusForSerialNumberResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.SerialNumber) {
		query["SerialNumber"] = request.SerialNumber
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeClientCertificateStatusForSerialNumber"),
		Version:     dara.String("2020-06-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeClientCertificateStatusForSerialNumberResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the status information of client certificates and server certificates by certificate serial number.
//
// Description:
//
// This operation queries the status of client certificates or server certificates in batches by certificate serial number, such as whether a certificate has been revoked.
//
// ## QPS limit
//
// The QPS limit for a single user is 10 calls per second. If the limit is exceeded, API calls are throttled, which may affect your services. Call this operation as needed.
//
// @param request - DescribeClientCertificateStatusForSerialNumberRequest
//
// @return DescribeClientCertificateStatusForSerialNumberResponse
func (client *Client) DescribeClientCertificateStatusForSerialNumber(request *DescribeClientCertificateStatusForSerialNumberRequest) (_result *DescribeClientCertificateStatusForSerialNumberResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeClientCertificateStatusForSerialNumberResponse{}
	_body, _err := client.DescribeClientCertificateStatusForSerialNumberWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves all CA certificates of the user, including internally generated PCA certificates and imported external certificates.
//
// Description:
//
// This operation performs a paged query to retrieve the details of all CA certificates that you have created, including root CA certificates and subordinate CA certificates. The queried information includes the unique identifier, serial number, subject information, and certificate content of the CA certificates. The paging feature is supported.
//
// ## QPS limits
//
// The QPS limit per user for this operation is 10 calls per second. If the limit is exceeded when you call the API, throttling is applied, which may affect your services. Always call the API at a reasonable rate.
//
// @param request - DescribePcaAndExternalCACertificateListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribePcaAndExternalCACertificateListResponse
func (client *Client) DescribePcaAndExternalCACertificateListWithOptions(request *DescribePcaAndExternalCACertificateListRequest, runtime *dara.RuntimeOptions) (_result *DescribePcaAndExternalCACertificateListResponse, _err error) {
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

	if !dara.IsNil(request.Identifiers) {
		query["Identifiers"] = request.Identifiers
	}

	if !dara.IsNil(request.KeyWord) {
		query["KeyWord"] = request.KeyWord
	}

	if !dara.IsNil(request.ShowSize) {
		query["ShowSize"] = request.ShowSize
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribePcaAndExternalCACertificateList"),
		Version:     dara.String("2020-06-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribePcaAndExternalCACertificateListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves all CA certificates of the user, including internally generated PCA certificates and imported external certificates.
//
// Description:
//
// This operation performs a paged query to retrieve the details of all CA certificates that you have created, including root CA certificates and subordinate CA certificates. The queried information includes the unique identifier, serial number, subject information, and certificate content of the CA certificates. The paging feature is supported.
//
// ## QPS limits
//
// The QPS limit per user for this operation is 10 calls per second. If the limit is exceeded when you call the API, throttling is applied, which may affect your services. Always call the API at a reasonable rate.
//
// @param request - DescribePcaAndExternalCACertificateListRequest
//
// @return DescribePcaAndExternalCACertificateListResponse
func (client *Client) DescribePcaAndExternalCACertificateList(request *DescribePcaAndExternalCACertificateListRequest) (_result *DescribePcaAndExternalCACertificateListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribePcaAndExternalCACertificateListResponse{}
	_body, _err := client.DescribePcaAndExternalCACertificateListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the status information of a private root CA instance or a private subordinate CA instance that you purchased from the SSL Certificate Service console.
//
// Description:
//
// This operation queries the status information of a private CA instance that you purchased from the SSL Certificate Service console by using the ID of the private CA instance. The status information includes the status of the CA instance, the number of certificates contained, and the number of certificates that have been issued.
//
// Before you invoke this operation, you must purchase a private CA from the [Digital Certificate Management Service console](https://yundun.console.aliyun.com/?p=cas#/pca/rootlist). For more information, see [Purchase a private CA](https://help.aliyun.com/document_detail/208553.html).
//
// ## QPS limit
//
// The QPS limit for a single user is 10 invocations per second. If the limit is exceeded, API invocations will be throttled, which may affect your business. Invoke the operation at a reasonable rate.
//
// @param request - GetCAInstanceStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetCAInstanceStatusResponse
func (client *Client) GetCAInstanceStatusWithOptions(request *GetCAInstanceStatusRequest, runtime *dara.RuntimeOptions) (_result *GetCAInstanceStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Identifier) {
		query["Identifier"] = request.Identifier
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetCAInstanceStatus"),
		Version:     dara.String("2020-06-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetCAInstanceStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the status information of a private root CA instance or a private subordinate CA instance that you purchased from the SSL Certificate Service console.
//
// Description:
//
// This operation queries the status information of a private CA instance that you purchased from the SSL Certificate Service console by using the ID of the private CA instance. The status information includes the status of the CA instance, the number of certificates contained, and the number of certificates that have been issued.
//
// Before you invoke this operation, you must purchase a private CA from the [Digital Certificate Management Service console](https://yundun.console.aliyun.com/?p=cas#/pca/rootlist). For more information, see [Purchase a private CA](https://help.aliyun.com/document_detail/208553.html).
//
// ## QPS limit
//
// The QPS limit for a single user is 10 invocations per second. If the limit is exceeded, API invocations will be throttled, which may affect your business. Invoke the operation at a reasonable rate.
//
// @param request - GetCAInstanceStatusRequest
//
// @return GetCAInstanceStatusResponse
func (client *Client) GetCAInstanceStatus(request *GetCAInstanceStatusRequest) (_result *GetCAInstanceStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetCAInstanceStatusResponse{}
	_body, _err := client.GetCAInstanceStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the CRL URL of a CA.
//
// Description:
//
// This operation queries the status information of a private CA instance that you purchased in the SSL Certificate Service console by using the ID of the private CA instance. The status information includes the status of the CA instance, the total number of certificates, and the number of issued certificates.
//
// Before you invoke this operation, you must purchase a private CA in the [Digital Certificate Management Service console](https://yundun.console.aliyun.com/?p=cas#/pca/rootlist). For more information, see [Purchase a private CA](https://help.aliyun.com/document_detail/208553.html).
//
// ## QPS limit
//
// The queries-per-second (QPS) limit for a single user is 10 invocations per second. If the limit is exceeded, API invocations are throttled, which may affect your services. Invoke the API at a reasonable rate.
//
// @param request - GetCaInstanceCrlAddressRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetCaInstanceCrlAddressResponse
func (client *Client) GetCaInstanceCrlAddressWithOptions(request *GetCaInstanceCrlAddressRequest, runtime *dara.RuntimeOptions) (_result *GetCaInstanceCrlAddressResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CaIdentifier) {
		query["CaIdentifier"] = request.CaIdentifier
	}

	if !dara.IsNil(request.Uuid) {
		query["Uuid"] = request.Uuid
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetCaInstanceCrlAddress"),
		Version:     dara.String("2020-06-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetCaInstanceCrlAddressResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the CRL URL of a CA.
//
// Description:
//
// This operation queries the status information of a private CA instance that you purchased in the SSL Certificate Service console by using the ID of the private CA instance. The status information includes the status of the CA instance, the total number of certificates, and the number of issued certificates.
//
// Before you invoke this operation, you must purchase a private CA in the [Digital Certificate Management Service console](https://yundun.console.aliyun.com/?p=cas#/pca/rootlist). For more information, see [Purchase a private CA](https://help.aliyun.com/document_detail/208553.html).
//
// ## QPS limit
//
// The queries-per-second (QPS) limit for a single user is 10 invocations per second. If the limit is exceeded, API invocations are throttled, which may affect your services. Invoke the API at a reasonable rate.
//
// @param request - GetCaInstanceCrlAddressRequest
//
// @return GetCaInstanceCrlAddressResponse
func (client *Client) GetCaInstanceCrlAddress(request *GetCaInstanceCrlAddressRequest) (_result *GetCaInstanceCrlAddressResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetCaInstanceCrlAddressResponse{}
	_body, _err := client.GetCaInstanceCrlAddressWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries terminal instances.
//
// Description:
//
// This operation queries the status information of a private CA instance purchased through the SSL Certificate Service console by using the ID of the private CA instance. The information includes the status of the CA instance, the number of certificates it contains, and the number of certificates that have been issued.
//
// Before you call this operation, you must purchase a private CA through the [Certificate Management Service console](https://yundun.console.aliyun.com/?p=cas#/pca/rootlist). For more information, see [Purchase a private CA](https://help.aliyun.com/document_detail/208553.html).
//
// ## Rate limit
//
// The rate limit for this operation is 10 queries per second (QPS) per user. If the limit is exceeded, API calls are throttled, which may affect your services. Call this operation at a reasonable frequency.
//
// @param request - ListAllEndEntityInstanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAllEndEntityInstanceResponse
func (client *Client) ListAllEndEntityInstanceWithOptions(request *ListAllEndEntityInstanceRequest, runtime *dara.RuntimeOptions) (_result *ListAllEndEntityInstanceResponse, _err error) {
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

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.ParentId) {
		query["ParentId"] = request.ParentId
	}

	if !dara.IsNil(request.RecursiveChildren) {
		query["RecursiveChildren"] = request.RecursiveChildren
	}

	if !dara.IsNil(request.ShowSize) {
		query["ShowSize"] = request.ShowSize
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAllEndEntityInstance"),
		Version:     dara.String("2020-06-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAllEndEntityInstanceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries terminal instances.
//
// Description:
//
// This operation queries the status information of a private CA instance purchased through the SSL Certificate Service console by using the ID of the private CA instance. The information includes the status of the CA instance, the number of certificates it contains, and the number of certificates that have been issued.
//
// Before you call this operation, you must purchase a private CA through the [Certificate Management Service console](https://yundun.console.aliyun.com/?p=cas#/pca/rootlist). For more information, see [Purchase a private CA](https://help.aliyun.com/document_detail/208553.html).
//
// ## Rate limit
//
// The rate limit for this operation is 10 queries per second (QPS) per user. If the limit is exceeded, API calls are throttled, which may affect your services. Call this operation at a reasonable frequency.
//
// @param request - ListAllEndEntityInstanceRequest
//
// @return ListAllEndEntityInstanceResponse
func (client *Client) ListAllEndEntityInstance(request *ListAllEndEntityInstanceRequest) (_result *ListAllEndEntityInstanceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListAllEndEntityInstanceResponse{}
	_body, _err := client.ListAllEndEntityInstanceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the operation logs of a CA certificate.
//
// Description:
//
// This operation queries the operation logs of CA certificates, including root CA certificates and subordinate CA certificates, such as CA certificate creation logs and status modification logs.
//
// The rate limit for this operation is 10 queries per second (QPS) per user. If the limit is exceeded, API calls are throttled, which may affect your services. Call this operation at a reasonable frequency.
//
// @param request - ListCACertificateLogRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListCACertificateLogResponse
func (client *Client) ListCACertificateLogWithOptions(request *ListCACertificateLogRequest, runtime *dara.RuntimeOptions) (_result *ListCACertificateLogResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Identifier) {
		query["Identifier"] = request.Identifier
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListCACertificateLog"),
		Version:     dara.String("2020-06-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListCACertificateLogResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the operation logs of a CA certificate.
//
// Description:
//
// This operation queries the operation logs of CA certificates, including root CA certificates and subordinate CA certificates, such as CA certificate creation logs and status modification logs.
//
// The rate limit for this operation is 10 queries per second (QPS) per user. If the limit is exceeded, API calls are throttled, which may affect your services. Call this operation at a reasonable frequency.
//
// @param request - ListCACertificateLogRequest
//
// @return ListCACertificateLogResponse
func (client *Client) ListCACertificateLog(request *ListCACertificateLogRequest) (_result *ListCACertificateLogResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListCACertificateLogResponse{}
	_body, _err := client.ListCACertificateLogWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a list of certificates.
//
// Description:
//
// This operation queries a list of certificates. If you need to query certificates issued by a specific intermediate CA but do not have the unique identifier of the CA certificate, you can first call [DescribeCACertificateList](https://help.aliyun.com/document_detail/465957.html) to query the identifier and pass the returned Identifier as ParentIdentifier.
//
// ## QPS limits
//
// The QPS limit per user is 10 calls per second. If the limit is exceeded, API calls are throttled, which may affect your services. Make API calls at a reasonable rate.
//
// @param request - ListCertRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListCertResponse
func (client *Client) ListCertWithOptions(request *ListCertRequest, runtime *dara.RuntimeOptions) (_result *ListCertResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AfterDate) {
		query["AfterDate"] = request.AfterDate
	}

	if !dara.IsNil(request.BeforeDate) {
		query["BeforeDate"] = request.BeforeDate
	}

	if !dara.IsNil(request.CurrentPage) {
		query["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.InstanceUuid) {
		query["InstanceUuid"] = request.InstanceUuid
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.ParentIdentifier) {
		query["ParentIdentifier"] = request.ParentIdentifier
	}

	if !dara.IsNil(request.ShowSize) {
		query["ShowSize"] = request.ShowSize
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
		Action:      dara.String("ListCert"),
		Version:     dara.String("2020-06-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListCertResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of certificates.
//
// Description:
//
// This operation queries a list of certificates. If you need to query certificates issued by a specific intermediate CA but do not have the unique identifier of the CA certificate, you can first call [DescribeCACertificateList](https://help.aliyun.com/document_detail/465957.html) to query the identifier and pass the returned Identifier as ParentIdentifier.
//
// ## QPS limits
//
// The QPS limit per user is 10 calls per second. If the limit is exceeded, API calls are throttled, which may affect your services. Make API calls at a reasonable rate.
//
// @param request - ListCertRequest
//
// @return ListCertResponse
func (client *Client) ListCert(request *ListCertRequest) (_result *ListCertResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListCertResponse{}
	_body, _err := client.ListCertWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of all client certificates and server certificates.
//
// Description:
//
// This operation performs a paged query to retrieve the details of all client certificates and server certificates that you have created, such as the unique identifier, serial number, subject information, content, and status of the certificates.
//
// ## QPS limit
//
// The queries per second (QPS) limit per user is 10. If the limit is exceeded, API calls are throttled, which may affect your services. Call the API at a reasonable frequency.
//
// @param request - ListClientCertificateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListClientCertificateResponse
func (client *Client) ListClientCertificateWithOptions(request *ListClientCertificateRequest, runtime *dara.RuntimeOptions) (_result *ListClientCertificateResponse, _err error) {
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

	if !dara.IsNil(request.Identifier) {
		query["Identifier"] = request.Identifier
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.ShowSize) {
		query["ShowSize"] = request.ShowSize
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListClientCertificate"),
		Version:     dara.String("2020-06-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListClientCertificateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of all client certificates and server certificates.
//
// Description:
//
// This operation performs a paged query to retrieve the details of all client certificates and server certificates that you have created, such as the unique identifier, serial number, subject information, content, and status of the certificates.
//
// ## QPS limit
//
// The queries per second (QPS) limit per user is 10. If the limit is exceeded, API calls are throttled, which may affect your services. Call the API at a reasonable frequency.
//
// @param request - ListClientCertificateRequest
//
// @return ListClientCertificateResponse
func (client *Client) ListClientCertificate(request *ListClientCertificateRequest) (_result *ListClientCertificateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListClientCertificateResponse{}
	_body, _err := client.ListClientCertificateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries private CA certificates.
//
// Description:
//
// This operation queries the list of CA certificates, including root CA certificates and subordinate CA certificates.
//
// The queries per second (QPS) limit for a single user is 10. If the limit is exceeded, API calls are throttled, which may affect your services. Call this operation as needed.
//
// @param request - ListPcaCaCertificateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListPcaCaCertificateResponse
func (client *Client) ListPcaCaCertificateWithOptions(request *ListPcaCaCertificateRequest, runtime *dara.RuntimeOptions) (_result *ListPcaCaCertificateResponse, _err error) {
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

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListPcaCaCertificate"),
		Version:     dara.String("2020-06-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListPcaCaCertificateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries private CA certificates.
//
// Description:
//
// This operation queries the list of CA certificates, including root CA certificates and subordinate CA certificates.
//
// The queries per second (QPS) limit for a single user is 10. If the limit is exceeded, API calls are throttled, which may affect your services. Call this operation as needed.
//
// @param request - ListPcaCaCertificateRequest
//
// @return ListPcaCaCertificateResponse
func (client *Client) ListPcaCaCertificate(request *ListPcaCaCertificateRequest) (_result *ListPcaCaCertificateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListPcaCaCertificateResponse{}
	_body, _err := client.ListPcaCaCertificateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of all revoked client certificates and server certificates.
//
// Description:
//
// This operation queries the details of all revoked client certificates and server certificates by page, such as the unique identifier, serial number, and revocation date of a certificate.
//
// ## Rate limit
//
// The rate limit for this operation is 10 queries per second (QPS) per user. If the limit is exceeded, API invocations are throttled, which may affect your services. Invoke this operation at a reasonable frequency.
//
// @param request - ListRevokeCertificateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListRevokeCertificateResponse
func (client *Client) ListRevokeCertificateWithOptions(request *ListRevokeCertificateRequest, runtime *dara.RuntimeOptions) (_result *ListRevokeCertificateResponse, _err error) {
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

	if !dara.IsNil(request.ShowSize) {
		query["ShowSize"] = request.ShowSize
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListRevokeCertificate"),
		Version:     dara.String("2020-06-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListRevokeCertificateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of all revoked client certificates and server certificates.
//
// Description:
//
// This operation queries the details of all revoked client certificates and server certificates by page, such as the unique identifier, serial number, and revocation date of a certificate.
//
// ## Rate limit
//
// The rate limit for this operation is 10 queries per second (QPS) per user. If the limit is exceeded, API invocations are throttled, which may affect your services. Invoke this operation at a reasonable frequency.
//
// @param request - ListRevokeCertificateRequest
//
// @return ListRevokeCertificateResponse
func (client *Client) ListRevokeCertificate(request *ListRevokeCertificateRequest) (_result *ListRevokeCertificateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListRevokeCertificateResponse{}
	_body, _err := client.ListRevokeCertificateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the mappings between resources (SSL certificate instances) and tags.
//
// Description:
//
// Queries the status information of a private certificate authority (CA) instance that you purchased through the SSL Certificate Service console by using the ID of the private CA instance. The status information includes the status of the CA instance, the number of certificates included, and the number of issued certificates.
//
// Before you invoke this operation, you must purchase a private CA in the [Digital Certificate Management Service console](https://yundun.console.aliyun.com/?p=cas#/pca/rootlist). For more information, see [Purchase a private CA](https://help.aliyun.com/document_detail/208553.html).
//
// ## QPS limit
//
// The queries per second (QPS) limit for a single user is 10 invocations per second. If the limit is exceeded, API invocations are throttled, which may affect your business. Invoke the API at a reasonable rate.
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
	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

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
		Version:     dara.String("2020-06-30"),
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
// Queries the mappings between resources (SSL certificate instances) and tags.
//
// Description:
//
// Queries the status information of a private certificate authority (CA) instance that you purchased through the SSL Certificate Service console by using the ID of the private CA instance. The status information includes the status of the CA instance, the number of certificates included, and the number of issued certificates.
//
// Before you invoke this operation, you must purchase a private CA in the [Digital Certificate Management Service console](https://yundun.console.aliyun.com/?p=cas#/pca/rootlist). For more information, see [Purchase a private CA](https://help.aliyun.com/document_detail/208553.html).
//
// ## QPS limit
//
// The queries per second (QPS) limit for a single user is 10 invocations per second. If the limit is exceeded, API invocations are throttled, which may affect your business. Invoke the API at a reasonable rate.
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
// Modifies the resource group of a resource.
//
// Description:
//
// This operation queries the status information of a private CA instance that you purchased from the SSL Certificate Service console by using the ID of the private CA instance. The information includes the status of the CA instance, the total number of certificates, and the number of issued certificates.
//
// Before you invoke this operation, you must purchase a private CA from the [Digital Certificate Management Service console](https://yundun.console.aliyun.com/?p=cas#/pca/rootlist). For more information, see [Purchase a private CA](https://help.aliyun.com/document_detail/208553.html).
//
// ## QPS limit
//
// The QPS limit for a single user is 10 invocations per second. If the limit is exceeded, API invocations are throttled, which may affect your business. Invoke API operations at a reasonable rate.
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
		Version:     dara.String("2020-06-30"),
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
// Modifies the resource group of a resource.
//
// Description:
//
// This operation queries the status information of a private CA instance that you purchased from the SSL Certificate Service console by using the ID of the private CA instance. The information includes the status of the CA instance, the total number of certificates, and the number of issued certificates.
//
// Before you invoke this operation, you must purchase a private CA from the [Digital Certificate Management Service console](https://yundun.console.aliyun.com/?p=cas#/pca/rootlist). For more information, see [Purchase a private CA](https://help.aliyun.com/document_detail/208553.html).
//
// ## QPS limit
//
// The QPS limit for a single user is 10 invocations per second. If the limit is exceeded, API invocations are throttled, which may affect your business. Invoke API operations at a reasonable rate.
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
// Binds a tag to a specified resource (SSL certificate instance).
//
// Description:
//
// This operation queries the status information of a private CA instance that you purchased in the SSL Certificate service console by using the ID of the private CA instance. The status information includes the status of the CA instance, the number of certificates contained, and the number of issued certificates.
//
// Before you invoke this operation, you must purchase a private CA in the [Digital Certificate Management Service console](https://yundun.console.aliyun.com/?p=cas#/pca/rootlist). For more information, see [Purchase a private CA](https://help.aliyun.com/document_detail/208553.html).
//
// ## Rate limit
//
// The rate limit for this operation is 10 invocations per second per user. Exceeding this limit triggers throttling, which may affect your services. Invoke this operation as needed.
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
		Version:     dara.String("2020-06-30"),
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
// Binds a tag to a specified resource (SSL certificate instance).
//
// Description:
//
// This operation queries the status information of a private CA instance that you purchased in the SSL Certificate service console by using the ID of the private CA instance. The status information includes the status of the CA instance, the number of certificates contained, and the number of issued certificates.
//
// Before you invoke this operation, you must purchase a private CA in the [Digital Certificate Management Service console](https://yundun.console.aliyun.com/?p=cas#/pca/rootlist). For more information, see [Purchase a private CA](https://help.aliyun.com/document_detail/208553.html).
//
// ## Rate limit
//
// The rate limit for this operation is 10 invocations per second per user. Exceeding this limit triggers throttling, which may affect your services. Invoke this operation as needed.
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
// Removes tags.
//
// Description:
//
// This operation queries the status information of a private CA instance purchased through the SSL Certificate Service console by using the ID of the private CA instance. The information includes the status of the CA instance, the number of certificates contained, and the number of issued certificates.
//
// Before you call this operation, you must purchase a private CA through the [Digital Certificate Management Service console](https://yundun.console.aliyun.com/?p=cas#/pca/rootlist). For more information, see [Purchase a private CA](https://help.aliyun.com/document_detail/208553.html).
//
// ## QPS limits
//
// The QPS limit for a single user is 10 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Call the operation at a reasonable rate.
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
		Version:     dara.String("2020-06-30"),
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
// Removes tags.
//
// Description:
//
// This operation queries the status information of a private CA instance purchased through the SSL Certificate Service console by using the ID of the private CA instance. The information includes the status of the CA instance, the number of certificates contained, and the number of issued certificates.
//
// Before you call this operation, you must purchase a private CA through the [Digital Certificate Management Service console](https://yundun.console.aliyun.com/?p=cas#/pca/rootlist). For more information, see [Purchase a private CA](https://help.aliyun.com/document_detail/208553.html).
//
// ## QPS limits
//
// The QPS limit for a single user is 10 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Call the operation at a reasonable rate.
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
// Changes the status of a root CA certificate or a subordinate CA certificate from issued to revoked.
//
// Description:
//
// After a CA certificate is created, its default status is issued. You can call this operation to change the status of the CA certificate from issued to revoked. In the issued status, the CA certificate can be used to issue certificates. In the revoked status, the CA certificate cannot be used to issue certificates, and the certificates issued by this CA certificate also become invalid.
//
// Before you call this operation, you must call [CreateRootCACertificate](https://help.aliyun.com/document_detail/465962.html) to create a root CA certificate or call [CreateSubCACertificate](https://help.aliyun.com/document_detail/465959.html) to create a subordinate CA certificate.
//
// ## QPS limit
//
// The QPS limit per user for this operation is 10 calls per second. If the limit is exceeded, API calls are throttled, which may affect your services. Make API calls at a reasonable rate.
//
// @param request - UpdateCACertificateStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateCACertificateStatusResponse
func (client *Client) UpdateCACertificateStatusWithOptions(request *UpdateCACertificateStatusRequest, runtime *dara.RuntimeOptions) (_result *UpdateCACertificateStatusResponse, _err error) {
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

	if !dara.IsNil(request.Identifier) {
		query["Identifier"] = request.Identifier
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateCACertificateStatus"),
		Version:     dara.String("2020-06-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateCACertificateStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Changes the status of a root CA certificate or a subordinate CA certificate from issued to revoked.
//
// Description:
//
// After a CA certificate is created, its default status is issued. You can call this operation to change the status of the CA certificate from issued to revoked. In the issued status, the CA certificate can be used to issue certificates. In the revoked status, the CA certificate cannot be used to issue certificates, and the certificates issued by this CA certificate also become invalid.
//
// Before you call this operation, you must call [CreateRootCACertificate](https://help.aliyun.com/document_detail/465962.html) to create a root CA certificate or call [CreateSubCACertificate](https://help.aliyun.com/document_detail/465959.html) to create a subordinate CA certificate.
//
// ## QPS limit
//
// The QPS limit per user for this operation is 10 calls per second. If the limit is exceeded, API calls are throttled, which may affect your services. Make API calls at a reasonable rate.
//
// @param request - UpdateCACertificateStatusRequest
//
// @return UpdateCACertificateStatusResponse
func (client *Client) UpdateCACertificateStatus(request *UpdateCACertificateStatusRequest) (_result *UpdateCACertificateStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateCACertificateStatusResponse{}
	_body, _err := client.UpdateCACertificateStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the attributes of a certificate.
//
// Description:
//
// After a CA certificate is created, it is in the normal issuance state by default. You can call this operation to change the state of the CA certificate from normal issuance to revoked. In the normal issuance state, the CA certificate can be used to issue certificates. In the revoked state, the CA certificate cannot be used to issue certificates, and the certificates issued by this CA certificate also become invalid.
//
// Before calling this operation, you must call [CreateRootCACertificate](https://help.aliyun.com/document_detail/465962.html) to create a root CA certificate and call [CreateSubCACertificate](https://help.aliyun.com/document_detail/465959.html) to create a subordinate CA certificate.
//
// ## QPS limit
//
// The QPS limit for a single user is 10 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate.
//
// @param request - UpdatePcaCertificateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdatePcaCertificateResponse
func (client *Client) UpdatePcaCertificateWithOptions(request *UpdatePcaCertificateRequest, runtime *dara.RuntimeOptions) (_result *UpdatePcaCertificateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AliasName) {
		query["AliasName"] = request.AliasName
	}

	if !dara.IsNil(request.Identifier) {
		query["Identifier"] = request.Identifier
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.Tags) {
		query["Tags"] = request.Tags
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdatePcaCertificate"),
		Version:     dara.String("2020-06-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdatePcaCertificateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the attributes of a certificate.
//
// Description:
//
// After a CA certificate is created, it is in the normal issuance state by default. You can call this operation to change the state of the CA certificate from normal issuance to revoked. In the normal issuance state, the CA certificate can be used to issue certificates. In the revoked state, the CA certificate cannot be used to issue certificates, and the certificates issued by this CA certificate also become invalid.
//
// Before calling this operation, you must call [CreateRootCACertificate](https://help.aliyun.com/document_detail/465962.html) to create a root CA certificate and call [CreateSubCACertificate](https://help.aliyun.com/document_detail/465959.html) to create a subordinate CA certificate.
//
// ## QPS limit
//
// The QPS limit for a single user is 10 calls per second. If the limit is exceeded, API calls are throttled, which may affect your business. Make API calls at a reasonable rate.
//
// @param request - UpdatePcaCertificateRequest
//
// @return UpdatePcaCertificateResponse
func (client *Client) UpdatePcaCertificate(request *UpdatePcaCertificateRequest) (_result *UpdatePcaCertificateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdatePcaCertificateResponse{}
	_body, _err := client.UpdatePcaCertificateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Uploads PCA certificates to Certificate Management Service.
//
// Description:
//
// This operation is typically used to upload PCA certificates to the certificate repository.
//
// ## QPS limits
//
// The QPS limit per user is 10 calls per second. If this limit is exceeded, API calls are throttled, which may affect your services. Call the operation at a reasonable frequency.
//
// @param request - UploadPcaCertToCasRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UploadPcaCertToCasResponse
func (client *Client) UploadPcaCertToCasWithOptions(request *UploadPcaCertToCasRequest, runtime *dara.RuntimeOptions) (_result *UploadPcaCertToCasResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Ids) {
		query["Ids"] = request.Ids
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UploadPcaCertToCas"),
		Version:     dara.String("2020-06-30"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UploadPcaCertToCasResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Uploads PCA certificates to Certificate Management Service.
//
// Description:
//
// This operation is typically used to upload PCA certificates to the certificate repository.
//
// ## QPS limits
//
// The QPS limit per user is 10 calls per second. If this limit is exceeded, API calls are throttled, which may affect your services. Call the operation at a reasonable frequency.
//
// @param request - UploadPcaCertToCasRequest
//
// @return UploadPcaCertToCasResponse
func (client *Client) UploadPcaCertToCas(request *UploadPcaCertToCasRequest) (_result *UploadPcaCertToCasResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UploadPcaCertToCasResponse{}
	_body, _err := client.UploadPcaCertToCasWithOptions(request, runtime)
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
